//go:build !arm64 && !amd64

package p128

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p127"
	"unsafe"
)

func Fn269(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aV = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+104287, b)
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
	Fn543(m, av+52436, 596, av+1637)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+104287, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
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
	aR = m.G21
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
	d = Fn539(m, j, ac, ad, ae)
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
	p = Fn661(m, d, 1, aj)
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
	aE = Fn672(m, l3, J, b+56, B, b+72, l2, n, aD+52982, B)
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
	az = Fn672(m, l3, J, b+56, y, b+72, l2, n, ay+52982, y)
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
	Fn543(m, am+52436, 598, am+1637)
	a = m.M
	e = 0
	goto i
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto H
	}
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, W, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn546(m, F)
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
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 58564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+104287, b)
	a = m.M
a:
	ao = m.G1
	Fn868(m, ao+58545, 428, ao+2649)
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
	aD = m.G27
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
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[22])))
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
	Fn836(m, l)
	a = m.M
	Fn836(m, k)
	a = m.M
	Fn836(m, n)
	a = m.M
	al = m.G1
	Fn868(m, al+58545, 429, al+2649)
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
	I = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20])))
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
	as = Fn1009(m, l3, l1+l2<<2, b+64, b+60, l2, y, ar+58564)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 58564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+104287, b+32)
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
	aE = m.G28
	if A != aE {
		goto D
	}
	aF = m.G28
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
	aI = m.G29
	if A == aI {
		aJ = m.G29
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
		aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aL
		goto k
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[21])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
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
	aU = m.G27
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[23])))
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
	i = Fn1036(m, b+64, 3, a9+ba+E, X<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(E)%32))&aa|(W<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(W)>>(uint(E)%32))&aa))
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
	aV = m.G28
	if C != aV {
		goto J
	}
	aW = m.G28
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
	aZ = m.G29
	if C == aZ {
		a0 = m.G29
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
		a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = a2
		goto o
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[21])))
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
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, b, aw, v, w, F, ax, ay, f, r, az, aA, aB, s, G int32
	var g, H, aC, x, aD, j, I, t, aE, aF, aG, J, K, L, N, aH int32
	var aI, aJ, y, aK, z, k, O, P, Q, R, S, T, aL, A, aM, l int32
	var U, V, aN, aO, aP, W, c, aQ, aR, B, C, X, Y, Z, aa, h int32
	var n, ab, ac, d, ad, ae, af, ag, ah, aS, D, aT, o, ai, aj, aU int32
	var aV, aW, ak, i, al, am, an, ao, aX, aY, p, ap, aq, ar, as, e int32
	var u, at, au, q int32
	var aZ int64
	_, _ = aB, aG
	E = 0
	av = m.G0
	b = av - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aw = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == E {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 56707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+104287, b)
	a = m.M
b:
	S = m.G1
	Fn1622(m, S+56688, 432, S+2331)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		q = e
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		q = e
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = e
	goto d
a:
	as = m.G1
	Fn1622(m, as+56688, 433, as+2331)
	a = m.M
	e = 0
	goto c
e:
	T = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aL, A, aM)
	a = m.M
	if l == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		c = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	c = l
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G21
	if aQ == aR {
		goto w
	}
	h = 0
	n = c
	ab = b + 60
	ac = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	d = Fn1628(m, n, ab, ac)
	a = m.M
	if h == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if d == 0 {
		goto a
	}
	ah = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[38])))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aS, D, aT)
	a = m.M
	if o == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		i = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
	i = o
m:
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
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	aX = m.G10
	aY = m.G9
	if d == i {
		goto z
	}
	p = aX
A:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		e = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	e = p
	goto c
g:
	P = m.G9
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		e = P
		goto c
	}
	R = m.G9
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	e = R
	goto c
p:
	if 1073741823 < z {
		goto q
	}
	O = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	if g != k {
		goto e
	}
	goto g
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto C
	}
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, N, aI)
	a = m.M
	if aJ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	y = Fn1634(m, x)
	a = m.M
	if y == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aK
	k = y
	goto p
D:
	L = I + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	z = L
	k = j
	goto p
E:
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	H = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aC, x, aD)
	a = m.M
	if j == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I < 1073741824 {
		goto D
	}
	if g == j {
		goto g
	}
	goto e
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	g = s
	goto h
j:
	ax = m.G1
	ay = Fn1721(m, l3, l1+l2<<2, b+56, b+52, l2, v, ax+56707)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay < 0 {
		goto E
	}
	if l2 != 0 {
		g = f
		goto h
	}
	if f != 0 {
		g = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 56707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+104287, b+32)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
q:
	if g != k {
		goto e
	}
	goto g
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto H
	}
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	W = Fn1634(m, A)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto k
w:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
I:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
J:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	h = C
	n = B
	ab = b + 56
	ac = 2
	goto x
s:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
y:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto K
	}
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, aj, aV)
	a = m.M
	if aW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ak = Fn1634(m, D)
	a = m.M
	if ak == 0 {
		goto s
	}
	i = ak
	goto m
z:
	p = aY
	goto A
}
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, al, b, am, x, y, C, an, ao, j, s, ap, aq, ar, t, D int32
	var e, E, as, at, g, au, av, d, n, F, G, H, aw, ax, u, ay int32
	var az, aA, I, J, o, p, K, L, z, A, N, O, v, h, k, w int32
	var aB, c, P, Q, R, S, aC, aD, aE, aF, T, U, l, V, aG, aH int32
	var W, aI, aJ, q, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag, ah int32
	var i, ai, aj, ak, r int32
	var aK int64
	_, _ = ar, aA
	B = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	am = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == B {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 59429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+104287, b)
	a = m.M
b:
	ak = m.G1
	Fn1622(m, ak+59410, 457, ak+2331)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if e == 0 {
		r = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		r = i
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto d
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto a
l:
	af = m.G1
	Fn1622(m, af+59410, 464, af+2331)
	a = m.M
	goto k
u:
	ae = m.G1
	Fn1622(m, ae+59410, 462, ae+2331)
	a = m.M
	i = 0
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ad = m.G1
	Fn1622(m, ad+59410, 464, ad+2331)
	a = m.M
	goto k
w:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aa = m.G1
	Fn1622(m, aa+59410, 462, aa+2331)
	a = m.M
	i = 0
	goto c
e:
	aB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn1628(m, k, v, w)
	a = m.M
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	aC = m.G9
	if c == aC {
		goto p
	}
	aD = m.G10
	if c == aD {
		goto p
	}
	aE = m.G5
	if c != aE {
		goto x
	}
p:
	aF = m.G9
	U = base.B2i32(c == aF)
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto z
	}
	if 1073741823 < l {
		goto q
	}
	V = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[42])))
	W = m.Env.PyObject_HasAttrWithError(m, e, aH)
	a = m.M
	if W == -1 {
		goto l
	}
	aI = m.G10
	aJ = m.G9
	if W != 0 {
		goto A
	}
	q = aI
B:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	f = q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
E:
	z = 3
	A = b + 64
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = A
	h = p
	k = o
	w = z
	goto e
F:
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	g = Fn1618(m, at, b+64, 1)
	a = m.M
	if g == 0 {
		goto u
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
	d = Fn1619(m, g, av)
	a = m.M
	if d == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto r
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G21
	if aw == ax {
		goto C
	}
	v = b + 68
	h = 0
	k = d
	w = -2147483646
	goto e
i:
	if l2 != 1 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		e = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	e = t
	goto f
j:
	an = m.G1
	ao = Fn1721(m, l3, l1+l2<<2, b+64, b+60, l2, x, an+59429)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto F
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 59429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104833
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, s+104287, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto v
	}
	U = T
	goto y
z:
	if 1073741823 < l {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
A:
	q = aJ
	goto B
}
func Fn1767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, al, b, am, x, y, C, an, ao, j, s, ap, aq, ar, t, D int32
	var e, E, as, at, g, au, av, d, n, F, G, H, aw, ax, u, ay int32
	var az, aA, I, J, o, p, K, L, z, A, N, O, v, h, k, w int32
	var aB, c, P, Q, R, S, aC, aD, aE, aF, T, U, l, V, aG, aH int32
	var W, aI, aJ, q, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag, ah int32
	var i, ai, aj, ak, r int32
	var aK int64
	_, _ = ar, aA
	B = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	am = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == B {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 10194
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+104287, b)
	a = m.M
