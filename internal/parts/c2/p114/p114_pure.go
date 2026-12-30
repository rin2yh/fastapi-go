//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p113"
	"unsafe"
)

func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[12])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[13])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[14])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[12]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[13]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[13])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[13])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13]))) = aF + 1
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
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ar, b, as, w, x, A, at, au, j, n, av, aw, ax, o, B int32
	var c, ay, C, az, D, aA, p, aB, aC, aD, E, F, aE, e, aF, G int32
	var aG, H, aH, aI, d, aJ, aK, I, aL, J, aM, aN, aO, aP, f, K int32
	var L, aQ, N, aR, O, aS, aT, P, Q, R, aU, S, aV, T, aW, aX int32
	var g, aY, U, aZ, V, a0, a1, h, W, X, a2, Y, a3, Z, a4, a5 int32
	var aa, ab, ac, ad, ae, af, q, r, ag, ah, s, t, ai, aj, ak, al int32
	var k, am, a6, y, u, an, i, v, ao, ap, aq, l int32
	var a7 int64
	_, _ = ax, aD
	z = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	as = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == z {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 41266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+104387, b)
	a = m.M
a:
	aq = m.G1
	Fn886(m, aq+41248, 1351, aq+2447)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	if e == 0 {
		goto s
	}
	aF = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[18])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if H == 0 {
		goto t
	}
	aH = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aH
u:
	if d != 0 {
		goto v
	}
	k = 1353
b:
	am = m.G1
	Fn886(m, am+41248, k, am+2447)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	y = a6
	u = 0
w:
	if 1073741823 < y {
		i = u
		goto d
	}
	an = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		i = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		l = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		l = i
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = i
	goto c
x:
	aE = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	e = aE
	goto h
y:
	if j == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	ay = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if D == 0 {
		goto x
	}
	aA = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	e = aA
	goto h
f:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto e
g:
	at = m.G1
	au = Fn978(m, l3, l1+l2<<2, b+64, b+76, l2, w, at+41266)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < 0 {
		goto y
	}
	if l2 != 0 {
		c = j
		goto e
	}
	if j != 0 {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 41266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+104387, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	k = ak
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = s
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = s
		goto b
	}
	ak = s
	al = t
	goto i
k:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		k = q
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		k = q
		goto b
	}
	ak = q
	al = r
	goto i
s:
	af = m.G1
	Fn886(m, af+41248, 1352, af+2447)
	a = m.M
	i = 0
	goto d
t:
	aI = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = aI
	goto u
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = m.G37
	if aJ != aK {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I <= aL>>1 {
		goto C
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+J<<2)))
	f = aN
l:
	if f != 0 {
		goto D
	}
	s = 1353
	t = d
	goto j
B:
	aP = Fn1099(m, d)
	a = m.M
	f = aP
	goto l
C:
	aO = Fn1098(m, d)
	a = m.M
	f = aO
	goto l
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if O == 0 {
		goto E
	}
	aS = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, f)
	a = m.M
	P = aS
F:
	if 0 <= P {
		goto G
	}
	q = 1353
	r = f
	goto k
E:
	aT = m.Env.PyObject_SetAttr(m, c, N, f)
	a = m.M
	P = aT
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aU = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[17])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if T == 0 {
		goto H
	}
	aW = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = aW
I:
	if g != 0 {
		goto J
	}
	k = 1354
	goto b
H:
	aX = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = aX
	goto I
J:
	aY = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[19])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if V == 0 {
		goto K
	}
	a0 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	h = a0
L:
	if h != 0 {
		goto M
	}
	q = 1354
	r = g
	goto k
K:
	a1 = m.Env.PyObject_GetAttr(m, g, U)
	a = m.M
	h = a1
	goto L
M:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	a2 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[19])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if Z == 0 {
		goto N
	}
	a4 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, h)
	a = m.M
	aa = a4
O:
	if 0 <= aa {
		goto P
	}
	s = 1354
	t = h
	goto j
N:
	a5 = m.Env.PyObject_SetAttr(m, c, Y, h)
	a = m.M
	aa = a5
	goto O
P:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(ad <= 1073741823) {
		i = e
		goto d
	}
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	y = ae
	u = e
	goto w
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aw, b, ax, A, B, G, ay, az, e, q, aA, aB, aC, r, H int32
	var c, I, J, aD, aE, j, K, L, N, s, aF, aG, aH, O, P, C int32
	var f, Q, R, S, aI, aJ, T, U, aK, aL, t, aM, aN, n, D, V int32
	var W, aO, X, aP, Y, aQ, aR, g, h, Z, aa, aS, ab, aT, ac, aU int32
	var aV, i, ad, aW, ae, af, ag, ah, ai, aj, ak, k, al, o, u, v int32
	var am, an, w, x, ao, ap, y, aq, E, l, ar, as, d, z, at, au int32
	var av, p int32
	var aX int64
	_, _ = aC, aH
	F = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	ax = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == F {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 4477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+104387, b)
	a = m.M
a:
	av = m.G1
	Fn886(m, av+4459, 1784, av+2447)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		p = d
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		p = d
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		p = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = d
	goto d
s:
	C = 0
	f = Fn896(m, j, C, C)
	a = m.M
	if f != 0 {
		goto t
	}
	o = j
	u = C
	v = 1785
j:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if u == 0 {
		y = v
		goto e
	}
	w = u
	x = v
u:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		y = x
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		y = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	y = x
e:
	aq = m.G1
	Fn886(m, aq+4459, y, aq+2447)
	a = m.M
	E = 0
	if f == E {
		d = E
		goto b
	}
	l = E
f:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		d = l
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		d = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = l
	goto b
v:
	if e == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
w:
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j != 0 {
		goto s
	}
	N = m.G1
	Fn886(m, N+4459, 1785, N+2447)
	a = m.M
	d = 0
	goto b
h:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
i:
	ay = m.G1
	az = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, A, ay+4477)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto v
	}
	if l2 != 0 {
		c = e
		goto g
	}
	if e != 0 {
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 4477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+104387, b+32)
	a = m.M
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto i
t:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	S = 0
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	T = Fn1003(m, f, aJ)
	a = m.M
	if S <= T {
		goto z
	}
	k = 1786
c:
	al = m.G1
	Fn886(m, al+4459, k, al+2447)
	a = m.M
	l = S
	goto f
