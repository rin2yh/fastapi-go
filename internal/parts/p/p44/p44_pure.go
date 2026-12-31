//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p43"
	"unsafe"
)

func Fn258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	Fn2784(m, l0, l1, l2, l3, l4)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, X, b, Y, w, x, k, Z, aa, ab, ac, ad, l, y, ae, z int32
	var c, af, n, g, A, ag, ah, B, ai, aj, ak, al, i, o, am, an int32
	var ao, ap, aq, p, C, ar, D, d, as, q, E, at, h, au, F, av int32
	var aw, ax, ay, az, G, v, H, aA, aB, I, aC, aD, J, j, r, aE int32
	var aF, aG, aH, aI, s, K, aJ, L, e, aK, aL, aM, aN, N, O, f int32
	var t, P, Q, R, S, T, aO, aP, aQ, U, V int32
	var aR, aS, aT, aU, aV, aW, aX, aY, W, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	u = 0
	X = m.G0
	b = X - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	Y = m.G2
	w = 8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(Y+w)<<32 | base.I64_extend_i32_u(b+w)
	x = m.Env.PyUnicodeWriter_Create(m, u)
	a = m.M
	if x != 0 {
		goto f
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto g
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	if ab == 2 {
		goto h
	}
	Fn187(m, b+239)
	a = m.M
h:
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[1])))
	if aa == ad {
		goto i
	}
	l = b + 120
	y = 0
	ae = m.G0
	z = 48
	c = ae - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(af)
	Fn3039(m, c+36, c+47)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aU
	m.G0 = c + z
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	n = b + 120
	aV = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
b:
	Fn437(m, b+16)
	a = m.M
a:
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	m.G0 = b + 240
	return
c:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	if j == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G1
	Fn217(m, N+211140, 81, N+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if aw == 3 {
		goto o
	}
	ax = Fn612(m, l3)
	a = m.M
	G = ax
p:
	v = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bd
	H = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 239
	if H != 2 {
		goto q
	}
	I = v + 526232
r:
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	J = 0
	j = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483646), J)
	a = m.M
	if j == J {
		goto s
	}
	O = H
	f = u
	t = u
	goto c
t:
	E = m.G1
	at = m.G0
	h = at - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 205647
	au = m.G2
	F = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(au+F)<<32 | base.I64_extend_i32_u(h)
	av = m.G1
	Fn217(m, av+3861, h+F, E+525996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	g = b + 72
	A = m.G1
	ag = Fn421(m, b+64, A+526460, A+33579, b+56)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	if base.I32_wrap_i64(W)&1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m.Env.PyUnicodeWriter_Discard(m, ah)
	a = m.M
	goto b
g:
	Fn189(m, b+120)
	a = m.M
	goto j
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if base.I32_wrap_i64(W)&1 != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
		aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
		ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
		al = *(*int32)(unsafe.Add(a, uint32(b)+100))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
		a3 = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
		m.Env.PyUnicodeWriter_Discard(m, B)
		a = m.M
		goto b
	}
	i = m.Env.PyUnicodeWriter_Finish(m, B)
	a = m.M
	if i != 0 {
		goto n
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto v
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	if ao == 2 {
		goto w
	}
	Fn187(m, b+239)
	a = m.M
w:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	if an == aq {
		goto m
	}
	p = b + 160
	C = 0
	ar = m.G0
	D = 48
	d = ar - D
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(C)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(as)
	Fn3039(m, d+36, d+47)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = a8
	m.G0 = d + D
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	q = b + 160
	a9 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	goto b
v:
	Fn189(m, b+160)
	a = m.M
	goto x
o:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ay != 1 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if az != 0 {
		goto e
	}
	G = l3 + 24
	goto p
q:
	aA = m.G1
	aB = Fn3026(m, aA+526228, b+64)
	a = m.M
	I = aB
	goto r
s:
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto y
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
	if aG == 2 {
		goto z
	}
	Fn187(m, b+239)
	a = m.M
z:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	if aF == aI {
		goto l
	}
	s = b + 200
	K = 0
	aJ = m.G0
	L = 48
	e = aJ - L
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(K)
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aK)
	Fn3039(m, e+36, e+47)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bh
	m.G0 = e + L
A:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	O = base.B2i32(aL == 0)
	f = aM
	t = aN
	goto c
y:
	Fn189(m, b+200)
	a = m.M
	goto A
k:
	if O&1 != 0 {
		goto a
	}
	if t == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == 0 {
		goto C
	}
	m.T0[T].(func(*base.Module, int32))(m, t)
	a = m.M
C:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aO == 0 {
		goto a
	}
	m.Env.Free(m, t)
	a = m.M
	goto a
B:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if !(0 < aQ) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, b, az, d, aA, aB, aC, i, aD, aE, aF, v, aG, aH, aI, G int32
	var g, H, h, o, aJ, aK, aL, aM, aN, p, I, aO, J, c, aP, j int32
	var q, aQ, K, aR, r, L, w, N, O, x, P, Q, y, R, z, S int32
	var T, A, aS, aT, k, U, s, V, t, W, aU, l, X, Y, Z, B int32
	var aa, ab, aV, aW, C, aX, aY, n, ac, ad, ae, D, af, ag, aZ, a0 int32
	var a1, ah, E, ai, a2, aj, ak, a3, al, a4, a5, am, a6, e, a7, F int32
	var an, ao, a8, ap, a9, f, ba, aq, ar, u, as, at, au, av, aw, ax int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	_ = aQ
	ay = m.G0
	b = ay - 112
	m.G0 = b
	Fn273(m, b+16, l2, l3)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if az != 1 {
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = m.G14
	if aA == aB {
		goto n
	}
	aC = m.G14
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i {
		goto c
	}
	aD = m.G14
	*(*int32)(unsafe.Add(a, uint32(aD))) = i + 1
	if i == 1073741823 {
		goto c
	}
	aE = m.G14
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	if i != 0 {
		goto c
	}
	aF = m.G14
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
c:
	v = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bf
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 111
	if aG != 2 {
		goto o
	}
	G = v + 502908
p:
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	h = m.Env.PyObject_VectorcallMethod(m, g, b+16, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		goto d
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto r
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	if aL == 2 {
		goto s
	}
	Fn187(m, b+111)
	a = m.M
s:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	if aK == aN {
		goto t
	}
	p = b + 64
	I = 0
	aO = m.G0
	J = 48
	c = aO - J
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(I)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aP)
	Fn3039(m, c+36, c+47)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = bj
	m.G0 = c + J
d:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if h != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 64
	bk = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
v:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	goto v
t:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ap = m.G1
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap + 50028
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ap + 495412
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2746(m, a8, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn189(m, b+64)
	a = m.M
	goto d
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = 8
	aQ = base.B2i32(uint32(q) < uint32(j))
	if uint32(q) < uint32(j) {
		goto y
	}
	K = q
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(q) < uint32(j) {
		goto A
	}
	r = j
B:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(L) <= uint32(K-r) {
		goto f
	}
	w = r + L
	if uint32(w) < uint32(r) {
		goto g
	}
	N = 0
	O = w - base.B2i32(w != N)
	if O < N {
		goto g
	}
	Fn295(m, b+8, l1, int32(1)<<(uint(32-base.I32_clz(O))%32))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == -1 {
		goto f
	}
	if x != 0 {
		goto x
	}
g:
	P = m.G1
	Fn217(m, P+201954, 35, P+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aH = m.G1
	aI = Fn272(m, aH+502904, b+16)
	a = m.M
	G = aI
	goto p
f:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
C:
	y = l1 + 4
	R = l1 + 36
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	S = d
	T = z
D:
	if T == -1 {
		goto w
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	aS = m.Env.PyDict_Next(m, S, b+20, b+100, b+104)
	a = m.M
	if aS == A {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + -1
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
F:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
G:
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(t) < 9 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if W != t {
		C = W
		goto h
	}
	aU = m.G0
	l = aU - 16
	m.G0 = l
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(X) < 9 {
		Z = X
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Y < 0 {
		goto J
	}
	Z = Y
I:
	Fn295(m, l+8, l1, int32(1)<<(uint(32-base.I32_clz(Z))%32))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if B == -1 {
		goto K
	}
	if B != 0 {
		goto L
	}
	aa = m.G1
	Fn296(m, aa+201954, 17, aa+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	K = j
	goto z
A:
	r = aR
	goto B
E:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
M:
	am = m.G1
	a6 = m.G0
	e = a6 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am + 50068
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am + 495428
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if a3 != a4 {
		goto M
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = al
	T = a5
	goto D
H:
	if t != 8 {
		ah = t
		E = R
		ai = y
		goto l
	}
	aY = m.G0
	n = aY - 16
	m.G0 = n
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(ac) < 9 {
		ae = ac
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad < 0 {
		goto O
	}
	ae = ad
N:
	Fn295(m, n+8, l1, int32(1)<<(uint(32-base.I32_clz(ae))%32))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if D == -1 {
		goto P
	}
	if D != 0 {
		goto Q
	}
	af = m.G1
	Fn296(m, af+201954, 17, af+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aX+C<<2))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C + 1
	goto j
R:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = aW
	goto h
L:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn194(m, B, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ab = m.G1
	Fn191(m, ab+201954, 17, ab+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = l + 16
	goto R
l:
	*(*int32)(unsafe.Add(a, uint32(ai+ah<<2))) = s
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a2 + 1
	goto j
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = a0
	E = y
	ai = a1
	goto l
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn194(m, D, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ag = m.G1
	Fn191(m, ag+201954, 17, ag+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = n + 16
	goto S
u:
	Fn281(m, l0, l1, h)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, aQ, b, n, f, k, T, g, U, aR, V, aS, W, X, Y, Z int32
	var aa, aT, ab, aU, aV, aW, aX, w, x, y, z, ac, ad, ae, o, aY int32
	var p, af, ag, ah, h, ai, q, A, B, i, aj, j, ak, aZ, al, a0 int32
	var am, an, ao, ap, aq, a1, a2, a3, a4, a5, ar, as, at, au, av, aw int32
	var ax, ay, a6, a7, r, az, aA, a8, e, C, aB, D, aC, a9, aD, E int32
	var F, ba, bb, bc, bd, be, G, aE, aF, s, t, H, I, J, u, K int32
	var L, aG, N, bf, v, bg, aH, aI, aJ, O, bh, c, aK, aL, bi, P int32
	var bj, d, aM, aN, bk, Q, R, S int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, aO, bv, bw, bx, by, aP int64
	l = 0
	aQ = m.G0
	b = aQ - 176
	m.G0 = b
	Fn297(m, b+104, l1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n != 2 {
		goto l
	}
	w = l
	x = l
	y = l
	z = l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ae = 4
	o = 0
	if n == 2 {
		Q = o
		R = ae
		S = o
		goto a
	}
	t = o
	H = w
	I = x
	J = y
	u = ae
	K = z
	L = o
d:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if t == 0 {
		goto n
	}
	aG = t
	N = u
o:
	bf = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	if 0 < bg {
		goto p
	}
	Fn224(m, v)
	a = m.M
b:
	aJ = aG + -1
	if aJ != 0 {
		aG = aJ
		N = N + 4
		goto o
	}
n:
	if L == 0 {
		goto e
	}
	m.Env.Free(m, u)
	a = m.M
e:
	m.G0 = b + 176
	return
q:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
r:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	P = m.G1
	bj = m.G0
	d = bj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 206143
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 144
	aM = m.G2
	aP = 32
	aN = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aM+28)<<(uint(aP)%64) | base.I64_extend_i32_u(d+aN)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aM+aN)<<(uint(aP)%64) | base.I64_extend_i32_u(d)
	bk = m.G1
	Fn217(m, bk+3518, d+16, P+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	br = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	O = m.G1
	bh = m.G0
	c = bh - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 206143
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 144
	aK = m.G2
	aO = 32
	aL = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(aK+28)<<(uint(aO)%64) | base.I64_extend_i32_u(c+aL)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(aK+aL)<<(uint(aO)%64) | base.I64_extend_i32_u(c)
	bi = m.G1
	Fn217(m, bi+3518, c+16, O+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = 4
	s = 0
	if n == 2 {
		Q = s
		R = aF
		S = s
		goto a
	}
	t = s
	H = w
	I = x
	J = y
	u = aF
	K = z
	L = s
	goto d
t:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn467(m, b+104, l1)
	a = m.M
	p = m.Env.Malloc(m, int32(16))
	a = m.M
	if p == 0 {
		goto q
	}
	af = b + 32
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	h = ag
	ai = f
	q = ah
	A = p
u:
	Fn297(m, b+104, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B != 2 {
		goto v
	}
	ar = ai
	as = k
	at = q
	au = A
w:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 2 {
		t = h
		H = ar
		I = as
		J = at
		u = ax
		K = au
		L = ay
		goto d
	}
	Q = h
	R = ax
	S = ay
	goto a
l:
	if n == 1 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+180))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	aR = Fn314(m, T, b+144, b+104)
	a = m.M
	V = aR & 255
	if V != 39 {
		W = V
		goto y
	}
	aS = Fn315(m, T, b+144)
	a = m.M
	W = aS & 255
y:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	Fn316(m, b+64, W, b+144, k)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT != 1 {
		goto t
	}
	ab = b + 72
	bl = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w = aU
	x = aW
	y = aV
	z = aX
	goto m
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != a7 {
		G = A
		goto i
	}
	Fn467(m, b+104, l1)
	a = m.M
	r = b + 12
	az = 1
	aA = 4
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	C = az + h
	if uint32(az) <= uint32(C) {
		goto A
	}
	aB = 0
	Fn257(m, aB, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if B == 1 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(k)+180))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aZ = Fn314(m, aj, b+144, b+104)
	a = m.M
	al = aZ & 255
	if al != 39 {
		am = al
		goto C
	}
	a0 = Fn315(m, aj, b+144)
	a = m.M
	am = a0 & 255
C:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	Fn316(m, b+24, am, b+144, k)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 != 1 {
		goto z
	}
	bn = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = a2
	as = a4
	at = a3
	au = a5
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(G+q))) = a6
	aE = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	h = aE
	ai = i
	q = q + 4
	A = G
	goto u
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = be
	goto i
A:
	D = 4
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aD = aC << 1
	if uint32(C) < uint32(aD) {
		goto E
	}
	E = C
F:
	if uint32(E) < uint32(D) {
		goto G
	}
	F = E
H:
	Fn259(m, e+D, aC, a9, F, aA, aA)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ba != 1 {
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	E = aD
	goto F
G:
	F = D
	goto H
I:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bd
	m.G0 = e + 16
	goto D
p:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
}
func Fn367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, aQ, b, n, f, k, T, g, U, aR, V, aS, W, X, Y, Z int32
	var aa, aT, ab, aU, aV, aW, aX, w, x, y, z, ac, ad, ae, o, aY int32
	var p, af, ag, ah, h, ai, q, A, B, i, aj, j, ak, aZ, al, a0 int32
	var am, an, ao, ap, aq, a1, a2, a3, a4, a5, ar, as, at, au, av, aw int32
	var ax, ay, a6, a7, r, az, aA, a8, e, C, aB, D, aC, a9, aD, E int32
	var F, ba, bb, bc, bd, be, G, aE, aF, s, t, H, I, J, u, K int32
	var L, aG, N, bf, v, bg, aH, aI, aJ, O, bh, c, aK, aL, bi, P int32
	var bj, d, aM, aN, bk, Q, R, S int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, aO, bv, bw, bx, by, aP int64
	l = 0
	aQ = m.G0
	b = aQ - 176
	m.G0 = b
	Fn297(m, b+104, l1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n != 2 {
		goto l
	}
	w = l
	x = l
	y = l
	z = l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ae = 4
	o = 0
	if n == 2 {
		Q = o
		R = ae
		S = o
		goto a
	}
	t = o
	H = w
	I = x
	J = y
	u = ae
	K = z
	L = o
d:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if t == 0 {
		goto n
	}
	aG = t
	N = u
o:
	bf = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	if 0 < bg {
		goto p
	}
	Fn224(m, v)
	a = m.M
b:
	aJ = aG + -1
	if aJ != 0 {
		aG = aJ
		N = N + 4
		goto o
	}
n:
	if L == 0 {
		goto e
	}
	m.Env.Free(m, u)
	a = m.M
e:
	m.G0 = b + 176
	return
q:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
r:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	P = m.G1
	bj = m.G0
	d = bj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 206177
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 144
	aM = m.G2
	aP = 32
	aN = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aM+28)<<(uint(aP)%64) | base.I64_extend_i32_u(d+aN)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aM+aN)<<(uint(aP)%64) | base.I64_extend_i32_u(d)
	bk = m.G1
	Fn217(m, bk+3518, d+16, P+526404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	br = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	O = m.G1
	bh = m.G0
	c = bh - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 206177
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 144
	aK = m.G2
	aO = 32
	aL = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(aK+28)<<(uint(aO)%64) | base.I64_extend_i32_u(c+aL)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(aK+aL)<<(uint(aO)%64) | base.I64_extend_i32_u(c)
	bi = m.G1
	Fn217(m, bi+3518, c+16, O+526404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = 4
	s = 0
	if n == 2 {
		Q = s
		R = aF
		S = s
		goto a
	}
	t = s
	H = w
	I = x
	J = y
	u = aF
	K = z
	L = s
	goto d
t:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn467(m, b+104, l1)
	a = m.M
	p = m.Env.Malloc(m, int32(16))
	a = m.M
	if p == 0 {
		goto q
	}
	af = b + 32
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	h = ag
	ai = f
	q = ah
	A = p
u:
	Fn297(m, b+104, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B != 2 {
		goto v
	}
	ar = ai
	as = k
	at = q
	au = A
w:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 2 {
		t = h
		H = ar
		I = as
		J = at
		u = ax
		K = au
		L = ay
		goto d
	}
	Q = h
	R = ax
	S = ay
	goto a
l:
	if n == 1 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+180))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	aR = Fn314(m, T, b+144, b+104)
	a = m.M
	V = aR & 255
	if V != 39 {
		W = V
		goto y
	}
	aS = Fn315(m, T, b+144)
	a = m.M
	W = aS & 255
y:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	Fn316(m, b+64, W, b+144, k)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT != 1 {
		goto t
	}
	ab = b + 72
	bl = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w = aU
	x = aW
	y = aV
	z = aX
	goto m
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != a7 {
		G = A
		goto i
	}
	Fn467(m, b+104, l1)
	a = m.M
	r = b + 12
	az = 1
	aA = 4
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	C = az + h
	if uint32(az) <= uint32(C) {
		goto A
	}
	aB = 0
	Fn257(m, aB, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if B == 1 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(k)+180))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	aZ = Fn314(m, aj, b+144, b+104)
	a = m.M
	al = aZ & 255
	if al != 39 {
		am = al
		goto C
	}
	a0 = Fn315(m, aj, b+144)
	a = m.M
	am = a0 & 255
C:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	Fn316(m, b+24, am, b+144, k)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 != 1 {
		goto z
	}
	bn = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = a2
	as = a4
	at = a3
	au = a5
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(G+q))) = a6
	aE = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	h = aE
	ai = i
	q = q + 4
	A = G
	goto u
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = be
	goto i
A:
	D = 4
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aD = aC << 1
	if uint32(C) < uint32(aD) {
		goto E
	}
	E = C
F:
	if uint32(E) < uint32(D) {
		goto G
	}
	F = E
H:
	Fn259(m, e+D, aC, a9, F, aA, aA)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ba != 1 {
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	E = aD
	goto F
G:
	F = D
	goto H
I:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bd
	m.G0 = e + 16
	goto D
p:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, s, U, V, W, X, Y, t, f, u, Z, aa, ab, w, ac int32
	var g, x, i, ad, ae, af, ag, ah, j, y, ai, z, c, aj, A, B int32
	var C, D, ak, v, k, al, am, an, ao, ap, l, E, aq, F, d, ar int32
	var as, h, n, at, au, av, aw, ax, o, G, ay, H, e, az, I, J int32
	var aA, aB, K, L, p, N, O, P, Q, R, S, q, r int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8 int64
	T = m.G0
	b = T - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 11
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 43649
	U = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 191
	if U != 2 {
		goto j
	}
	V = m.G1
	t = V + 604416
k:
	if l2 != 1 {
		goto l
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto m
	}
	u = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aC
	Z = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 191
	if Z != 2 {
		goto n
	}
	w = u + 504060
o:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	g = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l3))
	a = m.M
	if g == 0 {
		goto p
	}
	x = m.Env.PyDict_SetItem(m, f, ac, g)
	a = m.M
	if -1 < x {
		goto f
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto q
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
	if af == 2 {
		goto r
	}
	Fn187(m, b+191)
	a = m.M
r:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	if ae == ah {
		goto s
	}
	j = b + 72
	y = 0
	ai = m.G0
	z = 48
	c = ai - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aj)
	Fn3039(m, c+36, c+47)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aG
	m.G0 = c + z
	aH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if 0 <= x {
		goto t
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a:
	m.G0 = b + 192
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
h:
	if v != 0 {
		r = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 112
	a5 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
i:
	if h != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = b + 152
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
v:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn189(m, b+152)
	a = m.M
	goto e
y:
	Fn189(m, b+112)
	a = m.M
	goto d
s:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aB = m.G1
	Fn167(m, aB+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aA = m.G1
	Fn167(m, aA+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
j:
	W = m.G1
	Fn446(m, b+64, W+604412, b+20)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = Y
	goto k
t:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	h = m.Env.PyObject_VectorcallDict(m, as, b+68, int32(-2147483647), f)
	a = m.M
	if h != 0 {
		goto e
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto x
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[0])))
	if av == 2 {
		goto A
	}
	Fn187(m, b+191)
	a = m.M
A:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	if au == ax {
		goto v
	}
	o = b + 152
	G = 0
	ay = m.G0
	H = 48
	e = ay - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(G)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(az)
	Fn3039(m, e+36, e+47)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aW
	m.G0 = e + H
	goto e
l:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyObject_CallOneArg(m, ak, l1)
	a = m.M
	if v != 0 {
		goto d
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto y
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	if an == 2 {
		goto B
	}
	Fn187(m, b+191)
	a = m.M
B:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	if am == ap {
		goto w
	}
	l = b + 112
	E = 0
	aq = m.G0
	F = 48
	d = aq - F
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(E)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ar)
	Fn3039(m, d+36, d+47)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aS
	m.G0 = d + F
	goto d
n:
	aa = m.G1
	ab = Fn272(m, aa+504056, b+64)
	a = m.M
	w = ab
	goto o
q:
	Fn189(m, b+32)
	a = m.M
	goto f
u:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		r = h
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		r = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = h
	goto b
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a1, e, f, ac, s, ad, a2, ae, a3, K, b, L, af, ag, ah, a4 int32
	var t, a5, ai, a6, aj, A, N, B, ak, a7, r, O, al, am, a8, an int32
	var ao, P, Q, a9, ba, bb, bc, bd, be, C, D, R, S, ap, c, u int32
	var aq, E, F, T, bf, v, bg, bh, ar, as, at, au, av, G, U, V int32
	var bi, w, bj, aw, ax, ay, az, aA, H, W, X, bk, x, bl, aB, aC int32
	var aD, aE, aF, I, Y, Z, aG, bm, y, bn, aH, aI, aJ, aK, J, aL int32
	var aa, ab, bo, z, aM, aN, aO, aP, aQ, aR, bp, g, bq, aS, br, h int32
	var bs, aT, bt, i, bu, aU, bv, j, bw, aV, bx, k, by, aW, bz, l int32
	var bA, aX, bB, n, bC, aY, bD, o, bE, aZ, bF, p, bG, a0, bH, q int32
	var bI, d int32
	var bJ int64
	a1 = m.G0
	e = a1 - 16
	m.G0 = e
	if l2 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ac = 12
	s = l2 * ac
	ad = s + -12
	a2 = base.I32_div_u_s(ad, ac)
	ae = f + a2*l4
	if uint32(ae) < uint32(f) {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = ad
	b = ae
	L = l1 + 12
g:
	if K == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(L+8)))
	ag = af + b
	if uint32(af) <= uint32(ag) {
		K = K + -12
		b = ag
		L = L + 12
		goto g
	}
f:
	ah = m.G1
	a4 = m.G0
	t = a4 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(t))) = ah + 210829
	a5 = m.G2
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(a5+ai)<<32 | base.I64_extend_i32_u(t)
	a6 = m.G1
	Fn217(m, a6+3861, t+ai, ah+534300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 16
	return
a:
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - d
	goto c
i:
	a0 = m.G1
	bH = m.G0
	q = bH - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a0 + 210882
	bI = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = a0 + 534284
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn2771(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G1
	bF = m.G0
	p = bF - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aZ + 210882
	bG = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aZ + 534284
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2771(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aY = m.G1
	bD = m.G0
	o = bD - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aY + 210882
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aY + 534284
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2771(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aX = m.G1
	bB = m.G0
	n = bB - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aX + 210882
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aX + 534284
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aW = m.G1
	bz = m.G0
	l = bz - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aW + 210882
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aW + 534284
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2771(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aV = m.G1
	bx = m.G0
	k = bx - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aV + 210882
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aV + 534284
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aU = m.G1
	bv = m.G0
	j = bv - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aU + 210882
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aU + 534284
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aT = m.G1
	bt = m.G0
	i = bt - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT + 210882
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aT + 534284
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aS = m.G1
	br = m.G0
	h = br - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aS + 210882
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aS + 534284
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aR = m.G1
	bp = m.G0
	g = bp - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR + 210882
	bq = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aR + 534284
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aQ = m.G1
	Fn217(m, aQ+201954, 35, aQ+521316)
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
		goto t
	}
	if b != 0 {
		goto u
	}
	A = 1
v:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	if uint32(f) <= uint32(b) {
		goto w
	}
	B = e + 4
	ak = 1
	a7 = m.G0
	r = a7 - 16
	m.G0 = r
	O = f + 0
	if uint32(f) <= uint32(O) {
		goto x
	}
	al = 0
	Fn257(m, al, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aj = m.Env.Malloc(m, b)
	a = m.M
	if aj == 0 {
		goto s
	}
	A = aj
	goto v
b:
	ap = S + f
	c = b - ap
	u = R + ap
	switch l4 + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	}
	if l2 == 1 {
		d = c
		goto a
	}
	J = l1 + 20
	aL = s + -12
	aa = u
	ab = c
C:
	if uint32(ab) < uint32(l4) {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	z = *(*int32)(unsafe.Add(a, uint32(J)))
	if l4 == 0 {
		goto D
	}
	base.MemoryCopy(m, aa, l3, l4)
D:
	aM = ab - l4
	if uint32(aM) < uint32(z) {
		goto i
	}
	aN = aa + l4
	if z == 0 {
		goto E
	}
	base.MemoryCopy(m, aN, bo, z)
E:
	aO = aM - z
	aP = aL + -12
	if aP == 0 {
		d = aO
		goto a
	}
	J = J + 12
	aL = aP
	aa = aN + z
	ab = aO
	goto C
d:
	if f == 0 {
		R = C
		S = D
		goto b
	}
	base.MemoryCopy(m, C+D, a3, f)
	R = C
	S = D
	goto b
w:
	if f == 0 {
		R = A
		S = N
		goto b
	}
	C = A
	D = N
	goto d
F:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = bd
	D = be
	goto d
x:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	an = 8
	ao = am << 1
	if uint32(O) < uint32(ao) {
		goto G
	}
	P = O
H:
	if uint32(P) < uint32(an) {
		goto I
	}
	Q = P
J:
	Fn259(m, r+4, am, a8, Q, ak, ak)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a9 != 1 {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	P = ao
	goto H
I:
	Q = an
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bc
	m.G0 = r + 16
	goto F
B:
	if l2 == 1 {
		d = c
		goto a
	}
	aF = s + -12
	I = l1 + 20
	Y = u
	Z = c
L:
	if uint32(Z) <= 3 {
		goto l
	}
	aG = -4
	bm = *(*int32)(unsafe.Add(a, uint32(I+aG)))
	y = *(*int32)(unsafe.Add(a, uint32(I)))
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn
	aH = Z + aG
	if uint32(aH) < uint32(y) {
		goto k
	}
	aI = Y + 4
	if y == 0 {
		goto M
	}
	base.MemoryCopy(m, aI, bm, y)
M:
	aJ = aH - y
	aK = aF + -12
	if aK == 0 {
		d = aJ
		goto a
	}
	aF = aK
	I = I + 12
	Y = aI + y
	Z = aJ
	goto L
y:
	if l2 == 1 {
		d = c
		goto a
	}
	aA = s + -12
	H = l1 + 20
	W = u
	X = c
N:
	if X == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H+-4)))
	x = *(*int32)(unsafe.Add(a, uint32(H)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bl)
	aB = X + -1
	if uint32(aB) < uint32(x) {
		goto q
	}
	aC = W + 1
	if x == 0 {
		goto O
	}
	base.MemoryCopy(m, aC, bk, x)
O:
	aD = aB - x
	aE = aA + -12
	if aE != 0 {
		aA = aE
		H = H + 12
		W = aC + x
		X = aD
		goto N
	}
	d = aD
	goto a
z:
	if l2 == 1 {
		d = c
		goto a
	}
	av = s + -12
	G = l1 + 20
	U = u
	V = c
P:
	if uint32(V) <= 1 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G+-4)))
	w = *(*int32)(unsafe.Add(a, uint32(G)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(bj)
	aw = V + -2
	if uint32(aw) < uint32(w) {
		goto o
	}
	ax = U + 2
	if w == 0 {
		goto Q
	}
	base.MemoryCopy(m, ax, bi, w)
Q:
	ay = aw - w
	az = av + -12
	if az != 0 {
		av = az
		G = G + 12
		U = ax + w
		V = ay
		goto P
	}
	d = ay
	goto a
A:
	if l2 == 1 {
		d = c
		goto a
	}
	aq = s + -12
	E = l1 + 20
	F = u
	T = c
R:
	if uint32(T) <= 2 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E+-4)))
	v = *(*int32)(unsafe.Add(a, uint32(E)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(bg)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bh)
	ar = T + -3
	if uint32(ar) < uint32(v) {
		goto m
	}
	as = F + 3
	if v == 0 {
		goto S
	}
	base.MemoryCopy(m, as, bf, v)
S:
	at = ar - v
	au = aq + -12
	if au != 0 {
		aq = au
		E = E + 12
		F = as + v
		T = at
		goto R
	}
	d = at
	goto a
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, t, V, W, X, w, Y, Z, g, j, aa, ab, ac, ad, ae int32
	var k, x, af, y, c, ag, i, f, l, ah, ai, aj, ak, al, n, z int32
	var am, A, d, an, ao, o, ap, B, C, D, aq, ar, as, u, at, au int32
	var av, E, aw, h, p, ax, ay, az, aA, aB, q, F, aC, G, e, aD int32
	var aE, r, aF, aG, H, I, J, K, L, N, v, O, P, s, aH, Q int32
	var R, aI, S, T int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk int64
	U = m.G0
	b = U - 288
	m.G0 = b
	t = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = aJ
	V = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 287
	if V != 2 {
		goto i
	}
	w = t + 503500
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	g = m.Env.PyObject_GetAttr(m, Y, Z)
	a = m.M
	if g != 0 {
		goto k
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto l
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	if ac == 2 {
		goto m
	}
	Fn187(m, b+287)
	a = m.M
m:
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	if ab == ae {
		goto n
	}
	k = b + 136
	x = 0
	af = m.G0
	y = 48
	c = af - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ag)
	Fn3039(m, c+36, c+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aN
	m.G0 = c + y
o:
	ao = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	o = b + 136
	a0 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn437(m, b+200)
	a = m.M
a:
	m.G0 = b + 288
	return
i:
	W = m.G1
	X = Fn272(m, W+503496, b+200)
	a = m.M
	w = X
	goto j
e:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if f == 0 {
		goto p
	}
	Fn602(m, b+48, f)
	a = m.M
	D = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aq != D {
		goto q
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ar)
b:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N == 0 {
		goto h
	}
	goto a
r:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ap = m.G1
	Fn167(m, ap+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn189(m, b+136)
	a = m.M
	goto o
k:
	i = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l2))
	a = m.M
	if i == 0 {
		goto s
	}
	f = m.Env.PyObject_CallOneArg(m, g, i)
	a = m.M
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		goto e
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto t
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	if aj == 2 {
		goto u
	}
	Fn187(m, b+287)
	a = m.M
u:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[1])))
	if ai == al {
		goto r
	}
	n = b + 208
	z = 0
	am = m.G0
	A = 48
	d = am - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(z)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(an)
	Fn3039(m, d+36, d+47)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aR
	m.G0 = d + A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
v:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
t:
	Fn189(m, b+168)
	a = m.M
	goto v
h:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
c:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto a
	}
	goto h
w:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn437(m, b+8)
	a = m.M
	aI = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aI)
	goto c
d:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(s)
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
x:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		s = v
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		s = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = v
	goto d
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if as != 0 {
		s = D
		goto d
	}
	u = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = a8
	at = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 287
	if at != 2 {
		goto y
	}
	E = u + 503516
z:
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	h = m.Env.PyObject_CallOneArg(m, g, aw)
	a = m.M
	if h != 0 {
		goto A
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto B
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	if az == 2 {
		goto C
	}
	Fn187(m, b+287)
	a = m.M
C:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	if ay == aB {
		goto w
	}
	q = b + 248
	F = 0
	aC = m.G0
	G = 48
	e = aC - G
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(F)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aD)
	Fn3039(m, e+36, e+47)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = bc
	m.G0 = e + G
D:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aE)
	r = b + 248
	bd = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	goto b
y:
	au = m.G1
	av = Fn272(m, au+503512, b+200)
	a = m.M
	E = av
	goto z
A:
	Fn602(m, b+88, h)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aF != 1 {
		goto x
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aG)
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
B:
	Fn189(m, b+248)
	a = m.M
	goto D
}
func Fn473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, s, T, U, V, w, t, W, h, i, X, Y, Z, aa, ab int32
	var j, x, ac, y, c, ad, ae, k, af, ag, u, ah, ai, aj, ak, z int32
	var al, f, l, am, an, ao, ap, aq, n, A, ar, B, d, as, at, o int32
	var au, av, v, aw, ax, ay, az, C, aA, g, p, aB, aC, aD, aE, aF int32
	var q, D, aG, E, e, aH, aI, r, aJ, aK, F, G, H, I, J, K int32
	var aL, aM, L, N, O, P, Q, R int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp int64
	S = m.G0
	b = S - 272
	m.G0 = b
	s = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	T = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 271
	if T != 2 {
		goto g
	}
	w = s + 503868
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	h = m.Env.PyObject_GetAttr(m, t, W)
	a = m.M
	if h != 0 {
		goto i
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto j
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	if Z == 2 {
		goto k
	}
	Fn187(m, b+271)
	a = m.M
k:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[1])))
	if Y == ab {
		goto l
	}
	j = b + 136
	x = 0
	ac = m.G0
	y = 48
	c = ac - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ad)
	Fn3039(m, c+36, c+47)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aR
	m.G0 = c + y
m:
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ae)
	k = b + 136
	aS = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
a:
	m.G0 = b + 272
	return
g:
	U = m.G1
	V = Fn272(m, U+503864, b+212)
	a = m.M
	w = V
	goto h
n:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn193(m, l)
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
i:
	Fn814(m, b+8, h)
	a = m.M
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if af != 1 {
		goto p
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ag)
b:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K == 0 {
		goto d
	}
	goto a
j:
	Fn189(m, b+136)
	a = m.M
	goto m
d:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aw)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ah)
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aM)
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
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
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	goto d
p:
	u = m.G1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	a0 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	ai = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 271
	if ai != 2 {
		goto r
	}
	z = u + 503900
s:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	f = m.Env.PyObject_GetAttr(m, t, al)
	a = m.M
	if f != 0 {
		goto t
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto u
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	if ao == 2 {
		goto v
	}
	Fn187(m, b+271)
	a = m.M
v:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	if an == aq {
		goto o
	}
	n = b + 176
	A = 0
	ar = m.G0
	B = 48
	d = ar - B
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(A)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(as)
	Fn3039(m, d+36, d+47)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = a4
	m.G0 = d + B
w:
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(at)
	o = b + 176
	a5 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	goto b
r:
	aj = m.G1
	ak = Fn272(m, aj+503896, b+212)
	a = m.M
	z = ak
	goto s
t:
	Fn812(m, b+48, f)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if au != 1 {
		goto x
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(av)
c:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
u:
	Fn189(m, b+176)
	a = m.M
	goto w
x:
	v = m.G1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	bd = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 271
	if ax != 2 {
		goto y
	}
	C = v + 503884
z:
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	g = m.Env.PyObject_GetAttr(m, t, aA)
	a = m.M
	if g != 0 {
		goto A
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto B
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	if aD == 2 {
		goto C
	}
	Fn187(m, b+271)
	a = m.M
C:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	if aC == aF {
		goto n
	}
	q = b + 232
	D = 0
	aG = m.G0
	E = 48
	e = aG - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(D)
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aH)
	Fn3039(m, e+36, e+47)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = bh
	m.G0 = e + E
D:
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aI)
	r = b + 232
	bi = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	goto c
y:
	ay = m.G1
	az = Fn272(m, ay+503880, b+212)
	a = m.M
	C = az
	goto z
A:
	Fn812(m, b+88, g)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aJ != 1 {
		goto q
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aK)
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
B:
	Fn189(m, b+232)
	a = m.M
	goto D
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, d, y, ak, al, am, z, e, n, an, ao int32
	var ap, A, B, C, aq, D, ar, as, E, f, o, at, au, av, F, p int32
	var j, G, aw, ax, ay, H, g, q, az, aA, aB, I, J, K, aC, L int32
	var aD, aE, N, h, r, aF, aG, aH, O, s, k, aI, aJ, P, Q, aK int32
	var R, S, T, aL, U, aM, aN, aO, u, aP, t, aQ, c, v, V, aR int32
	var W, w, aS, aT, aU, aV, aW, l, aX, aY, aZ, X, a0, a1, Y, a2 int32
	var Z, a3, a4, a5, a6, a7, i, x, aa, a8, a9, ba, ab, ac int32
	var ad, ae, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq int64
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if ag == 3 {
		goto j
	}
	ah = Fn612(m, l1)
	a = m.M
	d = ah
k:
	y = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))))
	if al != 3 {
		goto l
	}
	A = y + 514092
m:
	B = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == C {
		goto e
	}
	aq = m.Env.PyType_IsSubtype(m, B, C)
	a = m.M
	if aq != 0 {
		goto e
	}
	D = m.G1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[20]))))
	if ar != 3 {
		goto n
	}
	F = D + 514092
o:
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = j + 1
	if j == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b:
	G = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[21]))))
	if ax != 3 {
		goto p
	}
	I = G + 512492
q:
	J = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == K {
		goto f
	}
	aC = m.Env.PyType_IsSubtype(m, J, K)
	a = m.M
	if aC != 0 {
		goto f
	}
	L = m.G1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[21]))))
	if aD != 3 {
		goto r
	}
	O = L + 512492
s:
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = k + 1
	if k == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c:
	aI = m.G34
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)))
	if P == Q {
		goto g
	}
	aK = m.Env.PyType_IsSubtype(m, P, Q)
	a = m.M
	if aK != 0 {
		goto g
	}
	R = m.G2
	ad = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(R+59)<<(uint(ad)%64) | base.I64_extend_i32_u(l1)
	S = 8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(R+S)<<(uint(ad)%64) | base.I64_extend_i32_u(b)
	T = b + S
	aL = m.G1
	U = b + 40
	Fn748(m, T, aL+3367, U)
	a = m.M
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	Fn749(m, T, U)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
a:
	m.G0 = b + 80
	return
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a7 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x == 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa == 0 {
		goto u
	}
	m.T0[aa].(func(*base.Module, int32))(m, x)
	a = m.M
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a8 == 0 {
		goto a
	}
	m.Env.Free(m, x)
	a = m.M
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	goto a
w:
	a6 = m.G1
	Fn225(m, b+48, a6+40724, 26)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a5 = m.G1
	Fn225(m, b+48, a5+40724, 26)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a4 = m.G1
	Fn225(m, b+48, a4+40750, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a3 = m.G1
	Fn225(m, b+48, a3+40750, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = m.G1
	Fn217(m, Z+211140, 81, Z+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ai != 1 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aj != 0 {
		goto h
	}
	d = l1 + 24
	goto k
l:
	am = m.G0
	z = 16
	e = am - z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n + 514796
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n + 67804
	an = m.G2
	Fn196(m, b+40, n+514052, an+20, n+40750, 36, e+4)
	a = m.M
	m.G0 = e + z
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao != 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = ap
	goto m
g:
	a1 = m.G2
	Y = 8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(a1+Y)<<32 | base.I64_extend_i32_u(b)
	a2 = m.G1
	Fn748(m, l0+Y, a2+28100, b+40)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto d
f:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY + 36
	aZ = m.G2
	X = 8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aZ+60)<<32 | base.I64_extend_i32_u(b+X)
	a0 = m.G1
	Fn748(m, l0+X, a0+3861, b+40)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto d
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if aM != 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn523(m, b+40, aN+36)
	a = m.M
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+156)))
	if aO != 0 {
		goto A
	}
	Fn418(m, b+40)
	a = m.M
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
n:
	as = m.G0
	E = 16
	f = as - E
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o + 514796
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o + 67804
	at = m.G2
	Fn196(m, b+40, o+514052, at+20, o+40750, 36, f+4)
	a = m.M
	m.G0 = f + E
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au != 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = av
	goto o
p:
	ay = m.G0
	H = 16
	g = ay - H
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q + 512864
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q + 67804
	az = m.G2
	Fn196(m, b+40, q+512452, az+19, q+40724, 26, g+4)
	a = m.M
	m.G0 = g + H
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA != 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = aB
	goto q
r:
	aE = m.G0
	N = 16
	h = aE - N
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r + 512864
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r + 67804
	aF = m.G2
	Fn196(m, b+40, r+512452, aF+19, r+40724, 26, h+4)
	a = m.M
	m.G0 = h + N
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = aH
	goto s
A:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	aP = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if u != aP {
		goto i
	}
	t = l4 + 144
	aQ = m.G0
	c = aQ - 16
	m.G0 = c
	v = 4
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	W = V << 1
	if uint32(v) < uint32(W) {
		goto C
	}
	w = v
D:
	Fn259(m, c+v, V, aR, w, 4, 36)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS != 1 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, aT, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4)+152)) = u + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	l = aW + u*36
	bj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bm
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aX
	goto B
C:
	w = W
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aV
	m.G0 = c + 16
	goto i
t:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	if !(0 < ba) {
		Fn224(m, i)
		a = m.M
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, aS, b, aT, S, aU, j, aV, C, aW, T, U, aX, aY, aZ, a0 int32
	var k, a1, D, a2, V, W, a3, a4, a5, a6, a7, a8, l, a9, E, ba int32
	var X, Y, bb, bc, bd, n, be, bf, bg, f, bh, bi, bj, bk, Z, bl int32
	var aa, ab, bm, g, o, p, ac, bn, e, q, F, ad, ae, bo, af, ag int32
	var ah, ai, aj, ak, bp, bq, al, G, am, br, an, ao, ap, aq, bs, r int32
	var H, ar, bt, bu, as, bv, s, at, h, t, I, au, av, bw, aw, ax int32
	var ay, az, aA, aB, bx, by, aC, J, aD, bz, aE, aF, aG, aH, bA, u int32
	var K, aI, bB, bC, aJ, bD, L, aK, bE, v, aL, i, w, c, d, aM int32
	var aN, aO, bF, bG int32
	var N, x, aP, O, y, P, aQ, Q, z, aR, R, A int64
	B = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	aT = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	if l2 == B {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if S != 45 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	Fn3827(m, b+40, b, 0)
	a = m.M
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(a7) <= uint32(a6) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 13
	a8 = m.G0
	l = a8 - 16
	m.G0 = l
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = ba + 1
	if uint32(E) < uint32(X) {
		goto h
	}
	Y = X
i:
	Fn3824(m, l+8, a9, E, Y)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = Fn3822(m, b+28, bb, bc)
	a = m.M
	m.G0 = l + 16
	n = Fn3825(m, bd, b)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch be + 1 {
	case 0:
		goto j
	default:
		g = n
	case 4:
		goto k
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
l:
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if bF == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.Env.Free(m, bG)
	a = m.M
m:
	m.G0 = b + 80
	return
n:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch ab {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		aM = o
		aN = aa
		aO = p
		goto t
	}
	ac = b + 40
	bn = Fn820(m, base.F64_reinterpret_i64(base.I64_extend_i32_u(o)<<32|base.I64_extend_i32_u(p)), ac)
	a = m.M
	e = bn - ac
	if e != 0 {
		goto u
	}
	c = e
	d = 1
a:
	aM = c
	aN = c
	aO = d
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = a2 + 1
	if uint32(D) < uint32(V) {
		goto v
	}
	W = V
w:
	Fn3824(m, k+8, a1, D, W)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a5 = Fn3822(m, b+40, a3, a4)
	a = m.M
	m.G0 = k + 16
	g = a5
	goto b
f:
	if uint32((S+-48)&255) < 10 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 13
	aU = m.G0
	j = aU - 16
	m.G0 = j
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = aW + 1
	if uint32(C) < uint32(T) {
		goto y
	}
	U = T
z:
	Fn3824(m, j+8, aV, C, U)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aZ = Fn3822(m, b+28, aX, aY)
	a = m.M
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	goto d
x:
	Fn3827(m, b+40, b, 1)
	a = m.M
	goto d
y:
	U = C
	goto z
v:
	W = D
	goto w
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab != -1 {
		goto q
	}
	bm = Fn3825(m, aa, b)
	a = m.M
	g = bm
	goto b
h:
	Y = E
	goto i
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bh {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
c:
	m.Env.Free(m, f)
	a = m.M
	g = n
	goto b
k:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bf == 0 {
		g = n
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.Env.Free(m, bg)
	a = m.M
	g = n
	goto b
B:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bk != 3 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.T0[bl].(func(*base.Module, int32))(m, Z)
	a = m.M
	goto c
A:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bi == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.Env.Free(m, bj)
	a = m.M
	m.Env.Free(m, f)
	a = m.M
	g = n
	goto b
s:
	P = base.I64_extend_i32_u(o) << 32
	aQ = P >> 63
	Q = P | base.I64_extend_i32_u(p) ^ aQ - aQ
	if uint64(Q) < 10000 {
		J = 20
		A = Q
		goto C
	}
	I = 20
	z = Q
D:
	au = b + 40 + I
	av = -4
	bw = m.G1
	aw = bw + 489720
	aR = 10000
	R = base.I64_div_u_s(z, aR)
	ax = base.I32_wrap_i64(z - R*aR)
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(ax&ay, az)
	aB = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aw+aA<<(uint(aB)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(au+av))) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aw+(ax-aA*az)&ay<<(uint(aB)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(au+-2))) = uint16(by)
	aC = I + av
	if 99999999 < uint64(z) {
		I = aC
		z = R
		goto D
	}
	J = aC
	A = R
C:
	if 99 < uint64(A) {
		goto E
	}
	u = base.I32_wrap_i64(A)
	K = J
F:
	if uint32(u) < 10 {
		goto G
	}
	aI = K + -2
	bB = m.G1
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB+489720+u<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+40+aI))) = uint16(bC)
	L = aI
H:
	if -1 < P {
		v = L
		goto I
	}
	aK = L + -1
	bE = 45
	*(*uint8)(unsafe.Add(a, uint32(b+40+aK))) = uint8(bE)
	v = aK
I:
	aL = 20
	i = aL - v
	if v == aL {
		c = i
		d = 1
		goto a
	}
	w = m.Env.Malloc(m, i)
	a = m.M
	if w == 0 {
		goto n
	}
	if i == 0 {
		c = i
		d = w
		goto a
	}
	base.MemoryCopy(m, w, b+40+v, i)
	c = i
	d = w
	goto a
r:
	N = base.I64_extend_i32_u(o)<<32 | base.I64_extend_i32_u(p)
	if uint64(N) < 10000 {
		G = 20
		y = N
		goto J
	}
	F = 20
	x = N
K:
	ad = b + 40 + F
	ae = -4
	bo = m.G1
	af = bo + 489720
	aP = 10000
	O = base.I64_div_u_s(x, aP)
	ag = base.I32_wrap_i64(x - O*aP)
	ah = 65535
	ai = 100
	aj = base.I32_div_u_s(ag&ah, ai)
	ak = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(af+aj<<(uint(ak)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(ad+ae))) = uint16(bp)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(af+(ag-aj*ai)&ah<<(uint(ak)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(ad+-2))) = uint16(bq)
	al = F + ae
	if 99999999 < uint64(x) {
		F = al
		x = O
		goto K
	}
	G = al
	y = O
J:
	if 99 < uint64(y) {
		goto L
	}
	r = base.I32_wrap_i64(y)
	H = G
M:
	if uint32(r) < 10 {
		goto N
	}
	ar = H + -2
	bt = m.G1
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt+489720+r<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+40+ar))) = uint16(bu)
	s = ar
O:
	at = 20
	h = at - s
	if s == at {
		c = h
		d = 1
		goto a
	}
	t = m.Env.Malloc(m, h)
	a = m.M
	if t == 0 {
		goto o
	}
	if h == 0 {
		c = h
		d = t
		goto a
	}
	base.MemoryCopy(m, t, b+40+s, h)
	c = h
	d = t
	goto a
u:
	q = m.Env.Malloc(m, e)
	a = m.M
	if q == 0 {
		goto p
	}
	if e == 0 {
		c = e
		d = q
		goto a
	}
	base.MemoryCopy(m, q, b+40, e)
	c = e
	d = q
	goto a
L:
	am = G + -2
	br = m.G1
	an = base.I32_wrap_i64(y)
	ao = 65535
	ap = 100
	aq = base.I32_div_u_s(an&ao, ap)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+489720+(an-aq*ap)&ao<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+40+am))) = uint16(bs)
	r = aq
	H = am
	goto M
N:
	as = H + -1
	bv = r | 48
	*(*uint8)(unsafe.Add(a, uint32(b+40+as))) = uint8(bv)
	s = as
	goto O
E:
	aD = J + -2
	bz = m.G1
	aE = base.I32_wrap_i64(A)
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz+489720+(aE-aH*aG)&aF<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+40+aD))) = uint16(bA)
	u = aH
	K = aD
	goto F
G:
	aJ = K + -1
	bD = u | 48
	*(*uint8)(unsafe.Add(a, uint32(b+40+aJ))) = uint8(bD)
	L = aJ
	goto H
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, aE, b, aF, aG, s, k, aH, g, t, N, O, aI, P, Q, u int32
	var v, aJ, aK, aL, aM, aN, w, aO, aP, aQ, aR, aS, x, aT, aU, aV int32
	var e, R, f, S, aW, y, T, U, V, c, j, aX, z, aY, aZ, a0 int32
	var A, B, a1, C, l, W, a2, h, a3, a4, D, X, n, Y, Z, a5 int32
	var a6, a7, aa, E, F, G, ab, i, a8, H, a9, I, ba, bb, bc, bd int32
	var be, bf, ac, ad, bg, bh, bi, ae, bj, af, bk, bl, ag, bm, bn, o int32
	var p, ah, ai, aj, ak, al, am, an, ao, J, ap, aq, q, r, ar, as int32
	var at, au, av, aw, ax, ay, az, K, bo, d, aA, aB, bp int32
	var bq, br, bs, bt, bu, L, bv, bw, aC int64
	aD = 0
	aE = m.G0
	b = aE - 112
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(aD)
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG != s {
		w = s
		goto h
	}
	k = 1
	aH = m.G0
	g = aH - 16
	m.G0 = g
	t = k + s
	if uint32(k) <= uint32(t) {
		goto n
	}
	N = 0
	Fn257(m, N, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aP = 123
	*(*uint8)(unsafe.Add(a, uint32(aO+w))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[22]))))
	if aR == 3 {
		goto o
	}
	Fn402(m)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = m.Env.PyDict_Next(m, aT, b+8|4, b+64, b+24)
	a = m.M
	if aU == x {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	Fn451(m, b+24, b+20, l2)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aW != 1 {
		goto s
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn623(m, l0, b+64)
	a = m.M
b:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
c:
	m.G0 = b + 112
	return
t:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = aN
	goto h
n:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	P = 8
	Q = O << 1
	if uint32(t) < uint32(Q) {
		goto u
	}
	u = t
v:
	if uint32(u) < uint32(P) {
		goto w
	}
	v = u
x:
	Fn259(m, g+4, O, aI, v, k, k)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aJ != 1 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	u = Q
	goto v
w:
	v = P
	goto x
y:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aM
	m.G0 = g + 16
	goto t
z:
	K = m.G1
	bo = m.G0
	d = bo - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	aA = m.G2
	aC = 32
	aB = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aA+28)<<(uint(aC)%64) | base.I64_extend_i32_u(d+aB)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aA+aB)<<(uint(aC)%64) | base.I64_extend_i32_u(d)
	bp = m.G1
	Fn217(m, bp+3518, d+16, K+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	az = m.G1
	Fn217(m, az+211140, 81, az+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
B:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ae
	r = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = af
	if r == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if q == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bh != 1 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bj
	af = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bi
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[23])))
	ag = bl + 8
	Fn834(m, b+24, b, b+20, ag, b+96, ag, l2)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bm == -1 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn
	bw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	o = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ae
	p = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = af
	if p == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if o == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V&1 != 0 {
		goto A
	}
	if V&65280 == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = c + 12
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if aY != 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aZ
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 != i {
		I = i
		goto D
	}
	H = 1
	Fn255(m, c, i, H, H, H)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = a9
D:
	ba = 255
	*(*uint8)(unsafe.Add(a, uint32(b+96))) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = 125
	*(*uint8)(unsafe.Add(a, uint32(bb+I))) = uint8(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bd == 255 {
		goto m
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	bf = Fn753(m, b+8, b+24)
	a = m.M
	if bf != 0 {
		goto z
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L&255 != 3 {
		goto E
	}
	ad = base.I32_wrap_i64(int64(uint64(L) >> 32))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.T0[bg].(func(*base.Module, int32))(m, ad)
	a = m.M
E:
	if ac != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bv
		*(*int32)(unsafe.Add(a, uint32(l0))) = ac
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 != A {
		C = A
		goto F
	}
	B = 1
	Fn255(m, c, A, B, B, B)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = a1
F:
	l = C + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = 10
	*(*uint8)(unsafe.Add(a, uint32(W+C))) = uint8(a2)
	if z == 0 {
		i = l
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h == 0 {
		i = l
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = a4
	X = z
	n = l
	Y = W
G:
	if uint32(h) <= uint32(D-n) {
		aa = D
		E = n
		F = Y
		goto H
	}
	Z = 1
	Fn255(m, c, n, h, Z, Z)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = a6
	E = a7
	F = a5
H:
	if h == 0 {
		goto I
	}
	base.MemoryCopy(m, F+E, a3, h)
I:
	G = E + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ab = X + -1
	if ab != 0 {
		D = aa
		X = ab
		n = G
		Y = F
		goto G
	}
	i = G
	goto g
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, aD, b, aE, aF, t, k, aG, f, u, N, O, aH, P, Q, v int32
	var w, aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ, aR, l, R, e, aS int32
	var y, S, T, U, c, j, aT, z, aU, aV, aW, A, B, aX, C, n int32
	var V, aY, h, aZ, a0, D, W, o, X, Y, a1, a2, a3, Z, E, F int32
	var G, aa, i, a4, H, a5, I, a6, a7, a8, a9, ba, bb, ab, ac, bc int32
	var g, bd, be, bf, ad, bg, ae, bh, bi, af, bj, bk, p, q, ag, ah int32
	var ai, aj, ak, al, am, an, r, s, ao, ap, aq, ar, as, at, au, av int32
	var aw, J, bl, d, ax, ay, bm, K, az, aA int32
	var bn, bo, bp, bq, L, br, bs, bt, bu, bv, bw, aB int64
	aC = 0
	aD = m.G0
	b = aD - 160
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(aC)
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aE + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF != t {
		x = t
		goto i
	}
	k = 1
	aG = m.G0
	f = aG - 16
	m.G0 = f
	u = k + t
	if uint32(k) <= uint32(u) {
		goto n
	}
	N = 0
	Fn257(m, N, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = 123
	*(*uint8)(unsafe.Add(a, uint32(aN+x))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aP = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[22]))))
	if aQ == 3 {
		goto o
	}
	Fn402(m)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	l = b + 36
d:
	Fn468(m, b+24, b+8)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 2 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R&1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aS = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	bo = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bq
	Fn623(m, l0, b+72)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b:
	m.G0 = b + 160
	return
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aM
	goto i
n:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	P = 8
	Q = O << 1
	if uint32(u) < uint32(Q) {
		goto s
	}
	v = u
t:
	if uint32(v) < uint32(P) {
		goto u
	}
	w = v
v:
	Fn259(m, f+4, O, aH, w, k, k)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aI != 1 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	v = Q
	goto t
u:
	w = P
	goto v
w:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aL
	m.G0 = f + 16
	goto r
x:
	J = m.G1
	bl = m.G0
	d = bl - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 159
	ax = m.G2
	aB = 32
	ay = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(ax+28)<<(uint(aB)%64) | base.I64_extend_i32_u(d+ay)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ax+ay)<<(uint(aB)%64) | base.I64_extend_i32_u(d)
	bm = m.G1
	Fn217(m, bm+3518, d+16, J+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aw = m.G1
	Fn217(m, aw+211140, 81, aw+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	Fn451(m, b+72, b+68, l2)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd != 1 {
		goto z
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn623(m, l0, b+112)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U&1 != 0 {
		goto y
	}
	if U&65280 == 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = c + 12
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if aU != 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aV
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != i {
		I = i
		goto B
	}
	H = 1
	Fn255(m, c, i, H, H, H)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = a5
B:
	a6 = 255
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = 125
	*(*uint8)(unsafe.Add(a, uint32(a7+I))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if a9 == 255 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 112
	bb = Fn753(m, b+8, b+72)
	a = m.M
	if bb != 0 {
		goto x
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+116))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L&255 != 3 {
		goto C
	}
	ac = base.I32_wrap_i64(int64(uint64(L) >> 32))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m.T0[bc].(func(*base.Module, int32))(m, ac)
	a = m.M
C:
	if ab != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = br
		*(*int32)(unsafe.Add(a, uint32(l0))) = ab
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
A:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW != A {
		C = A
		goto D
	}
	B = 1
	Fn255(m, c, A, B, B, B)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aX
D:
	n = C + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = 10
	*(*uint8)(unsafe.Add(a, uint32(V+C))) = uint8(aY)
	if z == 0 {
		i = n
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h == 0 {
		i = n
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = a0
	W = z
	o = n
	X = V
E:
	if uint32(h) <= uint32(D-o) {
		Z = D
		E = o
		F = X
		goto F
	}
	Y = 1
	Fn255(m, c, o, h, Y, Y)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = a2
	E = a3
	F = a1
F:
	if h == 0 {
		goto G
	}
	base.MemoryCopy(m, F+E, aZ, h)
G:
	G = E + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	aa = W + -1
	if aa != 0 {
		D = Z
		W = aa
		o = G
		X = F
		goto E
	}
	i = G
	goto f
a:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
H:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ad
	s = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ae
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	if r == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
z:
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be != 1 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bg
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bf
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
	af = bi + 8
	Fn834(m, b+72, b, b+68, af, b+144, af, l2)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj == -1 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bk
	bw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	p = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ae
	if q == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if p == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
}
func Fn843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, aC, aD, r, aE, s, aF, aG, t, aH, u, v, aI, h int32
	var w, x, y, z, A, B, aJ, C, aK, j, D, aL, E, F, aM, aN int32
	var aO, G, aP, H, aQ, I, aR, J, aS, K, aT, L, aU, N, aV, aW int32
	var O, aX, aY, P, aZ, Q, R, a0, k, S, a1, T, U, V, a2, a3 int32
	var W, a4, a5, X, Y, Z, a6, l, aa, a7, ab, ac, n, ad, ae, a8 int32
	var a9, ba, af, bb, ag, bc, o, ah, bd, ai, aj, ak, be, i, al, am int32
	var an, ao, ap, aq, bf, ar, bg, p, as, bh, at, au, bi, bj, av, aw int32
	var bk, q, ax, bl, ay, az, f, bm, g, aA, aB, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0
f:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aC {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 29, 30, 31, 32, 34, 42, 44, 46:
		c = 0
		goto a
	case 6, 22, 36:
		f = 4
		goto b
	case 18, 19, 20, 21:
		goto k
	case 23:
		goto l
	case 24:
		goto m
	case 25:
		goto n
	case 26:
		goto o
	case 27:
		goto p
	case 28:
		goto q
	case 33:
		goto r
	case 35:
		goto s
	case 37:
		goto t
	case 38:
		goto u
	case 39:
		goto v
	case 40:
		goto w
	case 41:
		goto x
	case 43:
		goto y
	case 45:
		goto z
	case 47:
		goto A
	case 48:
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aD, e)
	a = m.M
	if r != 0 {
		c = r
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = Fn843(m, aE+8, l1)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = aF
d:
	aA = 0
	if g == aA {
		c = aA
		goto a
	}
	aB = g
C:
	b = aB + 8
	goto f
a:
	return c
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b+f)))
	aB = bm
	goto C
B:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = m.T0[d].(func(*base.Module, int32, int32) int32)(m, bj, e)
	a = m.M
	if av != 0 {
		c = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw != 0 {
		goto D
	}
	return 0
c:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = bi
	goto d
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = be + 16
	al = ak * 36
F:
	am = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if am == 0 {
		goto G
	}
	an = Fn843(m, am+8, l1)
	a = m.M
	if an != 0 {
		c = an
		goto a
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao == 0 {
		goto H
	}
	ap = m.T0[d].(func(*base.Module, int32, int32) int32)(m, ao, e)
	a = m.M
	if ap != 0 {
		c = ap
		goto a
	}
H:
	aq = al + -36
	if aq != 0 {
		i = i + 36
		al = aq
		goto F
	}
E:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bf == -1 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	p = bg + 12
	as = ar * 36
I:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	at = Fn843(m, bh+8, l1)
	a = m.M
	if at != 0 {
		c = at
		goto a
	}
	au = as + -36
	if au != 0 {
		p = p + 36
		as = au
		goto I
	}
	goto c
z:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag != 0 {
		goto J
	}
	return 0
y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = m.T0[d].(func(*base.Module, int32, int32) int32)(m, ba, e)
	a = m.M
	if af != 0 {
		c = af
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = bb
	goto d
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = a9
	goto d
w:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == ad {
		c = ad
		goto a
	}
	a8 = m.T0[d].(func(*base.Module, int32, int32) int32)(m, ae, e)
	a = m.M
	return a8
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a2 != 2 {
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = m.T0[d].(func(*base.Module, int32, int32) int32)(m, a3, e)
	a = m.M
	if W != 0 {
		c = W
		goto a
	}
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	X = Fn844(m, a4, a5, d, e)
	a = m.M
	if X != 0 {
		c = X
		goto a
	}
	Y = b + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z != 0 {
		goto L
	}
	n = 0
e:
	return n
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		goto M
	}
	return 0
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = Fn843(m, aZ+8, l1)
	a = m.M
	if Q != 0 {
		c = Q
		goto a
	}
	f = 20
	goto b
s:
	O = 12
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aX == 0 {
		f = O
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aY, e)
	a = m.M
	if P == 0 {
		f = O
		goto b
	}
	c = P
	goto a
r:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aV, e)
	a = m.M
	return aW
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aU, e)
	a = m.M
	if N != 0 {
		c = N
		goto a
	}
	f = 32
	goto b
p:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aT, e)
	a = m.M
	if L != 0 {
		c = L
		goto a
	}
	f = 20
	goto b
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = Fn843(m, aS+8, l1)
	a = m.M
	if K != 0 {
		c = K
		goto a
	}
	f = 20
	goto b
n:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = Fn843(m, aR+8, l1)
	a = m.M
	if J != 0 {
		c = J
		goto a
	}
	f = 20
	goto b
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = Fn843(m, aQ+8, l1)
	a = m.M
	if I != 0 {
		c = I
		goto a
	}
	f = 20
	goto b
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = Fn843(m, aP+8, l1)
	a = m.M
	if H != 0 {
		c = H
		goto a
	}
	f = 20
	goto b
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aO, e)
	a = m.M
	if G != 0 {
		c = G
		goto a
	}
	f = 8
	goto b
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aM, e)
	a = m.M
	return aN
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = aI + 16
	w = v * 36
O:
	x = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if x == 0 {
		goto P
	}
	y = Fn843(m, x+8, l1)
	a = m.M
	if y != 0 {
		c = y
		goto a
	}
P:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == 0 {
		goto Q
	}
	A = m.T0[d].(func(*base.Module, int32, int32) int32)(m, z, e)
	a = m.M
	if A != 0 {
		c = A
		goto a
	}
Q:
	B = w + -36
	if B != 0 {
		h = h + 36
		w = B
		goto O
	}
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = aK + 12
	D = C * 36
R:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	E = Fn843(m, aL+8, l1)
	a = m.M
	if E != 0 {
		c = E
		goto a
	}
	F = D + -36
	if F == 0 {
		goto c
	}
	j = j + 36
	D = F
	goto R
g:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn843(m, aG+8, l1)
	a = m.M
	if t != 0 {
		c = t
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aH, e)
	a = m.M
	if u != 0 {
		c = u
		goto a
	}
	f = 36
	goto b
k:
	f = 16
	goto b
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = a0
	S = R << 2
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	T = Fn843(m, a1+8, l1)
	a = m.M
	if T != 0 {
		c = T
		goto a
	}
	U = S + -4
	if U != 0 {
		k = k + 4
		S = U
		goto S
	}
	return 0
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = a6
	aa = Z << 2
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = Fn843(m, a7+8, l1)
	a = m.M
	if ab != 0 {
		goto U
	}
	ac = aa + -4
	if ac != 0 {
		l = l + 4
		aa = ac
		goto T
	}
	n = 0
	goto e
U:
	n = ab
	goto e
J:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = bc
	ah = ag << 2
V:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = Fn843(m, bd+8, l1)
	a = m.M
	if ai != 0 {
		c = ai
		goto a
	}
	aj = ah + -4
	if aj != 0 {
		o = o + 4
		ah = aj
		goto V
	}
	return 0
D:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = bk
	ax = aw << 2
W:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = Fn843(m, bl+8, l1)
	a = m.M
	if ay != 0 {
		c = ay
		goto a
	}
	az = ax + -4
	if az != 0 {
		q = q + 4
		ax = az
		goto W
	}
	return 0
}
func Fn845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, d, h, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = g
	d = c << 2
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn843(m, h+8, l1)
	a = m.M
	if e != 0 {
		goto b
	}
	f = d + -4
	if f != 0 {
		b = b + 4
		d = f
		goto a
	}
	return 0
b:
	return e
}
func Fn885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, d, j, f, y, z, A, B, C, D, E, F, k, G int32
	var H, I, J, l, n, o, g, K, L, N, O, P, Q, R, S, e int32
	var p, q, T, U, V, r, W, X, Y, Z, s, t, h, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, u, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, i, aL, v, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var bb, bc int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, x+64758, 15)
	a = m.M
	if y == 0 {
		goto g
	}
	c = 1