b:
	ak = m.G1
	Fn1622(m, ak+10175, 467, ak+2331)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if e == 0 {
		r = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		r = i
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto d
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto a
l:
	af = m.G1
	Fn1622(m, af+10175, 474, af+2331)
	a = m.M
	goto k
u:
	ae = m.G1
	Fn1622(m, ae+10175, 472, ae+2331)
	a = m.M
	i = 0
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ad = m.G1
	Fn1622(m, ad+10175, 474, ad+2331)
	a = m.M
	goto k
w:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aa = m.G1
	Fn1622(m, aa+10175, 472, aa+2331)
	a = m.M
	i = 0
	goto c
e:
	aB = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn1628(m, k, v, w)
	a = m.M
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	aC = m.G9
	if c == aC {
		goto p
	}
	aD = m.G10
	if c == aD {
		goto p
	}
	aE = m.G5
	if c != aE {
		goto x
	}
p:
	aF = m.G9
	U = base.B2i32(c == aF)
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto z
	}
	if 1073741823 < l {
		goto q
	}
	V = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[43])))
	W = m.Env.PyObject_HasAttrWithError(m, e, aH)
	a = m.M
	if W == -1 {
		goto l
	}
	aI = m.G10
	aJ = m.G9
	if W != 0 {
		goto A
	}
	q = aI
B:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	f = q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
E:
	z = 3
	A = b + 64
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = A
	h = p
	k = o
	w = z
	goto e
F:
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	g = Fn1618(m, at, b+64, 1)
	a = m.M
	if g == 0 {
		goto u
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[40])))
	d = Fn1619(m, g, av)
	a = m.M
	if d == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto r
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G21
	if aw == ax {
		goto C
	}
	v = b + 68
	h = 0
	k = d
	w = -2147483646
	goto e
i:
	if l2 != 1 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		e = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	e = t
	goto f
j:
	an = m.G1
	ao = Fn1721(m, l3, l1+l2<<2, b+64, b+60, l2, x, an+10194)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto F
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 10194
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104833
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, s+104287, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto v
	}
	U = T
	goto y
z:
	if 1073741823 < l {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
A:
	q = aJ
	goto B
}
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[44])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[45])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[46])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[44]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[45]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[45])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[45])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[45]))) = aF + 1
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
func Fn1976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+104287, b)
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
	Fn1817(m, au+63356, 174, au+1609)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 63374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+104287, b+32)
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
	aM = m.G10
	aN = m.G9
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
	aD = Fn1956(m, l3, K, b+56, C, b+72, l2, p, aC+63374, C)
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
	ay = Fn1956(m, l3, K, b+56, z, b+72, l2, p, ax+63374, z)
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
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn1958(m, d, aP)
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
	aR = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ak {
		goto M
	}
	aS = m.G10
	*(*int32)(unsafe.Add(a, uint32(aS))) = ak + 1
M:
	Fn1962(m, d, f, r, g)
	a = m.M
	aT = m.G10
	c = aT
	goto b
y:
	h = aN
	goto z
L:
	Fn1962(m, d, f, r, g)
	a = m.M
	al = m.G1
	Fn1817(m, al+63356, 176, al+1609)
	a = m.M
	c = 0
	goto b
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[50])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[51])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[52])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[50]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[51]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[51])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[53]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[51])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[51])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[51]))) = aF + 1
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
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ay, b, az, v, w, H, aA, aB, h, p, aC, aD, aE, q, I int32
	var e, aF, aG, J, aH, x, aI, k, K, r, aJ, aK, aL, L, N, O int32
	var aM, aN, aO, P, Q, g, R, s, S, T, U, V, aP, y, aQ, l int32
	var W, X, aR, aS, aT, Y, Z, aa, d, aU, ab, aV, ac, aW, aX, f int32
	var t, ad, aY, aZ, z, A, ae, af, ag, ah, n, i, ai, aj, ak, o int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, B, C, c, aw, D int32
	var a0, u, E, F, ax, j int32
	var a1 int64
	_, _ = aE, aL
	G = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	az = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == G {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 28339
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+104287, b)
	a = m.M
b:
	Q = m.G1
	Fn2089(m, Q+28316, 75, Q+1200)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
k:
	if 1073741823 < E {
		j = u
		goto c
	}
	ax = E + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	j = u
	goto c
a:
	aw = m.G1
	Fn2089(m, aw+28316, c, aw+1200)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D != 0 {
		goto u
	}
	j = 0
	goto c
d:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = B
	goto a
e:
	aU = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[56])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ac == 0 {
		goto v
	}
	aW = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	f = aW
w:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto x
	}
	if 1073741823 < t {
		goto l
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = m.G21
	if aY == aZ {
		goto y
	}
	n = f
	i = 0
	ai = b + 60
	aj = -2147483648
z:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn2085(m, n, ai, aj)
	a = m.M
	if i == ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	ap = 78
	if o == 0 {
		c = ap
		goto a
	}
	aq = 0
	Fn2126(m, o, aq, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = ap
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	at = 78
	if as == 0 {
		B = at
		C = o
		goto d
	}
	c = at
	goto a
A:
	if s <= 1073741823 {
		goto B
	}
	c = 76
	goto a
n:
	V = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
	y = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if l == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		d = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	d = l
	goto e
g:
	R = m.Env.PyObject_IsInstance(m, e, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == -1 {
		goto A
	}
	if 1073741823 < s {
		goto o
	}
	S = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if R != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		j = e
		goto c
	}
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	u = e
	E = U
	F = e
	goto k
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto p
	}
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, O, aN)
	a = m.M
	if aO != 0 {
		goto E
	}
	c = 76
	goto a
F:
	if h == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&16 == 0 {
		goto n
	}
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[57])))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aH, x, aI)
	a = m.M
	if k == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		g = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	g = k
	goto g
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto h
j:
	aA = m.G1
	aB = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, v, aA+28339)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto F
	}
	if l2 != 0 {
		e = h
		goto h
	}
	if h != 0 {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 28339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+104287, b+32)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
p:
	P = Fn2092(m, x)
	a = m.M
	if P != 0 {
		g = P
		goto g
	}
	c = 76
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, X, aS)
	a = m.M
	if aT != 0 {
		goto I
	}
	c = 78
	goto a
q:
	Y = Fn2092(m, y)
	a = m.M
	if Y != 0 {
		d = Y
		goto e
	}
	c = 78
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
B:
	Z = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	aa = 76
	if Z == 0 {
		B = aa
		C = g
		goto d
	}
	c = aa
	goto a
v:
	aX = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	f = aX
	goto w
x:
	if t <= 1073741823 {
		goto J
	}
	c = 78
	goto a
y:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
K:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
L:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = z
	i = A
	ai = b + 56
	aj = 1
	goto z
J:
	au = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 78
	if au != 0 {
		c = av
		goto a
	}
	B = av
	C = d
	goto d
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	u = 0
	E = a0
	F = D
	goto k
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ay, b, az, v, w, H, aA, aB, h, p, aC, aD, aE, q, I int32
	var f, J, aF, x, aG, k, K, r, aH, aI, aJ, L, N, O, aK, aL int32
	var aM, P, Q, g, R, s, S, T, U, V, aN, y, aO, l, W, X int32
	var aP, aQ, aR, Y, Z, aa, d, aS, ab, aT, ac, aU, aV, e, t, ad int32
	var aW, aX, z, A, ae, af, ag, ah, n, i, ai, aj, ak, o, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, B, C, c, aw, D, aY, u int32
	var E, F, ax, j int32
	var aZ int64
	_, _ = aE, aJ
	G = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	az = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == G {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 29979
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+104287, b)
	a = m.M
b:
	Q = m.G1
	Fn2089(m, Q+29956, 359, Q+1200)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
