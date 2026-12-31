//go:build !arm64 && !amd64

package p126

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p125"
	"unsafe"
)

func Fn277(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, B, ax, s, t, C, u, ay, az, D, aA, E, aB, F, v int32
	var aC, k, aD, aE, aF, l, G, H, w, I, aG, J, aH, K, x, L int32
	var aI, aJ, y, aK, h, N, n, aL, aM, aN, o, O, P, Q, R, aO int32
	var aP, aQ, S, c, aR, aS, z, A, T, U, V, W, f, i, X, Y int32
	var Z, d, aa, ab, ac, ad, ae, aT, e, af, aU, aV, p, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, g, q, as, at, r, au, av int32
	var j int32
	var aW int64
	_, _ = aF, aN
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aW = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 73198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+106331, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	Q = m.G1
	Fn277(m, Q+73194, 278, Q+2009)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		j = g
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		j = g
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = g
	goto c
a:
	ar = m.G1
	Fn277(m, ar+73194, 283, ar+2009)
	a = m.M
	g = 0
	goto f
h:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G32
	if aR == aS {
		goto t
	}
	f = 0
	i = c
	X = b + 68
	Y = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Z = 0
	d = Fn261(m, i, X, Y, Z)
	a = m.M
	if f == Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aT = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[7])))
	if e == ae {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
w:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[8])))
	p = m.Env.PyObject_Vectorcall(m, aV, b+68, int32(-2147483647), e)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if p == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		g = am
		goto f
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	g = ao
	goto f
x:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto y
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	S = Fn278(m, y)
	a = m.M
	if S == 0 {
		goto a
	}
	c = S
	goto h
j:
	L = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, y, aK)
	a = m.M
	if h == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
	goto h
k:
	if l2 != 1 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aG = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < J {
		goto A
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = J + 1
A:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	x = K
	goto j
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	u = 0
	ay = m.G1
	az = Fn411(m, l3, l1+l2<<2, b+64, u, b+56, l2, s, ay+73198, u)
	a = m.M
	if az < u {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D != 0 {
		v = D
		goto B
	}
	aA = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < E {
		goto C
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = E + 1
C:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	v = F
B:
	if l2 != 0 {
		x = v
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		x = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106951
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, k+106331, b+32)
	a = m.M
	goto d
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	goto l
t:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	f = A
	i = z
	X = b + 64
	Y = 2
	goto u
v:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[9])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[10])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[11])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[10]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[10])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[10])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[10]))) = aF + 1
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
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[13])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[14]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[14])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[14])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14]))) = aF + 1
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
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, S, b, T, l, n, q, U, V, e, g, W, X, Y, h, r int32
	var c, Z, s, aa, t, u, ab, ac, d, v, w, x, y, ad, ae, f int32
	var z, o, A, B, C, af, ag, D, E, F, ah, G, ai, H, I, i int32
	var aj, ak, al, J, K, am, L, an, N, ao, O, j, P, Q, R, k int32
	var ap int64
	_, _ = Y, al
	p = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	T = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == p {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 81069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, i+106331, b)
	a = m.M
a:
	R = m.G1
	Fn619(m, R+80877, 65, R+2155)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		k = j
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	O = m.G1
	Fn619(m, O+80877, 65, O+2155)
	a = m.M
	j = 0
	goto h
i:
	am = m.G42
	L = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < L {
		goto b
	}
	an = m.G42
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = N
	if N != 0 {
		goto b
	}
	ao = m.G42
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto b
o:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	Z = m.G42
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto p
	}
	aa = m.G42
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
p:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
q:
	u = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ac, b+56, int32(-2147483646), int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
r:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		B = o
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto e
	}
	B = A
s:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	D = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < F {
		goto k
	}
	ah = m.G42
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = G
	if G != 0 {
		goto k
	}
	ai = m.G42
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if E == 0 {
		goto b
	}
	j = E
	goto h
f:
	if l2 != 1 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto c
g:
	U = m.G1
	V = Fn705(m, l3, l1+l2<<2, b+56, b+52, l2, l, U+81069)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V < 0 {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 81069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+106331, b+32)
	a = m.M
	goto a
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aC, b, aD, x, y, E, aE, aF, i, r, aG, aH, aI, s, F int32
	var c, G, aJ, H, aK, I, aL, t, aM, aN, aO, J, K, aP, d, L int32
	var aQ, N, aR, O, aS, aT, P, aU, aV, aW, aX, Q, R, e, S, T int32
	var U, V, W, aY, z, aZ, l, X, Y, a0, a1, a2, Z, f, a3, a4 int32
	var A, B, aa, ab, ac, ad, j, n, ae, af, o, ag, ah, ai, aj, C int32
	var ak, k, u, al, am, an, ao, ap, aq, ar, as, at, au, av, g, h int32
	var aw, v, p, ax, ay, w, az, aA, aB, q int32
	var a5 int64
	_, _ = aI, aO
	D = 0
	aC = m.G0
	b = aC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == D {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 44899
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106951
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+106331, b)
	a = m.M
b:
	aB = m.G1
	Fn619(m, aB+44878, 67, aB+2155)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
i:
	L = 68
	if d == 0 {
		g = c
		h = L
		goto a
	}
	aQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aR)+64))
	if O == 0 {
		goto u
	}
	aS = m.G1
	aT = m.Env.Py_EnterRecursiveCall(m, aS+14034)
	a = m.M
	if aT != 0 {
		goto d
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		e = P
		goto j
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		goto d
	}
	aV = m.G1
	aW = m.G24
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+53150)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		g = c
		h = L
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 68
	if ar != 0 {
		g = c
		h = as
		goto a
	}
	at = d
	au = c
	av = as
v:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = au
	h = av
a:
	aw = m.G1
	Fn619(m, aw+44878, h, aw+2155)
	a = m.M
	v = g
	p = 0
w:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		q = p
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
x:
	aP = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = aP
	goto i
y:
	if i == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
z:
	aJ = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if I == 0 {
		goto x
	}
	aL = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = aL
	goto i
g:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto e
h:
	aE = m.G1
	aF = Fn705(m, l3, l1+l2<<2, b+56, b+52, l2, x, aE+44899)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF < 0 {
		goto y
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 44899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106951
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+106331, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto h
j:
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
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, z, aZ)
	a = m.M
	if l == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	f = l
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = m.G32
	if a3 == a4 {
		goto D
	}
	j = 0
	n = f
	ae = b + 60
	af = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	o = Fn611(m, n, ae, af)
	a = m.M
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
f:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	C = 69
	if o != 0 {
		goto F
	}
	g = e
	h = C
	goto a
u:
	Q = 0
	R = m.Env.PyObject_Call(m, d, N, Q)
	a = m.M
	if R == Q {
		goto d
	}
	e = R
	goto j
p:
	g = e
	h = 69
	goto a
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto G
	}
	a0 = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, Y, a1)
	a = m.M
	if a2 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Z = Fn622(m, z)
	a = m.M
	if Z == 0 {
		goto p
	}
	f = Z
	goto n
D:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
H:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
I:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	j = B
	n = A
	ae = b + 56
	af = 2
	goto E
F:
	ak = 0
	k = m.Env.PyList_New(m, ak)
	a = m.M
	if k == ak {
		goto J
	}
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
		*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
		v = e
		p = u
		goto w
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if k == 0 {
		g = e
		h = C
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(an <= 1073741823) {
		g = e
		h = C
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	ap = 69
	if ao != 0 {
		g = e
		h = ap
		goto a
	}
	at = k
	au = e
	av = ap
	goto v
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, D, ax, v, w, E, x, F, ay, az, G, aA, i, H, y int32
	var aB, j, aC, aD, aE, k, I, J, l, K, z, A, L, aF, n, N int32
	var g, aG, O, o, aH, P, aI, e, aJ, Q, R, S, aK, aL, aM, p int32
	var T, U, V, aN, W, X, d, aO, aP, aQ, Y, Z, aa, q, B, aR int32
	var aS, aT, ab, ac, aU, aV, c, ad, ae, af, ag, ah, aW, aX, r, ai int32
	var C, aj, ak, al, am, an, ao, ap, aq, s, ar, f, t, as, at, u int32
	var au, av, h int32
	var aY int64
	_, _, _ = aE, aJ, aM
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 86808
	aJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	Q = e + 7696
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto v
	}
	R = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto x
	}
	S = e + 29040
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+106331, b)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	V = m.G1
	Fn2071(m, V+83683, 547, V+2406)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
l:
	X = 0
	if X <= W {
		goto z
	}
	s = 548
f:
	ar = m.G1
	Fn2071(m, ar+83683, s, ar+2406)
	a = m.M
	f = X
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		h = f
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		h = f
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = f
	goto b
A:
	aN = m.Env.PyObject_SetAttr(m, o, O, g)
	a = m.M
	W = aN
	goto l
c:
	aG = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if P == 0 {
		goto A
	}
	aI = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, o, O, g)
	a = m.M
	W = aI
	goto l
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto n
	case 1:
		goto B
	default:
		goto s
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	ay = m.G1
	az = Fn2161(m, l3, l1+l2<<2, b+64, b+56, l2, v, ay+86808)
	a = m.M
	if az < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G != 0 {
		y = G
		goto C
	}
	aA = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28])))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	y = i
C:
	if l2 != 0 {
		g = y
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aB != 0 {
		g = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106951
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, j+106331, b+32)
	a = m.M
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	goto j
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if z != 0 {
		g = z
		goto c
	}
	aF = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[28])))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto c
B:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	z = l
	goto n
t:
	Q = e + 8377
	goto u
v:
	R = 1
	goto w
x:
	S = e + 106951
	goto y
z:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		aO = m.G1
		aP = m.G6
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
		m.Env.PyErr_SetString(m, aQ, aO+52997)
		a = m.M
		s = 549
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[30])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	if B != aR {
		goto K
	}
	ab = 24
L:
	ac = *(*int32)(unsafe.Add(a, uint32(q+ab)))
	if ac == 0 {
		goto o
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Z, -2147483646, 0)
	a = m.M
	c = aU
M:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	af = 549
	if c == 0 {
		s = af
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
N:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto h
	}
	C = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		ak = C
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj
O:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if r == 0 {
		s = af
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		f = ao
		goto m
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	f = aq
	goto m
o:
	aV = m.Env.PyObject_VectorcallDict(m, q, Z, int32(-2147483646), int32(0))
	a = m.M
	c = aV
	goto M
K:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aS&8 == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ab = aT
	goto L
}
func Fn2384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, av, b, aw, v, w, A, x, ax, ay, g, s, az, aA, aB, t int32
	var B, c, aC, d, C, aD, D, aE, E, aF, u, aG, aH, aI, F, G int32
	var aJ, e, H, I, aK, J, aL, K, aM, aN, f, L, N, aO, O, aP int32
	var P, aQ, aR, h, Q, aS, R, aT, S, aU, aV, o, aW, aX, i, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, aY, ad, ae, aZ, a0, a1, a2 int32
	var af, ag, ah, j, k, l, ai, aj, ak, al, am, an, ao, ap, n, aq int32
	var y, ar, p, q, as, at, au, r int32
	var a3 int64
	_, _, _ = aB, aI, a2
	z = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aw = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	if l3 == z {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 106951
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, u+106331, b+16)
	a = m.M
a:
	au = m.G1
	Fn2266(m, au+89805, 130, au+777)
	a = m.M
	r = 0
c:
	m.G0 = b + 96
	return r
i:
	H = 132
	I = 0
	if e != 0 {
		goto s
	}
	j = 0
	k = I
	l = H
d:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if k == 0 {
		n = l
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		n = l
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		n = l
		goto b
	}
	ao = k
	ap = l
t:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	n = ap
b:
	aq = m.G1
	Fn2266(m, aq+89805, n, aq+777)
	a = m.M
	y = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == y {
		r = y
		goto c
	}
	p = y
	q = ar
k:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		r = p
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = p
	goto c
u:
	aJ = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	e = aJ
	goto i
v:
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	aC = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34])))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
w:
	aD = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[35])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if E == 0 {
		goto u
	}
	aF = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = aF
	goto i
g:
	if l2 != 1 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	c = t
	goto f
h:
	x = 0
	ax = m.G1
	ay = Fn2356(m, l3, l1+l2<<2, b+80, x, b+76, l2, v, ax+90286, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < x {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 106951
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+106331, b+48)
	a = m.M
	goto a
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
s:
	aK = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[36])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if K == 0 {
		goto z
	}
	aM = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	f = aM
A:
	if f == 0 {
		j = e
		k = I
		l = H
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[37])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if P == 0 {
		goto B
	}
	aQ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	h = aQ
C:
	Q = 133
	if h != 0 {
		goto D
	}
	j = 0
	k = f
	l = Q
	goto d
z:
	aN = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	f = aN
	goto A
B:
	aR = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	h = aR
	goto C
D:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[38])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto E
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	o = aU
F:
	if o != 0 {
		goto G
	}
	j = h
	k = f
	l = Q
	goto d
E:
	aV = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	o = aV
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aX, b+80, int32(-2147483644), int32(0))
	a = m.M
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
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ab = 131
	if i == 0 {
		n = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = m.G33
	if ac == aY {
		p = i
		q = c
		goto k
	}
	ad = m.G5
	if i == ad {
		p = ad
		q = c
		goto k
	}
	ae = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, ae+28805, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		n = ab
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 131
	if ag != 0 {
		n = ah
		goto b
	}
	ao = i
	ap = ah
	goto t
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+57901)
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
	aT = m.G35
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
	a7 = Fn2488(m, c)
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
	aL = Fn2469(m, l0, y, b+32)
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
	bk = m.G28
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+67707)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[40])))
	if a9 != ba {
		goto G
	}
	aj = Fn2485(m, c, l1, l2, l3)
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
	aZ = m.G23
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
	a5 = m.G23
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn2474(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[41])))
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
	s = Fn2476(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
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
	bh = Fn2475(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn2469(m, l0, l, b+60)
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
	Fn2470(m, au, ay, 0)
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
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+61258)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+48016)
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
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+96501, b)
	a = m.M
	x = n
	goto ad
F:
	Fn2470(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106951
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+106331, b)
	a = m.M
b:
	aw = m.G1
	Fn3552(m, aw+11031, 168, aw+3459)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[44])))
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
	aN = m.G26
	if e == aN {
		goto j
	}
	aO = m.G14
	if e == aO {
		goto j
	}
	aP = m.G5
	if e != aP {
		goto u
	}
j:
	aQ = m.G26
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
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[45])))
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[46])))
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
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[43])))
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
	aA = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, s, az+11061)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 11061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+106331, b+32)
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
	Fn3552(m, as+11031, ar, as+3459)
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
	Fn3552(m, ap+11031, g, ap+3459)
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
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[43])))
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
	a0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a1 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[47])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[48])))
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
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, V, aU)
	a = m.M
	if aV != 0 {
		goto J
	}
	g = 170
	goto a
p:
	W = Fn3555(m, w)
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
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a4 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 17699
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106951
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+106331, b)
	a = m.M
c:
	aC = m.G1
	Fn3724(m, aC+17678, 26, aC+1218)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az + 17699
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, az+106907, b+64)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 17699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106951
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+106331, b+32)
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
	O = Fn3763(m, y, b+88, v, b+84)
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
	aI = Fn3764(m, l3, b+88, b+80, l2, l)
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
	Fn3724(m, aw+17678, 27, aw+1218)
	a = m.M
	f = 0
	goto j
r:
	ac = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[52])))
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
	aX = m.G32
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
	aq = Fn3722(m, j, an, ao, ap)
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
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, ae, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	af = Fn3725(m, D)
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
func Fn4597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a4 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 29040
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+106331, b)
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
	Fn4497(m, ax+91064, 72, ax+1938)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 91595
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+106331, b+32)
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
	aM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[55])))
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[56])))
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
	ab = m.G14
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		F = ab
		goto y
	}
	ad = m.G14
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
	aG = Fn4584(m, l3, J, b+56, b+72, l2, q, aF+91595)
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
	aB = Fn4584(m, l3, J, b+56, b+72, l2, q, aA+91595)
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
	Fn4479(m, G)
	a = m.M
	an = m.G1
	Fn4497(m, an+91064, 73, an+1938)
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
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, W, aP)
	a = m.M
	if aQ == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn4500(m, E)
	a = m.M
	if X == 0 {
		goto j
	}
	e = X
	goto m
x:
	aR = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[57])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[57])))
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
	aZ = m.G14
	a0 = m.G26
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
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 71239
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+106331, b)
	a = m.M
a:
	av = m.G1
	Fn4497(m, av+71211, 166, av+1938)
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
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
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
	aS = m.G32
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
	l = Fn4495(m, k, X, Y)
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
	aU = m.G32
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
	aj = Fn4495(m, n, ah, ai)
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
	F = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		f = F
		goto d
	}
	H = m.G14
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
	az = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, u, ay+71239)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+106331, b+32)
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
	Fn4497(m, as+71211, 169, as+1938)
	a = m.M
	f = 0
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto D
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, N, aK)
	a = m.M
	if aL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	O = Fn4500(m, w)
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
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn4500(m, x)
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
func Fn4610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 71284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+106331, b)
	a = m.M
a:
	av = m.G1
	Fn4497(m, av+71256, 196, av+1938)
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
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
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
	aS = m.G32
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
	l = Fn4495(m, k, X, Y)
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
	aU = m.G32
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
	aj = Fn4495(m, n, ah, ai)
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
	F = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		f = F
		goto d
	}
	H = m.G14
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
	az = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, u, ay+71284)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+106331, b+32)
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
	Fn4497(m, as+71256, 199, as+1938)
	a = m.M
	f = 0
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto D
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, N, aK)
	a = m.M
	if aL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	O = Fn4500(m, w)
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
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn4500(m, x)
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
func Fn4612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 71335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+106331, b)
	a = m.M
