//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p113"
	"unsafe"
)

func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[5]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[5])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5]))) = aF + 1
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
func Fn393(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[9])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[10])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[8]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[9]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[9])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[9]))) = aF + 1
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
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, E, aw, n, F, u, G, v, H, w, ax, ay, x, I, y int32
	var J, o, az, aA, aB, z, aC, aD, K, A, B, L, aE, N, O, C int32
	var f, g, aF, aG, aH, aI, P, Q, c, aJ, D, aK, h, R, S, aL int32
	var aM, aN, T, e, U, p, V, W, aO, aP, X, aQ, aR, i, Y, Z int32
	var aa, ab, ac, ad, aS, aT, ae, af, ag, ah, ai, aj, ak, d, al, j int32
	var q, am, an, ao, ap, k, r, aU, aV, aW, s, aq, ar, t, as, at int32
	var au, l int32
	var aX int64
	_, _ = aB, aW
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	F = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+98279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	au = m.G1
	Fn393(m, au+48139, 4255, au+1936)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 48187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+98279, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto b
u:
	k = f + 3
	goto b
f:
	Q = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	D = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	aK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, D, aK)
	a = m.M
	if h == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		e = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	e = h
k:
	U = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if U == -1 {
		goto w
	}
	if 1073741823 < p {
		goto l
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if U != 0 {
		goto x
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	X = 4265
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	i = Fn404(m, aR, b+60, -2147483647)
	a = m.M
	if i == W {
		d = X
		goto a
	}
	Y = 0
	Fn406(m, i, Y, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		d = X
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	ab = 4265
	if aa == 0 {
		aj = i
		ak = ab
		goto m
	}
	d = ab
a:
	al = m.G1
	Fn393(m, al+48139, d, al+1936)
	a = m.M
	j = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if c == 0 {
		l = j
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		l = j
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = j
	goto e
n:
	K = (2 - l2) & 3
	if K == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	L = K
A:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if aE == 0 {
		k = A
		goto b
	}
	N = A + 1
	O = L + -1
	if O != 0 {
		A = N
		B = B + 4
		L = O
		goto A
	}
	C = N
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = C
	g = b + 72 + C<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		k = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG != 0 {
		goto C
	}
	k = f + 1
	goto b
q:
	z = 0
	aC = m.G1
	aD = Fn529(m, l3, F, b+56, z, b+72, l2, n, aC+48187, z)
	a = m.M
	if aD < z {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	ax = m.G1
	ay = Fn529(m, l3, F, b+56, w, b+72, l2, n, ax+48187, w)
	a = m.M
	if ay < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
C:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aI == 0 {
		goto u
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto B
	}
	goto f
v:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	aL = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, S, aM)
	a = m.M
	if aN != 0 {
		goto H
	}
	d = 4264
	goto a
o:
	T = Fn415(m, D)
	a = m.M
	if T != 0 {
		e = T
		goto k
	}
	d = 4264
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
w:
	if p <= 1073741823 {
		goto I
	}
	d = 4264
	goto a
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
J:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ae != 0 {
		j = ae
		goto y
	}
	d = 4266
	goto a
I:
	ah = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	ai = 4264
	if ah != 0 {
		d = ai
		goto a
	}
	aj = e
	ak = ai
	goto m
}
func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, E, aw, n, F, u, G, v, H, w, ax, ay, x, I, y int32
	var J, o, az, aA, aB, z, aC, aD, K, A, B, L, aE, N, O, C int32
	var f, g, aF, aG, aH, aI, P, Q, c, aJ, D, aK, h, R, S, aL int32
	var aM, aN, T, e, U, p, V, W, aO, aP, X, aQ, aR, i, Y, Z int32
	var aa, ab, ac, ad, aS, aT, ae, af, ag, ah, ai, aj, ak, d, al, j int32
	var q, am, an, ao, ap, k, r, aU, aV, aW, s, aq, ar, t, as, at int32
	var au, l int32
	var aX int64
	_, _ = aB, aW
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	F = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48126
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+98279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	au = m.G1
	Fn393(m, au+48075, 4569, au+1936)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 48126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+98279, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto b
u:
	k = f + 3
	goto b
f:
	Q = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	D = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	aK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, D, aK)
	a = m.M
	if h == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		e = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	e = h
k:
	U = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if U == -1 {
		goto w
	}
	if 1073741823 < p {
		goto l
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if U != 0 {
		goto x
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	X = 4579
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	i = Fn404(m, aR, b+60, -2147483647)
	a = m.M
	if i == W {
		d = X
		goto a
	}
	Y = 0
	Fn406(m, i, Y, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		d = X
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	ab = 4579
	if aa == 0 {
		aj = i
		ak = ab
		goto m
	}
	d = ab
a:
	al = m.G1
	Fn393(m, al+48075, d, al+1936)
	a = m.M
	j = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if c == 0 {
		l = j
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		l = j
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = j
	goto e
n:
	K = (2 - l2) & 3
	if K == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	L = K
A:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if aE == 0 {
		k = A
		goto b
	}
	N = A + 1
	O = L + -1
	if O != 0 {
		A = N
		B = B + 4
		L = O
		goto A
	}
	C = N
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = C
	g = b + 72 + C<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		k = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG != 0 {
		goto C
	}
	k = f + 1
	goto b
q:
	z = 0
	aC = m.G1
	aD = Fn529(m, l3, F, b+56, z, b+72, l2, n, aC+48126, z)
	a = m.M
	if aD < z {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	ax = m.G1
	ay = Fn529(m, l3, F, b+56, w, b+72, l2, n, ax+48126, w)
	a = m.M
	if ay < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
C:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aI == 0 {
		goto u
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto B
	}
	goto f
v:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	aL = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, S, aM)
	a = m.M
	if aN != 0 {
		goto H
	}
	d = 4578
	goto a
o:
	T = Fn415(m, D)
	a = m.M
	if T != 0 {
		e = T
		goto k
	}
	d = 4578
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ak
	goto a
w:
	if p <= 1073741823 {
		goto I
	}
	d = 4578
	goto a
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
J:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ae != 0 {
		j = ae
		goto y
	}
	d = 4580
	goto a
I:
	ah = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	ai = 4578
	if ah != 0 {
		d = ai
		goto a
	}
	aj = e
	ak = ai
	goto m
}
func Fn911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, G, as, l, H, u, I, v, J, w, at, au, x, K, y int32
	var L, n, av, aw, ax, z, ay, az, N, A, B, O, aA, P, Q, C int32
	var g, h, aB, aC, aD, aE, R, aF, i, c, aG, aH, aI, S, T, U int32
	var aJ, D, V, aK, aL, W, aM, aN, X, aO, aP, aQ, f, Y, aR, Z int32
	var aa, ab, ac, ad, ae, aS, aT, af, aU, aV, aW, E, aX, F, ag, aY int32
	var aZ, o, p, ah, a0, d, e, ai, aj, q, ak, al, j, r, a1, a2 int32
	var a3, s, am, an, t, ao, ap, aq, k int32
	var a4 int64
	_, _ = ax, a3
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+98279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aq = m.G1
	Fn393(m, aq+43334, 6431, aq+1936)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 43345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+98279, b+32)
	a = m.M
	goto c
r:
	j = g + 2
	goto a
s:
	j = g + 3
	goto a
f:
	aF = m.G31
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == c {
		goto l
	}
	aG = m.G30
	if c == aG {
		goto l
	}
	aH = m.G5
	if c != aH {
		goto t
	}
l:
	aI = m.G31
	U = base.B2i32(c == aI)
u:
	if U == 0 {
		goto v
	}
	aJ = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[21])))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		d = D
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21])))
	d = aL
	e = c
b:
	if e == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = d
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		k = d
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		k = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = d
	goto e
m:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
x:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if aA == 0 {
		j = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto x
	}
	C = P
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 72 + C<<2
y:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB == 0 {
		j = g
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aC != 0 {
		goto z
	}
	j = g + 1
	goto a
o:
	z = 0
	ay = m.G1
	az = Fn529(m, l3, H, b+56, z, b+72, l2, l, ay+43345, z)
	a = m.M
	if az < z {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	at = m.G1
	au = Fn529(m, l3, H, b+56, w, b+72, l2, l, at+43345, w)
	a = m.M
	if au < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
z:
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aD == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aE == 0 {
		goto s
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto y
	}
	goto f
g:
	Fn373(m, o)
	a = m.M
	ah = m.G1
	Fn393(m, ah+43334, p, ah+1936)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = 0
	e = a0
	goto b
t:
	S = 0
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if S <= T {
		U = T
		goto u
	}
	o = S
	p = 6434
	goto g
v:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = m.G9
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22])))
	if W == aM {
		goto E
	}
	aO = m.G28
	if W != aO {
		goto F
	}
E:
	aP = Fn787(m, i, X)
	a = m.M
	f = aP
G:
	Y = 6436
	if f != 0 {
		goto H
	}
	o = 0
	p = Y
	goto g
F:
	aQ = m.Env.PyObject_GetItem(m, i, X)
	a = m.M
	f = aQ
	goto G
H:
	aR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	if f != Z {
		goto I
	}
	ab = 0
J:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if ab != 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = m.G9
	aT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[22])))
	if ae == aS {
		goto L
	}
	aU = m.G28
	if ae != aU {
		goto M
	}
L:
	aV = Fn787(m, i, af)
	a = m.M
	E = aV
N:
	if E != 0 {
		d = E
		e = c
		goto b
	}
	o = 0
	p = 6437
	goto g
I:
	aa = m.Env.PyUnicode_Contains(m, Z, f)
	a = m.M
	if aa < 0 {
		o = f
		p = Y
		goto g
	}
	ab = base.B2i32(aa != 1)
	goto J
K:
	aX = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[24])))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		d = F
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[24])))
	d = aZ
	e = c
	goto b
M:
	aW = m.Env.PyObject_GetItem(m, i, af)
	a = m.M
	E = aW
	goto N
}
func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[25])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[26])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[27])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[25]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[26]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[26])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[28]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[26])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[26]))) = aF + 1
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
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[29])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[29]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[30]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[30])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[29]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[30])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[30])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30]))) = aF + 1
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
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1375(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[37])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[38])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[37]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[38]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[38])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[38]))) = aF + 1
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
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, K, aB, q, L, w, N, x, O, y, aC, aD, z, P, A int32
	var Q, r, aE, aF, aG, B, aH, aI, R, C, D, S, aJ, T, U, E int32
	var g, h, aK, aL, aM, aN, V, W, F, i, aO, G, aP, n, X, Y int32
	var aQ, aR, aS, Z, e, aT, aa, aU, ab, aV, aW, c, ac, ad, d, ae int32
	var af, ag, ah, ai, aj, aX, aY, aZ, a0, j, ak, al, am, an, ao, H int32
	var I, ap, J, aq, k, l, ar, as, f, s, at, au, o, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, p int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 85832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	az = m.G1
	Fn1375(m, az+85807, 345, az+2201)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 85832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+98279, b+32)
	a = m.M
	goto b