a:
	m.G0 = b + 48
	return c
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if z&128 != 0 {
		goto h
	}
	A = m.G1
	B = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75093, 3)
	a = m.M
	if B == 0 {
		goto i
	}
	c = 1
	goto a
b:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if av&128 != 0 {
		goto j
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+208540, 2)
	a = m.M
	if aA == 0 {
		goto k
	}
	c = 1
	goto a
l:
	aq = m.G1
	u = 1
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, aq+208578, u)
	a = m.M
	if au != 0 {
		c = u
		goto a
	}
	goto b
h:
	R = m.G1
	S = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, R+75096, 3)
	a = m.M
	if S == 0 {
		goto m
	}
	c = 1
	goto a
i:
	C = m.G1
	D = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, C+56004, 7)
	a = m.M
	if D != 0 {
		c = 1
		goto a
	}
	E = m.G1
	F = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, E+209296, 2)
	a = m.M
	if F != 0 {
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = m.G1
	G = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, k+65453, 12)
	a = m.M
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	I = m.G2
	J = Fn302(m, b+20, k+56004, 7, b+4, I+98)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	n = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if o != n {
		goto c
	}
	if l&1 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if K&128 != 0 {
		goto l
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+75274, 2)
	a = m.M
	if Q == 0 {
		goto b
	}
	c = 1
	goto a
c:
	if (o|l)&1 == 0 {
		goto b
	}
	c = n
	goto a
m:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p + 521756
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	q = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	T = Fn838(m, q, p+56004, 7)
	a = m.M
	if T != 0 {
		c = e
		goto a
	}
	U = m.G1
	V = Fn838(m, b+4, U+209296, 2)
	a = m.M
	if V != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	r = m.G1
	W = Fn838(m, b+4, r+65453, 12)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(W)
	Y = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	Z = Fn302(m, b+40, r+56004, 7, b+36, Y+98)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if t != 1 {
		goto d
	}
	if s&1 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if aa&128 != 0 {
		goto n
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+75274, 2)
	a = m.M
	if af != 0 {
		c = e
		goto a
	}
e:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+75099, 2)
	a = m.M
	if ap == 0 {
		goto b
	}
	c = 1
	goto a
n:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+208578, 1)
	a = m.M
	if ak != 0 {
		c = e
		goto a
	}
	goto e
d:
	if t != 0 {
		c = e
		goto a
	}
	if s&1 == 0 {
		goto e
	}
	c = e
	goto a
f:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if a0&128 != 0 {
		goto o
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, a1+75274, 2)
	a = m.M
	c = a5
	goto a
p:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = Fn783(m, aV, aW, aX, aY)
	a = m.M
	if aZ != 0 {
		c = 1
		goto a
	}
	goto f
j:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bc
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(i)
	aL = m.G1
	v = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + v
	aM = Fn838(m, b+20, aL+479830, v)
	a = m.M
	if aM != 0 {
		c = i
		goto a
	}
	aN = m.G1
	aO = Fn838(m, b+20, aN+209296, 2)
	a = m.M
	if aO != 0 {
		c = i
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = Fn783(m, aQ, aR, b+20, aP+521756)
	a = m.M
	if aS != 0 {
		c = i
		goto a
	}
	aT = m.G1
	aU = Fn838(m, b+20, aT+75099, 2)
	a = m.M
	if aU == 0 {
		goto f
	}
	c = 1
	goto a
k:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+479830, 4)
	a = m.M
	if aF != 0 {
		c = 1
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG+209296, 2)
	a = m.M
	if aK == 0 {
		goto p
	}
	c = 1
	goto a
o:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, a7, a6+208578, 1)
	a = m.M
	c = ba
	goto a
}
func Fn954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, k, E, c, o, F, G, H, p, I, J, q, K, L, N int32
	var O, r, e, s, t, P, Q, R, S, T, U, g, u, V, i, l int32
	var v, d, w, W, X, f, x, y, Y, Z, aa, ab, ac, ad, h, z int32
	var A, ae, af, ag, ah, ai, aj, j, B, n, ak, al, am, an, ao, C int32
	var ap, aq, ar, as int64
	D = m.G0
	b = D - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+476292, o)
	a = m.M
	if k != 0 {
		if p != 0 {
			i = o
		} else {
			I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if I&128 == 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+92)) = g + 515484
				*(*int32)(unsafe.Add(a, uint32(b)+84)) = g + 515716
				*(*int32)(unsafe.Add(a, uint32(b)+76)) = g + 515124
				*(*int32)(unsafe.Add(a, uint32(b)+68)) = g + 515892
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + 515876
				*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 515092
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
				*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 32
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 33
				*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 12
				*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 20
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 16
				*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 28
				u = 6
				V = Fn945(m, l1, g+63948, 8, g+515908, u, b+48, u)
				a = m.M
				i = V
			} else {
				J = m.G1
				q = 1
				K = *(*int32)(unsafe.Add(a, uint32(l1)))
				L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				N = *(*int32)(unsafe.Add(a, uint32(L)+12))
				O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+208868, q)
				a = m.M
				if O != 0 {
					i = q
				} else {
					ap = *(*int64)(unsafe.Add(a, uint32(l1)))
					r = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(r)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = ap
					e = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 521756
					aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = aq
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					s = 12
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + s
					*(*int32)(unsafe.Add(a, uint32(b)+92)) = e + 515484
					*(*int32)(unsafe.Add(a, uint32(b)+84)) = e + 515716
					*(*int32)(unsafe.Add(a, uint32(b)+76)) = e + 515124
					*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + 515892
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = e + 515876
					*(*int32)(unsafe.Add(a, uint32(b)+52)) = e + 515092
					*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
					*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 32
					*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 33
					*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + s
					*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 20
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 16
					*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 44
					t = 6
					P = Fn945(m, b+28, e+63948, 8, e+515908, t, b+48, t)
					a = m.M
					if P != 0 {
						i = r
					} else {
						Q = m.G1
						R = *(*int32)(unsafe.Add(a, uint32(b)+28))
						S = *(*int32)(unsafe.Add(a, uint32(b)+32))
						T = *(*int32)(unsafe.Add(a, uint32(S)+12))
						U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, Q+75099, 2)
						a = m.M
						i = U
					}
				}
			}
		}
		if k == 1 {
			n = i
		} else {
			l = 0
			v = i
			for {
				if v&1 == 0 {
					d = c + l
					w = d + 36
					W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if W&128 == 0 {
						Z = m.G1
						aa = *(*int32)(unsafe.Add(a, uint32(l1)))
						ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
						ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, Z+208540, 2)
						a = m.M
						if ad != 0 {
							j = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
							h = m.G1
							*(*int32)(unsafe.Add(a, uint32(b)+92)) = h + 515484
							*(*int32)(unsafe.Add(a, uint32(b)+84)) = h + 515716
							*(*int32)(unsafe.Add(a, uint32(b)+76)) = h + 515124
							*(*int32)(unsafe.Add(a, uint32(b)+68)) = h + 515892
							*(*int32)(unsafe.Add(a, uint32(b)+60)) = h + 515876
							*(*int32)(unsafe.Add(a, uint32(b)+52)) = h + 515092
							*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 68
							*(*int32)(unsafe.Add(a, uint32(b)+72)) = d + 69
							z = 48
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + z
							*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 56
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 52
							*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 28
							A = 6
							ae = Fn945(m, l1, h+63948, 8, h+515908, A, b+z, A)
							a = m.M
							j = ae
						}
					} else {
						ar = *(*int64)(unsafe.Add(a, uint32(l1)))
						X = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(X)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = ar
						f = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 521756
						as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = as
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = f + 515484
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = f + 515716
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 68
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = f + 515124
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = d + 69
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = f + 515892
						x = 48
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + x
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = f + 515876
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = f + 515092
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 56
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 52
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 44
						y = 6
						Y = Fn945(m, b+28, f+63948, 8, f+515908, y, b+x, y)
						a = m.M
						if Y == 0 {
							af = m.G1
							ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
							ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
							ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
							aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, af+75099, 2)
							a = m.M
							j = aj
						} else {
							j = 1
						}
					}
				} else {
					j = 1
				}
				B = l + 36
				if k*36+-36 != B {
					l = B
					v = j
					continue
				}
				break
				break
			}
			n = j
		}
	} else {
		n = p
	}
	if n != 0 {
		C = 1
	} else {
		ak = m.G1
		al = *(*int32)(unsafe.Add(a, uint32(l1)))
		am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		an = *(*int32)(unsafe.Add(a, uint32(am)+12))
		ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+476293, 1)
		a = m.M
		C = ao
	}
	m.G0 = b + 96
	return C
}
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aM, b, D, Y, j, k, Z, n, o, p, q, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, E, al, r, am, an, ao, ap, F, aq, ar int32
	var s, G, as, d, t, c, aN, aO, at, h, H, u, au, aP, e, I int32
	var av, aw, aQ, ax, ay, J, K, aR, aS, aT, aU, aV, aW, aX, v, w int32
	var L, x, N, O, l, y, az, aY, f, P, aA, aB, aZ, aC, aD, Q int32
	var R, a0, a1, a2, a3, a4, a5, z, A, S, T, aE, i, a6, B, aF int32
	var a7, g, U, aG, aH, a8, aI, aJ, V, W, a9, ba, bb, bc, bd, be int32
	var aK, C, X, aL int32
	var bf int64
	aM = m.G0
	b = aM - 96
	m.G0 = b
	D = 1
	if l4 != D {
		goto d
	}
	if l6 != 1 {
		goto d
	}
	if l2 <= -1 {
		goto e
	}
	if l2 != 0 {
		goto k
	}
	F = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
l:
	m.G0 = b + 96
	return
m:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G1
	Fn217(m, aL+201954, 35, aL+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(l4) <= uint32(l6) {
		goto o
	}
	s = D
	G = 0
g:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	Fn253(m, b+16, l1, l2, l3, l4)
	a = m.M
	d = as
	t = s
	c = 0
p:
	Fn254(m, b+84, b+16)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aN != 1 {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = at - d
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(h) <= uint32(H-c) {
		goto r
	}
	u = b + 4
	au = 1
	aP = m.G0
	e = aP - 16
	m.G0 = e
	I = h + c
	if uint32(h) <= uint32(I) {
		goto s
	}
	av = 0
	Fn257(m, av, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	k = m.Env.Malloc(m, l2)
	a = m.M
	if k == 0 {
		goto n
	}
	Z = l2 & 3
	if uint32(l2) < 4 {
		al = 0
		goto t
	}
	n = Y & 255
	o = 0
u:
	p = k + o
	q = l1 + o
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa == n {
		goto v
	}
	ab = aa
w:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ab)
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+ac))))
	if ad == n {
		goto x
	}
	ae = ad
y:
	*(*uint8)(unsafe.Add(a, uint32(p+ac))) = uint8(ae)
	af = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q+af))))
	if ag == n {
		goto z
	}
	ah = ag
A:
	*(*uint8)(unsafe.Add(a, uint32(p+af))) = uint8(ah)
	ai = 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q+ai))))
	if aj == n {
		goto B
	}
	ak = aj
C:
	*(*uint8)(unsafe.Add(a, uint32(p+ai))) = uint8(ak)
	E = o + 4
	if l2&2147483644 != E {
		o = E
		goto u
	}
	if Z == 0 {
		F = k
		goto f
	}
	al = E
t:
	r = al
	am = Z
D:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if an == Y&255 {
		goto E
	}
	ao = an
F:
	*(*uint8)(unsafe.Add(a, uint32(k+r))) = uint8(ao)
	ap = am + -1
	if ap != 0 {
		r = r + 1
		am = ap
		goto D
	}
	F = k
	goto f
v:
	ab = j
	goto w
x:
	ae = j
	goto y
z:
	ah = j
	goto A
B:
	ak = j
	goto C
E:
	ao = j
	goto F
o:
	if l2 <= -1 {
		goto e
	}
	aq = 0
	if l2 == aq {
		s = D
		G = aq
		goto g
	}
	ar = Fn252(m, l2, 1)
	a = m.M
	if ar == 0 {
		goto m
	}
	s = ar
	G = l2
	goto g
q:
	i = l2 - d
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) <= uint32(a6-c) {
		goto G
	}
	B = b + 4
	aF = 1
	a7 = m.G0
	g = a7 - 16
	m.G0 = g
	U = i + c
	if uint32(i) <= uint32(U) {
		goto H
	}
	aG = 0
	Fn257(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = N + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if uint32(l6) <= uint32(O-l) {
		goto I
	}
	y = b + 4
	az = 1
	aY = m.G0
	f = aY - 16
	m.G0 = f
	P = l6 + l
	if uint32(l6) <= uint32(P) {
		goto J
	}
	aA = 0
	Fn257(m, aA, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if h == 0 {
		x = v
		N = w
		O = L
		goto a
	}
	base.MemoryCopy(m, v+w, l1+d, h)
	x = v
	N = w
	O = L
	goto a
r:
	if at == d {
		x = t
		N = c
		O = H
		goto a
	}
	v = t
	w = c
	L = H
	goto h
K:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = aW
	w = aX
	L = aV
	goto h
s:
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ax = 8
	ay = aw << 1
	if uint32(I) < uint32(ay) {
		goto L
	}
	J = I
M:
	if uint32(J) < uint32(ax) {
		goto N
	}
	K = J
O:
	Fn259(m, e+4, aw, aQ, K, au, au)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR != 1 {
		goto P
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	J = ay
	goto M
N:
	K = ax
	goto O
P:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aU
	m.G0 = e + 16
	goto K
b:
	aE = T + l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	d = aO
	t = S
	c = aE
	goto p
i:
	if l6 == 0 {
		S = z
		T = A
		goto b
	}
	base.MemoryCopy(m, z+A, l5, l6)
	S = z
	T = A
	goto b
I:
	if l6 == 0 {
		S = x
		T = l
		goto b
	}
	z = x
	A = l
	goto i
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = a4
	A = a5
	goto i
J:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = 8
	aD = aB << 1
	if uint32(P) < uint32(aD) {
		goto R
	}
	Q = P
S:
	if uint32(Q) < uint32(aC) {
		goto T
	}
	R = Q
U:
	Fn259(m, f+4, aB, aZ, R, az, az)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a0 != 1 {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, a1, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Q = aD
	goto S
T:
	R = aC
	goto U
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a3
	m.G0 = f + 16
	goto Q
c:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X + i
	goto l
j:
	if i == 0 {
		X = C
		goto c
	}
	base.MemoryCopy(m, aK+C, l1+d, i)
	X = C
	goto c
G:
	if l2 == d {
		X = c
		goto c
	}
	aK = t
	C = c
	goto j
W:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = bd
	C = be
	goto j
H:
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aI = 8
	aJ = aH << 1
	if uint32(U) < uint32(aJ) {
		goto X
	}
	V = U
Y:
	if uint32(V) < uint32(aI) {
		goto Z
	}
	W = V
aa:
	Fn259(m, g+4, aH, a8, W, aF, aF)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a9 != 1 {
		goto ab
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = aJ
	goto Y
Z:
	W = aI
	goto aa
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bc
	m.G0 = g + 16
	goto W
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, aE, b, aF, aG, s, k, aH, g, t, N, O, aI, P, Q, u int32
	var v, aJ, aK, aL, aM, aN, w, aO, aP, aQ, aR, aS, x, aT, aU, aV int32
	var e, R, f, S, aW, y, T, U, V, c, j, aX, z, aY, aZ, a0 int32
	var A, B, a1, C, l, W, a2, h, a3, a4, D, X, n, Y, Z, a5 int32
	var a6, a7, aa, E, F, G, ab, i, a8, H, a9, I, ba, bb, bc, bd int32
	var be, bf, ac, ad, bg, bh, bi, ae, bj, af, bk, bl, ag, bm, bn, o int32
	var p, ah, ai, aj, ak, al, am, an, ao, J, ap, aq, q, r, ar, as int32
	var at, au, av, aw, ax, ay, az, K, bo, d, aA, aB, bp int32
	var bq, br, bs, bt, bu, L, bv, bw, aC int64
	aD = 0
	aE = m.G0
	b = aE - 112
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(aD)
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG != s {
		w = s
		goto h
	}
	k = 1
	aH = m.G0
	g = aH - 16
	m.G0 = g
	t = k + s
	if uint32(k) <= uint32(t) {
		goto n
	}
	N = 0
	Fn257(m, N, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aP = 123
	*(*uint8)(unsafe.Add(a, uint32(aO+w))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aQ = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[22]))))
	if aR == 3 {
		goto o
	}
	Fn402(m)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = m.Env.PyDict_Next(m, aT, b+8|4, b+64, b+24)
	a = m.M
	if aU == x {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	Fn451(m, b+24, b+20, l2)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aW != 1 {
		goto s
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn623(m, l0, b+64)
	a = m.M
b:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
c:
	m.G0 = b + 112
	return
t:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = aN
	goto h
n:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	P = 8
	Q = O << 1
	if uint32(t) < uint32(Q) {
		goto u
	}
	u = t
v:
	if uint32(u) < uint32(P) {
		goto w
	}
	v = u
x:
	Fn259(m, g+4, O, aI, v, k, k)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aJ != 1 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	u = Q
	goto v
w:
	v = P
	goto x
y:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aM
	m.G0 = g + 16
	goto t
z:
	K = m.G1
	bo = m.G0
	d = bo - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	aA = m.G2
	aC = 32
	aB = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aA+28)<<(uint(aC)%64) | base.I64_extend_i32_u(d+aB)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aA+aB)<<(uint(aC)%64) | base.I64_extend_i32_u(d)
	bp = m.G1
	Fn217(m, bp+3518, d+16, K+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	az = m.G1
	Fn217(m, az+211140, 81, az+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
B:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ae
	r = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = af
	if r == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if q == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bh != 1 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bj
	af = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bi
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[23])))
	ag = bl + 8
	Fn1225(m, b+24, b, b+20, ag, b+96, ag, l2)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bm == -1 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn
	bw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	o = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ae
	p = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = af
	if p == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if o == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V&1 != 0 {
		goto A
	}
	if V&65280 == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = c + 12
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if aY != 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aZ
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 != i {
		I = i
		goto D
	}
	H = 1
	Fn255(m, c, i, H, H, H)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = a9
D:
	ba = 255
	*(*uint8)(unsafe.Add(a, uint32(b+96))) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = 125
	*(*uint8)(unsafe.Add(a, uint32(bb+I))) = uint8(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bd == 255 {
		goto m
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	bf = Fn753(m, b+8, b+24)
	a = m.M
	if bf != 0 {
		goto z
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L&255 != 3 {
		goto E
	}
	ad = base.I32_wrap_i64(int64(uint64(L) >> 32))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.T0[bg].(func(*base.Module, int32))(m, ad)
	a = m.M
E:
	if ac != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bv
		*(*int32)(unsafe.Add(a, uint32(l0))) = ac
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 != A {
		C = A
		goto F
	}
	B = 1
	Fn255(m, c, A, B, B, B)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = a1
F:
	l = C + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = 10
	*(*uint8)(unsafe.Add(a, uint32(W+C))) = uint8(a2)
	if z == 0 {
		i = l
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h == 0 {
		i = l
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = a4
	X = z
	n = l
	Y = W
G:
	if uint32(h) <= uint32(D-n) {
		aa = D
		E = n
		F = Y
		goto H
	}
	Z = 1
	Fn255(m, c, n, h, Z, Z)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = a6
	E = a7
	F = a5
H:
	if h == 0 {
		goto I
	}
	base.MemoryCopy(m, F+E, a3, h)
I:
	G = E + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ab = X + -1
	if ab != 0 {
		D = aa
		X = ab
		n = G
		Y = F
		goto G
	}
	i = G
	goto g
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, aD, b, aE, aF, t, k, aG, f, u, N, O, aH, P, Q, v int32
	var w, aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ, aR, l, R, e, aS int32
	var y, S, T, U, c, j, aT, z, aU, aV, aW, A, B, aX, C, n int32
	var V, aY, h, aZ, a0, D, W, o, X, Y, a1, a2, a3, Z, E, F int32
	var G, aa, i, a4, H, a5, I, a6, a7, a8, a9, ba, bb, ab, ac, bc int32
	var g, bd, be, bf, ad, bg, ae, bh, bi, af, bj, bk, p, q, ag, ah int32
	var ai, aj, ak, al, am, an, r, s, ao, ap, aq, ar, as, at, au, av int32
	var aw, J, bl, d, ax, ay, bm, K, az, aA int32
	var bn, bo, bp, bq, L, br, bs, bt, bu, bv, bw, aB int64
	aC = 0
	aD = m.G0
	b = aD - 160
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(aC)
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aE + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF != t {
		x = t
		goto i
	}
	k = 1
	aG = m.G0
	f = aG - 16
	m.G0 = f
	u = k + t
	if uint32(k) <= uint32(u) {
		goto n
	}
	N = 0
	Fn257(m, N, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = 123
	*(*uint8)(unsafe.Add(a, uint32(aN+x))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	aP = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[22]))))
	if aQ == 3 {
		goto o
	}
	Fn402(m)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	l = b + 36
d:
	Fn468(m, b+24, b+8)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 2 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R&1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aS = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	bo = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bq
	Fn623(m, l0, b+72)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b:
	m.G0 = b + 160
	return
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aM
	goto i
n:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	P = 8
	Q = O << 1
	if uint32(u) < uint32(Q) {
		goto s
	}
	v = u
t:
	if uint32(v) < uint32(P) {
		goto u
	}
	w = v
v:
	Fn259(m, f+4, O, aH, w, k, k)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aI != 1 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	v = Q
	goto t
u:
	w = P
	goto v
w:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aL
	m.G0 = f + 16
	goto r
x:
	J = m.G1
	bl = m.G0
	d = bl - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 159
	ax = m.G2
	aB = 32
	ay = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(ax+28)<<(uint(aB)%64) | base.I64_extend_i32_u(d+ay)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ax+ay)<<(uint(aB)%64) | base.I64_extend_i32_u(d)
	bm = m.G1
	Fn217(m, bm+3518, d+16, J+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aw = m.G1
	Fn217(m, aw+211140, 81, aw+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	Fn451(m, b+72, b+68, l2)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd != 1 {
		goto z
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn623(m, l0, b+112)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U&1 != 0 {
		goto y
	}
	if U&65280 == 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = c + 12
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if aU != 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aV
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != i {
		I = i
		goto B
	}
	H = 1
	Fn255(m, c, i, H, H, H)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = a5
B:
	a6 = 255
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = 125
	*(*uint8)(unsafe.Add(a, uint32(a7+I))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if a9 == 255 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 112
	bb = Fn753(m, b+8, b+72)
	a = m.M
	if bb != 0 {
		goto x
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+116))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L&255 != 3 {
		goto C
	}
	ac = base.I32_wrap_i64(int64(uint64(L) >> 32))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m.T0[bc].(func(*base.Module, int32))(m, ac)
	a = m.M
C:
	if ab != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = br
		*(*int32)(unsafe.Add(a, uint32(l0))) = ab
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
A:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW != A {
		C = A
		goto D
	}
	B = 1
	Fn255(m, c, A, B, B, B)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aX
D:
	n = C + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = 10
	*(*uint8)(unsafe.Add(a, uint32(V+C))) = uint8(aY)
	if z == 0 {
		i = n
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h == 0 {
		i = n
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = a0
	W = z
	o = n
	X = V
E:
	if uint32(h) <= uint32(D-o) {
		Z = D
		E = o
		F = X
		goto F
	}
	Y = 1
	Fn255(m, c, o, h, Y, Y)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = a2
	E = a3
	F = a1
F:
	if h == 0 {
		goto G
	}
	base.MemoryCopy(m, F+E, aZ, h)
G:
	G = E + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	aa = W + -1
	if aa != 0 {
		D = Z
		W = aa
		o = G
		X = F
		goto E
	}
	i = G
	goto f
a:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
H:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ad
	s = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ae
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	if r == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
z:
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be != 1 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bg
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bf
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
	af = bi + 8
	Fn1225(m, b+72, b, b+68, af, b+144, af, l2)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj == -1 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bk
	bw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	p = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ae
	if q == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if p == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
}
func Fn1464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, g, v, e, k, f, w, h, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, d, l, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, n, ac, o, ad, ae, af, ag int32
	var p, q, ah, ai, aj, ak, al, r, am, s, t, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, i, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, c int32
	var j, a6 int64
	u = m.G0
	b = u - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, v+62289, 24)
	a = m.M
	if w == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 64
	return c
d:
	h = g + 12
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto e
	}
	y = m.G1
	z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, y+75093, 3)
	a = m.M
	if z == 0 {
		goto f
	}
	c = 1
	goto a
b:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aq&128 != 0 {
		goto g
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, ar+208540, 2)
	a = m.M
	if av == 0 {
		goto h
	}
	c = 1
	goto a
e:
	K = m.G1
	L = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, K+75096, 3)
	a = m.M
	if L == 0 {
		goto i
	}
	c = 1
	goto a
f:
	A = m.G1
	B = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, A+62109, 9)
	a = m.M
	if B != 0 {
		c = 1
		goto a
	}
	C = m.G1
	D = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, C+209296, 2)
	a = m.M
	if D != 0 {
		c = 1
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	F = m.G2
	G = m.G1
	H = Fn949(m, l1, G+473920, 4, b+48, F+240)
	a = m.M
	if H == 0 {
		goto b
	}
	c = 1
	goto a
j:
	I = m.G1
	J = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, I+473916, 4)
	a = m.M
	if J == 0 {
		goto b
	}
	c = 1
	goto a
i:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 521756
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	N = Fn838(m, b, l+62109, 9)
	a = m.M
	if N != 0 {
		c = d
		goto a
	}
	O = m.G1
	P = Fn838(m, b, O+209296, 2)
	a = m.M
	if P != 0 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = Fn838(m, b, R+473920, 4)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	if j&8388608 != 0 {
		goto l
	}
	T = m.G1
	U = Fn838(m, b, T+75101, 1)
	a = m.M
	if U != 0 {
		c = d
		goto a
	}
	V = Fn1430(m, h, b+16)
	a = m.M
	if V != 0 {
		c = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = W
	q = X
m:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, q, ah+209096, 1)
	a = m.M
	if aj != 0 {
		c = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = ak
	t = al
n:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, t, an+75099, 2)
	a = m.M
	if ap == 0 {
		goto b
	}
	c = 1
	goto a
k:
	r = m.G1
	am = Fn838(m, b, r+473916, 4)
	a = m.M
	if am != 0 {
		c = d
		goto a
	}
	s = r + 521756
	t = b
	goto n
l:
	Y = m.G1
	Z = Fn838(m, b, Y+75102, 2)
	a = m.M
	if Z != 0 {
		c = d
		goto a
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aa)
	ab = m.G1
	n = ab + 521756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	ac = Fn1430(m, h, b+48)
	a = m.M
	if ac != 0 {
		c = d
		goto a
	}
	o = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, o+75099, 2)
	a = m.M
	if ag != 0 {
		c = d
		goto a
	}
	p = o + 521756
	q = b
	goto m
c:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aV&128 != 0 {
		goto o
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aX, aW+75274, 2)
	a = m.M
	c = a0
	goto a
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = Fn783(m, aQ, aR, aS, aT)
	a = m.M
	if aU != 0 {
		c = 1
		goto a
	}
	goto c
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 16
	aH = Fn838(m, b+48, aG+479830, 4)
	a = m.M
	if aH != 0 {
		c = i
		goto a
	}
	aI = m.G1
	aJ = Fn838(m, b+48, aI+209296, 2)
	a = m.M
	if aJ != 0 {
		c = i
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = Fn783(m, aL, aM, b+48, aK+521756)
	a = m.M
	if aN != 0 {
		c = i
		goto a
	}
	aO = m.G1
	aP = Fn838(m, b+48, aO+75099, 2)
	a = m.M
	if aP == 0 {
		goto c
	}
	c = 1
	goto a
h:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+479830, 4)
	a = m.M
	if aA != 0 {
		c = 1
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+209296, 2)
	a = m.M
	if aF == 0 {
		goto p
	}
	c = 1
	goto a
o:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, a1+208578, 1)
	a = m.M
	c = a5
	goto a
}
func Fn1488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, g, v, e, k, f, w, h, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, d, l, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, n, ac, o, ad, ae, af, ag int32
	var p, q, ah, ai, aj, ak, al, r, am, s, t, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, i, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, c int32
	var j, a6 int64
	u = m.G0
	b = u - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, v+62386, 13)
	a = m.M
	if w == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 64
	return c