a:
	av = m.G1
	Fn4497(m, av+71307, 234, av+1938)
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
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[61])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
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
	aS = m.G32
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
	l = Fn4495(m, k, X, Y)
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
	aU = m.G32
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
	aj = Fn4495(m, n, ah, ai)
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
	F = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		f = F
		goto d
	}
	H = m.G14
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
	az = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, u, ay+71335)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+106331, b+32)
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
	Fn4497(m, as+71307, 237, as+1938)
	a = m.M
	f = 0
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto D
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, N, aK)
	a = m.M
	if aL == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	O = Fn4500(m, w)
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
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn4500(m, x)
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
func Fn6581(m *base.Module, l0 int32) {
	a := m.M
	var aD, aE, aF, aG, aH, aI, aJ, b, C, D, c, E, F, d, G, H int32
	var e, I, J, f, K, L, g, N, O, h, P, Q, i, R, S, j int32
	var T, U, k, V, W, l, X, Y, n, Z, aa, o, ab, ac, p, ad int32
	var ae, q, af, ag, r, ah, ai, s, aj, ak, t, al, am, u, an, ao int32
	var v, ap, aq, w, ar, as, x, at, au, y, av, aw, z, ax, ay, A int32
	var az, aA, aK, aB, B, aL, aC, aM int32
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+196))
	if aE == 0 {
		goto a
	}
	aF = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aF != 0 {
		goto a
	}
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if aI != aG+3480 {
		goto a
	}
	aJ = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aJ != 0 {
		goto A
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	if 7 < B {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if aL != 108 {
		goto B
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[62]))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(aC+958820+B<<2)+uint32(_consts[63]))) = l0
	return
A:
	return
B:
	aM = *(*int32)(unsafe.Add(a, uint32(aB)+160))
	m.T0[aM].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto A
}
func Fn6596(m *base.Module, l0 int32) {
	a := m.M
	var aA, aB, aC, aD, aE, aF, aG, b, B, C, c, D, E, d, F, G int32
	var e, H, I, f, J, K, g, L, N, h, O, P, i, Q, R, j int32
	var S, T, k, U, V, l, W, X, n, Y, Z, o, aa, ab, p, ac int32
	var ad, q, ae, af, r, ag, ah, s, ai, aj, t, ak, al, u, am, an int32
	var v, ao, ap, w, aq, ar, x, as, at, y, au, av, z, aw, ax, aH int32
	var ay, A, aI, az, aJ int32
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+196))
	if aB == 0 {
		goto a
	}
	aC = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aC != 0 {
		goto a
	}
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if aF != aD+3486 {
		goto a
	}
	aG = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aG != 0 {
		goto z
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	aH = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64])))
	if 7 < A {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if aI != 112 {
		goto A
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[64]))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(az+958820+A<<2)+uint32(_consts[65]))) = l0
	return
z:
	return
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(ay)+160))
	m.T0[aJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto z
}
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, av, b, aw, u, v, C, w, ax, ay, e, r, az, aA, aB, s int32
	var D, d, E, F, aC, x, aD, h, G, t, aE, aF, aG, H, I, J int32
	var aH, aI, aJ, K, L, f, i, j, N, O, P, Q, aK, aL, c, R int32
	var S, T, U, V, W, X, Y, aM, y, aN, k, Z, aa, aO, aP, aQ int32
	var ab, g, aR, aS, l, ac, ad, ae, af, ag, ah, ai, aj, ak, aT, n int32
	var al, am, z, an, ao, ap, aq, ar, A, as, o, p, at, au, q int32
	var aU int64
	_, _ = aB, aG
	B = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	aw = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == B {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55684
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106951
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+106331, b)
	a = m.M
b:
	L = m.G1
	Fn6255(m, L+55668, 1015, L+2714)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
d:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		q = o
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto c
a:
	ar = m.G1
	Fn6255(m, ar+55668, 1016, ar+2714)
	a = m.M
	A = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == A {
		q = A
		goto c
	}
	o = A
	p = as
	goto d
i:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aL, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
x:
	Y = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[70])))
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, y, aN)
	a = m.M
	if k == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		g = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	g = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if l == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ak = m.G26
	aT = m.G14
	if l == ak {
		goto z
	}
	n = aT
A:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		o = n
		p = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	o = n
	p = d
	goto d
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto s
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if j == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q == 0 {
		aq = j
		goto i
	}
	goto a
e:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto w
	}
	j = f
	goto r
B:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto C
	}
	aH = m.G20
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, J, aI)
	a = m.M
	if aJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	K = Fn6258(m, x)
	a = m.M
	if K != 0 {
		f = K
		goto e
	}
D:
	j = 0
	goto r
E:
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
F:
	F = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[67])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aC, x, aD)
	a = m.M
	if h == 0 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		f = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	f = h
	goto e
g:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto f
h:
	w = 0
	ax = m.G1
	ay = Fn6687(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, ax+55684, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay < w {
		goto E
	}
	if l2 != 0 {
		d = e
		goto f
	}
	if e != 0 {
		d = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 55684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106951
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106331, b+32)
	a = m.M
	goto b
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto h
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto a
	}
	z = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		ao = z
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	ao = an
I:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	aq = c
	goto i
y:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto J
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, aa, aP)
	a = m.M
	if aQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ab = Fn6258(m, y)
	a = m.M
	if ab == 0 {
		goto t
	}
	g = ab
	goto m
z:
	n = ak
	goto A
}
func Fn6835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aq, b, ar, u, v, A, w, as, at, g, p, au, av, aw, q int32
	var B, e, C, D, ax, ay, f, E, F, G, az, x, aA, l, H, r int32
	var aB, aC, aD, I, J, K, aE, aF, aG, L, h, N, O, P, Q, R int32
	var S, aH, T, aI, U, aJ, aK, c, aL, aM, aN, aO, V, W, i, X int32
	var aP, y, Y, aQ, aR, d, aS, aT, Z, aa, ab, aU, aV, n, ac, s int32
	var ad, ae, af, ag, ah, ai, aj, ak, j, al, am, k, t, an, ao, ap int32
	var o int32
	var aW int64
	_, _ = aw, aD
	z = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ar = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == z {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 106951
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+106331, b)
	a = m.M