w:
	o = g + 2
	goto a
x:
	o = g + 3
	goto a
e:
	W = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aO, G, aP)
	a = m.M
	if n == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
	e = n
k:
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto z
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	c = aV
A:
	if c != 0 {
		goto B
	}
	H = 0
	I = e
l:
	Fn1344(m, I)
	a = m.M
	Fn1344(m, H)
	a = m.M
	ap = m.G1
	Fn1375(m, ap+85807, 346, ap+2201)
	a = m.M
	J = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == J {
		f = J
		goto g
	}
	k = J
	l = aq
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		f = k
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		f = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		p = f
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		p = f
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = f
	goto d
m:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	S = R
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		o = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto D
	}
	E = T
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
E:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK == 0 {
		o = g
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL != 0 {
		goto F
	}
	o = g + 1
	goto a
t:
	B = 0
	aH = m.G1
	aI = Fn1500(m, l3, L, b+56, B, b+72, l2, q, aH+85832, B)
	a = m.M
	if aI < B {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aC = m.G1
	aD = Fn1500(m, l3, L, b+56, y, b+72, l2, q, aC+85832, y)
	a = m.M
	if aD < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
F:
	aM = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aM == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aN == 0 {
		goto x
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto e
n:
	H = ao
	I = 0
	goto l
o:
	ao = 0
	goto n
y:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto K
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Y, aR)
	a = m.M
	if aS == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Z = Fn1378(m, G)
	a = m.M
	if Z == 0 {
		goto o
	}
	e = Z
	goto k
z:
	aW = m.Env.PyObject_GetAttr(m, e, aa)
	a = m.M
	c = aW
	goto A
B:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		ao = c
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ai == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto q
	}
	aX = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	j = aX
r:
	if j == 0 {
		H = c
		I = d
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		k = j
		l = i
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		k = j
		l = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = j
	l = i
	goto h
q:
	if ah == 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aY != 0 {
		aZ = Fn1528(m, c, d)
		a = m.M
		j = aZ
		goto r
	}
N:
	a0 = Fn1529(m, c, d)
	a = m.M
	j = a0
	goto r
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, K, aB, q, L, w, N, x, O, y, aC, aD, z, P, A int32
	var Q, r, aE, aF, aG, B, aH, aI, R, C, D, S, aJ, T, U, E int32
	var g, h, aK, aL, aM, aN, V, W, F, i, aO, G, aP, n, X, Y int32
	var aQ, aR, aS, Z, e, aT, aa, aU, ab, aV, aW, c, ac, ad, d, ae int32
	var af, ag, ah, ai, aj, aX, aY, aZ, a0, j, ak, al, am, an, ao, H int32
	var I, ap, J, aq, k, l, ar, as, f, s, at, au, o, t, a1, a2 int32
	var a3, u, av, aw, v, ax, ay, az, p int32
	var a4 int64
	_, _ = aG, a3
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a4 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 85742
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	az = m.G1
	Fn1375(m, az+85717, 348, az+2201)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 85742
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+98279, b+32)
	a = m.M
	goto b
w:
	o = g + 2
	goto a
x:
	o = g + 3
	goto a
e:
	W = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aO, G, aP)
	a = m.M
	if n == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
	e = n
k:
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto z
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	c = aV
A:
	if c != 0 {
		goto B
	}
	H = 0
	I = e
l:
	Fn1344(m, I)
	a = m.M
	Fn1344(m, H)
	a = m.M
	ap = m.G1
	Fn1375(m, ap+85717, 349, ap+2201)
	a = m.M
	J = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == J {
		f = J
		goto g
	}
	k = J
	l = aq
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		f = k
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		f = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		p = f
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		p = f
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	p = f
	goto d
m:
	R = (2 - l2) & 3
	if R == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	S = R
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		o = C
		goto a
	}
	T = C + 1
	U = S + -1
	if U != 0 {
		C = T
		D = D + 4
		S = U
		goto D
	}
	E = T
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
E:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK == 0 {
		o = g
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL != 0 {
		goto F
	}
	o = g + 1
	goto a
t:
	B = 0
	aH = m.G1
	aI = Fn1500(m, l3, L, b+56, B, b+72, l2, q, aH+85742, B)
	a = m.M
	if aI < B {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aC = m.G1
	aD = Fn1500(m, l3, L, b+56, y, b+72, l2, q, aC+85742, y)
	a = m.M
	if aD < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
F:
	aM = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aM == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aN == 0 {
		goto x
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto e
n:
	H = ao
	I = 0
	goto l
o:
	ao = 0
	goto n
y:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto K
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Y, aR)
	a = m.M
	if aS == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Z = Fn1378(m, G)
	a = m.M
	if Z == 0 {
		goto o
	}
	e = Z
	goto k
z:
	aW = m.Env.PyObject_GetAttr(m, e, aa)
	a = m.M
	c = aW
	goto A
B:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		ao = c
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ai == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto q
	}
	aX = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	j = aX
r:
	if j == 0 {
		H = c
		I = d
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		k = j
		l = i
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		k = j
		l = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = j
	l = i
	goto h
q:
	if ah == 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aY != 0 {
		aZ = Fn1528(m, c, d)
		a = m.M
		j = aZ
		goto r
	}
N:
	a0 = Fn1529(m, c, d)
	a = m.M
	j = a0
	goto r
}
func Fn1558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, c, aI, A, B, C, D, h, E, aJ, aK, aL, F, aM, aN, b int32
	var G, H, I, aO, aP, J, K, r, L, aQ, N, v, O, P, k, aR int32
	var aS, aT, aU, Q, R, aV, aW, aX, s, S, w, T, x, U, V, l int32
	var n, W, X, d, Y, Z, aY, y, f, o, aZ, a0, aa, ab, ac, ad int32
	var ae, g, e, a1, af, ag, a2, a3, a4, t, ah, ai, aj, ak, al, a5 int32
	var u, z, am, i, an, ao, ap, aq, ar, a6, as, at, a7, a8, a9, au int32
	var av, p, q, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, j int32
	_, _, _, _, _ = aL, aU, aX, a4, a9
	aH = m.G0
	c = aH - 80
	m.G0 = c
	aI = m.G5
	if l1 != aI {
		goto t
	}
	A = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		j = A
		goto a
	}
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	j = C
a:
	m.G0 = c + 80
	return j
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if h != 0 {
		goto u
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 55428
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, E+63452, c)
	a = m.M
v:
	aG = m.G1
	Fn1375(m, aG+4016, 447, aG+2201)
	a = m.M
e:
	j = 0
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h
	b = m.Env.PyObject_VectorcallMethod(m, aN, c+72, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if b == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = m.G21
	if I == aO {
		goto x
	}
	aP = m.G20
	if I != aP {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != 2 {
		k = J
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		N = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = aQ
z:
	v = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O <= 1073741823 {
		x = v
		U = r
		V = O
		goto k
	}
	l = v
	n = r
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		g = l
		e = n
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X == 0 {
		ac = l
		ad = b
		ae = n
		goto m
	}
	g = l
	e = n
b:
	a1 = m.G5
	if g == a1 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if af != 0 {
		goto A
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag + 23952
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, ag+63452, c+16)
	a = m.M
B:
	al = m.G1
	Fn1375(m, al+4016, 449, al+2201)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 0
	z = a5
C:
	if 1073741823 < z {
		i = u
		goto f
	}
	am = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		i = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = u
f:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		j = i
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		j = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = i
	goto a
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	aF = m.G1
	Fn1375(m, aF+4016, 447, aF+2201)
	a = m.M
	goto e
o:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if p == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aC = m.G1
	Fn1375(m, aC+4016, 447, aC+2201)
	a = m.M
	goto e
q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	a6 = Fn1525(m)
	a = m.M
	if a6 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	as = m.G1
	if f != 0 {
		goto E
	}
	at = 24710
F:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = as + at
	a7 = m.G25
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, as+49421, c+64)
	a = m.M
D:
	au = 0
	if f != 0 {
		p = au
		q = au
		goto o
	}
	av = m.G1
	Fn1375(m, av+4016, 447, av+2201)
	a = m.M
	goto e
m:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = ac
	e = ae
	goto b
y:
	d = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if d == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	f = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if f != 0 {
		goto G
	}
	ap = 0
	goto q
k:
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
	l = x
	n = U
	goto l
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
I:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= T {
		l = w
		n = s
		goto l
	}
	x = w
	U = s
	V = T
	goto k
j:
	if k < 3 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	aR = m.G1
	aS = m.G25
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, aR+98363, c+32)
	a = m.M
	goto d
x:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P == 2 {
		goto H
	}
	k = P
	goto j
J:
	if k < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	Q = m.G1
	if k == 1 {
		goto K
	}
	R = 24710
L:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q + R
	aV = m.G25
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, Q+49421, c+48)
	a = m.M
	goto d
K:
	R = 98896
	goto L
G:
	o = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if o == 0 {
		ap = 1
		goto q
	}
	aZ = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	a0 = Fn1531(m, aZ)
	a = m.M
	if a0 < 0 {
		p = o
		q = d
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		g = o
		e = f
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		g = o
		e = f
		goto b
	}
	ac = o
	ad = d
	ae = f
	goto m
c:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj <= 1073741823 {
		goto M
	}
	i = e
	goto f
A:
	t = Fn1554(m, af, g)
	a = m.M
	if t == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
M:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	u = e
	z = ak
	goto C
E:
	at = 98896
	goto F
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ax, b, ay, x, y, E, z, az, aA, g, r, aB, aC, aD, s int32
	var F, l, aE, G, aF, H, aG, t, aH, aI, aJ, I, J, aK, c, aL int32
	var aM, K, aN, A, aO, n, L, N, aP, aQ, aR, O, d, aS, P, aT int32
	var Q, aU, aV, e, u, R, aW, aX, j, h, S, T, U, V, aY, W int32
	var B, aZ, X, o, i, p, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, k, an, ao, ap, aq, ar, a0, v, C, as, at int32
	var f, w, au, av, aw, q int32
	var a1 int64
	_, _ = aD, aJ
	D = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ay = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == D {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 6899
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+98279, b)
	a = m.M
