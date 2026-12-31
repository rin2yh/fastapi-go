//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p45"
	"unsafe"
)

func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, v, h, i, S, T, U, V, W, j, w, X, x, c, Y int32
	var k, g, l, Z, aa, ab, ac, ad, t, n, y, ae, d, af, o, z int32
	var A, u, ag, ah, ai, B, aj, f, p, ak, al, am, an, ao, q, C int32
	var ap, D, e, aq, r, ar, as, at, E, au, F, s, av, G, H, I int32
	var aw, J, K, L, N, O, P, Q int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	R = m.G0
	b = R - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = m.Env.PyModule_GetNameObject(m, v)
	a = m.M
	if h != 0 {
		goto j
	}
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto k
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	if U == 2 {
		goto l
	}
	Fn187(m, b+127)
	a = m.M
l:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	if T == W {
		goto m
	}
	j = b + 88
	w = 0
	X = m.G0
	x = 48
	c = X - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(w)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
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
	m.G0 = c + x
n:
	k = b + 88
	aB = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
b:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 128
	return
o:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aR
	ag = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 127
	if ag != 2 {
		goto q
	}
	B = u + 526264
r:
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	f = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	if f != 0 {
		goto s
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto t
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	if am == 2 {
		goto u
	}
	Fn187(m, b+127)
	a = m.M
u:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	if al == ao {
		goto p
	}
	q = b + 88
	C = 0
	ap = m.G0
	D = 48
	e = ap - D
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(C)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aq)
	Fn3039(m, e+36, e+47)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aV
	m.G0 = e + D
v:
	r = b + 88
	aW = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K == 0 {
		Q = g
		goto d
	}
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	if g == 0 {
		goto b
	}
	goto c
m:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = m.Env.PyCMethod_New(m, l1, v, h, int32(0))
	a = m.M
	if g != 0 {
		goto e
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto x
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	if ab == 2 {
		goto y
	}
	Fn187(m, b+127)
	a = m.M
y:
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	if aa != ad {
		goto z
	}
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn189(m, b+88)
	a = m.M
	goto n
g:
	o = b + 48
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	goto e
x:
	Fn189(m, b+48)
	a = m.M
	goto g
z:
	t = 48
	n = b + t
	y = 0
	ae = m.G0
	d = ae - t
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(y)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(af)
	Fn3039(m, d+36, d+47)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aI
	m.G0 = d + t
	goto g
f:
	if g != 0 {
		goto c
	}
	goto b
q:
	ah = m.G1
	ai = Fn3026(m, ah+526260, b+40)
	a = m.M
	B = ai
	goto r
d:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto a
A:
	Fn166(m, l0, l2, f, g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	Q = f
	goto d
s:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if as&16 != 0 {
		goto A
	}
	at = m.G6
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= E {
		goto B
	}
	au = m.G6
	*(*int32)(unsafe.Add(a, uint32(au))) = E + 1
B:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
C:
	s = m.Env.Malloc(m, int32(8))
	a = m.M
	if s == 0 {
		goto o
	}
	av = m.G6
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(I)
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw + 526372
	goto w
t:
	Fn189(m, b+88)
	a = m.M
	goto v
}
func Fn278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, am, b, k, an, ao, ap, z, A, aq, ar, as, c, B, C, D int32
	var E, at, f, au, l, av, F, n, G, g, H, h, aw, ax, ay, I int32
	var az, J, i, aA, K, aB, o, aC, aD, aE, L, aF, aG, aH, N, j int32
	var O, aI, d, P, Q, R, p, S, T, aJ, aK, q, aL, aM, e, U int32
	var V, W, r, X, Y, aN, aO, aP, Z, s, aa, aQ, ab, t, ac, u int32
	var v, ad, ae, af, ag, ah, ai, w, x, aj, ak, al int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	_ = au
	y = 0
	am = m.G0
	b = am - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	k = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if an != 2 {
		goto j
	}
	z = k + 502364
k:
	A = b + 4
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn273(m, b+96, aq, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as != 1 {
		goto l
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 8 < uint32(t) {
		goto m
	}
	if t == 0 {
		goto b
	}
	ac = t
	u = A
n:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	af = ac + -1
	if af != 0 {
		ac = af
		u = u + 4
		goto n
	}
b:
	m.G0 = b + 144
	return
j:
	ao = m.G1
	ap = Fn272(m, ao+502360, b+84)
	a = m.M
	z = ap
	goto k
o:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn281(m, b+40, b, c)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if aW != 1 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = base.B2i32(8 < uint32(f))
	if 8 < uint32(f) {
		goto q
	}
	l = f
r:
	if l == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 8 < uint32(f) {
		goto s
	}
	F = A
t:
	n = l1 + 4
	G = l1 + 36
	g = F
	H = l << 2
u:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ax&32 != 0 {
		goto v
	}
	ay = m.G14
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto w
	}
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(az))) = I + 1
w:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
x:
	i = m.Env.Malloc(m, int32(8))
	a = m.M
	if i == 0 {
		goto o
	}
	aA = m.G14
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aB + 526372
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
z:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	goto y
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
q:
	l = at
	goto r
s:
	F = av
	goto t
v:
	o = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 143
	if aC != 2 {
		goto A
	}
	L = o + 502380
B:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn273(m, b+96, aF, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aH != 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(j) < 9 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != j {
		q = O
		goto f
	}
	aI = m.G0
	d = aI - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(P) < 9 {
		R = P
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q < 0 {
		goto E
	}
	R = Q
D:
	Fn295(m, d+8, l1, int32(1)<<(uint(32-base.I32_clz(R))%32))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p == -1 {
		goto F
	}
	if p != 0 {
		goto G
	}
	S = m.G1
	Fn296(m, S+201954, 17, S+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aD = m.G1
	aE = Fn272(m, aD+502376, b+96)
	a = m.M
	L = aE
	goto B
g:
	ab = H + -4
	if ab != 0 {
		g = g + 4
		H = ab
		goto u
	}
	goto e
C:
	if j != 8 {
		Z = j
		s = G
		aa = n
		goto h
	}
	aM = m.G0
	e = aM - 16
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(U) < 9 {
		W = U
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V < 0 {
		goto I
	}
	W = V
H:
	Fn295(m, e+8, l1, int32(1)<<(uint(32-base.I32_clz(W))%32))
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r == -1 {
		goto J
	}
	if r != 0 {
		goto K
	}
	X = m.G1
	Fn296(m, X+201954, 17, X+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aL+q<<2))) = N
	goto g
L:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = aK
	goto f
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn194(m, p, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	T = m.G1
	Fn191(m, T+201954, 17, T+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = d + 16
	goto L
h:
	*(*int32)(unsafe.Add(a, uint32(aa+Z<<2))) = N
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
	goto g
M:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = aO
	s = n
	aa = aP
	goto h
K:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn194(m, r, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Y = m.G1
	Fn191(m, Y+201954, 17, Y+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = e + 16
	goto M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ah == 0 {
		goto N
	}
	ai = ah
	w = ag
O:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	al = ai + -1
	if al != 0 {
		ai = al
		w = w + 4
		goto O
	}
N:
	m.Env.Free(m, ag)
	a = m.M
	goto b
}
func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, g, Z, aa, p, ab, q, ac, l, ad, ae, c, r, d, s int32
	var af, n, t, u, ag, ah, v, ai, w, aj, ak, x, h, i, y, z int32
	var A, B, C, D, E, F, o, G, H, I, J, j, k, K, L, N int32
	var O, P, Q, R, S, al, T, am, U, an, e, ao, ap, V, aq, f int32
	var ar int32
	var W, X, as, at, au, av, aw, ax, ay, az, aA int64
	Y = m.G0
	b = Y - 80
	m.G0 = b
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))))
	if aa == 3 {
		goto n
	}
	Fn402(m)
	a = m.M
n:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	p = base.I32_wrap_i64(X)
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.I32_wrap_i64(W) != ab {
		goto f
	}
	q = p
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == -1 {
		goto p
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	ad = m.Env.PyDict_Next(m, q, b+8|4, b+76, b+32)
	a = m.M
	if ad == l {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	Fn451(m, b+32, b+28, l2)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if af != 1 {
		goto t
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	m.G0 = b + 80
	return
p:
	V = m.G1
	aq = m.G0
	f = aq - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V + 50028
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V + 495412
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ap = m.G1
	Fn167(m, ap+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G1
	an = m.G0
	e = an - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U + 50068
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = U + 495428
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto f
a:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if al == am {
		q = T
		goto o
	}
	goto u
v:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = w
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	if j == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ag != 1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ah
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[9])))
	x = ak + 8
	Fn453(m, b+32, b+4, b+28, x, b+76, x, l2)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aw != 1 {
		goto v
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = w
	i = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = v
	if h == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if i == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto l
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	if u != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto c
}
func Fn511(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, b, ab, q, x, ac, ad, ae, r, y, f, af, ag, z, A, B int32
	var g, ah, ai, C, D, E, h, aj, ak, F, G, H, i, al, am, I int32
	var J, K, j, an, ao, L, N, k, ap, aq, ar, as, at, O, au, av int32
	var l, aw, ax, n, P, ay, Q, c, az, o, aA, aB, aC, s, p, R int32
	var aD, e, aE, S, aF, aG, aH, aI, t, aJ, T, u, U, v, aK, d int32
	var V, W, aL, w, X, Y, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, Z int64
	aa = m.G0
	b = aa - 112
	m.G0 = b
	ab = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	if q <= -1 {
		goto i
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = q + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))))
	if ac == 0 {
		goto j
	}
	Fn186(m)
	a = m.M
j:
	ad = m.G2
	ae = Fn512(m, l0, ad+57)
	a = m.M
	if ae != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if r != 0 {
		goto l
	}
	y = -1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = y
	if r != 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if f == 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[10])))
	if 0 < ag {
		goto o
	}
	Fn224(m, f)
	a = m.M
a:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if g == B {
		goto b
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	if 0 < ai {
		goto p
	}
	Fn224(m, g)
	a = m.M
b:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = E
	h = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if h == E {
		goto c
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[10])))
	if 0 < ak {
		goto q
	}
	Fn224(m, h)
	a = m.M
c:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = H
	i = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if i == H {
		goto d
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10])))
	if 0 < am {
		goto r
	}
	Fn224(m, i)
	a = m.M
d:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = K
	j = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if j == K {
		goto e
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	if 0 < ao {
		goto s
	}
	Fn224(m, j)
	a = m.M
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = w
	X = w
t:
	Y = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10]))) = aM + -1
	m.G0 = b + 112
	return X
u:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	v = m.G1
	aK = m.G0
	d = aK - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v + 526060
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	V = m.G2
	Z = 32
	W = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(V+28)<<(uint(Z)%64) | base.I64_extend_i32_u(d+W)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(V+W)<<(uint(Z)%64) | base.I64_extend_i32_u(d)
	aL = m.G1
	Fn217(m, aL+3518, d+16, v+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aI = m.G0
	t = aI - 16
	m.G0 = t
	if q != -1 {
		goto w
	}
	aJ = m.G2
	T = 8
	u = m.G1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(aJ+T)<<32 | base.I64_extend_i32_u(u+525684)
	Fn217(m, u+3861, t+T, u+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = -1
	goto t
x:
	aG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Fn190(m, s, aG, aH)
	a = m.M
	goto f
y:
	R = m.G1
	aD = m.G0
	e = aD - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 205095
	aE = m.G2
	S = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aE+S)<<32 | base.I64_extend_i32_u(e)
	aF = m.G1
	Fn217(m, aF+3861, e+S, R+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if s != 0 {
		goto x
	}
	m.Env.PyErr_SetRaisedException(m, p)
	a = m.M
	goto f
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aA != 1 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = aC
	p = aB
	goto g
z:
	n = b + 8
	P = 0
	ay = m.G0
	Q = 48
	c = ay - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(az)
	Fn3039(m, c+36, c+47)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aS
	m.G0 = c + Q
	o = b + 48
	aT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aW
	goto h
A:
	Fn189(m, b+48)
	a = m.M
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	au = Fn436(m, b, O+206342, 16)
	a = m.M
	if au != 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	aN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	l = m.Env.Malloc(m, int32(12))
	a = m.M
	if l == 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aw
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l))) = aO
	ax = m.G1
	s = l
	p = ax + 526028
	goto g
k:
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto A
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	if ar == 2 {
		goto B
	}
	Fn187(m, b+111)
	a = m.M
B:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	if aq != at {
		goto z
	}
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = r
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
r:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
w:
	U = m.G1
	Fn217(m, U+205296, 125, U+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, u, R, s, v, S, h, c, k, i, g, w, T, l int32
	var U, f, V, j, W, X, Y, Z, n, aa, x, y, z, o, ab, ac int32
	var ad, ae, af, ag, A, ah, B, d, ai, C, p, q, aj, ak, al, am int32
	var an, D, ao, E, e, ap, aq, F, G, H, I, J, K, ar, t, L int32
	var N, O, r int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	P = m.G0
	b = P - 160
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn613(m, b+112, l2, Q)
	a = m.M
	u = 1
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R != u {
		goto l
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	r = u
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 160
	return
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		N = s
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = b + 8
	c = b + 120
	k = b + 48
	i = S
	g = s
	w = v << 4
m:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T != 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = m.G14
	f = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if l == U {
		goto o
	}
	V = m.G14
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < j {
		n = l
		goto c
	}
	W = m.G14
	*(*int32)(unsafe.Add(a, uint32(W))) = j + 1
	if j == 1073741823 {
		n = l
		goto c
	}
	X = m.G14
	*(*int32)(unsafe.Add(a, uint32(X))) = j
	if j != 0 {
		n = l
		goto c
	}
	Y = m.G14
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = Z
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if aa&32 != 0 {
		goto p
	}
	Fn613(m, b, g, f)
	a = m.M
a:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar == 0 {
		goto q
	}
	aU = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	r = 1
	goto b
e:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	r = O
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	r = 0
	goto b
h:
	N = t
	goto f
d:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if p != 0 {
		goto r
	}
	Fn437(m, b+40)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
s:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aq = Fn614(m, i, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
t:
	p = m.Env.PyObject_GetItem(m, g, f)
	a = m.M
	if p == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	goto i
o:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = m.Env.PyDict_GetItemRef(m, g, f, b+80)
	a = m.M
	if z < y {
		goto w
	}
	if z != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto d
k:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(h))) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto d
y:
	Fn189(m, b+40)
	a = m.M
	goto k
z:
	A = 0
	ah = m.G0
	B = 48
	d = ah - B
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(A)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ai)
	Fn3039(m, d+36, d+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	m.G0 = d + B
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	goto k
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto d
w:
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto y
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	if ad == 2 {
		goto A
	}
	Fn187(m, b+159)
	a = m.M
A:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	if ac != af {
		goto z
	}
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto B
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	if al == 2 {
		goto C
	}
	Fn187(m, b+159)
	a = m.M
C:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	if ak == an {
		goto s
	}
	D = 0
	ao = m.G0
	E = 48
	e = ao - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(D)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ap)
	Fn3039(m, e+36, e+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	m.G0 = e + E
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
D:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(k))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	goto i
B:
	Fn189(m, b+80)
	a = m.M
	goto D
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		goto e
	}
	L = w + -16
	if L != 0 {
		i = i + 16
		g = t
		w = L
		goto m
	}
	goto h
	goto h
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, x, o, V, W, X, Y, Z, y, z, p int64
	var aa, b, g, A, q, h, B, i, C, D, E, j, F, k, G, H int32
	var I, J, d, ab, r, s, ac, ad, ae, af, ag, ah, K, L, ai, aj int32
	var ak, al, am, t, an, c, N, O, ao, l, P, n, Q, R, S, T int32
	var U, e, ap, u, v, aq, ar, as, at, au, w int32
	f = 0
	aa = m.G0
	b = aa - 112
	m.G0 = b
	if l2 != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A < 1073741824 {
		goto k
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= P {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if n == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= Q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
d:
	R = 0
	S = -2147483648
	T = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if T < R {
		goto l
	}
	U = 2
m:
	switch U {
	default:
		v = S
		p = f
	case 1:
		goto n
	case 2:
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+199)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+198)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+196)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = au
	w = R
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 112
	return
p:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	if j == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if k == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= G {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
h:
	H = -2147483648
	I = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if I < 0 {
		goto q
	}
	J = 2
r:
	switch J {
	default:
		s = H
		o = f
	case 1:
		goto s
	case 2:
		goto t
	}
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+196)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+195)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+194)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+193)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+192)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+199)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	K = m.Env.PyObject_Str(m, q)
	a = m.M
	if K != 0 {
		goto u
	}
	Fn239(m, b+72)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	L = 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	ai = m.G1
	aj = Fn422(m, q, b+24, b+12, ai+517956)
	a = m.M
	if aj != 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	Z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+198)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(am)
	w = 0
	goto f
x:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if q == 0 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(B < 1073741824) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	goto a
y:
	i = m.Env.Malloc(m, int32(8))
	a = m.M
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(C)
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 52166
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E + 495572
	w = D
	goto f
w:
	t = m.G1
	an = m.G0
	c = an - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	N = m.G2
	y = 32
	O = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(N+28)<<(uint(y)%64) | base.I64_extend_i32_u(c+O)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(N+O)<<(uint(y)%64) | base.I64_extend_i32_u(c)
	ao = m.G1
	Fn217(m, ao+3518, c+16, t+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if d != 0 {
		goto A
	}
	x = 1
B:
	s = d
	o = base.I64_extend_i32_u(d)<<32 | x
	goto i
s:
	s = -2147483647
	o = f
	goto i
q:
	J = I ^ H
	goto r
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	r = m.Env.Malloc(m, d)
	a = m.M
	if r == 0 {
		goto z
	}
	if d == 0 {
		goto C
	}
	base.MemoryCopy(m, r, ab, d)
C:
	x = base.I64_extend_i32_u(r)
	goto B
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = 0
	goto v
o:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if e != 0 {
		goto D
	}
	z = 1
E:
	v = e
	p = base.I64_extend_i32_u(e)<<32 | z
	goto e
n:
	v = -2147483647
	p = f
	goto e
l:
	U = T ^ S
	goto m
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	u = m.Env.Malloc(m, e)
	a = m.M
	if u == 0 {
		goto p
	}
	if e == 0 {
		goto F
	}
	base.MemoryCopy(m, u, ap, e)
F:
	z = base.I64_extend_i32_u(u)
	goto E
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, Z, b, aa, ab, ac, ad, A, g, ae, af, B, ag, f, ah, C int32
	var ai, l, e, D, aj, ak, h, E, al, d, n, F, o, G, am, H int32
	var p, q, an, ao, ap, aq, ar, r, I, as, J, s, t, at, i, K int32
	var au, av, L, aw, u, ax, ay, N, v, j, O, az, k, P, aA, aB int32
	var Q, R, aC, aD, w, aE, S, aF, aG, x, aH, y, aI, c, T, U int32
	var aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, V, aS, z, W, aT, aU, aV, aW, X int64
	Y = l3
	Z = m.G0
	b = Z - 144
	m.G0 = b
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	if ab == 2 {
		goto f
	}
	Fn988(m, b+143)
	a = m.M
f:
	ac = m.G1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[13]))))
	Fn989(m, b+8, ad)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aM
	*(*uint8)(unsafe.Add(a, uint32(b)+91)) = uint8(ae)
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(af)
	B = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + g*B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 103
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 102
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 91
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 143
	Fn990(m, b+116, b+B)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == -1 {
		goto g
	}
	f = m.Env.Malloc(m, int32(48))
	a = m.M
	if f == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	aN = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(f))) = aN
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	aO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	l = 12
	e = C
	D = f
i:
	Fn990(m, b+128, b+16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aj == -1 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e != ak {
		r = D
		goto c
	}
	h = b + 104
	E = 1
	al = m.G0
	d = al - 16
	m.G0 = d
	n = E + e
	if uint32(E) <= uint32(n) {
		goto k
	}
	F = 0
	Fn257(m, F, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	m.Env.Free(m, aL)
	a = m.M
l:
	m.G0 = b + 144
	return
m:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	y = m.G1
	aI = m.G0
	c = aI - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 492608
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 56
	T = m.G2
	X = 32
	U = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(T+28)<<(uint(X)%64) | base.I64_extend_i32_u(c+U)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(T+U)<<(uint(X)%64) | base.I64_extend_i32_u(c)
	aJ = m.G1
	Fn217(m, aJ+3518, c+16, y+495300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 4, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	R = m.G2
	V = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(R+33)<<(uint(V)%64) | base.I64_extend_i32_u(b+128)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(R+8)<<(uint(V)%64) | base.I64_extend_i32_u(b+56)
	aC = m.G1
	Fn214(m, l0, aC+3858, b+16)
	a = m.M
	goto d
e:
	az = m.G1
	Fn416(m, b+128, j, v, az+208868, 1)
	a = m.M
	k = j
	P = v
p:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k+4)))
	m.Env.Free(m, aB)
	a = m.M
q:
	Q = P + -1
	if Q != 0 {
		k = k + 12
		P = Q
		goto p
	}
	if O == 0 {
		goto b
	}
	m.Env.Free(m, j)
	a = m.M
	goto b
a:
	u = m.Env.Malloc(m, int32(12))
	a = m.M
	if u == 0 {
		goto n
	}
	ax = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(ax+126)<<32 | base.I64_extend_i32_u(b+143)
	ay = m.G1
	Fn214(m, u, ay+30599, b+16)
	a = m.M
	N = 1
	v = N
	j = u
	O = N
	goto e
r:
	if s != -1 {
		v = e
		j = t
		O = s
		goto e
	}
	goto a
g:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967296
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	if at != 1 {
		goto r
	}
	i = t
	K = e
s:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if au == 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.Env.Free(m, av)
	a = m.M
t:
	L = K + -1
	if L != 0 {
		i = i + 12
		K = L
		goto s
	}
	if s == 0 {
		goto a
	}
	m.Env.Free(m, t)
	a = m.M
	goto a
c:
	I = r + l
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = as
	aR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(I))) = aR
	J = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	l = l + 12
	e = J
	D = r
	goto i
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r = ar
	goto c
k:
	o = 4
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = G << 1
	if uint32(n) < uint32(H) {
		goto v
	}
	p = n
w:
	if uint32(p) < uint32(o) {
		goto x
	}
	q = p
y:
	Fn259(m, d+o, G, am, q, 4, 12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an != 1 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	p = H
	goto w
x:
	q = o
	goto y
z:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aq
	m.G0 = d + 16
	goto u
o:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	w = 1
	aE = base.B2i32(g != w)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	if g != w {
		goto A
	}
	S = w
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn311(m, b+16, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG != 0 {
		goto m
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	x = m.G2
	z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(x+33)<<(uint(z)%64) | base.I64_extend_i32_u(b+128)
	W = base.I64_extend_i32_u(x+8) << (uint(z) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W | base.I64_extend_i32_u(b+116)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(x+32)<<(uint(z)%64) | base.I64_extend_i32_u(b+104)
	aH = m.G1
	Fn214(m, l0, aH+3832, b+16)
	a = m.M
	goto d
A:
	S = aD + 211319
	goto B
}
func Fn1102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, n, K, L, N, s, O, P, Q, e, o, R, S, T, t int32
	var U, u, v, V, w, W, g, X, Y, Z, aa, ab, p, h, x, ac int32
	var c, ad, i, q, f, ae, af, ag, y, ah, z, A, ai, B, aj, j int32
	var ak, al, am, an, ao, k, C, ap, D, d, aq, l, ar, E, F, r int32
	var G, as, H, I int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	J = m.G0
	b = J - 144
	m.G0 = b
	n = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if K != 2 {
		goto f
	}
	s = n + 502108
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn960(m, b, O, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != 1 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 144
	return
f:
	L = m.G1
	N = Fn272(m, L+502104, b+84)
	a = m.M
	s = N
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto i
	}
	o = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	R = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if R != 2 {
		goto j
	}
	t = o + 502140
k:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = m.Env.PyDict_GetItemRef(m, e, U, b+84)
	a = m.M
	if v < u {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v != 0 {
		goto m
	}
	w = 0
n:
	Fn1138(m, b, w)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W == 0 {
		goto o
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto a
	}
p:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if r == 0 {
		goto d
	}
	G = r << 2 & -8
	if G+r == -17 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	m.Env.Free(m, as-G+-8)
	a = m.M
d:
	m.Env.Free(m, f)
	a = m.M
	goto b
q:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	q = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if ae != 2 {
		goto s
	}
	y = q + 502124
t:
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = m.Env.PyDict_GetItemRef(m, e, ah, b+84)
	a = m.M
	if A < z {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A != 0 {
		goto v
	}
	B = 0
w:
	Fn1138(m, b, B)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj == 0 {
		goto x
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 48
	aH = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	goto b
y:
	Fn189(m, b+48)
	a = m.M
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	S = m.G1
	T = Fn272(m, S+502136, b+84)
	a = m.M
	t = T
	goto k
l:
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto y
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	if Z == 2 {
		goto z
	}
	Fn187(m, b+143)
	a = m.M
z:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	if Y == ab {
		goto r
	}
	p = 48
	h = b + p
	x = 0
	ac = m.G0
	c = ac - p
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(x)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ad)
	Fn3039(m, c+36, c+47)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aG
	m.G0 = c + p
	goto e
m:
	w = V
	goto n
s:
	af = m.G1
	ag = Fn272(m, af+502120, b+84)
	a = m.M
	y = ag
	goto t
x:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	goto p
u:
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto A
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	if am == 2 {
		goto B
	}
	Fn187(m, b+143)
	a = m.M
B:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	if al == ao {
		goto q
	}
	k = b + 104
	C = 0
	ap = m.G0
	D = 48
	d = ap - D
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(C)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aq)
	Fn3039(m, d+36, d+47)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aT
	m.G0 = d + D
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = b + 104
	aU = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	goto c
v:
	B = ai
	goto w
A:
	Fn189(m, b+104)
	a = m.M
	goto C
}
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, o, h, ao, f, p, B, C, ap, D, E, q, r, aq int32
	var ar, as, at, au, s, av, aw, ax, ay, az, t, aA, aB, aC, c, F int32
	var d, G, aD, u, H, I, J, e, aE, v, i, aF, g, w, K, L int32
	var aG, N, O, x, y, aH, aI, aJ, aK, aL, z, aM, aN, aO, aP, P int32
	var aQ, Q, R, aR, aS, S, aT, aU, j, k, T, U, V, W, X, Y int32
	var Z, aa, A, ab, ac, l, n, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var aV, aW, aX, aY, aZ, a0 int64
	am = m.G0
	b = am - 112
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an != o {
		s = o
		goto g
	}
	h = 1
	ao = m.G0
	f = ao - 16
	m.G0 = f
	p = h + o
	if uint32(h) <= uint32(p) {
		goto n
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = 123
	*(*uint8)(unsafe.Add(a, uint32(av+s))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = s + 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l3)<<32 | 256
	ax = m.G1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[8]))))
	if ay == 3 {
		goto o
	}
	Fn402(m)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
c:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = m.Env.PyDict_Next(m, aA, b+16|4, b+80, b+40)
	a = m.M
	if aB == t {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn451(m, b+40, b+32, l2)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD != 1 {
		goto s
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn623(m, l0, b+80)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	m.G0 = b + 112
	return
t:
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = au
	goto g
n:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	D = 8
	E = C << 1
	if uint32(p) < uint32(E) {
		goto u
	}
	q = p
v:
	if uint32(q) < uint32(D) {
		goto w
	}
	r = q
x:
	Fn259(m, f+4, C, ap, r, h, h)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq != 1 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = E
	goto v
w:
	r = D
	goto x
y:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = at
	m.G0 = f + 16
	goto t
z:
	al = m.G1
	Fn217(m, al+211140, 81, al+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
A:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = P
	n = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Q
	if n == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	if l == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
s:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aO != 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aQ
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aP
	R = 8
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[9])))
	S = aS + R
	Fn1234(m, b+40, b+R, b+32, S, b+36, S, l2)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aT == -1 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = P
	k = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Q
	if k == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if j == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J&1 != 0 {
		goto z
	}
	if J&65280 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aE != v {
		z = v
		goto m
	}
	i = 1
	aF = m.G0
	g = aF - 16
	m.G0 = g
	w = i + v
	if uint32(i) <= uint32(w) {
		goto B
	}
	K = 0
	Fn257(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z + 1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = 125
	*(*uint8)(unsafe.Add(a, uint32(aM+z))) = uint8(aN)
	goto l
C:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = aL
	goto m
B:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = 8
	O = L << 1
	if uint32(w) < uint32(O) {
		goto D
	}
	x = w
E:
	if uint32(x) < uint32(N) {
		goto F
	}
	y = x
G:
	Fn259(m, g+4, L, aG, y, i, i)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != 1 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	x = O
	goto E
F:
	y = N
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK
	m.G0 = g + 16
	goto C
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, p, h, am, e, q, B, C, an, D, E, r, s, ao int32
	var ap, aq, ar, as, t, at, au, av, aw, ax, i, F, d, ay, u, G int32
	var H, I, c, az, v, j, aA, f, w, J, K, aB, L, N, x, y int32
	var aC, aD, aE, aF, aG, z, aH, aI, g, aJ, aK, aL, O, aM, P, aN int32
	var aO, Q, aP, aQ, k, l, R, S, T, U, V, W, X, Y, n, o int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, A, ai, aj int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	ak = m.G0
	b = ak - 144
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al != p {
		t = p
		goto h
	}
	h = 1
	am = m.G0
	e = am - 16
	m.G0 = e
	q = h + p
	if uint32(h) <= uint32(q) {
		goto n
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	au = 123
	*(*uint8)(unsafe.Add(a, uint32(at+t))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = t + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	av = m.G1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[8]))))
	if aw == 3 {
		goto o
	}
	Fn402(m)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	i = b + 36
c:
	Fn468(m, b+24, b+8)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == 2 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F&1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ay = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	aS = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aU
	Fn623(m, l0, b+72)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	m.G0 = b + 144
	return
r:
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = as
	goto h
n:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	D = 8
	E = C << 1
	if uint32(q) < uint32(E) {
		goto s
	}
	r = q
t:
	if uint32(r) < uint32(D) {
		goto u
	}
	s = r
v:
	Fn259(m, e+4, C, an, s, h, h)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao != 1 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ap, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = E
	goto t
u:
	s = D
	goto v
w:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ar
	m.G0 = e + 16
	goto r
x:
	ah = m.G1
	Fn217(m, ah+211140, 81, ah+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Fn451(m, b+72, b+64, l2)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ != 1 {
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	Fn623(m, l0, b+112)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I&1 != 0 {
		goto x
	}
	if I&65280 == 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az != v {
		z = v
		goto l
	}
	j = 1
	aA = m.G0
	f = aA - 16
	m.G0 = f
	w = j + v
	if uint32(j) <= uint32(w) {
		goto z
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = 125
	*(*uint8)(unsafe.Add(a, uint32(aH+z))) = uint8(aI)
	goto k
A:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aG
	goto l
z:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 8
	N = K << 1
	if uint32(w) < uint32(N) {
		goto B
	}
	x = w
C:
	if uint32(x) < uint32(L) {
		goto D
	}
	y = x
E:
	Fn259(m, f+4, K, aB, y, j, j)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC != 1 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = N
	goto C
D:
	y = L
	goto E
F:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	m.G0 = f + 16
	goto A
a:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
G:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = O
	o = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = P
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if n == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
y:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK != 1 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aM
	P = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aL
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[9])))
	Q = aO + 8
	Fn1234(m, b+72, b, b+64, Q, b+68, Q, l2)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == -1 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	k = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = O
	l = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = P
	if l == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if k == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, o, h, ao, f, p, B, C, ap, D, E, q, r, aq int32
	var ar, as, at, au, s, av, aw, ax, ay, az, t, aA, aB, aC, c, F int32
	var d, G, aD, u, H, I, J, e, aE, v, i, aF, g, w, K, L int32
	var aG, N, O, x, y, aH, aI, aJ, aK, aL, z, aM, aN, aO, aP, P int32
	var aQ, Q, R, aR, aS, S, aT, aU, j, k, T, U, V, W, X, Y int32
	var Z, aa, A, ab, ac, l, n, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var aV, aW, aX, aY, aZ, a0 int64
	am = m.G0
	b = am - 112
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an != o {
		s = o
		goto g
	}
	h = 1
	ao = m.G0
	f = ao - 16
	m.G0 = f
	p = h + o
	if uint32(h) <= uint32(p) {
		goto n
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = 123
	*(*uint8)(unsafe.Add(a, uint32(av+s))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = s + 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l3)<<32 | 256
	ax = m.G1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[8]))))
	if ay == 3 {
		goto o
	}
	Fn402(m)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
c:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = m.Env.PyDict_Next(m, aA, b+16|4, b+80, b+40)
	a = m.M
	if aB == t {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn451(m, b+40, b+32, l2)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD != 1 {
		goto s
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn623(m, l0, b+80)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	m.G0 = b + 112
	return
t:
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = au
	goto g
n:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	D = 8
	E = C << 1
	if uint32(p) < uint32(E) {
		goto u
	}
	q = p
v:
	if uint32(q) < uint32(D) {
		goto w
	}
	r = q
x:
	Fn259(m, f+4, C, ap, r, h, h)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq != 1 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = E
	goto v
w:
	r = D
	goto x
y:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = at
	m.G0 = f + 16
	goto t
z:
	al = m.G1
	Fn217(m, al+211140, 81, al+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
A:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = P
	n = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Q
	if n == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	if l == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
s:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aO != 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aQ
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aP
	R = 8
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[9])))
	S = aS + R
	Fn1241(m, b+40, b+R, b+32, S, b+36, S, l2)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aT == -1 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = P
	k = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = Q
	if k == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if j == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J&1 != 0 {
		goto z
	}
	if J&65280 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aE != v {
		z = v
		goto m
	}
	i = 1
	aF = m.G0
	g = aF - 16
	m.G0 = g
	w = i + v
	if uint32(i) <= uint32(w) {
		goto B
	}
	K = 0
	Fn257(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z + 1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = 125
	*(*uint8)(unsafe.Add(a, uint32(aM+z))) = uint8(aN)
	goto l
C:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = aL
	goto m
B:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = 8
	O = L << 1
	if uint32(w) < uint32(O) {
		goto D
	}
	x = w
E:
	if uint32(x) < uint32(N) {
		goto F
	}
	y = x
G:
	Fn259(m, g+4, L, aG, y, i, i)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != 1 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	x = O
	goto E
F:
	y = N
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK
	m.G0 = g + 16
	goto C
}
func Fn1240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, p, h, am, e, q, B, C, an, D, E, r, s, ao int32
	var ap, aq, ar, as, t, at, au, av, aw, ax, i, F, d, ay, u, G int32
	var H, I, c, az, v, j, aA, f, w, J, K, aB, L, N, x, y int32
	var aC, aD, aE, aF, aG, z, aH, aI, g, aJ, aK, aL, O, aM, P, aN int32
	var aO, Q, aP, aQ, k, l, R, S, T, U, V, W, X, Y, n, o int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, A, ai, aj int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	ak = m.G0
	b = ak - 144
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al != p {
		t = p
		goto h
	}
	h = 1
	am = m.G0
	e = am - 16
	m.G0 = e
	q = h + p
	if uint32(h) <= uint32(q) {
		goto n
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	au = 123
	*(*uint8)(unsafe.Add(a, uint32(at+t))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = t + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l3)<<32 | 256
	av = m.G1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[8]))))
	if aw == 3 {
		goto o
	}
	Fn402(m)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	i = b + 36
c:
	Fn468(m, b+24, b+8)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == 2 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F&1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ay = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	aS = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aU
	Fn623(m, l0, b+72)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	m.G0 = b + 144
	return
r:
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = as
	goto h
n:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	D = 8
	E = C << 1
	if uint32(q) < uint32(E) {
		goto s
	}
	r = q
t:
	if uint32(r) < uint32(D) {
		goto u
	}
	s = r
v:
	Fn259(m, e+4, C, an, s, h, h)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao != 1 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ap, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = E
	goto t
u:
	s = D
	goto v
w:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ar
	m.G0 = e + 16
	goto r
x:
	ah = m.G1
	Fn217(m, ah+211140, 81, ah+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Fn451(m, b+72, b+64, l2)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ != 1 {
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	Fn623(m, l0, b+112)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I&1 != 0 {
		goto x
	}
	if I&65280 == 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az != v {
		z = v
		goto l
	}
	j = 1
	aA = m.G0
	f = aA - 16
	m.G0 = f
	w = j + v
	if uint32(j) <= uint32(w) {
		goto z
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = 125
	*(*uint8)(unsafe.Add(a, uint32(aH+z))) = uint8(aI)
	goto k
A:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aG
	goto l
z:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 8
	N = K << 1
	if uint32(w) < uint32(N) {
		goto B
	}
	x = w
C:
	if uint32(x) < uint32(L) {
		goto D
	}
	y = x
E:
	Fn259(m, f+4, K, aB, y, j, j)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC != 1 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = N
	goto C
D:
	y = L
	goto E
F:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	m.G0 = f + 16
	goto A
a:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
G:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = O
	o = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = P
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if n == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
y:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK != 1 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aM
	P = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aL
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[9])))
	Q = aO + 8
	Fn1241(m, b+72, b, b+64, Q, b+68, Q, l2)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == -1 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	k = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = O
	l = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = P
	if l == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if k == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn1324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, h, s, n, Q, t, f, R, S, T, U, V, i int32
	var u, W, v, c, X, Y, o, Z, aa, e, w, x, y, j, ab, ac int32
	var ad, ae, af, ag, p, ah, k, z, ai, A, d, aj, g, q, ak, al int32
	var B, am, l, an, C, ao, ap, aq, D, E, F, G, ar, H, I, J int32
	var as, at, au, av, aw, ax, ay, az, K, aA, aB, aC, aD, L, aE, aF int64
	var aG, aH, aI, r, aJ int64
	N = m.G0
	b = N - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 51962
	if l1 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if h == 0 {
		goto h
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	n = m.Env.PyDict_GetItemRef(m, P, h, b+144)
	a = m.M
	if n < s {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if n != 0 {
		goto j
	}
	t = 0
k:
	e = t
c:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if 0 <= n {
		goto l
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 160
	return
m:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aa = m.G1
	Fn167(m, aa+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = m.G2
	o = 8
	K = base.I64_extend_i32_u(Y+o) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K | base.I64_extend_i32_u(b+o)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K | base.I64_extend_i32_u(b+16)
	Z = m.G1
	Fn347(m, l0+o, Z+3932, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
i:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto o
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	if T == 2 {
		goto p
	}
	Fn187(m, b+159)
	a = m.M
p:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	if S == V {
		goto n
	}
	i = b + 64
	u = 0
	W = m.G0
	v = 48
	c = W - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(u)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(X)
	Fn3039(m, c+36, c+47)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = av
	m.G0 = c + v
	aw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	e = f
	goto c
j:
	t = Q
	goto k
o:
	Fn189(m, b+24)
	a = m.M
	e = f
	goto c
l:
	if e == 0 {
		goto q
	}
	y = m.Env.PyLong_AsLong(m, e)
	a = m.M
	if y != -1 {
		goto e
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto e
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	if ad == 2 {
		goto r
	}
	Fn187(m, b+159)
	a = m.M
r:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	if ac != af {
		goto s
	}
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	H = 0
	goto f
s:
	k = b + 112
	z = 0
	ai = m.G0
	A = 48
	d = ai - A
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(z)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aj)
	Fn3039(m, d+36, d+47)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aH
	m.G0 = d + A
	g = *(*int32)(unsafe.Add(a, uint32(b)+136))
	q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.T0[l4].(func(*base.Module, int32))(m, b)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	al = m.G2
	B = 8
	r = base.I64_extend_i32_u(al+B) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r | base.I64_extend_i32_u(b+96)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r | base.I64_extend_i32_u(b+B)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r | base.I64_extend_i32_u(b+16)
	am = m.G1
	Fn214(m, b+144, am+2208, b+56)
	a = m.M
	l = m.Env.Malloc(m, int32(12))
	a = m.M
	if l == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = an
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l))) = aJ
	if ak == 0 {
		goto a
	}
	if q == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C == 0 {
		goto u
	}
	m.T0[C].(func(*base.Module, int32))(m, q)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ao == 0 {
		goto a
	}
	m.Env.Free(m, q)
	a = m.M
a:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(F)
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ar + 492944
	H = G
	goto f
q:
	ag = m.G2
	p = 8
	L = base.I64_extend_i32_u(ag+p) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L | base.I64_extend_i32_u(b+p)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L | base.I64_extend_i32_u(b+16)
	ah = m.G1
	Fn347(m, l0+p, ah+3932, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
t:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[10])))
	if !(0 < aq) {
		Fn224(m, g)
		a = m.M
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
}
func Fn1474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, f, j, G, k, H, n, I, l, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, g, o int32
	var p, ad, ae, af, ag, ah, ai, aj, ak, al, am, d, an, ao, ap, aq int32
	var ar, q, c, as, h, r, at, s, t, u, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, v, w, aH, x, y, aI, aJ, aK, z int32
	var aL, aM, aN, aO, aP, i, aQ, aR, aS, aT, A, B, C, D, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, e int32
	var a8, a9, ba int64
	E = m.G0
	b = E - 48
	m.G0 = b
	F = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, F+63460, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = 1
	if H != 0 {
		d = n
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if I&128 != 0 {
		goto e
	}
	l = 1
	J = m.G1
	K = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, J+75093, 3)
	a = m.M
	if K != 0 {
		d = l
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+53549, 6)
	a = m.M
	if Q != 0 {
		d = l
		goto a
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+209296, 2)
	a = m.M
	if V != 0 {
		d = l
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if W != 0 {
		goto f
	}
	X = m.G1
	Y = Fn436(m, l1, X+85884, 5)
	a = m.M
	d = Y
a:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	ao = m.G2
	ap = m.G1
	aq = Fn302(m, b+8, ap+62690, 11, f, ao+245)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ar != 0 {
		e = n
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if as&128 != 0 {
		goto g
	}
	h = 1
	r = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	s = q & h
	if s != 0 {
		goto h
	}
	t = r + 75093
i:
	if s != 0 {
		goto j
	}
	u = 3
k:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, t, u)
	a = m.M
	if aw != 0 {
		e = h
		goto b
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, ax+56225, 22)
	a = m.M
	if aB != 0 {
		e = h
		goto b
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, aD, aC+209296, 2)
	a = m.M
	if aG != 0 {
		e = h
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+73)))
	w = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		goto l
	}
	x = w + 66918
