//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p113"
	"unsafe"
)

func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 58190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+124823, b)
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
	Fn389(m, au+58142, 4255, au+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 58190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30796
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+124823, b+32)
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
	i = Fn400(m, aR, b+60, -2147483647)
	a = m.M
	if i == W {
		d = X
		goto a
	}
	Y = 0
	Fn402(m, i, Y, Y)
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
	Fn389(m, al+58142, d, al+2451)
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
	aD = Fn526(m, l3, F, b+56, z, b+72, l2, n, aC+58190, z)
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
	ay = Fn526(m, l3, F, b+56, w, b+72, l2, n, ax+58190, w)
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
	T = Fn411(m, D)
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
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 58129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+124823, b)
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
	Fn389(m, au+58078, 4569, au+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 58129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30796
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+124823, b+32)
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
	i = Fn400(m, aR, b+60, -2147483647)
	a = m.M
	if i == W {
		d = X
		goto a
	}
	Y = 0
	Fn402(m, i, Y, Y)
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
	Fn389(m, al+58078, d, al+2451)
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
	aD = Fn526(m, l3, F, b+56, z, b+72, l2, n, aC+58129, z)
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
	ay = Fn526(m, l3, F, b+56, w, b+72, l2, n, ax+58129, w)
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
	T = Fn411(m, D)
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
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ax, b, ay, A, B, L, C, az, aA, h, r, aB, aC, aD, s int32
	var N, c, aE, O, aF, P, aG, t, aH, aI, aJ, Q, R, aK, i, j int32
	var aL, u, aM, aN, aO, S, d, T, U, aP, V, aQ, W, aR, aS, k int32
	var X, aT, v, aU, aV, aW, Y, e, Z, aa, aX, ab, aY, ac, aZ, a0 int32
	var f, a1, w, a2, a3, a4, ad, g, ae, af, D, a5, ag, a6, ah, ai int32
	var x, a7, a8, a9, E, F, G, aj, ak, H, I, al, am, an, ao, ap int32
	var aq, ar, J, l, n, o, p, as, at, y, z, au, av, aw, q int32
	var ba int64
	_, _ = aD, aJ
	K = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	ay = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == K {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125401
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+124823, b)
	a = m.M
a:
	aw = m.G1
	Fn389(m, aw+107287, 5718, aw+2451)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
g:
	j = 0
	if i == j {
		l = j
		n = j
		o = j
		p = j
		goto b
	}
	aL = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[21])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G17
	if aN == aO {
		d = u
		goto t
	}
	S = Fn799(m, u, aM)
	a = m.M
	if S == 0 {
		goto h
	}
	d = S
t:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[22])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto u
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	k = aR
v:
	if k != 0 {
		goto w
	}
	X = 0
	H = X
	I = X
j:
	l = d
	n = 0
	o = H
	p = I
b:
	Fn369(m, n)
	a = m.M
	Fn369(m, l)
	a = m.M
	Fn369(m, o)
	a = m.M
	Fn369(m, p)
	a = m.M
	as = m.G1
	Fn389(m, as+107287, 5719, as+2451)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		q = j
		goto c
	}
	y = at
	z = j
x:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		q = z
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		q = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = z
	goto c
y:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto g
z:
	if h == 0 {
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
d:
	aE = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[20])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if P == 0 {
		goto y
	}
	aG = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aG
	goto g
e:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto d
f:
	C = 0
	az = m.G1
	aA = Fn526(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, az+108023, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA < C {
		goto z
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+124823, b+32)
	a = m.M
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
h:
	J = 0
	l = J
	n = i
	o = J
	p = J
	goto b
u:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	k = aS
	goto v
k:
	ar = 0
	l = d
	n = k
	o = ar
	p = ar
	goto b
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	y = c
	z = ak
	goto x
w:
	aT = m.G1
	v = m.Env.PyObject_Repr(m, k)
	a = m.M
	if v == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[21])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G17
	if aV == aW {
		e = v
		goto D
	}
	Y = Fn799(m, v, aU)
	a = m.M
	if Y == 0 {
		goto k
	}
	e = Y
D:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aX = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ac == 0 {
		goto E
	}
	aZ = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = aZ
F:
	if f != 0 {
		goto G
	}
	H = e
	I = 0
	goto j
E:
	a0 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a0
	goto F
G:
	a1 = m.G1
	w = m.Env.PyObject_Repr(m, f)
	a = m.M
	if w == 0 {
		l = d
		n = f
		o = e
		p = 0
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[21])))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a4 = m.G17
	if a3 == a4 {
		g = w
		goto p
	}
	ad = Fn799(m, w, a2)
	a = m.M
	if ad != 0 {
		g = ad
		goto p
	}
	l = d
	n = f
	o = e
	p = 0
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	D = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	ag = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	x = 7
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = 25
	F = 31
	G = 2
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = Fn553(m, b+64, x, a7+a8+a9+6, ai<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(ai)>>(uint(G)%32))&x|(ah<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(ah)>>(uint(G)%32))&x)|(aj<<(uint(E)%32)>>(uint(F)%32)+int32(uint32(aj)>>(uint(G)%32))&x))
	a = m.M
	if ak != 0 {
		goto C
	}
	H = e
	I = g
	goto j
}
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 52237
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+124823, b)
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
	Fn389(m, aq+52226, 6431, aq+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 52237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30796
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+124823, b+32)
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
	D = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[29])))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		d = D
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29])))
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
	az = Fn526(m, l3, H, b+56, z, b+72, l2, l, ay+52237, z)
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
	au = Fn526(m, l3, H, b+56, w, b+72, l2, l, at+52237, w)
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
	Fn369(m, o)
	a = m.M
	ah = m.G1
	Fn389(m, ah+52226, p, ah+2451)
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
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[20])))
	if W == aM {
		goto E
	}
	aO = m.G28
	if W != aO {
		goto F
	}
E:
	aP = Fn784(m, i, X)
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
	Z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[30])))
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
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[20])))
	if ae == aS {
		goto L
	}
	aU = m.G28
	if ae != aU {
		goto M
	}
L:
	aV = Fn784(m, i, af)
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
	F = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[31])))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		d = F
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[31])))
	d = aZ
	e = c
	goto b
M:
	aW = m.Env.PyObject_GetItem(m, i, af)
	a = m.M
	E = aW
	goto N
}
func Fn938(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[32])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[33])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[34])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[33]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[33])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[35]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[33])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[33]))) = aF + 1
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
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[36])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[37])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[38])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[36]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[37]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[36]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[37])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[37]))) = aF + 1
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
func Fn1374(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 67342
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, E+77819, c)
	a = m.M
v:
	aG = m.G1
	Fn1374(m, aG+4828, 447, aG+2848)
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag + 29191
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, ag+77819, c+16)
	a = m.M
B:
	al = m.G1
	Fn1374(m, al+4828, 449, al+2848)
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
	Fn1374(m, aF+4828, 447, aF+2848)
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
	Fn1374(m, aC+4828, 447, aC+2848)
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
	at = 30796
F:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = as + at
	a7 = m.G25
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, as+60307, c+64)
	a = m.M
D:
	au = 0
	if f != 0 {
		p = au
		q = au
		goto o
	}
	av = m.G1
	Fn1374(m, av+4828, 447, av+2848)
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
	aU = m.Env.PyErr_Format(m, aT, aR+124907, c+32)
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
	R = 30796
L:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q + R
	aV = m.G25
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, Q+60307, c+48)
	a = m.M
	goto d
K:
	R = 125401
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
	at = 125401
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
	a2 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125401
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124823, b)
	a = m.M