a:
	ap = m.G1
	Fn6255(m, ap+61655, 1733, ap+2714)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = k
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		o = k
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = k
	goto e
c:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		k = j
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		k = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = j
	goto f
l:
	j = 0
	goto c
g:
	ak = m.G1
	Fn6255(m, ak+61655, 1735, ak+2714)
	a = m.M
	goto l
v:
	aj = m.G1
	Fn6255(m, aj+61655, 1734, aj+2714)
	a = m.M
	k = 0
	goto f
h:
	N = m.Env.PyObject_IsInstance(m, f, h)
	a = m.M
	if N == -1 {
		s = h
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if N != 0 {
		goto w
	}
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		j = Q
		goto c
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	j = S
	goto c
x:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto y
	}
	aE = m.G20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, K, aF)
	a = m.M
	if aG == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	L = Fn6258(m, x)
	a = m.M
	if L == 0 {
		goto g
	}
	h = L
	goto h
z:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
A:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto o
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto v
	}
	G = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, az, x, aA)
	a = m.M
	if l == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	h = l
	goto h
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto i
k:
	w = 0
	as = m.G1
	at = Fn6687(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, as+61671, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at < w {
		goto z
	}
	if l2 != 0 {
		e = g
		goto i
	}
	if g != 0 {
		e = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 61671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+106331, b+32)
	a = m.M
	goto a
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto k
b:
	ai = m.G1
	Fn6255(m, ai+61655, 1735, ai+2714)
	a = m.M
	goto l
p:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
D:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto b
	}
	ah = c
	goto p
m:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae == 0 {
		ah = s
		goto p
	}
	goto b
w:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[74])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if U == 0 {
		goto E
	}
	aJ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	c = aJ
F:
	if c == 0 {
		goto g
	}
	aL = m.G26
	if c == aL {
		goto q
	}
	aM = m.G14
	if c == aM {
		goto q
	}
	aN = m.G5
	if c != aN {
		goto G
	}
q:
	aO = m.G26
	W = base.B2i32(c == aO)
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 0 {
		goto I
	}
	if 1073741823 < i {
		goto r
	}
	X = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aP = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[75])))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		d = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[75])))
	d = aR
d:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[76])))
	Z = m.Env.PySequence_Contains(m, d, aT)
	a = m.M
	if Z < 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aU = m.G14
	aV = m.G26
	if Z == 1 {
		goto K
	}
	n = aU
L:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
	j = n
	goto c
E:
	aK = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	c = aK
	goto F
G:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if V < 0 {
		goto D
	}
	W = V
	goto H
I:
	if 1073741823 < i {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		d = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto d
J:
	if d == 0 {
		goto b
	}
	s = d
	goto m
K:
	n = aV
	goto L
}
func Fn6845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, az, v, w, D, x, aA, aB, g, s, aC, aD, aE, t int32
	var E, d, F, G, aF, y, aG, l, H, u, aH, aI, aJ, I, J, K int32
	var aK, aL, aM, L, N, h, n, o, O, P, Q, R, S, T, aN, aO int32
	var c, U, V, W, X, Y, Z, aa, ab, ac, aP, z, aQ, p, ad, ae int32
	var aR, aS, aT, af, k, aU, aV, aW, e, ag, ah, ai, aj, ak, al, q int32
	var am, an, A, ao, ap, aq, ar, as, at, f, au, B, av, i, j, aw int32
	var ax, r int32
	var aX int64
	_, _ = aE, aJ
	C = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	az = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == C {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 57564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 106951
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+106331, b)
	a = m.M
b:
	N = m.G1
	Fn6255(m, N+57548, 1793, N+2714)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		r = i
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = i
	goto d
a:
	au = m.G1
	Fn6255(m, au+57548, f, au+2714)
	a = m.M
	B = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == B {
		r = B
		goto d
	}
	i = B
	j = av
	goto c
i:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = at
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483645), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aa = 1794
	if c == 0 {
		f = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
w:
	ac = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[67])))
	z = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[77])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aP, z, aQ)
	a = m.M
	if p == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		k = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	k = p
m:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if e == 0 {
		f = aa
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= q {
		i = e
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		i = e
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		i = e
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = e
	j = d
	goto c
q:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	Q = 1794
	if o == 0 {
		f = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		f = Q
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	T = 1794
	if S == 0 {
		as = o
		at = T
		goto i
	}
	f = T
	goto a
e:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto v
	}
	o = h
	goto q
y:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto z
	}
	aK = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, K, aL)
	a = m.M
	if aM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	L = Fn6258(m, y)
	a = m.M
	if L != 0 {
		h = L
		goto e
	}
A:
	o = 0
	goto q
B:
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
C:
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[68])))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aF, y, aG)
	a = m.M
	if l == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		h = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	h = l
	goto e
g:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	d = t
	goto f
h:
	x = 0
	aA = m.G1
	aB = Fn6687(m, l3, l1+l2<<2, b+64, x, b+60, l2, v, aA+57564, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < x {
		goto B
	}
	if l2 != 0 {
		d = g
		goto f
	}
	if g != 0 {
		d = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 57564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106951
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+106331, b+32)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto h
s:
	am = 1795
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		f = am
		goto a
	}
	A = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		ap = A
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		f = am
		goto a
	}
	ap = ao
F:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	ar = 1795
	if aq != 0 {
		f = ar
		goto a
	}
	as = c
	at = ar
	goto i
x:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto G
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, ae, aS)
	a = m.M
	if aT == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	af = Fn6258(m, z)
	a = m.M
	if af == 0 {
		goto s
	}
	k = af
	goto m
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 3768
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29040
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+106331, b)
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
	Fn7008(m, aw+3732, 47, aw+808)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 3768
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29040
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+106331, b+32)
	a = m.M
	goto c