k:
	if 1073741823 < F {
		j = u
		goto c
	}
	ax = F + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	if ax != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = u
	goto c
a:
	aw = m.G1
	Fn2089(m, aw+29956, c, aw+1200)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D != 0 {
		goto t
	}
	j = 0
	goto c
d:
	R = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == -1 {
		goto u
	}
	if 1073741823 < s {
		goto l
	}
	S = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if R == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		j = f
		goto c
	}
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	u = f
	E = f
	F = U
	goto k
w:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto m
	}
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, O, aL)
	a = m.M
	if aM != 0 {
		goto x
	}
	c = 360
	goto a
y:
	if h == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, x, aG)
	a = m.M
	if k == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		g = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	g = k
	goto d
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	f = q
	goto e
j:
	aA = m.G1
	aB = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, v, aA+29979)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto y
	}
	if l2 != 0 {
		f = h
		goto e
	}
	if h != 0 {
		f = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 29979
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+104287, b+32)
	a = m.M
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
m:
	P = Fn2092(m, x)
	a = m.M
	if P != 0 {
		g = P
		goto d
	}
	c = 360
	goto a
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
f:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = B
	goto a
g:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[59])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ac == 0 {
		goto B
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	e = aU
C:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto D
	}
	if 1073741823 < t {
		goto n
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G21
	if aW == aX {
		goto E
	}
	n = e
	i = 0
	ai = b + 60
	aj = -2147483648
F:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn2085(m, n, ai, aj)
	a = m.M
	if i == ak {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	ap = 363
	if o == 0 {
		c = ap
		goto a
	}
	aq = 0
	Fn2126(m, o, aq, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		c = ap
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	at = 363
	if as == 0 {
		B = at
		C = o
		goto f
	}
	c = at
	goto a
u:
	if s <= 1073741823 {
		goto G
	}
	c = 360
	goto a
v:
	V = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
	y = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if l == 0 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	d = l
	goto g
H:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto p
	}
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, X, aQ)
	a = m.M
	if aR != 0 {
		goto I
	}
	c = 363
	goto a
p:
	Y = Fn2092(m, y)
	a = m.M
	if Y != 0 {
		d = Y
		goto g
	}
	c = 363
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
G:
	Z = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	aa = 360
	if Z == 0 {
		B = aa
		C = g
		goto f
	}
	c = aa
	goto a
B:
	aV = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	e = aV
	goto C
D:
	if t <= 1073741823 {
		goto J
	}
	c = 363
	goto a
E:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
K:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
L:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	n = z
	i = A
	ai = b + 56
	aj = 1
	goto F
J:
	au = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 363
	if au != 0 {
		c = av
		goto a
	}
	B = av
	C = d
	goto f
t:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	u = 0
	E = D
	F = aY
	goto k
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[60])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[61])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[60]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[61]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[61])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[63]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[61])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[61])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[61]))) = aF + 1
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
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[64])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[65])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[66])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[64]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[65]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[65])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[67]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[64]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[65])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[65])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[65]))) = aF + 1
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
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[68])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[69])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[70])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[68]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[69]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[69])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[71]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[68]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[69])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[69])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[69]))) = aF + 1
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
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[72])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[73])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[74])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[72]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[73]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[75]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[72]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[73])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[73])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[73]))) = aF + 1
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
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, E, aC, t, u, F, v, G, w, aD, aE, g, aF, H, aG int32
	var I, n, J, aH, K, aI, o, L, x, h, N, aJ, O, aK, P, y int32
	var aL, Q, aM, i, aN, R, S, aO, aP, aQ, T, U, p, V, W, X int32
	var q, Y, z, A, Z, aR, B, aS, j, aa, ab, aT, aU, aV, ac, d int32
	var aW, aX, C, D, ad, ae, af, ag, c, e, ah, ai, aj, aY, f, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, k, r, ax, ay int32
	var s, az, aA, l int32
	var aZ int64
	_, _ = aN, aQ
	aB = m.G0
	b = aB - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= -1 {
		goto b
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 72915
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	aN = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto u
	}
	R = i + 5130
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 0 {
		goto w
	}
	S = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, i+104287, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	X = m.G1
	Fn2648(m, X+72889, 503, X+2613)
	a = m.M
	l = 0
c:
	m.G0 = b + 48
	return l
f:
	Z = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[74])))
	B = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if j == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto z
	}
	c = 0
	e = d
	ah = b + 32 | 4
	ai = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[80])))
	if f == 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
C:
	al = m.Env.PyObject_Vectorcall(m, e, ah, ai, f)
	a = m.M
	if c == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if al == 0 {
		goto a
	}
	k = al
D:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		l = k
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		l = k
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto c
d:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	z = Y
	A = q
	goto f
E:
	if g == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto F
	case 1:
		x = 0
		goto p
	case 2:
		goto G
	default:
		goto t
	}
k:
	w = 0
	aD = m.G1
	aE = Fn2754(m, l3, l1+l2<<2, b+32, w, b+24, l2, t, aD+72915, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE < w {
		goto E
	}
	if g != 0 {
		n = g
		goto H
	}
	aF = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < H {
		goto I
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = H + 1
I:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	n = I
H:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J != 0 {
		z = J
		A = n
		goto f
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		q = n
		goto d
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
	q = n
	goto d
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	goto k
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	goto l
q:
	aL = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Q {
		q = y
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q + 1
	q = y
	goto d
F:
	aJ = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < O {
		goto L
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = O + 1
L:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	y = P
	goto q
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if x != 0 {
		z = x
		A = h
		goto f
	}
	y = h
	goto q
G:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	x = o
	goto p
u:
	R = i + 5883
	goto v
w:
	S = 0
	goto x
a:
	aw = m.G1
	Fn2648(m, aw+72889, 512, aw+2613)
	a = m.M
	k = 0
	goto D
y:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto O
	}
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ab, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ac = Fn2664(m, B)
	a = m.M
	if ac == 0 {
		goto a
	}
	d = ac
	goto m
z:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	c = D
	e = C
	ah = b + 32
	ai = 1
	goto A
B:
	if c == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, E, aC, t, u, F, v, G, w, aD, aE, g, aF, H, aG int32
	var I, n, J, aH, K, aI, o, L, x, h, N, aJ, O, aK, P, y int32
	var aL, Q, aM, i, aN, R, S, aO, aP, aQ, T, U, p, V, W, X int32
	var q, Y, z, A, Z, aR, B, aS, j, aa, ab, aT, aU, aV, ac, d int32
	var aW, aX, C, D, ad, ae, af, ag, c, e, ah, ai, aj, aY, f, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, k, r, ax, ay int32
	var s, az, aA, l int32
	var aZ int64
	_, _ = aN, aQ
	aB = m.G0
	b = aB - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= -1 {
		goto b
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70602
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	aN = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto u
	}
	R = i + 5130
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 0 {
		goto w
	}
	S = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, i+104287, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	X = m.G1
	Fn2648(m, X+70576, 1536, X+2613)
	a = m.M
	l = 0
c:
	m.G0 = b + 48
	return l
f:
	Z = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[74])))
	B = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if j == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto z
	}
	c = 0
	e = d
	ah = b + 32 | 4
	ai = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[84])))
	if f == 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
C:
	al = m.Env.PyObject_Vectorcall(m, e, ah, ai, f)
	a = m.M
	if c == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if al == 0 {
		goto a
	}
	k = al
D:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		l = k
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		l = k
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto c
d:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	z = Y
	A = q
	goto f
E:
	if g == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto F
	case 1:
		x = 0
		goto p
	case 2:
		goto G
	default:
		goto t
	}