a:
	as = m.G1
	Fn1374(m, as+107139, 529, as+2848)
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
	Fn1374(m, ap+107139, g, ap+2848)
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
	E = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[50])))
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
	aw = Fn1500(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, av+108023, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125401
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+124823, b+32)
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
	K = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[50])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[51])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[52])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[50])))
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
	ac = Fn1366(m, n, aa, ab)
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
	Q = Fn1377(m, y)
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
func Fn1618(m *base.Module) int32 {
	a := m.M
	var R, b, v, c, l, S, T, U, V, w, j, W, X, Y, Z, aa int32
	var x, k, ab, ac, ad, ae, y, g, af, ag, ah, ai, aj, z, h, ak int32
	var al, am, an, A, n, ao, ap, aq, ar, as, B, o, at, au, av, aw int32
	var ax, C, p, ay, az, aA, aB, aC, D, f, aD, aE, aF, s, aG, aH int32
	var aI, aJ, E, d, aK, aL, aM, aN, F, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, G, i, aW, aX, aY, aZ, a0, a1, a2, H, q, a3, a4, a5, a6 int32
	var a7, I, e, a8, a9, ba, bb, J, bc, bd, be, bf, bg, K, L, N int32
	var t, O, u, P, Q, r int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	R = m.G0
	b = R - 112
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		r = v
		goto b
	}
	l = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	w = Fn1639(m, b+60, b+64, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bi
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	x = Fn1639(m, b+56, b+64, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	y = Fn1639(m, b+52, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	bl = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bm
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	z = Fn1639(m, b+48, b+64, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	A = Fn1639(m, b+44, b+64, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	B = Fn1639(m, b+40, b+64, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	C = Fn1639(m, b+36, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83]))) = C
	if C == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	D = Fn1639(m, b+32, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	E = Fn1639(m, b+28, b+64, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	G = Fn1639(m, b+24, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	H = Fn1639(m, b+20, b+64, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112])))
	I = Fn1639(m, b+16, b+64, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	K = Fn1639(m, b+12, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))) = K
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		r = 0
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	t = 0
	if N == t {
		Q = t
		goto c
	}
	r = t
b:
	m.G0 = b + 112
	return r
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = Q
	goto b
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		r = v
		goto b
	}
	u = -1
	P = O + u
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		r = u
		goto b
	}
	Q = u
	goto c
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[121])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[122])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[120])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[120]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[121]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[121])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[120]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[121])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[121]))) = aF + 1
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
func Fn1884(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[124])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[125])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[126])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[124]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[125]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[125])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[124]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[125])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[125]))) = aF + 1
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
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[128])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[129])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[130])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[128])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[128]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[129]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[129])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[131]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[128]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[129])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[129]))) = aF + 1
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
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[132])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[133])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[134])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[132]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[133]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[133])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[135])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[135]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[133])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[133]))) = aF + 1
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
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[136])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[137])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[138])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[136]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[137]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[139])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[139]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[137])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[137])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[137]))) = aF + 1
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
func Fn3117(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[140])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[141])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[142])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[140]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[141]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[141])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[141])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[141])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[141]))) = aF + 1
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
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[144])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[145])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[146])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[144]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[145]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[145])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[147]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[145])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[145]))) = aF + 1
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
func Fn3362(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[148])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[149])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[150])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[148])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[148]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[149]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[149])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[148]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[149])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[149]))) = aF + 1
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
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[152])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[153])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[154])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[152])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[152]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[153]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[153])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[155]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[152]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[153])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[153])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[153]))) = aF + 1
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
func Fn3707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, E, aw, u, v, F, w, G, ax, ay, H, az, k, I, x int32
	var aA, l, aB, aC, aD, n, J, K, o, L, y, z, N, aE, p, O int32
	var q, P, aF, aG, A, aH, g, Q, e, aI, R, S, T, aJ, aK, aL int32
	var r, U, V, W, X, aM, aN, aO, Y, d, aP, aQ, B, C, Z, aa int32
	var ab, ac, f, h, ad, ae, af, c, ag, ah, ai, aj, ak, aR, aS, al int32
	var am, D, an, ao, ap, aq, i, s, ar, as, t, at, au, j int32
	var aT int64
	_, _, _ = aD, aI, aL
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	aT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 48588
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	R = e + 6360
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto v
	}
	S = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto x
	}
	T = e + 30796
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, e+124823, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn3449(m, W+48475, 689, W+1025)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		j = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		j = i
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = i
	goto b