z:
	if T == 0 {
		goto A
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	t = 1787
	aM = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = Fn895(m, aN, b+60, -2147483647)
	a = m.M
	if n == U {
		k = t
		goto c
	}
	D = 0
	Fn934(m, n, D, D, D)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		k = t
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	k = t
	goto c
A:
	aO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if Y == 0 {
		goto B
	}
	aQ = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	g = aQ
C:
	if g != 0 {
		goto D
	}
	k = 1788
	goto c
B:
	aR = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	g = aR
	goto C
D:
	h = Fn896(m, g, -1, 1)
	a = m.M
	if h == 0 {
		w = g
		x = 1788
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ac == 0 {
		goto E
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	i = aU
F:
	ad = 1788
	if i != 0 {
		goto G
	}
	o = h
	u = 0
	v = ad
	goto j
E:
	aV = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	i = aV
	goto F
G:
	aW = m.Env.PyObject_SetItem(m, i, f, h)
	a = m.M
	if aW < 0 {
		o = h
		u = i
		v = ad
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		l = ai
		goto f
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	l = ak
	goto f
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1270(m *base.Module) int32 {
	a := m.M
	var O, b, u, c, j, P, Q, R, S, T, U, v, k, V, W, X int32
	var Y, Z, aa, w, g, ab, ac, ad, ae, af, ag, ah, x, d, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, y, l, at, au, av, aw, ax int32
	var ay, z, f, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, A, h int32
	var aK, aL, B, aM, aN, aO, aP, C, n, aQ, aR, aS, aT, aU, aV, D int32
	var p, aW, aX, aY, aZ, a0, E, o, a1, a2, a3, a4, a5, a6, F, i int32
	var a7, a8, a9, ba, bb, bc, bd, G, e, be, bf, bg, bh, bi, r, bj int32
	var bk, bl, bm, bn, H, I, J, s, K, t, L, N, q int32
	var bo, bp, bq int64
	O = m.G0
	b = O - 96
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = u
		goto b
	}
	j = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	v = Fn1283(m, b+44, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	w = Fn1283(m, b+40, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	x = Fn1283(m, b+36, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	y = Fn1283(m, b+32, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	z = Fn1283(m, b+28, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	A = Fn1283(m, b+24, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70]))) = A
	if A == 0 {
		goto a
	}
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	C = Fn1283(m, b+20, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	D = Fn1283(m, b+16, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	E = Fn1283(m, b+12, b+48, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	F = Fn1283(m, b+8, b+48, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	G = Fn1283(m, b+4, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bq
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	H = Fn1283(m, b, b+48, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		q = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	s = 0
	if J == s {
		N = s
		goto c
	}
	q = s
b:
	m.G0 = b + 96
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		q = u
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		q = t
		goto b
	}
	N = t
	goto c
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[102])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[104])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[102])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[102]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[103]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[103])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[105])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[103])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[103]))) = aF + 1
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
func Fn1403(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b <= d>>1 {
		g = Fn1401(m, l0)
		a = m.M
		return g
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	return f
}
func Fn1429(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[108])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[106]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[107]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[107])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[109]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[107])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[107])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107]))) = aF + 1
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
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, d, c, aO, aP, L, aQ, aR, aS, l, N, aT, aU, aV, O, aW int32
	var aX, P, Q, t, aY, R, S, T, C, aZ, a0, D, b, o, h, a1 int32
	var a2, U, a3, E, V, F, W, X, G, H, Y, Z, a4, a5, a6, aa int32
	var ab, ac, ad, ae, I, af, u, ag, ah, a7, e, ai, a8, a9, ba, aj int32
	var ak, al, bb, bc, bd, am, be, bf, an, n, ao, ap, bg, bh, bi, bj int32
	var aq, bk, bl, ar, f, as, at, au, av, v, aw, ax, ay, az, bm, aA int32
	var bn, bo, bp, bq, aB, aC, aD, p, q, r, s, w, x, y, z, aE int32
	var aF, i, j, k, aG, aH, aI, aJ, A, aK, aL, g, J, br, aM, B int32
	var K int32
	_, _ = aV, ba
	aN = m.G0
	d = aN - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aO {
	case 0:
		goto t
	case 1:
		goto u
	default:
		K = 0
	}
k:
	m.G0 = d + 32
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2182(m, l0)
	a = m.M
	K = B
	goto k
a:
	J = 0
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if br == J {
		B = J
		goto b
	}
	aM = m.G1
	Fn2313(m)
	a = m.M
	Fn2171(m, aM+29050, g, aM+1602)
	a = m.M
	B = J
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = aB
	goto k
c:
	if i == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if k == 0 {
		g = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		g = j
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		g = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = j
	goto a
l:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		i = w
		j = x
		k = z
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		i = w
		j = x
		k = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	i = w
	j = x
	k = z
	goto c
d:
	if r == 0 {
		i = p
		j = q
		k = s
		goto c
	}
	w = p
	x = q
	y = r
	z = s
	goto l
m:
	p = 0
	q = 269
	r = aC
	s = aD
	goto d
h:
	h = D
w:
	if o != 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = m.G37
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 != a2 {
		goto y
	}
	if U <= h {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(a3+h<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if V < 1073741824 {
		X = V
		G = E
		goto n
	}
	H = E
o:
	I = h + 1
	af = H
z:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	if u == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if e != 0 {
		goto A
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai + 71197
	a8 = m.G14
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, ai+50000, d+16)
	a = m.M
	aj = 271
B:
	ak = 0
	p = ak
	q = aj
	r = b
	s = ak
	goto d
u:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	if l2 == C {
		aC = T
		aD = C
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = a0
	b = T
	o = aZ
	goto h
t:
	aP = m.G5
	if l2 == aP {
		goto C
	}
	L = 269
	if l2 == 0 {
		g = L
		goto a
	}
	aQ = m.G1
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+29677)
	a = m.M
	g = L
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = N + 99464
		aT = m.G35
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, N+5851, d)
		a = m.M
		g = 270
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = m.G37
	if O == aW {
		goto D
	}
	aX = m.G32
	if O != aX {
		goto E
	}
D:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		Q = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	Q = 0
F:
	D = 0
	b = l
	o = Q
	goto h
E:
	t = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if t == 0 {
		g = 270
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if R != 0 {
		D = -1
		b = t
		o = R
		goto h
	}
	S = 0
	w = S
	x = 270
	y = t
	z = S
	goto l
G:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bo
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[110])))
	aB = Fn2168(m, bq, d+28, -2147483647)
	a = m.M
	if aB != 0 {
		goto v
	}
	aC = b
	aD = aA
	goto m
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
H:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = m.Env.PyObject_GetOptionalAttr(m, e, bb, d+24)
	a = m.M
	if bc != 0 {
		goto I
	}
	bd = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < am {
		goto J
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = am + 1
J:
	bf = m.G5
	n = bf
K:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[111])))
	bi = m.Env.PyObject_GetOptionalAttr(m, n, bh, d+24)
	a = m.M
	if bi != 0 {
		goto L
	}
	bj = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aq {
		goto M
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq + 1
M:
	bl = m.G5
	f = bl
N:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = f
	if v == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bm = m.G5
	if f == bm {
		h = I
		goto w
	}
	goto G
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		B = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	B = ae
	goto b
x:
	Y = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Y != 0 {
		I = h
		af = Y
		goto z
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto e
	}
	a4 = m.G27
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = Fn2193(m, Z, a5)
	a = m.M
	if a6 != 0 {
		goto P
	}
	aj = 270
	goto B
n:
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
	H = G
	goto o
y:
	if U <= h {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		H = F
		goto o
	}
	X = W
	G = F
	goto n
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
I:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if an != 0 {
		n = an
		goto K
	}
	p = e
	q = 271
	r = b
	s = 0
	goto d
L:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ar != 0 {
		f = ar
		goto N
	}
	p = 0
	q = 271
	r = b
	s = n
	goto d
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, q, ao, r, s, w, t, x, ap, aq, y, ar, z, as, A int32
	var d, at, u, au, v, av, aw, ax, ay, h, az, aA, aB, B, i, aC int32
	var aD, aE, e, C, aF, aG, aH, aI, aJ, j, D, E, k, F, G, l int32
	var H, I, n, J, K, L, aK, N, f, c, aL, O, aM, aN, P, Q int32
	var aO, R, aP, S, aQ, aR, T, aS, U, aT, V, aU, aV, W, aW, X int32
	var aX, Y, aY, aZ, a0, a1, Z, aa, ab, ac, o, ad, g, ae, af, ag int32
	var ah, ai, aj, ak, al, p int32
	var am, a2, a3 int64
	_, _, _, _ = ay, aB, aE, aJ
	an = m.G0
	b = an - 144
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	q = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, h+104387, b+16)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	L = m.G1
	Fn3157(m, L+76910, 33, L+1858)
	a = m.M
	p = 0