u:
	p = i + 2
	goto b
v:
	p = i + 3
	goto b
f:
	aL = m.G26
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL == e {
		goto k
	}
	aM = m.G14
	if e == aM {
		goto k
	}
	aN = m.G5
	if e != aN {
		goto w
	}
k:
	aO = m.G26
	W = base.B2i32(e == aO)
x:
	if W != 0 {
		goto y
	}
	aP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81])))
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
	Fn6989(m, g)
	a = m.M
	aj = m.G1
	Fn7008(m, aj+3732, f, aj+808)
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
	aF = Fn7109(m, l3, J, b+56, b+72, l2, r, aE+3768)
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
	aA = Fn7109(m, l3, J, b+56, b+72, l2, r, az+3768)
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
	aT = m.G26
	if d == aT {
		goto o
	}
	aU = m.G14
	if d == aU {
		goto o
	}
	aV = m.G5
	if d != aV {
		goto L
	}
o:
	aW = m.G26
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[82])))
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
	Fn7040(m, k, l, l)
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
func Fn7810(m *base.Module) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ba
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	r = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108]))) = C
	if C == 0 {
		goto a
	}
	av = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	D = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110]))) = E
	if E == 0 {
		goto a
	}
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	F = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112]))) = G
	if G == 0 {
		goto a
	}
	az = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	H = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114]))) = I
	if I == 0 {
		goto a
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	J = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[124]))) = S
	if S == 0 {
		goto a
	}
	g = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129]))) = U
	if U == 0 {
		goto a
	}
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	W = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))) = W
	if W == 0 {
		goto a
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = m.G1
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138]))) = X
	if X == 0 {
		goto a
	}
	h = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142]))) = Y
	if Y == 0 {
		goto a
	}
	q = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	bc = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	Z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145]))) = Z
	if Z == 0 {
		goto a
	}
	c = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	bd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = be
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	aa = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = aa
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
func Fn8769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 95037
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+106331, b)
	a = m.M
b:
	as = m.G1
	Fn8569(m, as+95018, 939, as+1614)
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
	Fn8569(m, ap+95018, 941, ap+1614)
	a = m.M
	o = 0
	goto i
d:
	aI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[162])))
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
	O = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[163])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[164])))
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
	aV = m.G32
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
	aa = Fn8555(m, l, Y, Z)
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
	aF = m.G20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, H, aG)
	a = m.M
	if aH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	I = Fn8565(m, x)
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
	aA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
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
	aw = Fn8670(m, l3, l1+l2<<2, b+64, b+60, l2, v, av+95037)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 95037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106331, b+32)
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
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+106331, b)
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
	Fn8569(m, as+81819, 1043, as+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 82003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+106331, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[168])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[169])))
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
	Fn8569(m, ai+81819, 1045, ai+1614)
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
	aB = Fn8670(m, l3, F, b+64, b+56, l2, n, aA+82003)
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
	aw = Fn8670(m, l3, F, b+64, b+56, l2, n, av+82003)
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
	aK = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, T, aL)
	a = m.M
	if aM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn8565(m, C)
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
func Fn8790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86919
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+106331, b)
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
	Fn8569(m, as+86827, 1047, as+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86919
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+106331, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[170])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[169])))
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
	Fn8569(m, ai+86827, 1049, ai+1614)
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
	aB = Fn8670(m, l3, F, b+64, b+56, l2, n, aA+86919)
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
	aw = Fn8670(m, l3, F, b+64, b+56, l2, n, av+86919)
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
	aK = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, T, aL)
	a = m.M
	if aM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn8565(m, C)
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
func Fn8791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 95340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+106331, b)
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
	Fn8569(m, as+95291, 1051, as+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 95340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+106331, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[169])))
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
	Fn8569(m, ai+95291, 1053, ai+1614)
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
	aB = Fn8670(m, l3, F, b+64, b+56, l2, n, aA+95340)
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
	aw = Fn8670(m, l3, F, b+64, b+56, l2, n, av+95340)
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
	aK = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, T, aL)
	a = m.M
	if aM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn8565(m, C)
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
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 95408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+106331, b)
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
	Fn8569(m, as+95359, 1055, as+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 95408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+106331, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[172])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[169])))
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
	Fn8569(m, ai+95359, 1057, ai+1614)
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
	aB = Fn8670(m, l3, F, b+64, b+56, l2, n, aA+95408)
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
	aw = Fn8670(m, l3, F, b+64, b+56, l2, n, av+95408)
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
	aK = m.G20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, T, aL)
	a = m.M
	if aM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn8565(m, C)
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
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8858(m, l0)
	a = m.M
	F = u
	goto h
a:
	Fn8804(m, d)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8804(m, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8804(m, bl)
	a = m.M
	t = 0
	Fn8804(m, t)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == t {
		u = t
		goto b
	}
	ax = m.G1
	Fn9080(m)
	a = m.M
	Fn8845(m, ax+37055, 365, ax+1770)
	a = m.M
	u = t
	goto b
i:
	aU = Fn9073(m, e, B, b+44, b+40, b+36, 0, C)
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
	aX = m.G33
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
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+38697)
	a = m.M
	d = w
	goto a
w:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = H + 98141
		aE = m.G43
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, H+10539, b)
		a = m.M
		d = G
		goto a
	}
	aH = m.G5
	if f == aH {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 21148
		aI = m.G4
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
		aK = m.Env.PyErr_Format(m, aJ, I+106591, b+16)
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
	K = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[173])))
	aN = m.G10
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
	aO = m.G13
	if R == aO {
		goto k
	}
	aP = m.G11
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
	aZ = m.G27
	if D != aZ {
		goto C
	}
	a0 = m.G27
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
	a3 = m.G25
	if D == a3 {
		a4 = m.G25
		a5 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
		a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		k = a6
		goto d
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[174])))
	a9 = m.Env.PyObject_Format(m, g, a8)
	a = m.M
	k = a9
	goto d