b:
	aw = m.G1
	Fn1375(m, aw+6872, 460, aw+2201)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
j:
	if c == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if aM&16 == 0 {
		goto t
	}
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[39])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[48])))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aN, A, aO)
	a = m.M
	if n == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		d = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	d = n
k:
	aS = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[49])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if Q == 0 {
		goto v
	}
	aU = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	e = aU
w:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto x
	}
	if 1073741823 < u {
		goto l
	}
	R = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G43
	if aW != aX {
		goto y
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
z:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
A:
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aY = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[50])))
	if W == 0 {
		goto B
	}
	o = j
	i = W
	p = h
	Y = b + 56
	Z = 1
C:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
D:
	ab = m.Env.PyObject_Vectorcall(m, o, Y, Z, i)
	a = m.M
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if ab == 0 {
		goto a
	}
	ar = ab
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	v = ar
	C = a0
F:
	if 1073741823 < C {
		f = v
		goto d
	}
	as = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		f = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = f
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		q = f
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		q = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto c
G:
	aK = m.Env.PyObject_GetAttr(m, l, G)
	a = m.M
	c = aK
	goto j
H:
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
g:
	aE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[47])))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if H == 0 {
		goto G
	}
	aG = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l, G)
	a = m.M
	c = aG
	goto j
h:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	l = s
	goto g
i:
	z = 0
	az = m.G1
	aA = Fn1500(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, az+6899, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < z {
		goto H
	}
	if l2 != 0 {
		l = g
		goto g
	}
	if g != 0 {
		l = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 6899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+98279, b+32)
	a = m.M
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
s:
	at = m.G1
	Fn1375(m, at+6872, 461, at+2201)
	a = m.M
	f = 0
	goto d
a:
	aq = m.G1
	Fn1375(m, aq+6872, 463, aq+2201)
	a = m.M
	ar = 0
	goto E
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
e:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto a
	}
	ap = k
	goto p
K:
	k = e
	goto e
x:
	if 1073741823 < u {
		goto a
	}
	am = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ap = d
		goto p
	}
	goto a
B:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		k = j
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		k = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = j
	goto e
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= 1073741823 {
		goto L
	}
	f = c
	goto d
u:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto M
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, N, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	O = Fn1378(m, A)
	a = m.M
	if O == 0 {
		goto a
	}
	d = O
	goto k
v:
	aV = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	e = aV
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aZ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[50])))
	if X == B {
		goto K
	}
	o = e
	i = X
	p = B
	Y = b + 60
	Z = -2147483648
	goto C
L:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	v = c
	C = aj
	goto F
}
func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, at, b, au, u, v, C, w, av, aw, f, p, ax, ay, az, q int32
	var D, d, aA, E, aB, F, aC, r, aD, aE, aF, G, H, aG, h, aH int32
	var aI, I, J, aJ, K, aK, L, aL, aM, x, N, aN, y, aO, l, O int32
	var P, aP, aQ, aR, Q, e, aS, R, aT, S, aU, aV, c, s, T, aW int32
	var U, aX, V, aY, aZ, i, a0, a1, z, A, W, X, Y, Z, n, aa int32
	var j, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, g int32
	var ap, k, t, aq, ar, as, o int32
	var a2 int64
	_, _ = az, aF
	B = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	au = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == B {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+98279, b)
	a = m.M
a:
	as = m.G1
	Fn1375(m, as+84769, 529, as+2201)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
i:
	if h != 0 {
		goto t
	}
	g = 530
b:
	ap = m.G1
	Fn1375(m, ap+84769, g, ap+2201)
	a = m.M
	k = 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = k
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		o = k
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		o = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = k
	goto c
u:
	aG = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	h = aG
	goto i
v:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aA = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[47])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if F == 0 {
		goto u
	}
	aC = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	h = aC
	goto i
g:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	d = q
	goto e
h:
	w = 0
	av = m.G1
	aw = Fn1500(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, av+85637, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < w {
		goto v
	}
	if l2 != 0 {
		d = f
		goto e
	}
	if f != 0 {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+98279, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto h
t:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if aI&268435456 == 0 {
		goto y
	}
	aJ = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if L == 0 {
		goto z
	}
	aL = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	x = aL
A:
	if x != 0 {
		k = x
		goto j
	}
	g = 531
	goto b
y:
	N = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[48])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if l == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	e = l
l:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[51])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto C
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	c = aU
D:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto E
	}
	if 1073741823 < s {
		goto m
	}
	T = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aW = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[47])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if V == 0 {
		goto F
	}
	aY = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	i = aY
G:
	if i == 0 {
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G43
	if a0 == a1 {
		goto I
	}
	n = c
	aa = b + 60
	j = 0
	ab = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ac = Fn1367(m, n, aa, ab)
	a = m.M
	if j == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if ac == 0 {
		goto d
	}
	k = ac
	goto j
z:
	aM = m.Env.PyObject_GetAttr(m, d, K)
	a = m.M
	x = aM
	goto A
d:
	g = 532
	goto b
B:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto K
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, P, aQ)
	a = m.M
	if aR == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Q = Fn1378(m, y)
	a = m.M
	if Q == 0 {
		goto d
	}
	e = Q
	goto l
C:
	aV = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	c = aV
	goto D
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
H:
	al = 532
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		g = al
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		g = al
		goto b
	}
	ao = c
	goto p
E:
	aj = 532
	if 1073741823 < s {
		g = aj
		goto b
	}
	ak = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak == 0 {
		ao = e
		goto p
	}
	g = aj
	goto b
F:
	aZ = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	i = aZ
	goto G
I:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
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
	n = z
	aa = b + 56
	j = A
	ab = 2
	goto J
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[52])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[53])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[54])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[53]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[53])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[55]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[52]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[53])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[53])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[53]))) = aF + 1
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
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, b, v, l, N, w, O, x, P, y, Q, z, R, A, S int32
	var B, aA, aB, C, T, D, U, E, V, F, W, G, X, n, aC, aD int32
	var aE, H, aF, aG, Y, I, Z, J, aH, aa, ab, K, c, d, aI, aJ int32
	var aK, aL, ac, e, f, g, h, i, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j, p, aM, aN, aO, q, an, ao, r, ap, aq, s, ar int32
	var as, t, at, au, u, av, aw, ax, k int32
	var ay, aP, aQ, aR int64
	_, _ = aE, aO
	L = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	v = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == L {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 3620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+98279, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = m.G1
	Fn1639(m, ax+3570, 254, ax+787)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 3620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+98279, b+32)
	a = m.M
	goto c
w:
	j = d + 2
	goto a
x:
	j = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = Fn1804(m, l0, e, f, g, h, i)
	a = m.M
	if e == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		k = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = o
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = o
	goto e
s:
	Y = (1 - l2) & 3
	if Y == 0 {
		K = l2
		goto y
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
z:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		j = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto z
	}
	K = aa
y:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + K<<2
	d = K
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		j = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto B
	}
	j = d + 1
	goto a
t:
	H = 0
	aF = m.G1
	aG = Fn1757(m, l3, N, b+64, H, b+96, l2, l, aF+3620, H)
	a = m.M
	if aG < H {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = 0
	aA = m.G1
	aB = Fn1757(m, l3, N, b+64, B, b+96, l2, l, aA+3620, B)
	a = m.M
	if aB < B {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto r
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ac = d + 4
	if ac != 5 {
		c = c + 16
		d = ac
		goto A
	}
	goto b
	goto b
}
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[59])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[60])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[61])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[59]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[60]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[60])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[62]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[60])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[60]))) = aF + 1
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
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, I, ax, p, J, w, K, x, L, y, ay, az, z, N, A int32
	var O, q, aA, aB, aC, B, aD, aE, P, C, D, Q, aF, R, S, E int32
	var h, i, aG, aH, aI, aJ, T, aK, e, c, aL, aM, aN, U, r, aO int32
	var aP, aQ, V, f, aR, aS, k, s, W, X, aT, aU, l, Y, Z, F int32
	var G, aa, ab, aV, ac, aW, ad, aX, aY, ae, af, ag, ah, ai, aj, ak int32
	var al, d, am, H, j, an, ao, g, ap, aq, n, t, aZ, a0, a1, u int32
	var ar, as, v, at, au, av, o int32
	var a2 int64
	_, _ = aC, a1
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 33962
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+98279, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	av = m.G1
	Fn1958(m, av+33928, 1834, av+1003)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33962
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+98279, b+32)
	a = m.M
	goto c
t:
	n = h + 2
	goto b
u:
	n = h + 3
	goto b
f:
	aK = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == c {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+64))
	if aM != 0 {
		goto l
	}
	aN = m.G1
	U = 1848
	r = m.Env.PyObject_Repr(m, c)
	a = m.M
	if r == 0 {
		d = U
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[65])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aQ = m.G17
	if aP == aQ {
		f = r
		goto v
	}
	V = Fn2310(m, r, aO)
	a = m.M
	if V == 0 {
		d = U
		goto a
	}
	f = V
v:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[66])))
	k = m.Env.PyUnicode_Concat(m, aS, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto w
	}
	if 1073741823 < s {
		goto m
	}
	W = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = Fn1968(m, aU, b+60, -2147483647, X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	F = 1847
	if l == 0 {
		d = F
		goto a
	}
	G = 0
	Fn2007(m, l, G, G, G)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		d = F
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab == 0 {
		al = l
		goto o
	}
	d = F
a:
	am = m.G1
	Fn1958(m, am+33928, d, am+1003)
	a = m.M
	H = 0
	if e == H {
		g = H
		goto h
	}
	j = H
i:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		g = j
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		g = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
h:
	if c == 0 {
		o = g
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		o = g
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
p:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto x
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
y:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto y
	}
	E = R
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = E
	i = b + 72 + E<<2
z:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if aG == 0 {
		n = h
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aH != 0 {
		goto A
	}
	n = h + 1
	goto b
q:
	B = 0
	aD = m.G1
	aE = Fn2256(m, l3, J, b+56, B, b+72, l2, p, aD+33962, B)
	a = m.M
	if aE < B {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ay = m.G1
	az = Fn2256(m, l3, J, b+56, y, b+72, l2, p, ay+33962, y)
	a = m.M
	if az < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
A:
	aI = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aJ == 0 {
		goto u
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto z
	}
	goto f
o:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = 1847
	goto a
w:
	aj = 1847
	if 1073741823 < s {
		d = aj
		goto a
	}
	ak = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		d = aj
		goto a
	}
	al = f
	goto o
l:
	aV = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[67])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ad == 0 {
		goto F
	}
	aX = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, c)
	a = m.M
	ae = aX