f:
	m.G0 = b + 144
	return p
s:
	aK = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[116])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if O == 0 {
		goto t
	}
	aM = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, f)
	a = m.M
	P = aM
u:
	Q = 0
	if Q <= P {
		goto v
	}
	o = 40
g:
	ad = m.G1
	Fn3157(m, ad+76910, o, ad+1858)
	a = m.M
	g = Q
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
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
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		p = g
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		p = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = g
	goto f
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if e != 0 {
		goto s
	}
	C = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, C+91793, b+48)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, i+104387, b+64)
	a = m.M
	goto a
j:
	if l2 != 2 {
		goto r
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 77019
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, v+91793, b)
	a = m.M
	goto a
k:
	ap = m.G1
	aq = Fn3241(m, l3, l1+l2<<2, b+96, b+128, l2, r, ap+77019)
	a = m.M
	if aq < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y != 0 {
		d = y
		goto w
	}
	ar = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < z {
		goto x
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = z + 1
x:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	d = A
w:
	if 2 <= uint32(l2) {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if at == 0 {
		B = l2
		goto p
	}
	u = l2 + 1
	if u == 2 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+128+u<<2)))
	if au != 0 {
		goto i
	}
	B = u
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	goto k
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	goto l
t:
	aN = m.Env.PyObject_SetAttr(m, c, N, f)
	a = m.M
	P = aN
	goto u
v:
	aO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[117])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if S == 0 {
		goto A
	}
	aQ = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, R, e)
	a = m.M
	T = aQ
B:
	if 0 <= T {
		goto C
	}
	o = 41
	goto g
A:
	aR = m.Env.PyObject_SetAttr(m, c, R, e)
	a = m.M
	T = aR
	goto B
C:
	aS = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if V == 0 {
		goto D
	}
	aU = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, d)
	a = m.M
	W = aU
E:
	if 0 <= W {
		goto F
	}
	o = 42
	goto g
D:
	aV = m.Env.PyObject_SetAttr(m, c, U, d)
	a = m.M
	W = aV
	goto E
F:
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[119])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if Y == 0 {
		goto G
	}
	aY = m.G5
	aZ = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, aY)
	a = m.M
	Z = aZ
H:
	if 0 <= Z {
		goto I
	}
	o = 43
	goto g
G:
	a0 = m.G5
	a1 = m.Env.PyObject_SetAttr(m, c, X, a0)
	a = m.M
	Z = a1
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto m
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto m
}
func Fn4172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, J, aw, p, K, x, L, y, N, z, ax, ay, A, O, B int32
	var P, q, az, aA, aB, C, aC, aD, Q, D, E, R, aE, S, T, F int32
	var i, j, aF, aG, aH, aI, U, k, l, d, aJ, G, e, aK, V, H int32
	var W, I, X, aL, r, f, g, Y, aM, aN, h, Z, aa, s, ab, ac int32
	var ad, ae, af, ag, aO, aP, aQ, t, ah, ai, aj, aR, ak, aS, aT, al int32
	var c, am, an, ao, ap, n, u, aU, aV, aW, v, aq, ar, w, as, at int32
	var au, o int32
	var aX int64
	_, _ = aB, aW
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto m
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 53778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+104387, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	au = m.G1
	Fn4108(m, au+53752, 95, au+1242)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+104387, b+32)
	a = m.M
	goto c
r:
	n = i + 2
	goto a
s:
	n = i + 3
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+92))
	G = aJ
t:
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	if e == 0 {
		goto u
	}
	aK = m.G5
	if e != aK {
		goto v
	}
u:
	V = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if V != 0 {
		G = V
		goto t
	}
	H = 0
	r = H
	f = H
	g = H
w:
	Y = m.Env.PyObject_IsInstance(m, l, k)
	a = m.M
	if Y == -1 {
		goto x
	}
	aM = m.G11
	aN = m.G12
	if Y != 0 {
		goto y
	}
	h = aM
z:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+92))
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	if s == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		c = h
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		c = h
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		c = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
b:
	if l == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if k == 0 {
		o = c
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		o = c
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		o = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = c
	goto e
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto B
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
C:
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if aE == 0 {
		n = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto C
	}
	F = S
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
D:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if aF == 0 {
		n = i
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aG != 0 {
		goto E
	}
	n = i + 1
	goto a
o:
	C = 0
	aC = m.G1
	aD = Fn4159(m, l3, K, b+56, C, b+72, l2, p, aC+53778, C)
	a = m.M
	if aD < C {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	ax = m.G1
	ay = Fn4159(m, l3, K, b+56, z, b+72, l2, p, ax+53778, z)
	a = m.M
	if ay < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
E:
	aH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aH == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aI == 0 {
		goto s
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto D
	}
	goto f
v:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
J:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
K:
	aL = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	r = e
	f = I
	g = aL
	goto w
x:
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn4173(m, d, aP)
	a = m.M
	if aQ == 0 {
		goto L
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ah
	if t == ah {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aR = m.G11
	ak = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ak {
		goto M
	}
	aS = m.G11
	*(*int32)(unsafe.Add(a, uint32(aS))) = ak + 1
M:
	Fn4174(m, d, f, r, g)
	a = m.M
	aT = m.G11
	c = aT
	goto b
y:
	h = aN
	goto z
L:
	Fn4174(m, d, f, r, g)
	a = m.M
	al = m.G1
	Fn4108(m, al+53752, 97, al+1242)
	a = m.M
	c = 0
	goto b
}
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aC, b, L, j, z, A, N, B, O, C, P, aD, aE, Q, k int32
	var R, D, S, l, T, E, aF, n, aG, aH, aI, o, U, V, p, W int32
	var X, q, Y, F, G, H, Z, r, aa, I, s, ab, t, c, aJ, ac int32
	var aK, aL, d, aM, ad, ae, af, aN, aO, aP, u, ag, ah, v, ai, aj int32
	var ak, J, K, al, am, an, ao, ap, e, f, aq, g, ar, as, at, au int32
	var av, w, aw, ax, x, ay, az, y, aA, aB, h int32
	var aQ, aR int64
	_, _, _ = aI, aM, aP
	i = 0
	aC = m.G0
	b = aC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == i {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 57611
	aM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto u
	}
	ad = d + 4536
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 1 {
		goto w
	}
	ae = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	if l2 < 1 {
		goto y
	}
	af = d + 21106
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, d+104387, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ak = m.G1
	Fn5516(m, ak+57556, 579, ak+2659)
	a = m.M
	h = 0
b:
	m.G0 = b + 96
	return h
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = Fn5509(m, f, ap, aq)
	a = m.M
	if e == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g != 0 {
		goto A
	}
	av = m.G1
	Fn5516(m, av+57556, 584, av+2659)
	a = m.M
A:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		h = g
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		h = g
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = g
	goto b
B:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
C:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ap = b + 64
	e = K
	f = J
	aq = 3
	goto n
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
E:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G22
	if aK == aL {
		goto B
	}
	ap = b + 68
	e = 0
	f = c
	aq = -2147483646
	goto n
j:
	switch l2 + -1 {
	case 0:
		F = 0
		G = i
		goto q
	case 1:
		X = i
		goto r
	case 2:
		goto F
	default:
		goto t
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
k:
	aD = m.G1
	aE = Fn5653(m, l3, l1+l2<<2, b+64, b+80, l2, z, aD+57611)
	a = m.M
	if aE < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		D = Q
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	D = k
G:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		E = S
		goto I
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	E = l
I:
	if l2 != 0 {
		t = D
		c = E
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aF != 0 {
		t = D
		c = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 57611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+104387, b+32)
	a = m.M
	goto d
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto k
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto l
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto m
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		I = F
		goto O
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	I = r
O:
	if G != 0 {
		t = I
		c = G
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	t = I
	c = s
	goto c
r:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	F = q
	G = X
	goto q
F:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	X = p
	goto r
u:
	ad = d + 5039
	goto v
w:
	ae = 1
	goto x
y:
	af = d + 104795
	goto z
}
func Fn6562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ar, b, as, y, z, F, at, au, h, r, av, aw, ax, s, G int32
	var f, ay, H, az, I, aA, t, aB, aC, aD, J, K, aE, e, o, aF int32
	var L, aG, N, aH, aI, c, O, P, Q, A, aJ, R, S, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, u, T, aV, v, B, U, d, aW int32
	var V, aX, W, aY, aZ, i, j, X, Y, a0, w, a1, a2, a3, Z, g int32
	var aa, ab, ac, a4, a5, ad, a6, a7, C, ae, af, ag, ah, ai, aj, ak int32
	var al, am, D, k, l, n, an, p, x, ao, ap, aq, q int32
	var a8 int64
	_, _ = ax, aD
	E = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	as = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == E {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, t+104387, b)
	a = m.M
a:
	aq = m.G1
	Fn6406(m, aq+81885, 1570, aq+1553)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
h:
	o = 0
	if e == o {
		k = o
		l = o
		n = o
		goto b
	}
	aF = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[126])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if N == 0 {
		goto s
	}
	aH = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	c = aH
t:
	if c != 0 {
		goto u
	}
	O = 0
	k = e
	l = O
	n = O
b:
	Fn6378(m, k)
	a = m.M
	Fn6378(m, l)
	a = m.M
	Fn6378(m, n)
	a = m.M
	an = m.G1
	Fn6406(m, an+81885, 1571, an+1553)
	a = m.M
	p = o
v:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = p
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		q = p
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = p
	goto c
w:
	aE = m.Env.PyObject_GetAttr(m, f, H)
	a = m.M
	e = aE
	goto h
x:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[125])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto w
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, f, H)
	a = m.M
	e = aA
	goto h
f:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	f = s
	goto d
g:
	at = m.G1
	au = Fn6510(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+82333)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		f = h
		goto d
	}
	if h != 0 {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, r+104387, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
s:
	aI = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	c = aI
	goto t
u:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G25
	if A != aJ {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= 1073741823 {
		goto B
	}
	d = c
e:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[128])))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if W == 0 {
		goto C
	}
	aY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	i = aY
D:
	if i != 0 {
		goto E
	}
	D = 0
j:
	k = d
	l = 0
	n = D
	goto b
k:
	if 1073741823 < B {
		d = v
		goto e
	}
	U = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = v
	goto e
A:
	aK = m.G24
	if A != aK {
		goto F
	}
	aL = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = aN
l:
	if u != 0 {
		goto G
	}
	T = 0
	k = T
	l = c
	n = T
	goto b
B:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	v = c
	B = S
	goto k
F:
	aO = m.G23
	if A == aO {
		aP = m.G23
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		u = aR
		goto l
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[127])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	u = aU
	goto l
G:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u
	B = aV
	goto k
C:
	aZ = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	i = aZ
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j = Fn6392(m, i, b+64|4, -2147483648)
	a = m.M
	if j == 0 {
		k = d
		l = i
		n = 0
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a0 = m.G1
	w = m.Env.PyObject_Repr(m, j)
	a = m.M
	if w == 0 {
		D = j
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[127])))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = m.G25
	if a2 == a3 {
		g = w
		goto H
	}
	Z = Fn6563(m, w, a1)
	a = m.M
	if Z == 0 {
		D = j
		goto j
	}
	g = Z
H:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = 2
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 7
	ai = Fn6531(m, b+64, 4, a6+a7+C, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(C)%32))&ah|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(C)%32))&ah))
	a = m.M
	if ai == 0 {
		k = d
		l = g
		n = 0
		goto b
	}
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
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	p = ai
	goto v
}
func Fn6565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, K, at, n, L, v, N, w, O, au, av, x, P, y, Q int32
	var o, aw, ax, ay, az, aA, R, z, A, S, aB, T, U, B, g, h int32
	var aC, aD, aE, aF, V, aG, W, d, C, aH, X, aI, aJ, c, D, aK int32
	var i, aL, aM, E, aN, aO, aP, e, aQ, aR, aS, aT, aU, F, Y, Z int32
	var aV, j, aa, ab, aW, aX, ac, ad, ae, p, q, af, ag, ah, G, ai int32
	var aY, H, I, aj, J, ak, f, r, al, am, k, s, aZ, a0, a1, t int32
	var an, ao, u, ap, aq, ar, l int32
	var a2 int64
	_, _ = ay, a1
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7531
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+104387, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ar = m.G1
	Fn6406(m, ar+7516, 1577, ar+1553)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 7531
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21106
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+104387, b+32)
	a = m.M
	goto b
v:
	k = g + 2
	goto a
w:
	k = g + 3
	goto a
e:
	aG = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if X == 0 {
		goto x
	}
	aI = m.T0[X].(func(*base.Module, int32, int32) int32)(m, C, W)
	a = m.M
	c = aI
y:
	D = 1578
	if c != 0 {
		goto z
	}
	p = 0
	q = D
i:
	Fn6378(m, p)
	a = m.M
	af = m.G1
	Fn6406(m, af+7516, q, af+1553)
	a = m.M
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == ag {
		f = 0
		goto j
	}
	G = ah
	ai = ag
A:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	I = G
	aj = ai
	J = aY
B:
	if 1073741823 < J {
		goto m
	}
	ak = J + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	f = aj
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = f
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		l = f
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = f
	goto d
n:
	R = (2 - l2) & 3
	if R == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	S = R
D:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		k = z
		goto a
	}
	T = z + 1
	U = S + -1
	if U != 0 {
		z = T
		A = A + 4
		S = U
		goto D
	}
	B = T
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 72 + B<<2
E:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		k = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto F
	}
	k = g + 1
	goto a
s:
	az = m.G1
	aA = Fn6510(m, l3, L, b+56, b+72, l2, n, az+7531)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn6510(m, l3, L, b+56, b+72, l2, n, au+7531)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto l
F:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto w
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto e
x:
	aJ = m.Env.PyObject_GetAttr(m, C, W)
	a = m.M
	c = aJ
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = d
	aj = d
	J = H
	goto B