c:
	aq = m.G1
	Fn3449(m, aq+48475, 702, aq+1025)
	a = m.M
	i = 0
	goto n
h:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = m.G43
	if aP == aQ {
		goto z
	}
	f = 0
	h = d
	ad = b + 68
	ae = -2147483648
A:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = Fn3439(m, h, ad, ae)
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
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if c == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	al = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483645), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto j
	}
	D = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ao = D
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto j
	}
	ao = an
C:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if al != 0 {
		i = al
		goto n
	}
	goto c
D:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto E
	}
	aM = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, X, aN)
	a = m.M
	if aO == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	Y = Fn3452(m, A)
	a = m.M
	if Y == 0 {
		goto c
	}
	d = Y
	goto h
d:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[154])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[159])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if g == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	d = g
	goto h
k:
	switch l2 + -1 {
	case 0:
		y = 0
		goto p
	case 1:
		goto F
	default:
		goto s
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
l:
	ax = m.G1
	ay = Fn3645(m, l3, l1+l2<<2, b+64, b+56, l2, u, ax+48588)
	a = m.M
	if ay < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H != 0 {
		x = H
		goto G
	}
	az = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[158])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	x = k
G:
	if l2 != 0 {
		q = x
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA != 0 {
		q = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48588
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+124823, b+32)
	a = m.M
	goto e
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	goto l
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto m
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	if y != 0 {
		q = y
		goto d
	}
	aE = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[158])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	q = p
	goto d
F:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	y = o
	goto p
t:
	R = e + 7330
	goto u
v:
	S = 1
	goto w
x:
	T = e + 125401
	goto y
z:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	f = C
	h = B
	ad = b + 64
	ae = 1
	goto A
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[161])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[162])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[163])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[161])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[161]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[162]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[161]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[162])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[162])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[162]))) = aF + 1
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
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[165])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[166])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[167])))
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
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[165]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[166]))) = 274877906945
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
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[166])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[168])))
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
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[165]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[166])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[166]))) = aF + 1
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
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+124823, b)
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
	Fn7445(m, ap+102837, 116, ap+2426)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, n+124823, b+32)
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
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[171])))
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
	B = 117
l:
	ac = m.G1
	Fn7445(m, ac+102837, B, ac+2426)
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
	ax = Fn7566(m, l3, E, b+64, b+80, l2, k, aw+104311)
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
	as = Fn7566(m, l3, E, b+64, b+80, l2, k, ar+104311)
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
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[172])))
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
	B = 118
	goto l
I:
	aK = m.Env.PyObject_SetAttr(m, c, T, f)
	a = m.M
	V = aK
	goto J
K:
	aL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[173])))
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
	B = 119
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
func Fn8385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, G, H, c, I, aC, v, w, J, x, K, L, N, aD int32
	var aE, O, y, z, P, aF, Q, R, A, f, g, aG, aH, aI, aJ, S int32
	var B, T, C, U, l, aK, aL, aM, V, n, D, E, W, aN, X, Y int32
	var o, aO, aP, Z, aa, ab, ac, d, ad, ae, af, aQ, h, aR, aS, aT int32
	var aU, aV, p, ag, ah, i, ai, aj, ak, al, am, an, e, q, ao, ap int32
	var r, aq, ar, as, at, j, s, aW, aX, aY, t, au, av, u, aw, ax int32
	var ay, az, aA, k int32
	var aZ int64
	_, _, _ = aM, aO, aY
	F = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = 2
	if G < l2 {
		goto o
	}
	H = G