m:
	if v != 0 {
		goto n
	}
	y = 8
o:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, x, y)
	a = m.M
	if aK == 0 {
		goto c
	}
	e = h
b:
	m.G0 = b + 48
	return e
e:
	ab = m.G1
	ac = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, ab+75096, 3)
	a = m.M
	if ac != 0 {
		d = 1
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 521756
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	p = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	ad = Fn838(m, p, o+53549, 6)
	a = m.M
	if ad != 0 {
		d = g
		goto a
	}
	ae = m.G1
	af = Fn838(m, b+16, ae+209296, 2)
	a = m.M
	if af != 0 {
		d = g
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if ag != 1 {
		goto p
	}
	ah = m.G1
	ai = Fn436(m, b+32, ah+85889, 4)
	a = m.M
	if ai == 0 {
		goto d
	}
	d = g
	goto a
f:
	Z = m.G1
	aa = Fn436(m, l1, Z+85889, 4)
	a = m.M
	d = aa
	goto a
d:
	al = m.G1
	am = Fn838(m, b+16, al+75099, 2)
	a = m.M
	d = am
	goto a
p:
	aj = m.G1
	ak = Fn436(m, b+32, aj+85884, 5)
	a = m.M
	if ak != 0 {
		d = g
		goto a
	}
	goto d
c:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aX&128 != 0 {
		goto q
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, aZ, aY+75274, 2)
	a = m.M
	e = a2
	goto b
g:
	z = 1
	if q&z != 0 {
		goto r
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, aL+75096, 3)
	a = m.M
	if aP != 0 {
		e = z
		goto b
	}
r:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	ba = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	aR = Fn838(m, b+32, aQ+56225, 22)
	a = m.M
	if aR != 0 {
		e = i
		goto b
	}
	aS = m.G1
	aT = Fn838(m, b+32, aS+209296, 2)
	a = m.M
	if aT != 0 {
		e = i
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+73)))
	B = m.G1
	if A != 0 {
		goto s
	}
	C = B + 66918
t:
	if A != 0 {
		goto u
	}
	D = 8
v:
	aU = Fn838(m, b+32, C, D)
	a = m.M
	if aU != 0 {
		e = i
		goto b
	}
	aV = m.G1
	aW = Fn838(m, b+32, aV+75099, 2)
	a = m.M
	if aW != 0 {
		e = 1
		goto b
	}
	goto c
h:
	t = r + 208540
	goto i
j:
	u = 2
	goto k
l:
	x = w + 476576
	goto m
n:
	y = 5
	goto o
s:
	C = B + 476576
	goto t
u:
	D = 5
	goto v
q:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a4, a3+208578, 1)
	a = m.M
	e = a7
	goto b
}
func Fn1477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, f, j, G, k, H, n, I, l, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, g, o int32
	var p, ad, ae, af, ag, ah, ai, aj, ak, al, am, d, an, ao, ap, aq int32
	var ar, q, c, as, h, r, at, s, t, u, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, v, w, aH, x, y, aI, aJ, aK, z int32
	var aL, aM, aN, aO, aP, i, aQ, aR, aS, aT, A, B, C, D, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, e int32
	var a8, a9, ba int64
	E = m.G0
	b = E - 48
	m.G0 = b
	F = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, F+62672, 18)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = 1
	if H != 0 {
		d = n
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if I&128 != 0 {
		goto e
	}
	l = 1
	J = m.G1
	K = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, J+75093, 3)
	a = m.M
	if K != 0 {
		d = l
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+53549, 6)
	a = m.M
	if Q != 0 {
		d = l
		goto a
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+209296, 2)
	a = m.M
	if V != 0 {
		d = l
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if W != 0 {
		goto f
	}
	X = m.G1
	Y = Fn436(m, l1, X+85884, 5)
	a = m.M
	d = Y
a:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	ao = m.G2
	ap = m.G1
	aq = Fn302(m, b+8, ap+62690, 11, f, ao+249)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ar != 0 {
		e = n
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if as&128 != 0 {
		goto g
	}
	h = 1
	r = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	s = q & h
	if s != 0 {
		goto h
	}
	t = r + 75093
i:
	if s != 0 {
		goto j
	}
	u = 3
k:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, t, u)
	a = m.M
	if aw != 0 {
		e = h
		goto b
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, ax+56225, 22)
	a = m.M
	if aB != 0 {
		e = h
		goto b
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, aD, aC+209296, 2)
	a = m.M
	if aG != 0 {
		e = h
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+81)))
	w = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		goto l
	}
	x = w + 66918
m:
	if v != 0 {
		goto n
	}
	y = 8
o:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, x, y)
	a = m.M
	if aK == 0 {
		goto c
	}
	e = h
b:
	m.G0 = b + 48
	return e
e:
	ab = m.G1
	ac = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, ab+75096, 3)
	a = m.M
	if ac != 0 {
		d = 1
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 521756
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	p = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	ad = Fn838(m, p, o+53549, 6)
	a = m.M
	if ad != 0 {
		d = g
		goto a
	}
	ae = m.G1
	af = Fn838(m, b+16, ae+209296, 2)
	a = m.M
	if af != 0 {
		d = g
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if ag != 1 {
		goto p
	}
	ah = m.G1
	ai = Fn436(m, b+32, ah+85889, 4)
	a = m.M
	if ai == 0 {
		goto d
	}
	d = g
	goto a
f:
	Z = m.G1
	aa = Fn436(m, l1, Z+85889, 4)
	a = m.M
	d = aa
	goto a
d:
	al = m.G1
	am = Fn838(m, b+16, al+75099, 2)
	a = m.M
	d = am
	goto a
p:
	aj = m.G1
	ak = Fn436(m, b+32, aj+85884, 5)
	a = m.M
	if ak != 0 {
		d = g
		goto a
	}
	goto d
c:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aX&128 != 0 {
		goto q
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, aZ, aY+75274, 2)
	a = m.M
	e = a2
	goto b
g:
	z = 1
	if q&z != 0 {
		goto r
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, aL+75096, 3)
	a = m.M
	if aP != 0 {
		e = z
		goto b
	}
r:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	ba = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	aR = Fn838(m, b+32, aQ+56225, 22)
	a = m.M
	if aR != 0 {
		e = i
		goto b
	}
	aS = m.G1
	aT = Fn838(m, b+32, aS+209296, 2)
	a = m.M
	if aT != 0 {
		e = i
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+81)))
	B = m.G1
	if A != 0 {
		goto s
	}
	C = B + 66918
t:
	if A != 0 {
		goto u
	}
	D = 8
v:
	aU = Fn838(m, b+32, C, D)
	a = m.M
	if aU != 0 {
		e = i
		goto b
	}
	aV = m.G1
	aW = Fn838(m, b+32, aV+75099, 2)
	a = m.M
	if aW != 0 {
		e = 1
		goto b
	}
	goto c
h:
	t = r + 208540
	goto i
j:
	u = 2
	goto k
l:
	x = w + 476576
	goto m
n:
	y = 5
	goto o
s:
	C = B + 476576
	goto t
u:
	D = 5
	goto v
q:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a4, a3+208578, 1)
	a = m.M
	e = a7
	goto b
}
func Fn1510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, E, o, f, p, h, F, G, q, H, I, r, J, K int32
	var L, N, O, i, P, Q, s, t, R, S, j, u, v, T, U, V int32
	var W, w, x, d, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, e, an, ao, ap, aq, ar, as, at, y, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, z, g, A, k, aE, B, aF, l, aG int32
	var aH, aI, aJ, aK, n, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, c int32
	var aX, aY int64
	C = m.G0
	b = C - 48
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == -1 {
		goto g
	}
	E = m.G1
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(p)+12))
	F = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, E+63377, 10)
	a = m.M
	if F != 0 {
		c = o
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if G&128 != 0 {
		goto h
	}
	q = 1
	H = m.G1
	I = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, H+75101, q)
	a = m.M
	if I != 0 {
		c = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	r = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, r+40804, 18)
	a = m.M
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = 1
	P = m.G2
	Q = Fn302(m, b+20, r+49693, 10, b+8, P+253)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if t != i {
		goto i
	}
	if s&1 == 0 {
		goto j
	}
i:
	if t != 0 {
		c = i
		goto a
	}
	if s&1 == 0 {
		goto b
	}
	c = i
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
g:
	aD = m.G1
	z = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aE = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, g, aD+85817, 6)
	a = m.M
	if aE != 0 {
		c = z
		goto a
	}
	B = l0 + 4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aF&128 != 0 {
		goto k
	}
	l = 1
	aG = m.G1
	aH = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, g, aG+75101, l)
	a = m.M
	if aH != 0 {
		c = l
		goto a
	}
	aI = Fn1512(m, B, l1)
	a = m.M
	if aI == 0 {
		goto d
	}
	c = l
	goto a
b:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, ay+209096, 1)
	a = m.M
	c = aC
	goto a
j:
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if an&128 != 0 {
		goto l
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+75274, 2)
	a = m.M
	if as == 0 {
		goto b
	}
	c = 1
	goto a
h:
	R = m.G1
	S = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, R+75102, 2)
	a = m.M
	if S != 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	j = m.G1
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + 521756
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 7
	v = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	T = Fn838(m, v, j+40804, 18)
	a = m.M
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(T)
	V = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	W = Fn302(m, b+40, j+49693, 10, b+36, V+253)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if x != u {
		goto e
	}
	if w&1 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if X&128 != 0 {
		goto m
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, Y+75274, 2)
	a = m.M
	if ac != 0 {
		goto c
	}
f:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+75099, 2)
	a = m.M
	if am == 0 {
		goto b
	}
	c = 1
	goto a
m:
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, ad+208578, 1)
	a = m.M
	if ah != 0 {
		goto c
	}
	goto f
e:
	if x != 0 {
		goto c
	}
	if w&1 == 0 {
		goto f
	}
	goto c
l:
	at = m.G1
	y = 1
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, at+208578, y)
	a = m.M
	if ax != 0 {
		c = y
		goto a
	}
	goto b
d:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, aT, aS+209096, 1)
	a = m.M
	c = aW
	goto a
k:
	aJ = m.G1
	aK = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, g, aJ+75102, 2)
	a = m.M
	if aK != 0 {
		c = z
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL + 521756
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 8
	aM = Fn1512(m, B, b+20)
	a = m.M
	if aM != 0 {
		c = n
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN+75099, 2)
	a = m.M
	if aR != 0 {
		c = n
		goto a
	}
	goto d
	goto d
}
func Fn1525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, p, J, d, r, K, L, N, s, O, P, t, Q, R, S int32
	var T, u, e, v, w, k, U, V, W, X, Y, Z, l, i, x, y int32
	var aa, f, z, c, A, B, ab, ac, g, C, D, n, ad, ae, af, ag int32
	var ah, ai, o, j, E, F, aj, ak, al, am, an, ao, h, G, q, ap int32
	var aq, ar, as, at, H int32
	var au, av, aw, ax int64
	I = m.G0
	b = I - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+476292, r)
	a = m.M
	if p != 0 {
		if s != 0 {
			f = r
		} else {
			O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if O&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 68
				l = m.G2
				i = m.G1
				x = 9
				y = 4
				aa = Fn898(m, l1, i+64572, x, i+479830, y, d+56, l+118, i+209028, y, d+72, l+259, i+62087, 22, d, l+260, i+62109, x, b+28, l+240)
				a = m.M
				f = aa
			} else {
				P = m.G1
				t = 1
				Q = *(*int32)(unsafe.Add(a, uint32(l1)))
				R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				S = *(*int32)(unsafe.Add(a, uint32(R)+12))
				T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+208868, t)
				a = m.M
				if T != 0 {
					f = t
				} else {
					au = *(*int64)(unsafe.Add(a, uint32(l1)))
					u = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(u)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = au
					e = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 521756
					av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = av
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 68
					v = 9
					w = 4
					k = m.G2
					U = Fn898(m, b+28, e+64572, v, e+479830, w, d+56, k+118, e+209028, w, d+72, k+259, e+62087, 22, d, k+260, e+62109, v, b+44, k+240)
					a = m.M
					if U != 0 {
						f = u
					} else {
						V = m.G1
						W = *(*int32)(unsafe.Add(a, uint32(b)+28))
						X = *(*int32)(unsafe.Add(a, uint32(b)+32))
						Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
						Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, V+75099, 2)
						a = m.M
						f = Z
					}
				}
			}
		}
		if p == 1 {
			q = f
		} else {
			z = 76
			c = d + z
			A = p*z + -76
			B = f
			for {
				if B&1 == 0 {
					ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if ab&128 == 0 {
						ae = m.G1
						af = *(*int32)(unsafe.Add(a, uint32(l1)))
						ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
						ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ae+208540, 2)
						a = m.M
						if ai != 0 {
							h = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 68
							o = m.G2
							j = m.G1
							E = 9
							F = 4
							aj = Fn898(m, l1, j+64572, E, j+479830, F, c+56, o+118, j+209028, F, c+72, o+259, j+62087, 22, c, o+260, j+62109, E, b+28, o+240)
							a = m.M
							h = aj
						}
					} else {
						aw = *(*int64)(unsafe.Add(a, uint32(l1)))
						ac = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(ac)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = aw
						g = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 521756
						ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = ax
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 68
						C = 9
						D = 4
						n = m.G2
						ad = Fn898(m, b+28, g+64572, C, g+479830, D, c+56, n+118, g+209028, D, c+72, n+259, g+62087, 22, c, n+260, g+62109, C, b+44, n+240)
						a = m.M
						if ad == 0 {
							ak = m.G1
							al = *(*int32)(unsafe.Add(a, uint32(b)+28))
							am = *(*int32)(unsafe.Add(a, uint32(b)+32))
							an = *(*int32)(unsafe.Add(a, uint32(am)+12))
							ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+75099, 2)
							a = m.M
							h = ao
						} else {
							h = 1
						}
					}
				} else {
					h = 1
				}
				G = A + -76
				if G != 0 {
					c = c + 76
					A = G
					B = h
					continue
				}
				break
				break
			}
			q = h
		}
	} else {
		q = s
	}
	if q != 0 {
		H = 1
	} else {
		ap = m.G1
		aq = *(*int32)(unsafe.Add(a, uint32(l1)))
		ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+476293, 1)
		a = m.M
		H = at
	}
	m.G0 = b + 48
	return H
}
func Fn1608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, p, B, d, r, C, D, E, s, F, G, t, H, I, J int32
	var K, u, e, k, L, N, O, P, Q, R, l, i, S, f, v, c int32
	var w, x, T, U, g, n, V, W, X, Y, Z, aa, o, j, ab, ac int32
	var ad, ae, af, ag, h, y, q, ah, ai, aj, ak, al, z int32
	var am, an, ao, ap int64
	A = m.G0
	b = A - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+476292, r)
	a = m.M
	if p != 0 {
		if s != 0 {
			f = r
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if F&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 72
				l = m.G2
				i = m.G1
				S = Fn898(m, l1, i+63796, 5, i+479830, 4, d+56, l+118, i+62087, 22, d, l+260, i+62109, 9, d+68, l+167, i+56648, 6, b+28, l+89)
				a = m.M
				f = S
			} else {
				G = m.G1
				t = 1
				H = *(*int32)(unsafe.Add(a, uint32(l1)))
				I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				J = *(*int32)(unsafe.Add(a, uint32(I)+12))
				K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+208868, t)
				a = m.M
				if K != 0 {
					f = t
				} else {
					am = *(*int64)(unsafe.Add(a, uint32(l1)))
					u = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(u)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = am
					e = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 521756
					an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = an
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 72
					k = m.G2
					L = Fn898(m, b+28, e+63796, 5, e+479830, 4, d+56, k+118, e+62087, 22, d, k+260, e+62109, 9, d+68, k+167, e+56648, 6, b+44, k+89)
					a = m.M
					if L != 0 {
						f = u
					} else {
						N = m.G1
						O = *(*int32)(unsafe.Add(a, uint32(b)+28))
						P = *(*int32)(unsafe.Add(a, uint32(b)+32))
						Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
						R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, N+75099, 2)
						a = m.M
						f = R
					}
				}
			}
		}
		if p == 1 {
			q = f
		} else {
			v = 76
			c = d + v
			w = p*v + -76
			x = f
			for {
				if x&1 == 0 {
					T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if T&128 == 0 {
						W = m.G1
						X = *(*int32)(unsafe.Add(a, uint32(l1)))
						Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
						aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+208540, 2)
						a = m.M
						if aa != 0 {
							h = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 72
							o = m.G2
							j = m.G1
							ab = Fn898(m, l1, j+63796, 5, j+479830, 4, c+56, o+118, j+62087, 22, c, o+260, j+62109, 9, c+68, o+167, j+56648, 6, b+28, o+89)
							a = m.M
							h = ab
						}
					} else {
						ao = *(*int64)(unsafe.Add(a, uint32(l1)))
						U = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(U)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = ao
						g = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 521756
						ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = ap
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 72
						n = m.G2
						V = Fn898(m, b+28, g+63796, 5, g+479830, 4, c+56, n+118, g+62087, 22, c, n+260, g+62109, 9, c+68, n+167, g+56648, 6, b+44, n+89)
						a = m.M
						if V == 0 {
							ac = m.G1
							ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
							ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
							af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
							ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+75099, 2)
							a = m.M
							h = ag
						} else {
							h = 1
						}
					}
				} else {
					h = 1
				}
				y = w + -76
				if y != 0 {
					c = c + 76
					w = y
					x = h
					continue
				}
				break
				break
			}
			q = h
		}
	} else {
		q = s
	}
	if q != 0 {
		z = 1
	} else {
		ah = m.G1
		ai = *(*int32)(unsafe.Add(a, uint32(l1)))
		aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+476293, 1)
		a = m.M
		z = al
	}
	m.G0 = b + 48
	return z
}
func Fn1611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, E, o, f, p, h, F, G, q, H, I, r, J, K int32
	var L, N, O, i, P, Q, s, t, R, S, j, u, v, T, U, V int32
	var W, w, x, d, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, e, an, ao, ap, aq, ar, as, at, y, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, z, g, A, k, aE, B, aF, l, aG int32
	var aH, aI, aJ, aK, n, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, c int32
	var aX, aY int64
	C = m.G0
	b = C - 48
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == -1 {
		goto g
	}
	E = m.G1
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(p)+12))
	F = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, E+63377, 10)
	a = m.M
	if F != 0 {
		c = o
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if G&128 != 0 {
		goto h
	}
	q = 1
	H = m.G1
	I = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, H+75101, q)
	a = m.M
	if I != 0 {
		c = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	r = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, r+40804, 18)
	a = m.M
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = 1
	P = m.G2
	Q = Fn302(m, b+20, r+49693, 10, b+8, P+253)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if t != i {
		goto i
	}
	if s&1 == 0 {
		goto j
	}
i:
	if t != 0 {
		c = i
		goto a
	}
	if s&1 == 0 {
		goto b
	}
	c = i
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
g:
	aD = m.G1
	z = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aE = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, g, aD+85817, 6)
	a = m.M
	if aE != 0 {
		c = z
		goto a
	}
	B = l0 + 4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aF&128 != 0 {
		goto k
	}
	l = 1
	aG = m.G1
	aH = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, g, aG+75101, l)
	a = m.M
	if aH != 0 {
		c = l
		goto a
	}
	aI = Fn1512(m, B, l1)
	a = m.M
	if aI == 0 {
		goto d
	}
	c = l
	goto a
b:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, ay+209096, 1)
	a = m.M
	c = aC
	goto a
j:
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if an&128 != 0 {
		goto l
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, ao+75274, 2)
	a = m.M
	if as == 0 {
		goto b
	}
	c = 1
	goto a
h:
	R = m.G1
	S = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, R+75102, 2)
	a = m.M
	if S != 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	j = m.G1
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j + 521756
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 7
	v = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	T = Fn838(m, v, j+40804, 18)
	a = m.M
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(T)
	V = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	W = Fn302(m, b+40, j+49693, 10, b+36, V+253)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if x != u {
		goto e
	}
	if w&1 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if X&128 != 0 {
		goto m
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, Y+75274, 2)
	a = m.M
	if ac != 0 {
		goto c
	}
f:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, ai+75099, 2)
	a = m.M
	if am == 0 {
		goto b
	}
	c = 1
	goto a
m:
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, ad+208578, 1)
	a = m.M
	if ah != 0 {
		goto c
	}
	goto f
e:
	if x != 0 {
		goto c
	}
	if w&1 == 0 {
		goto f
	}
	goto c
l:
	at = m.G1
	y = 1
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, at+208578, y)
	a = m.M
	if ax != 0 {
		c = y
		goto a
	}
	goto b
d:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, aT, aS+209096, 1)
	a = m.M
	c = aW
	goto a
k:
	aJ = m.G1
	aK = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, g, aJ+75102, 2)
	a = m.M
	if aK != 0 {
		c = z
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL + 521756
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 8
	aM = Fn1512(m, B, b+20)
	a = m.M
	if aM != 0 {
		c = n
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN+75099, 2)
	a = m.M
	if aR != 0 {
		c = n
		goto a
	}
	goto d
	goto d
}
func Fn1617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, p, B, d, r, C, D, E, s, F, G, t, H, I, J int32
	var K, u, e, k, L, N, O, P, Q, R, l, i, S, f, v, c int32
	var w, x, T, U, g, n, V, W, X, Y, Z, aa, o, j, ab, ac int32
	var ad, ae, af, ag, h, y, q, ah, ai, aj, ak, al, z int32
	var am, an, ao, ap int64
	A = m.G0
	b = A - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+476292, r)
	a = m.M
	if p != 0 {
		if s != 0 {
			f = r
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if F&128 == 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 68
				l = m.G2
				i = m.G1
				S = Fn898(m, l1, i+62073, 14, i+479830, 4, d+56, l+118, i+62087, 22, d, l+260, i+56546, 8, d+72, l+94, i+62109, 9, b+28, l+240)
				a = m.M
				f = S
			} else {
				G = m.G1
				t = 1
				H = *(*int32)(unsafe.Add(a, uint32(l1)))
				I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				J = *(*int32)(unsafe.Add(a, uint32(I)+12))
				K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+208868, t)
				a = m.M
				if K != 0 {
					f = t
				} else {
					am = *(*int64)(unsafe.Add(a, uint32(l1)))
					u = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(u)
					*(*int64)(unsafe.Add(a, uint32(b)+12)) = am
					e = m.G1
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 521756
					an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+36)) = an
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 68
					k = m.G2
					L = Fn898(m, b+28, e+62073, 14, e+479830, 4, d+56, k+118, e+62087, 22, d, k+260, e+56546, 8, d+72, k+94, e+62109, 9, b+44, k+240)
					a = m.M
					if L != 0 {
						f = u
					} else {
						N = m.G1
						O = *(*int32)(unsafe.Add(a, uint32(b)+28))
						P = *(*int32)(unsafe.Add(a, uint32(b)+32))
						Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
						R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, N+75099, 2)
						a = m.M
						f = R
					}
				}
			}
		}
		if p == 1 {
			q = f
		} else {
			v = 76
			c = d + v
			w = p*v + -76
			x = f
			for {
				if x&1 == 0 {
					T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if T&128 == 0 {
						W = m.G1
						X = *(*int32)(unsafe.Add(a, uint32(l1)))
						Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
						aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, W+208540, 2)
						a = m.M
						if aa != 0 {
							h = 1
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + 68
							o = m.G2
							j = m.G1
							ab = Fn898(m, l1, j+62073, 14, j+479830, 4, c+56, o+118, j+62087, 22, c, o+260, j+56546, 8, c+72, o+94, j+62109, 9, b+28, o+240)
							a = m.M
							h = ab
						}
					} else {
						ao = *(*int64)(unsafe.Add(a, uint32(l1)))
						U = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(U)
						*(*int64)(unsafe.Add(a, uint32(b)+12)) = ao
						g = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 521756
						ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+36)) = ap
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 68
						n = m.G2
						V = Fn898(m, b+28, g+62073, 14, g+479830, 4, c+56, n+118, g+62087, 22, c, n+260, g+56546, 8, c+72, n+94, g+62109, 9, b+44, n+240)
						a = m.M
						if V == 0 {
							ac = m.G1
							ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
							ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
							af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
							ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+75099, 2)
							a = m.M
							h = ag
						} else {
							h = 1
						}
					}
				} else {
					h = 1
				}
				y = w + -76
				if y != 0 {
					c = c + 76
					w = y
					x = h
					continue
				}
				break
				break
			}
			q = h
		}
	} else {
		q = s
	}
	if q != 0 {
		z = 1
	} else {
		ah = m.G1
		ai = *(*int32)(unsafe.Add(a, uint32(l1)))
		aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+476293, 1)
		a = m.M
		z = al
	}
	m.G0 = b + 48
	return z
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, j, ar, as, at, q, au, r, av, s, aw, ax, t, h, k int32
	var c, f, ay, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, d, e, aj, ak, l int32
	var i, al, am, an, n, o, p, az, g, ao, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, ap int64
	aq = m.G0
	b = aq - 96
	m.G0 = b
	j = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aB
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if ar != 2 {
		goto f
	}
	q = j + 503244
g:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn961(m, b+48, au, r)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av != 1 {
		goto h
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
i:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	n = 1
c:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	m.G0 = b + 96
	return
f:
	as = m.G1
	at = Fn272(m, as+503240, b+48)
	a = m.M
	q = at
	goto g
j:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn239(m, b+56)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	o = m.G1
	p = 8
	az = m.G0
	g = az - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 475794
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o + 492608
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + p
	ao = m.G2
	ap = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(ao+28)<<(uint(ap)%64) | base.I64_extend_i32_u(g+p)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(ao+p)<<(uint(ap)%64) | base.I64_extend_i32_u(g)
	aA = m.G1
	Fn217(m, aA+3518, g+16, o+494592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = m.Env.Malloc(m, int32(8))
	a = m.M
	if i == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 70
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(al)
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 54496
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = an + 493408
	n = am
	goto c
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
	n = 0
	goto c
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = m.Env.PyUnicode_AsUTF8AndSize(m, h, b+8)
	a = m.M
	if c == k {
		goto k
	}
	f = 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch ay + -5 {
	case 0:
		goto m
	default:
		d = k
		e = f
	case 3:
		goto n
	}
a:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if e != 0 {
		goto l
	}
	l = d
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 0 {
		h = t
		goto d
	}
	l = 0
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s != 0 {
		h = s
		goto d
	}
	if l2 == 0 {
		l = 0
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn961(m, b+8, aw, r)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ax != 1 {
		goto o
	}
	goto i
n:
	K = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((L+-65)&255) < 26 {
		goto p
	}
	N = K
q:
	if (N|L)&255 != 116 {
		d = K
		e = f
		goto a
	}
	O = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((P+-65)&255) < 26 {
		goto r
	}
	Q = O
s:
	if (Q|P)&255 != 114 {
		d = O
		e = f
		goto a
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((S+-65)&255) < 26 {
		goto t
	}
	T = R
u:
	if (T|S)&255 != 117 {
		d = R
		e = f
		goto a
	}
	U = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((V+-65)&255) < 26 {
		goto v
	}
	W = U
w:
	if (W|V)&255 != 110 {
		d = U
		e = f
		goto a
	}
	X = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((Y+-65)&255) < 26 {
		goto x
	}
	Z = X
y:
	if (Z|Y)&255 != 99 {
		d = X
		e = f
		goto a
	}
	aa = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if uint32((ab+-65)&255) < 26 {
		goto z
	}
	ac = aa
A:
	if (ac|ab)&255 != 97 {
		d = aa
		e = f
		goto a
	}
	ad = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if uint32((ae+-65)&255) < 26 {
		goto B
	}
	af = ad
C:
	if (af|ae)&255 != 116 {
		d = ad
		e = f
		goto a
	}
	ag = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if uint32((ah+-65)&255) < 26 {
		goto D
	}
	ai = ag
E:
	d = ag
	e = base.B2i32((ai|ah)&255 != 101)
	goto a
m:
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((v+-65)&255) < 26 {
		goto F
	}
	w = u
G:
	if (w|v)&255 != 101 {
		d = u
		e = f
		goto a
	}
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((y+-65)&255) < 26 {
		goto H
	}
	z = x
I:
	if (z|y)&255 != 114 {
		d = x
		e = f
		goto a
	}
	A = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((B+-65)&255) < 26 {
		goto J
	}
	C = A
K:
	if (C|B)&255 != 114 {
		d = A
		e = f
		goto a
	}
	D = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((E+-65)&255) < 26 {
		goto L
	}
	F = D
M:
	if (F|E)&255 != 111 {
		d = D
		e = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((G+-65)&255) < 26 {
		goto N
	}
	H = 0
O:
	I = (H | G) & 255
	J = 114
	d = base.B2i32(I == J)
	e = base.B2i32(I != J)
	goto a
F:
	w = 32
	goto G
H:
	z = 32
	goto I
J:
	C = 32
	goto K
L:
	F = 32
	goto M
N:
	H = 32
	goto O
p:
	N = 32
	goto q
r:
	Q = 32
	goto s
t:
	T = 32
	goto u
v:
	W = 32
	goto w
x:
	Z = 32
	goto y
z:
	ac = 32
	goto A
B:
	af = 32
	goto C
D:
	ai = 32
	goto E
}
func Fn1963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, g, h, f, b, l, d, e, i, n, o, p, q, r, j int32
	var s, t int32
	k = m.G0
	c = k - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < g {
		goto c
	}
	h = 44
d:
	switch h {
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
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	case 28:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 32:
		goto J
	case 33:
		goto K
	case 34:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	case 39:
		goto Q
	case 40:
		goto R
	case 41:
		goto S
	case 42:
		goto T
	case 43:
		goto U
	case 44:
		goto V
	case 45:
		goto W
	case 46:
		goto X
	case 47:
		goto Y
	case 48:
		goto Z
	case 49:
		goto aa
	case 50:
		goto ab
	case 51:
		goto ac
	case 52:
		goto ad
	case 53:
		goto ae
	case 54:
		goto af
	case 55:
		goto ag
	case 56:
		goto ah
	case 57:
		goto ai
	case 58:
		goto aj
	case 59:
		goto ak
	case 60:
		goto al
	case 61:
		goto am
	case 62:
		goto an
	case 63:
		goto ao
	case 64:
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
a:
	m.G0 = c + 32
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 31
	f = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)+4))
	if b == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
aq:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto ar
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto as
	}
	i = e
at:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if e != d {
		d = e
		goto aq
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn1963(m, l0, o+8, p, q, r)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j + -1
	if j != 1 {
		goto au
	}
	Fn1376(m, b)
	a = m.M
au:
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ad:
	Fn2250(m, l0, l1+4, l2, l3, l4)
	a = m.M
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
c:
	h = g + -3
	goto d
b:
	t = m.G1
	Fn247(m, t+494448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	s = m.G1
	Fn549(m, s+501984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	i = d + 1
	goto at
}
func Fn1973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, o, p, y, z, A, Y, j, c, i, B, C, q, r, Z int32
	var f, D, s, aa, ab, ac, E, ad, ae, F, t, G, af, ag, ah, g int32
	var k, ai, aj, ak, al, am, H, an, I, d, ao, u, ap, aq, ar, J int32
	var as, at, l, au, av, aw, ax, ay, K, az, L, e, aA, aB, h, v int32
	var N, aC, aD, aE, O, P, aF, aG, Q, R, S, T, aH, aI, n, w int32
	var U, V, W, aJ, x int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	X = m.G0
	b = X - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(p) < uint32(z) {
		goto f
	}
	A = z
g:
	if uint32(o) < uint32(A) {
		goto h
	}
	x = -2
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 160
	return
i:
	Fn193(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = b + 48
	c = b + 120
	i = b | 4
	B = o
	C = p
	q = y
	r = o << 2
k:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	f = *(*int32)(unsafe.Add(a, uint32(Z+r)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
l:
	s = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&16 != 0 {
		goto m
	}
	ac = m.G6
	E = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= E {
		goto n
	}
	ad = m.G6
	*(*int32)(unsafe.Add(a, uint32(ad))) = E + 1
n:
	ae = m.G6
	Fn2387(m, b, f, ae)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == -2 {
		n = C
		w = q
		goto d
	}
	W = F
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aJ
	a5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a8
	x = W
	goto c
f:
	A = p
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	W = -1
	goto o
q:
	x = -2
	goto c
d:
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(n) < uint32(U) {
		goto r
	}
	V = U
s:
	if uint32(s) < uint32(V) {
		B = s
		C = n
		q = w
		r = r + 4
		goto k
	}
	goto q
m:
	Fn423(m, b+112, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto t
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag == 95 {
		goto u
	}
t:
	if G < 1 {
		goto v
	}
	m.Env.Free(m, t)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = m.Env.PyObject_GetAttr(m, ah, f)
	a = m.M
	if g != 0 {
		goto w
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto x
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	if ak == 2 {
		goto y
	}
	Fn187(m, b+159)
	a = m.M
y:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	if aj == am {
		goto j
	}
	H = 0
	an = m.G0
	I = 48
	d = an - I
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(H)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ao)
	Fn3039(m, d+36, d+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
	m.G0 = d + I
	aO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
z:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(j))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Fn437(m, b+40)
	a = m.M
b:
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
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = aI
	w = aH
	goto d
x:
	Fn189(m, b+80)
	a = m.M
	goto z
w:
	u = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aS
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if ap != 2 {
		goto A
	}
	J = u + 499160
B:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	at = m.Env.PyObject_HasAttrWithError(m, g, as)
	a = m.M
	switch at {
	case 0:
		goto a
	case 1:
		goto C
	default:
	}
	l = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if l == 0 {
		goto D
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	if aw == 2 {
		goto E
	}
	Fn187(m, b+159)
	a = m.M
E:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	if av == ay {
		goto i
	}
	K = 0
	az = m.G0
	L = 48
	e = az - L
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(K)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aA)
	Fn3039(m, e+36, e+47)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = aW
	m.G0 = e + L
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == 0 {
		goto H
	}
	m.T0[N].(func(*base.Module, int32))(m, v)
	a = m.M
H:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aC == 0 {
		goto a
	}
	m.Env.Free(m, v)
	a = m.M
a:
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
u:
	if G < 1 {
		goto b
	}
	m.Env.Free(m, t)
	a = m.M
	goto b
A:
	aq = m.G1
	ar = Fn272(m, aq+499156, b+112)
	a = m.M
	J = ar
	goto B
C:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = m.G42
	if aF != aG {
		goto p
	}
	goto a
D:
	Fn189(m, b+80)
	a = m.M
	goto F
G:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10])))
	if !(0 < aE) {
		Fn224(m, h)
		a = m.M
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
r:
	V = n
	goto s
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, r, R, S, T, v, h, U, V, W, w, i, X, Y, Z int32
	var aa, ab, j, x, ac, y, c, ad, s, ae, af, ag, z, ah, ai, aj int32
	var A, k, ak, al, am, an, ao, l, B, ap, C, d, aq, t, ar, as int32
	var at, D, au, E, av, aw, ax, F, n, ay, az, aA, aB, aC, o, G int32
	var aD, H, e, aE, aF, I, aG, J, aH, u, aI, aJ, aK, K, aL, aM int32
	var aN, L, p, aO, aP, aQ, aR, aS, q, N, aT, O, f, aU, g int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, P int64
	Q = m.G0
	b = Q - 192
	m.G0 = b
	r = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	R = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 191
	if R != 2 {
		goto d
	}
	v = r + 503164
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = m.Env.PyObject_GenericSetAttr(m, h, U, V)
	a = m.M
	if W != -1 {
		goto f
	}
	w = b + 16
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto g
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	if Z == 2 {
		goto h
	}
	Fn187(m, b+191)
	a = m.M
h:
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	if Y == ab {
		goto i
	}
	j = b + 16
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
	aW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aZ
	m.G0 = c + y
	g = w
a:
	bf = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	P = 1
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 192
	return
d:
	S = m.G1
	T = Fn272(m, S+503160, b+132)
	a = m.M
	v = T
	goto e
k:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	ae = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 191
	if ae != 2 {
		goto n
	}
	z = s + 503212
o:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = m.Env.PyObject_GenericSetAttr(m, h, ah, ai)
	a = m.M
	if aj != -1 {
		goto p
	}
	A = b + 56
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto q
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	if am == 2 {
		goto r
	}
	Fn187(m, b+191)
	a = m.M
r:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	if al == ao {
		goto m
	}
	l = b + 56
	B = 0
	ap = m.G0
	C = 48
	d = ap - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(B)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aq)
	Fn3039(m, d+36, d+47)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = a4
	m.G0 = d + C
	g = A
	goto a
g:
	Fn189(m, b+16)
	a = m.M
	g = w
	goto a
n:
	af = m.G1
	ag = Fn272(m, af+503208, b+132)
	a = m.M
	z = ag
	goto o
p:
	t = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 191
	if ar != 2 {
		goto s
	}
	D = t + 503180
t:
	au = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < E {
		goto u
	}
	av = m.G15
	*(*int32)(unsafe.Add(a, uint32(av))) = E + 1
u:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	ax = m.G15
	F = m.Env.PyObject_GenericSetAttr(m, h, aw, ax)
	a = m.M
	if F != -1 {
		goto b
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto v
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	if aA == 2 {
		goto w
	}
	Fn187(m, b+191)
	a = m.M
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	if az == aC {
		goto l
	}
	o = b + 96
	G = 0
	aD = m.G0
	H = 48
	e = aD - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(G)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aE)
	Fn3039(m, e+36, e+47)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = a9
	m.G0 = e + H
b:
	aF = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < I {
		goto c
	}
	aG = m.G15
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = J
	if J != 0 {
		goto c
	}
	aH = m.G15
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
c:
	if F != -1 {
		goto x
	}
	g = b + 96
	goto a
q:
	Fn189(m, b+56)
	a = m.M
	g = A
	goto a
s:
	as = m.G1
	at = Fn272(m, as+503176, b+132)
	a = m.M
	D = at
	goto t
v:
	Fn189(m, b+96)
	a = m.M
	goto b
x:
	u = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 191
	if aI != 2 {
		goto y
	}
	K = u + 503196
z:
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	aN = m.Env.PyObject_GenericSetAttr(m, h, aL, aM)
	a = m.M
	if aN != -1 {
		P = 0
		goto j
	}
	L = b + 152
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto A
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	if aQ == 2 {
		goto B
	}
	Fn187(m, b+191)
	a = m.M
B:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	if aP == aS {
		goto k
	}
	q = b + 152
	N = 0
	aT = m.G0
	O = 48
	f = aT - O
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(N)
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(aU)
	Fn3039(m, f+36, f+47)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = be
	m.G0 = f + O
	g = L
	goto a
y:
	aJ = m.G1
	aK = Fn272(m, aJ+503192, b+132)
	a = m.M
	K = aK
	goto z
A:
	Fn189(m, b+152)
	a = m.M
	g = L
	goto a
}
func Fn2093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bE, x, aE, aF, bF, c, y, aG, aH, bG, aI, aJ, z, A, bH, bI int32
	var bJ, bK, bL, B, bM, aK, aL, bN, bO, C, aM, aN, bP, d, D, aO int32
	var aP, bQ, aQ, aR, E, F, bR, bS, bT, bU, bV, G, bW, r, s, bX int32
	var bY, H, aS, aT, bZ, e, I, aU, aV, b0, aW, aX, J, K, b1, b2 int32
	var b3, b4, b5, L, b6, N, O, b7, b8, P, aY, aZ, b9, f, Q, a0 int32
	var a1, ca, a2, a3, R, S, cb, cc, cd, ce, cf, T, cg, U, V, ch int32
	var ci, W, a4, a5, cj, g, X, a6, a7, ck, a8, a9, Y, Z, cl, cm int32
	var cn, co, cp, aa, cq, ab, ac, cr, cs, ad, ba, bb, ct, h, ae, bc int32
	var bd, cu, be, bf, af, ag, cv, cw, cx, cy, cz, ah, cA, ai, aj, cB int32
	var ak, bg, bh, cC, i, al, bi, bj, cD, bk, bl, am, an, cE, cF, cG int32
	var cH, cI, ao, cJ, v, w, cK, cL, ap, bm, bn, cM, j, aq, bo, bp int32
	var cN, bq, br, ar, as, cO, cP, cQ, cR, cS, at, cT, p, q, cU, cV int32
	var au, bs, bt, cW, k, av, bu, bv, cX, bw, bx, aw, ax, cY, cZ, c0 int32
	var c1, c2, ay, c3, l, n, c4, c5, az, by, bz, c6, o, aA, bA, bB int32
	var c7, bC, bD, aB, aC, c8, c9, da, db, dc, aD, dd, t, u, b int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK int64
	switch l0 & 255 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 9 < uint32(bE-x) {
		B = x
		goto b
	}
	aE = 10
	aF = 1
	bF = m.G0
	c = bF - 16
	m.G0 = c
	y = aE + x
	if uint32(aE) <= uint32(y) {
		goto u
	}
	aG = 0
	Fn257(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	return 0
t:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 36 < uint32(c5-az) {
		aD = az
		goto c
	}
	by = 37
	bz = 1
	c6 = m.G0
	o = c6 - 16
	m.G0 = o
	aA = by + az
	if uint32(by) <= uint32(aA) {
		goto v
	}
	bA = 0
	Fn257(m, bA, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 50 < uint32(cV-au) {
		ay = au
		goto d
	}
	bs = 51
	bt = 1
	cW = m.G0
	k = cW - 16
	m.G0 = k
	av = bs + au
	if uint32(bs) <= uint32(av) {
		goto w
	}
	bu = 0
	Fn257(m, bu, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 40 < uint32(cL-ap) {
		at = ap
		goto e
	}
	bm = 41
	bn = 1
	cM = m.G0
	j = cM - 16
	m.G0 = j
	aq = bm + ap
	if uint32(bm) <= uint32(aq) {
		goto x
	}
	bo = 0
	Fn257(m, bo, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 26 < uint32(cB-ak) {
		ao = ak
		goto f
	}
	bg = 27
	bh = 1
	cC = m.G0
	i = cC - 16
	m.G0 = i
	al = bg + ak
	if uint32(bg) <= uint32(al) {
		goto y
	}
	bi = 0
	Fn257(m, bi, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 23 < uint32(cs-ad) {
		ah = ad
		goto g
	}
	ba = 24
	bb = 1
	ct = m.G0
	h = ct - 16
	m.G0 = h
	ae = ba + ad
	if uint32(ba) <= uint32(ae) {
		goto z
	}
	bc = 0
	Fn257(m, bc, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 19 < uint32(ci-W) {
		aa = W
		goto h
	}
	a4 = 20
	a5 = 1
	cj = m.G0
	g = cj - 16
	m.G0 = g
	X = a4 + W
	if uint32(a4) <= uint32(X) {
		goto A
	}
	a6 = 0
	Fn257(m, a6, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 19 < uint32(b8-P) {
		T = P
		goto i
	}
	aY = 20
	aZ = 1
	b9 = m.G0
	f = b9 - 16
	m.G0 = f
	Q = aY + P
	if uint32(aY) <= uint32(Q) {
		goto B
	}
	a0 = 0
	Fn257(m, a0, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 18 < uint32(bY-H) {
		L = H
		goto j
	}
	aS = 19
	aT = 1
	bZ = m.G0
	e = bZ - 16
	m.G0 = e
	I = aS + H
	if uint32(aS) <= uint32(I) {
		goto C
	}
	aU = 0
	Fn257(m, aU, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 32 < uint32(bO-C) {
		G = C
		goto k
	}
	aM = 33
	aN = 1
	bP = m.G0
	d = bP - 16
	m.G0 = d
	D = aM + C
	if uint32(aM) <= uint32(D) {
		goto D
	}
	aO = 0
	Fn257(m, aO, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = bM + B
	aL = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(aK))) = de
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+uint32(_consts[33]))))
	*(*uint16)(unsafe.Add(a, uint32(aK)+8)) = uint16(bN)
	b = B + 10
	goto a
E:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = bL
	goto b
u:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = 8
	aJ = aH << 1
	if uint32(y) < uint32(aJ) {
		goto F
	}
	z = y
G:
	if uint32(z) < uint32(aI) {
		goto H
	}
	A = z
I:
	Fn259(m, c+4, aH, bG, A, aF, aF)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bH != 1 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, bI, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	z = aJ
	goto G
H:
	A = aI
	goto I
J:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bK
	m.G0 = c + 16
	goto E
k:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = bW + G
	s = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(r))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = di
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(bX)
	b = G + 33
	goto a
K:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = bV
	goto k
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = 8
	aR = aP << 1
	if uint32(D) < uint32(aR) {
		goto L
	}
	E = D
M:
	if uint32(E) < uint32(aQ) {
		goto N
	}
	F = E
O:
	Fn259(m, d+4, aP, bQ, F, aN, aN)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bR != 1 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, bS, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	E = aR
	goto M
N:
	F = aQ
	goto O
P:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bU
	m.G0 = d + 16
	goto K
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = b6 + L
	O = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(N))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dk
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(N)+15)) = b7
	b = L + 19
	goto a
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = b5
	goto j
C:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = 8
	aX = aV << 1
	if uint32(I) < uint32(aX) {
		goto R
	}
	J = I
S:
	if uint32(J) < uint32(aW) {
		goto T
	}
	K = J
U:
	Fn259(m, e+4, aV, b0, K, aT, aT)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b1 != 1 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, b2, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	J = aX
	goto S
T:
	K = aW
	goto U
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b4
	m.G0 = e + 16
	goto Q
i:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = cg + T
	V = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(U))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = dm
	ch = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = ch
	b = T + 20
	goto a
W:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = cf
	goto i
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = 8
	a3 = a1 << 1
	if uint32(Q) < uint32(a3) {
		goto X
	}
	R = Q
Y:
	if uint32(R) < uint32(a2) {
		goto Z
	}
	S = R
aa:
	Fn259(m, f+4, a1, ca, S, aZ, aZ)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cb != 1 {
		goto ab
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, cc, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	R = a3
	goto Y
Z:
	S = a2
	goto aa
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ce
	m.G0 = f + 16
	goto W
h:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = cq + aa
	ac = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(ab))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = do
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cr
	b = aa + 20
	goto a
ac:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = cp
	goto h
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = 8
	a9 = a7 << 1
	if uint32(X) < uint32(a9) {
		goto ad
	}
	Y = X
ae:
	if uint32(Y) < uint32(a8) {
		goto af
	}
	Z = Y
ag:
	Fn259(m, g+4, a7, ck, Z, a5, a5)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cl != 1 {
		goto ah
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, cm, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Y = a9
	goto ae
af:
	Z = a8
	goto ag
ah:
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = co
	m.G0 = g + 16
	goto ac
g:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = cA + ah
	aj = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(ai))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = dr
	b = ah + 24
	goto a
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = cz
	goto g
z:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = 8
	bf = bd << 1
	if uint32(ae) < uint32(bf) {
		goto aj
	}
	af = ae
ak:
	if uint32(af) < uint32(be) {
		goto al
	}
	ag = af
am:
	Fn259(m, h+4, bd, cu, ag, bb, bb)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cv != 1 {
		goto an
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, cw, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	af = bf
	goto ak
al:
	ag = be
	goto am
an:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cy
	m.G0 = h + 16
	goto ai
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = cJ + ao
	w = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(v))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = du
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(v)+23)) = cK
	b = ao + 27
	goto a