k:
	w = 0
	aD = m.G1
	aE = Fn2754(m, l3, l1+l2<<2, b+32, w, b+24, l2, t, aD+70602, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE < w {
		goto E
	}
	if g != 0 {
		n = g
		goto H
	}
	aF = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < H {
		goto I
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = H + 1
I:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	n = I
H:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J != 0 {
		z = J
		A = n
		goto f
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		q = n
		goto d
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
	q = n
	goto d
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	goto k
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	goto l
q:
	aL = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Q {
		q = y
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q + 1
	q = y
	goto d
F:
	aJ = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < O {
		goto L
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = O + 1
L:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	y = P
	goto q
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if x != 0 {
		z = x
		A = h
		goto f
	}
	y = h
	goto q
G:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	x = o
	goto p
u:
	R = i + 5883
	goto v
w:
	S = 0
	goto x
a:
	aw = m.G1
	Fn2648(m, aw+70576, 1542, aw+2613)
	a = m.M
	k = 0
	goto D
y:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto O
	}
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ab, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ac = Fn2664(m, B)
	a = m.M
	if ac == 0 {
		goto a
	}
	d = ac
	goto m
z:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	c = D
	e = C
	ah = b + 32
	ai = 1
	goto A
B:
	if c == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[85])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[86])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[87])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[85])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[85]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[86]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[88]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[85]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[86])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[86]))) = aF + 1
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
func Fn3003(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[89])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[90])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[91])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[89]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[90]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[89]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[90])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[90])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[90]))) = aF + 1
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
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[93])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[94])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[95])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[93]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[94]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[96]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[93]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[94])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[94])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[94]))) = aF + 1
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
func Fn3154(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, aF, u, v, c, w, x, aG, y, z, d, A, B, aH int32
	var C, D, e, E, F, aI, G, H, f, I, J, aJ, K, L, g, N int32
	var O, aK, P, Q, h, R, S, aL, T, U, i, V, W, aM, X, Y int32
	var j, Z, aa, aN, ab, ac, k, ad, ae, aO, af, ag, l, ah, ai, aP int32
	var aj, ak, n, al, am, aQ, an, ao, o, ap, aq, aR, ar, as, p, at int32
	var au, aS, av, aw, q, ax, ay, aT, az, aA, r, aB, aC, aU, aD, aE int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		aF = m.G5
		*(*int32)(unsafe.Add(a, uint32(aF))) = t + 1
	}
	if b == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		aG = m.G5
		*(*int32)(unsafe.Add(a, uint32(aG))) = x + 1
	}
	if c == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		aH = m.G5
		*(*int32)(unsafe.Add(a, uint32(aH))) = B + 1
	}
	if d == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		aI = m.G5
		*(*int32)(unsafe.Add(a, uint32(aI))) = F + 1
	}
	if e == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		aJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(aJ))) = J + 1
	}
	if f == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		aK = m.G5
		*(*int32)(unsafe.Add(a, uint32(aK))) = O + 1
	}
	if g == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
	} else {
		aL = m.G5
		*(*int32)(unsafe.Add(a, uint32(aL))) = S + 1
	}
	if h == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = U
			if U != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
	} else {
		aM = m.G5
		*(*int32)(unsafe.Add(a, uint32(aM))) = W + 1
	}
	if i == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = Y
			if Y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
	} else {
		aN = m.G5
		*(*int32)(unsafe.Add(a, uint32(aN))) = aa + 1
	}
	if j == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ac
			if ac != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
	} else {
		aO = m.G5
		*(*int32)(unsafe.Add(a, uint32(aO))) = ae + 1
	}
	if k == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ag
			if ag != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
	} else {
		aP = m.G5
		*(*int32)(unsafe.Add(a, uint32(aP))) = ai + 1
	}
	if l == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ak
			if ak != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
	} else {
		aQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(aQ))) = am + 1
	}
	if n == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ao
			if ao != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
	} else {
		aR = m.G5
		*(*int32)(unsafe.Add(a, uint32(aR))) = aq + 1
	}
	if o == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = as
			if as != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
	} else {
		aS = m.G5
		*(*int32)(unsafe.Add(a, uint32(aS))) = au + 1
	}
	if p == 0 {
	} else {
		av = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aw
			if aw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
	} else {
		aT = m.G5
		*(*int32)(unsafe.Add(a, uint32(aT))) = ay + 1
	}
	if q == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aA
			if aA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
	} else {
		aU = m.G5
		*(*int32)(unsafe.Add(a, uint32(aU))) = aC + 1
	}
	if r == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aD {
		} else {
			aE = aD + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aE
			if aE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, E, l, F, s, G, t, H, u, I, ap, aq, v, J int32
	var w, K, x, L, n, ar, as, at, au, av, N, O, y, z, aw, A int32
	var B, d, e, ax, ay, az, aA, P, c, Q, g, h, aB, R, aC, S int32
	var aD, aE, f, C, aF, aG, T, U, V, W, X, Y, Z, aa, i, ab int32
	var ac, ad, ae, af, ag, j, o, aH, aI, aJ, p, ah, ai, q, aj, ak int32
	var r, al, am, an, k int32
	var aK, aL, aM int64
	_, _ = at, aJ
	D = 0
	ao = m.G0
	b = ao - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	E = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	if l3 == D {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 59456
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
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
	an = m.G1
	Fn3858(m, an+59443, 128, an+2595)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 59456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+104287, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + z
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[99])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if S == 0 {
		goto x
	}
	aD = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = aD
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	C = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aM
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aG, b+80, int32(-2147483641), int32(0))
	a = m.M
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if T == 0 {
		goto f
	}
	i = T
A:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	N = 3
	O = l2 & N
	if O == N {
		B = l2
		goto B
	}
	y = b + 64 + l2<<2
	z = 0
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		goto v
	}
	A = z + 1
	if O^A != 3 {
		y = y + 4
		z = A
		goto C
	}
	B = l2 + A
B:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + B<<2
	e = B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == 0 {
		j = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto E
	}
	j = e + 1
	goto a
q:
	au = m.G1
	av = Fn3913(m, l3, F, b+80, b+64, l2, l, au+59456)
	a = m.M
	if av < 0 {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.G1
	aq = Fn3913(m, l3, F, b+80, b+64, l2, l, ap+59456)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
E:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		goto u
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto D
	}
	goto e
x:
	aE = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = aE
	goto y
f:
	aa = m.G1
	Fn3858(m, aa+59443, 129, aa+2595)
	a = m.M
	i = 0
	goto A
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn3958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ao, b, D, l, E, s, F, t, G, u, H, ap, aq, v, I int32
	var w, J, x, K, n, ar, as, at, au, av, L, N, y, z, aw, A int32
	var B, d, e, ax, ay, az, aA, O, c, P, g, h, aB, Q, aC, R int32
	var aD, aE, f, S, aF, T, U, V, W, X, Y, Z, aa, i, ab, ac int32
	var ad, ae, af, ag, j, o, aG, aH, aI, p, ah, ai, q, aj, ak, r int32
	var al, am, an, k int32
	var aJ, aK, aL int64
	_, _ = at, aI
	C = 0
	ao = m.G0
	b = ao - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	D = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	if l3 == C {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 5789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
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
	an = m.G1
	Fn3858(m, an+5776, 131, an+2595)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 5789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+104287, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + z
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[103])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto x
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	f = aD
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	S = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aL
	aF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aF, b+80, int32(-2147483642), int32(0))
	a = m.M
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if T == 0 {
		goto f
	}
	i = T
A:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto B
	}
	y = b + 64 + l2<<2
	z = 0
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		goto v
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto C
	}
	B = l2 + A
B:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + B<<2
	e = B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == 0 {
		j = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto E
	}
	j = e + 1
	goto a
q:
	au = m.G1
	av = Fn3913(m, l3, E, b+80, b+64, l2, l, au+5789)
	a = m.M
	if av < 0 {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.G1
	aq = Fn3913(m, l3, E, b+80, b+64, l2, l, ap+5789)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
E:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		goto u
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto D
	}
	goto e
x:
	aE = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	f = aE
	goto y