z:
	aK = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[134])))
	aL = m.G5
	if i != aL {
		goto K
	}
	aM = m.G5
	if c != aM {
		goto f
	}
	j = 1
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if j == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G25
	if aW != aX {
		goto M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac <= 1073741823 {
		goto N
	}
	f = d
	goto j
O:
	aV = m.Env.PyUnicode_Equal(m, c, i)
	a = m.M
	j = base.B2i32(aV != 0)
	goto g
f:
	e = m.Env.PyObject_RichCompare(m, c, i, int32(2))
	a = m.M
	if e == 0 {
		p = c
		q = D
		goto i
	}
	aQ = m.G12
	if e == aQ {
		goto q
	}
	aR = m.G11
	if e == aR {
		goto q
	}
	aS = m.G5
	if e != aS {
		goto P
	}
q:
	aT = m.G12
	F = base.B2i32(e == aT)
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if 0 <= F {
		j = F
		goto g
	}
	p = c
	q = D
	goto i
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G23
	if E == aN {
		goto f
	}
	aO = m.G24
	if E != aO {
		goto R
	}
	if c != i {
		goto f
	}
	j = 1
	goto g
R:
	aP = m.G25
	if E != aP {
		goto f
	}
	if c != i {
		goto O
	}
	j = 1
	goto g
P:
	aU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	F = aU
	goto Q
M:
	ae = m.Env.PyObject_Str(m, d)
	a = m.M
	if ae != 0 {
		G = d
		ai = ae
		goto A
	}
	p = 0
	q = 1579
	goto i
L:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto S
	}
	f = d
	goto j
N:
	H = ac + 1
	goto o
S:
	H = ad + 1
	goto o
}
func Fn6591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, D, av, n, E, w, F, x, G, aw, ax, y, H, z, I int32
	var o, ay, az, aA, aB, aC, J, A, B, K, aD, L, N, C, e, f int32
	var aE, aF, aG, aH, O, g, P, Q, aI, aJ, c, R, S, aK, aL, aM int32
	var aN, T, U, V, W, aO, aP, h, aQ, aR, j, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, p, q, ag, ah, ai, aj, d, ak, i, r, al, am int32
	var s, an, ao, k, t, aS, aT, aU, u, ap, aq, v, ar, as, at, l int32
	var aV int64
	_, _ = aA, aU
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aV = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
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
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+104387, b)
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
	Fn6406(m, at+11243, 2007, at+1553)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+104387, b+32)
	a = m.M
	goto c
v:
	k = e + 2
	goto b
w:
	k = e + 3
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if c != 0 {
		goto y
	}
	d = 2010
a:
	ak = m.G1
	Fn6406(m, ak+11243, d, ak+1553)
	a = m.M
	i = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = i
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		l = i
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = i
	goto e
m:
	J = (2 - l2) & 3
	if J == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	K = J
A:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 0 {
		k = A
		goto b
	}
	L = A + 1
	N = K + -1
	if N != 0 {
		A = L
		B = B + 4
		K = N
		goto A
	}
	C = L
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
B:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto C
	}
	k = e + 1
	goto b
s:
	aB = m.G1
	aC = Fn6510(m, l3, E, b+56, b+72, l2, n, aB+11276)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aw = m.G1
	ax = Fn6510(m, l3, E, b+56, b+72, l2, n, aw+11276)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
C:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto w
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto B
	}
	goto f
y:
	aK = m.G12
	if c == aK {
		goto n
	}
	aL = m.G11
	if c == aL {
		goto n
	}
	aM = m.G5
	if c != aM {
		goto H
	}
n:
	aN = m.G12
	U = base.B2i32(c == aN)
I:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if U != 0 {
		goto J
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[138])))
	h = Fn6391(m, aP)
	a = m.M
	if h != 0 {
		goto K
	}
	d = 2011
	goto a
p:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto a
q:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		d = p
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		d = p
		goto a
	}
	ai = p
	aj = q
	goto p
H:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= T {
		U = T
		goto I
	}
	p = 2010
	q = c
	goto q
J:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto l
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto l
K:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[139])))
	j = Fn6404(m, h, aR, 0)
	a = m.M
	if j == 0 {
		p = 2011
		q = h
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	Z = 0
	Fn6447(m, j, Z, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(aa <= 1073741823) {
		d = 2011
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	ac = 2011
	if ab != 0 {
		d = ac
		goto a
	}
	ai = ac
	aj = j
	goto p
}
func Fn6764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, w, x, G, y, at, au, h, q, av, aw, ax, r int32
	var H, s, I, ay, z, az, k, J, t, aA, aB, aC, K, L, N, aD int32
	var aE, aF, O, g, aG, aH, A, B, P, Q, R, S, l, T, j, U int32
	var V, c, W, X, Y, Z, aI, aJ, aK, aL, aa, ab, i, ac, aM, ad int32
	var C, aN, ae, af, ag, d, aO, n, aP, aQ, aR, D, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, ah, ai, u, aj, ak, al, e, am, an, o, E, f int32
	var v, ao, ap, aq, p int32
	var a0 int64
	_, _ = ax, aC
	F = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	as = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == F {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, t+104387, b)
	a = m.M
c:
	aq = m.G1
	Fn6689(m, aq+8078, 13, aq+1515)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = f
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		p = f
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
l:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = E
	goto a
d:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	if o == 1073741823 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		f = e
		goto a
	}
	E = e
	goto l
b:
	al = m.G1
	Fn6689(m, al+8078, 14, al+1515)
	a = m.M
	f = 0
	goto a
g:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = m.G22
	if aG == aH {
		goto v
	}
	l = g
	T = b + 60
	j = 0
	U = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	V = 0
	c = Fn6713(m, l, T, U, V)
	a = m.M
	if j == V {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if c == 0 {
		goto b
	}
	aI = m.G12
	if c == aI {
		goto o
	}
	aJ = m.G11
	if c == aJ {
		goto o
	}
	aK = m.G5
	if c != aK {
		goto x
	}
o:
	aL = m.G12
	ab = base.B2i32(c == aL)
y:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab == 0 {
		goto z
	}
	if 1073741823 < i {
		goto p
	}
	ac = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aM = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[143])))
	C = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ae == 0 {
		goto A
	}
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, C, ad)
	a = m.M
	if af != 0 {
		d = af
		goto q
	}
	goto b
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto C
	}
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, N, aE)
	a = m.M
	if aF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	O = Fn6691(m, z)
	a = m.M
	if O == 0 {
		goto b
	}
	g = O
	goto g
D:
	if h == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
i:
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[141])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142])))
	az = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ay, z, az)
	a = m.M
	if k == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		g = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	g = k
	goto g
j:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	s = r
	goto i
k:
	y = 0
	at = m.G1
	au = Fn6765(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, at+8106, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < y {
		goto D
	}
	if l2 != 0 {
		s = h
		goto i
	}
	if h != 0 {
		s = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 8106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+104387, b+32)
	a = m.M
	goto c
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto k
v:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto r
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	l = A
	T = b + 56
	j = B
	U = 2
	goto w
s:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
x:
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa < 0 {
		u = c
		goto s
	}
	ab = aa
	goto y
q:
	aO = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[144])))
	aP = m.G5
	if n != aP {
		goto I
	}
	aQ = m.G5
	aR = m.G12
	if d != aQ {
		goto f
	}
	e = aR
	goto d
A:
	ag = m.Env.PyObject_GetAttr(m, C, ad)
	a = m.M
	if ag == 0 {
		goto b
	}
	d = ag
	goto q
z:
	if 1073741823 < i {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		E = c
		goto l
	}
	f = c
	goto a
f:
	ai = m.Env.PyObject_RichCompare(m, d, n, int32(2))
	a = m.M
	if ai != 0 {
		e = ai
		goto d
	}
	u = d
	goto s
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G23
	if D == aS {
		goto f
	}
	aT = m.G24
	if D != aT {
		goto J
	}
	aU = m.G12
	if d == n {
		e = aU
		goto d
	}
	goto f
J:
	aV = m.G25
	if D != aV {
		goto f
	}
	aW = m.G12
	if d == n {
		e = aW
		goto d
	}
	aX = m.G11
	aY = m.G12
	aZ = m.Env.PyUnicode_Equal(m, d, n)
	a = m.M
	if aZ != 0 {
		goto K
	}
	ah = aX