d:
	h = g + 12
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if x&128 != 0 {
		goto e
	}
	y = m.G1
	z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, y+75093, 3)
	a = m.M
	if z == 0 {
		goto f
	}
	c = 1
	goto a
b:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aq&128 != 0 {
		goto g
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, ar+208540, 2)
	a = m.M
	if av == 0 {
		goto h
	}
	c = 1
	goto a
e:
	K = m.G1
	L = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, K+75096, 3)
	a = m.M
	if L == 0 {
		goto i
	}
	c = 1
	goto a
f:
	A = m.G1
	B = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, A+62109, 9)
	a = m.M
	if B != 0 {
		c = 1
		goto a
	}
	C = m.G1
	D = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, C+209296, 2)
	a = m.M
	if D != 0 {
		c = 1
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	F = m.G2
	G = m.G1
	H = Fn949(m, l1, G+473920, 4, b+48, F+240)
	a = m.M
	if H == 0 {
		goto b
	}
	c = 1
	goto a
j:
	I = m.G1
	J = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, I+473916, 4)
	a = m.M
	if J == 0 {
		goto b
	}
	c = 1
	goto a
i:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 521756
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	N = Fn838(m, b, l+62109, 9)
	a = m.M
	if N != 0 {
		c = d
		goto a
	}
	O = m.G1
	P = Fn838(m, b, O+209296, 2)
	a = m.M
	if P != 0 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = Fn838(m, b, R+473920, 4)
	a = m.M
	if S != 0 {
		c = d
		goto a
	}
	if j&8388608 != 0 {
		goto l
	}
	T = m.G1
	U = Fn838(m, b, T+75101, 1)
	a = m.M
	if U != 0 {
		c = d
		goto a
	}
	V = Fn1430(m, h, b+16)
	a = m.M
	if V != 0 {
		c = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = W
	q = X
m:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, q, ah+209096, 1)
	a = m.M
	if aj != 0 {
		c = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = ak
	t = al
n:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, t, an+75099, 2)
	a = m.M
	if ap == 0 {
		goto b
	}
	c = 1
	goto a
k:
	r = m.G1
	am = Fn838(m, b, r+473916, 4)
	a = m.M
	if am != 0 {
		c = d
		goto a
	}
	s = r + 521756
	t = b
	goto n
l:
	Y = m.G1
	Z = Fn838(m, b, Y+75102, 2)
	a = m.M
	if Z != 0 {
		c = d
		goto a
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aa)
	ab = m.G1
	n = ab + 521756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	ac = Fn1430(m, h, b+48)
	a = m.M
	if ac != 0 {
		c = d
		goto a
	}
	o = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, o+75099, 2)
	a = m.M
	if ag != 0 {
		c = d
		goto a
	}
	p = o + 521756
	q = b
	goto m
c:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aV&128 != 0 {
		goto o
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aX, aW+75274, 2)
	a = m.M
	c = a0
	goto a
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = Fn783(m, aQ, aR, aS, aT)
	a = m.M
	if aU != 0 {
		c = 1
		goto a
	}
	goto c
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 16
	aH = Fn838(m, b+48, aG+479830, 4)
	a = m.M
	if aH != 0 {
		c = i
		goto a
	}
	aI = m.G1
	aJ = Fn838(m, b+48, aI+209296, 2)
	a = m.M
	if aJ != 0 {
		c = i
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = Fn783(m, aL, aM, b+48, aK+521756)
	a = m.M
	if aN != 0 {
		c = i
		goto a
	}
	aO = m.G1
	aP = Fn838(m, b+48, aO+75099, 2)
	a = m.M
	if aP == 0 {
		goto c
	}
	c = 1
	goto a
h:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+479830, 4)
	a = m.M
	if aA != 0 {
		c = 1
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+209296, 2)
	a = m.M
	if aF == 0 {
		goto p
	}
	c = 1
	goto a
o:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, a1+208578, 1)
	a = m.M
	c = a5
	goto a
}
func Fn1595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, k, F, c, s, G, H, I, t, J, K, u, L, N, O int32
	var P, v, e, l, w, Q, R, S, T, U, V, g, n, x, W, i int32
	var o, y, d, z, X, Y, f, p, A, Z, aa, ab, ac, ad, ae, h int32
	var q, B, af, ag, ah, ai, aj, ak, j, C, r, al, am, an, ao, ap int32
	var D int32
	var aq, ar, as, at int64
	E = m.G0
	b = E - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	t = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+476292, s)
	a = m.M
	if k != 0 {
		if t != 0 {
			i = s
		} else {
			J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if J&128 == 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+92)) = g + 515244
				*(*int32)(unsafe.Add(a, uint32(b)+84)) = g + 515212
				*(*int32)(unsafe.Add(a, uint32(b)+76)) = g + 515108
				n = g + 515124
				*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
				*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 515092
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
				*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 68
				*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 74
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 73
				*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 56
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + 72
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + 75
				*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 20
				x = 7
				W = Fn945(m, l1, g+63796, 5, g+515972, x, b+40, x)
				a = m.M
				i = W
			} else {
				K = m.G1
				u = 1
				L = *(*int32)(unsafe.Add(a, uint32(l1)))
				N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				O = *(*int32)(unsafe.Add(a, uint32(N)+12))
				P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, K+208868, u)
				a = m.M
				if P != 0 {
					i = u
				} else {
					aq = *(*int64)(unsafe.Add(a, uint32(l1)))
					v = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(v)
					*(*int64)(unsafe.Add(a, uint32(b)+4)) = aq
					e = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 521756
					ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+28)) = ar
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4
					*(*int32)(unsafe.Add(a, uint32(b)+92)) = e + 515244
					*(*int32)(unsafe.Add(a, uint32(b)+84)) = e + 515212
					*(*int32)(unsafe.Add(a, uint32(b)+76)) = e + 515108
					l = e + 515124
					*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
					*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
					*(*int32)(unsafe.Add(a, uint32(b)+52)) = e + 515092
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
					*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
					*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 68
					*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 74
					*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 73
					*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + 56
					*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + 72
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + 75
					*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 36
					w = 7
					Q = Fn945(m, b+20, e+63796, 5, e+515972, w, b+40, w)
					a = m.M
					if Q != 0 {
						i = v
					} else {
						R = m.G1
						S = *(*int32)(unsafe.Add(a, uint32(b)+20))
						T = *(*int32)(unsafe.Add(a, uint32(b)+24))
						U = *(*int32)(unsafe.Add(a, uint32(T)+12))
						V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+75099, 2)
						a = m.M
						i = V
					}
				}
			}
		}
		if k == 1 {
			r = i
		} else {
			o = 0
			y = i
			for {
				if y&1 == 0 {
					d = c + o
					z = d + 76
					X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if X&128 == 0 {
						aa = m.G1
						ab = *(*int32)(unsafe.Add(a, uint32(l1)))
						ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
						ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+208540, 2)
						a = m.M
						if ae != 0 {
							j = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
							h = m.G1
							*(*int32)(unsafe.Add(a, uint32(b)+92)) = h + 515244
							*(*int32)(unsafe.Add(a, uint32(b)+84)) = h + 515212
							*(*int32)(unsafe.Add(a, uint32(b)+76)) = h + 515108
							q = h + 515124
							*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
							*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
							*(*int32)(unsafe.Add(a, uint32(b)+52)) = h + 515092
							*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
							*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 144
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + 150
							*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + 149
							*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 132
							*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 148
							*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + 151
							*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 20
							B = 7
							af = Fn945(m, l1, h+63796, 5, h+515972, B, b+40, B)
							a = m.M
							j = af
						}
					} else {
						as = *(*int64)(unsafe.Add(a, uint32(l1)))
						Y = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(Y)
						*(*int64)(unsafe.Add(a, uint32(b)+4)) = as
						f = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = f + 521756
						at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+28)) = at
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 4
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = f + 515244
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = f + 515212
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = d + 144
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = f + 515108
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
						p = f + 515124
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = d + 150
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + 149
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = f + 515092
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 132
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
						*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 148
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 151
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 36
						A = 7
						Z = Fn945(m, b+20, f+63796, 5, f+515972, A, b+40, A)
						a = m.M
						if Z == 0 {
							ag = m.G1
							ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
							ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
							aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
							ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+75099, 2)
							a = m.M
							j = ak
						} else {
							j = 1
						}
					}
				} else {
					j = 1
				}
				C = o + 76
				if k*76+-76 != C {
					o = C
					y = j
					continue
				}
				break
				break
			}
			r = j
		}
	} else {
		r = t
	}
	if r != 0 {
		D = 1
	} else {
		al = m.G1
		am = *(*int32)(unsafe.Add(a, uint32(l1)))
		an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
		ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+476293, 1)
		a = m.M
		D = ap
	}
	m.G0 = b + 96
	return D
}
func Fn1655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, i, F, G, H, q, f, r, I, j, J, K, L, g, k int32
	var N, O, P, s, Q, l, R, t, S, T, U, u, V, n, W, v int32
	var X, Y, Z, w, aa, o, ab, x, ac, ad, ae, y, af, ag, z, ah int32
	var d, e, ai, aj, c, A, ak, al, am, an, ao, ap, aq, ar, h int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, p int64
	var B, C, D int64
	E = m.G0
	b = E - 176
	m.G0 = b
	i = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = as
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if F != 2 {
		goto e
	}
	q = i + 502348
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn971(m, b+128, f, r)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if I != 1 {
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+134)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+142)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+150)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+158)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	h = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 176
	return
e:
	G = m.G1
	H = Fn272(m, G+502344, b+128)
	a = m.M
	q = H
	goto f
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if l2 == 0 {
		g = j
		goto d
	}
	if j&255 != 2 {
		g = j
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+88, J, r)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if K != 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	g = L
d:
	k = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ax
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 175
	if N != 2 {
		goto i
	}
	s = k + 501164
j:
	Fn1738(m, b+128, f, s)
	a = m.M
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if Q == 1 {
		goto a
	}
	l = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+132))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+130)))
	ay = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ay
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 175
	if S != 2 {
		goto k
	}
	u = l + 501212
l:
	Fn1738(m, b+128, f, u)
	a = m.M
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if V == 1 {
		goto a
	}
	n = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+130)))
	az = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = az
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 175
	if X != 2 {
		goto m
	}
	w = n + 501180
n:
	Fn1738(m, b+128, f, w)
	a = m.M
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if aa == 1 {
		goto a
	}
	o = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+130)))
	aA = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aA
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 175
	if ac != 2 {
		goto o
	}
	y = o + 501196
p:
	Fn1738(m, b+128, f, y)
	a = m.M
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if af == 1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+132))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+130)))
	Fn1739(m, b+128, l1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t&65535 == 1 {
		e = d
		goto b
	}
	if v&65535 == 1 {
		e = d
		goto b
	}
	if x&65535 == 1 {
		e = d
		goto b
	}
	if z&65535 == 1 {
		e = d
		goto b
	}
	if d != 2 {
		e = d
		goto b
	}
	e = -1
b:
	Fn1740(m, b+48, l2)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ai != 1 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	h = 1
	goto c
i:
	O = m.G1
	P = Fn272(m, O+501160, b+88)
	a = m.M
	s = P
	goto j
a:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+162)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+158))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+156)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+146))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
	*(*uint16)(unsafe.Add(a, uint32(l0)+34)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+30)) = al
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+18)) = ap
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	h = 1
	goto c
k:
	T = m.G1
	U = Fn272(m, T+501208, b+88)
	a = m.M
	u = U
	goto l
m:
	Y = m.G1
	Z = Fn272(m, Y+501176, b+88)
	a = m.M
	w = Z
	goto n
o:
	ad = m.G1
	ae = Fn272(m, ad+501192, b+88)
	a = m.M
	y = ae
	goto p
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(aj)
	if g&255 == 2 {
		goto s
	}
	A = g
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	*(*uint16)(unsafe.Add(a, uint32(c)+42)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c)+38)) = ab
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+26)) = R
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 45
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	h = 0
	goto c
r:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	A = 0
	goto t
}
func Fn1669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, c, l, F, n, G, H, I, J, o, K, L, N, e int32
	var f, p, h, O, P, Q, q, R, S, T, r, s, i, U, V, W int32
	var t, X, Y, Z, g, u, v, w, j, aa, ab, ac, x, y, ad, ae int32
	var af, ag, z, k, ah, ai, aj, ak, al, A, am, an, ao, ap, B, aq int32
	var ar, d int32
	var as, at, au, av, aw, C, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK int64
	D = m.G0
	b = D - 160
	m.G0 = b
	Fn1727(m, b+24, l1, l2, l3)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E != 1 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 160
	return
g:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		goto h
	}
	l = 8
	Fn1427(m, b, c+l)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	F = m.G2
	C = base.I64_extend_i32_u(F+l) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C | base.I64_extend_i32_u(b+16)
	n = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C | base.I64_extend_i32_u(n+514996)
	Fn214(m, b+144, n+30406, b+24)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = G
	f = H
	p = I
i:
	h = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ax
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 159
	if O != 2 {
		goto j
	}
	q = h + 506620
k:
	if l2 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn971(m, b+64, R, S)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if T == 0 {
		goto l
	}
	g = b + 64
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	az = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	if e == 0 {
		goto n
	}
	m.Env.Free(m, f)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + -1
	if u != 1 {
		goto a
	}
	Fn1372(m, b+12)
	a = m.M
	goto a
h:
	J = m.G2
	o = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(J+8)<<32 | base.I64_extend_i32_u(o+514996)
	Fn214(m, b+24, o+30191, b+144)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = K
	f = L
	p = N
	goto i
j:
	P = m.G1
	Q = Fn272(m, P+506616, b+24)
	a = m.M
	q = Q
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	j = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aD
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 159
	if aa != 2 {
		goto o
	}
	x = j + 506636
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn1123(m, b+24, y, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae != 1 {
		goto q
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aG
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	if e == 0 {
		goto r
	}
	m.Env.Free(m, f)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + -1
	if z != 1 {
		goto a
	}
	Fn1372(m, b+16)
	a = m.M
	goto a
d:
	w = 0
	goto c
s:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if v != 2 {
		w = v
		goto c
	}
	goto d
e:
	i = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ay
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 159
	if U != 2 {
		goto t
	}
	t = i + 506668
u:
	if l2 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn971(m, b+104, X, Y)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if Z == 0 {
		goto s
	}
	g = b + 104
	goto m
b:
	s = 0
	goto e
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if r != 2 {
		s = r
		goto e
	}
	goto b
t:
	V = m.G1
	W = Fn272(m, V+506664, b+24)
	a = m.M
	t = W
	goto u
o:
	ab = m.G1
	ac = Fn272(m, ab+506632, b+144)
	a = m.M
	x = ac
	goto p
q:
	k = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aH
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 159
	if aj != 2 {
		goto v
	}
	A = k + 506652
w:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn1123(m, b+24, y, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an != 1 {
		goto x
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aK
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	if e == 0 {
		goto y
	}
	m.Env.Free(m, f)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + -1
	if B != 1 {
		goto a
	}
	Fn1372(m, b+16)
	a = m.M
	goto a
v:
	ak = m.G1
	al = Fn272(m, ak+506648, b+144)
	a = m.M
	A = al
	goto w
x:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+45)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 58
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, ag, n, z, ah, ai, aj, ak, al, A, o, am, an, ao, p int32
	var B, q, ap, r, aq, C, D, ar, as, at, au, s, E, av, aw, F int32
	var c, G, ax, ay, H, d, g, az, I, aA, aB, J, aC, aD, aE, aF int32
	var aG, K, L, N, t, u, aH, O, aI, P, aJ, h, i, j, Q, R int32
	var S, T, aK, v, U, aL, aM, aN, aO, aP, aQ, aR, aS, aT, f, w int32
	var k, V, aU, e, aV, W, aW, aX, aY, X, Y, aZ, a0, x, a1, Z int32
	var y, aa, a2 int32
	var a3, l, a4, a5, a6, a7, a8, a9, ba, bb, ab, ac, ad, ae int64
	af = m.G0
	b = af - 400
	m.G0 = b
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if n <= -1 {
		goto i
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = n + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[42]))))
	if ah == 0 {
		goto j
	}
	Fn186(m)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	ai = m.G1
	Fn249(m, b+104, ai+498260, l1, l2, l3, b+8, 2)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if a3 != 1 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	f = aj
	w = al
	k = ak
f:
	if w != 1 {
		goto l
	}
	if k != 0 {
		goto m
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
n:
	X = 0
o:
	Y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = aZ + -1
	m.G0 = b + 400
	return X
p:
	a2 = m.G1
	Fn225(m, b+368, a2+473920, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a0 = m.G0
	x = a0 - 16
	m.G0 = x
	if n != -1 {
		goto q
	}
	a1 = m.G2
	Z = 8
	y = m.G1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(a1+Z)<<32 | base.I64_extend_i32_u(y+525684)
	Fn217(m, y+3861, x+Z, y+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == A {
		goto g
	}
	am = m.G15
	if o == am {
		goto g
	}
	Fn310(m, b+104, o)
	a = m.M
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if an != 0 {
		goto r
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	p = ao
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(p)
	B = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == B {
		r = B
		goto h
	}
	ap = m.G15
	if q == ap {
		r = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = b + 20
h:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+240)) = uint8(C)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	D = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+286)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = l
	ar = 514
	*(*uint16)(unsafe.Add(a, uint32(b)+265)) = uint16(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(aq)
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+263)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(b)+262)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(b)+260)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	at = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 104
	Fn1878(m, b+288, at+8, l, 0, b+248)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if au == -1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn1865(m, b+32, s, 0, b+288, b+360, av, aw)
	a = m.M
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	h = F
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+276))
	j = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b:
	if i == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto d
	}
	U = v << 3
	if U+v == -17 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, aL-U+-8)
	a = m.M
d:
	if h == 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
		X = aM
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f = aR
	w = aT
	k = aS
	goto f
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+390)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+382)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+374)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+366)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	aN = m.G1
	Fn265(m, b+72, aN+53549, 6, b+104)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = aQ
	w = aO
	k = aP
	goto f
g:
	p = 2
	goto s
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c == 0 {
		goto v
	}
	G = m.G1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[43]))))
	if ax != 3 {
		goto w
	}
	J = G + 509512
x:
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	aD = m.G8
	Fn222(m, b+360, aD, aC)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aE != 1 {
		goto y
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	if 0 < aG {
		goto z
	}
	Fn224(m, c)
	a = m.M
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	h = N
	goto a
v:
	aH = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < O {
		goto A
	}
	aI = m.G15
	*(*int32)(unsafe.Add(a, uint32(aI))) = O + 1
A:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	aJ = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	h = P
	goto a
w:
	ay = m.G0
	H = 16
	d = ay - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g + 511432
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g + 509456
	az = m.G2
	I = 4
	Fn196(m, b+360, g+509472, az+3, g+473920, I, d+I)
	a = m.M
	m.G0 = d + H
	aA = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aA != 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+364))
	J = aB
	goto x
y:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	h = t
	goto a
z:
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
m:
	aX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, k, aX, aY)
	a = m.M
	goto n
l:
	V = m.G1
	aU = m.G0
	e = aU - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 205095
	aV = m.G2
	W = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aV+W)<<32 | base.I64_extend_i32_u(e)
	aW = m.G1
	Fn217(m, aW+3861, e+W, V+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aa = m.G1
	Fn217(m, aa+205296, 125, aa+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, D, c, g, h, E, X, F, v, Y, Z, aa, j, w, G int32
	var H, ab, f, ac, k, x, d, I, J, y, K, z, L, ad, ae, af int32
	var l, N, ag, ah, A, O, n, P, ai, aj, B, Q, o, R, ak, al int32
	var C, S, p, q, r, T, i, U, am, e, an, ao, V, ap, aq, ar int32
	var s, t, u, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	W = m.G0
	b = W - 144
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if g != D {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
a:
	m.G0 = b + 144
	return
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if F == 2 {
		goto j
	}
	v = F
k:
	if v&1 == 0 {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if Y&255 == 0 {
		goto m
	}
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((Z+-1)&255) {
		goto n
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aa)
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2047(m, b+104, j, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == -1 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	at = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	s = G
	t = w
	u = H
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aT
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if G == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if K < 1073741824 {
		p = y
		q = w
		r = K
		goto c
	}
	i = y
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto t
	}
	x = 1
g:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
u:
	J = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
j:
	v = X
	goto k
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = m.Env.Malloc(m, f)
	a = m.M
	if k == 0 {
		goto r
	}
	if f == 0 {
		x = k
		goto g
	}
	base.MemoryCopy(m, k, ac, f)
	x = k
	goto g
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
v:
	Fn400(m, b, c, D)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 1 {
		goto p
	}
	e = b + 8
	an = Fn2049(m, e)
	a = m.M
	if an != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aF = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aM
	ao = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if T == 0 {
		goto b
	}
	i = T
	goto d
s:
	if v&1 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if L&268435456 != 0 {
		goto x
	}
	if L&16777216 != 0 {
		goto y
	}
	ad = m.G20
	if z == ad {
		goto z
	}
	ae = m.G20
	af = m.Env.PyType_IsSubtype(m, z, ae)
	a = m.M
	if af == 0 {
		goto b
	}
z:
	Fn2048(m, b+104, j, l2, 0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == -1 {
		goto A
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	ag = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	s = l
	t = ah
	u = N
	goto f
x:
	Fn2050(m, b+104, j, l2, 0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == -1 {
		goto B
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	s = o
	t = al
	u = R
	goto f
y:
	Fn2048(m, b+104, j, l2, 0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == -1 {
		goto C
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	ai = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	s = n
	t = aj
	u = P
	goto f
A:
	if l == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if O < 1073741824 {
		p = A
		q = l
		r = O
		goto c
	}
	i = A
	goto d
C:
	if n == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if Q < 1073741824 {
		p = B
		q = n
		r = Q
		goto c
	}
	i = B
	goto d
B:
	if o == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= S {
		i = C
		goto d
	}
	p = C
	q = o
	r = S
	goto c
w:
	aN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	V = b + 104
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1289(m, V|4, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	Fn1265(m, l0, V, c)
	a = m.M
	Fn656(m, b+40)
	a = m.M
	goto a
}
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aC, b, aD, aE, aF, j, p, q, r, y, k, T, aG, s, aH, aI int32
	var z, aJ, d, U, V, aK, e, W, aL, aM, l, aN, A, X, B, aO int32
	var aP, f, C, Y, aQ, Z, D, aa, aR, aS, aT, aU, aV, ab, t, n int32
	var E, aW, aX, g, F, ac, aY, ad, G, aZ, a0, a1, a2, a3, c, ae int32
	var a4, a5, a6, af, o, a7, u, a8, h, H, ag, I, ah, a9, ai, J int32
	var K, ba, bb, bc, bd, be, L, aj, bf, N, O, ak, al, am, P, bg int32
	var i, Q, an, bh, ao, R, bi, bj, bk, bl, bm, ap, v, aq, w, ar int32
	var as, at, au, av, aw, ax, ay, S, bn, x, az int32
	var bo, bp, bq, br, aA, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aB int64
	aC = m.G0
	b = aC - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l9)))
	aE = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	j = b + 128
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = b + 176
	r = l7
	y = aE
	k = aF
o:
	T = k + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = T
	aG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aG != -1 {
		l = y
		goto f
	}
	s = y + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	Fn297(m, b+120, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch aI {
	case 0:
		goto p
	default:
	case 2:
		l = s
		goto f
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	z = m.G1
	aJ = m.G0
	d = aJ - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 206143
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	U = m.G2
	aA = 32
	V = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(U+28)<<(uint(aA)%64) | base.I64_extend_i32_u(d+V)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(U+V)<<(uint(aA)%64) | base.I64_extend_i32_u(d)
	aK = m.G1
	Fn217(m, aK+3518, d+16, z+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	az = r + 4
	if az != l7+l8<<2 {
		r = az
		y = x
		k = T
		goto o
	}
	goto e
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bn == 0 {
		x = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if l12 != 0 {
		S = s
		goto c
	}
	x = s
	goto b
q:
	Fn1259(m, b+8)
	a = m.M
	goto d
r:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(o) <= uint32(a7-u) {
		goto u
	}
	a8 = m.G0
	h = a8 - 16
	m.G0 = h
	H = o + u
	if uint32(o) <= uint32(H) {
		goto v
	}
	ag = 0
	Fn257(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto g
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2030(m, b+120, l1, l2, p, l5, a4, l10, l11)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a5 == -1 {
		goto d
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto g
f:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn2213(m, b+120, aN+8, 1, k, l4)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == -1 {
		goto y
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	goto a
p:
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	W = 8
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn1889(m, b+W, aL+W, b+4, l4)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aM + 1 {
	case 0:
		goto x
	case 1:
		goto t
	default:
		goto w
	case 3:
		goto q
	}
y:
	if A == 0 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != aO {
		goto i
	}
	aP = m.G0
	f = aP - 16
	m.G0 = f
	C = 4
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	Z = Y << 1
	if uint32(C) < uint32(Z) {
		goto A
	}
	D = C
B:
	aa = 4
	Fn3040(m, f+C, Y, aQ, D, aa, aa)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR != 1 {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
D:
	t = m.Env.Malloc(m, int32(48))
	a = m.M
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(k)
	n = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(j))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bA
	E = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if E != aW {
		goto j
	}
	aX = m.G0
	g = aX - 16
	m.G0 = g
	F = 4
	ac = *(*int32)(unsafe.Add(a, uint32(l6)))
	aY = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ad = ac << 1
	if uint32(F) < uint32(ad) {
		goto E
	}
	G = F
F:
	Fn259(m, g+F, ac, aY, G, 8, 72)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aZ != 1 {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a0, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = B + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aV+B<<2))) = A
	if l12 == 0 {
		x = l
		goto b
	}
	S = l
	goto c
A:
	D = Z
	goto B
C:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aU
	m.G0 = f + 16
	goto i
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	c = a3 + E*72
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	bB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bG
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = E + ae
	if l12 != 0 {
		S = l
		goto c
	}
	x = l
	goto b
E:
	G = ad
	goto F
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = G
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a2
	m.G0 = g + 16
	goto j
k:
	if a6 == 0 {
		goto H
	}
	m.Env.Free(m, af)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = au
	goto d
l:
	aj = 72
	bf = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aB = base.I64_extend_i32_u(k)
	N = bf + L*aj
	O = af
	ak = L
	al = o * aj
I:
	base.MemoryCopy(m, b+120, O, int32(72))
	am = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if am == -1 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if P != am {
		goto m
	}
	bg = m.G0
	i = bg - 16
	m.G0 = i
	Q = 4
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ao = an << 1
	if uint32(Q) < uint32(ao) {
		goto K
	}
	R = Q
L:
	Fn259(m, i+Q, an, bh, R, 8, 16)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bi != 1 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bj, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if o == 0 {
		au = u
		goto k
	}
	L = u
	goto l
N:
	be = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	L = be
	goto l
v:
	I = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l6)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ai = ah << 1
	if uint32(H) < uint32(ai) {
		goto O
	}
	J = H
P:
	if uint32(J) < uint32(I) {
		goto Q
	}
	K = J
R:
	Fn259(m, h+I, ah, a9, K, 8, 72)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ba != 1 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	J = ai
	goto P
Q:
	K = I
	goto R
S:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = K
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bd
	m.G0 = h + 16
	goto N
T:
	au = as
	goto k
n:
	w = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = b + 48
	base.MemoryCopy(m, ar, b+120, w)
	base.MemoryCopy(m, N, ar, w)
	as = ak + 1
	at = al + -72
	if at != 0 {
		N = N + w
		O = O + w
		ak = as
		al = at
		goto I
	}
	goto T
J:
	v = m.Env.Malloc(m, int32(48))
	a = m.M
	if v == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	aq = 1
	goto n
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ap = bm + P<<4
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ap))) = 2
	aq = P + 1
	goto n
K:
	R = ao
	goto L
M:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bl
	m.G0 = i + 16
	goto m
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aC, b, aD, aE, aF, j, p, q, r, y, k, T, aG, s, aH, aI int32
	var z, aJ, d, U, V, aK, e, W, aL, aM, l, aN, A, X, B, aO int32
	var aP, f, C, Y, aQ, Z, D, aa, aR, aS, aT, aU, aV, ab, t, n int32
	var E, aW, aX, g, F, ac, aY, ad, G, aZ, a0, a1, a2, a3, c, ae int32
	var a4, a5, a6, af, o, a7, u, a8, h, H, ag, I, ah, a9, ai, J int32
	var K, ba, bb, bc, bd, be, L, aj, bf, N, O, ak, al, am, P, bg int32
	var i, Q, an, bh, ao, R, bi, bj, bk, bl, bm, ap, v, aq, w, ar int32
	var as, at, au, av, aw, ax, ay, S, bn, x, az int32
	var bo, bp, bq, br, aA, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aB int64
	aC = m.G0
	b = aC - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l9)))
	aE = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	j = b + 128
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = b + 176
	r = l7
	y = aE
	k = aF
o:
	T = k + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = T
	aG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aG != -1 {
		l = y
		goto f
	}
	s = y + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	Fn297(m, b+120, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch aI {
	case 0:
		goto p
	default:
	case 2:
		l = s
		goto f
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	z = m.G1
	aJ = m.G0
	d = aJ - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 206177
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	U = m.G2
	aA = 32
	V = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(U+28)<<(uint(aA)%64) | base.I64_extend_i32_u(d+V)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(U+V)<<(uint(aA)%64) | base.I64_extend_i32_u(d)
	aK = m.G1
	Fn217(m, aK+3518, d+16, z+526404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	az = r + 4
	if az != l7+l8<<2 {
		r = az
		y = x
		k = T
		goto o
	}
	goto e
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bn == 0 {
		x = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if l12 != 0 {
		S = s
		goto c
	}
	x = s
	goto b
q:
	Fn1259(m, b+8)
	a = m.M
	goto d
r:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(o) <= uint32(a7-u) {
		goto u
	}
	a8 = m.G0
	h = a8 - 16
	m.G0 = h
	H = o + u
	if uint32(o) <= uint32(H) {
		goto v
	}
	ag = 0
	Fn257(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto g
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2030(m, b+120, l1, l2, p, l5, a4, l10, l11)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a5 == -1 {
		goto d
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto g
f:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn2213(m, b+120, aN+8, 1, k, l4)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == -1 {
		goto y
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	goto a
p:
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	W = 8
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn1889(m, b+W, aL+W, b+4, l4)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aM + 1 {
	case 0:
		goto x
	case 1:
		goto t
	default:
		goto w
	case 3:
		goto q
	}
y:
	if A == 0 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B != aO {
		goto i
	}
	aP = m.G0
	f = aP - 16
	m.G0 = f
	C = 4
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	Z = Y << 1
	if uint32(C) < uint32(Z) {
		goto A
	}
	D = C
B:
	aa = 4
	Fn3040(m, f+C, Y, aQ, D, aa, aa)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR != 1 {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
D:
	t = m.Env.Malloc(m, int32(48))
	a = m.M
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(k)
	n = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(j))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bA
	E = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if E != aW {
		goto j
	}
	aX = m.G0
	g = aX - 16
	m.G0 = g
	F = 4
	ac = *(*int32)(unsafe.Add(a, uint32(l6)))
	aY = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ad = ac << 1
	if uint32(F) < uint32(ad) {
		goto E
	}
	G = F
F:
	Fn259(m, g+F, ac, aY, G, 8, 72)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aZ != 1 {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a0, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = B + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aV+B<<2))) = A
	if l12 == 0 {
		x = l
		goto b
	}
	S = l
	goto c
A:
	D = Z
	goto B
C:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aU
	m.G0 = f + 16
	goto i
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	c = a3 + E*72
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	bB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bG
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = E + ae
	if l12 != 0 {
		S = l
		goto c
	}
	x = l
	goto b
E:
	G = ad
	goto F
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = G
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a2
	m.G0 = g + 16
	goto j
k:
	if a6 == 0 {
		goto H
	}
	m.Env.Free(m, af)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = au
	goto d
l:
	aj = 72
	bf = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aB = base.I64_extend_i32_u(k)
	N = bf + L*aj
	O = af
	ak = L
	al = o * aj
I:
	base.MemoryCopy(m, b+120, O, int32(72))
	am = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if am == -1 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if P != am {
		goto m
	}
	bg = m.G0
	i = bg - 16
	m.G0 = i
	Q = 4
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ao = an << 1
	if uint32(Q) < uint32(ao) {
		goto K
	}
	R = Q
L:
	Fn259(m, i+Q, an, bh, R, 8, 16)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bi != 1 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bj, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if o == 0 {
		au = u
		goto k
	}
	L = u
	goto l
N:
	be = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	L = be
	goto l
v:
	I = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l6)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ai = ah << 1
	if uint32(H) < uint32(ai) {
		goto O
	}
	J = H
P:
	if uint32(J) < uint32(I) {
		goto Q
	}
	K = J
R:
	Fn259(m, h+I, ah, a9, K, 8, 72)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ba != 1 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	J = ai
	goto P
Q:
	K = I
	goto R
S:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = K
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bd
	m.G0 = h + 16
	goto N
T:
	au = as
	goto k
n:
	w = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = b + 48
	base.MemoryCopy(m, ar, b+120, w)
	base.MemoryCopy(m, N, ar, w)
	as = ak + 1
	at = al + -72
	if at != 0 {
		N = N + w
		O = O + w
		ak = as
		al = at
		goto I
	}
	goto T
J:
	v = m.Env.Malloc(m, int32(48))
	a = m.M
	if v == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	aq = 1
	goto n
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ap = bm + P<<4
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ap))) = 2
	aq = P + 1
	goto n
K:
	R = ao
	goto L
M:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bl
	m.G0 = i + 16
	goto m
}
func Fn2027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aH, b, V, W, aI, aJ, aK, aL, j, p, q, r, e, z, k, X int32
	var aM, s, Y, Z, aN, d, aa, ab, A, ac, aO, aP, l, aQ, B, ad int32
	var C, aR, aS, f, D, ae, aT, af, E, ag, aU, aV, aW, aX, aY, ah int32
	var t, n, F, aZ, a0, g, G, ai, a1, aj, H, a2, a3, a4, a5, a6 int32
	var c, ak, a7, a8, a9, al, o, ba, u, bb, h, I, am, J, an, bc int32
	var ao, K, L, bd, be, bf, bg, bh, N, ap, bi, O, P, aq, ar, as int32
	var Q, bj, i, R, at, bk, au, S, bl, bm, bn, bo, bp, av, v, aw int32
	var w, ax, ay, az, aA, aB, aC, aD, aE, T, U, bq, x, y, aF int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, aG int64
	aH = m.G0
	b = aH - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l9)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l9)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(l9)+24))
	j = b + 128
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = b + 176
	r = l7
	e = aJ
	z = aK
	k = aL
n:
	X = k + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+24)) = X
	aM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aM != -1 {
		l = z
		goto f
	}
	s = z + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+20)) = s
	Y = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(W) < uint32(Y) {
		goto o
	}
	Z = Y