ao:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = cI
	goto f
y:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = 8
	bl = bj << 1
	if uint32(al) < uint32(bl) {
		goto ap
	}
	am = al
aq:
	if uint32(am) < uint32(bk) {
		goto ar
	}
	an = am
as:
	Fn259(m, i+4, bj, cD, an, bh, bh)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cE != 1 {
		goto at
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, cF, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	am = bl
	goto aq
ar:
	an = bk
	goto as
at:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cH
	m.G0 = i + 16
	goto ao
e:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = cT + at
	q = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(p))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = dz
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+40)) = uint8(cU)
	b = at + 41
	goto a
au:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = cS
	goto e
x:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = 8
	br = bp << 1
	if uint32(aq) < uint32(br) {
		goto av
	}
	ar = aq
aw:
	if uint32(ar) < uint32(bq) {
		goto ax
	}
	as = ar
ay:
	Fn259(m, j+4, bp, cN, as, bn, bn)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cO != 1 {
		goto az
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, cP, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ar = br
	goto aw
ax:
	as = bq
	goto ay
az:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cR
	m.G0 = j + 16
	goto au
d:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = c3 + ay
	n = m.G1
	dA = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(l))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = dF
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(l)+47)) = c4
	b = ay + 51
	goto a
aA:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = c2
	goto d
w:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = 8
	bx = bv << 1
	if uint32(av) < uint32(bx) {
		goto aB
	}
	aw = av
aC:
	if uint32(aw) < uint32(bw) {
		goto aD
	}
	ax = aw
aE:
	Fn259(m, k+4, bv, cX, ax, bt, bt)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cY != 1 {
		goto aF
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, cZ, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aw = bx
	goto aC
aD:
	ax = bw
	goto aE
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c1
	m.G0 = k + 16
	goto aA
c:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = dd + aD
	u = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(t))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(t)+29)) = dK
	b = aD + 37
	goto a
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = dc
	goto c
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = 8
	bD = bB << 1
	if uint32(aA) < uint32(bD) {
		goto aH
	}
	aB = aA
aI:
	if uint32(aB) < uint32(bC) {
		goto aJ
	}
	aC = aB
aK:
	Fn259(m, o+4, bB, c7, aC, bz, bz)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c8 != 1 {
		goto aL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	da = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, c9, da)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aB = bD
	goto aI
aJ:
	aC = bC
	goto aK
aL:
	db = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = db
	m.G0 = o + 16
	goto aG
}
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, S, T, d, o, e, U, V, W, X, Y, f, u int32
	var Z, v, c, aa, g, w, h, ab, ac, x, p, y, i, q, z, r int32
	var s, A, ad, ae, af, t, j, B, ag, ah, ai, aj, ak, al, am, C int32
	var D, k, l, n, an, E, F int32
	var G, H, I, J, ao, ap, aq, ar, as, at, au, av, K, L, N, O int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO int64
	P = m.G0
	b = P - 256
	m.G0 = b
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if Q != 0 {
		goto j
	}
	Fn2185(m, b+208, l3)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if R == 0 {
		goto k
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = J
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = I
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = H
	aq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ar
	S = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
a:
	m.G0 = b + 256
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	an = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn1889(m, l0, an+8, b+208, l4)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto f
b:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	Fn2192(m, b+128, b+208, l3)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	l = b + 136
	aL = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	goto a
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if o != 0 {
		goto l
	}
	k = b + 176
	aC = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if j == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ag)
	Fn2185(m, b+208, l3)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ah != 1 {
		goto m
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = O
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = N
	ax = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = L
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = K
	az = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = az
	ai = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
	Fn2215(m, b+52)
	a = m.M
	goto a
n:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	t = af
	goto d
p:
	ad = m.G1
	ae = m.G1
	Fn217(m, ae+206009, 145, ad+494336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn189(m, b+176)
	a = m.M
	goto c
j:
	g = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if g == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w < 1073741824 {
		p = g
		y = w
		goto i
	}
	i = g
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
s:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if r != 0 {
		goto t
	}
	t = 0
	goto d
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+212))
	o = m.Env.PyObject_CallOneArg(m, T, d)
	a = m.M
	if o != 0 {
		goto c
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto q
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	if W == 2 {
		goto u
	}
	Fn187(m, b+255)
	a = m.M
u:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if V == Y {
		goto n
	}
	f = b + 176
	u = 0
	Z = m.G0
	v = 48
	c = Z - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(u)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aa)
	Fn3039(m, c+36, c+47)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = av
	m.G0 = c + v
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	i = p
	goto e
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h == 0 {
		i = 0
		goto e
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	if ac <= 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		i = h
		goto e
	}
	p = h
	y = x
	goto i
t:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A < 1073741824 {
		goto o
	}
	t = s
	goto d
m:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aB
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2038(m, b+8, al, b+72)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, g, h, f, b, l, d, e, i, n, o, p, q, r, j int32
	var s, t int32
	k = m.G0
	c = k - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < g {
		goto c
	}
	h = 44
d:
	switch h {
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
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	case 28:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 32:
		goto J
	case 33:
		goto K
	case 34:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 37:
		goto O
	case 38:
		goto P
	case 39:
		goto Q
	case 40:
		goto R
	case 41:
		goto S
	case 42:
		goto T
	case 43:
		goto U
	case 44:
		goto V
	case 45:
		goto W
	case 46:
		goto X
	case 47:
		goto Y
	case 48:
		goto Z
	case 49:
		goto aa
	case 50:
		goto ab
	case 51:
		goto ac
	case 52:
		goto ad
	case 53:
		goto ae
	case 54:
		goto af
	case 55:
		goto ag
	case 56:
		goto ah
	case 57:
		goto ai
	case 58:
		goto aj
	case 59:
		goto ak
	case 60:
		goto al
	case 61:
		goto am
	case 62:
		goto an
	case 63:
		goto ao
	case 64:
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
a:
	m.G0 = c + 32
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 31
	f = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)+4))
	if b == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
aq:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto ar
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto as
	}
	i = e
at:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if e != d {
		d = e
		goto aq
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn2213(m, l0, o+8, p, q, r)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j + -1
	if j != 1 {
		goto au
	}
	Fn1376(m, b)
	a = m.M
au:
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ad:
	Fn2078(m, l0, l1+4, l2, l3, l4)
	a = m.M
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
c:
	h = g + -3
	goto d
b:
	t = m.G1
	Fn247(m, t+494448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	s = m.G1
	Fn549(m, s+501984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	i = d + 1
	goto at
}
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, b, U, z, A, V, W, X, k, Y, B, t, C, Z, D, u int32
	var E, F, G, f, aa, l, v, d, n, w, i, ab, o, p, ac, ad int32
	var ae, af, ag, q, H, ah, I, c, ai, r, aj, ak, J, e, al, am int32
	var an, K, L, N, j, ao, ap, h, x, aq, g, ar, s, y, O, P int32
	var as, at, au, Q, R int32
	var av, aw, ax, ay, az, aA, aB, aC, S, aD, aE, aF, aG, aH, aI, aJ int64
	var aK int64
	T = m.G0
	b = T - 128
	m.G0 = b
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if z == 2 {
		goto h
	}
	A = z
i:
	if A&1 == 0 {
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if V&255 == 0 {
		goto k
	}
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((W+-1)&255) {
		goto l
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(X)
l:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if Y == 0 {
		goto b
	}
	B = Fn2219(m, k+64, l2, l3)
	a = m.M
	if B == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if uint32(C) <= uint32(t) {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+116))
	D = Z + t<<2
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		G = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F == 0 {
		goto b
	}
	G = F
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
a:
	m.G0 = b + 128
	return
o:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	if o != 0 {
		goto p
	}
	j = b + 8
	ao = Fn2049(m, j)
	a = m.M
	if ao != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aD = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aK
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	goto a
r:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	an = m.G1
	Fn167(m, an+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aj = m.G1
	ak = m.G0
	J = 32
	e = ak - J
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	al = m.G2
	S = base.I64_extend_i32_u(al+J) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S | base.I64_extend_i32_u(e+12)
	am = m.G1
	Fn217(m, am+1375, e+16, aj+492704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if i == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = m.Env.PyObject_CallOneArg(m, ab, i)
	a = m.M
	if o == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	K = 0
	goto c
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto x
	}
	v = 1
e:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto u
	}
	if l3 == 0 {
		w = 1
		goto f
	}
	n = m.Env.Malloc(m, l3)
	a = m.M
	if n == 0 {
		goto t
	}
	if l3 == 0 {
		w = n
		goto f
	}
	base.MemoryCopy(m, n, l2, l3)
	w = n
f:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
h:
	A = U
	goto i
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = m.Env.Malloc(m, f)
	a = m.M
	if l == 0 {
		goto v
	}
	if f == 0 {
		v = l
		goto e
	}
	base.MemoryCopy(m, l, aa, f)
	v = l
	goto e
w:
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto y
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	if ae == 2 {
		goto z
	}
	Fn187(m, b+127)
	a = m.M
z:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	if ad == ag {
		goto r
	}
	q = b + 88
	H = 0
	ah = m.G0
	I = 48
	c = ah - I
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(H)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ai)
	Fn3039(m, c+36, c+47)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = ay
	m.G0 = c + I
A:
	r = b + 88
	az = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	K = 1
	goto c
y:
	Fn189(m, b+88)
	a = m.M
	goto A
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto B
	}
	y = 1
g:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483613
	Fn2345(m, l0, b+40, l2, l3)
	a = m.M
	if aq == O {
		goto a
	}
	if x == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P == 0 {
		goto D
	}
	m.T0[P].(func(*base.Module, int32))(m, x)
	a = m.M
D:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if as == 0 {
		goto a
	}
	m.Env.Free(m, x)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.Env.Malloc(m, g)
	a = m.M
	if s == 0 {
		goto o
	}
	if g == 0 {
		y = s
		goto g
	}
	base.MemoryCopy(m, s, ar, g)
	y = s
	goto g
C:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[10])))
	if !(0 < au) {
		Fn224(m, h)
		a = m.M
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
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, d, c, C, aa, ab, h, n, o, p, D, g, q, r, E int32
	var ac, i, s, F, ad, ae, G, af, H, j, ag, f, t, I, ah, J int32
	var u, ai, aj, ak, al, am, an, ao, k, v, K, ap, w, x, L, aq int32
	var N, O, l, y, P, Q, R, S, z, A, T, ar, as, B, at, au int32
	var av, aw, ax, ay, az, U, aA, e, aB, V, W, X int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, Y int64
	Z = m.G0
	b = Z - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto g
	}
	if d != 1 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if aa == 1 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = c << 2
	n = m.Env.Malloc(m, h)
	a = m.M
	if n != 0 {
		goto j
	}
	Fn194(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
k:
	Fn194(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = 4
	Fn2746(m, X, X)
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
n:
	Fn194(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	Y = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	goto a
f:
	U = m.G1
	aA = m.G0
	e = aA - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U + 203491
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = U + 524988
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	N = *(*int32)(unsafe.Add(a, uint32(o+d<<2+-4)))
	O = base.I32_clz(N)
	if O != 0 {
		goto p
	}
	l = c << 2
	y = m.Env.Malloc(m, l)
	a = m.M
	if y == 0 {
		goto k
	}
	if l == 0 {
		goto q
	}
	base.MemoryCopy(m, y, p, l)
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Fn3016(m, l0, b+56, o, d)
	a = m.M
	goto a
b:
	w = m.Env.Malloc(m, int32(4))
	a = m.M
	if w == 0 {
		goto l
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	L = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aH
	aq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	goto a
r:
	k = c << 2
	v = m.Env.Malloc(m, k)
	a = m.M
	if v == 0 {
		goto m
	}
	if k == 0 {
		goto s
	}
	base.MemoryCopy(m, v, p, k)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	K = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	aG = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto a
j:
	if h == 0 {
		goto t
	}
	base.MemoryCopy(m, n, ab, h)
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn3004(m, b, b+56, ae)
	a = m.M
	G = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	af = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto c
	}
	j = b + 40
	ag = m.G0
	f = ag - 16
	m.G0 = f
	t = 4
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	J = I << 1
	if uint32(t) < uint32(J) {
		goto u
	}
	u = t
v:
	Fn2992(m, f+t, I, ah, u)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ai != 1 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = c << 2
	s = m.Env.Malloc(m, i)
	a = m.M
	if s == 0 {
		goto n
	}
	if i == 0 {
		goto x
	}
	base.MemoryCopy(m, s, ac, i)
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	F = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aC
	ad = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == d {
		goto y
	}
	E = base.B2i32(uint32(d) < uint32(c)) - base.B2i32(uint32(c) < uint32(d))
z:
	switch E & 255 {
	case 0:
		goto b
	case 1:
		goto o
	default:
		goto r
	}
y:
	D = -4
	g = d << 2
A:
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+D+g)))
	r = *(*int32)(unsafe.Add(a, uint32(o+D+g)))
	if q == r {
		g = g + -4
		goto A
	}
	E = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
	goto z
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	aE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aF
	ao = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	goto a
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(am))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	goto c
u:
	u = J
	goto v
w:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al
	m.G0 = f + 16
	goto B
p:
	P = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	Q = b + 16
	R = b + 56
	S = 0
	z = base.B2i32(N == S)
	A = O & 31
	Fn2996(m, Q, R, z, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	Fn2996(m, b+28, R, z, A)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3016(m, b+72, Q, T, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if as == S {
		goto C
	}
	m.Env.Free(m, T)
	a = m.M
C:
	B = b + 84
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at == -1 {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aK
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az
	goto a
d:
	Fn3015(m, b+56, B, z, A)
	a = m.M
	goto e
D:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 17179869184
	goto e
}
func Fn2379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bz, b, aS, aT, ar, aU, aV, aW, aG, aH, aX, bA, bB, ai, aI, l int32
	var aY, aj, aZ, a0, aJ, v, a1, bC, bD, bE, as, a2, a3, bF, a4, at int32
	var bG, a5, a6, bH, a7, a8, c, bI, aK, a9, ak, bJ, aL, bK, bL, au int32
	var bM, w, aM, ba, bN, bb, aN, bO, bP, bQ, bR, bc, bS, av, bT, bU int32
	var bV, bW, bX, bd, n, bY, bZ, b0, b1, be, o, b2, b3, aO, bf, bg int32
	var b4, b5, b6, al, b7, bh, bi, b8, bj, bk, bl int32
	var b9, bm, ca, cb, aP, bn, bo, cc, cd, ce, cf, aw, ax, am, an, y int64
	var z, A, B, C, D, E, ao, ap, p, cg, ch, ci, e, F, G, H int64
	var I, J, K, L, cj, ck, f, q, cl, bp, cm, g, N, O, P, Q int64
	var R, S, T, bq, cn, h, r, br, bs, co, i, U, V, W, X, Y int64
	var Z, aa, cp, j, s, bt, x, aq, ay, az, aA, aB, aC, aD, aE, t int64
	var k, ab, ac, ad, ae, af, ag, ah, d, u, aQ, bu, bv, aF, bw, aR int64
	var cq, bx, by int64
	_ = bB
	bz = m.G0
	b = bz - 32
	m.G0 = b
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	aP = (bm + base.I64_extend_i32_u(l3)) * 6364136223846793005
	if 8 < uint32(l3) {
		goto f
	}
	if 1 < uint32(l3) {
		goto g
	}
	bn = 0
	if l3 != 1 {
		aw = bn
		ax = bn
		goto b
	}
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aw = bo
	ax = bo
b:
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	an = am ^ aw
	y = 56
	z = 65280
	A = 40
	B = 16711680
	C = 24
	D = 4278190080
	E = 8
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ap = ao ^ ax
	p = (an<<(uint(y)%64) | an&z<<(uint(A)%64) | (an&B<<(uint(C)%64) | an&D<<(uint(E)%64)) | (int64(uint64(am)>>(uint(E)%64))&D | int64(uint64(am)>>(uint(C)%64))&B | (int64(uint64(am)>>(uint(A)%64))&z | int64(uint64(am)>>(uint(y)%64))))) * (ap ^ -1)
	cg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	x = base.I64_rotl(p<<(uint(y)%64)|p&z<<(uint(A)%64)|(p&B<<(uint(C)%64)|p&D<<(uint(E)%64))|(int64(uint64(p)>>(uint(E)%64))&D|int64(uint64(p)>>(uint(C)%64))&B|(int64(uint64(p)>>(uint(A)%64))&z|int64(uint64(p)>>(uint(y)%64))))^(cg+aP)^(ap<<(uint(y)%64)|ap&z<<(uint(A)%64)|(ap&B<<(uint(C)%64)|ap&D<<(uint(E)%64))|(int64(uint64(ao)>>(uint(E)%64))&D|int64(uint64(ao)>>(uint(C)%64))&B|(int64(uint64(ao)>>(uint(A)%64))&z|int64(uint64(ao)>>(uint(y)%64)))))*an, int64(23))
d:
	aq = x ^ 255
	ay = 56
	az = 65280
	aA = 40
	aB = 16711680
	aC = 24
	aD = 4278190080
	aE = 8
	t = (aq<<(uint(ay)%64) | aq&az<<(uint(aA)%64) | (aq&aB<<(uint(aC)%64) | aq&aD<<(uint(aE)%64)) | (int64(uint64(x)>>(uint(aE)%64))&aD | int64(uint64(x)>>(uint(aC)%64))&aB | (int64(uint64(x)>>(uint(aA)%64))&az | int64(uint64(x)>>(uint(ay)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t<<(uint(ay)%64) | t&az<<(uint(aA)%64) | (t&aB<<(uint(aC)%64) | t&aD<<(uint(aE)%64)) | (int64(uint64(t)>>(uint(aE)%64))&aD | int64(uint64(t)>>(uint(aC)%64))&aB | (int64(uint64(t)>>(uint(aA)%64))&az | int64(uint64(t)>>(uint(ay)%64)))) ^ aq*3278503208170049880
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = 56
	ac = 65280
	ad = 40
	ae = 16711680
	af = 24
	ag = 4278190080
	ah = 8
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	u = (d<<(uint(ab)%64) | d&ac<<(uint(ad)%64) | (d&ae<<(uint(af)%64) | d&ag<<(uint(ah)%64)) | (int64(uint64(d)>>(uint(ah)%64))&ag | int64(uint64(d)>>(uint(af)%64))&ae | (int64(uint64(d)>>(uint(ad)%64))&ac | int64(uint64(d)>>(uint(ab)%64))))) * (k ^ -1)
	aG = base.I32_wrap_i64(base.I64_rotl((k<<(uint(ab)%64)|k&ac<<(uint(ad)%64)|(k&ae<<(uint(af)%64)|k&ag<<(uint(ah)%64))|(int64(uint64(k)>>(uint(ah)%64))&ag|int64(uint64(k)>>(uint(af)%64))&ae|(int64(uint64(k)>>(uint(ad)%64))&ac|int64(uint64(k)>>(uint(ab)%64)))))*d^(u<<(uint(ab)%64)|u&ac<<(uint(ad)%64)|(u&ae<<(uint(af)%64)|u&ag<<(uint(ah)%64))|(int64(uint64(u)>>(uint(ah)%64))&ag|int64(uint64(u)>>(uint(af)%64))&ae|(int64(uint64(u)>>(uint(ad)%64))&ac|int64(uint64(u)>>(uint(ab)%64))))), d))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if bA != 0 {
		goto h
	}
	bB = Fn2384(m, l1+44, aX, aH)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aI = int32(uint32(aG) >> 25)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aY = 0
	aj = ai & aG
	aZ = aY
	a0 = aY
	aJ = 0
i:
	aQ = *(*int64)(unsafe.Add(a, uint32(l+aj)))
	bu = aQ ^ base.I64_extend_i32_u(aI)*72340172838076673
	bv = (bu ^ -1) & (bu + -72340172838076673) & -9187201950435737472
	if bv == 0 {
		goto j
	}
	aF = bv
k:
	v = *(*int32)(unsafe.Add(a, uint32(l-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aF)))>>3)+aj)&ai<<2+-4)))
	if uint32(aH) <= uint32(v) {
		goto l
	}
	a1 = aX + v*20
	bC = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	if l3 != bC {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(a1)))
	bE = m.Env.Memcmp(m, l2, bD, l3)
	a = m.M
	if bE == 0 {
		goto n
	}
m:
	bw = (aF + -1) & aF
	if base.B2i32(bw == 0) == 0 {
		aF = bw
		goto k
	}
j:
	aR = aQ & -9187201950435737472
	if aZ == 1 {
		as = aJ
		goto o
	}
	if aR == 0 {
		goto p
	}
	as = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aR)))>>3) + aj) & ai
o:
	if aR&(aQ<<1) != 0 {
		goto q
	}
	bj = 1
	bk = as
r:
	bl = a0 + 8
	aj = (bl + aj) & ai
	aZ = bj
	a0 = bl
	aJ = bk
	goto i
f:
	if 16 < uint32(l3) {
		goto s
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	e = ch ^ ci
	F = 56
	G = 65280
	H = 40
	I = 16711680
	J = 24
	K = 4278190080
	L = 8
	cj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l2+l3+-8)))
	f = cj ^ ck
	q = (e<<(uint(F)%64) | e&G<<(uint(H)%64) | (e&I<<(uint(J)%64) | e&K<<(uint(L)%64)) | (int64(uint64(e)>>(uint(L)%64))&K | int64(uint64(e)>>(uint(J)%64))&I | (int64(uint64(e)>>(uint(H)%64))&G | int64(uint64(e)>>(uint(F)%64))))) * (f ^ -1)
	cl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	x = base.I64_rotl(q<<(uint(F)%64)|q&G<<(uint(H)%64)|(q&I<<(uint(J)%64)|q&K<<(uint(L)%64))|(int64(uint64(q)>>(uint(L)%64))&K|int64(uint64(q)>>(uint(J)%64))&I|(int64(uint64(q)>>(uint(H)%64))&G|int64(uint64(q)>>(uint(F)%64))))^(cl+aP)^(f<<(uint(F)%64)|f&G<<(uint(H)%64)|(f&I<<(uint(J)%64)|f&K<<(uint(L)%64))|(int64(uint64(f)>>(uint(L)%64))&K|int64(uint64(f)>>(uint(J)%64))&I|(int64(uint64(f)>>(uint(H)%64))&G|int64(uint64(f)>>(uint(F)%64)))))*e, int64(23))
	goto d
g:
	aS = l2 + l3
	if !(3 < uint32(l3)) {
		cc = int64(*(*uint8)(unsafe.Add(a, uint32(aS+-1))))
		cd = int64(*(*uint16)(unsafe.Add(a, uint32(l2))))
		aw = cd
		ax = cc
		goto b
	}
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(aS+-4))))
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	aw = cf
	ax = ce
	goto b
s:
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	aT = l2 + l3 + -16
	cm = *(*int64)(unsafe.Add(a, uint32(aT)))
	g = bp ^ cm
	N = 56
	O = 65280
	P = 40
	Q = 16711680
	R = 24
	S = 4278190080
	T = 8
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	h = bq ^ cn
	r = (g<<(uint(N)%64) | g&O<<(uint(P)%64) | (g&Q<<(uint(R)%64) | g&S<<(uint(T)%64)) | (int64(uint64(g)>>(uint(T)%64))&S | int64(uint64(g)>>(uint(R)%64))&Q | (int64(uint64(g)>>(uint(P)%64))&O | int64(uint64(g)>>(uint(N)%64))))) * (h ^ -1)
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ar = l2
	aU = l3
	bs = base.I64_rotl(r<<(uint(N)%64)|r&O<<(uint(P)%64)|(r&Q<<(uint(R)%64)|r&S<<(uint(T)%64))|(int64(uint64(r)>>(uint(T)%64))&S|int64(uint64(r)>>(uint(R)%64))&Q|(int64(uint64(r)>>(uint(P)%64))&O|int64(uint64(r)>>(uint(N)%64))))^(br+aP)^(h<<(uint(N)%64)|h&O<<(uint(P)%64)|(h&Q<<(uint(R)%64)|h&S<<(uint(T)%64))|(int64(uint64(h)>>(uint(T)%64))&S|int64(uint64(h)>>(uint(R)%64))&Q|(int64(uint64(h)>>(uint(P)%64))&O|int64(uint64(h)>>(uint(N)%64)))))*g, int64(23))
t:
	co = *(*int64)(unsafe.Add(a, uint32(ar)))
	i = bp ^ co
	U = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	cp = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	j = bq ^ cp
	s = (i<<(uint(U)%64) | i&V<<(uint(W)%64) | (i&X<<(uint(Y)%64) | i&Z<<(uint(aa)%64)) | (int64(uint64(i)>>(uint(aa)%64))&Z | int64(uint64(i)>>(uint(Y)%64))&X | (int64(uint64(i)>>(uint(W)%64))&V | int64(uint64(i)>>(uint(U)%64))))) * (j ^ -1)
	bt = base.I64_rotl(s<<(uint(U)%64)|s&V<<(uint(W)%64)|(s&X<<(uint(Y)%64)|s&Z<<(uint(aa)%64))|(int64(uint64(s)>>(uint(aa)%64))&Z|int64(uint64(s)>>(uint(Y)%64))&X|(int64(uint64(s)>>(uint(W)%64))&V|int64(uint64(s)>>(uint(U)%64))))^(bs+br)^(j<<(uint(U)%64)|j&V<<(uint(W)%64)|(j&X<<(uint(Y)%64)|j&Z<<(uint(aa)%64))|(int64(uint64(j)>>(uint(aa)%64))&Z|int64(uint64(j)>>(uint(Y)%64))&X|(int64(uint64(j)>>(uint(W)%64))&V|int64(uint64(j)>>(uint(U)%64)))))*i, int64(23))
	aV = 16
	aW = aU + -16
	if uint32(aV) < uint32(aW) {
		ar = ar + aV
		aU = aW
		bs = bt
		goto t
	}
	x = bt
	goto d
u:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bi == 0 {
		goto v
	}
	Fn194(m, bi, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bh)
	m.G0 = b + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = c + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	al = b6 + c*20
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(al))) = l2
	bh = a8
	goto e
c:
	bf = 1
	bg = c + bf
	Fn259(m, b, c, aO, bg, 4, 20)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b4 == bf {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bg
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b5
	goto a
w:
	b0 = m.G1
	b1 = m.G0
	be = 32
	o = b1 - be
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	b2 = m.G2
	by = base.I64_extend_i32_u(b2+be) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = by | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = by | base.I64_extend_i32_u(o+12)
	b3 = m.G1
	Fn217(m, b3+1375, o+16, b0+495964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bj = 0
	bk = aJ
	goto r
l:
	bW = m.G1
	bX = m.G0
	bd = 32
	n = bX - bd
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	bY = m.G2
	bx = base.I64_extend_i32_u(bY+bd) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bx | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bx | base.I64_extend_i32_u(n+12)
	bZ = m.G1
	Fn217(m, bZ+1375, n+16, bW+494384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bc) <= uint32(v) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	av = bS + v*20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+16)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bV
	bh = bT
	goto e
q:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(l+as))))
	if a2 < 0 {
		a4 = a2
		at = as
		goto x
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l)))
	a3 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cq&-9187201950435737472))) >> 3)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l+a3))))
	a4 = bF
	at = a3
x:
	*(*uint8)(unsafe.Add(a, uint32(l+at))) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(l+(at+-8)&ai+8))) = uint8(aI)
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	a5 = 1
	a6 = bG - a4&a5
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = a6
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	a7 = bH + a5
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = a7
	a8 = 2
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l-at<<(uint(a8)%32)+-4))) = c
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if c != bI {
		goto a
	}
	aK = a7 + a6
	a9 = 107374182
	if uint32(aK) < uint32(a9) {
		goto y
	}
	ak = a9
z:
	if !(1 < uint32(ak-c)) {
		bJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		aO = bJ
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(aK) < uint32(c) {
		aO = aL
		goto c
	}
	Fn259(m, b, c, aL, ak, 4, 20)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if bK == 1 {
		aO = aL
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bL
	if ak != c {
		goto a
	}
	au = l1 + 32
	bM = m.G0
	w = bM - 16
	m.G0 = w
	aM = 4
	ba = *(*int32)(unsafe.Add(a, uint32(au)))
	bN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bb = ba << 1
	if uint32(aM) < uint32(bb) {
		goto A
	}
	aN = aM
B:
	Fn259(m, w+aM, ba, bN, aN, 4, 20)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bO != 1 {
		goto C
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ak = aK
	goto z
A:
	aN = bb
	goto B
C:
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = aN
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bR
	m.G0 = w + 16
	goto a
v:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, i, W, g, u, X, e, Y, v, Z, h, w, x, aa, ab int32
	var y, k, f, z, q, A, ac, ad, ae, r, d, l, B, af, C, D int32
	var E, ag, F, G, H, s, t, ah, j, I, J, K, L, n, ai, aj int32
	var ak, al, am, o, N, an, O, c, ao, P, Q, R, S, ap, aq, ar int32
	var T, U, p, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	V = m.G0
	b = V - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W != 2 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
l:
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = m.Env.PyObject_CallOneArg(m, X, g)
	a = m.M
	if e == 0 {
		goto m
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	ap = m.G15
	if e == ap {
		goto o
	}
	Fn2522(m, l0, l1, b+4, l2, l3)
	a = m.M
p:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10])))
	if 0 < ar {
		goto q
	}
	Fn224(m, e)
	a = m.M