L:
	e = ah
	goto d
K:
	ah = aY
	goto L
}
func Fn7478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, e, f, aN, aO, I, aP, aQ, aR, aS, J, x, aT, K, aU, aV int32
	var y, aW, L, N, z, aX, O, aY, aZ, P, A, Q, a0, R, o, S int32
	var T, a1, U, V, B, a2, W, a3, a4, X, Y, Z, aa, l, b, ab int32
	var g, C, a5, ac, ad, D, ae, n, af, E, ag, h, ah, i, a6, ai int32
	var aj, F, a7, ak, a8, a9, al, am, j, an, ao, ap, aq, ar, as, p int32
	var at, au, q, av, aw, r, s, ax, ay, az, aA, aB, aC, aD, aE, k int32
	var t, u, ba, bb, v, aF, aG, aH, aI, aJ, aK, c, d, G, bc, aL int32
	var w, H int32
	_ = bb
	aM = m.G0
	e = aM - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aN {
	case 0:
		goto s
	case 1:
		goto t
	default:
		H = 0
	}
o:
	m.G0 = e + 16
	return H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7362(m, l0)
	a = m.M
	H = w
	goto o
a:
	G = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bc == G {
		w = G
		goto b
	}
	aL = m.G1
	Fn7481(m)
	a = m.M
	Fn7346(m, aL+38610, d, aL+1454)
	a = m.M
	w = G
	goto b
p:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	if g == C {
		goto u
	}
	a5 = m.G5
	if g != a5 {
		goto v
	}
u:
	if g == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	ag = 0
	h = ag
	ah = C
	i = ag
w:
	Fn7480(m, b, e+12, e+8, e+4)
	a = m.M
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[145])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ak == 0 {
		goto x
	}
	a8 = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, F, ai, aj)
	a = m.M
	al = a8
y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ah
	if -1 < al {
		goto z
	}
	if j == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if i == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = 249
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s == 0 {
		c = b
		d = r
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		c = b
		d = r
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		c = b
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = b
	d = r
	goto a
t:
	if l2 != 0 {
		goto A
	}
	l = 247
	goto p
s:
	aO = m.G5
	if l2 == aO {
		goto B
	}
	I = 242
	if l2 == 0 {
		c = l1
		d = I
		goto a
	}
	aP = m.G1
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+29677)
	a = m.M
	c = l1
	d = I
	goto a
B:
	aS = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[145])))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if K == 0 {
		goto C
	}
	aU = m.T0[K].(func(*base.Module, int32, int32) int32)(m, x, J)
	a = m.M
	y = aU
D:
	if y != 0 {
		goto E
	}
	c = l1
	d = 244
	goto a
C:
	aV = m.Env.PyObject_GetAttr(m, x, J)
	a = m.M
	y = aV
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	aW = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[145])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if O == 0 {
		goto F
	}
	aY = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, z, L, N)
	a = m.M
	P = aY
G:
	if 0 <= P {
		goto H
	}
	l = 246
	goto p
F:
	aZ = m.Env.PyObject_SetAttr(m, z, L, N)
	a = m.M
	P = aZ
	goto G
H:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		R = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = a0
I:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	H = R
	goto o
A:
	a1 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[145])))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if W == 0 {
		goto J
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, B, U, V)
	a = m.M
	X = a3
K:
	if 0 <= X {
		goto L
	}
	c = l1
	d = 249
	goto a
J:
	a4 = m.Env.PyObject_SetAttr(m, B, U, V)
	a = m.M
	X = a4
	goto K
L:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		w = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	w = aa
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
M:
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n != 0 {
		goto N
	}
	E = 0
q:
	h = E
	ah = g
	i = D
	goto w
N:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		E = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	E = n
	goto q
x:
	a9 = m.Env.PyObject_SetAttr(m, F, ai, aj)
	a = m.M
	al = a9
	goto y
z:
	if j == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ba == k {
		goto r
	}
	bb = m.Env.PyException_SetTraceback(m, u, k)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	if v == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if k == 0 {
		c = b
		d = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		c = b
		d = l
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		c = b
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = b
	d = l
	goto a
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, t, av, k, H, u, I, v, J, w, K, x, L, y, aw int32
	var ax, z, N, A, O, B, P, C, Q, l, ay, az, aA, D, aB, aC int32
	var R, S, E, T, F, aD, U, V, G, g, h, aE, aF, aG, aH, W int32
	var X, d, e, f, c, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah int32
	var ai, aj, i, o, aI, aJ, aK, p, ak, al, q, am, an, r, ao, ap int32
	var s, aq, ar, as, j int32
	var at, aL, aM int64
	_, _ = aA, aK
	au = m.G0
	b = au - 112
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	t = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aL = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 19567
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	as = m.G1
	Fn7795(m, as+19535, 121, as+1337)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 19567
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104387, b+32)
	a = m.M
	goto b
t:
	i = h + 2
	goto a
u:
	i = h + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if c != 0 {
		goto v
	}
	Y = m.G1
	Fn7795(m, Y+19535, 128, Y+1337)
	a = m.M
w:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		j = c
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		j = c
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = c
	goto d
p:
	R = 0
	S = (R - l2) & 3
	if S == R {
		G = l2
		goto x
	}
	E = b + 96 + l2<<2
	T = S
	F = l2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if aD == 0 {
		i = F
		goto a
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		E = E + 4
		T = V
		F = U
		goto y
	}
	G = U
x:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + G<<2
	h = G
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		i = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto A
	}
	i = h + 1
	goto a
q:
	D = 0
	aB = m.G1
	aC = Fn7900(m, l3, H, b+64, D, b+96, l2, k, aB+19567, D)
	a = m.M
	if aC < D {
		goto b
	}
	goto p
l:
	if l2 != 4 {
		goto s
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
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = 0
	aw = m.G1
	ax = Fn7900(m, l3, H, b+64, y, b+96, l2, k, aw+19567, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto u
	}
	W = 4
	X = h + W
	if X != W {
		g = g + 16
		h = X
		goto z
	}
	goto e
v:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	goto w
}
func Fn8236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+74078, 318, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+74078, 319, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+73884, 326, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+73884, 327, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+74177, 339, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+74177, 340, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+73983, 347, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+73983, 348, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+74125, 355, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+74125, 356, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+73931, 363, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+73931, 364, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+74223, 371, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+74223, 372, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+74029, 379, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+74029, 380, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+73451, 391, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+73451, 392, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[159])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+74459, 396, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+74459, 397, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+74408, 429, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+74408, 430, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[163])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+73538, 446, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+73538, 447, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[167])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+73682, 454, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+73682, 455, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[171])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+73588, 462, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+73588, 463, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[175])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+104387, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn8134(m, H+73839, 504, H+986)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+40175)
	a = m.M
