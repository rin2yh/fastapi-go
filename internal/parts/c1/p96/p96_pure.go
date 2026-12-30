//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p95"
	"unsafe"
)

func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[0])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[1]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1]))) = aF + 1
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
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aE, b, d, z, A, g, B, C, aF, v, w, D, E, F, aG int32
	var aH, h, G, H, I, J, K, L, N, O, P, Q, r, R, s, aI int32
	var aJ, aK, c, S, aL, x, aM, q, T, U, aN, aO, aP, V, e, f int32
	var aQ, W, aR, aS, X, aT, aU, aV, aW, Y, i, Z, aa, ab, ac, aX int32
	var ad, aY, ae, aZ, a0, af, t, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, a1, k, ar, y, n, o, as, at, p, au, av, aw, ax, ay int32
	var u, a2, a3, a4, az, aA, aB, aC, aD, l int32
	var a5 int64
	_, _ = aK, a4
	j = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == j {
		l = j
		goto b
	}
	z = 1
	if z < l2 {
		goto t
	}
	A = z
u:
	g = m.Env.PyTuple_FromArray(m, l1+4, A+-1)
	a = m.M
	if g != 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		l = j
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C == 0 {
		ay = j
		goto h
	}
	l = j
b:
	m.G0 = b + 80
	return l
a:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aD = m.G1
	Fn262(m, aD+71490, 77, aD+2556)
	a = m.M
	l = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+94797, b+32)
	a = m.M
	goto a
h:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = ay
	goto b
v:
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	if l2 == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
w:
	E = 1
	if l2 < E {
		goto y
	}
	F = E
z:
	aG = m.G1
	aH = Fn309(m, l3, l1+l2<<2, b+64, d, b+76, F, v, aG+74495, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH < 0 {
		goto A
	}
	if 0 < l2 {
		c = h
		goto e
	}
	G = (1 - l2) & 7
	if G == 0 {
		L = l2
		goto B
	}
	H = l2
	I = G
C:
	if h == 0 {
		goto k
	}
	J = H + 1
	K = I + -1
	if K != 0 {
		H = J
		I = K
		goto C
	}
	L = J
B:
	if uint32(l2+6) < 7 {
		c = h
		goto e
	}
	N = L + -1
D:
	if h == 0 {
		goto k
	}
	O = N + 8
	if O != 0 {
		N = O
		goto D
	}
	c = h
e:
	S = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aL, x, aM)
	a = m.M
	if q == 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		e = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	e = q
m:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	if W == 0 {
		goto F
	}
	aR = m.G1
	aS = m.Env.Py_EnterRecursiveCall(m, aR+12646)
	a = m.M
	if aS != 0 {
		goto d
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		i = X
		goto n
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT != 0 {
		goto d
	}
	aU = m.G1
	aV = m.G14
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+45831)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		k = c
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		k = c
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		k = c
		goto c
	}
	aq = f
G:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = a1
c:
	ar = m.G1
	Fn262(m, ar+71490, 93, ar+2556)
	a = m.M
	y = 0
	if k == y {
		p = y
		goto f
	}
	n = k
	o = y
g:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		p = o
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		p = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
f:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		l = p
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		l = p
		goto b
	}
	ay = p
	goto h
t:
	A = l2
	goto u
l:
	if l2 < 1 {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto e
y:
	F = l2
	goto z
A:
	if h == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+94797, b)
	a = m.M
	goto a
E:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto J
	}
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, U, aO)
	a = m.M
	if aP == 0 {
		k = c
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	V = Fn268(m, x)
	a = m.M
	if V == 0 {
		k = c
		goto c
	}
	e = V
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ae == 0 {
		goto K
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, i)
	a = m.M
	af = aZ
L:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if af < 0 {
		goto M
	}
	if 1073741823 < t {
		goto s
	}
	ag = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		n = c
		o = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	n = c
	o = aj
	goto g
F:
	Y = m.Env.PyObject_Call(m, e, g, f)
	a = m.M
	if Y == 0 {
		goto d
	}
	i = Y
	goto n
K:
	a0 = m.Env.PyObject_SetAttr(m, c, ad, i)
	a = m.M
	af = a0
	goto L
M:
	if 1073741823 < t {
		goto N
	}
	ak = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak == 0 {
		aq = i
		goto G
	}
N:
	al = m.G1
	Fn262(m, al+71490, 93, al+2556)
	a = m.M
	n = c
	o = 0
	goto g
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[8])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[9])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[7]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[8]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[8])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8]))) = aF + 1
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
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[11])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[12])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[13])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[11]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[12]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[12])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[12]))) = aF + 1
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
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[15])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[16])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[15]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[16]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[16])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16]))) = aF + 1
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
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[19])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[21])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[19]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[20]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[20])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[20])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[20]))) = aF + 1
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
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[23])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[24])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[24]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[24])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[23]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[24])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[24]))) = aF + 1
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
func Fn1084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ax, b, ay, s, t, C, az, aA, j, o, aB, aC, aD, p, D int32
	var d, aE, E, aF, F, aG, q, aH, aI, aJ, G, H, aK, f, u, I int32
	var J, aL, aM, e, K, v, L, N, O, aN, aO, aP, aQ, P, Q, R int32
	var S, T, aR, w, aS, l, U, V, aT, aU, aV, W, aW, X, aX, Y int32
	var aY, aZ, c, r, x, Z, y, a0, a1, k, aa, a2, a3, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, z, al, am, an, ao, g, ap, aq, ar int32
	var as, at, A, h, i, au, av, aw, n int32
	var a4 int64
	_, _ = aD, aJ
	B = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ay = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == B {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 9961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+94797, b)
	a = m.M
b:
	aw = m.G1
	Fn969(m, aw+9931, 168, aw+4316)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	u = 169
	if f == 0 {
		g = u
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
s:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto e
	}
	v = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		N = v
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto e
	}
	N = L
t:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if e == 0 {
		g = u
		goto a
	}
	aN = m.G12
	if e == aN {
		goto j
	}
	aO = m.G11
	if e == aO {
		goto j
	}
	aP = m.G5
	if e != aP {
		goto u
	}
j:
	aQ = m.G12
	Q = base.B2i32(e == aQ)
v:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if Q == 0 {
		goto w
	}
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aR, w, aS)
	a = m.M
	if l == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		h = d
		i = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	h = d
	i = l
c:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		n = i
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto d
y:
	aK = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	f = aK
	goto i
z:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	aE = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[28])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if F == 0 {
		goto y
	}
	aG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	f = aG
	goto i
g:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto f
h:
	az = m.G1
	aA = Fn1066(m, l3, l1+l2<<2, b+56, b+52, l2, s, az+9961)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < 0 {
		goto z
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 9961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+94797, b+32)
	a = m.M
	goto b
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
l:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn969(m, as+9931, ar, as+4316)
	a = m.M
	A = 0
	if at == A {
		n = A
		goto d
	}
	h = at
	i = A
	goto c
a:
	ap = m.G1
	Fn969(m, ap+9931, g, ap+4316)
	a = m.M
	h = d
	i = 0
	goto c
C:
	if 1073741823 < y {
		g = r
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		am = z
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = r
		goto a
	}
	am = al
D:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ao = 171
	if an == 0 {
		aq = c
		ar = ao
		goto l
	}
	g = ao
	goto a
E:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		g = u
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	ak = 169
	if aj != 0 {
		g = ak
		goto a
	}
	aq = e
	ar = ak
	goto l
u:
	P = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if P < 0 {
		goto E
	}
	Q = P
	goto v
w:
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Y == 0 {
		goto F
	}
	aY = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = aY
G:
	r = 171
	if c == 0 {
		g = r
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		y = x
		goto H
	}
	Z = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	y = Z
H:
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a1 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
	if k == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
I:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[32])))
	ab = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), k)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ab == 0 {
		g = r
		goto a
	}
	h = d
	i = ab
	goto c
x:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto p
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, V, aU)
	a = m.M
	if aV != 0 {
		goto J
	}
	g = 170
	goto a
p:
	W = Fn972(m, w)
	a = m.M
	if W != 0 {
		h = d
		i = W
		goto c
	}
	g = 170
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
F:
	aZ = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = aZ
	goto G
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[33])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[34])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[35])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[34]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[36]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[34]))) = aF + 1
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
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aD, b, aE, l, t, H, aF, aG, u, I, v, w, x, y, J int32
	var z, K, A, aH, L, N, O, B, P, C, Q, R, aI, g, S, T int32
	var U, V, W, X, Y, Z, n, aa, o, aJ, aK, aL, h, aM, ab, ac int32
	var aN, D, aO, i, ad, ae, aP, aQ, aR, af, c, aS, ag, aT, ah, aU int32
	var aV, d, p, ai, aW, aX, E, F, aj, ak, al, am, e, j, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, f, q, ax, ay, r, aY, aZ, a0 int32
	var az, a1, a2, a3, s, aA, aB, aC, k int32
	var a4 int64
	_, _, _ = aL, a0, a3
	G = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	aE = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	if l3 == G {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+94797, b)
	a = m.M
c:
	aC = m.G1
	Fn1140(m, aC+15412, 26, aC+1498)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az + 15433
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, az+95334, b+64)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 15433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 95378
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+94797, b+32)
	a = m.M
	goto b
e:
	aM = m.G5
	if h != aM {
		goto r
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto a
	}
	f = ab
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		k = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		k = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto d
g:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	h = n
	goto e
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto t
	}
	u = l2 << 2
	I = l1 + u
	v = b + 88 + u
	w = 0
u:
	x = w << 2
	y = *(*int32)(unsafe.Add(a, uint32(l3+16+x)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J == 0 {
		goto v
	}
	z = v + 4
	K = J
	A = b + 80 + u
w:
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if aH == y {
		goto x
	}
	L = 4
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N != 0 {
		z = z + L
		K = N
		A = A + L
		goto w
	}
v:
	O = Fn1179(m, y, b+88, v, b+84)
	a = m.M
	if O != 1 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(I+x)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
A:
	R = w + 1
	if R != l {
		w = R
		goto u
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if 0 < l2 {
		h = g
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto C
	}
	T = l2
	U = S
D:
	if g == 0 {
		goto i
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto D
	}
	X = V
C:
	if uint32(l2+6) < 7 {
		h = g
		goto e
	}
	Y = X + -1
E:
	if g == 0 {
		goto i
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto E
	}
	h = g
	goto e
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto h
y:
	if O != -1 {
		goto q
	}
	goto b
t:
	aI = Fn1180(m, l3, b+88, b+80, l2, l)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto B
x:
	C = *(*int32)(unsafe.Add(a, uint32(I+x)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto A
a:
	aw = m.G1
	Fn1140(m, aw+15412, 27, aw+1498)
	a = m.M
	f = 0
	goto j
r:
	ac = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aN, D, aO)
	a = m.M
	if i == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		c = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	c = i
k:
	aS = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[39])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ah == 0 {
		goto I
	}
	aU = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = aU
J:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto K
	}
	if 1073741823 < p {
		goto l
	}
	ai = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto L
	}
	e = 0
	j = d
	an = b + 92
	ao = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	ap = 0
	aq = Fn1138(m, j, an, ao, ap)
	a = m.M
	if e == ap {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if aq == 0 {
		goto a
	}
	f = aq
	goto j
H:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto N
	}
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, ae, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	af = Fn1141(m, D)
	a = m.M
	if af == 0 {
		goto a
	}
	c = af
	goto k
I:
	aV = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = aV
	goto J
K:
	if 1073741823 < p {
		goto a
	}
	av = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
O:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
P:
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
	e = F
	j = E
	an = b + 88
	ao = 2
	goto M
}
func Fn1203(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[41])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[42])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[40]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[41]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[41])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[43]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[41])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[41])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[41]))) = aF + 1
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
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, I, az, q, J, x, K, y, L, aA, aB, z, N, A, O int32
	var r, aC, aD, aE, aF, aG, P, B, C, Q, aH, R, S, D, g, h int32
	var aI, aJ, aK, aL, T, U, s, d, aM, E, aN, l, V, W, aO, aP int32
	var aQ, X, e, Y, Z, aa, ab, ac, ad, F, aR, ae, aS, af, aT, aU int32
	var f, aV, ag, aW, ah, aX, aY, i, ai, aj, ak, al, aZ, a0, n, am int32
	var G, an, H, ao, j, k, ap, aq, c, t, ar, as, o, u, a1, a2 int32
	var a3, v, at, au, w, av, aw, ax, p int32
	var a4 int64
	_, _ = aE, a3
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	ax = m.G1
	Fn1645(m, ax+78776, 72, ax+2171)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+94797, b+32)
	a = m.M
	goto b