v:
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[174])))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = m.G33
	if bd != be {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	j = n
E:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[175])))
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
	al = Fn9060(m, b+24, 3, bh+bi+1, ag<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(ag)>>(uint(aj)%32))&ak|(af<<(uint(ah)%32)>>(uint(ai)%32)+int32(uint32(af)>>(uint(aj)%32))&ak))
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
	E = Fn9068(m, n, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	if E == 0 {
		d = e
		goto a
	}
	j = E
	goto E
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40678
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29040
	aF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	R = g + 7696
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto w
	}
	S = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+106331, b)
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
	Fn8845(m, av+40647, 1030, av+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 40678
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29040
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, l+106331, b+32)
	a = m.M
	goto d
b:
	aJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[178])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[179])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[180])))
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
	ay = Fn9006(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, ax+40678, w)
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
	R = g + 8377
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
	Fn8845(m, ah+40647, 1035, ah+1770)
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
func Fn9560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+57901)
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
	aT = m.G35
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
	a7 = Fn9563(m, c)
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
	aL = Fn9547(m, l0, y, b+32)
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
	bk = m.G28
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+67707)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[181])))
	if a9 != ba {
		goto G
	}
	aj = Fn9560(m, c, l1, l2, l3)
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
	aZ = m.G23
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
	a5 = m.G23
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn9552(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[182])))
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
	s = Fn9528(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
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
	bh = Fn9554(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn9547(m, l0, l, b+60)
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
	Fn9548(m, au, ay, 0)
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
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+61258)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+48016)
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
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+96501, b)
	a = m.M
	x = n
	goto ad
F:
	Fn9548(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn10448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73097
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+106331, b)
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
	Fn10294(m, as+73071, 647, as+2132)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 73097
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+106331, b+32)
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
	aH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[186])))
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
	aN = m.G32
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
	i = Fn10286(m, h, aa, ab)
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
	aB = Fn10386(m, l3, H, b+56, b+72, l2, n, aA+73097)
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
	aw = Fn10386(m, l3, H, b+56, b+72, l2, n, av+73097)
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
	Fn10294(m, aj+73071, 648, aj+2132)
	a = m.M
	j = 0
	goto z
u:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aJ = m.G20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, U, aK)
	a = m.M
	if aL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10287(m, D)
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
func Fn10956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[187])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+106331, b)
	a = m.M
a:
	aA = m.G1
	Fn10725(m, aA+89580, 307, aA+3421)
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
	Fn10682(m, A)
	a = m.M
	Fn10682(m, z)
	a = m.M
	Fn10682(m, B)
	a = m.M
	Fn10682(m, C)
	a = m.M
	aw = m.G1
	Fn10725(m, aw+89580, D, aw+3421)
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
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[188])))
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
	aE = Fn10914(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, aD+90286, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 106951
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+106331, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[189])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = m.G33
	if aR == aS {
		d = q
		goto A
	}
	X = Fn10957(m, q, aQ)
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
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[190])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[189])))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = m.G33
	if aZ == a0 {
		e = r
		goto E
	}
	ad = Fn10957(m, r, aY)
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
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[191])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[189])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = m.G33
	if a7 == a8 {
		f = s
		goto I
	}
	ai = Fn10957(m, s, a6)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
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
	ao = Fn10958(m, b+64, u, bd+be+bf+33, am<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(am)>>(uint(N)%32))&u|(al<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(al)>>(uint(N)%32))&u)|(an<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(an)>>(uint(N)%32))&u))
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
func Fn10993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aX = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[197])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 10303
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+106331, b)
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
	Fn10725(m, av+10271, 552, av+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 10303
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+106331, b+32)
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
	aE = Fn10914(m, l3, J, b+56, A, b+72, l2, o, aD+10303, A)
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
	az = Fn10914(m, l3, J, b+56, x, b+72, l2, o, ay+10303, x)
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
	aL = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[198])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[199])))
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
	aR = m.G32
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	af = 0
	k = Fn10717(m, j, ae, ad, af)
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
	Fn10759(m, k, H, H, H)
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
	Fn10725(m, am+10271, 556, am+3421)
	a = m.M
	g = 0
	goto l
E:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto H
	}
	aN = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, X, aO)
	a = m.M
	if aP == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	Y = Fn10732(m, E)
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
func Fn11007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[187])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 27497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106951
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+106331, b)
	a = m.M
a:
	ak = m.G1
	Fn10725(m, ak+27465, 661, ak+3421)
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
	ax = m.G26
	if c == ax {
		goto i
	}
	ay = m.G14
	if c == ay {
		goto i
	}
	az = m.G5
	if c != az {
		goto u
	}
i:
	aA = m.G26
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
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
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
	Fn10725(m, F+27465, 673, F+3421)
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
	ao = Fn10914(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, an+27497, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 27497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+106331, b+32)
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
	Fn10725(m, ag+27465, 674, ag+3421)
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
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[203])))
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[204])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[205])))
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
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[206])))
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[207])))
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
	Fn10725(m, ac+27465, 674, ac+3421)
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
	Fn10725(m, af+27465, 674, af+3421)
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
func Fn11326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[208])))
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
	aC = Fn11313(m, l3, l1+l2<<2, b+64, b+76, C, v, aB+82241)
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
	aH = m.G26
	if c == aH {
		goto i
	}
	aI = m.G14
	if c == aI {
		goto i
	}
	aJ = m.G5
	if c != aJ {
		goto F
	}
i:
	aK = m.G26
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
	aR = m.G26
	if d == aR {
		goto l
	}
	aS = m.G14
	if d == aS {
		goto l
	}
	aT = m.G5
	if d != aT {
		goto I
	}
l:
	aU = m.G26
	ag = base.B2i32(d == aU)
J:
	if ag == 0 {
		goto m
	}
	aV = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[209])))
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
	Fn11258(m, al+82199, ak, al+896)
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
	Fn11258(m, ay+82199, 62, ay+896)
	a = m.M
	l = u
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 82241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106951
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+106331, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106951
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+106331, b)
	a = m.M
	goto a