a:
	m.G0 = b + 128
	return
e:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	goto e
m:
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto r
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	if ak == 2 {
		goto s
	}
	Fn187(m, b+127)
	a = m.M
s:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	if aj == am {
		goto t
	}
	o = b + 88
	N = 0
	an = m.G0
	O = 48
	c = an - O
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(N)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ao)
	Fn3039(m, c+36, c+47)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aJ
	m.G0 = c + O
	goto c
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	Fn2518(m, b+40, Y, v, Z&1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w != -1 {
		at = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if uint32(x) < 2 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = ab
	k = aa
v:
	if k == 0 {
		goto g
	}
	f = b + 52
	z = k * 24
	q = y
	A = k
w:
	Fn610(m, b+40, q, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ac != 1 {
		goto x
	}
	ax = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	ad = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = A
	D = ae
	E = 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aF
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	goto f
u:
	y = i + 4
	k = x
	goto v
z:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn2522(m, l0, l1, b+40, l2, l3)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		j = s
		goto h
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		j = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	j = ah
h:
	if l != 0 {
		goto B
	}
	if 1073741823 < j {
		goto b
	}
	I = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		goto i
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	goto e
g:
	Fn1977(m, l0, l1, v)
	a = m.M
	goto f
j:
	G = z + -24
	if G != 0 {
		z = G
		q = q + 24
		A = F
		goto w
	}
	goto g
C:
	if l != 2 {
		goto z
	}
	F = l
	goto j
x:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		F = r
		goto j
	}
	Fn1873(m, b+40, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B == -1 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	aA = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	C = l
	D = d
	E = B
	goto y
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
B:
	if 1073741823 < j {
		goto b
	}
	J = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto b
	}
	goto i
t:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn189(m, b+88)
	a = m.M
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = b + 88
	aK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aR
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	goto a
o:
	Fn1977(m, l0, l1, g)
	a = m.M
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c4, b, c5, n, G, S, aV, c6, bz, T, af, A, w, e, i, ag int32
	var ah, c7, c8, c9, bA, da, db, bB, ai, dc, bC, aW, aX, dd, bD, de int32
	var aY, df, bE, dg, aZ, dh, bF, di, H, o, p, a0, dj, dk, bG, dl int32
	var dm, dn, a1, U, aj, B, x, f, j, ak, al, do, dp, dq, bH, dr int32
	var ds, bI, am, dt, bJ, a2, a3, du, bK, dv, a4, dw, bL, dx, a5, dy int32
	var bM, dz, I, q, r, E, dA, O, bN, bO, an, a6, a7, a8, bP, bQ int32
	var bR, a9, ao, dB, ap, dC, dD, dE, bS, ba, bT, bU, bV, bW, bb, dF int32
	var bX, bY, bZ, b0, bc, dG, b1, dH, b2, dI, aq, V, bd, W, b3, X int32
	var be, b4, b5, P, b6, b7, ar, as, at, au, b8, b9, ca, cb, cc, bf int32
	var cd, ce, bg, cf, cg, ch, ci, cj, av, ck, cl, cm, cn, co, bh, aw int32
	var dJ, ax, dK, dL, dM, bi, bj, cp, cq, cr, cs, bk, dN, ct, cu, ay int32
	var Y, az, cv, cw, aA, aB, aC, Z, aD, C, y, g, k, aE, aF, dO int32
	var dP, dQ, cx, dR, dS, cy, aG, dT, cz, bl, bm, dU, cA, dV, bn, dW int32
	var cB, dX, bo, dY, cC, dZ, J, s, t, bp, cD, cE, Q, K, bq, br int32
	var cF, aH, cG, cH, cI, cJ, F, cK, aI, d0, aJ, d1, c, d2, d3, d4 int32
	var d5, d6, d7, d8, cL, L, aK, d9, aL, ea, d, eb, ec, ed, ee, ef int32
	var eg, eh, aa, ab, R, ac, cM, cN, aM, aN, cO, bs, aO, bt, cP, cQ int32
	var ei, ej, ad, aP, D, z, h, l, aQ, aR, ek, el, em, cR, en, eo int32
	var cS, aS, ep, cT, bu, bv, eq, cU, er, bw, es, cV, et, bx, eu, cW int32
	var ev, N, u, v, cX, ew, ex, cY, ey, ez, eA, by, cZ, eB, eC, ae int32
	var aT, c0, c1, aU, c2, c3 int64
	c4 = m.G0
	b = c4 - 32
	m.G0 = b
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = c5 + -1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S&134217728 == 0 {
		goto D
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if aV != 0 {
		goto E
	}
D:
	if S&268435456 != 0 {
		Y = 0
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
v:
	T = b + 16
	af = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if A == 0 {
		goto F
	}
	w = *(*int32)(unsafe.Add(a, uint32(af)))
	e = 0
G:
	i = e + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w+e))))
	ah = base.I32_extend8_s(ag)
	if ah <= -1 {
		goto H
	}
	H = i
k:
	if uint32(H) < uint32(A) {
		e = H
		goto G
	}
	o = H
	p = H
a:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = A - p
	*(*int32)(unsafe.Add(a, uint32(af))) = w + p
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p - o
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = w + o
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a0 == 0 {
		goto w
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	dl = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bz, a0, dk)
	a = m.M
	if dl != 0 {
		goto w
	}
	if dj == 0 {
		goto v
	}
	dm = m.G1
	dn = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bz, dm+85724, 3)
	a = m.M
	if dn == 0 {
		goto v
	}
w:
	ae = base.B2i32(a0 != 0)
f:
	m.G0 = b + 32
	return ae
e:
	cM = 0
	cN = R - ac
	if uint32(R) < uint32(cN) {
		goto J
	}
	aM = cN
K:
	switch int32(uint32(S)>>29) & 3 {
	default:
		aN = 0
	case 1:
		goto L
	case 2:
		goto M
	}
x:
	cO = S & 2097151
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = cM
N:
	cP = 65535
	if uint32(aN&cP) <= uint32(bt&cP) {
		goto O
	}
	cQ = 1
	ei = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	ej = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, aO, cO)
	a = m.M
	if ej == 0 {
		bt = bt + cQ
		goto N
	}
	ae = cQ
	goto f
u:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if az != 0 {
		goto P
	}
	cv = 0
	aa = cv
	ab = 1
	R = Y
	ac = cv
	goto e
E:
	if S&268435456 != 0 {
		Y = aV
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	a1 = 0
Q:
	U = b + 16
	aj = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if B == 0 {
		goto R
	}
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = 0
S:
	j = f + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x+f))))
	al = base.I32_extend8_s(ak)
	if al <= -1 {
		goto T
	}
	I = j
l:
	if uint32(I) < uint32(B) {
		f = I
		goto S
	}
	q = I
	r = I
b:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(U))) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = B - r
	*(*int32)(unsafe.Add(a, uint32(aj))) = x + r
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = r - q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = x + q
U:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		aa = n
		ab = G
		R = aV
		ac = a1
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(O) < 16 {
		goto V
	}
	bN = 0
	bO = 3
	an = (E + bO) & -4
	a6 = E - an
	a7 = O + a6
	a8 = a7 & bO
	if E == an {
		b0 = bN
		goto W
	}
	bP = 0
	if 4294967292 < uint32(a6) {
		bT = bP
		bU = bP
		goto X
	}
	bQ = 0
	bR = bQ
	a9 = bQ
Y:
	ao = E + a9
	dB = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	ap = -65
	dC = int32(*(*int8)(unsafe.Add(a, uint32(ao+1))))
	dD = int32(*(*int8)(unsafe.Add(a, uint32(ao+2))))
	dE = int32(*(*int8)(unsafe.Add(a, uint32(ao+3))))
	bS = bR + base.B2i32(ap < dB) + base.B2i32(ap < dC) + base.B2i32(ap < dD) + base.B2i32(ap < dE)
	ba = a9 + 4
	if ba != 0 {
		bR = bS
		a9 = ba
		goto Y
	}
	bT = bS
	bU = ba
X:
	bV = bT
	bW = a6
	bb = E + bU
Z:
	dF = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	bX = bV + base.B2i32(-65 < dF)
	bY = 1
	bZ = bW + bY
	if bZ != 0 {
		bV = bX
		bW = bZ
		bb = bb + bY
		goto Z
	}
	b0 = bX
W:
	if a8 == 0 {
		aq = bN
		goto m
	}
	bc = an + a7&2147483644
	dG = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	b1 = base.B2i32(-65 < dG)
	if a8 == 1 {
		aq = b1
		goto m
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(bc)+1)))
	b2 = b1 + base.B2i32(-65 < dH)
	if a8 == 2 {
		aq = b2
		goto m
	}
	dI = int32(*(*int8)(unsafe.Add(a, uint32(bc)+2)))
	aq = b2 + base.B2i32(-65 < dI)
m:
	V = an
	bd = aq + b0
	W = int32(uint32(a7) >> 2)
aa:
	if W == 0 {
		ck = bd
		goto ab
	}
	b3 = 192
	if uint32(W) < uint32(b3) {
		goto ac
	}
	X = b3
ad:
	be = X & 3
	b4 = X << 2
	b5 = b4 & 1008
	if b5 != 0 {
		goto ae
	}
	bf = 0
af:
	cd = 16711935
	ce = int32(uint32((int32(uint32(bf)>>8)&cd+bf&cd)*65537)>>16) + bd
	if be == 0 {
		V = V + b4
		bd = ce
		W = W - X
		goto aa
	}
	bg = V + X&252<<2
	cf = *(*int32)(unsafe.Add(a, uint32(bg)))
	cg = (int32(uint32(cf^-1)>>7) | int32(uint32(cf)>>6)) & 16843009
	if be == 1 {
		av = cg
		goto y
	}
	ch = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ci = (int32(uint32(ch^-1)>>7)|int32(uint32(ch)>>6))&16843009 + cg
	if be == 2 {
		av = ci
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	av = (int32(uint32(cj^-1)>>7)|int32(uint32(cj)>>6))&16843009 + ci
y:
	ck = int32(uint32((int32(uint32(av)>>8)&459007+av&16711935)*65537)>>16) + ce
ab:
	ay = ck
n:
	a1 = a1 + base.B2i32(dA != 0) + ay
	goto Q
F:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	goto I
H:
	c7 = m.G1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+76202+ag))))
	switch c8 + -2 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		o = e
		p = i
		goto a
	}
g:
	aZ = e + 2
	dh = m.G1
	if uint32(aZ) < uint32(A) {
		goto aj
	}
	bF = dh + 38903
ak:
	di = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	if -64 <= di {
		o = e
		p = aZ
		goto a
	}
	H = e + 3
	goto k
o:
	aX = e + 2
	dd = m.G1
	if uint32(aX) < uint32(A) {
		goto al
	}
	bD = dd + 38903
am:
	de = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	if -65 < de {
		o = e
		p = aX
		goto a
	}
	aY = e + 3
	df = m.G1
	if uint32(aY) < uint32(A) {
		goto an
	}
	bE = df + 38903
ao:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	if -65 < dg {
		o = e
		p = aY
		goto a
	}
	H = e + 4
	goto k
ap:
	if -113 < aW {
		o = e
		p = i
		goto a
	}
	goto o
aq:
	if 48 <= uint32((aW+112)&255) {
		o = e
		p = i
		goto a
	}
	goto o
ar:
	if 2 < uint32((ah+15)&255) {
		o = e
		p = i
		goto a
	}
	if -64 <= aW {
		o = e
		p = i
		goto a
	}
	goto o
as:
	if uint32((ah+31)&255) < 12 {
		goto at
	}
	if ah&-2 != -18 {
		o = e
		p = i
		goto a
	}
	if -64 <= ai {
		o = e
		p = i
		goto a
	}
	goto g
au:
	if -97 < ai {
		o = e
		p = i
		goto a
	}
	goto g
av:
	if ai&-32 != -96 {
		o = e
		p = i
		goto a
	}
	goto g
ai:
	dc = m.G1
	if uint32(i) < uint32(A) {
		goto aw
	}
	bC = dc + 38903
ax:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	switch ag + -240 {
	case 0:
		goto aq
	default:
		goto ar
	case 4:
		goto ap
	}
ah:
	db = m.G1
	if uint32(i) < uint32(A) {
		goto ay
	}
	bB = db + 38903
az:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	switch ag + -224 {
	case 0:
		goto av
	default:
		goto as
	case 13:
		goto au
	}
ag:
	c9 = m.G1
	if uint32(i) < uint32(A) {
		goto aA
	}
	bA = c9 + 38903
aB:
	da = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	if -64 <= da {
		o = e
		p = i
		goto a
	}
	H = e + 2
	goto k
aA:
	bA = w + i
	goto aB
ay:
	bB = w + i
	goto az
aw:
	bC = w + i
	goto ax
at:
	if -64 <= ai {
		o = e
		p = i
		goto a
	}
	goto g
al:
	bD = w + aX
	goto am
an:
	bE = w + aY
	goto ao
aj:
	bF = w + aZ
	goto ak
R:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto U
T:
	do = m.G1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+76202+ak))))
	switch dp + -2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
		q = f
		r = j
		goto b
	}
h:
	a5 = f + 2
	dy = m.G1
	if uint32(a5) < uint32(B) {
		goto aF
	}
	bM = dy + 38903
aG:
	dz = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	if -64 <= dz {
		q = f
		r = a5
		goto b
	}
	I = f + 3
	goto l
p:
	a3 = f + 2
	du = m.G1
	if uint32(a3) < uint32(B) {
		goto aH
	}
	bK = du + 38903
aI:
	dv = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if -65 < dv {
		q = f
		r = a3
		goto b
	}
	a4 = f + 3
	dw = m.G1
	if uint32(a4) < uint32(B) {
		goto aJ
	}
	bL = dw + 38903
aK:
	dx = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	if -65 < dx {
		q = f
		r = a4
		goto b
	}
	I = f + 4
	goto l
aL:
	if -113 < a2 {
		q = f
		r = j
		goto b
	}
	goto p
aM:
	if 48 <= uint32((a2+112)&255) {
		q = f
		r = j
		goto b
	}
	goto p
aN:
	if 2 < uint32((al+15)&255) {
		q = f
		r = j
		goto b
	}
	if -64 <= a2 {
		q = f
		r = j
		goto b
	}
	goto p
aO:
	if uint32((al+31)&255) < 12 {
		goto aP
	}
	if al&-2 != -18 {
		q = f
		r = j
		goto b
	}
	if -64 <= am {
		q = f
		r = j
		goto b
	}
	goto h
aQ:
	if -97 < am {
		q = f
		r = j
		goto b
	}
	goto h
aR:
	if am&-32 != -96 {
		q = f
		r = j
		goto b
	}
	goto h
aE:
	dt = m.G1
	if uint32(j) < uint32(B) {
		goto aS
	}
	bJ = dt + 38903
aT:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	switch ak + -240 {
	case 0:
		goto aM
	default:
		goto aN
	case 4:
		goto aL
	}
aD:
	ds = m.G1
	if uint32(j) < uint32(B) {
		goto aU
	}
	bI = ds + 38903
aV:
	am = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	switch ak + -224 {
	case 0:
		goto aR
	default:
		goto aO
	case 13:
		goto aQ
	}
aC:
	dq = m.G1
	if uint32(j) < uint32(B) {
		goto aW
	}
	bH = dq + 38903
aX:
	dr = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	if -64 <= dr {
		q = f
		r = j
		goto b
	}
	I = f + 2
	goto l
aW:
	bH = x + j
	goto aX
aU:
	bI = x + j
	goto aV
aS:
	bJ = x + j
	goto aT
aP:
	if -64 <= am {
		q = f
		r = j
		goto b
	}
	goto h
aH:
	bK = x + a3
	goto aI
aJ:
	bL = x + a4
	goto aK
aF:
	bM = x + a5
	goto aG
V:
	if O != 0 {
		goto aY
	}
	ay = 0
	goto n
ac:
	X = W
	goto ad
ae:
	P = V
	b6 = 0
aZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	ar = -1
	as = 7
	at = 6
	au = 16843009
	b8 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	cb = (int32(uint32(b7^ar)>>(uint(as)%32))|int32(uint32(b7)>>(uint(at)%32)))&au + ((int32(uint32(b8^ar)>>(uint(as)%32))|int32(uint32(b8)>>(uint(at)%32)))&au + ((int32(uint32(b9^ar)>>(uint(as)%32))|int32(uint32(b9)>>(uint(at)%32)))&au + ((int32(uint32(ca^ar)>>(uint(as)%32))|int32(uint32(ca)>>(uint(at)%32)))&au + b6)))
	cc = P + 16
	if cc != V+b5 {
		P = cc
		b6 = cb
		goto aZ
	}
	bf = cb
	goto af
aY:
	cl = O & 3
	cm = 0
	if uint32(O) < 4 {
		cp = cm
		cq = cm
		goto a0
	}
	cn = 0
	co = cn
	bh = cn
a1:
	aw = E + bh
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	ax = -65
	dK = int32(*(*int8)(unsafe.Add(a, uint32(aw+1))))
	dL = int32(*(*int8)(unsafe.Add(a, uint32(aw+2))))
	dM = int32(*(*int8)(unsafe.Add(a, uint32(aw+3))))
	bi = co + base.B2i32(ax < dJ) + base.B2i32(ax < dK) + base.B2i32(ax < dL) + base.B2i32(ax < dM)
	bj = bh + 4
	if O&12 != bj {
		co = bi
		bh = bj
		goto a1
	}
	if cl == 0 {
		ay = bi
		goto n
	}
	cp = bi
	cq = bj
a0:
	cr = cp
	cs = cl
	bk = E + cq
a2:
	dN = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	ct = cr + base.B2i32(-65 < dN)
	cu = cs + -1
	if cu != 0 {
		cr = ct
		cs = cu
		bk = bk + 1
		goto a2
	}
	ay = ct
	goto n
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	cw = 0
	aA = cw
	aB = cw
	aC = az
z:
	Z = b + 16
	aD = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if C == 0 {
		goto a3
	}
	y = *(*int32)(unsafe.Add(a, uint32(aD)))
	g = 0
a4:
	k = g + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y+g))))
	aF = base.I32_extend8_s(aE)
	if aF <= -1 {
		goto a5
	}
	J = k
q:
	if uint32(J) < uint32(C) {
		g = J
		goto a4
	}
	s = J
	t = J
c:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = C - t
	*(*int32)(unsafe.Add(a, uint32(aD))) = y + t
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = t - s
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = y + s
a6:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp == 0 {
		aa = n
		ab = G
		R = Y
		ac = aA
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = aC
	K = bp
	bq = 0
a7:
	if K == bp+cD {
		goto a8
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if br <= -1 {
		goto a9
	}
	aH = K + 1
A:
	cG = aH - K + bq
	cH = Q + -1
	if cH != 0 {
		Q = cH
		K = aH
		bq = cG
		goto a7
	}
	cL = cG
ba:
	L = cL + aB
	if uint32(n) < uint32(L) {
		goto bb
	}
	aa = L
	ab = G
	R = Y
	ac = az
	goto e
bc:
	if uint32(n) < uint32(F) {
		goto bd
	}
	aa = F
	ab = G
	R = Y
	ac = az
	goto e
a3:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	goto a6
a5:
	dO = m.G1
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO+76202+aE))))
	switch dP + -2 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	default:
		s = g
		t = k
		goto c
	}
i:
	bo = g + 2
	dY = m.G1
	if uint32(bo) < uint32(C) {
		goto bh
	}
	cC = dY + 38903
bi:
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	if -64 <= dZ {
		s = g
		t = bo
		goto c
	}
	J = g + 3
	goto q
r:
	bm = g + 2
	dU = m.G1
	if uint32(bm) < uint32(C) {
		goto bj
	}
	cA = dU + 38903
bk:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	if -65 < dV {
		s = g
		t = bm
		goto c
	}
	bn = g + 3
	dW = m.G1
	if uint32(bn) < uint32(C) {
		goto bl
	}
	cB = dW + 38903
bm:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(cB))))
	if -65 < dX {
		s = g
		t = bn
		goto c
	}
	J = g + 4
	goto q
bn:
	if -113 < bl {
		s = g
		t = k
		goto c
	}
	goto r
bo:
	if 48 <= uint32((bl+112)&255) {
		s = g
		t = k
		goto c
	}
	goto r
bp:
	if 2 < uint32((aF+15)&255) {
		s = g
		t = k
		goto c
	}
	if -64 <= bl {
		s = g
		t = k
		goto c
	}
	goto r
bq:
	if uint32((aF+31)&255) < 12 {
		goto br
	}
	if aF&-2 != -18 {
		s = g
		t = k
		goto c
	}
	if -64 <= aG {
		s = g
		t = k
		goto c
	}
	goto i
bs:
	if -97 < aG {
		s = g
		t = k
		goto c
	}
	goto i
bt:
	if aG&-32 != -96 {
		s = g
		t = k
		goto c
	}
	goto i
bg:
	dT = m.G1
	if uint32(k) < uint32(C) {
		goto bu
	}
	cz = dT + 38903
bv:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	switch aE + -240 {
	case 0:
		goto bo
	default:
		goto bp
	case 4:
		goto bn
	}
bf:
	dS = m.G1
	if uint32(k) < uint32(C) {
		goto bw
	}
	cy = dS + 38903
bx:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	switch aE + -224 {
	case 0:
		goto bt
	default:
		goto bq
	case 13:
		goto bs
	}
be:
	dQ = m.G1
	if uint32(k) < uint32(C) {
		goto by
	}
	cx = dQ + 38903
bz:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	if -64 <= dR {
		s = g
		t = k
		goto c
	}
	J = g + 2
	goto q
by:
	cx = y + k
	goto bz
bw:
	cy = y + k
	goto bx
bu:
	cz = y + k
	goto bv
br:
	if -64 <= aG {
		s = g
		t = k
		goto c
	}
	goto i
bj:
	cA = y + bm
	goto bk
bl:
	cB = y + bn
	goto bm
bh:
	cC = y + bo
	goto bi
a8:
	if Q == 0 {
		cL = bq
		goto ba
	}
	cI = cD + aB
	cJ = aC - Q + aA
	if cE == 0 {
		aA = cJ
		aB = cI
		aC = Q
		goto z
	}
	F = cI + cE
	cK = Q + -1
	if cK != 0 {
		aA = cJ + 1
		aB = F
		aC = cK
		goto z
	}
	goto bc
a9:
	if !(4294967264 <= uint32(br)) {
		aH = K + 2
		goto A
	}
	if 4294967279 < uint32(br) {
		goto bA
	}
	cF = 3
bB:
	aH = K + cF
	goto A
bA:
	cF = 4
	goto bB
bd:
	aI = 0
	d0 = m.G1
	aJ = d0 + 522688
	d1 = m.G0
	c = d1 - 32
	m.G0 = c
	if uint32(n) < uint32(aI) {
		goto bC
	}
	if uint32(n) < uint32(F) {
		goto bD
	}
	d2 = m.G2
	aT = base.I64_extend_i32_u(d2+32) << 32
	if uint32(aI) <= uint32(F) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT | base.I64_extend_i32_u(c+8)
	d3 = m.G1
	Fn217(m, d3+1206, c+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT | base.I64_extend_i32_u(c+8)
	d8 = m.G1
	Fn217(m, d8+1881, c+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	d6 = m.G2
	c1 = base.I64_extend_i32_u(d6+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c1 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c1 | base.I64_extend_i32_u(c+8)
	d7 = m.G1
	Fn217(m, d7+1881, c+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	d4 = m.G2
	c0 = base.I64_extend_i32_u(d4+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c0 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0 | base.I64_extend_i32_u(c+8)
	d5 = m.G1
	Fn217(m, d5+1824, c+16, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	aK = 0
	d9 = m.G1
	aL = d9 + 522704
	ea = m.G0
	d = ea - 32
	m.G0 = d
	if uint32(n) < uint32(aK) {
		goto bF
	}
	if uint32(n) < uint32(L) {
		goto bG
	}
	eb = m.G2
	aU = base.I64_extend_i32_u(eb+32) << 32
	if uint32(aK) <= uint32(L) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU | base.I64_extend_i32_u(d+8)
	ec = m.G1
	Fn217(m, ec+1206, d+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU | base.I64_extend_i32_u(d+8)
	eh = m.G1
	Fn217(m, eh+1881, d+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	ef = m.G2
	c3 = base.I64_extend_i32_u(ef+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c3 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c3 | base.I64_extend_i32_u(d+8)
	eg = m.G1
	Fn217(m, eg+1881, d+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	ed = m.G2
	c2 = base.I64_extend_i32_u(ed+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c2 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c2 | base.I64_extend_i32_u(d+8)
	ee = m.G1
	Fn217(m, ee+1824, d+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aM = cM
	goto K
M:
	aN = int32(uint32(aM&65534) >> 1)
	goto x
L:
	aN = aM
	goto x
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
B:
	ad = b + 16
	aP = b + 8
	D = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if D == 0 {
		goto bI
	}
	z = *(*int32)(unsafe.Add(a, uint32(aP)))
	h = 0
bJ:
	l = h + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+h))))
	aR = base.I32_extend8_s(aQ)
	if aR <= -1 {
		goto bK
	}
	N = l
s:
	if uint32(N) < uint32(D) {
		h = N
		goto bJ
	}
	u = N
	v = N
d:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = D - v
	*(*int32)(unsafe.Add(a, uint32(aP))) = z + v
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = v - u
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = z + u
bL:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cX == 0 {
		goto bM
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ey = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, aO, cX, ex)
	a = m.M
	if ey != 0 {
		goto bN
	}
	if ew == 0 {
		goto B
	}
	ez = m.G1
	eA = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, aO, ez+85724, 3)
	a = m.M
	if eA == 0 {
		goto B
	}
bN:
	ae = 1
	goto f
bM:
	by = 0
bO:
	if uint32(by&65535) < uint32((aM-aN)&65535) {
		goto bP
	}
	ae = 0
	goto f
bI:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto bL
bK:
	ek = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+76202+aQ))))
	switch el + -2 {
	case 0:
		goto bQ
	case 1:
		goto bR
	case 2:
		goto bS
	default:
		u = h
		v = l
		goto d
	}
j:
	bx = h + 2
	eu = m.G1
	if uint32(bx) < uint32(D) {
		goto bT
	}
	cW = eu + 38903
bU:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	if -64 <= ev {
		u = h
		v = bx
		goto d
	}
	N = h + 3
	goto s
t:
	bv = h + 2
	eq = m.G1
	if uint32(bv) < uint32(D) {
		goto bV
	}
	cU = eq + 38903
bW:
	er = int32(*(*int8)(unsafe.Add(a, uint32(cU))))
	if -65 < er {
		u = h
		v = bv
		goto d
	}
	bw = h + 3
	es = m.G1
	if uint32(bw) < uint32(D) {
		goto bX
	}
	cV = es + 38903
bY:
	et = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	if -65 < et {
		u = h
		v = bw
		goto d
	}
	N = h + 4
	goto s
bZ:
	if -113 < bu {
		u = h
		v = l
		goto d
	}
	goto t
b0:
	if 48 <= uint32((bu+112)&255) {
		u = h
		v = l
		goto d
	}
	goto t
b1:
	if 2 < uint32((aR+15)&255) {
		u = h
		v = l
		goto d
	}
	if -64 <= bu {
		u = h
		v = l
		goto d
	}
	goto t
b2:
	if uint32((aR+31)&255) < 12 {
		goto b3
	}
	if aR&-2 != -18 {
		u = h
		v = l
		goto d
	}
	if -64 <= aS {
		u = h
		v = l
		goto d
	}
	goto j
b4:
	if -97 < aS {
		u = h
		v = l
		goto d
	}
	goto j
b5:
	if aS&-32 != -96 {
		u = h
		v = l
		goto d
	}
	goto j
bS:
	ep = m.G1
	if uint32(l) < uint32(D) {
		goto b6
	}
	cT = ep + 38903
b7:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	switch aQ + -240 {
	case 0:
		goto b0
	default:
		goto b1
	case 4:
		goto bZ
	}
bR:
	eo = m.G1
	if uint32(l) < uint32(D) {
		goto b8
	}
	cS = eo + 38903
b9:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	switch aQ + -224 {
	case 0:
		goto b5
	default:
		goto b2
	case 13:
		goto b4
	}
bQ:
	em = m.G1
	if uint32(l) < uint32(D) {
		goto ca
	}
	cR = em + 38903
cb:
	en = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	if -64 <= en {
		u = h
		v = l
		goto d
	}
	N = h + 2
	goto s
ca:
	cR = z + l
	goto cb
b8:
	cS = z + l
	goto b9
b6:
	cT = z + l
	goto b7
b3:
	if -64 <= aS {
		u = h
		v = l
		goto d
	}
	goto j
bV:
	cU = z + bv
	goto bW
bX:
	cV = z + bw
	goto bY
bT:
	cW = z + bx
	goto bU
C:
	ae = cZ
	goto f
bP:
	cZ = 1
	eB = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	eC = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, aO, cO)
	a = m.M
	if eC == 0 {
		by = by + cZ
		goto bO
	}
	goto C
	goto C
}
func Fn2866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aS, c, o, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, j, p, aT, S, aU, q, T, t, U, aV, r, k int32
	var aW, aX, b, d, f, u, V, i, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aY, g, e, h, v, aD, s int32
	var aE, aZ, l, aF, aG, aH, w, aI, aJ, a0, a1, x, a2, a3, n, aK int32
	var aL, aM, y, aN, aO, a4, a5, a6, aP, z, aQ, a7, aR int32
	_ = aT
	aS = m.G0
	c = aS - 96
	m.G0 = c
	o = l0 + 72
	A = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	p = 17
	aT = base.B2i32(uint32(p) < uint32(j))
	if uint32(p) < uint32(j) {
		goto h
	}
	S = p
i:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(j) {
		goto j
	}
	q = j
k:
	if 16 < uint32(S-q) {
		r = j
		goto c
	}
	if 4294967278 < uint32(q) {
		goto d
	}
	T = q + 16
	if T < 0 {
		goto d
	}
	Fn2869(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(T))%32))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == -1 {
		goto l
	}
	if t != 0 {
		goto m
	}
d:
	U = m.G1
	Fn217(m, U+201954, 35, U+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 96
	return
a:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	if h != 0 {
		goto b
	}
	v = e<<2 + 8
n:
	aD = *(*int32)(unsafe.Add(a, uint32(c+20+v)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(s) < 18 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if aE != s {
		x = aE
		goto e
	}
	aZ = m.G0
	l = aZ - 16
	m.G0 = l
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aF) < 18 {
		aH = aF
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG < 0 {
		goto q
	}
	aH = aG
p:
	Fn2869(m, l+8, l0, int32(1)<<(uint(32-base.I32_clz(aH))%32))
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if w == -1 {
		goto r
	}
	if w != 0 {
		goto s
	}
	aI = m.G1
	Fn296(m, aI+201954, 17, aI+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2746(m, aY, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = l0 + 4
	if 18 <= uint32(r) {
		goto t
	}
	b = 17
	d = r
	f = k
	u = o
u:
	if uint32(d) < uint32(b) {
		goto v
	}
	g = d
	e = 0
	h = 0
	goto a
h:
	S = j
	goto i
j:
	q = aU
	goto k
l:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	r = aV
	goto c
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = r
	d = aW
	f = aX
	u = k
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f+d<<2))) = R
	V = 1
	i = 0
	W = d + V
	if W == b {
		g = b
		e = V
		h = i
		goto a
	}
	X = 2
	*(*int32)(unsafe.Add(a, uint32(f+W<<(uint(X)%32)))) = Q
	Y = d + X
	if Y == b {
		g = b
		e = 2
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+Y<<2))) = P
	Z = 3
	aa = d + Z
	if aa == b {
		g = b
		e = Z
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aa<<2))) = O
	ab = 4
	ac = d + ab
	if ac == b {
		g = b
		e = ab
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+ac<<2))) = N
	ad = 5
	ae = d + ad
	if ae == b {
		g = b
		e = ad
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+ae<<2))) = L
	af = 6
	ag = d + af
	if ag == b {
		g = b
		e = af
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+ag<<2))) = K
	ah = 7
	ai = d + ah
	if ai == b {
		g = b
		e = ah
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+ai<<2))) = J
	aj = 8
	ak = d + aj
	if ak == b {
		g = b
		e = aj
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+ak<<2))) = I
	al = 9
	am = d + al
	if am == b {
		g = b
		e = al
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+am<<2))) = H
	an = 10
	ao = d + an
	if ao == b {
		g = b
		e = an
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+ao<<2))) = G
	ap = 11
	aq = d + ap
	if aq == b {
		g = b
		e = ap
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aq<<2))) = F
	ar = 12
	as = d + ar
	if as == b {
		g = b
		e = ar
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+as<<2))) = E
	at = 13
	au = d + at
	if au == b {
		g = b
		e = at
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+au<<2))) = D
	av = 14
	aw = d + av
	if aw == b {
		g = b
		e = av
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aw<<2))) = C
	ax = 15
	ay = d + ax
	if ay == b {
		g = b
		e = ax
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+ay<<2))) = B
	az = 16
	aA = d + az
	if aA == b {
		g = b
		e = az
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+aA<<2))) = A
	aB = 17
	aC = d + aB
	if aC == b {
		g = b
		e = aB
		h = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	goto b
f:
	aR = v + 4
	if aR != 76 {
		v = aR
		goto n
	}
	goto b
o:
	if s != 17 {
		aP = k
		z = o
		aQ = s
		goto g
	}
	a3 = m.G0
	n = a3 - 16
	m.G0 = n
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aK) < 18 {
		aM = aK
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aL < 0 {
		goto x
	}
	aM = aL
w:
	Fn2869(m, n+8, l0, int32(1)<<(uint(32-base.I32_clz(aM))%32))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if y == -1 {
		goto y
	}
	if y != 0 {
		goto z
	}
	aN = m.G1
	Fn296(m, aN+201954, 17, aN+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(a2+x<<2))) = aD
	goto f
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = a1
	goto e
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn194(m, w, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aJ = m.G1
	Fn191(m, aJ+201954, 17, aJ+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = l + 16
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(aP+aQ<<2))) = aD
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
	goto f
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = a6
	z = k
	aQ = a5
	goto g
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn194(m, y, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aO = m.G1
	Fn191(m, aO+201954, 17, aO+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = n + 16
	goto B
}
func Fn2878(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, b, av, F, S, aw, ax, l, r, ay, T, U, n, g, f, V int32
	var G, d, s, t, u, W, az, aA, H, aB, aC, I, X, Y, aD, v int32
	var J, Z, aE, K, aF, L, aG, N, o, w, aH, aa, p, aI, x, ab int32
	var aJ, ac, aK, aL, y, aM, aN, aO, ad, z, aP, aQ, aR, aS, aT, A int32
	var ae, aU, af, e, aV, aW, aX, aY, ag, aZ, a0, a1, a2, a3, ah, a4 int32
	var a5, a6, ai, a7, a8, a9, aj, ba, j, bb, ak, bc, bd, be, O, bf int32
	var al, P, am, Q, bg, i, an, ao, bh, B, C, D, bi, ap, bj, k int32
	var bk, aq, bl, E, q, bm, bn, R, ar, bo int32
	var h, c, bp, bq, br, bs, bt, bu, bv, as, bw, bx, by, bz, bA, at int64
	au = m.G0
	b = au - 144
	m.G0 = b
	av = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[10])))
	if F <= -1 {
		goto k
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10]))) = F + 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[11]))))
	if aw == 0 {
		goto l
	}
	Fn186(m)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = ax
m:
	if l == -1 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = base.B2i32(r == l)
	if r == l {
		goto o
	}
	T = r
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	if ay == 0 {
		l = r
		goto m
	}
	U = 16
	n = b + U
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	if f == 0 {
		goto g
	}
	V = f + -7
	if uint32(f) < uint32(V) {
		goto q
	}
	G = V
r:
	d = 0
s:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	t = base.I32_extend8_s(s)
	if t < 0 {
		goto t
	}
	if ((g+3)&-4-g-d)&3 != 0 {
		goto u
	}
	if uint32(G) <= uint32(d) {
		o = d
		goto h
	}
	u = d
v:
	W = g + u
	az = *(*int32)(unsafe.Add(a, uint32(W+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if (az|aA)&-2139062144 != 0 {
		o = u
		goto h
	}
	H = u + 8
	if uint32(H) < uint32(G) {
		u = H
		goto v
	}
	o = H
h:
	if uint32(f) <= uint32(o) {
		p = o
		goto b
	}
	w = o
w:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(g+w))))
	if aH < 0 {
		p = w
		goto b
	}
	aa = w + 1
	if f != aa {
		w = aa
		goto w
	}
g:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aI != 1 {
		goto y
	}
	x = m.Env.Malloc(m, int32(8))
	a = m.M
	if x == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 13
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 202592
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + -1
	E = x
	q = ab + 523828
i:
	if E != 0 {
		goto A
	}
	m.Env.PyErr_SetRaisedException(m, q)
	a = m.M
	R = 0
j:
	ar = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[10]))) = bo + -1
	m.G0 = b + 144
	return R
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi + -1
	if D == 1 {
		E = B
		q = C
		goto i
	}
	ap = m.G1
	bj = m.G0
	k = bj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 205095
	bk = m.G2
	aq = 8
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(bk+aq)<<32 | base.I64_extend_i32_u(k)
	bl = m.G1
	Fn217(m, bl+3861, k+aq, ap+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn193(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Q = m.G1
	bg = m.G0
	i = bg - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 461777
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q + 526060
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 143
	an = m.G2
	at = 32
	ao = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(an+28)<<(uint(at)%64) | base.I64_extend_i32_u(i+ao)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(an+ao)<<(uint(at)%64) | base.I64_extend_i32_u(i)
	bh = m.G1
	Fn217(m, bh+3518, i+16, Q+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	be = m.G0
	O = be - 16
	m.G0 = O
	if F != -1 {
		goto E
	}
	bf = m.G2
	al = 8
	P = m.G1
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(bf+al)<<32 | base.I64_extend_i32_u(P+525684)
	Fn217(m, P+3861, O+al, P+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	br = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	aO = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(aO+8)<<32 | base.I64_extend_i32_u(b)
	ad = m.Env.PyUnicodeWriter_Create(m, int32(0))
	a = m.M
	if ad != 0 {
		goto F
	}
	z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if z == 0 {
		goto G
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	if aR == 2 {
		goto H
	}
	Fn187(m, b+143)
	a = m.M
H:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	if aQ == aT {
		goto B
	}
	A = b + 104
	ae = 0
	aU = m.G0
	af = 48
	e = aU - af
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ae)
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aV)
	Fn3039(m, e+36, e+47)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = bv
	m.G0 = e + af
I:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	B = aX
	C = aW
	D = aY
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	aK = Fn436(m, b+16, ac+206318, 24)
	a = m.M
	if aK != 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	y = m.Env.Malloc(m, int32(12))
	a = m.M
	if y == 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aM
	bq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(y))) = bq
	aN = m.G1
	E = y
	q = aN + 526028
	goto i
o:
	T = l + 1
	goto p
q:
	G = 0
	goto r
b:
	if uint32(p) < uint32(f) {
		d = p
		goto s
	}
	goto g
u:
	p = d + 1
	goto b
t:
	h = 1103806595072
	aB = m.G1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+76202+s))))
	switch aC + -2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto x
e:
	p = N + 1
	goto b
d:
	L = d + 2
	if uint32(f) <= uint32(L) {
		c = 0
		goto a
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(g+L))))
	if aG <= -65 {
		N = L
		goto e
	}
	c = 2203318222848
	goto a