b:
	ag = m.G1
	Fn8134(m, ag+73839, 505, ag+986)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+91793, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn8217(m, l3, A, b+96, u, b+88, l2, i, aw+77019, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+104387, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+91793, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn8217(m, l3, A, b+96, s, b+88, l2, i, an+77019, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[179])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[155])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8260(m *base.Module) int32 {
	a := m.M
	var Q, b, k, R, l, n, S, o, p, e, T, U, V, W, X, Y int32
	var Z, q, r, aa, s, t, ab, u, v, ac, w, f, ad, ae, af, ag int32
	var ah, ai, x, g, aj, ak, al, am, an, y, z, A, B, ao, C, h int32
	var ap, aq, D, i, ar, as, E, F, at, G, j, au, H, I, av, J int32
	var c, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, K, d, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, L, N, O, P int32
	var bg, bh, bi, bj, bk, bl, bm int64
	Q = m.G0
	b = Q - 112
	m.G0 = b
	k = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	o = m.G5
	p = m.Env.PySlice_New(m, S, o, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183]))) = p
	if p == 0 {
		goto a
	}
	e = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	bg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	q = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	y = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[217]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[221]))) = J
	if J == 0 {
		goto a
	}
	c = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	K = m.Env.PyTuple_FromArray(m, b, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	bl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bl
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	L = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[261]))) = O
	if O != 0 {
		P = 0
		goto b
	}
a:
	P = -1
b:
	m.G0 = b + 112
	return P
}
func Fn8852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, I, aw, o, J, w, K, x, L, y, ax, ay, z, N, A int32
	var O, p, az, aA, aB, B, aC, aD, P, C, D, Q, aE, R, S, E int32
	var i, j, aF, aG, aH, aI, T, U, d, f, aJ, F, aK, k, V, W int32
	var aL, aM, aN, X, e, Y, q, Z, aa, aO, ab, aP, ac, aQ, aR, c int32
	var ad, ae, aS, aT, af, ag, G, ah, ai, aj, H, ak, g, al, r, s int32
	var am, an, h, ao, ap, l, t, aU, aV, aW, u, aq, ar, v, as, at int32
	var au, n int32
	var aX int64
	_, _ = aB, aW
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[263])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11998
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+104387, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	au = m.G1
	Fn8637(m, au+11971, 744, au+2181)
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
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11998
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+104387, b+32)
	a = m.M
	goto c
t:
	l = i + 2
	goto b
u:
	l = i + 3
	goto b
f:
	U = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[264])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[265])))
	aK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, F, aK)
	a = m.M
	if k == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	e = k
l:
	Y = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == -1 {
		goto w
	}
	if 1073741823 < q {
		goto m
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if Y == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		r = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	r = d
n:
	if f == 0 {
		h = r
		goto h
	}
	s = r
y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		h = s
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		h = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = s
h:
	if d == 0 {
		n = h
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		n = h
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = h
	goto e
o:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
A:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if aE == 0 {
		l = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto A
	}
	E = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if aF == 0 {
		l = i
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aG != 0 {
		goto C
	}
	l = i + 1
	goto b
q:
	B = 0
	aC = m.G1
	aD = Fn8768(m, l3, J, b+56, B, b+72, l2, o, aC+11998, B)
	a = m.M
	if aD < B {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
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
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ax = m.G1
	ay = Fn8768(m, l3, J, b+56, y, b+72, l2, o, ax+11998, y)
	a = m.M
	if ay < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
C:
	aH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aI == 0 {
		goto u
	}
	T = i + 4
	if T != 2 {
		i = T
		j = j + 16
		goto B
	}
	goto f
a:
	al = m.G1
	Fn8637(m, al+11971, g, al+2181)
	a = m.M
	r = 0
	goto n
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto p
	}
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, W, aM)
	a = m.M
	if aN != 0 {
		goto H
	}
	g = 746
	goto a
p:
	X = Fn8640(m, F)
	a = m.M
	if X != 0 {
		e = X
		goto l
	}
	g = 746
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
w:
	H = 746
	if 1073741823 < q {
		g = H
		goto a
	}
	ak = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		g = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = H
	goto a
x:
	aO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[266])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ac == 0 {
		goto I
	}
	aQ = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	c = aQ
J:
	ad = 748
	if c == 0 {
		g = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto i
	}
	G = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ai = G
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
L:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if af == 0 {
		g = ad
		goto a
	}
	s = af
	goto y
I:
	aR = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	c = aR
	goto J
}
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aI, b, aJ, A, B, T, C, aK, aL, g, t, aM, aN, aO, u int32
	var U, d, aP, v, aQ, aR, aS, V, W, aT, aU, X, aV, c, Y, Z int32
	var aW, aX, h, aY, D, l, E, aa, F, ab, ac, ad, ae, n, af, G int32
	var H, I, aZ, a0, J, ag, ah, a1, ai, a2, a3, o, aj, w, p, ak int32
	var al, i, a4, a5, f, a6, am, a7, an, a8, a9, e, ao, ap, ba, bb int32
	var K, L, aq, ar, as, at, au, q, N, av, aw, r, ax, ay, O, j int32
	var az, aA, x, y, P, Q, R, aB, aC, aD, aE, aF, k, z, aG, aH int32
	var s int32
	var bc int64
	_, _ = aO, aS
	S = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aJ = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == S {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104795
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+104387, b)
	a = m.M
a:
	aC = m.G1
	Fn8910(m, aC+5093, 314, aC+1306)
	a = m.M
	s = 0
b:
	m.G0 = b + 64
	return s
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = k
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		s = k
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		s = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = k
	goto b
k:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		k = aD
		goto e
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	k = aF
	goto e
v:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G24
	if aT != aU {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		c = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	c = d
l:
	Y = 316
	Z = 0
	if c == Z {
		O = Y
		goto f
	}
	aW = m.G5
	aX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[269])))
	if c == aW {
		goto m
	}
	aY = m.G5
	if h == aY {
		goto m
	}
	D = 0
	if c == h {
		p = D
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l != E {
		goto x
	}
	n = int32(uint32(l) >> 3)
y:
	if n == 0 {
		p = D
		goto c
	}
	if n == 1 {
		goto z
	}
	af = n<<2 + 8
	G = c + af
	H = n
	I = h + af
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aZ - a0
	if uint32(H) < 2 {
		o = J
		goto n
	}
	ag = -4
	if J == 0 {
		G = G + ag
		H = H + -1
		I = I + ag
		goto A
	}
	o = J
n:
	if o == 0 {
		p = D
		goto c
	}
	if l&2 != 0 {
		goto B
	}
	aj = o
C:
	w = aj
g:
	p = base.B2i32(0 < w)
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p == 0 {
		goto k
	}
	i = 317
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[270])))
	f = Fn8897(m, a5)
	a = m.M
	if f == 0 {
		O = i
		goto f
	}
	a6 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[271])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if an == 0 {
		goto D
	}
	a8 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	e = a8
E:
	if e != 0 {
		goto F
	}
	P = i
	Q = f
	R = 0
p:
	Fn8880(m, R)
	a = m.M
	Fn8880(m, Q)
	a = m.M
	aB = m.G1
	Fn8910(m, aB+5093, P, aB+1306)
	a = m.M
	k = Z
	goto e
G:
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
	aP = m.G5
	if d != aP {
		goto v
	}
	goto k
i:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto h
j:
	C = 0
	aK = m.G1
	aL = Fn9038(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aK+5121, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < C {
		goto G
	}
	if l2 != 0 {
		d = g
		goto h
	}
	if g != 0 {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 5121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+104387, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
w:
	aV = m.Env.PyNumber_Long(m, d)
	a = m.M
	c = aV
	goto l
d:
	P = x
	Q = 0
	R = y
	goto p
J:
	j = 0
	Fn8945(m, r, j, j, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		x = i
		y = j
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		x = i
		y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x = i
	y = j
	goto d
f:
	x = O
	y = 0
	goto d
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = a2 - a3
	goto n
m:
	ah = 0
	a1 = m.Env.PyObject_RichCompare(m, c, h, int32(4))
	a = m.M
	ai = Fn9060(m, a1)
	a = m.M
	if ai < ah {
		P = Y
		Q = ah
		R = c
		goto p
	}
	p = ai
	goto c
x:
	aa = 3
	F = l & aa
	ab = E & aa
	if !(uint32(F) <= uint32(ab)) {
		w = -1
		goto g
	}
	if !(uint32(ab) <= uint32(F)) {
		w = 1
		goto g
	}
	ac = 3
	ad = int32(uint32(l) >> (uint(ac) % 32))
	ae = (ad - int32(uint32(E)>>(uint(ac)%32))) * (1 - F)
	if ae != 0 {
		w = ae
		goto g
	}
	n = ad
	goto y
B:
	aj = 0 - o
	goto C
D:
	a9 = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	e = a9
	goto E
F:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G22
	if ba == bb {
		goto K
	}
	au = b + 60
	q = e
	N = 0
	av = -2147483648
L:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	r = Fn8906(m, q, au, av, aw)
	a = m.M
	Fn8880(m, N)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r != 0 {
		goto J
	}
	O = i
	goto f
K:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
M:
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
N:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = b + 56
	q = K
	N = L
	av = 1
	goto L
}
func Fn9100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, I, ax, n, J, w, K, x, L, y, ay, az, z, N, A int32
	var O, o, aA, aB, aC, B, aD, aE, P, C, D, Q, aF, R, S, E int32
	var f, g, aG, aH, aI, aJ, T, U, aK, aL, F, aM, i, V, W, aN int32
	var aO, aP, X, c, aQ, aR, G, H, Y, Z, aa, ab, h, ac, j, ad int32
	var ae, d, af, ag, ah, ai, aj, p, q, ak, al, am, e, r, an, ao int32
	var s, ap, aq, k, t, aS, aT, aU, u, ar, as, v, at, au, av, l int32
	var aV int64
	_, _ = aC, aU
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aV = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto l
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+104387, b)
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
	Fn8910(m, av+48093, 596, av+1306)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+104387, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto b
u:
	k = f + 3
	goto b
f:
	U = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[274])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[275])))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, F, aM)
	a = m.M
	if i == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		c = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	c = i
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G22
	if aQ == aR {
		goto w
	}
	h = 0
	ac = b + 60
	j = c
	ad = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ae = 0
	d = Fn8906(m, j, ac, ad, ae)
	a = m.M
	if h == ae {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aj = 0
	p = Fn9027(m, d, 1, aj)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == aj {
		goto y
	}
	if 1073741823 < q {
		e = p
		goto i
	}
	ak = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		e = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = e
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		l = e
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		l = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto e
o:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
A:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF == 0 {
		k = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto A
	}
	E = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
B:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG == 0 {
		k = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aH != 0 {
		goto C
	}
	k = f + 1
	goto b
q:
	B = 0
	aD = m.G1
	aE = Fn9038(m, l3, J, b+56, B, b+72, l2, n, aD+48407, B)
	a = m.M
	if aE < B {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto s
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
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ay = m.G1
	az = Fn9038(m, l3, J, b+56, y, b+72, l2, n, ay+48407, y)
	a = m.M
	if az < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
C:
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aJ == 0 {
		goto u
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto B
	}
	goto f
a:
	am = m.G1
	Fn8910(m, am+48093, 598, am+1306)
	a = m.M
	e = 0
	goto i
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto H
	}
	aN = m.G17
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, W, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn8913(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto m
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	h = H
	ac = b + 56
	j = G
	ad = 2
	goto x
y:
	if 1073741823 < q {
		goto a
	}
	al = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ap, b, aq, y, z, G, ar, as, h, q, at, au, av, r, H int32
	var g, aw, I, ax, J, ay, s, az, aA, aB, K, L, aC, c, j, A int32
	var aD, N, O, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, t, P int32
	var aP, u, B, Q, e, aQ, R, aR, S, aS, aT, d, C, aU, T, U int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, v, a6, D, w, V int32
	var f, a7, a8, W, a9, ba, E, X, Y, Z, aa, i, ab, ac, ad, ae int32
	var af, ag, bb, bc, ah, ai, aj, ak, k, l, n, al, o, x, am, an int32
	var ao, p int32
	var bd int64
	_, _ = av, aB
	F = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aq = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 51134
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+104387, b)
	a = m.M
a:
	ao = m.G1
	Fn9234(m, ao+51115, 428, ao+2736)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if c == j {
		k = j
		l = j
		n = j
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = m.G25
	if A != aD {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N <= 1073741823 {
		goto t
	}
	e = c
d:
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[279])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto u
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, R)
	a = m.M
	d = aS
v:
	if d != 0 {
		goto w
	}
	ab = 0
x:
	k = e
	l = 0
	n = ab
c:
	Fn9202(m, l)
	a = m.M
	Fn9202(m, k)
	a = m.M
	Fn9202(m, n)
	a = m.M
	al = m.G1
	Fn9234(m, al+51115, 429, al+2736)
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
	aC = m.Env.PyObject_GetAttr(m, g, I)
	a = m.M
	c = aC
	goto i
A:
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	aw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[277])))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if J == 0 {
		goto z
	}
	ay = m.T0[J].(func(*base.Module, int32, int32) int32)(m, g, I)
	a = m.M
	c = ay
	goto i
g:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	g = r
	goto e
h:
	ar = m.G1
	as = Fn9374(m, l3, l1+l2<<2, b+64, b+60, l2, y, ar+51134)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as < 0 {
		goto A
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 51134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+104387, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
j:
	if 1073741823 < B {
		e = u
		goto d
	}
	Q = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		e = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto d
s:
	aE = m.G24
	if A != aE {
		goto D
	}
	aF = m.G24
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+44))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aH
k:
	if t != 0 {
		goto E
	}
	P = 0
	k = P
	l = c
	n = P
	goto c
t:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = c
	B = O
	goto j
D:
	aI = m.G23
	if A == aI {
		aJ = m.G23
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
		aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aL
		goto k
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[278])))
	aO = m.Env.PyObject_Format(m, c, aN)
	a = m.M
	t = aO
	goto k
E:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t
	B = aP
	goto j
u:
	aT = m.Env.PyObject_GetAttr(m, g, R)
	a = m.M
	d = aT
	goto v
F:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ag = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[281])))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[280])))
	ah = m.Env.PyUnicode_Replace(m, i, bb, bc, int32(-1))
	a = m.M
	if ah != 0 {
		goto G
	}
	ai = 0
	k = ai
	l = i
	n = ai
	goto c
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G25
	if C != aU {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto I
	}
	f = d
f:
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 2
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = 25
	Z = 31
	aa = 7
	i = Fn9401(m, b+64, 3, a9+ba+E, X<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(E)%32))&aa|(W<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(W)>>(uint(E)%32))&aa))
	a = m.M
	if i != 0 {
		goto F
	}
	ab = f
	goto x
n:
	if 1073741823 < D {
		f = w
		goto f
	}
	V = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = w
	goto f
H:
	aV = m.G24
	if C != aV {
		goto J
	}
	aW = m.G24
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = aY
o:
	if v != 0 {
		goto K
	}
	k = e
	l = d
	n = 0
	goto c
I:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	D = U
	w = d
	goto n
J:
	aZ = m.G23
	if C == aZ {
		a0 = m.G23
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
		a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a2
		goto o
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[278])))
	a5 = m.Env.PyObject_Format(m, d, a4)
	a = m.M
	v = a5
	goto o
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	D = a6
	w = v
	goto n
G:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	o = ah
	goto y
}