p:
	if uint32(Z) <= uint32(e) {
		l = s
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(V)+12))
	d = *(*int32)(unsafe.Add(a, uint32(aN+e<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
q:
	ab = 1
	A = e + ab
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	ac = 8
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn1889(m, b+ac, aO+ac, b+4, l4)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aP + ab {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 3:
		goto t
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
u:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aF = r + 4
	if aF != l7+l8<<2 {
		r = aF
		e = x
		z = y
		k = X
		goto n
	}
	goto e
c:
	bq = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bq == 0 {
		x = T
		y = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if l12 != 0 {
		T = A
		U = s
		goto c
	}
	x = A
	y = s
	goto b
t:
	Fn1259(m, b+8)
	a = m.M
	goto d
v:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(o) <= uint32(ba-u) {
		goto x
	}
	bb = m.G0
	h = bb - 16
	m.G0 = h
	I = o + u
	if uint32(o) <= uint32(I) {
		goto y
	}
	am = 0
	Fn257(m, am, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2030(m, b+120, l1, l2, p, l5, a7, l10, l11)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a8 == -1 {
		goto d
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto u
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn2213(m, b+120, aQ+8, 1, k, l4)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == -1 {
		goto z
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto a
o:
	Z = W
	goto p
z:
	if B == 0 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l5)))
	if C != aR {
		goto h
	}
	aS = m.G0
	f = aS - 16
	m.G0 = f
	D = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	af = ae << 1
	if uint32(D) < uint32(af) {
		goto B
	}
	E = D
C:
	ag = 4
	Fn3040(m, f+D, ae, aT, E, ag, ag)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aU != 1 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
E:
	t = m.Env.Malloc(m, int32(48))
	a = m.M
	if t == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(k)
	n = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(j))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bz
	F = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if F != aZ {
		goto i
	}
	a0 = m.G0
	g = a0 - 16
	m.G0 = g
	G = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l6)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aj = ai << 1
	if uint32(G) < uint32(aj) {
		goto F
	}
	H = G
G:
	Fn259(m, g+G, ai, a1, H, 8, 72)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a2 != 1 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a3, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = C + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+C<<2))) = B
	if l12 == 0 {
		x = e
		y = l
		goto b
	}
	T = e
	U = l
	goto c
B:
	E = af
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = E
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aX
	m.G0 = f + 16
	goto h
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	c = a6 + F*72
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	bA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bF
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = F + ak
	if l12 != 0 {
		T = e
		U = l
		goto c
	}
	x = e
	y = l
	goto b
F:
	H = aj
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = H
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a5
	m.G0 = g + 16
	goto i
j:
	if a9 == 0 {
		goto I
	}
	m.Env.Free(m, al)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = aA
	goto d
k:
	ap = 72
	bi = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aG = base.I64_extend_i32_u(k)
	O = bi + N*ap
	P = al
	aq = N
	ar = o * ap
J:
	base.MemoryCopy(m, b+120, P, int32(72))
	as = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if as == -1 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Q != as {
		goto l
	}
	bj = m.G0
	i = bj - 16
	m.G0 = i
	R = 4
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = at << 1
	if uint32(R) < uint32(au) {
		goto L
	}
	S = R
M:
	Fn259(m, i+R, at, bk, S, 8, 16)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bl != 1 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if o == 0 {
		aA = u
		goto j
	}
	N = u
	goto k
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	N = bh
	goto k
y:
	J = 4
	an = *(*int32)(unsafe.Add(a, uint32(l6)))
	bc = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ao = an << 1
	if uint32(I) < uint32(ao) {
		goto P
	}
	K = I
Q:
	if uint32(K) < uint32(J) {
		goto R
	}
	L = K
S:
	Fn259(m, h+J, an, bc, L, 8, 72)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bd != 1 {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, be, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	K = ao
	goto Q
R:
	L = J
	goto S
T:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = L
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bg
	m.G0 = h + 16
	goto O
U:
	aA = ay
	goto j
m:
	w = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = b + 48
	base.MemoryCopy(m, ax, b+120, w)
	base.MemoryCopy(m, O, ax, w)
	ay = aq + 1
	az = ar + -72
	if az != 0 {
		O = O + w
		P = P + w
		aq = ay
		ar = az
		goto J
	}
	goto U
K:
	v = m.Env.Malloc(m, int32(48))
	a = m.M
	if v == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	aw = 1
	goto m
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	av = bp + Q<<4
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	aw = Q + 1
	goto m
L:
	S = au
	goto M
N:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bo
	m.G0 = i + 16
	goto l
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aD, b, aE, aF, aG, aH, aI, aJ, j, p, q, r, e, z, k, V int32
	var aK, s, d, W, X, A, Y, aL, aM, l, aN, B, Z, C, aO, aP int32
	var f, D, aa, aQ, ab, E, ac, aR, aS, aT, aU, aV, ad, t, n, F int32
	var aW, aX, g, G, ae, aY, af, H, aZ, a0, a1, a2, a3, c, ag, a4 int32
	var a5, a6, ah, o, a7, u, a8, h, I, ai, J, aj, a9, ak, K, L int32
	var ba, bb, bc, bd, be, N, al, bf, O, P, am, an, ao, Q, bg, i int32
	var R, ap, bh, aq, S, bi, bj, bk, bl, bm, ar, v, as, w, at, au int32
	var av, aw, ax, ay, az, aA, T, U, bn, x, y, aB int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, aC int64
	aD = m.G0
	b = aD - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l9)))
	aH = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l9)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l9)+24))
	j = b + 128
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = b + 176
	r = l7
	e = aH
	z = aI
	k = aJ
n:
	V = k + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+24)) = V
	aK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aK != -1 {
		l = z
		goto f
	}
	s = z + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+20)) = s
	if uint32(aF) <= uint32(e) {
		l = s
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(aE+16+e<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
o:
	X = 1
	A = e + X
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	Y = 8
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn1889(m, b+Y, aL+Y, b+4, l4)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aM + X {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
s:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aB = r + 4
	if aB != l7+l8<<2 {
		r = aB
		e = x
		z = y
		k = V
		goto n
	}
	goto e
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bn == 0 {
		x = T
		y = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if l12 != 0 {
		T = A
		U = s
		goto c
	}
	x = A
	y = s
	goto b
r:
	Fn1259(m, b+8)
	a = m.M
	goto d
t:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(o) <= uint32(a7-u) {
		goto v
	}
	a8 = m.G0
	h = a8 - 16
	m.G0 = h
	I = o + u
	if uint32(o) <= uint32(I) {
		goto w
	}
	ai = 0
	Fn257(m, ai, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2030(m, b+120, l1, l2, p, l5, a4, l10, l11)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a5 == -1 {
		goto d
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto s
f:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn2213(m, b+120, aN+8, 1, k, l4)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z != -1 {
		bo = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bo
		bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bp
		bq = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bq
		br = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
		*(*int32)(unsafe.Add(a, uint32(l0))) = Z
		goto a
	}
	if B == 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if C != aO {
		goto h
	}
	aP = m.G0
	f = aP - 16
	m.G0 = f
	D = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ab = aa << 1
	if uint32(D) < uint32(ab) {
		goto y
	}
	E = D
z:
	ac = 4
	Fn3040(m, f+D, aa, aQ, E, ac, ac)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR != 1 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
B:
	t = m.Env.Malloc(m, int32(48))
	a = m.M
	if t == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(k)
	n = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(j))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bw
	F = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if F != aW {
		goto i
	}
	aX = m.G0
	g = aX - 16
	m.G0 = g
	G = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l6)))
	aY = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	af = ae << 1
	if uint32(G) < uint32(af) {
		goto C
	}
	H = G
D:
	Fn259(m, g+G, ae, aY, H, 8, 72)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aZ != 1 {
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a0, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = C + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(aV+C<<2))) = B
	if l12 == 0 {
		x = e
		y = l
		goto b
	}
	T = e
	U = l
	goto c
y:
	E = ab
	goto z
A:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = E
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aU
	m.G0 = f + 16
	goto h
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	c = a3 + F*72
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	bx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bC
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = F + ag
	if l12 != 0 {
		T = e
		U = l
		goto c
	}
	x = e
	y = l
	goto b
C:
	H = af
	goto D
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = H
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = a2
	m.G0 = g + 16
	goto i
j:
	if a6 == 0 {
		goto F
	}
	m.Env.Free(m, ah)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = aw
	goto d
k:
	al = 72
	bf = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aC = base.I64_extend_i32_u(k)
	O = bf + N*al
	P = ah
	am = N
	an = o * al
G:
	base.MemoryCopy(m, b+120, P, int32(72))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ao == -1 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Q != ao {
		goto l
	}
	bg = m.G0
	i = bg - 16
	m.G0 = i
	R = 4
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq = ap << 1
	if uint32(R) < uint32(aq) {
		goto I
	}
	S = R
J:
	Fn259(m, i+R, ap, bh, S, 8, 16)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bi != 1 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bj, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if o == 0 {
		aw = u
		goto j
	}
	N = u
	goto k
L:
	be = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	N = be
	goto k
w:
	J = 4
	aj = *(*int32)(unsafe.Add(a, uint32(l6)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ak = aj << 1
	if uint32(I) < uint32(ak) {
		goto M
	}
	K = I
N:
	if uint32(K) < uint32(J) {
		goto O
	}
	L = K
P:
	Fn259(m, h+J, aj, a9, L, 8, 72)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ba != 1 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	K = ak
	goto N
O:
	L = J
	goto P
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = L
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bd
	m.G0 = h + 16
	goto L
R:
	aw = au
	goto j
m:
	w = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	at = b + 48
	base.MemoryCopy(m, at, b+120, w)
	base.MemoryCopy(m, O, at, w)
	au = am + 1
	av = an + -72
	if av != 0 {
		O = O + w
		P = P + w
		am = au
		an = av
		goto G
	}
	goto R
H:
	v = m.Env.Malloc(m, int32(48))
	a = m.M
	if v == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	as = 1
	goto m
l:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ar = bm + Q<<4
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ar))) = 2
	as = Q + 1
	goto m
I:
	S = aq
	goto J
K:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bl
	m.G0 = i + 16
	goto l
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, e, p, N, q, l, O, P, Q, R, S, n, r, T, s int32
	var c, U, V, W, t, u, X, f, v, Y, Z, w, x, aa, ab, y int32
	var ac, g, z, ad, A, B, C, D, ae, d, i, j, k, E, af, h int32
	var o, F, ag, ah, ai, G, H, I, J, K int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	L = m.G0
	b = L - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	Fn1889(m, b+72, l4, b+4, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == -1 {
		goto g
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
h:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	if K != 0 {
		goto a
	}
i:
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
a:
	m.G0 = b + 128
	return
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = m.Env.PySet_Add(m, N, e)
	a = m.M
	if q != -1 {
		goto j
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto k
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	if Q == 2 {
		goto l
	}
	Fn187(m, b+127)
	a = m.M
l:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	if P == S {
		goto m
	}
	n = b + 80
	r = 0
	T = m.G0
	s = 48
	c = T - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(r)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(U)
	Fn3039(m, c+36, c+47)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aq
	m.G0 = c + s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
n:
	av = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
j:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if 0 < W {
		goto o
	}
	Fn224(m, e)
	a = m.M
b:
	if q != -1 {
		goto p
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	X = m.G7
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if Y == 3 {
		goto r
	}
	Z = Fn612(m, b+40)
	a = m.M
	y = Z
s:
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
t:
	ad = m.Env.PyErr_GivenExceptionMatches(m, g, f)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if ad != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aK
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ae
	goto h
v:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = m.G1
	Fn217(m, I+211140, 81, I+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+40)
	a = m.M
	goto n
o:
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
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa != 1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		goto f
	}
	y = b + 64
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	if x != 0 {
		goto a
	}
	goto i
u:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto v
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < 1073741824 {
		goto w
	}
	j = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	E = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F == 0 {
		goto y
	}
	m.T0[F].(func(*base.Module, int32))(m, o)
	a = m.M
y:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ag == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	k = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	if i == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto c
x:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	if !(0 < ai) {
		Fn224(m, h)
		a = m.M
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn2065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, aX, b, E, Y, F, n, Z, aY, o, p, q, aa, r, aZ, ab int32
	var ac, s, a0, c, G, ad, a1, ae, H, a2, a3, a4, a5, I, a6, a7 int32
	var j, t, af, ag, J, a8, ah, ai, a9, u, ba, d, K, aj, bb, ak int32
	var L, bc, bd, be, bf, bg, al, am, bh, an, k, ao, bi, ap, aq, bj int32
	var v, bk, e, N, ar, bl, as, O, bm, bn, bo, bp, bq, at, br, au int32
	var l, av, P, bs, aw, ax, bt, w, bu, f, Q, ay, bv, az, R, bw int32
	var bx, by, bz, bA, aA, bB, aB, i, x, aC, bC, bD, y, bE, g, S int32
	var aD, bF, aE, T, bG, bH, bI, bJ, z, aF, aG, U, bK, aH, aI, bL int32
	var A, bM, h, V, aJ, bN, aK, W, bO, bP, bQ, bR, bS, aL, bT, aM int32
	var aN, bU, X, B, bV, aO, C, bW, bX, aP, bY, aQ, aR int32
	var aS, bZ, aT, b0, aU, b1, aV, b2, b3, aW, b4 int64
	D = 0
	aX = m.G0
	b = aX - 128
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = 3600
	F = base.I32_div_s(E, Y)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	n = E - F*Y
	Z = 60
	aY = base.I32_div_s(base.I32_extend16_s(n), Z)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_extend16_s(aY)
	o = base.I32_rem_s(E, Z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17179869184
	if q == D {
		j = D
		t = F
		af = 4
		goto a
	}
	aa = m.G1
	r = 1
	aZ = base.B2i32(q != r)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	if q != r {
		goto m
	}
	ab = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = m.G2
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(ac+8)<<(uint(aS)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(ac+65)<<(uint(aS)%64) | base.I64_extend_i32_u(b+28)
	Fn214(m, b+44, aa+303, b+112)
	a = m.M
	s = b + 32
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	G = 4
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ae = ad << 1
	if uint32(G) < uint32(ae) {
		goto o
	}
	H = G
p:
	Fn3691(m, c+G, ad, a1, H, 4, 12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a2 != 1 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, a3, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if t == 0 {
		k = j
		goto b
	}
	ag = m.G1
	J = 1
	a8 = base.B2i32(t != J)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if t != J {
		goto r
	}
	ah = J
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = m.G2
	aT = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(ai+8)<<(uint(aT)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(ai+65)<<(uint(aT)%64) | base.I64_extend_i32_u(b+12)
	Fn214(m, b+56, ag+316, b+112)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != a9 {
		al = af
		goto c
	}
	u = b + 32
	ba = m.G0
	d = ba - 16
	m.G0 = d
	K = 4
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ak = aj << 1
	if uint32(K) < uint32(ak) {
		goto t
	}
	L = K
u:
	Fn3691(m, d+K, aj, bb, L, 4, 12)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bc != 1 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = aa + 211319
	goto n
w:
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(I))) = bZ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = r
	t = a7
	af = I
	goto a
o:
	H = ae
	goto p
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a5
	m.G0 = c + 16
	goto w
b:
	if uint32((n+59)&65535) < 119 {
		l = k
		goto d
	}
	ao = m.G1
	bi = base.B2i32(uint32((n+-120)&65535) < 65476)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	if uint32((n+-120)&65535) < 65476 {
		goto x
	}
	ap = 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = m.G2
	aU = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(aq+8)<<(uint(aU)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(aq+65)<<(uint(aU)%64) | base.I64_extend_i32_u(b+16)
	Fn214(m, b+68, ao+325, b+112)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != bj {
		goto e
	}
	v = b + 32
	bk = m.G0
	e = bk - 16
	m.G0 = e
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	as = ar << 1
	if uint32(N) < uint32(as) {
		goto z
	}
	O = N
A:
	Fn3691(m, e+N, ar, bl, O, 4, 12)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bm != 1 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, bn, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ah = ag + 211319
	goto s
c:
	am = al + j*12
	bh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bh
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(am))) = b0
	an = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	k = an
	goto b
C:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = bg
	goto c
t:
	L = ak
	goto u
v:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bf
	m.G0 = d + 16
	goto C
d:
	if o == 0 {
		i = l
		goto f
	}
	av = m.G1
	P = 1
	bs = base.B2i32(o != P)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	if o != P {
		goto D
	}
	aw = P
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = m.G2
	aV = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(ax+8)<<(uint(aV)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(ax+65)<<(uint(aV)%64) | base.I64_extend_i32_u(b+20)
	Fn214(m, b+80, av+352, b+112)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l != bt {
		goto g
	}
	w = b + 32
	bu = m.G0
	f = bu - 16
	m.G0 = f
	Q = 4
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	az = ay << 1
	if uint32(Q) < uint32(az) {
		goto F
	}
	R = Q
G:
	Fn3691(m, f+Q, ay, bv, R, 4, 12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bw != 1 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, bx, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ap = ao + 211319
	goto y
e:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = bq + k*12
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(at))) = b1
	br = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = br
	au = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	l = au
	goto d
z:
	O = as
	goto A
B:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bp
	m.G0 = e + 16
	goto e
f:
	if p != 0 {
		goto I
	}
	if i != 0 {
		aN = i
		goto h
	}
	x = m.Env.Malloc(m, int32(9))
	a = m.M
	if x == 0 {
		goto J
	}
	aC = m.G1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(bC)
	b3 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(x))) = b3
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bD != 0 {
		goto i
	}
	y = b + 32
	bE = m.G0
	g = bE - 16
	m.G0 = g
	S = 4
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aE = aD << 1
	if uint32(S) < uint32(aE) {
		goto K
	}
	T = S
L:
	Fn3691(m, g+S, aD, bF, T, 4, 12)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bG != 1 {
		goto M
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, bH, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aw = av + 211319
	goto E
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = bA + l*12
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(aA))) = b2
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bB
	aB = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	i = aB
	goto f
F:
	R = az
	goto G
H:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bz
	m.G0 = f + 16
	goto g
J:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bV = m.G1
	Fn416(m, l0, B, X, bV+205859, 5)
	a = m.M
	aO = X
	C = B
N:
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if bW == 0 {
		goto O
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C+4)))
	m.Env.Free(m, bX)
	a = m.M
O:
	aP = aO + -1
	if aP != 0 {
		aO = aP
		C = C + 12
		goto N
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bY == 0 {
		goto P
	}
	m.Env.Free(m, B)
	a = m.M
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
k:
	m.G0 = b + 128
	return
h:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = aN
	B = bU
	goto j
I:
	aG = m.G1
	U = 1
	bK = base.B2i32(p != U)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	if p != U {
		goto Q
	}
	aH = U
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = m.G2
	aW = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(aI+8)<<(uint(aW)%64) | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(aI+65)<<(uint(aW)%64) | base.I64_extend_i32_u(b+24)
	Fn214(m, b+92, aG+336, b+112)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i != bL {
		goto l
	}
	A = b + 32
	bM = m.G0
	h = bM - 16
	m.G0 = h
	V = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aK = aJ << 1
	if uint32(V) < uint32(aK) {
		goto S
	}
	W = V
T:
	Fn3691(m, h+V, aJ, bN, W, 4, 12)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bO != 1 {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = 9
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	X = 1
	B = z
	goto j
K:
	T = aE
	goto L
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bJ
	m.G0 = g + 16
	goto i
Q:
	aH = aG + 211319
	goto R
l:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aL = bS + i*12
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(aL))) = b4
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bT
	aM = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = aM
	goto h
S:
	W = aK
	goto T
U:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bR
	m.G0 = h + 16
	goto l
}
func Fn2111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aj, d, I, ak, al, p, u, n, o, am, an, ao, b, c, f int32
	var ap, aq, ar, as, at, J, au, av, aw, ax, K, ay, L, az, aA, aB int32
	var q, r, aC, z, aD, A, aE, aF, N, j, e, g, O, P, B, aG int32
	var Q, R, aH, aI, aJ, S, aK, aL, aM, T, C, U, aN, aO, aP, aQ int32
	var h, v, w, s, aR, V, aS, W, X, Y, aT, D, aU, i, Z, aa int32
	var aV, ab, k, aW, aX, aY, aZ, a0, ac, x, ad, a1, l, E, ae, af int32
	var a2, ag, ah, F, G, a3, a4, a5, a6, a7, H, a8, y, a9 int32
	var ai int64
	_ = ap
	t = l1
	aj = m.G0
	d = aj - 32
	m.G0 = d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if I != 0 {
		goto w
	}
	y = 1
e:
	m.G0 = d + 32
	return y
k:
	a9 = m.G1
	Fn2784(m, c, b, 0, f, a9+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if I == 1 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = ak
	c = al
y:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	ap = base.B2i32(uint32(f) < uint32(b))
	if uint32(f) < uint32(b) {
		goto z
	}
	if f == b {
		goto l
	}
	goto k
x:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(o) < uint32(n) {
		goto b
	}
	if uint32(p) < uint32(o) {
		goto b
	}
	if n == p {
		goto m
	}
	if n == 0 {
		goto A
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(u+n))))
	if am <= -65 {
		goto b
	}
A:
	if o == p {
		goto m
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(u+o))))
	if an <= -65 {
		goto b
	}
m:
	if o != n {
		b = p
		c = u
		goto y
	}
	y = 1
	goto e
b:
	ao = m.G1
	Fn2784(m, u, p, n, o, ao+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = d + 8
	switch f + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
c:
	q = c
	r = 0
d:
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(r)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	z = 1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	A = (aC ^ z | base.B2i32(t&65535 != aD)) & z
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if aE != z {
		goto F
	}
	if A == 0 {
		goto G
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	N = 65535
	if aF&N != t&N {
		goto n
	}
a:
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(A)
	y = 0
	goto e
l:
	if f != 4 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 1701603686 {
		goto o
	}
	y = 1
	goto e
z:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if aq < -64 {
		goto k
	}
	goto l
o:
	if uint32(f) < uint32(b) {
		goto H
	}
	if f == b {
		goto f
	}
I:
	at = m.G1
	Fn2784(m, c, b, 0, f, at+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	as = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if -65 < as {
		goto f
	}
	goto I
p:
	q = 80
	r = 1
	goto d
C:
	K = 1
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	L = c + 2
	az = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if (ay^29559|(az^115))&65535 != 0 {
		goto J
	}
	q = 443
	r = K
	goto d
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if aw^1886680168|(ax^115) != 0 {
		goto c
	}
	q = 443
	r = 1
	goto d
B:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if av == 29559 {
		goto p
	}
	goto c
D:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au != 1886680168 {
		goto c
	}
	goto p
J:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if (aA^29798|(aB^112))&65535 != 0 {
		goto c
	}
	q = 21
	r = K
	goto d
g:
	h = b - j
	if b == j {
		w = 1
		goto q
	}
	v = m.Env.Malloc(m, h)
	a = m.M
	if v == 0 {
		goto K
	}
	if h == 0 {
		w = v
		goto q
	}
	base.MemoryCopy(m, v, c+j, h)
	w = v
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(b) < uint32(s) {
		goto r
	}
	if s == 0 {
		goto h
	}
	if uint32(b) <= uint32(s) {
		goto h
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(c+s))))
	if -65 < aR {
		goto h
	}
	V = m.G1
	Fn217(m, V+475900, 97, V+596616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if e == 0 {
		goto j
	}
	if uint32(b) <= uint32(e) {
		goto j
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c+e))))
	if -65 < aM {
		goto j
	}
	T = m.G1
	Fn217(m, T+475743, 89, T+596600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aL = m.G1
	Fn2784(m, c, b, j, b, aL+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(c+j))))
	if -65 < aK {
		goto g
	}
	goto s
G:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e) <= uint32(b) {
		goto M
	}
	O = 0
	P = e
N:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	B = d + 16
	aG = m.G1
	Q = aG + 596600
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if aH != 1 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn241(m, R, aI, b, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(t)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
		goto g
	}
	if uint32(j) < uint32(b) {
		goto L
	}
	if b != j {
		goto s
	}
	goto g
F:
	if A == 0 {
		goto a
	}
	goto n