M:
	J = int32(*(*int8)(unsafe.Add(a, uint32(g+Y))))
	switch s + -240 {
	case 0:
		goto N
	default:
	case 4:
		goto O
	}
	if 2 < uint32((t+15)&255) {
		c = h
		goto a
	}
	if J < -64 {
		goto f
	}
	c = h
	goto a
P:
	v = int32(*(*int8)(unsafe.Add(a, uint32(g+X))))
	switch s + -224 {
	case 0:
		goto Q
	default:
	case 13:
		goto R
	}
	if uint32((t+31)&255) < 12 {
		goto S
	}
	if t&-2 != -18 {
		c = h
		goto a
	}
	if v < -64 {
		goto d
	}
	c = h
	goto a
T:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(g+I))))
	if -65 < aD {
		c = h
		goto a
	}
	N = I
	goto e
L:
	Y = d + 1
	if uint32(Y) < uint32(f) {
		goto M
	}
	c = 0
	goto a
K:
	X = d + 1
	if uint32(X) < uint32(f) {
		goto P
	}
	c = 0
	goto a
J:
	I = d + 1
	if uint32(I) < uint32(f) {
		goto T
	}
	c = 0
	goto a
R:
	if -97 < v {
		c = h
		goto a
	}
	goto d
Q:
	if v&-32 == -96 {
		goto d
	}
	c = h
	goto a
S:
	if v < -64 {
		goto d
	}
	c = h
	goto a
f:
	Z = d + 2
	if uint32(Z) < uint32(f) {
		goto U
	}
	c = 0
	goto a
O:
	if -113 < J {
		c = h
		goto a
	}
	goto f
N:
	if uint32((J+112)&255) < 48 {
		goto f
	}
	c = h
	goto a
U:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(g+Z))))
	if !(aE <= -65) {
		c = 2203318222848
		goto a
	}
	K = d + 3
	if uint32(f) <= uint32(K) {
		c = 0
		goto a
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(g+K))))
	if aF < -64 {
		N = K
		goto e
	}
	c = 3302829850624
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ag = m.G1
	aZ = Fn421(m, b+16, ag+524356, ag+32570, b+8)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aZ == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if base.I32_wrap_i64(as)&1 == 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.Env.PyUnicodeWriter_Discard(m, a3)
	a = m.M
	B = a1
	C = a0
	D = a2
	goto c
G:
	Fn189(m, b+104)
	a = m.M
	goto I
X:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bd + -1
	R = ai
	goto j
W:
	aj = m.G1
	ba = m.G0
	j = ba - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 205647
	bb = m.G2
	ak = 8
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(bb+ak)<<32 | base.I64_extend_i32_u(j)
	bc = m.G1
	Fn217(m, bc+3861, j+ak, aj+525996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if base.I32_wrap_i64(as)&1 != 0 {
		a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
		a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
		a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
		m.Env.PyUnicodeWriter_Discard(m, ah)
		a = m.M
		B = a5
		C = a4
		D = a6
		goto c
	}
	ai = m.Env.PyUnicodeWriter_Finish(m, ah)
	a = m.M
	if ai != 0 {
		goto X
	}
	Fn286(m, b+96)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if bw != 1 {
		goto Y
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	B = a8
	C = a7
	D = a9
	goto c
Y:
	Fn189(m, b+64)
	a = m.M
	goto Z
E:
	am = m.G1
	Fn217(m, am+205296, 125, am+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Fn190(m, E, bm, bn)
	a = m.M
	R = 0
	goto j
}
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, n, e, f, B, C, g, h, o, p, q, D, E int32
	var F, r, G, H, I, J, K, d, i, s, L, N, O, t, u, j int32
	var P, c, v, w, Q, k int32
	var l, R, S, T, U, V, x int64
	y = m.G0
	b = y - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn2890(m, b+40, z, A, n, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f != -3 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32((l2+-48)&255) < 10 {
		goto c
	}
	o = l2 & 255
	switch o + -73 {
	case 0, 5:
		goto c
	case 1, 2, 3, 4:
		goto f
	default:
	}
	if o == 45 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11
	switch e + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	m.G0 = b + 96
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto a
i:
	j = m.G1
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 524308
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	v = m.G2
	x = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(x)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(x)%64) | base.I64_extend_i32_u(c)
	Q = m.G1
	Fn217(m, Q+3518, c+16, j+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto a
e:
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	switch f + 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	Fn456(m, b+40, b+8)
	a = m.M
	if f == 0 {
		goto l
	}
	m.Env.Free(m, e)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(b)+44))
		k = F
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 524284
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 80
	I = Fn435(m, b+8, b+40)
	a = m.M
	if I != 0 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 0 {
		goto n
	}
	m.T0[s].(func(*base.Module, int32))(m, i)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L == 0 {
		goto b
	}
	m.Env.Free(m, i)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
k:
	r = m.Env.PyLong_FromLongLong(m, l)
	a = m.M
	if r != 0 {
		k = r
		goto d
	}
	G = m.G1
	Fn167(m, G+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = m.Env.PyFloat_FromDouble(m, base.F64_reinterpret_i64(l))
	a = m.M
	if q != 0 {
		k = q
		goto d
	}
	D = m.G1
	Fn167(m, D+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if !(0 < O) {
		Fn224(m, d)
		a = m.M
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
h:
	if h == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	goto a
g:
	if h == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	goto a
}
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, aJ, aK, aq, aL, aM, aN, aj, ak, t, aO, bh, aP, ar, aQ int32
	var bi, aR, as, aS, bj, aT, at, aU, bk, aV, au, aW, bl, w, aF, aX int32
	var bm, x, aY, bn, aG, aZ, bo, a0, bp, bq, y, a1, a2, br, aH, a3 int32
	var bs, a4, bt, bu, d, a5, av, a6, a7, u int32
	var bv, a8, bw, bx, aI, a9, ba, by, bz, bA, bB, aw, ax, al, am, z int64
	var A, B, C, D, E, F, an, ao, l, bC, bD, bE, e, G, H, I int64
	var J, K, L, N, bF, bG, f, n, bH, bb, bI, g, O, P, Q, R int64
	var S, T, U, bc, bJ, h, o, bd, be, bK, i, V, W, X, Y, Z int64
	var aa, ab, bL, j, p, bf, v, ap, ay, az, aA, aB, aC, aD, aE, q int64
	var k, ac, ad, ae, af, ag, ah, ai, c, r, s, bM, bN, bO, bP, bQ int64
	bg = m.G0
	b = bg - 32
	m.G0 = b
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	aI = (a8 + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto j
	}
	if 1 < uint32(l2) {
		goto k
	}
	a9 = 0
	if l2 != 1 {
		aw = a9
		ax = a9
		goto e
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aw = ba
	ax = ba
e:
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	am = al ^ aw
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ao = an ^ ax
	l = (am<<(uint(z)%64) | am&A<<(uint(B)%64) | (am&C<<(uint(D)%64) | am&E<<(uint(F)%64)) | (int64(uint64(al)>>(uint(F)%64))&E | int64(uint64(al)>>(uint(D)%64))&C | (int64(uint64(al)>>(uint(B)%64))&A | int64(uint64(al)>>(uint(z)%64))))) * (ao ^ -1)
	bC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	v = base.I64_rotl(l<<(uint(z)%64)|l&A<<(uint(B)%64)|(l&C<<(uint(D)%64)|l&E<<(uint(F)%64))|(int64(uint64(l)>>(uint(F)%64))&E|int64(uint64(l)>>(uint(D)%64))&C|(int64(uint64(l)>>(uint(B)%64))&A|int64(uint64(l)>>(uint(z)%64))))^(bC+aI)^(ao<<(uint(z)%64)|ao&A<<(uint(B)%64)|(ao&C<<(uint(D)%64)|ao&E<<(uint(F)%64))|(int64(uint64(an)>>(uint(F)%64))&E|int64(uint64(an)>>(uint(D)%64))&C|(int64(uint64(an)>>(uint(B)%64))&A|int64(uint64(an)>>(uint(z)%64)))))*am, int64(23))
h:
	ap = v ^ 255
	ay = 56
	az = 65280
	aA = 40
	aB = 16711680
	aC = 24
	aD = 4278190080
	aE = 8
	q = (ap<<(uint(ay)%64) | ap&az<<(uint(aA)%64) | (ap&aB<<(uint(aC)%64) | ap&aD<<(uint(aE)%64)) | (int64(uint64(v)>>(uint(aE)%64))&aD | int64(uint64(v)>>(uint(aC)%64))&aB | (int64(uint64(v)>>(uint(aA)%64))&az | int64(uint64(v)>>(uint(ay)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q<<(uint(ay)%64) | q&az<<(uint(aA)%64) | (q&aB<<(uint(aC)%64) | q&aD<<(uint(aE)%64)) | (int64(uint64(q)>>(uint(aE)%64))&aD | int64(uint64(q)>>(uint(aC)%64))&aB | (int64(uint64(q)>>(uint(aA)%64))&az | int64(uint64(q)>>(uint(ay)%64)))) ^ ap*3278503208170049880
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = (c<<(uint(ac)%64) | c&ad<<(uint(ae)%64) | (c&af<<(uint(ag)%64) | c&ah<<(uint(ai)%64)) | (int64(uint64(c)>>(uint(ai)%64))&ah | int64(uint64(c)>>(uint(ag)%64))&af | (int64(uint64(c)>>(uint(ae)%64))&ad | int64(uint64(c)>>(uint(ac)%64))))) * (k ^ -1)
	s = base.I64_rotl((k<<(uint(ac)%64)|k&ad<<(uint(ae)%64)|(k&af<<(uint(ag)%64)|k&ah<<(uint(ai)%64))|(int64(uint64(k)>>(uint(ai)%64))&ah|int64(uint64(k)>>(uint(ag)%64))&af|(int64(uint64(k)>>(uint(ae)%64))&ad|int64(uint64(k)>>(uint(ac)%64)))))*c^(r<<(uint(ac)%64)|r&ad<<(uint(ae)%64)|(r&af<<(uint(ag)%64)|r&ah<<(uint(ai)%64))|(int64(uint64(r)>>(uint(ai)%64))&ah|int64(uint64(r)>>(uint(ag)%64))&af|(int64(uint64(r)>>(uint(ae)%64))&ad|int64(uint64(r)>>(uint(ac)%64))))), c)
	ak = base.I32_wrap_i64(s) & 16383
	t = aj + ak<<4
	aO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aO == 0 {
		x = t
		goto c
	}
	bM = *(*int64)(unsafe.Add(a, uint32(t)))
	if bM != s {
		goto i
	}
	bh = m.Env.PyUnicode_EqualToUTF8AndSize(m, aO, l1, l2)
	a = m.M
	if bh != 1 {
		goto i
	}
	w = t
d:
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aX {
		u = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aX + 1
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	u = bm
a:
	m.G0 = b + 32
	return u
j:
	if 16 < uint32(l2) {
		goto l
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = bD ^ bE
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	bF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	f = bF ^ bG
	n = (e<<(uint(G)%64) | e&H<<(uint(I)%64) | (e&J<<(uint(K)%64) | e&L<<(uint(N)%64)) | (int64(uint64(e)>>(uint(N)%64))&L | int64(uint64(e)>>(uint(K)%64))&J | (int64(uint64(e)>>(uint(I)%64))&H | int64(uint64(e)>>(uint(G)%64))))) * (f ^ -1)
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	v = base.I64_rotl(n<<(uint(G)%64)|n&H<<(uint(I)%64)|(n&J<<(uint(K)%64)|n&L<<(uint(N)%64))|(int64(uint64(n)>>(uint(N)%64))&L|int64(uint64(n)>>(uint(K)%64))&J|(int64(uint64(n)>>(uint(I)%64))&H|int64(uint64(n)>>(uint(G)%64))))^(bH+aI)^(f<<(uint(G)%64)|f&H<<(uint(I)%64)|(f&J<<(uint(K)%64)|f&L<<(uint(N)%64))|(int64(uint64(f)>>(uint(N)%64))&L|int64(uint64(f)>>(uint(K)%64))&J|(int64(uint64(f)>>(uint(I)%64))&H|int64(uint64(f)>>(uint(G)%64)))))*e, int64(23))
	goto h
k:
	aJ = l1 + l2
	if !(3 < uint32(l2)) {
		by = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+-1))))
		bz = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		aw = bz
		ax = by
		goto e
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(aJ+-4))))
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aw = bB
	ax = bA
	goto e
l:
	bb = *(*int64)(unsafe.Add(a, uint32(b)))
	aK = l1 + l2 + -16
	bI = *(*int64)(unsafe.Add(a, uint32(aK)))
	g = bb ^ bI
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	h = bc ^ bJ
	o = (g<<(uint(O)%64) | g&P<<(uint(Q)%64) | (g&R<<(uint(S)%64) | g&T<<(uint(U)%64)) | (int64(uint64(g)>>(uint(U)%64))&T | int64(uint64(g)>>(uint(S)%64))&R | (int64(uint64(g)>>(uint(Q)%64))&P | int64(uint64(g)>>(uint(O)%64))))) * (h ^ -1)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aq = l1
	aL = l2
	be = base.I64_rotl(o<<(uint(O)%64)|o&P<<(uint(Q)%64)|(o&R<<(uint(S)%64)|o&T<<(uint(U)%64))|(int64(uint64(o)>>(uint(U)%64))&T|int64(uint64(o)>>(uint(S)%64))&R|(int64(uint64(o)>>(uint(Q)%64))&P|int64(uint64(o)>>(uint(O)%64))))^(bd+aI)^(h<<(uint(O)%64)|h&P<<(uint(Q)%64)|(h&R<<(uint(S)%64)|h&T<<(uint(U)%64))|(int64(uint64(h)>>(uint(U)%64))&T|int64(uint64(h)>>(uint(S)%64))&R|(int64(uint64(h)>>(uint(Q)%64))&P|int64(uint64(h)>>(uint(O)%64)))))*g, int64(23))
m:
	bK = *(*int64)(unsafe.Add(a, uint32(aq)))
	i = bb ^ bK
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	bL = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	j = bc ^ bL
	p = (i<<(uint(V)%64) | i&W<<(uint(X)%64) | (i&Y<<(uint(Z)%64) | i&aa<<(uint(ab)%64)) | (int64(uint64(i)>>(uint(ab)%64))&aa | int64(uint64(i)>>(uint(Z)%64))&Y | (int64(uint64(i)>>(uint(X)%64))&W | int64(uint64(i)>>(uint(V)%64))))) * (j ^ -1)
	bf = base.I64_rotl(p<<(uint(V)%64)|p&W<<(uint(X)%64)|(p&Y<<(uint(Z)%64)|p&aa<<(uint(ab)%64))|(int64(uint64(p)>>(uint(ab)%64))&aa|int64(uint64(p)>>(uint(Z)%64))&Y|(int64(uint64(p)>>(uint(X)%64))&W|int64(uint64(p)>>(uint(V)%64))))^(be+bd)^(j<<(uint(V)%64)|j&W<<(uint(X)%64)|(j&Y<<(uint(Z)%64)|j&aa<<(uint(ab)%64))|(int64(uint64(j)>>(uint(ab)%64))&aa|int64(uint64(j)>>(uint(Z)%64))&Y|(int64(uint64(j)>>(uint(X)%64))&W|int64(uint64(j)>>(uint(V)%64)))))*i, int64(23))
	aM = 16
	aN = aL + -16
	if uint32(aM) < uint32(aN) {
		aq = aq + aM
		aL = aN
		be = bf
		goto m
	}
	v = bf
	goto h
b:
	if l3 != 0 {
		goto n
	}
	a2 = m.Env.PyUnicode_FromStringAndSize(m, l1, l2)
	a = m.M
	if a2 != 0 {
		d = a2
		goto f
	}
	br = m.G1
	Fn167(m, br+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 != 0 {
		goto o
	}
	aY = m.Env.PyUnicode_FromStringAndSize(m, l1, l2)
	a = m.M
	if aY != 0 {
		y = aY
		goto g
	}
	bn = m.G1
	Fn167(m, bn+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = ak + 1
	if aP == 16384 {
		goto b
	}
	ar = aj + aP<<4
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if aQ == 0 {
		x = ar
		goto c
	}
	bN = *(*int64)(unsafe.Add(a, uint32(ar)))
	if bN != s {
		goto p
	}
	bi = m.Env.PyUnicode_EqualToUTF8AndSize(m, aQ, l1, l2)
	a = m.M
	if bi == 1 {
		w = ar
		goto d
	}
p:
	aR = ak + 2
	if aR == 16384 {
		goto b
	}
	as = aj + aR<<4
	aS = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if aS == 0 {
		x = as
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(as)))
	if bO != s {
		goto q
	}
	bj = m.Env.PyUnicode_EqualToUTF8AndSize(m, aS, l1, l2)
	a = m.M
	if bj == 1 {
		w = as
		goto d
	}
q:
	aT = ak + 3
	if aT == 16384 {
		goto b
	}
	at = aj + aT<<4
	aU = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if aU == 0 {
		x = at
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(at)))
	if bP != s {
		goto r
	}
	bk = m.Env.PyUnicode_EqualToUTF8AndSize(m, aU, l1, l2)
	a = m.M
	if bk == 1 {
		w = at
		goto d
	}
r:
	aV = ak + 4
	if aV == 16384 {
		goto b
	}
	au = aj + aV<<4
	aW = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if aW == 0 {
		x = au
		goto c
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(au)))
	if bQ != s {
		goto b
	}
	bl = m.Env.PyUnicode_EqualToUTF8AndSize(m, aW, l1, l2)
	a = m.M
	if bl != 1 {
		goto b
	}
	w = au
	goto d
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1 + 1
s:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(x))) = s
	u = y
	goto a
o:
	if uint32(l2) < 2 {
		goto t
	}
	aG = m.Env.PyUnicode_New(m, l2, int32(127))
	a = m.M
	if aG == 0 {
		goto u
	}
	aZ = m.Env.PyUnicode_DATA(m, aG)
	a = m.M
	if l2 == 0 {
		goto v
	}
	base.MemoryCopy(m, aZ, l1, l2)
v:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+l2))) = uint8(bo)
	y = aG
	goto g
u:
	bq = m.G1
	Fn167(m, bq+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a0 = m.Env.PyUnicode_FromStringAndSize(m, l1, l2)
	a = m.M
	if a0 != 0 {
		y = a0
		goto g
	}
	bp = m.G1
	Fn167(m, bp+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 1
w:
	*(*int64)(unsafe.Add(a, uint32(t))) = s
	av = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	if av == 0 {
		u = d
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a6 {
		u = d
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	if a7 != 0 {
		u = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	u = d
	goto a
n:
	if uint32(l2) < 2 {
		goto x
	}
	aH = m.Env.PyUnicode_New(m, l2, int32(127))
	a = m.M
	if aH == 0 {
		goto y
	}
	a3 = m.Env.PyUnicode_DATA(m, aH)
	a = m.M
	if l2 == 0 {
		goto z
	}
	base.MemoryCopy(m, a3, l1, l2)
z:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+l2))) = uint8(bs)
	d = aH
	goto f
y:
	bu = m.G1
	Fn167(m, bu+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a4 = m.Env.PyUnicode_FromStringAndSize(m, l1, l2)
	a = m.M
	if a4 != 0 {
		d = a4
		goto f
	}
	bt = m.G1
	Fn167(m, bt+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, S, T, D, U, o, r, V, W, X, Y, Z, aa, ab, ac int32
	var ad, E, ae, F, G, af, ag, ah, ai, aj, ak, al, s, a2, am, a3 int32
	var h, a4, an, ao, H, ap, p, t, aq, ar, as, at, au, av, aw, ax int32
	var ay, I, az, J, K, aA, aB, aC, aD, aE, aF, aG, aH, q, aI, a5 int32
	var a6, l, L, aJ, aK, a7, aL, N, aM, O, a8, a9, ba, bb, bc, bd int32
	var n, u, aN, d, P, aO, aP, aQ, aR, v, aS, aT, aU, be, i, bf int32
	var bg, w, bh, b, bi, bj, bk, bl, bm, bn, bo, e, f, x, Q, aV int32
	var bp, y, z, bq, aW, g, R, aX, aY, A, B, aZ, br, j, bs int32
	var C, a0, a1 int64
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(c) < uint32(l2) {
		goto h
	}
	if l2 == 0 {
		goto b
	}
	S = 0
	if l2 == 1 {
		G = S
		af = S
		goto i
	}
	T = 0
	D = T
	U = T
	o = k
	r = l1
j:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = V - W
	*(*int32)(unsafe.Add(a, uint32(o))) = X - D
	Y = 4
	Z = o + Y
	aa = *(*int32)(unsafe.Add(a, uint32(r+Y)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = aa - ab
	ad = base.B2i32(uint32(V) < uint32(W)) | base.B2i32(uint32(X) < uint32(D))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac - ad
	E = base.B2i32(uint32(aa) < uint32(ab)) | base.B2i32(uint32(ac) < uint32(ad))
	ae = 8
	F = U + 2
	if l2&536870910 != F {
		D = E
		U = F
		o = o + ae
		r = r + ae
		goto j
	}
	if l2&1 == 0 {
		goto k
	}
	G = E
	af = F
i:
	ag = af << 2
	ah = k + ag
	ai = *(*int32)(unsafe.Add(a, uint32(l1+ag)))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)))
	ak = ai - aj
	*(*int32)(unsafe.Add(a, uint32(ah))) = ak - G
	if uint32(ai) < uint32(aj) {
		goto c
	}
	if uint32(G) <= uint32(ak) {
		goto b
	}
c:
	am = m.G1
	a3 = m.G0
	h = a3 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am + 203402
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = am + 524668
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = 0
	if f == Q {
		g = Q
		goto d
	}
	aV = f << 2
	bp = *(*int32)(unsafe.Add(a, uint32(e+aV+-4)))
	if bp == 0 {
		goto l
	}
	g = f
d:
	if uint32(g) < uint32(int32(uint32(x)>>2)) {
		goto m
	}
	A = e
	B = x
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	return
h:
	if c != 0 {
		goto n
	}
	aH = 1
o:
	q = l2 - c
	aI = q << 2
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(q) <= uint32(a5-c) {
		n = k
		u = c
		goto g
	}
	a6 = m.G0
	l = a6 - 16
	m.G0 = l
	L = q + c
	if uint32(q) <= uint32(L) {
		goto p
	}
	aJ = 0
	Fn257(m, aJ, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = 2
	s = l2 << (uint(al) % 32)
q:
	if c<<(uint(al)%32) == s {
		e = k
		f = c
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+s)))
	if a2 == 0 {
		s = s + 4
		goto q
	}
	goto c
k:
	if E != 0 {
		goto c
	}
	goto b
n:
	an = 0
	if c == 1 {
		K = an
		aA = an
		goto r
	}
	ao = 0
	H = ao
	ap = ao
	p = k
	t = l1
s:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = aq - ar
	*(*int32)(unsafe.Add(a, uint32(p))) = as - H
	at = 4
	au = p + at
	av = *(*int32)(unsafe.Add(a, uint32(t+at)))
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = av - aw
	ay = base.B2i32(uint32(aq) < uint32(ar)) | base.B2i32(uint32(as) < uint32(H))
	*(*int32)(unsafe.Add(a, uint32(au))) = ax - ay
	I = base.B2i32(uint32(av) < uint32(aw)) | base.B2i32(uint32(ax) < uint32(ay))
	az = 8
	J = ap + 2
	if c&536870910 != J {
		H = I
		ap = J
		p = p + az
		t = t + az
		goto s
	}
	if c&1 == 0 {
		aG = I
		goto t
	}
	K = I
	aA = J
r:
	aB = aA << 2
	aC = k + aB
	aD = *(*int32)(unsafe.Add(a, uint32(l1+aB)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = aD - aE
	*(*int32)(unsafe.Add(a, uint32(aC))) = aF - K
	aG = base.B2i32(uint32(aD) < uint32(aE)) | base.B2i32(uint32(aF) < uint32(K))
t:
	aH = aG ^ 1
	goto o
g:
	if aI == 0 {
		goto u
	}
	aN = 2
	base.MemoryCopy(m, n+u<<(uint(aN)%32), l1+c<<(uint(aN)%32), aI)
u:
	d = u + q
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	if aH == 0 {
		goto v
	}
	e = n
	f = d
	goto a
w:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = bc
	u = bd
	goto g
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aL = aK << 1
	if uint32(L) < uint32(aL) {
		goto x
	}
	N = L
y:
	aM = 4
	if uint32(aM) < uint32(N) {
		goto z
	}
	O = aM
A:
	Fn2992(m, l+4, aK, a7, O)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a8 != 1 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	N = aL
	goto y
z:
	O = N
	goto A
B:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bb
	m.G0 = l + 16
	goto w
v:
	if uint32(d) < uint32(c) {
		goto C
	}
	if d == c {
		goto f
	}
	P = n + c<<2
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + -1
	if aO == 0 {
		goto D
	}
	e = n
	f = d
	goto a
C:
	bg = m.G1
	w = bg + 525100
	bh = m.G0
	b = bh - 32
	m.G0 = b
	if uint32(d) < uint32(c) {
		goto E
	}
	if uint32(d) < uint32(d) {
		goto F
	}
	bi = m.G2
	C = base.I64_extend_i32_u(bi+32) << 32
	if uint32(c) <= uint32(d) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C | base.I64_extend_i32_u(b+8)
	bj = m.G1
	Fn217(m, bj+1206, b+16, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aU = m.G1
	be = m.G0
	i = be - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aU + 203402
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aU + 524652
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if uint32(d-c) < 2 {
		goto f
	}
	aP = 2
	aQ = base.B2i32(d != c) << (uint(aP) % 32)
	aR = (u+l2)<<(uint(aP)%32) - aQ - c<<3
	v = P + aQ
H:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + -1
	if aS != 0 {
		goto I
	}
	aT = aR + -4
	if aT == 0 {
		goto f
	}
	aR = aT
	v = v + 4
	goto H
I:
	e = n
	f = d
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C | base.I64_extend_i32_u(b+8)
	bo = m.G1
	Fn217(m, bo+1881, b+16, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	bm = m.G2
	a1 = base.I64_extend_i32_u(bm+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1 | base.I64_extend_i32_u(b+8)
	bn = m.G1
	Fn217(m, bn+1881, b+16, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	bk = m.G2
	a0 = base.I64_extend_i32_u(bk+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0 | base.I64_extend_i32_u(b+8)
	bl = m.G1
	Fn217(m, bl+1824, b+16, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = aV
	z = f
J:
	if y == 0 {
		g = Q
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+-4+y)))
	if bq == 0 {
		y = y + -4
		z = z + -1
		goto J
	}
	if uint32(z) < uint32(f) {
		goto K
	}
	aW = f
L:
	g = aW
	goto d
K:
	aW = z
	goto L
M:
	Fn194(m, 4, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aZ = m.G1
	br = m.G0
	j = br - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aZ + 207800
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aZ + 530584
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if uint32(x) < uint32(g) {
		goto N
	}
	R = 0
	if x == R {
		A = e
		B = R
		goto e
	}
	if g == 0 {
		m.Env.Free(m, e)
		a = m.M
		A = 4
		B = R
		goto e
	}
	aX = g << 2
	aY = m.Env.Realloc(m, e, aX)
	a = m.M
	if aY == 0 {
		goto M
	}
	A = aY
	B = g
	goto e
}
func Fn3035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, c, G, au, H, av, aw, ax, I, J, K, ay, az, L, N, O int32
	var aA, aB, aC, P, l, d, e, Q, aD, aE, R, S, t, aF, aG, aH int32
	var aI, aJ, aK, T, u, v, n, o, w, aL, U, V, aM, aN, p, aO int32
	var aP, aQ, aR, W, X, Y, aS, f, aT, x, Z, aU, y, aV, z, i int32
	var aW, aa, aX, ab, ac, ad, A, aY, j, aZ, ae, af, a0, h, a1, ag int32
	var a2, a3, q, a4, b, a5, a6, a7, a8, a9, ba, bb, ah, ai, aj, bc int32
	var g, bd int32
	var ak, be, k, B, r, al, C, bf, D, E, am, an, ao, F, ap, s int64
	var aq, ar, as int64
	at = m.G0
	c = at - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 474943
	ak = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[75])))
	if ak != 0 {
		C = ak
		goto d
	}
	au = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	k = be
e:
	if k == -1 {
		goto f
	}
	H = m.G1
	B = k + 1
	r = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	av = base.B2i32(r == k)
	if r == k {
		goto g
	}
	al = r
h:
	*(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[76]))) = al
	if av == 0 {
		k = r
		goto e
	}
	aw = m.G1
	*(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[75]))) = B
	C = B
d:
	ax = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[77])))
	if C == bf {
		goto i
	}
	I = m.G1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[78]))))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[78]))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	if J != 0 {
		goto j
	}
	ay = m.G1
	*(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[77]))) = C
	N = K
k:
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79]))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 604816
	if l1&1 == 0 {
		goto l
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[80])))
	if aB != 0 {
		goto m
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[80]))) = -1
	P = int32(uint32(l1) >> 1)
	if P != 0 {
		goto n
	}
	n = l0
	o = 255
	E = 0
b:
	w = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80]))) = aL + 1
	U = base.B2i32(o&255 == 0) & base.B2i32(n == 8)
	if U != 0 {
		goto o
	}
	V = o
p:
	if U != 0 {
		goto q
	}
	am = base.I64_extend_i32_u(n)<<32 | E
r:
	z = V
	i = w + 604816
	ap = am
s:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	if aa != 0 {
		goto t
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
t:
	ab = 255
	if z&ab == ab {
		m.G0 = c + 32
		return
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap | base.I64_extend_i32_u(z)&255
	ah = m.G2
	as = 32
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ah+351)<<(uint(as)%64) | base.I64_extend_i32_u(c+ai)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ah+ai)<<(uint(as)%64) | base.I64_extend_i32_u(c)
	aj = m.G1
	bc = m.G0
	g = bc - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj + 3498
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj + 595080
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a3 = m.G1
	q = a3 + 595816
	a4 = m.G0
	b = a4 - 32
	m.G0 = b
	if uint32(d) < uint32(e) {
		goto v
	}
	if uint32(d) < uint32(d) {
		goto w
	}
	a5 = m.G2
	s = base.I64_extend_i32_u(a5+32) << 32
	if uint32(e) <= uint32(d) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	a6 = m.G1
	Fn217(m, a6+1206, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	af = m.G1
	a0 = m.G0
	h = a0 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 474702
	a1 = m.G2
	ag = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(a1+ag)<<32 | base.I64_extend_i32_u(h)
	a2 = m.G1
	Fn217(m, a2+3861, h+ag, af+595464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = 16
	A = m.G1
	aY = m.G0
	j = aY - ad
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A + 38903
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c + ad
	aZ = m.G1
	ae = aZ + 595032
	Fn781(m, 0, j+8, ae, j+12, ae, A+474670, 65, A+595448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G1
	Fn217(m, ac+475559, 111, ac+595728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = B
	goto h
i:
	az = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
	if L == -1 {
		goto y
	}
	N = L + 1
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 255
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 8
	aR = Fn421(m, c+16, aQ+595136, l0, l1)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aR == 0 {
		goto z
	}
	X = 255
	if W&X != X {
		goto A
	}
	Y = m.G1
	aS = m.G0
	f = aS - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y + 474184
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y + 595120
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aM = m.G1
	aN = m.G0
	p = aN - 16
	m.G0 = p
	aO = m.G2
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aO+68)<<32 | base.I64_extend_i32_u(p+15)
	aP = m.G1
	Fn217(m, aP+3861, p, aM+595800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = l0
	d = P
B:
	e = m.Env.Write(m, int32(2), l, d)
	a = m.M
	if e != -1 {
		goto C
	}
	Q = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[81])))
	aE = m.G45
	R = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aD == Q+595316 {
		goto D
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[81]))) = S + 595316
D:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[81])))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if aI != 0 {
		u = l
		v = d
		goto c
	}
	T = c + 16
E:
	D = *(*int64)(unsafe.Add(a, uint32(T)))
	n = base.I32_wrap_i64(int64(uint64(D) >> 32))
	o = base.I32_wrap_i64(D)
	E = D & 4294967040
	goto b
F:
	n = u
	o = 255
	E = 0
	goto b
c:
	if v != 0 {
		l = u
		d = v
		goto B
	}
	goto F
G:
	if uint32(d) < uint32(e) {
		goto u
	}
	u = l + e
	v = d - e
	goto c
C:
	aJ = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	aK = m.G1
	if e != 0 {
		goto G
	}
	T = aK + 595616
	goto E
o:
	V = -1
	goto p
q:
	am = 0
	goto r
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = y
	i = aV
	ap = F
	goto s
A:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	y = base.I32_wrap_i64(ao)
	F = ao & -256
	goto a