u:
	o = g + 2
	goto a
v:
	o = g + 3
	goto a
e:
	U = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aM, E, aN)
	a = m.M
	if l == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		e = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
	e = l
m:
	Y = m.Env.PyObject_IsInstance(m, s, e)
	a = m.M
	if Y == -1 {
		G = e
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if Y != 0 {
		goto x
	}
	ab = m.G11
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		F = ab
		goto y
	}
	ad = m.G11
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	F = ad
y:
	if d != 0 {
		j = d
		k = F
		goto f
	}
	c = F
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = c
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		p = c
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		p = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = c
	goto d
o:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
A:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if aH == 0 {
		o = B
		goto a
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto A
	}
	D = R
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 72 + D<<2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI == 0 {
		o = g
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aJ != 0 {
		goto C
	}
	o = g + 1
	goto a
r:
	aF = m.G1
	aG = Fn1731(m, l3, J, b+56, b+72, l2, q, aF+79267)
	a = m.M
	if aG < 0 {
		goto b
	}
	goto o
k:
	if l2 != 2 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aA = m.G1
	aB = Fn1731(m, l3, J, b+56, b+72, l2, q, aA+79267)
	a = m.M
	if aB < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
C:
	aK = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aL == 0 {
		goto v
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto B
	}
	goto e
f:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		c = k
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		c = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = k
	goto g
i:
	Fn1627(m, G)
	a = m.M
	an = m.G1
	Fn1645(m, an+78776, 73, an+2171)
	a = m.M
	H = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == H {
		c = H
		goto g
	}
	j = ao
	k = H
	goto f
j:
	G = 0
	goto i
w:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto H
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, W, aP)
	a = m.M
	if aQ == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn1648(m, E)
	a = m.M
	if X == 0 {
		goto j
	}
	e = X
	goto m
x:
	aR = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[48])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if af == 0 {
		goto I
	}
	aT = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = aT
J:
	if f == 0 {
		goto j
	}
	aV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[48])))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ah == 0 {
		goto K
	}
	aX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, s, ag)
	a = m.M
	i = aX
L:
	if i == 0 {
		G = f
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aZ = m.G11
	a0 = m.G12
	if f == i {
		goto M
	}
	n = aZ
N:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		j = d
		k = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	j = d
	k = n
	goto f
I:
	aU = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = aU
	goto J
K:
	aY = m.Env.PyObject_GetAttr(m, s, ag)
	a = m.M
	i = aY
	goto L
M:
	n = a0
	goto N
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aw, b, ax, u, v, D, ay, az, e, p, aA, aB, aC, q, E int32
	var r, aD, F, G, H, s, aE, aF, aG, I, J, K, aH, w, aI, i int32
	var L, N, aJ, aK, aL, O, c, P, aM, x, aN, j, Q, R, aO, aP int32
	var aQ, S, d, aR, aS, y, z, T, U, V, W, k, g, X, Y, l int32
	var Z, aa, ab, ac, aT, aU, A, B, ad, ae, af, ag, n, h, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, f, t, at, au, av, o int32
	var aV int64
	_, _ = aC, aG
	C = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ax = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == C {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 58260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+94797, b)
	a = m.M
a:
	av = m.G1
	Fn1645(m, av+58232, 166, av+2171)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = f
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto c
t:
	K = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[50])))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aH, w, aI)
	a = m.M
	if i == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	c = i
k:
	P = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if j == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	d = j
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G21
	if aR == aS {
		goto w
	}
	k = d
	g = 0
	X = b + 60
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn1643(m, k, X, Y)
	a = m.M
	if g == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if l == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G21
	if aT == aU {
		goto y
	}
	n = c
	h = 0
	ah = b + 60
	ai = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn1643(m, n, ah, ai)
	a = m.M
	if h == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	f = aj
	goto d
A:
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
h:
	aD = m.G5
	if r != aD {
		goto t
	}
	F = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		f = F
		goto d
	}
	H = m.G11
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	f = H
	goto d
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = q
	goto h
j:
	ay = m.G1
	az = Fn1731(m, l3, l1+l2<<2, b+56, b+52, l2, u, ay+58260)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto A
	}
	if l2 != 0 {
		r = e
		goto h
	}
	if e != 0 {
		r = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 58260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+94797, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
b:
	as = m.G1
	Fn1645(m, as+58232, 169, as+2171)
	a = m.M
	f = 0
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto D
	}
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, N, aK)
	a = m.M
	if aL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	O = Fn1648(m, w)
	a = m.M
	if O == 0 {
		goto b
	}
	c = O
	goto k
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
v:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto E
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn1648(m, x)
	a = m.M
	if S == 0 {
		goto f
	}
	d = S
	goto l
w:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
G:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	g = z
	X = b + 56
	Y = 2
	goto x
y:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
H:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = A
	h = B
	ah = b + 56
	ai = 2
	goto z
}
func Fn1757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aw, b, ax, u, v, D, ay, az, e, p, aA, aB, aC, q, E int32
	var r, aD, F, G, H, s, aE, aF, aG, I, J, K, aH, w, aI, i int32
	var L, N, aJ, aK, aL, O, c, P, aM, x, aN, j, Q, R, aO, aP int32
	var aQ, S, d, aR, aS, y, z, T, U, V, W, k, g, X, Y, l int32
	var Z, aa, ab, ac, aT, aU, A, B, ad, ae, af, ag, n, h, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, f, t, at, au, av, o int32
	var aV int64
	_, _ = aC, aG
	C = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ax = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == C {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 58305
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+94797, b)
	a = m.M
a:
	av = m.G1
	Fn1645(m, av+58277, 196, av+2171)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = f
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto c
t:
	K = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[51])))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aH, w, aI)
	a = m.M
	if i == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	c = i
k:
	P = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if j == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	d = j
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G21
	if aR == aS {
		goto w
	}
	k = d
	g = 0
	X = b + 60
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn1643(m, k, X, Y)
	a = m.M
	if g == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if l == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G21
	if aT == aU {
		goto y
	}
	n = c
	h = 0
	ah = b + 60
	ai = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn1643(m, n, ah, ai)
	a = m.M
	if h == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	f = aj
	goto d
A:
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
h:
	aD = m.G5
	if r != aD {
		goto t
	}
	F = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		f = F
		goto d
	}
	H = m.G11
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	f = H
	goto d
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = q
	goto h
j:
	ay = m.G1
	az = Fn1731(m, l3, l1+l2<<2, b+56, b+52, l2, u, ay+58305)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto A
	}
	if l2 != 0 {
		r = e
		goto h
	}
	if e != 0 {
		r = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 58305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+94797, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
b:
	as = m.G1
	Fn1645(m, as+58277, 199, as+2171)
	a = m.M
	f = 0
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto D
	}
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, N, aK)
	a = m.M
	if aL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	O = Fn1648(m, w)
	a = m.M
	if O == 0 {
		goto b
	}
	c = O
	goto k
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
v:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto E
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn1648(m, x)
	a = m.M
	if S == 0 {
		goto f
	}
	d = S
	goto l
w:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
G:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	g = z
	X = b + 56
	Y = 2
	goto x
y:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
H:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = A
	h = B
	ah = b + 56
	ai = 2
	goto z
}
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aw, b, ax, u, v, D, ay, az, e, p, aA, aB, aC, q, E int32
	var r, aD, F, G, H, s, aE, aF, aG, I, J, K, aH, w, aI, i int32
	var L, N, aJ, aK, aL, O, c, P, aM, x, aN, j, Q, R, aO, aP int32
	var aQ, S, d, aR, aS, y, z, T, U, V, W, k, g, X, Y, l int32
	var Z, aa, ab, ac, aT, aU, A, B, ad, ae, af, ag, n, h, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, f, t, at, au, av, o int32
	var aV int64
	_, _ = aC, aG
	C = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ax = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == C {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 58356
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+94797, b)
	a = m.M
a:
	av = m.G1
	Fn1645(m, av+58328, 234, av+2171)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = f
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto c
t:
	K = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[52])))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aH, w, aI)
	a = m.M
	if i == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	c = i
k:
	P = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if j == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	d = j
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G21
	if aR == aS {
		goto w
	}
	k = d
	g = 0
	X = b + 60
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn1643(m, k, X, Y)
	a = m.M
	if g == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if l == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G21
	if aT == aU {
		goto y
	}
	n = c
	h = 0
	ah = b + 60
	ai = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn1643(m, n, ah, ai)
	a = m.M
	if h == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	f = aj
	goto d
A:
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
h:
	aD = m.G5
	if r != aD {
		goto t
	}
	F = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		f = F
		goto d
	}
	H = m.G11
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	f = H
	goto d
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = q
	goto h
j:
	ay = m.G1
	az = Fn1731(m, l3, l1+l2<<2, b+56, b+52, l2, u, ay+58356)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto A
	}
	if l2 != 0 {
		r = e
		goto h
	}
	if e != 0 {
		r = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 58356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+94797, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
b:
	as = m.G1
	Fn1645(m, as+58328, 237, as+2171)
	a = m.M
	f = 0
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto D
	}
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, N, aK)
	a = m.M
	if aL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	O = Fn1648(m, w)
	a = m.M
	if O == 0 {
		goto b
	}
	c = O
	goto k
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
v:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto E
	}
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn1648(m, x)
	a = m.M
	if S == 0 {
		goto f
	}
	d = S
	goto l
w:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
F:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
G:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = y
	g = z
	X = b + 56
	Y = 2
	goto x
y:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
H:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = A
	h = B
	ah = b + 56
	ai = 2
	goto z
}
func Fn3008(m *base.Module) int32 {
	a := m.M
	var s, b, t, u, i, f, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, j int32
	var d, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, k, c, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, l, e, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, n, g, bm, bn, bo, bp, o, h, bq, br, bs, p int32
	var bt, bu, q, r int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	s = m.G0
	b = s - 144
	m.G0 = b
	t = m.G50
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = m.G1
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53]))) = i
	if i == 0 {
		goto a
	}
	f = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bx
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	j = m.Env.PyTuple_FromArray(m, b, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	bA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	k = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	bD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bD
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	l = m.Env.PyTuple_FromArray(m, b, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bF
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	n = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))) = n
	if n == 0 {
		goto a
	}
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	o = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	p = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))) = p
	if p == 0 {
		goto a
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = m.G1
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[96]))) = q
	if q != 0 {
		r = 0
		goto b
	}
a:
	r = -1
b:
	m.G0 = b + 144
	return r
}
func Fn3202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, y, z, G, at, au, i, q, av, aw, ax, r, H int32
	var h, ay, I, az, J, aA, s, aB, aC, aD, K, L, aE, g, j, aF int32
	var N, aG, O, aH, aI, c, P, Q, R, A, aJ, S, T, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, t, U, aV, u, B, V, e, aW int32
	var W, aX, X, aY, aZ, d, C, a0, Y, Z, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, v, bc, D, w, aa, f, ab, bd, be, ac, bf int32
	var bg, E, ad, ae, af, ag, ah, ai, k, l, n, aj, ak, al, am, an int32
	var o, x, ao, ap, aq, p int32
	var bh int64
	_, _ = ax, aD
	F = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	as = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == F {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+94797, b)
	a = m.M
a:
	aq = m.G1
	Fn3123(m, aq+77625, 139, aq+1898)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if g == j {
		k = j
		l = j
		n = j
		goto c
	}
	aF = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[99])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if O == 0 {
		goto s
	}
	aH = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = aH
t:
	if c != 0 {
		goto u
	}
	P = 0
	k = g
	l = P
	n = P