E:
	Q = 0
	R = Fn11322(m, e, Q)
	a = m.M
	if R != 0 {
		c = R
		goto h
	}
	S = m.G1
	Fn11258(m, S+82199, 63, S+896)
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
	Fn11258(m, af+82199, 64, af+896)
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
	Fn11258(m, ae+82199, 64, ae+896)
	a = m.M
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	d = x
	goto k
H:
	aL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[210])))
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
	aP = m.G14
	aQ = m.G26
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
func Fn11471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+57901)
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
	aT = m.G35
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
	a7 = Fn11474(m, c)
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
	aL = Fn11455(m, l0, y, b+32)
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
	bk = m.G28
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+67707)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[211])))
	if a9 != ba {
		goto G
	}
	aj = Fn11471(m, c, l1, l2, l3)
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
	aZ = m.G23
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
	a5 = m.G23
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn11460(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[212])))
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
	s = Fn11462(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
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
	bh = Fn11461(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn11455(m, l0, l, b+60)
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
	Fn11456(m, au, ay, 0)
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
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+61258)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+48016)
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
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+96501, b)
	a = m.M
	x = n
	goto ad
F:
	Fn11456(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn11571(m *base.Module) int32 {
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
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	x = Fn11583(m, b+64, b+68, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	y = Fn11583(m, b+60, b+68, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	z = Fn11583(m, b+56, b+68, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[231])))
	A = Fn11583(m, b+52, b+68, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[232]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	B = Fn11583(m, b+48, b+68, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	C = Fn11583(m, b+44, b+68, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237])))
	D = Fn11583(m, b+40, b+68, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244]))) = D
	if D == 0 {
		goto a
	}
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	E = Fn11583(m, b+36, b+68, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	F = Fn11583(m, b+32, b+68, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	G = Fn11583(m, b+28, b+68, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	H = Fn11583(m, b+24, b+68, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[259]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[262])))
	I = Fn11583(m, b+20, b+68, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[263]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	J = Fn11583(m, b+16, b+68, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	K = Fn11583(m, b+12, b+68, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272]))) = K
	if K == 0 {
		goto a
	}
	s = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215])))
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	L = Fn11583(m, b+8, b+68, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[276]))) = L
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
func Fn11726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, o, H, w, I, x, J, aw, ax, y, K, z, L int32
	var p, ay, az, aA, aB, aC, N, A, B, O, aD, P, Q, C, e, f int32
	var aE, aF, aG, aH, R, S, aI, aJ, aK, D, aL, i, T, U, aM, aN int32
	var aO, V, c, aP, aQ, E, F, W, X, Y, Z, g, aa, j, ab, d int32
	var ac, ad, ae, af, ag, q, ah, aR, aS, k, ai, aj, ak, h, r, al int32
	var am, s, an, ao, l, t, aT, aU, aV, u, ap, aq, v, ar, as, at int32
	var n int32
	var aW int64
	_, _ = aA, aV
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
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
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+106331, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn11660(m, at+81076, 85, at+934)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 81112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+106331, b+32)
	a = m.M
	goto c
u:
	l = e + 2
	goto b
v:
	l = e + 3
	goto b
f:
	S = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[279])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[280])))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aK, D, aL)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G32
	if aP == aQ {
		goto x
	}
	g = 0
	aa = b + 60
	j = c
	ab = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn11657(m, j, aa, ab)
	a = m.M
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	ag = m.Env.PySequence_Contains(m, d, aJ)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag < 0 {
		goto z
	}
	if 1073741823 < q {
		goto n
	}
	ah = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aR = m.G14
	aS = m.G26
	if ag == 1 {
		goto A
	}
	k = aR
B:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		h = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	h = k
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		n = h
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
D:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 0 {
		l = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		l = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	l = e + 1
	goto b
r:
	aB = m.G1
	aC = Fn11700(m, l3, H, b+56, b+72, l2, o, aB+81112)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aw = m.G1
	ax = Fn11700(m, l3, H, b+56, b+72, l2, o, aw+81112)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto v
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn11660(m, ak+81076, 87, ak+934)
	a = m.M
	h = 0
	goto o
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aM = m.G20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, U, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn11666(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	g = F
	aa = b + 56
	j = E
	ab = 2
	goto y
z:
	if 1073741823 < q {
		goto a
	}
	aj = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
A:
	k = aS
	goto B
}
func Fn11728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aM = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 5175
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+106331, b)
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
	Fn11660(m, ao+5139, 94, ao+934)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 5175
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29040
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+106331, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[283])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[283])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[284])))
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
	ax = Fn11700(m, l3, A, b+56, b+72, l2, l, aw+5175)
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
	as = Fn11700(m, l3, A, b+56, b+72, l2, l, ar+5175)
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
	Fn11660(m, af+5139, 95, af+934)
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
func Fn11984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[285])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 54795
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 106951
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+106331, b+16)
	a = m.M
a:
	Z = m.G1
	Fn11782(m, Z+54785, 153, Z+1278)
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
	Fn11741(m, J)
	a = m.M
	Fn11741(m, L)
	a = m.M
	Fn11741(m, O)
	a = m.M
	Fn11741(m, K)
	a = m.M
	aH = m.G1
	Fn11782(m, aH+54785, N, aH+1278)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[286])))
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
	aT = m.G33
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
	aO = Fn11968(m, l3, l1+l2<<2, b+72, b+68, l2, C, aN+54795)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 54795
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 106951
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, v+106331, b+48)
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
	aZ = m.G11
	if ad != aZ {
		ae = m.G1
		a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ae + 7995
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
		a1 = m.G16
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, ae+28805, b)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[287])))
	d = Fn11777(m, a5)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[288])))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = m.G33
	if a8 == a9 {
		i = y
		goto C
	}
	ag = Fn11969(m, y, a7)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[289])))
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
	bd = m.G32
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
	o = Fn11775(m, n, an, ao)
	a = m.M
	Fn11741(m, H)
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
	Fn11816(m, o, I, I, I)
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