G:
	if -1 < ae {
		goto H
	}
	af = m.G1
	Fn1958(m, af+33928, 1849, af+1003)
	a = m.M
	j = 0
	goto i
F:
	aY = m.Env.PyObject_SetAttr(m, e, ac, c)
	a = m.M
	ae = aY
	goto G
H:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		j = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	j = ai
	goto i
}
func Fn2771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, C, at, l, D, s, E, t, F, u, au, av, v, G, w int32
	var H, n, aw, ax, ay, x, az, aA, I, y, z, J, aB, K, L, A int32
	var e, f, aC, aD, aE, aF, N, aG, O, i, d, aH, P, aI, aJ, c int32
	var Q, aK, R, aL, S, aM, aN, g, aO, aP, o, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, B, af, ag, ah, ai, h, aj, ak, al int32
	var am, j, p, aQ, aR, aS, q, an, ao, r, ap, aq, ar, k int32
	var aT int64
	_, _ = ay, aS
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	aT = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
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
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+98279, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ar = m.G1
	Fn2586(m, ar+72105, 326, ar+1061)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 72254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+98279, b+32)
	a = m.M
	goto c
t:
	j = e + 2
	goto b
u:
	j = e + 3
	goto b
f:
	aG = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[70])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if P == 0 {
		goto v
	}
	aI = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = aI
w:
	if c == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	aK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if S == 0 {
		goto y
	}
	aM = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	g = aM
z:
	if g == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if o == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		h = ab
		goto n
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	h = ad
n:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if i == 0 {
		k = h
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = h
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = h
	goto e
p:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto B
	}
	y = l2
	z = b + 56 + l2<<2
	J = I
C:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB == 0 {
		j = y
		goto b
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto C
	}
	A = K
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = A
	f = b + 56 + A<<2
D:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto E
	}
	j = e + 1
	goto b
q:
	x = 0
	az = m.G1
	aA = Fn2696(m, l3, D, b+64, x, b+56, l2, l, az+72254, x)
	a = m.M
	if aA < x {
		goto c
	}
	goto p
h:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto f
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = 0
	au = m.G1
	av = Fn2696(m, l3, D, b+64, u, b+56, l2, l, au+72254, u)
	a = m.M
	if av < u {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto i
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto u
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto D
	}
	goto f
v:
	aJ = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = aJ
	goto w
a:
	ai = m.G1
	Fn2586(m, ai+72105, 327, ai+1061)
	a = m.M
	h = 0
	goto n
y:
	aN = m.Env.PyObject_GetAttr(m, d, R)
	a = m.M
	g = aN
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	B = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		ag = B
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto a
	}
	ag = af
J:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn3245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, y, ax, s, t, z, u, A, ay, az, B, aA, k, C, v int32
	var aB, l, aC, aD, aE, n, D, E, o, F, w, x, G, aF, p, H int32
	var e, c, I, J, aG, aH, d, K, L, N, aI, aJ, aK, aL, g, aM int32
	var O, P, Q, aN, aO, aP, q, R, S, T, U, V, W, X, Y, aQ int32
	var aR, Z, aS, aT, i, aa, ab, ac, ad, ae, aU, aV, r, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, f, ar, h, as, at, au, av int32
	var j int32
	var aW int64
	_, _, _ = aE, aM, aP
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aW = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 2738
	aM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	O = g + 5792
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 1 {
		goto x
	}
	P = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	if l2 < 1 {
		goto z
	}
	Q = g + 24710
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, g+98279, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	T = m.G1
	Fn3033(m, T+2714, 317, T+1449)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
g:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if e == 0 {
		j = h
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		j = h
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = h
	goto c
a:
	ar = m.G1
	Fn3033(m, ar+2714, f, ar+1449)
	a = m.M
	h = 0
	goto g
l:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	f = aq
	goto a
B:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		f = N
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	ao = 329
	if an != 0 {
		f = ao
		goto a
	}
	ap = d
	aq = ao
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if V != 0 {
		goto C
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	Z = 330
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = Fn3032(m, aT, b+60, -2147483647)
	a = m.M
	if i == Y {
		f = Z
		goto a
	}
	aa = 0
	Fn3066(m, i, aa, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		f = Z
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	ad = 330
	if ac == 0 {
		ap = i
		aq = ad
		goto l
	}
	f = ad
	goto a
D:
	U = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if U < 0 {
		goto B
	}
	V = U
	goto m
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
E:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto o
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	N = 329
	if d == 0 {
		f = N
		goto a
	}
	aI = m.G31
	if d == aI {
		goto p
	}
	aJ = m.G30
	if d == aJ {
		goto p
	}
	aK = m.G5
	if d != aK {
		goto D
	}
p:
	aL = m.G31
	V = base.B2i32(d == aL)
	goto m
h:
	switch l2 + -1 {
	case 0:
		w = 0
		goto q
	case 1:
		goto F
	default:
		goto u
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	ay = m.G1
	az = Fn3205(m, l3, l1+l2<<2, b+56, b+72, l2, s, ay+2738)
	a = m.M
	if az < 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		v = B
		goto G
	}
	aA = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[75])))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	v = k
G:
	if l2 != 0 {
		e = v
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB != 0 {
		e = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 2738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+98279, b+32)
	a = m.M
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto i
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		e = w
		goto d
	}
	aF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[75])))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
F:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	w = o
	goto q
v:
	O = g + 6863
	goto w
x:
	P = 1
	goto y
z:
	Q = g + 98896
	goto A
C:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if r == 0 {
		f = 331
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		h = aj
		goto g
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	h = al
	goto g
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, D, aw, v, w, E, x, F, ax, ay, G, az, i, H, y int32
	var aA, j, aB, aC, aD, k, I, J, l, K, z, A, L, aE, n, N int32
	var e, aF, O, o, aG, P, aH, f, aI, Q, R, S, aJ, aK, aL, p int32
	var T, U, V, aM, W, X, d, aN, aO, aP, Y, Z, aa, q, B, aQ int32
	var aR, aS, ab, ac, aT, aU, c, ad, ae, af, ag, aV, aW, r, ah, C int32
	var ai, aj, ak, al, am, an, ao, ap, s, aq, g, t, ar, as, u, at int32
	var au, h int32
	var aX int64
	_, _, _ = aD, aI, aL
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 81865
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	Q = f + 5792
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
	S = f + 24710
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, f+98279, b)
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
	Fn3033(m, V+81601, 458, V+1449)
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
	s = 459
f:
	aq = m.G1
	Fn3033(m, aq+81601, s, aq+1449)
	a = m.M
	g = X
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto g
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		h = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		h = g
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = g
	goto b
A:
	aM = m.Env.PyObject_SetAttr(m, o, O, e)
	a = m.M
	W = aM
	goto l
c:
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[81])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if P == 0 {
		goto A
	}
	aH = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, o, O, e)
	a = m.M
	W = aH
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
	ax = m.G1
	ay = Fn3205(m, l3, l1+l2<<2, b+64, b+56, l2, v, ax+81865)
	a = m.M
	if ay < 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G != 0 {
		y = G
		goto C
	}
	az = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75])))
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
		e = y
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA != 0 {
		e = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, j+98279, b+32)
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
		e = z
		goto c
	}
	aE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[75])))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	e = n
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
	Q = f + 6863
	goto u
v:
	R = 1
	goto w
x:
	S = f + 98896
	goto y
z:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		aN = m.G1
		aO = m.G6
		aP = *(*int32)(unsafe.Add(a, uint32(aO)))
		m.Env.PyErr_SetString(m, aP, aN+46286)
		a = m.M
		s = 460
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
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[82])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[83])))
	if B != aQ {
		goto K
	}
	ab = 24
L:
	ac = *(*int32)(unsafe.Add(a, uint32(q+ab)))
	if ac == 0 {
		goto o
	}
	aT = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Z, -2147483646, 0)
	a = m.M
	c = aT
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
	af = 460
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto h
	}
	C = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		aj = C
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai
O:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if r == 0 {
		s = af
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		g = an
		goto m
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	g = ap
	goto m
o:
	aU = m.Env.PyObject_VectorcallDict(m, q, Z, int32(-2147483646), int32(0))
	a = m.M
	c = aU
	goto M
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aR&8 == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ab = aS
	goto L
}
func Fn3376(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, g, T, U, V, W, X, Y, x, h, Z, aa, ab int32
	var ac, ad, ae, y, o, af, ag, ah, ai, aj, z, p, ak, al, am, an int32
	var ao, A, i, ap, aq, ar, as, at, au, B, q, av, aw, ax, ay, az int32
	var C, j, aA, aB, aC, aD, aE, aF, D, k, aG, aH, aI, aJ, aK, aL int32
	var E, r, aM, aN, aO, aP, aQ, F, d, aR, aS, aT, aU, aV, aW, aX int32
	var G, l, aY, aZ, a0, a1, a2, a3, H, e, a4, a5, a6, a7, a8, a9 int32
	var ba, I, n, bb, bc, bd, be, bf, J, s, bg, bh, bi, bj, bk, K int32
	var f, bl, bm, bn, bo, bp, L, N, O, u, P, v, Q, R, t int32
	var bq, br, bs int64
	S = m.G0
	b = S - 96
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	g = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	x = Fn3385(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	y = Fn3385(m, b+56, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))) = y
	if y == 0 {
		goto a
	}
	o = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	z = Fn3385(m, b+52, b+64, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98]))) = z
	if z == 0 {
		goto a
	}
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	an = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	A = Fn3385(m, b+48, b+64, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	B = Fn3385(m, b+44, b+64, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))) = B
	if B == 0 {
		goto a
	}
	q = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	C = Fn3385(m, b+40, b+64, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	D = Fn3385(m, b+36, b+64, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	E = Fn3385(m, b+32, b+64, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116]))) = E
	if E == 0 {
		goto a
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	F = Fn3385(m, b+28, b+64, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	G = Fn3385(m, b+24, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	H = Fn3385(m, b+20, b+64, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	I = Fn3385(m, b+16, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(bq, int64(32))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	J = Fn3385(m, b+12, b+64, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	K = Fn3385(m, b+8, b+64, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135]))) = K
	if K == 0 {
		goto a
	}
	f = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	br = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bs
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	L = Fn3385(m, b+4, b+64, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = L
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
	m.G0 = b + 96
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
func Fn3587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ap, b, aq, y, z, H, ar, as, g, q, at, au, av, r, I int32
	var i, aw, J, A, ax, K, ay, s, az, aA, aB, L, N, aC, c, j int32
	var B, aD, O, P, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, t int32
	var Q, aP, u, C, R, e, aQ, S, aR, T, aS, aT, h, d, U, V int32
	var D, aU, W, X, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, v int32
	var Y, a6, E, w, Z, f, F, a7, a8, a9, aa, ba, bb, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, k, l, n, al, o, x, am, an, ao int32
	var p int32
	var bc int64
	_, _ = av, aB
	G = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aq = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == G {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+98279, b)
	a = m.M
a:
	ao = m.G1
	Fn3470(m, ao+84025, 82, ao+1529)
	a = m.M
	p = 0
b:
	m.G0 = b + 96
	return p
i:
	j = 0
	if c == j {
		k = j
		l = j
		n = j
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = m.G17
	if B != aD {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto t
	}
	e = c
e:
	aQ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[145])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if T == 0 {
		goto u
	}
	aS = m.T0[T].(func(*base.Module, int32, int32) int32)(m, i, S)
	a = m.M
	h = aS
v:
	if h != 0 {
		goto w
	}
	Y = 0
x:
	k = e
	l = 0
	n = Y
c:
	Fn3447(m, l)
	a = m.M
	Fn3447(m, k)
	a = m.M
	Fn3447(m, n)
	a = m.M
	al = m.G1
	Fn3470(m, al+84025, 83, al+1529)
	a = m.M
	o = j
y:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = o
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		p = o
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	if an != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	goto b
z:
	aC = m.Env.PyObject_GetAttr(m, A, J)
	a = m.M
	c = aC
	goto i
A:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	aw = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[143])))
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(A)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if K == 0 {
		goto z
	}
	ay = m.T0[K].(func(*base.Module, int32, int32) int32)(m, A, J)
	a = m.M
	c = ay
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	i = r
	goto f
h:
	ar = m.G1
	as = Fn3576(m, l3, l1+l2<<2, b+64, b+60, l2, y, ar+84124)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as < 0 {
		goto A
	}
	if l2 != 0 {
		i = g
		goto f
	}
	if g != 0 {
		i = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+98279, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
j:
	if 1073741823 < C {
		e = u
		goto e
	}
	R = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto e
s:
	aE = m.G36
	if B != aE {
		goto D
	}
	aF = m.G36
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+44))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aH
k:
	if t != 0 {
		goto E
	}
	Q = 0
	k = Q
	l = c
	n = Q
	goto c
t:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	u = c
	C = P
	goto j
D:
	aI = m.G35
	if B == aI {
		aJ = m.G35
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
		aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aL
		goto k
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[144])))
	aO = m.Env.PyObject_Format(m, c, aN)
	a = m.M
	t = aO
	goto k
E:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	C = aP
	goto j
u:
	aT = m.Env.PyObject_GetAttr(m, i, S)
	a = m.M
	h = aT
	goto v
d:
	F = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ac = 25
	ad = 31
	ae = 2
	af = 7
	ag = Fn3586(m, b+64, 5, ba+bb+3, ab<<(uint(ac)%32)>>(uint(ad)%32)+int32(uint32(ab)>>(uint(ae)%32))&af|(aa<<(uint(ac)%32)>>(uint(ad)%32)+int32(uint32(aa)>>(uint(ae)%32))&af))
	a = m.M
	if ag != 0 {
		goto F
	}
	k = e
	l = f
	n = 0
	goto c
l:
	if 1073741823 < E {
		f = w
		goto d
	}
	Z = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		f = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto d
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = a6
	w = v
	goto l
w:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	d = Fn3467(m, h, b+64|4, -2147483648)
	a = m.M
	if d == 0 {
		k = e
		l = h
		n = 0
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G17
	if D != aU {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W <= 1073741823 {
		goto I
	}
	f = d
	goto d
H:
	aV = m.G36
	if D != aV {
		goto J
	}
	aW = m.G36
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = aY
n:
	if v != 0 {
		goto G
	}
	Y = d
	goto x
I:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	E = X
	w = d
	goto l
J:
	aZ = m.G35
	if D == aZ {
		a0 = m.G35
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
		a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a2
		goto n
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
	a5 = m.Env.PyObject_Format(m, d, a4)
	a = m.M
	v = a5
	goto n
F:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	o = ag
	goto y
}
func Fn4204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aq, b, D, k, E, r, F, s, G, t, H, ar, as, u, I int32
	var v, J, w, K, l, at, au, av, aw, ax, L, N, x, y, ay, z int32
	var A, d, e, az, aA, aB, aC, O, aD, P, f, g, c, aE, Q, aF int32
	var aG, R, S, aH, T, aI, U, aJ, aK, V, aL, W, aM, X, aN, aO int32
	var aP, aQ, Y, Z, aa, ab, B, ac, h, ad, ae, af, ag, ah, ai, i int32
	var n, aR, aS, aT, o, aj, ak, p, al, am, q, an, ao, ap, j int32
	var aU, aV int64
	_, _ = av, aT
	C = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+98279, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ap = m.G1
	Fn4117(m, ap+78991, 88, ap+1880)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, n+98279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
u:
	i = l2 + y
	goto a
e:
	aD = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[151])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if Q == 0 {
		goto v
	}
	aF = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, g)
	a = m.M
	R = aF
w:
	S = 0
	if S <= R {
		goto x
	}
	B = 89
l:
	ac = m.G1
	Fn4117(m, ac+78991, B, ac+1880)
	a = m.M
	h = S
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		j = h
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	L = 3
	N = l2 & L
	if N == L {
		A = l2
		goto y
	}
	x = b + 80 + l2<<2
	y = 0
z:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == 0 {
		goto u
	}
	z = y + 1
	if N^z != 3 {
		x = x + 4
		y = z
		goto z
	}
	A = l2 + z
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + A<<2
	e = A
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az == 0 {
		i = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aA != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aw = m.G1
	ax = Fn4188(m, l3, E, b+64, b+80, l2, k, aw+81865)
	a = m.M
	if ax < 0 {
		goto b
	}
	goto o
i:
	if l2 != 3 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ar = m.G1
	as = Fn4188(m, l3, E, b+64, b+80, l2, k, ar+81865)
	a = m.M
	if as < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	aB = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aC == 0 {
		goto t
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto A
	}
	goto e
v:
	aG = m.Env.PyObject_SetAttr(m, c, P, g)
	a = m.M
	R = aG
	goto w
x:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[152])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	if U == 0 {
		goto I
	}
	aJ = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, f)
	a = m.M
	V = aJ
J:
	if 0 <= V {
		goto K
	}
	B = 90
	goto l
I:
	aK = m.Env.PyObject_SetAttr(m, c, T, f)
	a = m.M
	V = aK
	goto J
K:
	aL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[153])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+76))
	if X == 0 {
		goto L
	}
	aN = m.G30
	aO = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, aN)
	a = m.M
	Y = aO
M:
	if 0 <= Y {
		goto N
	}
	B = 91
	goto l
L:
	aP = m.G30
	aQ = m.Env.PyObject_SetAttr(m, c, W, aP)
	a = m.M
	Y = aQ
	goto M
N:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto m
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto m
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, B, at, l, C, t, D, u, E, au, av, v, F, w, G int32
	var n, aw, ax, ay, az, aA, H, x, y, I, aB, J, K, z, e, f int32
	var aC, aD, aE, aF, L, aG, N, i, c, aH, O, aI, aJ, aK, aL, P int32
	var Q, aM, R, aN, S, aO, aP, g, T, U, aQ, aR, V, aS, W, aT int32
	var aU, d, X, Y, aV, aW, o, Z, A, aa, ab, ac, ad, ae, af, ag int32
	var ah, p, ai, h, aj, ak, al, am, j, q, aX, aY, aZ, r, an, ao int32
	var s, ap, aq, ar, k int32
	var a0 int64
	_, _ = ay, aZ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	a0 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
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
	C = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 60699
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+98279, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ar = m.G1
	Fn4117(m, ar+60660, 252, ar+1880)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 60699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, q+98279, b+32)
	a = m.M
	goto b
s:
	j = e + 2
	goto a
t:
	j = e + 3
	goto a
e:
	aG = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[153])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if O == 0 {
		goto u
	}
	aI = m.G31
	aJ = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, aI)
	a = m.M
	P = aJ
v:
	Q = 0
	if Q <= P {
		goto w
	}
	p = 253
g:
	ai = m.G1
	Fn4117(m, ai+60660, p, ai+1880)
	a = m.M
	h = Q
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if i == 0 {
		k = h
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = h
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = h
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
y:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if aB == 0 {
		j = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto y
	}
	z = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
z:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto A
	}
	j = e + 1
	goto a
p:
	az = m.G1
	aA = Fn4188(m, l3, C, b+56, b+72, l2, l, az+60699)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	au = m.G1
	av = Fn4188(m, l3, C, b+56, b+72, l2, l, au+60699)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
A:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto e
u:
	aK = m.G31
	aL = m.Env.PyObject_SetAttr(m, c, N, aK)
	a = m.M
	P = aL
	goto v
w:
	aM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[152])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if S == 0 {
		goto F
	}
	aO = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = aO
G:
	if g != 0 {
		goto H
	}
	p = 254
	goto g
F:
	aP = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = aP
	goto G
H:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aQ = m.G5
	if g == aQ {
		goto h
	}
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[152])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if W == 0 {
		goto I
	}
	aT = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aT
J:
	X = 255
	if d == 0 {
		p = X
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto i
	}
	A = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		ab = A
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if o == 0 {
		p = X
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto l
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto l
I:
	aU = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aU
	goto J
}
func Fn4278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ar, b, as, u, v, z, at, au, e, n, av, aw, ax, o, A int32
	var c, B, C, ay, az, p, D, E, q, aA, aB, aC, F, G, H, I int32
	var J, K, aD, w, aE, h, L, N, aF, aG, aH, O, d, aI, P, aJ int32
	var Q, aK, aL, g, R, S, aM, aN, r, T, U, V, W, X, Y, Z int32
	var aa, aO, aP, s, ab, ac, ad, ae, af, ag, ah, i, ai, aj, t, ak int32
	var al, f, am, x, an, j, k, ao, ap, aq, l int32
	var aQ int64
	_, _ = ax, aC
	y = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	as = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == y {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 50679
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+98279, b)
	a = m.M
b:
	aq = m.G1
	Fn4117(m, aq+50650, 643, aq+1880)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		l = j
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
a:
	am = m.G1
	Fn4117(m, am+50650, f, am+1880)
	a = m.M
	x = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == x {
		l = x
		goto c
	}
	j = x
	k = an
	goto d
v:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
w:
	K = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[159])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[160])))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aD, w, aE)
	a = m.M
	if h == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	d = h
i:
	aI = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[161])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if Q == 0 {
		goto y
	}
	aK = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	g = aK
z:
	if g == 0 {
		i = d
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if r != 0 {
		goto A
	}
	f = 645
	goto a
B:
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
C:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto n
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p != 0 {
		goto v
	}
	f = 644
	goto a
f:
	if l2 != 1 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto e
g:
	at = m.G1
	au = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, u, at+50679)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < 0 {
		goto B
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 50679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+98279, b+32)
	a = m.M
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto g
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	t = 645
	if i == 0 {
		f = t
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		f = t
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = t
	goto a
p:
	i = 0
	goto j
x:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto F
	}
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, N, aG)
	a = m.M
	if aH == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	O = Fn4133(m, w)
	a = m.M
	if O == 0 {
		goto p
	}
	d = O
	goto i
y:
	aL = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	g = aL
	goto z
A:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
G:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, aP, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if s == 0 {
		f = 646
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		j = af
		k = c
		goto d
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	j = ah
	k = c
	goto d
}
func Fn4516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G28
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+42035)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn4317(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn4515(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[164])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G21
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G20
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 41571
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+98801, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn4512(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G20
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn4519(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn4518(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ar, f, i, as, at, y, au, av, aw, ax, z, p, ay, A, az int32
	var aA, e, aB, aC, aD, aE, B, C, D, E, F, aF, aG, q, aH, aI int32
	var aJ, G, r, aK, H, aL, aM, g, aN, aO, I, J, K, aP, aQ, s int32
	var aR, L, t, aS, N, aT, aU, c, O, aV, aW, P, u, aX, Q, R int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, S, T, a6, d, U, V, a7, W int32
	var v, a8, X, a9, ba, Y, n, Z, h, aa, ab, bb, bc, j, ac, ad int32
	var ae, af, ag, ah, o, ai, aj, w, ak, k, l, al, am, b, bd, an int32
	var be, ao int32
	var bf, bg, ap, aq int64
	var bh float64
	x = 0
	ar = m.G0
	f = ar - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto p
	case 1:
		goto q
	default:
		ao = x
	}
r:
	m.G0 = f + 16
	return ao
f:
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = be
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4723(m, l0)
	a = m.M
	goto f
a:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == 0 {
		goto c
	}
	an = m.G1
	Fn4925(m)
	a = m.M
	Fn4709(m, an+77010, b, an+1425)
	a = m.M
	goto c
d:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		b = k
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = k
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if D != 0 {
		goto s
	}
	aF = m.G82
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = 0
	Fn4743(m, aG, q, q, q)
	a = m.M
	b = 599
	goto a
q:
	if l2 != 0 {
		goto t
	}
	b = 602
	goto a
p:
	at = m.G5
	if l2 == at {
		goto u
	}
	y = 597
	if l2 == 0 {
		b = y
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+64609)
	a = m.M
	b = y
	goto a
u:
	ax = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[165])))
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if A == 0 {
		goto v
	}
	az = m.T0[A].(func(*base.Module, int32, int32) int32)(m, p, z)
	a = m.M
	e = az
w:
	if e != 0 {
		goto x
	}
	b = 598
	goto a
v:
	aA = m.Env.PyObject_GetAttr(m, p, z)
	a = m.M
	e = aA
	goto w
x:
	aB = m.G31
	if e == aB {
		goto i
	}
	aC = m.G30
	if e == aC {
		goto i
	}
	aD = m.G5
	if e != aD {
		goto y
	}
i:
	aE = m.G31
	D = base.B2i32(e == aE)
	goto g
y:
	B = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= B {
		D = B
		goto g
	}
	k = 598
	l = e
	goto d
t:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	goto c
s:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[166])))
	if aI == 0 {
		goto j
	}
	aJ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[165])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if H == 0 {
		goto A
	}
	aL = m.T0[H].(func(*base.Module, int32, int32) int32)(m, r, G)
	a = m.M
	g = aL
B:
	if g != 0 {
		goto C
	}
	b = 600
	goto a
j:
	aR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[165])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if N == 0 {
		goto D
	}
	aT = m.T0[N].(func(*base.Module, int32, int32) int32)(m, t, L)
	a = m.M
	c = aT
E:
	if c != 0 {
		goto F
	}
	b = 601
	goto a
A:
	aM = m.Env.PyObject_GetAttr(m, r, G)
	a = m.M
	g = aM
	goto B
C:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[169])))
	I = Fn4909(m, g, aO)
	a = m.M
	if !(0 <= I) {
		k = 600
		l = g
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if I != 0 {
		goto j
	}
	aP = m.G23
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = 0
	Fn4743(m, aQ, s, s, s)
	a = m.M
	b = 600
	goto a
D:
	aU = m.Env.PyObject_GetAttr(m, t, L)
	a = m.M
	c = aU
	goto E
F:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G36
	aW = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[167])))
	if O != aV {
		goto G
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&1 == 0 {
		goto H
	}
	aX = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	d = aX
b:
	if d != 0 {
		goto I
	}
	k = 601
	l = c
	goto d
J:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 0 {
		goto K
	}
	T = S
L:
	a6 = m.Env.PyLong_FromLong(m, T+-1)
	a = m.M
	d = a6
	goto b
G:
	a3 = m.G35
	if O != a3 {
		goto M
	}
	bh = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a4 = m.Env.PyFloat_FromDouble(m, base.F64_add(bh, float64(-1)))
	a = m.M
	d = a4
	goto b
H:
	Q = u & 2
	R = int32(uint32(u) >> 3)
	if R == 1 {
		goto J
	}
	if R != 2 {
		goto N
	}
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ap = bf<<30 | bg
	if Q != 0 {
		goto O
	}
	aq = ap
P:
	aY = m.Env.PyLong_FromLongLong(m, aq+-1)
	a = m.M
	d = aY
	goto b
N:
	aZ = m.G36
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	d = a2
	goto b
O:
	aq = 0 - ap
	goto P
M:
	a5 = m.Env.PyNumber_InPlaceSubtract(m, c, P)
	a = m.M
	d = a5
	goto b
K:
	T = 0 - S
	goto L
I:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a7 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[165])))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if X == 0 {
		goto Q
	}
	a9 = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, v, W, d)
	a = m.M
	Y = a9
R:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y < 0 {
		goto S
	}
	if 1073741823 < n {
		goto m
	}
	Z = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
T:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	j = m.Env.PyObject_VectorcallMethod(m, bc, f+4, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ae = 602
	if j == 0 {
		b = ae
		goto a
	}
	af = Fn4924(m, l0, j, f+12)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if af == 1 {
		goto U
	}
	if af != 0 {
		b = ae
		goto a
	}
	goto c
Q:
	ba = m.Env.PyObject_SetAttr(m, v, W, d)
	a = m.M
	Y = ba
	goto R
S:
	w = 601
	if 1073741823 < n {
		b = w
		goto a
	}
	ak = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		b = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = w
	goto a
U:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ax, b, ay, w, x, D, y, az, aA, g, p, aB, aC, aD, q int32
	var E, f, F, aE, z, aF, l, G, r, aG, aH, aI, H, I, J, aJ int32
	var aK, aL, K, L, c, aM, N, aN, O, aO, aP, d, s, P, aQ, aR int32
	var A, B, Q, R, S, T, n, U, j, V, aS, aT, W, h, X, Y int32
	var Z, aa, aU, ab, aV, ac, aW, aX, ad, ae, af, i, aY, ag, aZ, ah int32
	var a0, a1, ai, aj, ak, al, am, an, ao, ap, t, u, aq, ar, as, at int32
	var e, au, k, v, av, aw, o int32
	var a2 int64
	_, _ = aD, aI
	C = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ay = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == C {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+98279, b)
	a = m.M
b:
	L = m.G1
	Fn5456(m, L+80369, 920, L+939)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		o = k
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		o = k
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		o = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = k
	goto c
a:
	au = m.G1
	Fn5456(m, au+80369, e, au+939)
	a = m.M
	k = 0
	goto d
e:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[173])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if O == 0 {
		goto t
	}
	aO = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aO
u:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto v
	}
	if 1073741823 < s {
		goto j
	}
	P = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G43
	if aQ == aR {
		goto w
	}
	n = d
	U = b + 60
	j = 0
	V = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	W = 0
	h = Fn5445(m, n, U, V, W)
	a = m.M
	if j == W {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if h != 0 {
		goto y
	}
	e = 921
	goto a
z:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto l
	}
	aJ = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, J, aK)
	a = m.M
	if aL != 0 {
		goto A
	}
	e = 921
	goto a
B:
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	F = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[171])))
	z = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[172])))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aE, z, aF)
	a = m.M
	if l == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	c = l
	goto e
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	f = q
	goto g
i:
	y = 0
	az = m.G1
	aA = Fn5575(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, az+81865, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < y {
		goto B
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+98279, b+32)
	a = m.M
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto i
l:
	K = Fn5459(m, z)
	a = m.M
	if K != 0 {
		c = K
		goto e
	}
	e = 921
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
t:
	aP = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aP
	goto u
m:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = as
	goto a
n:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		e = t
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		e = t
		goto a
	}
	as = t
	at = u
	goto m
v:
	if s <= 1073741823 {
		goto E
	}
	e = 921
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	n = A
	U = b + 56
	j = B
	V = 2
	goto x
y:
	aU = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[175])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if ac == 0 {
		goto H
	}
	aW = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, f, ab, h)
	a = m.M
	ad = aW
I:
	if 0 <= ad {
		goto J
	}
	t = 921
	u = h
	goto n
H:
	aX = m.Env.PyObject_SetAttr(m, f, ab, h)
	a = m.M
	ad = aX
	goto I
J:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		e = 922
		goto a
	}
	aY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[176])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ah == 0 {
		goto K
	}
	a0 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, f, ag, i)
	a = m.M
	ai = a0
L:
	if 0 <= ai {
		goto M
	}
	t = 922
	u = i
	goto n
K:
	a1 = m.Env.PyObject_SetAttr(m, f, ag, i)
	a = m.M
	ai = a1
	goto L
M:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		k = al
		goto d
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	k = an
	goto d