c:
	Fn3094(m, k)
	a = m.M
	Fn3094(m, l)
	a = m.M
	Fn3094(m, n)
	a = m.M
	aj = m.G1
	Fn3123(m, aj+77625, 140, aj+1898)
	a = m.M
	o = j
v:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		p = o
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	goto b
w:
	aE = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	g = aE
	goto i
x:
	if i == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[98])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if J == 0 {
		goto w
	}
	aA = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	g = aA
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	h = r
	goto d
h:
	at = m.G1
	au = Fn3180(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+77959)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		h = i
		goto d
	}
	if i != 0 {
		h = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+94797, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
A:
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
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	o = ah
	goto v
s:
	aI = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aI
	goto t
u:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G20
	if A != aJ {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto C
	}
	e = c
e:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[101])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto D
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	d = aY
E:
	if d != 0 {
		goto F
	}
	ai = 0
G:
	k = e
	l = 0
	n = ai
	goto c
m:
	if 1073741823 < B {
		e = u
		goto e
	}
	V = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		e = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto e
B:
	aK = m.G34
	if A != aK {
		goto H
	}
	aL = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aN
n:
	if t != 0 {
		goto I
	}
	U = 0
	k = U
	l = c
	n = U
	goto c
C:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	u = c
	B = T
	goto m
H:
	aO = m.G33
	if A == aO {
		aP = m.G33
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aR
		goto n
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	t = aU
	goto n
I:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	B = aV
	goto m
D:
	aZ = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	d = aZ
	goto E
F:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G20
	if C != a0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto K
	}
	f = d
f:
	ab = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 2
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = 25
	af = 31
	ag = 7
	ah = Fn3203(m, b+64, bf+bg+E, ad<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ad)>>(uint(E)%32))&ag|(ac<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ac)>>(uint(E)%32))&ag))
	a = m.M
	if ah != 0 {
		goto A
	}
	ai = f
	goto G
o:
	if 1073741823 < D {
		f = w
		goto f
	}
	aa = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		f = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto f
J:
	a1 = m.G34
	if C != a1 {
		goto L
	}
	a2 = m.G34
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = a4
p:
	if v != 0 {
		goto M
	}
	k = e
	l = d
	n = 0
	goto c
K:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	D = Z
	w = d
	goto o
L:
	a5 = m.G33
	if C == a5 {
		a6 = m.G33
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[100])))
	bb = m.Env.PyObject_Format(m, d, ba)
	a = m.M
	v = bb
	goto p
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bc
	w = v
	goto o
}
func Fn3210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, y, z, G, at, au, i, q, av, aw, ax, r, H int32
	var h, ay, I, az, J, aA, s, aB, aC, aD, K, L, aE, g, j, aF int32
	var N, aG, O, aH, aI, c, P, Q, R, A, aJ, S, T, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, t, U, aV, u, B, V, e, aW int32
	var W, aX, X, aY, aZ, d, C, a0, Y, Z, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, v, bc, D, w, aa, f, ab, bd, be, ac, bf int32
	var bg, E, ad, ae, af, ag, ah, ai, k, l, n, aj, ak, al, am, an int32
	var o, x, ao, ap, aq, p int32
	var bh int64
	_, _ = ax, aD
	F = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	as = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == F {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+94797, b)
	a = m.M
a:
	aq = m.G1
	Fn3123(m, aq+77109, 611, aq+1898)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if g == j {
		k = j
		l = j
		n = j
		goto c
	}
	aF = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[99])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if O == 0 {
		goto s
	}
	aH = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = aH
t:
	if c != 0 {
		goto u
	}
	P = 0
	k = g
	l = P
	n = P
c:
	Fn3094(m, k)
	a = m.M
	Fn3094(m, l)
	a = m.M
	Fn3094(m, n)
	a = m.M
	aj = m.G1
	Fn3123(m, aj+77109, 612, aj+1898)
	a = m.M
	o = j
v:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		p = o
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	goto b
w:
	aE = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	g = aE
	goto i
x:
	if i == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	ay = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[98])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if J == 0 {
		goto w
	}
	aA = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	g = aA
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	h = r
	goto d
h:
	at = m.G1
	au = Fn3180(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+77959)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		h = i
		goto d
	}
	if i != 0 {
		h = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+94797, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
A:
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
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	o = ah
	goto v
s:
	aI = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aI
	goto t
u:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G20
	if A != aJ {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto C
	}
	e = c
e:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[101])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto D
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	d = aY
E:
	if d != 0 {
		goto F
	}
	ai = 0
G:
	k = e
	l = 0
	n = ai
	goto c
m:
	if 1073741823 < B {
		e = u
		goto e
	}
	V = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		e = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto e
B:
	aK = m.G34
	if A != aK {
		goto H
	}
	aL = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aN
n:
	if t != 0 {
		goto I
	}
	U = 0
	k = U
	l = c
	n = U
	goto c
C:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	u = c
	B = T
	goto m
H:
	aO = m.G33
	if A == aO {
		aP = m.G33
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aR
		goto n
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	t = aU
	goto n
I:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	B = aV
	goto m
D:
	aZ = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	d = aZ
	goto E
F:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G20
	if C != a0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto K
	}
	f = d
f:
	ab = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 2
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = 25
	af = 31
	ag = 7
	ah = Fn3203(m, b+64, bf+bg+E, ad<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ad)>>(uint(E)%32))&ag|(ac<<(uint(ae)%32)>>(uint(af)%32)+int32(uint32(ac)>>(uint(E)%32))&ag))
	a = m.M
	if ah != 0 {
		goto A
	}
	ai = f
	goto G
o:
	if 1073741823 < D {
		f = w
		goto f
	}
	aa = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		f = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto f
J:
	a1 = m.G34
	if C != a1 {
		goto L
	}
	a2 = m.G34
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = a4
p:
	if v != 0 {
		goto M
	}
	k = e
	l = d
	n = 0
	goto c
K:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	D = Z
	w = d
	goto o
L:
	a5 = m.G33
	if C == a5 {
		a6 = m.G33
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[100])))
	bb = m.Env.PyObject_Format(m, d, ba)
	a = m.M
	v = bb
	goto p
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bc
	w = v
	goto o
}
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, I, ay, r, J, A, K, B, L, az, aA, C, N, D, O int32
	var s, aB, aC, aD, aE, aF, P, E, F, Q, aG, R, S, G, i, j int32
	var aH, aI, aJ, aK, T, aL, c, e, aM, aN, aO, U, V, W, aP, X int32
	var aQ, Y, aR, aS, d, Z, aT, aU, aV, aW, aa, ab, ac, ad, ae, H int32
	var aX, aY, k, af, ag, t, l, ah, ai, f, g, aj, aZ, ak, al, am int32
	var an, u, v, n, o, ao, ap, h, w, aq, ar, p, x, a0, a1, a2 int32
	var y, as, at, z, au, av, aw, q int32
	var a3 int64
	_, _ = aD, a2
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto i
	}
	J = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 4580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+94797, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aw = m.G1
	Fn3327(m, aw+4544, 47, aw+838)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 4580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+94797, b+32)
	a = m.M
	goto c
u:
	p = i + 2
	goto b
v:
	p = i + 3
	goto b
f:
	aL = m.G12
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL == e {
		goto k
	}
	aM = m.G11
	if e == aM {
		goto k
	}
	aN = m.G5
	if e != aN {
		goto w
	}
k:
	aO = m.G12
	W = base.B2i32(e == aO)
x:
	if W != 0 {
		goto y
	}
	aP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[106])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Y == 0 {
		goto z
	}
	aR = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = aR
A:
	Z = 49
	if d != 0 {
		goto B
	}
	f = Z
	g = 0
a:
	Fn3308(m, g)
	a = m.M
	aj = m.G1
	Fn3327(m, aj+4544, f, aj+838)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = aZ
	v = 0
l:
	if u == 0 {
		h = v
		goto h
	}
	n = u
	o = v
m:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		h = o
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		h = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = h
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		q = h
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = h
	goto e
n:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
D:
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if aG == 0 {
		p = E
		goto b
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto D
	}
	G = R
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
E:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH == 0 {
		p = i
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aI != 0 {
		goto F
	}
	p = i + 1
	goto b
r:
	aE = m.G1
	aF = Fn3427(m, l3, J, b+56, b+72, l2, r, aE+4580)
	a = m.M
	if aF < 0 {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	az = m.G1
	aA = Fn3427(m, l3, J, b+56, b+72, l2, r, az+4580)
	a = m.M
	if aA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto j
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aJ == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aK == 0 {
		goto v
	}
	T = i + 4
	if T != 2 {
		i = T
		j = j + 16
		goto E
	}
	goto f
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		u = c
		v = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
	u = c
	v = e
	goto l
K:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		n = c
		o = ak
		goto m
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	n = c
	o = am
	goto m
w:
	U = 0
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if U <= V {
		W = V
		goto x
	}
	f = 48
	g = U
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = aS
	goto A
B:
	aT = m.G12
	if d == aT {
		goto o
	}
	aU = m.G11
	if d == aU {
		goto o
	}
	aV = m.G5
	if d != aV {
		goto L
	}
o:
	aW = m.G12
	ab = base.B2i32(d == aW)
M:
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
	if ab == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
N:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), H)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	t = 50
	if k == 0 {
		f = t
		g = H
		goto a
	}
	l = 0
	Fn3359(m, k, l, l)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		f = t
		g = l
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		f = t
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = t
	g = l
	goto a
L:
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aa < 0 {
		f = Z
		g = d
		goto a
	}
	ab = aa
	goto M
}
func Fn4124(m *base.Module) int32 {
	a := m.M
	var ac, b, d, ad, ae, af, ag, ah, r, s, ai, t, i, aj, ak, u int32
	var v, w, j, al, am, x, k, an, ao, y, z, ap, A, f, aq, ar int32
	var as, B, l, at, au, C, av, D, aw, E, ax, F, ay, G, az, H int32
	var aA, I, aB, J, aC, K, n, aD, aE, L, N, aF, O, P, aG, Q int32
	var R, aH, S, g, aI, aJ, aK, T, o, aL, aM, U, p, aN, aO, V int32
	var e, aP, aQ, aR, aS, aT, W, aU, aV, X, h, aW, aX, aY, Y, q int32
	var aZ, Z, c, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, aa, ab int32
	var ba, bb, bc, bd, be int64
	ac = m.G0
	b = ac - 64
	m.G0 = b
	d = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ba
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	r = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133]))) = C
	if C == 0 {
		goto a
	}
	av = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	D = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135]))) = E
	if E == 0 {
		goto a
	}
	ax = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	F = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137]))) = G
	if G == 0 {
		goto a
	}
	az = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	H = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[139]))) = I
	if I == 0 {
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	J = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[141]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[147]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149]))) = S
	if S == 0 {
		goto a
	}
	g = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154]))) = U
	if U == 0 {
		goto a
	}
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	W = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))) = W
	if W == 0 {
		goto a
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = m.G1
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[163]))) = X
	if X == 0 {
		goto a
	}
	h = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167]))) = Y
	if Y == 0 {
		goto a
	}
	q = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	bc = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	Z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170]))) = Z
	if Z == 0 {
		goto a
	}
	c = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	bd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = be
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	aa = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183]))) = aa
	if aa != 0 {
		ab = 0
		goto b
	}
a:
	ab = -1
b:
	m.G0 = b + 64
	return ab
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, at, b, au, v, w, B, av, aw, f, q, ax, ay, az, r, C int32
	var e, D, aA, x, aB, k, E, s, aC, aD, aE, F, G, H, aF, aG int32
	var aH, I, d, aI, J, aJ, K, aK, aL, c, L, N, aM, O, aN, P int32
	var aO, aP, g, h, Q, R, aQ, S, aR, T, aS, aT, i, aU, aV, y int32
	var z, U, V, W, X, j, l, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, t, aj, ak, n, al, am, an, ao, ap, o, u, aq, ar, as int32
	var p int32
	var aW int64
	_, _ = az, aE
	A = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	au = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == A {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 82937
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+94797, b)
	a = m.M
b:
	as = m.G1
	Fn4859(m, as+82918, 939, as+1878)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		p = o
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		p = o
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto c
a:
	ap = m.G1
	Fn4859(m, ap+82918, 941, ap+1878)
	a = m.M
	o = 0
	goto i