p:
	c = m.Env.PyTuple_FromArray(m, l1+8, H+-2)
	a = m.M
	if c == 0 {
		k = F
		goto a
	}
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
q:
	L = 2
	if l2 < L {
		goto u
	}
	N = L
v:
	aD = m.G1
	aE = Fn8368(m, l3, l1+l2<<2, b+56, b+72, N, v, aD+85810)
	a = m.M
	if aE < 0 {
		goto k
	}
	if 1 < l2 {
		goto b
	}
	O = (2 - l2) & 3
	if O == 0 {
		A = l2
		goto w
	}
	y = b + 72 + l2<<2
	z = l2
	P = O
x:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if aF == 0 {
		j = z
		goto c
	}
	Q = z + 1
	R = P + -1
	if R != 0 {
		y = y + 4
		z = Q
		P = R
		goto x
	}
	A = Q
w:
	if uint32(l2+1) < 3 {
		goto b
	}
	f = b + 72 + A<<2
	g = A
y:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		j = g
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto z
	}
	j = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 85810
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30796
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+124823, b+32)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aA = m.G1
	Fn8198(m, aA+85782, 195, aA+1478)
	a = m.M
	k = F
a:
	m.G0 = b + 80
	return k
o:
	H = l2
	goto p
A:
	j = g + 2
	goto c
B:
	j = g + 3
	goto c
b:
	V = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[176])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	if W < 1 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aN != 68 {
		goto m
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[177]))) = Y
	o = *(*int32)(unsafe.Add(a, uint32(X+974228+Y<<2)+1484))
	base.MemoryFill(m, o, int32(0), int32(68))
	aO = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	d = o
C:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
F:
	aQ = m.G2
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	p = Fn8370(m, aR, aQ+5169, aS, d, aT, aU, aV)
	a = m.M
	if p == 0 {
		i = d
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		e = p
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		am = d
		an = p
		goto n
	}
	e = p
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= as {
		k = e
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		k = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = e
	goto a
j:
	if l2 < 2 {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto b
u:
	N = l2
	goto v
z:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto B
	}
	S = g + 4
	if S != 2 {
		f = f + 16
		g = S
		goto y
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 85810
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, l+124823, b)
	a = m.M
	goto d
n:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	e = an
	goto e
g:
	ai = m.G1
	Fn8198(m, ai+85782, 195, ai+1478)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		e = 0
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	al = 0
	if ak != 0 {
		e = al
		goto e
	}
	am = i
	an = al
	goto n
m:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Z = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto C
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto g
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto g
}
func Fn9705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 40195
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+124823, b)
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
	Fn9193(m, av+40161, 1834, av+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40195
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+124823, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[185])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aQ = m.G17
	if aP == aQ {
		f = r
		goto v
	}
	V = Fn9546(m, r, aO)
	a = m.M
	if V == 0 {
		d = U
		goto a
	}
	f = V
v:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[186])))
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
	l = Fn9203(m, aU, b+60, -2147483647, X)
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
	Fn9242(m, l, G, G, G)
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
	Fn9193(m, am+40161, d, am+967)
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
	aE = Fn9492(m, l3, J, b+56, B, b+72, l2, p, aD+40195, B)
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
	az = Fn9492(m, l3, J, b+56, y, b+72, l2, p, ay+40195, y)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[187])))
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
	Fn9193(m, af+40161, 1849, af+967)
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
func Fn10008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	aT = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[189])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 88707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30796
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124823, b)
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
	Fn9822(m, ar+88558, 326, ar+1085)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 88707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 30796
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+124823, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[190])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[191])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[192])))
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
	aA = Fn9933(m, l3, D, b+64, x, b+56, l2, l, az+88707, x)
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
	av = Fn9933(m, l3, D, b+64, u, b+56, l2, l, au+88707, u)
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
	Fn9822(m, ai+88558, 327, ai+1085)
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
func Fn10483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aW = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[194])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3617
	aM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	O = g + 6360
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
	Q = g + 30796
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, g+124823, b)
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
	Fn10270(m, T+3547, 317, T+1767)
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
	Fn10270(m, ar+3547, f, ar+1767)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	Z = 330
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = Fn10269(m, aT, b+60, -2147483647)
	a = m.M
	if i == Y {
		f = Z
		goto a
	}
	aa = 0
	Fn10303(m, i, aa, aa)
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[196])))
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
	az = Fn10443(m, l3, l1+l2<<2, b+56, b+72, l2, s, ay+3617)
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
	k = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[195])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 3617
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125401
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+124823, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[195])))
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
	O = g + 7330
	goto w