E:
	ao = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	ap = 921
	if ao != 0 {
		e = ap
		goto a
	}
	as = ap
	at = c
	goto m
}
func Fn5699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, b, v, l, N, w, O, x, P, y, Q, z, R, A, S int32
	var B, aA, aB, C, T, D, U, E, V, F, W, G, X, n, aC, aD int32
	var aE, H, aF, aG, Y, I, Z, J, aH, aa, ab, K, c, d, aI, aJ int32
	var aK, aL, ac, e, f, g, h, i, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j, p, aM, aN, aO, q, an, ao, r, ap, aq, s, ar int32
	var as, t, at, au, u, av, aw, ax, k int32
	var ay, aP, aQ, aR int64
	_, _ = aE, aO
	L = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	v = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == L {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+98279, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = m.G1
	Fn5456(m, ax+71005, 941, ax+939)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+98279, b+32)
	a = m.M
	goto c
w:
	j = d + 2
	goto a
x:
	j = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = Fn5700(m, e, f, g, h, i)
	a = m.M
	if e == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		k = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = o
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = o
	goto e
s:
	Y = (1 - l2) & 3
	if Y == 0 {
		K = l2
		goto y
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
z:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		j = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto z
	}
	K = aa
y:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + K<<2
	d = K
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		j = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto B
	}
	j = d + 1
	goto a
t:
	H = 0
	aF = m.G1
	aG = Fn5575(m, l3, N, b+64, H, b+96, l2, l, aF+71047, H)
	a = m.M
	if aG < H {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = 0
	aA = m.G1
	aB = Fn5575(m, l3, N, b+64, B, b+96, l2, l, aA+71047, B)
	a = m.M
	if aB < B {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto r
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ac = d + 4
	if ac != 5 {
		c = c + 16
		d = ac
		goto A
	}
	goto b
	goto b
}
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, b, v, l, N, w, O, x, P, y, Q, z, R, A, S int32
	var B, aA, aB, C, T, D, U, E, V, F, W, G, X, n, aC, aD int32
	var aE, H, aF, aG, Y, I, Z, J, aH, aa, ab, K, c, d, aI, aJ int32
	var aK, aL, ac, e, f, g, h, i, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j, p, aM, aN, aO, q, an, ao, r, ap, aq, s, ar int32
	var as, t, at, au, u, av, aw, ax, k int32
	var ay, aP, aQ, aR int64
	_, _ = aE, aO
	L = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	v = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == L {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66281
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+98279, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = m.G1
	Fn5925(m, ax+66274, 50, ax+1863)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 66281
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+98279, b+32)
	a = m.M
	goto c
w:
	j = d + 2
	goto a
x:
	j = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = Fn5968(m, e, f, g, h, i)
	a = m.M
	if e == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		k = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = o
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = o
	goto e
s:
	Y = (1 - l2) & 3
	if Y == 0 {
		K = l2
		goto y
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
z:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		j = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto z
	}
	K = aa
y:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + K<<2
	d = K
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		j = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto B
	}
	j = d + 1
	goto a
t:
	H = 0
	aF = m.G1
	aG = Fn5967(m, l3, N, b+64, H, b+96, l2, l, aF+66281, H)
	a = m.M
	if aG < H {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = 0
	aA = m.G1
	aB = Fn5967(m, l3, N, b+64, B, b+96, l2, l, aA+66281, B)
	a = m.M
	if aB < B {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto r
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ac = d + 4
	if ac != 5 {
		c = c + 16
		d = ac
		goto A
	}
	goto b
	goto b
}
func Fn6334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ax, b, ay, w, x, C, az, D, aA, g, p, aB, aC, aD, q int32
	var E, f, F, aE, y, aF, l, G, r, aG, aH, aI, H, I, J, aJ int32
	var aK, aL, K, L, c, aM, N, aN, O, aO, aP, d, s, P, aQ, aR int32
	var z, A, Q, R, S, T, n, U, j, V, W, h, X, Y, Z, aa int32
	var aS, ab, aT, ac, aU, aV, ad, ae, af, i, aW, ag, aX, ah, aY, aZ int32
	var ai, aj, ak, al, am, an, ao, ap, t, u, aq, ar, as, at, e, au int32
	var k, v, av, aw, o int32
	var a0 int64
	_, _ = aD, aI
	B = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ay = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == B {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+98279, b)
	a = m.M
b:
	L = m.G1
	Fn6214(m, L+80159, 55, L+2050)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		o = k
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		o = k
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		o = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = k
	goto c
a:
	au = m.G1
	Fn6214(m, au+80159, e, au+2050)
	a = m.M
	k = 0
	goto d
e:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[186])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if O == 0 {
		goto t
	}
	aO = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aO
u:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto v
	}
	if 1073741823 < s {
		goto j
	}
	P = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G43
	if aQ == aR {
		goto w
	}
	n = d
	U = b + 60
	j = 0
	V = -2147483648
x:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	h = Fn6204(m, n, U, V)
	a = m.M
	if j == W {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if h != 0 {
		goto y
	}
	e = 56
	goto a
z:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto l
	}
	aJ = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, J, aK)
	a = m.M
	if aL != 0 {
		goto A
	}
	e = 56
	goto a
B:
	if g == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	F = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[184])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[185])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aE, y, aF)
	a = m.M
	if l == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	c = l
	goto e
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	f = q
	goto g
i:
	az = m.G1
	D = 0
	aA = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, w, az+81865, D)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < D {
		goto B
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+98279, b+32)
	a = m.M
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto i
l:
	K = Fn6217(m, y)
	a = m.M
	if K != 0 {
		c = K
		goto e
	}
	e = 56
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
t:
	aP = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aP
	goto u
m:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = as
	goto a
n:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		e = t
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		e = t
		goto a
	}
	as = t
	at = u
	goto m
v:
	if s <= 1073741823 {
		goto E
	}
	e = 56
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
F:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	n = z
	U = b + 56
	j = A
	V = 1
	goto x
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[187])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if ac == 0 {
		goto H
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, f, ab, h)
	a = m.M
	ad = aU
I:
	if 0 <= ad {
		goto J
	}
	t = 56
	u = h
	goto n
H:
	aV = m.Env.PyObject_SetAttr(m, f, ab, h)
	a = m.M
	ad = aV
	goto I
J:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i == 0 {
		e = 57
		goto a
	}
	aW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188])))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if ah == 0 {
		goto K
	}
	aY = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, f, ag, i)
	a = m.M
	ai = aY
L:
	if 0 <= ai {
		goto M
	}
	t = 57
	u = i
	goto n
K:
	aZ = m.Env.PyObject_SetAttr(m, f, ag, i)
	a = m.M
	ai = aZ
	goto L
M:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		k = al
		goto d
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	k = an
	goto d
E:
	ao = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	ap = 56
	if ao != 0 {
		e = ap
		goto a
	}
	as = ap
	at = c
	goto m
}
func Fn6426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, e, b, aY, aZ, H, a0, a1, a2, h, Z, a3, a4, a5, v, a6 int32
	var a7, aa, ab, I, w, x, a8, ac, y, J, ad, ae, a9, i, K, f int32
	var ba, af, bb, L, ag, N, ah, ai, O, P, aj, r, Q, ak, al, bc int32
	var bd, be, am, d, an, ao, z, ap, aq, bf, A, ar, bg, bh, bi, bj int32
	var as, bk, at, bl, bm, c, u, au, av, bn, bo, aw, bp, bq, br, g int32
	var R, S, T, ax, bs, U, ay, bt, bu, az, s, bv, bw, aA, aB, t int32
	var aC, aD, aE, aF, aG, j, k, aH, aI, aJ, aK, bx, aL, by, bz, V int32
	var aM, bA, bB, bC, bD, W, aN, aO, aP, aQ, aR, aS, B, aT, aU, C int32
	var aV, D, E, F, l, n, o, p, q, X, bE, aW, G, Y int32
	_, _, _ = a5, bi, br
	aX = m.G0
	e = aX - 48
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aY {
	case 0:
		goto x
	case 1:
		goto y
	default:
		Y = 0
	}
k:
	m.G0 = e + 48
	return Y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6225(m, l0)
	a = m.M
	Y = G
	goto k
a:
	Fn6185(m, o)
	a = m.M
	Fn6185(m, n)
	a = m.M
	Fn6185(m, p)
	a = m.M
	Fn6185(m, l)
	a = m.M
	Fn6185(m, q)
	a = m.M
	X = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bE == X {
		G = X
		goto b
	}
	aW = m.G1
	Fn6370(m)
	a = m.M
	Fn6214(m, aW+29334, 648, aW+2050)
	a = m.M
	G = X
	goto b
c:
	F = 0
	l = F
	n = E
	o = F
	p = F
	q = F
	goto a
l:
	D = 0
	l = D
	n = D
	o = aV
	p = D
	q = D
	goto a
e:
	k = m.Env.PyNumber_Add(m, g, j)
	a = m.M
	if k == 0 {
		l = j
		n = c
		o = d
		p = g
		q = u
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bx)+64))
	if aL == 0 {
		goto z
	}
	by = m.G1
	bz = m.Env.Py_EnterRecursiveCall(m, by+15237)
	a = m.M
	if bz == 0 {
		goto A
	}
	C = 0
f:
	l = 0
	n = c
	o = d
	p = C
	q = k
	goto a
d:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		G = aE
		goto b
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	G = aG
	goto b
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	t = r
	goto d
C:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		az = U
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	az = bu
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = az
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = m.G21
	if bv != bw {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		j = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aA + 1
	j = s
	goto e
g:
	ax = 0
	l = ax
	n = R
	o = S
	p = ax
	q = T
	goto a
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if bo != 0 {
		goto G
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw + 43383
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, aw+63452, e+32)
	a = m.M
	R = c
	S = d
	T = u
	goto g
p:
	R = 0
	S = au
	T = av
	goto g
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	if z == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	if A != 0 {
		goto H
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar + 55428
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, ar+63452, e+16)
	a = m.M
	aV = d
	goto l
r:
	ak = m.T0[Q].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ak != 0 {
		am = aj
		d = r
		an = ak
		ao = Q
		goto q
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		t = r
		goto d
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = Fn6237(m, al, bd)
	a = m.M
	if be != 0 {
		goto B
	}
	aV = r
	goto l
i:
	ba = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K != ba {
		goto I
	}
	if af <= i {
		t = f
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bb+i<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if ag < 1073741824 {
		ai = ag
		O = L
		goto s
	}
	P = L
t:
	am = i + 1
	d = f
	an = P
	ao = 0
	goto q
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if l2 == J {
		au = y
		av = J
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae != 0 {
		aj = ad
		r = y
		Q = ae
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = ad
	K = a9
	f = y
	goto i
x:
	aZ = m.G5
	if l2 == aZ {
		goto J
	}
	H = 0
	if l2 == H {
		E = H
		goto c
	}
	a0 = m.G1
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.Env.PyErr_SetString(m, a2, a0+30419)
	a = m.M
	E = H
	goto c
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = Z + 91938
		a3 = m.G27
		a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
		a5 = m.Env.PyErr_Format(m, a4, Z+11032, e)
		a = m.M
		E = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = m.G20
	if v == a6 {
		goto K
	}
	a7 = m.G21
	if v != a7 {
		goto L
	}
K:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		i = aa
		K = v
		f = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	i = aa
	K = v
	f = h
	goto i
L:
	I = 0
	w = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if w == I {
		E = I
		goto c
	}
	x = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	if ac == x {
		l = x
		n = I
		o = w
		p = x
		q = x
		goto a
	}
	aj = -1
	r = w
	Q = ac
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
	P = O
	goto t
I:
	if af <= i {
		t = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+i<<2+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		P = N
		goto t
	}
	ai = ah
	O = N
	goto s
H:
	bj = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[189])))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if at == 0 {
		goto M
	}
	bl = m.T0[at].(func(*base.Module, int32, int32) int32)(m, A, as)
	a = m.M
	c = bl
N:
	u = 0
	if c != 0 {
		goto F
	}
	au = d
	av = u
	goto p
M:
	bm = m.Env.PyObject_GetAttr(m, A, as)
	a = m.M
	c = bm
	goto N
G:
	g = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if g != 0 {
		goto C
	}
	R = c
	S = d
	T = u
	goto g
E:
	aB = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if aB != 0 {
		j = aB
		goto e
	}
	l = 0
	n = c
	o = d
	p = g
	q = u
	goto a
u:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Y = aO
	goto k
z:
	W = 0
	aN = m.Env.PyObject_Call(m, c, k, W)
	a = m.M
	if aN == W {
		C = W
		goto f
	}
	aO = aN
	goto u
A:
	V = 0
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, k, V)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		aO = aM
		goto u
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA != 0 {
		C = V
		goto f
	}
	bB = m.G1
	bC = m.G12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+46857)
	a = m.M
	C = V
	goto f
}
func Fn6518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, b, L, aO, A, aP, p, N, O, aQ, aR, aS, P, d, aT, Q int32
	var aU, R, aV, aW, c, S, T, U, aX, aY, n, f, V, W, X, Y int32
	var aZ, a0, Z, a1, B, a2, aa, g, q, ab, ac, r, ad, s, ae, af int32
	var ag, ah, ai, aj, ak, a3, C, a4, t, al, am, a5, a6, a7, an, e int32
	var a8, a9, D, E, ao, ap, aq, ar, o, h, as, at, ba, bb, i, au int32
	var av, aw, ax, ay, az, aA, aB, aC, F, G, aD, aE, y, H, I, J int32
	var aF, aG, aH, j, k, l, aI, aJ, z, u, aK, K, v, w, aL, aM int32
	var x int32
	aN = m.G0
	b = aN - 16
	m.G0 = b
	L = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[191])))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, A, aP)
	a = m.M
	if p == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		d = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
	d = p
g:
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[192])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if R == 0 {
		goto t
	}
	aV = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	c = aV
u:
	if c != 0 {
		goto v
	}
	S = 0
	y = d
	H = S
	I = 65
	J = S
w:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	if H == 0 {
		z = I
		u = J
		goto c
	}
	j = H
	k = I
	l = J
a:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		z = k
		u = l
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		z = k
		u = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = k
	u = l
c:
	aK = m.G1
	Fn6457(m, aK+59491, z, aK+2252)
	a = m.M
	K = 0
	if u == K {
		x = K
		goto b
	}
	v = u
	w = K
i:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		x = w
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		x = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	x = w
b:
	m.G0 = b + 16
	return x
x:
	j = c
	k = 65
	l = 0
	goto a
d:
	aH = m.G1
	Fn6457(m, aH+59491, 65, aH+2252)
	a = m.M
	x = 0
	goto b
s:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto y
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, O, aR)
	a = m.M
	if aS == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	P = Fn6459(m, A)
	a = m.M
	if P == 0 {
		goto d
	}
	d = P
	goto g
t:
	aW = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	c = aW
	goto u
v:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G43
	if aX != aY {
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
A:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[193])))
	if Z == 0 {
		goto C
	}
	g = Z
	q = n
	ab = 1
	ac = b + 4
	r = f
D:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
E:
	s = m.Env.PyObject_Vectorcall(m, q, ac, ab, g)
	a = m.M
	if r == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if s == 0 {
		goto d
	}
	ak = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[190])))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[194])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a3, C, a4)
	a = m.M
	if t == 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		e = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
	e = t
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = m.G43
	if a8 == a9 {
		goto G
	}
	o = e
	h = 0
	as = -2147483647
	at = b + 8
H:
	ba = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	bb = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[195])))
	if i == 0 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
J:
	av = m.Env.PyObject_Vectorcall(m, o, at, as, i)
	a = m.M
	if h == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto o
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if av != 0 {
		v = s
		w = av
		goto i
	}
q:
	aC = m.G1
	Fn6457(m, aC+59491, 66, aC+2252)
	a = m.M
	v = s
	w = 0
	goto i
I:
	y = o
	H = h
	I = 66
	J = s
	goto w
C:
	F = 65
	G = 0
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD <= 1073741823 {
		goto K
	}
	j = n
	k = F
	l = G
	goto a
z:
	a1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	a2 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[193])))
	if aa == B {
		goto x
	}
	g = aa
	q = c
	ab = -2147483648
	ac = b + 8
	r = B
	goto D
F:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto L
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, am, a6)
	a = m.M
	if a7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	an = Fn6459(m, C)
	a = m.M
	if an == 0 {
		goto q
	}
	e = an
	goto n
G:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
M:
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
N:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	o = D
	h = E
	as = 2
	at = b + 4
	goto H
K:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		j = n
		k = F
		l = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = n
	k = F
	l = G
	goto a
}
func Fn7314(m *base.Module) int32 {
	a := m.M
	var P, b, u, c, g, Q, R, S, T, U, V, W, v, n, X, Y int32
	var Z, aa, ab, w, o, ac, ad, ae, af, ag, x, h, ah, ai, aj, ak int32
	var al, am, an, y, p, ao, ap, aq, ar, as, z, f, at, au, av, aw int32
	var ax, ay, az, aA, A, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, B, l, aO, aP, aQ, aR, aS, aT, C, i, aU, aV, aW int32
	var aX, aY, aZ, a0, D, e, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var E, j, bb, bc, bd, be, bf, bg, F, k, bh, bi, bj, bk, bl, bm int32
	var G, H, r, bn, bo, bp, bq, I, J, K, s, L, t, N, O, q int32
	var br, bs int64
	P = m.G0
	b = P - 112
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = u
		goto b
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	v = Fn7321(m, b+60, b+64, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	w = Fn7321(m, b+56, b+64, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	x = Fn7321(m, b+52, b+64, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	y = Fn7321(m, b+48, b+64, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	z = Fn7321(m, b+44, b+64, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	A = Fn7321(m, b+40, b+64, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	B = Fn7321(m, b+36, b+64, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	C = Fn7321(m, b+32, b+64, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245]))) = C
	if C == 0 {
		goto a
	}
	i = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	D = Fn7321(m, b+28, b+64, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	E = Fn7321(m, b+24, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	F = Fn7321(m, b+20, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	G = Fn7321(m, b+16, b+64, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269]))) = G
	if G == 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	r = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272])))
	I = Fn7321(m, b+12, b+64, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273]))) = I
	if I == H {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		q = 0
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	s = 0
	if K == s {
		O = s
		goto c
	}
	q = s
b:
	m.G0 = b + 112
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = O
	goto b
a:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		q = u
		goto b
	}
	t = -1
	N = L + t
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		q = t
		goto b
	}
	O = t
	goto c
}
func Fn7634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aW = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[275])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+98279, b)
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
	Fn7465(m, Q+68961, 278, Q+1473)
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
	Fn7465(m, ar+68961, 283, ar+1473)
	a = m.M
	g = 0
	goto f
h:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G43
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
	d = Fn7449(m, i, X, Y, Z)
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
	e = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[278])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[279])))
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
	aO = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	S = Fn7466(m, y)
	a = m.M
	if S == 0 {
		goto a
	}
	c = S
	goto h
j:
	L = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[276])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[277])))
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
	az = Fn7598(m, l3, l1+l2<<2, b+64, u, b+56, l2, s, ay+68965, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 68965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, k+98279, b+32)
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
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aY = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[281])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 81865
	aJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	Q = e + 5792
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
	S = e + 24710
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+98279, b)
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
	Fn9254(m, V+79736, 547, V+1766)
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
	Fn9254(m, ar+79736, s, ar+1766)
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
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[283])))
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
	az = Fn9343(m, l3, l1+l2<<2, b+64, b+56, l2, v, ay+81865)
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
	i = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[282])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, j+98279, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[282])))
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
	Q = e + 6863
	goto u
v:
	R = 1
	goto w
x:
	S = e + 98896
	goto y
z:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		aO = m.G1
		aP = m.G6
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
		m.Env.PyErr_SetString(m, aQ, aO+46286)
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
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[284])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[285])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[286])))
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
func Fn9565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[287])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 98896
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, u+98279, b+16)
	a = m.M
a:
	au = m.G1
	Fn9448(m, au+84843, 130, au+741)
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
	Fn9448(m, aq+84843, n, aq+741)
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
	d = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[288])))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
w:
	aD = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[289])))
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
	ay = Fn9537(m, l3, l1+l2<<2, b+80, x, b+76, l2, v, ax+85637, x)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+98279, b+48)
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
	J = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[290])))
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
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[291])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[292])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[293])))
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
	aY = m.G17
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, ae+24481, b)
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
func Fn9666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = m.G25
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+51657)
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
	aT = m.G29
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
	a7 = Fn9669(m, c)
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
	aL = Fn9650(m, l0, y, b+32)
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
	bk = m.G26
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+64273)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[294])))
	if a9 != ba {
		goto G
	}
	aj = Fn9666(m, c, l1, l2, l3)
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
	aZ = m.G14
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
	a5 = m.G14
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn9655(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[295])))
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
	s = Fn9657(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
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
	bh = Fn9656(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn9650(m, l0, l, b+60)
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
	Fn9651(m, au, ay, 0)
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
	m.Env.PyErr_SetString(m, br, bp+58006)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+41043)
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
	bC = m.Env.PyErr_Format(m, bB, bz+91044, b)
	a = m.M
	x = n
	goto ad
F:
	Fn9651(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
