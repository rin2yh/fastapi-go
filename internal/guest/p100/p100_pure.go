//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99"
	"math"
	"unsafe"
)

func Fn222(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, f, h, z, A, ai, B, C, D, E, aj, j, ak, k, al int32
	var am, an, ao, F, ap, G, aq, H, ar, as, at, l, au, I, av, J int32
	var K, L, aw, N, ax, ay, az, n, aA, O, aB, P, Q, o, R, p int32
	var aC, q, S, r, T, U, g, aD, aE, s, V, aF, W, t, aG, X int32
	var u, Y, aH, Z, v, aI, aa, w, ab, aJ, ac, ad, aK, aL, c, i int32
	var aM, aN, aO, aP, aQ, b, d, aR, ae, aS, af, aT, ag, e, ah, aU int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto k
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		e = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != al {
		goto g
	}
	am = Fn64(m, l0)
	a = m.M
	if -1 < am {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	e = 0
a:
	ah = l0 + 88
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + -1
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aj, 16915269)
	a = m.M
	goto f
k:
	h = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(f+788)))
	A = 8192
	if uint32(z+A) < uint32(h) {
		E = 0
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if ai != 0 {
		C = 1
		D = z
		goto n
	}
	Fn3722(m, f)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f+788)))
	C = base.B2i32(uint32(h) <= uint32(B+A))
	D = B
n:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(h))
m:
	m.G0 = h
	if E == 0 {
		goto f
	}
	goto e
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(ao+k<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(F+16)))
	G = 12
	aq = *(*int32)(unsafe.Add(a, uint32(F+G)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if H != ar {
		l = H
		goto o
	}
	as = Fn64(m, l0)
	a = m.M
	if as < 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(au+l<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av != 622 {
		J = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	J = I
q:
	K = J
r:
	if K == 0 {
		goto c
	}
	L = Fn219(m, l0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != ax {
		n = N
		goto s
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = az
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aA+n<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if aB != 11 {
		P = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	P = O
u:
	Q = P
v:
	if Q == 0 {
		goto c
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto c
	}
	R = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < R {
		g = R
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aC + -4
	S = p
w:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(T+-4) < 3 {
		goto x
	}
	if T != 0 {
		g = r
		goto i
	}
x:
	U = S + -1
	if 0 < U {
		q = q + -4
		S = U
		goto w
	}
	g = r
i:
	if g == 0 {
		e = j
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if L != 0 {
		i = L
		goto j
	}
	s = 0
	V = l0 + 20
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn3445(m, s, aF)
	a = m.M
	if W == s {
		c = s
		goto b
	}
	t = 0
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	X = Fn3445(m, t, aG)
	a = m.M
	if X == t {
		c = t
		goto b
	}
	u = 0
	Y = l0 + 20
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Fn3442(m, u, aH)
	a = m.M
	if Z == u {
		c = u
		goto b
	}
	v = 0
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Fn3445(m, v, aI)
	a = m.M
	if aa == v {
		c = v
		goto b
	}
	w = 0
	ab = l0 + 20
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = Fn3442(m, w, aJ)
	a = m.M
	if ac == w {
		c = w
		goto b
	}
	ad = 0
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	aL = Fn3516(m, W, X, ad, aa, ac, ad, Z, aK)
	a = m.M
	c = aL
b:
	if c != 0 {
		i = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
j:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i != 0 {
		goto y
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aO, 16962883)
	a = m.M
	d = aN
d:
	if d == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == 0 {
		e = d
		goto a
	}
z:
	ae = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if af == ae {
		ag = ae
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aT
A:
	if ag == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		e = j
		goto a
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = 0
	goto v
y:
	if o == 0 {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, aQ, 16962847)
		a = m.M
		d = aP
		goto d
	}
	b = Fn4698(m, aM, 36)
	a = m.M
	if b == 0 {
		d = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aE
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	d = b
	goto d
}
func Fn358(m *base.Module, l0 int32) {
	a := m.M
	var t, u, d, e, v, w, at, x, y, z, A, au, av, B, f, aw int32
	var ax, ay, k, az, C, aA, D, E, F, aB, aC, aD, l, aE, b, aF int32
	var aG, G, H, aH, aI, I, aJ, aK, aL, aM, J, g, K, aN, aO, aP int32
	var n, aQ, L, aR, N, h, O, aS, aT, P, aU, Q, R, aV, o, S int32
	var T, aW, U, aX, V, aY, W, aZ, X, a0, a1, a2, p, a3, Y, a4 int32
	var Z, aa, ab, a5, a6, a7, q, a8, c, a9, ba, ac, ad, bb, bc, ae int32
	var bd, be, bf, bg, af, i, ag, bh, bi, bj, r, bk, ah, bl, ai, j int32
	var aj, bm, bn, ak, bo, al, am, bp, s, an, ao, bq, ap, br, aq, bs int32
	var ar, as, bt int32
	_, _ = aW, bq
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto j
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if av != 0 {
		goto a
	}
	B = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != aw {
		k = f
		goto k
	}
	ax = Fn64(m, l0)
	a = m.M
	if ax < 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(az+k<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA != 16 {
		D = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	D = C
m:
	E = D
n:
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != aB {
		l = F
		goto o
	}
	aC = Fn64(m, l0)
	a = m.M
	if aC < 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aD
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(aE+l<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF != 1 {
		J = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = Fn759(m, aG)
	a = m.M
	if G != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
d:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != aN {
		n = K
		goto r
	}
	aO = Fn64(m, l0)
	a = m.M
	if aO < 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aP
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aQ+n<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if aR != 11 {
		N = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	N = L
t:
	h = N
u:
	if h == 0 {
		goto b
	}
	O = Fn165(m, l0)
	a = m.M
	if O == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	P = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if aU == 28 {
		goto v
	}
	Q = 16925111
w:
	R = 0
	aV = m.G0
	o = aV - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	S = -5
	if P == S {
		goto x
	}
	T = P + 1
y:
	aW = Fn89(m, l0, aS, aT, T, -5, -5, Q, R)
	a = m.M
	m.G0 = o + 16
	U = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if V == U {
		W = U
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aY
z:
	if W == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	as = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bt + -1
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, au, 16915269)
	a = m.M
	goto g
j:
	e = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(d+788)))
	w = 8192
	if uint32(v+w) < uint32(e) {
		A = 0
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if at != 0 {
		y = 1
		z = v
		goto B
	}
	Fn3722(m, d)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d+788)))
	y = base.B2i32(uint32(e) <= uint32(x+w))
	z = x
B:
	A = y & base.B2i32(uint32(z+-16384) <= uint32(e))
A:
	m.G0 = e
	if A == 0 {
		goto g
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != a0 {
		p = X
		goto C
	}
	a1 = Fn64(m, l0)
	a = m.M
	if a1 < 0 {
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = a2
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(a3+p<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a4 != 35 {
		Z = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	Z = Y
E:
	aa = Z
F:
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != a5 {
		q = ab
		goto G
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = a7
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(a8+q<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9 != 1 {
		af = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = Fn759(m, ba)
	a = m.M
	if ac != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
e:
	if i == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bh {
		r = ag
		goto J
	}
	bi = Fn64(m, l0)
	a = m.M
	if bi < 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bj
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bk+r<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bl != 11 {
		ai = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ai = ah
L:
	j = ai
M:
	if j == 0 {
		goto c
	}
	aj = Fn165(m, l0)
	a = m.M
	if aj == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bo == 28 {
		goto N
	}
	al = 16960110
O:
	am = 0
	bp = m.G0
	s = bp - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	an = -5
	if ak == an {
		goto P
	}
	ao = ak + 1
Q:
	bq = Fn89(m, l0, bm, bn, ao, -5, -5, al, am)
	a = m.M
	m.G0 = s + 16
	ap = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(br+88)))
	if aq == ap {
		ar = ap
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bs
R:
	if ar == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = 0
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto d
h:
	g = J
	goto d
q:
	H = Fn75(m, l0, G)
	a = m.M
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = 20
	aJ = *(*int32)(unsafe.Add(a, uint32(b+I)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	aM = Fn3510(m, H, 1, aH, aI, aJ, aK, aL)
	a = m.M
	J = aM
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto u
v:
	Q = 16925070
	goto w
x:
	T = S
	goto y
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = 0
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto e
i:
	i = af
	goto e
I:
	ad = Fn75(m, l0, ac)
	a = m.M
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		i = 0
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = 20
	bd = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	be = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	bg = Fn3510(m, ad, 1, bb, bc, bd, be, bf)
	a = m.M
	af = bg
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto M
N:
	al = 16960072
	goto O
P:
	ao = an
	goto Q
}
func Fn396(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, c, j, B, C, aA, D, E, F, G, aB, H, aC, I, n int32
	var J, K, L, aD, aE, aF, N, O, aG, o, aH, aI, P, aJ, Q, p int32
	var aK, aL, aM, aN, d, aO, R, aP, aQ, aR, aS, aT, aU, S, aV, e int32
	var aW, q, T, U, V, aX, aY, aZ, r, a0, W, a1, X, Y, Z, a2 int32
	var a3, a4, s, a5, aa, a6, ab, ac, a7, t, a8, k, ad, f, a9, ae int32
	var ba, af, bb, ag, bc, ah, ai, aj, bd, be, bf, ak, al, bg, u, bh int32
	var bi, am, bj, an, v, bk, bl, bm, bn, g, bo, ao, bp, bq, br, bs int32
	var bt, bu, ap, bv, h, bw, w, aq, ar, bx, by, bz, x, bA, as, bB int32
	var at, au, bC, bD, y, bE, l, av, i, bF, aw, bG, ax, bH, ay, b int32
	var az, bI int32
	z = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 4000 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	H = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		b = H
		goto a
	}
	I = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	J = Fn395(m, l0)
	a = m.M
	if J == 0 {
		goto g
	}
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto p
	}
	aD = Fn4805(m)
	a = m.M
	aE = Fn3721(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		e = 0
		goto b
	}
	N = l0 + 8
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = Fn70(m, l0, 22)
	a = m.M
	if aG == 0 {
		goto k
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH == 0 {
		e = o
		goto b
	}
	aI = Fn4117(m)
	a = m.M
	if aI == 0 {
		e = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
r:
	e = 0
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	q = e
	T = aW
s:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = T + -1
	if q == 0 {
		goto g
	}
	U = 12
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	if V != aX {
		r = V
		goto t
	}
	aY = Fn64(m, l0)
	a = m.M
	if aY < 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aZ
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(a0+r<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a1 != U {
		X = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	X = W
v:
	Y = X
w:
	if Y == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != a2 {
		s = Z
		goto x
	}
	a3 = Fn64(m, l0)
	a = m.M
	if a3 < 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = a4
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(a5+s<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a6 != 57 {
		ab = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	ab = aa
z:
	ac = ab
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
h:
	b = 0
a:
	az = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bI + -1
	return b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aB, 16915269)
	a = m.M
	goto j
o:
	j = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(c+788)))
	C = 8192
	if uint32(B+C) < uint32(j) {
		G = 0
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aA != 0 {
		E = 1
		F = B
		goto D
	}
	Fn3722(m, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c+788)))
	E = base.B2i32(uint32(j) <= uint32(D+C))
	F = D
D:
	G = E & base.B2i32(uint32(F+-16384) <= uint32(j))
C:
	m.G0 = j
	if G == 0 {
		goto j
	}
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc != 0 {
		b = H
		goto a
	}
	ah = Fn395(m, l0)
	a = m.M
	if ah == 0 {
		goto c
	}
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	if aj == 4000 {
		goto E
	}
	bd = Fn4805(m)
	a = m.M
	be = Fn3721(m, bd, 1)
	a = m.M
	if be == 0 {
		goto F
	}
E:
	Fn95(m, l0)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		h = 0
		goto d
	}
	ak = l0 + 8
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	bg = Fn70(m, l0, 22)
	a = m.M
	if bg == 0 {
		goto l
	}
	u = Fn165(m, l0)
	a = m.M
	if u == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bh == 0 {
		h = u
		goto d
	}
	bi = Fn4117(m)
	a = m.M
	if bi == 0 {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
G:
	h = 0
d:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	w = h
	aq = bw
H:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aq + -1
	if w == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != bx {
		x = ar
		goto I
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bz
I:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bA+x<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB != 57 {
		at = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	at = as
K:
	au = at
L:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		goto c
	}
	bD = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if bD == 0 {
		goto c
	}
	y = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, bE, 8)
	a = m.M
	if l == y {
		i = y
		goto m
	}
	av = Fn118(m, l0, ah, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av == 0 {
		i = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = w
	i = l
m:
	if i == 0 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF == 0 {
		b = i
		goto a
	}
M:
	aw = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(bG+88)))
	if ax == aw {
		ay = aw
		goto N
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = bH
N:
	if ay == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aJ == P {
		e = P
		goto b
	}
	Q = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		q = 0
		T = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = p + 1
	if p == 4000 {
		goto O
	}
	aL = Fn4805(m)
	a = m.M
	aM = Fn3721(m, aL, 1)
	a = m.M
	if aM == 0 {
		goto P
	}
O:
	Fn95(m, l0)
	a = m.M
P:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto e
	}
	d = Fn70(m, l0, 22)
	a = m.M
	if d == 0 {
		goto e
	}
	aO = Fn66(m, 1, 32, l0)
	a = m.M
	if aO == 0 {
		goto e
	}
	R = 0
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn198(m, l0, aP, aQ, aR, aS, aT, 16887032, R)
	a = m.M
	aU = Fn4117(m)
	a = m.M
	if aU == R {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O
	S = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + -1
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Y = 0
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto A
B:
	t = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn4698(m, a8, 8)
	a = m.M
	if k == t {
		f = t
		goto n
	}
	ad = Fn118(m, l0, J, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad == 0 {
		f = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = q
	f = k
n:
	if f == 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		b = f
		goto a
	}
Q:
	ae = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if af == ae {
		ag = ae
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = bb
R:
	if ag == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bj == am {
		h = am
		goto d
	}
	an = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(an)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bk != 0 {
		w = 0
		aq = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = v + 1
	if v == 4000 {
		goto S
	}
	bl = Fn4805(m)
	a = m.M
	bm = Fn3721(m, bl, 1)
	a = m.M
	if bm == 0 {
		goto T
	}
S:
	Fn95(m, l0)
	a = m.M
T:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		goto f
	}
	g = Fn70(m, l0, 22)
	a = m.M
	if g == 0 {
		goto f
	}
	bo = Fn66(m, 1, 32, l0)
	a = m.M
	if bo == 0 {
		goto f
	}
	ao = 0
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	br = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+24)))
	Fn198(m, l0, bp, bq, br, bs, bt, 16887032, ao)
	a = m.M
	bu = Fn4117(m)
	a = m.M
	if bu == ao {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al
	ap = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bv + -1
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto L
}
func Fn461(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, c, j, k, d, l, n, e, o, p, f, q, r int32
	var v, w, s, t, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if g == 0 {
		goto g
	}
	Fn2365(m, g)
	a = m.M
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0+2716)))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+2720)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0+2288)))
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if w == 0 {
		goto f
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto f
	}
	Fn2365(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0+2736)))
	if t == 0 {
		goto i
	}
	Fn2365(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u == 0 {
		goto j
	}
	Fn2365(m, u)
	a = m.M
j:
	Fn2365(m, l0)
	a = m.M
	return
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, F, k, l, G, H, I, e, n, o, i, p, q, J, r int32
	var s, t, K, u, L, h, c, v, N, j, w, x, O, P, Q, R int32
	var y, S, T, U, f, z, A, g, V, B, W, C, X, D, Y, Z int32
	var aa, ab, ac, ad, ae, af, d int32
	_, _, _ = U, ac, af
	E = m.G0
	b = E - 32
	m.G0 = b
	if l0 == 0 {
		goto e
	}
	if l1 == 0 {
		goto e
	}
	if l2 != 0 {
		goto i
	}
e:
	F = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l == F {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if G != 0 {
		d = -1
		goto a
	}
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn3052(m, 16920368)
	a = m.M
	if e == H {
		goto b
	}
	Fn4107(m, k, I, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	d = -1
a:
	m.G0 = b + 32
	return d
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if p == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if q != 0 {
		J = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		a = m.M
		d = J
		goto a
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(i+52)))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if t == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if K == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	L = m.G0
	h = L - 16
	m.G0 = h
	c = Fn507(m, l1)
	a = m.M
	if c != 0 {
		goto l
	}
	g = -1
d:
	m.G0 = h + 16
	if g == -1 {
		goto m
	}
	V = Fn511(m, l0, g, l2)
	a = m.M
	d = V
	goto a
f:
	ad = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = Fn4103(m, ae, 16792974, b)
	a = m.M
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if Z == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = Fn4103(m, ab, 17043929, b+16)
	a = m.M
	goto b
m:
	B = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if C == B {
		D = B
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = X
n:
	if D != 0 {
		d = -1
		goto a
	}
	Y = Fn511(m, l0, -1, l2)
	a = m.M
	d = Y
	goto a
l:
	v = Fn1656(m, c)
	a = m.M
	if v != -1 {
		f = v
		goto h
	}
	N = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if w == N {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x == 0 {
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = Fn4118(m, x, P)
	a = m.M
	if Q == O {
		goto c
	}
	Fn4109(m, j)
	a = m.M
	if u != 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if R&3 == 2 {
		goto p
	}
	y = 2147483647
q:
	f = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = f
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		g = f
		goto d
	}
	Fn2144(m, c)
	a = m.M
	g = f
	goto d
c:
	f = -1
	goto h
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	U = Fn4108(m, j, u, 16871016, h)
	a = m.M
	goto c
p:
	y = -2147483648
	goto q
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, I, J, b, K, L, N, d, O, r, s, t, u, P, k, l int32
	var v, Q, e, w, x, R, y, c, z, A, n, S, B, T, C, D int32
	var E, o, U, V, f, p, F, g, h, W, X, Y, Z, aa, ab, q int32
	var ac, G, H, ad, i int32
	if uint32(l2) < 2 {
		goto h
	}
	j = 0
	I = Fn4245(m, 16873848, l2, j, 1)
	a = m.M
	if I == j {
		i = j
		goto a
	}
h:
	if l2 < 1 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn507(m, J)
	a = m.M
	if b == 0 {
		goto j
	}
	if b != 0 {
		goto k
	}
	Fn4147(m, 16960771, 714)
	a = m.M
d:
	y = -1
l:
	c = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if c != -1 {
		goto m
	}
j:
	n = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if B == n {
		C = n
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = T
n:
	if C != 0 {
		i = n
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D == 0 {
		goto b
	}
	f = D
	p = -1
g:
	F = f + p
	if F < 0 {
		goto o
	}
	g = f
	h = F
p:
	if h < g {
		goto q
	}
o:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, X, 16929426)
	a = m.M
	return W
a:
	return i
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if Y < 1 {
		goto r
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aa, 16946906)
	a = m.M
	return Z
s:
	if -1 < c {
		g = o
		h = c
		goto p
	}
	f = o
	p = c
	goto g
b:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, V, 16784377)
	a = m.M
	return U
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != 0 {
		goto s
	}
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E == 0 {
		goto b
	}
	f = E
	p = -1
	goto g
k:
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&1 == 0 {
		N = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, N, 16951298)
		a = m.M
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(d)) {
		O = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = O * (1 - d&3)
		goto e
	}
	r = 3
	s = int32(uint32(d) >> (uint(r) % 32))
	t = d & r
	u = s<<2 + b
	P = *(*int32)(unsafe.Add(a, uint32(u+8)))
	k = P
	l = u + 4
	v = s + -1
t:
	if 3 < uint32(k) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	e = Q | k<<30
	w = v + -1
	if 0 < w {
		k = e
		l = l + -4
		v = w
		goto t
	}
	if e < 0 {
		goto u
	}
	c = e * (1 - t)
	goto e
c:
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, R, 16803312)
	a = m.M
	goto d
u:
	if uint32(t) < 2 {
		goto c
	}
	x = -2147483648
	if e == x {
		y = x
		goto l
	}
	goto c
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = ab + h
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = g - h
	if G == 0 {
		goto v
	}
	base.MemoryCopy(m, q, q+1, G)
v:
	H = 0
	ad = Fn644(m, l0, g+-1)
	a = m.M
	if ad < H {
		i = H
		goto a
	}
	i = ac<<4 + 20252432
	goto a
}
func Fn942(m *base.Module, l0 int32) int32 {
	a := m.M
	var aE, b, aF, f, R, S, T, aG, aH, aI, p, aJ, q, r, aK, U int32
	var V, c, g, k, s, aL, aM, W, X, aN, aO, aP, aQ, Y, aR, aS int32
	var t, aT, aU, aV, u, Z, aW, aa, aX, h, v, l, w, aY, aZ, ab int32
	var ac, a0, a1, a2, a3, ad, a4, a5, x, a6, a7, a8, y, ae, a9, af int32
	var ag, ah, ai, z, A, ba, aj, bb, bc, bd, ak, be, bf, B, bg, bh int32
	var bi, C, al, D, bj, am, bk, an, d, i, n, E, bl, bm, ao, ap int32
	var bn, bo, bp, bq, aq, br, bs, F, bt, bu, bv, G, ar, bw, as, bx int32
	var j, H, o, I, by, bz, at, au, bA, bB, bC, bD, av, bE, bF, J int32
	var bG, bH, bI, K, aw, bJ, ax, ay, bK, bL, L, N, bM, az, bN, bO int32
	var bP, aA, bQ, bR, O, bS, bT, bU, P, aB, Q, bV, aC, bW, aD, e int32
	aE = m.G0
	b = aE - 16
	m.G0 = b
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0+24))))
	if aF&928 != 0 {
		e = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = l0 + 12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = 4
	aG = *(*int32)(unsafe.Add(a, uint32(S+T)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&T != 0 {
		goto k
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	p = -1
l:
	if p < 1 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	q = aJ + 16
	r = 0
n:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if aK == 20198636 {
		goto o
	}
	U = r + 1
	if p != U {
		q = q + 4
		r = U
		goto n
	}
	V = 1
	if V <= f {
		goto c
	}
	e = V
a:
	m.G0 = b + 16
	return e
b:
	e = 1
	goto a
c:
	d = 0
p:
	i = b + 14
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0+d<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	E = n & 255
	if 232 < uint32(E) {
		goto q
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bl)
d:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if bx != 33 {
		goto r
	}
	j = b + 12
	H = d + -1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0+H<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(o)
	I = o & 255
	if 232 < uint32(I) {
		goto s
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(by)
e:
	ay = 0
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bK != 80 {
		e = ay
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if bL&255 != 7 {
		e = ay
		goto a
	}
r:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0+d<<1+128))))
	N = L & 255
	if uint32(N) < 233 {
		Q = N
		goto f
	}
	switch L&255 + -253 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		O = N
	}
v:
	if O != 237 {
		P = O
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+76)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+d))))
	P = bU
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[10]))))
	if aB != 0 {
		aC = aB
		goto x
	}
	Q = P
f:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[9]))))
	aC = bV
x:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aC&255)+uint32(_consts[11]))))
	aD = bW + 1 + d
	if aD < f {
		d = aD
		goto p
	}
	goto b
m:
	if f < 1 {
		goto b
	}
	goto c
k:
	aI = *(*int32)(unsafe.Add(a, uint32(S+8)))
	p = aI
	goto l
o:
	if f < 1 {
		goto b
	}
	c = 0
y:
	g = b + 14
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0+c<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(k)
	s = k & 255
	if 232 < uint32(s) {
		goto z
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aL)
g:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if aX != 33 {
		goto h
	}
	h = b + 12
	v = c + -1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+v<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(l)
	w = l & 255
	if 232 < uint32(w) {
		goto A
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aY)
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ah != 80 {
		goto B
	}
	if ag == 7 {
		goto h
	}
B:
	ai = 0
	if ah != 81 {
		e = ai
		goto a
	}
	if ag != r {
		e = ai
		goto a
	}
h:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0+c<<1+128))))
	A = z & 255
	if uint32(A) < 233 {
		D = A
		goto j
	}
	switch z&255 + -253 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		B = A
	}
E:
	if B != 237 {
		C = B
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+76)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+c))))
	C = bi
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))))
	if al != 0 {
		am = al
		goto G
	}
	D = C
j:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[9]))))
	am = bj
G:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(am&255)+uint32(_consts[11]))))
	an = bk + 1 + c
	if an < f {
		c = an
		goto y
	}
	goto b
z:
	switch k&255 + -253 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		t = s
	}
J:
	if t != 237 {
		u = t
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+76)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+c))))
	u = aV
K:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))))
	if Z != 0 {
		aa = Z
		goto L
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))))
	aa = aW
L:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
	goto g
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ+68)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Y+c*aR+1))))
	t = aS
	goto J
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	W = 8
	X = *(*int32)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>(uint(W)%32))<<2+W)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X+17))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aP)
	goto g
A:
	switch l&255 + -253 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		x = w
	}
O:
	if x != 237 {
		y = x
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+76)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+v))))
	y = a8
P:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))))
	if ae != 0 {
		af = ae
		goto Q
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))))
	af = a9
Q:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(af)
	goto i
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ad = *(*int32)(unsafe.Add(a, uint32(a3+68)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+v*a4+1))))
	x = a5
	goto O
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ab = 8
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+int32(uint32(l)>>(uint(ab)%32))<<2+ab)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+17))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a2)
	goto i
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ak = *(*int32)(unsafe.Add(a, uint32(bd+68)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak+c*be+1))))
	B = bf
	goto E
D:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aj = 8
	bb = *(*int32)(unsafe.Add(a, uint32(ba+int32(uint32(z)>>(uint(aj)%32))<<2+aj)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	D = bc
	goto j
q:
	switch n&255 + -253 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		F = E
	}
T:
	if F != 237 {
		G = F
		goto U
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+76)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+d))))
	G = bv
U:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[10]))))
	if ar != 0 {
		as = ar
		goto V
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[9]))))
	as = bw
V:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(as)
	goto d
R:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aq = *(*int32)(unsafe.Add(a, uint32(bq+68)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aq+d*br+1))))
	F = bs
	goto T
S:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ao = 8
	ap = *(*int32)(unsafe.Add(a, uint32(bm+int32(uint32(n)>>(uint(ao)%32))<<2+ao)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap+17))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bp)
	goto d
s:
	switch o&255 + -253 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		J = I
	}
Y:
	if J != 237 {
		K = J
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+76)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+H))))
	K = bI
Z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))))
	if aw != 0 {
		ax = aw
		goto aa
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[9]))))
	ax = bJ
aa:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ax)
	goto e
W:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	av = *(*int32)(unsafe.Add(a, uint32(bD+68)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(av+H*bE+1))))
	J = bF
	goto Y
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	at = 8
	au = *(*int32)(unsafe.Add(a, uint32(bz+int32(uint32(o)>>(uint(at)%32))<<2+at)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au+17))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bC)
	goto e
t:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aA = *(*int32)(unsafe.Add(a, uint32(bP+68)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aA+d*bQ+1))))
	O = bR
	goto v
u:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	az = 8
	bN = *(*int32)(unsafe.Add(a, uint32(bM+int32(uint32(L)>>(uint(az)%32))<<2+az)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+16))))
	Q = bO
	goto f
}
func Fn1014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, f, z, h, A, B, C, D, c, k, d, b, E, l, n, o int32
	var p, i, q, F, r, G, s, t, H, I, g, u, J, K, L, v int32
	var j, w, x, e int32
	_ = D
	y = m.G0
	f = y - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = z & 655
	switch h + -1 {
	case 0:
		c = 286
		goto a
	case 1, 4, 5, 6:
		goto c
	case 2:
		goto f
	case 3:
		goto g
	case 7:
		goto h
	default:
	}
	switch h + -128 {
	case 0:
		goto i
	case 1:
		goto c
	case 2:
		goto j
	default:
	}
	if h == 642 {
		goto k
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = Fn4103(m, C, 16839653, f)
	a = m.M
	e = B
b:
	m.G0 = f + 16
	return e
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	b = Fn2624(m, 20158720, d)
	a = m.M
	if b == d {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if E&64 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l+3836)))
	o = n + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	q = b + -4
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p | F&3
	r = l + 3824
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(o))) = i
d:
	if b == 0 {
		e = d
		goto b
	}
	if l0 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	t = Fn12685(m, k)
	a = m.M
	if -1 < t {
		goto l
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, I, 16900328)
	a = m.M
	j = H
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	if j != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = d
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		e = d
		goto b
	}
	Fn2144(m, b)
	a = m.M
	e = d
	goto b
k:
	c = 292
	goto a
f:
	c = 291
	goto a
h:
	c = 290
	goto a
g:
	c = 289
	goto a
j:
	c = 288
	goto a
i:
	c = 287
	goto a
l:
	g = 0
	u = Fn3050(m, k, t, 1, g, g)
	a = m.M
	if u == g {
		v = g
		goto o
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	L = Fn3053(m, K, u, J)
	a = m.M
	v = L
o:
	j = v
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto b
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, v, i, j, k, l, f, n, w, o, x, p, q, y int32
	var z, d, r, A, B, C, s, g, t, u, e int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn2624(m, 20159776, c)
	a = m.M
	if b == c {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if v&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	n = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l | w&3
	o = i + 3824
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = f
b:
	if b == 0 {
		e = c
		goto a
	}
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	q = Fn12685(m, h)
	a = m.M
	if -1 < q {
		goto d
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, z, 16900328)
	a = m.M
	g = y
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	if g != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		e = c
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		e = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return e
d:
	d = 0
	r = Fn3050(m, h, q, 1, d, d)
	a = m.M
	if r == d {
		s = d
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	C = Fn3053(m, B, r, A)
	a = m.M
	s = C
g:
	g = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto a
}
func Fn1043(m *base.Module, l0 int32) {
	a := m.M
	var h, i, g, z, j, k, l, n, A, B, o, C, D, b, p, q int32
	var c, r, s, d, t, u, e, v, w, f, x, y, E, F int32
	h = 0
	i = -4
	g = l0 + i
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	j = z & i
	k = l0 + -8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	n = l + 4
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A&3 | j
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	o = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == h {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if u != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			if w != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = y
			if y != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+160)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, P, b, o, Q, R, S, T, j, u, U, V, W, X, Y, k int32
	var v, e, Z, w, aa, p, x, ab, ac, ad, ae, h, af, l, y, z int32
	var f, g, ag, ah, A, ai, aj, ak, al, am, an, B, C, q, D, E int32
	var F, r, s, ao, ap, G, H, i, aq, ar, as, at, I, J, K, L int32
	var au, av, n, t, N, O, c int32
	_ = Y
	d = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(o+148)))
	if Q == 380 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o+156)))
	if R != 381 {
		c = d
		goto a
	}
	if l2 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(o+12)))
	T = m.G0
	j = T - 16
	m.G0 = j
	u = 1
	if l2 == 0 {
		k = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if U == 20190240 {
		goto e
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	k = 0
c:
	m.G0 = j + 16
	if k != 0 {
		goto d
	}
	c = -1
a:
	m.G0 = b + 48
	return c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 3 < uint32(Z+-2) {
		I = e
		J = e
		K = e
		L = e
		goto g
	}
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	aa = m.G0
	p = aa - w
	m.G0 = p
	x = 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&x != 0 {
		goto h
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ae, 16924280)
	a = m.M
	i = ad
b:
	m.G0 = p + 16
	if i == 0 {
		n = l1
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = ar
	J = aq
	K = as
	L = at
g:
	au = Fn1193(m, l0, b+40, L, K, I, J)
	a = m.M
	if au == 0 {
		c = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = av
i:
	t = -1
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		c = t
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		c = t
		goto a
	}
	Fn2144(m, n)
	a = m.M
	c = t
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if V == 0 {
		k = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = Fn4103(m, X, 16806929, j)
	a = m.M
	k = W
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	af = Fn4245(m, 16864094, h, 2, 5)
	a = m.M
	if af == 0 {
		i = 0
		goto b
	}
	l = 1
	if h < l {
		i = l
		goto b
	}
	y = h & 3
	if uint32(h) < 4 {
		D = 0
		E = b
		goto j
	}
	z = 0
	f = l1 + 28
	g = b
k:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	A = 4
	ai = *(*int32)(unsafe.Add(a, uint32(g+A)))
	aj = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	al = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	B = 16
	C = g + B
	q = z + A
	if h&2147483644 != q {
		z = q
		f = f + B
		g = C
		goto k
	}
	if y == 0 {
		i = l
		goto b
	}
	D = q
	E = C
j:
	F = y
	r = D<<2 + l1 + 16
	s = E
l:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		r = r + G
		s = s + G
		goto l
	}
	i = l
	goto b
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, e, f, s, t, u, g, v, V, w, h, i, x, y, j int32
	var z, k, l, A, B, C, n, D, W, E, o, p, F, G, X, Y int32
	var q, H, Z, aa, I, J, ab, ac, K, c, L, N, O, P, Q, ad int32
	var ae, R, S, af, ag, T, U, ah, ai, aj, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d != 20179100 {
		goto i
	}
	x = 0
j:
	y = 20199428
	if uint32(l2+-4) < 4294967294 {
		b = y
		goto a
	}
	if x != 0 {
		b = y
		goto a
	}
	if l2 != 3 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20179100 {
		goto e
	}
	z = 20179100
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto l
	}
	l = j
m:
	if l != z {
		goto n
	}
	p = 1
f:
	if p != 0 {
		goto e
	}
	c = 20199428
b:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	O = 20150616
	if c == O {
		goto o
	}
	P = O
p:
	return P
i:
	r = 20179100
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto q
	}
	f = d
r:
	if f != r {
		goto s
	}
	i = 1
h:
	x = base.B2i32(i == 0)
	goto j
c:
	i = h
	goto h
q:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if u < 1 {
		h = t
		goto c
	}
	g = e + 16
	v = u
t:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == r {
		goto u
	}
	w = v + -1
	if w == 0 {
		h = t
		goto c
	}
	g = g + 4
	v = w
	goto t
v:
	h = 0
	goto c
s:
	s = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if s != 0 {
		f = s
		goto r
	}
	goto v
u:
	i = 1
	goto h
a:
	return b
k:
	Q = 24
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	if ad != ae {
		b = 20150632
		goto a
	}
	R = 0
	S = 8
	af = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	T = Fn2162(m, af, ag, 2)
	a = m.M
	if T < R {
		b = R
		goto a
	}
	if T == 0 {
		b = 20150632
		goto a
	}
	U = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+U)))
	aj = Fn2159(m, ah, ai, 2)
	a = m.M
	b = aj
	goto a
e:
	F = 20150632
	G = 24
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+G))))
	if X != Y {
		c = F
		goto b
	}
	q = 0
	H = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	I = Fn2162(m, Z, aa, 2)
	a = m.M
	if I < q {
		b = q
		goto a
	}
	if I == 0 {
		c = F
		goto b
	}
	J = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = Fn2159(m, ab, ac, 2)
	a = m.M
	if K == 0 {
		b = q
		goto a
	}
	c = K
	goto b
d:
	p = o
	goto f
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if C < 1 {
		o = B
		goto d
	}
	n = k + 16
	D = C
w:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W == z {
		goto x
	}
	E = D + -1
	if E == 0 {
		o = B
		goto d
	}
	n = n + 4
	D = E
	goto w
y:
	o = 0
	goto d
n:
	A = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if A != 0 {
		l = A
		goto m
	}
	goto y
x:
	p = 1
	goto f
o:
	P = 20150632
	goto p
}
func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, X, d, b, n, Y, e, o, Z, aa, ab, x, y, f, ac, z int32
	var A, ad, B, ae, C, D, af, E, F, G, ag, g, H, I, J, i int32
	var j, p, q, K, L, r, N, O, h, s, P, Q, t, ah, ai, aj int32
	var R, S, ak, u, k, T, v, w, U, V, W, al, c int32
	_ = af
	l = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	b = Fn1899(m, l1, l)
	a = m.M
	if b == l {
		c = l
		goto a
	}
	n = d + 12
	Y = m.G0
	e = Y - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if o == 20193232 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if Z&536870912 != 0 {
		goto b
	}
	aa = Fn2627(m, o, 20193232)
	a = m.M
	if aa != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
g:
	m.G0 = e + 16
	if -1 < p {
		goto k
	}
	q = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		c = q
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		c = q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		c = r
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O == 0 {
		goto c
	}
	c = r
	goto a
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ab != 20225472 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if x != -1 {
		G = x
		goto h
	}
m:
	y = Fn2165(m, l2)
	a = m.M
	if y != -1 {
		G = y
		goto h
	}
	f = Fn4125(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if ac == z {
		goto n
	}
	Fn4105(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
	goto g
h:
	ag = Fn1781(m, b, l2, G, e+12)
	a = m.M
	if ag != -3 {
		goto o
	}
	i = 0
	j = -1
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	p = j
	goto g
n:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if A != 20193232 {
		goto p
	}
	C = 17036955
	D = z
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	af = Fn4103(m, D, C, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
p:
	ad = Fn2627(m, A, 20193232)
	a = m.M
	if ad != 0 {
		goto r
	}
	B = 17036996
s:
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	C = B
	D = ae
	goto q
r:
	B = 17036955
	goto s
o:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		H = 0
		i = H
		j = H
		goto e
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		i = g
		j = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	i = g
	j = I
	goto e
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = al
	goto a
c:
	Fn2144(m, b)
	a = m.M
	goto f
l:
	h = Fn2167(m, l0, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if h != 0 {
		goto t
	}
	s = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = s
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = s
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = s
	goto a
t:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if ah&32 != 0 {
		goto u
	}
	if t == 20193232 {
		goto v
	}
	ai = Fn2627(m, t, 20193232)
	a = m.M
	if ai == 0 {
		goto w
	}
v:
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aj, 16792923)
	a = m.M
	u = -1
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < u {
		goto x
	}
	if 1073741823 < k {
		goto j
	}
	T = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		c = v
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	if V != 0 {
		c = v
		goto a
	}
	Fn2144(m, w)
	a = m.M
	c = v
	goto a
u:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 1
y:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
z:
	ak = Fn1792(m, b, l2, h)
	a = m.M
	u = ak
	goto i
w:
	Fn4147(m, 16960634, 2799)
	a = m.M
	u = -1
	goto i
x:
	if 1073741823 < k {
		goto f
	}
	W = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, U, p, b, d, V, W, X, Y, h, i, Z, aa, A, f, ab int32
	var B, q, c, ac, ad, ae, af, j, k, ag, ah, C, g, ai, D, r int32
	var e, E, F, G, H, s, I, t, J, u, K, L, l, v, aj, N int32
	var O, w, P, x, Q, R, n, y, ak, S, T, o int32
	_, _, _, _ = X, ab, ae, ai
	z = -1
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = int32(uint32(U) >> 3)
	if uint32(p) < uint32(l1) {
		goto h
	}
	b = l1
i:
	d = p - b
	if d < 536870909 {
		goto j
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, W, 16870112)
	a = m.M
	c = V
b:
	if c == 0 {
		o = z
		goto a
	}
	if b < 536870909 {
		goto k
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ad, 16870112)
	a = m.M
	e = ac
c:
	if e != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = z
		goto a
	}
	F = -1
	G = E + F
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		o = F
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return -1
a:
	return o
h:
	b = p
	goto i
j:
	X = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto d
	}
	Y = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if i == Y {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = aa + -1
	Fn2197(m, i)
	a = m.M
	q = i
m:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = d<<3 | base.B2i32(d == 0)
	c = q
	goto b
d:
	if 1 < uint32(d) {
		goto n
	}
	A = 1
o:
	f = Fn2372(m, A<<2+12)
	a = m.M
	if f == 0 {
		ab = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = B + 1
p:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	q = f
	goto m
n:
	A = d
	goto o
l:
	H = l0 + 12
	s = b << 2
	if s == 0 {
		goto q
	}
	base.MemoryCopy(m, e+12, H, s)
q:
	I = d << 2
	if I == 0 {
		goto r
	}
	base.MemoryCopy(m, c+12, H+s, I)
r:
	t = c + 8
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(uint32(J) >> 3)
	if u == 0 {
		goto e
	}
	K = 3
	L = u << 2
	l = 0
	v = u<<(uint(K)%32) | J&K
s:
	aj = *(*int32)(unsafe.Add(a, uint32(t+L+l)))
	if aj != 0 {
		goto t
	}
	N = l + -4
	if L+N != 0 {
		l = N
		v = v + -8
		goto s
	}
	O = 1
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = O
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	w = e + 8
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	x = int32(uint32(P) >> 3)
	if x == 0 {
		goto f
	}
	Q = 3
	R = x << 2
	n = 0
	y = x<<(uint(Q)%32) | P&Q
v:
	ak = *(*int32)(unsafe.Add(a, uint32(w+R+n)))
	if ak != 0 {
		goto w
	}
	S = n + -4
	if R+S != 0 {
		n = S
		y = y + -8
		goto v
	}
	T = 1
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = T
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	o = 0
	goto a
k:
	ae = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto g
	}
	af = 0
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if k == af {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = ah + -1
	Fn2197(m, k)
	a = m.M
	r = k
y:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = b<<3 | base.B2i32(b == 0)
	e = r
	goto c
g:
	if 1 < uint32(b) {
		goto z
	}
	C = 1
A:
	g = Fn2372(m, C<<2+12)
	a = m.M
	if g == 0 {
		ai = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	D = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = D + 1
B:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	r = g
	goto y
z:
	C = b
	goto A
t:
	if l == 0 {
		goto e
	}
	O = v
	goto u
w:
	if n == 0 {
		goto f
	}
	T = y
	goto x
}
func Fn1803(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, j, W, x, k, l, y, z, A, n, B, X, C, o, p int32
	var Y, Z, D, f, aa, ab, ac, ad, E, g, F, c, ae, G, H, d int32
	var I, af, ag, J, ah, K, ai, aj, ak, h, L, q, r, N, s, t int32
	var O, P, Q, u, R, al, S, v, w, am, e, T, an, U, b int32
	_, _ = Y, ac
	V = m.G0
	i = V - 16
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20193232 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if W&536870912 != 0 {
		goto b
	}
	x = 20193232
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto i
	}
	l = j
j:
	if l != x {
		goto k
	}
	p = 1
e:
	if p != 0 {
		goto b
	}
	Y = 0
	Z = m.G0
	D = 16
	f = Z - D
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2698
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = Fn4108(m, aa, ab, 16879944, f)
	a = m.M
	m.G0 = f + D
	b = 0
a:
	m.G0 = i + 16
	return b
b:
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	E = Fn1781(m, l0, 20277264, ad, i+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if g == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F < 1073741824 {
		goto m
	}
	c = g | 1
n:
	if E != -3 {
		goto o
	}
	b = 0
	goto a
c:
	p = o
	goto e
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if A < 1 {
		o = z
		goto c
	}
	n = k + 16
	B = A
p:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X == x {
		goto q
	}
	C = B + -1
	if C == 0 {
		o = z
		goto c
	}
	n = n + 4
	B = C
	goto p
r:
	o = 0
	goto c
k:
	y = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if y != 0 {
		l = y
		goto j
	}
	goto r
q:
	p = 1
	goto e
s:
	q = c & -2
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if r == 20198044 {
		goto t
	}
	N = 20198044
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto u
	}
	t = r
v:
	if t != N {
		goto w
	}
	w = 1
f:
	if w == 0 {
		e = q
		goto x
	}
t:
	am = *(*int32)(unsafe.Add(a, uint32(q+8)))
	e = am
x:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
y:
	if c&1 != 0 {
		b = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	U = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		b = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = e
	goto a
g:
	ae = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(G+56)))
	if H == ae {
		goto z
	}
	d = H
A:
	I = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < I {
		goto B
	}
	if I == 1 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	J = ag & -2
	ah = *(*int32)(unsafe.Add(a, uint32(J+120)))
	if uint32(J+ah<<1+128) <= uint32(af) {
		goto h
	}
B:
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if K != 0 {
		d = K
		goto A
	}
z:
	ai = *(*int32)(unsafe.Add(a, uint32(G+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3844)))
	h = aj
C:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	b = h
	goto a
o:
	if c != 1 {
		goto s
	}
	goto g
l:
	if E != -3 {
		goto g
	}
	b = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	c = g
	goto n
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d+16)))
	h = ak
	goto C
d:
	w = v
	goto f
u:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if Q < 1 {
		v = P
		goto d
	}
	u = s + 16
	R = Q
D:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if al == N {
		goto E
	}
	S = R + -1
	if S == 0 {
		v = P
		goto d
	}
	u = u + 4
	R = S
	goto D
F:
	v = 0
	goto d
w:
	O = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if O != 0 {
		t = O
		goto v
	}
	goto F
E:
	w = 1
	goto f
}
func Fn1858(m *base.Module, l0 int32) {
	a := m.M
	var t, u, v, w, x, aa, o, y, b, c, z, p, A, q, ab, B int32
	var C, ac, ad, ae, D, af, ag, ah, E, r, F, d, G, H, I, s int32
	var ai, J, e, aj, f, K, g, L, N, h, O, P, Q, i, R, j int32
	var S, T, k, U, V, W, ak, al, l, X, am, Y, n, Z, an, ao int32
	var ap int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t {
		v = t
		goto l
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = u
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if w == 0 {
		o = v
		goto m
	}
	x = 0
	Fn1789(m, w, 5, l0, x, x)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aa
m:
	if 1073741823 < o {
		goto a
	}
	y = o + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	z = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	if p == 0 {
		goto n
	}
	A = -4
	q = l0 + A
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	B = ab & A
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	C = p + 4
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac&3 | B
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	D = ae + 3824
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = af + -1
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ag & 1
n:
	if c == 0 {
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if ah != 0 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E == 0 {
		goto p
	}
	r = c + 4
	F = E
q:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	I = F + -1
	if I != 0 {
		r = r + 4
		F = I
		goto q
	}
p:
	Fn2365(m, c)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + -1
	if s != 1 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	J = int32(1) << (uint(ai) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if aj == 0 {
		goto r
	}
	if e < 1 {
		goto d
	}
	f = int32(int64(J)+int64(b)) + 24
	K = e
s:
	g = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	if g == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	Q = K + -1
	if Q != 0 {
		f = f + 8
		K = Q
		goto s
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if ak != 3 {
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if al != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	if 79 < uint32(X) {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Y != 20190240 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	if 79 < uint32(Z) {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = l0
	return
a:
	return
o:
	if b == 0 {
		goto k
	}
	goto j
c:
	goto k
r:
	if e < 1 {
		goto d
	}
	i = int32(int64(J)+int64(b)) + 28
	R = e
v:
	j = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if j == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto i
	}
	Fn2144(m, k)
	a = m.M
i:
	W = R + -1
	if W != 0 {
		i = i + 12
		R = W
		goto v
	}
	goto d
g:
	Fn2365(m, b)
	a = m.M
	goto c
t:
	ap = *(*int32)(unsafe.Add(a, uint32(Y+160)))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, _consts[23]))
	m.T0[ao].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, S, r, s, T, U, V, t, W, bb, X, u, v, Y, Z, aa int32
	var w, x, ab, ac, ad, y, ae, bc, af, z, A, B, ag, C, D, ah int32
	var ai, aj, E, ak, bd, al, F, G, H, am, I, J, an, ao, ap, K int32
	var aq, be, ar, L, N, as, b, at, c, d, au, i, O, av, aw, ax int32
	var ay, bf, az, aA, aB, aC, aD, j, e, aE, k, P, aF, aG, aH, aI int32
	var bg, aJ, aK, aL, aM, aN, f, aO, l, Q, aP, aQ, aR, aS, bh, aT int32
	var aU, aV, aW, aX, g, aY, n, R, aZ, a0, a1, a2, bi, a3, a4, a5 int32
	var a6, a7, h, a8, a9, o, ba, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20213584 {
		goto a
	}
	if q == 20214160 {
		goto a
	}
	S = 20213584
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto w
	}
	s = q
x:
	if s != S {
		goto y
	}
	v = 1
i:
	if v != 0 {
		goto a
	}
	Y = l1 + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = 20214160
	w = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if w != 0 {
		goto z
	}
	x = Z
A:
	if x != aa {
		goto B
	}
	A = 1
j:
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(Y)))
	if B == 20192056 {
		goto a
	}
	ag = 20192056
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto C
	}
	D = B
D:
	if D != ag {
		goto E
	}
	G = 1
k:
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 20192368 {
		goto a
	}
	am = 20192368
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto F
	}
	J = H
G:
	if J != am {
		goto H
	}
	N = 1
l:
	if N == 0 {
		return 20199428
	}
a:
	as = 0
	b = Fn501(m, l0)
	a = m.M
	if b < as {
		p = as
		goto d
	}
	at = 0
	c = Fn501(m, l1)
	a = m.M
	if c < at {
		p = at
		goto d
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2, 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	default:
	}
b:
	o = 20150632
N:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ba + 1
	p = o
d:
	return p
e:
	v = u
	goto i
w:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if V < 1 {
		u = U
		goto e
	}
	t = r + 16
	W = V
O:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if bb == S {
		goto P
	}
	X = W + -1
	if X == 0 {
		u = U
		goto e
	}
	t = t + 4
	W = X
	goto O
Q:
	u = 0
	goto e
y:
	T = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if T != 0 {
		s = T
		goto x
	}
	goto Q
P:
	v = 1
	goto i
f:
	A = z
	goto j
z:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ad < 1 {
		z = ac
		goto f
	}
	y = w + 16
	ae = ad
R:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if bc == aa {
		goto S
	}
	af = ae + -1
	if af == 0 {
		z = ac
		goto f
	}
	y = y + 4
	ae = af
	goto R
T:
	z = 0
	goto f
B:
	ab = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if ab != 0 {
		x = ab
		goto A
	}
	goto T
S:
	A = 1
	goto j
g:
	G = F
	goto k
C:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aj < 1 {
		F = ai
		goto g
	}
	E = C + 16
	ak = aj
U:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if bd == ag {
		goto V
	}
	al = ak + -1
	if al == 0 {
		F = ai
		goto g
	}
	E = E + 4
	ak = al
	goto U
W:
	F = 0
	goto g
E:
	ah = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if ah != 0 {
		D = ah
		goto D
	}
	goto W
V:
	G = 1
	goto k
h:
	N = L
	goto l
F:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ap < 1 {
		L = ao
		goto h
	}
	K = I + 16
	aq = ap
X:
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if be == am {
		goto Y
	}
	ar = aq + -1
	if ar == 0 {
		L = ao
		goto h
	}
	K = K + 4
	aq = ar
	goto X
Z:
	L = 0
	goto h
H:
	an = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if an != 0 {
		J = an
		goto G
	}
	goto Z
Y:
	N = 1
	goto l
m:
	if a9 != 0 {
		o = 20150616
		goto N
	}
	goto b
c:
	a8 = 0
	if h < a8 {
		p = a8
		goto d
	}
	a9 = h
	goto m
n:
	g = Fn571(m, l1)
	a = m.M
	if g != 0 {
		goto aa
	}
	a7 = -1
ab:
	h = a7
	goto c
M:
	if uint32(b) < uint32(c) {
		goto b
	}
	goto n
L:
	if uint32(c) < uint32(b) {
		goto n
	}
	goto b
J:
	if uint32(c) < uint32(b) {
		goto b
	}
	f = Fn571(m, l0)
	a = m.M
	if f != 0 {
		goto ac
	}
	aX = -1
ad:
	h = aX
	goto c
I:
	if uint32(c) <= uint32(b) {
		goto b
	}
	e = Fn571(m, l0)
	a = m.M
	if e != 0 {
		goto ae
	}
	aN = -1
af:
	h = aN
	goto c
K:
	if b != c {
		j = 0
		goto ag
	}
	d = Fn571(m, l0)
	a = m.M
	if d != 0 {
		goto ah
	}
	aD = -1
ai:
	j = aD
ag:
	if l2 != 3 {
		h = j
		goto c
	}
	if j < 0 {
		h = j
		goto c
	}
	a9 = base.B2i32(j == 0)
	goto m
ah:
	au = Fn572(m, d)
	a = m.M
	if au != 0 {
		goto aj
	}
	ay = 1
ak:
	bf = Fn4117(m)
	a = m.M
	if bf != 0 {
		goto al
	}
	az = ay
am:
	aA = az
an:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	aD = aA
	goto ai
aj:
	i = au
ao:
	O = Fn577(m, l1, i)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto p
	}
	Fn2144(m, i)
	a = m.M
p:
	if O <= 0 {
		aA = O
		goto an
	}
	ax = Fn572(m, d)
	a = m.M
	if ax != 0 {
		i = ax
		goto ao
	}
	ay = O
	goto ak
al:
	az = -1
	goto am
ae:
	aE = Fn572(m, e)
	a = m.M
	if aE != 0 {
		goto ap
	}
	aI = 1
aq:
	bg = Fn4117(m)
	a = m.M
	if bg != 0 {
		goto ar
	}
	aJ = aI
as:
	aK = aJ
at:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	aN = aK
	goto af
ap:
	k = aE
au:
	P = Fn577(m, l1, k)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto r
	}
	Fn2144(m, k)
	a = m.M
r:
	if P <= 0 {
		aK = P
		goto at
	}
	aH = Fn572(m, e)
	a = m.M
	if aH != 0 {
		k = aH
		goto au
	}
	aI = P
	goto aq
ar:
	aJ = -1
	goto as
ac:
	aO = Fn572(m, f)
	a = m.M
	if aO != 0 {
		goto av
	}
	aS = 1
aw:
	bh = Fn4117(m)
	a = m.M
	if bh != 0 {
		goto ax
	}
	aT = aS
ay:
	aU = aT
az:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto s
	}
	Fn2144(m, f)
	a = m.M
s:
	aX = aU
	goto ad
av:
	l = aO
aA:
	Q = Fn577(m, l1, l)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto t
	}
	Fn2144(m, l)
	a = m.M
t:
	if Q <= 0 {
		aU = Q
		goto az
	}
	aR = Fn572(m, f)
	a = m.M
	if aR != 0 {
		l = aR
		goto aA
	}
	aS = Q
	goto aw
ax:
	aT = -1
	goto ay
aa:
	aY = Fn572(m, g)
	a = m.M
	if aY != 0 {
		goto aB
	}
	a2 = 1
aC:
	bi = Fn4117(m)
	a = m.M
	if bi != 0 {
		goto aD
	}
	a3 = a2
aE:
	a4 = a3
aF:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto u
	}
	Fn2144(m, g)
	a = m.M
u:
	a7 = a4
	goto ab
aB:
	n = aY
aG:
	R = Fn577(m, l0, n)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto v
	}
	Fn2144(m, n)
	a = m.M
v:
	if R <= 0 {
		a4 = R
		goto aF
	}
	a1 = Fn572(m, g)
	a = m.M
	if a1 != 0 {
		n = a1
		goto aG
	}
	a2 = R
	goto aC
aD:
	a3 = -1
	goto aE
}
func Fn1921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, h, q, r, R, S, s, t, b, u, T, v, w, i, U, V int32
	var W, j, d, X, e, f, Y, Z, x, y, z, k, A, B, c, aa int32
	var ab, ac, ad, C, D, E, F, l, G, ae, H, af, g, n, I, J int32
	var K, L, N, O, o, P, ag, Q, ah int32
	p = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if h&4 == p {
		t = q
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+444)))
	R = *(*int32)(unsafe.Add(a, uint32(r+16)))
	S = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = R + S
	t = q + s<<2 + (s+3)&-4 + 4
g:
	b = Fn4221(m, t, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != p))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
h:
	Fn2197(m, b)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if T&4 == 0 {
		goto b
	}
	Fn1893(m, b, l1)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
i:
	w = 8
	*(*int32)(unsafe.Add(a, uint32(b+w))) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	if l1 == 20191360 {
		goto c
	}
	if l1 == 20191148 {
		goto c
	}
	if l1 != 20191572 {
		j = 0
		goto d
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if U == 0 {
		goto j
	}
	j = i + -1
d:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	if l1 == 20190936 {
		goto k
	}
	if l1 != 20191360 {
		goto l
	}
k:
	d = 20198636
	X = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if f == X {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = Z + -1
	Fn2197(m, f)
	a = m.M
	c = f
n:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = d
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	aa = *(*int32)(unsafe.Add(a, _consts[26]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+85))))
	if ab&64 != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if ad&64 == 0 {
		g = c
		goto a
	}
o:
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	G = c + -4
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ae&3
	H = C + 3824
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	n = c
p:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = n
	if n != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto q
	}
	return 0
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	W = *(*int32)(unsafe.Add(a, uint32(V+16)))
	j = W + -1
	goto d
e:
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	o = b + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	P = b + -4
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ag&3
	Q = K + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	return b
l:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	goto e
a:
	n = g
	goto p
m:
	x = Fn4222(m, 20216096, 2)
	a = m.M
	if x != 0 {
		c = x
		goto n
	}
	y = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = z
	if z != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < A {
		g = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = B
	if B != 0 {
		g = k
		goto a
	}
	Fn2144(m, d)
	a = m.M
	g = k
	goto a
q:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn1966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, h, i, j, k, ai, aj, w, x, y, p, z, A, c, ak, al int32
	var am, an, B, C, D, E, q, F, ao, G, ap, l, d, H, I, r int32
	var J, K, aq, ar, L, N, e, O, as, P, Q, n, R, s, S, T int32
	var at, au, U, V, f, W, av, X, b, Y, Z, o, aa, t, aw, ax int32
	var ab, ac, ad, ae, af, u, ag, ay, ah, az, g int32
	v = 6
	if l1&v != v {
		goto g
	}
	h = 0
	i = 20198636
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	if k == h {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))) = aj + -1
	Fn2197(m, k)
	a = m.M
	c = k
i:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	ak = *(*int32)(unsafe.Add(a, _consts[26]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+85))))
	if al&64 != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[26]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+85))))
	if an&64 == 0 {
		l = c
		goto a
	}
j:
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	F = c + -4
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ao&3
	G = B + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	d = c
k:
	if d == 0 {
		g = h
		goto b
	}
	H = 20194160
	I = 0
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	if r&4 == I {
		N = J
		goto l
	}
	K = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = *(*int32)(unsafe.Add(a, uint32(K+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = aq + ar
	N = J + L<<2 + (L+3)&-4 + 4
l:
	e = Fn4221(m, N, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != I))<<3)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = H
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = O + 1
m:
	Fn2197(m, e)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if as&4 == 0 {
		goto c
	}
	Fn1893(m, e, H)
	a = m.M
c:
	if e == 0 {
		goto n
	}
	X = d
	b = e
o:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = X
	if l1&1 != 0 {
		goto p
	}
	Y = 32
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	if Z != 0 {
		goto r
	}
	t = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = t
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ax
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ab {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + 1
s:
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = b + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = u
	ag = b + -4
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | ay&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	ah = ac + 3824
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = u
	g = b
b:
	return g
g:
	n = 0
	R = 20194160
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	if s&4 == n {
		V = S
		goto t
	}
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	at = *(*int32)(unsafe.Add(a, uint32(T+16)))
	au = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = at + au
	V = S + U<<2 + (U+3)&-4 + 4
t:
	f = Fn4221(m, V, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != n))<<3)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = R
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < W {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = W + 1
u:
	Fn2197(m, f)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if av&4 == 0 {
		goto e
	}
	Fn1893(m, f, R)
	a = m.M
e:
	if f == 0 {
		g = n
		goto b
	}
	X = n
	b = f
	goto o
a:
	d = l
	goto k
h:
	w = Fn4222(m, 20216096, 2)
	a = m.M
	if w != 0 {
		c = w
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = y
	if y != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	p = 0
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < z {
		l = p
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = A
	if A != 0 {
		l = p
		goto a
	}
	Fn2144(m, i)
	a = m.M
	l = p
	goto a
n:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		g = h
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		g = h
		goto b
	}
	Fn2144(m, d)
	a = m.M
	return 0
r:
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		t = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	t = o
	goto d
p:
	Y = 36
	goto q
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, o, ab, p, i, v, q, w, ac, f, b, ad, ae, g, r, af int32
	var ag, ah, x, y, k, h, ai, z, A, aj, B, ak, C, D, al, E int32
	var F, G, am, an, c, l, ao, H, ap, I, j, J, K, s, aq, ar int32
	var L, N, as, at, O, P, Q, e, R, S, au, av, aw, t, T, ax int32
	var ay, n, u, U, V, W, X, az, Y, aA, Z, d int32
	_, _, _, _ = al, am, au, aw
	aa = m.G0
	o = aa - 16
	m.G0 = o
	if l3 == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	p = ab + l2
g:
	i = 0
	v = Fn4244(m, l1, l2, i, l3, 20195248, 1, 2, i, i, o+8)
	a = m.M
	if v == i {
		d = i
		goto a
	}
	q = v
	w = p
l:
	if w == 1 {
		f = 20198636
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q+4)))
	f = ac
m:
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ad != 20193912 {
		goto n
	}
	ae = m.G0
	g = ae - 16
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 20193232 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if af&536870912 != 0 {
		goto d
	}
	ag = Fn2627(m, r, 20193232)
	a = m.M
	if ag != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	c = 0
b:
	m.G0 = g + 16
	if c != 0 {
		goto o
	}
	l = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if H == l {
		I = l
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ap
p:
	if I != 0 {
		d = l
		goto a
	}
	j = Fn2165(m, b)
	a = m.M
	if j == -1 {
		d = l
		goto a
	}
	J = Fn1808(m, l0, b, f, j)
	a = m.M
	if J != 0 {
		n = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
q:
	s = Fn1960(m, l0, b, j)
	a = m.M
	if -1 < s {
		goto r
	}
	aq = Fn4117(m)
	a = m.M
	if aq != 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4111(m, ar, b)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	av = Fn4125(m)
	a = m.M
	aw = Fn1814(m, l0, b, j)
	a = m.M
	Fn4131(m, av)
	a = m.M
	u = -1
h:
	if u < 0 {
		d = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
f:
	d = f
a:
	m.G0 = o + 16
	return d
k:
	if l1 == 0 {
		p = l2
		goto g
	}
	if 2 <= uint32(l2+-1) {
		p = l2
		goto g
	}
	q = l1
	w = l2
	goto l
n:
	W = 0
	X = Fn577(m, l0, b)
	a = m.M
	if X < W {
		d = W
		goto a
	}
	if X == 0 {
		goto t
	}
	az = Fn504(m, l0, b)
	a = m.M
	d = az
	goto a
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
	d = c
	goto a
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ah != 20225472 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x != -1 {
		G = x
		goto i
	}
u:
	y = Fn2165(m, b)
	a = m.M
	if y != -1 {
		G = y
		goto i
	}
	k = 0
	h = Fn4125(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if ai == z {
		goto v
	}
	Fn4105(m, h)
	a = m.M
	c = k
	goto b
i:
	am = Fn1781(m, l0, b, G, g+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = an
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 20193232 {
		goto w
	}
	C = 17036955
	D = z
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	al = Fn4103(m, D, C, g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		c = k
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		c = k
		goto b
	}
	Fn2144(m, h)
	a = m.M
	c = k
	goto b
w:
	aj = Fn2627(m, A, 20193232)
	a = m.M
	if aj != 0 {
		goto y
	}
	B = 17036996
z:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	C = B
	D = ak
	goto x
y:
	B = 17036955
	goto z
c:
	u = n
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e+4))) = j
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = t
	if t != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = e
C:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = e
	T = l0 + 52
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(ay+s<<2))) = e
	n = 0
	goto c
r:
	as = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	at = *(*int32)(unsafe.Add(a, uint32(as+s<<2)))
	if at == 0 {
		goto D
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		n = O
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		n = O
		goto c
	}
	Fn2144(m, b)
	a = m.M
	u = 0
	goto h
D:
	e = Fn2362(m, 16)
	a = m.M
	if e != 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	au = Fn4137(m)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = e
	goto C
t:
	Y = 0
	aA = Fn510(m, l0, b, f)
	a = m.M
	if aA < Y {
		d = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	goto f
}
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, f, A, B, i, j, d, k, l, b, n, C, o, p, q int32
	var r, g, s, D, t, h, u, E, c, F, G, H, I, J, v, w int32
	var K, x, y, L int32
	z = 20196468
	e = l2 * 3
	if -1 < e {
		f = 0
		A = *(*int32)(unsafe.Add(a, _consts[33]))
		B = *(*int32)(unsafe.Add(a, _consts[34]))
		i = 3
		j = *(*int32)(unsafe.Add(a, _consts[35]))
		d = Fn4221(m, (A+B*e+i)&-4, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != f))<<(uint(i)%32))
		a = m.M
		if d == f {
			l = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(d+4))) = z
			k = *(*int32)(unsafe.Add(a, _consts[36]))
			if 1073741823 < k {
			} else {
				*(*int32)(unsafe.Add(a, _consts[36])) = k + 1
			}
			Fn2197(m, d)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(d+8))) = e
			l = d
		}
		b = l
	} else {
		Fn4147(m, 16961392, 2056)
		a = m.M
		b = 0
	}
	if b == 0 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		n = b + 12
		*(*int64)(unsafe.Add(a, uint32(n))) = -4294967296
		C = 0
		o = *(*int32)(unsafe.Add(a, _consts[13]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		g = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = g
		s = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(s)))
		t = 3
		*(*int32)(unsafe.Add(a, uint32(s))) = r | D&t
		*(*int32)(unsafe.Add(a, uint32(b+72))) = C
		h = b + 76
		*(*int32)(unsafe.Add(a, uint32(b+56))) = h
		*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
		*(*int32)(unsafe.Add(a, uint32(b+64))) = h + l2<<(uint(t)%32)
		*(*int32)(unsafe.Add(a, uint32(b+60))) = h + l2<<2
		u = o + 3824
		E = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(g))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = g
		if l1 != 0 {
			c = l1
		} else {
			c = l0 + 16
		}
		F = *(*int32)(unsafe.Add(a, uint32(c+4)))
		*(*int32)(unsafe.Add(a, uint32(b+32))) = F
		G = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(b+28))) = G
		H = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(b+36))) = H
		I = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(b+40))) = I
		J = *(*int32)(unsafe.Add(a, uint32(c+16)))
		*(*int32)(unsafe.Add(a, uint32(b+44))) = J
		v = *(*int32)(unsafe.Add(a, uint32(c+24)))
		if v != 0 {
			w = v
		} else {
			w = 16993976
		}
		*(*int32)(unsafe.Add(a, uint32(b+52))) = w
		K = *(*int32)(unsafe.Add(a, uint32(c+40)))
		*(*int32)(unsafe.Add(a, uint32(b+68))) = K
		x = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < x {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
		}
		*(*int32)(unsafe.Add(a, uint32(n))) = l0
		y = l0 + 12
		L = *(*int32)(unsafe.Add(a, uint32(y)))
		*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
	}
	return b
}
func Fn2052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, d, b, n, P, o, f, p, v, w, x, y, z, q, A, B int32
	var r, C, D, E, s, Q, c, F, G, R, j, k, S, T, h, U int32
	var H, l, I, J, g, V, K, L, t, u, N, i, e int32
	_, _ = U, V
	O = m.G0
	d = O - 16
	m.G0 = d
	b = Fn571(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	e = 0
a:
	m.G0 = d + 16
	return e
i:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	P = Fn597(m, b, d+12)
	a = m.M
	if P == n {
		c = n
		goto d
	}
	o = 0
j:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto k
	}
	p = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		e = p
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w == 0 {
		E = p
		goto e
	}
	e = p
	goto a
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if 1029 < uint32(c+5) {
		goto l
	}
	i = c<<4 + 20252432
b:
	e = i
	goto a
m:
	c = s
	goto d
g:
	Q = Fn597(m, b, d+12)
	a = m.M
	if Q != 0 {
		o = s
		goto j
	}
	goto m
c:
	s = o + 1
	goto g
e:
	Fn2144(m, b)
	a = m.M
	e = E
	goto a
k:
	if f != l1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
n:
	z = Fn2162(m, f, l1, 2)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	if B != 0 {
		goto h
	}
	Fn2144(m, q)
	a = m.M
h:
	if 1 <= z {
		goto c
	}
	if -1 < z {
		s = o
		goto g
	}
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		e = r
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		e = r
		goto a
	}
	E = r
	goto e
l:
	if 2147483646 < uint32(c+1073741823) {
		goto o
	}
	R = 0
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if k == R {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = S
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = T + -1
	Fn2197(m, k)
	a = m.M
	l = k
q:
	I = c >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c ^ I - I
	J = 8
	*(*int32)(unsafe.Add(a, uint32(l+J))) = int32(uint32(c)>>30)&2 | J
	i = l
	goto b
o:
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto r
	}
	V = Fn4137(m)
	a = m.M
	i = 0
	goto b
p:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		U = Fn4137(m)
		a = m.M
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	H = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = H + 1
s:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto q
r:
	K = c >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = L + 1
t:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(c)>>30)&2 | 16
	t = g + 12
	u = c ^ K - K
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = u & 1073741823
	N = int32(uint32(u) >> 30)
	if N != 0 {
		t = t + 4
		u = N
		goto u
	}
	i = g
	goto b
}
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, k, u, l, v, e, n, o, f, g, w, h, x, y, z int32
	var T, A, p, B, C, D, q, E, r, b, F, G, U, V, W, H int32
	var X, I, J, K, i, j, L, N, O, P, d, Q, R, s int32
	var S int64
	t = int32(uint32(l3) >> 5)
	c = l3 & 31
	if 32 < uint32(c+l2) {
		k = l0 + t<<2
		u = *(*int32)(unsafe.Add(a, uint32(k)))
		l = -1
		v = 32 - c
		if c != 0 {
			e = int32(int64(l<<(uint(v)%32))^int64(l)) << (uint(c) % 32)
		} else {
			e = l
		}
		*(*int32)(unsafe.Add(a, uint32(k))) = u & (e ^ -1)
		n = base.B2i32(u&e == e)
		o = k + 4
		f = l2 - v
		g = int32(uint32(f) >> 5)
		if g == 0 {
			i = o
			j = n
		} else {
			w = g & 3
			if w == 0 {
				q = o
				E = g
				r = n
			} else {
				h = o
				x = g
				y = n
				z = w
				for {
					T = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(h))) = 0
					A = h + 4
					p = -1
					B = x + p
					C = base.B2i32(T == p) & y
					D = z + p
					if D != 0 {
						h = A
						x = B
						y = C
						z = D
						continue
					}
					break
					break
				}
				q = A
				E = B
				r = C
			}
			if uint32(f) < 128 {
				i = q
				j = r
			} else {
				b = q
				F = E
				G = r
				for {
					U = *(*int32)(unsafe.Add(a, uint32(b+4)))
					V = *(*int32)(unsafe.Add(a, uint32(b)))
					S = 0
					*(*int64)(unsafe.Add(a, uint32(b))) = S
					W = *(*int32)(unsafe.Add(a, uint32(b+12)))
					H = b + 8
					X = *(*int32)(unsafe.Add(a, uint32(H)))
					*(*int64)(unsafe.Add(a, uint32(H))) = S
					I = base.B2i32(V&(U&(W&X)) == -1) & G
					J = b + 16
					K = F + -4
					if K != 0 {
						b = J
						F = K
						G = I
						continue
					}
					break
					break
				}
				i = J
				j = I
			}
		}
		if f&31 == 0 {
			s = j
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(i)))
			N = -1
			O = N << (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(i))) = L & O
			s = base.B2i32(int32(int64(L)|int64(O)) == N) & j
		}
	} else {
		if 31 < uint32(l2) {
			d = -1
		} else {
			if l2 != 0 {
				P = -1
				d = int32(int64(P<<(uint(l2)%32))^int64(P)) << (uint(c) % 32)
			} else {
				d = 0
			}
		}
		Q = l0 + t<<2
		R = *(*int32)(unsafe.Add(a, uint32(Q)))
		*(*int32)(unsafe.Add(a, uint32(Q))) = R & (d ^ -1)
		s = base.B2i32(R&d == d)
	}
	return s & 1
}
func Fn2280(m *base.Module) {
	a := m.M
	var d7, d8, d9, o, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, aq, ar, as, at, au, av, aw, ax, p, q, r int32
	var s, ay, az, aA, aB, aC, aD, b, aE, aF, c, aG, aH, aI, aJ, aK int32
	var aL, aM, d, aN, aO, e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, t, u, v, a7, a8, a9, ba, bb int32
	var bc, bd, be, w, x, y, bf, bg, bh, bi, bj, bk, bl, z, A, B int32
	var bm, bn, bo, bp, bq, br, C, D, E, bs, bt, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, bu, bv, eE, bw, bx, eF, by, bz int32
	var bA, bB, bC, bD, eG, F, G, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var H, I, J, K, bM, bN, bO, bP, bQ, bR, f, bS, bT, g, bU, bV int32
	var bW, bX, bY, bZ, b0, h, b1, b2, i, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, L, N, O, cl, cm int32
	var cn, co, cp, cq, cr, cs, P, Q, R, ct, cu, cv, cw, cx, cy, cz int32
	var S, T, U, cA, cB, cC, cD, cE, cF, V, W, X, cG, cH, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, cI, cJ, fb, cK, cL int32
	var fc, cM, cN, cO, cP, cQ, cR, fd, Y, Z, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, aa, ab, ac, ad, c0, c1, c2, c3, c4, c5, j, c6, c7 int32
	var k, c8, c9, da, db, dc, dd, de, l, df, dg, n, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, ae, af int32
	var ag, dz, dA, dB, dC, dD, dE, dF, dG, ah, ai, aj, dH, dI, dJ, dK int32
	var dL, dM, dN, ak, al, am, dO, dP, dQ, dR, dS, dT, an, ao, ap, dU int32
	var dV, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, dW, dX int32
	var fI, dY, dZ, fJ, d0, d1, d2, d3, d4, d5, fK, d6, fL int32
	_, _, _, _, _, _, _, _, _, _, _ = d8, ea, eD, eE, eH, fa, fb, fe, fH, fI, fL
	d7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if d7 != 0 {
	} else {
		d8 = 0
		*(*int32)(unsafe.Add(a, _consts[37])) = 1
		*(*int32)(unsafe.Add(a, _consts[38])) = 20203648
		Fn2284(m, 20203740)
		a = m.M
		d9 = *(*int32)(unsafe.Add(a, _consts[39]))
		o = d9
		for {
			if 0 < o {
				bA = o
			} else {
				ea = 20203740
				eb = *(*int32)(unsafe.Add(a, _consts[40]))
				ec = *(*int32)(unsafe.Add(a, _consts[41]))
				ed = *(*int32)(unsafe.Add(a, _consts[42]))
				ee = *(*int32)(unsafe.Add(a, _consts[43]))
				ef = *(*int32)(unsafe.Add(a, _consts[44]))
				eg = *(*int32)(unsafe.Add(a, _consts[45]))
				eh = *(*int32)(unsafe.Add(a, _consts[46]))
				ei = *(*int32)(unsafe.Add(a, _consts[47]))
				ej = *(*int32)(unsafe.Add(a, _consts[48]))
				ek = *(*int32)(unsafe.Add(a, _consts[49]))
				el = *(*int32)(unsafe.Add(a, _consts[50]))
				em = *(*int32)(unsafe.Add(a, _consts[51]))
				en = *(*int32)(unsafe.Add(a, _consts[52]))
				eo = *(*int32)(unsafe.Add(a, _consts[53]))
				ep = *(*int32)(unsafe.Add(a, _consts[54]))
				eq = *(*int32)(unsafe.Add(a, _consts[55]))
				aq = eb
				ar = ec
				as = ed
				at = ee
				au = ef
				av = eg
				aw = eh
				ax = ei
				p = ej
				q = ek
				r = el
				s = em
				ay = en
				az = eo
				aA = ep
				aB = eq
				aC = -2
				for {
					aD = ay + p
					b = 16
					aE = base.I32_rotl(aq^aD, b)
					aF = aE + au
					c = 12
					aG = base.I32_rotl(aF^p, c)
					aH = aG + aD
					aI = aB + s
					aJ = base.I32_rotl(at^aI, b)
					aK = aJ + ax
					aL = base.I32_rotl(aK^s, c)
					aM = aL + aI
					d = 8
					aN = base.I32_rotl(aM^aJ, d)
					aO = aN + aK
					e = 7
					aP = base.I32_rotl(aO^aL, e)
					aQ = aH + aP
					aR = az + q
					aS = base.I32_rotl(ar^aR, b)
					aT = aS + av
					aU = base.I32_rotl(aT^q, c)
					aV = aU + aR
					aW = base.I32_rotl(aV^aS, d)
					aX = base.I32_rotl(aQ^aW, b)
					aY = aA + r
					aZ = base.I32_rotl(as^aY, b)
					a0 = aZ + aw
					a1 = base.I32_rotl(a0^r, c)
					a2 = a1 + aY
					a3 = base.I32_rotl(a2^aZ, d)
					a4 = a3 + a0
					a5 = aX + a4
					a6 = base.I32_rotl(a5^aP, c)
					t = a6 + aQ
					u = base.I32_rotl(t^aX, d)
					v = u + a5
					a7 = base.I32_rotl(v^a6, e)
					a8 = base.I32_rotl(aH^aE, d)
					a9 = a8 + aF
					ba = base.I32_rotl(a9^aG, e)
					bb = ba + aV
					bc = base.I32_rotl(bb^a3, b)
					bd = bc + aO
					be = base.I32_rotl(bd^ba, c)
					w = be + bb
					x = base.I32_rotl(w^bc, d)
					y = x + bd
					bf = base.I32_rotl(y^be, e)
					bg = aW + aT
					bh = base.I32_rotl(bg^aU, e)
					bi = bh + a2
					bj = base.I32_rotl(bi^aN, b)
					bk = a9 + bj
					bl = base.I32_rotl(bk^bh, c)
					z = bl + bi
					A = base.I32_rotl(z^bj, d)
					B = A + bk
					bm = base.I32_rotl(B^bl, e)
					bn = base.I32_rotl(a4^a1, e)
					bo = bn + aM
					bp = base.I32_rotl(a8^bo, b)
					bq = bp + bg
					br = base.I32_rotl(bq^bn, c)
					C = br + bo
					D = base.I32_rotl(C^bp, d)
					E = D + bq
					bs = base.I32_rotl(E^br, e)
					bt = aC + 2
					if uint32(bt) < 18 {
						aq = D
						ar = u
						as = x
						at = A
						au = B
						av = E
						aw = v
						ax = y
						p = bf
						q = bm
						r = bs
						s = a7
						ay = t
						az = w
						aA = z
						aB = C
						aC = bt
						continue
					}
					break
					break
				}
				er = *(*int32)(unsafe.Add(a, _consts[55]))
				*(*int32)(unsafe.Add(a, _consts[56])) = er + C
				es = *(*int32)(unsafe.Add(a, _consts[54]))
				*(*int32)(unsafe.Add(a, _consts[57])) = es + z
				et = *(*int32)(unsafe.Add(a, _consts[53]))
				*(*int32)(unsafe.Add(a, _consts[58])) = et + w
				eu = *(*int32)(unsafe.Add(a, _consts[52]))
				*(*int32)(unsafe.Add(a, _consts[59])) = eu + t
				ev = *(*int32)(unsafe.Add(a, _consts[51]))
				*(*int32)(unsafe.Add(a, _consts[60])) = ev + a7
				ew = *(*int32)(unsafe.Add(a, _consts[50]))
				*(*int32)(unsafe.Add(a, _consts[61])) = ew + bs
				ex = *(*int32)(unsafe.Add(a, _consts[49]))
				*(*int32)(unsafe.Add(a, _consts[62])) = ex + bm
				ey = *(*int32)(unsafe.Add(a, _consts[48]))
				*(*int32)(unsafe.Add(a, _consts[63])) = ey + bf
				ez = *(*int32)(unsafe.Add(a, _consts[47]))
				*(*int32)(unsafe.Add(a, _consts[64])) = ez + y
				eA = *(*int32)(unsafe.Add(a, _consts[46]))
				*(*int32)(unsafe.Add(a, _consts[65])) = eA + v
				*(*int32)(unsafe.Add(a, _consts[39])) = 16
				eB = *(*int32)(unsafe.Add(a, _consts[45]))
				*(*int32)(unsafe.Add(a, _consts[66])) = eB + E
				eC = *(*int32)(unsafe.Add(a, _consts[44]))
				*(*int32)(unsafe.Add(a, _consts[67])) = eC + B
				eD = 20203788
				bu = *(*int32)(unsafe.Add(a, _consts[43]))
				bv = bu + 1
				*(*int32)(unsafe.Add(a, _consts[43])) = bv
				*(*int32)(unsafe.Add(a, _consts[68])) = bu + A
				eE = 20203792
				bw = *(*int32)(unsafe.Add(a, _consts[42]))
				*(*int32)(unsafe.Add(a, _consts[69])) = bw + x
				bx = *(*int32)(unsafe.Add(a, _consts[41]))
				*(*int32)(unsafe.Add(a, _consts[70])) = bx + u
				eF = *(*int32)(unsafe.Add(a, _consts[40]))
				*(*int32)(unsafe.Add(a, _consts[71])) = eF + D
				if bv != 0 {
				} else {
					by = bw + 1
					*(*int32)(unsafe.Add(a, _consts[42])) = by
					if by != 0 {
					} else {
						*(*int32)(unsafe.Add(a, _consts[41])) = bx + 1
					}
				}
				bz = 16
				*(*int32)(unsafe.Add(a, _consts[39])) = bz
				bA = bz
			}
			bB = (16 - bA) << 2
			bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[56])))
			bD = 0
			*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[56]))) = bD
			eG = *(*int32)(unsafe.Add(a, _consts[39]))
			F = eG + -1
			*(*int32)(unsafe.Add(a, _consts[39])) = F
			if bC == bD {
				o = F
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, _consts[37])) = bC
		G = F
		for {
			if 0 < G {
				cO = G
			} else {
				eH = 20203740
				eI = *(*int32)(unsafe.Add(a, _consts[40]))
				eJ = *(*int32)(unsafe.Add(a, _consts[41]))
				eK = *(*int32)(unsafe.Add(a, _consts[42]))
				eL = *(*int32)(unsafe.Add(a, _consts[43]))
				eM = *(*int32)(unsafe.Add(a, _consts[44]))
				eN = *(*int32)(unsafe.Add(a, _consts[45]))
				eO = *(*int32)(unsafe.Add(a, _consts[46]))
				eP = *(*int32)(unsafe.Add(a, _consts[47]))
				eQ = *(*int32)(unsafe.Add(a, _consts[48]))
				eR = *(*int32)(unsafe.Add(a, _consts[49]))
				eS = *(*int32)(unsafe.Add(a, _consts[50]))
				eT = *(*int32)(unsafe.Add(a, _consts[51]))
				eU = *(*int32)(unsafe.Add(a, _consts[52]))
				eV = *(*int32)(unsafe.Add(a, _consts[53]))
				eW = *(*int32)(unsafe.Add(a, _consts[54]))
				eX = *(*int32)(unsafe.Add(a, _consts[55]))
				bE = eI
				bF = eJ
				bG = eK
				bH = eL
				bI = eM
				bJ = eN
				bK = eO
				bL = eP
				H = eQ
				I = eR
				J = eS
				K = eT
				bM = eU
				bN = eV
				bO = eW
				bP = eX
				bQ = -2
				for {
					bR = bM + H
					f = 16
					bS = base.I32_rotl(bE^bR, f)
					bT = bS + bI
					g = 12
					bU = base.I32_rotl(bT^H, g)
					bV = bU + bR
					bW = bP + K
					bX = base.I32_rotl(bH^bW, f)
					bY = bX + bL
					bZ = base.I32_rotl(bY^K, g)
					b0 = bZ + bW
					h = 8
					b1 = base.I32_rotl(b0^bX, h)
					b2 = b1 + bY
					i = 7
					b3 = base.I32_rotl(b2^bZ, i)
					b4 = bV + b3
					b5 = bN + I
					b6 = base.I32_rotl(bF^b5, f)
					b7 = b6 + bJ
					b8 = base.I32_rotl(b7^I, g)
					b9 = b8 + b5
					ca = base.I32_rotl(b9^b6, h)
					cb = base.I32_rotl(b4^ca, f)
					cc = bO + J
					cd = base.I32_rotl(bG^cc, f)
					ce = cd + bK
					cf = base.I32_rotl(ce^J, g)
					cg = cf + cc
					ch = base.I32_rotl(cg^cd, h)
					ci = ch + ce
					cj = cb + ci
					ck = base.I32_rotl(cj^b3, g)
					L = ck + b4
					N = base.I32_rotl(L^cb, h)
					O = N + cj
					cl = base.I32_rotl(O^ck, i)
					cm = base.I32_rotl(bV^bS, h)
					cn = cm + bT
					co = base.I32_rotl(cn^bU, i)
					cp = co + b9
					cq = base.I32_rotl(cp^ch, f)
					cr = cq + b2
					cs = base.I32_rotl(cr^co, g)
					P = cs + cp
					Q = base.I32_rotl(P^cq, h)
					R = Q + cr
					ct = base.I32_rotl(R^cs, i)
					cu = ca + b7
					cv = base.I32_rotl(cu^b8, i)
					cw = cv + cg
					cx = base.I32_rotl(cw^b1, f)
					cy = cn + cx
					cz = base.I32_rotl(cy^cv, g)
					S = cz + cw
					T = base.I32_rotl(S^cx, h)
					U = T + cy
					cA = base.I32_rotl(U^cz, i)
					cB = base.I32_rotl(ci^cf, i)
					cC = cB + b0
					cD = base.I32_rotl(cm^cC, f)
					cE = cD + cu
					cF = base.I32_rotl(cE^cB, g)
					V = cF + cC
					W = base.I32_rotl(V^cD, h)
					X = W + cE
					cG = base.I32_rotl(X^cF, i)
					cH = bQ + 2
					if uint32(cH) < 18 {
						bE = W
						bF = N
						bG = Q
						bH = T
						bI = U
						bJ = X
						bK = O
						bL = R
						H = ct
						I = cA
						J = cG
						K = cl
						bM = L
						bN = P
						bO = S
						bP = V
						bQ = cH
						continue
					}
					break
					break
				}
				eY = *(*int32)(unsafe.Add(a, _consts[55]))
				*(*int32)(unsafe.Add(a, _consts[56])) = eY + V
				eZ = *(*int32)(unsafe.Add(a, _consts[54]))
				*(*int32)(unsafe.Add(a, _consts[57])) = eZ + S
				e0 = *(*int32)(unsafe.Add(a, _consts[53]))
				*(*int32)(unsafe.Add(a, _consts[58])) = e0 + P
				e1 = *(*int32)(unsafe.Add(a, _consts[52]))
				*(*int32)(unsafe.Add(a, _consts[59])) = e1 + L
				e2 = *(*int32)(unsafe.Add(a, _consts[51]))
				*(*int32)(unsafe.Add(a, _consts[60])) = e2 + cl
				e3 = *(*int32)(unsafe.Add(a, _consts[50]))
				*(*int32)(unsafe.Add(a, _consts[61])) = e3 + cG
				e4 = *(*int32)(unsafe.Add(a, _consts[49]))
				*(*int32)(unsafe.Add(a, _consts[62])) = e4 + cA
				e5 = *(*int32)(unsafe.Add(a, _consts[48]))
				*(*int32)(unsafe.Add(a, _consts[63])) = e5 + ct
				e6 = *(*int32)(unsafe.Add(a, _consts[47]))
				*(*int32)(unsafe.Add(a, _consts[64])) = e6 + R
				e7 = *(*int32)(unsafe.Add(a, _consts[46]))
				*(*int32)(unsafe.Add(a, _consts[65])) = e7 + O
				*(*int32)(unsafe.Add(a, _consts[39])) = 16
				e8 = *(*int32)(unsafe.Add(a, _consts[45]))
				*(*int32)(unsafe.Add(a, _consts[66])) = e8 + X
				e9 = *(*int32)(unsafe.Add(a, _consts[44]))
				*(*int32)(unsafe.Add(a, _consts[67])) = e9 + U
				fa = 20203788
				cI = *(*int32)(unsafe.Add(a, _consts[43]))
				cJ = cI + 1
				*(*int32)(unsafe.Add(a, _consts[43])) = cJ
				*(*int32)(unsafe.Add(a, _consts[68])) = cI + T
				fb = 20203792
				cK = *(*int32)(unsafe.Add(a, _consts[42]))
				*(*int32)(unsafe.Add(a, _consts[69])) = cK + Q
				cL = *(*int32)(unsafe.Add(a, _consts[41]))
				*(*int32)(unsafe.Add(a, _consts[70])) = cL + N
				fc = *(*int32)(unsafe.Add(a, _consts[40]))
				*(*int32)(unsafe.Add(a, _consts[71])) = fc + W
				if cJ != 0 {
				} else {
					cM = cK + 1
					*(*int32)(unsafe.Add(a, _consts[42])) = cM
					if cM != 0 {
					} else {
						*(*int32)(unsafe.Add(a, _consts[41])) = cL + 1
					}
				}
				cN = 16
				*(*int32)(unsafe.Add(a, _consts[39])) = cN
				cO = cN
			}
			cP = (16 - cO) << 2
			cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[56])))
			cR = 0
			*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[56]))) = cR
			fd = *(*int32)(unsafe.Add(a, _consts[39]))
			Y = fd + -1
			*(*int32)(unsafe.Add(a, _consts[39])) = Y
			if cQ == cR {
				G = Y
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, _consts[72])) = cQ
		Z = Y
		for {
			if 0 < Z {
				d2 = Z
			} else {
				fe = 20203740
				ff = *(*int32)(unsafe.Add(a, _consts[40]))
				fg = *(*int32)(unsafe.Add(a, _consts[41]))
				fh = *(*int32)(unsafe.Add(a, _consts[42]))
				fi = *(*int32)(unsafe.Add(a, _consts[43]))
				fj = *(*int32)(unsafe.Add(a, _consts[44]))
				fk = *(*int32)(unsafe.Add(a, _consts[45]))
				fl = *(*int32)(unsafe.Add(a, _consts[46]))
				fm = *(*int32)(unsafe.Add(a, _consts[47]))
				fn = *(*int32)(unsafe.Add(a, _consts[48]))
				fo = *(*int32)(unsafe.Add(a, _consts[49]))
				fp = *(*int32)(unsafe.Add(a, _consts[50]))
				fq = *(*int32)(unsafe.Add(a, _consts[51]))
				fr = *(*int32)(unsafe.Add(a, _consts[52]))
				fs = *(*int32)(unsafe.Add(a, _consts[53]))
				ft = *(*int32)(unsafe.Add(a, _consts[54]))
				fu = *(*int32)(unsafe.Add(a, _consts[55]))
				cS = ff
				cT = fg
				cU = fh
				cV = fi
				cW = fj
				cX = fk
				cY = fl
				cZ = fm
				aa = fn
				ab = fo
				ac = fp
				ad = fq
				c0 = fr
				c1 = fs
				c2 = ft
				c3 = fu
				c4 = -2
				for {
					c5 = c0 + aa
					j = 16
					c6 = base.I32_rotl(cS^c5, j)
					c7 = c6 + cW
					k = 12
					c8 = base.I32_rotl(c7^aa, k)
					c9 = c8 + c5
					da = c3 + ad
					db = base.I32_rotl(cV^da, j)
					dc = db + cZ
					dd = base.I32_rotl(dc^ad, k)
					de = dd + da
					l = 8
					df = base.I32_rotl(de^db, l)
					dg = df + dc
					n = 7
					dh = base.I32_rotl(dg^dd, n)
					di = c9 + dh
					dj = c1 + ab
					dk = base.I32_rotl(cT^dj, j)
					dl = dk + cX
					dm = base.I32_rotl(dl^ab, k)
					dn = dm + dj
					do = base.I32_rotl(dn^dk, l)
					dp = base.I32_rotl(di^do, j)
					dq = c2 + ac
					dr = base.I32_rotl(cU^dq, j)
					ds = dr + cY
					dt = base.I32_rotl(ds^ac, k)
					du = dt + dq
					dv = base.I32_rotl(du^dr, l)
					dw = dv + ds
					dx = dp + dw
					dy = base.I32_rotl(dx^dh, k)
					ae = dy + di
					af = base.I32_rotl(ae^dp, l)
					ag = af + dx
					dz = base.I32_rotl(ag^dy, n)
					dA = base.I32_rotl(c9^c6, l)
					dB = dA + c7
					dC = base.I32_rotl(dB^c8, n)
					dD = dC + dn
					dE = base.I32_rotl(dD^dv, j)
					dF = dE + dg
					dG = base.I32_rotl(dF^dC, k)
					ah = dG + dD
					ai = base.I32_rotl(ah^dE, l)
					aj = ai + dF
					dH = base.I32_rotl(aj^dG, n)
					dI = do + dl
					dJ = base.I32_rotl(dI^dm, n)
					dK = dJ + du
					dL = base.I32_rotl(dK^df, j)
					dM = dB + dL
					dN = base.I32_rotl(dM^dJ, k)
					ak = dN + dK
					al = base.I32_rotl(ak^dL, l)
					am = al + dM
					dO = base.I32_rotl(am^dN, n)
					dP = base.I32_rotl(dw^dt, n)
					dQ = dP + de
					dR = base.I32_rotl(dA^dQ, j)
					dS = dR + dI
					dT = base.I32_rotl(dS^dP, k)
					an = dT + dQ
					ao = base.I32_rotl(an^dR, l)
					ap = ao + dS
					dU = base.I32_rotl(ap^dT, n)
					dV = c4 + 2
					if uint32(dV) < 18 {
						cS = ao
						cT = af
						cU = ai
						cV = al
						cW = am
						cX = ap
						cY = ag
						cZ = aj
						aa = dH
						ab = dO
						ac = dU
						ad = dz
						c0 = ae
						c1 = ah
						c2 = ak
						c3 = an
						c4 = dV
						continue
					}
					break
					break
				}
				fv = *(*int32)(unsafe.Add(a, _consts[55]))
				*(*int32)(unsafe.Add(a, _consts[56])) = fv + an
				fw = *(*int32)(unsafe.Add(a, _consts[54]))
				*(*int32)(unsafe.Add(a, _consts[57])) = fw + ak
				fx = *(*int32)(unsafe.Add(a, _consts[53]))
				*(*int32)(unsafe.Add(a, _consts[58])) = fx + ah
				fy = *(*int32)(unsafe.Add(a, _consts[52]))
				*(*int32)(unsafe.Add(a, _consts[59])) = fy + ae
				fz = *(*int32)(unsafe.Add(a, _consts[51]))
				*(*int32)(unsafe.Add(a, _consts[60])) = fz + dz
				fA = *(*int32)(unsafe.Add(a, _consts[50]))
				*(*int32)(unsafe.Add(a, _consts[61])) = fA + dU
				fB = *(*int32)(unsafe.Add(a, _consts[49]))
				*(*int32)(unsafe.Add(a, _consts[62])) = fB + dO
				fC = *(*int32)(unsafe.Add(a, _consts[48]))
				*(*int32)(unsafe.Add(a, _consts[63])) = fC + dH
				fD = *(*int32)(unsafe.Add(a, _consts[47]))
				*(*int32)(unsafe.Add(a, _consts[64])) = fD + aj
				fE = *(*int32)(unsafe.Add(a, _consts[46]))
				*(*int32)(unsafe.Add(a, _consts[65])) = fE + ag
				*(*int32)(unsafe.Add(a, _consts[39])) = 16
				fF = *(*int32)(unsafe.Add(a, _consts[45]))
				*(*int32)(unsafe.Add(a, _consts[66])) = fF + ap
				fG = *(*int32)(unsafe.Add(a, _consts[44]))
				*(*int32)(unsafe.Add(a, _consts[67])) = fG + am
				fH = 20203788
				dW = *(*int32)(unsafe.Add(a, _consts[43]))
				dX = dW + 1
				*(*int32)(unsafe.Add(a, _consts[43])) = dX
				*(*int32)(unsafe.Add(a, _consts[68])) = dW + al
				fI = 20203792
				dY = *(*int32)(unsafe.Add(a, _consts[42]))
				*(*int32)(unsafe.Add(a, _consts[69])) = dY + ai
				dZ = *(*int32)(unsafe.Add(a, _consts[41]))
				*(*int32)(unsafe.Add(a, _consts[70])) = dZ + af
				fJ = *(*int32)(unsafe.Add(a, _consts[40]))
				*(*int32)(unsafe.Add(a, _consts[71])) = fJ + ao
				if dX != 0 {
				} else {
					d0 = dY + 1
					*(*int32)(unsafe.Add(a, _consts[42])) = d0
					if d0 != 0 {
					} else {
						*(*int32)(unsafe.Add(a, _consts[41])) = dZ + 1
					}
				}
				d1 = 16
				*(*int32)(unsafe.Add(a, _consts[39])) = d1
				d2 = d1
			}
			d3 = (16 - d2) << 2
			d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[56])))
			d5 = 0
			*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[56]))) = d5
			fK = *(*int32)(unsafe.Add(a, _consts[39]))
			d6 = fK + -1
			*(*int32)(unsafe.Add(a, _consts[39])) = d6
			if d4 == d5 {
				Z = d6
				continue
			}
			break
			break
		}
		fL = 0
		*(*int64)(unsafe.Add(a, _consts[73])) = 0
		*(*int32)(unsafe.Add(a, _consts[74])) = d4
	}
	return
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, V, y, z, W, A, B, f, b, C, X, Y, q, Z, g, j int32
	var D, h, r, E, F, k, s, t, G, c, l, u, aa, H, ab, ac int32
	var ad, I, J, ae, K, af, ag, L, i, N, O, v, ah, P, Q, ai int32
	var R, aj, ak, al, am, an, d, e, ao, S, T int32
	var ap, w, aq, n, o, U, ar, x, as int64
	p = l0 + 124
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	y = 60
	z = p + V*y
	W = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	A = p + W*y
	if uint32(A) <= uint32(z) {
		T = 0
		goto g
	}
	B = l0 + 80
	f = 0
	b = z
h:
	C = b + 32
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(Y) < 4 {
		goto a
	}
	q = b + 40
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	g = Z
j:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	if j == g {
		goto k
	}
	D = j
l:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if j != g {
		g = j
		goto j
	}
	h = g & -4
	if h == 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != 0 {
		goto m
	}
	c = E
	l = h
c:
	if uint32(c) <= uint32(r) {
		goto n
	}
	Fn2215(m, 21, 17058476, 0)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if I == 0 {
		goto e
	}
	J = b + 16
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if ae == 0 {
		goto o
	}
e:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if L != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3+456)))
	N = i + 120
	if uint32(N) < 20199488 {
		goto f
	}
	if 20203648 <= uint32(N) {
		goto f
	}
	O = i + 136
	ap = *(*int64)(unsafe.Add(a, uint32(O)))
	w = ap + -1
	*(*int64)(unsafe.Add(a, uint32(O))) = w
	v = i + 128
	aq = *(*int64)(unsafe.Add(a, uint32(v)))
	n = aq
q:
	if w <= n {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(v)))
	ah = base.B2i32(o == n)
	if o == n {
		goto r
	}
	U = o
s:
	*(*int64)(unsafe.Add(a, uint32(v))) = U
	if ah == 0 {
		n = o
		goto q
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + -1
	R = Fn2274(m, b, l3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	d = base.B2i32(uint32(l1) <= uint32(aj)) | f
	e = R
b:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	S = e + ao*60
	if uint32(S) < uint32(A) {
		f = d
		b = S
		goto h
	}
	T = d
g:
	return T & 1
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.B2i32(uint32(l1) <= uint32(an)) | f
	e = b
	goto b
k:
	D = g & 3
	goto l
m:
	if r == 0 {
		c = E
		l = h
		goto c
	}
	k = F
	s = 1
t:
	t = s + 1
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == 0 {
		c = t
		l = k
		goto c
	}
	if uint32(s) < uint32(r) {
		k = G
		s = t
		goto t
	}
	c = t
	l = k
	goto c
n:
	u = b + 24
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if !(uint32(c) <= uint32(aa)) {
		Fn2215(m, 21, 17053793, 0)
		a = m.M
		goto a
	}
	H = b + 20
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	ad = ac - c
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ad)
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	K = b + 15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ag = af & 254
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ag)
	goto e
p:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if ak != l2 {
		d = f
		e = b
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	if uint32(al) <= uint32(L) {
		goto u
	}
	d = 1
	e = b
	goto b
f:
	P = i + 136
	ar = *(*int64)(unsafe.Add(a, uint32(P)))
	x = ar + -1
	*(*int64)(unsafe.Add(a, uint32(P))) = x
	Q = i + 128
	as = *(*int64)(unsafe.Add(a, uint32(Q)))
	if x <= as {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = x
	goto d
r:
	U = w
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(b+40)))
	d = base.B2i32(3 < uint32(am)) | f
	e = b
	goto b
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var bi, h, bj, bk, b, G, Z, aa, bl, bm, bn, bo, ab, bp, ac, bq int32
	var br, ad, ae, bs, bt, bu, c, H, af, ag, bv, bw, bx, by, ah, bz int32
	var ai, bA, bB, aj, ak, bC, al, bD, bE, d, I, am, an, bF, bG, bH int32
	var bI, ao, bJ, ap, bK, bL, aq, ar, bM, bN, as, at, au, av, bO, bP int32
	var e, J, aw, ax, bQ, bR, bS, bT, ay, bU, az, bV, bW, aA, aB, bX int32
	var bY, bZ, f, K, aC, aD, b0, b1, b2, b3, aE, b4, aF, b5, b6, aG int32
	var aH, b7, b8, b9, g, L, aI, aJ, ca, cb, cc, cd, aK, ce, aL, cf int32
	var cg, aM, aN, ch int32
	var i, aO, j, N, u, O, v, aP, aQ, aR, aS, q, aT, k, P, w int64
	var Q, x, aU, aV, aW, aX, r, aY, l, R, y, S, z, aZ, a0, a1 int64
	var a2, ci, a3, n, T, A, U, B, a4, a5, a6, a7, s, a8, o, V int64
	var C, W, D, a9, ba, bb, bc, t, bd, p, X, E, Y, F, be, bf int64
	var bg, bh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bl, bn, bo, bp, bq, bs, bv, bx, by, bz, bA, bC, bF, bH, bI, bJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bM, bQ, bS, bT, bU, bV, bX, b0, b2, b3, b4, b5, b7, ca, cc
	_, _, _, _ = cd, ce, cf, ch
	bi = m.G0
	h = bi - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = l1
	Fn2297(m, 992, l3, 16999299, h+48)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if l2 == 0 {
		bO = 0
		bP = m.G0
		e = bP - 128
		m.G0 = e
		*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(bO)
		J = 17053428
		a3 = i >> 63
		n = i ^ a3 - a3
		T = 1000
		if T <= n {
			*(*int32)(unsafe.Add(a, uint32(e)+72)) = J
			*(*int32)(unsafe.Add(a, uint32(e)+68)) = 17063712
			A = 1000000
			bT = base.B2i32(uint64(n) < uint64(A))
			if uint64(n) < uint64(A) {
				ay = 16987488
			} else {
				ay = 16986138
			}
			if uint64(n) < uint64(A) {
				U = T
			} else {
				U = A
			}
			B = U * T
			bU = base.B2i32(uint64(n) < uint64(B))
			if uint64(n) < uint64(B) {
				az = ay
			} else {
				az = 16988972
			}
			*(*int32)(unsafe.Add(a, uint32(e)+64)) = az
			bV = Fn2295(m, e+88, 8, 16856597, e+64)
			a = m.M
			if uint64(n) < uint64(B) {
				a4 = U
			} else {
				a4 = B
			}
			bW = base.I32_div_u_s(base.I32_wrap_i64(a4), int32(10))
			a5 = base.I64_div_s(i, base.I64_extend_i32_u(bW))
			a6 = 10
			a7 = base.I64_div_s(a5, a6)
			*(*uint32)(unsafe.Add(a, uint32(e)+48)) = uint32(a7)
			aA = base.I32_wrap_i64(a5 - a7*a6)
			aB = aA >> 31
			*(*int32)(unsafe.Add(a, uint32(e)+52)) = aA ^ aB - aB
			*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 88
			bX = Fn2295(m, e+96, 32, 16847830, e+48)
			a = m.M
		} else {
			if i == 1 {
				bR = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
				if bR == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
					*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
					bS = Fn2295(m, e+96, 32, 16847843, e+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
				if i == 0 {
					aw = 17063712
				} else {
					aw = J
				}
				*(*int32)(unsafe.Add(a, uint32(e)+40)) = aw
				ax = 32
				bQ = Fn2295(m, e+96, ax, 16847843, e+ax)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = e + 96
		Fn2297(m, 992, l3, 16847871, e)
		a = m.M
		m.G0 = e + 128
		s = *(*int64)(unsafe.Add(a, uint32(l0)))
		bY = 0
		bZ = m.G0
		f = bZ - 128
		m.G0 = f
		*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(bY)
		K = 17053428
		a8 = s >> 63
		o = s ^ a8 - a8
		V = 1000
		if V <= o {
			*(*int32)(unsafe.Add(a, uint32(f)+72)) = K
			*(*int32)(unsafe.Add(a, uint32(f)+68)) = 17063712
			C = 1000000
			b3 = base.B2i32(uint64(o) < uint64(C))
			if uint64(o) < uint64(C) {
				aE = 16987488
			} else {
				aE = 16986138
			}
			if uint64(o) < uint64(C) {
				W = V
			} else {
				W = C
			}
			D = W * V
			b4 = base.B2i32(uint64(o) < uint64(D))
			if uint64(o) < uint64(D) {
				aF = aE
			} else {
				aF = 16988972
			}
			*(*int32)(unsafe.Add(a, uint32(f)+64)) = aF
			b5 = Fn2295(m, f+88, 8, 16856597, f+64)
			a = m.M
			if uint64(o) < uint64(D) {
				a9 = W
			} else {
				a9 = D
			}
			b6 = base.I32_div_u_s(base.I32_wrap_i64(a9), int32(10))
			ba = base.I64_div_s(s, base.I64_extend_i32_u(b6))
			bb = 10
			bc = base.I64_div_s(ba, bb)
			*(*uint32)(unsafe.Add(a, uint32(f)+48)) = uint32(bc)
			aG = base.I32_wrap_i64(ba - bc*bb)
			aH = aG >> 31
			*(*int32)(unsafe.Add(a, uint32(f)+52)) = aG ^ aH - aH
			*(*int32)(unsafe.Add(a, uint32(f)+56)) = f + 88
			b7 = Fn2295(m, f+96, 32, 16847830, f+48)
			a = m.M
		} else {
			if s == 1 {
				b1 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
				if b1 == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
					*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
					b2 = Fn2295(m, f+96, 32, 16847843, f+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(f)+32)) = s
				if s == 0 {
					aC = 17063712
				} else {
					aC = K
				}
				*(*int32)(unsafe.Add(a, uint32(f)+40)) = aC
				aD = 32
				b0 = Fn2295(m, f+96, aD, 16847843, f+aD)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(f))) = f + 96
		Fn2297(m, 992, l3, 16847871, f)
		a = m.M
		m.G0 = f + 128
		t = *(*int64)(unsafe.Add(a, uint32(l0+16)))
		b8 = 0
		b9 = m.G0
		g = b9 - 128
		m.G0 = g
		*(*uint8)(unsafe.Add(a, uint32(g)+96)) = uint8(b8)
		L = 17053428
		bd = t >> 63
		p = t ^ bd - bd
		X = 1000
		if X <= p {
			*(*int32)(unsafe.Add(a, uint32(g)+72)) = L
			*(*int32)(unsafe.Add(a, uint32(g)+68)) = 17063712
			E = 1000000
			cd = base.B2i32(uint64(p) < uint64(E))
			if uint64(p) < uint64(E) {
				aK = 16987488
			} else {
				aK = 16986138
			}
			if uint64(p) < uint64(E) {
				Y = X
			} else {
				Y = E
			}
			F = Y * X
			ce = base.B2i32(uint64(p) < uint64(F))
			if uint64(p) < uint64(F) {
				aL = aK
			} else {
				aL = 16988972
			}
			*(*int32)(unsafe.Add(a, uint32(g)+64)) = aL
			cf = Fn2295(m, g+88, 8, 16856597, g+64)
			a = m.M
			if uint64(p) < uint64(F) {
				be = Y
			} else {
				be = F
			}
			cg = base.I32_div_u_s(base.I32_wrap_i64(be), int32(10))
			bf = base.I64_div_s(t, base.I64_extend_i32_u(cg))
			bg = 10
			bh = base.I64_div_s(bf, bg)
			*(*uint32)(unsafe.Add(a, uint32(g)+48)) = uint32(bh)
			aM = base.I32_wrap_i64(bf - bh*bg)
			aN = aM >> 31
			*(*int32)(unsafe.Add(a, uint32(g)+52)) = aM ^ aN - aN
			*(*int32)(unsafe.Add(a, uint32(g)+56)) = g + 88
			ch = Fn2295(m, g+96, 32, 16847830, g+48)
			a = m.M
		} else {
			if t == 1 {
				cb = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
				if cb == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
					*(*int64)(unsafe.Add(a, uint32(g)+16)) = 1
					cc = Fn2295(m, g+96, 32, 16847843, g+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(g)+32)) = t
				if t == 0 {
					aI = 17063712
				} else {
					aI = L
				}
				*(*int32)(unsafe.Add(a, uint32(g)+40)) = aI
				aJ = 32
				ca = Fn2295(m, g+96, aJ, 16847843, g+aJ)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(g))) = g + 96
		Fn2297(m, 992, l3, 16847871, g)
		a = m.M
		m.G0 = g + 128
		Fn2297(m, 992, l3, 17063705, 0)
		a = m.M
	} else {
		bj = 0
		bk = m.G0
		b = bk - 128
		m.G0 = b
		*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bj)
		G = 16993976
		aO = i >> 63
		j = i ^ aO - aO
		N = 1024
		if N <= j {
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = 16898522
			u = 1048576
			bo = base.B2i32(uint64(j) < uint64(u))
			if uint64(j) < uint64(u) {
				ab = 16987488
			} else {
				ab = 16986138
			}
			if uint64(j) < uint64(u) {
				O = N
			} else {
				O = u
			}
			v = O * N
			bp = base.B2i32(uint64(j) < uint64(v))
			if uint64(j) < uint64(v) {
				ac = ab
			} else {
				ac = 16988972
			}
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
			bq = Fn2295(m, b+88, 8, 16856597, b+64)
			a = m.M
			if uint64(j) < uint64(v) {
				aP = O
			} else {
				aP = v
			}
			br = base.I32_div_u_s(base.I32_wrap_i64(aP), int32(10))
			aQ = base.I64_div_s(i, base.I64_extend_i32_u(br))
			aR = 10
			aS = base.I64_div_s(aQ, aR)
			*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aS)
			ad = base.I32_wrap_i64(aQ - aS*aR)
			ae = ad >> 31
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad ^ ae - ae
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
			bs = Fn2295(m, b+96, 32, 16847830, b+48)
			a = m.M
		} else {
			if i == 1 {
				bm = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
				if bm == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
					bn = Fn2295(m, b+96, 32, 16847843, b+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
				if i == 0 {
					Z = 17063712
				} else {
					Z = G
				}
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
				aa = 32
				bl = Fn2295(m, b+96, aa, 16847843, b+aa)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
		Fn2297(m, 992, l3, 16847871, b)
		a = m.M
		m.G0 = b + 128
		q = *(*int64)(unsafe.Add(a, uint32(l0)))
		bt = 0
		bu = m.G0
		c = bu - 128
		m.G0 = c
		*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bt)
		H = 16993976
		aT = q >> 63
		k = q ^ aT - aT
		P = 1024
		if P <= k {
			*(*int32)(unsafe.Add(a, uint32(c)+72)) = H
			*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16898522
			w = 1048576
			by = base.B2i32(uint64(k) < uint64(w))
			if uint64(k) < uint64(w) {
				ah = 16987488
			} else {
				ah = 16986138
			}
			if uint64(k) < uint64(w) {
				Q = P
			} else {
				Q = w
			}
			x = Q * P
			bz = base.B2i32(uint64(k) < uint64(x))
			if uint64(k) < uint64(x) {
				ai = ah
			} else {
				ai = 16988972
			}
			*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
			bA = Fn2295(m, c+88, 8, 16856597, c+64)
			a = m.M
			if uint64(k) < uint64(x) {
				aU = Q
			} else {
				aU = x
			}
			bB = base.I32_div_u_s(base.I32_wrap_i64(aU), int32(10))
			aV = base.I64_div_s(q, base.I64_extend_i32_u(bB))
			aW = 10
			aX = base.I64_div_s(aV, aW)
			*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(aX)
			aj = base.I32_wrap_i64(aV - aX*aW)
			ak = aj >> 31
			*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj ^ ak - ak
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 88
			bC = Fn2295(m, c+96, 32, 16847830, c+48)
			a = m.M
		} else {
			if q == 1 {
				bw = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
				if bw == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
					bx = Fn2295(m, c+96, 32, 16847843, c+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
				if q == 0 {
					af = 17063712
				} else {
					af = H
				}
				*(*int32)(unsafe.Add(a, uint32(c)+40)) = af
				ag = 32
				bv = Fn2295(m, c+96, ag, 16847843, c+ag)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = c + 96
		Fn2297(m, 992, l3, 16847871, c)
		a = m.M
		m.G0 = c + 128
		al = l0 + 16
		r = *(*int64)(unsafe.Add(a, uint32(al)))
		bD = 0
		bE = m.G0
		d = bE - 128
		m.G0 = d
		*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(bD)
		I = 16993976
		aY = r >> 63
		l = r ^ aY - aY
		R = 1024
		if R <= l {
			*(*int32)(unsafe.Add(a, uint32(d)+72)) = I
			*(*int32)(unsafe.Add(a, uint32(d)+68)) = 16898522
			y = 1048576
			bI = base.B2i32(uint64(l) < uint64(y))
			if uint64(l) < uint64(y) {
				ao = 16987488
			} else {
				ao = 16986138
			}
			if uint64(l) < uint64(y) {
				S = R
			} else {
				S = y
			}
			z = S * R
			bJ = base.B2i32(uint64(l) < uint64(z))
			if uint64(l) < uint64(z) {
				ap = ao
			} else {
				ap = 16988972
			}
			*(*int32)(unsafe.Add(a, uint32(d)+64)) = ap
			bK = Fn2295(m, d+88, 8, 16856597, d+64)
			a = m.M
			if uint64(l) < uint64(z) {
				aZ = S
			} else {
				aZ = z
			}
			bL = base.I32_div_u_s(base.I32_wrap_i64(aZ), int32(10))
			a0 = base.I64_div_s(r, base.I64_extend_i32_u(bL))
			a1 = 10
			a2 = base.I64_div_s(a0, a1)
			*(*uint32)(unsafe.Add(a, uint32(d)+48)) = uint32(a2)
			aq = base.I32_wrap_i64(a0 - a2*a1)
			ar = aq >> 31
			*(*int32)(unsafe.Add(a, uint32(d)+52)) = aq ^ ar - ar
			*(*int32)(unsafe.Add(a, uint32(d)+56)) = d + 88
			bM = Fn2295(m, d+96, 32, 16847830, d+48)
			a = m.M
		} else {
			if r == 1 {
				bG = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
				if bG == 66 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
					*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
					bH = Fn2295(m, d+96, 32, 16847843, d+16)
					a = m.M
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
				if r == 0 {
					am = 17063712
				} else {
					am = I
				}
				*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
				an = 32
				bF = Fn2295(m, d+96, an, 16847843, d+an)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d))) = d + 96
		Fn2297(m, 992, l3, 16847871, d)
		a = m.M
		m.G0 = d + 128
		bN = 0
		*(*uint8)(unsafe.Add(a, uint32(h)+64)) = uint8(bN)
		*(*int32)(unsafe.Add(a, uint32(h)+32)) = h + 64
		as = 992
		at = 16847871
		Fn2297(m, as, l3, at, h+32)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 17053428
		Fn2297(m, as, l3, at, h+16)
		a = m.M
		ci = *(*int64)(unsafe.Add(a, uint32(al)))
		if ci == 0 {
			Fn2297(m, 992, l3, 17055138, 0)
			a = m.M
		} else {
			Fn2297(m, 992, l3, 17053420, 0)
			a = m.M
			if l4 != 0 {
				au = l4
			} else {
				au = 16954339
			}
			*(*int32)(unsafe.Add(a, uint32(h))) = au
			av = 992
			Fn2297(m, av, l3, 16859377, h)
			a = m.M
			Fn2297(m, av, l3, 17063705, 0)
			a = m.M
		}
	}
	m.G0 = h + 96
	return
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, z, T, i, U, V, W, X, j, Y, Z, aa, A, ab, ac int32
	var d, ad, k, ae, l, af, n, ag, r, e, B, C, D, E, s, F int32
	var G, H, t, I, J, ah, f, u, K, v, ai, w, aj, ak, L, x int32
	var al, y, am, an, ao, g, h, N, O, ap, P, o, p, aq, c, q int32
	var Q, R, ar, as int32
	_, _, _, _, _, _ = V, Z, ac, ak, an, as
	S = m.G0
	b = S - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	z = 16
	T = m.G0
	i = T - z
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + z
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = Fn12661(m, b+160, 128, 16899760, U)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b+287))) = uint8(W)
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 160
	X = m.G0
	j = X - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = Fn12661(m, b+32, 128, 17051910, Y)
	a = m.M
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b+159))) = uint8(aa)
	m.G0 = j + 16
	A = b + 32
	ab = Fn12685(m, A)
	a = m.M
	ac = Fn12646(m, A, 1, ab, l0)
	a = m.M
	d = b + 32
	if d&3 == 0 {
		e = d
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad != 0 {
		goto g
	}
	u = d - d
h:
	if 34 < u {
		goto i
	}
	K = u + -35
j:
	v = 32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if v == ai {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == aj {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + 1
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
k:
	L = K + 1
	if L != 0 {
		K = L
		goto j
	}
i:
	x = 61
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if x == al {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == am {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(x)
l:
	ao = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+309)) = uint16(ao)
	g = 20
	h = l3 * l2
	N = 3
m:
	O = base.I32_div_u_s(h, int32(10))
	ap = O*246 + h + 48
	*(*uint8)(unsafe.Add(a, uint32(b+288+g))) = uint8(ap)
	P = -1
	o = N + P
	p = g + P
	if g != 0 {
		goto n
	}
	c = p
	q = o
c:
	if uint32(h) < 10 {
		goto o
	}
	if -1 < c {
		g = c
		h = O
		N = q
		goto m
	}
o:
	if c < 0 {
		goto f
	}
	Q = c + 1
	if Q == 0 {
		goto f
	}
	base.MemoryFill(m, b+288, int32(32), Q)
f:
	R = b + 288
	ar = Fn12685(m, R)
	a = m.M
	as = Fn12646(m, R, 1, ar, l0)
	a = m.M
	m.G0 = b + 400
	return
b:
	u = f - d
	goto h
a:
	B = e + -5
	C = e + -4
p:
	D = 4
	E = B + D
	s = C + D
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = s
		goto p
	}
	H = E
	t = s
q:
	I = 1
	J = H + I
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ah != 0 {
		H = J
		t = t + I
		goto q
	}
	f = J
	goto b
g:
	k = b + 33
	if k&3 == 0 {
		e = k
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		f = k
		goto b
	}
	l = b + 34
	if l&3 == 0 {
		e = l
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		f = l
		goto b
	}
	n = b + 35
	if n&3 == 0 {
		e = n
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		f = n
		goto b
	}
	r = b + 36
	if r&3 != 0 {
		f = r
		goto b
	}
	e = r
	goto a
d:
	ak = Fn12636(m, l0, v)
	a = m.M
	goto k
e:
	an = Fn12636(m, l0, x)
	a = m.M
	goto l
n:
	if o != 0 {
		c = p
		q = o
		goto c
	}
	if !(10 <= uint32(h)) {
		c = p
		q = o
		goto c
	}
	aq = 44
	*(*uint8)(unsafe.Add(a, uint32(b+288+p))) = uint8(aq)
	c = g + -2
	q = 3
	goto c
}
func Fn2399(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, d, e, K, L, p, c, q, r, s, t, h, u, N, v, O int32
	var b, w, i, x, P, y, z, j, A, k, B, C, Q, D, E, F int32
	var l, G, f, n, g, R, o, H, I int32
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if e == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = L + -1
	Fn2197(m, e)
	a = m.M
	c = e
f:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(12))
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = c + -4
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | N&3
	v = q + 3824
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	b = c
g:
	if b == 0 {
		return -1
	}
	w = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn2183(m, P)
	a = m.M
	switch y + 1 {
	case 0:
		o = y
		goto b
	default:
	case 2:
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
j:
	C = 20
	*(*int32)(unsafe.Add(a, uint32(b+C))) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	D = Fn2162(m, Q, 20252448, 2)
	a = m.M
	switch D + 1 {
	case 0:
		o = D
		goto b
	default:
	case 2:
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		g = l
		goto a
	}
	f = l
	n = G
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	g = f
a:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	R = Fn2165(m, b)
	a = m.M
	o = R
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	return o
l:
	b = 0
	goto g
e:
	p = Fn4222(m, 20216096, 3)
	a = m.M
	if p != 0 {
		c = p
		goto f
	}
	goto l
i:
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = z + 1
m:
	j = 20198636
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	if A < 1073741824 {
		f = j
		n = A
		goto c
	}
	g = j
	goto a
k:
	E = 20198636
	F = *(*int32)(unsafe.Add(a, _consts[27]))
	if F < 1073741824 {
		f = E
		n = F
		goto c
	}
	g = E
	goto a
}
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, o, p, A, B, C, q, D, af, E, r, s, F, c, i int32
	var t, G, H, I, J, ag, ah, K, L, ai, aj, N, u, v, ak, d int32
	var al, O, j, am, an, b, h, w, ao, P, ap, aq, ar, Q, as, at int32
	var au, k, x, R, e, y, av, S, aw, ax, ay, T, az, aA, aB, l int32
	var U, V, W, X, Y, Z, aa, z, ab, aC, ac, aD, ad, ae, g int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20213584 {
		c = f
		goto g
	}
	if f == 20214160 {
		c = f
		goto g
	}
	n = 20213584
	o = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if o != 0 {
		goto k
	}
	p = f
l:
	if p != n {
		goto m
	}
	s = 1
h:
	if s != 0 {
		goto n
	}
	F = 20214160
o:
	c = F
g:
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(c+84)))
	G = 1
	H = int32(uint32(t)>>14)&G + base.B2i32(t&24 != i)
	I = 3
	J = H << (uint(I) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = (ag + ah*G + I) & -4
	if t&4 == i {
		u = K
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+444)))
	ai = *(*int32)(unsafe.Add(a, uint32(L+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(L+12)))
	N = ai + aj
	u = K + N<<2 + (N+3)&-4 + 4
p:
	v = Fn2372(m, u+J)
	a = m.M
	if v != 0 {
		goto q
	}
	ak = Fn4137(m)
	a = m.M
	b = ak
r:
	if b == 0 {
		g = i
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = h
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w == 20213584 {
		goto b
	}
	if w == 20214160 {
		goto b
	}
	ao = Fn2627(m, w, 20213584)
	a = m.M
	if ao != 0 {
		goto b
	}
	P = l0 + 4
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	aq = Fn2627(m, ap, 20214160)
	a = m.M
	if aq == 0 {
		goto s
	}
b:
	ar = Fn2476(m, b, l0)
	a = m.M
	k = ar
c:
	if k != 0 {
		goto t
	}
	if l2 < 1 {
		goto i
	}
	x = l1
	R = l2
u:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if l0 == e {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if y == 20213584 {
		goto d
	}
	if y == 20214160 {
		goto d
	}
	av = Fn2627(m, y, 20213584)
	a = m.M
	if av != 0 {
		goto d
	}
	S = e + 4
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	ax = Fn2627(m, aw, 20214160)
	a = m.M
	if ax == 0 {
		goto v
	}
d:
	ay = Fn2476(m, b, e)
	a = m.M
	l = ay
e:
	if l == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		g = h
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		g = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
f:
	s = r
	goto h
k:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if C < 1 {
		r = B
		goto f
	}
	q = o + 16
	D = C
w:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == n {
		goto x
	}
	E = D + -1
	if E == 0 {
		r = B
		goto f
	}
	q = q + 4
	D = E
	goto w
y:
	r = 0
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if A != 0 {
		p = A
		goto l
	}
	goto y
x:
	s = 1
	goto h
n:
	F = n
	goto o
a:
	return g
q:
	if H == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
z:
	d = v + J
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if al&64 == 0 {
		goto A
	}
	Fn4218(m, d)
	a = m.M
A:
	O = u + -8
	if O == 0 {
		goto B
	}
	base.MemoryFill(m, d+8, int32(0), O)
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if am != 0 {
		goto C
	}
	if 1073741823 < j {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
D:
	Fn2197(m, d)
	a = m.M
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if an&4 == 0 {
		goto F
	}
	Fn1893(m, d, c)
	a = m.M
F:
	b = d
	goto r
C:
	if 1073741823 < j {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
G:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	goto E
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		g = h
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		g = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 20190240 {
		as = Fn2477(m, b, l0)
		a = m.M
		k = as
		goto c
	}
	if Q == 20193232 {
		at = Fn2477(m, b, l0)
		a = m.M
		k = at
		goto c
	}
	au = Fn2478(m, b, l0)
	a = m.M
	k = au
	goto c
i:
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = b + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = z
	ab = b + -4
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aC&3
	ac = X + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	g = b
	goto a
j:
	W = R + -1
	if W != 0 {
		x = x + 4
		R = W
		goto u
	}
	goto i
v:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 20190240 {
		az = Fn2477(m, b, e)
		a = m.M
		l = az
		goto e
	}
	if T == 20193232 {
		aA = Fn2477(m, b, e)
		a = m.M
		l = aA
		goto e
	}
	aB = Fn2478(m, b, e)
	a = m.M
	l = aB
	goto e
}
func Fn2610(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, N, d, s, g, h, O, P, t, e, u, v, w, x, j, y int32
	var Q, z, R, b, S, T, U, A, k, B, C, V, D, E, l, n int32
	var W, X, c, o, Y, Z, F, aa, G, p, ab, ac, q, H, I, J int32
	var ad, r, K, L, f int32
	i = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	if h == s {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = P + -1
	Fn2197(m, h)
	a = m.M
	e = h
g:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	j = e + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	y = e + -4
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | Q&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = i
	*(*int32)(unsafe.Add(a, uint32(e+8))) = i
	z = u + 3824
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	b = e
h:
	if b == 0 {
		f = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if S&2 == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	A = U + -1
	k = T + A*28
	B = k + 91548
	if 10 < uint32(A) {
		goto j
	}
	C = k + 97240
k:
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	if V == l0 {
		goto l
	}
	D = C
m:
	E = D + 20
n:
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	if l != 0 {
		goto o
	}
	f = b
a:
	m.G0 = d + 16
	return f
p:
	b = s
	goto h
f:
	t = Fn4220(m, 20187664)
	a = m.M
	if t == 0 {
		goto p
	}
	e = t
	goto g
i:
	E = l0 + 180
	goto n
j:
	C = B
	goto k
l:
	D = B
	goto m
o:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	W = Fn1785(m, l, d+12, n, d+8, n)
	a = m.M
	if W == 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if c == 20198636 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < 1 {
		goto b
	}
	if 1073741823 < uint32(o) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
s:
	if c == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if Z&33554432 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	G = b + 8
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa <= p {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ab+p<<2))) = c
	q = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	if q < 0 {
		goto v
	}
b:
	J = 0
	ad = Fn1785(m, l, d+12, J, d+8, J)
	a = m.M
	if ad != 0 {
		goto r
	}
q:
	f = b
	goto a
v:
	r = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		f = r
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		f = r
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = r
	goto a
c:
	Fn4147(m, 16960581, 569)
	a = m.M
	q = -1
	goto d
u:
	ac = Fn1566(m, b, c)
	a = m.M
	q = ac
	goto d
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, b, L, N, e, t, l, O, P, Q, R, S, u, T, v int32
	var w, n, x, U, V, y, W, z, g, X, o, p, A, B, C, h int32
	var Y, D, E, F, q, G, r, i, H, Z, aa, ab, d, ac, j, ad int32
	var ae, af, s, I, J, K, k int32
	_ = X
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	b = f + (c^int32(uint32(l1)>>3))&4095*12
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if L != c {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if N != l1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if e != 0 {
		goto i
	}
	l = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	return O
d:
	if c != 0 {
		d = c
		goto b
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(P) {
		d = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 20225472 {
		d = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < R {
		d = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if u&4096 == 0 {
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(T) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if w < 1 {
		z = u
		goto j
	}
	n = v + 16
	x = w
k:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = Fn2617(m, f, U)
	a = m.M
	if V == 0 {
		goto a
	}
	y = x + -1
	if y != 0 {
		n = n + 4
		x = y
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	z = W
j:
	if z&256 == 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	if 131070 < uint32(g) {
		goto a
	}
	X = 5888
	o = g + 1
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	if p == g {
		goto n
	}
	A = p
o:
	*(*int32)(unsafe.Add(a, _consts[85])) = A
	if p != g {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if C != 0 {
		F = C
		q = B
		G = o
		goto f
	}
	r = B
	i = o
g:
	*(*int32)(unsafe.Add(a, uint32(l0+192))) = i
	H = l0 + 206
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aa = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(r+i&4095<<2)+uint32(_consts[86]))) = l0
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	d = ab
b:
	ac = Fn2632(m, l0, l1, l2)
	a = m.M
	if -1 < ac {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(t < 1073741824) {
		l = e | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	l = e
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(q+F&4095<<2)+uint32(_consts[86]))) = 0
	r = q
	i = G
	goto g
l:
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))) = h + 1
	Y = 0
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	E = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if E == Y {
		r = D
		i = h
		goto g
	}
	F = E
	q = D
	G = h
	goto f
n:
	A = o
	goto o
p:
	j = 0
	if d == j {
		k = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ad != 20225472 {
		k = j
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < ae {
		k = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = af & -2
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	if K != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	k = d
c:
	return k
}
func Fn2726(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, c, d, i, b, j, v, w, k, l, x, n, y, g, o, e int32
	var p, z, q, A, B, f, r, s, t, C, h int32
	_ = B
	u = m.G0
	c = u - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if d != 0 {
		goto g
	}
	b = 20198636
b:
	j = 4
	v = *(*int32)(unsafe.Add(a, uint32(b+j)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&j != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, x, 16984636)
	a = m.M
	h = -1
d:
	m.G0 = c + 16
	return h
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	b = d
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n < 2 {
		f = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = b + 20
	o = n + -1
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	p = base.B2i32(e == 0)
	if e == 0 {
		f = p
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if z&1 == 0 {
		goto e
	}
	q = o + -1
	if q == 0 {
		f = p
		goto a
	}
	g = g + 4
	o = q
	goto i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if f != 0 {
		h = -1
		goto d
	}
	t = l0 + 84
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = C | 256
	Fn2618(m, l0)
	a = m.M
	h = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = Fn4103(m, A, 16985824, c)
	a = m.M
	f = 1
	goto a
	goto e
}
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, h, i, j, k, u, l, f, v, w, d, n, x, e int32
	var o, p, g, q, r, b int32
	s = m.G0
	c = s - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	if l1 == 20198636 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t == 0 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto d
	}
	b = l0
a:
	m.G0 = c + 16
	return b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20220880 {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	u = m.G0
	l = 16
	f = u - l
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	w = Fn875(m, v, k, j, c)
	a = m.M
	m.G0 = f + l
	b = w
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
e:
	d = Fn2730(m, i, l1)
	a = m.M
	if d == 0 {
		b = 0
		goto a
	}
	n = 0
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	e = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, 20220880, n, n)
	a = m.M
	if e != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o <= 1073741823 {
		goto g
	}
	b = 0
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
h:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
i:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l1
	b = e
	goto a
g:
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = 0
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = 0
	goto a
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, p, h, q, R, i, S, T int32
	var U, V, W, X, r, j, s, t, Y, u, v, c, k, Z, e, l int32
	var aa, ab, ac, ad, ae, w, x, d, af, y, z, ag, A, ah, B, C int32
	var ai, D, E, F, aj, f, ak, n, al, am, an, G, H, ao, o, g int32
	_, _, _ = L, Q, ai
	I = m.G0
	b = I - 48
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16966638
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = Fn4103(m, K, 17046949, b)
	a = m.M
	g = -1
a:
	m.G0 = b + 48
	return g
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if N&1 != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16966638
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Q = Fn4103(m, P, 17047038, b+32)
		a = m.M
		g = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16966638
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	p = -1
	h = 16
	q = b + h
	R = m.G0
	i = R - h
	m.G0 = i
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	T = Fn5018(m, S, 16965161, 16984598, q)
	a = m.M
	m.G0 = i + h
	if T < 0 {
		g = p
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if U == 0 {
		goto g
	}
	Fn2618(m, l0)
	a = m.M
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if V&2 == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	X = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	r = X + -1
	j = W + r*28
	s = j + 91548
	if 10 < uint32(r) {
		goto i
	}
	t = j + 97240
j:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	if Y == l0 {
		goto k
	}
	u = t
l:
	v = u + 16
m:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	k = 20278184
	Z = m.G0
	e = Z - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if aa&32 != 0 {
		goto n
	}
	if l == 20193232 {
		goto o
	}
	ab = Fn2627(m, l, 20193232)
	a = m.M
	if ab == 0 {
		goto p
	}
o:
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ac, 16879578)
	a = m.M
	f = -1
b:
	m.G0 = e + 16
	if f < 0 {
		g = p
		goto a
	}
	ak = 20279936
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if al&32 != 0 {
		goto q
	}
	if n == 20193232 {
		goto r
	}
	am = Fn2627(m, n, 20193232)
	a = m.M
	if am == 0 {
		goto s
	}
r:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, an, 16792923)
	a = m.M
	o = -1
d:
	g = o
	goto a
h:
	v = l0 + 132
	goto m
i:
	t = s
	goto j
k:
	u = s
	goto l
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ad != 0 {
		goto t
	}
	f = 0
	goto b
p:
	Fn4147(m, 16960634, 3288)
	a = m.M
	f = -1
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, _consts[89]))
	if ae != 20225472 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, _consts[90]))
	if w != -1 {
		F = w
		goto e
	}
u:
	x = Fn2165(m, k)
	a = m.M
	if x != -1 {
		F = x
		goto e
	}
	d = Fn4125(m)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if af == y {
		goto v
	}
	Fn4105(m, d)
	a = m.M
c:
	f = -1
	goto b
e:
	aj = Fn1821(m, c, k, F, 0)
	a = m.M
	f = aj
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z != 20193232 {
		goto w
	}
	B = 17036955
	C = y
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	ai = Fn4103(m, C, B, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
w:
	ag = Fn2627(m, z, 20193232)
	a = m.M
	if ag != 0 {
		goto y
	}
	A = 17036996
z:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	B = A
	C = ah
	goto x
y:
	A = 17036955
	goto z
q:
	G = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = G + 1
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
B:
	ao = Fn1792(m, c, ak, l1)
	a = m.M
	o = ao
	goto d
s:
	Fn4147(m, 16960634, 2799)
	a = m.M
	o = -1
	goto d
}
func Fn2896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, l, E, F, G, c, g, h, f, H, i, n, o, j, p int32
	var q, I, J, r, s, b, t, K, u, v, w, x, y, z, A, B int32
	var k, C, L, D, N int32
	e = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if d == e {
		c = e
		goto a
	}
	if d == 20198636 {
		c = e
		goto a
	}
	l = 4
	E = *(*int32)(unsafe.Add(a, uint32(d+l)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if G == 0 {
		c = e
		goto a
	}
d:
	c = d
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = 24
	f = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	H = *(*int32)(unsafe.Add(a, uint32(f+h)))
	i = *(*int32)(unsafe.Add(a, uint32(H+88)))
	n = 20221800
	o = 0
	j = *(*int32)(unsafe.Add(a, _consts[92]))
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	if j&4 == o {
		s = p
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[94]))
	I = *(*int32)(unsafe.Add(a, uint32(q+16)))
	J = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = I + J
	s = p + r<<2 + (r+3)&-4 + 4
e:
	b = Fn4221(m, s, (int32(uint32(j)>>14)&1+base.B2i32(j&h != o))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = t + 1
f:
	Fn2197(m, b)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if K&4 == 0 {
		goto b
	}
	Fn1893(m, b, n)
	a = m.M
b:
	if b == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
j:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	C = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | L&3
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	D = y + 3824
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = k
g:
	return b
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, H, s, t, u, l, f, v, g, w, I, n, J, d, x, o int32
	var y, z, A, p, h, i, j, k, e, K, L, N, b, O, B, C int32
	var P, Q, q, R, S, T, U, c, D, E, V, F, W, X, Y, Z int32
	var r int32
	if !(-1 < l2) {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, H, 16908232)
		a = m.M
		return G
	}
	switch l0 + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, Z, 16944782)
	a = m.M
	r = Y
c:
	return r
g:
	X = Fn3058(m, l1, l2)
	a = m.M
	return X
f:
	W = Fn3057(m, l1, l2)
	a = m.M
	return W
e:
	switch l2 {
	case 0:
		r = 20275416
		goto c
	case 1:
		goto h
	default:
	}
	l = l1 + l2
	f = l1
i:
	v = 127
	if uint32(l) <= uint32(f) {
		d = v
		goto d
	}
	if f&3 == 0 {
		goto j
	}
	n = f
k:
	J = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -1 < J {
		f = n + 1
		goto i
	}
l:
	d = 255
d:
	if l2 != 0 {
		goto m
	}
	c = 20275416
a:
	if c != 0 {
		goto n
	}
	return 0
h:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	t = s & 255
	if s < 0 {
		goto o
	}
	u = t*24 + 20302276
p:
	return u
o:
	u = t<<5 + 20301252
	goto p
j:
	g = f
q:
	w = g + 4
	if uint32(l) < uint32(w) {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I&-2139062144 == 0 {
		g = w
		goto q
	}
	goto l
r:
	if g == l {
		d = v
		goto d
	}
	n = g
	goto k
n:
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if D&32 == 0 {
		goto s
	}
	if D&64 != 0 {
		goto t
	}
	E = 28
u:
	F = c + E
v:
	if l2 == 0 {
		r = c
		goto c
	}
	base.MemoryCopy(m, F, l1, l2)
	return c
m:
	if 128 <= uint32(d) {
		goto w
	}
	x = 1
	h = 20
	i = x
	j = 0
	k = 64
	e = x
b:
	if -1 < l2 {
		goto x
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, L, 16786371)
	a = m.M
	c = K
	goto a
y:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, U, 16786321)
	a = m.M
	c = T
	goto a
w:
	o = 28
	if !(256 <= uint32(d)) {
		y = 1
		z = 0
		h = o
		i = y
		j = z
		k = z
		e = y
		goto b
	}
	if !(65536 <= uint32(d)) {
		A = 0
		h = o
		i = A
		j = 1
		k = A
		e = 2
		goto b
	}
	if 1114112 <= uint32(d) {
		goto y
	}
	p = 0
	h = o
	i = p
	j = p
	k = p
	e = 4
	goto b
x:
	if !(uint32(l2) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(e))%32)))) {
		N = Fn4137(m)
		a = m.M
		c = N
		goto a
	}
	b = Fn2372(m, h+e*(l2+1))
	a = m.M
	if b == 0 {
		O = Fn4137(m)
		a = m.M
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	B = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = B + 1
z:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l2
	C = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = P&-256 | e<<2 | k | 32
	if !(127 < uint32(d)) {
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+l2))) = uint8(Q)
		c = b
		goto a
	}
	q = b + 28
	if i != 0 {
		R = 0
		*(*uint8)(unsafe.Add(a, uint32(q+l2))) = uint8(R)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if j != 0 {
		S = 0
		*(*uint16)(unsafe.Add(a, uint32(q+l2<<1))) = uint16(S)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q+l2<<2))) = 0
	c = b
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(c+28)))
	F = V
	goto v
t:
	E = 20
	goto u
}
func Fn3110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, z, A, d, X, Y, Z, g, aa, ab, ac, ad, B, ae, af, f int32
	var C, ag, ah, ai, aj, ak, al, am, D, u, h, an, b, k, ao, ap int32
	var aq, ar, as, at, E, l, au, n, av, F, G, aw, ax, ay, az, aA int32
	var aB, e, p, H, I, c, aC, i, aD, q, aE, r, aF, s, aG, v int32
	var j, J, K, L, N, w, O, P, Q, x, R, S, aH, o, T, U int32
	var aI, V, W, y int32
	_, _ = av, ay
	if l0 != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = A
	if A != 0 {
		goto g
	}
	Fn2144(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 1
j:
	d = Fn6806(m, l0)
	a = m.M
	if d == 0 {
		return 0
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&8 == 0 {
		goto k
	}
	c = d
l:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = c + 16
	if i&3 == 0 {
		j = i
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aD != 0 {
		goto m
	}
	T = i - i
n:
	if aC == T {
		goto o
	}
	U = 0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aI, 16912549)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		y = U
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		y = U
		goto e
	}
	Fn2144(m, c)
	a = m.M
	return 0
k:
	Z = 0
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	if aa == Z {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	ad = Fn3092(m, d, ab, ac)
	a = m.M
	p = ad
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if p != 0 {
		c = p
		goto l
	}
	return 0
p:
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	if B != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
		af = Fn3093(m, d, B, ae)
		a = m.M
		p = af
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	C = 1
	if f == 0 {
		u = C
		goto f
	}
	ag = Fn12698(m, f, 17243816)
	a = m.M
	if ag == 0 {
		u = C
		goto f
	}
	ah = Fn12698(m, f, 17243844)
	a = m.M
	if ah != 0 {
		goto q
	}
	h = 2
c:
	an = m.G0
	b = an - 48
	m.G0 = b
	k = Fn3074(m, d, b+44)
	a = m.M
	if k != 0 {
		goto r
	}
	e = 0
a:
	m.G0 = b + 48
	p = e
	goto h
f:
	h = u
	goto c
q:
	ai = Fn12698(m, f, 17243908)
	a = m.M
	if ai == 0 {
		h = 3
		goto c
	}
	aj = Fn12698(m, f, 17243940)
	a = m.M
	if aj == 0 {
		h = 4
		goto c
	}
	ak = Fn12698(m, f, 17243968)
	a = m.M
	if ak == 0 {
		h = 5
		goto c
	}
	al = Fn12698(m, f, 17244036)
	a = m.M
	if al == 0 {
		h = 6
		goto c
	}
	am = Fn12698(m, f, 17244092)
	a = m.M
	if am != 0 {
		goto s
	}
	D = 7
t:
	u = D
	goto f
s:
	D = 8
	goto t
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap = Fn12700(m, k)
	a = m.M
	if ao != ap {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ar, 16867040)
		a = m.M
		Fn2365(m, k)
		a = m.M
		e = aq
		goto a
	}
	as = Fn5227(m, k, b+40, b+36, b+32, 0, h)
	a = m.M
	Fn2365(m, k)
	a = m.M
	switch as + 3 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 3:
		goto w
	}
	ay = Fn4137(m)
	a = m.M
	e = 0
	goto a
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aA = Fn742(m, az)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2361(m, aB)
	a = m.M
	e = aA
	goto a
u:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ax, 16868445)
	a = m.M
	e = aw
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = at
	*(*int32)(unsafe.Add(a, uint32(b))) = 16928606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 1
	l = 0
	au = *(*int32)(unsafe.Add(a, _consts[102]))
	n = Fn867(m, au, 16835663, b)
	a = m.M
	if n == l {
		e = l
		goto a
	}
	av = Fn3806(m, n)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		e = l
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		e = l
		goto a
	}
	Fn2144(m, n)
	a = m.M
	e = l
	goto a
e:
	return y
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	y = 131072
	goto e
d:
	T = o - i
	goto n
b:
	J = j + -5
	K = j + -4
x:
	L = 4
	N = J + L
	w = K + L
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = w
		goto x
	}
	Q = N
	x = w
y:
	R = 1
	S = Q + R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aH != 0 {
		Q = S
		x = x + R
		goto y
	}
	o = S
	goto d
m:
	q = c + 17
	if q&3 == 0 {
		j = q
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aE == 0 {
		o = q
		goto d
	}
	r = c + 18
	if r&3 == 0 {
		j = r
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aF == 0 {
		o = r
		goto d
	}
	s = c + 19
	if s&3 == 0 {
		j = s
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aG == 0 {
		o = s
		goto d
	}
	v = c + 20
	if v&3 != 0 {
		o = v
		goto d
	}
	j = v
	goto b
}
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, L, N, O, P, Q, R, S, b, n, o, p, q, T, r, s int32
	var d, t, u, e, v, w, U, x, y, V, z, A, f, g, h, B int32
	var C, D, E, F, i, j, G, c, H, I, J, K, W, k int32
	l = 20199428
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 == 0 {
		k = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&16 == 0 {
		k = l
		goto a
	}
	if l0 != l1 {
		goto e
	}
	if uint32(l2) < 6 {
		goto f
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	b = Fn3052(m, 16885718)
	a = m.M
	if b == Q {
		goto b
	}
	Fn4107(m, S, R, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	return 0
a:
	return k
f:
	W = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[103])))
	k = W
	goto a
e:
	if l2&-2 != 2 {
		goto g
	}
	p = 0
	q = 8
	T = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	if T != r {
		j = p
		goto c
	}
	s = 16
	d = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	t = 2
	u = 7
	e = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	v = int32(uint32(e)>>(uint(t)%32)) & u
	if int32(uint32(d)>>(uint(t)%32))&u != v {
		j = p
		goto c
	}
	if e&32 == 0 {
		goto h
	}
	if e&64 != 0 {
		goto i
	}
	w = 28
j:
	x = l0 + w
k:
	if d&32 == 0 {
		goto l
	}
	if d&64 != 0 {
		goto m
	}
	y = 28
n:
	z = l1 + y
o:
	A = v * r
	f = 0
	if A == f {
		i = f
		goto d
	}
	g = x
	h = z
	B = A
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != D {
		goto q
	}
	E = 1
	F = B + -1
	if F != 0 {
		g = g + E
		h = h + E
		B = F
		goto p
	}
	i = f
d:
	j = base.B2i32(i == 0)
c:
	if j^base.B2i32(l2 == 3) != 0 {
		goto r
	}
	G = 20150632
s:
	return G
g:
	c = Fn3168(m, l0, l1)
	a = m.M
	switch l2 {
	default:
	case 1:
		goto t
	case 2, 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	}
	if c < 0 {
		goto x
	}
	H = 20150632
y:
	return H
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = U
	goto k
i:
	w = 20
	goto j
l:
	V = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	z = V
	goto o
m:
	y = 20
	goto n
q:
	i = C - D
	goto d
r:
	G = 20150616
	goto s
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if -1 < c {
		goto z
	}
	K = 20150632
A:
	return K
t:
	if c < 1 {
		goto B
	}
	J = 20150632
C:
	return J
v:
	if 0 < c {
		goto D
	}
	I = 20150632
E:
	return I
x:
	H = 20150616
	goto y
D:
	I = 20150616
	goto E
B:
	J = 20150616
	goto C
z:
	K = 20150616
	goto A
}
func Fn3195(m *base.Module, l0 int32) {
	a := m.M
	var ak, w, d, x, al, y, j, z, k, am, A, B, an, ao, ap, C int32
	var aq, ar, as, at, au, h, b, av, g, l, aw, ax, ay, az, n, aA int32
	var D, E, e, aB, F, G, aC, H, aD, I, J, aE, K, L, N, O int32
	var aF, c, aG, P, o, aH, Q, p, R, q, aI, S, T, aJ, aK, aL int32
	var U, aM, aN, aO, V, aP, aQ, W, r, X, s, aR, Y, Z, aS, aT int32
	var aU, aa, aV, aW, aX, aY, f, ab, t, ac, aZ, ad, a0, i, ae, a1 int32
	var a2, a3, af, u, ag, v, a4, ah, ai, a5, a6, a7, aj, a8, a9, ba int32
	_ = aE
	ak = m.G0
	w = 16
	d = ak - w
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if x&128 == 0 {
		goto l
	}
	al = Fn4217(m, l0)
	a = m.M
	if al == 0 {
		goto f
	}
	y = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == 0 {
		goto f
	}
	z = -4
	k = l0 + z
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	A = am & z
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	B = j + 4
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an&3 | A
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	C = ap + 3824
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aq + -1
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar & 1
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < as {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
b:
	m.G0 = d + 16
	return
l:
	switch x & 3 {
	case 0:
		goto c
	case 1:
		goto m
	default:
	}
	a3 = Fn4217(m, l0)
	a = m.M
	if a3 == 0 {
		goto g
	}
	af = l0 + -8
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	if u == 0 {
		goto g
	}
	ag = -4
	v = l0 + ag
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = a4 & ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	ai = u + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5&3 | ah
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = a6
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
	aj = a7 + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + -1
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 & 1
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ba {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
n:
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ab = 96
	if f&ab == ab {
		i = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if t == 0 {
		i = f
		goto d
	}
	if f&32 == 0 {
		goto o
	}
	if f&64 != 0 {
		goto p
	}
	ac = 28
q:
	ad = l0 + ac
r:
	if t == ad {
		i = f
		goto d
	}
	Fn2365(m, t)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = a0
d:
	if i&32 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ae == 0 {
		goto h
	}
	Fn2365(m, ae)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+160)))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < at {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
s:
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	h = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[104])))
	b = d + 12
	av = m.G0
	g = av - 16
	m.G0 = g
	l = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if aw&32 != 0 {
		goto t
	}
	if b == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
u:
	if l == 20193232 {
		goto v
	}
	ax = Fn2627(m, l, 20193232)
	a = m.M
	if ax == 0 {
		goto w
	}
v:
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ay, 16879578)
	a = m.M
	c = -1
a:
	m.G0 = g + 16
	switch c + 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aY {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
y:
	aQ = Fn4217(m, l0)
	a = m.M
	if aQ == 0 {
		goto i
	}
	W = l0 + -8
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	if r == 0 {
		goto i
	}
	X = -4
	s = l0 + X
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = aR & X
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	Z = r + 4
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS&3 | Y
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = aU + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aV + -1
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aW & 1
i:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
z:
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	aG = m.G0
	P = 16
	o = aG - P
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	Fn4120(m, 16982635, d, 0)
	a = m.M
	m.G0 = o + P
	aH = Fn4217(m, l0)
	a = m.M
	if aH == 0 {
		goto j
	}
	Q = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	if p == 0 {
		goto j
	}
	R = -4
	q = l0 + R
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	S = aI & R
	*(*int32)(unsafe.Add(a, uint32(S))) = p
	T = p + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ&3 | S
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	U = aL + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + -1
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aN & 1
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aO {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
A:
	V = l0 + 16
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aP&-4 | 2
	goto b
t:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az != 0 {
		goto B
	}
	n = 0
	if b == n {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = n
	goto a
w:
	Fn4147(m, 16960634, 3288)
	a = m.M
	c = -1
	goto a
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aA != 20225472 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != -1 {
		O = D
		goto k
	}
C:
	E = Fn2165(m, l0)
	a = m.M
	if E != -1 {
		O = E
		goto k
	}
	e = Fn4125(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if aB == F {
		goto D
	}
	Fn4105(m, e)
	a = m.M
e:
	N = -1
	if b == 0 {
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = N
	goto a
k:
	aF = Fn1821(m, h, l0, O, b)
	a = m.M
	c = aF
	goto a
D:
	G = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if G != 20193232 {
		goto E
	}
	I = 17036955
	J = F
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	aE = Fn4103(m, J, I, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
	goto e
E:
	aC = Fn2627(m, G, 20193232)
	a = m.M
	if aC != 0 {
		goto G
	}
	H = 17036996
H:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	I = H
	J = aD
	goto F
G:
	H = 17036955
	goto H
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = aZ
	goto r
p:
	ac = 20
	goto q
}
func Fn3244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, H, I, f, r, s, J, K, L, o, t, N, i, O int32
	var P, Q, d, j, u, v, w, p, x, y, z, q, g, k, l, n int32
	var e, R, b, S, A, B, T, U, V, W, X, Y, c, h, C, Z int32
	var D, aa int32
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&16 != 0 {
		goto d
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn3052(m, 16885718)
	a = m.M
	if f == G {
		goto b
	}
	Fn4107(m, I, H, f)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	return 0
d:
	if l1 < 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < J {
		goto f
	}
e:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, L, 16929449)
	a = m.M
	return K
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o&32 == 0 {
		goto g
	}
	if o&64 != 0 {
		goto h
	}
	t = 28
i:
	i = l0 + t
j:
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i+l1<<2)))
	d = Q
m:
	if 255 < uint32(d) {
		goto n
	}
	j = d
o:
	if uint32(j) < 128 {
		goto p
	}
	u = j<<5 + 20301252
q:
	return u
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = N
	goto j
h:
	t = 20
	goto i
n:
	v = 1
	if 128 <= uint32(d) {
		goto r
	}
	w = 1
	g = 20
	k = w
	l = 0
	n = 64
	e = w
c:
	if uint32(v) < uint32(int32(uint32(g^2147483647)>>(uint(base.I32_ctz(e))%32))) {
		goto s
	}
	R = Fn4137(m)
	a = m.M
	c = R
a:
	if c != 0 {
		goto t
	}
	return 0
l:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1<<1))))
	d = P
	goto m
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+l1))))
	j = O
	goto o
p:
	u = j*24 + 20302276
	goto q
t:
	h = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if h&28 != 8 {
		goto u
	}
	if h&32 == 0 {
		goto v
	}
	if h&64 != 0 {
		goto w
	}
	C = 28
x:
	*(*uint16)(unsafe.Add(a, uint32(c+C))) = uint16(d)
	return c
y:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, Y, 16786321)
	a = m.M
	c = X
	goto a
r:
	p = 28
	if !(256 <= uint32(d)) {
		x = 1
		y = 0
		g = p
		k = x
		l = y
		n = y
		e = x
		goto c
	}
	if !(65536 <= uint32(d)) {
		z = 0
		g = p
		k = z
		l = 1
		n = z
		e = 2
		goto c
	}
	if 1114112 <= uint32(d) {
		goto y
	}
	q = 0
	g = p
	k = q
	l = q
	n = q
	e = 4
	goto c
s:
	b = Fn2372(m, g+e*2)
	a = m.M
	if b == 0 {
		S = Fn4137(m)
		a = m.M
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	A = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = A + 1
z:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = v
	B = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = T&-256 | e<<2 | n | 32
	if !(127 < uint32(d)) {
		U = 0
		*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(U)
		c = b
		goto a
	}
	if k != 0 {
		V = 0
		*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(V)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if l != 0 {
		W = 0
		*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(W)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	c = b
	goto a
u:
	if h&32 == 0 {
		goto A
	}
	if h&64 != 0 {
		goto B
	}
	D = 28
C:
	*(*int32)(unsafe.Add(a, uint32(c+D))) = d
	return c
v:
	Z = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(d)
	return c
w:
	C = 20
	goto x
A:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	return c
B:
	D = 20
	goto C
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aj, d, D, e, b, ak, al, am, h, E, F, r, s, G, an, H int32
	var t, I, J, ao, K, u, L, N, ap, O, i, aq, f, j, P, ar int32
	var Q, v, w, R, as, S, x, y, T, at, U, k, l, V, au, c int32
	var av, g, W, n, o, X, Y, z, Z, aa, A, ab, ac, p, ad, B int32
	var ae, af, C, ag, q, ah, ai int32
	aj = m.G0
	d = aj - 16
	m.G0 = d
	if 1 <= l2 {
		goto h
	}
	ai = 0
i:
	m.G0 = d + 16
	return ai
h:
	D = 0
	e = D
	b = D
j:
	switch l0 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+b<<2)))
	h = am
f:
	E = d + 4
	if h != 931 {
		goto m
	}
	F = -1
	r = b + F
	switch l0 + F {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if r < 0 {
		goto a
	}
	u = b<<2 + l1 + -4
	L = b
p:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = Fn3034(m, N)
	a = m.M
	if ap == 0 {
		i = N
		goto d
	}
	O = L + -1
	if O < 1 {
		goto a
	}
	u = u + -4
	L = O
	goto p
q:
	ai = q
	goto i
l:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1+b<<1))))
	h = al
	goto f
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	h = ak
	goto f
e:
	ah = b + 1
	if ah != l2 {
		e = q
		b = ah
		goto j
	}
	goto q
g:
	if g < 1 {
		q = e
		goto e
	}
	if g == 1 {
		B = e
		ae = 0
		goto r
	}
	W = 0
	n = l3 + e<<2
	o = d + 4
	X = W
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(z) < uint32(Y) {
		goto t
	}
	Z = z
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	A = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(A) < uint32(aa) {
		goto v
	}
	ab = A
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab
	*(*int32)(unsafe.Add(a, uint32(n+4))) = A
	ac = 8
	p = X + -2
	if W-g&2147483646 != p {
		n = n + ac
		o = o + ac
		X = p
		goto s
	}
	ad = e - p
	if g&1 == 0 {
		q = ad
		goto e
	}
	B = ad
	ae = 0 - p
r:
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	C = *(*int32)(unsafe.Add(a, uint32(d+4+ae<<2)))
	if uint32(C) < uint32(af) {
		goto x
	}
	ag = C
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	*(*int32)(unsafe.Add(a, uint32(l3+B<<2))) = C
	q = B + 1
	goto e
m:
	av = Fn3029(m, h, E)
	a = m.M
	g = av
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	g = 1
	goto g
a:
	c = 963
	goto b
d:
	aq = Fn3033(m, i)
	a = m.M
	if aq == 0 {
		goto a
	}
	f = b + 1
	if l2 <= f {
		k = i
		l = f
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	x = b<<2 + l1 + 4
	y = f
B:
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	at = Fn3034(m, T)
	a = m.M
	if at == 0 {
		k = T
		l = y
		goto c
	}
	U = y + 1
	if l2 == U {
		c = 962
		goto b
	}
	x = x + 4
	y = U
	goto B
C:
	t = b<<1 + l1 + -2
	I = b
D:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ao = Fn3034(m, J)
	a = m.M
	if ao == 0 {
		i = J
		goto d
	}
	K = I + -1
	if K < 1 {
		goto a
	}
	t = t + -2
	I = K
	goto D
E:
	s = b
F:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+s))))
	an = Fn3034(m, G)
	a = m.M
	if an == 0 {
		i = G
		goto d
	}
	H = s + -1
	if H < 1 {
		goto a
	}
	s = H
	goto F
n:
	if r < 0 {
		goto a
	}
	goto E
o:
	if r < 0 {
		goto a
	}
	goto C
c:
	V = 962
	if l == l2 {
		c = V
		goto b
	}
	au = Fn3033(m, k)
	a = m.M
	if au == 0 {
		c = V
		goto b
	}
	goto a
A:
	v = b<<1 + l1 + 2
	w = f
G:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	as = Fn3034(m, R)
	a = m.M
	if as == 0 {
		k = R
		l = w
		goto c
	}
	S = w + 1
	if l2 != S {
		v = v + 2
		w = S
		goto G
	}
	c = 962
	goto b
z:
	j = f
H:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	ar = Fn3034(m, P)
	a = m.M
	if ar == 0 {
		k = P
		l = j
		goto c
	}
	Q = j + 1
	if l2 != Q {
		j = Q
		goto H
	}
	c = 962
	goto b
t:
	Z = Y
	goto u
v:
	ab = aa
	goto w
x:
	ag = af
	goto y
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var T, U, r, s, g, V, W, X, Y, x, Z, aa, ab, ac, ad, ae int32
	var e, y, af, ag, z, ah, t, h, n, ai, k, A, aj, ak, i, al int32
	var u, B, d, am, an, v, C, ao, D, o, b, E, F, p, ap, G int32
	var H, l, j, aq, I, J, K, w, L, N, c, O, P, f, Q, R int32
	var q int32
	var S, ar, as, at int64
	_, _, _ = ao, ap, aq
	T = 0
	U = m.G0
	r = U - 16
	m.G0 = r
	s = Fn12685(m, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	if V == T {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	Y = Fn3050(m, l1, s, W, X, 0)
	a = m.M
	e = Y
e:
	if e != 0 {
		goto i
	}
	q = -1
d:
	m.G0 = r + 16
	return q
i:
	if l3 != 0 {
		goto j
	}
	h = 0
k:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l6
	n = -1
	ai = m.G0
	k = ai - 48
	m.G0 = k
	A = k + 12
	Fn2994(m, A)
	a = m.M
	aj = Fn3065(m, A, l5, l6)
	a = m.M
	if n < aj {
		goto l
	}
	Fn2998(m, k+12)
	a = m.M
	i = 0
m:
	m.G0 = k + 48
	if i == 0 {
		c = n
		goto a
	}
	al = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u == al {
		goto n
	}
	B = u + 8
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	if d != 0 {
		goto o
	}
n:
	am = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn4116(m, am, 16865825)
	a = m.M
	c = n
a:
	if h == 0 {
		f = c
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		f = c
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		f = c
		goto b
	}
	Fn2144(m, h)
	a = m.M
	f = c
b:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		q = f
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		q = f
		goto d
	}
	Fn2144(m, e)
	a = m.M
	q = f
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	if x != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
		aa = Fn3079(m, l1, s, x, Z)
		a = m.M
		e = aa
		goto e
	}
	ab = Fn4789(m, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(ab+76)))
	ad = Fn3094(m, ac)
	a = m.M
	ae = Fn3105(m, l1, s, ad, 0)
	a = m.M
	e = ae
	goto e
j:
	y = Fn12685(m, l3)
	a = m.M
	if -1 < y {
		goto p
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ag, 16900328)
	a = m.M
	t = af
q:
	if t != 0 {
		h = t
		goto k
	}
	f = -1
	goto b
p:
	z = 0
	ah = Fn3050(m, l3, y, 1, z, z)
	a = m.M
	t = ah
	goto q
l:
	ak = Fn3011(m, k+12)
	a = m.M
	i = ak
	goto m
o:
	S = Fn5114(m)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	if S != ar {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = an + 1
s:
	D = 0
	o = Fn3420(m, u, l0, i, e, l2, h, l4, D, D)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(B)))
	E = b + 5576
	as = Fn5114(m)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if as != at {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = F + -1
c:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	if o == 0 {
		c = n
		goto a
	}
	w = 0
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		c = w
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		c = w
		goto a
	}
	Fn2144(m, o)
	a = m.M
	c = w
	goto a
r:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))))
	if v != 0 {
		goto u
	}
	C = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))) = uint8(C)
	if v == 0 {
		goto w
	}
	ao = Fn4595(m, d+5576, -1, 1)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))) = S
	goto s
u:
	C = v
	goto v
t:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))))
	ap = base.B2i32(p == 1)
	if p == 1 {
		goto x
	}
	G = p
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uint8(G)
	if p == 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))))
	if H&1 == 0 {
		goto g
	}
	l = H
z:
	if l&2 == 0 {
		goto A
	}
	Fn4674(m, E, 1904, E)
	a = m.M
	goto c
x:
	G = 0
	goto y
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto g
A:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))))
	aq = base.B2i32(j == l&255)
	if j == l&255 {
		goto C
	}
	I = j
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uint8(I)
	if j == l&255 {
		goto c
	}
	if j&1 != 0 {
		l = j
		goto z
	}
	goto B
C:
	I = 0
	goto D
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, B, b, e, l, C, g, n, D, E, F, G, H, i, I int32
	var J, o, K, L, N, p, d, O, f, P, Q, q, r, s, c, t int32
	var R, S, u, v, w, h, x, y, z, A int32
	_, _ = G, K
	if l1 == 0 {
		return 20198636
	}
	j = 16879720
	k = 0
	B = m.G0
	b = B - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(e+788)))
	if uint32(l) <= uint32(b) {
		i = k
		goto b
	}
	if uint32(b) < uint32(l+-16384) {
		i = k
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if uint32(b) < uint32(C) {
		goto h
	}
	g = e + 44
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	E = base.I32_div_s(D-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	G = Fn4108(m, e, F, 16857192, b+16)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H + -1
i:
	i = base.B2i32(n == 0)
b:
	m.G0 = b + 112
	if i != 0 {
		return 0
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != 1 {
		w = 0
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	p = 0
	d = Fn2626(m, N, p, p)
	a = m.M
	if d != 0 {
		goto j
	}
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	J = base.I32_div_s(I-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	o = b + 32
	K = Fn12657(m, o, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	return 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
c:
	return w
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn1648(m, O)
	a = m.M
	if f == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	Q = Fn2171(m, d, P, f)
	a = m.M
	if Q == -1 {
		h = f
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s != 0 {
		goto k
	}
	c = 20198636
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0+936)))
	S = Fn2171(m, d, R, c)
	a = m.M
	if S == -1 {
		h = c
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	w = d
	goto c
k:
	c = s
	goto l
}
func Fn3616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, d, f, aa, ab, ac, g, D, h, i, E, c, j, F, ad, G int32
	var ae, H, af, k, l, n, I, ag, J, ah, K, ai, o, p, q, L int32
	var aj, N, ak, O, al, r, s, am, an, ao, b, t, u, P, ap, Q int32
	var aq, R, ar, v, w, x, S, as, T, at, U, au, y, z, A, V int32
	var av, W, aw, X, ax, B, C, ay, az, aA, Y, e int32
	_, _, _ = ac, ao, aA
	Z = m.G0
	d = Z - 48
	m.G0 = d
	if l0 == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16844630
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = Fn4103(m, ab, 16858588, d)
	a = m.M
	e = aa
a:
	m.G0 = d + 48
	return e
l:
	g = 1
	if f < g {
		e = g
		goto a
	}
	D = f
	h = l0 + 8
m:
	i = 16920033
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if F&64 == j {
		k = j
		goto b
	}
	ad = Fn12685(m, i)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ad != G {
		k = j
		goto b
	}
	if F&32 == 0 {
		goto n
	}
	H = c + 20
o:
	af = Fn12675(m, H, i, G)
	a = m.M
	k = base.B2i32(af == 0)
b:
	if k != 0 {
		s = i
		goto c
	}
	l = 16909273
	n = 0
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I&64 == n {
		o = n
		goto d
	}
	ag = Fn12685(m, l)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ag != J {
		o = n
		goto d
	}
	if I&32 == 0 {
		goto p
	}
	K = c + 20
q:
	ai = Fn12675(m, K, l, J)
	a = m.M
	o = base.B2i32(ai == 0)
d:
	if o != 0 {
		s = l
		goto c
	}
	p = 16915469
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if L&64 == q {
		r = q
		goto e
	}
	aj = Fn12685(m, p)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aj != N {
		r = q
		goto e
	}
	if L&32 == 0 {
		goto r
	}
	O = c + 20
s:
	al = Fn12675(m, O, p, N)
	a = m.M
	r = base.B2i32(al == 0)
e:
	if r == 0 {
		goto t
	}
	s = p
c:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Fn4103(m, an, 16794648, d+32)
	a = m.M
	e = am
	goto a
u:
	e = g
	goto a
t:
	b = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if b == 0 {
		goto f
	}
	t = 16920033
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if P&64 == u {
		v = u
		goto g
	}
	ap = Fn12685(m, t)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ap != Q {
		v = u
		goto g
	}
	if P&32 == 0 {
		goto v
	}
	R = b + 20
w:
	ar = Fn12675(m, R, t, Q)
	a = m.M
	v = base.B2i32(ar == 0)
g:
	if v != 0 {
		C = t
		goto h
	}
	w = 16909273
	x = 0
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if S&64 == x {
		y = x
		goto i
	}
	as = Fn12685(m, w)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if as != T {
		y = x
		goto i
	}
	if S&32 == 0 {
		goto x
	}
	U = b + 20
y:
	au = Fn12675(m, U, w, T)
	a = m.M
	y = base.B2i32(au == 0)
i:
	if y != 0 {
		C = w
		goto h
	}
	z = 16915469
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if V&64 == A {
		B = A
		goto j
	}
	av = Fn12685(m, z)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if av != W {
		B = A
		goto j
	}
	if V&32 == 0 {
		goto z
	}
	X = b + 20
A:
	ax = Fn12675(m, X, z, W)
	a = m.M
	B = base.B2i32(ax == 0)
j:
	if B == 0 {
		goto f
	}
	C = z
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn4103(m, az, 16794648, d+16)
	a = m.M
	e = ay
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c+28)))
	H = ae
	goto o
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = ah
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = ak
	goto s
f:
	Y = D + -1
	if Y != 0 {
		D = Y
		h = h + 4
		goto m
	}
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	R = aq
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(b+28)))
	U = at
	goto y
z:
	aw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	X = aw
	goto A
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ao, l, v, w, ap, x, y, aq, ar, e, n, as, at, z, au int32
	var A, av, B, aw, C, i, D, E, ax, F, G, H, I, J, K, o int32
	var L, ay, az, N, c, aA, p, O, P, aB, Q, R, aC, aD, f, aE int32
	var aF, aG, aH, S, T, U, q, V, aI, aJ, r, W, aK, aL, X, aM int32
	var Y, Z, aN, aa, aO, aP, ab, aQ, d, j, ac, aR, ad, s, aS, t int32
	var aT, aU, h, ae, aV, af, ag, ah, aW, ai, aX, aY, aZ, a0, a1, aj int32
	var g, a2, a3, a4, a5, ak, al, am, k, an, b int32
	_ = a1
	u = 1
	if l2 != 0 {
		b = u
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ao + -3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		b = u
	}
a:
	return b
h:
	o = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(o) < uint32(L+-1) {
		b = o
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 22 {
		b = o
		goto a
	}
	N = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aA + -3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		d = 1
	}
b:
	j = d
c:
	if j == 0 {
		b = 0
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aR != 22 {
		b = 1
		goto a
	}
	ad = 4
	s = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = *(*int32)(unsafe.Add(a, uint32(aS+ad)))
	if L != 1 {
		goto l
	}
	aT = Fn531(m, s, t)
	a = m.M
	g = aT
m:
	if g != 0 {
		goto n
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[110]))
	a4 = Fn4122(m, a3)
	a = m.M
	if a4 != 0 {
		k = a2
		goto d
	}
	Fn4127(m)
	a = m.M
o:
	k = 1
d:
	an = k
p:
	b = an
	goto a
i:
	l = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(l) < uint32(v+-3) {
		b = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap != 22 {
		b = l
		goto a
	}
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(w+x)))
	if v != x {
		goto q
	}
	aq = Fn555(m, y)
	a = m.M
	e = aq
r:
	if e != 0 {
		goto s
	}
	n = 0
	as = *(*int32)(unsafe.Add(a, _consts[110]))
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if z == n {
		A = n
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = au
t:
	av = Fn4118(m, A, as)
	a = m.M
	if av != 0 {
		b = n
		goto a
	}
	B = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aw + 88
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if i == B {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
e:
	return 1
q:
	ar = Fn556(m, y)
	a = m.M
	e = ar
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	F = Fn1567(m, ax, e)
	a = m.M
	if F < 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	if -1 < F {
		goto u
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		b = I
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		b = I
		goto a
	}
	Fn2144(m, e)
	a = m.M
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = e
	return 1
j:
	q = 1
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(q) < uint32(V+-1) {
		d = q
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 22 {
		d = q
		goto b
	}
	r = 0
	W = c + 4
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = Fn3639(m, aK, l1, r)
	a = m.M
	if aL == r {
		d = r
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if aM != 22 {
		d = 1
		goto b
	}
	Y = 4
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(aN+Y)))
	if V != 1 {
		goto v
	}
	aO = Fn531(m, Z, aa)
	a = m.M
	ab = aO
w:
	aQ = Fn3638(m, c, ab, l1)
	a = m.M
	d = aQ
	goto b
k:
	p = 1
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(p) < uint32(O+-3) {
		d = p
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if aB != 22 {
		d = p
		goto b
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	if O != Q {
		goto x
	}
	aC = Fn555(m, R)
	a = m.M
	f = aC
y:
	if f != 0 {
		goto z
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[110]))
	aG = Fn4122(m, aF)
	a = m.M
	if aG != 0 {
		d = aE
		goto b
	}
	Fn4127(m)
	a = m.M
	j = 1
	goto c
x:
	aD = Fn556(m, R)
	a = m.M
	f = aD
	goto y
z:
	aH = Fn4699(m, l1, f)
	a = m.M
	if -1 < aH {
		goto A
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		d = S
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		d = S
		goto b
	}
	Fn2144(m, f)
	a = m.M
	j = 0
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	j = 1
	goto c
v:
	aP = Fn529(m, Z, aa)
	a = m.M
	ab = aP
	goto w
l:
	aU = m.G0
	h = aU - 16
	m.G0 = h
	ae = Fn524(m, s, t, 4)
	a = m.M
	if ae != 20199428 {
		aj = ae
		goto B
	}
	aV = 0
	af = *(*int32)(unsafe.Add(a, _consts[111]))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, _consts[111])) = ag
	if ag != 0 {
		goto g
	}
	Fn2144(m, 20199428)
	a = m.M
g:
	ah = 4
	aW = *(*int32)(unsafe.Add(a, uint32(t+ah)))
	ai = 12
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ai)))
	aY = *(*int32)(unsafe.Add(a, uint32(s+ah)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aX
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = Fn4103(m, a0, 17045799, h)
	a = m.M
	aj = aV
B:
	m.G0 = h + 16
	g = aj
	goto m
n:
	a5 = Fn4699(m, l1, g)
	a = m.M
	if -1 < a5 {
		goto C
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		k = ak
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		k = ak
		goto d
	}
	Fn2144(m, g)
	a = m.M
	an = 0
	goto p
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = g
	goto o
}
func Fn3863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var as, b, I, at, au, av, aw, ax, ay, o, J, az, K, d, L, p int32
	var q, aA, aB, N, aC, O, P, h, r, aD, s, Q, aE, R, e, S int32
	var t, u, aF, aG, T, aH, U, V, i, v, aI, w, W, X, x, Y int32
	var aJ, f, Z, y, z, aK, aL, aa, aM, ab, ac, j, A, aN, B, C int32
	var aO, ad, g, ae, D, E, aP, aQ, af, aR, ag, ah, k, F, aS, aT int32
	var aU, l, ai, c, G, aV, aj, ak, aW, H, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, al, am, an, n int32
	var ao, a5, a6, a7, a8, ap, a9, ba, bb, bc, aq, bd, be, bf, bg, ar int64
	var bh, bi, bj, bk int64
	as = m.G0
	b = as - 80
	m.G0 = b
	I = -1
	at = Fn3917(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	if at == I {
		n = I
		goto c
	}
	au = Fn3913(m, l0)
	a = m.M
	if au < 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+52))))
	if ax&3 == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	ao = -1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	J = b + 48
	az = m.G0
	K = 16
	d = az - K
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	L = o + 8
	a6 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a6
	p = -1
	q = o + K
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = Fn3828(m, d, aA+1)
	a = m.M
	if aB == p {
		r = p
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = aC
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P == 0 {
		r = p
		goto e
	}
	h = N + O*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 32
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	a7 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = a8
	r = 0
e:
	m.G0 = d + 16
	if r < 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	s = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	ap = -1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	Q = b + 32
	aE = m.G0
	R = 16
	e = aE - R
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	S = s + 8
	ba = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ba
	t = -1
	u = s + R
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	aG = Fn3828(m, e, aF+1)
	a = m.M
	if aG == t {
		v = t
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aH
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	if V == 0 {
		v = t
		goto f
	}
	i = T + U*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 29
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = bc
	v = 0
f:
	m.G0 = e + 16
	if v < 0 {
		goto a
	}
j:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	if l2 != 0 {
		goto k
	}
	W = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	X = 0
	x = 16
	Y = b + x
	aJ = m.G0
	f = aJ - x
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	Z = w + 8
	be = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(f))) = be
	y = -1
	z = w + x
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = Fn3828(m, f, aK+1)
	a = m.M
	if aL == y {
		A = y
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = aM
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	if ac == 0 {
		A = y
		goto g
	}
	j = aa + ab*44
	*(*int32)(unsafe.Add(a, uint32(j))) = 128
	*(*int32)(unsafe.Add(a, uint32(j+4))) = X
	bf = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = bg
	A = 0
g:
	m.G0 = f + 16
	if A < 0 {
		goto a
	}
	if l2 != 0 {
		n = X
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	aO = m.G0
	ad = 16
	g = aO - ad
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	ae = B + 8
	bi = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bi
	D = -1
	E = B + ad
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = Fn3828(m, g, aP+1)
	a = m.M
	if aQ == D {
		F = D
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aR
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	if ah == 0 {
		F = D
		goto h
	}
	k = af + ag*44
	*(*int32)(unsafe.Add(a, uint32(k))) = 256
	*(*int32)(unsafe.Add(a, uint32(k+4))) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = bk
	F = 0
h:
	m.G0 = g + 16
	if -1 < F {
		n = C
		goto c
	}
a:
	aS = Fn4125(m)
	a = m.M
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if aT != 1 {
		c = 0
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	c = l
i:
	G = l0 + 48
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn3919(m, aV)
	a = m.M
	aj = l0 + 52
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	aW = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	H = aW + -1
	if H < 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+H<<2)))
	aZ = Fn880(m, aY, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a1 = Fn513(m, a0, H)
	a = m.M
	if -1 < a1 {
		goto n
	}
	Fn4119(m, 16891908, 0)
	a = m.M
n:
	if c == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	a4 = Fn4546(m, a3, c)
	a = m.M
	if -1 < a4 {
		goto d
	}
	Fn4119(m, 16935205, 0)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	Fn4105(m, aS)
	a = m.M
	n = -1
c:
	m.G0 = b + 80
	return n
k:
	W = l4
	goto l
m:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	if c == al {
		goto b
	}
	goto d
	goto d
}
func Fn3930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, aK, d, K, aL, v, aM, aN, aO, aP, L, N, O, P, aQ int32
	var aR, aS, c, aT, w, aU, e, x, aV, aW, aX, Q, R, p, k, aY int32
	var S, T, aZ, U, a0, V, W, a1, X, Y, Z, a2, a3, f, a4, y int32
	var a5, g, z, a6, a7, a8, aa, ab, q, l, a9, ac, ad, ba, ae, bb int32
	var af, ag, bc, ah, ai, aj, bd, be, h, ak, bf, r, al, bg, bh, A int32
	var am, bi, an, bj, ao, ap, o, B, s, aq, bk, n, ar, as, at, au int32
	var C, D, E, t, bl, bm, bn, F, av, bo, aw, G, ax, ay, az, H int32
	var aA, I, bp, i, aB, bq, aC, u, aD, aE, br, bs, bt, bu, bv, bw int32
	var bx, aF, by, bz, bA, bB, aG, J, aH, j int32
	var bC, bD, aI int64
	_, _, _, _, _, _, _, _ = aS, a1, a2, bc, bd, bp, bw, bB
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	aK = m.G0
	d = aK - 32
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aL = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if aL != 1 {
		L = K
		goto n
	}
	v = 5
	aM = Fn3172(m, l2, 16964689)
	a = m.M
	if aM != 0 {
		c = v
		goto d
	}
	aN = Fn3172(m, l2, 16964341)
	a = m.M
	if aN != 0 {
		c = v
		goto d
	}
	aO = Fn3172(m, l2, 16964773)
	a = m.M
	if aO != 0 {
		c = v
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	L = aP
n:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = Fn4994(m, N, l2)
	a = m.M
	if O != 0 {
		c = O
		goto d
	}
	bC = *(*int64)(unsafe.Add(a, uint32(N+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aQ = *(*int32)(unsafe.Add(a, uint32(P+720)))
	bD = *(*int64)(unsafe.Add(a, uint32(P+732)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = base.I64_rotl(bD, int64(32))
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bC
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = Fn4103(m, aR, 16983315, d)
	a = m.M
	c = -1
d:
	m.G0 = d + 32
	switch c + 1 {
	case 0:
		j = c
		goto a
	default:
	case 6:
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = *(*int32)(unsafe.Add(a, uint32(a4+744)))
	a5 = m.G0
	g = a5 - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if z == 20193232 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if a6&536870912 != 0 {
		goto e
	}
	a7 = Fn2627(m, z, 20193232)
	a = m.M
	if a7 != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	h = 0
b:
	m.G0 = g + 16
	if h == 0 {
		goto h
	}
	ak = h
p:
	bf = m.G0
	r = bf - 16
	m.G0 = r
	al = Fn1653(m, ak, r+12)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bg == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bh, 16900847)
	a = m.M
q:
	m.G0 = r + 16
	if al != -1 {
		j = al
		goto a
	}
h:
	A = -1
	am = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if an == am {
		ao = am
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = bj
r:
	if ao != 0 {
		j = A
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	if ap != 0 {
		B = ap
		goto s
	}
	o = Fn2362(m, 16)
	a = m.M
	if o == 0 {
		goto t
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(o))) = aI
	*(*int32)(unsafe.Add(a, uint32(l1+104))) = o
	B = o
s:
	s = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if s == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if aq < 1073741824 {
		H = s
		aA = aq
		goto i
	}
	I = s
j:
	i = I
k:
	if i != 0 {
		goto v
	}
	aB = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bq + 88
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if u == aB {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto f
	}
	Fn2144(m, u)
	a = m.M
f:
	br = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+720)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bu
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	bw = Fn4103(m, bv, 16983763, b)
	a = m.M
	j = A
a:
	m.G0 = b + 64
	return j
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(aT+740)))
	aU = m.G0
	e = aU - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x == 20193232 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if aV&536870912 != 0 {
		goto g
	}
	aW = Fn2627(m, x, 20193232)
	a = m.M
	if aW != 0 {
		goto g
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	f = 0
c:
	m.G0 = e + 16
	if f != 0 {
		ak = f
		goto p
	}
	goto h
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aX != 20225472 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if Q != -1 {
		Z = Q
		goto l
	}
w:
	R = Fn2165(m, l2)
	a = m.M
	if R != -1 {
		Z = R
		goto l
	}
	p = 0
	k = Fn4125(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if aY == S {
		goto x
	}
	Fn4105(m, k)
	a = m.M
	f = p
	goto c
l:
	a2 = Fn1781(m, w, l2, Z, e+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = a3
	goto c
x:
	T = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if T != 20193232 {
		goto y
	}
	V = 17036955
	W = S
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	a1 = Fn4103(m, W, V, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		f = p
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		f = p
		goto c
	}
	Fn2144(m, k)
	a = m.M
	f = p
	goto c
y:
	aZ = Fn2627(m, T, 20193232)
	a = m.M
	if aZ != 0 {
		goto A
	}
	U = 17036996
B:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	V = U
	W = a0
	goto z
A:
	U = 17036955
	goto B
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if a8 != 20225472 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if aa != -1 {
		aj = aa
		goto m
	}
C:
	ab = Fn2165(m, l2)
	a = m.M
	if ab != -1 {
		aj = ab
		goto m
	}
	q = 0
	l = Fn4125(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	if a9 == ac {
		goto D
	}
	Fn4105(m, l)
	a = m.M
	h = q
	goto b
m:
	bd = Fn1781(m, y, l2, aj, g+12)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = be
	goto b
D:
	ad = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ad != 20193232 {
		goto E
	}
	af = 17036955
	ag = ac
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	bc = Fn4103(m, ag, af, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		h = q
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		h = q
		goto b
	}
	Fn2144(m, l)
	a = m.M
	h = q
	goto b
E:
	ba = Fn2627(m, ad, 20193232)
	a = m.M
	if ba != 0 {
		goto G
	}
	ae = 17036996
H:
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	af = ae
	ag = bb
	goto F
G:
	ae = 17036955
	goto H
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	aF = 48
	by = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+720)))
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = Fn4103(m, bA, 16983763, b+32)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		j = A
		goto a
	}
	J = -1
	aH = aG + J
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		j = J
		goto a
	}
	Fn2144(m, i)
	a = m.M
	j = J
	goto a
t:
	bp = Fn4137(m)
	a = m.M
	i = 0
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(H))) = aA + 1
	I = H
	goto j
u:
	bk = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	n = Fn2567(m, bk)
	a = m.M
	if n == 0 {
		i = 0
		goto k
	}
	ar = l1 + 48
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as < 1 {
		goto I
	}
	at = 16
	au = 0
	C = at
	D = au
	E = as
	t = au
J:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(bl+D+16))))
	if -1 < bm {
		G = E
		ax = t
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	F = *(*int32)(unsafe.Add(a, uint32(bn+C)))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		aw = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	aw = bo
L:
	*(*int32)(unsafe.Add(a, uint32(n+at+t<<2))) = F
	G = aw
	ax = t + 1
K:
	ay = D + 1
	if ay < G {
		C = C + 4
		D = ay
		E = G
		t = ax
		goto J
	}
I:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = n
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		I = n
		goto j
	}
	H = n
	aA = az
	goto i
}
func Fn3957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ax, f, b, ay, az, aA, g, h, aB, aC, A, d, B, C, D, E int32
	var F, s, G, aD, H, aE, t, I, J, i, j, aF, aG, K, e, L int32
	var N, O, P, u, Q, aH, R, aI, v, S, T, aJ, U, V, W, k int32
	var aK, aL, w, X, aM, aN, x, l, aO, c, Y, aP, aQ, Z, aR, aS int32
	var n, aa, y, ab, ac, ad, aT, aU, z, ae, af, aV, aW, ag, ah, ai int32
	var aj, aX, ak, aY, al, aZ, am, o, an, ao, p, ap, aq, q, ar, as int32
	var r, at, au, av int32
	var a0, aw int64
	_ = az
	ax = m.G0
	f = ax - 16
	m.G0 = f
	b = Fn2363(m, 1, 68)
	a = m.M
	if b != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = Fn1132(m, ay)
	a = m.M
k:
	av = 0
l:
	m.G0 = f + 16
	return av
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 64424509440
	aA = 0
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if h == aA {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = aC + -1
	Fn2197(m, h)
	a = m.M
	d = h
n:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	s = d + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	G = d + -4
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | aD&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = B
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = B
	H = C + 3824
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aE + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	t = d
o:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = t
	if t == 0 {
		goto a
	}
	I = 0
	J = 0
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	if j == J {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = aG + -1
	Fn2197(m, j)
	a = m.M
	e = j
q:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	Q = e + -4
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aH&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = I
	*(*int32)(unsafe.Add(a, uint32(e+8))) = I
	R = L + 3824
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	v = e
r:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = v
	if v == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	T = b + 8
	aJ = Fn4191(m, l0, l1, T)
	a = m.M
	if aJ == 0 {
		goto a
	}
	if l5 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < U {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = U + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l5
	V = 8
	W = b + V
	if l2 != 0 {
		goto t
	}
	k = f + V
u:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	w = aK | aL
	*(*int32)(unsafe.Add(a, uint32(W))) = w
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = a0
	if l3 != -1 {
		x = l3
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if X != 0 {
		goto v
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	A = Fn4220(m, 20190240)
	a = m.M
	if A != 0 {
		d = A
		goto n
	}
	Fn1777(m, 20193444)
	a = m.M
	t = 0
	goto o
a:
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am == 0 {
		goto w
	}
	Fn4962(m, am)
	a = m.M
w:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if p == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if q == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if r == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	Fn2365(m, b)
	a = m.M
	goto k
x:
	v = J
	goto r
p:
	K = Fn4220(m, 20187664)
	a = m.M
	if K == 0 {
		goto x
	}
	e = K
	goto q
t:
	k = l2
	goto u
i:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+56))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = x
	aO = m.G0
	c = aO - 48
	m.G0 = c
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	Y = c + 28
	aP = Fn3826(m, Y, 3, 20)
	a = m.M
	if l <= aP {
		goto y
	}
	ah = -1
z:
	m.G0 = c + 48
	if ah == 0 {
		goto a
	}
	ai = Fn4961(m, l0, l1, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ai
	if ai != 0 {
		av = b
		goto l
	}
	aj = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if ak == aj {
		al = aj
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = aY
A:
	if al != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aZ, 16927018)
	a = m.M
	goto a
B:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[112])))
	x = aN
	goto i
v:
	aM = *(*int32)(unsafe.Add(a, uint32(X+8)))
	goto B
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aQ + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
b:
	ag = 1
F:
	Fn3827(m, Y)
	a = m.M
	ah = ag
	goto z
c:
	ag = 0
	goto F
E:
	af = 4
	aV = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	aW = Fn3630(m, aV, l4, c+af)
	a = m.M
	if aW != 0 {
		goto b
	}
	goto c
D:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa < 1 {
		goto b
	}
	y = n + 8
	ab = aa
	ac = 0
G:
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if ad == 0 {
		z = ab
		goto H
	}
	aT = Fn3629(m, ad, l4, c+4)
	a = m.M
	if aT == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	z = aU
H:
	ae = ac + 1
	if ae < z {
		y = y + 4
		ab = z
		ac = ae
		goto G
	}
	goto b
C:
	Z = 4
	aR = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	aS = Fn3628(m, aR, l4, c+Z)
	a = m.M
	if aS != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, p, q, r, z, A, s int32
	var B, C, t, D, g, u, v, e, w, f, x, y int32
	h = l0 + 28
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	k = l0 + 32
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	o = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		r = l0 + 20
		z = *(*int32)(unsafe.Add(a, uint32(r)))
		if z == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(r))) = 0
			A = Fn4809(m)
			a = m.M
			Fn2680(m, l1, 20234412, 1, base.B2i32(l1 == A))
			a = m.M
		}
		s = l0 + 16
		B = *(*int32)(unsafe.Add(a, uint32(s)))
		if B == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(s))) = 0
			C = Fn4809(m)
			a = m.M
			Fn2680(m, l1, 20234200, 1, base.B2i32(l1 == C))
			a = m.M
		}
	}
	t = l0 + 4
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if D == 0 {
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(t))) = g
		u = l0 + 12
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = g
		if v == g {
		} else {
			e = v
			for {
				w = *(*int32)(unsafe.Add(a, uint32(e+4)))
				f = *(*int32)(unsafe.Add(a, uint32(e+12)))
				if f == 0 {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < x {
					} else {
						y = x + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = y
						if y != 0 {
						} else {
							Fn2144(m, f)
							a = m.M
						}
					}
				}
				Fn2361(m, e)
				a = m.M
				if w != 0 {
					e = w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn4148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, K, l, L, r, b, N, e, s, O, P, d, Q, g, t, R int32
	var S, T, U, h, n, u, v, f, w, x, V, W, y, i, z, A int32
	var o, B, c, X, p, C, D, j, E, F, k, G, H, I, J int32
	_ = U
	q = 0
	K = m.G0
	l = K - 16
	m.G0 = l
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	r = L + 88
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if b == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	N = m.G0
	e = N - 48
	m.G0 = e
	s = e + 12
	Fn2994(m, s)
	a = m.M
	O = Fn3065(m, s, l0, l1)
	a = m.M
	if -1 < O {
		goto f
	}
	Fn2998(m, e+12)
	a = m.M
	d = 0
g:
	m.G0 = e + 48
	if d == 0 {
		goto d
	}
	Q = m.G0
	g = Q - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if R&64 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4103(m, T, 17046154, g)
	a = m.M
	f = -1
b:
	m.G0 = g + 16
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	if f < 0 {
		goto d
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	y = W + 88
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	if i == V {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	m.G0 = l + 16
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	B = o + 88
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	goto a
f:
	P = Fn3011(m, e+12)
	a = m.M
	d = P
	goto g
h:
	h = Fn1146(m, b, d)
	a = m.M
	if h == 0 {
		f = -1
		goto b
	}
	n = 0
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		f = n
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		f = n
		goto b
	}
	Fn2144(m, h)
	a = m.M
	f = n
	goto b
i:
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if X == 0 {
		goto j
	}
	p = o + 88
	C = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	D = c + 24
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = b
	if j == C {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	if k == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(o+88))) = b
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn4174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, d, e, u, q, Y, v, w, Z, g, aa, j, x, y, ab, ac int32
	var ad, ae, o, z, af, k, ag, ah, A, c, ai, aj, ak, B, C, D int32
	var al, am, b, E, F, G, an, h, ao, r, ap, aq, s, H, I, J int32
	var K, ar, as, at, au, t, L, N, O, P, l, f, Q, av, aw, R int32
	var ax, S, ay, T, az, U, p, V, W, i int32
	var X int64
	_ = ac
	n = 0
	if l1+-1 < n {
		i = n
		goto c
	}
	d = l0 + l1<<5
	e = d + -32
	u = l1
l:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 25 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q<<3)+uint32(_consts[113])))
	if Y&2 != 0 {
		goto i
	}
	switch q + -80 {
	case 0, 13:
		goto i
	default:
		i = n
	}
c:
	return i
i:
	w = -1
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aa = m.G0
	j = aa - 16
	m.G0 = j
	switch Z + -80 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 13:
		goto p
	}
q:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ah, 16794598)
	a = m.M
	c = ag
b:
	m.G0 = j + 16
	if c == 0 {
		i = w
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ai + -38 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto t
	case 13:
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aj != 20150792 {
		goto v
	}
	b = 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if b == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 25
	G = 16
	X = -1
	*(*int64)(unsafe.Add(a, uint32(e+G))) = X
	*(*int64)(unsafe.Add(a, uint32(e+8))) = X
	an = m.G0
	h = an - G
	m.G0 = h
	ao = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ao != 20189268 {
		goto e
	}
	r = Fn1653(m, b, h+8)
	a = m.M
	if r == -1 {
		goto x
	}
	if 255 < uint32(r) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ap != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 93
	*(*int32)(unsafe.Add(a, uint32(d+4))) = r
k:
	f = 0
a:
	m.G0 = h + 16
	return f
m:
	v = u + -1
	if v != 0 {
		e = e + -32
		u = v
		goto l
	}
	i = n
	goto c
y:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	c = k
	goto b
z:
	af = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	k = *(*int32)(unsafe.Add(a, uint32(af+g<<2)))
	if k != 0 {
		goto y
	}
	goto q
n:
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(ae+g<<2)+uint32(_consts[114])))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	c = o
	goto b
p:
	ad = Fn1648(m, g)
	a = m.M
	c = ad
	goto b
o:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if g < x {
		goto A
	}
	if g < y {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = Fn4103(m, ab, 17033223, j)
	a = m.M
	c = x
	goto b
r:
	am = Fn555(m, c)
	a = m.M
	b = am
	goto d
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = Fn556(m, c)
	a = m.M
	b = al
	goto d
s:
	B = 0
	C = Fn2163(m, c)
	a = m.M
	if C < B {
		b = B
		goto d
	}
	if C == 0 {
		goto B
	}
	D = 20150632
C:
	b = D
	goto d
v:
	ak = Fn557(m, c)
	a = m.M
	b = ak
	goto d
B:
	D = 20150616
	goto C
w:
	Q = 0
	av = *(*int32)(unsafe.Add(a, _consts[110]))
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if R == Q {
		S = Q
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = ax
D:
	ay = Fn4118(m, S, av)
	a = m.M
	if ay != 0 {
		i = w
		goto c
	}
	T = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	U = az + 88
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if p == T {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	i = 0
	goto c
e:
	if b != 20198636 {
		goto E
	}
	l = 7
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 80
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l
	goto k
x:
	aq = Fn4117(m)
	a = m.M
	if aq == 0 {
		goto e
	}
	s = -1
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		f = s
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		f = s
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = s
	goto a
E:
	if b == 20150616 {
		l = 9
		goto f
	}
	if b == 20150632 {
		l = 10
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J != 20225472 {
		goto F
	}
	K = 8
	ar = *(*int32)(unsafe.Add(a, uint32(b+K)))
	if ar == 0 {
		l = K
		goto f
	}
h:
	O = -1
	P = Fn4171(m, b, l2, l3, l4)
	a = m.M
	if P == O {
		f = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 81
	*(*int32)(unsafe.Add(a, uint32(d+4))) = P
	goto k
F:
	if J != 20189268 {
		goto h
	}
	as = Fn1653(m, b, h+12)
	a = m.M
	if as != -1 {
		goto h
	}
	at = Fn4117(m)
	a = m.M
	if at != 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if au != 0 {
		goto h
	}
	l = 11
	goto f
G:
	t = -1
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		f = t
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		f = t
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = t
	goto a
}
func Fn4197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, h, i, V, W, z, f, A, B, C, D, o, E, X, F int32
	var Y, b, p, G, j, c, Z, aa, ab, ac, ad, H, ae, I, q, af int32
	var ag, r, J, s, K, k, d, ah, ai, aj, ak, al, L, am, N, t int32
	var an, ao, u, O, v, P, l, e, ap, aq, ar, as, at, Q, au, R int32
	var w, av, aw, x, S, T, U, n int32
	g = 0
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	if i == y {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = W + -1
	Fn2197(m, i)
	a = m.M
	f = i
m:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	o = f + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	E = f + -4
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | X&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = g
	*(*int32)(unsafe.Add(a, uint32(f+8))) = g
	F = A + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	b = f
n:
	if b == 0 {
		n = g
		goto a
	}
	p = l0 + 3740
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if p == G {
		goto o
	}
	j = G
p:
	c = j + 8
	if c == l1 {
		goto b
	}
	if c == b {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+92)))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, 1779, l1)
	a = m.M
	if ab == 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if ad&33554432 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b+16)))
	I = b + 8
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae <= q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = q + 1
	af = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(af+q<<2))) = c
	r = 0
g:
	if r < 0 {
		goto c
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if p != J {
		j = J
		goto p
	}
o:
	s = l0 + 3756
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if s == K {
		goto s
	}
	k = K
t:
	d = k + 8
	if d == l1 {
		goto d
	}
	if d == b {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+92)))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, d, 1779, l1)
	a = m.M
	if aj == 0 {
		goto d
	}
	if d == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if al&33554432 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	am = *(*int32)(unsafe.Add(a, uint32(b+16)))
	N = b + 8
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if am <= t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = t + 1
	an = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(an+t<<2))) = d
	u = 0
i:
	if u < 0 {
		goto c
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if s != O {
		k = O
		goto t
	}
s:
	v = l0 + 3772
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if v == P {
		goto w
	}
	l = P
x:
	e = l + 8
	if e == l1 {
		goto e
	}
	if e == b {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+92)))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, e, 1779, l1)
	a = m.M
	if ar == 0 {
		goto e
	}
	if e == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+84)))
	if at&33554432 == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
y:
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if au <= w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = w + 1
	av = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(av+w<<2))) = e
	x = 0
k:
	if x < 0 {
		goto c
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if v != S {
		l = S
		goto x
	}
w:
	n = b
a:
	return n
A:
	b = y
	goto n
l:
	z = Fn4220(m, 20187664)
	a = m.M
	if z == 0 {
		goto A
	}
	f = z
	goto m
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		n = g
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		n = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
f:
	Fn4147(m, 16960581, 569)
	a = m.M
	r = -1
	goto g
r:
	ag = Fn1566(m, b, c)
	a = m.M
	r = ag
	goto g
h:
	Fn4147(m, 16960581, 569)
	a = m.M
	u = -1
	goto i
v:
	ao = Fn1566(m, b, d)
	a = m.M
	u = ao
	goto i
j:
	Fn4147(m, 16960581, 569)
	a = m.M
	x = -1
	goto k
z:
	aw = Fn1566(m, b, e)
	a = m.M
	x = aw
	goto k
}
func Fn4200(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, B, l, n, C, o, D, p, q, E, c, h, i int32
	var F, r, s, G, t, H, u, v, I, d, j, k, J, w, x, K int32
	var y, L, z, A, N int32
	e = l0 + 3788
	b = l0 + 3740
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == b {
	} else {
		g = l0 + 3792
		B = *(*int32)(unsafe.Add(a, uint32(g)))
		l = -4
		n = B & l
		*(*int32)(unsafe.Add(a, uint32(n))) = f
		C = *(*int32)(unsafe.Add(a, uint32(l0+3744)))
		o = f + 4
		D = *(*int32)(unsafe.Add(a, uint32(o)))
		p = 3
		*(*int32)(unsafe.Add(a, uint32(o))) = D&p | n
		q = C & l
		*(*int32)(unsafe.Add(a, uint32(q))) = e
		E = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = E&p | q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+3752))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+3744))) = b
	c = l0 + 3756
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == c {
	} else {
		i = l0 + 3792
		F = *(*int32)(unsafe.Add(a, uint32(i)))
		r = -4
		s = F & r
		*(*int32)(unsafe.Add(a, uint32(s))) = h
		G = *(*int32)(unsafe.Add(a, uint32(l0+3760)))
		t = h + 4
		H = *(*int32)(unsafe.Add(a, uint32(t)))
		u = 3
		*(*int32)(unsafe.Add(a, uint32(t))) = H&u | s
		v = G & r
		*(*int32)(unsafe.Add(a, uint32(v))) = e
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = I&u | v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+3768))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+3760))) = c
	d = l0 + 3772
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == d {
	} else {
		k = l0 + 3792
		J = *(*int32)(unsafe.Add(a, uint32(k)))
		w = -4
		x = J & w
		*(*int32)(unsafe.Add(a, uint32(x))) = j
		K = *(*int32)(unsafe.Add(a, uint32(l0+3776)))
		y = j + 4
		L = *(*int32)(unsafe.Add(a, uint32(y)))
		z = 3
		*(*int32)(unsafe.Add(a, uint32(y))) = L&z | x
		A = K & w
		*(*int32)(unsafe.Add(a, uint32(A))) = e
		N = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = N&z | A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+3784))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+3776))) = d
	return
}
func Fn4233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, aZ, c, a0, Y, a1, Z, a2, q, a3, a4, a5, f, a6, r, a7 int32
	var s, a8, t, a9, J, g, aa, ab, ac, ad, K, ae, af, ag, L, ah int32
	var ai, ba, l, aj, b, ak, e, bb, u, bc, bd, be, bf, v, bg, w int32
	var bh, al, x, bi, N, h, am, an, ao, ap, O, aq, ar, as, P, at int32
	var au, bj, n, av, Q, d, aw, ax, y, ay, bk, z, bl, bm, bn, bo int32
	var A, bp, B, bq, az, C, br, R, i, aA, aB, aC, aD, S, aE, aF int32
	var aG, T, aH, aI, bs, o, aJ, aK, aL, bt, D, bu, bv, bw, bx, E int32
	var by, F, bz, aM, G, bA, U, j, aN, aO, aP, aQ, V, aR, aS, aT int32
	var W, aU, aV, bB, p, aW, k, H, bC, I, bD, bE, bF, aX, bG, aY int32
	var bH int32
	_, _, _, _, _ = a4, bd, bm, bv, bE
	X = 0
	aZ = m.G0
	c = aZ - 576
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(a0+88)))
	if Y == X {
		Z = X
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a1
j:
	if Z != 0 {
		goto k
	}
	if l4 != 0 {
		aX = l4
		goto l
	}
	if l3 != 0 {
		goto m
	}
	b = c + 64
n:
	ak = c + 576
	e = ak - b
	if l0 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	bb = m.G0
	u = bb - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c + 32
	if 2147483646 < uint32(e) {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bd = Fn12661(m, b, e, 16937961, bc)
	a = m.M
	if e == 0 {
		goto q
	}
p:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e+-1))) = uint8(be)
q:
	m.G0 = u + 16
	if b&3 == 0 {
		h = b
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf != 0 {
		goto r
	}
	av = b - b
s:
	Q = 0
	d = b + av
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l2+Q)))
	if aw < 1 {
		k = d
		goto i
	}
	ax = d - (c + 64)
	if 219 < ax {
		k = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + -1
	y = 512 - ax
	ay = 16
	bk = m.G0
	z = bk - ay
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c + ay
	if 2147483646 < uint32(y) {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bm = Fn12661(m, d, y, 16957083, bl)
	a = m.M
	if y == 0 {
		goto v
	}
u:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(d+y+-1))) = uint8(bn)
v:
	m.G0 = z + 16
	if d&3 == 0 {
		i = d
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bo != 0 {
		goto w
	}
	aJ = d - d
x:
	aK = d + aJ
	aL = Q + 4
	if aL != 128 {
		Q = aL
		d = aK
		goto t
	}
	k = aK
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	H = ak - k
	bC = m.G0
	I = bC - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = c
	if 2147483646 < uint32(H) {
		goto y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bE = Fn12661(m, k, H, 16847812, bD)
	a = m.M
	if H == 0 {
		goto z
	}
y:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(k+H+-1))) = uint8(bF)
z:
	m.G0 = I + 16
	aX = c + 64
l:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bG == 40 {
		goto A
	}
	aY = 20162216
B:
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	Fn4116(m, bH, aX)
	a = m.M
k:
	m.G0 = c + 576
	return
m:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	a2 = m.G0
	q = a2 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c + 48
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a4 = Fn12661(m, c+64, 512, 17053347, a3)
	a = m.M
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+575))) = uint8(a5)
	m.G0 = q + 16
	f = c + 64
	if f&3 == 0 {
		g = f
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a6 != 0 {
		goto C
	}
	aj = f - f
D:
	b = f + aj
	goto n
d:
	aj = l - f
	goto D
c:
	aa = g + -5
	ab = g + -4
E:
	ac = 4
	ad = aa + ac
	K = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = K
		goto E
	}
	ag = ad
	L = K
F:
	ah = 1
	ai = ag + ah
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ba != 0 {
		ag = ai
		L = L + ah
		goto F
	}
	l = ai
	goto d
C:
	r = c + 65
	if r&3 == 0 {
		g = r
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a7 == 0 {
		l = r
		goto d
	}
	s = c + 66
	if s&3 == 0 {
		g = s
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a8 == 0 {
		l = s
		goto d
	}
	t = c + 67
	if t&3 == 0 {
		g = t
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a9 == 0 {
		l = t
		goto d
	}
	J = c + 68
	if J&3 != 0 {
		l = J
		goto d
	}
	g = J
	goto c
o:
	bt = m.G0
	D = bt - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	if 2147483646 < uint32(e) {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bv = Fn12661(m, b, e, 16792816, bu)
	a = m.M
	if e == 0 {
		goto H
	}
G:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e+-1))) = uint8(bw)
H:
	m.G0 = D + 16
	if b&3 == 0 {
		j = b
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bx != 0 {
		goto I
	}
	aW = b - b
J:
	k = b + aW
	goto i
f:
	av = n - b
	goto s
a:
	am = h + -5
	an = h + -4
K:
	ao = 4
	ap = am + ao
	O = an + ao
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = O
		goto K
	}
	as = ap
	P = O
L:
	at = 1
	au = as + at
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bj != 0 {
		as = au
		P = P + at
		goto L
	}
	n = au
	goto f
r:
	v = b + 1
	if v&3 == 0 {
		h = v
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bg == 0 {
		n = v
		goto f
	}
	w = b + 2
	if w&3 == 0 {
		h = w
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bh == 0 {
		n = w
		goto f
	}
	al = 3
	x = b + al
	if x&al == 0 {
		h = x
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bi == 0 {
		n = x
		goto f
	}
	N = b + 4
	if N&3 != 0 {
		n = N
		goto f
	}
	h = N
	goto a
g:
	aJ = o - d
	goto x
b:
	aA = i + -5
	aB = i + -4
M:
	aC = 4
	aD = aA + aC
	S = aB + aC
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = S
		goto M
	}
	aG = aD
	T = S
N:
	aH = 1
	aI = aG + aH
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bs != 0 {
		aG = aI
		T = T + aH
		goto N
	}
	o = aI
	goto g
w:
	A = d + 1
	if A&3 == 0 {
		i = A
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bp == 0 {
		o = A
		goto g
	}
	B = d + 2
	if B&3 == 0 {
		i = B
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bq == 0 {
		o = B
		goto g
	}
	az = 3
	C = d + az
	if C&az == 0 {
		i = C
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if br == 0 {
		o = C
		goto g
	}
	R = d + 4
	if R&3 != 0 {
		o = R
		goto g
	}
	i = R
	goto b
h:
	aW = p - b
	goto J
e:
	aN = j + -5
	aO = j + -4
O:
	aP = 4
	aQ = aN + aP
	V = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = V
		goto O
	}
	aT = aQ
	W = V
P:
	aU = 1
	aV = aT + aU
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bB != 0 {
		aT = aV
		W = W + aU
		goto P
	}
	p = aV
	goto h
I:
	E = b + 1
	if E&3 == 0 {
		j = E
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if by == 0 {
		p = E
		goto h
	}
	F = b + 2
	if F&3 == 0 {
		j = F
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bz == 0 {
		p = F
		goto h
	}
	aM = 3
	G = b + aM
	if G&aM == 0 {
		j = G
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bA == 0 {
		p = G
		goto h
	}
	U = b + 4
	if U&3 != 0 {
		p = U
		goto h
	}
	j = U
	goto e
A:
	aY = 20162616
	goto B
}
func Fn4245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var n, a, d, e, f, j, o, p, k, g, h, i, l, q, r, c int32
	_, _, _, _ = o, p, q, r
	n = m.G0
	a = n - 96
	m.G0 = a
	if l2 <= l1 {
		k = 1
		if l1 == 0 {
			c = k
		} else {
			if l1 <= l3 {
				c = k
			} else {
				if l3 == 1 {
					g = 17063712
				} else {
					g = 16859381
				}
				if l2 == l3 {
					h = 17063712
				} else {
					h = 17051870
				}
				i = 0
				l = *(*int32)(unsafe.Add(b, _consts[6]))
				if l0 == i {
					*(*int32)(unsafe.Add(b, uint32(a)+60)) = l1
					*(*int32)(unsafe.Add(b, uint32(a)+56)) = g
					*(*int32)(unsafe.Add(b, uint32(a)+52)) = l3
					*(*int32)(unsafe.Add(b, uint32(a)+48)) = h
					r = Fn4103(m, l, 16938065, a+48)
					b = m.M
					c = i
				} else {
					*(*int32)(unsafe.Add(b, uint32(a+80))) = l1
					*(*int32)(unsafe.Add(b, uint32(a)+76)) = g
					*(*int32)(unsafe.Add(b, uint32(a)+72)) = l3
					*(*int32)(unsafe.Add(b, uint32(a)+68)) = h
					*(*int32)(unsafe.Add(b, uint32(a)+64)) = l0
					q = Fn4103(m, l, 16937808, a+64)
					b = m.M
					c = i
				}
			}
		}
	} else {
		if l2 == 1 {
			d = 17063712
		} else {
			d = 16859381
		}
		if l2 == l3 {
			e = 17063712
		} else {
			e = 17051879
		}
		f = 0
		j = *(*int32)(unsafe.Add(b, _consts[6]))
		if l0 == f {
			*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
			*(*int32)(unsafe.Add(b, uint32(a))) = e
			p = Fn4103(m, j, 16938065, a)
			b = m.M
			c = f
		} else {
			*(*int32)(unsafe.Add(b, uint32(a+32))) = l1
			*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
			*(*int32)(unsafe.Add(b, uint32(a)+20)) = e
			*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
			o = Fn4103(m, j, 16937808, a+16)
			b = m.M
			c = f
		}
	}
	m.G0 = a + 96
	return c
}
func Fn4478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, N, ad, ae, O, s, af, c, ag, ah, ai, t, j, u int32
	var v, w, k, P, l, n, Q, R, aj, S, x, e, T, ak, y, al int32
	var am, U, z, V, A, B, C, W, d, X, D, o, E, F, G, p int32
	var Y, f, g, H, q, I, J, K, r, Z, h, i, an, L int32
	var ao, ap, aa int64
	ab = m.G0
	b = ab - 32
	m.G0 = b
	Fn8036(m, b, l1, l2)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ap
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
a:
	m.G0 = b + 32
	return
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = 0
	if ae == O {
		c = O
		goto f
	}
	s = Fn12453(m, 16978465)
	a = m.M
	if s == 0 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if af != 0 {
		c = s
		goto f
	}
j:
	c = 0
f:
	if c == 0 {
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ag != 111 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ah != 110 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ai != 0 {
		goto b
	}
	Q = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l1+184))) = Q
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	if R < 1 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	S = R
	x = aj
n:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	T = Fn12697(m, e, 61)
	a = m.M
	if T == 0 {
		goto o
	}
	y = (T - e) >> 2
p:
	al = Fn12701(m, e, 17283316, y)
	a = m.M
	if al != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[115])))
	if am == 0 {
		z = e
		goto r
	}
q:
	U = S + -1
	if U != 0 {
		S = U
		x = x + 4
		goto n
	}
m:
	z = 0
r:
	if z == 0 {
		goto g
	}
	V = z + -4
s:
	A = V + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto t
	}
	if B != 61 {
		V = A
		goto s
	}
t:
	if B != 0 {
		goto u
	}
	C = 0
v:
	if C != 0 {
		goto w
	}
	d = 17283280
x:
	X = 1
	D = *(*int32)(unsafe.Add(a, _consts[116]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		f = D
		g = o
		goto c
	}
	if o != D {
		f = D
		g = o
		goto c
	}
	E = d + 4
	F = 17283380
y:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	if p == 0 {
		f = G
		g = p
		goto c
	}
	Y = 4
	if p == G {
		E = E + Y
		F = F + Y
		goto y
	}
	f = G
	g = p
c:
	if base.B2i32(f < g)-base.B2i32(g < f) == 0 {
		L = X
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[117]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		h = H
		i = q
		goto d
	}
	if q != H {
		h = H
		i = q
		goto d
	}
	I = d + 4
	J = 17283392
z:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	if r == 0 {
		h = K
		i = r
		goto d
	}
	Z = 4
	if r == K {
		I = I + Z
		J = J + Z
		goto z
	}
	h = K
	i = r
d:
	if base.B2i32(h < i)-base.B2i32(i < h) != 0 {
		goto A
	}
	L = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1+184))) = L
g:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17040738
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 0 {
		l = t
		n = j
		goto e
	}
	if j != t&255 {
		l = t
		n = j
		goto e
	}
	u = c + 1
	v = 16905996
C:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if k == 0 {
		l = w
		n = k
		goto e
	}
	P = 1
	if k == w&255 {
		u = u + P
		v = v + P
		goto C
	}
	l = w
	n = k
e:
	if n-l&255 != 0 {
		goto B
	}
	Q = 0
	goto l
o:
	ak = Fn12700(m, e)
	a = m.M
	y = ak
	goto p
w:
	W = C + 4
	if W == 0 {
		goto g
	}
	d = W
	goto x
u:
	C = A
	goto v
A:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 0 {
		L = X
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17040674
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn4526(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, d, w, x, y, c, b, z, e, A, B, f, C, g, D, h int32
	var E, i, F, j, G, k, H, l, I, n, J, o, K, p, L, q int32
	var N, r, O, s, P, t, u int32
	_ = x
	v = m.G0
	d = v - 16
	m.G0 = d
	if uint32(l0) < 6 {
		y = 0
		c = int32(1) << (uint(l0) % 32)
		b = *(*int32)(unsafe.Add(a, _consts[13]))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))))
		if c&z != 0 {
			e = 2
		} else {
			e = y
		}
		A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))))
		if c&B != 0 {
			f = 4
		} else {
			f = 0
		}
		C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))))
		if c&C != 0 {
			g = 8
		} else {
			g = 0
		}
		D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))))
		if c&D != 0 {
			h = 16
		} else {
			h = 0
		}
		E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))))
		if c&E != 0 {
			i = 32
		} else {
			i = 0
		}
		F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))))
		if c&F != 0 {
			j = 64
		} else {
			j = 0
		}
		G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))))
		if c&G != 0 {
			k = 128
		} else {
			k = 0
		}
		H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))))
		if c&H != 0 {
			l = 256
		} else {
			l = 0
		}
		I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))))
		if c&I != 0 {
			n = 512
		} else {
			n = 0
		}
		J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))))
		if c&J != 0 {
			o = 1024
		} else {
			o = 0
		}
		K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))))
		if c&K != 0 {
			p = 2048
		} else {
			p = 0
		}
		L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))))
		if c&L != 0 {
			q = 4096
		} else {
			q = 0
		}
		N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))))
		if c&N != 0 {
			r = 8192
		} else {
			r = 0
		}
		O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))))
		if c&O != 0 {
			s = 16384
		} else {
			s = 0
		}
		P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))))
		if c&P != 0 {
			t = 32768
		} else {
			t = 0
		}
		u = e | int32(uint32(A)>>(uint(l0)%32))&1 | f | g | h | i | j | k | l | n | o | p | q | r | s | t
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = l0
		w = *(*int32)(unsafe.Add(a, _consts[2]))
		x = Fn4103(m, w, 17038325, d)
		a = m.M
		u = -1
	}
	m.G0 = d + 16
	return u
}
func Fn4562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, aS, f, aT, R, F, G, aU, t, aV, S, aW, j, T, U, k int32
	var u, V, W, X, H, Y, aX, aY, Z, aa, aZ, l, a0, a1, a2, a3 int32
	var a4, d, v, a5, ab, ac, ad, I, g, a6, ae, J, K, a7, w, a8 int32
	var af, a9, n, ag, ah, o, x, ai, aj, ak, L, al, ba, bb, am, an int32
	var bc, p, bd, be, bf, bg, bh, e, y, b, bi, z, bj, A, bk, ao int32
	var B, bl, N, i, ap, aq, ar, as, O, at, au, av, P, aw, ax, bm int32
	var q, r, ay, az, aA, s, aB, aC, bn, aD, c, aE, bo, h, aF, aG int32
	var aH, bp, aI, C, aJ, aK, aL, aM, D, aN, aO, aP, aQ, aR, Q int32
	E = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	if l1 == E {
		d = E
		goto a
	}
	if f == 0 {
		d = E
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if R&67108864 == 0 {
		goto q
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn3721(m, G, 2)
	a = m.M
	if aU == F {
		goto r
	}
	t = G + 88
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	aW = *(*int32)(unsafe.Add(a, _consts[109]))
	j = Fn3052(m, 16924155)
	a = m.M
	if j == S {
		goto g
	}
	Fn4107(m, G, aW, j)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	k = 0
	Fn4119(m, 16924106, k)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if u == k {
		d = k
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		d = k
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		d = k
		goto a
	}
	Fn2144(m, u)
	a = m.M
	v = 0
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	ab = *(*int32)(unsafe.Add(a, uint32(a5&-2+24)))
	ac = ab & 512
	if v == 0 {
		goto s
	}
	if ac == 0 {
		goto t
	}
	b = 16885519
n:
	if b&3 == 0 {
		i = b
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bi != 0 {
		goto u
	}
	r = b - b
v:
	if r != 1 {
		goto w
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	az = ay & 255
	if ay < 0 {
		goto x
	}
	aA = az*24 + 20302276
y:
	c = aA
o:
	if c != 0 {
		goto z
	}
	return 0
a:
	v = d
	goto h
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if aZ&64 != 0 {
		goto A
	}
	l = l1
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+84)))
	if -1 < a1 {
		goto e
	}
	if -1 < R {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if a2&1073741824 == 0 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if a3&64 == 0 {
		goto e
	}
	a4 = Fn2627(m, l, f)
	a = m.M
	v = a4
	goto h
r:
	X = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if X < 1 {
		d = F
		goto a
	}
	H = f + 16
	Y = X
C:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = Fn4118(m, l1, aX)
	a = m.M
	if aY != 0 {
		goto D
	}
	Z = Y + -1
	if Z == 0 {
		d = F
		goto a
	}
	H = H + 4
	Y = Z
	goto C
D:
	v = 1
	goto h
e:
	d = base.B2i32(l == f)
	goto a
A:
	l = aa
	goto B
i:
	return Q
p:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aR {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR + 1
E:
	Q = l1
	goto i
s:
	if ac == 0 {
		goto p
	}
	I = 0
	g = *(*int32)(unsafe.Add(a, _consts[136]))
	if l1 == I {
		e = I
		goto b
	}
	if g == 0 {
		e = I
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(a6+84)))
	if ae&67108864 == 0 {
		goto F
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = Fn3721(m, K, 2)
	a = m.M
	if a7 == J {
		goto G
	}
	w = K + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	a9 = *(*int32)(unsafe.Add(a, _consts[109]))
	n = Fn3052(m, 16924155)
	a = m.M
	if n == af {
		goto j
	}
	Fn4107(m, K, a9, n)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	o = 0
	Fn4119(m, 16924106, o)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if x == o {
		e = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		e = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		e = o
		goto b
	}
	Fn2144(m, x)
	a = m.M
	y = 0
k:
	if y == 0 {
		goto p
	}
	b = 16885587
	goto n
t:
	if ab&128 != 0 {
		goto H
	}
	ad = 16885525
I:
	b = ad
	goto n
H:
	ad = 16885556
	goto I
b:
	y = e
	goto k
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if bc&64 != 0 {
		goto J
	}
	p = l1
K:
	bd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+84)))
	if -1 < be {
		goto f
	}
	if -1 < ae {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if bf&1073741824 == 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if bg&64 == 0 {
		goto f
	}
	bh = Fn2627(m, p, g)
	a = m.M
	y = bh
	goto k
G:
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ak < 1 {
		e = J
		goto b
	}
	L = g + 16
	al = ak
L:
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = Fn4118(m, l1, ba)
	a = m.M
	if bb != 0 {
		goto M
	}
	am = al + -1
	if am == 0 {
		e = J
		goto b
	}
	L = L + 4
	al = am
	goto L
M:
	y = 1
	goto k
f:
	e = base.B2i32(p == g)
	goto b
J:
	p = an
	goto K
z:
	aE = 0
	bo = *(*int32)(unsafe.Add(a, _consts[105]))
	h = Fn862(m, bo, c)
	a = m.M
	if h != 0 {
		goto N
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		Q = aE
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		Q = aE
		goto i
	}
	Fn2144(m, c)
	a = m.M
	return 0
d:
	r = q - b
	goto v
c:
	ap = i + -5
	aq = i + -4
O:
	ar = 4
	as = ap + ar
	O = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = O
		goto O
	}
	av = as
	P = O
P:
	aw = 1
	ax = av + aw
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bm != 0 {
		av = ax
		P = P + aw
		goto P
	}
	q = ax
	goto d
u:
	z = b + 1
	if z&3 == 0 {
		i = z
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bj == 0 {
		q = z
		goto d
	}
	A = b + 2
	if A&3 == 0 {
		i = A
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bk == 0 {
		q = A
		goto d
	}
	ao = 3
	B = b + ao
	if B&ao == 0 {
		i = B
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bl == 0 {
		q = B
		goto d
	}
	N = b + 4
	if N&3 != 0 {
		q = N
		goto d
	}
	i = N
	goto c
w:
	s = Fn3042(m, r, 127)
	a = m.M
	if s != 0 {
		goto Q
	}
	c = 0
	goto o
x:
	aA = az<<5 + 20301252
	goto y
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if aB&32 == 0 {
		goto R
	}
	if aB&64 != 0 {
		goto S
	}
	aC = 28
T:
	aD = s + aC
U:
	if r == 0 {
		goto V
	}
	base.MemoryCopy(m, aD, b, r)
V:
	c = s
	goto o
R:
	bn = *(*int32)(unsafe.Add(a, uint32(s+28)))
	aD = bn
	goto U
S:
	aC = 20
	goto T
N:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH + 1
W:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(h+32))) = uint8(bp)
	aI = h + 28
	C = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l1
	if C == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aK
	if aK != 0 {
		goto l
	}
	Fn2144(m, C)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL + 1
X:
	aM = h + 24
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = l1
	if D == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto m
	}
	Fn2144(m, D)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aP <= 1073741823) {
		return h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		return h
	}
	Fn2144(m, c)
	a = m.M
	return h
}
func Fn4594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, f, h, T, i, U, j, e, k, V, W, l, X, n, o, p int32
	var d, Y, Z, aa, ab, ac, q, r, ad, s, b, t, u, c, ae, v int32
	var af, ag, w, ah, x, ai, y, aj, z, ak, A, al, B, am, C, an int32
	var D, ao, E, ap, F, aq, G, ar, H, as, I, at, J, K, L, N int32
	var au, O, av, aw, ax, ay, P, Q, R, g int32
	S = m.G0
	f = S - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(h+76)))
	if T != 0 {
		goto f
	}
	g = 20198636
a:
	m.G0 = f + 16
	return g
f:
	i = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(U+56)))
	if j == i {
		d = i
		goto b
	}
	e = j
g:
	k = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < k {
		goto h
	}
	if k == 1 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+28)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	l = W & -2
	X = *(*int32)(unsafe.Add(a, uint32(l+120)))
	if uint32(l+X<<1+128) <= uint32(V) {
		goto d
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if n != 0 {
		e = n
		goto g
	}
	d = i
b:
	if d == 0 {
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, Z, 17009428)
		a = m.M
		g = Y
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+25))))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	q = ac & -2
	r = f + 12
	ad = m.G0
	s = ad - 16
	m.G0 = s
	b = *(*int32)(unsafe.Add(a, uint32(q+112)))
	if b != 0 {
		goto i
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	K = t
j:
	m.G0 = s + 16
	if -1 < K {
		goto k
	}
	g = 0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if o != 0 {
		d = o
		goto b
	}
	p = Fn4187(m, e)
	a = m.M
	if p != 0 {
		d = p
		goto b
	}
	Fn4127(m)
	a = m.M
	d = 0
	goto b
c:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
l:
	av = *(*int32)(unsafe.Add(a, uint32(h+84)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+76)))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, d, aw, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	if ay != 0 {
		goto m
	}
	R = 20198636
n:
	g = R
	goto a
k:
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L&64 == 0 {
		goto o
	}
	goto c
i:
	u = 0
	c = 128
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if c&ae != 0 {
		goto p
	}
	v = u
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&ag != 0 {
		goto r
	}
	w = 0
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&ah != 0 {
		goto t
	}
	x = 0
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&ai != 0 {
		goto v
	}
	y = 0
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&aj != 0 {
		goto x
	}
	z = 0
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&ak != 0 {
		goto z
	}
	A = 0
A:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&al != 0 {
		goto B
	}
	B = 0
C:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&am != 0 {
		goto D
	}
	C = 0
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&an != 0 {
		goto F
	}
	D = 0
G:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&ao != 0 {
		goto H
	}
	E = 0
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&ap != 0 {
		goto J
	}
	F = 0
K:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&aq != 0 {
		goto L
	}
	G = 0
M:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&ar != 0 {
		goto N
	}
	H = 0
O:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&as != 0 {
		goto P
	}
	I = 0
Q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&at != 0 {
		goto R
	}
	J = 0
S:
	*(*int32)(unsafe.Add(a, uint32(r))) = v | int32(uint32(af)>>7)&1 | w | x | y | z | A | B | C | D | E | F | G | H | I | J
	K = u
	goto j
p:
	v = 2
	goto q
r:
	w = 4
	goto s
t:
	x = 8
	goto u
v:
	y = 16
	goto w
x:
	z = 32
	goto y
z:
	A = 64
	goto A
B:
	B = 128
	goto C
D:
	C = 256
	goto E
F:
	D = 512
	goto G
H:
	E = 1024
	goto I
J:
	F = 2048
	goto K
L:
	G = 4096
	goto M
N:
	H = 8192
	goto O
P:
	I = 16384
	goto Q
R:
	J = 32768
	goto S
o:
	N = L | 64
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	au = Fn4512(m, q, 7, N)
	a = m.M
	if au == 0 {
		goto c
	}
	g = 0
	goto a
m:
	R = 0
	goto n
}
func Fn4620(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, b, an, ao, ap, E, k, F, aq, G, g, H, ar, h, I, l int32
	var n, as, at, J, c, K, L, N, O, u, P, au, Q, av, v, aw int32
	var i, ax, ay, az, aA, w, R, S, aB, aC, aD, o, aE, T, aF, aG int32
	var aH, d, x, U, V, W, y, p, X, q, r, aI, aJ, Y, e, Z int32
	var aa, ab, ac, z, ad, aK, ae, aL, A, aM, j, aN, aO, aP, aQ, B int32
	var af, ag, aR, aS, aT, s, aU, ah, aV, aW, aX, f, C, ai, aj, ak int32
	var t int32
	var aY, D, al int64
	_, _ = aA, aQ
	am = m.G0
	b = am - 144
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < an {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = ao
e:
	if -1 < k {
		F = k
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 8
	F = -1
n:
	aq = Fn12319(m, F, b)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if aq != 0 {
		goto o
	}
	D = aY
p:
	if 262143 < uint64(D+-1) {
		goto f
	}
	G = base.I32_wrap_i64(D)
	g = Fn2362(m, G)
	a = m.M
	if g == 0 {
		goto f
	}
	H = 1
	ar = Fn12639(m, g, H, G, l0)
	a = m.M
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + ar
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	if n == I {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))) = at + -1
	Fn2197(m, n)
	a = m.M
	c = n
r:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = c + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	P = c + -4
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | au&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	Q = K + 3824
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	v = c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v == 0 {
		y = h
		goto g
	}
	aw = m.G0
	i = aw - 16
	m.G0 = i
	ax = Fn4117(m)
	a = m.M
	if ax == 0 {
		goto t
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[138]))
	aA = Fn12646(m, 17053893, 41, 1, az)
	a = m.M
	d = ay
a:
	m.G0 = i + 16
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	if V != 0 {
		goto h
	}
	Fn2144(m, x)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W == 0 {
		y = d
		goto g
	}
	Fn2365(m, W)
	a = m.M
	y = d
g:
	Fn2365(m, g)
	a = m.M
	t = y
c:
	m.G0 = b + 144
	return t
m:
	ap = Fn12614(m, l0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ap == 0 {
		k = E
		goto e
	}
	Fn12615(m, l0)
	a = m.M
	k = E
	goto e
f:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = al
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	X = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	if r == X {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80]))) = aJ + -1
	Fn2197(m, r)
	a = m.M
	e = r
v:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	z = e + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	ad = e + -4
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | aK&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = p
	*(*int32)(unsafe.Add(a, uint32(e+8))) = p
	ae = Z + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	A = e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if A == 0 {
		t = p
		goto c
	}
	aM = m.G0
	j = aM - 16
	m.G0 = j
	aN = Fn4117(m)
	a = m.M
	if aN == 0 {
		goto x
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[138]))
	aQ = Fn12646(m, 17053893, 41, 1, aP)
	a = m.M
	f = aO
b:
	m.G0 = j + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	if aj != 0 {
		goto i
	}
	Fn2144(m, C)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ak == 0 {
		t = f
		goto c
	}
	Fn2365(m, ak)
	a = m.M
	t = f
	goto c
o:
	D = -1
	goto p
y:
	v = I
	goto s
q:
	J = Fn4220(m, 20187664)
	a = m.M
	if J == 0 {
		goto y
	}
	c = J
	goto r
t:
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if w == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if R == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R - w
	S = 0
	aB = Fn5019(m, 16846559, 17051485, i)
	a = m.M
	if !(S <= aB) {
		d = S
		goto a
	}
k:
	T = Fn4623(m, b)
	a = m.M
	if T != 0 {
		d = T
		goto a
	}
	aF = Fn4117(m)
	a = m.M
	if aF != 0 {
		d = 0
		goto a
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aH, 16799496)
	a = m.M
	d = aG
	goto a
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC != 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aD == 0 {
		goto k
	}
z:
	o = 0
	aE = Fn5019(m, 16955022, o, o)
	a = m.M
	if aE < o {
		d = o
		goto a
	}
	goto k
A:
	A = X
	goto w
u:
	Y = Fn4220(m, 20187664)
	a = m.M
	if Y == 0 {
		goto A
	}
	e = Y
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if B == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if af == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af - B
	ag = 0
	aR = Fn5019(m, 16846559, 17051485, j)
	a = m.M
	if !(ag <= aR) {
		f = ag
		goto b
	}
d:
	ah = Fn4623(m, b)
	a = m.M
	if ah != 0 {
		f = ah
		goto b
	}
	aV = Fn4117(m)
	a = m.M
	if aV != 0 {
		f = 0
		goto b
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aX, 16799496)
	a = m.M
	f = aW
	goto b
l:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aT == 0 {
		goto d
	}
B:
	s = 0
	aU = Fn5019(m, 16955022, s, s)
	a = m.M
	if aU < s {
		f = s
		goto b
	}
	goto d
	goto d
}
func Fn4682(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, k, C, l, D, n, d, o, E, F, g, c, G, e, p int32
	var H, f, h, I, q, i, r, J, K, s, L, N, O, t, P, Q int32
	var u, v, R, S, w, j, x, y, T, U, z, V, W, X, Y int32
	var Z, A int64
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 0 {
		goto e
	}
	l = Fn2358(m, k<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < 1 {
		goto b
	}
	n = 0
	d = n
	o = n
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	F = *(*int32)(unsafe.Add(a, uint32(E+d)))
	g = b + 4
	c = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	p = Fn5224(m, F, e+12, g, c, c, 2)
	a = m.M
	if p == c {
		goto h
	}
	if g == 0 {
		f = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	f = c
c:
	m.G0 = e + 16
	if f != 0 {
		goto i
	}
	h = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I < 1 {
		goto j
	}
	q = 0
	i = q
	r = q
k:
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	K = *(*int32)(unsafe.Add(a, uint32(J+i)))
	Fn2361(m, K)
	a = m.M
	s = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if s < L {
		i = i + 4
		r = s
		goto k
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn2361(m, N)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16788578
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == -2 {
		goto l
	}
	t = 16952822
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
a:
	m.G0 = b + 16
	return
d:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16788578
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	X = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = Fn4462(m, l2, b+8, 0)
	a = m.M
	if -1 < Y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16788578
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S < 1 {
		goto n
	}
	w = 0
	j = w
	x = w
o:
	y = 4
	T = *(*int32)(unsafe.Add(a, uint32(l2+y)))
	U = *(*int32)(unsafe.Add(a, uint32(T+j)))
	Fn2361(m, U)
	a = m.M
	z = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z < V {
		j = j + y
		x = z
		goto o
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	Fn2361(m, W)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Z
	goto d
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(P+d))) = f
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q + u
	v = o + u
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v < R {
		d = d + 4
		o = v
		goto g
	}
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = H
	goto c
l:
	t = 16806782
	goto m
}
func Fn4813(m *base.Module) int32 {
	a := m.M
	var v, w, x, aj, G, y, ak, al, l, n, am, an, H, d, I, J int32
	var K, L, N, z, O, ao, P, ap, c, aq, ar, A, Q, as, R, o int32
	var at, h, au, S, i, av, p, q, aw, ax, j, ay, T, r, U, e int32
	var az, V, B, C, W, b, X, s, D, aA, aB, aC, Y, Z, aD, E int32
	var aa, ab, ac, F, ad, ae, f, aE, t, aF, af, ag, ah, k, g, aG int32
	var ai, u, aH, aI int32
	_, _, _, _, _, _, _ = ar, as, ay, az, aE, aF, aG
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w == v {
		goto h
	}
	x = 0
	aj = m.G0
	G = 16
	y = aj - G
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	ak = Fn5018(m, w, 16834891, x, x)
	a = m.M
	m.G0 = y + G
	if ak < 0 {
		u = v
		goto c
	}
	al = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if n == al {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21]))) = an + -1
	Fn2197(m, n)
	a = m.M
	d = n
j:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	O = d + -4
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | ao&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = I
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = I
	P = J + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = z
	c = d
k:
	if c == 0 {
		u = v
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ar = 920
	A = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if A != 0 {
		goto l
	}
	Q = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(Q)
	if A == 0 {
		goto n
	}
	as = Fn4595(m, 20243960, -1, 0)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(aq+3696)))
	if R != 0 {
		goto o
	}
	f = c
a:
	aE = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	aF = base.B2i32(t == 1)
	if t == 1 {
		goto p
	}
	af = t
q:
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(af)
	if t == 1 {
		u = f
		goto c
	}
	ag = 20243960
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if ah&1 == 0 {
		goto d
	}
	k = ah
r:
	if k&2 == 0 {
		goto s
	}
	Fn4674(m, ag, 1904, ag)
	a = m.M
t:
	u = f
c:
	return u
h:
	aH = *(*int32)(unsafe.Add(a, _consts[138]))
	aI = Fn12625(m, aH)
	a = m.M
	Fn4723(m, aI, 1, 16835062, 17037819, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = Fn4220(m, 20190240)
	a = m.M
	if H != 0 {
		d = H
		goto j
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto k
l:
	Q = A
	goto m
o:
	o = R
u:
	at = *(*int32)(unsafe.Add(a, uint32(o+92)))
	h = at
v:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if S != 0 {
		h = S
		goto v
	}
w:
	if h == 0 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(o+108)))
	if 1024 < uint32(i) {
		goto y
	}
	b = i<<4 + 20252432
b:
	if b == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X != 0 {
		goto z
	}
	s = 20198636
A:
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if aA&32 != 0 {
		goto B
	}
	if D == 20193232 {
		goto C
	}
	aB = Fn2627(m, D, 20193232)
	a = m.M
	if aB == 0 {
		goto D
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aC, 16792923)
	a = m.M
	E = -1
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if E < 0 {
		goto e
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ac != 0 {
		o = ac
		goto u
	}
	f = c
	goto a
e:
	F = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		f = F
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		f = F
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = F
	goto a
y:
	if 1073741823 < uint32(i) {
		goto E
	}
	av = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if q == av {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = ax + -1
	Fn2197(m, q)
	a = m.M
	r = q
G:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = i
	U = 8
	*(*int32)(unsafe.Add(a, uint32(r+U))) = U
	b = r
	goto b
E:
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto H
	}
	az = Fn4137(m)
	a = m.M
	b = 0
	goto b
F:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		ay = Fn4137(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = T + 1
I:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	r = j
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = V + 1
J:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 16
	B = i
	C = e + 12
K:
	*(*int32)(unsafe.Add(a, uint32(C))) = B & 1073741823
	W = int32(uint32(B) >> 30)
	if W != 0 {
		B = W
		C = C + 4
		goto K
	}
	b = e
	goto b
z:
	s = X
	goto A
B:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
M:
	aD = Fn1792(m, c, b, s)
	a = m.M
	E = aD
	goto f
D:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto f
p:
	af = 0
	goto q
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	goto d
s:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	aG = base.B2i32(g == k&255)
	if g == k&255 {
		goto O
	}
	ai = g
P:
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(ai)
	if g == k&255 {
		goto t
	}
	if g&1 != 0 {
		k = g
		goto r
	}
	goto N
O:
	ai = 0
	goto P
}
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, g, h, i, u, d, j, v, w, k, x, l, y, z, c int32
	var A, n, o, p, B, e, q, C, D, r, E, s, F, G, H, I int32
	var J, K, t, L, N int32
	b = l0 & -2
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f != 20184656 {
		goto d
	}
	g = 24
	h = *(*int32)(unsafe.Add(a, uint32(b+g)))
	i = *(*int32)(unsafe.Add(a, uint32(h+g)))
	if i&12 != 0 {
		d = 0
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if u != 0 {
		d = 0
		goto b
	}
	d = base.B2i32(i&1 == 0)
b:
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	if v != 0 {
		goto e
	}
	k = 1
f:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if d|base.B2i32(x != 626) != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if !(uint32(l) < 2) {
		y = 156
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(y)
		z = 416
		*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(z)
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = l
		return
	}
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(K)
	t = l1 + 2
	L = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L&7<<1)+uint32(_consts[140]))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(N)
	return
d:
	if f != 20156008 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if A != 20184656 {
		goto a
	}
	n = 24
	o = *(*int32)(unsafe.Add(a, uint32(c+n)))
	p = *(*int32)(unsafe.Add(a, uint32(o+n)))
	if p&12 != 0 {
		e = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+36)))
	if B != 0 {
		e = 0
		goto c
	}
	e = base.B2i32(p&1 == 0)
c:
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	if C != 0 {
		goto h
	}
	r = 1
i:
	if r == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if e|base.B2i32(E != 626) != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if uint32(s) < 2 {
		goto a
	}
	F = 154
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	G = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = s
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	k = base.B2i32(w != 0)
	goto f
g:
	H = 155
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	I = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(I)
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	r = base.B2i32(D != 0)
	goto i
}
func Fn5062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, c, N, h, l, d, t, u, v, w, O, P, i, Q, R, S int32
	var n, o, T, x, U, y, j, V, W, z, p, X, Y, q, Z, aa int32
	var A, e, f, B, ab, ac, C, ad, r, D, E, F, ae, af, s, G int32
	var ag, H, k, I, J, g, K, b int32
	L = m.G0
	c = L - 16
	m.G0 = c
	if l3 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = N
c:
	d = 0
	t = Fn4244(m, l1, l2, d, l3, 20427992, d, 1, d, d, c+12)
	a = m.M
	if t == d {
		b = d
		goto a
	}
	u = t
	v = l
g:
	w = 0
	if l2 == w-v {
		j = w
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = Fn1653(m, O, i+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == 0 {
		n = Q
		goto h
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, S, 16791302)
	a = m.M
	n = -1
h:
	m.G0 = i + 16
	if n != -1 {
		j = n
		goto d
	}
	o = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if x == o {
		y = o
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = U
i:
	if y != 0 {
		b = o
		goto a
	}
	j = -1
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	V = 0
	W = m.G0
	z = 16
	p = W - z
	m.G0 = p
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	Y = Fn5018(m, X, 16921653, 16898522, c)
	a = m.M
	m.G0 = p + z
	if Y < 0 {
		b = V
		goto a
	}
	q = 20198636
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(aa+56)))
	if A == Z {
		b = q
		goto a
	}
	e = A
	f = j
j:
	B = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < B {
		r = f
		goto e
	}
	if B == 1 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ac & -2
	ad = *(*int32)(unsafe.Add(a, uint32(C+120)))
	if uint32(ab) < uint32(C+ad<<1+128) {
		r = f
		goto e
	}
k:
	if f < 1 {
		goto l
	}
	r = f + -1
e:
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if D != 0 {
		e = D
		f = r
		goto j
	}
	b = q
a:
	m.G0 = c + 16
	return b
f:
	h = 0
	if l1 == h {
		l = h
		goto c
	}
	if uint32(l2) < 2 {
		u = l1
		v = h
		goto g
	}
	l = h
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if E == 1 {
		b = q
		goto a
	}
	F = E & -2
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ae == 20184656 {
		goto m
	}
	Fn4147(m, 16961025, 405)
	a = m.M
	s = 0
n:
	if s != 0 {
		g = s
		goto o
	}
	G = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ag + 88
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if k == G {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	g = 20198636
o:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	b = g
	goto a
m:
	af = *(*int32)(unsafe.Add(a, uint32(F+52)))
	s = af
	goto n
}
func Fn5136(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, W, o, d, b, p, q, X, Y, Z, aa, ab, ac, r, g, ad int32
	var ae, af, s, t, k, u, v, ag, ah, w, x, c, y, ai, z, A int32
	var h, aj, B, C, D, E, F, ak, G, al, e, H, I, l, J, f int32
	var am, n, K, i, L, N, O, P, an, Q, R, ao, ap, S, j, T int32
	var U int32
	_, _, _ = ab, af, an
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	o = W + 88
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	b = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if b == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if b == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Z != 20429180 {
		goto k
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aa == 20184124 {
		goto l
	}
k:
	ab = 0
	ac = m.G0
	r = 16
	g = ac - r
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16961259
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 86
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = Fn4108(m, ad, ae, 16879944, g)
	a = m.M
	m.G0 = g + r
	e = 0
e:
	if b == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	if e != 0 {
		goto m
	}
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	J = l + 88
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	if f != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d
f:
	return -1
l:
	s = 20429180
	t = 0
	k = *(*int32)(unsafe.Add(a, _consts[143]))
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	if k&4 == t {
		x = u
		goto o
	}
	v = *(*int32)(unsafe.Add(a, _consts[145]))
	ag = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(v+12)))
	w = ag + ah
	x = u + w<<2 + (w+3)&-4 + 4
o:
	c = Fn4221(m, x, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != t))<<3)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s
	y = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = y + 1
p:
	Fn2197(m, c)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if ai&4 == 0 {
		goto g
	}
	Fn1893(m, c, s)
	a = m.M
g:
	if c == 0 {
		e = 0
		goto e
	}
	if b == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Y - X&-2 + -128
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l0
	h = c + -8
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj == 0 {
		goto r
	}
	Fn2141(m, c, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = c
	goto e
r:
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	F = c + -4
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ak&3
	G = B + 3824
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	goto s
m:
	an = Fn1100(m, d, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	S = ap + 88
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	if j == ao {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	return 0
a:
	goto f
n:
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if am == 0 {
		goto t
	}
	n = l + 88
	K = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	Fn1104(m, f, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	if i == K {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l+88))) = d
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
}
func Fn5281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, g, ak, al, h, i, am, an, z, A, p, f, B, C, j, D int32
	var E, k, ao, ap, q, F, G, H, I, J, K, r, L, aq, N, ar int32
	var O, b, as, at, P, s, au, av, t, Q, l, n, aw, ax, R, d int32
	var S, T, U, V, u, W, ay, X, az, e, Y, aA, v, Z, w, aa int32
	var x, aB, ab, aC, aD, ac, ad, aE, ae, aF, y, af, ag, c, ah, ai int32
	var o int32
	aj = m.G0
	g = aj - 16
	m.G0 = g
	if l2 != 0 {
		goto i
	}
	b = 20309452
d:
	if b != 0 {
		goto j
	}
	o = 0
b:
	m.G0 = g + 16
	return o
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	as = 0
	at = m.G0
	P = 16
	s = at - P
	m.G0 = s
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	av = Fn5018(m, au, 16805263, 17037674, g)
	a = m.M
	m.G0 = s + P
	if av < 0 {
		c = as
		goto a
	}
	t = 0
	Q = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	if n == Q {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))) = ax + -1
	Fn2197(m, n)
	a = m.M
	d = n
l:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	u = d + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	W = d + -4
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | ay&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = t
	*(*int32)(unsafe.Add(a, uint32(d+8))) = t
	X = S + 3824
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	e = d
m:
	if e == 0 {
		c = t
		goto a
	}
	Y = b + 8
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aA < 1 {
		goto n
	}
	v = b + 16
	Z = 0
o:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = w + 4
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x+85))))
	if aB&64 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x+164)))
	if ab == 0 {
		ac = x
		goto p
	}
	aC = m.T0[ab].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aC == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = aD
p:
	ad = *(*int32)(unsafe.Add(a, uint32(ac+92)))
	if ad == 0 {
		goto c
	}
	aE = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, w, 2107, e)
	a = m.M
	if aE != 0 {
		goto q
	}
c:
	ae = Z + 1
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ae < aF {
		v = v + 4
		Z = ae
		goto o
	}
n:
	c = e
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		o = c
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		o = c
		goto b
	}
	Fn2144(m, b)
	a = m.M
	o = c
	goto b
i:
	if -1 < l2 {
		goto r
	}
	Fn4147(m, 16960884, 40)
	a = m.M
e:
	O = 0
s:
	b = O
	goto d
f:
	B = 0
	C = l2
	j = B
	D = B
t:
	E = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	if D&E != 0 {
		q = E
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+85))))
	q = int32(uint32(ap&64) >> 6)
u:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(f+j+16))) = k
	G = C + -1
	if G != 0 {
		C = G
		j = j + 4
		D = q
		goto t
	}
	if q == 0 {
		O = f
		goto s
	}
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = f + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	L = f + -4
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aq&3
	N = H + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	b = f
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	f = p
	goto f
r:
	if 20 < uint32(l2) {
		goto w
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	h = al + l2<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if i == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = an + -1
	Fn2197(m, i)
	a = m.M
	p = i
	goto g
x:
	A = Fn4137(m)
	a = m.M
	if A != 0 {
		f = A
		goto f
	}
	goto e
h:
	z = Fn4222(m, 20216096, l2)
	a = m.M
	if z != 0 {
		p = z
		goto g
	}
	goto e
w:
	if 536870907 < uint32(l2) {
		goto x
	}
	goto h
y:
	e = Q
	goto m
k:
	R = Fn4220(m, 20187664)
	a = m.M
	if R == 0 {
		goto y
	}
	d = R
	goto l
q:
	y = 0
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		c = y
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		c = y
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = y
	goto a
}
func Fn5292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, f, G, aI, H, aJ, I, aK, J, i, x, aL, K, L, p, N int32
	var O, q, P, Q, R, S, T, aM, U, aN, V, j, y, aO, W, X int32
	var r, Y, Z, s, aa, ab, ac, c, aP, aQ, aR, d, aS, aT, aU, ad int32
	var aV, ae, af, aW, k, aX, aY, ag, ah, e, ai, aZ, aj, z, a0, ak int32
	var al, am, an, a1, ao, a2, ap, a3, aq, ar, as, at, a4, au, av, A int32
	var aw, ax, ay, B, t, az, C, D, a5, aA, a6, aB, g, a7, u, v int32
	var a8, a9, l, ba, aC, w, aD, h, bb, aE, E, F, aF, n, b int32
	var bc, aG, o, bd int64
	_, _, _ = aV, ba, bb
	aH = m.G0
	f = aH - 16
	m.G0 = f
	if l2 == 3 {
		goto f
	}
	G = 3
	aI = Fn4245(m, 16920673, l2, G, G)
	a = m.M
	if aI != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = f + 16
	return b
f:
	H = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = Fn1665(m, aJ, f+12, 4, 23)
	a = m.M
	if I < H {
		b = H
		goto a
	}
	if uint32(I) < 5 {
		goto l
	}
	aK = 0
	J = *(*int32)(unsafe.Add(a, _consts[147]))
	i = Fn3052(m, 16929885)
	a = m.M
	if i != 0 {
		goto m
	}
	R = -1
n:
	if R < 0 {
		b = aK
		goto a
	}
l:
	S = 0
	T = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	U = Fn1665(m, aM, f+8, T, 23)
	a = m.M
	if U < S {
		b = S
		goto a
	}
	if uint32(U) < 5 {
		goto o
	}
	aN = 0
	V = *(*int32)(unsafe.Add(a, _consts[147]))
	j = Fn3052(m, 16929885)
	a = m.M
	if j != 0 {
		goto p
	}
	ac = -1
q:
	if ac < 0 {
		b = aN
		goto a
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if aQ&1 != 0 {
		goto r
	}
	aR = m.G0
	d = aR - 16
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	if c != 20198636 {
		goto s
	}
	ad = 16920033
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16791339
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17001364
	*(*int32)(unsafe.Add(a, uint32(d))) = 16920673
	aV = Fn4103(m, aS, 16847981, d)
	a = m.M
	m.G0 = d + 16
	b = 0
	goto a
m:
	x = 0
	aL = *(*int32)(unsafe.Add(a, _consts[148]))
	if J != 0 {
		goto u
	}
	K = aL
v:
	L = 0
	p = Fn3416(m, i, K, 1, L, L)
	a = m.M
	if p != 0 {
		goto w
	}
	q = -1
c:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	R = q
	goto n
w:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		q = x
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		q = x
		goto c
	}
	Fn2144(m, p)
	a = m.M
	q = x
	goto c
u:
	K = J
	goto v
p:
	y = 0
	aO = *(*int32)(unsafe.Add(a, _consts[148]))
	if V != 0 {
		goto x
	}
	W = aO
y:
	X = 0
	r = Fn3416(m, j, W, 1, X, X)
	a = m.M
	if r != 0 {
		goto z
	}
	s = -1
d:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	ac = s
	goto q
z:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		s = y
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		s = y
		goto d
	}
	Fn2144(m, r)
	a = m.M
	s = y
	goto d
x:
	W = V
	goto y
r:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = m.G0
	k = aW - 16
	m.G0 = k
	if c != 0 {
		goto A
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	o = -1
i:
	m.G0 = k + 16
	if -1 < o {
		goto B
	}
	an = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if ao == an {
		ap = an
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = a2
C:
	if ap != 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a3, 16908532)
	a = m.M
j:
	D = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if aA == D {
		aB = D
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = a6
D:
	if aB != 0 {
		b = D
		goto a
	}
	g = -1
E:
	if 1024 < uint32(g) {
		goto F
	}
	n = g<<4 + 20252432
b:
	b = n
	goto a
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	ad = aU
	goto t
B:
	if 0 <= o {
		goto G
	}
	C = -1
H:
	if C != -1 {
		g = C
		goto E
	}
	goto j
A:
	aX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+84)))
	ag = aY & 16777216
	if ag != 0 {
		e = c
		goto k
	}
	ah = Fn507(m, c)
	a = m.M
	if ah != 0 {
		e = ah
		goto k
	}
	o = -1
	goto i
k:
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(ai) {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_s(aZ * (1 - ai&3))
	ak = 0
J:
	if ag != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	bc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if ak != 0 {
		goto K
	}
	aG = bc
L:
	o = aG
	goto i
I:
	aj = 8
	z = 1
	a0 = Fn1664(m, e, k+aj, aj, z, z, z)
	a = m.M
	ak = int32(uint32(a0) >> 31)
	goto J
K:
	aG = -1
	goto L
G:
	aq = 16
	bd = base.I64_rem_u_s(o, int64(65521))
	ar = base.I32_wrap_i64(bd)
	as = af & 65535
	at = 65521
	a4 = base.I32_rem_u_s(as*ar, at)
	au = int32(uint32(af)>>(uint(aq)%32)) + int32(uint32(ae)>>(uint(aq)%32)) - ar + a4
	av = au + at
	if 131041 < uint32(av) {
		goto M
	}
	A = av
N:
	aw = A << 16
	if 65520 < uint32(A) {
		goto O
	}
	ax = aw
P:
	ay = as + ae&65535
	B = 65520
	if uint32(B) < uint32(ay+B) {
		goto Q
	}
	t = B
R:
	if 65520 < uint32(t) {
		goto S
	}
	az = t
T:
	C = ax | az
	goto H
M:
	A = au + -65521
	goto N
O:
	ax = aw + 983040
	goto P
Q:
	t = ay + -1
	goto R
S:
	az = t + -65521
	goto T
F:
	if 1073741823 < uint32(g) {
		goto U
	}
	a7 = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if v == a7 {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))) = a9 + -1
	Fn2197(m, v)
	a = m.M
	w = v
W:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = g
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(w+aD))) = aD
	n = w
	goto b
U:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto X
	}
	bb = Fn4137(m)
	a = m.M
	n = 0
	goto b
V:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		ba = Fn4137(m)
		a = m.M
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aC {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aC + 1
Y:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	w = l
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aE + 1
Z:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	E = g
	F = h + 12
aa:
	*(*int32)(unsafe.Add(a, uint32(F))) = E & 1073741823
	aF = int32(uint32(E) >> 30)
	if aF != 0 {
		E = aF
		F = F + 4
		goto aa
	}
	n = h
	goto b
}
func Fn5300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, f, O, aR, P, aS, Q, aT, R, i, A, aU, S, T, p, U int32
	var V, q, W, X, Y, Z, aa, aV, ab, aW, ac, j, B, aX, ad, ae int32
	var r, af, ag, s, ah, ai, aj, c, aY, aZ, a0, d, a1, a2, a3, ak int32
	var a4, a5, a6, a7, k, a8, a9, al, am, e, an, ba, ao, C, bb, ap int32
	var aq, ar, as, bc, at, bd, au, be, av, D, E, aw, F, t, u, ax int32
	var ay, az, aA, aB, G, H, v, w, I, aC, aD, aE, aF, aG, aH, J int32
	var bf, aI, bg, aJ, g, bh, x, y, bi, bj, l, bk, aK, z, aL, h int32
	var bl, aM, K, L, aN, n, b int32
	var bm, aO, o, N, aP int64
	_, _, _ = a4, bk, bl
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	if l2 == 3 {
		goto f
	}
	O = 3
	aR = Fn4245(m, 16920689, l2, O, O)
	a = m.M
	if aR != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = f + 16
	return b
f:
	P = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn1665(m, aS, f+12, 4, 23)
	a = m.M
	if Q < P {
		b = P
		goto a
	}
	if uint32(Q) < 5 {
		goto n
	}
	aT = 0
	R = *(*int32)(unsafe.Add(a, _consts[147]))
	i = Fn3052(m, 16929885)
	a = m.M
	if i != 0 {
		goto o
	}
	Y = -1
p:
	if Y < 0 {
		b = aT
		goto a
	}
n:
	Z = 0
	aa = 4
	aV = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ab = Fn1665(m, aV, f+8, aa, 23)
	a = m.M
	if ab < Z {
		b = Z
		goto a
	}
	if uint32(ab) < 5 {
		goto q
	}
	aW = 0
	ac = *(*int32)(unsafe.Add(a, _consts[147]))
	j = Fn3052(m, 16929885)
	a = m.M
	if j != 0 {
		goto r
	}
	aj = -1
s:
	if aj < 0 {
		b = aW
		goto a
	}
q:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&1 != 0 {
		goto t
	}
	a0 = m.G0
	d = a0 - 16
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c != 20198636 {
		goto u
	}
	ak = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16791339
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17001364
	*(*int32)(unsafe.Add(a, uint32(d))) = 16920689
	a4 = Fn4103(m, a1, 16847981, d)
	a = m.M
	m.G0 = d + 16
	b = 0
	goto a
o:
	A = 0
	aU = *(*int32)(unsafe.Add(a, _consts[148]))
	if R != 0 {
		goto w
	}
	S = aU
x:
	T = 0
	p = Fn3416(m, i, S, 1, T, T)
	a = m.M
	if p != 0 {
		goto y
	}
	q = -1
c:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	Y = q
	goto p
y:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		q = A
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		q = A
		goto c
	}
	Fn2144(m, p)
	a = m.M
	q = A
	goto c
w:
	S = R
	goto x
r:
	B = 0
	aX = *(*int32)(unsafe.Add(a, _consts[148]))
	if ac != 0 {
		goto z
	}
	ad = aX
A:
	ae = 0
	r = Fn3416(m, j, ad, 1, ae, ae)
	a = m.M
	if r != 0 {
		goto B
	}
	s = -1
d:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	aj = s
	goto s
B:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		s = B
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		s = B
		goto d
	}
	Fn2144(m, r)
	a = m.M
	s = B
	goto d
z:
	ad = ac
	goto A
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	if c != 0 {
		goto C
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	o = -1
i:
	m.G0 = k + 16
	if -1 < o {
		goto D
	}
	as = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if at == as {
		au = as
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bd
E:
	if au != 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, be, 16908532)
	a = m.M
j:
	J = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(bf+88)))
	if aI == J {
		aJ = J
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = bg
F:
	if aJ != 0 {
		b = J
		goto a
	}
	g = -1
G:
	if 1024 < uint32(g) {
		goto H
	}
	n = g<<4 + 20252432
b:
	b = n
	goto a
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	ak = a3
	goto v
D:
	av = -2147483648
	if o == 0 {
		H = av
		goto k
	}
	N = o
	D = -2147483648
	E = 3
I:
	if N&1 == 0 {
		G = D
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(E&31<<2)+uint32(_consts[149])))
	F = 0
	t = -2147483648
	u = D
J:
	if t&aw == 0 {
		ay = F
		goto K
	}
	ax = F ^ u
	if (t+-1)&aw == 0 {
		G = ax
		goto l
	}
	ay = ax
K:
	az = 1
	aA = int32(uint32(u) >> (uint(az) % 32))
	if u&az != 0 {
		goto L
	}
	aB = aA
M:
	F = ay
	t = int32(uint32(t) >> 1)
	u = aB
	goto J
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+84)))
	al = a9 & 16777216
	if al != 0 {
		e = c
		goto m
	}
	am = Fn507(m, c)
	a = m.M
	if am != 0 {
		e = am
		goto m
	}
	o = -1
	goto i
m:
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(an) {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_s(ba * (1 - an&3))
	ap = 0
O:
	if al != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	bm = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if ap != 0 {
		goto P
	}
	aO = bm
Q:
	o = aO
	goto i
N:
	ao = 8
	C = 1
	bb = Fn1664(m, e, k+ao, ao, C, C, C)
	a = m.M
	ap = int32(uint32(bb) >> 31)
	goto O
P:
	aO = -1
	goto Q
R:
	if aH != -1 {
		g = aH
		goto G
	}
	goto j
k:
	v = a6
	w = av
	I = 0
S:
	if w&H == 0 {
		aD = I
		goto T
	}
	aC = I ^ v
	if (w+-1)&H == 0 {
		goto U
	}
	aD = aC
T:
	aE = 1
	aF = int32(uint32(v) >> (uint(aE) % 32))
	if v&aE != 0 {
		goto V
	}
	aG = aF
W:
	v = aG
	w = int32(uint32(w) >> 1)
	I = aD
	goto S
X:
	H = G
	goto k
l:
	aP = N >> 1
	if aP != 0 {
		N = aP
		D = G
		E = E + 1
		goto I
	}
	goto X
L:
	aB = aA ^ -306674912
	goto M
U:
	aH = aC ^ a5
	goto R
V:
	aG = aF ^ -306674912
	goto W
H:
	if 1073741823 < uint32(g) {
		goto Y
	}
	bh = 0
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	if y == bh {
		goto Z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15]))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = bj + -1
	Fn2197(m, y)
	a = m.M
	z = y
aa:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = g
	aL = 8
	*(*int32)(unsafe.Add(a, uint32(z+aL))) = aL
	n = z
	goto b
Y:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto ab
	}
	bl = Fn4137(m)
	a = m.M
	n = 0
	goto b
Z:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		bk = Fn4137(m)
		a = m.M
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	aK = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aK + 1
ac:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	z = l
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	aM = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aM + 1
ad:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	K = g
	L = h + 12
ae:
	*(*int32)(unsafe.Add(a, uint32(L))) = K & 1073741823
	aN = int32(uint32(K) >> 30)
	if aN != 0 {
		K = aN
		L = L + 4
		goto ae
	}
	n = h
	goto b
}
func Fn5377(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, ae, af, k, l, ag, ah, g, ai, B, n, r, C, D, s, o int32
	var t, b, E, F, aj, ak, G, al, e, H, I, J, h, am, K, L int32
	var u, N, O, v, f, P, an, ao, ap, w, Q, i, aq, R, S, j int32
	var T, U, ar, p, V, W, X, Y, x, y, Z, aa, z, c int32
	var d, ab, ac, A, ad int64
	_, _ = ai, ao
	q = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int64)(unsafe.Add(a, uint32(ae)))
	if 1029 < uint64(d+5) {
		goto l
	}
	b = base.I32_wrap_i64(d)<<4 + 20252432
b:
	if b == 0 {
		c = q
		goto a
	}
	E = 16840918
	F = Fn12685(m, E)
	a = m.M
	if -1 < F {
		goto m
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ak, 16900328)
	a = m.M
	e = aj
n:
	if e == 0 {
		goto o
	}
	H = Fn4353(m, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	if H != 0 {
		f = H
		goto e
	}
o:
	h = Fn3052(m, 16840918)
	a = m.M
	if h != 0 {
		goto p
	}
	u = 0
q:
	if u != 0 {
		f = u
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		c = q
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	v = 0
	if O == v {
		z = v
		goto c
	}
	c = v
a:
	return c
l:
	if 2147483646 < uint64(d+1073741823) {
		goto r
	}
	af = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if l == af {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = ah + -1
	Fn2197(m, l)
	a = m.M
	n = l
t:
	r = base.I32_wrap_i64(d)
	C = r >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = r ^ C - C
	D = 8
	*(*int32)(unsafe.Add(a, uint32(n+D))) = int32(uint32(r)>>30)&2 | D
	b = n
	goto b
r:
	ab = d >> 63
	ac = d ^ ab - ab
	if uint64(ac) < 1152921504606846976 {
		goto u
	}
	s = 3
v:
	o = Fn1646(m, s)
	a = m.M
	if o != 0 {
		goto w
	}
	b = 0
	goto b
s:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		ai = Fn4137(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = B + 1
x:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = s<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	t = o + 12
	A = ac
y:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(A) & 1073741823
	ad = int64(uint64(A) >> 30)
	if ad != 0 {
		t = t + 4
		A = ad
		goto y
	}
	b = o
	goto b
u:
	s = 2
	goto v
c:
	Fn2144(m, b)
	a = m.M
	c = z
	goto a
e:
	P = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if P == 20198044 {
		goto f
	}
	an = Fn2627(m, P, 20198044)
	a = m.M
	if an != 0 {
		goto f
	}
	ao = Fn4136(m)
	a = m.M
	w = 0
z:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if Q != 0 {
		p = Q
		goto g
	}
	i = Fn3052(m, 16840932)
	a = m.M
	if i != 0 {
		goto A
	}
	j = 0
B:
	if j != 0 {
		goto C
	}
	p = 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	if p != 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = q
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	x = 0
	if Y == x {
		z = x
		goto c
	}
	c = x
	goto a
m:
	G = 0
	al = Fn3050(m, E, F, 1, G, G)
	a = m.M
	e = al
	goto n
p:
	am = Fn4396(m, h)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	u = am
	goto q
f:
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	w = ap
	goto z
C:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	p = ar
	goto g
A:
	aq = Fn4396(m, i)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	j = aq
	goto B
D:
	y = Fn862(m, p, b)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = y
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		c = y
		goto a
	}
	z = y
	goto c
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, h, s, t, u, v, e, w, x, c, g int32
	var i, y, z, A, j, B, C, D, k, E, l, F, d, f int32
	_, _, _ = r, u, x
	n = m.G0
	b = n - 32
	m.G0 = b
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
c:
	f = 0
b:
	m.G0 = b + 32
	return f
d:
	if l2 == 20198636 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = -1
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		q = *(*int32)(unsafe.Add(a, _consts[6]))
		r = Fn4103(m, q, 16975900, b)
		a = m.M
		f = -1
		goto b
	}
	h = -1
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&16 != 0 {
		goto e
	}
	u = Fn4136(m)
	a = m.M
	e = -1
f:
	if e < 0 {
		f = h
		goto b
	}
	if e == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn4103(m, w, 16942147, b+16)
	a = m.M
	f = h
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	e = v
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	g = c & 32
	switch int32(uint32(c)>>2)&7 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if g == 0 {
		goto j
	}
	if c&64 != 0 {
		goto k
	}
	k = 28
l:
	l = l2 + k
m:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	d = F
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
i:
	if g == 0 {
		goto n
	}
	if c&64 != 0 {
		goto o
	}
	j = 28
p:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
	d = B
	goto a
h:
	if g == 0 {
		goto q
	}
	if c&64 != 0 {
		goto r
	}
	i = 28
s:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	d = y
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	d = A
	goto a
r:
	i = 20
	goto s
n:
	C = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	d = D
	goto a
o:
	j = 20
	goto p
j:
	E = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	l = E
	goto m
k:
	k = 20
	goto l
}
func Fn5629(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, l, n, F, G, o, H, b, I, J, p, q, h, d, i, r int32
	var s, K, t, u, j, v, w, x, y, z, A, B, C, D, k, E int32
	var e, f, c int32
	g = -1
	l = 16869984
	n = Fn12685(m, l)
	a = m.M
	if g < n {
		goto f
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, G, 16900328)
	a = m.M
	b = F
g:
	if b == 0 {
		c = g
		goto a
	}
	I = Fn2170(m, l0, 16966629, b)
	a = m.M
	if I < 0 {
		goto h
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[150]))
	if p == J {
		goto c
	}
	q = p
	h = 20439712
i:
	d = Fn2166(m, l0, q)
	a = m.M
	if d != 0 {
		goto j
	}
	i = -1
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = i
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		e = i
		f = b
		goto b
	}
	c = i
a:
	return c
f:
	o = 0
	H = Fn3050(m, l, n, 1, o, o)
	a = m.M
	b = H
	goto g
b:
	Fn2144(m, f)
	a = m.M
	c = e
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = g
		goto a
	}
	k = -1
	E = D + k
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		c = k
		goto a
	}
	e = k
	f = b
	goto b
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 1073741823 {
		goto k
	}
	return 0
j:
	K = Fn2170(m, d, 16966638, b)
	a = m.M
	if -1 < K {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	j = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = j
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		e = j
		f = d
		goto b
	}
	c = j
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z != 0 {
		q = z
		h = h + 16
		goto i
	}
	goto c
k:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = 0
	if B != 0 {
		c = C
		goto a
	}
	e = C
	f = b
	goto b
}
func Fn5660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a9, b, ba, bb, bc, bd, s, be, n, bf, V, t, bg, W, bh, u int32
	var v, w, X, Y, bi, Z, aa, bj, f, ab, ac, ad, ae, af, g, ag int32
	var ah, bk, o, ai, bl, bm, bn, x, y, aj, ak, z, al, am, bo, an int32
	var ao, ap, bp, bq, A, B, C, aq, ar, br, as, at, p, bs, D, k int32
	var au, av, aw, E, F, G, ax, ay, bt, az, aA, H, I, aB, J, K int32
	var aC, bu, aD, aE, c, e, bv, aF, l, aG, aH, aI, d, aJ, bw, bx int32
	var h, aK, aL, aM, by, bz, L, bA, i, aN, bB, aO, bC, bD, N, bE int32
	var q, bF, aP, bG, aQ, aR, O, aS, aT, bH, bI, bJ, aU, bK, bL, aV int32
	var P, aW, aX, bM, bN, bO, bP, aY, bQ, Q, bR, bS, r, bT, aZ, bU int32
	var a0, a1, R, a2, a3, bV, bW, bX, a4, bY, bZ, a5, S, a6, a7, b0 int32
	var b1, b2, b3, a8, b4, T, j, U int32
	_, _ = bI, bW
	a9 = m.G0
	b = a9 - 48
	m.G0 = b
	ba = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if 4 < ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4116(m, bb, 17000590)
	a = m.M
	U = -1
d:
	m.G0 = b + 48
	return U
n:
	bc = Fn516(m, l2, b+4, 284)
	a = m.M
	if bc != 0 {
		U = -1
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd != 0 {
		goto o
	}
	s = 0
	be = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if be != 0 {
		c = s
		goto a
	}
	switch int32(0) {
	case 0:
		goto p
	default:
		c = s
	case 2:
		goto q
	case 5:
		goto r
	}
a:
	e = c
b:
	if e != 0 {
		goto s
	}
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4116(m, bv, 16871330)
	a = m.M
e:
	j = -1
c:
	Fn515(m, b+4)
	a = m.M
	U = j
	goto d
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if aF == 0 {
		goto t
	}
	l = Fn862(m, aF, l2)
	a = m.M
	if l == 0 {
		goto e
	}
	aG = Fn2163(m, l)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	switch aG + 1 {
	case 0:
		j = aG
		goto c
	case 1:
		goto u
	default:
	}
t:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bw == 0 {
		goto v
	}
	bx = m.G0
	h = bx - 16
	m.G0 = h
	aK = -1
	if d < 0 {
		L = aK
		goto g
	}
	if 255 < uint32(d) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(d)
	aL = 2
	aM = 67
x:
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(aM)
	by = Fn5666(m, l1, h+7, aL, aJ, d, l2)
	a = m.M
	if by < 0 {
		L = aK
		goto g
	}
	bz = Fn5667(m, l1, l2)
	a = m.M
	L = bz
g:
	m.G0 = h + 16
	j = L
	goto c
p:
	p = 1
	bs = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bs == 0 {
		c = p
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if D == 0 {
		c = p
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if k+-1 < 0 {
		c = p
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+32)))
	av = k<<2 + -4
	aw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	E = aw
	F = au + av
	G = D + av
	ax = k
y:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if ay < 2 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if bt != E {
		goto A
	}
z:
	az = -4
	aA = ax + -1
	if 0 < aA {
		E = ay * E
		F = F + az
		G = G + az
		ax = aA
		goto y
	}
	c = p
	goto a
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bj != 0 {
		goto B
	}
	e = 1
	goto b
q:
	n = 1
	bf = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bf == 0 {
		c = n
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if V == 0 {
		c = n
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if t+-1 < 0 {
		c = n
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+32)))
	W = t<<2 + -4
	bh = *(*int32)(unsafe.Add(a, uint32(b+16)))
	u = bh
	v = bg + W
	w = V + W
	X = t
C:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y < 2 {
		goto D
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if bi != u {
		e = 0
		goto b
	}
D:
	Z = -4
	aa = X + -1
	if 0 < aa {
		u = Y * u
		v = v + Z
		w = w + Z
		X = aa
		goto C
	}
	c = n
	goto a
B:
	f = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ab != 0 {
		goto E
	}
	if f < 2 {
		c = 1
		goto a
	}
	ac = f & 3
	ad = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ae = 0
	if uint32(f) < 4 {
		aj = ae
		ak = ae
		goto F
	}
	af = 0
	g = ad
	ag = af
	ah = af
G:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 1
	ai = 4
	bl = *(*int32)(unsafe.Add(a, uint32(g+ai)))
	bm = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(g+12)))
	x = ag + base.B2i32(o < bk) + base.B2i32(o < bl) + base.B2i32(o < bm) + base.B2i32(o < bn)
	y = ah + ai
	if f&2147483644 != y {
		g = g + 16
		ag = x
		ah = y
		goto G
	}
	if ac == 0 {
		ap = x
		goto H
	}
	aj = x
	ak = y
F:
	z = ad + ak<<2
	al = ac
	am = aj
I:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	an = am + base.B2i32(1 < bo)
	ao = al + -1
	if ao != 0 {
		z = z + 4
		al = ao
		am = an
		goto I
	}
	ap = an
H:
	e = base.B2i32(ap < 2)
	goto b
E:
	if !(1 <= f) {
		e = 1
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	A = bq
	B = bp
	C = ab
	aq = f
J:
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if ar < 2 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if br != A {
		c = s
		goto a
	}
K:
	as = 4
	at = aq + -1
	if at != 0 {
		A = ar * A
		B = B + as
		C = C + as
		aq = at
		goto J
	}
	e = 1
	goto b
A:
	H = 1
	if k < H {
		c = H
		goto a
	}
	I = D
	aB = k
	J = au
	K = aw
L:
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	if aC < 2 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if bu == K {
		goto h
	}
	e = 0
	goto b
M:
	c = H
	goto a
h:
	aD = 4
	aE = aB + -1
	if aE != 0 {
		I = I + aD
		aB = aE
		J = J + aD
		K = aC * K
		goto L
	}
	goto M
u:
	bE = 151
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bE)
	q = 1
	bF = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bF != 0 {
		goto N
	}
	aR = 0
	O = q
O:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aT = aS + O
	bH = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aT <= bH {
		goto i
	}
	if aS < 1073741823-O {
		goto P
	}
	bI = Fn4137(m)
	a = m.M
	Q = -1
j:
	if Q <= -1 {
		j = -1
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bR == 0 {
		goto Q
	}
	bS = 152
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bS)
	r = 1
	bT = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if bT != 0 {
		goto R
	}
	a1 = 0
	R = r
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	a3 = a2 + R
	bV = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if a3 <= bV {
		goto k
	}
	if a2 < 1073741823-R {
		goto T
	}
	bW = Fn4137(m)
	a = m.M
	T = -1
l:
	if T < 0 {
		goto e
	}
Q:
	j = 0
	goto c
v:
	bA = m.G0
	i = bA - 16
	m.G0 = i
	aN = -1
	if d < 0 {
		N = aN
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	bB = 150
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(bB)
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aO
	bC = Fn5666(m, l1, i+7, 9, aJ, d, l2)
	a = m.M
	if bC < aO {
		N = aN
		goto m
	}
	bD = Fn5667(m, l1, l2)
	a = m.M
	N = bD
m:
	m.G0 = i + 16
	j = N
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	aL = 5
	aM = 66
	goto x
N:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bG = base.B2i32(aP == -1)
	if aP == -1 {
		goto U
	}
	aQ = q
V:
	aR = bG
	O = aQ
	goto O
U:
	aQ = 10
	goto V
i:
	bL = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aV = bL + 16
	if aR == 0 {
		goto W
	}
	P = l1 + 36
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = aW
	aX = aV + aW
	bM = -2
	*(*uint8)(unsafe.Add(a, uint32(aX)+8)) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(aX))) = -72340172838076674
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bN + 9
W:
	bO = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(aV+bO))) = uint8(bP)
	aY = l1 + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + q
	Q = q
	goto j
P:
	bJ = base.I32_div_s(aT, int32(2))
	aU = bJ * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = aU
	bK = Fn780(m, l1+32, aU)
	a = m.M
	if 0 <= bK {
		goto i
	}
	Q = -1
	goto j
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bU = base.B2i32(aZ == -1)
	if aZ == -1 {
		goto X
	}
	a0 = r
Y:
	a1 = bU
	R = a0
	goto S
X:
	a0 = 10
	goto Y
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a5 = bZ + 16
	if a1 == 0 {
		goto Z
	}
	S = l1 + 36
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = a6
	a7 = a5 + a6
	b0 = -2
	*(*uint8)(unsafe.Add(a, uint32(a7)+8)) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(a7))) = -72340172838076674
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = b1 + 9
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	*(*uint8)(unsafe.Add(a, uint32(a5+b2))) = uint8(b3)
	a8 = l1 + 36
	b4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = b4 + r
	T = r
	goto l
T:
	bX = base.I32_div_s(a3, int32(2))
	a4 = bX * 3
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = a4
	bY = Fn780(m, l1+32, a4)
	a = m.M
	if 0 <= bY {
		goto k
	}
	T = -1
	goto l
}
func Fn5705(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, X, g, i, j, Y, Z, v, e, w, x, y, z, A, l, B int32
	var aa, C, ab, f, n, ac, D, E, F, o, G, H, ad, I, p, ae int32
	var c, J, q, af, b, k, ag, ah, ai, d, K, L, r, aj, ak, al int32
	var N, O, am, s, P, Q, R, S, an, t, T, u, U, V, h int32
	W = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if j == W {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))) = Z + -1
	Fn2197(m, j)
	a = m.M
	e = j
j:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	B = e + -4
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | aa&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = w
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = w
	C = x + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	f = e
k:
	if f != 0 {
		goto l
	}
	h = 0
a:
	m.G0 = g + 16
	return h
l:
	n = 8
	ac = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+n)))
	E = D + n
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto d
	}
	o = 4
	G = F
	H = 0
m:
	ad = *(*int32)(unsafe.Add(a, uint32(D+12)))
	I = ad + o
	p = *(*int32)(unsafe.Add(a, uint32(I+-4)))
	if p == 0 {
		t = G
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	c = Fn1649(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	J = 16984602
	q = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	k = Fn4648(m, J, q)
	a = m.M
	if k < q {
		d = q
		goto c
	}
	if k != 0 {
		goto n
	}
	d = 20198636
c:
	m.G0 = b + 16
	if d != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	u = 0
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		h = u
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		h = u
		goto a
	}
	Fn2144(m, f)
	a = m.M
	h = u
	goto a
i:
	v = Fn4220(m, 20190240)
	a = m.M
	if v != 0 {
		e = v
		goto j
	}
	Fn1777(m, 20193444)
	a = m.M
	f = 0
	goto k
d:
	h = f
	goto a
e:
	T = H + 1
	if uint32(T) < uint32(t) {
		o = o + 8
		G = t
		H = T
		goto m
	}
	goto d
o:
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if aj&32 != 0 {
		goto p
	}
	if r == 20193232 {
		goto q
	}
	ak = Fn2627(m, r, 20193232)
	a = m.M
	if ak == 0 {
		goto r
	}
q:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, al, 16792923)
	a = m.M
	s = -1
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	if s < 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	t = an
	goto e
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if k == 1 {
		ah = Fn4649(m, b+8, b+4)
		a = m.M
		d = ah
		goto c
	}
	ai = Fn4650(m, b+8, b+4, 0, k)
	a = m.M
	d = ai
	goto c
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
t:
	am = Fn1792(m, f, c, d)
	a = m.M
	s = am
	goto f
r:
	Fn4147(m, 16960634, 2799)
	a = m.M
	s = -1
	goto f
}
func Fn5776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, q, d, e, r, N, f, O, h, P, s, t, i, u, v, Q int32
	var j, R, w, S, T, U, V, k, W, X, Y, l, Z, x, aa, ab int32
	var n, y, b, ac, z, A, B, C, o, D, ad, E, ae, g, af, F int32
	var G, ag, H, ah, ai, aj, p, I, J, K, c int32
	_, _, _ = V, ab, aj
	L = m.G0
	q = 16
	d = L - q
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = 20442512
	N = m.G0
	f = N - q
	m.G0 = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if O&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if h == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if P == r {
		k = h
		goto c
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(e+172)))
	t = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if t < 2 {
		goto b
	}
	i = s + 20
	u = t + -1
g:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v+85))))
	if Q&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(v+448)))
	if j == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if R == r {
		k = j
		goto c
	}
d:
	w = u + -1
	if w != 0 {
		i = i + 4
		u = w
		goto g
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = Fn4103(m, U, 16923199, f)
	a = m.M
	k = T
c:
	m.G0 = f + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if W != 0 {
		goto h
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn4116(m, Y, 16947183)
	a = m.M
	c = X
a:
	m.G0 = d + 16
	return c
h:
	l = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z == 0 {
		x = 0
		aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
		ab = Fn4103(m, aa, 17003236, x)
		a = m.M
		c = x
		goto a
	}
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(l+8)))
	b = Fn2624(m, y, n)
	a = m.M
	if b == n {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y+85))))
	if ac&64 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	o = b + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	D = b + -4
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ad&3
	E = z + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = o
e:
	if b == 0 {
		c = n
		goto a
	}
	g = 0
	af = Fn516(m, l1, b+12, g)
	a = m.M
	if -1 < af {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = g
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b+20)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = base.I32_rem_s(ag, H)
	if ah == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	aj = Fn4103(m, ai, 16841702, d)
	a = m.M
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = p
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		c = p
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = p
	goto a
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < K {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	c = b
	goto a
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, X, b, Y, Z, aa, ab, x, ac, ad, y, ae, e, af, ag, ah int32
	var z, ai, aj, d, ak, al, am, n, an, A, B, C, D, ao, r, s int32
	var E, ap, o, F, G, aq, H, p, I, J, K, ar, L, as, N, f int32
	var g, O, at, c, au, av, aw, ax, ay, P, i, Q, az, aA, R, aB int32
	var aC, t, aD, aE, u, S, j, q, v, aF, aG, aH, aI, T, aJ, aK int32
	var h, aL, k, U, V, W, aM int32
	var l int64
	_, _, _, _, _ = ai, aA, aE, aG, aK
	w = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	if 2 < l2 {
		goto h
	}
	Y = Fn4245(m, 16875563, l2, 3, 2147483647)
	a = m.M
	if Y == 0 {
		goto b
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = Fn5774(m, Z, aa, b+44)
	a = m.M
	if ab == 0 {
		goto b
	}
	x = l1 + 4
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = Fn516(m, ac, b, 1)
	a = m.M
	if -1 < ad {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	if y != 20198636 {
		goto j
	}
	z = 16920033
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16800617
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16875563
	ai = Fn4103(m, af, 16847981, e)
	a = m.M
	m.G0 = e + 16
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = aL
	U = 0
l:
	if k == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aM == 0 {
		goto m
	}
	Fn515(m, b)
	a = m.M
m:
	m.G0 = b + 48
	return U
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = Fn507(m, aj)
	a = m.M
	if d == 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
	Fn4147(m, 16960771, 714)
	a = m.M
e:
	H = -1
p:
	p = H
f:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	if p != -1 {
		f = p
		goto q
	}
n:
	K = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if L == K {
		N = K
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = as
r:
	if N != 0 {
		goto b
	}
	f = -1
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = l2 + -3
	at = m.G0
	c = at - 64
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	av = Fn2663(m, au, 20442512)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aw != 0 {
		goto s
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn4116(m, ay, 16947183)
	a = m.M
	h = ax
a:
	m.G0 = c + 64
	k = g
	U = h
	goto l
j:
	ag = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	z = ah
	goto k
o:
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&1 == 0 {
		am = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, am, 16951298)
		a = m.M
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(n)) {
		an = *(*int32)(unsafe.Add(a, uint32(d+12)))
		p = an * (1 - n&3)
		goto f
	}
	A = 3
	B = int32(uint32(n) >> (uint(A) % 32))
	C = n & A
	D = B<<2 + d
	ao = *(*int32)(unsafe.Add(a, uint32(D+8)))
	r = ao
	s = D + 4
	E = B + -1
t:
	if 3 < uint32(r) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	o = ap | r<<30
	F = E + -1
	if 0 < F {
		r = o
		s = s + -4
		E = F
		goto t
	}
	if o < 0 {
		goto u
	}
	p = o * (1 - C)
	goto f
d:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aq, 16803312)
	a = m.M
	goto e
u:
	if uint32(C) < 2 {
		goto d
	}
	G = -2147483648
	if o == G {
		H = G
		goto p
	}
	goto d
s:
	P = 12
	i = *(*int32)(unsafe.Add(a, uint32(av+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g+P)))
	if O != Q {
		az = *(*int32)(unsafe.Add(a, uint32(i+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
		aA = Fn4103(m, az, 17033501, c+48)
		a = m.M
		h = 0
		goto a
	}
	if f < 0 {
		goto v
	}
	R = 8
	aB = *(*int32)(unsafe.Add(a, uint32(g+R)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+R)))
	j = f
	q = aB
	v = aC
w:
	if q <= v-j {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q + j
	aG = Fn4103(m, aF, 17034028, c+32)
	a = m.M
	h = 0
	goto a
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aK = Fn4103(m, aJ, 16871433, c+16)
	a = m.M
	h = 0
	goto a
v:
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(t+f < 1) {
		aD = *(*int32)(unsafe.Add(a, uint32(i+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(c))) = t
		aE = Fn4103(m, aD, 16938024, c)
		a = m.M
		h = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	S = u + f
	if S <= -1 {
		goto y
	}
	j = S
	q = t
	v = u
	goto w
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = Fn5785(m, g, l1+12, aH+j, i)
	a = m.M
	if aI != 0 {
		goto z
	}
	T = 20198636
A:
	h = T
	goto a
z:
	T = 0
	goto A
}
func Fn5933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, v, w, j, x, k, y, l, z, n, A, o, B, p, C, q int32
	var r, D, E, F, G, H, I, e, h, J, K, f, L, s, b, t int32
	var N, O int32
	var c, d, g, u float64
	_ = E
	if l1 == 2 {
		goto e
	}
	i = 2
	v = Fn4245(m, l3, l1, i, i)
	a = m.M
	if v == 0 {
		return 0
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn1341(m, w)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto f
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if k == j {
		l = j
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = y
g:
	if l != 0 {
		return 0
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = Fn1341(m, z)
	a = m.M
	if base.F64_ne(d, float64(-1)) != 0 {
		goto h
	}
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if o == n {
		p = n
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = B
i:
	if p != 0 {
		return 0
	}
h:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = C
	g = m.T0[l2].(func(*base.Module, float64, float64) float64)(m, c, d)
	a = m.M
	if base.F64_eq(g, g) != 0 {
		goto j
	}
	if base.F64_ne(c, c)|base.F64_ne(d, d) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 18
k:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, O, 16862517)
	a = m.M
	return N
b:
	I = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	if h == I {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))) = K + -1
	b = h
c:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = g
	t = b
m:
	return t
d:
	if base.F64_lt(u, float64(1.5)) != 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, H, 16862776)
	a = m.M
	return G
a:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = F
	goto b
j:
	u = base.F64_abs(g)
	if base.F64_ne(u, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 68
	goto d
n:
	q = *(*int32)(unsafe.Add(a, _consts[137]))
	switch q {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto o
	case 18:
		goto k
	default:
	}
	if q == 68 {
		goto d
	}
o:
	r = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = Fn4139(m, D, r, r)
	a = m.M
	return 0
l:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		L = Fn4137(m)
		a = m.M
		t = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20182860
	s = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < s {
		b = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = s + 1
	b = f
	goto c
}
func Fn6390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, f, at, x, au, y, av, z, c, A, n, aw, d, o, ax, ay int32
	var az, B, C, j, g, aA, D, E, aB, F, aC, G, H, aD, I, J int32
	var K, aE, aF, b, p, q, aG, aH, e, h, L, aI, N, O, aJ, aK int32
	var aL, P, Q, aM, aN, R, aO, S, aP, r, s, T, U, V, W, aQ int32
	var X, t, Y, Z, k, aa, ab, aR, i, ac, ad, ae, aS, af, aT, ag int32
	var ah, u, aU, ai, v, aj, l, ak, al, am, an, w, aV, ao, aW, ap int32
	var aX, aY, aZ, a0, a1, a2, a3, aq, ar int32
	_, _ = aD, aE
	as = m.G0
	f = as - 128
	m.G0 = f
	if l2 < 2 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if at != 38 {
		goto a
	}
	x = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if y == x {
		z = x
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = av
j:
	if z != 0 {
		goto a
	}
	c = Fn3050(m, l1+1, l2+-2, 0, 16798100, 0)
	a = m.M
	if c == 0 {
		goto a
	}
	A = 16
	n = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	aw = m.G0
	d = aw - A
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 20193232 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if ax&536870912 != 0 {
		goto f
	}
	ay = Fn2627(m, o, 20193232)
	a = m.M
	if ay != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	b = 0
c:
	m.G0 = d + 16
	p = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(p+60)))
	if aG != aH {
		goto l
	}
	e = q + 24
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h != 0 {
		goto m
	}
	L = 20198636
	aI = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if aI == L {
		k = L
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
d:
	k = 20198636
g:
	aa = k
o:
	i = aa
p:
	if i == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
b:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	m.G0 = f + 128
	return
f:
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 20225472 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if B != -1 {
		K = B
		goto h
	}
q:
	C = Fn2165(m, c)
	a = m.M
	if C != -1 {
		K = C
		goto h
	}
	j = 0
	g = Fn4125(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	if aA == D {
		goto r
	}
	Fn4105(m, g)
	a = m.M
	b = j
	goto c
h:
	aE = Fn1781(m, n, c, K, d+12)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = aF
	goto c
r:
	E = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if E != 20193232 {
		goto s
	}
	G = 17036955
	H = D
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	aD = Fn4103(m, H, G, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		b = j
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		b = j
		goto c
	}
	Fn2144(m, g)
	a = m.M
	b = j
	goto c
s:
	aB = Fn2627(m, E, 20193232)
	a = m.M
	if aB != 0 {
		goto u
	}
	F = 17036996
v:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	G = F
	H = aC
	goto t
u:
	F = 17036955
	goto v
k:
	ae = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if af == ae {
		ag = ae
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aT
w:
	if ag != 0 {
		goto b
	}
	base.MemoryCopy(m, f, int32(17605632), int32(128))
	ah = 100
	if uint32(l2) < uint32(ah) {
		goto x
	}
	u = ah
y:
	aU = Fn12685(m, f)
	a = m.M
	ai = f + aU
	if u == 0 {
		w = ai
		goto i
	}
	v = l1
	aj = u
	l = ai
z:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak == 0 {
		w = l
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ak)
	al = 1
	am = l + al
	an = aj + -1
	if an != 0 {
		v = v + al
		aj = an
		l = am
		goto z
	}
	w = am
i:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aV)
	ao = l0 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = p + 72
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, aW)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	Fn6399(m, p, 11, aZ, a3, f)
	a = m.M
	goto b
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if ab == 0 {
		goto b
	}
	aR = Fn862(m, ab, b)
	a = m.M
	i = aR
	goto p
m:
	O = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if O != 20154224 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ != 1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aK != 20154224 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aL != 1 {
		goto e
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aM = Fn780(m, e, Q+1)
	a = m.M
	if aM < P {
		k = P
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	R = 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+R))))
	*(*uint8)(unsafe.Add(a, uint32(aN+Q+R))) = uint8(aO)
	goto d
e:
	r = Fn1558(m, 2)
	a = m.M
	if r != 0 {
		goto B
	}
	aa = 0
	goto o
A:
	if O != 20187664 {
		goto e
	}
	S = 0
	aP = Fn1567(m, h, b)
	a = m.M
	if S <= aP {
		goto d
	}
	k = S
	goto g
B:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
C:
	U = r + 12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		X = V
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	X = aQ
D:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = b
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto d
	}
	Fn2144(m, t)
	a = m.M
	goto d
x:
	u = l2
	goto y
}
func Fn6418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, j, k, c, h, v, Q, R, i, S, T, w, U, V, d, l int32
	var W, X, n, x, y, Y, z, Z, A, B, aa, ab, ac, C, ad, ae int32
	var e, o, af, ag, p, D, q, E, r, s, F, ah, G, f, ai, aj int32
	var H, ak, al, g, t, am, an, u, I, J, K, ao, L, N, O, b int32
	if !(1 <= l3) {
		return 0
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l3
	k = P
l:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c != 126 {
		goto m
	}
	if j != 1 {
		goto n
	}
	return -2
a:
	return b
o:
	b = N
	goto a
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = ao + K
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	N = 0
	O = j + J
	if N < O {
		j = O
		k = L
		goto l
	}
	goto o
b:
	J = -2
	K = 2
	goto d
c:
	b = -4
	goto a
m:
	B = 1
	if base.I32_extend8_s(c) < 0 {
		b = B
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ab) < uint32(c) {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	C = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ac-C {
		e = C
		goto e
	}
q:
	ad = Fn2996(m, l4, 1, c)
	a = m.M
	if 0 <= ad {
		goto r
	}
	D = -1
s:
	if D < 0 {
		goto c
	}
	J = -1
	K = 1
	goto d
n:
	h = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+h))))
	switch v + -123 {
	case 0:
		goto t
	case 1:
		b = h
		goto a
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	if v != 10 {
		b = h
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q == 0 {
		goto b
	}
	b = h
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	goto b
u:
	z = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != z {
		b = z
		goto a
	}
	A = 0
	goto f
t:
	y = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y == 0 {
		A = y
		goto f
	}
	b = y
	goto a
v:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if R != 0 {
		b = h
		goto a
	}
	i = 126
	S = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(S) < uint32(i) {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	w = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < T-w {
		d = w
		goto g
	}
w:
	U = Fn2996(m, l4, 1, i)
	a = m.M
	if 0 <= U {
		goto x
	}
	x = -1
y:
	if x < 0 {
		goto c
	}
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	W = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch W + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l+d<<2))) = i
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = n + 1
	x = 0
	goto y
x:
	V = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	d = V
	goto g
A:
	*(*uint16)(unsafe.Add(a, uint32(l+d<<1))) = uint16(i)
	n = d
	goto h
z:
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(i)
	X = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = X
	goto h
p:
	if j != 1 {
		goto B
	}
	return -2
e:
	o = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	af = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch af + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = c
	p = e
i:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = p + 1
	D = 0
	goto s
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = ae
	goto e
D:
	*(*uint16)(unsafe.Add(a, uint32(o+e<<1))) = uint16(c)
	p = e
	goto i
C:
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	ag = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = ag
	goto i
B:
	q = c << 3
	E = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	if E == 0 {
		b = B
		goto a
	}
	r = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+r))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[155]))))
	if uint32(s) < uint32(F) {
		b = r
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[156]))))
	if uint32(ah) < uint32(s) {
		b = r
		goto a
	}
	G = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(E+(s-F)<<(uint(G)%32)))))
	if f == 65534 {
		b = G
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ai) < uint32(f) {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	H = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aj-H {
		g = H
		goto j
	}
E:
	ak = Fn2996(m, l4, 1, f)
	a = m.M
	if 0 <= ak {
		goto F
	}
	I = -1
G:
	if 0 <= I {
		goto b
	}
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	am = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch am + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+g<<2))) = f
	u = g
k:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = u + 1
	I = 0
	goto G
F:
	al = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = al
	goto j
I:
	*(*uint16)(unsafe.Add(a, uint32(t+g<<1))) = uint16(f)
	u = g
	goto k
H:
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(f)
	an = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = an
	goto k
}
func Fn6460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, D, d, E, o, e, p, f, q, F, r, G, g, s, h, t int32
	var H, u, I, v, i, w, j, x, J, y, k, K, L, l, z, n int32
	var A, N, B, C, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 33 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if D == 64 {
		b = 65340
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	E = *(*int32)(unsafe.Add(a, uint32(d+28)))
	o = c << 3
	e = E + o
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if uint32(f) < uint32(q) {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if uint32(F) < uint32(f) {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p+(f-q)<<1))))
	if r != 65534 {
		b = r
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(d+40)))
	g = G + o
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if uint32(h) < uint32(t) {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if uint32(H) < uint32(h) {
		goto d
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s+(h-t)<<1))))
	if u != 65534 {
		b = u
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(d+52)))
	v = c << 3
	i = I + v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if uint32(j) < uint32(x) {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if uint32(J) < uint32(j) {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w+(j-x)<<1))))
	if y == 65534 {
		goto b
	}
	return y | 131072
a:
	return b
b:
	k = 65535
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[157]))
	l = L + v
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == K {
		b = k
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if uint32(n) < uint32(A) {
		b = k
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if uint32(N) < uint32(n) {
		b = k
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(z+(n-A)<<2)))
	if B == 65534 {
		goto f
	}
	C = B
g:
	b = C
	goto a
f:
	C = 65535
	goto g
}
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var l, e, f, w, x, y, b, z, g, c, n, h, o, A, p, q int32
	var i, r, B, s, t, j, C, D, E, u, v, F, k, G, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= l {
		goto c
	}
	e = l7
	f = l
f:
	switch l2 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3+f<<2)))
	b = y
d:
	if 127 < uint32(b) {
		goto i
	}
	if 1 <= e {
		goto j
	}
	return -1
a:
	return d
c:
	d = 0
	goto a
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l3+f<<1))))
	b = x
	goto d
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3+f))))
	b = w
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = F + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	G = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = G + v
	if k < l5 {
		e = e + u
		f = k
		goto f
	}
	goto c
i:
	g = 1
	if 65535 < uint32(b) {
		d = g
		goto a
	}
	if 2 <= e {
		goto k
	}
	return -1
j:
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b)
	u = -1
	v = 1
	goto e
k:
	c = int32(uint32(b)>>8) << 3
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	if n == 0 {
		goto b
	}
	h = b & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))))
	if uint32(h) < uint32(o) {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))))
	if uint32(A) < uint32(h) {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n+(h-o)<<1))))
	if p != 65535 {
		j = p
		goto l
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	if q == 0 {
		d = g
		goto a
	}
	i = b & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))))
	if uint32(i) < uint32(r) {
		d = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))))
	if uint32(B) < uint32(i) {
		d = g
		goto a
	}
	s = 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(q+(i-r)<<(uint(s)%32)))))
	if t == 65535 {
		d = s
		goto a
	}
	j = t
l:
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	D = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(E+1))) = uint8(j)
	u = -2
	v = 2
	goto e
}
func Fn6558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, d, B, C, D, j, k, h, E, F, b, e, l, n, G, f int32
	var H, o, p, I, J, K, L, N, q, O, g, r, P, Q, R, S int32
	var T, s, U, V, t, W, u, v, i, w, x, y, z, c int32
	_, _ = L, S
	A = m.G0
	d = A - 16
	m.G0 = d
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if B == 0 {
		goto c
	}
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, D, 16805710)
	a = m.M
	c = C
a:
	m.G0 = d + 16
	return c
c:
	j = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		c = 20198636
		goto a
	}
	h = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn6519(m, E, l0+12, k, h, F, 3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	if b == 0 {
		c = h
		goto a
	}
	G = m.G0
	f = G - 16
	m.G0 = f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if H&2 != 0 {
		goto g
	}
	p = 16917258
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = Fn4103(m, K, p, f)
	a = m.M
	q = J
i:
	m.G0 = f + 16
	O = m.G0
	g = O - 16
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if P&8 != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = Fn4103(m, R, 16944285, g)
	a = m.M
	s = -1
k:
	m.G0 = g + 16
	if s < 1 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(q+20)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	t = 0
	W = Fn873(m, U, d+8, -2147483646, t)
	a = m.M
	if W != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		c = t
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	i = 0
	if v == i {
		z = i
		goto e
	}
	c = i
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(o+12)))
	q = N
	goto i
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if o != 0 {
		goto l
	}
	p = 16923433
	goto h
e:
	Fn2144(m, b)
	a = m.M
	c = z
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = 20198636
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = 20198636
	if x != 0 {
		c = y
		goto a
	}
	z = y
	goto e
j:
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	s = T
	goto k
}
func Fn6566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, h, e, t, u, v, b, w, x, y, i, z, j, A, B, C int32
	var d, f, k, D, E, F, l, G, H, I, n, J, o, p, c, K int32
	var L, q, N, r, g int32
	_, _ = z, C
	s = m.G0
	h = 16
	e = s - h
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&h != 0 {
		goto c
	}
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 20198636 {
		goto d
	}
	i = 16920033
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16959766
	z = Fn4103(m, w, 16847981, b)
	a = m.M
	m.G0 = b + 16
	g = 0
b:
	m.G0 = e + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = Fn4103(m, B, 16941538, e)
	a = m.M
	g = A
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	i = y
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if f == 0 {
		goto i
	}
	if d&64 != 0 {
		goto j
	}
	n = 28
k:
	o = l1 + n
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1114111 < uint32(p) {
		q = 0
		goto m
	}
	c = p
a:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[164]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<8|c&127<<1)+uint32(_consts[165]))))
	q = L
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q*9)+uint32(_consts[166]))))
	if N != 0 {
		goto n
	}
	r = 20150632
o:
	g = r
	goto b
h:
	if f == 0 {
		goto p
	}
	if d&64 != 0 {
		goto q
	}
	l = 28
r:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l))))
	c = G
	goto a
g:
	if f == 0 {
		goto s
	}
	if d&64 != 0 {
		goto t
	}
	k = 28
u:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	c = D
	goto a
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	c = F
	goto a
t:
	k = 20
	goto u
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	c = I
	goto a
q:
	l = 20
	goto r
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = J
	goto l
j:
	n = 20
	goto k
n:
	r = 20150616
	goto o
}
func Fn6581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, Y, b, Z, D, p, aa, E, ab, ac, q, ad, ae, af, ag, r int32
	var F, s, t, G, H, I, u, J, ah, K, v, w, L, ai, aj, ak int32
	var j, x, k, e, al, am, N, O, P, y, l, Q, n, R, an, z int32
	var ao, A, h, S, T, ap, U, aq, ar, as, at, B, f, au, c, av int32
	var aw, V, d, o, W, ax, X, ay, g, i int32
	_, _ = ag, ak
	C = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 52
	Z = m.G0
	D = 16
	p = Z - D
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 32
	aa = Fn4230(m, l1, C, C, 16873707, p+12, 1)
	a = m.M
	m.G0 = p + D
	if aa != 0 {
		goto i
	}
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if !(E < 257) {
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[32]))
		Fn4116(m, ac, 16900677)
		a = m.M
		i = ab
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = Fn6582(m, q, E, b+60)
	a = m.M
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		ae = 0
		af = *(*int32)(unsafe.Add(a, _consts[32]))
		ag = Fn4103(m, af, 17047208, b)
		a = m.M
		i = ae
		goto c
	}
	if l0 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 20198044 {
		goto d
	}
	F = 20198044
	s = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if s != 0 {
		goto j
	}
	t = r
k:
	if t != F {
		goto l
	}
	w = 1
f:
	if w != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(L+-983040) < 481 {
		goto m
	}
	if 460 < uint32(L+-983552) {
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	ak = Fn4103(m, aj, 17047208, b+16)
	a = m.M
	i = ai
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 460 < uint32(j+-983552) {
		goto n
	}
	x = j * 12
	k = x + 6909732
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	if -1 < e {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, am, 16908232)
	a = m.M
	f = al
a:
	i = f
	goto c
e:
	w = v
	goto f
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if I < 1 {
		v = H
		goto e
	}
	u = s + 16
	J = I
p:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == F {
		goto q
	}
	K = J + -1
	if K == 0 {
		v = H
		goto e
	}
	u = u + 4
	J = K
	goto p
r:
	v = 0
	goto e
l:
	G = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if G != 0 {
		t = G
		goto k
	}
	goto r
q:
	w = 1
	goto f
n:
	if 480 < uint32(j+-983040) {
		c = j
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[168])))
	c = au
s:
	if uint32(c) < 1114112 {
		goto t
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aw, 17038727)
	a = m.M
	g = av
b:
	i = g
	goto c
o:
	switch int32(1) {
	case 0:
		goto u
	case 1:
		goto v
	default:
	case 3:
		goto w
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, at, 16944782)
	a = m.M
	B = as
g:
	f = B
	goto a
w:
	ar = Fn3058(m, k, e)
	a = m.M
	f = ar
	goto a
v:
	aq = Fn3057(m, k, e)
	a = m.M
	f = aq
	goto a
u:
	switch e {
	case 0:
		B = 20275416
		goto g
	case 1:
		goto x
	default:
	}
	y = k + e
	l = k
y:
	Q = 127
	if uint32(y) <= uint32(l) {
		A = Q
		goto h
	}
	if l&3 == 0 {
		goto z
	}
	z = l
A:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -1 < ao {
		l = z + 1
		goto y
	}
B:
	A = 255
h:
	h = Fn3042(m, e, A)
	a = m.M
	if h != 0 {
		goto C
	}
	f = 0
	goto a
x:
	N = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[169]))))
	O = N & 255
	if N < 0 {
		goto D
	}
	P = O*24 + 20302276
E:
	f = P
	goto a
D:
	P = O<<5 + 20301252
	goto E
z:
	n = l
F:
	R = n + 4
	if uint32(y) < uint32(R) {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an&-2139062144 == 0 {
		n = R
		goto F
	}
	goto B
G:
	if n == y {
		A = Q
		goto h
	}
	z = n
	goto A
C:
	S = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if S&32 == 0 {
		goto H
	}
	if S&64 != 0 {
		goto I
	}
	T = 28
J:
	U = h + T
K:
	if e == 0 {
		B = h
		goto g
	}
	base.MemoryCopy(m, U, k, e)
	f = h
	goto a
H:
	ap = *(*int32)(unsafe.Add(a, uint32(h+28)))
	U = ap
	goto K
I:
	T = 20
	goto J
t:
	if 255 < uint32(c) {
		goto L
	}
	if uint32(c) < 128 {
		goto M
	}
	V = c<<5 + 20301252
N:
	g = V
	goto b
L:
	d = Fn3042(m, 1, c)
	a = m.M
	if d != 0 {
		goto O
	}
	g = 0
	goto b
M:
	V = c*24 + 20302276
	goto N
O:
	o = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if o&28 != 8 {
		goto P
	}
	if o&32 == 0 {
		goto Q
	}
	if o&64 != 0 {
		goto R
	}
	W = 28
S:
	*(*uint16)(unsafe.Add(a, uint32(d+W))) = uint16(c)
	g = d
	goto b
P:
	if o&32 == 0 {
		goto T
	}
	if o&64 != 0 {
		goto U
	}
	X = 28
V:
	*(*int32)(unsafe.Add(a, uint32(d+X))) = c
	g = d
	goto b
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(c)
	g = d
	goto b
R:
	W = 20
	goto S
T:
	ay = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	g = d
	goto b
U:
	X = 20
	goto V
}
func Fn6608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, ac, o, ad, z, A, p, q, B, ae, r, af, C, s, ag, e int32
	var D, h, i, ah, ai, E, c, F, G, H, aj, I, J, K, L, N int32
	var t, O, ak, P, al, b, am, g, an, Q, f, u, j, ao, R, ap int32
	var v, aq, S, d, ar, as, T, U, at, V, W, au, av, X, k, Y int32
	var Z, w, x, aw, y, aa, ab, l int32
	n = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ac < n {
		e = n
		goto f
	}
	o = l0 + 4
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = o + ad<<2
	if uint32(z) <= uint32(o) {
		e = 0
		goto f
	}
	A = 0
	p = A
	q = A
k:
	B = l1 + q*12
	ae = *(*int32)(unsafe.Add(a, uint32(B+4)))
	r = o
l:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if af == ae {
		goto m
	}
	C = r + 4
	if uint32(C) < uint32(z) {
		r = C
		goto l
	}
	s = p
n:
	ag = *(*int32)(unsafe.Add(a, uint32(B+20)))
	if -1 < ag {
		p = s
		q = q + 1
		goto k
	}
	e = s
f:
	if -1 < e {
		goto o
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	b = 0
g:
	if b == 0 {
		l = n
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 0 <= am {
		goto p
	}
	return b
m:
	s = p + 1
	goto n
a:
	return l
o:
	D = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	if i == D {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = ai + -1
	Fn2197(m, i)
	a = m.M
	c = i
r:
	if e != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
t:
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	t = c + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	O = c + -4
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | ak&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	P = J + 3824
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	b = c
	goto g
h:
	b = I
	goto g
q:
	E = Fn4220(m, 20187664)
	a = m.M
	if E == 0 {
		I = D
		goto h
	}
	c = E
	goto r
s:
	F = Fn2363(m, e, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = F
	if F != 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	aj = Fn4137(m)
	a = m.M
	I = aj
	goto h
p:
	g = l0 + 4
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(uint32(g) < uint32(g+an<<2)) {
		return b
	}
	Q = 0
	f = Q
	u = Q
u:
	j = l1 + u*12
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = g + ao<<2
	if uint32(R) <= uint32(g) {
		x = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	v = g
v:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if aq == ap {
		goto w
	}
	S = v + 4
	if uint32(R) <= uint32(S) {
		x = f
		goto b
	}
	v = S
	goto v
x:
	y = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		l = y
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		l = y
		goto a
	}
	Fn2144(m, b)
	a = m.M
	l = y
	goto a
y:
	return b
b:
	aw = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if -1 < aw {
		f = x
		u = u + 1
		goto u
	}
	goto y
w:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&2 != 0 {
		goto z
	}
	if d == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	Fn4147(m, 16960581, 480)
	a = m.M
	w = -1
j:
	if w < 0 {
		goto x
	}
	x = f + 1
	goto b
z:
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(f) < uint32(at) {
		goto A
	}
	if d == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, au, 16929323)
	a = m.M
	w = -1
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(b+12)))
	X = av + f<<2
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	if k == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	w = 0
	goto j
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, r, c, g, s, W, h, X, k, Y, t, u, l, v, w, Z int32
	var n, aa, x, ab, ac, ad, ae, o, af, y, d, z, p, A, B, ag int32
	var ah, C, D, b, E, ai, F, G, i, aj, H, I, J, K, L, ak int32
	var N, al, O, P, Q, am, an, ao, f, q, R, S, e, T, U, j int32
	_ = ae
	V = m.G0
	r = 16
	c = V - r
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = 20463968
	W = m.G0
	h = W - r
	m.G0 = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if X&2 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+448)))
	if k == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if Y == s {
		o = k
		goto d
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(g+172)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 2 {
		goto c
	}
	l = t + 20
	v = u + -1
i:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if Z&2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(w+448)))
	if n == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if aa == s {
		o = n
		goto d
	}
e:
	x = v + -1
	if x != 0 {
		l = l + 4
		v = x
		goto i
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4103(m, ad, 16923199, h)
	a = m.M
	o = ac
d:
	m.G0 = h + 16
	af = *(*int32)(unsafe.Add(a, uint32(o+12)))
	y = 4
	d = *(*int32)(unsafe.Add(a, uint32(af+y)))
	z = 0
	p = *(*int32)(unsafe.Add(a, uint32(d+84)))
	A = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if p&y == z {
		D = A
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+444)))
	ag = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(B+12)))
	C = ag + ah
	D = A + C<<2 + (C+3)&-4 + 4
j:
	b = Fn4221(m, D, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != z))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
k:
	Fn2197(m, b)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if ai&4 == 0 {
		goto f
	}
	Fn1893(m, b, d)
	a = m.M
f:
	if b != 0 {
		goto l
	}
	j = -1
a:
	m.G0 = c + 16
	return j
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	if l2 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	i = b + -8
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == 0 {
		goto n
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	if P != 0 {
		goto p
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	am = Fn873(m, 20285736, c, -2147483645, Q)
	a = m.M
	f = am
q:
	if f != 0 {
		goto r
	}
	e = -1
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		j = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		j = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	j = e
	goto a
n:
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	L = b + -4
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | ak&3
	N = H + 3824
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	an = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ao = Fn873(m, 20285736, c, -2147483646, an)
	a = m.M
	f = ao
	goto q
r:
	q = 0
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		e = q
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		e = q
		goto b
	}
	Fn2144(m, f)
	a = m.M
	e = q
	goto b
}
func Fn6734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, ac, f, ad, s, ae, t, u, k, v, w, af, x, ag, y int32
	var ah, ai, aj, ak, al, am, an, z, A, B, ao, d, C, g, h, ap int32
	var aq, D, b, E, F, G, ar, H, I, J, K, L, l, N, as, O int32
	var at, c, i, n, P, Q, R, S, T, U, au, V, o, av, W, X int32
	var j, Y, aw, p, Z, ax, aa, ab, ay, q int32
	_ = aj
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = 20463968
	ac = m.G0
	f = ac - 16
	m.G0 = f
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if ad&2 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if s == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if ae == r {
		goto b
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(e+172)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 2 {
		goto a
	}
	k = t + 20
	v = u + -1
j:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if af&2 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+448)))
	if x == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if ag == r {
		goto b
	}
c:
	y = v + -1
	if y != 0 {
		k = k + 4
		v = y
		goto j
	}
a:
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = Fn4103(m, ai, 16923199, f)
	a = m.M
b:
	m.G0 = f + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ak == 0 {
		al = 0
		am = *(*int32)(unsafe.Add(a, _consts[105]))
		Fn4116(m, am, 17016601)
		a = m.M
		return al
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = 0
	A = base.B2i32(an != z)
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if B == z {
		d = A
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B+8)))
	d = ao + A
k:
	if d == 0 {
		return 20198636
	}
	if -1 < d {
		goto l
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	c = 0
d:
	if c == 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != 0 {
		goto m
	}
	V = 0
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if av < 1 {
		goto e
	}
	W = 0
	X = W
	j = W
	Y = o
o:
	aw = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	p = *(*int32)(unsafe.Add(a, uint32(aw+j)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
p:
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(ax+V<<2+j))) = p
	aa = X + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if aa < ay {
		X = aa
		j = j + 4
		Y = ab
		goto o
	}
e:
	q = c
f:
	return q
l:
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	if h == C {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = aq + -1
	Fn2197(m, h)
	a = m.M
	b = h
r:
	if d != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
t:
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	N = b + -4
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | as&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	O = I + 3824
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	c = b
	goto d
g:
	c = H
	goto d
q:
	D = Fn4220(m, 20187664)
	a = m.M
	if D == 0 {
		H = C
		goto g
	}
	b = D
	goto r
s:
	E = Fn2363(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = E
	if E != 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	ar = Fn4137(m)
	a = m.M
	H = ar
	goto g
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
u:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
v:
	R = Fn2574(m, i, n)
	a = m.M
	if R != 0 {
		goto w
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		q = S
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		q = S
		goto f
	}
	Fn2144(m, c)
	a = m.M
	return 0
w:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(au))) = R
	V = 1
	goto n
}
func Fn6775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, o, K, c, i, L, p, q, f, N, b, r, O, s, t, u int32
	var v, P, j, Q, k, d, l, R, w, S, T, U, g, x, y, z int32
	var V, h, A, B, C, n, D, E, F, G, H, I, e int32
	J = 0
	o = 20198636
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	c = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[170])))
	i = c + 8
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	p = L + -1
	if p < J {
		e = o
		goto a
	}
	q = c + 12
	f = p
h:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	b = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
i:
	O = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = Fn2162(m, l1, O, 2)
	a = m.M
	if -1 < s {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = t
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		goto d
	}
	e = t
a:
	return e
d:
	Fn2144(m, b)
	a = m.M
	return 0
k:
	e = o
	goto a
j:
	if s != 1 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	j = P + -1
	if j < 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(j) < uint32(f) {
		goto l
	}
	k = f
m:
	d = k
	l = Q + k<<2
n:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R != b {
		goto o
	}
	w = d + 1
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&2 != 0 {
		goto p
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	h = -1
b:
	if -1 < h {
		n = d
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		e = A
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		e = A
		goto a
	}
	goto d
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if n < F {
		goto q
	}
	G = F
r:
	H = -1
	I = G + H
	if H < I {
		f = I
		goto h
	}
	goto k
c:
	n = f
	goto e
l:
	k = j
	goto m
o:
	if 0 < d {
		d = d + -1
		l = l + -4
		goto n
	}
	goto c
p:
	if c != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = Fn1569(m, c, 0, U)
	a = m.M
	if g != 0 {
		goto t
	}
	h = -1
	goto b
g:
	h = x
	goto b
s:
	V = Fn1574(m, c, d, w, 0)
	a = m.M
	h = V
	goto b
t:
	x = Fn1574(m, c, d, w, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
	h = x
	goto b
q:
	G = n
	goto r
}
func Fn6963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, d, p, q, I, J, f, g, r, K, L, N, e, O, P, Q int32
	var R, S, T, U, h, s, t, b, i, u, j, k, v, w, x, l int32
	var y, V, z, n, o, A, W, X, B, Y, Z, C, D, aa, ab, E int32
	var ac, ad, F, G, c int32
	_, _, _ = T, Z, ad
	H = m.G0
	d = H - 48
	m.G0 = d
	p = 20198636
	if l0 == p {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	q = d + 32
	I = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == I {
		goto h
	}
	if l1 != 0 {
		goto i
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if r == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if K == 0 {
		goto d
	}
	b = 0
b:
	m.G0 = f + 16
	if b != 20198636 {
		goto j
	}
	c = b
a:
	m.G0 = d + 48
	return c
j:
	if b != 0 {
		goto k
	}
	c = b
	goto a
i:
	e = Fn2166(m, l0, l1)
	a = m.M
	if e != 0 {
		goto l
	}
	b = 0
	goto b
d:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, g, N, 16920368)
	a = m.M
	b = L
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	O = Fn2184(m, e)
	a = m.M
	if O != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = Fn4108(m, g, S, 16927714, f)
	a = m.M
	h = R
n:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		b = h
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		b = h
		goto b
	}
	Fn2144(m, e)
	a = m.M
	b = h
	goto b
m:
	U = Fn868(m, g, e, 16985065, q)
	a = m.M
	h = U
	goto n
k:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if i == 20474960 {
		goto o
	}
	u = 20474960
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto p
	}
	k = i
q:
	if k != u {
		goto r
	}
	o = 1
e:
	if o == 0 {
		goto s
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if A != -1 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if W == 0 {
		goto u
	}
	c = b
	goto a
f:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	E = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = Fn4103(m, ac, 17044639, d+16)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = E
		goto a
	}
	goto f
c:
	o = n
	goto e
p:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if x < 1 {
		n = w
		goto c
	}
	l = j + 16
	y = x
v:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V == u {
		goto w
	}
	z = y + -1
	if z == 0 {
		n = w
		goto c
	}
	l = l + 4
	y = z
	goto v
x:
	n = 0
	goto c
r:
	v = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if v != 0 {
		k = v
		goto q
	}
	goto x
w:
	o = 1
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	B = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = Fn4103(m, Y, 16980265, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = B
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		goto f
	}
	c = B
	goto a
t:
	if uint32(A+-1) <= 4294967293 {
		goto g
	}
	c = b
	goto a
u:
	X = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if X < 1 {
		goto g
	}
	c = b
	goto a
}
func Fn6975(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, p, h, q, r, s, t, u, v, w, x, y, i, j, k int32
	var l, g, z, A, o, B, P, c, C, Q, R, D, E, F, S, d int32
	var G, T, U, H, I, V, e, J, W, X, K, Y, f, L, Z, aa int32
	var N, n int32
	O = m.G0
	b = O - 96
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = 60
	q = base.I32_div_s(p, h)
	r = -60
	s = q*r + p
	t = 31
	u = s >> (uint(t) % 32)
	v = u + q
	w = base.I32_div_s(v, h)
	x = w*r + v
	y = x >> (uint(t) % 32)
	i = y&h + x
	j = u&h + s
	k = y + w
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 0 {
		if l == 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			Y = m.G0
			f = Y - 48
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
			L = f + 12
			Fn2994(m, L)
			a = m.M
			Z = Fn3065(m, L, 16956561, b)
			a = m.M
			if -1 < Z {
				aa = Fn3011(m, f+12)
				a = m.M
				N = aa
			} else {
				Fn2998(m, f+12)
				a = m.M
				N = 0
			}
			m.G0 = f + 48
			n = N
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
			I = b + 16
			V = m.G0
			e = V - 48
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
			J = e + 12
			Fn2994(m, J)
			a = m.M
			W = Fn3065(m, J, 16956309, I)
			a = m.M
			if -1 < W {
				X = Fn3011(m, e+12)
				a = m.M
				K = X
			} else {
				Fn2998(m, e+12)
				a = m.M
				K = 0
			}
			m.G0 = e + 48
			n = K
		}
	} else {
		z = 17063712
		if g == -1 {
			A = z
		} else {
			A = 16859381
		}
		if g == 1 {
			o = z
		} else {
			o = A
		}
		if l == 0 {
			E = 48
			*(*int32)(unsafe.Add(a, uint32(b+E))) = j
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
			F = b + 32
			S = m.G0
			d = S - E
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
			G = d + 12
			Fn2994(m, G)
			a = m.M
			T = Fn3065(m, G, 16956551, F)
			a = m.M
			if -1 < T {
				U = Fn3011(m, d+12)
				a = m.M
				H = U
			} else {
				Fn2998(m, d+12)
				a = m.M
				H = 0
			}
			m.G0 = d + 48
			n = H
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+84))) = l
			*(*int32)(unsafe.Add(a, uint32(b+80))) = j
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
			B = b + 64
			P = m.G0
			c = P - 48
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
			C = c + 12
			Fn2994(m, C)
			a = m.M
			Q = Fn3065(m, C, 16956299, B)
			a = m.M
			if -1 < Q {
				R = Fn3011(m, c+12)
				a = m.M
				D = R
			} else {
				Fn2998(m, c+12)
				a = m.M
				D = 0
			}
			m.G0 = c + 48
			n = D
		}
	}
	m.G0 = b + 96
	return n
}
func Fn7091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, t, aN, aO, J, K, L, N, aP, b, O, P, aQ, z, aR, A int32
	var Q, R, aS, aT, S, T, B, U, V, W, X, Y, j, aU, Z, aa int32
	var C, k, D, ab, aV, l, ac, ad, aW, u, h, aX, aY, ae, af, n int32
	var ag, ah, ai, E, aZ, F, aj, ak, al, am, an, g, ao, ap, a0, a1 int32
	var o, aq, ar, a2, a3, a4, a5, as, a6, p, at, a7, a8, q, au, a9 int32
	var ba, r, G, av, bb, bc, bd, be, bf, bg, bh, v, H, bi, bj, w int32
	var bk, aw, s, ax, d int32
	var ay, c, az, aA, aB, aC, e, x, aD, aE, aF, aG, aH, aI, i, y int64
	var I, aJ, aK, aL, f int64
	_, _ = a8, bd
	aM = m.G0
	t = aM - 16
	m.G0 = t
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aN == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aO == 20198636 {
		goto h
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	if K != 0 {
		goto p
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = t + 16
	return d
h:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	o = a0<<8 | a1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	ar = 16
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ar))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	a6 = m.G0
	p = a6 - ar
	m.G0 = p
	at = -10000
	if uint32(at) < uint32(o+at) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = Fn4103(m, a7, 16956848, p)
	a = m.M
	c = -1
r:
	az = -1
	aA = Fn7103(m, c)
	a = m.M
	if aA == az {
		f = az
		goto b
	}
	aB = -1
	aC = aA - c
	e = c - aC
	x = Fn7103(m, e)
	a = m.M
	if x == aB {
		f = aB
		goto b
	}
	if x != c {
		goto s
	}
	if as != 0 {
		goto t
	}
	aD = -86400
u:
	aE = e + aD
	aF = Fn7103(m, aE)
	a = m.M
	if aF == -1 {
		f = -1
		goto b
	}
	aG = aF - aE
	if aC != aG {
		aH = aG
		goto i
	}
	f = e
b:
	m.G0 = p + 16
	if f != -1 {
		goto v
	}
	d = 0
	goto a
p:
	L = t + 12
	N = 0
	aP = m.G0
	b = aP - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	O = Fn4775(m, K)
	a = m.M
	if O == N {
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aQ = Fn1799(m, O, 20285524, b+8)
	a = m.M
	if aQ < P {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto c
	}
	if z == 20198636 {
		goto c
	}
	aR = Fn3366(m, z, b+12)
	a = m.M
	if -1 < aR {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, A)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	X = -1
x:
	m.G0 = b + 16
	if X < 0 {
		d = J
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Y != 0 {
		k = Y
		goto y
	}
	j = Fn3052(m, 16920845)
	a = m.M
	if j != 0 {
		goto z
	}
	C = 0
A:
	if C == 0 {
		d = J
		goto a
	}
	k = C
y:
	D = 0
	ab = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ab == D {
		d = D
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	l = Fn7070(m, l0, aV)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	if l == 0 {
		d = D
		goto a
	}
	aW = m.G0
	u = aW - 16
	m.G0 = u
	h = Fn6983(m, l)
	a = m.M
	if h != 0 {
		goto B
	}
	g = 0
d:
	m.G0 = u + 16
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		d = g
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		d = g
		goto a
	}
	Fn2144(m, l)
	a = m.M
	d = g
	goto a
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(L))) = W
	X = base.B2i32(W != 0)
	goto x
w:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aS != 20198636 {
		goto g
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	S = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = T
	if T != 0 {
		goto g
	}
	Fn2144(m, 20198636)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	if V != 0 {
		goto c
	}
	Fn2144(m, B)
	a = m.M
	goto c
z:
	aU = Fn4396(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
k:
	C = aU
	goto A
B:
	aX = Fn4784(m)
	a = m.M
	aY = Fn6978(m, aX, u+12)
	a = m.M
	if aY < 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ae != 0 {
		n = ae
		goto C
	}
	af = Fn4395(m, 16920845)
	a = m.M
	if af == 0 {
		goto l
	}
	n = af
C:
	ag = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ag != 0 {
		goto D
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah <= 1073741823 {
		goto E
	}
	g = 0
	goto d
m:
	Fn2144(m, h)
	a = m.M
	g = an
	goto d
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	F = Fn535(m, h, aZ)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto n
	}
	Fn2144(m, n)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		g = F
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		g = F
		goto d
	}
	an = F
	goto m
E:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	E = 0
	if ai == E {
		an = E
		goto m
	}
	g = E
	goto d
v:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	bh = 0
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	H = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	if H == bh {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151]))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153]))) = bj + -1
	s = H
o:
	Fn2197(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = base.F64_add(base.F64_div(base.F64_convert_i32_u(be<<8|bf<<16|bg), float64(1e+06)), base.F64_convert_i64_s(f+-62135683200))
	ax = s
G:
	d = ax
	goto a
q:
	q = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[171])))
	if uint32(aq) < 3 {
		r = q
		goto f
	}
	if o&3 != 0 {
		r = q
		goto f
	}
	au = o & 65535
	a9 = base.I32_rem_u_s(au, int32(100))
	if a9 == 0 {
		goto H
	}
	r = q + 1
f:
	G = o + -1
	av = G & 65535
	bb = base.I32_div_u_s(av, int32(100))
	bc = base.I32_div_u_s(av, int32(400))
	ay = 60
	c = ((base.I64_extend_i32_s(a2+G*365+int32(uint32(G)>>2)-bb+bc+r)*24+base.I64_extend_i32_u(a3))*ay+base.I64_extend_i32_u(a4))*ay + base.I64_extend_i32_u(a5)
	goto r
H:
	ba = base.I32_rem_u_s(au, int32(400))
	if ba != 0 {
		r = q
		goto f
	}
	r = q + 1
	goto f
i:
	aI = -1
	i = c - aH
	y = Fn7103(m, i)
	a = m.M
	if y == aI {
		f = aI
		goto b
	}
	bd = base.B2i32(y == c)
	if y == c {
		goto I
	}
	I = e
J:
	if x == c {
		f = I
		goto b
	}
	if y == c {
		f = I
		goto b
	}
	if e < i {
		goto K
	}
	aJ = i
L:
	if i < e {
		goto M
	}
	aK = i
N:
	if as != 0 {
		goto O
	}
	aL = aK
P:
	f = aL
	goto b
s:
	aH = x - e
	goto i
t:
	aD = 86400
	goto u
I:
	I = i
	goto J
K:
	aJ = e
	goto L
M:
	aK = e
	goto N
O:
	aL = aJ
	goto P
F:
	w = Fn2372(m, 16)
	a = m.M
	if w == 0 {
		bk = Fn4137(m)
		a = m.M
		ax = bk
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20182860
	aw = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < aw {
		s = w
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = aw + 1
	s = w
	goto o
}
func Fn7093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, p, q, x, y, z, V, f, A, b, B, W, C, X, Y, D int32
	var Z, aa, E, F, ab, ac, G, ad, ae, H, I, c, J, K, r, L int32
	var s, N, O, af, d, i, ag, ah, h, ai, aj, ak, t, j, P, al int32
	var e, k, g, am, Q, an, ao, n, u, ap, aq, ar, as, R, at, au int32
	var l, v, S, T, o, w int32
	_, _, _ = aa, ae, am
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if U == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p != 20198636 {
		goto n
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
		d = l0
		i = q
		goto b
	}
	x = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	d = l0
	i = x
b:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	h = ag<<8 | ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+19))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if 1073741823 < i {
		goto f
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	al = m.G0
	e = al - 48
	m.G0 = e
	k = Fn4415(m, 16921109, 16920985)
	a = m.M
	if k != 0 {
		goto o
	}
	o = 0
d:
	m.G0 = e + 48
	w = o
g:
	return w
n:
	y = 0
	z = 16796775
	V = m.G0
	f = V - 48
	m.G0 = f
	A = 20198636
	if p == A {
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l0
	b = Fn869(m, p, z, 16985065, f+32)
	a = m.M
	if b != 20198636 {
		goto p
	}
	c = b
a:
	m.G0 = f + 48
	if c == 0 {
		w = y
		goto g
	}
	if c != 20198636 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = K
	if K != 0 {
		goto h
	}
	Fn2144(m, 20198636)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		d = l0
		i = r
		goto b
	}
	L = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	d = l0
	i = L
	goto b
p:
	if b == 0 {
		c = b
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if B == 20474960 {
		goto r
	}
	W = Fn2627(m, B, 20474960)
	a = m.M
	if W == 0 {
		goto s
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if C != -1 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if X == 0 {
		goto u
	}
	c = b
	goto a
i:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	G = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4103(m, ad, 17044639, f+16)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		c = G
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		c = G
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	D = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = Fn4103(m, Z, 16980265, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = D
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		goto i
	}
	c = D
	goto a
t:
	if uint32(C+-1) <= 4294967293 {
		goto j
	}
	c = b
	goto a
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if Y < 1 {
		goto j
	}
	c = b
	goto a
q:
	s = Fn6965(m, l0, c, -1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	if s == 0 {
		w = y
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	d = s
	i = af
	goto b
o:
	g = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[171])))
	am = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		n = g
		goto e
	}
	if h&3 != 0 {
		goto l
	}
	Q = h & 65535
	an = base.I32_rem_u_s(Q, int32(100))
	if an == 0 {
		goto v
	}
	n = g + 1
e:
	u = h + -1
	ap = base.I32_div_s(u, int32(4))
	aq = base.I32_div_s(u, int32(-100))
	ar = base.I32_div_s(u, int32(400))
	as = base.I32_rem_s(h*365+ap+aq+ar+t+n+-359, int32(7))
	if uint32(j) < 3 {
		l = g
		goto c
	}
	if h&3 != 0 {
		l = g
		goto c
	}
	R = h & 65535
	at = base.I32_rem_u_s(R, int32(100))
	if at == 0 {
		goto w
	}
	l = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = as
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ai
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l + t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	v = Fn867(m, k, 17038944, e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		o = v
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		o = v
		goto d
	}
	Fn2144(m, k)
	a = m.M
	o = v
	goto d
l:
	n = g
	goto e
v:
	ao = base.I32_rem_u_s(Q, int32(400))
	if ao != 0 {
		goto l
	}
	n = g + 1
	goto e
w:
	au = base.I32_rem_u_s(R, int32(400))
	if au != 0 {
		l = g
		goto c
	}
	l = g + 1
	goto c
}
func Fn7192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, q, d, N, j, r, s, k, x, t, u, l, f, c, O, P int32
	var Q, n, R, y, z, A, B, S, v, w, C, T, o, D, E, U int32
	var F, g, G, V, H, W, I, X, e, h, Y, Z, i, p, J, K int32
	var b int32
	_ = Z
	L = m.G0
	q = L - 16
	m.G0 = q
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	r = l1 + 16
	s = N + d
d:
	k = 0
	x = Fn4244(m, r, d, l2, k, 20481416, k, 2, k, k, q+8)
	a = m.M
	if x != 0 {
		t = x
		u = s
		goto e
	}
	b = -1
a:
	m.G0 = q + 16
	return b
e:
	l = -1
	if u != 0 {
		goto i
	}
	e = 0
	h = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = h
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y < 1 {
		goto j
	}
	Z = Fn7187(m, l0)
	a = m.M
j:
	i = 0
	if e == i {
		b = i
		goto a
	}
	p = Fn7193(m, l0, e)
	a = m.M
	if p != 0 {
		goto k
	}
	b = -1
	goto a
h:
	j = l1 + 16
	if j == 0 {
		r = j
		s = d
		goto d
	}
	if 3 <= uint32(d) {
		r = j
		s = d
		goto d
	}
	t = j
	u = d
	goto e
i:
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 1 {
		goto l
	}
	if f != 0 {
		e = f
		h = l
		goto b
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if c == 0 {
		e = f
		h = l
		goto b
	}
	if c == 20198636 {
		e = f
		h = l
		goto b
	}
	if c != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
	a = m.M
f:
	F = -1
n:
	g = F
g:
	if g != -1 {
		goto o
	}
	G = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if H == G {
		I = G
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = W
p:
	if I != 0 {
		b = -1
		goto a
	}
q:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, X, 16908470)
	a = m.M
	b = -1
	goto a
o:
	if -1 < g {
		e = f
		h = g
		goto b
	}
	goto q
m:
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, Q, 16951298)
		a = m.M
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(n)) {
		R = *(*int32)(unsafe.Add(a, uint32(c+12)))
		g = R * (1 - n&3)
		goto g
	}
	y = 3
	z = int32(uint32(n) >> (uint(y) % 32))
	A = n & y
	B = z<<2 + c
	S = *(*int32)(unsafe.Add(a, uint32(B+8)))
	v = S
	w = B + 4
	C = z + -1
r:
	if 3 < uint32(v) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	o = T | v<<30
	D = C + -1
	if 0 < D {
		v = o
		w = w + -4
		C = D
		goto r
	}
	if o < 0 {
		goto s
	}
	g = o * (1 - A)
	goto g
c:
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, U, 16803312)
	a = m.M
	goto f
s:
	if uint32(A) < 2 {
		goto c
	}
	E = -2147483648
	if o == E {
		F = E
		goto n
	}
	goto c
k:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		b = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	if K != 0 {
		b = i
		goto a
	}
	Fn2144(m, p)
	a = m.M
	b = i
	goto a
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, Z, aa, q, r, ab, ac, s, t, u, v, w, x, ad, e, i int32
	var ae, y, j, c, k, z, A, f, B, l, d, C, n, D, E, F int32
	var G, H, I, J, K, o, L, N, O, b, af, ag, ah, ai, aj, ak int32
	var al, P, Q, R, S, T, U, g, V, p, W, X, Y int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(l1) < uint32(h) {
		if l2 != 0 {
			B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			l = B + l1
			d = int32(uint32(l) >> 6)
			C = 1
			if (h+C)>>(uint(C)%32) < l1 {
				R = l0 + 16
				S = int32(uint32(h+B+-1)>>6) - d + 1
				for {
					T = *(*int32)(unsafe.Add(a, uint32(R)))
					U = S + -1
					if 0 < U {
						R = T
						S = U
						continue
					}
					break
					break
				}
				g = T
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				if d == 0 {
					g = n
				} else {
					D = d & 7
					if D == 0 {
						o = n
						L = d
					} else {
						E = n
						F = D
						G = d
						for {
							H = -1
							I = G + H
							J = *(*int32)(unsafe.Add(a, uint32(E+260)))
							K = F + H
							if K != 0 {
								E = J
								F = K
								G = I
								continue
							}
							break
							break
						}
						o = J
						L = I
					}
					if uint32(l) < 512 {
						g = o
					} else {
						N = o
						O = L + 8
						for {
							b = 260
							af = *(*int32)(unsafe.Add(a, uint32(N+b)))
							ag = *(*int32)(unsafe.Add(a, uint32(af+b)))
							ah = *(*int32)(unsafe.Add(a, uint32(ag+b)))
							ai = *(*int32)(unsafe.Add(a, uint32(ah+b)))
							aj = *(*int32)(unsafe.Add(a, uint32(ai+b)))
							ak = *(*int32)(unsafe.Add(a, uint32(aj+b)))
							al = *(*int32)(unsafe.Add(a, uint32(ak+b)))
							P = *(*int32)(unsafe.Add(a, uint32(al+b)))
							Q = O + -8
							if 8 < Q {
								N = P
								O = Q
								continue
							}
							break
							break
						}
						g = P
					}
				}
			}
			V = g + l&63<<2 + 4
			p = *(*int32)(unsafe.Add(a, uint32(V)))
			W = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < W {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = W + 1
			}
			*(*int32)(unsafe.Add(a, uint32(V))) = l2
			X = *(*int32)(unsafe.Add(a, uint32(p)))
			if 1073741823 < X {
			} else {
				Y = X + -1
				*(*int32)(unsafe.Add(a, uint32(p))) = Y
				if Y != 0 {
				} else {
					Fn2144(m, p)
					a = m.M
				}
			}
			return 0
		}
		aa = Fn7221(m, l0, 0-l1)
		a = m.M
		if aa != 0 {
			f = -1
		} else {
			q = l0 + 8
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			if r != 0 {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(q))) = s
				t = l0 + 20
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				v = 1
				w = u + v
				*(*int32)(unsafe.Add(a, uint32(t))) = w
				x = l0 + 28
				ad = *(*int32)(unsafe.Add(a, uint32(x)))
				*(*int32)(unsafe.Add(a, uint32(x))) = ad + v
				e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				i = *(*int32)(unsafe.Add(a, uint32(e+u<<2+4)))
				if w != 64 {
					c = i
				} else {
					if s == 0 {
						*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
						c = i
					} else {
						ae = *(*int32)(unsafe.Add(a, uint32(e+260)))
						y = l0 + 36
						j = *(*int32)(unsafe.Add(a, uint32(y)))
						if 15 < j {
							Fn2365(m, e)
							a = m.M
						} else {
							*(*int32)(unsafe.Add(a, uint32(y))) = j + 1
							*(*int32)(unsafe.Add(a, uint32(l0+j<<2+40))) = e
						}
						*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
						*(*int32)(unsafe.Add(a, uint32(l0+12))) = ae
						c = i
					}
				}
			} else {
				ab = 0
				ac = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4116(m, ac, 16909296)
				a = m.M
				c = ab
			}
			k = Fn7221(m, l0, l1)
			a = m.M
			z = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < z {
				f = k
			} else {
				A = z + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = A
				if A != 0 {
					f = k
				} else {
					Fn2144(m, c)
					a = m.M
					f = k
				}
			}
		}
		return f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, Z, 16929475)
	a = m.M
	return -1
}
func Fn7218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, R, S, T, f, e, i, s, t, u, v, g, d, k int32
	var w, x, y, h, b, U, V, W, X, z, Y, A, B, C, Z, D int32
	var aa, E, l, ab, ac, F, ad, G, ae, H, af, I, j, J, K, L int32
	var N, O, n, P, Q, o, c int32
	if l0 != l1 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if r == p {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if R != 0 {
		g = p
		goto b
	}
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, q, T, 16920368)
	a = m.M
	d = S
e:
	if d != 0 {
		goto j
	}
	return 0
a:
	return c
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = 0
	b = Fn571(m, l1)
	a = m.M
	if b == h {
		c = h
		goto a
	}
	if y != 0 {
		goto k
	}
	U = Fn7207(m, b)
	a = m.M
	return U
j:
	k = Fn7218(m, l0, d)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		c = k
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		c = k
		goto a
	}
	Fn2144(m, d)
	a = m.M
	return k
b:
	d = g
	goto e
h:
	f = 0
	e = Fn1558(m, f)
	a = m.M
	if e == f {
		g = f
		goto b
	}
	i = Fn1575(m, e, l1)
	a = m.M
	if i != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		g = f
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		g = f
		goto b
	}
	Fn2144(m, e)
	a = m.M
	d = 0
	goto e
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	g = e
	goto b
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 266287972415
m:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+112)))
n:
	z = m.T0[X].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if z == 0 {
		goto o
	}
	Y = Fn7212(m, l0, z, y)
	a = m.M
	if Y != -1 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = h
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		o = h
		goto d
	}
	c = h
	goto a
d:
	Fn2144(m, b)
	a = m.M
	c = o
	goto a
o:
	C = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if D == C {
		E = C
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = aa
p:
	if E == 0 {
		goto c
	}
	l = 0
	ab = *(*int32)(unsafe.Add(a, _consts[135]))
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if F == l {
		G = l
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ad
q:
	ae = Fn4118(m, G, ab)
	a = m.M
	if ae == 0 {
		goto r
	}
	H = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	I = af + 88
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if j == H {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(L <= 1073741823) {
		return 20198636
	}
	P = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = 20198636
	if P != 0 {
		c = Q
		goto a
	}
	o = Q
	goto d
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		c = l
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	n = 0
	if O == n {
		o = n
		goto d
	}
	c = n
	goto a
}
func Fn7312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, d, e, q, r, l, J, g, s, t, K, L, N, u, O, P int32
	var Q, R, S, h, T, f, U, V, W, X, Y, Z, aa, ab, ac, b int32
	var n, ad, ae, v, w, af, x, y, ag, ah, o, z, ai, aj, ak, A int32
	var p, B, al, i, C, D, j, am, an, E, ao, F, k, G, H, ap int32
	var c int32
	_, _ = S, ak
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	if l2 == 0 {
		goto e
	}
	if 1 < uint32(l3) {
		goto e
	}
	if l4 == 0 {
		r = l2
		goto l
	}
e:
	e = 0
	q = Fn4244(m, l2, l3, e, l4, 20483876, e, 1, e, e, d+12)
	a = m.M
	if q == e {
		c = e
		goto a
	}
	r = q
l:
	if l3 < 1 {
		f = -1
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	J = m.G0
	g = J - 16
	m.G0 = g
	if l == 20198636 {
		h = 1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if t == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if K == 0 {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	u = Fn505(m, l, N)
	a = m.M
	if u != -1 {
		goto m
	}
	O = Fn4117(m)
	a = m.M
	if O != 0 {
		h = L
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = u
	h = 1
b:
	m.G0 = g + 16
	if h != 0 {
		goto n
	}
	c = 0
a:
	m.G0 = d + 16
	return c
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < U {
		goto o
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, W, 16925711)
	a = m.M
	c = V
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = T
	goto f
g:
	P = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = Fn4103(m, R, 17044222, g)
	a = m.M
	h = Q
	goto b
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if X&2 == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
		aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
		*(*int32)(unsafe.Add(a, uint32(d))) = 16905094
		ab = Fn4103(m, aa, 16858519, d)
		a = m.M
		c = ab
		goto a
	}
	if !(-1 < f) {
		ac = Fn7313(m, l0, l1)
		a = m.M
		c = ac
		goto a
	}
	b = Fn743(m, f, 0)
	a = m.M
	if b == 0 {
		c = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if n == 0 {
		v = b
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if ad == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n+20)))
	w = ae
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = 2147483647
	if uint32(f) < uint32(x) {
		goto r
	}
	y = x
i:
	ag = Fn4272(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = ah
	o = Fn12333(m, af, w, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn4273(m, ag)
	a = m.M
	if -1 < o {
		goto j
	}
	if z != 27 {
		goto j
	}
	ai = Fn6923(m)
	a = m.M
	if ai == 0 {
		goto i
	}
	A = 27
s:
	*(*int32)(unsafe.Add(a, _consts[137])) = A
	p = -1
t:
	if p != -1 {
		goto u
	}
	B = 0
	al = *(*int32)(unsafe.Add(a, _consts[137]))
	if b == B {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if i == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	if am != 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))) = b
w:
	if al != 6 {
		c = B
		goto a
	}
	E = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ao + 88
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if k == E {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	c = 20198636
	goto a
h:
	w = v
	goto q
p:
	v = n + 16
	goto h
u:
	ap = Fn744(m, b, p)
	a = m.M
	c = ap
	goto a
r:
	y = f
	goto i
j:
	if -1 < o {
		p = o
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, _consts[174]))
	ak = Fn4141(m, aj)
	a = m.M
	A = z
	goto s
k:
	goto w
v:
	Fn2365(m, b)
	a = m.M
	goto k
}
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, P, b, k, u, v, q, Q, R, w, S, d, T, U, V, x int32
	var W, y, X, Y, Z, aa, ab, ac, ad, ae, z, A, B, af, ag, r int32
	var C, ah, ai, aj, D, c, ak, al, E, am, F, l, G, H, an, n int32
	var o, ao, ap, g, aq, I, p, J, K, f, ar, L, N, s, t, O int32
	var h, e, as int32
	var i int64
	_, _, _, _ = W, aj, aq, ar
	j = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	if l2 == j {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		q = l2
		goto g
	}
d:
	k = 0
	u = 1
	v = Fn4244(m, l2, l3, k, l4, 20483920, u, u, k, k, b+60)
	a = m.M
	if v == k {
		e = j
		goto a
	}
	q = v
g:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = Fn516(m, Q, b+16, 1)
	a = m.M
	if -1 < R {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	S = m.G0
	d = S - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if w != 20198636 {
		goto i
	}
	x = 16920033
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16800617
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16875505
	W = Fn4103(m, T, 16847981, d)
	a = m.M
	m.G0 = d + 16
	e = j
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as == 0 {
		goto k
	}
	Fn515(m, b+16)
	a = m.M
k:
	m.G0 = b + 64
	return e
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < y {
		goto l
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, Y, 16925711)
	a = m.M
	e = X
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(w+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	x = V
	goto j
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if Z&2 == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa+12)))
		ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16905094
		ad = Fn4103(m, ac, 16858519, b)
		a = m.M
		e = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto m
	}
	B = A
e:
	af = Fn4272(m)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = ag
	r = Fn12333(m, y, ae, B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn4273(m, af)
	a = m.M
	if -1 < r {
		goto f
	}
	if C != 27 {
		goto f
	}
	ah = Fn6923(m)
	a = m.M
	if ah == 0 {
		goto e
	}
	D = 27
n:
	*(*int32)(unsafe.Add(a, _consts[137])) = D
	c = -1
o:
	if c != -1 {
		goto p
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[137]))
	if al != 6 {
		e = ak
		goto a
	}
	E = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	F = am + 88
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if l == E {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	e = 20198636
	goto a
p:
	if 1029 < uint32(c+5) {
		goto q
	}
	h = c<<4 + 20252432
b:
	e = h
	goto a
m:
	B = z
	goto e
f:
	if -1 < r {
		c = r
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, _consts[174]))
	aj = Fn4141(m, ai)
	a = m.M
	D = C
	goto n
q:
	if 2147483646 < uint32(c+1073741823) {
		goto r
	}
	an = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if o == an {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = ap + -1
	Fn2197(m, o)
	a = m.M
	p = o
t:
	J = c >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = c ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(p+K))) = int32(uint32(c)>>30)&2 | K
	h = p
	goto b
r:
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto u
	}
	ar = Fn4137(m)
	a = m.M
	h = 0
	goto b
s:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		aq = Fn4137(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = I + 1
v:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto t
u:
	L = c >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = N + 1
w:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(c)>>30)&2 | 16
	s = f + 12
	t = c ^ L - L
x:
	*(*int32)(unsafe.Add(a, uint32(s))) = t & 1073741823
	O = int32(uint32(t) >> 30)
	if O != 0 {
		s = s + 4
		t = O
		goto x
	}
	h = f
	goto b
}
func Fn7380(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, I, J, p, K, q, f, r, L, g, N, h, O, s, t int32
	var i, u, v, P, j, Q, w, R, S, T, U, k, x, y, V, W int32
	var l, d, z, X, Y, n, Z, aa, A, B, C, e, ab, o, D, E int32
	var F, G, b int32
	_, _ = U, aa
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < I {
		goto h
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if K == J {
		goto i
	}
	Fn4116(m, p, 16954067)
	a = m.M
	b = 0
a:
	m.G0 = c + 16
	return b
h:
	q = l0 + 4
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 20482280
	L = m.G0
	g = L - 16
	m.G0 = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if N&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+448)))
	if h == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if O == r {
		k = h
		goto c
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(f+172)))
	t = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if t < 2 {
		goto b
	}
	i = s + 20
	u = t + -1
k:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v+85))))
	if P&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(v+448)))
	if j == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if Q == r {
		k = j
		goto c
	}
d:
	w = u + -1
	if w != 0 {
		i = i + 4
		u = w
		goto k
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4103(m, T, 16923199, g)
	a = m.M
	k = S
c:
	m.G0 = g + 16
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	V = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if x == V {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if x == W {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	l = 0
	d = Fn873(m, 20297572, c+12, -2147483647, l)
	a = m.M
	if d == l {
		b = l
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if X&8 != 0 {
		e = d
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	n = 0
	Z = *(*int32)(unsafe.Add(a, _consts[174]))
	aa = Fn4103(m, Z, 17043516, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		b = n
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		F = n
		G = d
		goto g
	}
	b = n
	goto a
i:
	Fn4116(m, p, 16801249)
	a = m.M
	b = 0
	goto a
g:
	Fn2144(m, G)
	a = m.M
	b = F
	goto a
f:
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ab == 0 {
		goto l
	}
	b = e
	goto a
e:
	C = Fn7381(m, l0, -1)
	a = m.M
	if C != 0 {
		e = C
		goto f
	}
	b = 0
	goto a
l:
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		b = o
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		b = o
		goto a
	}
	F = o
	G = e
	goto g
}
func Fn7513(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, B, n, g, b, h, C, D, o, p, d, c, i, E, q, r int32
	var e, s, F, j, G, H, I, t, u, v, k, w, J, x, y, z int32
	var A, f int32
	_ = H
	l = l0 + 24
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B == 1 {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	n = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	b = Fn3011(m, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	if C != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176]))) = g
g:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	p = -1
	if b == o {
		f = p
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = d + 1
	if c < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(i)>>1)) <= uint32(c) {
		goto h
	}
	e = d + 2
c:
	if 1073741823 < uint32(e) {
		goto b
	}
	s = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	j = Fn2364(m, F, e<<2)
	a = m.M
	if j != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn1132(m, G)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		f = p
		goto a
	}
	u = -1
	v = t + u
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		f = u
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return -1
a:
	return f
f:
	Fn2365(m, g)
	a = m.M
	goto g
d:
	w = 0
	if k == w {
		goto k
	}
	if -1 < d {
		goto l
	}
k:
	Fn4147(m, 16960939, 2558)
	a = m.M
	x = 0
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	if x != 0 {
		goto n
	}
	A = -1
o:
	f = A
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e
	k = j
	goto d
b:
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, I, 16929141)
	a = m.M
	goto j
h:
	if !(uint32(i) <= uint32(c)) {
		E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		k = E
		goto d
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(i), float64(1.125)), base.F64_convert_i32_u(c)) != 0 {
		goto p
	}
	q = 3
	if uint32(c) < 9 {
		goto q
	}
	r = 6
r:
	e = int32(uint32(c)>>(uint(q)%32)) + c + r
	goto c
p:
	e = d + 2
	goto c
q:
	r = q
	goto r
l:
	J = Fn3062(m, b, k, d, w)
	a = m.M
	x = J
	goto m
n:
	A = 0
	goto o
}
func Fn7522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, h, F, t, ao, u, ap, o, G, H, aq, ar, as, I, at, au int32
	var av, aw, ax, p, ay, q, J, az, aA, aB, aC, aD, K, L, aE, N int32
	var aF, c, O, P, r, e, v, aG, Q, R, j, S, aH, w, aI, aJ int32
	var T, U, V, W, aK, X, Y, Z, k, aa, ab, x, y, aL, aM, d int32
	var z, ac, A, s, aN, ad, aO, aP, aQ, ae, aR, b, aS, aT, af, ag int32
	var ah, B, l, ai, n, aj, aU, C, aV, D, i, ak, al, aW, am, aX int32
	var aY, aZ, a0, E, f, g int32
	_, _ = ax, aI
	an = m.G0
	h = an - 16
	m.G0 = h
	F = -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	if uint32(l2) < 2 {
		goto m
	}
	t = 0
	ao = Fn4245(m, 16920495, l2, t, 1)
	a = m.M
	if ao == t {
		g = t
		goto a
	}
m:
	if l2 < 1 {
		q = F
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = m.G0
	o = ap - 16
	m.G0 = o
	if u == 20198636 {
		p = 1
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(u+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+48)))
	if H == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H+132)))
	if aq == 0 {
		goto f
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	I = Fn505(m, u, as)
	a = m.M
	if I != -1 {
		goto n
	}
	at = Fn4117(m)
	a = m.M
	if at != 0 {
		p = ar
		goto d
	}
n:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = I
	p = 1
d:
	m.G0 = o + 16
	if p != 0 {
		goto o
	}
	g = 0
a:
	m.G0 = h + 16
	return g
e:
	J = 0
	az = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if J < az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aA, 16801249)
	a = m.M
	g = J
	goto a
o:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = ay
	goto e
f:
	au = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = Fn4103(m, aw, 17044222, o)
	a = m.M
	p = av
	goto d
p:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if aB != 0 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, aD, 16925711)
		a = m.M
		g = aC
		goto a
	}
	K = 0
	L = l0 + 24
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if aE == 1 {
		k = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	N = l0 + 28
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	c = Fn3012(m, aF)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = -1
	if c == O {
		k = P
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = r + 1
	if e < 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(v)>>1)) <= uint32(e) {
		goto q
	}
	j = r + 2
h:
	if 1073741823 < uint32(j) {
		goto g
	}
	S = l0 + 8
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	w = Fn2364(m, aH, j<<2)
	a = m.M
	if w != 0 {
		goto r
	}
	aI = Fn4137(m)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		k = P
		goto c
	}
	U = -1
	V = T + U
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		k = U
		goto c
	}
	Fn2144(m, c)
	a = m.M
	aa = -1
t:
	if aa < 0 {
		g = K
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	x = l0 + 12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < ab {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, _consts[177]))
	g = aL
	goto a
c:
	aa = k
	goto t
i:
	aK = Fn3061(m, c, W, r, 0)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if aK != 0 {
		goto v
	}
	Z = -1
w:
	k = Z
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = j
	W = w
	goto i
g:
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aJ, 16929141)
	a = m.M
	goto s
q:
	if !(uint32(v) <= uint32(e)) {
		aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		W = aG
		goto i
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(v), float64(1.125)), base.F64_convert_i32_u(e)) != 0 {
		goto x
	}
	Q = 3
	if uint32(e) < 9 {
		goto y
	}
	R = 6
z:
	j = int32(uint32(e)>>(uint(Q)%32)) + e + R
	goto h
x:
	j = r + 2
	goto h
y:
	R = Q
	goto z
v:
	Z = 0
	goto w
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = aM + y<<2
	z = ab - y
	if q < z {
		goto A
	}
	ac = z
B:
	if q < 0 {
		goto C
	}
	A = ac
D:
	s = d + A<<2
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	aO = int32(*(*int8)(unsafe.Add(a, uint32(l0+35))))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(l0+34))))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ae = Fn7437(m, aO, aP, aQ, 4, d, s, h+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if ae < ad {
		goto E
	}
	b = ae
F:
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + b
	if -1 < b {
		goto G
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aT, 16908232)
	a = m.M
	f = aS
b:
	g = f
	goto a
A:
	ac = q
	goto B
C:
	A = z
	goto D
E:
	b = A
	goto F
G:
	switch int32(3) {
	case 0:
		goto H
	case 1:
		goto I
	default:
	case 3:
		goto J
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, a0, 16944782)
	a = m.M
	E = aZ
k:
	f = E
	goto b
J:
	aY = Fn3058(m, d, b)
	a = m.M
	f = aY
	goto b
I:
	aX = Fn3057(m, d, b)
	a = m.M
	f = aX
	goto b
H:
	switch b {
	case 0:
		E = 20275416
		goto k
	case 1:
		goto K
	default:
	}
	B = d + b
	l = d
L:
	ai = 127
	if uint32(B) <= uint32(l) {
		D = ai
		goto l
	}
	if l&3 == 0 {
		goto M
	}
	C = l
N:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if -1 < aV {
		l = C + 1
		goto L
	}
O:
	D = 255
l:
	i = Fn3042(m, b, D)
	a = m.M
	if i != 0 {
		goto P
	}
	f = 0
	goto b
K:
	af = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ag = af & 255
	if af < 0 {
		goto Q
	}
	ah = ag*24 + 20302276
R:
	f = ah
	goto b
Q:
	ah = ag<<5 + 20301252
	goto R
M:
	n = l
S:
	aj = n + 4
	if uint32(B) < uint32(aj) {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if aU&-2139062144 == 0 {
		n = aj
		goto S
	}
	goto O
T:
	if n == B {
		D = ai
		goto l
	}
	C = n
	goto N
P:
	ak = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ak&32 == 0 {
		goto U
	}
	if ak&64 != 0 {
		goto V
	}
	al = 28
W:
	am = i + al
X:
	if b == 0 {
		E = i
		goto k
	}
	base.MemoryCopy(m, am, d, b)
	f = i
	goto b
U:
	aW = *(*int32)(unsafe.Add(a, uint32(i+28)))
	am = aW
	goto X
V:
	al = 20
	goto W
}
func Fn7530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, am, d, an, ao, ap, aq, ar, as, q, G, at, c, u, H, I int32
	var au, J, K, L, i, v, j, e, av, aw, N, O, P, w, n, Q int32
	var o, R, ax, x, ay, y, k, S, T, az, U, aA, aB, aC, aD, z int32
	var h, f, p, r, V, W, aE, aF, A, s, X, Y, Z, aa, B, ab int32
	var aG, ac, aH, ad, C, ae, af, D, ag, aI, ah, ai, E, aJ, b, t int32
	var aK, aL, aM, l, aj, ak, al, g int32
	F = 0
	am = m.G0
	d = am - 16
	m.G0 = d
	an = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if F < an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ao, 16801249)
	a = m.M
	g = F
a:
	m.G0 = d + 16
	return g
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if ap != 0 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ar, 16925711)
		a = m.M
		g = aq
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if as != 2 {
		goto j
	}
	q = 0
	G = l0 + 28
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	c = Fn3012(m, at)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1
	if c == q {
		i = q
		goto b
	}
	u = Fn2995(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	if u != 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		i = q
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		i = q
		goto b
	}
	Fn2144(m, c)
	a = m.M
	v = 0
e:
	f = v
l:
	p = 0
	if f == p {
		g = p
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if r != 0 {
		goto m
	}
	V = 20198636
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < W {
		D = V
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = W + 1
	D = V
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	if ag != 0 {
		goto n
	}
	ah = 20198636
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	ai = 17037678
	E = 0
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	t = Fn4648(m, ai, E)
	a = m.M
	if t < E {
		l = E
		goto d
	}
	if t != 0 {
		goto p
	}
	l = 20198636
d:
	m.G0 = b + 16
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		g = l
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		g = l
		goto a
	}
	al = l
q:
	Fn2144(m, f)
	a = m.M
	g = al
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if -1 < e {
		goto r
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aw, 16908232)
	a = m.M
	h = av
c:
	f = h
	goto l
b:
	v = i
	goto e
k:
	au = Fn3004(m, u, c)
	a = m.M
	if au == 0 {
		goto s
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		i = J
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		i = J
		goto b
	}
	Fn2144(m, c)
	a = m.M
	v = 0
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	i = c
	goto b
r:
	switch int32(3) {
	case 0:
		goto t
	case 1:
		goto u
	default:
	case 3:
		goto v
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aD, 16944782)
	a = m.M
	z = aC
g:
	h = z
	goto c
v:
	aB = Fn3058(m, j, e)
	a = m.M
	h = aB
	goto c
u:
	aA = Fn3057(m, j, e)
	a = m.M
	h = aA
	goto c
t:
	switch e {
	case 0:
		z = 20275416
		goto g
	case 1:
		goto w
	default:
	}
	w = j + e
	n = j
x:
	Q = 127
	if uint32(w) <= uint32(n) {
		y = Q
		goto h
	}
	if n&3 == 0 {
		goto y
	}
	x = n
z:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -1 < ay {
		n = x + 1
		goto x
	}
A:
	y = 255
h:
	k = Fn3042(m, e, y)
	a = m.M
	if k != 0 {
		goto B
	}
	h = 0
	goto c
w:
	N = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	O = N & 255
	if N < 0 {
		goto C
	}
	P = O*24 + 20302276
D:
	h = P
	goto c
C:
	P = O<<5 + 20301252
	goto D
y:
	o = n
E:
	R = o + 4
	if uint32(w) < uint32(R) {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax&-2139062144 == 0 {
		o = R
		goto E
	}
	goto A
F:
	if o == w {
		y = Q
		goto h
	}
	x = o
	goto z
B:
	S = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if S&32 == 0 {
		goto G
	}
	if S&64 != 0 {
		goto H
	}
	T = 28
I:
	U = k + T
J:
	if e == 0 {
		z = k
		goto g
	}
	base.MemoryCopy(m, U, j, e)
	h = k
	goto c
G:
	az = *(*int32)(unsafe.Add(a, uint32(k+28)))
	U = az
	goto J
H:
	T = 20
	goto I
m:
	if r == 0 {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&32 != 0 {
		goto L
	}
K:
	Fn4147(m, 16960634, 4552)
	a = m.M
	C = 0
M:
	if C != 0 {
		D = C
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		g = p
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		g = p
		goto a
	}
	al = p
	goto q
L:
	A = 0
	s = Fn1844(m, r, A)
	a = m.M
	if s == A {
		ad = A
		goto N
	}
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = s + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	ab = s + -4
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aG&3
	ac = X + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = B
	ad = s
N:
	C = ad
	goto M
n:
	ah = ag
	goto o
p:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if t == 1 {
		aL = Fn4649(m, b+8, b+4)
		a = m.M
		l = aL
		goto d
	}
	aM = Fn4650(m, b+8, b+4, 0, t)
	a = m.M
	l = aM
	goto d
}
func Fn7553(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, c, q, r, d, s, e, i, t, u, v, w, x, Q, j int32
	var y, f, k, z, A, B, l, R, S, C, D, T, E, U, F, n int32
	var V, W, G, X, H, Y, I, Z, J, g, K, L, h, N, O, P int32
	var b int32
	o = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	c = l0 + 12
	q = p
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		l = r
		goto e
	}
	d = Fn572(m, q)
	a = m.M
	if d != 0 {
		goto h
	}
	s = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		b = i
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		B = e
		goto f
	}
	b = i
a:
	return b
b:
	b = 0
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(l+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+112)))
	C = m.T0[S].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
	D = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if E == D {
		F = D
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = U
i:
	if F == 0 {
		goto c
	}
	n = 0
	V = *(*int32)(unsafe.Add(a, _consts[135]))
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if G == n {
		H = n
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = X
j:
	Y = Fn4118(m, H, V)
	a = m.M
	if Y == 0 {
		b = n
		goto a
	}
	I = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Z + 88
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if g == I {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		q = P
		goto g
	}
	goto b
f:
	Fn2144(m, B)
	a = m.M
	goto b
h:
	v = Fn571(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		j = v
		goto k
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = Q
k:
	if j != 0 {
		l = j
		goto e
	}
	y = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	B = f
	goto f
}
func Fn7675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, B, C, al, D, E, F, am, G, an, ao, ap, H, d, p, aq int32
	var v, ar, as, l, q, at, I, J, K, L, N, g, O, P, au, Q int32
	var R, S, av, T, aw, w, h, x, U, e, b, ax, ay, az, V, r int32
	var c, aA, aB, aC, aD, aE, f, W, aF, X, n, y, i, s, aG, z int32
	var aH, aI, Y, o, t, aJ, Z, aa, ab, ac, ad, j, ae, af, aK, ag int32
	var ah, ai, aL, aj, aM, u, k, aN, aO, ak int32
	A = 20198636
	if l2 == A {
		goto e
	}
	B = l1 << 1
	C = B + -2
	al = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if al <= C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	E = *(*int32)(unsafe.Add(a, uint32(D+C<<2)))
	if E == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(D+B<<2+-4)))
	if F != 0 {
		goto l
	}
e:
	if l3 == 0 {
		ak = A
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if am == 0 {
		goto m
	}
	G = 4
	an = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2+G)))
	if ao != 20154224 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ap != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H <= 1073741823 {
		goto n
	}
	return l2
i:
	return ak
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	e = base.I32_div_s(F-x, U)
	b = base.I32_div_s(E-x, U)
	if e < b {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if ax == 0 {
		goto p
	}
	if b != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ay != 20154224 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if e != az {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V <= 1073741823 {
		goto q
	}
	return l2
m:
	d = 0
	p = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if d < p {
		goto r
	}
	aq = Fn3182(m, l2)
	a = m.M
	h = aq
a:
	return h
j:
	if an != 0 {
	}
	return 20268832
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
	return l2
r:
	if d < p {
		goto s
	}
	v = p
t:
	if !(-1 < v) {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, as, 16929449)
		a = m.M
		h = ar
		goto a
	}
	if p <= d {
		w = 20275416
		goto g
	}
	l = v - d
	q = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if q&64 == 0 {
		goto u
	}
	if q&32 == 0 {
		goto v
	}
	I = l2 + 20
w:
	J = I + d
	if l != 1 {
		goto x
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	L = K & 255
	if K < 0 {
		goto y
	}
	N = L*24 + 20302276
z:
	h = N
	goto a
s:
	v = d
	goto t
g:
	h = w
	goto a
u:
	R = l2 + 28
	S = int32(uint32(q)>>2) & 7
	if q&32 != 0 {
		T = R
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	T = av
A:
	aw = Fn3056(m, S, T+S*d, l)
	a = m.M
	w = aw
	goto g
v:
	at = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	I = at
	goto w
x:
	g = Fn3042(m, l, 127)
	a = m.M
	if g != 0 {
		goto B
	}
	h = 0
	goto a
y:
	N = L<<5 + 20301252
	goto z
B:
	O = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if O&32 == 0 {
		goto C
	}
	if O&64 != 0 {
		goto D
	}
	P = 28
E:
	Q = g + P
F:
	if l == 0 {
		w = g
		goto g
	}
	base.MemoryCopy(m, Q, J, l)
	h = g
	goto a
C:
	au = *(*int32)(unsafe.Add(a, uint32(g+28)))
	Q = au
	goto F
D:
	P = 20
	goto E
o:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aO, 17015211)
	a = m.M
	ak = aN
	goto i
p:
	s = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if b != 0 {
		goto k
	}
	if e < s {
		goto k
	}
	aG = Fn3182(m, l2)
	a = m.M
	k = aG
b:
	return k
f:
	r = x + b
	c = e - b
	if -1 < c {
		goto G
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aB, 16907759)
	a = m.M
	i = aA
c:
	return i
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 1
	return l2
G:
	if r == 0 {
		goto H
	}
	if c == 1 {
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		i = aC*24 + 20268852
		goto c
	}
H:
	if c == 0 {
		i = 20268832
		goto c
	}
	if !(uint32(c) < 2147483631) {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, aE, 16928966)
		a = m.M
		i = aD
		goto c
	}
	f = Fn2372(m, c+17)
	a = m.M
	if f == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	W = *(*int32)(unsafe.Add(a, _consts[178]))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = W + 1
J:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c+16))) = uint8(aF)
	n = f
K:
	if r == 0 {
		y = n
		goto h
	}
	if c == 0 {
		y = n
		goto h
	}
	base.MemoryCopy(m, n+16, r, c)
	i = n
	goto c
h:
	i = y
	goto c
I:
	X = Fn4137(m)
	a = m.M
	if X != 0 {
		n = X
		goto K
	}
	y = 0
	goto h
k:
	if b < 0 {
		goto L
	}
	if e < s {
		goto M
	}
	z = s
N:
	if -1 < z {
		goto O
	}
L:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aI, 16929449)
	a = m.M
	k = aH
	goto b
O:
	Y = 20275416
	if e < b {
		u = Y
		goto d
	}
	if s <= b {
		u = Y
		goto d
	}
	o = z - b
	t = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if t&64 == 0 {
		goto P
	}
	if t&32 == 0 {
		goto Q
	}
	Z = l2 + 20
R:
	aa = Z + b
	if o != 1 {
		goto S
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ac = ab & 255
	if ab < 0 {
		goto T
	}
	ad = ac*24 + 20302276
U:
	k = ad
	goto b
M:
	z = e
	goto N
d:
	k = u
	goto b
P:
	ah = l2 + 28
	ai = int32(uint32(t)>>2) & 7
	if t&32 != 0 {
		aj = ah
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = aL
V:
	aM = Fn3056(m, ai, aj+ai*b, o)
	a = m.M
	u = aM
	goto d
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	Z = aJ
	goto R
S:
	j = Fn3042(m, o, 127)
	a = m.M
	if j != 0 {
		goto W
	}
	k = 0
	goto b
T:
	ad = ac<<5 + 20301252
	goto U
W:
	ae = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ae&32 == 0 {
		goto X
	}
	if ae&64 != 0 {
		goto Y
	}
	af = 28
Z:
	ag = j + af
aa:
	if o == 0 {
		u = j
		goto d
	}
	base.MemoryCopy(m, ag, aa, o)
	k = j
	goto b
X:
	aK = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ag = aK
	goto aa
Y:
	af = 20
	goto Z
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, e, v, w, n, o, p, a, j, q, x, y, z, A, r, i int32
	var B, C, k, D, f, s, l, E, t, u, c, d, g int32
	_ = E
	h = -1
	if l2-l1 < 2 {
		g = h
		goto b
	}
	e = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1+1))))
	if v != 0 {
		c = l1
		d = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if w != 45 {
		c = l1
		d = e
		goto a
	}
	n = 2
	o = l1 + n
	p = l2 - o
	if p < n {
		g = h
		goto b
	}
	a = o
	j = p
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	switch q + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		c = a
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto g
	default:
	}
	if q != 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+y))))
	switch z {
	case 0, 1, 8:
		c = a
		d = e
		goto a
	default:
	case 6:
		goto h
	case 7:
		goto e
	case 27:
		goto i
	}
d:
	f = a + 2
c:
	s = l2 - f
	if 1 < s {
		a = f
		j = s
		goto f
	}
	g = h
b:
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	g = d
	goto b
j:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a+4))))
	E = base.B2i32(l == 62)
	if l == 62 {
		goto k
	}
	t = k
l:
	if l == 62 {
		goto m
	}
	u = 0
n:
	c = t
	d = u
	goto a
i:
	r = 2
	i = a + r
	if l2-i < r {
		g = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if B != 0 {
		f = i
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if C != 45 {
		f = i
		goto c
	}
	k = a + 4
	if l2-k < 2 {
		g = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	if D == 0 {
		goto j
	}
	c = k
	d = e
	goto a
e:
	if 4 <= uint32(j) {
		goto o
	}
	return -2
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32(x) <= 253 {
		goto d
	}
	c = a
	d = e
	goto a
h:
	if j == 2 {
		return -2
	}
	f = a + 3
	goto c
o:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if A&252 != 220 {
		c = a
		d = e
		goto a
	}
	f = a + 4
	goto c
k:
	t = a + 6
	goto l
m:
	u = 13
	goto n
}
func Fn8531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, e, v, w, n, o, p, a, k, q, x, y, z, A, r, i int32
	var B, C, j, D, f, s, l, E, t, u, c, d, g int32
	_ = E
	h = -1
	if l2-l1 < 2 {
		g = h
		goto b
	}
	e = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if v != 0 {
		c = l1
		d = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1+1))))
	if w != 45 {
		c = l1
		d = e
		goto a
	}
	n = 2
	o = l1 + n
	p = l2 - o
	if p < n {
		g = h
		goto b
	}
	a = o
	k = p
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch q + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		c = a
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto g
	default:
	}
	if q != 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+y))))
	switch z {
	case 0, 1, 8:
		c = a
		d = e
		goto a
	default:
	case 6:
		goto h
	case 7:
		goto e
	case 27:
		goto i
	}
d:
	f = a + 2
c:
	s = l2 - f
	if 1 < s {
		a = f
		k = s
		goto f
	}
	g = h
b:
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	g = d
	goto b
j:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	E = base.B2i32(l == 62)
	if l == 62 {
		goto k
	}
	t = j
l:
	if l == 62 {
		goto m
	}
	u = 0
n:
	c = t
	d = u
	goto a
i:
	r = 2
	i = a + r
	if l2-i < r {
		g = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B != 0 {
		f = i
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if C != 45 {
		f = i
		goto c
	}
	j = a + 4
	if l2-j < 2 {
		g = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if D == 0 {
		goto j
	}
	c = j
	d = e
	goto a
e:
	if 4 <= uint32(k) {
		goto o
	}
	return -2
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if uint32(x) <= 253 {
		goto d
	}
	c = a
	d = e
	goto a
h:
	if k == 2 {
		return -2
	}
	f = a + 3
	goto c
o:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if A&252 != 220 {
		c = a
		d = e
		goto a
	}
	f = a + 4
	goto c
k:
	t = a + 6
	goto l
m:
	u = 13
	goto n
}
func Fn8658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, c, t, ag, d, u, ah, ai, aj, z, A, e, ak, B, C, al int32
	var D, am, E, F, an, G, H, I, ao, h, J, K, L, k, l, n int32
	var N, o, O, ap, i, P, Q, R, v, aq, ar, w, as, at, au, S int32
	var p, av, aw, ax, ay, f, T, U, az, aA, aB, aC, q, V, aD, W int32
	var b, aE, g, r, X, s, Y, aF, j, Z, aa, ab, x, aG, aH, aI int32
	var y, ac, ad, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, ae int64
	_ = an
	af = m.G0
	c = af - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = c + 12
	ag = m.G0
	d = ag - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if u == 20193232 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if ah&536870912 != 0 {
		goto a
	}
	ai = Fn2627(m, u, 20193232)
	a = m.M
	if ai != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	n = -1
e:
	m.G0 = d + 16
	if n < 0 {
		goto j
	}
	if n == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(o) < 9 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O != o {
		w = O
		goto f
	}
	ap = m.G0
	i = ap - 16
	m.G0 = i
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(P) < 9 {
		R = P
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q < 0 {
		goto m
	}
	R = Q
l:
	Fn8671(m, i+8, l1, int32(1)<<(uint(32-base.I32_clz(R))%32))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v == -1 {
		goto n
	}
	if v != 0 {
		goto o
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = c + 64
	return
b:
	ae = 0
	goto g
k:
	Y = l1 + 4
	if o == 8 {
		goto q
	}
	y = l1 + 36
	ac = o
	ad = Y
r:
	*(*int32)(unsafe.Add(a, uint32(ad+ac<<2))) = N
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	goto b
j:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	S = au + 88
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = at
	if p == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aw = *(*int32)(unsafe.Add(a, _consts[179]))
	if aw == 2 {
		goto t
	}
	ax = 0
	ay = m.G0
	f = ay - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = ax
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 63
	az = *(*int32)(unsafe.Add(a, _consts[179]))
	if az != 2 {
		goto u
	}
	Fn4273(m, U)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = T
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if aB == aA {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = f + 16
t:
	aC = *(*int32)(unsafe.Add(a, _consts[182]))
	if av == aC {
		goto p
	}
	q = c + 24
	V = 0
	aD = m.G0
	W = 48
	b = aD - W
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(V)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aE)
	Fn11411(m, b+36, b+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aN
	m.G0 = b + W
v:
	s = c + 24
	aO = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	ae = 1
	goto g
a:
	aj = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aj != 20225472 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	if z != -1 {
		I = z
		goto i
	}
w:
	A = Fn2165(m, l3)
	a = m.M
	if A != -1 {
		I = A
		goto i
	}
	e = Fn4125(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if ak == B {
		goto x
	}
	Fn4105(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	n = -1
	goto e
i:
	ao = Fn1781(m, l2, l3, I, d+12)
	a = m.M
	if ao != -3 {
		goto y
	}
	k = 0
	l = -1
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	n = l
	goto e
x:
	C = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if C != 20193232 {
		goto z
	}
	E = 17036955
	F = B
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	an = Fn4103(m, F, E, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
z:
	al = Fn2627(m, C, 20193232)
	a = m.M
	if al != 0 {
		goto B
	}
	D = 17036996
C:
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	E = D
	F = am
	goto A
B:
	D = 17036955
	goto C
y:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		J = 0
		k = J
		l = J
		goto d
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		k = h
		l = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	k = h
	l = K
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w + 1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(as+w<<2))) = N
	goto b
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = ar
	goto f
o:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8571(m, v, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 16
	goto D
s:
	g = c + 24
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11406(m, f+4)
	a = m.M
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(X)
	goto v
q:
	aF = m.G0
	j = aF - 16
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(Z) < 9 {
		ab = Z
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa < 0 {
		goto G
	}
	ab = aa
F:
	Fn8671(m, j+8, l1, int32(1)<<(uint(32-base.I32_clz(ab))%32))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if x == -1 {
		goto H
	}
	if x != 0 {
		goto I
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = Y
	ac = aH
	ad = aI
	goto r
I:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8571(m, x, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = j + 16
	goto J
}
func Fn8669(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, f, x, y, j, k, l, e, n, g, o, b, p, q, h, z int32
	var A, i, B, c, C, D, d, E, r, s, t, u int32
	var F, G, v int64
	_ = x
	w = m.G0
	f = w - 16
	m.G0 = f
	if l2 != 0 {
		goto d
	}
	x = 0
	F = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
e:
	m.G0 = f + 16
	return
d:
	if uint32(l2) < 15 {
		goto f
	}
	if 536870911 < uint32(l2) {
		goto g
	}
	y = base.I32_div_u_s(l2<<3, int32(7))
	e = int32(1) << (uint(32-base.I32_clz(y+-1)) % 32)
h:
	v = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(v)>>32)) != 0 {
		goto a
	}
	n = base.I32_wrap_i64(v)
	if 4294967288 < uint32(n) {
		goto a
	}
	g = e + 8
	o = (n + 7) & -8
	b = g + o
	if uint32(b) < uint32(g) {
		goto a
	}
	if 2147483640 < uint32(b) {
		goto a
	}
	if b != 0 {
		goto i
	}
	r = 8
j:
	s = r + o
	if g == 0 {
		goto k
	}
	base.MemoryFill(m, s, int32(255), g)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	t = e + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if uint32(e) < 9 {
		goto l
	}
	u = int32(uint32(e)>>3) * 7
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	goto e
a:
	D = m.G0
	d = D - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19643026
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19643026
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 4
	k = 8
	if uint32(l2) < uint32(j) {
		goto n
	}
	l = l2&k + k
o:
	e = l
	goto h
n:
	l = j
	goto o
i:
	if 7 < uint32(b) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		q = 28
		goto b
	}
	if uint32(b) <= 4294967224 {
		goto q
	}
	h = 48
c:
	if h != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = z
s:
	if i != 0 {
		r = i
		goto j
	}
r:
	Fn11121(m, b, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	A = Fn12723(m, b)
	a = m.M
	i = A
	goto s
b:
	h = q
	goto c
t:
	if p != 0 {
		goto u
	}
	h = 48
	goto c
q:
	p = Fn12731(m, 16, b)
	a = m.M
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = p
	q = 0
	goto b
l:
	u = t
	goto m
}
func Fn8705(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, H, c, I, J, K, r, L, N, e, s, t, O, P, Q, R int32
	var u, v, S, T, k, U, l, w, x, V, W, y, n, X, Y, Z int32
	var aa, g, z, A, ab, ac, ad, ae, o, B, af, C, b, ag, ah, ai int32
	var h, p, D, aj, i, q, E, ak, j, al, F, G, d int32
	var am, an, ao, ap, aq, ar int64
	_ = I
	f = 0
	H = m.G0
	c = H - 64
	m.G0 = c
	if l0 == f {
		d = f
		goto a
	}
	I = 0
	am = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	J = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 63
	if J == 2 {
		u = 20507492
		goto e
	}
	K = 20507488
	r = c + 4
	L = 0
	N = m.G0
	e = N - 32
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = L
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	an = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = an
	P = *(*int32)(unsafe.Add(a, _consts[186]))
	if P != 2 {
		goto f
	}
	Fn4273(m, t)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = s
	R = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if R == Q {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 32
	u = 20507492
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = m.G0
	k = T - 16
	m.G0 = k
	U = Fn2158(m, v, S, k+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	if x != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	m.G0 = k + 16
	switch U {
	case 0:
		d = f
		goto a
	case 1:
		goto g
	default:
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	y = W + 88
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	if n == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, _consts[179]))
	if Y == 2 {
		goto i
	}
	Z = 0
	aa = m.G0
	g = aa - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = Z
	A = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 63
	ab = *(*int32)(unsafe.Add(a, _consts[179]))
	if ab != 2 {
		goto j
	}
	Fn4273(m, A)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = z
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if ad == ac {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = g + 16
i:
	ae = *(*int32)(unsafe.Add(a, _consts[182]))
	if X == ae {
		goto k
	}
	o = c + 24
	B = 0
	af = m.G0
	C = 48
	b = af - C
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(B)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ag)
	Fn11411(m, b+36, b+47)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = ar
	m.G0 = b + C
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aj == 0 {
		d = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E == 0 {
		goto n
	}
	m.T0[E].(func(*base.Module, int32))(m, q)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ak == 0 {
		d = f
		goto a
	}
	Fn12726(m, q)
	a = m.M
	d = f
a:
	m.G0 = c + 64
	return d
k:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8670(m, K, e+8)
	a = m.M
	goto c
h:
	h = c + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+84))
	d = base.B2i32(-1 < ai)
	goto a
j:
	Fn11406(m, g+4)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	goto l
m:
	j = 0
	al = *(*int32)(unsafe.Add(a, _consts[180]))
	if !(j < al) {
		Fn8601(m, i)
		a = m.M
		d = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		d = j
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		d = j
		goto a
	}
	Fn2144(m, i)
	a = m.M
	d = j
	goto a
}
func Fn8706(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, H, c, I, J, K, r, L, N, e, s, t, O, P, Q, R int32
	var u, v, S, T, k, U, l, w, x, V, W, y, n, X, Y, Z int32
	var aa, g, z, A, ab, ac, ad, ae, o, B, af, C, b, ag, ah, ai int32
	var h, p, D, aj, i, q, E, ak, j, al, F, G, d int32
	var am, an, ao, ap, aq, ar int64
	_ = I
	f = 0
	H = m.G0
	c = H - 64
	m.G0 = c
	if l0 == f {
		d = f
		goto a
	}
	I = 0
	am = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	J = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 63
	if J == 2 {
		u = 20507476
		goto e
	}
	K = 20507472
	r = c + 4
	L = 0
	N = m.G0
	e = N - 32
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = L
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	an = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = an
	P = *(*int32)(unsafe.Add(a, _consts[188]))
	if P != 2 {
		goto f
	}
	Fn4273(m, t)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = s
	R = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if R == Q {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 32
	u = 20507476
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = m.G0
	k = T - 16
	m.G0 = k
	U = Fn2158(m, v, S, k+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	if x != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	m.G0 = k + 16
	switch U {
	case 0:
		d = f
		goto a
	case 1:
		goto g
	default:
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	y = W + 88
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	if n == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, _consts[179]))
	if Y == 2 {
		goto i
	}
	Z = 0
	aa = m.G0
	g = aa - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = Z
	A = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 63
	ab = *(*int32)(unsafe.Add(a, _consts[179]))
	if ab != 2 {
		goto j
	}
	Fn4273(m, A)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = z
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if ad == ac {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = g + 16
i:
	ae = *(*int32)(unsafe.Add(a, _consts[182]))
	if X == ae {
		goto k
	}
	o = c + 24
	B = 0
	af = m.G0
	C = 48
	b = af - C
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(B)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ag)
	Fn11411(m, b+36, b+47)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = ar
	m.G0 = b + C
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aj == 0 {
		d = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E == 0 {
		goto n
	}
	m.T0[E].(func(*base.Module, int32))(m, q)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ak == 0 {
		d = f
		goto a
	}
	Fn12726(m, q)
	a = m.M
	d = f
a:
	m.G0 = c + 64
	return d
k:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8670(m, K, e+8)
	a = m.M
	goto c
h:
	h = c + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+84))
	d = base.B2i32(-1 < ai)
	goto a
j:
	Fn11406(m, g+4)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	goto l
m:
	j = 0
	al = *(*int32)(unsafe.Add(a, _consts[180]))
	if !(j < al) {
		Fn8601(m, i)
		a = m.M
		d = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		d = j
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		d = j
		goto a
	}
	Fn2144(m, i)
	a = m.M
	d = j
	goto a
}
func Fn8891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, q, b, c, r, s, t, u, n, i, d, v, e, w, x int32
	var y, o, f, j, G, k, l, z, A, B, C, D, E, F, h int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if q == l1 {
		n = g
		i = q
		goto b
	}
	b = g
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c != 0 {
		goto j
	}
	k = 0
	l = b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		h = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A == 0 {
		E = k
		F = l
		goto c
	}
	h = k
a:
	return h
c:
	Fn2144(m, F)
	a = m.M
	h = E
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		h = 0
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	D = 0
	if C != 0 {
		h = D
		goto a
	}
	E = D
	F = f
	goto c
b:
	if i != l1 {
		f = n
		j = i
		goto d
	}
	d = n
	v = i
m:
	e = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if e != 0 {
		goto n
	}
	f = d
	j = v
d:
	if j == 0 {
		goto l
	}
	G = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = G
	l = f
	goto k
o:
	n = c
	i = u
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if u != l1 {
		b = c
		goto i
	}
	goto o
f:
	f = e
	j = o
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if o == l1 {
		d = e
		v = o
		goto m
	}
	goto f
	goto f
}
func Fn8936(m *base.Module, l0 int32) {
	a := m.M
	var f, d, i, v, b, g, j, w, x, y, k, l, n, o, p, e int32
	var q, z, c, h, r, A, B, C, s, t, u int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if 4 < uint32(f) {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if p == 0 {
		} else {
			e = o + 24
			q = p
			for {
				z = *(*int32)(unsafe.Add(a, uint32(e+-8)))
				if z == 0 {
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(e)))
					h = *(*int32)(unsafe.Add(a, uint32(e+-4)))
					if h == 0 {
						B = 0
						C = *(*int32)(unsafe.Add(a, _consts[180]))
						if B < C {
							s = *(*int32)(unsafe.Add(a, uint32(c)))
							if 1073741823 < s {
							} else {
								t = s + -1
								*(*int32)(unsafe.Add(a, uint32(c))) = t
								if t != 0 {
								} else {
									Fn2144(m, c)
									a = m.M
								}
							}
						} else {
							Fn8601(m, c)
							a = m.M
						}
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(c)))
						if r == 0 {
						} else {
							m.T0[r].(func(*base.Module, int32))(m, h)
							a = m.M
						}
						A = *(*int32)(unsafe.Add(a, uint32(c)+4))
						if A == 0 {
						} else {
							Fn12726(m, h)
							a = m.M
						}
					}
				}
				u = q + -1
				if u != 0 {
					e = e + 32
					q = u
					continue
				}
				break
				break
			}
		}
		Fn12726(m, o)
		a = m.M
		return
	}
	if f == 0 {
	} else {
		d = l0 + 32
		i = f
		for {
			v = *(*int32)(unsafe.Add(a, uint32(d+-8)))
			if v == 0 {
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(d)))
				g = *(*int32)(unsafe.Add(a, uint32(d+-4)))
				if g == 0 {
					x = 0
					y = *(*int32)(unsafe.Add(a, _consts[180]))
					if x < y {
						k = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < k {
						} else {
							l = k + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = l
							if l != 0 {
							} else {
								Fn2144(m, b)
								a = m.M
							}
						}
					} else {
						Fn8601(m, b)
						a = m.M
					}
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(b)))
					if j == 0 {
					} else {
						m.T0[j].(func(*base.Module, int32))(m, g)
						a = m.M
					}
					w = *(*int32)(unsafe.Add(a, uint32(b)+4))
					if w == 0 {
					} else {
						Fn12726(m, g)
						a = m.M
					}
				}
			}
			n = i + -1
			if n != 0 {
				d = d + 32
				i = n
				continue
			}
			break
			break
		}
	}
	return
}
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, aj, ak, al, E, am, r, F, f, an, i, G, ao, g, s int32
	var H, I, ap, J, K, t, u, aq, ar, as, at, au, j, av, v, aw int32
	var e, w, L, N, O, P, Q, R, S, ax, ay, T, x, U, V, W int32
	var X, Y, az, y, k, Z, aA, aa, aB, z, ab, aC, l, h, aD, n int32
	var ac, aE, o, aF, A, aG, c, ad, aH, aI, d int32
	var B, ae, C, p, af, D, q, ag, aJ, ah int64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	ak = Fn9135(m, l1, b+28)
	a = m.M
	if ak != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9136(m, b+4, E, am)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F == -1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(f) <= uint32(an-i) {
		goto h
	}
	G = 1
	ao = m.G0
	g = ao - 16
	m.G0 = g
	s = f + i
	if uint32(f) <= uint32(s) {
		goto i
	}
	H = 0
	Fn8633(m, H, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = b + 28
	Fn9137(m, ad, r)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aJ
	aI = m.G0
	d = aI - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579088
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19579072
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ah)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ah)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19579104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G0
	c = aG - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ag)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ag)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
e:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.G0
	e = aw - 48
	m.G0 = e
	ae = B >> 63
	C = B ^ ae - ae
	if uint64(C) < 10000 {
		x = 20
		q = C
		goto j
	}
	w = 20
	p = C
k:
	L = e + 8 + w
	N = -4
	af = 10000
	D = base.I64_div_u_s(p, af)
	O = base.I32_wrap_i64(p - D*af)
	P = 65535
	Q = 100
	R = base.I32_div_u_s(O&P, Q)
	S = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(S)%32))+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(L+N))) = uint16(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32((O-R*Q)&P<<(uint(S)%32))+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(L+-2))) = uint16(ay)
	T = w + N
	if 99999999 < uint64(p) {
		w = T
		p = D
		goto k
	}
	x = T
	q = D
j:
	if 99 < uint64(q) {
		goto l
	}
	y = x
	k = base.I32_wrap_i64(q)
m:
	if uint32(k) < 10 {
		goto n
	}
	Z = y + -2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(e+8+Z))) = uint16(aA)
	z = Z
o:
	if -1 < B {
		l = z
		goto p
	}
	ab = z + -1
	aC = 45
	*(*uint8)(unsafe.Add(a, uint32(e+8+ab))) = uint8(aC)
	l = ab
p:
	h = 20 - l
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(h) <= uint32(aD-n) {
		goto q
	}
	ac = 1
	Fn8631(m, l2, n, h, ac, ac)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = aE
r:
	if h == 0 {
		A = o
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aF+o, e+8+l, h)
	A = o
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A + h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = e + 48
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v + f
	if F != 0 {
		Fn12726(m, r)
		a = m.M
	}
	if al == 0 {
		goto a
	}
	Fn12726(m, E)
	a = m.M
	goto a
d:
	if f == 0 {
		v = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, av+j, r, f)
	v = j
	goto b
h:
	if f == 0 {
		v = i
		goto b
	}
	j = i
	goto d
s:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = au
	goto d
i:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = 8
	K = I << 1
	if uint32(s) < uint32(K) {
		goto t
	}
	t = s
u:
	if uint32(t) < uint32(J) {
		goto v
	}
	u = t
w:
	Fn8635(m, g+4, I, ap, u, G, G)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq != 1 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = K
	goto u
v:
	u = J
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at
	m.G0 = g + 16
	goto s
l:
	U = x + -2
	V = base.I32_wrap_i64(q)
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	az = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<1)+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(e+8+U))) = uint16(az)
	y = U
	k = Y
	goto m
n:
	aa = y + -1
	aB = k | 48
	*(*uint8)(unsafe.Add(a, uint32(e+8+aa))) = uint8(aB)
	z = aa
	goto o
q:
	if l == 20 {
		A = n
		goto c
	}
	o = n
	goto r
}
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, aj, ak, al, E, am, r, F, f, an, i, G, ao, g, s int32
	var H, I, ap, J, K, t, u, aq, ar, as, at, au, j, av, v, aw int32
	var e, w, L, N, O, P, Q, R, S, ax, ay, T, x, U, V, W int32
	var X, Y, az, y, k, Z, aA, aa, aB, z, ab, aC, l, h, aD, n int32
	var ac, aE, o, aF, A, aG, c, ad, aH, aI, d int32
	var B, ae, C, p, af, D, q, ag, aJ, ah int64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	ak = Fn9135(m, l1, b+28)
	a = m.M
	if ak != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9136(m, b+4, E, am)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F == -1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(f) <= uint32(an-i) {
		goto h
	}
	G = 1
	ao = m.G0
	g = ao - 16
	m.G0 = g
	s = f + i
	if uint32(f) <= uint32(s) {
		goto i
	}
	H = 0
	Fn8633(m, H, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = b + 28
	Fn9137(m, ad, r)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aJ
	aI = m.G0
	d = aI - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579088
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19579072
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	ah = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ah)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ah)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19579104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G0
	c = aG - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	ag = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ag)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ag)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
e:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.G0
	e = aw - 48
	m.G0 = e
	ae = B >> 63
	C = B ^ ae - ae
	if uint64(C) < 10000 {
		x = 20
		q = C
		goto j
	}
	w = 20
	p = C
k:
	L = e + 8 + w
	N = -4
	af = 10000
	D = base.I64_div_u_s(p, af)
	O = base.I32_wrap_i64(p - D*af)
	P = 65535
	Q = 100
	R = base.I32_div_u_s(O&P, Q)
	S = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(S)%32))+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(L+N))) = uint16(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32((O-R*Q)&P<<(uint(S)%32))+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(L+-2))) = uint16(ay)
	T = w + N
	if 99999999 < uint64(p) {
		w = T
		p = D
		goto k
	}
	x = T
	q = D
j:
	if 99 < uint64(q) {
		goto l
	}
	y = x
	k = base.I32_wrap_i64(q)
m:
	if uint32(k) < 10 {
		goto n
	}
	Z = y + -2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(e+8+Z))) = uint16(aA)
	z = Z
o:
	if -1 < B {
		l = z
		goto p
	}
	ab = z + -1
	aC = 45
	*(*uint8)(unsafe.Add(a, uint32(e+8+ab))) = uint8(aC)
	l = ab
p:
	h = 20 - l
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(h) <= uint32(aD-n) {
		goto q
	}
	ac = 1
	Fn8631(m, l2, n, h, ac, ac)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = aE
r:
	if h == 0 {
		A = o
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, aF+o, e+8+l, h)
	A = o
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A + h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = e + 48
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v + f
	if F != 0 {
		Fn12726(m, r)
		a = m.M
	}
	if al == 0 {
		goto a
	}
	Fn12726(m, E)
	a = m.M
	goto a
d:
	if f == 0 {
		v = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, av+j, r, f)
	v = j
	goto b
h:
	if f == 0 {
		v = i
		goto b
	}
	j = i
	goto d
s:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = au
	goto d
i:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = 8
	K = I << 1
	if uint32(s) < uint32(K) {
		goto t
	}
	t = s
u:
	if uint32(t) < uint32(J) {
		goto v
	}
	u = t
w:
	Fn8635(m, g+4, I, ap, u, G, G)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq != 1 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = K
	goto u
v:
	u = J
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at
	m.G0 = g + 16
	goto s
l:
	U = x + -2
	V = base.I32_wrap_i64(q)
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	az = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<1)+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(e+8+U))) = uint16(az)
	y = U
	k = Y
	goto m
n:
	aa = y + -1
	aB = k | 48
	*(*uint8)(unsafe.Add(a, uint32(e+8+aa))) = uint8(aB)
	z = aa
	goto o
q:
	if l == 20 {
		A = n
		goto c
	}
	o = n
	goto r
}
func Fn9077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, Q, b, R, S, k, h, T, d, l, B, C, U, D, E, n int32
	var o, V, W, X, Y, Z, p, F, aa, ab, ac, g, ad, q, ae, af int32
	var ag, r, s, ah, t, i, G, ai, e, aj, ak, u, H, j, I, J int32
	var al, am, an, K, v, w, x, L, f, ao, y, ap, z, aq, ar, as int32
	var at, au, av, N, aw, ax, ay, az, c int32
	var A, aA, aB, O int64
	P = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(P)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S != k {
		p = k
		goto b
	}
	h = 1
	T = m.G0
	d = T - 16
	m.G0 = d
	l = h + k
	if uint32(h) <= uint32(l) {
		goto d
	}
	B = 0
	Fn8633(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + F
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = 91
	*(*uint8)(unsafe.Add(a, uint32(aa+p))) = uint8(ab)
	if l2 != F {
		goto e
	}
	if l3 == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ac = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 64
	return
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = Z
	goto b
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	E = C << 1
	if uint32(l) < uint32(E) {
		goto h
	}
	n = l
i:
	if uint32(n) < uint32(D) {
		goto j
	}
	o = n
k:
	Fn8635(m, d+4, C, U, o, h, h)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 1 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = E
	goto i
j:
	o = D
	goto k
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
	m.G0 = d + 16
	goto g
m:
	az = m.G0
	c = az - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	O = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(O)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(O)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = l1 + 12
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ae != 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = af
a:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao != f {
		z = f
		goto o
	}
	y = 1
	Fn8631(m, l1, f, y, y, y)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = ap
o:
	aq = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = 93
	*(*uint8)(unsafe.Add(a, uint32(ar+z))) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at == 255 {
		goto p
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	au = Fn9132(m, b+24, b+44)
	a = m.M
	if au != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	if A&255 != 3 {
		goto q
	}
	N = base.I32_wrap_i64(int64(uint64(A) >> 32))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.T0[aw].(func(*base.Module, int32))(m, N)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto c
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != r {
		t = r
		goto r
	}
	s = 1
	Fn8631(m, l1, r, s, s, s)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = ah
r:
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = 10
	*(*uint8)(unsafe.Add(a, uint32(G+t))) = uint8(ai)
	if q == 0 {
		f = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = i
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = ak
	H = q
	j = i
	I = G
s:
	if uint32(e) <= uint32(u-j) {
		K = u
		v = j
		w = I
		goto t
	}
	J = 1
	Fn8631(m, l1, j, e, J, J)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = am
	v = an
	w = al
t:
	if e == 0 {
		goto u
	}
	base.MemoryCopy(m, w+v, aj, e)
u:
	x = v + e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	L = H + -1
	if L != 0 {
		u = K
		H = L
		j = x
		I = w
		goto s
	}
	f = x
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ay = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, c, h, J, K, i, t, L, j, u, N, O, k, l int32
	var P, n, v, Q, o, w, x, e, R, S, p, f, y, z, A, T int32
	var U, V, B, q, r, C, D, W, X, Y, Z, E, aa, ab, ac, ad int32
	var F, ae, af, ag, ah, ai, aj, ak, d, al, g int32
	var s, am, an, G int64
	H = m.G0
	b = H - 64
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = c + 12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if J == 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(K-i) {
		j = i
		goto e
	}
	t = 1
	Fn8631(m, c, i, 2, t, t)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = L
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = 2604
	*(*uint16)(unsafe.Add(a, uint32(u+j))) = uint16(N)
	o = j + 2
	w = u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if e == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	p = S
	f = o
	y = w
	z = x
g:
	if uint32(e) <= uint32(p-f) {
		B = p
		q = f
		r = y
		goto h
	}
	A = 1
	Fn8631(m, c, f, e, A, A)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = U
	q = V
	r = T
h:
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, r+q, R, e)
i:
	C = q + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	D = z + -1
	if D != 0 {
		p = B
		f = C
		y = r
		z = D
		goto g
	}
a:
	W = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X == 255 {
		goto j
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	Y = Fn9132(m, b+24, b+44)
	a = m.M
	if Y != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	if s&255 != 3 {
		goto l
	}
	E = base.I32_wrap_i64(int64(uint64(s) >> 32))
	aa = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[aa].(func(*base.Module, int32))(m, E)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
b:
	m.G0 = b + 64
	return
m:
	al = m.G0
	g = al - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(g+15)
	Fn8594(m, 16780778, g, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = m.G0
	d = ak - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	G = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(G)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(G)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != k {
		n = k
		goto n
	}
	l = 1
	Fn8631(m, c, k, l, l, l)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(Q)
	o = n + 1
	w = v
	goto f
j:
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad != 0 {
		goto m
	}
	F = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn8997(m, l0, ae, af, c, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != F {
		goto b
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aj)
	goto b
}
func Fn9080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, P, b, Q, R, k, h, S, d, l, B, C, T, D, E, n int32
	var o, U, V, W, X, Y, p, Z, aa, ab, g, ac, q, ad, ae, af int32
	var r, s, ag, t, i, F, ah, e, ai, aj, u, G, j, H, I, ak int32
	var al, am, J, v, w, x, K, f, an, y, ao, z, ap, aq, ar, as int32
	var at, au, L, av, aw, ax, ay, c int32
	var A, az, aA, N int64
	O = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(O)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != k {
		p = k
		goto b
	}
	h = 1
	S = m.G0
	d = S - 16
	m.G0 = d
	l = h + k
	if uint32(h) <= uint32(l) {
		goto d
	}
	B = 0
	Fn8633(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = 123
	*(*uint8)(unsafe.Add(a, uint32(Z+p))) = uint8(aa)
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ab = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 64
	return
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = Y
	goto b
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	E = C << 1
	if uint32(l) < uint32(E) {
		goto g
	}
	n = l
h:
	if uint32(n) < uint32(D) {
		goto i
	}
	o = n
j:
	Fn8635(m, d+4, C, T, o, h, h)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != 1 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = E
	goto h
i:
	o = D
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	m.G0 = d + 16
	goto f
l:
	ay = m.G0
	c = ay - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	N = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(N)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(N)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = l1 + 12
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ad != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = ae
a:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an != f {
		z = f
		goto n
	}
	y = 1
	Fn8631(m, l1, f, y, y, y)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = ao
n:
	ap = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = 125
	*(*uint8)(unsafe.Add(a, uint32(aq+z))) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 255 {
		goto o
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	at = Fn9132(m, b+24, b+44)
	a = m.M
	if at != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	if A&255 != 3 {
		goto p
	}
	L = base.I32_wrap_i64(int64(uint64(A) >> 32))
	av = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.T0[av].(func(*base.Module, int32))(m, L)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto c
m:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af != r {
		t = r
		goto q
	}
	s = 1
	Fn8631(m, l1, r, s, s, s)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = ag
q:
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = 10
	*(*uint8)(unsafe.Add(a, uint32(F+t))) = uint8(ah)
	if q == 0 {
		f = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = i
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = aj
	G = q
	j = i
	H = F
r:
	if uint32(e) <= uint32(u-j) {
		J = u
		v = j
		w = H
		goto s
	}
	I = 1
	Fn8631(m, l1, j, e, I, I)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = al
	v = am
	w = ak
s:
	if e == 0 {
		goto t
	}
	base.MemoryCopy(m, w+v, ai, e)
t:
	x = v + e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	K = G + -1
	if K != 0 {
		u = J
		G = K
		j = x
		H = w
		goto r
	}
	f = x
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn9105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, Q, b, R, S, k, h, T, d, l, B, C, U, D, E, n int32
	var o, V, W, X, Y, Z, p, F, aa, ab, ac, g, ad, q, ae, af int32
	var ag, r, s, ah, t, i, G, ai, e, aj, ak, u, H, j, I, J int32
	var al, am, an, K, v, w, x, L, f, ao, y, ap, z, aq, ar, as int32
	var at, au, av, N, aw, ax, ay, az, c int32
	var A, aA, aB, O int64
	P = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(P)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S != k {
		p = k
		goto b
	}
	h = 1
	T = m.G0
	d = T - 16
	m.G0 = d
	l = h + k
	if uint32(h) <= uint32(l) {
		goto d
	}
	B = 0
	Fn8633(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + F
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = 91
	*(*uint8)(unsafe.Add(a, uint32(aa+p))) = uint8(ab)
	if l2 != F {
		goto e
	}
	if l3 == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ac = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 64
	return
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = Z
	goto b
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	E = C << 1
	if uint32(l) < uint32(E) {
		goto h
	}
	n = l
i:
	if uint32(n) < uint32(D) {
		goto j
	}
	o = n
k:
	Fn8635(m, d+4, C, U, o, h, h)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 1 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = E
	goto i
j:
	o = D
	goto k
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
	m.G0 = d + 16
	goto g
m:
	az = m.G0
	c = az - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	O = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(O)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(O)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = l1 + 12
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ae != 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = af
a:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao != f {
		z = f
		goto o
	}
	y = 1
	Fn8631(m, l1, f, y, y, y)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = ap
o:
	aq = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = 93
	*(*uint8)(unsafe.Add(a, uint32(ar+z))) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at == 255 {
		goto p
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	au = Fn9132(m, b+24, b+44)
	a = m.M
	if au != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	if A&255 != 3 {
		goto q
	}
	N = base.I32_wrap_i64(int64(uint64(A) >> 32))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.T0[aw].(func(*base.Module, int32))(m, N)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto c
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != r {
		t = r
		goto r
	}
	s = 1
	Fn8631(m, l1, r, s, s, s)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = ah
r:
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = 10
	*(*uint8)(unsafe.Add(a, uint32(G+t))) = uint8(ai)
	if q == 0 {
		f = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = i
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = ak
	H = q
	j = i
	I = G
s:
	if uint32(e) <= uint32(u-j) {
		K = u
		v = j
		w = I
		goto t
	}
	J = 1
	Fn8631(m, l1, j, e, J, J)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = am
	v = an
	w = al
t:
	if e == 0 {
		goto u
	}
	base.MemoryCopy(m, w+v, aj, e)
u:
	x = v + e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	L = H + -1
	if L != 0 {
		u = K
		H = L
		j = x
		I = w
		goto s
	}
	f = x
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ay = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn9106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, c, h, J, K, i, t, L, j, u, N, O, k, l int32
	var P, n, v, Q, o, w, x, e, R, S, p, f, y, z, A, T int32
	var U, V, B, q, r, C, D, W, X, Y, Z, E, aa, ab, ac, ad int32
	var F, ae, af, ag, ah, ai, aj, ak, d, al, g int32
	var s, am, an, G int64
	H = m.G0
	b = H - 64
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = c + 12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if J == 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(K-i) {
		j = i
		goto e
	}
	t = 1
	Fn8631(m, c, i, 2, t, t)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = L
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = 2604
	*(*uint16)(unsafe.Add(a, uint32(u+j))) = uint16(N)
	o = j + 2
	w = u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if e == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	p = S
	f = o
	y = w
	z = x
g:
	if uint32(e) <= uint32(p-f) {
		B = p
		q = f
		r = y
		goto h
	}
	A = 1
	Fn8631(m, c, f, e, A, A)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = U
	q = V
	r = T
h:
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, r+q, R, e)
i:
	C = q + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	D = z + -1
	if D != 0 {
		p = B
		f = C
		y = r
		z = D
		goto g
	}
a:
	W = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X == 255 {
		goto j
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	Y = Fn9132(m, b+24, b+44)
	a = m.M
	if Y != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	if s&255 != 3 {
		goto l
	}
	E = base.I32_wrap_i64(int64(uint64(s) >> 32))
	aa = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[aa].(func(*base.Module, int32))(m, E)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
b:
	m.G0 = b + 64
	return
m:
	al = m.G0
	g = al - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(g+15)
	Fn8594(m, 16780778, g, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = m.G0
	d = ak - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	G = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(G)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(G)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != k {
		n = k
		goto n
	}
	l = 1
	Fn8631(m, c, k, l, l, l)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(Q)
	o = n + 1
	w = v
	goto f
j:
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad != 0 {
		goto m
	}
	F = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn8998(m, l0, ae, af, c, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != F {
		goto b
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aj)
	goto b
}
func Fn9108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, P, b, Q, R, k, h, S, d, l, B, C, T, D, E, n int32
	var o, U, V, W, X, Y, p, Z, aa, ab, g, ac, q, ad, ae, af int32
	var r, s, ag, t, i, F, ah, e, ai, aj, u, G, j, H, I, ak int32
	var al, am, J, v, w, x, K, f, an, y, ao, z, ap, aq, ar, as int32
	var at, au, L, av, aw, ax, ay, c int32
	var A, az, aA, N int64
	O = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(O)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != k {
		p = k
		goto b
	}
	h = 1
	S = m.G0
	d = S - 16
	m.G0 = d
	l = h + k
	if uint32(h) <= uint32(l) {
		goto d
	}
	B = 0
	Fn8633(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = 123
	*(*uint8)(unsafe.Add(a, uint32(Z+p))) = uint8(aa)
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ab = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 64
	return
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = Y
	goto b
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	E = C << 1
	if uint32(l) < uint32(E) {
		goto g
	}
	n = l
h:
	if uint32(n) < uint32(D) {
		goto i
	}
	o = n
j:
	Fn8635(m, d+4, C, T, o, h, h)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != 1 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = E
	goto h
i:
	o = D
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	m.G0 = d + 16
	goto f
l:
	ay = m.G0
	c = ay - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	N = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(N)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(N)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = l1 + 12
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ad != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = ae
a:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an != f {
		z = f
		goto n
	}
	y = 1
	Fn8631(m, l1, f, y, y, y)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = ao
n:
	ap = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = 125
	*(*uint8)(unsafe.Add(a, uint32(aq+z))) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 255 {
		goto o
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	at = Fn9132(m, b+24, b+44)
	a = m.M
	if at != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	if A&255 != 3 {
		goto p
	}
	L = base.I32_wrap_i64(int64(uint64(A) >> 32))
	av = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.T0[av].(func(*base.Module, int32))(m, L)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto c
m:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af != r {
		t = r
		goto q
	}
	s = 1
	Fn8631(m, l1, r, s, s, s)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = ag
q:
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = 10
	*(*uint8)(unsafe.Add(a, uint32(F+t))) = uint8(ah)
	if q == 0 {
		f = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = i
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = aj
	G = q
	j = i
	H = F
r:
	if uint32(e) <= uint32(u-j) {
		J = u
		v = j
		w = H
		goto s
	}
	I = 1
	Fn8631(m, l1, j, e, I, I)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = al
	v = am
	w = ak
s:
	if e == 0 {
		goto t
	}
	base.MemoryCopy(m, w+v, ai, e)
t:
	x = v + e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	K = G + -1
	if K != 0 {
		u = J
		G = K
		j = x
		H = w
		goto r
	}
	f = x
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn9157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, p, q, B, c, C, D, E, r, k, F, G, h, o, e int32
	var H, s, l, n, g, f, I, J, t, u, v, i, K, w, L, d int32
	var N, x, O, P, Q, R, S, j, y int32
	var z, T int64
	A = m.G0
	b = A - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch B + -2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(C)
	if c == 0 {
		goto h
	}
	Fn4273(m, p)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = q
	E = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if E == D {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 1 {
		goto j
	}
	s = c + 4
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(g) < uint32(f) {
		goto a
	}
	if uint32(l) < uint32(g) {
		goto a
	}
	if f == l {
		goto c
	}
	if f == 0 {
		goto l
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(n+f))))
	if I <= -65 {
		goto a
	}
l:
	if g == l {
		goto c
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(n+g))))
	if J <= -65 {
		goto a
	}
c:
	t = g - f
	u = n + f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if v != 1 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K != 47 {
		goto d
	}
	if uint32(i) < uint32(k) {
		goto n
	}
	w = i + 1
	if uint32(w) <= uint32(k+r) {
		goto o
	}
n:
	Fn8594(m, 19598248, 279, 19598388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G0
	j = S - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19578216
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 24
	y = 19578200
	Fn9160(m, 0, j+8, y, j+12, y, 19598176, 113, 19598232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 64
	return
g:
	Fn4273(m, p)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = q
	R = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if R == Q {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	x = i - k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + (x ^ -1)
	z = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z | base.I64_extend_i32_u(b+32)
	Fn8591(m, b+12, 16777217, b+48)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	T = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	P = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(P)
	goto e
f:
	L = m.G0
	d = L - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763090
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19764604
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8672(m, 19631636, 43, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8634(m, n, l, f, g, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != 0 {
		s = c + 12
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e == 0 {
		goto b
	}
	if uint32(e) < uint32(h) {
		goto q
	}
	if h == e {
		goto b
	}
r:
	Fn8634(m, o, h, e, h, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = h - e
	u = o + e
	goto m
q:
	H = int32(*(*int8)(unsafe.Add(a, uint32(o+e))))
	if H < -64 {
		goto r
	}
	goto b
	goto b
}
func Fn9205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, d, p, c, q, r, s, A, e, f, t, B, g, u, C int32
	var D, h, i, v, E, j, w, F, G, k, l, x, H, n, y, I int32
	var o int32
	z = m.G0
	b = z - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&33554432 != 0 {
		goto b
	}
	if p&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(c) < 10 {
		e = 3
		f = c
		goto d
	}
	q = 1
	r = 100
	s = base.I32_div_u_s(c, r)
	A = int32(*(*uint16)(unsafe.Add(a, uint32((c-s*r)&255<<(uint(q)%32))+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(A)
	e = q
	f = s
d:
	if c == 0 {
		goto e
	}
	if f == 0 {
		g = e
		goto f
	}
e:
	t = e + -1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[192]))))
	*(*uint8)(unsafe.Add(a, uint32(b+11+t))) = uint8(B)
	g = t
f:
	u = 1
	C = Fn9165(m, l1, u, u, 0, b+11+g, g^3)
	a = m.M
	o = C
a:
	m.G0 = b + 16
	return o
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = 3
	l = G
g:
	x = 15
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l&x)+uint32(_consts[191]))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+k+-2))) = uint8(H)
	n = k + -1
	y = int32(uint32(l)>>4) & x
	if y != 0 {
		k = n
		l = y
		goto g
	}
	I = Fn9165(m, l1, 1, 20106596, 2, b+14+n+-1, 3-n)
	a = m.M
	o = I
	goto a
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = 3
	i = D
h:
	v = 15
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i&v)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+h+-2))) = uint8(E)
	j = h + -1
	w = int32(uint32(i)>>4) & v
	if w != 0 {
		h = j
		i = w
		goto h
	}
	F = Fn9165(m, l1, 1, 20106596, 2, b+9+j+-1, 3-j)
	a = m.M
	o = F
	goto a
}
func Fn9233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, l, d, n, o, H, p, e, q, f, g, r, s, h, t int32
	var u, v, w, i, x, y, z, A, B, I, C, J, j int32
	var D, K, k, L, E, F, c int64
	G = m.G0
	b = G - 32
	m.G0 = b
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	H = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, d, 20106744, l)
	a = m.M
	if H != 0 {
		j = l
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 8
	D = 32
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	f = e + q
	g = e
	r = p
	k = (K ^ -1) & -9187201950435737472
	s = 1
c:
	if k != 0 {
		w = f
		i = g
		c = k
		goto d
	}
	h = f
	t = g
e:
	u = h + 8
	v = t + -96
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	E = -9187201950435737472
	F = L & E
	if F == E {
		h = u
		t = v
		goto e
	}
	w = u
	i = v
	c = F ^ -9187201950435737472
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + (x-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*12 + -8
	y = 1
	z = s & y
	if z != 0 {
		goto f
	}
	A = 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if z != 0 {
		goto h
	}
	B = 19774836
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4682))<<(uint(D)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(D)%64) | base.I64_extend_i32_u(b+q)
	I = Fn8682(m, d, n, 16777217, b+16)
	a = m.M
	if I != 0 {
		j = y
		goto a
	}
	C = r + -1
	if C != 0 {
		f = w
		g = i
		r = C
		k = (c + -1) & c
		s = 0
		goto c
	}
b:
	J = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, d, 20106745, 1)
	a = m.M
	j = J
a:
	m.G0 = b + 32
	return j
f:
	A = x
	goto g
h:
	B = 1
	goto i
}
func Fn9501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, c, u, aa, f, v, ab, ac, ad, y, z, g, ae, A, B, af int32
	var C, ag, D, E, ah, F, G, H, ai, j, I, J, K, k, l, n int32
	var L, e, o, aj, b, ak, al, p, am, N, O, w, an, ao, ap, aq int32
	var ar, P, q, as, at, au, av, h, Q, R, aw, ax, ay, az, r, S int32
	var aA, T, d, aB, i, s, U, t, aC, V, W, X, Y int32
	var x, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT int64
	_ = ah
	Z = m.G0
	c = Z - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	u = c + 8
	aa = m.G0
	f = aa - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 20193232 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ab&536870912 != 0 {
		goto b
	}
	ac = Fn2627(m, v, 20193232)
	a = m.M
	if ac != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	n = -1
e:
	m.G0 = f + 16
	if n < 0 {
		goto i
	}
	if n == 0 {
		goto j
	}
	L = 8
	e = c + L
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = m.G0
	b = aj - 80
	m.G0 = b
	Fn9706(m, b+L, o)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aD != 1 {
		goto k
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	w = 1
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + 80
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an == 0 {
		goto l
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aL
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = ap
	W = 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
a:
	m.G0 = c + 96
	return
n:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	V = aC
	W = 0
	goto m
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	P = ar + 88
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aq
	if q == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	at = *(*int32)(unsafe.Add(a, _consts[179]))
	if at == 2 {
		goto p
	}
	au = 0
	av = m.G0
	h = av - 16
	m.G0 = h
	Q = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = au
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 95
	aw = *(*int32)(unsafe.Add(a, _consts[179]))
	if aw != 2 {
		goto q
	}
	Fn4273(m, R)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = Q
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if ay == ax {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
p:
	az = *(*int32)(unsafe.Add(a, _consts[182]))
	if as == az {
		goto n
	}
	r = c + 56
	S = 0
	aA = m.G0
	T = 48
	d = aA - T
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(S)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aB)
	Fn11411(m, d+36, d+47)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aP
	m.G0 = d + T
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t = c + 56
	aQ = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	goto a
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ad != 20225472 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if y != -1 {
		H = y
		goto h
	}
s:
	z = Fn2165(m, l2)
	a = m.M
	if z != -1 {
		H = z
		goto h
	}
	g = Fn4125(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g+4)))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if ae == A {
		goto t
	}
	Fn4105(m, g)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	n = -1
	goto e
h:
	ai = Fn1781(m, l1, l2, H, f+12)
	a = m.M
	if ai != -3 {
		goto u
	}
	k = 0
	l = -1
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	n = l
	goto e
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 20193232 {
		goto v
	}
	D = 17036955
	E = A
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	ah = Fn4103(m, E, D, f)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
v:
	af = Fn2627(m, B, 20193232)
	a = m.M
	if af != 0 {
		goto x
	}
	C = 17036996
y:
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	D = C
	E = ag
	goto w
x:
	C = 17036955
	goto y
u:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		I = 0
		k = I
		l = I
		goto d
	}
	J = 1
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		k = j
		l = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	k = j
	l = J
	goto d
z:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8600(m, 20089860, 55, b+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if !(4294967295 < uint64(x)) {
		*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(x)
		w = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 64
	ak = Fn8815(m, b+8, 19642000, 38)
	a = m.M
	if ak != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	p = Fn12722(m, 12)
	a = m.M
	if p == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	aI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(p))) = aI
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	O = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(N)
	w = O
	goto f
o:
	i = c + 56
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto B
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11406(m, h+4)
	a = m.M
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	goto r
}
func Fn9559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, k, d, z, l, e, b, A, n, o, i, p, B, f, q int32
	var C, c, g, r, s, t, u, v, w, D, h, E, j int32
	_ = x
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = k
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if z != 4735 {
		goto g
	}
	l = d
h:
	e = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if e != 0 {
		goto i
	}
	n = 0
	o = 4735
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		f = i
		goto b
	}
	if i == 0 {
		p = o
		goto c
	}
	f = i
b:
	if f != 0 {
		j = f
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = C
k:
	if c != -1 {
		goto l
	}
	j = 0
d:
	*(*int32)(unsafe.Add(a, _consts[180])) = y
	return j
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q != 0 {
		d = q
		goto f
	}
	goto e
c:
	B = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = B
	goto b
m:
	if b == 0 {
		goto e
	}
	p = b
	goto c
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if A&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto j
i:
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == 4735 {
		l = e
		goto h
	}
	goto n
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		goto p
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		h = t
		goto a
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u == 0 {
		goto q
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		h = v
		goto a
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w != 0 {
		goto r
	}
	h = 0
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E + -1
	j = h
	goto d
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == c {
		goto s
	}
	r = g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r
	if g != c {
		c = g
		goto k
	}
	goto o
s:
	r = c + 1
	goto t
r:
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	h = D
	goto a
}
func Fn9652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, a, c, g, j, f, e, k, l, n, h, o, p, q, r, d int32
	var s int32
	i = m.G0
	a = i - 16
	m.G0 = a
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c&g)+uint32(_consts[193]))))
	*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(j)
	f = int32(uint32(c) >> (uint(g) % 32))
	e = base.I32_clz(f) + -24
	if f != 0 {
		k = int32(*(*uint8)(unsafe.Add(b, uint32(f&1)+uint32(_consts[193]))))
		*(*uint8)(unsafe.Add(b, uint32(a)+14)) = uint8(k)
		if e != 7 {
			l = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c)>>2)&1)+uint32(_consts[193]))))
			*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(l)
			if e != 6 {
				n = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c)>>3)&1)+uint32(_consts[193]))))
				*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(n)
				if e != 5 {
					h = 4
					o = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c)>>(uint(h)%32))&1)+uint32(_consts[193]))))
					*(*uint8)(unsafe.Add(b, uint32(a)+11)) = uint8(o)
					if e != h {
						p = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c)>>5)&1)+uint32(_consts[193]))))
						*(*uint8)(unsafe.Add(b, uint32(a)+10)) = uint8(p)
						if e != 3 {
							q = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c)>>6)&1)+uint32(_consts[193]))))
							*(*uint8)(unsafe.Add(b, uint32(a)+9)) = uint8(q)
							if e != 2 {
								r = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c)>>7))+uint32(_consts[193]))))
								*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(r)
								d = a + 8
							} else {
								d = a + 9
							}
						} else {
							d = a + 10
						}
					} else {
						d = a + 11
					}
				} else {
					d = a + 12
				}
			} else {
				d = a + 13
			}
		} else {
			d = a + 14
		}
	} else {
		d = a + 15
	}
	s = Fn9165(m, l1, 1, 19641963, 2, d, (9-e)&255)
	b = m.M
	m.G0 = a + 16
	return s
}
func Fn9716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, d, h, u, v, w, i, j, k, e, l, n, o, f, p int32
	var x, y, c, z int32
	var q, g, r, s, A int64
	_ = u
	t = m.G0
	b = t - 64
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	d = Fn12723(m, 3)
	a = m.M
	if d == 0 {
		goto c
	}
	h = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(v)
	w = int32(*(*uint16)(unsafe.Add(a, _consts[195])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(w)
d:
	m.G0 = b + 64
	return
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto d
c:
	Fn8571(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if -1 < l1 {
		goto e
	}
	i = 20102501
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = base.I32_div_s(l1, int32(3600))
	if l1 < -3599 {
		goto g
	}
	k = j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	e = 60
	l = base.I32_div_s(l1, e)
	n = base.I32_rem_s(l, e)
	o = n >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n ^ o - o
	q = 32
	g = base.I64_extend_i32_u(int32(4664)) << (uint(q) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g | base.I64_extend_i32_u(b+24)
	r = base.I64_extend_i32_u(b + 16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(q)%64) | r
	Fn8591(m, b+4, 19595019, b+32)
	a = m.M
	f = l1 - l*e
	if f == 0 {
		goto a
	}
	p = f >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f ^ p - p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g | r
	x = Fn8682(m, b+4, 19618064, 19595037, b+32)
	a = m.M
	if x == 0 {
		goto a
	}
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(c))) = 19595047
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	s = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19595084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 19630216
	goto f
g:
	k = 0 - j
	goto h
}
func Fn9765(m *base.Module, l0 int32) {
	a := m.M
	var b, r, s, g, h, c, t, u, i, j, d, v, w, k, l, e int32
	var x, y, n, o, f, z, A, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[180]))
	if r < s {
		goto f
	}
	Fn8601(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	if t < u {
		goto g
	}
	Fn8601(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto c
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[180]))
	if v < w {
		goto h
	}
	Fn8601(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto d
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	if x < y {
		goto i
	}
	Fn8601(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
		goto e
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[180]))
	if z < A {
		goto j
	}
	Fn8601(m, f)
	a = m.M
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
e:
	return
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
	goto e
}
func Fn9766(m *base.Module, l0 int32) {
	a := m.M
	var b, r, s, g, h, c, t, u, i, j, d, v, w, k, l, e int32
	var x, y, n, o, f, z, A, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[180]))
	if r < s {
		goto f
	}
	Fn8601(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	if t < u {
		goto g
	}
	Fn8601(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[180]))
	if v < w {
		goto h
	}
	Fn8601(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	if x < y {
		goto i
	}
	Fn8601(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[180]))
	if z < A {
		goto j
	}
	Fn8601(m, f)
	a = m.M
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
e:
	return
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
	goto e
}
func Fn9807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, l, d, n, o, H, p, e, q, f, g, r, s, h, t int32
	var u, v, w, i, x, y, z, A, B, I, C, J, j int32
	var D, K, k, L, E, F, c int64
	G = m.G0
	b = G - 32
	m.G0 = b
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	H = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, d, 20106744, l)
	a = m.M
	if H != 0 {
		j = l
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 8
	D = 32
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	f = e + q
	g = e
	r = p
	k = (K ^ -1) & -9187201950435737472
	s = 1
c:
	if k != 0 {
		w = f
		i = g
		c = k
		goto d
	}
	h = f
	t = g
e:
	u = h + 8
	v = t + -96
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	E = -9187201950435737472
	F = L & E
	if F == E {
		h = u
		t = v
		goto e
	}
	w = u
	i = v
	c = F ^ -9187201950435737472
d:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + (x-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*12 + -8
	y = 1
	z = s & y
	if z != 0 {
		goto f
	}
	A = 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if z != 0 {
		goto h
	}
	B = 19774836
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4767))<<(uint(D)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(D)%64) | base.I64_extend_i32_u(b+q)
	I = Fn8682(m, d, n, 16777217, b+16)
	a = m.M
	if I != 0 {
		j = y
		goto a
	}
	C = r + -1
	if C != 0 {
		f = w
		g = i
		r = C
		k = (c + -1) & c
		s = 0
		goto c
	}
b:
	J = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, d, 20106745, 1)
	a = m.M
	j = J
a:
	m.G0 = b + 32
	return j
f:
	A = x
	goto g
h:
	B = 1
	goto i
}
func Fn9928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, o, c, p, q, r, z, d, e, s, A, f, t, B, C int32
	var g, h, u, D, i, v, E, F, j, k, w, G, l, x, H, n int32
	y = m.G0
	b = y - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o&33554432 != 0 {
		goto b
	}
	if o&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 10 {
		d = 3
		e = c
		goto d
	}
	p = 1
	q = 100
	r = base.I32_div_u_s(c, q)
	z = int32(*(*uint16)(unsafe.Add(a, uint32((c-r*q)&255<<(uint(p)%32))+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(z)
	d = p
	e = r
d:
	if c == 0 {
		goto e
	}
	if e == 0 {
		f = d
		goto f
	}
e:
	s = d + -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[192]))))
	*(*uint8)(unsafe.Add(a, uint32(b+11+s))) = uint8(A)
	f = s
f:
	t = 1
	B = Fn9165(m, l1, t, t, 0, b+11+f, f^3)
	a = m.M
	n = B
a:
	m.G0 = b + 16
	return n
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j = 3
	k = F
g:
	w = 15
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k&w)+uint32(_consts[191]))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+j+-2))) = uint8(G)
	l = j + -1
	x = int32(uint32(k)>>4) & w
	if x != 0 {
		j = l
		k = x
		goto g
	}
	H = Fn9165(m, l1, 1, 20106596, 2, b+14+l+-1, 3-l)
	a = m.M
	n = H
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = 3
	h = C
h:
	u = 15
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h&u)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+g+-2))) = uint8(D)
	i = g + -1
	v = int32(uint32(h)>>4) & u
	if v != 0 {
		g = i
		h = v
		goto h
	}
	E = Fn9165(m, l1, 1, 20106596, 2, b+9+i+-1, 3-i)
	a = m.M
	n = E
	goto a
}
func Fn10087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, f, g, c, h, i, j, k, l, s, e, d, t int32
	var u, v, w, x, n, o, y int32
	var z, A, B int64
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if r&16 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = f + 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
d:
	c = Fn12723(m, 8)
	a = m.M
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
a:
	m.G0 = b + 48
	return
e:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	k = Fn3114(m, l1, b+44)
	a = m.M
	if k != 0 {
		goto g
	}
	l = b + 8
	s = m.G0
	e = s - 16
	m.G0 = e
	d = Fn4125(m)
	a = m.M
	if d == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, _consts[179]))
	if u == 2 {
		goto i
	}
	Fn8564(m, e+15)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, _consts[182]))
	if t == v {
		goto j
	}
	Fn8565(m, l, d)
	a = m.M
k:
	m.G0 = e + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = B
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	Fn8570(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8566(m, l)
	a = m.M
	goto k
}
func Fn10099(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, w, ab, d, x, ac, ad, ae, y, z, f, af, A, B, ag int32
	var C, ah, D, E, ai, F, G, H, aj, j, I, J, K, n, o, p int32
	var e, g, ak, q, al, k, r, am, an, ao, l, ap, aq, ar, L, s int32
	var as, at, au, av, h, N, O, aw, ax, ay, az, t, P, aA, Q, c int32
	var aB, i, u, R, v, S, T int32
	var U, aC, aD, aE, V float64
	var aF, aG, aH, aI, W, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var X, Y, Z int64
	_ = ai
	aa = m.G0
	b = aa - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	w = b + 8
	ab = m.G0
	d = ab - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 20193232 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if ac&536870912 != 0 {
		goto b
	}
	ad = Fn2627(m, x, 20193232)
	a = m.M
	if ad != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	p = -1
f:
	m.G0 = d + 16
	if p < 0 {
		goto i
	}
	if p == 0 {
		goto j
	}
	e = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = m.G0
	q = ak - 48
	m.G0 = q
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if al == 20182860 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	if 1073741823 < k {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = k + 1
	if k == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = k
	if k != 0 {
		goto c
	}
	Fn2144(m, 20182860)
	a = m.M
c:
	U = Fn1341(m, g)
	a = m.M
	if base.F64_eq(U, float64(-1)) != 0 {
		goto l
	}
m:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = U
n:
	W = 0
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	m.G0 = q + 48
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap == 0 {
		goto p
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aK
	aD = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Y = 1
	V = aD
	Z = aL
q:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
a:
	m.G0 = b + 96
	return
r:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+16))
	Y = 0
	V = aE
	Z = 1
	goto q
j:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto a
i:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	L = ar + 88
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	if s == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	at = *(*int32)(unsafe.Add(a, _consts[179]))
	if at == 2 {
		goto t
	}
	au = 0
	av = m.G0
	h = av - 16
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = au
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 95
	aw = *(*int32)(unsafe.Add(a, _consts[179]))
	if aw != 2 {
		goto u
	}
	Fn4273(m, O)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = N
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if ay == ax {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
t:
	az = *(*int32)(unsafe.Add(a, _consts[182]))
	if as == az {
		goto r
	}
	t = b + 56
	P = 0
	aA = m.G0
	Q = 48
	c = aA - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aB)
	Fn11411(m, c+36, c+47)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aP
	m.G0 = c + Q
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	v = b + 56
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	goto a
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ae != 20225472 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if y != -1 {
		H = y
		goto h
	}
w:
	z = Fn2165(m, l2)
	a = m.M
	if z != -1 {
		H = z
		goto h
	}
	f = Fn4125(m)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if af == A {
		goto x
	}
	Fn4105(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	p = -1
	goto f
h:
	aj = Fn1781(m, l1, l2, H, d+12)
	a = m.M
	if aj != -3 {
		goto y
	}
	n = 0
	o = -1
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	p = o
	goto f
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 20193232 {
		goto z
	}
	D = 17036955
	E = A
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	ai = Fn4103(m, E, D, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
z:
	ag = Fn2627(m, B, 20193232)
	a = m.M
	if ag != 0 {
		goto B
	}
	C = 17036996
C:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	D = C
	E = ah
	goto A
B:
	C = 17036955
	goto C
y:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		I = 0
		n = I
		o = I
		goto e
	}
	J = 1
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		n = j
		o = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	n = j
	o = J
	goto e
l:
	r = Fn4125(m)
	a = m.M
	if r == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	an = *(*int32)(unsafe.Add(a, _consts[179]))
	if an == 2 {
		goto D
	}
	Fn8564(m, q+47)
	a = m.M
D:
	ao = *(*int32)(unsafe.Add(a, _consts[182]))
	if am != ao {
		goto E
	}
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aC = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aC
	goto n
E:
	l = q + 8
	Fn8565(m, l, r)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	W = 1
	goto o
s:
	i = b + 56
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto F
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11406(m, h+4)
	a = m.M
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(R)
	goto v
}
func Fn10112(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, d, l, B, c, C, p, D, E, q, h, F, G, H, I, e int32
	var r, s, J, K, L, N, i, t, O, u, b, P, v, f, j, w int32
	var k, Q, g, n, x, R, S, T, y, z, o int32
	var U, V, W, X, Y, Z, aa, ab, ac int64
	A = m.G0
	d = A - 48
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == B {
		o = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 8
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	p = Fn2153(m, C)
	a = m.M
	if p != 0 {
		o = p
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	q = E + 88
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if h == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, _consts[179]))
	if G == 2 {
		goto e
	}
	H = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = H
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 47
	J = *(*int32)(unsafe.Add(a, _consts[179]))
	if J != 2 {
		goto f
	}
	Fn4273(m, s)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = r
	L = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if L == K {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
e:
	N = *(*int32)(unsafe.Add(a, _consts[182]))
	if F == N {
		goto g
	}
	i = d + 8
	t = 0
	O = m.G0
	u = 48
	b = O - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(P)
	Fn11411(m, b+36, b+47)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = X
	m.G0 = b + u
h:
	k = d + 8
	Y = *(*int64)(unsafe.Add(a, uint32(c)))
	if Y == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 0 {
		goto j
	}
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if R != 0 {
		Fn12726(m, n)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
	o = 0
b:
	m.G0 = d + 48
	return o
g:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = 8
	f = d + v
	j = Fn12722(m, v)
	a = m.M
	if j != 0 {
		goto k
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, e+4)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	goto h
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[180]))
	if !(S < T) {
		Fn8601(m, g)
		a = m.M
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
}
func Fn10132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, O, b, P, Q, q, R, S, g, r, s, T, U, V, W, t int32
	var X, Y, Z, u, aa, ab, h, v, w, ac, ad, ae, af, x, ag, e int32
	var ah, ai, y, aj, c, z, i, ak, j, al, am, an, ao, k, ap, aq int32
	var A, B, C, ar, D, f, as, E, at, d, F, l, au, n, av, aw int32
	var ax, ay, o, az, aA, G, H, I, aB, aC, p, J, K, L int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	_, _ = N, X
	N = 0
	O = m.G0
	b = O - 96
	m.G0 = b
	aD = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aD
	P = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if P == 2 {
		t = 20507028
		goto f
	}
	Q = 20507024
	q = b + 48
	R = 0
	S = m.G0
	g = S - 32
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = R
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = T
	aE = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aE
	U = *(*int32)(unsafe.Add(a, _consts[197]))
	if U != 2 {
		goto g
	}
	Fn4273(m, s)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = r
	W = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if W == V {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = g + 32
	t = 20507028
f:
	X = 0
	aF = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	Y = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if Y == 2 {
		x = 20507044
		goto h
	}
	Z = 20507040
	u = b + 48
	aa = 0
	ab = m.G0
	h = ab - 32
	m.G0 = h
	v = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = aa
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	ac = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ac
	aG = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aG
	ad = *(*int32)(unsafe.Add(a, _consts[199]))
	if ad != 2 {
		goto i
	}
	Fn4273(m, w)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = v
	af = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if af == ae {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = h + 32
	x = 20507044
h:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	e = b + 48
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	y = 0
	aj = m.G0
	c = aj - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	z = Fn1799(m, ah, ai, c+44)
	a = m.M
	if z < y {
		goto j
	}
	if z == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, i)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak == 0 {
		goto l
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aK
	A = 1
m:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	m.G0 = c + 96
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ar != 1 {
		goto n
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
o:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	L = 1
p:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	m.G0 = b + 96
	return
g:
	Fn8670(m, Q, g+8)
	a = m.M
	goto c
i:
	Fn8670(m, Z, h+8)
	a = m.M
	goto d
q:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aq)
	A = 0
	goto m
k:
	ap = 512
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ap)
	goto a
j:
	j = Fn4125(m)
	a = m.M
	if j == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, _consts[179]))
	if am == 2 {
		goto s
	}
	Fn8564(m, c+95)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, _consts[182]))
	if al == an {
		goto q
	}
	Fn8565(m, c+56, j)
	a = m.M
t:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ao)
	k = c + 56
	aL = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
	goto a
r:
	Fn8566(m, c+56)
	a = m.M
	goto t
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if D != 2 {
		p = D
		goto e
	}
	if l2 == 0 {
		p = 2
		goto e
	}
	f = b + 8
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = 0
	at = m.G0
	d = at - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	F = Fn1799(m, as, ag, d+44)
	a = m.M
	if F < E {
		goto u
	}
	if F == 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, l)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au == 0 {
		goto w
	}
	aT = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aW
	G = 1
x:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	m.G0 = d + 96
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aB != 0 {
		goto o
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	p = aC
e:
	J = 0
	if p&255 == 2 {
		goto y
	}
	K = p
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(K)
	L = J
	goto p
A:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aA)
	G = 0
	goto x
v:
	az = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(az)
	goto b
u:
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, _consts[179]))
	if aw == 2 {
		goto C
	}
	Fn8564(m, d+95)
	a = m.M
C:
	ax = *(*int32)(unsafe.Add(a, _consts[182]))
	if av == ax {
		goto A
	}
	Fn8565(m, d+56, n)
	a = m.M
D:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ay)
	o = d + 56
	aX = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0
	goto b
B:
	Fn8566(m, d+56)
	a = m.M
	goto D
y:
	K = J
	goto z
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var r, H, c, d, I, e, s, J, t, K, u, v, L, w, i, N int32
	var O, P, j, p, x, Q, h, y, R, S, z, T, A, U, V, B int32
	var k, W, X, Y, Z, f, C, D, aa, ab, ac, ad, l, E, ae, F int32
	var b, af, g, n, G, o, q int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	_ = K
	r = 0
	H = m.G0
	c = H - 96
	m.G0 = c
	d = c + 8
	I = m.G0
	e = I - 48
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[200]))
	if s == r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	p = r
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	m.G0 = e + 48
	x = 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != x {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	q = x
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = c + 96
	return
e:
	J = *(*int32)(unsafe.Add(a, _consts[200]))
	if J != 0 {
		goto c
	}
	t = Fn882(m, 16987679, 1)
	a = m.M
	if t == 0 {
		goto c
	}
	K = 0
	u = *(*int32)(unsafe.Add(a, _consts[200]))
	if u != 0 {
		goto g
	}
	v = t
h:
	*(*int32)(unsafe.Add(a, _consts[200])) = v
c:
	L = 0
	w = *(*int32)(unsafe.Add(a, _consts[200]))
	if w == L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	p = 0
	goto a
g:
	v = u
	goto h
i:
	i = Fn4125(m)
	a = m.M
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, _consts[179]))
	if O == 2 {
		goto k
	}
	Fn8564(m, e+47)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, _consts[182]))
	if N == P {
		goto l
	}
	Fn8565(m, e+8, i)
	a = m.M
m:
	j = e + 8
	ag = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	p = 1
	goto a
l:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8566(m, e+8)
	a = m.M
	goto m
n:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = 255
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if l8 != 0 {
		goto o
	}
	z = 20198636
p:
	T = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2&h, l3&h, l4&h, l5&h, l6&h, l7, z, T)
	a = m.M
	if A == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	q = 0
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(l8)))
	z = S
	goto p
q:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	B = V + 88
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	if k == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, _consts[179]))
	if X == 2 {
		goto s
	}
	Y = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = Y
	D = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 95
	aa = *(*int32)(unsafe.Add(a, _consts[179]))
	if aa != 2 {
		goto t
	}
	Fn4273(m, D)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = C
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if ac == ab {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 16
s:
	ad = *(*int32)(unsafe.Add(a, _consts[182]))
	if W == ad {
		goto n
	}
	l = c + 56
	E = 0
	ae = m.G0
	F = 48
	b = ae - F
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(E)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(af)
	Fn11411(m, b+36, b+47)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = ar
	m.G0 = b + F
u:
	o = c + 56
	as = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	q = 1
	goto b
r:
	g = c + 56
	n = Fn12722(m, 8)
	a = m.M
	if n != 0 {
		goto v
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11406(m, f+4)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765396
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	goto u
}
func Fn10169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, p, K, e, s, L, g, t, N, u, O, v, w, P int32
	var x, j, Q, R, S, k, q, T, U, V, f, y, W, h, z, X int32
	var A, Y, B, C, Z, D, l, aa, ab, ac, n, r, ad, ae, o, i int32
	var af, ag, E, F, ah, ai, aj, ak, c, al, d int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, G, ay, az, aA int64
	var aB, H int64
	_, _ = O, Y
	I = m.G0
	b = I - 80
	m.G0 = b
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if J != 1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = b + 8
	s = 0
	L = m.G0
	g = L - 48
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, _consts[200]))
	if t == s {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	q = s
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	m.G0 = g + 48
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 1 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if K == V {
		goto j
	}
	f = b + 8
	y = 0
	W = m.G0
	h = W - 48
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, _consts[200]))
	if z == y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	r = y
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	m.G0 = h + 48
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad == 1 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = i + 1
	if i == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
a:
	Fn8852(m, l0, l1+4)
	a = m.M
d:
	m.G0 = b + 80
	return
l:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	al = m.G0
	d = al - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	H = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ak = m.G0
	c = ak - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	G = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(G)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(G)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+2))
	*(*int32)(unsafe.Add(a, uint32(l0)+2)) = aj
	goto d
h:
	N = *(*int32)(unsafe.Add(a, _consts[200]))
	if N != 0 {
		goto e
	}
	u = Fn882(m, 16987679, 1)
	a = m.M
	if u == 0 {
		goto e
	}
	O = 0
	v = *(*int32)(unsafe.Add(a, _consts[200]))
	if v != 0 {
		goto m
	}
	w = u
n:
	*(*int32)(unsafe.Add(a, _consts[200])) = w
e:
	P = 0
	x = *(*int32)(unsafe.Add(a, _consts[200]))
	if x == P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	q = 0
	goto b
m:
	w = v
	goto n
o:
	j = Fn4125(m)
	a = m.M
	if j == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, _consts[179]))
	if R == 2 {
		goto q
	}
	Fn8564(m, g+47)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, _consts[182]))
	if Q == S {
		goto r
	}
	Fn8565(m, g+8, j)
	a = m.M
s:
	k = g + 8
	am = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ap
	q = 1
	goto b
r:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8566(m, g+8)
	a = m.M
	goto s
j:
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(af)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(p)+15)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ag)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p)+13)))
	F = 8
	ah = E<<(uint(F)%32) | int32(uint32(E)>>(uint(F)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ah)
	goto d
k:
	X = *(*int32)(unsafe.Add(a, _consts[200]))
	if X != 0 {
		goto f
	}
	A = Fn882(m, 16987679, 1)
	a = m.M
	if A == 0 {
		goto f
	}
	Y = 0
	B = *(*int32)(unsafe.Add(a, _consts[200]))
	if B != 0 {
		goto t
	}
	C = A
u:
	*(*int32)(unsafe.Add(a, _consts[200])) = C
f:
	Z = 0
	D = *(*int32)(unsafe.Add(a, _consts[200]))
	if D == Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	r = 0
	goto c
t:
	C = B
	goto u
v:
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, _consts[179]))
	if ab == 2 {
		goto x
	}
	Fn8564(m, h+47)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, _consts[182]))
	if aa == ac {
		goto y
	}
	Fn8565(m, h+8, l)
	a = m.M
z:
	n = h + 8
	aq = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	r = 1
	goto c
y:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8566(m, h+8)
	a = m.M
	goto z
}
func Fn10320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, d, h, r, e, i, c, f, j, s, t, u, k, l, g int32
	var n, o, p int32
	var v, w, x, y, z, A, B, C int64
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn10267(m, b, r+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == -1 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 48
	return
e:
	Fn8672(m, 19631636, 43, 19580992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 1 {
		p = e
		goto c
	}
	c = e
	f = h + 4
	j = d<<2 + -4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn10267(m, b, s+8, b+44, l3)
	a = m.M
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	if t < u {
		goto h
	}
	Fn8601(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	p = g
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
i:
	o = j + -4
	if o != 0 {
		c = g
		f = f + 4
		j = o
		goto g
	}
	goto d
	goto d
}
func Fn10548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, d, h, r, e, i, c, f, j, s, t, u, k, l, g int32
	var n, o, p int32
	var v, w, x, y, z, A, B, C int64
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn10249(m, b, r+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == -1 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 48
	return
e:
	Fn8672(m, 19631636, 43, 19580992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 1 {
		p = e
		goto c
	}
	c = e
	f = h + 4
	j = d<<2 + -4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn10267(m, b, s+8, b+44, l3)
	a = m.M
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	if t < u {
		goto h
	}
	Fn8601(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	p = g
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
i:
	o = j + -4
	if o != 0 {
		c = g
		f = f + 4
		j = o
		goto g
	}
	goto d
	goto d
}
func Fn10561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, U, h, i, j, V, W, k, l, n, x, y, z, A, B, o int32
	var C, D, E, F, c, p, d, e, G, H, X, Y, I, Z, aa, q int32
	var r, s, ab, ac, t, u, v, J, K, L, N, O, w, P, Q, ad int32
	var ae, R, S, af, f, T, b int32
	g = 0
	if l3 == g {
		b = g
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = l3 << 5
e:
	j = l2 + i
	V = *(*int32)(unsafe.Add(a, uint32(j+-24)))
	if V != h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+-28)))
	k = 0
	if h == k {
		o = k
		goto c
	}
	l = W
	n = U
	x = h
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != z {
		goto h
	}
	A = 1
	B = x + -1
	if B != 0 {
		l = l + A
		n = n + A
		x = B
		goto g
	}
	o = k
c:
	if o == 0 {
		goto i
	}
f:
	C = i + -32
	if C != 0 {
		i = C
		goto e
	}
	b = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	return
i:
	D = j + -16
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E != 0 {
		goto j
	}
	b = D
	goto a
h:
	o = y - z
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = F
	p = D
k:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(p+4)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if G < d {
		goto l
	}
	H = 3
m:
	switch H + -6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		b = d
		goto a
	}
p:
	b = f
	goto a
b:
	T = c + 16
	if T != F+E<<4 {
		c = T
		p = f
		goto k
	}
	goto p
q:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(S) <= uint32(R+-1) {
		b = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = af + (S-R)<<4
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(ad) <= uint32(Q) {
		b = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = ae + Q<<4
	goto b
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 0 {
		b = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if I == 0 {
		b = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = I << 5
s:
	s = Z + r
	ab = *(*int32)(unsafe.Add(a, uint32(s+-24)))
	if ab != q {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	t = 0
	if q == t {
		w = t
		goto d
	}
	u = ac
	v = aa
	J = q
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K != L {
		goto v
	}
	N = 1
	O = J + -1
	if O != 0 {
		u = u + N
		v = v + N
		J = O
		goto u
	}
	w = t
d:
	if w == 0 {
		goto w
	}
t:
	P = r + -32
	if P != 0 {
		r = P
		goto s
	}
	b = d
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	switch X {
	default:
		b = d
		goto a
	case 1:
		goto r
	case 2:
		goto q
	}
l:
	H = G ^ -2147483648
	goto m
w:
	f = s + -16
	goto b
v:
	w = K - L
	goto d
}
func Fn10653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, k, d, z, l, e, b, A, n, o, i, p, B, f, q int32
	var C, c, g, r, s, t, u, v, w, D, h, E, j int32
	_ = x
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = k
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if z != 4906 {
		goto g
	}
	l = d
h:
	e = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if e != 0 {
		goto i
	}
	n = 0
	o = 4906
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		f = i
		goto b
	}
	if i == 0 {
		p = o
		goto c
	}
	f = i
b:
	if f != 0 {
		j = f
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	c = C
k:
	if c != -1 {
		goto l
	}
	j = 0
d:
	*(*int32)(unsafe.Add(a, _consts[180])) = y
	return j
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q != 0 {
		d = q
		goto f
	}
	goto e
c:
	B = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = B
	goto b
m:
	if b == 0 {
		goto e
	}
	p = b
	goto c
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if A&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto j
i:
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == 4906 {
		l = e
		goto h
	}
	goto n
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if s == 0 {
		goto p
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		h = t
		goto a
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if u == 0 {
		goto q
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		h = v
		goto a
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if w != 0 {
		goto r
	}
	h = 0
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = E + -1
	j = h
	goto d
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g == c {
		goto s
	}
	r = g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = r
	if g != c {
		c = g
		goto k
	}
	goto o
s:
	r = c + 1
	goto t
r:
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	h = D
	goto a
}
func Fn10705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, d, h, r, e, i, c, j, f, s, t, u, k, l, g int32
	var n, o, p int32
	var v, w, x, y, z, A, B, C int64
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn10592(m, b, r+8, l2, l3, l4)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == -1 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 48
	return
e:
	Fn8672(m, 19631636, 43, 19580992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 1 {
		p = e
		goto c
	}
	c = e
	j = d<<2 + -4
	f = h + 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn10267(m, b, s+8, b+44, l4)
	a = m.M
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	if t < u {
		goto h
	}
	Fn8601(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	p = g
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
i:
	o = j + -4
	if o != 0 {
		c = g
		j = o
		f = f + 4
		goto g
	}
	goto d
	goto d
}
func Fn10770(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, l, p, q, r, s, E, c, t, f, u, e, F, G, v int32
	var w, h, H, k, n, I, o, x, J, K, d, y, z, i, g, L int32
	var A, B, N, j, O, C int32
	var P, Q, R, S, T, U, V, W int64
	D = m.G0
	b = D - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(p) < uint32(r) {
		goto d
	}
	s = r
e:
	if uint32(s) <= uint32(l) {
		C = 0
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = *(*int32)(unsafe.Add(a, uint32(E+l<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F != u {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+28))
	v = G + 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(w) < uint32(v) {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != -1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		j = c
		goto a
	}
	Fn2144(m, c)
	a = m.M
	j = c
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + 1
	C = j
f:
	m.G0 = b + 80
	return C
d:
	s = p
	goto e
i:
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h != 0 {
		goto l
	}
	n = 1
b:
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
m:
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = Fn12722(m, 72)
	a = m.M
	if d != 0 {
		y = -1
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = y
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(d))) = y
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
		goto j
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = Fn12722(m, h)
	a = m.M
	if k == 0 {
		goto n
	}
	if h == 0 {
		n = k
		goto b
	}
	base.MemoryCopy(m, k, H, h)
	n = k
	goto b
k:
	g = b + 48
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = S
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N == -1 {
		goto o
	}
	Fn9637(m, f)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = W
	j = 0
	goto a
}
func Fn10885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, d, h, r, e, i, c, f, j, s, t, u, k, l, g int32
	var n, o, p int32
	var v, w, x, y, z, A, B, C int64
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn10252(m, b, r+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == -1 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 48
	return
e:
	Fn8672(m, 19631636, 43, 19580992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 1 {
		p = e
		goto c
	}
	c = e
	f = h + 4
	j = d<<2 + -4
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn10267(m, b, s+8, b+44, l3)
	a = m.M
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	if t < u {
		goto h
	}
	Fn8601(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	p = g
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
i:
	o = j + -4
	if o != 0 {
		c = g
		f = f + 4
		j = o
		goto g
	}
	goto d
	goto d
}
func Fn10936(m *base.Module, l0 int32) {
	a := m.M
	var n, f, o, g, J, p, q, K, L, N, r, O, P, h, Q, R int32
	var S, T, e, i, s, U, t, u, v, w, x, y, V, j, k, z int32
	var A, B, W, X, Y, C, Z, b, aa, ab, ac, D, d, E, F, G int32
	var H, I, ad, ae, af, l, ag, c int32
	_, _ = U, ad
	n = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if f == 0 {
		goto f
	}
	o = -4
	g = l0 + o
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	p = J & o
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	q = f + 4
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = K&3 | p
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	r = N + 3824
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = O + -1
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P & 1
f:
	h = *(*int32)(unsafe.Add(a, _consts[180]))
	if h <= -1 {
		goto g
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = h + 1
	R = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if R == Q {
		goto h
	}
	S = 0
	T = m.G0
	e = T - 16
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if i == 1 {
		goto i
	}
	s = i
j:
	*(*uint8)(unsafe.Add(a, _consts[181])) = uint8(s)
	if i != 1 {
		goto a
	}
	U = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[202])))
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(t)
	if t == u {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[203]))
	if w == v {
		goto l
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[204]))
	V = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, _consts[205])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[203])) = x
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(x)
	j = v
m:
	k = *(*int32)(unsafe.Add(a, uint32(y+j)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	B = j + 4
	if w<<2 != B {
		j = B
		goto m
	}
	if V == 0 {
		goto a
	}
	Fn12725(m, y)
	a = m.M
a:
	m.G0 = e + 16
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		Fn12726(m, Y)
		a = m.M
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if uint32(C) < 2 {
		goto b
	}
	switch C + -2 {
	default:
	case 1:
		goto n
	}
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20103324
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20103384
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = m.G0
	l = af - 16
	m.G0 = l
	if h != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, l+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	s = S
	goto j
l:
	W = 0
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(W)
	goto a
k:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = *(*int32)(unsafe.Add(a, _consts[201]))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[201])) = D + 1
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if E == 0 {
		goto o
	}
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, _consts[201]))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, _consts[201])) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, 20217688)
	a = m.M
e:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = ae + -1
	return
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ab == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn12726(m, ac)
	a = m.M
	goto b
q:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, e, I, J, p, K, L, N, c, O, P, q, Q, R, S, h int32
	var r, s, d, n, T, U, V, t, u, W, o, X, Y, v, i, Z int32
	var aa, ab, ac, f, w, x, ad, ae, af, ag, j, y, ah, z, b, ai int32
	var A, g, k, B, l, C, D, E, F int32
	var aj, ak, al, am, an, ao, ap, aq, G int64
	H = m.G0
	e = H - 48
	m.G0 = e
	if -1 < l3 {
		goto h
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, J, 16907809)
	a = m.M
	c = I
a:
	if c == 0 {
		goto i
	}
	if l4 == 0 {
		goto j
	}
	if -1 < l5 {
		goto k
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, P, 16907809)
	a = m.M
	h = O
b:
	if h != 0 {
		d = h
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l2 != 0 {
		p = 0
		K = Fn3050(m, l2, l3, 1, p, p)
		a = m.M
		c = K
		goto a
	}
	if l3 == 0 {
		c = 20275416
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, N, 16907861)
	a = m.M
	c = L
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if T&32 != 0 {
		goto m
	}
	if n == 20193232 {
		goto n
	}
	U = Fn2627(m, n, 20193232)
	a = m.M
	if U == 0 {
		goto o
	}
n:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, V, 16792923)
	a = m.M
	o = -1
d:
	if -1 < o {
		G = 0
		goto p
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Y + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	if i == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, _consts[179]))
	if aa == 2 {
		goto r
	}
	ab = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = ab
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	ad = *(*int32)(unsafe.Add(a, _consts[179]))
	if ad != 2 {
		goto s
	}
	Fn4273(m, x)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = w
	af = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if af == ae {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = f + 16
r:
	ag = *(*int32)(unsafe.Add(a, _consts[182]))
	if Z == ag {
		goto l
	}
	j = e + 8
	y = 0
	ah = m.G0
	z = 48
	b = ah - z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(y)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ai)
	Fn11411(m, b+36, b+47)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = am
	m.G0 = b + z
t:
	l = e + 8
	an = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	G = 1
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	m.G0 = e + 48
	return
j:
	r = 20198636
	s = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < s {
		d = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = s + 1
	d = r
	goto c
k:
	if l4 != 0 {
		q = 0
		Q = Fn3050(m, l4, l5, 1, q, q)
		a = m.M
		h = Q
		goto b
	}
	if l5 == 0 {
		h = 20275416
		goto b
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, S, 16907861)
	a = m.M
	h = R
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
u:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
v:
	W = Fn1792(m, l1, c, d)
	a = m.M
	o = W
	goto d
o:
	Fn4147(m, 16960634, 2799)
	a = m.M
	o = -1
	goto d
q:
	A = 8
	g = e + A
	k = Fn12722(m, A)
	a = m.M
	if k != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11406(m, f+4)
	a = m.M
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	goto t
}
func Fn11235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, k, s, c, R, t, l, u, d, v, S, w, x, T, U, V int32
	var W, X, Y, Z, g, aa, ab, y, z, ac, ad, A, ae, af, n, B int32
	var C, e, b, ag, D, E, ah, ai, aj, ak, al, am, an, F, G, h int32
	var ao, i, ap, H, aq, o, I, J, K, L, ar, as, p, at, N, O int32
	var au, q, av, aw, P, f, ax, j, ay, az, aA, Q, aB, aC int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if c == 0 {
		goto j
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+144)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+145)))
	l = k
k:
	if l == s {
		goto d
	}
	u = l + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = u
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) < uint32(r) {
		B = d
		goto e
	}
	v = d + -65438
	if 1 < uint32(v) {
		goto l
	}
	if R&1 != 0 {
		goto m
	}
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if S != 0 {
		goto n
	}
	w = 65535
o:
	if uint32(w) < uint32(d) {
		goto p
	}
	x = int32(uint32(d) >> 6)
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(x) < uint32(T) {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = U + -1
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(g) < uint32(ab) {
		goto r
	}
	y = c
s:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == -1 {
		e = d
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af != -1 {
		goto h
	}
	if t == 1 {
		l = u
		goto k
	}
	switch t {
	default:
	case 1:
		goto u
	case 2:
		goto v
	}
h:
	return
v:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 65533
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
u:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ag != 0 {
		goto w
	}
	D = 65535
x:
	if uint32(D) < uint32(e) {
		goto y
	}
	E = int32(uint32(e) >> 6)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(E) < uint32(ah) {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = ai + -1
c:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(j) < uint32(aA) {
		goto A
	}
	Q = b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
e:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	return
j:
	if k == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(r) <= uint32(n) {
		e = n
		goto g
	}
	B = n
	goto e
m:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55304
	if v != 0 {
		goto C
	}
	A = 12441
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	goto f
p:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(X) <= uint32(d) {
		goto E
	}
	Y = Fn11209(m, c, d)
	a = m.M
	g = Y
	goto b
n:
	w = 4095
	goto o
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+x<<1))))
	g = d&63 + W
	goto b
E:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = Z + -2
	goto b
t:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto f
r:
	y = aa + g<<2
	goto s
C:
	A = 12442
	goto D
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(al) <= uint32(e) {
		goto F
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if am != 0 {
		goto G
	}
	F = 1020
H:
	G = int32(uint32(e)>>14) + F
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(G) < uint32(h) {
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = ao + -1
a:
	j = f
	goto c
w:
	D = 4095
	goto x
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+E<<1))))
	j = e&63 + ak
	goto c
F:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = ax + -2
	goto c
i:
	f = P + e&15
	goto a
J:
	q = 1
	av = int32(*(*uint16)(unsafe.Add(a, uint32(i+p<<(uint(q)%32)))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(i+O<<(uint(q)%32)))))
	P = av<<(uint(N<<(uint(q)%32)+2)%32)&196608 | aw
	goto i
K:
	Fn8672(m, 19757968, 93, 19758064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(an) <= uint32(e) {
		goto K
	}
	F = 64
	goto H
I:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(i+G<<1))))
	H = int32(uint32(e)>>9)&31 + ap
	if !(uint32(H) < uint32(h)) {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
		f = aq + -1
		goto a
	}
	o = int32(uint32(e) >> 4)
	I = o & 31
	J = int32(*(*int16)(unsafe.Add(a, uint32(i+H<<1))))
	K = J & 65535
	if J < 0 {
		goto L
	}
	L = I + K
	if uint32(L) < uint32(h) {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = ar + -1
	goto a
L:
	p = int32(uint32(I)>>3) | o&24 + K&32767
	if uint32(p) < uint32(h) {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = at + -1
	goto a
M:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(i+L<<1))))
	P = as
	goto i
N:
	N = o & 7
	O = N + p + 1
	if uint32(O) < uint32(h) {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = au + -1
	goto a
A:
	Q = az + j<<2
	goto B
}
func Fn11241(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, f, h, i, o, p, g, j, k, e, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		return -1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -1 < c {
		goto a
	}
	if b == 1 {
		goto b
	}
	if 204 < uint32((c+11)&255) {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return 65533
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
	return 65533
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return c & 255
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h = c + 32
	if uint32(h&255) <= 20 {
		goto e
	}
	g = 128
	j = 191
f:
	k = 255
	if uint32((j-g)&k) < uint32((f-g)&k) {
		goto d
	}
	e = d + 2
	if uint32(c) < 4294967264 {
		goto g
	}
	if b != 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return 65533
e:
	i = h & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[206]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[207]))))
	g = o
	j = p
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -2
	return c&31<<6 | f&63
h:
	l = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -65 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -3
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 3
	if !(4294967280 <= uint32(c)) {
		n = 63
		return f&n<<6 | c&15<<12 | l&n
	}
j:
	return 65533
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -2
	goto j
}
func Fn11384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, o, p, h, q, e, d, r, s, t, u, v, w, x, y int32
	var z, i, A, j, k, B, C, D, E, F, G, H, I, f, J, K int32
	var l, n, L, N, b, O int32
	if uint32(l1) < uint32(l3) {
		goto d
	}
	c = l3
e:
	g = c << 2
	if c == 0 {
		goto b
	}
	o = 0
	if c == 1 {
		k = o
		B = o
		goto f
	}
	p = 0
	h = p
	q = p
	e = l2
	d = l0
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = r - s
	*(*int32)(unsafe.Add(a, uint32(d))) = t - h
	u = 4
	v = d + u
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(e+u)))
	y = w - x
	z = base.B2i32(uint32(r) < uint32(s)) | base.B2i32(uint32(t) < uint32(h))
	*(*int32)(unsafe.Add(a, uint32(v))) = y - z
	i = base.B2i32(uint32(w) < uint32(x)) | base.B2i32(uint32(y) < uint32(z))
	A = 8
	j = q + 2
	if c&536870910 != j {
		h = i
		q = j
		e = e + A
		d = d + A
		goto g
	}
	if c&1 == 0 {
		goto h
	}
	k = i
	B = j
f:
	C = B << 2
	D = l0 + C
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(l2+C)))
	G = E - F
	*(*int32)(unsafe.Add(a, uint32(D))) = G - k
	if uint32(E) < uint32(F) {
		goto a
	}
	if uint32(G) < uint32(k) {
		goto a
	}
b:
	l = l2 + g
	n = l3<<2 - g
i:
	if n == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == 0 {
		l = l + 4
		n = n + -4
		goto i
	}
c:
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19761600
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19761652
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = l1
	goto e
j:
	return
a:
	if uint32(l1) <= uint32(l3) {
		goto c
	}
	H = 2
	I = l1<<(uint(H)%32) - c<<(uint(H)%32)
	f = l0 + g
k:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + -1
	if J != 0 {
		goto b
	}
	K = I + -4
	if K == 0 {
		goto c
	}
	I = K
	f = f + 4
	goto k
h:
	if i == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11390(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, d, t, h, u, v, w, x, b, i, j, y, k, l, z, A int32
	var B, n, C, D, E, F, o, G, c, H int32
	var p, I, e, g, f, q, r int64
	_, _, _ = w, A, D
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 == 0 {
		goto a
	}
	if l0 != 1 {
		goto b
	}
	Fn12214(m, d+4, d+15, 20104388, 243)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t != 3 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.T0[u].(func(*base.Module, int32))(m, h)
	a = m.M
c:
	Fn12222(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[208])) = b + 8
	m.G0 = d + 16
	return b
e:
	Fn11121(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 20104864, 111, 20104920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 189
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 20104276
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 20104372
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = 1
	p = *(*int64)(unsafe.Add(a, _consts[209]))
	if base.B2i32(p == 0) == v {
		r = p
		goto g
	}
	I = *(*int64)(unsafe.Add(a, _consts[214]))
	e = I
h:
	if e == -1 {
		goto f
	}
	w = 0
	g = e + 1
	f = *(*int64)(unsafe.Add(a, _consts[214]))
	x = base.B2i32(f == e)
	if f == e {
		goto i
	}
	q = f
j:
	*(*int64)(unsafe.Add(a, _consts[214])) = q
	if x == 0 {
		e = f
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[209])) = g
	r = g
g:
	b = Fn12723(m, 40)
	a = m.M
	if b == 0 {
		goto e
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	j = *(*int32)(unsafe.Add(a, _consts[210]))
	if j != 0 {
		k = j
		goto k
	}
	y = Fn12240(m)
	a = m.M
	k = y
k:
	l = 1
	z = *(*int32)(unsafe.Add(a, _consts[211]))
	if z == 20541328 {
		goto l
	}
	A = Fn12480(m, 20541328)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, _consts[212]))
	n = B + k<<2
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == l {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	D = 38
	E = int32(*(*uint8)(unsafe.Add(a, _consts[213])))
	F = E | 1
	*(*uint8)(unsafe.Add(a, _consts[213])) = uint8(F)
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	if 0 <= o {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = g
	goto j
}
func Fn11441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, i, x, y, z, g, h, j, A, c, k, d, l, n, B int32
	var o, e, p, q, C, D, r, s, f, t, E, F, u, G, v int32
	var H, I, J, K, L, N, O, P int64
	w = m.G0
	b = w - 80
	m.G0 = b
	m.T0[l2].(func(*base.Module, int32))(m, b+8)
	a = m.M
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != i {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	v = i
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 80
	return
f:
	Fn8672(m, 19631636, 43, 19763148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	L = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if z == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 48
	g = l1 + 20
	h = b + 72
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(j) < 2 {
		goto g
	}
	switch j + -2 {
	default:
	case 1:
		goto c
	}
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if o == -1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[180]))
	if C < D {
		goto i
	}
	Fn8601(m, e)
	a = m.M
a:
	if p == 0 {
		goto j
	}
	f = q
	t = p
k:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(uint32(E) < 2) {
		F = *(*int32)(unsafe.Add(a, uint32(f+4)))
		Fn12726(m, F)
		a = m.M
	}
	u = t + -1
	if u != 0 {
		f = f + 8
		t = u
		goto k
	}
j:
	if o != 0 {
		Fn12726(m, q)
		a = m.M
	}
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if G != 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	v = 0
	goto e
c:
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	O = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = P
	B = 3
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	goto c
g:
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if c == k {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if l != n {
		goto l
	}
	Fn8624(m, 19763552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8624(m, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
}
func Fn11566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, J, K, L, N, c, g, d, e, h, O, f, ah, ai, o, p int32
	var q, r, s, t, P, Q, R, S, T, i, u, aj, ak, j, v, al int32
	var am, w, x, y, z, A, B, U, V, W, X, Y, k, C, an, ao int32
	var D, E, F, l, b, Z, aa, ab, ac, G, ad, n, ap, H, ae, af int32
	var ag int32
	var aq, ar, as, at, au, av int64
	I = 4
	J = -16
	K = l1<<(uint(I)%32) + J
	L = int32(uint32(l1) >> 1)
	N = l0 + L<<(uint(I)%32)
	c = l0
	g = l2
	d = N
	e = l0 + K
	h = l2 + K
	O = L
	f = N + J
c:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(o) < uint32(p) {
		goto d
	}
	q = p
e:
	r = 0
	if q == r {
		i = r
		goto a
	}
	s = ah
	t = ai
	P = q
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Q != R {
		goto g
	}
	S = 1
	T = P + -1
	if T != 0 {
		s = s + S
		t = t + S
		P = T
		goto f
	}
	i = r
a:
	if i != 0 {
		goto h
	}
	u = o - p
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u != 0 {
		goto j
	}
	j = base.B2i32(uint32(aj) < uint32(ak))
k:
	if j != 0 {
		goto l
	}
	v = c
m:
	aq = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(w) < uint32(x) {
		goto n
	}
	y = x
o:
	z = 0
	if y == z {
		k = z
		goto b
	}
	A = al
	B = am
	U = y
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if V != W {
		goto q
	}
	X = 1
	Y = U + -1
	if Y != 0 {
		A = A + X
		B = B + X
		U = Y
		goto p
	}
	k = z
b:
	if k != 0 {
		goto r
	}
	C = w - x
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if C != 0 {
		goto t
	}
	D = base.B2i32(uint32(an) < uint32(ao))
u:
	if D != 0 {
		goto v
	}
	E = e
w:
	as = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(h))) = as
	at = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = at
	F = 4
	l = d + j<<(uint(F)%32)
	b = c + (j^1)<<(uint(F)%32)
	Z = D << (uint(F) % 32)
	aa = f - Z
	ab = Z + e
	ac = -16
	G = g + 16
	ad = O + -1
	if ad != 0 {
		c = b
		g = G
		d = l
		e = ab + ac
		h = h + ac
		O = ad
		f = aa
		goto c
	}
	n = aa + 16
	if l1&1 == 0 {
		af = b
		ag = l
		goto x
	}
	ap = base.B2i32(uint32(b) < uint32(n))
	if uint32(b) < uint32(n) {
		goto y
	}
	H = l
z:
	au = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = av
	ae = 4
	af = b + ap<<(uint(ae)%32)
	ag = l + base.B2i32(uint32(n) <= uint32(b))<<(uint(ae)%32)
x:
	if af != n {
		goto A
	}
	if ag == ab+0 {
		goto B
	}
A:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = o
	goto e
g:
	i = Q - R
	goto a
h:
	u = i
	goto i
j:
	j = base.B2i32(u < 0)
	goto k
l:
	v = d
	goto m
n:
	y = w
	goto o
q:
	k = V - W
	goto b
r:
	C = k
	goto s
t:
	D = base.B2i32(C < 0)
	goto u
v:
	E = f
	goto w
y:
	H = b
	goto z
B:
	return
}
func Fn11628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, i, g, e, V, v, W, c, n, w, o, x, X, y, p, q int32
	var Y, Z, aa, ab, ac, j, z, A, B, C, D, E, F, G, h, f int32
	var ad, k, H, ae, d, r, I, s, J, af, K, t, u, ag, ah, ai int32
	var aj, ak, l, L, N, O, P, Q, R, S, T, al, b, am int32
	U = m.G0
	i = U - 16
	m.G0 = i
	if l1 <= -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(g) {
		G = l1
		goto a
	}
	e = l1 - g
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(V-g) {
		j = g
		goto b
	}
	v = 4
	W = m.G0
	c = W - 16
	m.G0 = c
	n = e + g
	if uint32(e) <= uint32(n) {
		goto f
	}
	w = 0
	Fn8633(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
	al = m.G0
	b = al - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16779088
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19773004
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(h) {
		T = l1
		goto c
	}
	f = l1 - h
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) <= uint32(ad-h) {
		l = h
		goto d
	}
	k = l0 + 12
	H = 4
	ae = m.G0
	d = ae - 16
	m.G0 = d
	r = f + h
	if uint32(f) <= uint32(r) {
		goto g
	}
	I = 0
	Fn8633(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 2
	B = z + j<<(uint(A)%32)
	if uint32(e) < uint32(A) {
		E = j
		F = B
		goto h
	}
	C = e<<2 + -4
	if C == 0 {
		goto i
	}
	base.MemoryFill(m, B, int32(0), C)
i:
	D = j + e
	E = D + -1
	F = z + D<<2 + -4
h:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = E + 1
	goto a
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = ac
	goto b
f:
	o = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = x << 1
	if uint32(n) < uint32(y) {
		goto k
	}
	p = n
l:
	if uint32(p) < uint32(o) {
		goto m
	}
	q = p
n:
	Fn11529(m, c+o, x, X, q, v, v)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y != 1 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = y
	goto l
m:
	q = o
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	m.G0 = c + 16
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	m.G0 = i + 16
	return
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = 2
	O = L + l<<(uint(N)%32)
	if uint32(f) < uint32(N) {
		R = O
		S = l
		goto p
	}
	P = f<<2 + -4
	if P == 0 {
		goto q
	}
	base.MemoryFill(m, O, int32(0), P)
q:
	Q = l + f
	R = L + Q<<2 + -4
	S = Q + -1
p:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	T = S + 1
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = ak
	goto d
g:
	s = 4
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = J << 1
	if uint32(r) < uint32(K) {
		goto s
	}
	t = r
t:
	if uint32(t) < uint32(s) {
		goto u
	}
	u = t
v:
	Fn11529(m, d+s, J, af, u, H, H)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag != 1 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ah, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = K
	goto t
u:
	u = s
	goto v
w:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	m.G0 = d + 16
	goto r
}
func Fn11631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var z, b, o, h, A, p, i, g, B, C, q, r, D, c, E, F int32
	var k, G, j, H, f, l, s, I, t, n, J, K, L, N, O, u int32
	var P, d, Q, e int32
	var v, w, x, y int64
	z = m.G0
	b = z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	if uint32(o) <= uint32(l2) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	p = A + l2<<2
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	if uint32(g) <= uint32(i) {
		goto d
	}
	if uint32(h) <= uint32(i) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	C = *(*int32)(unsafe.Add(a, uint32(B+i<<2)))
	if C == l2 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if uint32(g) < uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	v = 32
	q = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4957))<<(uint(v)%64) | base.I64_extend_i32_u(b+q)
	w = base.I64_extend_i32_u(int32(4637)) << (uint(v) % 64)
	r = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w | base.I64_extend_i32_u(b+r)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+16)
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16778853
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + q
	Fn11145(m, c+r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
e:
	Q = m.G0
	e = Q - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	x = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	*(*int32)(unsafe.Add(a, uint32(F+g<<2))) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+388)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+352))
	if k != G {
		goto b
	}
	j = l1 + 352
	H = m.G0
	f = H - 16
	m.G0 = f
	l = 4
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = s << 1
	if uint32(l) < uint32(t) {
		goto h
	}
	n = l
i:
	Fn11529(m, f+l, s, I, n, 8, 16)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J != 1 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, K, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 42
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19768452
	*(*int32)(unsafe.Add(a, uint32(l0))) = 46
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+360)) = k + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+356))
	u = O + k<<4
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(u))) = l2
	goto a
h:
	n = t
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	m.G0 = f + 16
	goto b
}
func Fn12019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, j, e, d, f, w, R, k, l, S, r, s, x, y, z, A int32
	var B, t, C, T, g, U, n, V, b, D, u, W, X, E, Y, Z int32
	var v, F, aa, h, ab, G, H, I, J, K, i, o, ac, c int32
	var p, L, N, q, O, P int64
	Q = m.G0
	j = Q - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(e) < uint32(d) {
		i = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if R == 0 {
		goto d
	}
	if uint32(f) < uint32(e) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(e-d) < uint32(k) {
		i = 0
		goto a
	}
	l = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if k == l {
		t = l
		goto b
	}
	r = S
	s = w + d
	x = k
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if y != z {
		goto g
	}
	A = 1
	B = x + -1
	if B != 0 {
		r = r + A
		s = s + A
		x = B
		goto f
	}
	t = l
b:
	if t != 0 {
		i = l
		goto a
	}
	C = k + d
	if uint32(k) <= uint32(C) {
		G = C
		H = d
		goto c
	}
	T = m.G0
	g = T - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19767312
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = 19776796
	ac = m.G0
	c = ac - 32
	m.G0 = c
	if uint32(f) < uint32(d) {
		goto i
	}
	if uint32(f) < uint32(e) {
		goto j
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = j + 16
	return
c:
	I = 1
	if l5 == 0 {
		i = I
		goto a
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = H + J
	if l5 == J {
		i = I
		goto a
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = G + K
	i = K
	goto a
d:
	if uint32(f) < uint32(e) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
	D = e - d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(D) < uint32(u) {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, j, l1, j+8, w+d, D, W, u)
	a = m.M
	E = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y&1 == E {
		i = E
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = Z + d
	F = v + u
	if uint32(v) <= uint32(F) {
		G = F
		H = v
		goto c
	}
	aa = m.G0
	h = aa - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19767312
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = 19776820
	V = m.G0
	b = V - 32
	m.G0 = b
	if uint32(f) < uint32(d) {
		goto m
	}
	if uint32(f) < uint32(e) {
		goto n
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(e) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = y - z
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	L = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	P = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	O = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, h, d, e, f, v, L, k, N, q, r, s, w, x, y, z int32
	var A, t, O, i, P, l, Q, b, B, u, R, S, T, U, V, C int32
	var W, D, X, n, Y, c, Z, j, aa, E, ab, g int32
	var o, F, G, p, H, I, J int64
	K = m.G0
	h = K - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(d) < uint32(e) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L == 0 {
		goto d
	}
	if uint32(f) < uint32(d) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(d-e) < uint32(k) {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = 0
	if k == q {
		t = q
		goto b
	}
	r = N
	s = v + e
	w = k
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x != y {
		goto g
	}
	z = 1
	A = w + -1
	if A != 0 {
		r = r + z
		s = s + z
		w = A
		goto f
	}
	t = q
b:
	if t != 0 {
		goto a
	}
	if uint32(k) <= uint32(e^-1) {
		goto c
	}
	O = m.G0
	i = O - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19767312
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	E = 8
	ab = m.G0
	g = ab - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(g))) = 19773836
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19773820
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h + E
	J = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(J)%64) | base.I64_extend_i32_u(g+E)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(J)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19773880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = m.G0
	j = Z - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19767312
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	n = 19776796
	Y = m.G0
	c = Y - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto k
	}
	if uint32(f) < uint32(d) {
		goto l
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 16
	return
c:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if V == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if W != 0 {
		goto a
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + D
	goto a
d:
	if uint32(f) < uint32(d) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
	B = d - e
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(B) < uint32(u) {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, h, l0, h+8, v+e, B, R, u)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T&1 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(U+e^-1) < uint32(u) {
		goto i
	}
	goto c
e:
	l = 19776820
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if uint32(f) < uint32(e) {
		goto n
	}
	if uint32(f) < uint32(d) {
		goto o
	}
	o = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = x - y
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	G = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	F = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	I = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	H = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, o, c, p, q, r, z, d, e, s, A, f, t, B, C int32
	var g, h, u, D, i, v, E, F, j, k, w, G, l, x, H, n int32
	y = m.G0
	b = y - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o&33554432 != 0 {
		goto b
	}
	if o&67108864 != 0 {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 10 {
		d = 3
		e = c
		goto d
	}
	p = 1
	q = 100
	r = base.I32_div_u_s(c, q)
	z = int32(*(*uint16)(unsafe.Add(a, uint32((c-r*q)&255<<(uint(p)%32))+uint32(_consts[189]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(z)
	d = p
	e = r
d:
	if c == 0 {
		goto e
	}
	if e == 0 {
		f = d
		goto f
	}
e:
	s = d + -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[192]))))
	*(*uint8)(unsafe.Add(a, uint32(b+11+s))) = uint8(A)
	f = s
f:
	t = 1
	B = Fn9165(m, l1, t, t, 0, b+11+f, f^3)
	a = m.M
	n = B
a:
	m.G0 = b + 16
	return n
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j = 3
	k = F
g:
	w = 15
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k&w)+uint32(_consts[191]))))
	*(*uint8)(unsafe.Add(a, uint32(b+14+j+-2))) = uint8(G)
	l = j + -1
	x = int32(uint32(k)>>4) & w
	if x != 0 {
		j = l
		k = x
		goto g
	}
	H = Fn9165(m, l1, 1, 20106596, 2, b+14+l+-1, 3-l)
	a = m.M
	n = H
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = 3
	h = C
h:
	u = 15
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h&u)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(b+9+g+-2))) = uint8(D)
	i = g + -1
	v = int32(uint32(h)>>4) & u
	if v != 0 {
		g = i
		h = v
		goto h
	}
	E = Fn9165(m, l1, 1, 20106596, 2, b+9+i+-1, 3-i)
	a = m.M
	n = E
	goto a
}
func Fn12114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, g, K, f, c, h, B, t, d, l, n, o, C, L, N, u int32
	var O, v, D, E, P, p, w, F, Q, x, R, y, S, z, i, q int32
	var T, G, j, U, V, r, k, W, H, A, X, I, Y, s, Z, aa int32
	var ab, ac, ad int32
	var e, b int64
	J = m.G0
	g = J - 16
	m.G0 = g
	if l2 != 0 {
		goto l
	}
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
b:
	m.G0 = g + 16
	return
l:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if -1 < f {
		goto m
	}
	if uint32(f) < 4294967232 {
		goto h
	}
	if 4294967264 <= uint32(f) {
		goto n
	}
	c = 2
i:
	if uint32(l2) < uint32(c) {
		goto o
	}
	h = g + 4
	if c == 0 {
		goto j
	}
	B = c + -7
	if uint32(c) < uint32(B) {
		goto p
	}
	t = B
q:
	d = 0
r:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	n = base.I32_extend8_s(l)
	if n < 0 {
		goto s
	}
	if ((l1+3)&-4-l1-d)&3 != 0 {
		goto t
	}
	if uint32(t) <= uint32(d) {
		i = d
		goto k
	}
	o = d
u:
	C = l1 + o
	L = *(*int32)(unsafe.Add(a, uint32(C+4)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if (L|N)&-2139062144 != 0 {
		i = o
		goto k
	}
	u = o + 8
	if uint32(u) < uint32(t) {
		o = u
		goto u
	}
	i = u
k:
	if uint32(c) <= uint32(i) {
		j = i
		goto c
	}
	q = i
v:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l1+q))))
	if T < 0 {
		j = q
		goto c
	}
	G = q + 1
	if c != G {
		q = G
		goto v
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
w:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U != 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V == 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if k <= -1 {
		goto z
	}
	s = k & 255
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ad)
	goto b
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ac)
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f & 255
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ab)
	goto b
n:
	if !(4294967280 <= uint32(f)) {
		c = 3
		goto i
	}
	if 4294967288 <= uint32(f) {
		goto h
	}
	c = 4
	goto i
p:
	t = 0
	goto q
c:
	if uint32(j) < uint32(c) {
		d = j
		goto r
	}
	goto j
t:
	j = d + 1
	goto c
s:
	e = 1103806595072
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[215]))))
	switch O + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		b = e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = b | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto w
f:
	j = z + 1
	goto c
d:
	y = d + 2
	if uint32(c) <= uint32(y) {
		b = 0
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l1+y))))
	if S <= -65 {
		z = y
		goto f
	}
	b = 2203318222848
	goto a
D:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1+E))))
	switch l + -240 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	if 2 < uint32((n+15)&255) {
		b = e
		goto a
	}
	if w < -64 {
		goto g
	}
	b = e
	goto a
G:
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1+D))))
	switch l + -224 {
	case 0:
		goto H
	default:
	case 13:
		goto I
	}
	if uint32((n+31)&255) < 12 {
		goto J
	}
	if n&-2 != -18 {
		b = e
		goto a
	}
	if p < -64 {
		goto d
	}
	b = e
	goto a
K:
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1+v))))
	if -65 < P {
		b = e
		goto a
	}
	z = v
	goto f
C:
	E = d + 1
	if uint32(E) < uint32(c) {
		goto D
	}
	b = 0
	goto a
B:
	D = d + 1
	if uint32(D) < uint32(c) {
		goto G
	}
	b = 0
	goto a
A:
	v = d + 1
	if uint32(v) < uint32(c) {
		goto K
	}
	b = 0
	goto a
I:
	if -97 < p {
		b = e
		goto a
	}
	goto d
H:
	if p&-32 == -96 {
		goto d
	}
	b = e
	goto a
J:
	if p < -64 {
		goto d
	}
	b = e
	goto a
g:
	F = d + 2
	if uint32(F) < uint32(c) {
		goto L
	}
	b = 0
	goto a
F:
	if -113 < w {
		b = e
		goto a
	}
	goto g
E:
	if uint32((w+112)&255) < 48 {
		goto g
	}
	b = e
	goto a
L:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1+F))))
	if !(Q <= -65) {
		b = 2203318222848
		goto a
	}
	x = d + 3
	if uint32(c) <= uint32(x) {
		b = 0
		goto a
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(l1+x))))
	if R < -64 {
		z = x
		goto f
	}
	b = 3302829850624
	goto a
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aa)
	goto b
y:
	Fn8672(m, 19631636, 43, 19830808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	H = W & 63
	A = k & 31
	if !(4294967263 < uint32(k)) {
		s = A<<6 | H
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	I = H<<6 | X&63
	if !(4294967280 <= uint32(k)) {
		s = I | A<<12
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	s = I<<6 | Y&63 | A<<18&1835008
	goto e
}
func Fn12145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, b, aD, j, r, O, aE, c, aF, C, s, aG, af, P, aH, ag int32
	var aI, D, aJ, k, t, Q, aK, d, aL, E, u, aM, ah, R, aN, ai int32
	var aO, F, aP, l, v, S, aQ, e, aR, G, w, aS, aj, T, aT, ak int32
	var aU, H, aV, n, x, U, aW, f, aX, I, y, aY, al, V, aZ, am int32
	var a0, z, an, o, ao, p, ap, W, a1, aq, ar, as, X, at, Y, g int32
	var Z, a2, au, a3, J, a4, a5, av, aw, a6, h, aa, ax, a7, K, ab int32
	var ay, ac, a8, q, A, ad, a9, i, ba, L, B, bb, az, ae, bc, aA int32
	var bd, N int32
	var aB, be, bf, bg int64
	aC = m.G0
	b = aC - 32
	m.G0 = b
	aD = m.G0
	j = aD - 16
	m.G0 = j
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(aE)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(r) {
		goto r
	}
	if c == r {
		goto b
	}
s:
	Fn8634(m, O, r, c, r, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G0
	n = aV - 16
	m.G0 = n
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(aW)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	if f == 0 {
		goto d
	}
	if uint32(f) < uint32(x) {
		goto t
	}
	if f == x {
		goto d
	}
u:
	Fn8634(m, U, x, f, x, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if D == 120 {
		goto c
	}
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(aK)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	if d == 0 {
		goto e
	}
	if uint32(d) < uint32(t) {
		goto w
	}
	if d == t {
		goto e
	}
x:
	Fn8634(m, Q, t, d, t, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if c == r {
		goto y
	}
	C = O + c
	s = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if s <= -1 {
		goto z
	}
	D = s & 255
f:
	m.G0 = j + 16
	goto v
r:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(O+c))))
	if aF < -64 {
		goto s
	}
	goto b
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	D = ag<<6 | aI&63 | P<<18&1835008
	goto f
y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(j+4)
	Fn8594(m, 16778016, j+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	af = aG & 63
	P = s & 31
	if !(4294967263 < uint32(s)) {
		D = P<<6 | af
		goto f
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	ag = af<<6 | aH&63
	if 4294967280 <= uint32(s) {
		goto A
	}
	D = ag | P<<12
	goto f
B:
	if F == 117 {
		goto c
	}
	aP = m.G0
	l = aP - 16
	m.G0 = l
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(aQ)+80))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	if e == 0 {
		goto g
	}
	if uint32(e) < uint32(v) {
		goto C
	}
	if e == v {
		goto g
	}
D:
	Fn8634(m, S, v, e, v, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d == t {
		goto E
	}
	E = Q + d
	u = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if u <= -1 {
		goto F
	}
	F = u & 255
h:
	m.G0 = k + 16
	goto B
w:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(Q+d))))
	if aL < -64 {
		goto x
	}
	goto e
G:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	F = ai<<6 | aO&63 | R<<18&1835008
	goto h
E:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(k+4)
	Fn8594(m, 16778016, k+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	ah = aM & 63
	R = u & 31
	if !(4294967263 < uint32(u)) {
		F = R<<6 | ah
		goto h
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	ai = ah<<6 | aN&63
	if 4294967280 <= uint32(u) {
		goto G
	}
	F = ai | R<<12
	goto h
H:
	if H == 85 {
		goto c
	}
	Fn8594(m, 19781648, 161, 19781728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e == v {
		goto I
	}
	G = S + e
	w = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if w <= -1 {
		goto J
	}
	H = w & 255
i:
	m.G0 = l + 16
	goto H
C:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(S+e))))
	if aR < -64 {
		goto D
	}
	goto g
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	H = ak<<6 | aU&63 | T<<18&1835008
	goto i
I:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(l+4)
	Fn8594(m, 16778016, l+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	aj = aS & 63
	T = w & 31
	if !(4294967263 < uint32(w)) {
		H = T<<6 | aj
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	ak = aj<<6 | aT&63
	if 4294967280 <= uint32(w) {
		goto K
	}
	H = ak | T<<12
	goto i
L:
	an = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+80))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == p {
		J = an
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+88))
	W = *(*int32)(unsafe.Add(a, uint32(o)+84))
	a1 = Fn11568(m, l1)
	a = m.M
	if a1 != 10 {
		goto M
	}
	if W == -1 {
		goto N
	}
	aq = 1
	ar = aq
	as = W + aq
O:
	X = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(X) {
		goto P
	}
	Y = 1
o:
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = as
	g = Y + ao
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = g
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto j
	}
	if uint32(g) < uint32(p) {
		goto Q
	}
	if g == p {
		goto j
	}
R:
	Fn8634(m, Z, p, g, p, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f == x {
		goto S
	}
	I = U + f
	y = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if y <= -1 {
		goto T
	}
	z = y & 255
k:
	m.G0 = n + 16
	goto L
t:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(U+f))))
	if aX < -64 {
		goto u
	}
	goto d
U:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	z = am<<6 | a0&63 | V<<18&1835008
	goto k
S:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(n+4)
	Fn8594(m, 16778016, n+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	al = aY & 63
	V = y & 31
	if !(4294967263 < uint32(y)) {
		z = V<<6 | al
		goto k
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	am = al<<6 | aZ&63
	if 4294967280 <= uint32(y) {
		goto U
	}
	z = am | V<<12
	goto k
l:
	m.G0 = b + 32
	return
V:
	Fn12181(m, l0, l1, ac)
	a = m.M
	goto l
W:
	Fn8571(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if z == 117 {
		goto Y
	}
	ay = 2
Z:
	if z == 120 {
		goto aa
	}
	ac = ay
ab:
	a8 = m.G0
	q = a8 - 16
	m.G0 = q
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(a9)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	if i == 0 {
		goto m
	}
	if uint32(i) < uint32(A) {
		goto ac
	}
	if i == A {
		goto m
	}
ad:
	Fn8634(m, ad, A, i, A, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ax = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	if h != 0 {
		goto ae
	}
	ab = 1
q:
	be = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto l
af:
	Fn11567(m, l1)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != a6 {
		goto X
	}
	h = aw
	aa = av
	goto p
ag:
	if J != 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = a4
	aa = a5
	goto p
a:
	goto ag
N:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if ap != -1 {
		ar = ap + 1
		as = W
		goto O
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if !(2048 <= uint32(X)) {
		Y = 2
		goto o
	}
	if uint32(X) < 65536 {
		goto ah
	}
	at = 4
ai:
	Y = at
	goto o
ah:
	at = 3
	goto ai
j:
	if g == p {
		J = an
		goto a
	}
	au = 1
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(Z+g))))
	if -1 < a3 {
		J = au
		goto a
	}
	J = au
	goto a
Q:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(Z+g))))
	if a2 < -64 {
		goto R
	}
	goto j
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = Fn12723(m, h)
	a = m.M
	if K == 0 {
		goto W
	}
	if h == 0 {
		ab = K
		goto q
	}
	base.MemoryCopy(m, K, a7, h)
	ab = K
	goto q
Y:
	ay = 1
	goto Z
aa:
	ac = 0
	goto ab
aj:
	if N == 123 {
		goto V
	}
	Fn12180(m, l0, l1, ac)
	a = m.M
	goto l
m:
	if i == A {
		goto ak
	}
	L = ad + i
	B = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if B <= -1 {
		goto al
	}
	N = B & 255
n:
	m.G0 = q + 16
	goto aj
ac:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(ad+i))))
	if ba < -64 {
		goto ad
	}
	goto m
am:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	N = aA<<6 | bd&63 | ae<<18&1835008
	goto n
ak:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(q+4)
	Fn8594(m, 16778016, q+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	az = bb & 63
	ae = B & 31
	if !(4294967263 < uint32(B)) {
		N = ae<<6 | az
		goto n
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	aA = az<<6 | bc&63
	if 4294967280 <= uint32(B) {
		goto am
	}
	N = aA | ae<<12
	goto n
}
func Fn12404(m *base.Module, l0 int32) int32 {
	a := m.M
	var aL, d, aM, aN, aO, h, N, O, aP, P, Q, v, aQ, R, w, n int32
	var aR, S, T, x, aS, y, aT, aU, U, V, z, aV, aW, A, W, aX int32
	var X, aY, B, aZ, a0, C, a1, Y, Z, a2, e, D, aa, E, ab, a3 int32
	var a4, a5, ac, a6, ad, c, a7, o, a8, p, a9, ae, q, ba, F, f int32
	var af, ag, ah, ai, G, aj, ak, al, H, am, an, bb, i, r, b, bc int32
	var bd, ao, ap, aq, ar, be, as, at, bf, s, bg, t, bh, au, u, bi int32
	var I, g, av, aw, ax, ay, J, az, aA, aB, K, aC, aD, bj, j, aE int32
	var aF, aG, L, aH, aI, k, bk, aJ, bl, bm, bn, aK, bo, bp, bq, l int32
	_, _, _, _, _, _, _, _ = aM, aN, aQ, aT, aW, a2, bl, bn
	aL = m.G0
	d = aL - 160
	m.G0 = d
	aM = 20539840
	aN = 20539844
	aO = m.G0
	h = aO - 16
	m.G0 = h
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch N + -46 {
	case 0:
		goto k
	case 1:
		A = l0
		goto f
	default:
	}
	if N != 0 {
		v = l0
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, _consts[216]))
	if Q != 0 {
		A = Q
		goto f
	}
l:
	*(*int32)(unsafe.Add(a, _consts[137])) = 48
	e = -1
g:
	m.G0 = h + 16
	if e == -1 {
		l = -1
		goto e
	}
	D = -1
	aa = 0
	E = *(*int32)(unsafe.Add(a, _consts[218]))
	ab = d + 8
	if e == -2 {
		goto m
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a3 != 47 {
		goto n
	}
m:
	a4 = Fn12435(m, E, ab, aa)
	a = m.M
	ac = a4
o:
	if ac == -1 {
		l = D
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if a6&61440 == 16384 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 54
	l = D
e:
	m.G0 = d + 160
	return l
q:
	aX = *(*int32)(unsafe.Add(a, _consts[217]))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = Fn12685(m, X)
	a = m.M
	B = aY + 1
	if uint32(aX) < uint32(B) {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[218]))
	Y = X
	Z = aZ
s:
	a2 = Fn12681(m, Z, Y)
	a = m.M
	e = W
	goto g
f:
	W = Fn12443(m, A, d+156, h+12)
	a = m.M
	if W != -1 {
		goto q
	}
	e = -1
	goto g
h:
	aQ = 0
	R = *(*int32)(unsafe.Add(a, _consts[219]))
	w = *(*int32)(unsafe.Add(a, _consts[216]))
	n = Fn12685(m, w)
	a = m.M
	aR = Fn12685(m, v)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w+n+-1))))
	T = base.B2i32(S != 47)
	x = n + aR + T + 1
	aS = *(*int32)(unsafe.Add(a, _consts[220]))
	if uint32(x) <= uint32(aS) {
		U = R
		V = w
		goto t
	}
	y = Fn12728(m, R, x)
	a = m.M
	if y == 0 {
		goto l
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[220])) = x
	*(*int32)(unsafe.Add(a, _consts[219])) = y
	aU = *(*int32)(unsafe.Add(a, _consts[216]))
	U = y
	V = aU
t:
	z = Fn12681(m, U, V)
	a = m.M
	if S == 47 {
		goto u
	}
	aV = 47
	*(*uint16)(unsafe.Add(a, uint32(z+n))) = uint16(aV)
u:
	aW = Fn12681(m, z+n+T, v)
	a = m.M
	A = z
	goto f
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if O == 0 {
		goto i
	}
	if O == 47 {
		goto v
	}
	P = 0
w:
	v = l0 + P
	goto h
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aP == 0 {
		goto i
	}
	P = 2
	goto w
r:
	a0 = *(*int32)(unsafe.Add(a, _consts[218]))
	C = Fn12728(m, a0, B)
	a = m.M
	if C == 0 {
		*(*int32)(unsafe.Add(a, _consts[137])) = 48
		e = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[217])) = B
	*(*int32)(unsafe.Add(a, _consts[218])) = C
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = a1
	Z = C
	goto s
n:
	a5 = Fn12388(m, e, E, ab, aa)
	a = m.M
	ac = a5
	goto o
p:
	ad = 0
	c = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if c&3 == ad {
		f = c
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a7 != 0 {
		goto x
	}
	r = c - c
y:
	b = *(*int32)(unsafe.Add(a, _consts[218]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bc != 46 {
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bd != 0 {
		goto j
	}
	ao = 1
	ap = 0
	aq = r + ao
	aF = aq
	aG = ao
	L = ap
	aH = aq
	aI = ap
z:
	k = Fn12723(m, aF+aI+1)
	a = m.M
	if k != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 48
	l = D
	goto e
b:
	r = i - c
	goto y
a:
	af = f + -5
	ag = f + -4
B:
	ah = 4
	ai = af + ah
	G = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = G
		goto B
	}
	al = ai
	H = G
C:
	am = 1
	an = al + am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bb != 0 {
		al = an
		H = H + am
		goto C
	}
	i = an
	goto b
x:
	o = c + 1
	if o&3 == 0 {
		f = o
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a8 == 0 {
		i = o
		goto b
	}
	p = c + 2
	if p&3 == 0 {
		f = p
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a9 == 0 {
		i = p
		goto b
	}
	ae = 3
	q = c + ae
	if q&ae == 0 {
		f = q
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ba == 0 {
		i = q
		goto b
	}
	F = c + 4
	if F&3 != 0 {
		i = F
		goto b
	}
	f = F
	goto a
j:
	ar = r + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = 0
	at = base.B2i32(be != as)
	if b&3 == as {
		g = b
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf != 0 {
		goto D
	}
	aE = b - b
E:
	aF = ar + at
	aG = ad
	L = at
	aH = ar
	aI = aE
	goto z
d:
	aE = j - b
	goto E
c:
	av = g + -5
	aw = g + -4
F:
	ax = 4
	ay = av + ax
	J = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = J
		goto F
	}
	aB = ay
	K = J
G:
	aC = 1
	aD = aB + aC
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bj != 0 {
		aB = aD
		K = K + aC
		goto G
	}
	j = aD
	goto d
D:
	s = b + 1
	if s&3 == 0 {
		g = s
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bg == 0 {
		j = s
		goto d
	}
	t = b + 2
	if t&3 == 0 {
		g = t
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bh == 0 {
		j = t
		goto d
	}
	au = 3
	u = b + au
	if u&au == 0 {
		g = u
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bi == 0 {
		j = u
		goto d
	}
	I = b + 4
	if I&3 != 0 {
		j = I
		goto d
	}
	g = I
	goto c
A:
	bk = 47
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bk)
	aJ = k + 1
	bl = Fn12680(m, aJ, c)
	a = m.M
	if L == 0 {
		goto H
	}
	bm = 47
	*(*uint8)(unsafe.Add(a, uint32(k+aH))) = uint8(bm)
H:
	if aG == 0 {
		bn = Fn12680(m, aJ+r+L, b)
		a = m.M
	}
	aK = 0
	bo = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, _consts[216])) = k
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[221])))
	if bp != aK {
		Fn12726(m, bo)
		a = m.M
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, _consts[221])) = uint8(bq)
	l = aK
	goto e
}
func Fn12558(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		return base.F64_add(l0, l1)
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s+-1072693248|D != 0 {
		goto h
	}
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if uint32(h) < 1141899264 {
		goto i
	}
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto c
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
e:
	return v
h:
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) != 0 {
		goto j
	}
	switch p {
	default:
		z = l0
	case 2:
		goto k
	case 3:
		goto l
	}
f:
	return z
c:
	v = u
	goto e
i:
	if 1071382527 < uint32(h) {
		goto m
	}
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto a
	}
	u = l0
	goto c
a:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(h) {
		goto n
	}
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto e
m:
	e = base.F64_abs(l0)
	if 1072889855 < uint32(h) {
		goto o
	}
	if 1072037887 < uint32(h) {
		goto p
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto a
o:
	if 1073971199 < uint32(h) {
		goto q
	}
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto a
p:
	a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
	k = 1
	goto a
q:
	a = base.F64_div(float64(-1), e)
	k = 3
	goto a
n:
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[222])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[223])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto r
	}
	K = J
s:
	u = K
	goto c
r:
	K = base.F64_neg(J)
	goto s
t:
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[224])))
	z = V
	goto f
u:
	if l == 2146435072 {
		goto v
	}
	if uint32(l) <= uint32(q+67108864) {
		goto w
	}
v:
	return base.F64_copysign(float64(1.5707963267948966), l0)
l:
	return float64(-3.141592653589793)
k:
	return float64(3.141592653589793)
j:
	q = s & 2147483647
	if q|D == 0 {
		return base.F64_copysign(float64(1.5707963267948966), l0)
	}
	if q != 2146435072 {
		goto u
	}
	if l != 2146435072 {
		goto t
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[225])))
	return S
w:
	if F == 0 {
		goto x
	}
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto y
	}
x:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if uint32(i) < 1141899264 {
		goto z
	}
	if base.F64_ne(f, f) != 0 {
		x = f
		goto d
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
g:
	o = y
y:
	switch p {
	default:
		z = o
		goto f
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
d:
	y = x
	goto g
z:
	if 1071382527 < uint32(i) {
		goto D
	}
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto b
	}
	x = f
	goto d
b:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(i) {
		goto E
	}
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto g
D:
	g = base.F64_abs(f)
	if 1072889855 < uint32(i) {
		goto F
	}
	if 1072037887 < uint32(i) {
		goto G
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto b
F:
	if 1073971199 < uint32(i) {
		goto H
	}
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto b
G:
	c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
	n = 1
	goto b
H:
	c = base.F64_div(float64(-1), g)
	n = 3
	goto b
E:
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[222])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[223])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto I
	}
	P = O
J:
	x = P
	goto d
I:
	P = base.F64_neg(O)
	goto J
C:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
B:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
A:
	return base.F64_neg(o)
}
func Fn12624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, aI, aJ, aK, aL, I, e, J, X, Y, y, Z, aa, h, ab, K int32
	var ac, ad, z, ae, o, af, ag, ah, L, i, ai, aj, aM, ak, A, p int32
	var b, al, f, am, aN, q, an, ao, r, aO, s, ap, aq, t, aP, u int32
	var ar, as, at, v, aQ, au, g, c, d, aR, B, N, aS, av, aw, ax int32
	var O, P, C, j, k, D, ay, aT, az, E, Q, l, aU, F, G, R int32
	var aV, aW, H, aA, aB, aC, aX, S, aD, T, U, aE, w, aY, x, V int32
	var n, aF, aG, W int32
	_ = aL
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if aH < 0 {
		goto l
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[211]))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if aJ == 20541328 {
		goto m
	}
	aL = Fn12480(m, 20541328)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, _consts[226]))
	if aK&-1073741825 == I {
		o = aI
		goto d
	}
	e = l2 + 68
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J != 0 {
		goto n
	}
	X = I
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	Y = 1
	if J == 0 {
		o = Y
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = I | 1073741824
	if y != 0 {
		goto p
	}
	aa = Z
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if y == 0 {
		o = Y
		goto d
	}
	h = y
r:
	if h&1073741824 != 0 {
		ad = h
		goto s
	}
	ab = h | 1073741824
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == h {
		goto t
	}
	ac = K
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if K != h {
		goto v
	}
	ad = ab
s:
	Fn12492(m, e, ad, 1)
	a = m.M
v:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto w
	}
	ae = Z
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if z != 0 {
		h = z
		goto r
	}
	o = 1
d:
	if l1 < 2 {
		goto y
	}
	ak = base.B2i32(o == 0)
z:
	A = l0
	p = l1 + -1
A:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b == al {
		H = A
		aA = p
		goto h
	}
	f = al - b
	am = 0
	if b&3 == am {
		goto i
	}
	if f == 0 {
		goto i
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN != 10 {
		goto B
	}
	j = b
	k = f
b:
	D = j
	ay = k
C:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aT != 10 {
		goto D
	}
	E = D
E:
	if E != 0 {
		goto F
	}
	Q = f
G:
	if uint32(Q) < uint32(p) {
		goto H
	}
	l = p
I:
	if l == 0 {
		goto J
	}
	base.MemoryCopy(m, A, b, l)
J:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = aU + l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F
	G = A + l
	if E != 0 {
		w = G
		goto c
	}
	R = p - l
	if R == 0 {
		w = G
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == aV {
		H = G
		aA = R
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	S = G
	aD = R
	T = aW
K:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	U = S + 1
	if T&255 == 10 {
		w = U
		goto c
	}
	aE = aD + -1
	if aE != 0 {
		A = U
		p = aE
		goto A
	}
	w = U
c:
	if l0 != 0 {
		goto L
	}
	x = 0
e:
	if ak != 0 {
		W = x
		goto j
	}
	V = l2 + 68
M:
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	if n == n {
		goto N
	}
	aF = n
O:
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	if n != n {
		goto M
	}
	if n&1073741824 == 0 {
		goto P
	}
	aG = 1
	Fn12491(m, V, aG, aG)
	a = m.M
P:
	W = x
j:
	return W
f:
	if l1 != 1 {
		W = 0
		goto j
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aM)
	return l0
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ah + -1 | ah
	if o == 0 {
		goto f
	}
	L = l2 + 68
Q:
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	if i == i {
		goto R
	}
	ai = i
S:
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	if i != i {
		goto Q
	}
	if i&1073741824 == 0 {
		goto T
	}
	aj = 1
	Fn12491(m, L, aj, aj)
	a = m.M
T:
	goto f
l:
	af = 1
	if af < l1 {
		ak = af
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ag + -1 | ag
	goto f
n:
	X = J
	goto o
p:
	aa = y
	goto q
t:
	ac = ab
	goto u
w:
	ae = z
	goto x
R:
	ai = 0
	goto S
h:
	aB = Fn12623(m, l2)
	a = m.M
	if -1 < aB {
		S = H
		aD = aA
		T = aB
		goto K
	}
	aC = 0
	if H == l0 {
		x = aC
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aX&16 == 0 {
		x = aC
		goto e
	}
	w = H
	goto c
g:
	E = 0
	goto E
a:
	if g == 0 {
		goto g
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aR == 10 {
		P = c
		C = d
		goto k
	}
	if uint32(d) < 4 {
		P = c
		C = d
		goto k
	}
	B = c
	N = d
U:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	av = aS ^ 168430090
	aw = -2139062144
	if (16843008-av|av)&aw != aw {
		j = B
		k = N
		goto b
	}
	ax = B + 4
	O = N + -4
	if 3 < uint32(O) {
		B = ax
		N = O
		goto U
	}
	P = ax
	C = O
k:
	if C == 0 {
		goto g
	}
	j = P
	k = C
	goto b
i:
	g = base.B2i32(f != am)
	c = b
	d = f
	goto a
B:
	q = f + -1
	an = 0
	ao = base.B2i32(q != an)
	r = b + 1
	if r&3 == an {
		g = ao
		c = r
		d = q
		goto a
	}
	if q == 0 {
		g = ao
		c = r
		d = q
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 10 {
		j = r
		k = q
		goto b
	}
	s = f + -2
	ap = 0
	aq = base.B2i32(s != ap)
	t = b + 2
	if t&3 == ap {
		g = aq
		c = t
		d = s
		goto a
	}
	if s == 0 {
		g = aq
		c = t
		d = s
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aP == 10 {
		j = t
		k = s
		goto b
	}
	u = f + -3
	ar = 0
	as = base.B2i32(u != ar)
	at = 3
	v = b + at
	if v&at == ar {
		g = as
		c = v
		d = u
		goto a
	}
	if u == 0 {
		g = as
		c = v
		d = u
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ == 10 {
		j = v
		k = u
		goto b
	}
	au = f + -4
	g = base.B2i32(au != 0)
	c = b + 4
	d = au
	goto a
D:
	az = ay + -1
	if az != 0 {
		D = D + 1
		ay = az
		goto C
	}
	goto g
F:
	Q = E - b + 1
	goto G
H:
	l = Q
	goto I
L:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aY)
	x = l0
	goto e
N:
	aF = 0
	goto O
}
func Fn12735(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var P, b, o, p, Q, q, R, r, n, s, S, e, t, u, T, v int32
	var f, w int32
	var x, y, h, i, z, c, A, j, k, B, g, C, D, E, U, V int64
	var W, F, X, Y, Z, G, d, H, I, l, J, K, L, N, O, aa int64
	var ab int64
	_, _ = Q, R
	P = m.G0
	b = P - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if l1|(l2^int64(-9223372036854775807-1)) != 0 {
		goto c
	}
	x = 0
	if l4 == x {
		goto d
	}
	o = base.B2i32(l4 != x)
e:
	if o != 0 {
		goto b
	}
a:
	d = 32
	H = int64(uint64(l1) >> (uint(d) % 64))
	I = int64(uint64(l3) >> (uint(d) % 64))
	l = 4294967295
	J = l1 & l
	K = l3 & l
	L = J * K
	N = int64(uint64(L)>>(uint(d)%64)) + J*I
	O = N&l + H*K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l2*l3 + l4*l1 + H*I + int64(uint64(N)>>(uint(d)%64)) + int64(uint64(O)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = O<<(uint(d)%64) | L&l
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 48
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto a
c:
	if l3|(l4^int64(-9223372036854775807-1)) != 0 {
		goto f
	}
	y = 0
	if l2 == y {
		goto g
	}
	p = base.B2i32(l2 != y)
h:
	if p != 0 {
		goto b
	}
	goto a
d:
	o = base.B2i32(1 < uint64(l3))
	goto e
f:
	h = 0
	Q = base.B2i32(l2 < h)
	if l2 < h {
		goto i
	}
	i = l1
j:
	z = 0
	if l2 < h {
		goto k
	}
	c = l2
l:
	A = 0
	if c == A {
		goto m
	}
	q = base.B2i32(c < A)
n:
	if q != 0 {
		goto a
	}
	j = 0
	R = base.B2i32(l4 < j)
	if l4 < j {
		goto o
	}
	k = l3
p:
	B = 0
	if l4 < j {
		goto q
	}
	g = l4
r:
	C = 0
	if g == C {
		goto s
	}
	r = base.B2i32(g < C)
t:
	if r != 0 {
		goto a
	}
	D = 63
	E = l2>>(uint(D)%64) ^ l4>>(uint(D)%64)
	if E|E != 0 {
		goto u
	}
	n = 16
	s = b + n
	S = m.G0
	e = S - n
	m.G0 = e
	Fn12738(m, e, -1, 9223372036854775807, k, g, 0)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(s))) = V
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = U
	m.G0 = e + n
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if c == F {
		goto v
	}
	t = base.B2i32(uint64(F) < uint64(c))
w:
	if t != 0 {
		goto b
	}
	goto a
g:
	p = base.B2i32(1 < uint64(l1))
	goto h
i:
	i = h - l1
	goto j
k:
	c = z - (l2 + base.I64_extend_i32_u(base.B2i32(l1 != z)))
	goto l
m:
	q = base.B2i32(uint64(i) < 2)
	goto n
o:
	k = j - l3
	goto p
q:
	g = B - (l4 + base.I64_extend_i32_u(base.B2i32(l3 != B)))
	goto r
s:
	r = base.B2i32(uint64(k) < 2)
	goto t
u:
	u = b + 32
	T = m.G0
	v = 16
	f = T - v
	m.G0 = f
	Fn12738(m, f, 0, int64(-9223372036854775807-1), k, g, 0)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(u))) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = X
	m.G0 = f + v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == G {
		goto x
	}
	w = base.B2i32(uint64(c) <= uint64(G))
y:
	if w != 0 {
		goto a
	}
	goto b
v:
	t = base.B2i32(uint64(W) < uint64(i))
	goto w
x:
	w = base.B2i32(uint64(i) <= uint64(Z))
	goto y
}