x:
	P = 1
	goto y
z:
	Q = g + 125401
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
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[197])))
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
func Fn10826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 106553
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 125401
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+124823, b)
	a = m.M
a:
	ao = m.G1
	Fn10708(m, ao+106484, 82, ao+1833)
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
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[202])))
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
	Fn10685(m, l)
	a = m.M
	Fn10685(m, k)
	a = m.M
	Fn10685(m, n)
	a = m.M
	al = m.G1
	Fn10708(m, al+106484, 83, al+1833)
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
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[200])))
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
	as = Fn10815(m, l3, l1+l2<<2, b+64, b+60, l2, y, ar+106553)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 106553
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125401
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+124823, b+32)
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[201])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[205])))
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
	ag = Fn10825(m, b+64, 5, ba+bb+3, ab<<(uint(ac)%32)>>(uint(ad)%32)+int32(uint32(ab)>>(uint(ae)%32))&af|(aa<<(uint(ac)%32)>>(uint(ad)%32)+int32(uint32(aa)>>(uint(ae)%32))&af))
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
	d = Fn10705(m, h, b+64|4, -2147483648)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[201])))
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
func Fn11445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30796
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+124823, b)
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
	Fn11358(m, ap+100560, 88, ap+2301)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30796
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, n+124823, b+32)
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
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[208])))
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
	Fn11358(m, ac+100560, B, ac+2301)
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
	ax = Fn11429(m, l3, E, b+64, b+80, l2, k, aw+104311)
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
	as = Fn11429(m, l3, E, b+64, b+80, l2, k, ar+104311)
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
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[209])))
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
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[210])))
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
func Fn11519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aQ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[211])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 61514
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125401
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+124823, b)
	a = m.M
b:
	aq = m.G1
	Fn11358(m, aq+61485, 643, aq+2301)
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
	Fn11358(m, am+61485, f, am+2301)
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
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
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
	P = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[215])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[216])))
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[212])))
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
	au = Fn11429(m, l3, l1+l2<<2, b+56, b+52, l2, u, at+61514)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61514
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+124823, b+32)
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
	O = Fn11374(m, w)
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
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
func Fn11583(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, c, o, f, p, g, q, r, s, e, h, t, u, i, d int32
	var v, j, w, x, k, l int32
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b == 0 {
		goto a
	}
	n = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c < 1073741824 {
		goto d
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
b:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
c:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	v = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j {
		goto f
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = j + 1
f:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	return d
a:
	Fn11558(m, b)
	a = m.M
	k = 0
	Fn11558(m, k)
	a = m.M
	l = m.G1
	Fn11585(m, l+105165, 206, l+1119)
	a = m.M
	return k
g:
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	if 1073741821 < c {
		goto c
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 3
	goto c
d:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 1
	if c != 1073741823 {
		goto g
	}
	goto b
	goto b
}
func Fn12189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11966(m, l0)
	a = m.M
	goto f
a:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == 0 {
		goto c
	}
	an = m.G1
	Fn12169(m)
	a = m.M
	Fn11952(m, an+96630, b, an+1743)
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
	aF = m.G63
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = 0
	Fn11986(m, aG, q, q, q)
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
	m.Env.PyErr_SetString(m, aw, au+79133)
	a = m.M
	b = y
	goto a
u:
	ax = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[218])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[219])))
	if aI == 0 {
		goto j
	}
	aJ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[218])))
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
	L = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[218])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[222])))
	I = Fn12153(m, g, aO)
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
	Fn11986(m, aQ, s, s, s)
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
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[220])))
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
	W = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[218])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[221])))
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
	af = Fn12168(m, l0, j, f+12)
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
func Fn12942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[223])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125401
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+124823, b)
	a = m.M