P:
	if g == 0 {
		goto i
	}
	if uint32(b) <= uint32(g) {
		goto i
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c+g))))
	if -65 < aJ {
		goto i
	}
	S = m.G1
	Fn217(m, S+475697, 93, S+596600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(g) <= uint32(e) {
		goto P
	}
	O = 1
	P = g
	goto N
O:
	Fn241(m, 0, R, b, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	C = b - e
	if e == g {
		goto Q
	}
	if b == e {
		goto t
	}
	if C == 0 {
		goto u
	}
	base.MemoryCopy(m, c+g, c+e, C)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C + g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	U = e - g
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aN != 1 {
		goto R
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO - U
R:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aP != 1 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ - U
	goto a
Q:
	if b == e {
		goto t
	}
	goto u
r:
	aS = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aS+301)<<32 | base.I64_extend_i32_u(d+14)
	W = 16
	X = l0 + W
	Y = m.G1
	aT = Fn421(m, X, Y+596872, Y+420, d+W)
	a = m.M
	if aT == 0 {
		goto S
	}
	D = m.G1
	aU = m.G0
	i = aU - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 475794
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D + 596232
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + 31
	Z = m.G2
	ai = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(ai)%64) | base.I64_extend_i32_u(i+aa)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(ai)%64) | base.I64_extend_i32_u(i)
	aV = m.G1
	Fn217(m, aV+3518, i+16, D+596632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	goto r
K:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aW != 1 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k - ab + aX
T:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aY != 1 {
		goto U
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k - ab + aZ
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(a0-k) < uint32(h) {
		goto V
	}
	if b != j {
		H = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + h
	goto a
v:
	if h == 0 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, a8+H, w, h)
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H + h
	m.Env.Free(m, w)
	a = m.M
	goto a
V:
	ac = 16
	x = l0 + ac
	ad = 1
	a1 = m.G0
	l = a1 - ac
	m.G0 = l
	E = h + k
	if uint32(h) <= uint32(E) {
		goto X
	}
	ae = 0
	Fn257(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = a7
	goto v
X:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ag = 8
	ah = af << 1
	if uint32(E) < uint32(ah) {
		goto Z
	}
	F = E
aa:
	if uint32(F) < uint32(ag) {
		goto ab
	}
	G = F
ac:
	Fn3910(m, l+4, af, a2, G, ad, ad)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a3 != 1 {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, a4, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	F = ah
	goto aa
ab:
	G = ag
	goto ac
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a6
	m.G0 = l + 16
	goto Y
}
func Fn2203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, f, c, D int64
	var az, aA, aB, aC, aD int64
	var aE, b, E, F, aF, aG, q, aH, r, s, x, aI, aJ, aK, aL, G int32
	var H, aM, aN, aO, aP, y, I, aQ, J, K, aR, aS, t, z, aT, L int32
	var u, g, A, aU, N, v, h, B, O, aV, aW, P, w, i, Q, R int32
	var S, aX, aY, aZ, a0, j, k, l, d, n, e, T, U, a1, C, V int32
	var W, o int32
	var a2 float64
	p = 0
	aE = m.G0
	b = aE - 112
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E < 0 {
		goto j
	}
	F = 3
k:
	switch F + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	}
d:
	C = m.Env.Malloc(m, int32(72))
	a = m.M
	if C == 0 {
		goto q
	}
	V = b + 16
	Fn2181(m, V, l1)
	a = m.M
	W = b + 40
	Fn2182(m, W, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	o = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	base.MemoryCopy(m, C, W, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 112
	return
q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
b:
	if n == -1 {
		goto r
	}
	T = d
	U = e
	D = c
	goto g
c:
	if J < 1 {
		d = j
		n = k
		e = l
		c = f
		goto b
	}
	m.Env.Free(m, K)
	a = m.M
	d = j
	n = k
	e = l
	c = f
	goto b
e:
	j = R
	k = S
	l = t
	f = p
	goto c
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, a0)
	a = m.M
	goto e
s:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn194(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l2 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1817(m, b+16, G, H)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM != 1 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch aP + -1 {
	case 0, 1:
		goto w
	default:
	case 13:
		goto x
	}
h:
	Fn1818(m, b+4, G, H)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J == -2 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1817(m, b+16, K, aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aS == 0 {
		goto z
	}
	t = m.Env.Malloc(m, int32(72))
	a = m.M
	if t != 0 {
		goto A
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if l2 != 0 {
		goto d
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	Fn2204(m, b+40, l1, a2)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK == -1 {
		goto B
	}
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
	goto a
C:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	goto a
n:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 0 {
		goto D
	}
	x = 4
i:
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
m:
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	goto a
l:
	if l2 == 0 {
		goto C
	}
	goto d
j:
	F = E ^ -2147483648
	goto k
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = q << 2
	s = m.Env.Malloc(m, r)
	a = m.M
	if s == 0 {
		goto u
	}
	if r == 0 {
		x = s
		goto i
	}
	base.MemoryCopy(m, s, aH, r)
	x = s
	goto i
B:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
A:
	aW = m.G0
	P = 16
	w = aW - P
	m.G0 = w
	Fn2181(m, w, l1)
	a = m.M
	Fn2182(m, b+40, w)
	a = m.M
	m.G0 = w + P
	i = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	Q = -1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	base.MemoryCopy(m, t, b+40, int32(72))
	R = 1
	S = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch aX + Q {
	case 0:
		goto E
	case 1:
		goto F
	default:
		j = R
		k = S
		l = t
		f = p
		goto c
	}
z:
	B = -1
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O == B {
		goto G
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = aV
	k = B
	l = O
	f = as
	goto c
y:
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto s
	}
	aU = m.G0
	N = 16
	v = aU - N
	m.G0 = v
	Fn2181(m, v, l1)
	a = m.M
	Fn2182(m, b+40, v)
	a = m.M
	m.G0 = v + N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	h = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	base.MemoryCopy(m, A, b+40, int32(72))
	T = 1
	U = A
	D = p
	goto g
x:
	z = m.Env.Malloc(m, int32(72))
	a = m.M
	if z == 0 {
		goto t
	}
	aT = m.G0
	L = 16
	u = aT - L
	m.G0 = u
	Fn2181(m, u, l1)
	a = m.M
	Fn2182(m, b+40, u)
	a = m.M
	m.G0 = u + L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	g = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	base.MemoryCopy(m, z, b+40, int32(72))
	d = 1
	n = 0
	e = z
	c = p
	goto b
w:
	if aO == 0 {
		goto h
	}
	m.Env.Free(m, aN)
	a = m.M
	goto h
v:
	y = -1
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != y {
		ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
		d = aQ
		n = y
		e = I
		c = ag
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d = l1
	n = y
	e = -2147483648
	c = ah
	goto b
G:
	at = *(*int64)(unsafe.Add(a, uint32(b)+32))
	j = l1
	k = B
	l = -2147483648
	f = at
	goto c
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aZ != 0 {
		goto f
	}
	goto e
E:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aY == 0 {
		goto e
	}
	goto f
	goto f
}
func Fn2248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cb, l, o, t, e, i, ad, ae, E, af, ag, n, f, cc, p, ah int32
	var F, G, ai, aj, ak, al, H, I, am, an, ao, cd, ap, ce, cf, aq int32
	var b, ar, cg, as, J, at, K, L, au, av, ch, u, aw, N, ax, ci int32
	var ay, O, az, d, aA, P, Q, aB, R, aC, aD, aE, aF, aG, g, S int32
	var cj, aH, T, aI, ck, aJ, cl, cm, aK, c, aL, cn, U, q, aM, V int32
	var W, aN, aO, co, r, aP, cp, aQ, X, aR, cq, cr, cs, aS, aT, aU int32
	var s, aV, ct, h, cu int32
	var cv, Y, Z, aa, cw, aW, aX, v, aY, cx, aZ, cy, cz, cA, cB, a0 int64
	var a1, w, a2, a3, x, a4, j, a5, a6, y, a7, a8, a9, ba, z, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, cC, bt, cD, bu, bv, cE, bw, bx, by, bz, bA, bB, bC, cF, ab int64
	var ac, bD, cG, bE, cH, cI, cJ, cK, bF, bG, A, bH, bI, B, bJ, k int64
	var bK, bL, C, bM, bN, bO, bP, D, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, cL, b8, cM, b9, ca, cN int64
	cb = m.G0
	l = cb - 16
	m.G0 = l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = o + 1
	if t == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = e + 1
	ad = int32(uint32(i) >> 3)
	ae = ad * 7
	if uint32(e) < 8 {
		goto e
	}
	E = ae
f:
	if uint32(t) <= uint32(int32(uint32(E)>>1)) {
		goto g
	}
	af = E + 1
	if uint32(af) < uint32(t) {
		goto h
	}
	ag = af
i:
	Fn293(m, l, 4, ag)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		s = n
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto j
	}
	cv = *(*int64)(unsafe.Add(a, uint32(p)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	ah = o
	F = 0
	G = p
	aa = (cv ^ -1) & -9187201950435737472
k:
	if aa != 0 {
		I = F
		am = G
		v = aa
		goto l
	}
	ai = F
	aj = G
m:
	ak = 8
	al = ai + ak
	H = aj + ak
	cw = *(*int64)(unsafe.Add(a, uint32(H)))
	aW = -9187201950435737472
	aX = cw & aW
	if aX == aW {
		ai = al
		aj = H
		goto m
	}
	I = al
	am = H
	v = aX ^ -9187201950435737472
l:
	an = int32(uint32(base.I32_wrap_i64(base.I64_ctz(v)))>>3) + I
	ao = *(*int32)(unsafe.Add(a, uint32(p-an<<2+-4)))
	cd = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = 8
	ce = *(*int32)(unsafe.Add(a, uint32(ao+ap)))
	aY = 0
	cf = m.G0
	aq = 80
	b = cf - aq
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z ^ 8317987319222330741
	ar = b + ap
	Fn1340(m, ar, cd, ce)
	a = m.M
	cg = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(cg)
	Fn1340(m, ar, b+79, 1)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + aq
	a0 = cz | cy<<56
	a1 = cA ^ a0
	w = 16
	a2 = a1 + cB
	a3 = base.I64_rotl(a1, w) ^ a2
	x = 21
	a4 = aZ + cx
	j = 32
	a5 = a3 + base.I64_rotl(a4, j)
	a6 = base.I64_rotl(a3, x) ^ a5
	y = 13
	a7 = base.I64_rotl(aZ, y) ^ a4
	a8 = a2 + a7
	a9 = a6 + (base.I64_rotl(a8, j) ^ 255)
	ba = base.I64_rotl(a6, w) ^ a9
	z = 17
	bb = a8 ^ base.I64_rotl(a7, z)
	bc = a5 ^ a0 + bb
	bd = ba + base.I64_rotl(bc, j)
	be = base.I64_rotl(ba, x) ^ bd
	bf = bc ^ base.I64_rotl(bb, y)
	bg = bf + a9
	bh = be + base.I64_rotl(bg, j)
	bi = base.I64_rotl(be, w) ^ bh
	bj = bg ^ base.I64_rotl(bf, z)
	bk = bj + bd
	bl = bi + base.I64_rotl(bk, j)
	bm = base.I64_rotl(bi, x) ^ bl
	bn = base.I64_rotl(bj, y) ^ bk
	bo = bn + bh
	bp = bm + base.I64_rotl(bo, j)
	bq = base.I64_rotl(bn, z) ^ bo
	br = base.I64_rotl(bq, y) ^ (bq + bl)
	bs = br + bp
	as = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(bm, w)^bp, x) ^ base.I64_rotl(br, z) ^ base.I64_rotl(bs, j) ^ bs)
	J = n & as
	cC = *(*int64)(unsafe.Add(a, uint32(f+J)))
	bt = cC & -9187201950435737472
	if bt != 0 {
		au = J
		bv = bt
		goto n
	}
	at = J
	K = 8
o:
	L = (at + K) & n
	cD = *(*int64)(unsafe.Add(a, uint32(f+L)))
	bu = cD & -9187201950435737472
	if bu == 0 {
		at = L
		K = K + 8
		goto o
	}
	au = L
	bv = bu
n:
	av = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bv)))>>3) + au) & n
	ch = int32(*(*int8)(unsafe.Add(a, uint32(f+av))))
	if ch < 0 {
		u = av
		goto p
	}
	cE = *(*int64)(unsafe.Add(a, uint32(f)))
	u = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cE&-9187201950435737472))) >> 3)
p:
	aw = int32(uint32(as) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(f+(u+-8)&n+8))) = uint8(aw)
	N = -1
	ax = 2
	ci = *(*int32)(unsafe.Add(a, uint32(p+(an^N)<<(uint(ax)%32))))
	*(*int32)(unsafe.Add(a, uint32(f+(u^N)<<(uint(ax)%32)))) = ci
	ay = ah + N
	if ay != 0 {
		ah = ay
		F = I
		G = am
		aa = (v + -1) & v
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cc - o
	O = -1
	if e == 0 {
		s = O
		goto a
	}
	az = (e<<2 + 11) & -8
	if e+az == -9 {
		s = O
		goto a
	}
	m.Env.Free(m, p-az)
	a = m.M
	s = O
a:
	m.G0 = l + 16
	return s
d:
	aV = m.G1
	ct = m.G0
	h = ct - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV + 86659
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cu)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aV + 522824
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i != 0 {
		goto q
	}
	aU = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU - o
	s = -1
	goto a
e:
	E = e
	goto f
h:
	ag = t
	goto i
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = 0
	P = ad + base.B2i32(i&7 != aA)
	if P == 1 {
		aF = aA
		goto s
	}
	Q = 0
	aB = P & 1073741822
t:
	R = d + Q
	bw = *(*int64)(unsafe.Add(a, uint32(R)))
	bx = -1
	by = 7
	bz = 72340172838076673
	bA = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(R))) = int64(uint64(bw^bx)>>(uint(by)%64))&bz + (bw | bA)
	aC = R + 8
	bB = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = int64(uint64(bB^bx)>>(uint(by)%64))&bz + (bB | bA)
	aD = Q + 16
	aE = aB + -2
	if aE != 0 {
		Q = aD
		aB = aE
		goto t
	}
	if P&1 == 0 {
		goto u
	}
	aF = aD
s:
	aG = d + aF
	bC = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = int64(uint64(bC^-1)>>7)&72340172838076673 + (bC | 9187201950435737471)
u:
	if uint32(i) < 8 {
		goto v
	}
	cF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+i))) = cF
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 0
w:
	S = d + g
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cj != 128 {
		goto c
	}
	aH = 2
	T = d + (g^-1)<<(uint(aH)%32)
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d-g<<(uint(aH)%32)+-4)))
	ck = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = 8
	cl = *(*int32)(unsafe.Add(a, uint32(aI+aJ)))
	bD = 0
	cm = m.G0
	aK = 80
	c = cm - aK
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac ^ 8317987319222330741
	aL = c + aJ
	Fn1340(m, aL, ck, cl)
	a = m.M
	cn = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cn)
	Fn1340(m, aL, c+79, 1)
	a = m.M
	cG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	cI = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aK
	bF = cI | cH<<56
	bG = cJ ^ bF
	A = 16
	bH = bG + cK
	bI = base.I64_rotl(bG, A) ^ bH
	B = 21
	bJ = bE + cG
	k = 32
	bK = bI + base.I64_rotl(bJ, k)
	bL = base.I64_rotl(bI, B) ^ bK
	C = 13
	bM = base.I64_rotl(bE, C) ^ bJ
	bN = bH + bM
	bO = bL + (base.I64_rotl(bN, k) ^ 255)
	bP = base.I64_rotl(bL, A) ^ bO
	D = 17
	bQ = bN ^ base.I64_rotl(bM, D)
	bR = bK ^ bF + bQ
	bS = bP + base.I64_rotl(bR, k)
	bT = base.I64_rotl(bP, B) ^ bS
	bU = bR ^ base.I64_rotl(bQ, C)
	bV = bU + bO
	bW = bT + base.I64_rotl(bV, k)
	bX = base.I64_rotl(bT, A) ^ bW
	bY = bV ^ base.I64_rotl(bU, D)
	bZ = bY + bS
	b0 = bX + base.I64_rotl(bZ, k)
	b1 = base.I64_rotl(bX, B) ^ b0
	b2 = base.I64_rotl(bY, C) ^ bZ
	b3 = b2 + bW
	b4 = b1 + base.I64_rotl(b3, k)
	b5 = base.I64_rotl(b2, D) ^ b3
	b6 = base.I64_rotl(b5, C) ^ (b5 + b0)
	b7 = b6 + b4
	U = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(b1, A)^b4, B) ^ base.I64_rotl(b6, D) ^ base.I64_rotl(b7, k) ^ b7)
	q = e & U
	cL = *(*int64)(unsafe.Add(a, uint32(d+q)))
	b8 = cL & -9187201950435737472
	if b8 != 0 {
		aN = q
		ca = b8
		goto y
	}
	aM = q
	V = 8
z:
	W = (aM + V) & e
	cM = *(*int64)(unsafe.Add(a, uint32(d+W)))
	b9 = cM & -9187201950435737472
	if b9 == 0 {
		aM = W
		V = V + 8
		goto z
	}
	aN = W
	ca = b9
y:
	aO = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ca)))>>3) + aN) & e
	co = int32(*(*int8)(unsafe.Add(a, uint32(d+aO))))
	if co < 0 {
		r = aO
		goto A
	}
	cN = *(*int64)(unsafe.Add(a, uint32(d)))
	r = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cN&-9187201950435737472))) >> 3)
A:
	if uint32((r-q^(g-q))&e) < 8 {
		goto B
	}
	aP = d + r
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = int32(uint32(U) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(d+(r+-8)&e+8))) = uint8(aQ)
	X = d + (r^-1)<<2
	if cp != 255 {
		goto C
	}
	aR = 255
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(g+-8)+8))) = uint8(aR)
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
c:
	if g != e {
		g = g + 1
		goto w
	}
	if uint32(e) < 8 {
		goto D
	}
	aT = ae
E:
	aU = aT
	goto r
v:
	if i == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, d, i)
	goto b
B:
	aS = int32(uint32(U) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(g+-8)+8))) = uint8(aS)
	goto c
C:
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	goto x
D:
	aT = e
	goto E
}
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, u, H, I, v, o, J, w, h, K, L, N, O, P, Q int32
	var x, R, c, j, p, i, d, k, q, e, l, r, f, n, s, y int32
	var z, A int32
	var S, T, U, V, W, X, Y, Z int64
	var aa, B, ab, g, t, ac, C, D, E, F float64
	G = m.G0
	b = G - 48
	m.G0 = b
	Fn2348(m, b+8, l2, l3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == -1 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+24))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
b:
	m.G0 = b + 48
	return
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch J {
	default:
	case 1:
		goto k
	case 2:
		w = v
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if o&1 == 0 {
		g = B
		goto l
	}
	ab = *(*float64)(unsafe.Add(a, uint32(h)+8))
	g = ab
l:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if K&1 == 0 {
		goto n
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == 0 {
		goto o
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ac = m.Env.Round(m, base.F64_div(g, t))
	a = m.M
	if base.F64_gt(base.F64_abs(base.F64_sub(g, base.F64_mul(t, ac))), float64(1e-09)) != 0 {
		goto p
	}
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N == 0 {
		goto q
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	if base.F64_le(g, C) == 0 {
		goto r
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if O == 0 {
		goto s
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	if base.F64_lt(g, D) == 0 {
		goto t
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if P == 0 {
		goto u
	}
	E = *(*float64)(unsafe.Add(a, uint32(l1)+56))
	if base.F64_ge(g, E) == 0 {
		goto v
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if Q == 0 {
		goto w
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)+72))
	if base.F64_gt(g, F) == 0 {
		goto x
	}
w:
	if o&1 != 0 {
		y = h
		goto e
	}
	x = m.Env.PyFloat_FromDouble(m, B)
	a = m.M
	if x != 0 {
		y = x
		goto e
	}
	R = m.G1
	Fn167(m, R+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(w)
	goto d
k:
	if v&255 != 0 {
		goto d
	}
	w = 0
	goto c
a:
	if o == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto b
x:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483629
	Fn2345(m, l0, b+8, l2, l3)
	a = m.M
	goto a
v:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483628
	Fn2345(m, l0, b+8, l2, l3)
	a = m.M
	goto a
t:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto z
	}
	if l3 == 0 {
		s = 1
		goto f
	}
	n = Fn252(m, l3, 1)
	a = m.M
	if n == 0 {
		goto y
	}
	if l3 == 0 {
		s = n
		goto f
	}
	base.MemoryCopy(m, n, l2, l3)
	s = n
f:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
r:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto B
	}
	if l3 == 0 {
		r = 1
		goto g
	}
	l = m.Env.Malloc(m, l3)
	a = m.M
	if l == 0 {
		goto A
	}
	if l3 == 0 {
		r = l
		goto g
	}
	base.MemoryCopy(m, l, l2, l3)
	r = l
g:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
p:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto D
	}
	if l3 == 0 {
		q = 1
		goto h
	}
	k = m.Env.Malloc(m, l3)
	a = m.M
	if k == 0 {
		goto C
	}
	if l3 == 0 {
		q = k
		goto h
	}
	base.MemoryCopy(m, k, l2, l3)
	q = k
h:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto F
	}
	if l3 == 0 {
		p = 1
		goto i
	}
	j = m.Env.Malloc(m, l3)
	a = m.M
	if j == 0 {
		goto E
	}
	if l3 == 0 {
		p = j
		goto i
	}
	base.MemoryCopy(m, j, l2, l3)
	p = j
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	i = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Z
	goto a
}
func Fn2357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, i, H, s, t, u, v, I, J, K, j, w, e, k int32
	var o, L, N, O, c, l, p, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, x, f, g, d, n, q, y, r, aa, h, z, A, ab int32
	var ac, ad, ae, af, B, C, D, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, E int64
	F = m.G0
	b = F - 192
	m.G0 = b
	if l2 == 0 {
		goto g
	}
	G = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(G)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H + 493776
	if l5 != 0 {
		goto h
	}
	s = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b
	Fn2107(m, b+56, b+128, l1, l2)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 2 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch K {
	case 0:
		f = 9
		g = J + 40959
		goto a
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	default:
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
b:
	m.G0 = b + 192
	return
u:
	Fn194(m, 1, l4)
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
	Fn194(m, 1, l4)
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
y:
	r = m.G1
	aa = m.G0
	h = aa - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 461777
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r + 495332
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 191
	z = m.G2
	E = 32
	A = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(z+28)<<(uint(E)%64) | base.I64_extend_i32_u(h+A)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(z+A)<<(uint(E)%64) | base.I64_extend_i32_u(h)
	ab = m.G1
	Fn217(m, ab+3518, h+16, r+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn194(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn194(m, 1, 14)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto v
	}
	if l4 == 0 {
		q = 1
		goto c
	}
	n = m.Env.Malloc(m, l4)
	a = m.M
	if n == 0 {
		goto u
	}
	if l4 == 0 {
		q = n
		goto c
	}
	base.MemoryCopy(m, n, l3, l4)
	q = n
c:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2147483550
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if v == y {
		goto b
	}
	m.Env.Free(m, u)
	a = m.M
	goto b
d:
	f = 40
	g = x
	goto a
t:
	Z = m.G1
	x = Z + 41334
	goto d
s:
	Y = m.G1
	f = 36
	g = Y + 41298
	goto a
r:
	X = m.G1
	f = 29
	g = X + 41269
	goto a
q:
	W = m.G1
	f = 55
	g = W + 41214
	goto a
p:
	V = m.G1
	f = 18
	g = V + 41196
	goto a
o:
	U = m.G1
	x = U + 41156
	goto d
n:
	T = m.G1
	f = 23
	g = T + 41133
	goto a
m:
	S = m.G1
	f = 11
	g = S + 41122
	goto a
l:
	R = m.G1
	f = 88
	g = R + 41034
	goto a
k:
	Q = m.G1
	f = 66
	g = Q + 40968
	goto a
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 4294967296
	N = Fn2093(m, L, b+152)
	a = m.M
	if N != 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	ai = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto x
	}
	if l4 == 0 {
		p = 1
		goto e
	}
	l = m.Env.Malloc(m, l4)
	a = m.M
	if l == 0 {
		goto w
	}
	if l4 == 0 {
		p = l
		goto e
	}
	base.MemoryCopy(m, l, l3, l4)
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483551
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aj
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
g:
	j = m.Env.Malloc(m, int32(14))
	a = m.M
	if j == 0 {
		goto B
	}
	w = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(j)+6)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(j))) = ah
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto A
	}
	if l4 == 0 {
		o = 1
		goto f
	}
	k = m.Env.Malloc(m, l4)
	a = m.M
	if k == 0 {
		goto z
	}
	if l4 == 0 {
		o = k
		goto f
	}
	base.MemoryCopy(m, k, l3, l4)
	o = k
f:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 62277025889
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
h:
	s = b + 148
	goto i
}
func Fn2384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, j, l, q, c, f, R, r, S, T, k, d, aV, n, v, w int32
	var U, V, W, X, Y, x, y, Z, aa, z, ab, A, ac, B, C, ad int32
	var ae, aW, s, af, D, ag, aX, ah, ai, b, aj, E, F, ak, G, al int32
	var am, an, ao, ap, e, H, aY, aq, I, J, ar, K, o, L, as, N int32
	var at, au, aZ, p, av, a0, aw, O, a1, a2, P, ax, a3, a4, ay, g int32
	var a5, a6, az, aA, a7, t, a8, a9, aB, h, ba, bb, aC, bc, i, bd int32
	var be, Q, bf, aD, aE, u, bg, aF, bh, aG, aH, bi, aI, aJ, aK, aL int64
	var aM, aN, aO, bj, bk, aP, bl, aQ, aR, bm, aS, aT int64
	aU = m.G0
	j = aU - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = l + 1
	if q == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = c + 1
	R = int32(uint32(f) >> 3)
	if uint32(c) < 8 {
		goto f
	}
	r = R * 7
g:
	if uint32(q) <= uint32(int32(uint32(r)>>1)) {
		goto h
	}
	S = r + 1
	if uint32(S) < uint32(q) {
		goto i
	}
	T = S
j:
	Fn1114(m, j, 4, T)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		t = k
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto k
	}
	be = *(*int64)(unsafe.Add(a, uint32(n)))
	v = 0
	w = n
	Q = (be ^ -1) & -9187201950435737472
	U = l
l:
	if Q != 0 {
		y = v
		Z = w
		u = Q
		goto m
	}
	V = v
	W = w
n:
	X = 8
	Y = V + X
	x = W + X
	bf = *(*int64)(unsafe.Add(a, uint32(x)))
	aD = -9187201950435737472
	aE = bf & aD
	if aE == aD {
		V = Y
		W = x
		goto n
	}
	y = Y
	Z = x
	u = aE ^ -9187201950435737472
m:
	aa = int32(uint32(base.I32_wrap_i64(base.I64_ctz(u)))>>3) + y
	z = *(*int32)(unsafe.Add(a, uint32(n-aa<<2+-4)))
	if uint32(l2) <= uint32(z) {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+z*20)+8))
	A = ab & k
	bg = *(*int64)(unsafe.Add(a, uint32(d+A)))
	aF = bg & -9187201950435737472
	if aF != 0 {
		ad = A
		aH = aF
		goto p
	}
	ac = A
	B = 8
q:
	C = (ac + B) & k
	bh = *(*int64)(unsafe.Add(a, uint32(d+C)))
	aG = bh & -9187201950435737472
	if aG == 0 {
		ac = C
		B = B + 8
		goto q
	}
	ad = C
	aH = aG
p:
	ae = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aH)))>>3) + ad) & k
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d+ae))))
	if aW < 0 {
		s = ae
		goto r
	}
	bi = *(*int64)(unsafe.Add(a, uint32(d)))
	s = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bi&-9187201950435737472))) >> 3)
r:
	af = int32(uint32(ab) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(d+(s+-8)&k+8))) = uint8(af)
	D = -1
	ag = 2
	aX = *(*int32)(unsafe.Add(a, uint32(n+(aa^D)<<(uint(ag)%32))))
	*(*int32)(unsafe.Add(a, uint32(d+(s^D)<<(uint(ag)%32)))) = aX
	ah = U + D
	if ah != 0 {
		v = y
		w = Z
		Q = (u + -1) & u
		U = ah
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV - l
	ai = -1
	if c == 0 {
		t = ai
		goto a
	}
	m.Env.Free(m, n-(f<<2+4)&-8)
	a = m.M
	t = ai
a:
	m.G0 = j + 16
	return t
e:
	aC = m.G1
	bc = m.G0
	i = bc - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC + 86659
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aC + 522824
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a8 = m.G1
	a9 = m.G0
	aB = 32
	h = a9 - aB
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	ba = m.G2
	aT = base.I64_extend_i32_u(ba+aB) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aT | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aT | base.I64_extend_i32_u(h+12)
	bb = m.G1
	Fn217(m, bb+1375, h+16, a8+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if f == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = 0
	E = R + base.B2i32(f&7 != aj)
	if E == 1 {
		ao = aj
		goto s
	}
	F = 0
	ak = E & 1073741822
t:
	G = b + F
	aI = *(*int64)(unsafe.Add(a, uint32(G)))
	aJ = -1
	aK = 7
	aL = 72340172838076673
	aM = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(G))) = int64(uint64(aI^aJ)>>(uint(aK)%64))&aL + (aI | aM)
	al = G + 8
	aN = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(al))) = int64(uint64(aN^aJ)>>(uint(aK)%64))&aL + (aN | aM)
	am = F + 16
	an = ak + -2
	if an != 0 {
		F = am
		ak = an
		goto t
	}
	if E&1 == 0 {
		goto u
	}
	ao = am
s:
	ap = b + ao
	aO = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = int64(uint64(aO^-1)>>7)&72340172838076673 + (aO | 9187201950435737471)
u:
	if uint32(f) < 8 {
		goto v
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+f))) = bj
d:
	e = 0
w:
	H = b + e
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aY != 128 {
		goto b
	}
	aq = b - e<<2 + -4
	I = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(l2) <= uint32(I) {
		ax = I
		goto x
	}
	J = b + (e^-1)<<2
	ar = I
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1+ar*20)+8))
	o = K & c
	bk = *(*int64)(unsafe.Add(a, uint32(b+o)))
	aP = bk & -9187201950435737472
	if aP != 0 {
		at = o
		aR = aP
		goto z
	}
	L = 8
	as = o
A:
	N = (as + L) & c
	bl = *(*int64)(unsafe.Add(a, uint32(b+N)))
	aQ = bl & -9187201950435737472
	if aQ == 0 {
		L = L + 8
		as = N
		goto A
	}
	at = N
	aR = aQ
z:
	au = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aR)))>>3) + at) & c
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(b+au))))
	if aZ < 0 {
		p = au
		goto B
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	p = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bm&-9187201950435737472))) >> 3)
B:
	if uint32((p-o^(e-o))&c) < 8 {
		goto C
	}
	av = b + p
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = int32(uint32(K) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(b+(p+-8)&c+8))) = uint8(aw)
	O = b + (p^-1)<<2
	if a0 == 255 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(P) < uint32(l2) {
		ar = P
		goto y
	}
	ax = P
x:
	a3 = m.G1
	a4 = m.G0
	ay = 32
	g = a4 - ay
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	a5 = m.G2
	aS = base.I64_extend_i32_u(a5+ay) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aS | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aS | base.I64_extend_i32_u(g+12)
	a6 = m.G1
	Fn217(m, a6+1375, g+16, a3+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = c
	goto g
i:
	T = q
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r - l
	t = -1
	goto a
v:
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, b+8, b, f)
	goto d
b:
	if e != c {
		e = e + 1
		goto w
	}
	goto c
D:
	aA = 255
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(b+(e+-8)&c+8))) = uint8(aA)
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a7
	goto b
C:
	az = int32(uint32(K) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(b+(e+-8)&c+8))) = uint8(az)
	goto b
}
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, d, B, C, j, u, v, D, al, am, an, ao, ap, w, E int32
	var aq, F, G, ar, as, c, H, x, k, I, J, at, e, K, L, l int32
	var f, N, O, n, y, P, au, av, aw, ax, o, p, q, g, h, r int32
	var Q, R, ay int32
	var az, S, T, U, V, W, aA, aB, aC, aD, aE, aF, t, X, Y, Z int64
	var aa, aG, z, ab, ac, ad, ae, aH, A, af, ag, ah, ai, aI, aJ, s int64
	var i, aj int64
	ak = m.G0
	b = ak - 96
	m.G0 = b
	if l1 != 1 {
		goto h
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	C = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = az
	j = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 96
	return
k:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
a:
	if r == -1 {
		goto k
	}
	Q = g
	R = h
	aj = i
	goto e
b:
	if F < 1 {
		g = o
		h = p
		r = q
		i = s
		goto a
	}
	m.Env.Free(m, G)
	a = m.M
	g = o
	h = p
	r = q
	i = s
	goto a
d:
	o = c
	p = I
	q = J
	s = t
	goto b
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.Env.Free(m, ax)
	a = m.M
	goto d
l:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2746(m, 72, 8)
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
i:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1263(m, b+48, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D != -1 {
		al = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = al
		aA = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(b)+68))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(b)+60))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aC
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		goto c
	}
	Fn1817(m, b+24, v, u)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if am != 1 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch ap + -1 {
	case 0, 1:
		goto p
	default:
	case 13:
		goto q
	}