d:
	aI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[187])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if K == 0 {
		goto w
	}
	aK = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = aK
x:
	if c == 0 {
		t = d
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aM = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[188])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if P == 0 {
		goto y
	}
	aO = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	g = aO
z:
	if g == 0 {
		goto l
	}
	h = m.Env.PyNumber_Negative(m, g)
	a = m.M
	if h == 0 {
		t = g
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aQ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[189])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if T == 0 {
		goto A
	}
	aS = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	i = aS
B:
	if i == 0 {
		n = h
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G21
	if aU == aV {
		goto C
	}
	j = 0
	l = c
	Y = b + 68
	Z = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aa = Fn4845(m, l, Y, Z)
	a = m.M
	if j == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if aa == 0 {
		goto a
	}
	o = aa
	goto i
E:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto F
	}
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, H, aG)
	a = m.M
	if aH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	I = Fn4855(m, x)
	a = m.M
	if I == 0 {
		goto a
	}
	d = I
	goto d
G:
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	D = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aA, x, aB)
	a = m.M
	if k == 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	d = k
	goto d
g:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	e = r
	goto f
h:
	av = m.G1
	aw = Fn4959(m, l3, l1+l2<<2, b+64, b+60, l2, v, av+82937)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw < 0 {
		goto G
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 82937
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+94797, b+32)
	a = m.M
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto h
w:
	aL = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = aL
	goto x
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if n == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
l:
	n = 0
	goto n
j:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	goto l
y:
	aP = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	g = aP
	goto z
A:
	aT = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	i = aT
	goto B
C:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = z
	l = y
	Y = b + 64
	Z = 3
	goto D
}
func Fn5079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, n, F, v, G, w, H, av, aw, x, I, y, J int32
	var o, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, f, g int32
	var aD, aE, aF, aG, P, c, Q, aH, R, aI, C, aJ, i, S, T, aK int32
	var aL, aM, U, d, aN, V, aO, W, aP, aQ, h, X, Y, aR, aS, Z int32
	var aa, ab, ac, ad, j, ae, af, ag, ah, ai, D, aj, p, q, ak, al int32
	var e, r, am, an, k, s, aT, aU, aV, t, ao, ap, u, aq, ar, as int32
	var l int32
	var aW int64
	_, _ = az, aV
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+94797, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn4859(m, as+74514, 1047, as+1878)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+94797, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[192])))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aI, C, aJ)
	a = m.M
	if i == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	d = i
k:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[193])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if W == 0 {
		goto z
	}
	aP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	h = aP
A:
	if h == 0 {
		j = d
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if Z != 0 {
		p = c
		q = Z
		goto B
	}
f:
	ai = m.G1
	Fn4859(m, ai+74514, 1049, ai+1878)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == D {
		e = D
		goto h
	}
	p = aj
	q = D
B:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		e = q
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		e = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		l = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto d
p:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
D:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto D
	}
	B = N
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 56 + B<<2
E:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		k = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto F
	}
	k = f + 1
	goto a
s:
	aA = m.G1
	aB = Fn4959(m, l3, F, b+64, b+56, l2, n, aA+74606)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto p
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	av = m.G1
	aw = Fn4959(m, l3, F, b+64, b+56, l2, n, av+74606)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
F:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto w
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto E
	}
	goto e
l:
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
	if j == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
r:
	j = 0
	goto l
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, T, aL)
	a = m.M
	if aM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4855(m, C)
	a = m.M
	if U == 0 {
		goto r
	}
	d = U
	goto k
z:
	aQ = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	h = aQ
	goto A
}
func Fn5080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, n, F, v, G, w, H, av, aw, x, I, y, J int32
	var o, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, f, g int32
	var aD, aE, aF, aG, P, c, Q, aH, R, aI, C, aJ, i, S, T, aK int32
	var aL, aM, U, d, aN, V, aO, W, aP, aQ, h, X, Y, aR, aS, Z int32
	var aa, ab, ac, ad, j, ae, af, ag, ah, ai, D, aj, p, q, ak, al int32
	var e, r, am, an, k, s, aT, aU, aV, t, ao, ap, u, aq, ar, as int32
	var l int32
	var aW int64
	_, _ = az, aV
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 83260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+94797, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn4859(m, as+83191, 1051, as+1878)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 83260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+94797, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[192])))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aI, C, aJ)
	a = m.M
	if i == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	d = i
k:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[195])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if W == 0 {
		goto z
	}
	aP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	h = aP
A:
	if h == 0 {
		j = d
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if Z != 0 {
		p = c
		q = Z
		goto B
	}
f:
	ai = m.G1
	Fn4859(m, ai+83191, 1053, ai+1878)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == D {
		e = D
		goto h
	}
	p = aj
	q = D
B:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		e = q
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		e = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		l = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto d
p:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
D:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto D
	}
	B = N
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 56 + B<<2
E:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		k = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto F
	}
	k = f + 1
	goto a
s:
	aA = m.G1
	aB = Fn4959(m, l3, F, b+64, b+56, l2, n, aA+83260)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto p
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	av = m.G1
	aw = Fn4959(m, l3, F, b+64, b+56, l2, n, av+83260)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
F:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto w
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto E
	}
	goto e
l:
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
	if j == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
r:
	j = 0
	goto l
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, T, aL)
	a = m.M
	if aM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4855(m, C)
	a = m.M
	if U == 0 {
		goto r
	}
	d = U
	goto k
z:
	aQ = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	h = aQ
	goto A
}
func Fn5081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, n, F, v, G, w, H, av, aw, x, I, y, J int32
	var o, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, f, g int32
	var aD, aE, aF, aG, P, c, Q, aH, R, aI, C, aJ, i, S, T, aK int32
	var aL, aM, U, d, aN, V, aO, W, aP, aQ, h, X, Y, aR, aS, Z int32
	var aa, ab, ac, ad, j, ae, af, ag, ah, ai, D, aj, p, q, ak, al int32
	var e, r, am, an, k, s, aT, aU, aV, t, ao, ap, u, aq, ar, as int32
	var l int32
	var aW int64
	_, _ = az, aV
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 83328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+94797, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn4859(m, as+83279, 1055, as+1878)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 83328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+94797, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[192])))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aI, C, aJ)
	a = m.M
	if i == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	d = i
k:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[196])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if W == 0 {
		goto z
	}
	aP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	h = aP
A:
	if h == 0 {
		j = d
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if Z != 0 {
		p = c
		q = Z
		goto B
	}
f:
	ai = m.G1
	Fn4859(m, ai+83279, 1057, ai+1878)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == D {
		e = D
		goto h
	}
	p = aj
	q = D
B:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		e = q
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		e = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		l = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto d
p:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
D:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto D
	}
	B = N
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 56 + B<<2
E:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		k = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto F
	}
	k = f + 1
	goto a
s:
	aA = m.G1
	aB = Fn4959(m, l3, F, b+64, b+56, l2, n, aA+83328)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto p
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	av = m.G1
	aw = Fn4959(m, l3, F, b+64, b+56, l2, n, av+83328)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
F:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto w
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto E
	}
	goto e
l:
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
	if j == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
r:
	j = 0
	goto l
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, T, aL)
	a = m.M
	if aM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4855(m, C)
	a = m.M
	if U == 0 {
		goto r
	}
	d = U
	goto k
z:
	aQ = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	h = aQ
	goto A
}
func Fn5366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ay, b, c, az, aA, w, aB, aC, aD, G, f, H, aE, aF, aG int32
	var aH, I, aI, aJ, aK, J, aL, aM, K, aN, L, N, O, P, h, Q int32
	var R, aO, aP, x, y, S, T, aQ, o, p, l, z, A, U, V, aR int32
	var aS, aT, W, X, Y, e, B, C, aU, q, aV, Z, aa, r, aW, ab int32
	var ac, ad, g, D, aX, ae, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, k, i, ba, bb, n, bc, bd, be, E, j, bf, bg, af, bh int32
	var bi, ag, ah, ai, aj, ak, al, am, an, ao, ap, bj, s, aq, ar, as int32
	var at, au, av, aw, d, bk, bl, t, bm, ax, u, F int32
	_, _ = aG, aK
	v = 0
	ay = m.G0
	b = ay - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto p
	case 1:
		goto q
	default:
		F = v
	}
h:
	m.G0 = b + 48
	return F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5147(m, l0)
	a = m.M
	F = u
	goto h
a:
	Fn5093(m, d)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5093(m, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5093(m, bl)
	a = m.M
	t = 0
	Fn5093(m, t)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == t {
		u = t
		goto b
	}
	ax = m.G1
	Fn5368(m)
	a = m.M
	Fn5134(m, ax+31976, 365, ax+2003)
	a = m.M
	u = t
	goto b
i:
	aU = Fn5361(m, e, B, b+44, b+40, b+36, 0, C)
	a = m.M
	switch aU + 1 {
	case 0:
		d = e
		goto a
	case 1:
		goto r
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	if q == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	if r == ab {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = m.G20
	if D != aX {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae < 1073741824 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	i = g
u:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = m.Env.PyObject_Repr(m, bb)
	a = m.M
	if n != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d = e
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e = W
	B = X
	C = Y
	goto i
k:
	W = h
	X = 0
	Y = P
	goto j
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	if l2 == V {
		d = U
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = U
	B = aT
	C = aS
	goto i
p:
	aA = m.G5
	if l2 == aA {
		goto w
	}
	w = 0
	if l2 == w {
		d = w
		goto a
	}
	aB = m.G1
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+32934)
	a = m.M
	d = w
	goto a
w:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = H + 85806
		aE = m.G37
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, H+9457, b)
		a = m.M
		d = G
		goto a
	}
	aH = m.G5
	if f == aH {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 18391
		aI = m.G4
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
		aK = m.Env.PyErr_Format(m, aJ, I+95018, b+16)
		a = m.M
		d = 0
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = m.G9
	aM = m.G1
	if J == aL {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[197])))
	aN = m.G32
	if J != aN {
		goto y
	}
x:
	L = m.Env.PyDict_Size(m, f)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N <= 1073741823 {
		goto z
	}
	l = f
	z = L
	A = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l != 0 {
		W = l
		X = z
		Y = A
		goto j
	}
	d = 0
	goto a
y:
	if K == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	P = 0
	h = m.Env.PyObject_VectorcallMethod(m, K, b+24, int32(-2147483647), P)
	a = m.M
	if h != 0 {
		goto B
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	d = Q
	goto a
z:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N + O
	l = f
	z = L
	A = O
	goto l
c:
	l = o
	z = p
	A = 0
	goto l
A:
	aQ = m.Env.PyObject_GetIter(m, f)
	a = m.M
	o = aQ
	p = 0
	goto c
B:
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = m.G31
	if R == aO {
		goto k
	}
	aP = m.G30
	if R == aP {
		goto k
	}
	x = m.Env.PyObject_GetIter(m, h)
	a = m.M
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		o = x
		p = y
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		o = x
		p = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = x
	p = y
	goto c
r:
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
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		u = au
		goto b
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	u = aw
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k == 0 {
		d = e
		goto a
	}
	i = k
	goto u
s:
	aZ = m.G34
	if D != aZ {
		goto C
	}
	a0 = m.G34
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	k = a2
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = aY
	goto d
C:
	a3 = m.G33
	if D == a3 {
		a4 = m.G33
		a5 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
		a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		k = a6
		goto d
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[198])))
	a9 = m.Env.PyObject_Format(m, g, a8)
	a = m.M
	k = a9
	goto d