z:
	x = 255
	an = 0
	if W&x != 3 {
		y = x
		F = an
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.T0[aU].(func(*base.Module, int32))(m, Z)
	a = m.M
	y = x
	F = an
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	bb = m.G1
	Fn217(m, bb+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a9 = m.G2
	ar = base.I64_extend_i32_u(a9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar | base.I64_extend_i32_u(b+8)
	ba = m.G1
	Fn217(m, ba+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a7 = m.G2
	aq = base.I64_extend_i32_u(a7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq | base.I64_extend_i32_u(b+8)
	a8 = m.G1
	Fn217(m, a8+1824, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dn, b, b4, Z, aG, bb, P, do, dp, b5, N, dq, dr, ds, F, R int32
	var v, aa, b6, bc, b7, n, ab, b8, bd, o, aH, aI, aJ, b9, dt, du int32
	var be, dv, dw, bf, ca, cb, dx, aK, bg, cc, dy, bh, dz, bi, dA, bj int32
	var ac, aL, dB, cd, ad, dC, ce, dD, cf, S, G, dE, ae, af, dF, cg int32
	var bk, dG, ch, dH, ag, ah, dI, Q, dJ, H, T, w, U, dK, aM, dL int32
	var c, dM, dN, dO, dP, dQ, dR, dS, ci, bl, cj, p, ai, ck, bm, q int32
	var aN, aO, aP, cl, dT, dU, bn, dV, dW, bo, cm, cn, dX, aQ, bp, co int32
	var dY, bq, dZ, br, d0, bs, aj, aR, d1, cp, ak, d2, cq, d3, cr, V int32
	var I, d4, al, am, d5, cs, bt, d6, ct, d7, an, ao, d8, d9, k, aS int32
	var ea, D, bu, cu, eb, bv, cv, ec, bw, cw, ed, bx, cx, ee, by, cy int32
	var ef, bz, cz, eg, bA, cA, cB, eh, bB, cC, ei, bC, cD, ej, cE, cF int32
	var ek, el, ap, em, en, eo, ep, cG, O, eq, er, es, et, eu, aT, ev int32
	var d, ew, ex, ey, ez, eA, eB, eC, aU, eD, aV, eE, e, eF, eG, eH int32
	var eI, eJ, eK, eL, x, f, J, aq, aW, bD, cH, r, ar, cI, bE, s int32
	var aX, aY, aZ, cJ, eM, eN, bF, eO, eP, bG, cK, cL, eQ, a0, bH, cM int32
	var eR, bI, eS, bJ, eT, bK, as, a1, eU, cN, at, eV, cO, eW, cP, W int32
	var K, eX, au, av, eY, cQ, bL, eZ, cR, e0, aw, ax, e1, bM, cS, t int32
	var ay, cT, bN, u, a2, a3, a4, cU, e2, e3, bO, e4, e5, bP, cV, cW int32
	var e6, a5, bQ, cX, e7, bR, e8, bS, e9, bT, az, a6, fa, cY, aA, fb int32
	var cZ, fc, c0, X, L, fd, aB, aC, fe, c1, bU, ff, c2, fg, aD, aE int32
	var fh, fi, l, a7, fj, E, bV, c3, fk, bW, c4, fl, bX, c5, fm, bY int32
	var c6, fn, bZ, c7, fo, b0, c8, fp, b1, c9, da, fq, b2, db, fr, b3 int32
	var dc, fs, dd, de, ft, fu, aF, Y, y, fv, fw, fx, fy int32
	var df, z, g, a8, dg, dh, A, h, di, a9, dj, dk, ba, dl, dm, B int64
	var i, C, j int64
	dn = m.G0
	b = dn - 64
	m.G0 = b
	if l2 != 0 {
		goto Q
	}
	x = 0
f:
	if uint32(l1) <= uint32(l2) {
		Y = x
		goto g
	}
	f = l0 + l2
	J = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if J <= -1 {
		goto R
	}
	l = J & 255
S:
	if 255 < uint32(l) {
		goto T
	}
	a7 = 1
	if uint32((l+-97)&255) < 26 {
		aF = a7
		goto h
	}
	if l == 95 {
		aF = a7
		goto h
	}
	if uint32((l+-48)&255) < 10 {
		aF = a7
		goto h
	}
	if uint32(l+-65) < 26 {
		aF = a7
		goto h
	}
T:
	fj = m.G1
	E = fj + 341732
	if uint32(l) < 63744 {
		goto U
	}
	bV = 398
V:
	c3 = bV + 199
	fk = *(*int32)(unsafe.Add(a, uint32(E+c3<<3)))
	if uint32(l) < uint32(fk) {
		goto W
	}
	bW = c3
X:
	c4 = bW + 99
	fl = *(*int32)(unsafe.Add(a, uint32(E+c4<<3)))
	if uint32(l) < uint32(fl) {
		goto Y
	}
	bX = c4
Z:
	c5 = bX + 50
	fm = *(*int32)(unsafe.Add(a, uint32(E+c5<<3)))
	if uint32(l) < uint32(fm) {
		goto aa
	}
	bY = c5
ab:
	c6 = bY + 25
	fn = *(*int32)(unsafe.Add(a, uint32(E+c6<<3)))
	if uint32(l) < uint32(fn) {
		goto ac
	}
	bZ = c6
ad:
	c7 = bZ + 12
	fo = *(*int32)(unsafe.Add(a, uint32(E+c7<<3)))
	if uint32(l) < uint32(fo) {
		goto ae
	}
	b0 = c7
af:
	c8 = b0 + 6
	fp = *(*int32)(unsafe.Add(a, uint32(E+c8<<3)))
	if uint32(l) < uint32(fp) {
		goto ag
	}
	b1 = c8
ah:
	c9 = 3
	da = b1 + c9
	fq = *(*int32)(unsafe.Add(a, uint32(E+da<<(uint(c9)%32))))
	if uint32(l) < uint32(fq) {
		goto ai
	}
	b2 = da
aj:
	db = b2 + 2
	fr = *(*int32)(unsafe.Add(a, uint32(E+db<<3)))
	if uint32(l) < uint32(fr) {
		goto ak
	}
	b3 = db
al:
	dc = b3 + 1
	fs = *(*int32)(unsafe.Add(a, uint32(E+dc<<3)))
	if uint32(l) < uint32(fs) {
		goto am
	}
	dd = dc
an:
	de = E + dd<<3
	ft = *(*int32)(unsafe.Add(a, uint32(de)))
	fu = *(*int32)(unsafe.Add(a, uint32(de+4)))
	aF = base.B2i32(uint32(ft) <= uint32(l)) & base.B2i32(uint32(l) <= uint32(fu))
h:
	Y = x ^ aF&255
g:
	y = Y ^ 1
e:
	m.G0 = b + 64
	return y
ao:
	fx = m.G1
	fy = m.G1
	Fn296(m, fy+76155, 43, fx+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	fv = m.G1
	fw = m.G1
	Fn296(m, fw+76155, 43, fv+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if uint32(l1) < uint32(l2) {
		goto aq
	}
	b4 = l2 + -4
	if uint32(l2) < uint32(b4) {
		goto ar
	}
	Z = b4
as:
	aG = l2 + -1
	if uint32(Z) < uint32(aG) {
		goto at
	}
	bb = aG
au:
	P = aG
av:
	if uint32(Z) < uint32(P) {
		goto aw
	}
	F = bb
ax:
	if uint32(l2) < uint32(F) {
		goto ay
	}
	R = 0
	if l2 == F {
		y = R
		goto e
	}
	v = l0 + F
	aa = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -1 < aa {
		goto D
	}
	if uint32(aa) < 4294967232 {
		y = R
		goto e
	}
	b6 = l2 - F
	if 4294967264 <= uint32(aa) {
		goto az
	}
	bc = 2
aA:
	if uint32(bc) <= uint32(b6) {
		n = bc
		goto E
	}
	y = R
	goto e
aq:
	aU = 0
	eD = m.G1
	aV = eD + 529128
	eE = m.G0
	e = eE - 32
	m.G0 = e
	if uint32(l1) < uint32(aU) {
		goto aB
	}
	if uint32(l1) < uint32(l2) {
		goto aC
	}
	eF = m.G2
	ba = base.I64_extend_i32_u(eF+32) << 32
	if uint32(aU) <= uint32(l2) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ba | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ba | base.I64_extend_i32_u(e+8)
	eG = m.G1
	Fn217(m, eG+1206, e+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Z = 0
	goto as
at:
	bb = Z
	goto au
aE:
	F = P + 0
	goto ax
aw:
	if uint32(P) < uint32(l2) {
		goto aF
	}
	do = m.G1
	dp = m.G0
	b5 = 32
	N = dp - b5
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = P
	dq = m.G2
	df = base.I64_extend_i32_u(dq+b5) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = df | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = df | base.I64_extend_i32_u(N+12)
	dr = m.G1
	Fn217(m, dr+1375, N+16, do+532528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(l0+P))))
	if ds < -64 {
		P = P + -1
		goto av
	}
	goto aE
aG:
	eu = m.G1
	aT = eu + 532544
	ev = m.G0
	d = ev - 32
	m.G0 = d
	if uint32(l2) < uint32(H) {
		goto aH
	}
	if uint32(l2) < uint32(l2) {
		goto aI
	}
	ew = m.G2
	a9 = base.I64_extend_i32_u(ew+32) << 32
	if uint32(H) <= uint32(l2) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a9 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a9 | base.I64_extend_i32_u(d+8)
	ex = m.G1
	Fn217(m, ex+1206, d+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	es = m.G1
	et = m.G1
	Fn296(m, et+76155, 43, es+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	eo = m.G1
	ep = m.G0
	cG = 32
	O = ep - cG
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = Q
	eq = m.G2
	di = base.I64_extend_i32_u(eq+cG) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = di | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = di | base.I64_extend_i32_u(O+12)
	er = m.G1
	Fn217(m, er+1375, O+16, eo+532528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	em = m.G1
	en = m.G1
	Fn296(m, en+76155, 43, em+532560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 255 < uint32(k) {
		goto aN
	}
	aS = 1
	if uint32((k+-97)&255) < 26 {
		ap = aS
		goto i
	}
	if k == 95 {
		ap = aS
		goto i
	}
	if uint32((k+-48)&255) < 10 {
		ap = aS
		goto i
	}
	if uint32(k+-65) < 26 {
		ap = aS
		goto i
	}
aN:
	ea = m.G1
	D = ea + 341732
	if uint32(k) < 63744 {
		goto aO
	}
	bu = 398
aP:
	cu = bu + 199
	eb = *(*int32)(unsafe.Add(a, uint32(D+cu<<3)))
	if uint32(k) < uint32(eb) {
		goto aQ
	}
	bv = cu
aR:
	cv = bv + 99
	ec = *(*int32)(unsafe.Add(a, uint32(D+cv<<3)))
	if uint32(k) < uint32(ec) {
		goto aS
	}
	bw = cv
aT:
	cw = bw + 50
	ed = *(*int32)(unsafe.Add(a, uint32(D+cw<<3)))
	if uint32(k) < uint32(ed) {
		goto aU
	}
	bx = cw
aV:
	cx = bx + 25
	ee = *(*int32)(unsafe.Add(a, uint32(D+cx<<3)))
	if uint32(k) < uint32(ee) {
		goto aW
	}
	by = cx
aX:
	cy = by + 12
	ef = *(*int32)(unsafe.Add(a, uint32(D+cy<<3)))
	if uint32(k) < uint32(ef) {
		goto aY
	}
	bz = cy
aZ:
	cz = bz + 6
	eg = *(*int32)(unsafe.Add(a, uint32(D+cz<<3)))
	if uint32(k) < uint32(eg) {
		goto a0
	}
	bA = cz
a1:
	cA = 3
	cB = bA + cA
	eh = *(*int32)(unsafe.Add(a, uint32(D+cB<<(uint(cA)%32))))
	if uint32(k) < uint32(eh) {
		goto a2
	}
	bB = cB
a3:
	cC = bB + 2
	ei = *(*int32)(unsafe.Add(a, uint32(D+cC<<3)))
	if uint32(k) < uint32(ei) {
		goto a4
	}
	bC = cC
a5:
	cD = bC + 1
	ej = *(*int32)(unsafe.Add(a, uint32(D+cD<<3)))
	if uint32(k) < uint32(ej) {
		goto a6
	}
	cE = cD
a7:
	cF = D + cE<<3
	ek = *(*int32)(unsafe.Add(a, uint32(cF)))
	el = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	ap = base.B2i32(uint32(ek) <= uint32(k)) & base.B2i32(uint32(k) <= uint32(el))
i:
	x = ap & 255
	goto f
a8:
	if uint32(U) < 4294967232 {
		x = T
		goto f
	}
	ci = l2 - H
	if 4294967264 <= uint32(U) {
		goto a9
	}
	bl = 2
ba:
	if uint32(ci) < uint32(bl) {
		x = T
		goto f
	}
	p = bl
bb:
	ai = b + 44
	if p == 0 {
		goto G
	}
	ck = p + -7
	if uint32(p) < uint32(ck) {
		goto bc
	}
	bm = ck
bd:
	q = 0
be:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w+q))))
	aO = base.I32_extend8_s(aN)
	if aO < 0 {
		goto bf
	}
	if ((w+3)&-4-w-q)&3 != 0 {
		goto bg
	}
	if uint32(bm) <= uint32(q) {
		aj = q
		goto H
	}
	aP = q
bh:
	cl = w + aP
	dT = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if (dT|dU)&-2139062144 != 0 {
		aj = aP
		goto H
	}
	bn = aP + 8
	if uint32(bn) < uint32(bm) {
		aP = bn
		goto bh
	}
	aj = bn
H:
	if uint32(p) <= uint32(aj) {
		ak = aj
		goto j
	}
	aR = aj
bi:
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(w+aR))))
	if d1 < 0 {
		ak = aR
		goto j
	}
	cp = aR + 1
	if p != cp {
		aR = cp
		goto bi
	}
G:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
bj:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d2 == 1 {
		x = T
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq + d3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cq
	cr = b + 24
	V = b + 56
	I = *(*int32)(unsafe.Add(a, uint32(V)))
	d4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if I != d4 {
		goto bk
	}
	an = 0
	ao = 0
k:
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(cr))) = an
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d8&1 == 0 {
		goto aK
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = d9
	goto F
ay:
	dK = m.G1
	aM = dK + 532544
	dL = m.G0
	c = dL - 32
	m.G0 = c
	if uint32(l2) < uint32(F) {
		goto bl
	}
	if uint32(l2) < uint32(l2) {
		goto bm
	}
	dM = m.G2
	a8 = base.I64_extend_i32_u(dM+32) << 32
	if uint32(F) <= uint32(l2) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8 | base.I64_extend_i32_u(c+8)
	dN = m.G1
	Fn217(m, dN+1206, c+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Q = aG
bo:
	if uint32(Q) <= uint32(Z) {
		H = bb
		goto bp
	}
	if uint32(l2) <= uint32(Q) {
		goto aL
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(l0+Q))))
	if dJ < -64 {
		Q = Q + -1
		goto bo
	}
	H = Q + 0
bp:
	if uint32(l2) < uint32(H) {
		goto aG
	}
	T = 0
	if l2 == H {
		x = T
		goto f
	}
	w = l0 + H
	U = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if U <= -1 {
		goto a8
	}
	k = U & 255
	goto F
E:
	ab = b + 44
	if n == 0 {
		goto I
	}
	b8 = n + -7
	if uint32(n) < uint32(b8) {
		goto bq
	}
	bd = b8
br:
	o = 0
bs:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
	aI = base.I32_extend8_s(aH)
	if aI < 0 {
		goto bt
	}
	if ((v+3)&-4-v-o)&3 != 0 {
		goto bu
	}
	if uint32(bd) <= uint32(o) {
		ac = o
		goto J
	}
	aJ = o
bv:
	b9 = v + aJ
	dt = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	du = *(*int32)(unsafe.Add(a, uint32(b9)))
	if (dt|du)&-2139062144 != 0 {
		ac = aJ
		goto J
	}
	be = aJ + 8
	if uint32(be) < uint32(bd) {
		aJ = be
		goto bv
	}
	ac = be
J:
	if uint32(n) <= uint32(ac) {
		ad = ac
		goto l
	}
	aL = ac
bw:
	dB = int32(*(*int8)(unsafe.Add(a, uint32(v+aL))))
	if dB < 0 {
		ad = aL
		goto l
	}
	cd = aL + 1
	if n != cd {
		aL = cd
		goto bw
	}
I:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
bx:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dC == 1 {
		y = R
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce + dD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = b + 32
	S = b + 56
	G = *(*int32)(unsafe.Add(a, uint32(S)))
	dE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if G != dE {
		goto by
	}
	ag = 0
	ah = 0
m:
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(cf))) = ag
	dI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dI&1 == 0 {
		goto aM
	}
	goto D
bz:
	b7 = 4
	if uint32(b6) < uint32(b7) {
		y = R
		goto e
	}
	if 4294967287 < uint32(aa) {
		y = R
		goto e
	}
	n = b7
	goto E
az:
	if 4294967280 <= uint32(aa) {
		goto bz
	}
	bc = 3
	goto aA
bq:
	bd = 0
	goto br
l:
	if uint32(ad) < uint32(n) {
		o = ad
		goto bs
	}
	goto I
bu:
	ad = o + 1
	goto l
bt:
	z = 1103806595072
	dv = m.G1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+76202+aH))))
	switch dw + -2 {
	case 0:
		goto bA
	case 1:
		goto bB
	case 2:
		goto bC
	default:
		g = z
	}
a:
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = g | base.I64_extend_i32_u(o)
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	goto bx
v:
	ad = bj + 1
	goto l
n:
	bi = o + 2
	if uint32(n) <= uint32(bi) {
		g = 0
		goto a
	}
	dA = int32(*(*int8)(unsafe.Add(a, uint32(v+bi))))
	if dA <= -65 {
		bj = bi
		goto v
	}
	g = 2203318222848
	goto a
bD:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(v+cb))))
	switch aH + -240 {
	case 0:
		goto bE
	default:
	case 4:
		goto bF
	}
	if 2 < uint32((aI+15)&255) {
		g = z
		goto a
	}
	if bg < -64 {
		goto w
	}
	g = z
	goto a
bG:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(v+ca))))
	switch aH + -224 {
	case 0:
		goto bH
	default:
	case 13:
		goto bI
	}
	if uint32((aI+31)&255) < 12 {
		goto bJ
	}
	if aI&-2 != -18 {
		g = z
		goto a
	}
	if aK < -64 {
		goto n
	}
	g = z
	goto a
bK:
	dx = int32(*(*int8)(unsafe.Add(a, uint32(v+bf))))
	if -65 < dx {
		g = z
		goto a
	}
	bj = bf
	goto v
bC:
	cb = o + 1
	if uint32(cb) < uint32(n) {
		goto bD
	}
	g = 0
	goto a
bB:
	ca = o + 1
	if uint32(ca) < uint32(n) {
		goto bG
	}
	g = 0
	goto a
bA:
	bf = o + 1
	if uint32(bf) < uint32(n) {
		goto bK
	}
	g = 0
	goto a
bI:
	if -97 < aK {
		g = z
		goto a
	}
	goto n
bH:
	if aK&-32 == -96 {
		goto n
	}
	g = z
	goto a
bJ:
	if aK < -64 {
		goto n
	}
	g = z
	goto a
w:
	cc = o + 2
	if uint32(cc) < uint32(n) {
		goto bL
	}
	g = 0
	goto a
bF:
	if -113 < bg {
		g = z
		goto a
	}
	goto w
bE:
	if uint32((bg+112)&255) < 48 {
		goto w
	}
	g = z
	goto a
bL:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(v+cc))))
	if !(dy <= -65) {
		g = 2203318222848
		goto a
	}
	bh = o + 3
	if uint32(n) <= uint32(bh) {
		g = 0
		goto a
	}
	dz = int32(*(*int8)(unsafe.Add(a, uint32(v+bh))))
	if dz < -64 {
		bj = bh
		goto v
	}
	g = 3302829850624
	goto a
by:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = G + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if -1 < base.I32_extend8_s(af) {
		ag = ae
		ah = af
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = G + 2
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cg = dF & 63
	bk = af & 31
	if !(223 < uint32(af)) {
		ag = ae
		ah = bk<<6 | cg
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = G + 3
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	ch = cg<<6 | dG&63
	if !(240 <= uint32(af)) {
		ag = ae
		ah = ch | bk<<12
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = G + 4
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	ag = ae
	ah = ch<<6 | dH&63 | bk<<18&1835008
	goto m
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8 | base.I64_extend_i32_u(c+8)
	dS = m.G1
	Fn217(m, dS+1881, c+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	dQ = m.G2
	dh = base.I64_extend_i32_u(dQ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dh | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dh | base.I64_extend_i32_u(c+8)
	dR = m.G1
	Fn217(m, dR+1881, c+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	dO = m.G2
	dg = base.I64_extend_i32_u(dO+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dg | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dg | base.I64_extend_i32_u(c+8)
	dP = m.G1
	Fn217(m, dP+1824, c+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	cj = 4
	if uint32(ci) < uint32(cj) {
		x = T
		goto f
	}
	if 4294967287 < uint32(U) {
		x = T
		goto f
	}
	p = cj
	goto bb
a9:
	if 4294967280 <= uint32(U) {
		goto bM
	}
	bl = 3
	goto ba
bc:
	bm = 0
	goto bd
j:
	if uint32(ak) < uint32(p) {
		q = ak
		goto be
	}
	goto G
bg:
	ak = q + 1
	goto j
bf:
	A = 1103806595072
	dV = m.G1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+76202+aN))))
	switch dW + -2 {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		h = A
	}
b:
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = h | base.I64_extend_i32_u(q)
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	goto bj
x:
	ak = bs + 1
	goto j
o:
	br = q + 2
	if uint32(p) <= uint32(br) {
		h = 0
		goto b
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(w+br))))
	if d0 <= -65 {
		bs = br
		goto x
	}
	h = 2203318222848
	goto b
bQ:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(w+cn))))
	switch aN + -240 {
	case 0:
		goto bR
	default:
	case 4:
		goto bS
	}
	if 2 < uint32((aO+15)&255) {
		h = A
		goto b
	}
	if bp < -64 {
		goto y
	}
	h = A
	goto b
bT:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(w+cm))))
	switch aN + -224 {
	case 0:
		goto bU
	default:
	case 13:
		goto bV
	}
	if uint32((aO+31)&255) < 12 {
		goto bW
	}
	if aO&-2 != -18 {
		h = A
		goto b
	}
	if aQ < -64 {
		goto o
	}
	h = A
	goto b
bX:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(w+bo))))
	if -65 < dX {
		h = A
		goto b
	}
	bs = bo
	goto x
bP:
	cn = q + 1
	if uint32(cn) < uint32(p) {
		goto bQ
	}
	h = 0
	goto b
bO:
	cm = q + 1
	if uint32(cm) < uint32(p) {
		goto bT
	}
	h = 0
	goto b
bN:
	bo = q + 1
	if uint32(bo) < uint32(p) {
		goto bX
	}
	h = 0
	goto b
bV:
	if -97 < aQ {
		h = A
		goto b
	}
	goto o
bU:
	if aQ&-32 == -96 {
		goto o
	}
	h = A
	goto b
bW:
	if aQ < -64 {
		goto o
	}
	h = A
	goto b
y:
	co = q + 2
	if uint32(co) < uint32(p) {
		goto bY
	}
	h = 0
	goto b
bS:
	if -113 < bp {
		h = A
		goto b
	}
	goto y
bR:
	if uint32((bp+112)&255) < 48 {
		goto y
	}
	h = A
	goto b
bY:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(w+co))))
	if !(dY <= -65) {
		h = 2203318222848
		goto b
	}
	bq = q + 3
	if uint32(p) <= uint32(bq) {
		h = 0
		goto b
	}
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(w+bq))))
	if dZ < -64 {
		bs = bq
		goto x
	}
	h = 3302829850624
	goto b
bk:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = I + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if -1 < base.I32_extend8_s(am) {
		an = al
		ao = am
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = I + 2
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	cs = d5 & 63
	bt = am & 31
	if !(223 < uint32(am)) {
		an = al
		ao = bt<<6 | cs
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = I + 3
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	ct = cs<<6 | d6&63
	if !(240 <= uint32(am)) {
		an = al
		ao = ct | bt<<12
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = I + 4
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	an = al
	ao = ct<<6 | d7&63 | bt<<18&1835008
	goto k
aO:
	bu = 0
	goto aP
aQ:
	bv = bu
	goto aR
aS:
	bw = bv
	goto aT
aU:
	bx = bw
	goto aV
aW:
	by = bx
	goto aX
aY:
	bz = by
	goto aZ
a0:
	bA = bz
	goto a1
a2:
	bB = bA
	goto a3
a4:
	bC = bB
	goto a5
a6:
	cE = bC
	goto a7
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a9 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a9 | base.I64_extend_i32_u(d+8)
	eC = m.G1
	Fn217(m, eC+1881, d+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	eA = m.G2
	dk = base.I64_extend_i32_u(eA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dk | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dk | base.I64_extend_i32_u(d+8)
	eB = m.G1
	Fn217(m, eB+1881, d+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	ey = m.G2
	dj = base.I64_extend_i32_u(ey+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dj | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dj | base.I64_extend_i32_u(d+8)
	ez = m.G1
	Fn217(m, ez+1824, d+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ba | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ba | base.I64_extend_i32_u(e+8)
	eL = m.G1
	Fn217(m, eL+1881, e+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	eJ = m.G2
	dm = base.I64_extend_i32_u(eJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dm | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dm | base.I64_extend_i32_u(e+8)
	eK = m.G1
	Fn217(m, eK+1881, e+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	eH = m.G2
	dl = base.I64_extend_i32_u(eH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dl | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dl | base.I64_extend_i32_u(e+8)
	eI = m.G1
	Fn217(m, eI+1824, e+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aq = 0
	if uint32(J) < 4294967232 {
		y = aq
		goto e
	}
	aW = l1 - l2
	if 4294967264 <= uint32(J) {
		goto bZ
	}
	bD = 2
b0:
	if uint32(bD) <= uint32(aW) {
		r = bD
		goto K
	}
	y = aq
	goto e
K:
	ar = b + 44
	if r == 0 {
		goto L
	}
	cI = r + -7
	if uint32(r) < uint32(cI) {
		goto b1
	}
	bE = cI
b2:
	s = 0
b3:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	aY = base.I32_extend8_s(aX)
	if aY < 0 {
		goto b4
	}
	if ((f+3)&-4-f-s)&3 != 0 {
		goto b5
	}
	if uint32(bE) <= uint32(s) {
		as = s
		goto M
	}
	aZ = s
b6:
	cJ = f + aZ
	eM = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if (eM|eN)&-2139062144 != 0 {
		as = aZ
		goto M
	}
	bF = aZ + 8
	if uint32(bF) < uint32(bE) {
		aZ = bF
		goto b6
	}
	as = bF
M:
	if uint32(r) <= uint32(as) {
		at = as
		goto p
	}
	a1 = as
b7:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(f+a1))))
	if eU < 0 {
		at = a1
		goto p
	}
	cN = a1 + 1
	if r != cN {
		a1 = cN
		goto b7
	}
L:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
b8:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if eV != 0 {
		y = aq
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO + eW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	cP = b + 16
	W = b + 56
	K = *(*int32)(unsafe.Add(a, uint32(W)))
	eX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if K != eX {
		goto b9
	}
	aw = 0
	ax = 0
q:
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(cP))) = aw
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e1&1 == 0 {
		goto ap
	}
	if 4294967264 <= uint32(J) {
		goto ca
	}
	bM = 2
cb:
	if uint32(bM) <= uint32(aW) {
		t = bM
		goto N
	}
	Y = x
	goto g
cc:
	cH = 4
	if uint32(aW) < uint32(cH) {
		y = aq
		goto e
	}
	if 4294967287 < uint32(J) {
		y = aq
		goto e
	}
	r = cH
	goto K
bZ:
	if 4294967280 <= uint32(J) {
		goto cc
	}
	bD = 3
	goto b0
b1:
	bE = 0
	goto b2
p:
	if uint32(at) < uint32(r) {
		s = at
		goto b3
	}
	goto L
b5:
	at = s + 1
	goto p
b4:
	B = 1103806595072
	eO = m.G1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO+76202+aX))))
	switch eP + -2 {
	case 0:
		goto cd
	case 1:
		goto ce
	case 2:
		goto cf
	default:
		i = B
	}
c:
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = i | base.I64_extend_i32_u(s)
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	goto b8
z:
	at = bK + 1
	goto p
r:
	bJ = s + 2
	if uint32(r) <= uint32(bJ) {
		i = 0
		goto c
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(f+bJ))))
	if eT <= -65 {
		bK = bJ
		goto z
	}
	i = 2203318222848
	goto c
cg:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(f+cL))))
	switch aX + -240 {
	case 0:
		goto ch
	default:
	case 4:
		goto ci
	}
	if 2 < uint32((aY+15)&255) {
		i = B
		goto c
	}
	if bH < -64 {
		goto A
	}
	i = B
	goto c
cj:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f+cK))))
	switch aX + -224 {
	case 0:
		goto ck
	default:
	case 13:
		goto cl
	}
	if uint32((aY+31)&255) < 12 {
		goto cm
	}
	if aY&-2 != -18 {
		i = B
		goto c
	}
	if a0 < -64 {
		goto r
	}
	i = B
	goto c
cn:
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(f+bG))))
	if -65 < eQ {
		i = B
		goto c
	}
	bK = bG
	goto z
cf:
	cL = s + 1
	if uint32(cL) < uint32(r) {
		goto cg
	}
	i = 0
	goto c
ce:
	cK = s + 1
	if uint32(cK) < uint32(r) {
		goto cj
	}
	i = 0
	goto c
cd:
	bG = s + 1
	if uint32(bG) < uint32(r) {
		goto cn
	}
	i = 0
	goto c
cl:
	if -97 < a0 {
		i = B
		goto c
	}
	goto r
ck:
	if a0&-32 == -96 {
		goto r
	}
	i = B
	goto c
cm:
	if a0 < -64 {
		goto r
	}
	i = B
	goto c
A:
	cM = s + 2
	if uint32(cM) < uint32(r) {
		goto co
	}
	i = 0
	goto c
ci:
	if -113 < bH {
		i = B
		goto c
	}
	goto A
ch:
	if uint32((bH+112)&255) < 48 {
		goto A
	}
	i = B
	goto c
co:
	eR = int32(*(*int8)(unsafe.Add(a, uint32(f+cM))))
	if !(eR <= -65) {
		i = 2203318222848
		goto c
	}
	bI = s + 3
	if uint32(r) <= uint32(bI) {
		i = 0
		goto c
	}
	eS = int32(*(*int8)(unsafe.Add(a, uint32(f+bI))))
	if eS < -64 {
		bK = bI
		goto z
	}
	i = 3302829850624
	goto c
b9:
	au = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = K + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if -1 < base.I32_extend8_s(av) {
		aw = au
		ax = av
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = K + 2
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	cQ = eY & 63
	bL = av & 31
	if !(223 < uint32(av)) {
		aw = au
		ax = bL<<6 | cQ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = K + 3
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cR = cQ<<6 | eZ&63
	if !(240 <= uint32(av)) {
		aw = au
		ax = cR | bL<<12
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = K + 4
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	aw = au
	ax = cR<<6 | e0&63 | bL<<18&1835008
	goto q
N:
	ay = b + 44
	if t == 0 {
		goto O
	}
	cT = t + -7
	if uint32(t) < uint32(cT) {
		goto cp
	}
	bN = cT
cq:
	u = 0
cr:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+u))))
	a3 = base.I32_extend8_s(a2)
	if a3 < 0 {
		goto cs
	}
	if ((f+3)&-4-f-u)&3 != 0 {
		goto ct
	}
	if uint32(bN) <= uint32(u) {
		az = u
		goto P
	}
	a4 = u
cu:
	cU = f + a4
	e2 = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if (e2|e3)&-2139062144 != 0 {
		az = a4
		goto P
	}
	bO = a4 + 8
	if uint32(bO) < uint32(bN) {
		a4 = bO
		goto cu
	}
	az = bO
P:
	if uint32(t) <= uint32(az) {
		aA = az
		goto s
	}
	a6 = az
cv:
	fa = int32(*(*int8)(unsafe.Add(a, uint32(f+a6))))
	if fa < 0 {
		aA = a6
		goto s
	}
	cY = a6 + 1
	if t != cY {
		a6 = cY
		goto cv
	}
O:
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
cw:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fb != 0 {
		Y = x
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ + fc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	c0 = b + 8
	X = b + 56
	L = *(*int32)(unsafe.Add(a, uint32(X)))
	fd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if L != fd {
		goto cx
	}
	aD = 0
	aE = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(c0))) = aD
	fh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fh != 1 {
		goto ao
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = fi
	goto S
cy:
	cS = 4
	if uint32(aW) < uint32(cS) {
		Y = x
		goto g
	}
	if 4294967287 < uint32(J) {
		Y = x
		goto g
	}
	t = cS
	goto N
ca:
	if 4294967280 <= uint32(J) {
		goto cy
	}
	bM = 3
	goto cb
cp:
	bN = 0
	goto cq
s:
	if uint32(aA) < uint32(t) {
		u = aA
		goto cr
	}
	goto O
ct:
	aA = u + 1
	goto s
cs:
	C = 1103806595072
	e4 = m.G1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+76202+a2))))
	switch e5 + -2 {
	case 0:
		goto cz
	case 1:
		goto cA
	case 2:
		goto cB
	default:
		j = C
	}
d:
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = j | base.I64_extend_i32_u(u)
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	goto cw
B:
	aA = bT + 1
	goto s
u:
	bS = u + 2
	if uint32(t) <= uint32(bS) {
		j = 0
		goto d
	}
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(f+bS))))
	if e9 <= -65 {
		bT = bS
		goto B
	}
	j = 2203318222848
	goto d
cC:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(f+cW))))
	switch a2 + -240 {
	case 0:
		goto cD
	default:
	case 4:
		goto cE
	}
	if 2 < uint32((a3+15)&255) {
		j = C
		goto d
	}
	if bQ < -64 {
		goto C
	}
	j = C
	goto d
cF:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+cV))))
	switch a2 + -224 {
	case 0:
		goto cG
	default:
	case 13:
		goto cH
	}
	if uint32((a3+31)&255) < 12 {
		goto cI
	}
	if a3&-2 != -18 {
		j = C
		goto d
	}
	if a5 < -64 {
		goto u
	}
	j = C
	goto d
cJ:
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(f+bP))))
	if -65 < e6 {
		j = C
		goto d
	}
	bT = bP
	goto B
cB:
	cW = u + 1
	if uint32(cW) < uint32(t) {
		goto cC
	}
	j = 0
	goto d
cA:
	cV = u + 1
	if uint32(cV) < uint32(t) {
		goto cF
	}
	j = 0
	goto d
cz:
	bP = u + 1
	if uint32(bP) < uint32(t) {
		goto cJ
	}
	j = 0
	goto d
cH:
	if -97 < a5 {
		j = C
		goto d
	}
	goto u
cG:
	if a5&-32 == -96 {
		goto u
	}
	j = C
	goto d
cI:
	if a5 < -64 {
		goto u
	}
	j = C
	goto d
C:
	cX = u + 2
	if uint32(cX) < uint32(t) {
		goto cK
	}
	j = 0
	goto d
cE:
	if -113 < bQ {
		j = C
		goto d
	}
	goto C
cD:
	if uint32((bQ+112)&255) < 48 {
		goto C
	}
	j = C
	goto d
cK:
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(f+cX))))
	if !(e7 <= -65) {
		j = 2203318222848
		goto d
	}
	bR = u + 3
	if uint32(t) <= uint32(bR) {
		j = 0
		goto d
	}
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(f+bR))))
	if e8 < -64 {
		bT = bR
		goto B
	}
	j = 3302829850624
	goto d
cx:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = L + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if -1 < base.I32_extend8_s(aC) {
		aD = aB
		aE = aC
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = L + 2
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	c1 = fe & 63
	bU = aC & 31
	if !(223 < uint32(aC)) {
		aD = aB
		aE = bU<<6 | c1
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = L + 3
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	c2 = c1<<6 | ff&63
	if !(240 <= uint32(aC)) {
		aD = aB
		aE = c2 | bU<<12
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = L + 4
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	aD = aB
	aE = c2<<6 | fg&63 | bU<<18&1835008
	goto t
U:
	bV = 0
	goto V
W:
	bW = bV
	goto X
Y:
	bX = bW
	goto Z
aa:
	bY = bX
	goto ab
ac:
	bZ = bY
	goto ad
ae:
	b0 = bZ
	goto af
ag:
	b1 = b0
	goto ah
ai:
	b2 = b1
	goto aj
ak:
	b3 = b2
	goto al
am:
	dd = b3
	goto an
}
func Fn3199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, ao, j, l, w, ap, f, aq, q, n, ar, L, x, as, N int32
	var at, O, au, o, av, P, g, p, y, r, Q, R, z, S, T, aw int32
	var d, s, A, U, B, V, W, X, t, ax, ay, C, az, u, aA, h int32
	var D, Y, aB, Z, E, aC, aD, aE, aF, aG, c, aH, aa, aI, ab, ac int32
	var ad, aJ, k, aK, ae, aL, aM, v, aN, aO, F, G, af, ag, aP, aQ int32
	var ah, ai, e, H, aR, aS, i, I, aj, aT, ak, J, aU, aV, aW, aX int32
	var al, aY, aZ, am int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, K, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx int64
	an = m.G0
	b = an - 144
	m.G0 = b
	ao = m.G0
	j = ao - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	if f == 0 {
		goto a
	}
	if uint32(f) < uint32(l) {
		goto j
	}
	if f == l {
		goto a
	}
k:
	av = m.G1
	Fn258(m, w, l, f, l, av+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 40 {
		goto m
	}
	Fn3780(m, b, l1)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != -2 {
		goto n
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto o
	}
	z = Q
	S = R
p:
	Fn3206(m, z)
	a = m.M
	T = S + -1
	if T != 0 {
		z = z + 8
		S = T
		goto p
	}
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aw == 0 {
		goto b
	}
	m.Env.Free(m, Q)
	a = m.M
b:
	m.G0 = b + 144
	return
a:
	if f == l {
		goto q
	}
	q = w + f
	n = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if n <= -1 {
		goto r
	}
	o = n & 255
c:
	m.G0 = j + 16
	goto l
j:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(w+f))))
	if aq < -64 {
		goto k
	}
	goto a
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	o = N<<6 | au&63 | x<<18&1835008
	goto c
q:
	at = m.G2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(at+32)<<32 | base.I64_extend_i32_u(j+4)
	O = m.G1
	Fn217(m, O+1099, j+8, O+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	L = ar & 63
	x = n & 31
	if !(4294967263 < uint32(n)) {
		o = x<<6 | L
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	N = L<<6 | as&63
	if 4294967280 <= uint32(n) {
		goto s
	}
	o = N | x<<12
	goto c
t:
	Fn2746(m, 60, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if g == 0 {
		goto e
	}
	F = p + 24
	G = 0
	af = g * 28
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ag == 255 {
		goto w
	}
	if ag != 6 {
		ah = G
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = (G ^ -1) & 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+100)) = uint8(aQ)
e:
	e = m.Env.Malloc(m, int32(60))
	a = m.M
	if e == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = bt
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != aR {
		goto g
	}
	aS = m.G0
	i = aS - 16
	m.G0 = i
	I = 4
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = aj << 1
	if uint32(I) < uint32(ak) {
		goto x
	}
	J = I
y:
	Fn3691(m, i+I, aj, aT, J, 4, 8)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aU != 1 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aL = m.G1
	aM = m.G0
	v = aM - 16
	m.G0 = v
	aN = m.G2
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(aN+68)<<32 | base.I64_extend_i32_u(v+15)
	aO = m.G1
	Fn217(m, aO+3861, v, aL+534828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ac = m.G1
	ad = 0
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac + 211136
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	aK = m.G1
	ae = aK + 534316
	Fn781(m, ad, k+8, ae, k+12, ae, ad, k, ac+534844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if r == -1 {
		goto u
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if r != -2147483646 {
		t = s
		goto d
	}
	if g == 0 {
		t = s
		goto d
	}
	A = p + 24
	U = g * 28
	B = 0
B:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if V == 255 {
		goto C
	}
	if V != 6 {
		W = B
		goto h
	}
	t = (B ^ -1) & 1
d:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ax != 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if C != az {
		goto i
	}
	u = d + 20
	aA = m.G0
	h = aA - 16
	m.G0 = h
	D = 4
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Z = Y << 1
	if uint32(D) < uint32(Z) {
		goto D
	}
	E = D
E:
	Fn3691(m, h+D, Y, aB, E, 4, 112)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aC != 1 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, aD, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	t = s
	goto d
h:
	X = U + -28
	if X != 0 {
		A = A + 28
		U = X
		B = W
		goto B
	}
	goto G
C:
	W = 1
	goto h
i:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = aG + C*112
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	bg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bl
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + aa
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(t)
	K = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI + aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
D:
	E = Z
	goto E
F:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aF
	m.G0 = h + 16
	goto i
f:
	ai = af + -28
	if ai != 0 {
		F = F + 28
		G = ah
		af = ai
		goto v
	}
	goto e
w:
	ah = 1
	goto f
g:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H + al
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bw
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	am = aZ + H<<3
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bx
	goto b
x:
	J = ak
	goto y
z:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX
	m.G0 = i + 16
	goto g
}
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a0, b, a1, p, x, V, a2, f, a3, F, y, a4, as, W, a5, at int32
	var a6, au, a7, G, a8, a9, q, z, X, ba, g, bb, H, A, bc, av int32
	var Y, bd, aw, be, ax, bf, I, bg, bh, r, B, Z, bi, h, bj, J int32
	var C, bk, ay, aa, bl, az, bm, aA, bn, K, bo, aB, ab, bp, i, ac int32
	var aC, n, bq, L, ad, br, bs, N, ae, O, d, P, aD, aE, s, aF int32
	var t, aG, af, bt, aH, bu, bv, aI, aJ, ag, aK, ah, j, ai, bw, aL int32
	var bx, Q, by, bz, u, D, aj, bA, k, bB, R, E, bC, aM, ak, bD int32
	var aN, bE, aO, bF, S, bG, v, aP, w, aQ, al, bH, aR, bI, bJ, aS int32
	var aT, am, aU, an, l, ao, bK, bL, bM, ap, aV, o, bN, T, e, bO int32
	var bP, bQ, bR, bS, U, bT, c, bU, bV, aq, ar, aW, aX int32
	var bW, aY, bX, bY, bZ, aZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr int64
	a0 = m.G0
	b = a0 - 160
	m.G0 = b
	a1 = m.G0
	p = a1 - 16
	m.G0 = p
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(a2)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	if f == 0 {
		goto d
	}
	if uint32(f) < uint32(x) {
		goto u
	}
	if f == x {
		goto d
	}
v:
	a8 = m.G1
	Fn258(m, V, x, f, x, a8+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	i = ab + 80
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac != 0 {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aC
	aY = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 0 {
		goto x
	}
	ad = 1
r:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 27
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if br == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.Env.Free(m, bs)
	a = m.M
f:
	m.G0 = b + 160
	return
y:
	if G == 63 {
		goto e
	}
	a9 = m.G0
	q = a9 - 16
	m.G0 = q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(ba)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	if g == 0 {
		goto g
	}
	if uint32(g) < uint32(z) {
		goto z
	}
	if g == z {
		goto g
	}
A:
	bg = m.G1
	Fn258(m, X, z, g, z, bg+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f == x {
		goto B
	}
	F = V + f
	y = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if y <= -1 {
		goto C
	}
	G = y & 255
h:
	m.G0 = p + 16
	goto y
u:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(V+f))))
	if a3 < -64 {
		goto v
	}
	goto d
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	G = at<<6 | a7&63 | W<<18&1835008
	goto h
B:
	a6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(a6+32)<<32 | base.I64_extend_i32_u(p+4)
	au = m.G1
	Fn217(m, au+1099, p+8, au+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	as = a4 & 63
	W = y & 31
	if !(4294967263 < uint32(y)) {
		G = W<<6 | as
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	at = as<<6 | a5&63
	if 4294967280 <= uint32(y) {
		goto D
	}
	G = at | W<<12
	goto h
E:
	if I == 42 {
		goto e
	}
	bh = m.G0
	r = bh - 16
	m.G0 = r
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(bi)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	if h == 0 {
		goto i
	}
	if uint32(h) < uint32(B) {
		goto F
	}
	if h == B {
		goto i
	}
G:
	bo = m.G1
	Fn258(m, Z, B, h, B, bo+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if g == z {
		goto H
	}
	H = X + g
	A = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if A <= -1 {
		goto I
	}
	I = A & 255
j:
	m.G0 = q + 16
	goto E
z:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(X+g))))
	if bb < -64 {
		goto A
	}
	goto g
J:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	I = aw<<6 | bf&63 | Y<<18&1835008
	goto j
H:
	be = m.G2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(be+32)<<32 | base.I64_extend_i32_u(q+4)
	ax = m.G1
	Fn217(m, ax+1099, q+8, ax+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	av = bc & 63
	Y = A & 31
	if !(4294967263 < uint32(A)) {
		I = Y<<6 | av
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	aw = av<<6 | bd&63
	if 4294967280 <= uint32(A) {
		goto J
	}
	I = aw | Y<<12
	goto j
K:
	if K == 43 {
		goto e
	}
	aB = m.G1
	Fn217(m, aB+211982, 161, aB+535964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if h == B {
		goto L
	}
	J = Z + h
	C = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if C <= -1 {
		goto M
	}
	K = C & 255
k:
	m.G0 = r + 16
	goto K
F:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(Z+h))))
	if bj < -64 {
		goto G
	}
	goto i
N:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	K = az<<6 | bn&63 | aa<<18&1835008
	goto k
L:
	bm = m.G2
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(bm+32)<<32 | base.I64_extend_i32_u(r+4)
	aA = m.G1
	Fn217(m, aA+1099, r+8, aA+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	ay = bk & 63
	aa = C & 31
	if !(4294967263 < uint32(C)) {
		K = aa<<6 | ay
		goto k
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	az = ay<<6 | bl&63
	if 4294967280 <= uint32(C) {
		goto N
	}
	K = az | aa<<12
	goto k
l:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 27
	Fn3206(m, b+24)
	a = m.M
	if N == 0 {
		goto O
	}
	ar = ae
	aW = N
P:
	Fn3206(m, ar)
	a = m.M
	aX = aW + -1
	if aX != 0 {
		ar = ar + 8
		aW = aX
		goto P
	}
O:
	m.Env.Free(m, ae)
	a = m.M
	goto f
Q:
	Fn2746(m, 68, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn194(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn194(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	N = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = N
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = ae + N<<3
	d = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	if uint32(P) < 2 {
		goto U
	}
	aD = 1
	aE = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+80))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF == t {
		Q = aE
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+88))
	af = *(*int32)(unsafe.Add(a, uint32(s)+84))
	bt = Fn3196(m, l1)
	a = m.M
	if bt != 10 {
		goto V
	}
	if af == -1 {
		goto W
	}
	aH = 1
	aI = aH
	aJ = af + aH
X:
	ag = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(ag) {
		goto Y
	}
	ah = 1
s:
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = aJ
	j = ah + aF
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = j
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto m
	}
	if uint32(j) < uint32(t) {
		goto Z
	}
	if j == t {
		goto m
	}
aa:
	by = m.G1
	Fn258(m, ai, t, j, t, by+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.Env.Malloc(m, n)
	a = m.M
	if L == 0 {
		goto T
	}
	if n == 0 {
		ad = L
		goto r
	}
	base.MemoryCopy(m, L, bq, n)
	ad = L
	goto r
a:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	b0 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = b1
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	b2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = b2
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = b6
	U = m.Env.Malloc(m, int32(8))
	a = m.M
	if U == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(U))) = P
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	bT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	c = m.Env.Malloc(m, int32(68))
	a = m.M
	if c == 0 {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bU
	ce = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	ci = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ck
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(O))) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cn
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bV
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = co
	goto f
ab:
	e = d + 12
	goto a
ac:
	e = d + 12
	goto a
ad:
	e = d + 48
	goto a
ae:
	e = d + 40
	goto a
af:
	e = d + 88
	goto a
ag:
	e = d + 28
	goto a
ah:
	e = d + 4
	goto a
U:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	aZ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 0 {
		goto ai
	}
	aq = 1
	goto l
n:
	switch P + -2 {
	default:
		goto ah
	case 1, 2, 4:
		e = d
		goto a
	case 3:
		goto ag
	case 5:
		goto af
	case 6:
		goto ae
	case 7:
		goto ad
	case 8:
		goto ac
	case 9:
		goto ab
	}
aj:
	if Q == 0 {
		ap = aD
		goto n
	}
	bz = m.G0
	u = bz - 16
	m.G0 = u
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	if k == 0 {
		goto o
	}
	if uint32(k) < uint32(D) {
		goto ak
	}
	if k == D {
		goto o
	}
al:
	bG = m.G1
	Fn258(m, aj, D, k, D, bG+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto aj
W:
	bv = m.G1
	Fn247(m, bv+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aG != -1 {
		aI = aG + 1
		aJ = af
		goto X
	}
	bu = m.G1
	Fn247(m, bu+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if !(2048 <= uint32(ag)) {
		ah = 2
		goto s
	}
	if uint32(ag) < 65536 {
		goto am
	}
	aK = 4
an:
	ah = aK
	goto s
am:
	aK = 3
	goto an
m:
	if j == t {
		Q = aE
		goto b
	}
	aL = 1
	bx = int32(*(*int8)(unsafe.Add(a, uint32(ai+j))))
	if -1 < bx {
		Q = aL
		goto b
	}
	Q = aL
	goto b
Z:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(ai+j))))
	if bw < -64 {
		goto aa
	}
	goto m
ao:
	if S != 63 {
		ap = aD
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aP == w {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+88))
	al = *(*int32)(unsafe.Add(a, uint32(v)+84))
	bH = Fn3196(m, l1)
	a = m.M
	if bH != 10 {
		goto ap
	}
	if al == -1 {
		goto aq
	}
	aR = 1
	aS = aR
	aT = al + aR
ar:
	am = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(am) {
		goto as
	}
	an = 1
t:
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = aT
	l = an + aP
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto p
	}
	if uint32(l) < uint32(w) {
		goto at
	}
	if l == w {
		goto p
	}
au:
	bM = m.G1
	Fn258(m, ao, w, l, w, bM+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if k == D {
		goto av
	}
	R = aj + k
	E = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if E <= -1 {
		goto aw
	}
	S = E & 255
q:
	m.G0 = u + 16
	goto ao
ak:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aj+k))))
	if bB < -64 {
		goto al
	}
	goto o