b:
	L = m.G1
	Fn12702(m, L+102167, 920, L+903)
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
	Fn12702(m, au+102167, e, au+903)
	a = m.M
	k = 0
	goto d
e:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[226])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	W = 0
	h = Fn12691(m, n, U, V, W)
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
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[224])))
	z = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225])))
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
	aA = Fn12822(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, az+104311, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125401
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+124823, b+32)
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
	K = Fn12705(m, z)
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
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[228])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[229])))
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
func Fn13582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a0 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125401
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+124823, b)
	a = m.M
b:
	L = m.G1
	Fn13461(m, L+101768, 55, L+2597)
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
	Fn13461(m, au+101768, e, au+2597)
	a = m.M
	k = 0
	goto d
e:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[233])))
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
	h = Fn13451(m, n, U, V)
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
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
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
	aA = Fn13583(m, l3, l1+l2<<2, b+56, b+52, l2, w, az+104311, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125401
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+124823, b+32)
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
	K = Fn13464(m, y)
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
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[234])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[235])))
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
func Fn13674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13472(m, l0)
	a = m.M
	Y = G
	goto k
a:
	Fn13432(m, o)
	a = m.M
	Fn13432(m, n)
	a = m.M
	Fn13432(m, p)
	a = m.M
	Fn13432(m, l)
	a = m.M
	Fn13432(m, q)
	a = m.M
	X = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bE == X {
		G = X
		goto b
	}
	aW = m.G1
	Fn13618(m)
	a = m.M
	Fn13461(m, aW+33882, 648, aW+2597)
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
	bz = m.Env.Py_EnterRecursiveCall(m, by+19531)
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
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw + 52275
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, aw+77819, e+32)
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar + 67342
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, ar+77819, e+16)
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
	be = Fn13484(m, al, bd)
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
	m.Env.PyErr_SetString(m, a2, a0+34698)
	a = m.M
	E = H
	goto c
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = Z + 117654
		a3 = m.G27
		a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
		a5 = m.Env.PyErr_Format(m, a4, Z+11197, e)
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
	as = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[236])))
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
	m.Env.PyErr_SetString(m, bD, bB+56327)
	a = m.M
	C = V
	goto f
}
func Fn13766(m *base.Module, l0 int32, l1 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[237])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[238])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[239])))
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
	Fn13705(m, aK+72357, z, aK+2899)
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
	Fn13705(m, aH+72357, 65, aH+2899)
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
	P = Fn13707(m, A)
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
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[240])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[237])))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[241])))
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
	i = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[242])))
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
	Fn13705(m, aC+72357, 66, aC+2899)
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
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[240])))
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
	an = Fn13707(m, C)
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
func Fn14563(m *base.Module) int32 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	v = Fn14570(m, b+60, b+64, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	w = Fn14570(m, b+56, b+64, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[247])))
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	x = Fn14570(m, b+52, b+64, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	y = Fn14570(m, b+48, b+64, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[270])))
	z = Fn14570(m, b+44, b+64, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	A = Fn14570(m, b+40, b+64, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	B = Fn14570(m, b+36, b+64, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[290])))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	C = Fn14570(m, b+32, b+64, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292]))) = C
	if C == 0 {
		goto a
	}
	i = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	D = Fn14570(m, b+28, b+64, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	E = Fn14570(m, b+24, b+64, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[310])))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[311])))
	F = Fn14570(m, b+20, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[312]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[247])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[315])))
	G = Fn14570(m, b+16, b+64, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316]))) = G
	if G == 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	r = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[318])))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[319])))
	I = Fn14570(m, b+12, b+64, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[320]))) = I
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