f:
	aa = m.G1
	Fn3858(m, aa+5776, 132, aa+2595)
	a = m.M
	i = 0
	goto A
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn3962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, E, l, F, s, G, t, H, u, I, ap, aq, v, J int32
	var w, K, x, L, n, ar, as, at, au, av, N, O, y, z, aw, A int32
	var B, d, e, ax, ay, az, aA, P, c, Q, g, h, aB, R, aC, S int32
	var aD, aE, f, C, aF, aG, aH, T, U, V, W, X, Y, Z, aa, i int32
	var ab, ac, ad, ae, af, ag, j, o, aI, aJ, aK, p, ah, ai, q, aj int32
	var ak, r, al, am, an, k int32
	var aL, aM int64
	_, _ = at, aK
	D = 0
	ao = m.G0
	b = ao - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	E = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	if l3 == D {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 49504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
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
	an = m.G1
	Fn3858(m, an+49491, 153, an+2595)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 49504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104287, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + z
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[105])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if S == 0 {
		goto x
	}
	aD = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = aD
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	C = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aH, b+80, int32(-2147483642), int32(0))
	a = m.M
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
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if T == 0 {
		goto f
	}
	i = T
A:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	N = 3
	O = l2 & N
	if O == N {
		B = l2
		goto B
	}
	y = b + 64 + l2<<2
	z = 0
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		goto v
	}
	A = z + 1
	if O^A != 3 {
		y = y + 4
		z = A
		goto C
	}
	B = l2 + A
B:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + B<<2
	e = B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == 0 {
		j = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto E
	}
	j = e + 1
	goto a
q:
	au = m.G1
	av = Fn3913(m, l3, F, b+80, b+64, l2, l, au+49504)
	a = m.M
	if av < 0 {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.G1
	aq = Fn3913(m, l3, F, b+80, b+64, l2, l, ap+49504)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
E:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		goto u
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto D
	}
	goto e
x:
	aE = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = aE
	goto y
f:
	aa = m.G1
	Fn3858(m, aa+49491, 154, aa+2595)
	a = m.M
	i = 0
	goto A
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, as, b, at, v, w, E, au, F, av, i, n, aw, ax, ay, o int32
	var G, c, H, az, x, aA, j, I, p, aB, aC, aD, J, K, L, aE int32
	var aF, aG, N, f, aH, O, aI, P, aJ, aK, h, q, Q, R, r, S int32
	var T, U, aL, aM, V, W, X, Y, aN, y, aO, k, Z, aa, aP, aQ int32
	var aR, ab, g, aS, ac, aT, ad, aU, aV, e, s, ae, af, aW, aX, ag int32
	var ah, z, ai, aj, ak, al, am, an, A, aY, d, ao, B, C, t, u int32
	var ap, aq, ar, l int32
	var aZ int64
	_, _ = ay, aD
	D = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	at = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == D {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 44726
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+104287, b)
	a = m.M
b:
	ar = m.G1
	Fn4346(m, ar+44719, 280, ar+2225)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		l = t
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto c
k:
	if C == 0 {
		l = B
		goto c
	}
	t = B
	u = C
	goto j
a:
	ao = m.G1
	Fn4346(m, ao+44719, 281, ao+2225)
	a = m.M
	B = 0
	C = d
	goto k
d:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[111])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto s
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	h = aJ
t:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto u
	}
	if 1073741823 < q {
		goto l
	}
	Q = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	R = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if R == -1 {
		goto v
	}
	if 1073741823 < r {
		goto m
	}
	S = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if R == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
x:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), U)
	a = m.M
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
	if V == 0 {
		d = c
		goto a
	}
	t = V
	u = c
	goto j
y:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, L, aF)
	a = m.M
	if aG == 0 {
		d = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	N = Fn4370(m, x)
	a = m.M
	if N == 0 {
		d = c
		goto a
	}
	f = N
	goto d
A:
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
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[110])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, az, x, aA)
	a = m.M
	if j == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	f = j
	goto d
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto e
i:
	au = m.G1
	F = 0
	av = Fn4490(m, l3, l1+l2<<2, b+56, b+52, l2, v, au+44726, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < F {
		goto A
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 44726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b+32)
	a = m.M
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
s:
	aK = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	h = aK
	goto t
f:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = aY
	goto a
D:
	if 1073741823 < s {
		d = c
		goto a
	}
	an = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		d = c
		goto a
	}
	A = g
	goto f
v:
	if 1073741823 < r {
		d = c
		goto a
	}
	am = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am == 0 {
		A = h
		goto f
	}
	d = c
	goto a
u:
	if 1073741823 < q {
		d = c
		goto a
	}
	al = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al == 0 {
		A = f
		goto f
	}
	d = c
	goto a
w:
	Y = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if k == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		g = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	g = k
o:
	aS = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[113])))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ad == 0 {
		goto F
	}
	aU = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	e = aU
G:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto D
	}
	if 1073741823 < s {
		goto p
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ag = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto g
	}
	z = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		aj = z
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai
I:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if ag == 0 {
		d = c
		goto a
	}
	B = ag
	C = c
	goto k
E:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto J
	}
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, aa, aQ)
	a = m.M
	if aR == 0 {
		d = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ab = Fn4370(m, y)
	a = m.M
	if ab == 0 {
		d = c
		goto a
	}
	g = ab
	goto o
F:
	aV = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	e = aV
	goto G
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, ar, b, as, y, z, J, A, at, au, g, o, av, aw, ax, p int32
	var K, i, L, ay, N, az, O, aA, q, aB, aC, aD, P, Q, aE, e int32
	var R, S, T, aF, U, aG, V, aH, aI, c, W, X, B, aJ, Y, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, j, d, aV, f, r, Z int32
	var s, aa, aW, aX, aY, aZ, a0, a1, a2, a3, C, a4, a5, ab, ac, ad int32
	var ae, a6, D, a7, a8, E, af, ag, a9, F, ah, G, k, ai, aj, H int32
	var ak, t, l, u, ba, al, v, w, am, an, h, x, ao, ap, aq, n int32
	var bb int64
	_, _ = ax, aD
	I = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	as = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == I {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+104287, b)
	a = m.M
b:
	aq = m.G1
	Fn5898(m, aq+86129, 238, aq+1745)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
j:
	R = 239
	S = 0
	if e != 0 {
		goto t
	}
	T = 0
	t = T
	l = T
	u = R
d:
	Fn5873(m, t)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5873(m, ba)
	a = m.M
	al = m.G1
	Fn5898(m, al+86129, u, al+1745)
	a = m.M
	if l == 0 {
		h = S
		goto e
	}
	v = l
	w = S
u:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		h = w
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		h = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		n = h
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		n = h
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = h
	goto c
v:
	aE = m.Env.PyObject_GetAttr(m, i, N)
	a = m.M
	e = aE
	goto j
w:
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if O == L {
		goto v
	}
	aA = m.T0[O].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	e = aA
	goto j
h:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto f
i:
	A = 0
	at = m.G1
	au = Fn6017(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, at+87816, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < A {
		goto w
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+104287, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto i
t:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[117])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto z
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	c = aH
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	if c != 0 {
		goto B
	}
	t = e
	l = 0
	u = R
	goto d
z:
	aI = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	c = aI
	goto A
B:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G27
	if B != aJ {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = c
E:
	aV = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[119])))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
G:
	G = f
	k = d
l:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	H = G
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	v = c
	w = H
	goto u
o:
	t = 0
	l = c
	u = ak
	goto d
g:
	ak = 240
	goto o
C:
	aK = m.G28
	if B != aK {
		goto H
	}
	aL = m.G28
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = aN
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	if j == 0 {
		goto g
	}
	d = j
	goto E
H:
	aO = m.G29
	if B == aO {
		aP = m.G29
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		j = aR
		goto p
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	j = aU
	goto p
F:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s != 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa <= 1073741823 {
		goto J
	}
	H = d
	goto n
I:
	if r <= s^2147483647 {
		goto K
	}
	aX = m.G1
	aY = m.G30
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+11644)
	a = m.M
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = d
	k = aW
	goto l