ax:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	S = aN<<6 | bF&63 | ak<<18&1835008
	goto q
av:
	bE = m.G2
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(bE+32)<<32 | base.I64_extend_i32_u(u+4)
	aO = m.G1
	Fn217(m, aO+1099, u+8, aO+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	aM = bC & 63
	ak = E & 31
	if !(4294967263 < uint32(E)) {
		S = ak<<6 | aM
		goto q
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	aN = aM<<6 | bD&63
	if 4294967280 <= uint32(E) {
		goto ax
	}
	S = aN | ak<<12
	goto q
ay:
	ap = 0
	goto n
c:
	goto ay
aq:
	bJ = m.G1
	Fn247(m, bJ+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if aQ != -1 {
		aS = aQ + 1
		aT = al
		goto ar
	}
	bI = m.G1
	Fn247(m, bI+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if !(2048 <= uint32(am)) {
		an = 2
		goto t
	}
	if uint32(am) < 65536 {
		goto az
	}
	aU = 4
aA:
	an = aU
	goto t
az:
	aU = 3
	goto aA
p:
	if l == w {
		goto c
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(ao+l))))
	if -1 < bL {
		goto c
	}
	goto c
at:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(ao+l))))
	if bK < -64 {
		goto au
	}
	goto p
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = m.Env.Malloc(m, o)
	a = m.M
	if T == 0 {
		goto S
	}
	if o == 0 {
		aq = T
		goto l
	}
	base.MemoryCopy(m, T, bN, o)
	aq = T
	goto l
}
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, e, aN, c, n, S, aO, o, T, aP, p, U, aQ, q, V, aR int32
	var r, W, aS, s, X, aT, t, Y, aU, u, Z, aV, v, aa, aW, w int32
	var ab, aX, x, ac, aY, ad, ae, af, k, i, f, aZ, ag, y, b, ah int32
	var a0, a1, a2, ai, aj, a3, g, a4, a5, d, z, ak, a6, A, al, a7 int32
	var B, am, a8, C, an, a9, D, ao, ba, E, ap, bb, F, aq, bc, G int32
	var ar, bd, H, as, be, I, at, bf, J, au, bg, j, av, K, aw, bh int32
	var ax, ay, bi, az, bj, L, N, O, aA, P, aB, bk, h, Q, aC, bl int32
	var aD, R, bm, bn, bo, bp, bq, aE, aF, aG, br, aH, aI, aJ, l, aK int32
	var aL int64
	_ = aZ
	aM = m.G0
	e = aM - 32
	m.G0 = e
	if uint32(l1) < uint32(l0) {
		goto d
	}
	aN = m.G1
	c = aN + 536124
	if uint32(l1) < 7956 {
		goto e
	}
	n = 1469
f:
	S = n + 734
	aO = *(*int32)(unsafe.Add(a, uint32(c+S*12)))
	if uint32(l1) < uint32(aO) {
		goto g
	}
	o = S
h:
	T = o + 367
	aP = *(*int32)(unsafe.Add(a, uint32(c+T*12)))
	if uint32(l1) < uint32(aP) {
		goto i
	}
	p = T
j:
	U = p + 184
	aQ = *(*int32)(unsafe.Add(a, uint32(c+U*12)))
	if uint32(l1) < uint32(aQ) {
		goto k
	}
	q = U
l:
	V = q + 92
	aR = *(*int32)(unsafe.Add(a, uint32(c+V*12)))
	if uint32(l1) < uint32(aR) {
		goto m
	}
	r = V
n:
	W = r + 46
	aS = *(*int32)(unsafe.Add(a, uint32(c+W*12)))
	if uint32(l1) < uint32(aS) {
		goto o
	}
	s = W
p:
	X = s + 23
	aT = *(*int32)(unsafe.Add(a, uint32(c+X*12)))
	if uint32(l1) < uint32(aT) {
		goto q
	}
	t = X
r:
	Y = t + 11
	aU = *(*int32)(unsafe.Add(a, uint32(c+Y*12)))
	if uint32(l1) < uint32(aU) {
		goto s
	}
	u = Y
t:
	Z = u + 6
	aV = *(*int32)(unsafe.Add(a, uint32(c+Z*12)))
	if uint32(l1) < uint32(aV) {
		goto u
	}
	v = Z
v:
	aa = v + 3
	aW = *(*int32)(unsafe.Add(a, uint32(c+aa*12)))
	if uint32(l1) < uint32(aW) {
		goto w
	}
	w = aa
x:
	ab = w + 1
	aX = *(*int32)(unsafe.Add(a, uint32(c+ab*12)))
	if uint32(l1) < uint32(aX) {
		goto y
	}
	x = ab
z:
	ac = x + 1
	aY = *(*int32)(unsafe.Add(a, uint32(c+ac*12)))
	if uint32(l1) < uint32(aY) {
		goto A
	}
	ad = ac
B:
	ae = *(*int32)(unsafe.Add(a, uint32(c+ad*12)))
	if uint32(l1) < uint32(ae) {
		goto a
	}
	if uint32(ae) < uint32(l0) {
		goto a
	}
	af = l0
	k = -1
	i = 0
C:
	f = af
D:
	aZ = base.B2i32(l1 == f)
	if l1 == f {
		goto E
	}
	ag = f + 1
	if uint32(f^55296+-1114112) < 4293855232 {
		f = ag
		goto D
	}
	if f == -1 {
		goto a
	}
	y = ag
	b = f
F:
	if k == -1 {
		goto G
	}
	if uint32(b) <= uint32(k) {
		goto H
	}
G:
	ah = 2938
	if uint32(ah) <= uint32(i) {
		l = ah
		goto b
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+536124+i*12)))
	if a1 != b {
		goto I
	}
	K = i
J:
	aw = K + 1
	bh = m.G1
	ax = bh + 536124 + K*12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if ay == 0 {
		l = aw
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = bi
	N = az
	O = az << 3
	aA = ay << 2
	P = bj
K:
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != P {
		aE = P
		goto c
	}
	bk = m.G0
	h = bk - 16
	m.G0 = h
	Q = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aD = aC << 1
	if uint32(Q) < uint32(aD) {
		goto L
	}
	R = Q
M:
	Fn3691(m, h+Q, aC, bl, R, 4, 8)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bm != 1 {
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, bn, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = m.G1
	Fn217(m, aK+211104, 61, aK+534764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	return
e:
	n = 0
	goto f
g:
	o = n
	goto h
i:
	p = o
	goto j
k:
	q = p
	goto l
m:
	r = q
	goto n
o:
	s = r
	goto p
q:
	t = s
	goto r
s:
	u = t
	goto t
u:
	v = u
	goto v
w:
	w = v
	goto x
y:
	x = w
	goto z
A:
	ad = x
	goto B
E:
	if uint32(l1^55296+-1114112) < 4293855232 {
		goto a
	}
	y = l1
	b = l1
	goto F
b:
	if l1 == f {
		goto a
	}
	if uint32(y) <= uint32(l1) {
		af = y
		k = b
		i = l
		goto C
	}
	goto a
O:
	aJ = m.G1
	Fn217(m, aJ+211073, 63, aJ+534748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a5 = m.G1
	d = a5 + 536124
	if uint32(b) < 7956 {
		goto P
	}
	z = 1469
Q:
	ak = z + 734
	a6 = *(*int32)(unsafe.Add(a, uint32(d+ak*12)))
	if uint32(b) < uint32(a6) {
		goto R
	}
	A = ak
S:
	al = A + 367
	a7 = *(*int32)(unsafe.Add(a, uint32(d+al*12)))
	if uint32(b) < uint32(a7) {
		goto T
	}
	B = al
U:
	am = B + 184
	a8 = *(*int32)(unsafe.Add(a, uint32(d+am*12)))
	if uint32(b) < uint32(a8) {
		goto V
	}
	C = am
W:
	an = C + 92
	a9 = *(*int32)(unsafe.Add(a, uint32(d+an*12)))
	if uint32(b) < uint32(a9) {
		goto X
	}
	D = an
Y:
	ao = D + 46
	ba = *(*int32)(unsafe.Add(a, uint32(d+ao*12)))
	if uint32(b) < uint32(ba) {
		goto Z
	}
	E = ao
aa:
	ap = E + 23
	bb = *(*int32)(unsafe.Add(a, uint32(d+ap*12)))
	if uint32(b) < uint32(bb) {
		goto ab
	}
	F = ap
ac:
	aq = F + 11
	bc = *(*int32)(unsafe.Add(a, uint32(d+aq*12)))
	if uint32(b) < uint32(bc) {
		goto ad
	}
	G = aq
ae:
	ar = G + 6
	bd = *(*int32)(unsafe.Add(a, uint32(d+ar*12)))
	if uint32(b) < uint32(bd) {
		goto af
	}
	H = ar
ag:
	as = H + 3
	be = *(*int32)(unsafe.Add(a, uint32(d+as*12)))
	if uint32(b) < uint32(be) {
		goto ah
	}
	I = as
ai:
	at = I + 1
	bf = *(*int32)(unsafe.Add(a, uint32(d+at*12)))
	if uint32(b) < uint32(bf) {
		goto aj
	}
	J = at
ak:
	au = J + 1
	bg = *(*int32)(unsafe.Add(a, uint32(d+au*12)))
	if uint32(b) < uint32(bg) {
		goto al
	}
	j = au
am:
	av = *(*int32)(unsafe.Add(a, uint32(d+j*12)))
	if av == b {
		goto an
	}
	l = j + base.B2i32(uint32(av) < uint32(b))
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	a2 = m.G2
	aL = base.I64_extend_i32_u(a2+362) << 32
	ai = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL | base.I64_extend_i32_u(e+ai)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aL | base.I64_extend_i32_u(e+8)
	aj = m.G1
	a3 = m.G0
	g = a3 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj + 494
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj + 534732
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + ai
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if uint32(j) <= uint32(i) {
		goto O
	}
	K = j
	goto J
P:
	z = 0
	goto Q
R:
	A = z
	goto S
T:
	B = A
	goto U
V:
	C = B
	goto W
X:
	D = C
	goto Y
Z:
	E = D
	goto aa
ab:
	F = E
	goto ac
ad:
	G = F
	goto ae
af:
	H = G
	goto ag
ah:
	I = H
	goto ai
aj:
	J = I
	goto ak
al:
	j = J
	goto am
c:
	aF = 4
	aG = N + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aG
	br = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = br + O
	*(*int32)(unsafe.Add(a, uint32(aH))) = aB
	*(*int32)(unsafe.Add(a, uint32(aH+aF))) = aB
	aI = aA + -4
	if aI == 0 {
		l = aw
		goto b
	}
	L = L + aF
	N = aG
	O = O + 8
	aA = aI
	P = aE
	goto K
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = bq
	goto c
L:
	R = aD
	goto M
N:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bp
	m.G0 = h + 16
	goto ao
}
func Fn3217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, bm, w, c, x, bn, at, k, e, l, y, au, Q, R, S, av int32
	var s, t, T, aw, ax, g, z, I, J, b, d, K, n, ay, az, f int32
	var aA, bo, aB, aC, A, L, U, V, W, aD, B, N, X, bp, bq, o int32
	var Y, aE, br, aF, Z, bs, bt, bu, bv, bw, aa, aG, aH, bx, C, ab int32
	var ac, D, E, F, aI, by, bz, p, ad, aJ, bA, aK, ae, bB, bC, bD int32
	var bE, bF, aL, aM, aN, aO, bG, bH, aP, h, bI, bJ, aQ, bK, bL, bM int32
	var bN, aR, aS, aT, aU, aV, af, G, ag, ah, ai, bO, bP, q, aj, aW int32
	var bQ, aX, ak, bR, bS, bT, bU, aY, bV, aZ, a0, a1, a2, i, u, O int32
	var al, bW, a3, P, H, am, an, a4, a5, bX, bY, bZ, b0, r, ao, a6 int32
	var b1, a7, ap, b2, b3, b4, b5, b6, a8, a9, ba, aq, bb, bc, v, bd int32
	var be, bf, b7, b8, bg, b9, ca, bh, j, cb, cc, ar, cd, bi, bj, ce int32
	var cf int32
	var bk, bl int64
	_, _ = bo, bW
	as = 0
	bm = m.G0
	w = bm - 16
	m.G0 = w
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == as {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = 0
	k = at
	e = c
	l = at
	y = as
m:
	if uint32(e) <= uint32(k) {
		goto n
	}
	au = 3
	Q = bn + l<<(uint(au)%32)
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = S + k<<(uint(au)%32)
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(s) <= uint32(R) {
		goto o
	}
	i = k
	u = e
	O = l + 1
	al = y
d:
	bW = base.B2i32(uint32(c) <= uint32(i))
	if uint32(c) <= uint32(i) {
		goto p
	}
	if uint32(O) < uint32(x) {
		k = i
		e = u
		l = O
		y = al
		goto m
	}
p:
	if uint32(c) <= uint32(i) {
		v = u
		goto e
	}
	a3 = 3
	P = i
	H = u
	am = i << (uint(a3) % 32)
	an = u << (uint(a3) % 32)
q:
	if uint32(H) <= uint32(P) {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = a4 + am
	bX = *(*int32)(unsafe.Add(a, uint32(a5)))
	bY = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != bZ {
		a8 = a4
		goto f
	}
	b0 = m.G0
	r = b0 - 16
	m.G0 = r
	ao = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = a6 << 1
	if uint32(ao) < uint32(a7) {
		goto s
	}
	ap = ao
t:
	Fn3691(m, r+ao, a6, b1, ap, 4, 8)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if b2 != 1 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, b3, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	ar = w + 4
	cd = m.G1
	bi = cd + 534252
	bj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ce != 1 {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	Fn241(m, bj, cf, v, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b9 = m.G1
	ca = m.G0
	bh = 32
	j = ca - bh
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	cb = m.G2
	bl = base.I64_extend_i32_u(cb+bh) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bl | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bl | base.I64_extend_i32_u(j+12)
	cc = m.G1
	Fn217(m, cc+1375, j+16, b9+534444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = w + 16
	return
g:
	i = k + 1
	u = a0
	O = a1
	al = a2
	goto d
b:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != bO {
		goto h
	}
	bP = m.G0
	q = bP - 16
	m.G0 = q
	aj = 4
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = aW << 1
	if uint32(aj) < uint32(aX) {
		goto x
	}
	ak = aj
y:
	Fn3691(m, q+aj, aW, bQ, ak, 4, 8)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bR != 1 {
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, bS, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	af = aS
	G = aR
	ag = aT
	ah = aU
	ai = aV
	goto b
A:
	bM = m.G1
	bN = m.G1
	Fn296(m, bN+76155, 43, bM+594372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bK = m.G1
	bL = m.G1
	Fn296(m, bL+76155, 43, bK+594404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = m.G1
	Fn217(m, aQ+210959, 147, aQ+534476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bG = m.G1
	bH = m.G0
	aP = 32
	h = bH - aP
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	bI = m.G2
	bk = base.I64_extend_i32_u(bI+aP) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bk | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bk | base.I64_extend_i32_u(h+12)
	bJ = m.G1
	Fn217(m, bJ+1375, h+16, bG+534460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(av+4)))
	T = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(t) < uint32(T) {
		goto D
	}
	if uint32(T) < uint32(s) {
		goto E
	}
	aw = T
F:
	if uint32(t) < uint32(R) {
		goto G
	}
	ax = R
H:
	if uint32(ax) < uint32(aw) {
		goto C
	}
	if uint32(x) <= uint32(l) {
		aR = e
		aS = l
		aT = t
		aU = s
		aV = y
		goto i
	}
	g = e
	z = l
	I = Q
	J = S
	b = t
	d = s
	K = y
I:
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(n) < uint32(d) {
		goto J
	}
	ay = n
K:
	az = I + 4
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(b) < uint32(f) {
		goto L
	}
	aA = f
M:
	if uint32(aA) < uint32(ay) {
		aR = g
		aS = z
		aT = b
		aU = d
		aV = K
		goto i
	}
	bo = base.B2i32(uint32(d) < uint32(n))
	if uint32(d) < uint32(n) {
		goto N
	}
	if uint32(b) <= uint32(f) {
		a0 = g
		a1 = z
		a2 = K
		goto g
	}
N:
	if uint32(d) < uint32(n) {
		goto O
	}
	if uint32(f) < uint32(b) {
		V = -1
		W = K
		goto j
	}
	aB = m.G1
	Fn217(m, aB+462098, 81, aB+594620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != by {
		aL = S
		goto k
	}
	bz = m.G0
	p = bz - 16
	m.G0 = p
	ad = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = aJ << 1
	if uint32(ad) < uint32(aK) {
		goto P
	}
	ae = ad
Q:
	Fn3691(m, p+ad, aJ, bA, ae, 4, 8)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bB != 1 {
		goto R
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aw = s
	goto F
G:
	ax = t
	goto H
S:
	af = x
	G = C
	ag = E
	ah = D
	ai = F
	goto b
J:
	ay = d
	goto K
L:
	aA = b
	goto M
c:
	if uint32(ab) <= uint32(b) {
		goto T
	}
	af = z
	G = C
	ag = E
	ah = D
	ai = F
	goto b
j:
	if f == 55295 {
		B = 57344
		goto U
	}
	aD = f + 1
	if uint32(aD^55296+-1114112) <= 4293855231 {
		goto B
	}
	B = aD
U:
	if uint32(b) < uint32(B) {
		goto V
	}
	N = b
W:
	if uint32(B) < uint32(b) {
		goto X
	}
	X = b
Y:
	if V != -1 {
		goto Z
	}
	C = g
	ab = f
	ac = J
	D = X
	E = N
	F = N
	goto c
O:
	if n == 57344 {
		A = 55295
		goto aa
	}
	aC = n + -1
	if uint32(aC^55296+-1114112) <= 4293855231 {
		goto A
	}
	A = aC
aa:
	if uint32(A) < uint32(d) {
		goto ab
	}
	L = A
ac:
	if uint32(d) < uint32(A) {
		goto ad
	}
	U = A
ae:
	if uint32(f) < uint32(b) {
		V = U
		W = L
		goto j
	}
	C = g
	ab = f
	ac = J
	D = U
	E = L
	F = L
	goto c
ab:
	L = d
	goto ac
ad:
	U = d
	goto ae
V:
	N = B
	goto W
X:
	X = B
	goto Y
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != bp {
		aa = J
		goto l
	}
	bq = m.G0
	o = bq - 16
	m.G0 = o
	Y = 4
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = aE << 1
	if uint32(Y) < uint32(aF) {
		goto af
	}
	Z = Y
ag:
	Fn3691(m, o+Y, aE, br, Z, 4, 8)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bs != 1 {
		goto ah
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aG = aa + g<<3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aG))) = V
	aH = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	C = aH
	ab = bx
	ac = aa
	D = X
	E = N
	F = W
	goto c
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = bw
	goto l
af:
	Z = aF
	goto ag
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	m.G0 = o + 16
	goto ai
T:
	aI = z + 1
	if x != aI {
		g = C
		z = aI
		I = I + 8
		J = ac
		b = E
		d = D
		K = F
		goto I
	}
	goto S
k:
	aM = 1
	aN = e + aM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = aL + e<<3
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(aO))) = s
	i = k + aM
	u = aN
	O = l
	al = y
	goto d
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = bF
	goto k
P:
	ae = aK
	goto Q
R:
	bE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	m.G0 = p + 16
	goto aj
h:
	aY = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = bV + G<<3
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ah
	a0 = aY
	a1 = af
	a2 = ai
	goto g
x:
	ak = aX
	goto y
z:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU
	m.G0 = q + 16
	goto h
e:
	if uint32(v) < uint32(c) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if v == c {
		goto ak
	}
	bd = v - c
	be = bd << 3
	if be == 0 {
		goto al
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bf, bf+c<<3, be)
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd
ak:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if b8 != 0 {
		goto am
	}
	bg = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bg)
	goto a
ao:
	v = aq
	goto e
f:
	a9 = a8 + an
	*(*int32)(unsafe.Add(a, uint32(a9))) = bX
	ba = 1
	aq = H + ba
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = bY
	bb = 8
	bc = P + ba
	if c != bc {
		P = bc
		H = aq
		am = am + bb
		an = an + bb
		goto q
	}
	goto ao
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = b6
	goto f
s:
	ap = a7
	goto t
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b5
	m.G0 = r + 16
	goto ap
am:
	bg = b7
	goto an
w:
	Fn241(m, 0, bj, v, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3261(m *base.Module, l0 int32) {
	a := m.M
	var c, U, b, r, d, V, e, f, W, X, H, I, Y, J, K, Z int32
	var y, z, aU, aa, L, q, A, v, w, ab, ac, x, ad, ae, af, N int32
	var B, ag, ah, O, C, ai, P, Q, aj, ak, al, aV, D, am, R, aW int32
	var an, aX, aY, ao, g, aZ, a0, s, E, S, ap, aq, ar, T, as, at int32
	var au, F, G, t, av, aw, ax, ay, a1, az, a2, aA, a3, u, a4, aB int32
	var a5, a6, a7, a8, a9, aC, h, ba, bb, bc, bd, aD, i, be, bf, bg int32
	var bh, aE, j, bi, bj, bk, bl, aF, k, bm, bn, bo, bp, aG, l, bq int32
	var br, bs, bt, aH, n, bu, bv, bw, bx, aI, o, by, bz, bA, bB, aJ int32
	var p, bC, bD int32
	var aK, bE, aL, bF, bG, bH, aM, aN, aO, aP, aQ, aR, aS, aT int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	b = int32(uint32(c) >> (uint(U) % 32))
	if b == 0 {
		goto a
	}
	r = b << 2
	d = m.Env.Malloc(m, r)
	a = m.M
	if d == 0 {
		goto b
	}
	V = b & 7
	if uint32(b) < 8 {
		I = 0
		goto c
	}
	e = 0
	f = d
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f+28))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(f+24))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e + 5
	W = 4
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e + W
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e + 3
	X = 8
	*(*int32)(unsafe.Add(a, uint32(f+X))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(f+W))) = e + 1
	H = e + X
	if H != b&268435448 {
		e = H
		f = f + 32
		goto d
	}
	if V == 0 {
		goto e
	}
	I = H
c:
	Y = V
	J = I
	K = d + I<<2
f:
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	Z = Y + -1
	if Z != 0 {
		Y = Z
		J = J + 1
		K = K + 4
		goto f
	}
e:
	y = U & 31
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	aa = b
	L = b
g:
	q = L + -1
	A = aa
h:
	if A != 0 {
		goto i
	}
	v = m.Env.Malloc(m, r)
	a = m.M
	if v == 0 {
		goto j
	}
	if r == 0 {
		goto k
	}
	base.MemoryCopy(m, v, d, r)
k:
	w = 0
l:
	ab = w << 2
	ac = *(*int32)(unsafe.Add(a, uint32(v+ab)))
	if w == ac {
		goto m
	}
	x = ac
n:
	if uint32(b) <= uint32(x) {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v+x<<2)))
	if w != ad {
		x = ad
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = x
m:
	ae = w + 1
	if ae != b {
		w = ae
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if af == 0 {
		goto p
	}
	N = 0
q:
	B = N << (uint(y) % 32)
	if uint32(c) < uint32(B) {
		goto r
	}
	ag = B
s:
	ah = N + 1
	O = B
	C = z + B<<3
	ai = af
	P = ag
t:
	if c == P {
		goto u
	}
	aK = *(*int64)(unsafe.Add(a, uint32(C)))
	Q = base.I32_wrap_i64(int64(uint64(aK) >> 43))
	if uint32(b) <= uint32(Q) {
		goto v
	}
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(d+Q<<2))))
	*(*int64)(unsafe.Add(a, uint32(C))) = bE<<43 | aK&8796093022207
	aj = 1
	ak = ai + -1
	if ak != 0 {
		O = O + aj
		C = C + 8
		ai = ak
		P = P + aj
		goto t
	}
	if ah != b {
		N = ah
		goto q
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if al == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = aV
	am = al
x:
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(b) <= uint32(R) {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+R<<2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	an = am + -1
	if an != 0 {
		D = D + 4
		am = an
		goto x
	}
w:
	m.Env.Free(m, v)
	a = m.M
	m.Env.Free(m, d)
	a = m.M
	return
z:
	bA = m.G1
	bB = m.G0
	aJ = 32
	p = bB - aJ
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = s
	bC = m.G2
	aT = base.I64_extend_i32_u(bC+aJ) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aT | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aT | base.I64_extend_i32_u(p+12)
	bD = m.G1
	Fn217(m, bD+1375, p+16, bA+526572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bw = m.G1
	bx = m.G0
	aI = 32
	o = bx - aI
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	by = m.G2
	aS = base.I64_extend_i32_u(by+aI) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aS | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aS | base.I64_extend_i32_u(o+12)
	bz = m.G1
	Fn217(m, bz+1375, o+16, bw+526572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = m.G1
	bt = m.G0
	aH = 32
	n = bt - aH
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = int32(int64(E) + int64(t))
	bu = m.G2
	aR = base.I64_extend_i32_u(bu+aH) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aR | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aR | base.I64_extend_i32_u(n+12)
	bv = m.G1
	Fn217(m, bv+1375, n+16, bs+530392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bo = m.G1
	bp = m.G0
	aG = 32
	l = bp - aG
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(int64(T) + int64(t))
	bq = m.G2
	aQ = base.I64_extend_i32_u(bq+aG) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aQ | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aQ | base.I64_extend_i32_u(l+12)
	br = m.G1
	Fn217(m, br+1375, l+16, bo+530392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bk = m.G1
	bl = m.G0
	aF = 32
	k = bl - aF
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	bm = m.G2
	aP = base.I64_extend_i32_u(bm+aF) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aP | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aP | base.I64_extend_i32_u(k+12)
	bn = m.G1
	Fn217(m, bn+1375, k+16, bk+528408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bg = m.G1
	bh = m.G0
	aE = 32
	j = bh - aE
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	bi = m.G2
	aO = base.I64_extend_i32_u(bi+aE) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aO | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aO | base.I64_extend_i32_u(j+12)
	bj = m.G1
	Fn217(m, bj+1375, j+16, bg+526588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = m.G1
	bd = m.G0
	aD = 32
	i = bd - aD
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	be = m.G2
	aN = base.I64_extend_i32_u(be+aD) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aN | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aN | base.I64_extend_i32_u(i+12)
	bf = m.G1
	Fn217(m, bf+1375, i+16, bc+527464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a8 = m.G1
	a9 = m.G0
	aC = 32
	h = a9 - aC
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	ba = m.G2
	aM = base.I64_extend_i32_u(ba+aC) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aM | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aM | base.I64_extend_i32_u(h+12)
	bb = m.G1
	Fn217(m, bb+1375, h+16, a8+527464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a6 = m.G1
	a7 = m.G1
	Fn296(m, a7+76155, 43, a6+530408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn194(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aA = m.G1
	a3 = m.G0
	u = a3 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 206620
	a4 = m.G2
	aB = 8
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(a4+aB)<<32 | base.I64_extend_i32_u(u)
	a5 = m.G1
	Fn217(m, a5+3861, u+aB, aA+528424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if L == A {
		goto G
	}
	ap = 0
	aq = c - E
	if uint32(c) < uint32(aq) {
		goto H
	}
	ar = aq
I:
	T = q << (uint(y) % 32)
	as = c - T
	if uint32(c) < uint32(as) {
		goto J
	}
	at = as
K:
	au = 3
	F = z + E<<(uint(au)%32)
	G = z + T<<(uint(au)%32)
	t = ap
L:
	if at == t {
		goto C
	}
	if ar == t {
		goto B
	}
	bG = *(*int64)(unsafe.Add(a, uint32(G)))
	bH = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(G))) = bH
	*(*int64)(unsafe.Add(a, uint32(F))) = bG
	av = 8
	aw = t + 1
	if int32(uint32(aw)>>(uint(y)%32)) == 0 {
		F = F + av
		G = G + av
		t = aw
		goto L
	}
	if uint32(b) <= uint32(q) {
		goto A
	}
	if uint32(b) <= uint32(s) {
		goto z
	}
	ax = 2
	ay = d + q<<(uint(ax)%32)
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = d + s<<(uint(ax)%32)
	a2 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2
	*(*int32)(unsafe.Add(a, uint32(az))) = a1
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
	if q != 0 {
		aa = s
		L = q
		goto g
	}
	goto E
i:
	s = A + -1
	E = s << (uint(y) % 32)
	S = int32(int64(aU) + int64(E))
	if uint32(c) <= uint32(S) {
		goto D
	}
	bF = *(*int64)(unsafe.Add(a, uint32(z+S<<3)))
	if 18446739675663040511 < uint64(bF) {
		A = s
		goto h
	}
	goto F
u:
	aX = m.G1
	aY = m.G0
	ao = 32
	g = aY - ao
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	aZ = m.G2
	aL = base.I64_extend_i32_u(aZ+ao) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aL | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aL | base.I64_extend_i32_u(g+12)
	a0 = m.G1
	Fn217(m, a0+1375, g+16, aX+526812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ag = c
	goto s
H:
	ar = ap
	goto I
J:
	at = 0
	goto K
}
func Fn3291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, bi, b, ac, ad, ae, j, af, w, z, ag, ah, ai, aj, ak, k int32
	var al, am, an, A, bj, B, bk, bl, bm, C, ao, ap, D, aq, ar, as int32
	var at, E, au, av, aw, F, ax, bn, ay, az, G, H, bo, bp, bq, aA int32
	var br, bs, aB, aC, aD, aE, aF, aG, aH, d, q, l, r, I, J, s int32
	var K, t, u, aI, L, bt, aJ, aK, c, n, aL, aM, aN, aO, aP, bu int32
	var aQ, aR, aS, aT, N, aU, bv, aV, aW, aX, aY, aZ, a0, bw, a1, i int32
	var bx, a2, x, a3, a4, by, bz, bA, O, P, bB, a5, v, bC, bD, o int32
	var bE, a6, bF, bG, Q, R, bH, e, a7, bI, bJ, S, a8, bK, bL, bM int32
	var a9, g, bN, bO, y, bP, bQ, ba, bb, bR, T, U, V, W, X, Y int32
	var Z, bS, bT, aa, ab, bU, f, bc, bV, bW, bX, bd, h, bY, bZ int32
	var be, bf, b0, b1, b2, b3, b4, b5, bg, bh int64
	p = 0
	bi = m.G0
	b = bi - 64
	m.G0 = b
	ac = m.G2
	if l2 != 0 {
		goto f
	}
	T = ac
	U = ac + 318
	V = 1
	W = 0
	X = p
	Y = p
	Z = p
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+9)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+23))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	bS = m.G2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bS + 322
	m.G0 = b + 64
	return
g:
	bW = m.G1
	bX = m.G0
	bd = 32
	h = bX - bd
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	bY = m.G2
	bh = base.I64_extend_i32_u(bY+bd) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bh | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bh | base.I64_extend_i32_u(h+12)
	bZ = m.G1
	Fn217(m, bZ+1375, h+16, bW+526764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bT = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bT)
	aa = m.G1
	ab = 8
	bU = m.G0
	f = bU - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 475794
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa + 527292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + ab
	bc = m.G2
	bg = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(bc+28)<<(uint(bg)%64) | base.I64_extend_i32_u(f+ab)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(bc+ab)<<(uint(bg)%64) | base.I64_extend_i32_u(f)
	bV = m.G1
	Fn217(m, bV+3518, f+16, aa+527308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2 == ae {
		T = ad
		U = ad + 319
		V = ae
		W = j
		X = j
		Y = p
		Z = p
		goto b
	}
	af = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	z = j<<(uint(af)%32) + w
	ag = 2
	if l2 == ag {
		G = ag
		H = z
		goto c
	}
	ah = 2
	ai = l1 + ah
	aj = l2 + -2
	ak = aj & 3
	if uint32(l2) < 6 {
		ar = ai
		as = ah
		at = z
		goto i
	}
	k = ai
	al = 2
	am = z
	an = aj & -4
j:
	A = 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	B = 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k+B))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k+A))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	C = (am<<(uint(A)%32)+bj<<(uint(B)%32)+bk)<<(uint(A)%32) + bl<<(uint(B)%32) + bm
	ao = 4
	ap = k + ao
	D = al << (uint(ao) % 32)
	aq = an + -4
	if aq != 0 {
		k = ap
		al = D
		am = C
		an = aq
		goto j
	}
	if ak == 0 {
		G = D
		H = C
		goto c
	}
	ar = ap
	as = D
	at = C
i:
	E = ar
	au = ak
	av = as
	aw = at
k:
	F = 1
	ax = av << (uint(F) % 32)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ay = aw<<(uint(F)%32) + bn
	az = au + -1
	if az != 0 {
		E = E + F
		au = az
		av = ax
		aw = ay
		goto k
	}
	G = ax
	H = ay
c:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(bo)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(bp)
	bq = m.G1
	aA = bq + 211320
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aA+w))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aA+j))))
	if uint32(br) < uint32(bs) {
		goto l
	}
	aD = af
	aE = j
	aF = 0
	aG = w
m:
	aH = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 + l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	q = aH
	r = aD
	J = aE
	K = aF
	u = aG
	d = q
	l = r
	I = J
	s = K
	t = u
d:
	if d != 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + -1
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L == bt {
		goto a
	}
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK + aJ
	a1 = L
	i = aK
o:
	bx = m.G1
	a2 = bx + 211320
	x = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+x))))
	a4 = I & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a4))))
	if uint32(a3) < uint32(by) {
		goto p
	}
	if x == a4 {
		O = l
		P = t
		goto e
	}
	bz = m.G1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+211320+t&255))))
	if uint32(bA) <= uint32(a3) {
		O = l
		P = t
		goto e
	}
	if 255 < uint32(i) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(i)
	O = i
	P = x
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = bB
	r = O
	u = P
	d = q
	l = r
	t = u
	goto d
l:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(aB)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(aC)
	aD = aB
	aE = w
	aF = aC
	aG = j
	goto m
q:
	if uint32(l2) <= uint32(v) {
		goto r
	}
	bJ = m.G1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+211320+S))))
	bK = m.G2
	if uint32(a8) <= 250 {
		goto s
	}
	ba = bK + 320
	bb = a8
t:
	Fn3523(m, b+32, l1, l2)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+41))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = b2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	T = S
	U = ba
	V = G
	W = H
	X = bR
	Y = bb
	Z = s
	goto b