g:
	Fn1818(m, b+12, v, u)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == -2 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1817(m, b+24, G, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as == 0 {
		goto s
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	x = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF
	k = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	X = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	I = 1
	J = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch at + x {
	case 0:
		goto u
	case 1:
	default:
		o = c
		p = I
		q = J
		s = t
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aw != 0 {
		goto f
	}
	goto d
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == 0 {
		goto d
	}
	goto f
s:
	y = -1
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P == y {
		goto v
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = P
	p = au
	q = y
	s = aI
	goto b
r:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	O = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	aH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aH
	n = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = A
	af = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = O
	Q = f
	R = 1
	aj = A
	goto e
q:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	L = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	l = m.G1
	z = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	ab = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = L
	g = e
	h = 1
	r = 0
	i = z
	goto a
p:
	if ao == 0 {
		goto g
	}
	m.Env.Free(m, an)
	a = m.M
	goto g
o:
	w = -1
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != w {
		aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
		aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
		g = E
		h = aq
		r = w
		i = aD
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	g = -2147483648
	h = l2
	r = w
	i = aE
	goto a
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	o = -2147483648
	p = l2
	q = y
	s = aJ
	goto b
}
func Fn2527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, d, j, k, g, l, c, n, ar, i, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, f, as, e, ae, af, h int32
	var at, ag, ah, ai, aj, ak, au, av, aw, ax, al, am, an, ao, ap int64
	aq = m.G0
	b = aq - 48
	m.G0 = b
	if l1 != 1 {
		goto d
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	k = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	g = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 48
	return
g:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ae {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae + 1
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	af = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ax = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ax
	h = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
e:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1263(m, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != -1 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
		au = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aw
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		goto c
	}
	switch l + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
		goto a
	}
b:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ac+-65)&255) < 26 {
		goto o
	}
	ad = 0
p:
	if (ad|ac)&255 != 111 {
		goto a
	}
	f = r
	goto b
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((U+-65)&255) < 26 {
		goto q
	}
	V = 0
r:
	if (V|U)&255 != 116 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((W+-65)&255) < 26 {
		goto s
	}
	X = 0
t:
	if (X|W)&255 != 114 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((Y+-65)&255) < 26 {
		goto u
	}
	Z = 0
v:
	if (Z|Y)&255 != 117 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((aa+-65)&255) < 26 {
		goto w
	}
	ab = 0
x:
	if (ab|aa)&255 != 101 {
		goto a
	}
	f = 1
	goto b
y:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((Q+-65)&255) < 26 {
		goto z
	}
	R = 0
A:
	if (R|Q)&255 != 101 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((S+-65)&255) < 26 {
		goto B
	}
	T = 0
C:
	if (T|S)&255 != 115 {
		goto a
	}
	f = 1
	goto b
D:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((O+-65)&255) < 26 {
		goto E
	}
	P = 0
F:
	if (P|O)&255 != 110 {
		goto a
	}
	f = 1
	goto b
G:
	N = 1
	if i == 49 {
		f = N
		goto b
	}
	switch q + -116 {
	case 0, 5:
		f = N
		goto b
	default:
		goto a
	}
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((B+-65)&255) < 26 {
		goto H
	}
	C = 0
I:
	if (C|B)&255 != 102 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((D+-65)&255) < 26 {
		goto J
	}
	E = 0
K:
	if (E|D)&255 != 97 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((F+-65)&255) < 26 {
		goto L
	}
	G = 0
M:
	if (G|F)&255 != 108 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((H+-65)&255) < 26 {
		goto N
	}
	I = 0
O:
	if (I|H)&255 != 115 {
		goto a
	}
	J = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((K+-65)&255) < 26 {
		goto P
	}
	L = J
Q:
	if (L|K)&255 != 101 {
		goto a
	}
	f = J
	goto b
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((u+-65)&255) < 26 {
		goto R
	}
	v = 0
S:
	switch (v|u)&255 + -111 {
	case 0:
		goto T
	default:
		goto a
	case 10:
		goto y
	}
j:
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((s+-65)&255) < 26 {
		goto U
	}
	t = r
V:
	switch (t|s)&255 + -110 {
	case 0:
		goto n
	case 1:
		goto D
	default:
		goto a
	}
i:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 48 {
		f = 0
		goto b
	}
	o = 0
	if uint32((i+-65)&255) < 26 {
		goto W
	}
	p = o
X:
	q = p | i
	switch q + -102 {
	case 0, 8:
		f = o
		goto b
	default:
		goto G
	}
W:
	p = 32
	goto X
U:
	t = 32
	goto V
T:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((w+-65)&255) < 26 {
		goto Y
	}
	x = 0
Z:
	if (x|w)&255 != 102 {
		goto a
	}
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((z+-65)&255) < 26 {
		goto aa
	}
	A = y
ab:
	if (A|z)&255 == 102 {
		f = y
		goto b
	}
	goto a
R:
	v = 32
	goto S
Y:
	x = 32
	goto Z
aa:
	A = 32
	goto ab
H:
	C = 32
	goto I
J:
	E = 32
	goto K
L:
	G = 32
	goto M
N:
	I = 32
	goto O
P:
	L = 32
	goto Q
E:
	P = 32
	goto F
z:
	R = 32
	goto A
B:
	T = 32
	goto C
q:
	V = 32
	goto r
s:
	X = 32
	goto t
u:
	Z = 32
	goto v
w:
	ab = 32
	goto x
o:
	ad = 32
	goto p
}
func Fn2562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, b, aP, I, R, aQ, S, aR, aS, T, l, z, aT, U, aU, aV int32
	var V, W, X, aW, Y, aX, aY, Z, n, A, aZ, aa, a0, a1, ab, J int32
	var ac, ad, B, ae, af, ag, a2, ah, a3, ai, a4, f, C, D, a5, aj int32
	var a6, a7, t, K, h, a8, a9, ak, E, F, o, i, ba, bb, al, am int32
	var bc, bd, be, bf, an, bg, ao, bh, u, v, g, c, p, bi, ap, bj int32
	var bk, w, L, j, bl, bm, aq, G, H, q, k, bn, bo, ar, as, bp int32
	var bq, br, bs, at, bt, au, bu, x, y, d, r, av, aw, bv, ax, bw int32
	var bx, by, ay, az, bz, aA, aB, aC, bA, aD, bB, bC, aE, aF, bD, aG int32
	var bE, e, aH, bF, N, bG, aI, O, aJ, bH, bI, bJ, bK, s, P, aK int32
	var bL, bM, bN, aL, aM, bO, Q, aN, bP int32
	_, _ = bh, bu
	aO = m.G0
	b = aO - 144
	m.G0 = b
	aP = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if I <= -1 {
		goto n
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = I + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[42]))))
	if aQ == 0 {
		goto o
	}
	Fn186(m)
	a = m.M
o:
	S = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[88]))))
	if aR != 3 {
		goto p
	}
	V = S + 511584
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == X {
		goto j
	}
	aW = m.Env.PyType_IsSubtype(m, W, X)
	a = m.M
	if aW != 0 {
		goto j
	}
	Y = m.G1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[88]))))
	if aX != 3 {
		goto r
	}
	ab = Y + 511584
s:
	J = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ad {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
u:
	B = m.Env.Malloc(m, int32(8))
	a = m.M
	if B == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(B))) = l1
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	af = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag + 526372
	Fn265(m, b+32, ag+326731, 5, b+72)
	a = m.M
	a2 = m.G38
	ah = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ah < 1073741824 {
		goto w
	}
x:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bK == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if aK == 0 {
		goto z
	}
	m.T0[aK].(func(*base.Module, int32))(m, P)
	a = m.M
z:
	bL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bL == 0 {
		goto a
	}
	m.Env.Free(m, P)
	a = m.M
a:
	bO = m.G38
	Q = bO
k:
	aN = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))) = bP + -1
	m.G0 = b + 144
	return Q
w:
	bJ = m.G38
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ah + 1
	goto x
v:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bI = m.G1
	Fn225(m, b+112, bI+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bH = m.G1
	Fn225(m, b+112, bH+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bF = m.G0
	N = bF - 16
	m.G0 = N
	if I != -1 {
		goto C
	}
	bG = m.G2
	aI = 8
	O = m.G1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(bG+aI)<<32 | base.I64_extend_i32_u(O+525684)
	Fn217(m, O+3861, N+aI, O+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aS = m.G0
	T = 16
	l = aS - T
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z + 512436
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z + 67804
	aT = m.G2
	U = 4
	Fn196(m, b+104, z+511544, aT+U, z+40646, 3, l+U)
	a = m.M
	m.G0 = l + T
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU != 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = aV
	goto q
j:
	if uint32(l2) < 6 {
		goto D
	}
	a3 = m.G38
	ai = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741824 <= ai {
		goto a
	}
	a4 = m.G38
	*(*int32)(unsafe.Add(a, uint32(a4))) = ai + 1
	goto a
r:
	aY = m.G0
	Z = 16
	n = aY - Z
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A + 512436
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A + 67804
	aZ = m.G2
	aa = 4
	Fn196(m, b+104, A+511544, aZ+aa, A+40646, 3, n+aa)
	a = m.M
	m.G0 = n + Z
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 != 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = a1
	goto s
D:
	f = l0 + 8
	C = 24
	D = 20
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if a5 != 1 {
		u = C
		v = D
		goto d
	}
	aj = b + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6 != 1 {
		goto E
	}
	ak = l0 + 12
F:
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if uint32(o) < uint32(i) {
		goto e
	}
	if uint32(E) < uint32(o) {
		goto e
	}
	if i == E {
		goto l
	}
	if i == 0 {
		goto G
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(F+i))))
	if ba <= -65 {
		goto e
	}
G:
	if o == E {
		goto l
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(F+o))))
	if bb <= -65 {
		goto e
	}
l:
	al = o - i
	am = F + i
H:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(aj))) = am
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bd != 1 {
		u = 24
		v = 20
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bf != 47 {
		u = 24
		v = 20
		goto d
	}
	an = 76
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if bg == 3 {
		u = 80
		v = an
		goto d
	}
	ao = 80
	bh = Fn567(m, l0+ao, l0+8)
	a = m.M
	u = ao
	v = an
d:
	g = l1 + 8
	c = *(*int32)(unsafe.Add(a, uint32(f+u)))
	p = *(*int32)(unsafe.Add(a, uint32(f+v)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if bi != 1 {
		x = C
		y = D
		goto f
	}
	ap = b + 8
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if bj != 1 {
		goto I
	}
	aq = l1 + 12
J:
	G = *(*int32)(unsafe.Add(a, uint32(g)+24))
	H = *(*int32)(unsafe.Add(a, uint32(g)+20))
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if uint32(q) < uint32(k) {
		goto g
	}
	if uint32(G) < uint32(q) {
		goto g
	}
	if k == G {
		goto m
	}
	if k == 0 {
		goto K
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(H+k))))
	if bn <= -65 {
		goto g
	}
K:
	if q == G {
		goto m
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(H+q))))
	if bo <= -65 {
		goto g
	}
m:
	ar = q - k
	as = H + k
L:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(ap))) = as
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bq != 1 {
		x = C
		y = D
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs != 47 {
		x = C
		y = D
		goto f
	}
	at = 76
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	if bt == 3 {
		x = 80
		y = at
		goto f
	}
	au = 80
	bu = Fn567(m, l1+au, l1+8)
	a = m.M
	x = au
	y = at
f:
	d = *(*int32)(unsafe.Add(a, uint32(g+x)))
	r = *(*int32)(unsafe.Add(a, uint32(g+y)))
	switch l2 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	}
	if uint32(c) < uint32(d) {
		goto R
	}
	av = d
S:
	aw = m.Env.Memcmp(m, p, r, av)
	a = m.M
	bv = m.G31
	if aw != 0 {
		goto T
	}
	ax = c - d
U:
	if ax < 0 {
		goto b
	}
	e = bv
c:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		Q = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
	Q = e
	goto k
e:
	bc = m.G1
	Fn258(m, F, E, i, o, bc+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7 != 0 {
		ak = l0 + 20
		goto F
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	K = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if h == 0 {
		goto h
	}
	if uint32(h) < uint32(t) {
		goto V
	}
	if t == h {
		goto h
	}
W:
	a9 = m.G1
	Fn258(m, K, t, h, t, a9+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = t - h
	am = K + h
	goto H
V:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(K+h))))
	if a8 < -64 {
		goto W
	}
	goto h
g:
	bp = m.G1
	Fn258(m, H, G, k, q, bp+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bk != 0 {
		aq = l1 + 20
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if j == 0 {
		goto i
	}
	if uint32(j) < uint32(w) {
		goto X
	}
	if w == j {
		goto i
	}
Y:
	bm = m.G1
	Fn258(m, L, w, j, w, bm+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ar = w - j
	as = L + j
	goto L
X:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(L+j))))
	if bl < -64 {
		goto Y
	}
	goto i
b:
	bE = m.G19
	e = bE
	goto c
M:
	if uint32(c) < uint32(d) {
		goto Z
	}
	aE = d
aa:
	aF = m.Env.Memcmp(m, p, r, aE)
	a = m.M
	bD = m.G31
	if aF != 0 {
		goto ab
	}
	aG = c - d
ac:
	if 0 < aG {
		e = bD
		goto c
	}
	goto b
ad:
	bB = m.Env.Memcmp(m, p, r, c)
	a = m.M
	bC = m.G31
	if bB == 0 {
		goto b
	}
	e = bC
	goto c
Q:
	if uint32(c) < uint32(d) {
		goto ae
	}
	aB = d
af:
	aC = m.Env.Memcmp(m, p, r, aB)
	a = m.M
	bA = m.G31
	if aC != 0 {
		goto ag
	}
	aD = c - d
ah:
	if -1 < aD {
		goto b
	}
	e = bA
	goto c
P:
	if uint32(c) < uint32(d) {
		goto ai
	}
	ay = d
aj:
	az = m.Env.Memcmp(m, p, r, ay)
	a = m.M
	bz = m.G31
	if az != 0 {
		goto ak
	}
	aA = c - d
al:
	if 0 < aA {
		goto b
	}
	e = bz
	goto c
O:
	if c != d {
		goto b
	}
	bx = m.Env.Memcmp(m, p, r, c)
	a = m.M
	by = m.G31
	if bx != 0 {
		goto b
	}
	e = by
	goto c
N:
	if c == d {
		goto ad
	}
	bw = m.G31
	e = bw
	goto c
R:
	av = c
	goto S
T:
	ax = aw
	goto U
ai:
	ay = c
	goto aj
ak:
	aA = az
	goto al
ae:
	aB = c
	goto af
ag:
	aD = aC
	goto ah
Z:
	aE = c
	goto aa
ab:
	aG = aF
	goto ac
C:
	aJ = m.G1
	Fn217(m, aJ+205296, 125, aJ+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	if !(0 < bN) {
		Fn224(m, s)
		a = m.M
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
}
func Fn2784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, aj, D, ak, E, al, F, c, p, am, an, ao, G, e, ap int32
	var aq, H, ar, I, as, at, f, au, av, J, aw, ax, g, ay, az, K int32
	var aA, aB, h, aC, i, aD, aE, t, q, aF, L, x, aG, N, aH, u int32
	var y, O, P, Q, aI, aJ, j, aK, aL, R, aM, S, aN, T, d, r int32
	var aO, aP, aQ, U, k, aR, aS, V, l, aT, aU, v, s, aV, W, z int32
	var aW, X, aX, w, A, Y, Z, aa, aY, aZ, n, a0, a1, a2, ab, a3 int32
	var a4, o, a5 int32
	var ac, ad, ae, af, B, ag, C, ah int64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if uint32(l1) < uint32(l2) {
		goto j
	}
	if uint32(l1) < uint32(l3) {
		goto k
	}
	if uint32(l3) < uint32(l2) {
		goto l
	}
	if l2 == 0 {
		goto c
	}
	if uint32(l1) <= uint32(l2) {
		goto c
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l0+l2))))
	if -65 < aj {
		goto c
	}
	D = l2 + -1
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0+D))))
	if -65 < ak {
		c = D
		goto m
	}
	E = l2 + -2
	al = int32(*(*int8)(unsafe.Add(a, uint32(l0+E))))
	if -65 < al {
		goto n
	}
	F = l2 + -3
o:
	c = F
m:
	p = l2
p:
	if l1 == p {
		goto q
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(l0+p))))
	if am <= -65 {
		goto r
	}
	i = p
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if uint32(i) < uint32(c) {
		goto a
	}
	if uint32(l1) < uint32(i) {
		goto a
	}
	if c == l1 {
		goto g
	}
	if c == 0 {
		goto t
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l0+c))))
	if aD <= -65 {
		goto a
	}
t:
	if i == l1 {
		goto g
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(l0+i))))
	if aE <= -65 {
		goto a
	}
g:
	if c == i {
		goto h
	}
	t = l0 + c
	q = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if q <= -1 {
		goto u
	}
	u = q & 255
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	y = m.G2
	B = 32
	O = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(y+338)<<(uint(B)%64) | base.I64_extend_i32_u(b+O)
	P = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(y+147)<<(uint(B)%64) | base.I64_extend_i32_u(b+P)
	Q = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(y+Q)<<(uint(B)%64) | base.I64_extend_i32_u(b)
	aI = m.G1
	aJ = m.G0
	j = aJ - Q
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI + 31949
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + O
	Fn2771(m, j+P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a2 = m.G2
	ab = 32
	ah = base.I64_extend_i32_u(a2+ab) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(b+4)
	a3 = m.G1
	a4 = m.G0
	o = a4 - ab
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a3 + 1709
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2771(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2784(m, l0, l1, d, l, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a1 = m.G1
	Fn296(m, a1+76155, 43, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 == 0 {
		goto e
	}
	if uint32(l1) <= uint32(l3) {
		goto e
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l0+l3))))
	if -65 < aL {
		goto e
	}
	R = l3 + -1
	aM = int32(*(*int8)(unsafe.Add(a, uint32(l0+R))))
	if -65 < aM {
		d = R
		goto v
	}
	S = l3 + -2
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l0+S))))
	if -65 < aN {
		goto w
	}
	T = l3 + -3
x:
	d = T
v:
	r = l3
y:
	if l1 == r {
		goto z
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(l0+r))))
	if aO <= -65 {
		goto A
	}
	l = r
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if uint32(l) < uint32(d) {
		goto b
	}
	if uint32(l1) < uint32(l) {
		goto b
	}
	if d == l1 {
		goto i
	}
	if d == 0 {
		goto C
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l0+d))))
	if aT <= -65 {
		goto b
	}
C:
	if l == l1 {
		goto i
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l0+l))))
	if aU <= -65 {
		goto b
	}
i:
	if d == l {
		goto h
	}
	v = l0 + d
	s = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if s <= -1 {
		goto D
	}
	w = s & 255
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	A = m.G2
	C = 32
	Y = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(A+338)<<(uint(C)%64) | base.I64_extend_i32_u(b+Y)
	Z = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(A+147)<<(uint(C)%64) | base.I64_extend_i32_u(b+Z)
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(A+aa)<<(uint(C)%64) | base.I64_extend_i32_u(b+4)
	aY = m.G1
	aZ = m.G0
	n = aZ - aa
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aY + 32031
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + Y
	Fn2771(m, n+Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	az = m.G2
	K = 32
	af = base.I64_extend_i32_u(az+K) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af | base.I64_extend_i32_u(b)
	aA = m.G1
	aB = m.G0
	h = aB - K
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aA + 1246
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	av = m.G2
	J = 32
	ae = base.I64_extend_i32_u(av+J) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae | base.I64_extend_i32_u(b+4)
	aw = m.G1
	ax = m.G0
	g = ax - J
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw + 1709
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ar = m.G2
	I = 32
	ad = base.I64_extend_i32_u(ar+I) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b)
	as = m.G1
	at = m.G0
	f = at - I
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as + 1648
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = E
	goto o
E:
	i = l1
	goto s
r:
	H = p + 1
	if uint32(H) < uint32(l1) {
		p = H
		goto p
	}
	goto E
q:
	an = m.G1
	ao = m.G0
	G = 32
	e = ao - G
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	ap = m.G2
	ac = base.I64_extend_i32_u(ap+G) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ac | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ac | base.I64_extend_i32_u(e+12)
	aq = m.G1
	Fn217(m, aq+1375, e+16, an+521940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn2784(m, l0, l1, c, i, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	L = aF & 63
	x = q & 31
	if !(4294967263 < uint32(q)) {
		u = x<<6 | L
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	N = L<<6 | aG&63
	if !(4294967280 <= uint32(q)) {
		u = N | x<<12
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	u = N<<6 | aH&63 | x<<18&1835008
	goto d
w:
	T = S
	goto x
F:
	l = l1
	goto B
A:
	V = r + 1
	if uint32(V) < uint32(l1) {
		r = V
		goto y
	}
	goto F
z:
	aP = m.G1
	aQ = m.G0
	U = 32
	k = aQ - U
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	aR = m.G2
	ag = base.I64_extend_i32_u(aR+U) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ag | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ag | base.I64_extend_i32_u(k+12)
	aS = m.G1
	Fn217(m, aS+1375, k+16, aP+521940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	W = aV & 63
	z = s & 31
	if !(4294967263 < uint32(s)) {
		w = z<<6 | W
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	X = W<<6 | aW&63
	if !(4294967280 <= uint32(s)) {
		w = X | z<<12
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	w = X<<6 | aX&63 | z<<18&1835008
	goto f
}
func Fn2801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, bn, e, B, R, S, T, U, bo, k, V, W, X, Y, Z, aa int32
	var ab, q, ac, ad, ae, bp, f, C, af, ag, ah, ai, l, aj, ak, al int32
	var am, an, ao, ap, r, aq, ar, as, at, D, bq, E, br, b, bs, bt int32
	var bu, bv, bw, au, bx, by, av, h, bz, bA, aw, F, bB, G, bC, c int32
	var bD, bE, bF, bG, bH, ax, bI, bJ, ay, i, bK, bL, g, az, aA, aB int32
	var aC, aD, n, aE, aF, aG, aH, aI, aJ, aK, s, aL, aM, H, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, aN, I, bX, J, bY, d, bZ int32
	var b0, b1, b2, b3, aO, b4, b5, aP, j, b6, b7 int32
	var o, aQ, b8, aR, b9, t, aS, ca, aT, cb, aU, K, aV, aW, cc, aX int64
	var aY, L, p, aZ, cd, a0, ce, u, a1, cf, a2, cg, a3, N, a4, a5 int64
	var ch, a6, a7, O, v, a8, a9, w, ba, bb, bc, ci, x, bd, cj, y int64
	var be, ck, bf, cl, bg, P, bh, bi, cm, bj, bk, Q, z, bl, bm int64
	_, _, _, _, _, _ = bN, bP, bR, bT, bV, bW
	if uint32(l1) < 8 {
		goto c
	}
	A = l1 & 7
	if A == 0 {
		goto a
	}
	bn = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 41 <= uint32(e) {
		goto d
	}
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
a:
	if l1&8 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 41 <= uint32(g) {
		goto g
	}
	if g != 0 {
		goto h
	}
	H = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = H
f:
	if l1&16 == 0 {
		goto i
	}
	bM = m.G1
	bN = Fn2779(m, l0, bM+85568, 2)
	a = m.M
i:
	if l1&32 == 0 {
		goto j
	}
	bO = m.G1
	bP = Fn2779(m, l0, bO+85576, 3)
	a = m.M
j:
	if l1&64 == 0 {
		goto k
	}
	bQ = m.G1
	bR = Fn2779(m, l0, bQ+85588, 5)
	a = m.M
k:
	if l1&128 == 0 {
		goto l
	}
	bS = m.G1
	bT = Fn2779(m, l0, bS+85608, 10)
	a = m.M
l:
	if l1&256 == 0 {
		goto m
	}
	bU = m.G1
	bV = Fn2779(m, l0, bU+85648, 19)
	a = m.M
m:
	bW = Fn2780(m, l0, l1)
	a = m.M
	return l0
n:
	ax = 40
	bI = m.G1
	bJ = m.G0
	ay = 32
	i = bJ - ay
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	bK = m.G2
	bb = base.I64_extend_i32_u(bK+ay) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bb | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bb | base.I64_extend_i32_u(i+12)
	bL = m.G1
	Fn217(m, bL+1375, i+16, bI+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aw = 0
	F = 40
	bB = m.G1
	G = bB + 521740
	bC = m.G0
	c = bC - 32
	m.G0 = c
	if uint32(F) < uint32(f) {
		goto p
	}
	bD = m.G2
	w = base.I64_extend_i32_u(bD+32) << 32
	if uint32(aw) <= uint32(f) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	bE = m.G1
	Fn217(m, bE+1206, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	au = 40
	bx = m.G1
	by = m.G0
	av = 32
	h = by - av
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au
	bz = m.G2
	a9 = base.I64_extend_i32_u(bz+av) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a9 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a9 | base.I64_extend_i32_u(h+12)
	bA = m.G1
	Fn217(m, bA+1375, h+16, bx+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 0
	D = 40
	bq = m.G1
	E = bq + 521740
	br = m.G0
	b = br - 32
	m.G0 = b
	if uint32(D) < uint32(e) {
		goto s
	}
	bs = m.G2
	v = base.I64_extend_i32_u(bs+32) << 32
	if uint32(at) <= uint32(e) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	bt = m.G1
	Fn217(m, bt+1206, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 41 <= uint32(f) {
		goto o
	}
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	return l0
e:
	B = 2
	R = e << (uint(B) % 32)
	S = R + -4
	T = int32(uint32(S)>>(uint(B)%32)) + 1
	U = T & 3
	bo = *(*int32)(unsafe.Add(a, uint32(bn+85528+A<<(uint(B)%32))))
	o = base.I64_extend_i32_u(int32(uint32(bo) >> (uint(A) % 32)))
	if uint32(S) < 12 {
		ab = l0
		aV = 0
		goto v
	}
	k = l0
	V = T & 2147483644
	aQ = 0
w:
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	aR = b8*o + aQ
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(aR)
	W = k + 4
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	t = 32
	aS = b9*o + int64(uint64(aR)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(aS)
	X = k + 8
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	aT = ca*o + int64(uint64(aS)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(aT)
	Y = k + 12
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	aU = cb*o + int64(uint64(aT)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(aU)
	K = int64(uint64(aU) >> (uint(t) % 64))
	Z = k + 16
	aa = V + -4
	if aa != 0 {
		k = Z
		V = aa
		aQ = K
		goto w
	}
	if U == 0 {
		L = K
		goto x
	}
	ab = Z
	aV = K
v:
	q = ab
	ac = U << 2
	aW = aV
y:
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	aX = cc*o + aW
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(aX)
	aY = int64(uint64(aX) >> 32)
	ad = ac + -4
	if ad != 0 {
		q = q + 4
		ac = ad
		aW = aY
		goto y
	}
	L = aY
x:
	if L == 0 {
		ae = e
		goto z
	}
	if e == 40 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+R))) = base.I32_wrap_i64(L)
	ae = e + 1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ae
	goto a
u:
	C = 2
	p = int64(*(*uint32)(unsafe.Add(a, uint32(bp+85528+l1<<(uint(C)%32)))))
	af = f << (uint(C) % 32)
	ag = af + -4
	ah = int32(uint32(ag)>>(uint(C)%32)) + 1
	ai = ah & 3
	if uint32(ag) < 12 {
		ap = l0
		a4 = 0
		goto A
	}
	l = l0
	aj = ah & 2147483644
	aZ = 0
B:
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	a0 = cd*p + aZ
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(a0)
	ak = l + 4
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	u = 32
	a1 = ce*p + int64(uint64(a0)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(a1)
	al = l + 8
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	a2 = cf*p + int64(uint64(a1)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(al))) = uint32(a2)
	am = l + 12
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	a3 = cg*p + int64(uint64(a2)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(a3)
	N = int64(uint64(a3) >> (uint(u) % 64))
	an = l + 16
	ao = aj + -4
	if ao != 0 {
		l = an
		aj = ao
		aZ = N
		goto B
	}
	if ai == 0 {
		O = N
		goto C
	}
	ap = an
	a4 = N
A:
	r = ap
	aq = ai << 2
	a5 = a4
D:
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	a6 = ch*p + a5
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(a6)
	a7 = int64(uint64(a6) >> 32)
	ar = aq + -4
	if ar != 0 {
		r = r + 4
		aq = ar
		a5 = a7
		goto D
	}
	O = a7
C:
	if O == 0 {
		as = f
		goto E
	}
	if f == 40 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+af))) = base.I32_wrap_i64(O)
	as = f + 1
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = as
	return l0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	bw = m.G1
	Fn217(m, bw+1881, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	bu = m.G2
	a8 = base.I64_extend_i32_u(bu+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8 | base.I64_extend_i32_u(b+8)
	bv = m.G1
	Fn217(m, bv+1881, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	bH = m.G1
	Fn217(m, bH+1881, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	bF = m.G2
	ba = base.I64_extend_i32_u(bF+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba | base.I64_extend_i32_u(c+8)
	bG = m.G1
	Fn217(m, bG+1881, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aO = 40
	b4 = m.G1
	b5 = m.G0
	aP = 32
	j = b5 - aP
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aO
	b6 = m.G2
	bm = base.I64_extend_i32_u(b6+aP) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bm | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bm | base.I64_extend_i32_u(j+12)
	b7 = m.G1
	Fn217(m, b7+1375, j+16, b4+521740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = 0
	I = 40
	bX = m.G1
	J = bX + 521740
	bY = m.G0
	d = bY - 32
	m.G0 = d
	if uint32(I) < uint32(g) {
		goto G
	}
	bZ = m.G2
	z = base.I64_extend_i32_u(bZ+32) << 32
	if uint32(aN) <= uint32(g) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z | base.I64_extend_i32_u(d+8)
	b0 = m.G1
	Fn217(m, b0+1206, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = 2
	aA = g << (uint(az) % 32)
	aB = aA + -4
	aC = int32(uint32(aB)>>(uint(az)%32)) + 1
	aD = aC & 3
	if uint32(aB) < 12 {
		aK = l0
		bh = 0
		goto I
	}
	n = l0
	aE = aC & 2147483644
	bc = 0
J:
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	x = 390625
	bd = ci*x + bc
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(bd)
	aF = n + 4
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	y = 32
	be = cj*x + int64(uint64(bd)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aF))) = uint32(be)
	aG = n + 8
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	bf = ck*x + int64(uint64(be)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(bf)
	aH = n + 12
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(aH))))
	bg = cl*x + int64(uint64(bf)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aH))) = uint32(bg)
	P = int64(uint64(bg) >> (uint(y) % 64))
	aI = n + 16
	aJ = aE + -4
	if aJ != 0 {
		n = aI
		aE = aJ
		bc = P
		goto J
	}
	if aD == 0 {
		Q = P
		goto K
	}
	aK = aI
	bh = P
I:
	s = aK
	aL = aD << 2
	bi = bh
L:
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	bj = cm*390625 + bi
	*(*uint32)(unsafe.Add(a, uint32(s))) = uint32(bj)
	bk = int64(uint64(bj) >> 32)
	aM = aL + -4
	if aM != 0 {
		s = s + 4
		aL = aM
		bi = bk
		goto L
	}
	Q = bk
K:
	if Q == 0 {
		H = g
		goto b
	}
	if g == 40 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+aA))) = base.I32_wrap_i64(Q)
	H = g + 1
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z | base.I64_extend_i32_u(d+8)
	b3 = m.G1
	Fn217(m, b3+1881, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	b1 = m.G2
	bl = base.I64_extend_i32_u(b1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bl | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bl | base.I64_extend_i32_u(d+8)
	b2 = m.G1
	Fn217(m, b2+1881, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ar, n, as, h, at, W, X, o, au, av, Y, p, aw, ax, Z int32
	var q, ay, az, aa, r, aA, aB, ab, s, aC, aD, ac, t, aE, aF, ad int32
	var u, aG, aH, ae, v, aI, aJ, af, w, aK, aL, ag, x, aM, aN, ah int32
	var y, aO, aP, ai, z, aQ, aR, aj, A, aS, aT, ak, B, aU, aV, al int32
	var C, aW, aX, am, D, aY, aZ, an, ao, a0, ap, a1, i, a2, e, b int32
	var f, j int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var aq, c, V, g, k, l int64
	if uint32(l2) < uint32(l3) {
		goto d
	}
	d = l2
e:
	if uint32(l3) < uint32(l2) {
		goto f
	}
	f = d
	g = 0
a:
	j = f
	k = g
	l = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	return
d:
	d = l3
	goto e
f:
	ar = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+201186+n))))
	if as == 0 {
		e = n
		b = l3
		c = 0
		goto b
	}
	E = base.I64_extend_i32_u(n) & 15
	h = d - l3
	if h != 1 {
		goto g
	}
	f = d
	g = E
	goto a
b:
	V = 1
	if e != 46 {
		goto h
	}
	j = b
	k = c
	l = V
	goto c
g:
	at = m.G1
	W = 1
	X = l3 + W
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+201186+o))))
	if au != W {
		e = o
		b = X
		c = E
		goto b
	}
	F = E*10 + base.I64_extend_i32_u(o)&15
	if h == 2 {
		f = d
		g = F
		goto a
	}
	av = m.G1
	Y = l3 + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Y))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+201186+p))))
	if aw != 1 {
		e = p
		b = Y
		c = F
		goto b
	}
	G = F*10 + base.I64_extend_i32_u(p)&15
	if h == 3 {
		f = d
		g = G
		goto a
	}
	ax = m.G1
	Z = l3 + 3
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Z))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+201186+q))))
	if ay != 1 {
		e = q
		b = Z
		c = G
		goto b
	}
	H = G*10 + base.I64_extend_i32_u(q)&15
	if h == 4 {
		f = d
		g = H
		goto a
	}
	az = m.G1
	aa = l3 + 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+201186+r))))
	if aA != 1 {
		e = r
		b = aa
		c = H
		goto b
	}
	I = H*10 + base.I64_extend_i32_u(r)&15
	if h == 5 {
		f = d
		g = I
		goto a
	}
	aB = m.G1
	ab = l3 + 5
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ab))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+201186+s))))
	if aC != 1 {
		e = s
		b = ab
		c = I
		goto b
	}
	J = I*10 + base.I64_extend_i32_u(s)&15
	if h == 6 {
		f = d
		g = J
		goto a
	}
	aD = m.G1
	ac = l3 + 6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ac))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+201186+t))))
	if aE != 1 {
		e = t
		b = ac
		c = J
		goto b
	}
	K = J*10 + base.I64_extend_i32_u(t)&15
	if h == 7 {
		f = d
		g = K
		goto a
	}
	aF = m.G1
	ad = l3 + 7
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ad))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+201186+u))))
	if aG != 1 {
		e = u
		b = ad
		c = K
		goto b
	}
	L = K*10 + base.I64_extend_i32_u(u)&15
	if h == 8 {
		f = d
		g = L
		goto a
	}
	aH = m.G1
	ae = l3 + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ae))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+201186+v))))
	if aI != 1 {
		e = v
		b = ae
		c = L
		goto b
	}
	N = L*10 + base.I64_extend_i32_u(v)&15
	if h == 9 {
		f = d
		g = N
		goto a
	}
	aJ = m.G1
	af = l3 + 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+af))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+201186+w))))
	if aK != 1 {
		e = w
		b = af
		c = N
		goto b
	}
	O = N*10 + base.I64_extend_i32_u(w)&15
	if h == 10 {
		f = d
		g = O
		goto a
	}
	aL = m.G1
	ag = l3 + 10
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ag))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+201186+x))))
	if aM != 1 {
		e = x
		b = ag
		c = O
		goto b
	}
	P = O*10 + base.I64_extend_i32_u(x)&15
	if h == 11 {
		f = d
		g = P
		goto a
	}
	aN = m.G1
	ah = l3 + 11
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ah))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+201186+y))))
	if aO != 1 {
		e = y
		b = ah
		c = P
		goto b
	}
	Q = P*10 + base.I64_extend_i32_u(y)&15
	if h == 12 {
		f = d
		g = Q
		goto a
	}
	aP = m.G1
	ai = l3 + 12
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ai))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+201186+z))))
	if aQ != 1 {
		e = z
		b = ai
		c = Q
		goto b
	}
	R = Q*10 + base.I64_extend_i32_u(z)&15
	if h == 13 {
		f = d
		g = R
		goto a
	}
	aR = m.G1
	aj = l3 + 13
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aj))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+201186+A))))
	if aS != 1 {
		e = A
		b = aj
		c = R
		goto b
	}
	S = R*10 + base.I64_extend_i32_u(A)&15
	if h == 14 {
		f = d
		g = S
		goto a
	}
	aT = m.G1
	ak = l3 + 14
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ak))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+201186+B))))
	if aU != 1 {
		e = B
		b = ak
		c = S
		goto b
	}
	T = S*10 + base.I64_extend_i32_u(B)&15
	if h == 15 {
		f = d
		g = T
		goto a
	}
	aV = m.G1
	al = l3 + 15
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+al))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+201186+C))))
	if aW != 1 {
		e = C
		b = al
		c = T
		goto b
	}
	U = T*10 + base.I64_extend_i32_u(C)&15
	if h == 16 {
		f = d
		g = U
		goto a
	}
	aX = m.G1
	am = l3 + 16
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+am))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+201186+D))))
	if aY != 1 {
		e = D
		b = am
		c = U
		goto b
	}
	aq = U*10 + base.I64_extend_i32_u(D)&15
	if h == 17 {
		f = d
		g = aq
		goto a
	}
	aZ = m.G1
	an = l3 + 17
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+an))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+201186+ao))))
	if a0 != 1 {
		e = ao
		b = an
		c = aq
		goto b
	}
	ap = m.G1
	a1 = m.G0
	i = a1 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 147
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap + 202858
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ap + 524020
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if e == 69 {
		j = b
		k = c
		l = V
		goto c
	}
	if e == 101 {
		j = b
		k = c
		l = V
		goto c
	}
	f = b
	g = c
	goto a
}
func Fn3269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, e, ad, j, ae, N, c, aC, f, u, af, O, g, y, z int32
	var A, ag, aD, aE, P, aF, aG, Q, ah, ai, aH, B, R, aj, aI, S int32
	var aJ, T, aK, U, v, C, aL, ak, w, aM, h, x, aN, aO, k, al int32
	var V, am, an, D, n, ao, aP, E, F, W, G, H, o, p, aQ, q int32
	var i, ap, aR, aS, aT, aU, aV, aW, r, aX, aY, s, aZ, aq, X, I int32
	var ar, J, a0, as, at, t, a1, au, Y, K, av, L, a2, aw, ax, ay int32
	var Z, az, l, d, aa, ab, aA, ac, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb int64
	aB = m.G0
	b = aB - 48
	m.G0 = b
	e = l1
k:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad == 5 {
		goto l
	}
	switch ad {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	}
	j = m.Env.Malloc(m, int32(52))
	a = m.M
	if j == 0 {
		goto t
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = Z
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ae
	az = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(j))) = az
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = Z
	N = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = N
	*(*uint8)(unsafe.Add(a, uint32(j)+50)) = uint8(N)
	*(*uint16)(unsafe.Add(a, uint32(j)+48)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
b:
	m.G0 = b + 48
	return
u:
	Fn194(m, 4, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 4, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = m.G1
	Fn217(m, ay+201954, 35, ay+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2746(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn194(m, 4, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn194(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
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
C:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2746(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 76695845 <= uint32(t) {
		goto h
	}
	if t != 0 {
		goto D
	}
	ax = 4
E:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	Fn3309(m, l0, b+20)
	a = m.M
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 76695845 <= uint32(s) {
		goto h
	}
	if s != 0 {
		goto F
	}
	at = 4
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	Fn3270(m, l0, b+20)
	a = m.M
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e = aY
	goto k
p:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn3269(m, b+20, aS)
	a = m.M
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = m.Env.Malloc(m, int32(28))
	a = m.M
	if r == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aX
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(r))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	Fn3308(m, l0, b)
	a = m.M
	goto b
o:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = m.Env.Malloc(m, int32(52))
	a = m.M
	if i == 0 {
		goto x
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+50)) = uint8(ap)
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = q
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
n:
	D = 1
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP != D {
		goto H
	}
	if n != 0 {
		goto I
	}
	o = D
	p = 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aQ)
	Fn3299(m, l0, b+20)
	a = m.M
	goto b
m:
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = m.Env.Malloc(m, c)
	a = m.M
	if f == 0 {
		goto C
	}
	if c == 0 {
		goto K
	}
	base.MemoryCopy(m, f, aC, c)
K:
	u = b + 20
	if c == 0 {
		goto i
	}
	af = c + -7
	if uint32(c) < uint32(af) {
		goto L
	}
	O = af
M:
	g = 0
N:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	z = base.I32_extend8_s(y)
	if z < 0 {
		goto O
	}
	if ((f+3)&-4-f-g)&3 != 0 {
		goto P
	}
	if uint32(O) <= uint32(g) {
		v = g
		goto j
	}
	A = g
Q:
	ag = f + A
	aD = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if (aD|aE)&-2139062144 != 0 {
		v = A
		goto j
	}
	P = A + 8
	if uint32(P) < uint32(O) {
		A = P
		goto Q
	}
	v = P
j:
	if uint32(c) <= uint32(v) {
		w = v
		goto d
	}
	C = v
R:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(f+C))))
	if aL < 0 {
		w = C
		goto d
	}
	ak = C + 1
	if c != ak {
		C = ak
		goto R
	}
i:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
S:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = m.Env.Malloc(m, int32(52))
	a = m.M
	if h == 0 {
		goto B
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = aa
	x = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	aN = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+49)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	aO = aM ^ x
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(aO)
	am = h
	an = x
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	goto b
q:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	k = m.Env.Malloc(m, int32(52))
	a = m.M
	if k == 0 {
		goto A
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ab
	al = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = al
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(k))) = aA
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = ab
	V = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = V
	*(*uint8)(unsafe.Add(a, uint32(k)+50)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(k)+48)) = uint16(al)
	am = k
	an = V
	goto T
L:
	O = 0
	goto M
d:
	if uint32(w) < uint32(c) {
		g = w
		goto N
	}
	goto i
P:
	w = g + 1
	goto d
O:
	l = 1103806595072
	aF = m.G1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+76202+y))))
	switch aG + -2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
		d = l
	}
a:
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = d | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto S
f:
	w = U + 1
	goto d
e:
	T = g + 2
	if uint32(c) <= uint32(T) {
		d = 0
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	if aK <= -65 {
		U = T
		goto f
	}
	d = 2203318222848
	goto a
X:
	R = int32(*(*int8)(unsafe.Add(a, uint32(f+ai))))
	switch y + -240 {
	case 0:
		goto Y
	default:
	case 4:
		goto Z
	}
	if 2 < uint32((z+15)&255) {
		d = l
		goto a
	}
	if R < -64 {
		goto g
	}
	d = l
	goto a
aa:
	B = int32(*(*int8)(unsafe.Add(a, uint32(f+ah))))
	switch y + -224 {
	case 0:
		goto ab
	default:
	case 13:
		goto ac
	}
	if uint32((z+31)&255) < 12 {
		goto ad
	}
	if z&-2 != -18 {
		d = l
		goto a
	}
	if B < -64 {
		goto e
	}
	d = l
	goto a
ae:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(f+Q))))
	if -65 < aH {
		d = l
		goto a
	}
	U = Q
	goto f
W:
	ai = g + 1
	if uint32(ai) < uint32(c) {
		goto X
	}
	d = 0
	goto a
V:
	ah = g + 1
	if uint32(ah) < uint32(c) {
		goto aa
	}
	d = 0
	goto a
U:
	Q = g + 1
	if uint32(Q) < uint32(c) {
		goto ae
	}
	d = 0
	goto a
ac:
	if -97 < B {
		d = l
		goto a
	}
	goto e
ab:
	if B&-32 == -96 {
		goto e
	}
	d = l
	goto a
ad:
	if B < -64 {
		goto e
	}
	d = l
	goto a
g:
	aj = g + 2
	if uint32(aj) < uint32(c) {
		goto af
	}
	d = 0
	goto a
Z:
	if -113 < R {
		d = l
		goto a
	}
	goto g
Y:
	if uint32((R+112)&255) < 48 {
		goto g
	}
	d = l
	goto a
af:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f+aj))))
	if !(aI <= -65) {
		d = 2203318222848
		goto a
	}
	S = g + 3
	if uint32(c) <= uint32(S) {
		d = 0
		goto a
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(f+S))))
	if aJ < -64 {
		U = S
		goto f
	}
	d = 3302829850624
	goto a
H:
	W = 0
	if n != 0 {
		goto ag
	}
	o = W
	p = 4
	goto c
I:
	E = n << 1
	F = m.Env.Malloc(m, E)
	a = m.M
	if F == 0 {
		goto z
	}
	if E == 0 {
		o = D
		p = F
		goto c
	}
	base.MemoryCopy(m, F, ao, E)
	o = D
	p = F
	goto c
ag:
	G = n << 3
	H = m.Env.Malloc(m, G)
	a = m.M
	if H == 0 {
		goto y
	}
	if G == 0 {
		o = W
		p = H
		goto c
	}
	base.MemoryCopy(m, H, ao, G)
	o = W
	p = H
	goto c
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = s * 28
	X = m.Env.Malloc(m, aq)
	a = m.M
	if X == 0 {
		goto v
	}
	I = 0
	ar = s
ah:
	Fn3269(m, b+20, aZ+I)
	a = m.M
	J = X + I
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = a0
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(J))) = a8
	as = ar + -1
	if as != 0 {
		I = I + 28
		ar = as
		goto ah
	}
	at = X
	goto G
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = t * 28
	Y = m.Env.Malloc(m, au)
	a = m.M
	if Y == 0 {
		goto u
	}
	K = 0
	av = t
ai:
	Fn3269(m, b+20, a1+K)
	a = m.M
	L = Y + K
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = a2
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(L))) = bb
	aw = av + -1
	if aw != 0 {
		K = K + 28
		av = aw
		goto ai
	}
	ax = Y
	goto E
}
func Fn3935(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a2, b, a3, Z, a4, C, p, aa, t, D, u, ab, E, d, e, a5 int32
	var F, ac, ad, ae, v, G, w, H, I, af, ag, J, l, ah, x, q int32
	var r, a6, y, a7, K, ai, z, A, a8, aj, L, ak, B, N, O, al int32
	var a9, ba, am, an, ao, bb, bc, ap, f, bd, be, aq, P, ar, as, o int32
	var s, Q, R, bf, at, bg, g, au, n, S, bh, av, bi, aw, T, bj int32
	var ax, bk, ay, U, bl, az, bm, aA, V, bn, aB, bo, aC, W, bp, aD int32
	var bq, aE, X, br, aF, bs, aG, Y, bt, aH, bu, aI, bv, bw, aJ, h int32
	var bx, by, aK, c, bz, aL, bA, aM, bB, aN, bC, aO, bD, aP, bE, aQ int32
	var bF, aR, bG, i, aS, bH, bI, aT, j, bJ, bK, aU, bL, bM, aV, k int32
	var bN, bO, bP, aW int32
	var aX, aY, aZ, a0, a1 int64
	a2 = m.G0
	b = a2 - 16
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	if uint32(l2) < 2 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a3 == 58 {
		goto h
	}
	Z = 0
	C = Z
	p = Z
i:
	if uint32(C) < uint32(l2) {
		goto j
	}
	o = p
	s = 1
	Q = p
d:
	if Q != 1 {
		goto k
	}
	if o == s {
		goto b
	}
	R = o + -1
	if 8 <= uint32(R) {
		i = R
		goto c
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	at = b + R<<1
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bg)
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(bf)
	g = o - s
	au = g + -1
	if au == 0 {
		goto b
	}
	n = s + -1
	S = n + au
	if 7 < uint32(S) {
		i = S
		goto c
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	av = b + S<<1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bi)
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(bh)
	aw = g + -2
	if aw == 0 {
		goto b
	}
	T = n + aw
	if 7 < uint32(T) {
		i = T
		goto c
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	ax = b + T<<1
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bk)
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(bj)
	ay = g + -3
	if ay == 0 {
		goto b
	}
	U = n + ay
	if 7 < uint32(U) {
		i = U
		goto c
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	az = b + U<<1
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bm)
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(bl)
	aA = g + -4
	if aA == 0 {
		goto b
	}
	V = n + aA
	if 7 < uint32(V) {
		i = V
		goto c
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aB = b + V<<1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bo)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(bn)
	aC = g + -5
	if aC == 0 {
		goto b
	}
	W = n + aC
	if 7 < uint32(W) {
		i = W
		goto c
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	aD = b + W<<1
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bq)
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(bp)
	aE = g + -6
	if aE == 0 {
		goto b
	}
	X = n + aE
	if 7 < uint32(X) {
		i = X
		goto c
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	aF = b + X<<1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(br)
	aG = g + -7
	if aG == 0 {
		goto b
	}
	Y = n + aG
	if 7 < uint32(Y) {
		i = Y
		goto c
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aH = b + Y<<1
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bu)
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(bt)
	if g == 8 {
		goto b
	}
	aI = 8
	bv = m.G1
	bw = m.G0
	aJ = 32
	h = bw - aJ
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	bx = m.G2
	aZ = base.I64_extend_i32_u(bx+aJ) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aZ | base.I64_extend_i32_u(h+aI)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aZ | base.I64_extend_i32_u(h+12)
	by = m.G1
	Fn217(m, by+1375, h+16, bv+596712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aW)
	m.G0 = b + 16
	return
a:
	bP = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bP)
	aW = 1
	goto e
h:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if a4 != 58 {
		goto a
	}
	C = 2
	p = 1
	goto i
l:
	aU = 8
	bL = m.G1
	bM = m.G0
	aV = 32
	k = bM - aV
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	bN = m.G2
	a1 = base.I64_extend_i32_u(bN+aV) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a1 | base.I64_extend_i32_u(k+aU)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a1 | base.I64_extend_i32_u(k+12)
	bO = m.G1
	Fn217(m, bO+1375, k+16, bL+596696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = 8
	bH = m.G1
	bI = m.G0
	aT = 32
	j = bI - aT
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	bJ = m.G2
	a0 = base.I64_extend_i32_u(bJ+aT) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a0 | base.I64_extend_i32_u(j+aS)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a0 | base.I64_extend_i32_u(j+12)
	bK = m.G1
	Fn217(m, bK+1375, j+16, bH+596712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	c = 8
	bz = aK<<(uint(c)%32) | int32(uint32(aK)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+15)) = uint16(bz)
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	bA = aL<<(uint(c)%32) | int32(uint32(aL)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bA)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	bB = aM<<(uint(c)%32) | int32(uint32(aM)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+11)) = uint16(bB)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	bC = aN<<(uint(c)%32) | int32(uint32(aN)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(bC)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	bD = aO<<(uint(c)%32) | int32(uint32(aO)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+7)) = uint16(bD)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	bE = aP<<(uint(c)%32) | int32(uint32(aP)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(bE)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	bF = aQ<<(uint(c)%32) | int32(uint32(aQ)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(bF)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bG = aR<<(uint(c)%32) | int32(uint32(aR)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(bG)
	aW = 0
	goto e
j:
	aa = C
	t = p
	D = 1
	u = p
m:
	ab = 8
	if uint32(ab) < uint32(t) {
		goto n
	}
	E = ab
o:
	d = aa
	e = t
p:
	if e == 8 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	if a5 != 58 {
		goto q
	}
	if u == 1 {
		goto a
	}
	F = 1
	ac = e + F
	ad = d + F
	if uint32(ad) < uint32(l2) {
		aa = ad
		t = ac
		D = ac
		u = F
		goto m
	}
	goto b
r:
	o = as
	s = D
	Q = u
	goto d
n:
	E = t
	goto o
q:
	ae = d + 4
	if uint32(l2) < uint32(ae) {
		goto s
	}
	v = ae
t:
	if uint32(v) <= uint32(d) {
		J = 0
		l = d
		goto f
	}
	G = 0
	w = d
u:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if 57 < uint32(H) {
		goto v
	}
	I = H + -48
w:
	if 15 < uint32(I) {
		J = G
		l = w
		goto f
	}
	af = G<<4 | I
	ag = w + 1
	if v != ag {
		G = af
		w = ag
		goto u
	}
	J = af
	l = v
f:
	if uint32(l) < uint32(l2) {
		goto x
	}
	P = l
y:
	if e == E {
		goto l
	}
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(b+e<<(uint(ar)%32)))) = uint16(J)
	as = e + ar
	if uint32(P) < uint32(l2) {
		d = P
		e = as
		goto p
	}
	goto r
s:
	v = l2
	goto t
v:
	I = (H+-65)&-33 + 10
	goto w
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	if ah == 58 {
		goto z
	}
	if ah != 46 {
		goto a
	}
	if l == d {
		goto a
	}
	if 6 < uint32(e) {
		goto a
	}
	if uint32(l2) <= uint32(d) {
		goto a
	}
	x = d
	q = e
	r = 0
A:
	if r <= 0 {
		y = x
		goto B
	}
	if 4 <= uint32(r) {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if a6 != 46 {
		goto a
	}
	y = x + 1
B:
	if uint32(l2) <= uint32(y) {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	K = (a7 + -48) & 255
	if 9 < uint32(K) {
		goto a
	}
	ai = y + 1
	if ai == l2 {
		B = l2
		N = K
		goto g
	}
	z = ai
	A = K
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	aj = (a8 + -48) & 255
	if uint32(aj) < 10 {
		goto D
	}
	B = z
	N = A
g:
	if 8 <= uint32(q) {
		goto E
	}
	O = 1
	al = b + q<<(uint(O)%32)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	ba = a9<<8 + N
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(ba)
	am = q + base.B2i32(r&-3 == O)
	an = r + O
	if uint32(B) < uint32(l2) {
		x = B
		q = am
		r = an
		goto A
	}
	if an != 4 {
		goto a
	}
	o = am
	s = D
	Q = u
	goto d
z:
	aq = l + 1
	if aq == l2 {
		goto a
	}
	P = aq
	goto y
E:
	ao = 8
	bb = m.G1
	bc = m.G0
	ap = 32
	f = bc - ap
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	bd = m.G2
	aY = base.I64_extend_i32_u(bd+ap) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aY | base.I64_extend_i32_u(f+ao)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aY | base.I64_extend_i32_u(f+12)
	be = m.G1
	Fn217(m, be+1375, f+16, bb+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	B = l2
	N = L
	goto g
D:
	if A&65535 == 0 {
		goto a
	}
	L = A*10 + aj
	if 255 < uint32(L&65535) {
		goto a
	}
	ak = z + 1
	if l2 != ak {
		z = ak
		A = L
		goto C
	}
	goto F
k:
	if o != 8 {
		goto a
	}
	goto b
	goto b
}
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var al, w, aO, aP, aQ, am, an, ao, p, x, ap, aR, aq, ar, as, y int32
	var at, z, j, au, av, aS, aT, l, aw, aU, aV, ax, ay, az, aA, aB int32
	var aC, A, B, aD, a, C, aE, g, e, D, n, E, q, aW, F, G int32
	var r, h, o, aX, aF, H, aY, aG, I, aZ, aH, J, a0, aI, K, a1 int32
	var aJ, L, a2, aK, N, a3, aL, O, s, P, t, u, v, Q, i, k int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, f, c, d int32
	var aM, aN int64
	al = 0
	w = 2
	switch l2 {
	case 0:
		c = w
		d = al
		goto a
	case 1:
		goto c
	default:
	}
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if aO == 30768 {
		goto d
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	if aP == 22576 {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aQ != 48 {
		goto c
	}
	am = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if am <= -65 {
		goto f
	}
	an = l2 + -1
	ao = l1 + 1
	p = an
	x = ao
g:
	if p != 0 {
		goto h
	}
	ax = ao
	ay = an
	az = am
	aA = p
	aB = 8
i:
	aC = ax
	A = ay
	B = az
	aD = aA
	a = aB
	C = 0
j:
	if A != 1 {
		goto k
	}
	switch B&255 + -43 {
	case 0, 2:
		c = 0
		d = aD
		goto a
	default:
	}
k:
	aE = base.B2i32(B&255 == 43)
	g = aC + aE
	e = A - aE
	if uint32(e) < 9 {
		goto l
	}
	if C != 0 {
		goto m
	}
	D = g
	n = 0
	E = e
n:
	if E == 0 {
		f = n
		goto b
	}
	q = 0
	aM = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(a)
	if base.I32_wrap_i64(int64(uint64(aM)>>32)) == q {
		goto o
	}
	c = q
	d = n
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	return
e:
	c = 1
	d = 0
	goto a
c:
	l = 0
p:
	if l2 == l {
		goto q
	}
	aw = l + 1
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l))))
	if uint32((aU+-48)&255) < 10 {
		l = aw
		goto p
	}
	c = w
	d = aw
	goto a
f:
	aT = m.G1
	Fn2784(m, l1, l2, 1, l2, aT+596760)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(l2) < 3 {
		goto e
	}
	aq = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
	if aq < -64 {
		goto r
	}
	ar = l2 + -2
	as = l1 + 2
	y = as
	at = al
	z = ar
s:
	if z != 0 {
		goto t
	}
	aC = as
	A = ar
	B = aq
	aD = at
	a = 16
	C = 1
	goto j
u:
	c = w
	d = ap
	goto a
h:
	ap = p + -1
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aR&248 == 48 {
		p = ap
		x = x + 1
		goto g
	}
	goto u
r:
	aS = m.G1
	Fn2784(m, l1, l2, 2, l2, aS+596776)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c = 2
	d = j
	goto a
t:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if 64 < uint32(j) {
		goto w
	}
	au = base.B2i32(uint32((j+-48)&255) < 10)
x:
	if 96 < uint32(j) {
		goto y
	}
	av = au
z:
	if av != 0 {
		y = y + 1
		at = j
		z = z + -1
		goto s
	}
	goto v
w:
	au = base.B2i32(uint32(j) < 71)
	goto x
y:
	av = base.B2i32(uint32(j) < 103)
	goto z
q:
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ax = l1
	ay = l2
	az = aV
	aA = l
	aB = 10
	goto i
b:
	c = 1
	d = f
	goto a
A:
	i = 0
	if 57 < uint32(r) {
		goto B
	}
	k = r + -48
C:
	if uint32(k) < uint32(a) {
		goto D
	}
	c = i
	d = k
	goto a
m:
	O = g
	s = 0
	P = e
E:
	if P == 0 {
		f = s
		goto b
	}
	t = 0
	aN = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(a)
	if base.I32_wrap_i64(int64(uint64(aN)>>32)) == t {
		goto F
	}
	c = t
	d = s
	goto a
l:
	if e == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C != 0 {
		goto A
	}
	h = 0
	o = r + -48
	if uint32(o) < uint32(a) {
		goto G
	}
	c = h
	d = o
	goto a
o:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	F = aW + -48
	if !(uint32(F) < uint32(a)) {
		c = q
		d = n
		goto a
	}
	G = F + base.I32_wrap_i64(aM)
	if uint32(F) <= uint32(G) {
		D = D + 1
		n = G
		E = E + -1
		goto n
	}
	c = q
	d = G
	goto a
G:
	if e == 1 {
		f = o
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	aF = aX + -48
	if !(uint32(aF) < uint32(a)) {
		c = h
		d = o
		goto a
	}
	H = aF + o*a
	if e == 2 {
		f = H
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	aG = aY + -48
	if !(uint32(aG) < uint32(a)) {
		c = h
		d = H
		goto a
	}
	I = aG + H*a
	if e == 3 {
		f = I
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(g)+3)))
	aH = aZ + -48
	if !(uint32(aH) < uint32(a)) {
		c = h
		d = I
		goto a
	}
	J = aH + I*a
	if e == 4 {
		f = J
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	aI = a0 + -48
	if !(uint32(aI) < uint32(a)) {
		c = h
		d = J
		goto a
	}
	K = aI + J*a
	if e == 5 {
		f = K
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+5)))
	aJ = a1 + -48
	if !(uint32(aJ) < uint32(a)) {
		c = h
		d = K
		goto a
	}
	L = aJ + K*a
	if e == 6 {
		f = L
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+6)))
	aK = a2 + -48
	if !(uint32(aK) < uint32(a)) {
		c = h
		d = L
		goto a
	}
	N = aK + L*a
	if e == 7 {
		f = N
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(g)+7)))
	aL = a3 + -48
	if uint32(a) <= uint32(aL) {
		c = h
		d = N
		goto a
	}
	f = aL + N*a
	goto b
F:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if 57 < uint32(u) {
		goto H
	}
	v = u + -48
I:
	if !(uint32(v) < uint32(a)) {
		c = t
		d = u
		goto a
	}
	Q = v + base.I32_wrap_i64(aN)
	if uint32(v) <= uint32(Q) {
		O = O + 1
		s = Q
		P = P + -1
		goto E
	}
	c = t
	d = Q
	goto a
H:
	v = (u+-65)&-33 + 10
	goto I
D:
	if e == 1 {
		f = k
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if 57 < uint32(R) {
		goto J
	}
	S = R + -48
K:
	if uint32(S) < uint32(a) {
		goto L
	}
	c = i
	d = k
	goto a
B:
	k = (r+-65)&-33 + 10
	goto C
L:
	T = S + k*a
	if e == 2 {
		f = T
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if 57 < uint32(U) {
		goto M
	}
	V = U + -48
N:
	if uint32(V) < uint32(a) {
		goto O
	}
	c = i
	d = T
	goto a
J:
	S = (R+-65)&-33 + 10
	goto K
O:
	W = V + T*a
	if e == 3 {
		f = W
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(g)+3)))
	if 57 < uint32(X) {
		goto P
	}
	Y = X + -48
Q:
	if uint32(Y) < uint32(a) {
		goto R
	}
	c = i
	d = W
	goto a
M:
	V = (U+-65)&-33 + 10
	goto N
R:
	Z = Y + W*a
	if e == 4 {
		f = Z
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if 57 < uint32(aa) {
		goto S
	}
	ab = aa + -48
T:
	if uint32(ab) < uint32(a) {
		goto U
	}
	c = i
	d = Z
	goto a
P:
	Y = (X+-65)&-33 + 10
	goto Q
U:
	ac = ab + Z*a
	if e == 5 {
		f = ac
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g)+5)))
	if 57 < uint32(ad) {
		goto V
	}
	ae = ad + -48
W:
	if uint32(ae) < uint32(a) {
		goto X
	}
	c = i
	d = ac
	goto a
S:
	ab = (aa+-65)&-33 + 10
	goto T
X:
	af = ae + ac*a
	if e == 6 {
		f = af
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(g)+6)))
	if 57 < uint32(ag) {
		goto Y
	}
	ah = ag + -48
Z:
	if uint32(ah) < uint32(a) {
		goto aa
	}
	c = i
	d = af
	goto a
V:
	ae = (ad+-65)&-33 + 10
	goto W
aa:
	ai = ah + af*a
	if e == 7 {
		f = ai
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(g)+7)))
	if 57 < uint32(aj) {
		goto ab
	}
	ak = aj + -48
ac:
	if uint32(a) <= uint32(ak) {
		c = i
		d = ai
		goto a
	}
	f = ak + ai*a
	goto b
Y:
	ah = (ag+-65)&-33 + 10
	goto Z
ab:
	ak = (aj+-65)&-33 + 10
	goto ac
}