K:
	if d == f {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 != 1 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a1 != -1 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G27
	if a2 != a3 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C&3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = m.G27
	if a4 != a5 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ac = 2
	ad = 7
	if uint32(int32(uint32(C)>>(uint(ac)%32))&ad) < uint32(int32(uint32(ab)>>(uint(ac)%32))&ad) {
		goto a
	}
	if C&64 == 0 {
		goto L
	}
	if ab&64 == 0 {
		goto a
	}
L:
	ae = 240
	a6 = m.Env.PyUnicode_Resize(m, b+64, s+r)
	a = m.M
	if a6 != 0 {
		ak = ae
		goto o
	}
	D = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a8 = m.Env.PyUnicode_CopyCharacters(m, a7, r, f, D, s)
	a = m.M
	if a8 < D {
		t = D
		l = c
		u = ae
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af <= 1073741823 {
		goto M
	}
	H = E
	goto n
q:
	if F == 0 {
		goto g
	}
	G = F
	k = ah
	goto l
a:
	a9 = m.Env.PyUnicode_Concat(m, d, f)
	a = m.M
	F = a9
	ah = d
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = ag
	ah = ag
	goto q
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, az, b, g, aA, aB, A, aC, aD, aE, B, aF, s, aG, o, C int32
	var D, aH, aI, aJ, E, h, aK, F, aL, G, aM, aN, d, H, I, aO int32
	var J, t, aP, K, aQ, aR, e, aS, aT, u, v, L, N, O, P, i int32
	var f, Q, R, aU, aV, aW, j, S, T, U, V, W, X, Y, Z, aa int32
	var ab, w, ac, ad, l, ae, aX, aY, aZ, a0, a1, p, af, ag, ah, ai int32
	var aj, ak, x, al, am, an, ao, a2, q, ap, aq, ar, as, n, k, at int32
	var au, r, y, av, aw, c, a3, ax, a4, ay int32
	z = 0
	az = m.G0
	b = az - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aA {
	case 0:
		goto t
	case 1:
		goto u
	default:
		ay = z
	}
v:
	m.G0 = b + 32
	return ay
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = a4
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6930(m, l0)
	a = m.M
	goto h
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a3 == 0 {
		goto c
	}
	ax = m.G1
	Fn7034(m)
	a = m.M
	Fn6920(m, ax+55330, c, ax+1271)
	a = m.M
	goto c
i:
	y = 148
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		c = y
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = y
	goto a
b:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if n != 0 {
		r = n
		goto i
	}
	c = 148
	goto a
w:
	if f == 0 {
		n = i
		k = e
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		n = i
		k = e
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		n = i
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = i
	k = e
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
d:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		goto c
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ao + 1
	goto c
f:
	aK = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if G == 0 {
		goto y
	}
	aM = m.T0[G].(func(*base.Module, int32, int32) int32)(m, h, F)
	a = m.M
	d = aM
z:
	if d != 0 {
		goto A
	}
	n = 0
	k = h
	goto b
u:
	if l2 != 0 {
		goto d
	}
	c = 149
	goto a
t:
	aB = m.G5
	if l2 == aB {
		goto B
	}
	A = 147
	if l2 == 0 {
		c = A
		goto a
	}
	aC = m.G1
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+57674)
	a = m.M
	c = A
	goto a
B:
	B = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aF, s, aG)
	a = m.M
	if o == 0 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
	h = o
	goto f
C:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto k
	}
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, D, aI)
	a = m.M
	if aJ != 0 {
		goto D
	}
	c = 148
	goto a
k:
	E = Fn6962(m, s)
	a = m.M
	if E != 0 {
		h = E
		goto f
	}
	c = 148
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
y:
	aN = m.Env.PyObject_GetAttr(m, h, F)
	a = m.M
	d = aN
	goto z
A:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aO = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[123])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if K == 0 {
		goto E
	}
	aQ = m.T0[K].(func(*base.Module, int32, int32) int32)(m, t, J)
	a = m.M
	e = aQ
F:
	if e == 0 {
		r = d
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G21
	if aS == aT {
		goto G
	}
	i = d
	f = 0
	Q = b | 4
	R = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	aW = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[124])))
	if j == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
I:
	T = m.Env.PyObject_Vectorcall(m, i, Q, R, j)
	a = m.M
	if f == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if T != 0 {
		goto J
	}
	c = 148
	goto a
E:
	aR = m.Env.PyObject_GetAttr(m, t, J)
	a = m.M
	e = aR
	goto F
G:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
K:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	i = u
	f = v
	Q = b
	R = 2
	goto H
J:
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	p = m.Env.PyObject_VectorcallMethod(m, a1, b, int32(-2147483644), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ah = 149
	if p == 0 {
		c = ah
		goto a
	}
	ai = Fn7032(m, l0, p, b+28)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if ai == 1 {
		goto x
	}
	if ai != 0 {
		c = ah
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
}
func Fn8813(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, g, I, J, K, L, N, O, P, Q, R, S, T int32
	var s, d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, t, n int32
	var ag, ah, ai, aj, ak, al, u, k, am, an, ao, ap, aq, ar, as, at int32
	var v, h, au, av, aw, ax, ay, az, aA, aB, aC, aD, w, e, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, x, l, aQ, aR, aS, aT int32
	var aU, aV, aW, y, j, aX, aY, aZ, a0, a1, a2, a3, a4, a5, z, i int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, A, f, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, B, C, D, p, E, q, F, G, o int32
	var br int64
	H = m.G0
	b = H - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	s = Fn8829(m, b+44, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	t = Fn8829(m, b+40, b+48, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))) = t
	if t == 0 {
		goto a
	}
	n = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	u = Fn8829(m, b+36, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	v = Fn8829(m, b+32, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	w = Fn8829(m, b+28, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	x = Fn8829(m, b+24, b+48, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	y = Fn8829(m, b+20, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	z = Fn8829(m, b+16, b+48, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	br = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = br
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	A = Fn8829(m, b+12, b+48, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	B = Fn8829(m, b+8, b+48, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 80
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn10272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, u, e, g, v, w, x, y, h, z, i, A, B, b, C int32
	var j, D, k, E, F, G, H, l, I, J, K, n, o, c, p, q int32
	var r, s, f int32
	var L float64
	_ = x
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if e != 0 {
		goto c
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 47858
	v = m.G13
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, g+57119, d)
	a = m.M
d:
	r = 0
e:
	Fn10064(m, r)
	a = m.M
	s = m.G1
	Fn10080(m, s+73150, 770, s+2360)
	a = m.M
	f = 0
a:
	m.G0 = d + 16
	return f
c:
	y = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if i == 0 {
		goto f
	}
	A = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = A
g:
	if b == 0 {
		goto d
	}
	C = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	D = m.G10
	if b == j {
		c = D
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = m.G28
	if k != E {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	G = m.G9
	H = m.G10
	if F&1 != 0 {
		goto i
	}
	l = G
j:
	c = l
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		f = c
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	goto a
f:
	B = m.Env.PyObject_GetAttr(m, e, h)
	a = m.M
	b = B
	goto g
h:
	I = m.G29
	if k != I {
		goto k
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	J = m.G10
	K = m.G9
	if base.F64_ne(L, float64(0)) != 0 {
		goto l
	}
	n = J
m:
	c = n
	goto b
i:
	l = H
	goto j
k:
	o = m.Env.PyObject_RichCompare(m, b, j, int32(3))
	a = m.M
	if o == 0 {
		r = b
		goto e
	}
	c = o
	goto b
l:
	n = K
	goto m
}
func Fn10332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aw, b, ax, t, u, A, v, ay, az, i, p, aA, aB, aC, q int32
	var B, c, aD, C, aE, D, aF, r, aG, aH, aI, E, F, aJ, d, l int32
	var G, H, aK, aL, f, I, w, J, K, L, aM, aN, aO, aP, N, O int32
	var P, Q, aQ, R, aR, S, aS, aT, e, T, U, aU, aV, g, V, x int32
	var W, X, Y, aW, aX, aY, aZ, Z, aa, ab, ac, ad, ae, af, ag, a0 int32
	var a1, ah, a2, a3, n, ai, aj, ak, s, al, am, an, h, ao, ap, aq int32
	var ar, as, y, j, k, at, au, av, o int32
	var a4 int64
	_, _ = aC, aI
	z = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ax = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == z {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 48892
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+104287, b)
	a = m.M
b:
	av = m.G1
	Fn10080(m, av+48843, 1589, av+2360)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	l = 1590
	if d == 0 {
		h = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
t:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	w = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		K = w
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto d
	}
	K = J
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if f == 0 {
		h = l
		goto a
	}
	aM = m.G9
	if f == aM {
		goto k
	}
	aN = m.G10
	if f == aN {
		goto k
	}
	aO = m.G5
	if f != aO {
		goto v
	}
k:
	aP = m.G9
	O = base.B2i32(f == aP)
w:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if O != 0 {
		goto m
	}
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[206])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto x
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aS
y:
	if e == 0 {
		h = l
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
z:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto e
	}
	x = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		X = x
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto e
	}
	X = W
A:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if g == 0 {
		h = l
		goto a
	}
	aW = m.G9
	if g == aW {
		goto n
	}
	aX = m.G10
	if g == aX {
		goto n
	}
	aY = m.G5
	if g != aY {
		goto B
	}
n:
	aZ = m.G9
	aa = base.B2i32(g == aZ)
C:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if aa == 0 {
		goto m
	}
	ad = m.G9
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = c
		k = ad
		goto f
	}
	af = m.G9
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = c
	k = af
f:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		o = k
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		o = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	goto c
D:
	aJ = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aJ
	goto j
E:
	if i == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	aD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[204])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if D == 0 {
		goto D
	}
	aF = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = aF
	goto j
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
i:
	v = 0
	ay = m.G1
	az = Fn10172(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ay+48892, v)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < v {
		goto E
	}
	if l2 != 0 {
		c = i
		goto g
	}
	if i != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 48892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+104287, b+32)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10080(m, ar+48843, aq, ar+2360)
	a = m.M
	y = 0
	if as == y {
		o = y
		goto c
	}
	j = as
	k = y
	goto f
a:
	ao = m.G1
	Fn10080(m, ao+48843, h, ao+2360)
	a = m.M
	j = c
	k = 0
	goto f
q:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		h = l
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	an = 1590
	if am == 0 {
		ap = s
		aq = an
		goto p
	}
	h = an
	goto a
v:
	N = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if N < 0 {
		s = f
		goto q
	}
	O = N
	goto w
m:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ah = 1592
	a2 = m.G6
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	n = Fn10092(m, a3, b+60, -2147483647)
	a = m.M
	if n == ag {
		h = ah
		goto a
	}
	Fn10206(m, n, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		h = ah
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	ak = 1592
	if aj != 0 {
		h = ak
		goto a
	}
	ap = n
	aq = ak
	goto p
x:
	aT = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aT
	goto y
B:
	Z = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if Z < 0 {
		s = g
		goto q
	}
	aa = Z
	goto C
}
func Fn11222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, c, aJ, x, C, aK, aL, j, aM, d, D, E, F, k, y, g int32
	var e, G, H, aN, aO, I, aP, aQ, aR, aS, J, K, L, aT, z, aU int32
	var n, N, O, aV, aW, aX, P, f, Q, R, o, aY, aZ, a0, a1, p int32
	var a2, a3, A, B, S, T, U, V, q, l, W, X, a4, a5, b, Y int32
	var Z, aa, ab, ac, ad, ae, af, a6, a7, a8, a9, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, t, as, at, h, u, v, w, i, au int32
	var av, aw, ax, ay, az, aA, aB, r, s, aC, aD, aE, aF, aG, aH int32
	_ = aS
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[209])))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		j = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[209])))
	j = aL