u:
	bG = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bG)
	Q = m.G1
	R = 8
	bH = m.G0
	e = bH - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 475794
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 527292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + R
	a7 = m.G2
	be = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(a7+28)<<(uint(be)%64) | base.I64_extend_i32_u(e+R)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(a7+R)<<(uint(be)%64) | base.I64_extend_i32_u(e)
	bI = m.G1
	Fn217(m, bI+3518, e+16, Q+527324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(s)
	if 255 < uint32(i) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(i)
	bF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = bF
	r = s
	J = x
	K = i
	u = I
	d = q
	l = r
	I = J
	s = K
	t = u
	goto d
a:
	a5 = 255
	v = s & a5
	if v != l&a5 {
		goto q
	}
	bC = m.G1
	bD = m.G0
	o = bD - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + 63
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 62
	bE = m.G1
	a6 = bE + 518500
	Fn781(m, 1, o+8, a6, o+12, a6, 0, o, bC+527276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = b + 32
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(n) {
		goto v
	}
	if n != 0 {
		goto w
	}
x:
	aW = d
	aX = 0
y:
	aY = aW
	aZ = aX
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a0 == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = a0
	i = bw
	goto o
w:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = n + -1
	N = aS - aR
	if uint32(aT) < uint32(N) {
		goto A
	}
	aU = aS
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if uint32(N) <= uint32(aT) {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv + n
C:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	aW = N
	aX = aV
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + (d ^ -1)
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = aL + d
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = aN - aL
	if uint32(d) < uint32(aO) {
		goto D
	}
	aP = aN
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if uint32(aO) <= uint32(d) {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = bu + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ + 1
	aY = aQ
	aZ = aM
	goto z
D:
	aP = aM + 1
	goto E
A:
	aU = aR + n
	goto B
s:
	y = l & 255
	if uint32(l2) <= uint32(y) {
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	bQ = m.G2
	ba = bQ + 321
	bb = S<<16 | bP<<24 | y<<8 | v
	goto t
r:
	bL = m.G1
	bM = m.G0
	a9 = 32
	g = bM - a9
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	bN = m.G2
	bf = base.I64_extend_i32_u(bN+a9) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bf | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf | base.I64_extend_i32_u(g+12)
	bO = m.G1
	Fn217(m, bO+1375, g+16, bL+526748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, h, x, i, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, k, O, P, Q, R, S, f, l, n, T, U int32
	var V, W, o, X, Y, Z, aa, ab, ac, ad, ae, af, ag, j, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, p, q, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, c, aK int32
	var aL, r, aM, s, t, u, e, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, g int32
	var aY, aZ, a0, a1 int64
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 8
	w = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, w+209122, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if y != 0 {
		c = 1
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if z&128 != 0 {
		goto e
	}
	A = m.G1
	B = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, A+75093, 3)
	a = m.M
	if B != 0 {
		c = 1
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+209131, 3)
	a = m.M
	if G != 0 {
		c = 1
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+209296, 2)
	a = m.M
	if L != 0 {
		c = 1
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, N+(O+-1)&-8+8, l1)
	a = m.M
	if Q == 0 {
		goto c
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	aK = m.G2
	aL = m.G1
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
	aM = Fn302(m, b+8, aL+209141, 14, b+4, aK+112)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	u = s | t
	if s != r {
		g = u
		goto b
	}
	if t&1 != 0 {
		g = u
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if aN&128 != 0 {
		goto f
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, aP, aO+75274, 2)
	a = m.M
	g = aS
b:
	m.G0 = b + 48
	return g & 1
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if af&128 != 0 {
		goto g
	}
	ag = m.G1
	j = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+208540, 2)
	a = m.M
	if ak != 0 {
		c = j
		goto a
	}
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+209134, 7)
	a = m.M
	if ap != 0 {
		c = j
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, aq+209296, 2)
	a = m.M
	if au != 0 {
		c = j
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if av != 0 {
		goto h
	}
	aw = m.G1
	ax = Fn436(m, l1, aw+85884, 5)
	a = m.M
	c = ax
	goto a
e:
	R = m.G1
	S = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, R+75096, 3)
	a = m.M
	if S != 0 {
		c = 1
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 521756
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	n = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	T = Fn838(m, n, l+209131, 3)
	a = m.M
	if T != 0 {
		c = f
		goto a
	}
	U = m.G1
	V = Fn838(m, b+16, U+209296, 2)
	a = m.M
	if V != 0 {
		c = f
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, W+(X+-1)&-8+8, b+32)
	a = m.M
	if Z != 0 {
		c = f
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, aa+75099, 2)
	a = m.M
	if ae != 0 {
		c = 1
		goto a
	}
	goto c
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 521756
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	q = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aA = Fn838(m, q, p+209134, 7)
	a = m.M
	if aA != 0 {
		c = d
		goto a
	}
	aB = m.G1
	aC = Fn838(m, b+16, aB+209296, 2)
	a = m.M
	if aC != 0 {
		c = d
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aD != 1 {
		goto i
	}
	aE = m.G1
	aF = Fn436(m, b+32, aE+85889, 4)
	a = m.M
	if aF == 0 {
		goto d
	}
	c = d
	goto a
h:
	ay = m.G1
	az = Fn436(m, l1, ay+85889, 4)
	a = m.M
	c = az
	goto a
d:
	aI = m.G1
	aJ = Fn838(m, b+16, aI+75099, 2)
	a = m.M
	c = aJ
	goto a
i:
	aG = m.G1
	aH = Fn436(m, b+32, aG+85884, 5)
	a = m.M
	if aH != 0 {
		c = d
		goto a
	}
	goto d
f:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, aU, aT+208578, 1)
	a = m.M
	g = aX
	goto b
}
func Fn3334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, aV, aW, G, aX, aY, aZ, a0, a1, H, I, a2, a3, a4, w int32
	var J, K, a5, L, N, a6, O, P, Q, a7, a8, a9, R, ba, x, S int32
	var bb, c, T, U, bc, V, bd, be, bf, e, f, bg, W, X, bh, bi int32
	var j, bj, Y, y, Z, s, k, l, bk, aa, bl, t, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, g, bm, ak, al, bn, bo, n, bp, am, z, an int32
	var u, o, p, bq, ao, br, v, ap, aq, ar, as, at, au, av, aw, ax int32
	var bs, bt, bu, bv, bw, A, ay, bx, d, az, aA, by, bz, bA, aB, bB int32
	var B, q, aC, r, bC, aD, aE, aF, C, D, aG, aH, aI, aJ, aK, aL int32
	var aM, i, aN, bD, h, bE int32
	var aO, E, aP, bF, aQ, F, aR, bG, aS, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, aT int64
	aU = m.G0
	b = aU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if aV == -1 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aW != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+304))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+308))
	if aX != aY {
		goto c
	}
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+600))
	if aZ == -1 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Fn3346(m, b+64, l1+1380, l2+600, l3, a0, a1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 2 {
		goto i
	}
	aB = H
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B = aB
	q = bB
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	aC = 1
	if B == aC {
		goto l
	}
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 112
	return
m:
	bz = m.G1
	bA = m.G1
	Fn217(m, bA+203491, 51, bz+528776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw
	A = m.G1
	ay = 16
	bx = m.G0
	d = bx - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 475794
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A + 528952
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + ay
	az = m.G2
	aT = 32
	aA = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(az+28)<<(uint(aT)%64) | base.I64_extend_i32_u(d+aA)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(az+aA)<<(uint(aT)%64) | base.I64_extend_i32_u(d)
	by = m.G1
	Fn217(m, by+3518, d+ay, A+530696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bu = m.G1
	bv = m.G1
	Fn296(m, bv+76155, 43, bu+530680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+1352))
	if I == 2 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if a2 != 1 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if 128 < uint32(a3) {
		goto b
	}
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+1356))
	if I&1 != 0 {
		goto o
	}
	w = 2097152
p:
	J = int32(uint32(w)>>5) + base.B2i32(w&24 != 0)
	if 134217728 <= uint32(J) {
		goto q
	}
	K = J << 5
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+1376))
	L = *(*int32)(unsafe.Add(a, uint32(a5)+336))
	if L == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	O = N - a6
	if uint32(N) < uint32(O) {
		goto s
	}
	P = O
t:
	Q = base.I32_div_u_s(K, L)
	if uint32(Q-base.B2i32(Q != 0)) < uint32(P) {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+724))
	if a9 != -1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+748)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l2)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+724)) = 17179869184
u:
	Fn3347(m, b+64, l1+1352, l2+724, l3, a8, a7)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R != 2 {
		aB = R
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	x = m.G1
	S = 16
	bb = m.G0
	c = bb - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 475794
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 528952
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + S
	T = m.G2
	aO = 32
	U = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(T+28)<<(uint(aO)%64) | base.I64_extend_i32_u(c+U)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(T+U)<<(uint(aO)%64) | base.I64_extend_i32_u(c)
	bc = m.G1
	Fn217(m, bc+3518, c+S, x+528968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = l1 + 1328
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+616))
	if bf != -1 {
		goto v
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	aP = 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17179869184
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+336))
	Fn3256(m, e, bg)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)+324))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if X != 0 {
		goto w
	}
	j = 0
x:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	bj = *(*int32)(unsafe.Add(a, uint32(f)+348))
	Y = bj << 1
	if uint32(Y) < uint32(j) {
		goto y
	}
	y = Y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = y
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(f)+336)))
	aQ = bF * base.I64_extend_i32_u(j)
	if base.I32_wrap_i64(int64(uint64(aQ)>>32)) != 0 {
		goto d
	}
	Z = base.I32_wrap_i64(aQ)
	s = Z + y
	if uint32(s) < uint32(Z) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if uint32(s) <= uint32(k) {
		ai = s
		goto A
	}
	l = s - k
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(l) <= uint32(bk-k) {
		t = k
		goto B
	}
	aa = 4
	Fn3153(m, b+44, k, l, aa, aa)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	t = bl
B:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ac = 2
	ad = ab + t<<(uint(ac)%32)
	if uint32(l) < uint32(ac) {
		ag = t
		ah = ad
		goto C
	}
	ae = l<<2 + -4
	if ae == 0 {
		goto D
	}
	base.MemoryFill(m, ad, int32(0), ae)
D:
	af = t + l
	ag = af + -1
	ah = ab + af<<2 + -4
C:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ai
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	aR = 4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 17179869184
	g = b + 64
	bm = *(*int32)(unsafe.Add(a, uint32(f)+336))
	Fn3256(m, g, bm)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)+324))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if al != 0 {
		goto E
	}
	n = 0
F:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = n
	bp = *(*int32)(unsafe.Add(a, uint32(f)+348))
	am = bp << 1
	if uint32(am) < uint32(n) {
		goto G
	}
	z = am
H:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = z
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(f)+336)))
	aS = bG * base.I64_extend_i32_u(n)
	if base.I32_wrap_i64(int64(uint64(aS)>>32)) != 0 {
		goto e
	}
	an = base.I32_wrap_i64(aS)
	u = an + z
	if uint32(u) < uint32(an) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if uint32(u) <= uint32(o) {
		aw = u
		goto I
	}
	p = u - o
	bq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(p) <= uint32(bq-o) {
		v = o
		goto J
	}
	ao = 4
	Fn3153(m, b+92, o, p, ao, ao)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(g)+36))
	v = br
J:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aq = 2
	ar = ap + v<<(uint(aq)%32)
	if uint32(p) < uint32(aq) {
		au = v
		av = ar
		goto K
	}
	as = p<<2 + -4
	if as == 0 {
		goto L
	}
	base.MemoryFill(m, ar, int32(0), as)
L:
	at = v + p
	au = at + -1
	av = ap + at<<2 + -4
K:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = au + 1
I:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(l2)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+616)) = 17179869184
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+628)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+636)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+644)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+652)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+660)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+668)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+676)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+684)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+692)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+700)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l2)+708)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l2)+716)) = bS
v:
	Fn3348(m, b+8, V, l2+616, l3, be, bd)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = bt
	q = bs
	goto k
q:
	K = -1
	goto r
o:
	w = a4 << 3
	goto p
s:
	P = 0
	goto t
w:
	bh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+X<<3+-4)))
	j = bi
	goto x
y:
	y = j
	goto z
d:
	aj = m.G1
	Fn191(m, aj+208156, 34, aj+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+al<<3+-4)))
	n = bo
	goto F
G:
	z = n
	goto H
e:
	ax = m.G1
	Fn191(m, ax+208156, 34, ax+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aN = m.G1
	bD = m.G0
	h = bD - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aN + 206488
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aN + 527360
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2771(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if aD == 1 {
		C = aC
		D = r
		goto f
	}
	if uint32(q) < uint32(aD) {
		goto N
	}
	i = 0
	goto a
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(aG) <= uint32(D) {
		i = r
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+D<<2)))
	if aI == 0 {
		i = r
		goto a
	}
	if uint32(aG) <= uint32(C) {
		i = r
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+C<<2)))
	if aJ == 0 {
		i = r
		goto a
	}
	aK = -1
	aL = aI + aK
	aM = aJ + aK
	if uint32(aM) < uint32(aL) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aL
	i = 1
	goto a
N:
	aE = 1
	aF = q << (uint(aE) % 32)
	C = aF | aE
	D = aF
	goto f
}
func Fn3380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, d, x, i, y, j, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, l, P, Q, R, S, T, g, n, o, U int32
	var V, W, X, p, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, k, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, e, q, r, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, c int32
	var aL, aM, s, aN, t, u, v, f, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, h int32
	var aZ, a0, a1, a2 int64
	w = m.G0
	b = w - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + 8
	x = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, x+209122, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if z != 0 {
		c = 1
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if A&128 != 0 {
		goto e
	}
	B = m.G1
	C = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, B+75093, 3)
	a = m.M
	if C != 0 {
		c = 1
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+209131, 3)
	a = m.M
	if H != 0 {
		c = 1
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+209296, 2)
	a = m.M
	if N != 0 {
		c = 1
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, O+(P+-1)&-8+8, l1)
	a = m.M
	if R == 0 {
		goto c
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	aL = m.G2
	aM = m.G1
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(s)
	aN = Fn302(m, b+8, aM+209141, 14, b+4, aL+112)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	v = t | u
	if t != s {
		h = v
		goto b
	}
	if u&1 != 0 {
		h = v
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if aO&128 != 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, aP+75274, 2)
	a = m.M
	h = aT
b:
	m.G0 = b + 48
	return h & 1
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ag&128 != 0 {
		goto g
	}
	ah = m.G1
	k = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+208540, 2)
	a = m.M
	if al != 0 {
		c = k
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+209134, 7)
	a = m.M
	if aq != 0 {
		c = k
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, ar+209296, 2)
	a = m.M
	if av != 0 {
		c = k
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aw != 0 {
		goto h
	}
	ax = m.G1
	ay = Fn436(m, l1, ax+85884, 5)
	a = m.M
	c = ay
	goto a
e:
	S = m.G1
	T = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, S+75096, 3)
	a = m.M
	if T != 0 {
		c = 1
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 521756
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	U = Fn838(m, o, n+209131, 3)
	a = m.M
	if U != 0 {
		c = g
		goto a
	}
	V = m.G1
	W = Fn838(m, b+16, V+209296, 2)
	a = m.M
	if W != 0 {
		c = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, X+(Y+-1)&-8+8, b+32)
	a = m.M
	if aa != 0 {
		c = g
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+75099, 2)
	a = m.M
	if af != 0 {
		c = 1
		goto a
	}
	goto c
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 521756
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	r = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	aB = Fn838(m, r, q+209134, 7)
	a = m.M
	if aB != 0 {
		c = e
		goto a
	}
	aC = m.G1
	aD = Fn838(m, b+16, aC+209296, 2)
	a = m.M
	if aD != 0 {
		c = e
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aE != 1 {
		goto i
	}
	aF = m.G1
	aG = Fn436(m, b+32, aF+85889, 4)
	a = m.M
	if aG == 0 {
		goto d
	}
	c = e
	goto a
h:
	az = m.G1
	aA = Fn436(m, l1, az+85889, 4)
	a = m.M
	c = aA
	goto a
d:
	aJ = m.G1
	aK = Fn838(m, b+16, aJ+75099, 2)
	a = m.M
	c = aK
	goto a
i:
	aH = m.G1
	aI = Fn436(m, b+32, aH+85884, 5)
	a = m.M
	if aI != 0 {
		c = e
		goto a
	}
	goto d
f:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+208578, 1)
	a = m.M
	h = aY
	goto b
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, L, N, O, r, j, P, Q, s, R, c, S, T int32
	var U, k, l, n, t, u, V, W, v, X, Y, Z, aa, ab, ac, w int32
	var o, ad, ae, af, ag, p, ah, q, ai, i, x, aj, ak, y, al, h int32
	var am, z, an, A, ao, ap, B, aq, ar, as, C, at, d, au, av, aw int32
	var D, E, F, ax, e, ay, f, g int32
	var az, aA, aB, G, aC, aD, H int64
	I = m.G0
	b = I - 96
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	K = *(*int32)(unsafe.Add(a, uint32(J)+324))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if uint32(L<<1) < uint32(l5) {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if N == 1 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az^2|aA == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if O == 2 {
		goto i
	}
	Fn3332(m, b+56, l1, l2+216, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r != 2 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(P) < 2 {
		goto k
	}
	Q = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(Q+369)<<32 | base.I64_extend_i32_u(b+84)
	s = m.G1
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 3000
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s + 533916
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 96
	return
c:
	f = 0
	g = l3
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	D = m.G2
	E = 32
	H = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(D+E)<<(uint(H)%64) | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(D+358)<<(uint(H)%64) | base.I64_extend_i32_u(b+40)
	F = m.G1
	ax = m.G0
	e = ax - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F + 1606
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F + 526604
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3340(m, b+8, l1, l2, l3, l4, l5)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = aw
	g = av
	goto a
m:
	as = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(as+369)<<32 | base.I64_extend_i32_u(b+88)
	C = m.G1
	at = m.G0
	d = at - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + 3000
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + 533916
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aq = m.G1
	ar = m.G1
	Fn296(m, ar+76155, 43, aq+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = m.G1
	Fn217(m, B+211140, 81, B+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = m.G1
	ap = m.G1
	Fn296(m, ap+76155, 43, ao+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = m.G1
	Fn217(m, A+211140, 81, A+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if V == -1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if W != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	X = *(*int32)(unsafe.Add(a, uint32(v)+304))
	Y = *(*int32)(unsafe.Add(a, uint32(v)+308))
	if X != Y {
		goto e
	}
p:
	Fn3340(m, b+32, l1, l2, l3, l4, l5)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = aa
	g = Z
	goto a
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U == 0 {
		goto c
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = l << (uint(k) % 32)
	t = n | k
	G = *(*int64)(unsafe.Add(a, uint32(b)+44))
	if uint32(l5) <= uint32(n) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l4+n<<2))) = base.I32_wrap_i64(G) + 1
q:
	if uint32(l5) <= uint32(t) {
		f = k
		g = l
		goto a
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l4+t<<2))) = base.I32_wrap_i64(int64(uint64(G)>>32)) + u
	f = u
	g = l
	goto a
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	goto b
k:
	m.Env.Free(m, j)
	a = m.M
	Fn3334(m, b+40, l1, l2, l3)
	a = m.M
	goto b
h:
	Fn3334(m, b+40, l1, l2, l3)
	a = m.M
	goto b
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ab == 1 {
		goto o
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC^2|aD == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ac == 2 {
		goto n
	}
	Fn3332(m, b+56, l1, l2+216, l3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w != 2 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 2 <= uint32(ad) {
		goto m
	}
	m.Env.Free(m, o)
	a = m.M
	Fn3340(m, b+16, l1, l2, l3, l4, l5)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = af
	g = ae
	goto a
r:
	if w == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if uint32(i+1) < uint32(p) {
		goto d
	}
	if uint32(q) < uint32(i) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Fn3340(m, b+24, l1, l2, b+56, l4, l5)
	a = m.M
	x = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aj == x {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
		f = x
		g = ak
		goto a
	}
	y = m.G1
	al = m.G0
	h = al - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 209061
	am = m.G2
	z = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(am+z)<<32 | base.I64_extend_i32_u(h)
	an = m.G1
	Fn217(m, an+3861, h+z, y+533300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, v, i, w, j, x, y, k, z, A, B, C, D, E, F int32
	var G, H, I, J, K, c, l, L, N, O, g, n, o, P, Q, R int32
	var d, p, S, T, U, V, W, X, e, Y, Z, q, aa, r, s, t int32
	var f, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h int32
	var am, an int64
	u = m.G0
	b = u - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 1712
	v = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, v+209942, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if x != 0 {
		e = 1
	} else {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if y&128 != 0 {
			N = m.G1
			O = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, N+75096, 3)
			a = m.M
			if O != 0 {
				e = 1
			} else {
				am = *(*int64)(unsafe.Add(a, uint32(l1)))
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(g)
				*(*int64)(unsafe.Add(a, uint32(b)+20)) = am
				n = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = n + 521756
				an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+44)) = an
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
				o = b + 20
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
				P = Fn838(m, o, n+209080, 4)
				a = m.M
				if P != 0 {
					e = g
				} else {
					Q = m.G1
					R = Fn838(m, b+20, Q+209296, 2)
					a = m.M
					if R != 0 {
						e = g
					} else {
						d = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+124)) = d + 533828
						*(*int32)(unsafe.Add(a, uint32(b)+116)) = d + 533812
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + 533796
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = d + 533780
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = d + 533764
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = d + 533748
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 533580
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = d + 533732
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + 533716
						*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0 + 1380
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 1352
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 1328
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 1704
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 1700
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 1312
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 1696
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 1708
						*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 52
						p = 9
						S = Fn945(m, b+36, d+209915, 4, d+533844, p, b+56, p)
						a = m.M
						if S != 0 {
							e = g
						} else {
							T = m.G1
							U = *(*int32)(unsafe.Add(a, uint32(b)+36))
							V = *(*int32)(unsafe.Add(a, uint32(b)+40))
							W = *(*int32)(unsafe.Add(a, uint32(V)+12))
							X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+75099, 2)
							a = m.M
							e = X
						}
					}
				}
			}
		} else {
			k = 1
			z = m.G1
			A = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, z+75093, 3)
			a = m.M
			if A != 0 {
				e = k
			} else {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(l1)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+209080, 4)
				a = m.M
				if F != 0 {
					e = k
				} else {
					G = m.G1
					H = *(*int32)(unsafe.Add(a, uint32(l1)))
					I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					J = *(*int32)(unsafe.Add(a, uint32(I)+12))
					K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+209296, 2)
					a = m.M
					if K != 0 {
						e = k
					} else {
						c = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+124)) = c + 533828
						*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 533812
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = c + 533796
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = c + 533780
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = c + 533764
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = c + 533748
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = c + 533580
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = c + 533732
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = c + 533716
						*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0 + 1380
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 1352
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 1328
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 1704
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 1700
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 1312
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 1696
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 1708
						*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 36
						l = 9
						L = Fn945(m, l1, c+209915, 4, c+533844, l, b+56, l)
						a = m.M
						e = L
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(e)
	Y = m.G2
	Z = m.G1
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(q)
	aa = Fn302(m, b+12, Z+209131, 3, b+8, Y+392)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	t = r | s
	if r != q {
		h = t
	} else {
		if s&1 != 0 {
			h = t
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(aa)))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
			if ab&128 != 0 {
				ah = m.G1
				ai = *(*int32)(unsafe.Add(a, uint32(f)))
				aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
				ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
				al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+208578, 1)
				a = m.M
				h = al
			} else {
				ac = m.G1
				ad = *(*int32)(unsafe.Add(a, uint32(f)))
				ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
				af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
				ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+75274, 2)
				a = m.M
				h = ag
			}
		}
	}
	m.G0 = b + 128
	return h & 1
}
func Fn3591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, i, D, j, E, l, F, k, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, n, T, U, V, W, X, Y, Z, o, p int32
	var q, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, d int32
	var r, s, an, ao, ap, t, aq, ar, as, at, u, v, f, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, c, w, aK int32
	var aL, x, aM, y, z, A, g, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, h int32
	var aY, aZ int64
	B = m.G0
	b = B - 64
	m.G0 = b
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, C+209792, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if E != 0 {
		w = 1
		goto e
	}
	l = l0 + 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if F&128 != 0 {
		goto f
	}
	k = 1
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, G+75093, 3)
	a = m.M
	if H != 0 {
		c = k
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+209131, 3)
	a = m.M
	if N != 0 {
		c = k
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, O+209296, 2)
	a = m.M
	if S != 0 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, n+208908, 11)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	Y = m.G2
	Z = Fn302(m, b+36, n+208919, 2, b+20, Y+393)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	q = o | p
	if o != 1 {
		c = q
		goto a
	}
	if p&1 != 0 {
		c = q
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if aa&128 != 0 {
		goto g
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+75274, 2)
	a = m.M
	c = af
a:
	w = c & 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(w)
	aK = m.G2
	aL = m.G1
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(x)
	aM = Fn302(m, b+12, aL+209795, 10, b+8, aK+406)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	A = y | z
	if y != x {
		h = A
		goto b
	}
	if z&1 != 0 {
		h = A
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if aN&128 != 0 {
		goto h
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, aP, aO+75274, 2)
	a = m.M
	h = aS
b:
	m.G0 = b + 64
	return h & 1
f:
	al = m.G1
	am = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, al+75096, 3)
	a = m.M
	if am != 0 {
		c = 1
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aY
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r + 521756
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
	s = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	an = Fn838(m, s, r+209131, 3)
	a = m.M
	if an != 0 {
		c = d
		goto a
	}
	ao = m.G1
	ap = Fn838(m, b+20, ao+209296, 2)
	a = m.M
	if ap != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	t = m.G1
	aq = Fn838(m, b+20, t+208908, 11)
	a = m.M
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aq)
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 36
	at = Fn302(m, b+56, t+208919, 2, b+52, as+393)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if v != 1 {
		goto d
	}
	if u&1 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if au&128 != 0 {
		goto i
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, av+75274, 2)
	a = m.M
	if az == 0 {
		goto c
	}
	c = d
	goto a
g:
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, ag+208578, 1)
	a = m.M
	c = ak
	goto a
c:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, aF+75099, 2)
	a = m.M
	c = aJ
	goto a
i:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA+208578, 1)
	a = m.M
	if aE != 0 {
		c = d
		goto a
	}
	goto c
d:
	if v != 0 {
		c = d
		goto a
	}
	if u&1 != 0 {
		c = d
		goto a
	}
	goto c
h:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, aU, aT+208578, 1)
	a = m.M
	h = aX
	goto b
}
func Fn3637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, i, E, j, F, G, k, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, l, U, n, V, W, X, Y, Z, aa, o, p int32
	var q, e, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, d int32
	var r, s, ao, ap, aq, t, u, ar, as, at, au, v, w, f, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, c, x int32
	var aL, aM, y, aN, z, A, B, g, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, h int32
	var aZ, a0 int64
	C = m.G0
	b = C - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 72
	D = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, D+209792, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if F != 0 {
		x = 1
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if G&128 != 0 {
		goto f
	}
	k = 1
	H = m.G1
	I = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, H+75093, 3)
	a = m.M
	if I != 0 {
		c = k
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+209131, 3)
	a = m.M
	if O != 0 {
		c = k
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, P+209296, 2)
	a = m.M
	if T != 0 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 6
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, l+208952, n)
	a = m.M
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	Z = m.G2
	aa = Fn302(m, b+36, l+208958, n, b+20, Z+399)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	q = o | p
	if o != 1 {
		c = q
		goto a
	}
	if p&1 != 0 {
		c = q
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ab&128 != 0 {
		goto g
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac+75274, 2)
	a = m.M
	c = ag
a:
	x = c & 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(x)
	aL = m.G2
	aM = m.G1
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(y)
	aN = Fn302(m, b+12, aM+209795, 10, b+8, aL+406)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	B = z | A
	if z != y {
		h = B
		goto b
	}
	if A&1 != 0 {
		h = B
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if aO&128 != 0 {
		goto h
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, aP+75274, 2)
	a = m.M
	h = aT
b:
	m.G0 = b + 64
	return h & 1
f:
	am = m.G1
	an = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, am+75096, 3)
	a = m.M
	if an != 0 {
		c = 1
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aZ
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r + 521756
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
	s = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	ao = Fn838(m, s, r+209131, 3)
	a = m.M
	if ao != 0 {
		c = d
		goto a
	}
	ap = m.G1
	aq = Fn838(m, b+20, ap+209296, 2)
	a = m.M
	if aq != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	t = m.G1
	u = 6
	ar = Fn838(m, b+20, t+208952, u)
	a = m.M
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ar)
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 36
	au = Fn302(m, b+56, t+208958, u, b+52, at+399)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if w != 1 {
		goto d
	}
	if v&1 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if av&128 != 0 {
		goto i
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+75274, 2)
	a = m.M
	if aA == 0 {
		goto c
	}
	c = d
	goto a
g:
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+208578, 1)
	a = m.M
	c = al
	goto a
c:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG+75099, 2)
	a = m.M
	c = aK
	goto a
i:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, aB+208578, 1)
	a = m.M
	if aF != 0 {
		c = d
		goto a
	}
	goto c
d:
	if w != 0 {
		c = d
		goto a
	}
	if v&1 != 0 {
		c = d
		goto a
	}
	goto c
h:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aV, aU+208578, 1)
	a = m.M
	h = aY
	goto b
}
func Fn3785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, b, ak, k, p, x, al, e, am, s, q, an, H, y, ao, I int32
	var ap, J, aq, r, ar, as, K, at, au, c, av, aw, ax, t, ay, d int32
	var az, L, N, aA, i, O, P, aB, f, aC, Q, aD, g, aE, aF, l int32
	var R, n, S, z, aG, T, aH, aI, U, V, A, W, B, h, C, aJ int32
	var aK, aL, aM, X, aN, D, Y, u, aO, aP, aQ, v, aR, j, E, Z int32
	var aS, aa, F, aT, aU, aV, aW, aX, aY, ab, ac, ad, ae, G, af, aZ int32
	var a0, ag, ah, a1, o, a2, ai, a3, a4, w, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI int64
	aj = m.G0
	b = aj - 336
	m.G0 = b
	ak = m.G0
	k = ak - 16
	m.G0 = k
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(al)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	if e == 0 {
		goto b
	}
	if uint32(e) < uint32(p) {
		goto j
	}
	if e == p {
		goto b
	}
k:
	ar = m.G1
	Fn258(m, x, p, e, p, ar+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	if r != 93 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch as {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ax
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	t = 1114119
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	bo = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = br
	ay = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	bs = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn3800(m, b+96, d, b+8)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if az != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	L = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if L == 0 {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = N
	aA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	i = aA + N*152
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	switch O + 3 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	aF = *(*int32)(unsafe.Add(a, uint32(i)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aF
	by = *(*int64)(unsafe.Add(a, uint32(i)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(i)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(i)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(i)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	base.MemoryCopy(m, b+224, i+4, int32(112))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == n {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+88))
	z = *(*int32)(unsafe.Add(a, uint32(l)+84))
	aG = Fn3196(m, l1)
	a = m.M
	if aG != 10 {
		goto r
	}
	if z == -1 {
		goto s
	}
	T = 1
	U = T
	V = z + T
t:
	A = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(A) {
		goto u
	}
	B = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = V
	h = B + R
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto d
	}
	if uint32(h) < uint32(n) {
		goto v
	}
	if h == n {
		goto d
	}
w:
	aL = m.G1
	Fn258(m, C, n, h, n, aL+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if e == p {
		goto x
	}
	s = x + e
	q = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if q <= -1 {
		goto y
	}
	r = q & 255
e:
	m.G0 = k + 16
	goto l
j:
	am = int32(*(*int8)(unsafe.Add(a, uint32(x+e))))
	if am < -64 {
		goto k
	}
	goto b
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	r = I<<6 | aq&63 | y<<18&1835008
	goto e
x:
	ap = m.G2
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(ap+32)<<32 | base.I64_extend_i32_u(k+4)
	J = m.G1
	Fn217(m, J+1099, k+8, J+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	H = an & 63
	y = q & 31
	if !(4294967263 < uint32(q)) {
		r = y<<6 | H
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	I = H<<6 | ao&63
	if 4294967280 <= uint32(q) {
		goto z
	}
	r = I | y<<12
	goto e
A:
	Fn2746(m, 116, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a3 = m.G1
	a4 = m.G0
	w = a4 - 16
	m.G0 = w
	a5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(a5+68)<<32 | base.I64_extend_i32_u(w+15)
	a6 = m.G1
	Fn217(m, a6+3861, w, a3+535228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = m.G1
	ah = 0
	a1 = m.G0
	o = a1 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag + 211228
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 96
	a2 = m.G1
	ai = a2 + 534316
	Fn781(m, ah, o+8, ai, o+12, ai, ah, o, ag+535244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = av
	be = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.Free(m, c)
	a = m.M
	t = aw
	goto c
n:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	K = 1114112
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at == 0 {
		t = K
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.Env.Free(m, au)
	a = m.M
	t = K
	goto c
q:
	Q = m.G1
	aD = m.G0
	g = aD - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q + 211270
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q + 535212
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = m.G1
	aB = m.G0
	f = aB - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 77
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P + 211232
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P + 535196
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aM
	bC = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	X = b + 220
	Fn3768(m, X)
	a = m.M
	base.MemoryCopy(m, X, b+96, int32(88))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aN == 0 {
		goto C
	}
	D = m.Env.Malloc(m, int32(116))
	a = m.M
	if D == 0 {
		goto A
	}
	Y = b + 320
	base.MemoryCopy(m, D, b+220, int32(116))
	u = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if u != 0 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aO
	bD = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = bD
D:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aP
	bE = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if u != aQ {
		goto i
	}
	v = b + 184
	aR = m.G0
	j = aR - 16
	m.G0 = j
	E = 4
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aa = Z << 1
	if uint32(E) < uint32(aa) {
		goto E
	}
	F = E
F:
	Fn3691(m, j+E, Z, aS, F, 4, 88)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aT != 1 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, aU, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto B
s:
	aI = m.G1
	Fn247(m, aI+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if S != -1 {
		U = S + 1
		V = z
		goto t
	}
	aH = m.G1
	Fn247(m, aH+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if !(2048 <= uint32(A)) {
		B = 2
		goto h
	}
	if uint32(A) < 65536 {
		goto H
	}
	W = 4
I:
	B = W
	goto h
H:
	W = 3
	goto I
d:
	if h == n {
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(C+h))))
	if -1 < aK {
		goto a
	}
	goto a
v:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(C+h))))
	if aJ < -64 {
		goto w
	}
	goto d
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a0 + 1
	m.G0 = b + 336
	return
C:
	base.MemoryCopy(m, l0, b+220, int32(116))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ad == 0 {
		goto J
	}
	ae = ad
	G = ac
K:
	Fn3767(m, G)
	a = m.M
	af = ae + -1
	if af != 0 {
		ae = af
		G = G + 88
		goto K
	}
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aZ == 0 {
		goto f
	}
	m.Env.Free(m, ac)
	a = m.M
	goto f
i:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bH
	aX = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	aY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ab = aY + u*88
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1114118
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u + 1
	bI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bI
	goto f
E:
	F = aa
	goto F
G:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aW
	m.G0 = j + 16
	goto i
}
func Fn3915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var Y, Z, aa, g, r, c, d, b, l, ab, ac, ad, s, C, ae, af int32
	var D, ag, E, F, ah, h, t, G, H, ai, I, J, u, v, aj, ak int32
	var al, am, an, w, x, K, L, ao, q, p, i, ap, N, aq, ar, O int32
	var as, at, j, au, av, y, aw, P, ax, ay, az, z, Q, A, n, aA int32
	var aB, aC, aD, k, R, aE, aF, aG, aH, aI, aJ, aK, aL, S, e, aM int32
	var aN, T, aO, o, B, U, V, aP, f, aQ, W, aR int32
	var aS, aT, aU, aV, X int64
	Y = l8
	Z = l9
	aa = m.G0
	g = aa - 16
	m.G0 = g
	r = l3 + 1
	if l10 == r {
		goto l
	}
	if l10 != l3+3 {
		k = l10
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l10) < uint32(l3) {
		goto b
	}
	if uint32(c) < uint32(l10) {
		goto b
	}
	if l3 == c {
		goto g
	}
	if l3 != 0 {
		goto m
	}
n:
	if c == l10 {
		goto g
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(d+l10))))
	if at <= -65 {
		goto b
	}
g:
	if l10-l3 != 3 {
		k = l10
		goto a
	}
	j = d + l3
	au = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if (au^12090|(av^46))&65535 != 0 {
		k = l10
		goto a
	}
	if uint32(c) <= uint32(l10) {
		goto o
	}
	y = d + l10
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aw != 47 {
		goto p
	}
	P = l10 + 1
	if uint32(c) <= uint32(P) {
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+P))))
	if ax == 47 {
		A = l10
		n = c
		goto r
	}
q:
	if l3 == 0 {
		goto s
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if ay <= -65 {
		goto t
	}
s:
	az = 58
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(az)
	z = c - l10
	if z == 0 {
		goto u
	}
	base.MemoryCopy(m, d+r, y, z)
u:
	Q = r + z
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	A = l10 + -2
	n = Q
r:
	if l3 == 0 {
		goto c
	}
	if uint32(l3) < uint32(n) {
		goto v
	}
	if n == l3 {
		goto c
	}
w:
	aR = m.G1
	Fn2784(m, d, n, l3, n, aR+596328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	W = m.G1
	Fn217(m, W+476084, 159, W+596344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = m.G1
	aP = m.G0
	f = aP - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 91
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V + 475652
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V + 596312
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	T = 0
	aO = m.G0
	o = aO - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B + 476009
	U = B + 595848
	Fn781(m, T, o+8, U, o+12, U, T, o, B+596360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aK = m.G1
	aL = m.G0
	S = 32
	e = aL - S
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l10
	aM = m.G2
	X = base.I64_extend_i32_u(aM+S) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = X | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X | base.I64_extend_i32_u(e+12)
	aN = m.G1
	Fn217(m, aN+1375, e+16, aK+596296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn3930(m, g, l1, l2, l3, l11, l12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R != 2 {
		goto y
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, aG)
	a = m.M
h:
	m.G0 = g + 16
	return
c:
	if uint32(n-l3) < 3 {
		k = A
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if (aC^12090|(aD^47))&65535 == 0 {
		goto x
	}
	k = A
	goto a
v:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if aB < -64 {
		goto w
	}
	goto c
b:
	aA = m.G1
	Fn2784(m, d, c, l3, l10, aA+596280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = b - l10
	if uint32(s) < 2 {
		q = l10
		p = l
		i = b
		goto e
	}
	C = l + l10
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ae != 12079 {
		q = l10
		p = l
		i = b
		goto e
	}
	if l10 == 0 {
		goto i
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if -65 < af {
		goto i
	}
	D = m.G1
	Fn217(m, D+475856, 89, D+596392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G1
	Fn2784(m, l, b, l10, b, ad+596376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l+l10))))
	if -65 < ac {
		goto d
	}
	goto j
m:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d+l3))))
	if -65 < ab {
		goto n
	}
	goto b
l:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l10 == 0 {
		goto d
	}
	if uint32(l10) < uint32(b) {
		goto z
	}
	if b != l10 {
		goto j
	}
	goto d
e:
	if l3 == 0 {
		goto f
	}
	if uint32(l3) < uint32(i) {
		goto A
	}
	if i == l3 {
		goto f
	}
B:
	as = m.G1
	Fn2784(m, p, i, l3, i, as+596408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(ag-b) {
		w = l
		goto k
	}
	E = 2
	F = 1
	ah = m.G0
	h = ah - 16
	m.G0 = h
	t = E + b
	if uint32(E) <= uint32(t) {
		goto C
	}
	G = 0
	Fn257(m, G, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = w + l10
	if s == 0 {
		goto D
	}
	base.MemoryCopy(m, x+2, x, s)
D:
	K = 2
	L = b + K
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	ao = 11823
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ao)
	q = l10 + K
	p = w
	i = L
	goto e
E:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = an
	goto k
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 8
	J = H << 1
	if uint32(t) < uint32(J) {
		goto F
	}
	u = t
G:
	if uint32(u) < uint32(I) {
		goto H
	}
	v = u
I:
	Fn3910(m, h+4, H, ai, v, F, F)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj != 1 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, ak, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = J
	goto G
H:
	v = I
	goto I
J:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	m.G0 = h + 16
	goto E
f:
	if uint32(i-l3) < 3 {
		k = q
		goto a
	}
	N = p + l3
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	if (aq^12090|(ar^47))&65535 != 0 {
		k = q
		goto a
	}
	O = m.G1
	Fn217(m, O+476084, 159, O+596424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(p+l3))))
	if ap < -64 {
		goto B
	}
	goto f
y:
	aS = *(*int64)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aV
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aJ)
	goto h
}