v:
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[198])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = m.G20
	if bd != be {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	j = n
E:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ah = 25
	ai = 31
	aj = 2
	ak = 7
	al = Fn5348(m, b+24, 3, bh+bi+1, ag<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(ag)>>(uint(aj)%32))&ak|(af<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(af)>>(uint(aj)%32))&ak))
	a = m.M
	if al == 0 {
		d = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bj
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	F = al
	goto h
D:
	E = Fn5356(m, n, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	if E == 0 {
		d = e
		goto a
	}
	j = E
	goto E
}
func Fn5428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aw, b, E, s, t, F, u, G, v, H, w, ax, ay, I, az int32
	var J, aA, K, i, aB, x, aC, j, L, y, z, N, A, O, aD, P int32
	var aE, Q, g, aF, R, S, aG, aH, aI, d, aJ, T, h, f, aK, U int32
	var aL, aM, c, B, V, C, aN, e, W, aO, aP, X, Y, Z, aa, ab int32
	var ac, ad, D, ae, af, ag, ah, k, ai, aj, ak, al, am, an, ao, l int32
	var aQ, aR, aS, n, ap, aq, o, ar, as, p, at, au, av, q int32
	var aT, aU int64
	_, _, _ = aF, aI, aS
	r = 0
	aw = m.G0
	b = aw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == r {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 34505
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	aF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	R = g + 7248
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto w
	}
	S = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+94797, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	av = m.G1
	Fn5134(m, av+34474, 1030, av+2003)
	a = m.M
	q = 0
g:
	m.G0 = b + 96
	return q
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 34505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, l+94797, b+32)
	a = m.M
	goto d
b:
	aJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[202])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if U == 0 {
		goto y
	}
	aL = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	c = aL
z:
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		C = B
		goto A
	}
	V = B + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	C = V
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aN = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[203])))
	if e == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
C:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[204])))
	X = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483646), e)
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
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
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
	if X == 0 {
		goto a
	}
	k = X
D:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		q = k
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		q = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = k
	goto g
i:
	switch l2 + -2 {
	case 0:
		y = r
		goto r
	case 1:
		goto E
	default:
		goto t
	}
j:
	w = 0
	ax = m.G1
	ay = Fn5294(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, ax+34505, w)
	a = m.M
	if ay < w {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		i = I
		goto F
	}
	az = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < J {
		goto G
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = J + 1
G:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	i = K
F:
	if 1 < uint32(l2) {
		d = i
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aB == 0 {
		ao = l2
		goto m
	}
	x = l2 + 1
	if x == 2 {
		d = i
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if aC == 0 {
		ao = x
		goto m
	}
	d = i
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if y != 0 {
		d = y
		goto b
	}
	aD = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < P {
		goto M
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = P + 1
M:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	d = Q
	goto b
E:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	y = j
	goto r
u:
	R = g + 7675
	goto v
w:
	S = 2
	goto x
y:
	aM = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	c = aM
	goto z
a:
	ah = m.G1
	Fn5134(m, ah+34474, 1035, ah+2003)
	a = m.M
	k = 0
	goto D
B:
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		af = D
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae
O:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, c, P, aT, d, aU, aV, aW, aX, Q int32
	var aY, R, z, S, A, B, T, U, C, V, aZ, h, W, D, E, X int32
	var a0, Y, F, f, a1, a2, a3, q, G, Z, H, aa, a4, ab, I, ac int32
	var a5, ad, i, J, a6, K, a7, ae, af, ag, r, ah, ai, a8, a9, ba int32
	var aj, bb, bc, bd, j, ak, al, be, am, an, s, ao, ap, k, aq, ar int32
	var bf, L, t, as, at, bg, bh, l, au, av, aw, ax, ay, bi, az, bj int32
	var bk, bl, bm, bn, u, bo, N, aA, aB, bp, bq, br, bs, v, aC, aD int32
	var bt, bu, bv, bw, aE, aF, bx, O, g, n, aG, aH, aI, by, bz, bA int32
	var bB, bC, bD, bE, bF, o, p, w, bG, x, aJ, aK, y, aL, aM, e int32
	_, _, _, _ = bd, bh, bC, bG
	aN = m.G0
	b = aN - 64
	m.G0 = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aP)
	if aO == 0 {
		goto y
	}
	aQ = m.G1
	aR = m.G24
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+49784)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
z:
	aT = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	if l1 == d {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aW&64 == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if -1 < Q {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aY&64 == 0 {
		goto o
	}
	R = 1
	if l1 == d {
		h = R
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= S {
		goto C
	}
	W = 0
D:
	K = W
p:
	if K == 0 {
		goto E
	}
A:
	a7 = Fn5850(m, c)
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
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if 0 <= a7 {
		goto f
	}
a:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	aL = Fn5834(m, l0, y, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aL != 1 {
		goto F
	}
	e = aM
	goto b
f:
	bi = m.G5
	if l3 == bi {
		u = 0
		goto i
	}
	az = 0
	if l3 == az {
		u = az
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bk = m.G27
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+56043)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[205])))
	if a9 != ba {
		goto G
	}
	aj = Fn5847(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	k = aj
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto H
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	e = k
	goto b
g:
	a6 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = a6
	goto p
o:
	if Q&67108864 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto I
	}
	J = 0
s:
	K = J
	goto p
c:
	W = h
	goto D
B:
	C = l1
J:
	if C == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if V != d {
		C = V
		goto J
	}
	h = R
	goto c
C:
	A = z + 16
	B = S + -1
L:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(T == d)
	if T == d {
		h = U
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto L
	}
	h = U
	goto c
K:
	aZ = m.G18
	h = base.B2i32(d == aZ)
	goto c
I:
	E = d + 16
	X = D
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a0 {
		goto N
	}
	Y = X + -1
	if Y != 0 {
		E = E + 4
		X = Y
		goto M
	}
	F = 0
O:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a3&64 == 0 {
		goto d
	}
	q = 1
	if l1 == f {
		i = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Z < 1 {
		goto d
	}
	H = G + 16
	aa = Z
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == f {
		i = q
		goto e
	}
	ab = aa + -1
	if ab == 0 {
		goto d
	}
	H = H + 4
	aa = ab
	goto Q
N:
	J = 1
	goto s
e:
	J = i
	goto s
R:
	i = 0
	goto e
d:
	ad = F + 1
	if ad != D {
		F = ad
		goto O
	}
	goto R
P:
	I = l1
S:
	if I == 0 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ac != f {
		I = ac
		goto S
	}
	i = q
	goto e
T:
	a5 = m.G18
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn5839(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[206])))
	bd = m.Env.PyObject_GetOptionalAttr(m, c, bc, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto U
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	e = am
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto W
	}
	an = 1
X:
	s = Fn5815(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		k = s
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		k = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = s
	goto j
W:
	an = 2
	goto X
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = Fn5841(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn5834(m, l0, l, b+60)
	a = m.M
	if l == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 1 {
		e = ay
		goto b
	}
	Fn5835(m, au, ay, 0)
	a = m.M
	e = ax
	goto b
i:
	bo = m.G5
	if l2 == bo {
		goto Y
	}
	N = l2
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if aB&1073741824 == 0 {
		goto aa
	}
	if N != 0 {
		goto ab
	}
	o = l1
	p = 0
	w = aA
m:
	m.Env.PyErr_SetObject(m, w, o)
	a = m.M
	if u == 0 {
		goto ac
	}
	bG = m.Env.PyException_SetTraceback(m, o, u)
	a = m.M
ac:
	if p == 0 {
		goto a
	}
	x = p
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
Y:
	N = 0
	goto Z
aa:
	if -1 < aB {
		goto u
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bs&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if aC&1073741824 == 0 {
		aE = aC
		goto v
	}
	aD = 0
	if v != l1 {
		goto af
	}
	o = l2
	p = aD
	w = l1
	goto m
ab:
	bp = m.G1
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+52588)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+41824)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if by&64 == 0 {
		goto ag
	}
	o = n
	p = n
	w = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	g = O
	goto n
v:
	if aE&67108864 == 0 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		g = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
	g = l2
	goto n
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	aE = bw
	goto v
ae:
	bu = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bu
	goto x
af:
	bt = m.Env.PyObject_IsSubclass(m, v, l1)
	a = m.M
	switch bt + 1 {
	case 0:
		goto a
	case 1:
		goto ai
	default:
		o = l2
		p = aD
		w = v
		goto m
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bx = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bx
	goto x
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bz = m.G1
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+84572, b)
	a = m.M
	x = n
	goto ad
F:
	Fn5835(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, G, au, n, H, w, I, x, J, av, aw, y, K, z, L int32
	var o, ax, ay, az, aA, aB, N, A, B, O, aC, P, Q, C, d, e int32
	var aD, aE, aF, aG, R, S, p, aH, D, aI, g, T, U, aJ, aK, aL int32
	var V, c, aM, aN, E, F, W, X, Y, Z, f, aa, h, ab, i, ac int32
	var ad, ae, af, q, ag, ah, ai, aj, j, r, ak, al, s, am, an, k int32
	var t, aO, aP, aQ, u, ao, ap, v, aq, ar, as, l int32
	var aR int64
	_, _ = az, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60212
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+94797, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	as = m.G1
	Fn6578(m, as+60186, 647, as+2443)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 60212
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+94797, b+32)
	a = m.M
	goto c
s:
	k = d + 2
	goto b
t:
	k = d + 3
	goto b
f:
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[209])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[210])))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aH, D, aI)
	a = m.M
	if g == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		c = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	c = g
l:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if aM == aN {
		goto v
	}
	f = 0
	aa = b + 60
	h = c
	ab = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	i = Fn6570(m, h, aa, ab)
	a = m.M
	if f == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = p
	j = q
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = j
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		l = j
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto e
n:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto A
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
B:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if aC == 0 {
		k = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto B
	}
	C = P
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = C
	e = b + 72 + C<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD == 0 {
		k = d
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aE != 0 {
		goto D
	}
	k = d + 1
	goto b
p:
	aA = m.G1
	aB = Fn6669(m, l3, H, b+56, b+72, l2, n, aA+60212)
	a = m.M
	if aB < 0 {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	av = m.G1
	aw = Fn6669(m, l3, H, b+56, b+72, l2, n, av+60212)
	a = m.M
	if aw < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
D:
	aF = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aF == 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aG == 0 {
		goto t
	}
	R = d + 4
	if R != 2 {
		d = R
		e = e + 16
		goto C
	}
	goto f
a:
	aj = m.G1
	Fn6578(m, aj+60186, 648, aj+2443)
	a = m.M
	j = 0
	goto z
u:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, U, aK)
	a = m.M
	if aL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn6571(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
v:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
K:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = F
	aa = b + 56
	h = E
	ab = 2
	goto w
x:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
}
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aB, b, aC, G, H, Q, I, aD, aE, g, n, aF, aG, aH, o int32
	var R, c, aI, S, aJ, T, aK, p, aL, aM, aN, U, V, aO, h, k int32
	var W, J, aP, q, aQ, aR, aS, X, d, Y, Z, aT, aa, aU, ab, aV int32
	var aW, i, ac, aX, r, aY, aZ, a0, ad, e, ae, af, a1, ag, a2, ah int32
	var a3, a4, j, a5, s, a6, a7, a8, ai, f, aj, ak, t, a9, ba, bb int32
	var bc, al, am, u, bd, be, bf, K, L, N, an, ao, v, w, x, y int32
	var ap, aq, ar, as, at, au, av, O, z, A, B, C, D, aw, ax, E int32
	var F, ay, az, aA, l int32
	var bg int64
	_, _ = aH, aN
	P = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aC = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == P {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+94797, b)
	a = m.M
a:
	aA = m.G1
	Fn7008(m, aA+77184, 307, aA+4278)
	a = m.M
	l = 0
b:
	m.G0 = b + 96
	return l
h:
	k = 309
	W = 0
	if h != 0 {
		goto t
	}
	J = 0
	v = J
	w = J
	x = J
	y = k
c:
	z = v
	A = 0
	B = w
	C = x
	D = y
d:
	Fn6965(m, A)
	a = m.M
	Fn6965(m, z)
	a = m.M
	Fn6965(m, B)
	a = m.M
	Fn6965(m, C)
	a = m.M
	aw = m.G1
	Fn7008(m, aw+77184, D, aw+4278)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		l = W
		goto b
	}
	E = ax
	F = W
u:
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		l = F
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		l = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	l = F
	goto b
v:
	aO = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = aO
	goto h
w:
	if g == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[212])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if T == 0 {
		goto v
	}
	aK = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = aK
	goto h
f:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto e
g:
	I = 0
	aD = m.G1
	aE = Fn7196(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, aD+77959, I)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE < I {
		goto w
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+94797, b+32)
	a = m.M
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
i:
	O = 0
	z = O
	A = h
	B = O
	C = O
	D = k
	goto d
j:
	av = 0
	z = d
	A = i
	B = av
	C = av
	D = k
	goto d
k:
	z = d
	A = j
	B = e
	C = 0
	D = 310
	goto d
z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	E = c
	F = ao
	goto u
t:
	aP = m.G1
	q = m.Env.PyObject_Repr(m, h)
	a = m.M
	if q == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[213])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = m.G20
	if aR == aS {
		d = q
		goto A
	}
	X = Fn7239(m, q, aQ)
	a = m.M
	if X == 0 {
		goto i
	}
	d = X
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[214])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto B
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	i = aV
C:
	if i != 0 {
		goto D
	}
	ac = 0
	v = d
	w = ac
	x = ac
	y = k
	goto c
B:
	aW = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	i = aW
	goto C
D:
	aX = m.G1
	r = m.Env.PyObject_Repr(m, i)
	a = m.M
	if r == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[213])))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = m.G20
	if aZ == a0 {
		e = r
		goto E
	}
	ad = Fn7239(m, r, aY)
	a = m.M
	if ad == 0 {
		goto j
	}
	e = ad
E:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[215])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ah == 0 {
		goto F
	}
	a3 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	j = a3
G:
	if j != 0 {
		goto H
	}
	v = d
	w = e
	x = 0
	y = 310
	goto c
F:
	a4 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	j = a4
	goto G
H:
	a5 = m.G1
	s = m.Env.PyObject_Repr(m, j)
	a = m.M
	if s == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[213])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = m.G20
	if a7 == a8 {
		f = s
		goto I
	}
	ai = Fn7239(m, s, a6)
	a = m.M
	if ai == 0 {
		goto k
	}
	f = ai
I:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	t = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	u = 7
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = 25
	L = 31
	N = 2
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = Fn7240(m, b+64, u, bd+be+bf+33, am<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(am)>>(uint(N)%32))&u|(al<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(al)>>(uint(N)%32))&u)|(an<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(an)>>(uint(N)%32))&u))
	a = m.M
	if ao != 0 {
		goto z
	}
	v = d
	w = e
	x = f
	y = k
	goto c
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, I, ax, o, J, v, K, w, L, x, ay, az, y, N, z int32
	var O, p, aA, aB, aC, A, aD, aE, P, B, C, Q, aF, R, S, D int32
	var d, e, aG, aH, aI, aJ, T, aK, h, U, V, aL, E, aM, i, W int32
	var X, aN, aO, aP, Y, c, aQ, aR, F, G, Z, aa, ab, ac, f, ad int32
	var j, ae, aS, aT, af, k, ag, ah, ai, aj, H, ak, al, am, g, q int32
	var an, ao, r, ap, aq, l, s, aU, aV, aW, t, ar, as, u, at, au int32
	var av, n int32
	var aX int64
	_, _ = aC, aW
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aX = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 8251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+94797, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	av = m.G1
	Fn7008(m, av+8219, 552, av+4278)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+94797, b+32)
	a = m.M
	goto c
t:
	l = d + 2
	goto a
u:
	l = d + 3
	goto a
f:
	aK = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == h {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		g = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	g = h
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		n = g
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		n = g
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = g
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
x:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == 0 {
		l = B
		goto a
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto x
	}
	D = R
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = D
	e = b + 72 + D<<2
y:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG == 0 {
		l = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aH != 0 {
		goto z
	}
	l = d + 1
	goto a
q:
	A = 0
	aD = m.G1
	aE = Fn7196(m, l3, J, b+56, A, b+72, l2, o, aD+8251, A)
	a = m.M
	if aE < A {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ay = m.G1
	az = Fn7196(m, l3, J, b+56, x, b+72, l2, o, ay+8251, x)
	a = m.M
	if az < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aI = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aJ == 0 {
		goto u
	}
	T = d + 4
	if T != 2 {
		d = T
		e = e + 16
		goto y
	}
	goto f
v:
	V = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[222])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[223])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, E, aM)
	a = m.M
	if i == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		c = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	c = i
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G21
	if aQ == aR {
		goto F
	}
	f = 0
	ad = -2147483647
	j = c
	ae = b + 60
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	af = 0
	k = Fn7000(m, j, ae, ad, af)
	a = m.M
	if f == af {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		goto b
	}
	H = 0
	Fn7042(m, k, H, H, H)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	am = m.G1
	Fn7008(m, am+8219, 556, am+4278)
	a = m.M
	g = 0
	goto l
E:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto H
	}
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, X, aO)
	a = m.M
	if aP == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	Y = Fn7015(m, E)
	a = m.M
	if Y == 0 {
		goto b
	}
	c = Y
	goto n
F:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	f = G
	ad = 2
	j = F
	ae = b + 56
	goto G
}
func Fn7289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, s, t, z, u, an, ao, g, l, ap, aq, ar, n int32
	var A, d, B, C, as, at, c, D, E, F, o, au, av, aw, G, H int32
	var ax, ay, az, aA, I, J, K, L, N, O, v, aB, P, aC, aD, f int32
	var Q, R, aE, aF, i, S, T, U, V, p, w, aG, aH, aI, W, X int32
	var aJ, aK, e, Y, Z, aa, ab, ac, j, ad, ae, af, ag, k, aL, q int32
	var x, ah, h, ai, aj, ak, r int32
	var aM int64
	_, _ = ar, aw
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	am = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 23327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+94797, b)
	a = m.M
a:
	ak = m.G1
	Fn7008(m, ak+23295, 661, ak+4278)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		r = h
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = h
	goto e
t:
	ax = m.G12
	if c == ax {
		goto i
	}
	ay = m.G11
	if c == ay {
		goto i
	}
	az = m.G5
	if c != az {
		goto u
	}
i:
	aA = m.G12
	J = base.B2i32(c == aA)
v:
	if J != 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto x
	}
	h = c
	goto b
y:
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
d:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
z:
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, at, b+64, int32(-2147483646), int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c != 0 {
		goto t
	}
	F = m.G1
	Fn7008(m, F+23295, 673, F+4278)
	a = m.M
	h = 0
	goto b
g:
	if l2 != 1 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		d = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
	d = n
	goto d
h:
	u = 0
	an = m.G1
	ao = Fn7196(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, an+23327, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < u {
		goto y
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 23327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+94797, b+32)
	a = m.M
	goto a
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
k:
	if 1073741823 < x {
		h = q
		goto b
	}
	ah = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = q
	goto b
c:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	q = k
	x = aL
	goto k
f:
	k = 0
	goto c
l:
	ag = m.G1
	Fn7008(m, ag+23295, 674, ag+4278)
	a = m.M
	goto f
u:
	I = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if I < 0 {
		goto l
	}
	J = I
	goto v
w:
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[227])))
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[228])))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if P == 0 {
		goto B
	}
	aC = m.T0[P].(func(*base.Module, int32, int32) int32)(m, v, O)
	a = m.M
	f = aC
C:
	if f == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
D:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aF, b+64, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if i == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[230])))
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[231])))
	if w != aG {
		goto F
	}
	W = 24
G:
	X = *(*int32)(unsafe.Add(a, uint32(p+W)))
	if X == 0 {
		goto n
	}
	aJ = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, U, -2147483646, 0)
	a = m.M
	e = aJ
H:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if e != 0 {
		goto I
	}
	ac = m.G1
	Fn7008(m, ac+23295, 674, ac+4278)
	a = m.M
	goto f
x:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	q = c
	x = L
	goto k
B:
	aD = m.Env.PyObject_GetAttr(m, v, O)
	a = m.M
	f = aD
	goto C
E:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	af = m.G1
	Fn7008(m, af+23295, 674, af+4278)
	a = m.M
	goto f
n:
	aK = m.Env.PyObject_VectorcallDict(m, p, U, int32(-2147483646), int32(0))
	a = m.M
	e = aK
	goto H
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aH&8 == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+28))
	W = aI
	goto G
I:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
	if j == 1073741823 {
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = e
	goto c
}
func Fn7339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[232])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 41438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+94797, b)
	a = m.M
a:
	aa = m.G1
	Fn7008(m, aa+41419, 1067, aa+4278)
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
	Fn7008(m, X+41419, 1073, X+4278)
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
	av = m.G21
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
	R = Fn7000(m, h, O, P, Q)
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
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, E, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	F = Fn7015(m, u)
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
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[222])))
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
	ae = Fn7196(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, ad+41438, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 41438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+94797, b+32)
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
func Fn7608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, az, b, y, z, e, aA, v, w, A, B, C, aB, aC, f, D int32
	var E, F, G, H, I, J, K, L, N, n, O, o, aD, aE, aF, g int32
	var aG, p, P, Q, R, S, c, aH, aI, aJ, aK, T, U, V, aL, W int32
	var aM, X, aN, aO, h, Y, q, Z, aP, aQ, r, aa, x, ab, d, aR int32
	var aS, aT, aU, ac, ad, ae, af, ag, aV, ah, aW, ai, aX, aY, aj, ak int32
	var al, am, an, j, k, ao, ap, aq, ar, i, s, as, at, au, av, t int32
	var aZ, a0, a1, aw, ax, ay, l int32
	var a2 int64
	_, _ = aF, a1
	u = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	y = 1
	if y < l2 {
		goto u
	}
	z = y
v:
	e = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if e == 0 {
		l = u
		goto b
	}
	aA = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
	if l2 == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
w:
	B = 1
	if l2 < B {
		goto y
	}
	C = B
z:
	aB = m.G1
	aC = Fn7595(m, l3, l1+l2<<2, b+64, b+76, C, v, aB+69176)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC < 0 {
		goto A
	}
	if 0 < l2 {
		g = f
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto B
	}
	E = l2
	F = D
C:
	if f == 0 {
		goto g
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto C
	}
	I = G
B:
	if uint32(l2+6) < 7 {
		g = f
		goto d
	}
	J = I + -1
D:
	if f == 0 {
		goto g
	}
	K = J + 8
	if K != 0 {
		J = K
		goto D
	}
	g = f
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aG == 0 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		c = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	c = p
h:
	aH = m.G12
	if c == aH {
		goto i
	}
	aI = m.G11
	if c == aI {
		goto i
	}
	aJ = m.G5
	if c != aJ {
		goto F
	}
i:
	aK = m.G12
	U = base.B2i32(c == aK)
G:
	if U != 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V < 1073741824 {
		x = c
		ab = V
		goto j
	}
	d = c
k:
	aR = m.G12
	if d == aR {
		goto l
	}
	aS = m.G11
	if d == aS {
		goto l
	}
	aT = m.G5
	if d != aT {
		goto I
	}
l:
	aU = m.G12
	ag = base.B2i32(d == aU)
J:
	if ag == 0 {
		goto m
	}
	aV = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[236])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ai == 0 {
		goto K
	}
	aX = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, g, ah, e)
	a = m.M
	aj = aX
L:
	if 0 <= aj {
		goto m
	}
	ak = 66
M:
	al = m.G1
	Fn7540(m, al+69095, ak, al+1033)
	a = m.M
	am = d
N:
	j = am
	k = 0
n:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j == 0 {
		i = k
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		i = k
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		i = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = k
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		l = i
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		l = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = i
b:
	m.G0 = b + 80
	return l
u:
	z = l2
	goto v
a:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ay = m.G1
	Fn7540(m, ay+69095, 62, ay+1033)
	a = m.M
	l = u
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 69176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+94797, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto O
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
y:
	C = l2
	goto z
A:
	if f == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+94797, b)
	a = m.M
	goto a
E:
	Q = 0
	R = Fn7604(m, e, Q)
	a = m.M
	if R != 0 {
		c = R
		goto h
	}
	S = m.G1
	Fn7540(m, S+69095, 63, S+1033)
	a = m.M
	i = Q
	goto c
m:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an <= 1073741823 {
		goto Q
	}
	j = d
	k = d
	goto n
q:
	am = 0
	goto N
r:
	af = m.G1
	Fn7540(m, af+69095, 64, af+1033)
	a = m.M
	goto q
F:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto r
	}
	U = T
	goto G
R:
	if 1073741823 < q {
		goto s
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ae = m.G1
	Fn7540(m, ae+69095, 64, ae+1033)
	a = m.M
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	d = x
	goto k
H:
	aL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[237])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if X == 0 {
		goto S
	}
	aN = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	h = aN
T:
	if h == 0 {
		goto r
	}
	Y = m.Env.PyObject_IsSubclass(m, c, h)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == -1 {
		goto R
	}
	if 1073741823 < q {
		goto t
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aP = m.G11
	aQ = m.G12
	if Y != 0 {
		goto U
	}
	r = aP
V:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		d = r
		goto k
	}
	x = r
	ab = aa
	goto j
S:
	aO = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	h = aO
	goto T
U:
	r = aQ
	goto V
I:
	ac = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ac {
		ag = ac
		goto J
	}
	ak = 65
	goto M
K:
	aY = m.Env.PyObject_SetAttr(m, g, ah, e)
	a = m.M
	aj = aY
	goto L
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
	j = d
	k = d
	goto n
}
func Fn7753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, c, P, aT, d, aU, aV, aW, aX, Q int32
	var aY, R, z, S, A, B, T, U, C, V, aZ, h, W, D, E, X int32
	var a0, Y, F, f, a1, a2, a3, q, G, Z, H, aa, a4, ab, I, ac int32
	var a5, ad, i, J, a6, K, a7, ae, af, ag, r, ah, ai, a8, a9, ba int32
	var aj, bb, bc, bd, j, ak, al, be, am, an, s, ao, ap, k, aq, ar int32
	var bf, L, t, as, at, bg, bh, l, au, av, aw, ax, ay, bi, az, bj int32
	var bk, bl, bm, bn, u, bo, N, aA, aB, bp, bq, br, bs, v, aC, aD int32
	var bt, bu, bv, bw, aE, aF, bx, O, g, n, aG, aH, aI, by, bz, bA int32
	var bB, bC, bD, bE, bF, o, p, w, bG, x, aJ, aK, y, aL, aM, e int32
	_, _, _, _ = bd, bh, bC, bG
	aN = m.G0
	b = aN - 64
	m.G0 = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aP)
	if aO == 0 {
		goto y
	}
	aQ = m.G1
	aR = m.G24
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+49784)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
z:
	aT = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	if l1 == d {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aW&64 == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if -1 < Q {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aY&64 == 0 {
		goto o
	}
	R = 1
	if l1 == d {
		h = R
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= S {
		goto C
	}
	W = 0
D:
	K = W
p:
	if K == 0 {
		goto E
	}
A:
	a7 = Fn7756(m, c)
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
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if 0 <= a7 {
		goto f
	}
a:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	aL = Fn7737(m, l0, y, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aL != 1 {
		goto F
	}
	e = aM
	goto b
f:
	bi = m.G5
	if l3 == bi {
		u = 0
		goto i
	}
	az = 0
	if l3 == az {
		u = az
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bk = m.G27
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+56043)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[238])))
	if a9 != ba {
		goto G
	}
	aj = Fn7753(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	k = aj
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto H
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	e = k
	goto b
g:
	a6 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = a6
	goto p
o:
	if Q&67108864 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto I
	}
	J = 0
s:
	K = J
	goto p
c:
	W = h
	goto D
B:
	C = l1
J:
	if C == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if V != d {
		C = V
		goto J
	}
	h = R
	goto c
C:
	A = z + 16
	B = S + -1
L:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(T == d)
	if T == d {
		h = U
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto L
	}
	h = U
	goto c
K:
	aZ = m.G18
	h = base.B2i32(d == aZ)
	goto c
I:
	E = d + 16
	X = D
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a0 {
		goto N
	}
	Y = X + -1
	if Y != 0 {
		E = E + 4
		X = Y
		goto M
	}
	F = 0
O:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a3&64 == 0 {
		goto d
	}
	q = 1
	if l1 == f {
		i = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Z < 1 {
		goto d
	}
	H = G + 16
	aa = Z
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == f {
		i = q
		goto e
	}
	ab = aa + -1
	if ab == 0 {
		goto d
	}
	H = H + 4
	aa = ab
	goto Q
N:
	J = 1
	goto s
e:
	J = i
	goto s
R:
	i = 0
	goto e
d:
	ad = F + 1
	if ad != D {
		F = ad
		goto O
	}
	goto R
P:
	I = l1
S:
	if I == 0 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ac != f {
		I = ac
		goto S
	}
	i = q
	goto e
T:
	a5 = m.G18
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn7742(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[239])))
	bd = m.Env.PyObject_GetOptionalAttr(m, c, bc, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto U
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	e = am
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto W
	}
	an = 1
X:
	s = Fn7744(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		k = s
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		k = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = s
	goto j
W:
	an = 2
	goto X
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = Fn7743(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn7737(m, l0, l, b+60)
	a = m.M
	if l == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 1 {
		e = ay
		goto b
	}
	Fn7738(m, au, ay, 0)
	a = m.M
	e = ax
	goto b
i:
	bo = m.G5
	if l2 == bo {
		goto Y
	}
	N = l2
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if aB&1073741824 == 0 {
		goto aa
	}
	if N != 0 {
		goto ab
	}
	o = l1
	p = 0
	w = aA
m:
	m.Env.PyErr_SetObject(m, w, o)
	a = m.M
	if u == 0 {
		goto ac
	}
	bG = m.Env.PyException_SetTraceback(m, o, u)
	a = m.M
ac:
	if p == 0 {
		goto a
	}
	x = p
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
Y:
	N = 0
	goto Z
aa:
	if -1 < aB {
		goto u
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bs&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if aC&1073741824 == 0 {
		aE = aC
		goto v
	}
	aD = 0
	if v != l1 {
		goto af
	}
	o = l2
	p = aD
	w = l1
	goto m
ab:
	bp = m.G1
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+52588)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+41824)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if by&64 == 0 {
		goto ag
	}
	o = n
	p = n
	w = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	g = O
	goto n
v:
	if aE&67108864 == 0 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		g = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
	g = l2
	goto n
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	aE = bw
	goto v
ae:
	bu = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bu
	goto x
af:
	bt = m.Env.PyObject_IsSubclass(m, v, l1)
	a = m.M
	switch bt + 1 {
	case 0:
		goto a
	case 1:
		goto ai
	default:
		o = l2
		p = aD
		w = v
		goto m
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bx = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bx
	goto x
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bz = m.G1
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+84572, b)
	a = m.M
	x = n
	goto ad
F:
	Fn7738(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn7852(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, n, T, U, V, W, X, x, h, Y, Z, aa, ab int32
	var ac, ad, y, i, ae, af, ag, ah, ai, aj, z, o, ak, al, am, an int32
	var ao, A, d, ap, aq, ar, as, at, au, av, B, e, aw, ax, ay, az int32
	var aA, aB, aC, C, f, aD, aE, aF, aG, aH, aI, aJ, D, g, aK, aL int32
	var aM, aN, aO, aP, aQ, E, p, aR, aS, aT, aU, aV, F, j, aW, aX int32
	var aY, aZ, a0, a1, G, k, a2, a3, a4, a5, a6, a7, H, q, a8, a9 int32
	var ba, bb, bc, I, l, bd, be, bf, bg, bh, bi, J, r, bj, bk, bl int32
	var bm, bn, K, s, bo, bp, bq, br, bs, L, N, O, u, P, v, Q int32
	var R, t int32
	S = m.G0
	b = S - 80
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	n = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	x = Fn7864(m, b+64, b+68, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[245]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	y = Fn7864(m, b+60, b+68, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	z = Fn7864(m, b+56, b+68, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	A = Fn7864(m, b+52, b+68, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	B = Fn7864(m, b+48, b+68, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	C = Fn7864(m, b+44, b+68, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	D = Fn7864(m, b+40, b+68, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271]))) = D
	if D == 0 {
		goto a
	}
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	E = Fn7864(m, b+36, b+68, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[276])))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[277])))
	F = Fn7864(m, b+32, b+68, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[278]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	G = Fn7864(m, b+28, b+68, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[283]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	H = Fn7864(m, b+24, b+68, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[288])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	I = Fn7864(m, b+20, b+68, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293])))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[294])))
	J = Fn7864(m, b+16, b+68, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[295]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[297])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[298])))
	K = Fn7864(m, b+12, b+68, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[299]))) = K
	if K == 0 {
		goto a
	}
	s = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[301])))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	L = Fn7864(m, b+8, b+68, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[303]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = 0
	if O == u {
		R = u
		goto c
	}
	t = u
b:
	m.G0 = b + 80
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = w
		goto b
	}
	v = -1
	Q = P + v
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		t = v
		goto b
	}
	R = v
	goto c
}
func Fn8009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, z, aq, l, A, r, B, s, C, ar, as, t, D, u, E int32
	var n, at, au, av, aw, ax, F, v, w, G, ay, H, I, x, f, g int32
	var az, aA, aB, aC, J, e, K, d, L, aD, aE, c, N, O, P, Q int32
	var R, aF, aG, h, S, T, aH, aI, U, V, W, X, Y, Z, aa, ab int32
	var y, ac, ad, ae, af, i, ag, ah, ai, aj, j, o, aJ, aK, aL, p int32
	var ak, al, q, am, an, ao, k int32
	var aM int64
	_, _ = av, aL
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aM = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 5597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+94797, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ao = m.G1
	Fn7941(m, ao+5561, 94, ao+1111)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 5597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+94797, b+32)
	a = m.M
	goto c
t:
	j = f + 2
	goto b
u:
	j = f + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483647), L)
	a = m.M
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
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
w:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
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
	if U == 0 {
		goto a
	}
	i = U
z:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if d == 0 {
		k = i
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		k = i
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = i
	goto e
p:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto A
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
B:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == 0 {
		j = v
		goto b
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto B
	}
	x = H
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = x
	g = b + 72 + x<<2
C:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		j = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA != 0 {
		goto D
	}
	j = f + 1
	goto b
q:
	aw = m.G1
	ax = Fn7981(m, l3, A, b+56, b+72, l2, l, aw+5597)
	a = m.M
	if ax < 0 {
		goto c
	}
	goto p
h:
	if l2 != 2 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ar = m.G1
	as = Fn7981(m, l3, A, b+56, b+72, l2, l, ar+5597)
	a = m.M
	if as < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
D:
	aB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aB == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aC == 0 {
		goto u
	}
	J = f + 4
	if J != 2 {
		f = J
		g = g + 16
		goto C
	}
	goto f
a:
	af = m.G1
	Fn7941(m, af+5561, 95, af+1111)
	a = m.M
	i = 0
	goto z
y:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto a
	}
	y = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ad = y
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac
I:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aL, b, aM, C, D, S, aN, aO, g, v, aP, aQ, aR, w, T int32
	var e, aS, aT, U, x, aU, aV, aW, V, W, X, Y, Z, h, aa, aX int32
	var aY, c, E, ab, ac, ad, aZ, ae, a0, a1, a2, a3, j, af, k, a4 int32
	var a5, d, a6, y, a7, a8, a9, ag, i, ba, bb, l, ah, ai, bc, bd int32
	var F, G, aj, ak, al, am, an, H, n, ao, o, ap, aq, ar, as, p int32
	var I, at, au, av, aw, z, q, r, s, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, J, t, K, L, N, O, aH, be, P, Q, A, aI, f int32
	var B, aJ, aK, u int32
	var bf int64
	_, _, _ = aR, aW, a3
	R = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aM = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	if l3 == R {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 47419
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 95378
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+94797, b+16)
	a = m.M