w:
	aM = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[210])))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
x:
	E = 16
	F = 0
	k = F
	y = E
	g = F
y:
	e = *(*int32)(unsafe.Add(a, uint32(d+y)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = m.G27
	if H == aN {
		goto k
	}
	aO = m.G5
	if e == aO {
		goto k
	}
	I = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 22063
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, I+21685, c)
	a = m.M
	h = 0
	u = k
	v = g
	w = 579
	i = e
b:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if i == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	if h == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	aA = m.G1
	Fn11017(m, aA+62737, w, aA+2551)
	a = m.M
	aB = 0
	r = u
	s = v
A:
	if j == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if s == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	m.G0 = c + 48
	return aB
m:
	at = 0
	h = at
	u = e
	v = g
	w = as
	i = at
	goto b
n:
	as = 580
	goto m
a:
	aB = t
	r = e
	s = b
	goto A
o:
	t = b
	goto a
B:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		t = ap
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	goto a
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = b
	goto a
k:
	if k == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	L = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[211])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[212])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aT, z, aU)
	a = m.M
	if n == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		f = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	f = n
r:
	Q = 580
	R = 0
	o = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	p = Fn11011(m, o+850064, R, aY, aZ, a0, a1)
	a = m.M
	if p != 0 {
		goto E
	}
	h = f
	u = e
	v = g
	w = Q
	i = R
	goto b
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, O, aW)
	a = m.M
	if aX == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn11023(m, z)
	a = m.M
	if P == 0 {
		goto n
	}
	f = P
	goto r
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = m.G21
	if a2 == a3 {
		goto G
	}
	q = f
	l = 0
	W = -2147483644
	X = c + E | 4
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	b = Fn11007(m, q, X, W)
	a = m.M
	if l == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if b == 0 {
		as = Q
		goto m
	}
	if g == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	a6 = m.G9
	if b == a6 {
		goto u
	}
	a7 = m.G10
	if b == a7 {
		goto u
	}
	a8 = m.G5
	if b != a8 {
		goto I
	}
u:
	a9 = m.G9
	ai = base.B2i32(b == a9)
J:
	if ai != 0 {
		goto q
	}
	aj = y + 4
	if aj == 28 {
		goto B
	}
	k = e
	y = aj
	g = b
	goto y
G:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
K:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
L:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto v
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = A
	l = B
	W = 5
	X = c + 16
	goto H
I:
	ag = 0
	ah = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if ag <= ah {
		ai = ah
		goto J
	}
	h = ag
	u = e
	v = b
	w = 581
	i = 0
	goto b
	goto q
}
func Fn11898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ap, b, aq, t, u, z, ar, as, h, o, at, au, av, p, A int32
	var c, aw, B, ax, C, ay, q, az, aA, aB, D, E, aC, j, F, G int32
	var aD, H, I, aE, aF, f, J, K, n, aG, L, aH, N, aI, aJ, d int32
	var O, v, aK, aL, k, P, w, Q, R, S, r, T, U, V, W, aM int32
	var X, aN, Y, aO, aP, e, Z, aa, ab, aQ, aR, ac, ad, x, ae, af int32
	var ag, l, ah, ai, aj, ak, g, al, i, am, an, ao, s int32
	var aS int64
	_, _ = av, aB
	y = 0
	ap = m.G0
	b = ap - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aq = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 46292
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+104287, b)
	a = m.M
b:
	ao = m.G1
	Fn11626(m, ao+46209, 776, ao+2932)
	a = m.M
	s = 0
e:
	m.G0 = b + 64
	return s
j:
	if j != 0 {
		goto r
	}
	g = 777
a:
	al = m.G1
	Fn11626(m, al+46209, g, al+2932)
	a = m.M
	i = 0
c:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		s = i
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = i
	goto e
s:
	aC = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	j = aC
	goto j
t:
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	aw = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[218])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if C == 0 {
		goto s
	}
	ay = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	j = ay
	goto j
h:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	c = p
	goto d
i:
	ar = m.G1
	as = Fn11780(m, l3, l1+l2<<2, b+56, b+52, l2, t, ar+46292)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as < 0 {
		goto t
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 46292
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+104287, b+32)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
r:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aD = m.G5
	if j != aD {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
w:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	n = 778
	if f == 0 {
		g = n
		goto a
	}
	aG = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[218])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if N == 0 {
		goto x
	}
	aI = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aI
y:
	if d != 0 {
		goto z
	}
	l = 0
m:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if l == 0 {
		g = n
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		g = n
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		g = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	goto a
v:
	aM = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[218])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if Y == 0 {
		goto A
	}
	aO = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	e = aO