a:
	Z = m.G1
	Fn8063(m, Z+47409, 153, Z+1558)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		u = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		u = f
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		u = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto c
k:
	if 1073741823 < P {
		f = A
		goto b
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	if aI != 0 {
		f = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = A
	goto b
f:
	Fn8022(m, J)
	a = m.M
	Fn8022(m, L)
	a = m.M
	Fn8022(m, O)
	a = m.M
	Fn8022(m, K)
	a = m.M
	aH = m.G1
	Fn8063(m, aH+47409, N, aH+1558)
	a = m.M
	if t != 0 {
		goto u
	}
	f = 0
	goto b
l:
	J = aC
	t = 0
	K = aD
	L = aE
	N = aF
	O = aG
	goto f
m:
	aB = 0
	aC = aB
	aD = aB
	aE = ay
	aF = az
	aG = aA
	goto l
g:
	aa = 155
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[309])))
	c = m.Env.PyUnicode_Split(m, h, aY, int32(-1))
	a = m.M
	if c != 0 {
		goto v
	}
	E = 0
	aC = h
	aD = E
	aE = E
	aF = aa
	aG = E
	goto l
w:
	X = m.Env.PyObject_Str(m, e)
	a = m.M
	if X != 0 {
		h = X
		goto g
	}
	Y = 0
	ay = Y
	az = 155
	aA = Y
	goto m
x:
	if g == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = m.G20
	if aS != aT {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	h = e
	goto g
i:
	if l2 != 1 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	e = w
	goto h
j:
	aN = m.G1
	aO = Fn8248(m, l3, l1+l2<<2, b+72, b+68, l2, C, aN+47419)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO < 0 {
		goto x
	}
	if l2 != 0 {
		e = g
		goto h
	}
	if g != 0 {
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 47419
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 95378
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, v+94797, b+48)
	a = m.M
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto j
v:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G30
	if ad != aZ {
		ae = m.G1
		a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ae + 7334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
		a1 = m.G10
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, ae+24732, b)
		a = m.M
		ay = c
		az = aa
		aA = 0
		goto m
	}
	j = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af != -1 {
		goto A
	}
	q = j
	r = 156
	s = 0
d:
	ax = 0
	J = ax
	t = c
	K = ax
	L = q
	N = r
	O = s
	goto f
A:
	if af < 3 {
		goto B
	}
	k = 157
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[310])))
	d = Fn8058(m, a5)
	a = m.M
	if d == 0 {
		z = j
		goto e
	}
	a6 = m.G1
	y = m.Env.PyObject_Repr(m, e)
	a = m.M
	if y == 0 {
		q = j
		r = k
		s = d
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[311])))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = m.G20
	if a8 == a9 {
		i = y
		goto C
	}
	ag = Fn8249(m, y, a7)
	a = m.M
	if ag == 0 {
		q = j
		r = k
		s = d
		goto d
	}
	i = ag
C:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[312])))
	l = m.Env.PyUnicode_Concat(m, bb, i)
	a = m.M
	if l != 0 {
		goto D
	}
	J = 0
	t = c
	K = i
	L = j
	N = k
	O = d
	goto f
e:
	q = z
	r = k
	s = 0
	goto d
B:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto E
	}
	f = c
	goto b
D:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G21
	if bc == bd {
		goto F
	}
	an = b + 76
	H = 0
	n = d
	ao = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	o = Fn8056(m, n, an, ao)
	a = m.M
	Fn8022(m, H)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	p = 0
	if o == p {
		z = p
		goto e
	}
	I = 0
	Fn8097(m, o, I, I, I)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		z = p
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = p
	r = k
	s = 0
	goto d
F:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
H:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
I:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	an = b + 72
	H = G
	n = F
	ao = 2
	goto G
E:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	P = aw
	Q = c
	A = c
	goto k
u:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	P = be
	Q = t
	A = 0
	goto k
}
func Fn11134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, u, aA, i, G, v, H, w, I, x, J, y, K, aB, aC int32
	var z, L, A, N, B, O, C, P, j, aD, aE, aF, aG, aH, Q, R int32
	var D, S, E, aI, T, U, F, d, e, aJ, aK, aL, aM, V, W, c int32
	var X, Y, aN, aO, k, Z, aa, ab, ac, ad, ae, af, ag, f, ah, ai int32
	var l, aj, ak, n, al, am, o, an, ao, g, p, aP, aQ, aR, q, ap int32
	var aq, r, ar, as, s, at, au, t, av, aw, ax, h int32
	var ay, aS, aT int64
	_, _ = aF, aR
	az = m.G0
	b = az - 112
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24961
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+94797, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ax = m.G1
	Fn11033(m, ax+69146, 188, ax+2830)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 69176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24961
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+94797, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
y:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = f
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto A
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		g = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto B
	}
	F = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + F<<2
	e = F
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		g = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	aG = m.G1
	aH = Fn11118(m, l3, G, b+64, b+96, l2, i, aG+69176)
	a = m.M
	if aH < 0 {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aB = m.G1
	aC = Fn11118(m, l3, G, b+64, b+96, l2, i, aB+69176)
	a = m.M
	if aC < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aM == 0 {
		goto x
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
z:
	ag = m.G1
	Fn11033(m, ag+69146, 196, ag+2830)
	a = m.M
	f = 0
	goto q
}
func Fn11975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aB, b, aC, B, C, K, D, aD, aE, g, s, aF, aG, aH, t int32
	var L, n, N, u, O, aI, P, Q, o, aJ, v, aK, aL, aM, R, S int32
	var E, aN, T, U, V, W, X, Y, c, F, Z, aa, aO, w, ab, aP int32
	var aQ, aR, ac, x, ad, aS, ae, af, h, aT, aU, ag, ah, ai, aj, e int32
	var ak, al, aV, p, aW, aX, aY, aZ, a0, d, am, an, a1, a2, ao, q int32
	var y, ap, G, aq, ar, as, at, a3, z, H, au, i, j, k, av, f int32
	var l, aw, ax, A, ay, az, r int32
	var a4, aA, I int64
	_, _, _, _, _ = aH, aJ, aM, aR, aT
	J = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	aC = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	if l3 == J {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 66733
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 95378
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+94797, b+16)
	a = m.M
b:
	Y = m.G1
	Fn11778(m, Y+66670, 264, Y+2537)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		r = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		r = f
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	if az != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = f
	goto d
a:
	Fn11753(m, i)
	a = m.M
	av = m.G1
	Fn11778(m, av+66670, k, av+2537)
	a = m.M
	f = 0
	l = j
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
r:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if w != 0 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 16548
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, ab+55760, b)
	a = m.M
	i = 0
	j = c
	k = 265
	goto a
k:
	E = 0
	aN = *(*int32)(unsafe.Add(a, uint32(u)+152))
	T = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, u, E)
	a = m.M
	if T != 0 {
		c = T
		goto j
	}
	U = 264
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = E
		j = V
		k = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = E
	j = X
	k = U
	goto a
t:
	if g == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[318])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[319])))
	if O < 1 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aI != 16 {
		goto k
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[319]))) = Q
	o = *(*int32)(unsafe.Add(a, uint32(P+935412+Q<<2)+1496))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(o))) = aA
	aJ = m.Env.PyObject_Init(m, o, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
	goto j
g:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	n = t
	goto e
h:
	D = 0
	aD = m.G1
	aE = Fn11892(m, l3, l1+l2<<2, b+80, D, b+92, l2, B, aD+66733, D)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE < D {
		goto t
	}
	if l2 != 0 {
		n = g
		goto e
	}
	if g != 0 {
		n = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 66733
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 95378
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+94797, b+48)
	a = m.M
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	goto h
s:
	ac = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[320])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[321])))
	if ad < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aS != 28 {
		goto l
	}
	ae = m.G1
	af = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[321]))) = af
	h = *(*int32)(unsafe.Add(a, uint32(ae+935412+af<<2)+1532))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(h))) = I
	aT = m.Env.PyObject_Init(m, h, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = al + 1
y:
	aV = m.G2
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[322])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[323])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[324])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	d = Fn11977(m, aW, aV+6500, aX, e, aY, aZ, a0)
	a = m.M
	if d == 0 {
		q = e
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G31
	if a1 != a2 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao <= 1073741823 {
		goto A
	}
	f = d
	l = c
	goto c
n:
	if 1073741823 < H {
		f = z
		l = c
		goto c
	}
	au = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = z
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = z
	l = c
	goto c
z:
	at = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if at == 0 {
		i = d
		j = c
		k = 265
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	z = at
	H = a3
	goto n
A:
	as = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	z = d
	H = as
	goto n
f:
	y = 265
	ap = m.G1
	Fn11778(m, ap+31653, y, ap+2537)
	a = m.M
	G = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		i = G
		j = c
		k = y
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		i = G
		j = c
		k = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = G
	j = c
	k = y
	goto a
l:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ag = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if ag != 0 {
		e = ag
		goto w
	}
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		q = ah
		goto f
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	q = aj
	goto f
}
func Fn11987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aB, b, aC, C, D, K, E, aD, aE, g, s, aF, aG, aH, t int32
	var L, n, N, u, O, aI, P, Q, o, aJ, v, aK, aL, aM, R, S int32
	var F, aN, T, U, V, W, X, Y, c, G, Z, aa, aO, w, ab, aP int32
	var aQ, aR, ac, x, ad, aS, ae, af, h, aT, aU, ag, ah, ai, aj, e int32
	var ak, al, aV, p, aW, aX, aY, aZ, a0, d, am, an, a1, a2, ao, q int32
	var y, ap, H, aq, ar, as, at, a3, z, I, au, i, j, k, av, f int32
	var l, aw, ax, A, ay, az, r int32
	var a4, aA, B int64
	_, _, _, _, _ = aH, aJ, aM, aR, aT
	J = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	aC = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	if l3 == J {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 66733
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 95378
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+94797, b+16)
	a = m.M
b:
	Y = m.G1
	Fn11778(m, Y+66704, 295, Y+2537)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		r = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		r = f
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	if az != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = f
	goto d
a:
	Fn11753(m, i)
	a = m.M
	av = m.G1
	Fn11778(m, av+66704, k, av+2537)
	a = m.M
	f = 0
	l = j
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
r:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if w != 0 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 18391
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, ab+55760, b)
	a = m.M
	i = 0
	j = c
	k = 296
	goto a
k:
	F = 0
	aN = *(*int32)(unsafe.Add(a, uint32(u)+152))
	T = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, u, F)
	a = m.M
	if T != 0 {
		c = T
		goto j
	}
	U = 295
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = F
		j = V
		k = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = F
	j = X
	k = U
	goto a
t:
	if g == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[327])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[328])))
	if O < 1 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aI != 16 {
		goto k
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[328]))) = Q
	o = *(*int32)(unsafe.Add(a, uint32(P+935412+Q<<2)+1604))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(o))) = aA
	aJ = m.Env.PyObject_Init(m, o, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
	goto j
g:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	n = t
	goto e
h:
	E = 0
	aD = m.G1
	aE = Fn11892(m, l3, l1+l2<<2, b+80, E, b+92, l2, C, aD+66733, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE < E {
		goto t
	}
	if l2 != 0 {
		n = g
		goto e
	}
	if g != 0 {
		n = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 66733
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 95378
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+94797, b+48)
	a = m.M
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto h
s:
	ac = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[329])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[330])))
	if ad < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aS != 32 {
		goto l
	}
	ae = m.G1
	af = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[330]))) = af
	h = *(*int32)(unsafe.Add(a, uint32(ae+935412+af<<2)+1640))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(h))) = B
	aT = m.Env.PyObject_Init(m, h, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = al + 1
y:
	aV = m.G2
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[322])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[331])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[324])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[332])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	d = Fn11977(m, aW, aV+6501, aX, e, aY, aZ, a0)
	a = m.M
	if d == 0 {
		q = e
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G31
	if a1 != a2 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao <= 1073741823 {
		goto A
	}
	f = d
	l = c
	goto c
n:
	if 1073741823 < I {
		f = z
		l = c
		goto c
	}
	au = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = z
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = z
	l = c
	goto c
z:
	at = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if at == 0 {
		i = d
		j = c
		k = 296
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	z = at
	I = a3
	goto n
A:
	as = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	z = d
	I = as
	goto n
f:
	y = 296
	ap = m.G1
	Fn11778(m, ap+31695, y, ap+2537)
	a = m.M
	H = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		i = H
		j = c
		k = y
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		i = H
		j = c
		k = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = H
	j = c
	k = y
	goto a
l:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ag = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if ag != 0 {
		e = ag
		goto w
	}
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		q = ah
		goto f
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	q = aj
	goto f
}