B:
	Z = 779
	if e == 0 {
		g = Z
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
C:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ac = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto f
	}
	x = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		af = x
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto f
	}
	af = ae
D:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ac != 0 {
		i = ac
		goto c
	}
	g = Z
	goto a
x:
	aJ = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aJ
	goto y
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
E:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), v)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		R = w
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
F:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if k == 0 {
		l = v
		goto m
	}
	r = Fn11827(m, f, k, 0)
	a = m.M
	if r == 0 {
		l = k
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		i = r
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		i = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = r
	goto c
A:
	aP = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	e = aP
	goto B
}
func Fn12136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, u, v, C, w, aq, ar, f, n, as, at, au, o int32
	var D, e, g, av, aw, ax, p, ay, az, aA, E, F, G, H, I, q int32
	var x, aB, aC, aD, J, K, aE, aF, d, L, N, O, P, aG, aH, j int32
	var Q, y, R, S, T, U, aI, aJ, c, V, W, aK, aL, aM, X, Y int32
	var Z, z, aa, A, ab, h, r, s, ac, ad, ae, af, ag, ah, k, ai int32
	var aj, ak, al, i, t, am, an, l int32
	var aN int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == B {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 5767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+104287, b)
	a = m.M
a:
	ak = m.G1
	Fn12032(m, ak+5681, 118, ak+2742)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		l = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		l = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = i
	goto c
e:
	al = m.G1
	Fn12032(m, al+5681, 119, al+2742)
	a = m.M
	i = 0
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 68
	I = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
	if x != aB {
		goto v
	}
	J = 24
w:
	K = *(*int32)(unsafe.Add(a, uint32(q+J)))
	if K == 0 {
		goto k
	}
	aE = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, H, -2147483646, 0)
	a = m.M
	d = aE
x:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if d == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
y:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	y = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		S = y
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto f
	}
	S = R
z:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G32
	if aK != aL {
		goto n
	}
	aM = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if aM == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		h = c
		goto C
	}
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aa = c
	A = Y
D:
	if 1073741823 < A {
		goto o
	}
	ab = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	h = aa
C:
	r = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto E
	}
	if 1073741823 < s {
		k = r
		goto g
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = r
g:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		i = k
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		i = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = k
	goto d
F:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto t
	}
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+43478)
	a = m.M
	goto e
i:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto h
j:
	w = 0
	aq = m.G1
	ar = Fn12116(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, aq+5767, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < w {
		goto F
	}
	if l2 != 0 {
		e = f
		goto h
	}
	if f != 0 {
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 5767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+104287, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
k:
	aF = m.Env.PyObject_VectorcallDict(m, q, H, int32(-2147483646), int32(0))
	a = m.M
	d = aF
	goto x
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aC&8 == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	J = aD
	goto w
p:
	k = 0
	goto g
B:
	ah = m.G1
	Fn12032(m, ah+5681, 120, ah+2742)
	a = m.M
	goto p
b:
	ag = m.G1
	Fn12032(m, ag+5681, 120, ag+2742)
	a = m.M
	goto p
q:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto b
E:
	if 1073741823 < s {
		goto b
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto b
	}
	af = h
	goto q
I:
	if 1073741823 < z {
		goto b
	}
	ad = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		af = c
		goto q
	}
	goto b
n:
	Z = m.Env.PySequence_List(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		goto I
	}
	aa = Z
	A = z
	goto D
}
func Fn12177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, F, aq, n, G, v, H, w, I, x, ar, as, y, J, z int32
	var K, o, at, au, av, A, aw, ax, L, B, C, N, ay, O, P, D int32
	var f, g, az, aA, aB, aC, Q, d, c, R, E, aD, S, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, p, T, e, aP, aQ, h, i, U int32
	var V, W, X, Y, Z, aR, aS, aa, ab, ac, ad, ae, af, j, q, ag int32
	var ah, r, ai, aj, k, s, aT, aU, aV, t, ak, al, u, am, an, ao int32
	var l int32
	var aW int64
	_, _ = av, aV
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aW = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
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
	G = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68950
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ao = m.G1
	Fn12032(m, ao+68931, 430, ao+2742)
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
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 68950
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+104287, b+32)
	a = m.M
	goto b
u:
	k = f + 2
	goto a
v:
	k = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
w:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G27
	if E != aD {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		e = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
	e = d
k:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[228])))
	h = m.Env.PyUnicode_Concat(m, aQ, e)
	a = m.M
	if h != 0 {
		goto y
	}
	i = e
z:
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
	if i == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	af = m.G1
	Fn12032(m, af+68931, 431, af+2742)
	a = m.M
	j = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = j
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		l = j
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto d
m:
	L = (2 - l2) & 3
	if L == 0 {
		D = l2
		goto B
	}
	B = l2
	C = b + 72 + l2<<2
	N = L
C:
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if ay == 0 {
		k = B
		goto a
	}
	O = B + 1
	P = N + -1
	if P != 0 {
		B = O
		C = C + 4
		N = P
		goto C
	}
	D = O
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = D
	g = b + 72 + D<<2
D:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		k = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA != 0 {
		goto E
	}
	k = f + 1
	goto a
r:
	A = 0
	aw = m.G1
	ax = Fn12116(m, l3, G, b+56, A, b+72, l2, n, aw+68950, A)
	a = m.M
	if ax < A {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ar = m.G1
	as = Fn12116(m, l3, G, b+56, x, b+72, l2, n, ar+68950, x)
	a = m.M
	if as < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto j
E:
	aB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aB == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aC == 0 {
		goto v
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto D
	}
	goto e
y:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if aa != 0 {
		j = aa
		goto A
	}
	goto f
x:
	aE = m.G28
	if E != aE {
		goto J
	}
	aF = m.G28
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+44))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	p = aH
q:
	T = 0
	if p == T {
		i = T
		goto z
	}
	e = p
	goto k
J:
	aI = m.G29
	if E == aI {
		aJ = m.G29
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
		aL = m.T0[aK].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		p = aL
		goto q
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[230])))
	aO = m.Env.PyObject_Format(m, d, aN)
	a = m.M
	p = aO
	goto q
}
func Fn12358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, A, am, o, B, t, C, u, D, an, ao, v, E, w, F int32
	var p, ap, aq, ar, as, at, G, x, y, H, au, I, J, z, d, e int32
	var av, aw, ax, ay, K, g, c, f, az, aA, h, L, N, aB, aC, i int32
	var O, P, Q, R, j, S, T, U, V, aD, aE, W, X, Y, Z, aa int32
	var ab, k, ac, ad, ae, af, l, q, aF, aG, aH, r, ag, ah, s, ai int32
	var aj, ak, n int32
	var aI int64
	_, _ = ar, aH
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aI = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto i
	}
	B = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 51804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	ap = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+104287, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn12266(m, ak+51774, 26, ak+2566)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 51804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+104287, b+32)
	a = m.M
	goto c
v:
	l = d + 2
	goto a
w:
	l = d + 3
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 2
	if 1073741821 < f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 3
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if h == 0 {
		j = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i != 0 {
		goto y
	}
	j = 0
x:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
b:
	ab = m.G1
	Fn12266(m, ab+51774, 30, ab+2566)
	a = m.M
	k = 0
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if g == 0 {
		n = k
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		n = k
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = k
	goto e
p:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
B:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		l = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto B
	}
	z = I
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = z
	e = b + 72 + z<<2
C:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av == 0 {
		l = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aw != 0 {
		goto D
	}
	l = d + 1
	goto a
s:
	as = m.G1
	at = Fn12352(m, l3, B, b+56, b+72, l2, o, as+51804)
	a = m.M
	if at < 0 {
		goto c
	}
	goto p
i:
	if l2 != 2 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	an = m.G1
	ao = Fn12352(m, l3, B, b+56, b+72, l2, o, an+51804)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
D:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ax == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ay == 0 {
		goto w
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto C
	}
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if W != 0 {
		k = W
		goto z
	}
	goto b
	goto b
}
