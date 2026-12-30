//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92"
	"unsafe"
)

func Fn279(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, h, n, D, E, as, F, G, H, I, at, au, i, av, J int32
	var aw, ax, r, ay, K, az, aA, aB, aC, L, o, N, aD, aE, aF, s int32
	var aG, e, aH, aI, O, P, aJ, aK, Q, aL, aM, aN, aO, R, j, S int32
	var aP, aQ, aR, t, aS, T, aT, U, V, u, W, v, aU, w, X, x int32
	var Y, Z, k, aV, aa, aW, aX, aY, aZ, a0, d, p, a1, f, a2, ab int32
	var a3, ac, a4, ad, a5, ae, af, a6, a7, a8, l, a9, ag, ba, bb, y int32
	var bc, ah, bd, be, bf, bg, ai, q, bh, aj, z, ak, bi, bj, bk, A int32
	var bl, bm, bn, bo, al, c, am, bp, an, bq, g, br, ao, bs, ap, bt int32
	var aq, b, ar, bu int32
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto m
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au == 0 {
		goto n
	}
	b = 0
a:
	ar = l0 + 88
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + -1
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, at, 16915269)
	a = m.M
	goto g
m:
	n = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(h+788)))
	E = 8192
	if uint32(D+E) < uint32(n) {
		I = 0
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if as != 0 {
		G = 1
		H = D
		goto p
	}
	Fn3722(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = base.B2i32(uint32(n) <= uint32(F+E))
	H = F
p:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(n))
o:
	m.G0 = n
	if I == 0 {
		goto g
	}
	goto f
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != av {
		r = 0
		goto q
	}
	J = 0
	aw = Fn64(m, l0)
	a = m.M
	if aw < J {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	r = ax
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ay+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(K+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(K+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aB == 0 {
		L = r
		goto h
	}
	if r == 0 {
		goto s
	}
	b = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = J
	goto a
h:
	o = 0
	if L != 0 {
		b = o
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != aD {
		s = N
		goto t
	}
	aE = Fn64(m, l0)
	a = m.M
	if aE < 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = aF
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aG+s<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH != 1 {
		R = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	aI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	O = Fn759(m, aI)
	a = m.M
	if O != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
c:
	if j == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aP {
		t = S
		goto w
	}
	aQ = Fn64(m, l0)
	a = m.M
	if aQ < 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aR
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aS+t<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if aT != 22 {
		U = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	U = T
y:
	V = U
z:
	if V == 0 {
		goto d
	}
	u = Fn165(m, l0)
	a = m.M
	if u == 0 {
		goto d
	}
	W = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < W {
		k = W
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + aU + -4
	X = v
A:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(Y+-4) < 3 {
		goto B
	}
	if Y != 0 {
		k = x
		goto j
	}
B:
	Z = X + -1
	if 0 < Z {
		w = w + -4
		X = Z
		goto A
	}
	k = x
j:
	if k == 0 {
		b = o
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aa = 20
	aW = *(*int32)(unsafe.Add(a, uint32(k+aa)))
	aX = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if u != 0 {
		goto C
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a0, 16942881)
	a = m.M
	p = aZ
k:
	if p != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn4698(m, a1, 8)
	a = m.M
	if f == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 1
E:
	if f == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		b = f
		goto a
	}
F:
	ab = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if ac == ab {
		ad = ab
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = a4
G:
	if ad == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
s:
	Fn281(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	L = aC
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 != 0 {
		b = o
		goto a
	}
	ae = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	if af == 4000 {
		goto H
	}
	a6 = Fn4805(m)
	a = m.M
	a7 = Fn3721(m, a6, 1)
	a = m.M
	if a7 == 0 {
		goto I
	}
H:
	Fn95(m, l0)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != a9 {
		y = 0
		goto J
	}
	ag = 0
	ba = Fn64(m, l0)
	a = m.M
	if ba < ag {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	y = bb
J:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bc+l<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	be = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bf == 0 {
		ai = y
		goto L
	}
	if y != 0 {
		goto e
	}
	Fn257(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ai = bg
L:
	q = 0
	if ai != 0 {
		c = q
		goto b
	}
	bh = Fn70(m, l0, 16)
	a = m.M
	if bh == 0 {
		goto l
	}
	aj = Fn165(m, l0)
	a = m.M
	if aj == 0 {
		goto l
	}
	z = Fn76(m, l0)
	a = m.M
	if z == 0 {
		c = q
		goto b
	}
	ak = 20
	bi = *(*int32)(unsafe.Add(a, uint32(z+ak)))
	bj = *(*int32)(unsafe.Add(a, uint32(z+24)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	A = Fn3509(m, aj, 1, be, bd, bi, bj, bk)
	a = m.M
	if A == 0 {
		goto M
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bl == 0 {
		c = A
		goto b
	}
M:
	bm = Fn4117(m)
	a = m.M
	if bm == 0 {
		c = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	c = 0
b:
	am = l0 + 88
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bp + -1
	if c == 0 {
		goto N
	}
	an = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, bq, 8)
	a = m.M
	if g == an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g+4))) = an
O:
	if g == 0 {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if br == 0 {
		b = g
		goto a
	}
P:
	ao = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bs+88)))
	if ap == ao {
		aq = ao
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bt
Q:
	if aq == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto c
i:
	j = R
	goto c
v:
	P = Fn75(m, l0, O)
	a = m.M
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Q = 20
	aL = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	aM = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	aO = Fn3510(m, P, 1, aJ, aK, aL, aM, aN)
	a = m.M
	R = aO
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto z
C:
	d = Fn4698(m, aY, 24)
	a = m.M
	if d == 0 {
		p = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aX
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(d+12))) = az
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aA
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
	p = d
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	b = o
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = ag
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bn == 0 {
		c = q
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo != 0 {
		c = q
		goto b
	}
	al = Fn258(m, l0)
	a = m.M
	if al != 0 {
		c = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto e
}
func Fn333(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, d, l, n, P, o, p, q, r, Q, R, s, t, e int32
	var u, S, T, U, f, V, v, W, w, x, y, z, X, Y, Z, g int32
	var aa, A, ab, B, C, ac, D, ad, E, ae, F, af, h, G, ag, ah int32
	var ai, i, aj, H, ak, I, J, al, am, K, an, L, ao, N, c, O int32
	var ap int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto a
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = Fn343(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != S {
		f = u
		goto h
	}
	T = Fn64(m, l0)
	a = m.M
	if T < 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = U
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(V+f<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != 17 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
j:
	x = w
k:
	if x == 0 {
		goto c
	}
	y = 12
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	if z != X {
		g = z
		goto l
	}
	Y = Fn64(m, l0)
	a = m.M
	if Y < 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Z
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if ab != y {
		B = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	B = A
n:
	C = B
o:
	if C == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		c = e
		goto b
	}
	D = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if E == D {
		F = D
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ae
p:
	if F == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	c = 0
b:
	O = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, Q, 16915269)
	a = m.M
	goto f
g:
	d = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(d) {
		r = 0
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if P != 0 {
		p = 1
		q = l
		goto r
	}
	Fn3722(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(d) <= uint32(o+n))
	q = o
r:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(d))
q:
	m.G0 = d
	if r == 0 {
		goto f
	}
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		goto a
	}
	h = Fn343(m, l0)
	a = m.M
	if h == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G != ag {
		i = G
		goto s
	}
	ah = Fn64(m, l0)
	a = m.M
	if ah < 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ai
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(aj+i<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if ak != 17 {
		I = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	I = H
u:
	J = I
v:
	if J == 0 {
		goto d
	}
	al = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if al == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		c = h
		goto b
	}
	K = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if L == K {
		N = K
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ao
w:
	if N == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	x = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	J = 0
	goto v
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var an, d, H, ao, I, ap, J, t, aq, ar, K, as, L, at, au, av int32
	var aw, u, N, ax, ay, O, P, Q, b, az, o, aA, p, aB, R, q int32
	var aC, v, j, S, T, U, V, w, W, X, Y, x, Z, aa, aD, k int32
	var c, y, aE, aF, z, ab, A, aG, ac, aH, f, ad, r, s, aI, ae int32
	var aJ, af, ag, l, ah, aK, aL, B, aM, C, ai, g, D, aN, aO, E int32
	var F, aP, aQ, aR, aS, aT, h, aj, aU, ak, n, G, i, al, e int32
	var am float64
	_, _, _, _ = aw, ax, ay, aG
	an = m.G0
	d = an - 48
	m.G0 = d
	am = Fn1341(m, l0)
	a = m.M
	if base.F64_ne(am, float64(-1)) != 0 {
		goto h
	}
	H = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if I == H {
		J = H
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ap
m:
	if J == 0 {
		goto h
	}
	t = 0
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if K == t {
		L = t
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = as
n:
	at = Fn4118(m, L, aq)
	a = m.M
	if at == 0 {
		e = t
		goto a
	}
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = Fn4103(m, av, 16975170, d+32)
	a = m.M
	e = au
a:
	m.G0 = d + 48
	return e
h:
	O = 0
	if l4 < O {
		goto p
	}
	P = l4
q:
	Q = 0
	b = Fn5197(m, am, base.I32_extend8_s(l5), P, int32(uint32(l3)>>1)&4, Q)
	a = m.M
	if b == Q {
		e = O
		goto a
	}
	if b&3 == 0 {
		j = b
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 0 {
		goto r
	}
	c = b - b
s:
	if l7 == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l7+256)))
	if y == 0 {
		z = l7
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if aE == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y+20)))
	z = aF
i:
	ab = 0
	if c == ab {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l7+260)))
	if c < 0 {
		goto v
	}
	if A^2147483647 < c {
		goto w
	}
	f = A + c
x:
	ad = 256
	r = l7 + ad
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		ae = ad
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s+8)))
	ae = aI
y:
	if f <= ae {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l7+268)))
	if aJ == 0 {
		l = f
		goto z
	}
	af = base.I32_div_s(f, int32(4))
	if af^2147483647 < f {
		goto A
	}
	ag = af
B:
	l = ag + f
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if s == 0 {
		goto C
	}
	if ah == 0 {
		goto D
	}
	aK = Fn643(m, s, l)
	a = m.M
	if aK == 0 {
		goto f
	}
	g = -1
b:
	if g < 0 {
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(l7+256)))
	if D == 0 {
		E = l7
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l7+264)))
	if aN == 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D+20)))
	E = aO
k:
	F = E + (l8 - z)
	if F != 0 {
		goto G
	}
E:
	Fn2365(m, b)
	a = m.M
	e = ab
	goto a
o:
	u = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if !(l1 < u) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l5
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		ax = Fn4103(m, N, 16975113, d)
		a = m.M
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l5
	ay = Fn4103(m, N, 16975060, d+16)
	a = m.M
	e = u
	goto a
p:
	P = 6
	goto q
d:
	c = k - b
	goto s
c:
	S = j + -5
	T = j + -4
H:
	U = 4
	V = S + U
	w = T + U
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = w
		goto H
	}
	Y = V
	x = w
I:
	Z = 1
	aa = Y + Z
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aD != 0 {
		Y = aa
		x = x + Z
		goto I
	}
	k = aa
	goto d
r:
	o = b + 1
	if o&3 == 0 {
		j = o
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aA == 0 {
		k = o
		goto d
	}
	p = b + 2
	if p&3 == 0 {
		j = p
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aB == 0 {
		k = p
		goto d
	}
	R = 3
	q = b + R
	if q&R == 0 {
		j = q
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aC == 0 {
		k = q
		goto d
	}
	v = b + 4
	if v&3 != 0 {
		k = v
		goto d
	}
	j = v
	goto c
t:
	if -1 < c {
		goto J
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aQ, 16907759)
	a = m.M
	i = aP
e:
	Fn2365(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	if i != 0 {
		goto K
	}
	al = 0
L:
	e = al
	goto a
u:
	z = y + 16
	goto i
G:
	if c == 0 {
		goto M
	}
	base.MemoryCopy(m, F, b, c)
M:
	Fn2365(m, b)
	a = m.M
	e = F + c
	goto a
j:
	g = 0
	goto b
v:
	ac = A + c
	if -1 < ac {
		f = ac
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aH, 16907595)
	a = m.M
	g = -1
	goto b
w:
	aG = Fn4137(m)
	a = m.M
	g = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l7+260))) = f
	goto j
A:
	ag = 0
	goto B
C:
	if ah == 0 {
		goto N
	}
	B = Fn640(m, 0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	if B != 0 {
		goto O
	}
	g = -1
	goto b
D:
	aL = Fn779(m, r, l)
	a = m.M
	if aL == 0 {
		goto f
	}
	g = -1
	goto b
l:
	base.MemoryCopy(m, ai, l7, int32(256))
	goto f
N:
	C = Fn740(m, 0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	if C != 0 {
		goto P
	}
	g = -1
	goto b
O:
	aM = *(*int32)(unsafe.Add(a, uint32(B+20)))
	ai = aM
	goto l
P:
	ai = C + 16
	goto l
F:
	E = D + 16
	goto k
J:
	if b == 0 {
		goto Q
	}
	if c == 1 {
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		i = aR*24 + 20268852
		goto e
	}
Q:
	if c == 0 {
		i = 20268832
		goto e
	}
	if !(uint32(c) < 2147483631) {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aT, 16928966)
		a = m.M
		i = aS
		goto e
	}
	h = Fn2372(m, c+17)
	a = m.M
	if h == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aj + 1
S:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c+16))) = uint8(aU)
	n = h
T:
	if b == 0 {
		G = n
		goto g
	}
	if c == 0 {
		G = n
		goto g
	}
	base.MemoryCopy(m, n+16, b, c)
	i = n
	goto e
g:
	i = G
	goto e
R:
	ak = Fn4137(m)
	a = m.M
	if ak != 0 {
		n = ak
		goto T
	}
	G = 0
	goto g
K:
	al = l8
	goto L
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, s, ao, n, t, i, F, G, H, I, J, ap, K, L, j, u int32
	var N, o, p, aq, ar, O, g, P, Q, R, S, v, T, as, U, at int32
	var b, V, d, k, w, W, au, X, Y, Z, x, av, aa, q, ab, y int32
	var ac, aw, ax, ay, ad, az, ae, z, aA, aB, A, r, e, aC, aD, aE int32
	var aF, aG, h, af, aH, ag, l, B, c, aI, aJ, ah, aK, ai, C, aL int32
	var aM, D, aj, ak, E, al, am, f int32
	an = m.G0
	s = an - 16
	m.G0 = s
	if l3 == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = ao
g:
	i = 0
	F = Fn4244(m, l1, l2, i, l3, 20155200, i, 1, i, i, s+12)
	a = m.M
	if F == i {
		f = i
		goto a
	}
	G = F
	H = t
n:
	I = 0
	if l2 == I-H {
		L = I
		goto o
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	K = Fn2163(m, ap)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	L = K
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = 0
	N = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if p == N {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = ar + -1
	Fn2197(m, p)
	a = m.M
	g = p
q:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	v = g + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	T = g + -4
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | as&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = u
	*(*int32)(unsafe.Add(a, uint32(g+8))) = u
	U = P + 3824
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	b = g
r:
	if b == 0 {
		f = u
		goto a
	}
	V = 0
	d = V
s:
	if d < j {
		goto t
	}
	f = b
a:
	m.G0 = s + 16
	return f
m:
	n = 0
	if l1 == n {
		t = n
		goto g
	}
	if uint32(l2) < 2 {
		G = l1
		H = n
		goto n
	}
	t = n
	goto g
u:
	b = N
	goto r
p:
	O = Fn4220(m, 20187664)
	a = m.M
	if O == 0 {
		goto u
	}
	g = O
	goto q
v:
	E = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		f = E
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		f = E
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = E
	goto a
t:
	k = 0
	w = l0
w:
	W = w + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	switch au + -10 {
	case 0:
		goto x
	default:
	case 3:
		goto y
	}
	X = 1
	Y = k + X
	if V-j+d+Y != 0 {
		k = Y
		w = w + X
		goto w
	}
	y = j
	ac = j
z:
	if d != 0 {
		goto c
	}
	if y != j {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aw != 20154224 {
		goto c
	}
	if l0 == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if ay&33554432 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
A:
	az = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ae = b + 8
	z = *(*int32)(unsafe.Add(a, uint32(ae)))
	if az <= z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = z + 1
	aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aA+z<<2))) = l0
	A = 0
i:
	if A != 0 {
		goto d
	}
	f = b
	goto a
e:
	if L != 0 {
		goto C
	}
	ab = d + k
D:
	y = ab
	ac = q
	goto z
x:
	q = d + k + 1
	goto e
y:
	Z = d + k
	x = Z + 1
	if j <= x {
		q = x
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(W+17))))
	if av == 10 {
		goto E
	}
	aa = x
F:
	q = aa
	goto e
E:
	aa = Z + 2
	goto F
C:
	ab = q
	goto D
d:
	goto v
c:
	r = l0 + 16 + d
	e = y - d
	if -1 < e {
		goto G
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aD, 16907759)
	a = m.M
	c = aC
b:
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	if aJ&33554432 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
H:
	aK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ai = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aK <= C {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = C + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aL+C<<2))) = c
	D = 0
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	if D == 0 {
		d = ac
		goto s
	}
	goto d
h:
	Fn4147(m, 16960581, 569)
	a = m.M
	A = -1
	goto i
B:
	aB = Fn1566(m, b, l0)
	a = m.M
	A = aB
	goto i
G:
	if r == 0 {
		goto J
	}
	if e == 1 {
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		c = aE*24 + 20268852
		goto b
	}
J:
	if e == 0 {
		c = 20268832
		goto b
	}
	if !(uint32(e) < 2147483631) {
		aF = 0
		aG = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aG, 16928966)
		a = m.M
		c = aF
		goto b
	}
	h = Fn2372(m, e+17)
	a = m.M
	if h == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = af + 1
L:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = e
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e+16))) = uint8(aH)
	l = h
M:
	if r == 0 {
		B = l
		goto f
	}
	if e == 0 {
		B = l
		goto f
	}
	base.MemoryCopy(m, l+16, r, e)
	c = l
	goto b
f:
	c = B
	goto b
K:
	ag = Fn4137(m)
	a = m.M
	if ag != 0 {
		l = ag
		goto M
	}
	B = 0
	goto f
j:
	Fn4147(m, 16960581, 569)
	a = m.M
	D = -1
	goto k
I:
	aM = Fn1566(m, b, c)
	a = m.M
	D = aM
	goto k
}
func Fn994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, v, w, k, l, x, y, z, n, A, Q, B, o, p, c, C int32
	var D, E, R, F, S, G, q, T, H, U, I, V, i, r, W, X int32
	var j, Y, Z, J, d, b, s, K, L, g int32
	var aa, ab, t, u, ac, e, f, N, O, P float64
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l0 != 20158236 {
		goto d
	}
	if h != 20158236 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	return l1
a:
	return g
d:
	if h == 20158236 {
		goto g
	}
	w = 20158236
	k = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if k != 0 {
		goto h
	}
	l = h
i:
	if l != w {
		goto j
	}
	p = 1
e:
	if p == 0 {
		goto k
	}
g:
	aa = *(*float64)(unsafe.Add(a, uint32(l1+16)))
	ab = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	e = aa
	f = ab
b:
	if base.F64_ne(f, float64(-1)) != 0 {
		O = e
		P = f
		goto l
	}
	N = e
m:
	q = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if H == q {
		I = q
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = U
n:
	if I != 0 {
		g = q
		goto a
	}
	O = N
	P = float64(-1)
l:
	V = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if r == V {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = X + -1
	d = r
f:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+16))) = O
	*(*float64)(unsafe.Add(a, uint32(d+8))) = P
	b = d
p:
	if l0 != 20158236 {
		goto q
	}
	return b
k:
	c = Fn974(m, l1)
	a = m.M
	if c == 0 {
		goto r
	}
	t = *(*float64)(unsafe.Add(a, uint32(c+16)))
	u = *(*float64)(unsafe.Add(a, uint32(c+8)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		e = t
		f = u
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		e = t
		f = u
		goto b
	}
	Fn2144(m, c)
	a = m.M
	e = t
	f = u
	goto b
c:
	p = o
	goto e
h:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z < 1 {
		o = y
		goto c
	}
	n = k + 16
	A = z
s:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if Q == w {
		goto t
	}
	B = A + -1
	if B == 0 {
		o = y
		goto c
	}
	n = n + 4
	A = B
	goto s
u:
	o = 0
	goto c
j:
	x = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if x != 0 {
		l = x
		goto i
	}
	goto u
t:
	p = 1
	goto e
r:
	E = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if F == E {
		G = E
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = S
v:
	if G != 0 {
		N = float64(0)
		goto m
	}
	ac = Fn1341(m, l1)
	a = m.M
	e = float64(0)
	f = ac
	goto b
o:
	j = Fn2372(m, 24)
	a = m.M
	if j == 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[0]))
		Z = Fn1132(m, Y)
		a = m.M
		b = Z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20158236
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < J {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = J + 1
	d = j
	goto f
q:
	if b == 0 {
		return b
	}
	s = Fn862(m, l0, b)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		g = s
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		g = s
		goto a
	}
	Fn2144(m, b)
	a = m.M
	g = s
	goto a
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, G, c, q, r, H, I, J, e, K, L, s, N, t, O int32
	var P, Q, f, R, g, S, T, u, U, V, W, h, i, j, v, w int32
	var x, k, y, X, z, l, n, o, Y, p, Z, aa, A, ab, B, ac int32
	var ad, ae, C, D, af, ag, E, ah, d int32
	_, _, _ = Q, W, ae
	F = m.G0
	b = F - 48
	m.G0 = b
	if l2 != 0 {
		c = l2
		goto d
	}
	if l1 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = G
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if H < q {
		goto f
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == I {
		s = q
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+84)))
	s = L << 3 >> 31 & e
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = 12
	O = *(*int32)(unsafe.Add(a, uint32(N+t)))
	P = *(*int32)(unsafe.Add(a, uint32(r+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	Q = Fn4103(m, J, 17001955, b+16)
	a = m.M
	d = 0
a:
	m.G0 = b + 48
	return d
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if i != 0 {
		goto h
	}
	j = c
i:
	if j != h {
		goto j
	}
	n = 1
c:
	if n != 0 {
		goto k
	}
	o = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == o {
		A = o
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	A = aa << 3 >> 31 & p
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = 12
	ac = *(*int32)(unsafe.Add(a, uint32(ab+B)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+B)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	ae = Fn4103(m, Y, 17045861, b+32)
	a = m.M
	d = o
	goto a
e:
	f = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == f {
		u = f
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(g+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+84)))
	u = T << 3 >> 31 & g
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	W = Fn4103(m, R, 16917715, b)
	a = m.M
	d = f
	goto a
k:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	if af&2 == C {
		E = C
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = ag
n:
	ah = Fn2068(m, D, c, 0, E)
	a = m.M
	d = ah
	goto a
b:
	n = l
	goto c
h:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if x < 1 {
		l = w
		goto b
	}
	k = i + 16
	y = x
o:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == h {
		goto p
	}
	z = y + -1
	if z == 0 {
		l = w
		goto b
	}
	k = k + 4
	y = z
	goto o
q:
	l = base.B2i32(h == 20217688)
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if v != 0 {
		j = v
		goto i
	}
	goto q
p:
	n = 1
	goto c
}
func Fn1047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, o, j, e, p, q, k, H, I, f, l, r, s, J, n int32
	var K, h, t, u, v, w, L, x, c, y, N, z, O, P, A, Q int32
	var R, S, B, d, i, C, D, E, F, g int32
	_, _ = O, Q
	G = m.G0
	b = G - 32
	m.G0 = b
	if l2 != 0 {
		goto i
	}
	o = 16
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if j != 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		k = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	k = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
m:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if K&2 == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(n+440)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		x = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	c = h
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == 0 {
		goto g
	}
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	if l2 != 0 {
		goto p
	}
	z = 16866670
q:
	O = Fn4103(m, N, z, b)
	a = m.M
	d = c
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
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
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	g = -1
b:
	m.G0 = b + 32
	return g
r:
	J = Fn2158(m, q, 20280032, b+24)
	a = m.M
	if J < 0 {
		goto a
	}
	goto m
k:
	if l2 != 0 {
		goto s
	}
	H = Fn862(m, j, l1)
	a = m.M
	f = H
t:
	if f != 0 {
		goto u
	}
	g = -1
	goto b
i:
	o = 12
	goto j
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q != 0 {
		goto r
	}
	k = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	I = Fn859(m, j, b+24, 2, 0)
	a = m.M
	f = I
	goto t
u:
	l = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		g = l
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		g = l
		goto b
	}
	Fn2144(m, f)
	a = m.M
	g = l
	goto b
e:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	if l2 != 0 {
		goto v
	}
	B = 16866609
w:
	Fn4116(m, S, B)
	a = m.M
	d = R
	goto h
f:
	c = x
	goto o
n:
	u = *(*int32)(unsafe.Add(a, uint32(n+12)))
	v = Fn12692(m, u, 46)
	a = m.M
	if v != 0 {
		goto x
	}
	w = u
y:
	L = Fn3052(m, w)
	a = m.M
	x = L
	goto f
x:
	w = v + 1
	goto y
g:
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	if l2 != 0 {
		goto z
	}
	A = 16866633
A:
	Q = Fn4103(m, P, A, b+16)
	a = m.M
	d = c
	goto h
p:
	z = 16864999
	goto q
z:
	A = 16864963
	goto A
v:
	B = 16864940
	goto w
}
func Fn1211(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, G, H, I, h, J, f, d, K, L, N, O, P, Q, R int32
	var S, l, c, p, T, U, V, W, X, o, q, Y, n, Z, aa, ab int32
	var g, r, s, t, ac, i, u, ad, ae, v, w, x, y, af, j, z int32
	var ag, ah, A, e, B, C, D, E, k int32
	_, _, _ = N, S, V
	F = m.G0
	b = F - 64
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if G != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[14]))
	k = H
a:
	m.G0 = b + 64
	return k
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	h = Fn2152(m, I)
	a = m.M
	if h == 0 {
		k = 0
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = Fn2152(m, J)
	a = m.M
	if f != 0 {
		goto g
	}
	e = 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	if f == 0 {
		k = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		k = e
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		k = e
		goto a
	}
	Fn2144(m, f)
	a = m.M
	k = e
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16801820
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[3]))
		N = Fn4103(m, L, 16797031, b)
		a = m.M
		e = K
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16902900
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[3]))
		S = Fn4103(m, R, 16859100, b+16)
		a = m.M
		e = Q
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if c < 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if p <= c {
		goto b
	}
	if l < 0 {
		goto b
	}
	if p < l {
		goto b
	}
	if l != c+1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&16 != 0 {
		goto h
	}
	V = Fn4136(m)
	a = m.M
	g = -1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if uint32(g) < 65536 {
		goto i
	}
	r = 16970719
j:
	if uint32(g) < 256 {
		goto k
	}
	s = r
l:
	t = b + 32
	ac = m.G0
	i = ac - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	u = i + 12
	Fn2994(m, u)
	a = m.M
	ad = Fn3065(m, u, s, t)
	a = m.M
	if -1 < ad {
		goto m
	}
	Fn2998(m, i+12)
	a = m.M
	v = 0
n:
	m.G0 = i + 48
	e = v
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	w = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l + w
	x = 48
	y = b + x
	af = m.G0
	j = af - x
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	z = j + 12
	Fn2994(m, z)
	a = m.M
	ag = Fn3065(m, z, 16970495, y)
	a = m.M
	if w < ag {
		goto o
	}
	Fn2998(m, j+12)
	a = m.M
	A = 0
p:
	m.G0 = j + 48
	e = A
	goto c
h:
	if c < 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if c < W {
		goto r
	}
q:
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, X, 16929449)
	a = m.M
	g = -1
	goto d
r:
	o = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if o&32 == 0 {
		goto s
	}
	if o&64 != 0 {
		goto t
	}
	q = 28
u:
	n = d + q
v:
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+c<<2)))
	g = ab
	goto d
s:
	Y = *(*int32)(unsafe.Add(a, uint32(d+28)))
	n = Y
	goto v
t:
	q = 20
	goto u
x:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(n+c<<1))))
	g = aa
	goto d
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	g = Z
	goto d
i:
	r = 16970837
	goto j
k:
	s = 16970955
	goto l
m:
	ae = Fn3011(m, i+12)
	a = m.M
	v = ae
	goto n
o:
	ah = Fn3011(m, j+12)
	a = m.M
	A = ah
	goto p
}
func Fn1371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, j, k, A, B, C, l, D, aa, E, n, o, ab, ac, ad int32
	var e, ae, af, ag, F, ah, ai, G, aj, H, ak, I, J, p, K, q int32
	var r, L, N, O, s, P, al, Q, t, u, am, an, ao, f, ap, aq int32
	var ar, R, as, at, S, au, T, av, U, V, aw, ax, ay, g, v, az int32
	var aA, h, aB, aC, W, d, w int32
	var aD, aE, aF, b, x, aG, aH, aI, c, y, X float64
	var Y, Z int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20182860 {
		goto k
	}
	z = 20182860
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != z {
		goto n
	}
	o = 1
f:
	if o == 0 {
		goto o
	}
k:
	aD = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	x = aD
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20182860 {
		goto p
	}
	K = 20182860
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != K {
		goto s
	}
	u = 1
h:
	if u == 0 {
		goto t
	}
p:
	aG = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	y = aG
u:
	if base.F64_ne(y, float64(0)) != 0 {
		X = y
		goto i
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, ax, 16875756)
	a = m.M
	return aw
c:
	return w
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&1 == 0 {
		goto v
	}
	ad = m.G0
	e = ad - 16
	m.G0 = e
	if l0 != 0 {
		goto w
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = e + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		x = b
		goto g
	}
	G = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if H == G {
		I = G
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ak
x:
	if I == 0 {
		x = float64(-1)
		goto g
	}
	return 0
d:
	o = n
	goto f
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto d
	}
	l = j + 16
	D = C
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa == z {
		goto z
	}
	E = D + -1
	if E == 0 {
		n = B
		goto d
	}
	l = l + 4
	D = E
	goto y
A:
	n = 0
	goto d
n:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto m
	}
	goto A
z:
	o = 1
	goto f
v:
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < J {
		w = 20199428
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = J + 1
	return 20199428
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&1 == 0 {
		ag = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ag, 16951298)
		a = m.M
		b = float64(-1)
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(F)) {
		ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(ah * (1 - F&3))
		goto a
	}
	aE = Fn1695(m, l0, e+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(Y < 1025) {
		ai = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, ai, 16802109)
		a = m.M
		b = float64(-1)
		goto a
	}
	aF = Fn12583(m, aE, base.I32_wrap_i64(Y))
	a = m.M
	b = aF
	goto a
i:
	ay = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if v == ay {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = aA + -1
	d = v
j:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = base.F64_div(x, X)
	w = d
	goto c
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&1 == 0 {
		goto C
	}
	ao = m.G0
	f = ao - 16
	m.G0 = f
	if l1 != 0 {
		goto D
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	c = float64(-1)
b:
	m.G0 = f + 16
	if base.F64_ne(c, float64(-1)) != 0 {
		y = c
		goto u
	}
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if T == S {
		U = S
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = av
E:
	if U == 0 {
		X = float64(-1)
		goto i
	}
	return 0
e:
	u = t
	goto h
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto e
	}
	s = q + 16
	P = O
F:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al == K {
		goto G
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto e
	}
	s = s + 4
	P = Q
	goto F
H:
	t = 0
	goto e
s:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto r
	}
	goto H
G:
	u = 1
	goto h
C:
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < V {
		w = 20199428
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = V + 1
	return 20199428
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&1 == 0 {
		ar = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ar, 16951298)
		a = m.M
		c = float64(-1)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(R)) {
		as = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		c = base.F64_convert_i32_s(as * (1 - R&3))
		goto b
	}
	aH = Fn1695(m, l1, f+8)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if !(Z < 1025) {
		at = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, at, 16802109)
		a = m.M
		c = float64(-1)
		goto b
	}
	aI = Fn12583(m, aH, base.I32_wrap_i64(Z))
	a = m.M
	c = aI
	goto b
B:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[0]))
		aC = Fn1132(m, aB)
		a = m.M
		return aC
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < W {
		d = h
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = W + 1
	d = h
	goto j
}
func Fn1393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, aa, c, q, ab, ac, C, j, k, ad, ae, D, d, E, F, G int32
	var H, r, I, af, J, ag, b, s, K, L, l, t, u, ah, ai, f int32
	var aj, N, ak, v, O, P, g, n, al, h, am, an, Q, ao, R, w int32
	var ap, aq, x, ar, o, S, T, as, y, at, au, i, av, aw, U, ax int32
	var V, z, ay, az, A, W, X, B, Y, Z, e int32
	p = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if k == C {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = ae + -1
	Fn2197(m, k)
	a = m.M
	d = k
m:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = d + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	I = d + -4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = p
	*(*int32)(unsafe.Add(a, uint32(d+8))) = p
	J = E + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	b = d
n:
	if b == 0 {
		e = p
		goto a
	}
	s = ac & -2
	K = s + 48
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L < 1 {
		goto o
	}
	l = 40
	t = 0
	u = L
p:
	ah = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+l)))
	f = ai & -2
	if f == 0 {
		o = u
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s+76)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aj+t+16))))
	if N == 128 {
		goto q
	}
	if N&64 == 0 {
		goto d
	}
q:
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ak != 20155656 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if v == 0 {
		o = u
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O < 1073741824 {
		g = O
		n = v
		goto e
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(s+72)))
	h = *(*int32)(unsafe.Add(a, uint32(al+l+-24)))
	if h == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+84)))
	if an&33554432 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if ao <= w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = w + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ap+w<<2))) = h
	x = 0
g:
	if x < 0 {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	o = ar
c:
	S = t + 1
	if S < o {
		l = l + 4
		t = S
		u = o
		goto p
	}
o:
	T = q + 28
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if as == 0 {
		goto h
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
u:
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	au = Fn1785(m, at, c+12, c+8, c+4, 0)
	a = m.M
	if au == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+84)))
	if aw&33554432 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b+16)))
	V = b + 8
	z = *(*int32)(unsafe.Add(a, uint32(V)))
	if ax <= z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = z + 1
	ay = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ay+z<<2))) = i
	A = 0
j:
	if -1 < A {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	e = 0
a:
	m.G0 = c + 16
	return e
x:
	b = C
	goto n
l:
	D = Fn4220(m, 20187664)
	a = m.M
	if D == 0 {
		goto x
	}
	d = D
	goto m
h:
	e = b
	goto a
t:
	B = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		e = B
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		e = B
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = B
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = g + 1
	if 1073741822 < g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if g != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
d:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto b
	}
	g = P
	n = f
	goto e
f:
	Fn4147(m, 16960581, 569)
	a = m.M
	x = -1
	goto g
s:
	aq = Fn1566(m, b, h)
	a = m.M
	x = aq
	goto g
i:
	Fn4147(m, 16960581, 569)
	a = m.M
	A = -1
	goto j
w:
	az = Fn1566(m, b, i)
	a = m.M
	A = az
	goto j
}
func Fn1412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, O, k, l, n, P, Q, R, o, S, T, p, f, b, q int32
	var r, s, c, d, t, u, v, w, x, U, g, y, z, A, B, C int32
	var D, E, F, G, H, I, J, i, V, K, W, L, N, e int32
	h = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20183584 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if O&536870912 == 0 {
		e = h
		goto a
	}
l:
	if l1 != 0 {
		goto m
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if n == k {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if P != 0 {
		p = k
		goto b
	}
n:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, l, R, 16920368)
	a = m.M
	f = Q
c:
	if f == 0 {
		e = h
		goto a
	}
	b = Fn571(m, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	if b == 0 {
		e = h
		goto a
	}
	s = Fn572(m, b)
	a = m.M
	if s == 0 {
		goto e
	}
	c = s
o:
	d = Fn504(m, l1, c)
	a = m.M
	if d != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	v = -1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = v
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		e = v
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return -1
a:
	return e
b:
	f = p
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20190240 {
		goto q
	}
	if o != 20193232 {
		goto r
	}
q:
	S = Fn1835(m, l1)
	a = m.M
	f = S
	goto c
r:
	T = Fn583(m, l1, 20292876)
	a = m.M
	p = T
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	i = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if K == i {
		L = i
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = W
s:
	if L != 0 {
		goto t
	}
	N = i
u:
	e = N
	goto a
p:
	U = Fn1413(m, l0, c, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < U {
		goto v
	}
	if 1073741823 < g {
		goto h
	}
	y = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	B = -1
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		e = B
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		e = B
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return -1
v:
	if 1073741823 < g {
		goto j
	}
	E = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	H = Fn572(m, b)
	a = m.M
	if H != 0 {
		c = H
		goto o
	}
	goto e
t:
	N = -1
	goto u
}
func Fn1413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, aN, y, l, aO, z, A, aP, Q, c, aQ, B, R, S int32
	var T, n, o, U, V, aR, W, aS, X, p, h, q, Y, i, Z, aT int32
	var C, aa, ab, aU, D, ac, E, F, ad, aV, G, ae, af, ag, r, ah int32
	var ai, H, s, aW, aj, ak, al, t, am, an, ao, u, ap, aq, aX, aY int32
	var f, aZ, ar, as, a0, v, w, a1, a2, at, d, au, av, aw, ax, ay int32
	var I, az, a3, aA, a4, x, a5, j, a6, aB, aC, g, a7, aD, aE, a8 int32
	var aF, a9, aG, aH, ba, aI, J, aJ, aK, bb, k, e, K, L, bc, bd int32
	var be, aL, aM, bf, N int32
	_ = ba
	O = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	y = -1
	l = Fn1414(m, b, l1, O, O)
	a = m.M
	if l == -2 {
		e = y
		goto a
	}
	if l < 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aO, 16781418)
	a = m.M
	return -1
g:
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if bc&32 != 0 {
		goto p
	}
	if L == 20193232 {
		goto q
	}
	bd = Fn2627(m, L, 20193232)
	a = m.M
	if bd == 0 {
		goto r
	}
q:
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, be, 16792923)
	a = m.M
	N = -1
h:
	return N
a:
	return e
n:
	t = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if t != 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = an + 88
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = am
	if u == am {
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
	Fn2144(m, u)
	a = m.M
d:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[21]))
	f = Fn862(m, aY, l1)
	a = m.M
	if f == aX {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4107(m, an, aZ, f)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	return -1
o:
	z = P + 40 + l<<2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN&-2+76)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aP+l+16))))
	if Q == 128 {
		goto u
	}
	c = A & -2
	if Q&64 == 0 {
		goto i
	}
	if A == 1 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aQ == 20155656 {
		R = c
		goto j
	}
i:
	if l2 != c {
		goto v
	}
	return 0
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ak < 1073741824 {
		goto w
	}
	al = l2 | 1
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	return 0
v:
	if c == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if W != 0 {
		goto y
	}
	p = 1
z:
	h = Fn2567(m, p)
	a = m.M
	if h != 0 {
		goto A
	}
	H = -1
k:
	if H < 0 {
		e = y
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if s&1 != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto b
B:
	if l2 != B {
		goto b
	}
	return 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = S + 1
C:
	T = R + 8
	n = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = l2
	o = 0
	if n == o {
		e = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		e = o
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		e = o
		goto a
	}
	Fn2144(m, n)
	a = m.M
	return 0
u:
	B = A & -2
	if B == 0 {
		goto B
	}
	R = B
	goto j
y:
	aS = Fn2568(m, W)
	a = m.M
	X = aS + 1
	if X != 0 {
		p = X
		goto z
	}
	H = -1
	goto k
A:
	q = p + -1
	if q < 1 {
		goto l
	}
	if p == 2 {
		F = 0
		goto D
	}
	Y = b + 36
	i = 20
	Z = 0
E:
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = *(*int32)(unsafe.Add(a, uint32(aT+i+-4)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
F:
	ab = h + i
	*(*int32)(unsafe.Add(a, uint32(ab+-4))) = C
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	D = *(*int32)(unsafe.Add(a, uint32(aU+i)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(ab))) = D
	E = Z + 2
	if q&2147483646 != E {
		i = i + 8
		Z = E
		goto E
	}
	if q&1 == 0 {
		goto l
	}
	F = E
D:
	ad = 16
	aV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	G = *(*int32)(unsafe.Add(a, uint32(aV+F<<2+ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
H:
	*(*int32)(unsafe.Add(a, uint32(h+ad+F<<2))) = G
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
I:
	*(*int32)(unsafe.Add(a, uint32(h+q<<2+16))) = c
	ag = b + 36
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	if r == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto f
	}
	Fn2144(m, r)
	a = m.M
f:
	H = 0
	goto k
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 1
	al = l2
	goto x
s:
	if l2 != 0 {
		K = t
		goto g
	}
	a5 = m.G0
	j = a5 - 16
	m.G0 = j
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if a6 != 20225472 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aB != -1 {
		aK = aB
		goto m
	}
J:
	aC = Fn2165(m, l1)
	a = m.M
	if aC != -1 {
		aK = aC
		goto m
	}
	g = Fn4125(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if a7 == aD {
		goto K
	}
	Fn4105(m, g)
	a = m.M
	k = -1
c:
	m.G0 = j + 16
	e = k
	goto a
t:
	a0 = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	if w == a0 {
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))) = a2 + -1
	Fn2197(m, w)
	a = m.M
	d = w
M:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+3836)))
	ax = aw + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	I = d + -8
	*(*int32)(unsafe.Add(a, uint32(ay))) = I
	az = d + -4
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay | a3&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = au
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = au
	aA = av + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = I
	x = d
N:
	if x == 0 {
		e = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = x
	K = x
	goto g
L:
	at = Fn4220(m, 20190240)
	a = m.M
	if at != 0 {
		d = at
		goto M
	}
	Fn1777(m, 20193444)
	a = m.M
	x = 0
	goto N
m:
	bb = Fn1813(m, t, l1, aK)
	a = m.M
	k = bb
	goto c
K:
	aE = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aE != 20193232 {
		goto O
	}
	aG = 17036955
	aH = aD
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	ba = Fn4103(m, aH, aG, j)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		k = -1
		goto c
	}
	J = -1
	aJ = aI + J
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		k = J
		goto c
	}
	Fn2144(m, g)
	a = m.M
	k = J
	goto c
O:
	a8 = Fn2627(m, aE, 20193232)
	a = m.M
	if a8 != 0 {
		goto Q
	}
	aF = 17036996
R:
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = aF
	aH = a9
	goto P
Q:
	aF = 17036955
	goto R
p:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aL {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL + 1
S:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aM + 1
T:
	bf = Fn1792(m, K, l1, l2)
	a = m.M
	N = bf
	goto h
r:
	Fn4147(m, 16960634, 2799)
	a = m.M
	N = -1
	goto h
}
func Fn1449(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, f, g, v, l, W, X, w, Y, c, Z, aa, n, ab, ac, x int32
	var y, z, h, A, B, ad, ae, i, j, af, ag, C, d, D, E, F int32
	var G, H, o, I, ah, J, ai, e, K, aj, k, L, p, q, r, ak int32
	var al, am, N, O, an, s, P, ao, t, Q, R, S, u, T, U, ap int32
	var b int32
	_ = ac
	V = m.G0
	f = V - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if g != 0 {
		goto e
	}
	v = 20198636
	l = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if l == 0 {
		b = v
		goto a
	}
	if l != 0 {
		goto f
	}
	w = 0
g:
	if w == 0 {
		b = v
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	c = Fn862(m, Y, 20252448)
	a = m.M
	if c != 0 {
		goto h
	}
	b = 0
a:
	m.G0 = f + 16
	return b
e:
	ad = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ad != 20216096 {
		goto b
	}
	ae = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if j == ae {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))) = ag + -1
	Fn2197(m, j)
	a = m.M
	d = j
j:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = d + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	I = d + -4
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ah&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = D
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = D
	J = E + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	e = d
k:
	if e != 0 {
		goto l
	}
	b = 0
	goto a
f:
	W = *(*int32)(unsafe.Add(a, uint32(l+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+64)))
	w = base.B2i32(X != 0)
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&32 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	n = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = Fn4103(m, ab, 16973496, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = n
	goto a
m:
	z = l0 + 56
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	if h == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(A <= 1073741823) {
		b = c
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		b = c
		goto a
	}
	Fn2144(m, h)
	a = m.M
	b = c
	goto a
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	b = ap
	goto a
l:
	K = g + 8
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj < 1 {
		goto c
	}
	k = g + 20
	L = 0
n:
	p = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if ak&32 != 0 {
		goto o
	}
	if r == 20193232 {
		goto p
	}
	al = Fn2627(m, r, 20193232)
	a = m.M
	if al == 0 {
		goto q
	}
p:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, am, 16792923)
	a = m.M
	s = -1
d:
	if s <= -1 {
		goto r
	}
	P = L + 2
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao <= P {
		goto c
	}
	k = k + 8
	L = P
	goto n
i:
	C = Fn4220(m, 20190240)
	a = m.M
	if C != 0 {
		d = C
		goto j
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto k
c:
	S = l0 + 56
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto b
	}
	Fn2144(m, u)
	a = m.M
	goto b
r:
	t = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		b = t
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		b = t
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = t
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
s:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
t:
	an = Fn1792(m, e, p, q)
	a = m.M
	s = an
	goto d
q:
	Fn4147(m, 16960634, 2799)
	a = m.M
	s = -1
	goto d
}
func Fn1601(m *base.Module, l0 int32) int32 {
	a := m.M
	var aV, ac, ad, aW, aX, ae, aY, af, G, ag, H, aZ, ah, I, a0, t int32
	var J, a1, K, ai, a2, aj, a3, j, L, ak, al, a4, a5, am, a6, an int32
	var a7, N, a8, a9, ba, u, O, bb, bc, ao, bd, c, ap, be, v, aq int32
	var ar, w, bf, bg, bh, b, k, bi, bj, as, bk, bl, f, P, bm, bn int32
	var Q, at, bo, bp, e, au, bq, br, bs, l, bt, av, aw, x, ax, ay int32
	var bu, az, bv, R, aA, bw, d, aB, n, bx, by, aC, bz, bA, g, S int32
	var bB, bC, T, aD, o, bD, bE, aE, bF, bG, h, U, bH, bI, V, aF int32
	var bJ, bK, bL, p, bM, aG, aH, y, aI, aJ, aK, bN, q, bO, bP, aL int32
	var bQ, bR, i, W, bS, bT, X, aM, bU, aN, r, bV, bW, Y, bX, Z int32
	var z, bY, aO, bZ, b0, A, b1, b2, B, aP, aQ, C, aR, aS, D, b3 int32
	var b4, b5, aT, s, b6, b7, aa, b8, ab, E, b9, aU, ca int32
	var F int64
	_, _ = bZ, ca
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aV != 0 {
		goto C
	}
	ac = 16967462
	ad = Fn12685(m, ac)
	a = m.M
	if -1 < ad {
		goto D
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aX, 16900328)
	a = m.M
	af = aW
E:
	return af
C:
	G = Fn4796(m)
	a = m.M
	if G != 0 {
		goto F
	}
	L = 0
G:
	if L == 0 {
		goto H
	}
	if L < 1 {
		goto m
	}
	ak = 16967794
	al = Fn12685(m, ak)
	a = m.M
	if -1 < al {
		goto I
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a5, 16900328)
	a = m.M
	an = a4
J:
	return an
D:
	ae = 0
	aY = Fn3050(m, ac, ad, 1, ae, ae)
	a = m.M
	af = aY
	goto E
m:
	return 0
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = a7 * 3
	if -1 < N {
		goto K
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a9, 16908126)
	a = m.M
	b = a8
d:
	if b == 0 {
		goto a
	}
	k = 91
	bi = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bi) < uint32(k) {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	as = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bj-as {
		f = as
		goto n
	}
L:
	bk = Fn2996(m, b, 1, k)
	a = m.M
	if 0 <= bk {
		goto M
	}
	at = -1
N:
	if at < 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bo < 1 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(bp)))
	if e == 0 {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
P:
	if e != 0 {
		goto Q
	}
	bq = Fn3006(m, b, 16998968, 6)
	a = m.M
	x = bq
f:
	if x < 0 {
		B = e
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	az = l0 + 8
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if bv < 2 {
		goto o
	}
	R = 4
	aA = 1
R:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(bw+R)))
	if d == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
q:
	n = 44
	bx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bx) < uint32(n) {
		goto S
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < by-aC {
		g = aC
		goto r
	}
S:
	bz = Fn2996(m, b, 1, n)
	a = m.M
	if 0 <= bz {
		goto T
	}
	aD = -1
U:
	if aD < 0 {
		goto h
	}
	o = 32
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bD) < uint32(o) {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bE-aE {
		h = aE
		goto s
	}
V:
	bF = Fn2996(m, b, 1, o)
	a = m.M
	if 0 <= bF {
		goto W
	}
	aF = -1
X:
	if aF < 0 {
		goto h
	}
	if d != 0 {
		goto Y
	}
	bJ = Fn3006(m, b, 16998968, 6)
	a = m.M
	y = bJ
i:
	if y < 0 {
		goto h
	}
	if d == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	aK = aA + 1
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if aK < bN {
		R = R + 4
		aA = aK
		goto R
	}
o:
	q = 93
	bO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bO) < uint32(q) {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bP-aL {
		i = aL
		goto t
	}
Z:
	bQ = Fn2996(m, b, 1, q)
	a = m.M
	if 0 <= bQ {
		goto aa
	}
	aM = -1
ab:
	if aM < 0 {
		goto a
	}
	bU = Fn4125(m)
	a = m.M
	aN = Fn4796(m)
	a = m.M
	if aN == 0 {
		goto b
	}
	r = Fn1801(m, aN, 20276392)
	a = m.M
	if r == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if bW&2 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if Y+-1 < 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Z = Y<<2 + bX + -4
	z = Y
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bY == l0 {
		goto ad
	}
	aO = z + -1
	if aO < 1 {
		goto b
	}
	Z = Z + -4
	z = aO
	goto ac
F:
	ag = Fn1801(m, G, 20276392)
	a = m.M
	if ag != 0 {
		t = ag
		goto ae
	}
	H = -1
	aZ = Fn4117(m)
	a = m.M
	if aZ != 0 {
		j = H
		goto e
	}
	ah = 0
	I = Fn1558(m, ah)
	a = m.M
	if I == ah {
		j = H
		goto e
	}
	a0 = Fn1804(m, G, 20276392, I)
	a = m.M
	if a0 < 0 {
		j = H
		goto e
	}
	t = I
ae:
	J = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if J+-1 < 0 {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	K = J<<2 + a1 + -4
	ai = J
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a2 == l0 {
		j = 1
		goto e
	}
	aj = ai + -1
	if 1 <= aj {
		K = K + -4
		ai = aj
		goto ag
	}
af:
	a3 = Fn1567(m, t, l0)
	a = m.M
	j = a3 >> 31
e:
	L = j
	goto G
I:
	am = 0
	a6 = Fn3050(m, ak, al, 1, am, am)
	a = m.M
	an = a6
	goto J
a:
	if b == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto k
	}
	Fn2144(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	if b3 != 0 {
		goto ah
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25]))) = b
ai:
	b5 = Fn4125(m)
	a = m.M
	aT = Fn4796(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	s = Fn1801(m, aT, 20276392)
	a = m.M
	if s == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+87))))
	if b7&2 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if aa+-1 < 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	ab = aa<<2 + b8 + -4
	E = aa
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b9 == l0 {
		goto ak
	}
	aU = E + -1
	if aU < 1 {
		goto c
	}
	ab = ab + -4
	E = aU
	goto aj
K:
	ba = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	O = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	if O == ba {
		goto al
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))) = bc + -1
	c = O
am:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if N == ap {
		goto v
	}
	be = Fn2996(m, c, N, 127)
	a = m.M
	if -1 < be {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto l
	}
	Fn2144(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	if bf != 0 {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))) = c
	b = 0
	goto d
al:
	ao = Fn2362(m, 36)
	a = m.M
	if ao != 0 {
		c = ao
		goto am
	}
	bd = Fn4137(m)
	a = m.M
	b = bd
	goto d
v:
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(bh)
	b = c
	goto d
an:
	Fn2365(m, c)
	a = m.M
	b = 0
	goto d
n:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bm + -1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(P+f<<2))) = k
	Q = f
w:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Q + 1
	at = 0
	goto N
M:
	bl = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = bl
	goto n
ap:
	*(*uint16)(unsafe.Add(a, uint32(P+f<<1))) = uint16(k)
	Q = f
	goto w
ao:
	*(*uint8)(unsafe.Add(a, uint32(P+f))) = uint8(k)
	bn = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Q = bn
	goto w
p:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto a
	}
	Fn2144(m, B)
	a = m.M
	goto a
h:
	if d == 0 {
		goto a
	}
	B = d
	goto p
O:
	bu = Fn3006(m, b, 16998968, 6)
	a = m.M
	if bu < 0 {
		goto a
	}
	goto g
Q:
	br = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if br == 20189268 {
		bs = Fn1684(m, b, e, 10, 0)
		a = m.M
		x = bs
		goto f
	}
	l = Fn2153(m, e)
	a = m.M
	if l == 0 {
		x = -1
		goto f
	}
	bt = Fn3003(m, b, l)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto x
	}
	Fn2144(m, l)
	a = m.M
x:
	x = bt
	goto f
r:
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bB + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+g<<2))) = n
	T = g
y:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = T + 1
	aD = 0
	goto U
T:
	bA = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = bA
	goto r
ar:
	*(*uint16)(unsafe.Add(a, uint32(S+g<<1))) = uint16(n)
	T = g
	goto y
aq:
	*(*uint8)(unsafe.Add(a, uint32(S+g))) = uint8(n)
	bC = *(*int32)(unsafe.Add(a, uint32(b+20)))
	T = bC
	goto y
s:
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bH + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+h<<2))) = o
	V = h
z:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V + 1
	aF = 0
	goto X
W:
	bG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = bG
	goto s
at:
	*(*uint16)(unsafe.Add(a, uint32(U+h<<1))) = uint16(o)
	V = h
	goto z
as:
	*(*uint8)(unsafe.Add(a, uint32(U+h))) = uint8(o)
	bI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = bI
	goto z
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bK == 20189268 {
		bL = Fn1684(m, b, d, 10, 0)
		a = m.M
		y = bL
		goto i
	}
	p = Fn2153(m, d)
	a = m.M
	if p == 0 {
		y = -1
		goto i
	}
	bM = Fn3003(m, b, p)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto A
	}
	Fn2144(m, p)
	a = m.M
A:
	y = bM
	goto i
t:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bS + -1 {
	case 0:
		goto au
	case 1:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W+i<<2))) = q
	X = i
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X + 1
	aM = 0
	goto ab
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	i = bR
	goto t
av:
	*(*uint16)(unsafe.Add(a, uint32(W+i<<1))) = uint16(q)
	X = i
	goto B
au:
	*(*uint8)(unsafe.Add(a, uint32(W+i))) = uint8(q)
	bT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	X = bT
	goto B
aw:
	b0 = Fn3011(m, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	if b1 != 0 {
		goto ax
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24]))) = 1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25]))) = b
ay:
	return b0
b:
	Fn4105(m, bU)
	a = m.M
	goto aw
ad:
	bZ = Fn1573(m, r, z+-1, z, 0)
	a = m.M
	goto b
ax:
	Fn2365(m, b)
	a = m.M
	goto ay
u:
	goto ai
ah:
	Fn2365(m, b)
	a = m.M
	goto u
c:
	Fn4105(m, b5)
	a = m.M
	goto m
ak:
	ca = Fn1573(m, s, E+-1, E, 0)
	a = m.M
	goto c
}
func Fn1899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, X, Y, Z, bd, be, aa, bf, ab, bg, bh, bi, bj, p, q, bk int32
	var bl, ac, c, ad, ae, af, ag, ah, L, ai, bm, aj, bn, r, g, bo int32
	var bp, s, N, h, bq, ak, al, br, t, u, bs, bt, am, d, bu, an int32
	var ao, ap, aq, O, ar, bv, as, bw, v, P, n, at, Q, w, bx, by int32
	var au, av, aw, i, bz, bA, ax, ay, bB, f, bC, x, y, bD, bE, az int32
	var aA, R, aB, aC, bF, bG, aD, aE, j, aF, bH, aG, S, bI, aH, z int32
	var bJ, A, aI, B, aJ, aK, C, aL, aM, aN, D, aO, E, aP, aQ, F int32
	var aR, aS, aT, bK, bL, G, aU, bM, aV, bN, bO, H, T, k, bP, aW int32
	var aX, bQ, I, J, bR, bS, aY, e, bT, aZ, a0, a1, a2, U, a3, bU int32
	var a4, bV, o, b, a5, a6, a7, a8, a9, V, ba, bW, bb, bX, l, bc int32
	var W int32
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(K+84)))
	if X&16 == 0 {
		goto s
	}
	Y = l0 + -12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		n = Z
		goto t
	}
	if X&4 == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K+16)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bd+3))))
	if be == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	ab = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ab+3))))
	if bg == 0 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa+444)))
	bi = Fn1895(m, bh, ab)
	a = m.M
	r = bi
k:
	*(*int32)(unsafe.Add(a, uint32(l0+-12))) = r
	P = r
v:
	if P == 0 {
		goto l
	}
	n = P
t:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		W = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	return n
a:
	return W
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		W = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bc + 1
	return l
m:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+3836)))
	a8 = a7 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	V = b + -8
	*(*int32)(unsafe.Add(a, uint32(a9))) = V
	ba = b + -4
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 | bW&3
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(b+28))) = a5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = a5
	bb = a6 + 3824
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	l = b
	goto b
l:
	W = 0
	goto a
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(Q+144)))
	if w != 0 {
		goto w
	}
	i = 0
x:
	if i != 0 {
		goto y
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bA, 16964355)
	a = m.M
	return bz
j:
	g = *(*int32)(unsafe.Add(a, uint32(K+444)))
	bo = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(g+12)))
	s = bo + bp
	N = s << 2
	h = Fn2362(m, N+(s+3)&-4+4)
	a = m.M
	if h != 0 {
		goto z
	}
	bq = Fn4137(m)
	a = m.M
	v = bq
n:
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	P = v
	goto v
u:
	bj = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	if q == bj {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23]))) = bl + -1
	Fn2197(m, q)
	a = m.M
	c = q
B:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	L = c + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = L
	ai = c + -4
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | bm&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ad
	aj = ae + 3824
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = L
	r = c
	goto k
A:
	ac = Fn4220(m, 20190240)
	a = m.M
	if ac != 0 {
		c = ac
		goto B
	}
	Fn1777(m, 20193444)
	a = m.M
	r = 0
	goto k
z:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(s)
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(h+1))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
C:
	if s == 0 {
		goto o
	}
	if N == 0 {
		goto o
	}
	base.MemoryFill(m, h+4, int32(0), N)
o:
	br = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	if u == br {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23]))) = bt + -1
	Fn2197(m, u)
	a = m.M
	d = u
E:
	bu = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	O = d + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = O
	ar = d + -4
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bv&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = h
	*(*int32)(unsafe.Add(a, uint32(d+24))) = g
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bu
	as = an + 3824
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = O
	v = d
	goto n
D:
	am = Fn4220(m, 20190240)
	a = m.M
	if am != 0 {
		d = am
		goto E
	}
	Fn1777(m, g)
	a = m.M
	Fn2365(m, h)
	a = m.M
	v = 0
	goto n
y:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax != 0 {
		l = ax
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ay+85))))
	if bB&2 == 0 {
		goto F
	}
	f = *(*int32)(unsafe.Add(a, uint32(ay+444)))
	if f != 0 {
		goto G
	}
F:
	bC = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	if y == bC {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23]))) = bE + -1
	Fn2197(m, y)
	a = m.M
	b = y
	goto m
w:
	if -1 < w {
		aw = w
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	by = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = au >> 31
	aw = (bx+by*(au^av-av)+3)&-4 + w
I:
	i = l0 + aw
	goto x
G:
	bN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	H = bN + bO
	T = H << 2
	k = Fn2362(m, T+(H+3)&-4+4)
	a = m.M
	if k != 0 {
		goto J
	}
	bP = Fn4137(m)
	a = m.M
	o = bP
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	if o != 0 {
		l = o
		goto b
	}
	goto l
H:
	az = 20190240
	aA = 0
	R = *(*int32)(unsafe.Add(a, _consts[26]))
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	if R&4 == aA {
		aE = aB
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, _consts[28]))
	bF = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bG = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = bF + bG
	aE = aB + aD<<2 + (aD+3)&-4 + 4
K:
	j = Fn4221(m, aE, (int32(uint32(R)>>14)&1+base.B2i32(R&24 != aA))<<3)
	a = m.M
	if j == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = az
	aF = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = aF + 1
L:
	Fn2197(m, j)
	a = m.M
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bH&4 == 0 {
		goto q
	}
	Fn1893(m, j, az)
	a = m.M
q:
	if j != 0 {
		b = j
		goto m
	}
	aG = 20193444
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	if S < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = S + -1
	if S != 1 {
		goto c
	}
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aH = int32(1) << (uint(bI) % 32)
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if bJ == 0 {
		goto M
	}
	if z < 1 {
		goto d
	}
	A = int32(int64(aH) + int64(int32(20193468)))
	aI = z
N:
	B = *(*int32)(unsafe.Add(a, uint32(A+-4)))
	if B == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	if C == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto f
	}
	Fn2144(m, C)
	a = m.M
f:
	aN = aI + -1
	if aN != 0 {
		A = A + 8
		aI = aN
		goto N
	}
d:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if bK != 3 {
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if bL != 1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	aU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	if 79 < uint32(aU) {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, _consts[30])) = bM
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35]))) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36]))) = aG
O:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	return aV
c:
	goto O
M:
	if z < 1 {
		goto d
	}
	D = int32(int64(aH) + int64(int32(20193472)))
	aO = z
P:
	E = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	if E == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto h
	}
	Fn2144(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto i
	}
	Fn2144(m, F)
	a = m.M
i:
	aT = aO + -1
	if aT != 0 {
		D = D + 12
		aO = aT
		goto P
	}
	goto d
g:
	Fn2365(m, aG)
	a = m.M
	goto c
J:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(H)
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(k+1))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX < aW {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
Q:
	if H == 0 {
		goto r
	}
	if T == 0 {
		goto r
	}
	base.MemoryFill(m, k+4, int32(0), T)
r:
	bQ = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	if J == bQ {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22]))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23]))) = bS + -1
	Fn2197(m, J)
	a = m.M
	e = J
S:
	bT = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = a0 + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	U = e + -8
	*(*int32)(unsafe.Add(a, uint32(a2))) = U
	a3 = e + -4
	bU = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 | bU&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = k
	*(*int32)(unsafe.Add(a, uint32(e+24))) = f
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bT
	a4 = aZ + 3824
	bV = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = a0
	*(*int32)(unsafe.Add(a, uint32(a1))) = U
	o = e
	goto p
R:
	aY = Fn4220(m, 20190240)
	a = m.M
	if aY != 0 {
		e = aY
		goto S
	}
	Fn1777(m, f)
	a = m.M
	Fn2365(m, k)
	a = m.M
	o = 0
	goto p
}
func Fn1941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, aB, e, I, i, j, J, K, L, k, N, aC, O, l, n, P int32
	var Q, R, o, p, S, T, U, q, V, aD, W, r, s, t, X, u int32
	var v, Y, Z, aa, w, ab, aE, ac, x, y, z, ad, A, B, ae, af int32
	var ag, C, ah, aF, ai, D, E, F, aj, aG, f, g, aH, ak, al, am int32
	var an, h, b, d, ao, ap, aq, ar, as, at, au, av, aw, ax, G, aI int32
	var ay, aJ, az, aA, c int32
	_ = aH
	if l0 != l1 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aB != 0 {
		c = 20150632
		goto a
	}
n:
	return 20150616
a:
	return c
m:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 20213584 {
		goto b
	}
	if e == 20214160 {
		goto b
	}
	I = 20213584
	i = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if i != 0 {
		goto o
	}
	j = e
p:
	if j != I {
		goto q
	}
	n = 1
g:
	if n != 0 {
		goto b
	}
	P = l1 + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 20214160
	o = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if o != 0 {
		goto r
	}
	p = Q
s:
	if p != R {
		goto t
	}
	s = 1
h:
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	if t == 20192056 {
		goto b
	}
	X = 20192056
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto u
	}
	v = t
v:
	if v != X {
		goto w
	}
	y = 1
i:
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 20192368 {
		goto b
	}
	ad = 20192368
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto x
	}
	B = z
y:
	if B != ad {
		goto z
	}
	E = 1
j:
	if E != 0 {
		goto b
	}
	am = l1
	an = l0
A:
	h = 0
	b = Fn571(m, am)
	a = m.M
	if b == h {
		c = h
		goto a
	}
B:
	d = Fn572(m, b)
	a = m.M
	if d == 0 {
		goto C
	}
	ao = Fn577(m, an, d)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	if ao == 0 {
		goto B
	}
	if ao != -1 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		c = h
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		c = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
b:
	F = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj == F {
		f = F
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	f = aG
E:
	g = Fn501(m, l1)
	a = m.M
	if g == -1 {
		c = F
		goto a
	}
	aH = base.B2i32(f < g)
	if f < g {
		goto F
	}
	ak = l0
G:
	if f < g {
		goto H
	}
	al = l1
I:
	am = al
	an = ak
	goto A
c:
	n = l
	goto g
o:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if L < 1 {
		l = K
		goto c
	}
	k = i + 16
	N = L
J:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if aC == I {
		goto K
	}
	O = N + -1
	if O == 0 {
		l = K
		goto c
	}
	k = k + 4
	N = O
	goto J
L:
	l = 0
	goto c
q:
	J = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if J != 0 {
		j = J
		goto p
	}
	goto L
K:
	n = 1
	goto g
d:
	s = r
	goto h
r:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if U < 1 {
		r = T
		goto d
	}
	q = o + 16
	V = U
M:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if aD == R {
		goto N
	}
	W = V + -1
	if W == 0 {
		r = T
		goto d
	}
	q = q + 4
	V = W
	goto M
O:
	r = 0
	goto d
t:
	S = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if S != 0 {
		p = S
		goto s
	}
	goto O
N:
	s = 1
	goto h
e:
	y = x
	goto i
u:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if aa < 1 {
		x = Z
		goto e
	}
	w = u + 16
	ab = aa
P:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE == X {
		goto Q
	}
	ac = ab + -1
	if ac == 0 {
		x = Z
		goto e
	}
	w = w + 4
	ab = ac
	goto P
R:
	x = 0
	goto e
w:
	Y = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if Y != 0 {
		v = Y
		goto v
	}
	goto R
Q:
	y = 1
	goto i
f:
	E = D
	goto j
x:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ag < 1 {
		D = af
		goto f
	}
	C = A + 16
	ah = ag
S:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == ad {
		goto T
	}
	ai = ah + -1
	if ai == 0 {
		D = af
		goto f
	}
	C = C + 4
	ah = ai
	goto S
U:
	D = 0
	goto f
z:
	ae = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if ae != 0 {
		B = ae
		goto y
	}
	goto U
T:
	E = 1
	goto j
F:
	ak = l1
	goto G
H:
	al = l0
	goto I
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	G = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if ay == G {
		az = G
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = aJ
V:
	if az != 0 {
		goto W
	}
	aA = 20150616
X:
	c = aA
	goto a
D:
	at = 20150632
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		c = at
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		c = at
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 20150632
W:
	aA = G
	goto X
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, bS, B, bT, j, bU, am, C, bV, an, bW, D, E, F, ao, ap int32
	var bX, aq, ar, bY, f, as, at, au, av, aw, g, ax, ay, bZ, k, az int32
	var b0, b1, b2, G, H, aA, aB, I, aC, aD, b3, aE, aF, aG, b4, b5 int32
	var J, K, L, aH, aI, b6, aJ, aK, l, b7, N, h, aL, aM, aN, O int32
	var P, Q, aO, aP, b8, aQ, aR, R, S, aS, T, U, aT, b9, aU, aV int32
	var c, e, ca, aW, cb, b, cc, cd, V, W, aX, ce, aY, aZ, cf, a0 int32
	var a1, a2, a3, d, a4, a5, a6, a7, a8, a9, n, o, p, cg, X, ch int32
	var ba, ci, bb, cj, Y, bc, bd, be, Z, aa, ck, bf, bg, ab, bh, bi int32
	var bj, bk, q, r, s, cl, ac, cm, bl, cn, bm, co, ad, bn, bo, bp int32
	var ae, af, cp, bq, br, bs, cq, cr, cs, ct, bt, cu, bu, cv, bv, bw int32
	var cw, cx, t, i, cy, u, bx, by, bz, cz, cA, ag, bA, v, w, bB int32
	var cB, cC, bC, bD, bE, cD, bF, ah, x, bG, bH, bI, y, bJ, z, A int32
	var cE, ai, cF, bK, cG, bL, cH, aj, bM, bN, ak, al, bO, cI, bP, bQ int32
	var cJ int32
	var cK, cL int64
	_ = cd
	bR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 != bR {
		bS = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bS, 16889985)
		a = m.M
		return -1
	}
	B = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if bT != 0 {
		c = B
		goto a
	}
	switch l3 + -65 {
	case 0:
		goto g
	default:
		c = B
	case 2:
		goto h
	case 5:
		goto i
	}
a:
	e = c
c:
	if e == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, l0, ca, l2)
k:
	return 0
j:
	aW = l1 + 20
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	b = Fn2362(m, cb*12+48)
	a = m.M
	if b != 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = Fn1132(m, cc)
	a = m.M
	return -1
g:
	l = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b7 == 0 {
		c = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if N == 0 {
		c = l
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if h+-1 < 0 {
		c = l
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aM = h<<2 + -4
	aN = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	O = aN
	P = aL + aM
	Q = N + aM
	aO = h
m:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if aP < 2 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b8 != O {
		goto o
	}
n:
	aQ = -4
	aR = aO + -1
	if 0 < aR {
		O = aP * O
		P = P + aQ
		Q = Q + aQ
		aO = aR
		goto m
	}
	c = l
	goto a
i:
	bY = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bY != 0 {
		goto p
	}
	e = 1
	goto c
h:
	j = 1
	bU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bU == 0 {
		c = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if am == 0 {
		c = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if C+-1 < 0 {
		c = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	an = C<<2 + -4
	bW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	D = bW
	E = bV + an
	F = am + an
	ao = C
q:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if ap < 2 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if bX != D {
		e = 0
		goto c
	}
r:
	aq = -4
	ar = ao + -1
	if 0 < ar {
		D = ap * D
		E = E + aq
		F = F + aq
		ao = ar
		goto q
	}
	c = j
	goto a
p:
	f = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if as != 0 {
		goto s
	}
	if f < 2 {
		c = 1
		goto a
	}
	at = f & 3
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = 0
	if uint32(f) < 4 {
		aA = av
		aB = av
		goto t
	}
	aw = 0
	g = au
	ax = aw
	ay = aw
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	k = 1
	az = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(g+az)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	G = ax + base.B2i32(k < bZ) + base.B2i32(k < b0) + base.B2i32(k < b1) + base.B2i32(k < b2)
	H = ay + az
	if f&2147483644 != H {
		g = g + 16
		ax = G
		ay = H
		goto u
	}
	if at == 0 {
		aG = G
		goto v
	}
	aA = G
	aB = H
t:
	I = au + aB<<2
	aC = at
	aD = aA
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = aD + base.B2i32(1 < b3)
	aF = aC + -1
	if aF != 0 {
		I = I + 4
		aC = aF
		aD = aE
		goto w
	}
	aG = aE
v:
	e = base.B2i32(aG < 2)
	goto c
s:
	if !(1 <= f) {
		e = 1
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	J = b5
	K = b4
	L = as
	aH = f
x:
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if aI < 2 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b6 != J {
		c = B
		goto a
	}
y:
	aJ = 4
	aK = aH + -1
	if aK != 0 {
		J = aI * J
		K = K + aJ
		L = L + aJ
		aH = aK
		goto x
	}
	e = 1
	goto c
o:
	R = 1
	if h < R {
		c = R
		goto a
	}
	S = N
	aS = h
	T = aL
	U = aN
z:
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if aT < 2 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if b9 == U {
		goto e
	}
	e = 0
	goto c
A:
	c = R
	goto a
e:
	aU = 4
	aV = aS + -1
	if aV != 0 {
		S = S + aU
		aS = aV
		T = T + aU
		U = aT * U
		goto z
	}
	goto A
l:
	V = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+28))) = V
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	aX = 8
	ce = *(*int32)(unsafe.Add(a, uint32(l1+aX)))
	*(*int32)(unsafe.Add(a, uint32(b+aX))) = ce
	aY = 12
	cL = *(*int64)(unsafe.Add(a, uint32(l1+aY)))
	*(*int64)(unsafe.Add(a, uint32(b+aY))) = cL
	aZ = 40
	cf = *(*int32)(unsafe.Add(a, uint32(l1+aZ)))
	*(*int32)(unsafe.Add(a, uint32(b+aZ))) = cf
	a0 = 24
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+a0)))
	if a1 != 0 {
		goto B
	}
	a2 = 16993976
C:
	*(*int32)(unsafe.Add(a, uint32(b+a0))) = a2
	a3 = b + 36
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + W<<3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = V + W<<2
	d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	switch d {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if d < 1 {
		goto F
	}
	a4 = d & 3
	a5 = 28
	a6 = *(*int32)(unsafe.Add(a, uint32(b+a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+a5)))
	if uint32(d) < 4 {
		bc = 0
		goto G
	}
	a8 = 0
	a9 = a8
	n = a8
H:
	o = a6 + n
	p = a7 + n
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	X = 4
	ch = *(*int32)(unsafe.Add(a, uint32(p+X)))
	*(*int32)(unsafe.Add(a, uint32(o+X))) = ch
	ba = 8
	ci = *(*int32)(unsafe.Add(a, uint32(p+ba)))
	*(*int32)(unsafe.Add(a, uint32(o+ba))) = ci
	bb = 12
	cj = *(*int32)(unsafe.Add(a, uint32(p+bb)))
	*(*int32)(unsafe.Add(a, uint32(o+bb))) = cj
	Y = a9 + X
	if d&2147483644 != Y {
		a9 = Y
		n = n + 16
		goto H
	}
	if a4 == 0 {
		goto I
	}
	bc = Y
G:
	bd = bc << 2
	be = a4
	Z = a7 + bd
	aa = a6 + bd
J:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	bf = 4
	bg = be + -1
	if bg != 0 {
		be = bg
		Z = Z + bf
		aa = aa + bf
		goto J
	}
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if ab == 0 {
		goto f
	}
	bh = d & 3
	bi = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if uint32(d) < 4 {
		bn = 0
		goto K
	}
	bj = 0
	bk = bj
	q = bj
L:
	r = bi + q
	s = ab + q
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	ac = 4
	cm = *(*int32)(unsafe.Add(a, uint32(s+ac)))
	*(*int32)(unsafe.Add(a, uint32(r+ac))) = cm
	bl = 8
	cn = *(*int32)(unsafe.Add(a, uint32(s+bl)))
	*(*int32)(unsafe.Add(a, uint32(r+bl))) = cn
	bm = 12
	co = *(*int32)(unsafe.Add(a, uint32(s+bm)))
	*(*int32)(unsafe.Add(a, uint32(r+bm))) = co
	ad = bk + ac
	if d&2147483644 != ad {
		bk = ad
		q = q + 16
		goto L
	}
	if bh == 0 {
		goto b
	}
	bn = ad
K:
	bo = bn << 2
	bp = bh
	ae = ab + bo
	af = bi + bo
M:
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	bq = 4
	br = bp + -1
	if br != 0 {
		bp = br
		ae = ae + bq
		af = af + bq
		goto M
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if ah == 0 {
		goto N
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if x < 1 {
		goto d
	}
	bG = x & 3
	bH = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if uint32(x) < 4 {
		bM = 0
		goto O
	}
	bI = 0
	y = bI
	bJ = bI
P:
	z = bH + y
	A = ah + y
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	ai = 4
	cF = *(*int32)(unsafe.Add(a, uint32(A+ai)))
	*(*int32)(unsafe.Add(a, uint32(z+ai))) = cF
	bK = 8
	cG = *(*int32)(unsafe.Add(a, uint32(A+bK)))
	*(*int32)(unsafe.Add(a, uint32(z+bK))) = cG
	bL = 12
	cH = *(*int32)(unsafe.Add(a, uint32(A+bL)))
	*(*int32)(unsafe.Add(a, uint32(z+bL))) = cH
	aj = bJ + ai
	if x&2147483644 != aj {
		y = y + 16
		bJ = aj
		goto P
	}
	if bG == 0 {
		goto d
	}
	bM = aj
O:
	bN = bM << 2
	ak = ah + bN
	al = bH + bN
	bO = bG
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
	bP = 4
	bQ = bO + -1
	if bQ != 0 {
		ak = ak + bP
		al = al + bP
		bO = bQ
		goto Q
	}
d:
	cJ = Fn2005(m, l0, b, l3)
	a = m.M
	Fn2365(m, b)
	a = m.M
	return cJ
B:
	a2 = a1
	goto C
f:
	t = *(*int32)(unsafe.Add(a, uint32(b+32)))
	i = *(*int32)(unsafe.Add(a, uint32(b+20)))
	cy = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(t+i<<2+-4))) = cy
	u = i + -2
	if u < 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if i&1 != 0 {
		ag = u
		goto R
	}
	by = 2
	bz = i<<(uint(by)%32) + -4
	cz = *(*int32)(unsafe.Add(a, uint32(bx+bz)))
	cA = *(*int32)(unsafe.Add(a, uint32(t+bz)))
	*(*int32)(unsafe.Add(a, uint32(t+u<<(uint(by)%32)))) = cz * cA
	ag = i + -3
R:
	if u == 0 {
		goto b
	}
	bA = ag << 2
	v = bx + bA
	w = bA + t + 4
	bB = ag + 1
S:
	cB = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	bC = cB * cC
	*(*int32)(unsafe.Add(a, uint32(w+-4))) = bC
	bD = -8
	bE = w + bD
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = cD * bC
	bF = bB + -2
	if bF != 0 {
		v = v + bD
		w = bE
		bB = bF
		goto S
	}
	goto b
F:
	cx = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if cx != 0 {
		goto b
	}
	goto f
E:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if bs == 0 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cq
U:
	cu = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bt
	bu = 32
	cv = *(*int32)(unsafe.Add(a, uint32(b+bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1+bu)))
	if bv != 0 {
		goto V
	}
	bw = l1 + 12
W:
	cw = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b+28))) = 0
	goto b
T:
	cr = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ct = base.I32_div_s(cr, cs)
	bt = ct
	goto U
V:
	bw = bv
	goto W
N:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	goto d
}
func Fn2277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, c, j, ac, ad, ae, af, ag, f, ah, x, y, z, ai int32
	var aj, ak, al, A, d, am, an, ao, B, k, g, C, ap, D, E, l int32
	var n, F, G, H, h, o, p, q, I, J, K, L, N, r, O, P int32
	var i, s, Q, t, R, e, S, T, U, aq, u, V, v int32
	var ar, W, X, Y, as, at, au, av, aw, Z, ax, w, ay, az int64
	_, _ = ak, am
	aa = m.G0
	b = aa - 16
	m.G0 = b
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	if ab != 1 {
		goto a
	}
	c = l0 + 32
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	if ar == 0 {
		goto a
	}
	j = l0 + 40
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if af == 0 {
		goto a
	}
b:
	ag = m.G0
	f = ag - 16
	m.G0 = f
	ah = *(*int32)(unsafe.Add(a, _consts[37]))
	x = Fn12342(m, ah, 1, f+8)
	a = m.M
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = x
	z = -1
d:
	m.G0 = f + 16
	if z != 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = base.I32_div_s(ai, int32(1000000))
	Z = at*1000 + base.I64_extend_i32_s(aj)
f:
	if l1 != 0 {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	if Z < ax {
		goto a
	}
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	ay = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	az = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	B = 0
	k = B
	g = B
h:
	C = g << 2
	ap = *(*int32)(unsafe.Add(a, uint32(b+C)))
	D = int32(uint32(ap) >> (uint(k) % 32))
	if D == 0 {
		goto i
	}
	h = D
	o = g
	p = k & 31
j:
	if h&1 != 0 {
		N = h
		r = p
		goto k
	}
	q = h
	I = p
l:
	J = 1
	K = I + J
	L = int32(uint32(q) >> (uint(J) % 32))
	if q&2 == 0 {
		q = L
		I = K
		goto l
	}
	N = L
	r = K
k:
	O = r + o<<5
	P = N
	i = o
	s = 0
m:
	Q = 0 - s
	t = P
	R = s << 15
n:
	e = Q + -1
	S = R + 32768
	T = int32(uint32(t) >> 1)
	if t&2 != 0 {
		Q = e
		t = T
		R = S
		goto n
	}
	if (r-e)&31 != 0 {
		u = T
		V = i
		goto o
	}
	if 2 < uint32(i) {
		goto p
	}
	U = i + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b+U<<2)))
	u = aq
	V = U
o:
	if u&1 != 0 {
		P = u
		i = V
		s = 0 - e
		goto m
	}
p:
	if e == 0 {
		goto a
	}
	Fn2305(m, l0, l0+O<<15, S)
	a = m.M
	v = O - e
	if uint32(v) < 128 {
		k = v
		g = int32(uint32(v) >> 5)
		goto h
	}
a:
	m.G0 = b + 16
	return
e:
	ak = 0
	al = m.G0
	A = 16
	d = al - A
	m.G0 = d
	am = Fn12324(m, 20130272, d)
	a = m.M
	au = *(*int64)(unsafe.Add(a, _consts[39]))
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, _consts[40]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + A
	aw = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(av-au), float64(1e+09)), base.F64_convert_i32_s(an)), base.F64_convert_i32_s(ao))), int64(1000000))
	Z = aw
	goto f
c:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	W = *(*int64)(unsafe.Add(a, uint32(f)+8))
	X = 1000000000
	Y = base.I64_div_u_s(W, X)
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	as = W - Y*X
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(as)
	z = y
	goto d
i:
	E = g + 1
	if E == 4 {
		goto a
	}
	l = b | 4 + C
	n = E
q:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F != 0 {
		h = F
		o = n
		p = 0
		goto j
	}
	G = 4
	H = n + 1
	if H != G {
		l = l + G
		n = H
		goto q
	}
	goto a
	goto a
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, s, t, f, u, k, v, c, l, w, x, y, z, A, n, h int32
	var b, d, B, o, G, C, D, p, e int32
	var g, H, q, I, i, j, E, J, K, r, L, N, O, P int64
	if 524287 < uint32(l1) {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if F != 0 {
		goto h
	}
	s = 4096
i:
	f = s
a:
	u = 2097156
	k = (l1 + f + -1) & (0 - f)
	if 2097152 < uint32(k) {
		goto j
	}
	v = k | 3
k:
	if l2 != 0 {
		goto l
	}
	c = v
m:
	l = int32(uint32(c) >> 2)
	if 19 < uint32(c) {
		goto n
	}
	w = 1
	if 7 < uint32(c) {
		goto o
	}
	x = w
p:
	n = x
b:
	h = Fn2303(m, l0, l0+n*12+712, k, l2)
	a = m.M
	if h == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int64(*(*uint32)(unsafe.Add(a, uint32(h+32))))
	if g == 0 {
		p = b
		goto d
	}
	d = b + 672
	if uint32(d) < 20199488 {
		goto e
	}
	if 20203648 <= uint32(d) {
		goto e
	}
	B = b + 688
	H = *(*int64)(unsafe.Add(a, uint32(B)))
	q = H + g
	*(*int64)(unsafe.Add(a, uint32(B))) = q
	o = b + 680
	I = *(*int64)(unsafe.Add(a, uint32(o)))
	i = I
q:
	if q <= i {
		goto r
	}
	j = *(*int64)(unsafe.Add(a, uint32(o)))
	if j == i {
		goto s
	}
	E = j
t:
	*(*int64)(unsafe.Add(a, uint32(o))) = E
	if j != i {
		i = j
		goto q
	}
r:
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = J + g
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = G
d:
	e = p + 768
	if uint32(e) < 20199488 {
		goto f
	}
	if 20203648 <= uint32(e) {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = O + 1
	return h
g:
	if 2097152 <= uint32(l1) {
		goto u
	}
	f = 65536
	goto a
h:
	s = 65536
	goto i
u:
	if !(8388608 <= uint32(l1)) {
		f = 262144
		goto a
	}
	if uint32(l1) < 33554432 {
		goto v
	}
	t = 4194304
w:
	f = t
	goto a
v:
	t = 1048576
	goto w
j:
	v = u
	goto k
l:
	c = u
	goto m
n:
	if uint32(c) <= 32771 {
		goto x
	}
	n = 73
	goto b
o:
	x = (l + w) & 14
	goto p
x:
	if uint32(c) < 68 {
		goto y
	}
	y = l
z:
	z = y + -1
	A = base.I32_clz(z)
	n = int32(uint32(z)>>(uint(29-A)%32))&3 - A<<2 + 121
	goto b
y:
	y = (l + 3) & 60
	goto z
c:
	return h
e:
	C = b + 688
	K = *(*int64)(unsafe.Add(a, uint32(C)))
	r = K + g
	*(*int64)(unsafe.Add(a, uint32(C))) = r
	D = b + 680
	L = *(*int64)(unsafe.Add(a, uint32(D)))
	if r <= L {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = r
A:
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = N + g
	p = b
	goto d
s:
	E = q
	goto t
f:
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = P + 1
	goto c
}
func Fn2577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, V, e, f, W, X, Y, j, Z, aa, t, u, c, v, w, k int32
	var ab, x, l, y, n, z, A, B, ac, ad, C, d, ae, af, ag, o int32
	var b, D, E, g, F, h, G, i, ah, H, ai, aj, ak, p, I, J int32
	var q, r, K, al, L, N, O, P, Q, R, s, S, am, T, an int32
	_, _ = ac, ag
	if l1 == 0 {
		return 20309452
	}
	if l1 < 0 {
		goto d
	}
	if 20 < uint32(l1) {
		goto e
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	e = V + l1<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if f == U {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = X + -1
	Fn2197(m, f)
	a = m.M
	o = f
f:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	b = o
g:
	D = l1 & 3
	if uint32(l1) < 4 {
		I = 0
		goto h
	}
	E = 0
	g = E
	F = E
i:
	h = b + g
	G = 16
	i = l0 + g
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = ah
	H = 4
	ai = *(*int32)(unsafe.Add(a, uint32(i+H)))
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ak
	p = F + H
	if l1&2147483644 != p {
		g = g + G
		F = p
		goto i
	}
	if D == 0 {
		goto j
	}
	I = p
h:
	J = I << 2
	q = l0 + J
	r = J + b + 16
	K = D
k:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	L = 4
	N = K + -1
	if N != 0 {
		q = q + L
		r = r + L
		K = N
		goto k
	}
j:
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = b + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	S = b + -4
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | am&3
	T = O + 3824
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = s
	return b
d:
	ac = 0
	ad = m.G0
	C = 16
	d = ad - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960884
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = Fn4108(m, ae, af, 16879944, d)
	a = m.M
	m.G0 = d + C
	return 0
b:
	l = l0
	y = l1
l:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	B = y + -1
	if B != 0 {
		l = l + 4
		y = B
		goto l
	}
	return 0
m:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Fn1132(m, ab)
	a = m.M
	if x != 0 {
		b = x
		goto g
	}
	goto b
a:
	Y = 20216096
	if -1 < l1 {
		goto n
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	k = 0
o:
	if k != 0 {
		o = k
		goto f
	}
	goto b
e:
	if 536870907 < uint32(l1) {
		goto m
	}
	goto a
n:
	j = 0
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	aa = *(*int32)(unsafe.Add(a, _consts[45]))
	t = 3
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	c = Fn4221(m, (Z+aa*l1+t)&-4, (int32(uint32(u)>>14)&1+base.B2i32(u&24 != j))<<(uint(t)%32))
	a = m.M
	if c == j {
		w = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = Y
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = v + 1
q:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	w = c
p:
	k = w
	goto o
}
func Fn2752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, g, h, N, O, P, Q, i, j, u, v, w, R, x int32
	var k, l, y, n, z, o, S, d, p, q, A, B, T, C, D, E int32
	var r, s, F, G, t, H, I, J, e, f, b int32
	K = m.G0
	c = K - 16
	m.G0 = c
	L = Fn2158(m, l1, 20277904, c+12)
	a = m.M
	if 0 <= L {
		goto h
	}
	b = -1
a:
	m.G0 = c + 16
	return b
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto i
	}
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if N&536870912 != 0 {
		goto k
	}
j:
	if h == 20193232 {
		goto l
	}
	O = Fn2627(m, h, 20193232)
	a = m.M
	if O == 0 {
		goto c
	}
l:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, P, 16792923)
	a = m.M
	i = -1
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	if !(0 <= i) {
		b = -1
		goto a
	}
i:
	w = 0
	R = Fn2158(m, l1, 20277132, c+8)
	a = m.M
	if w <= R {
		goto m
	}
	b = -1
	goto a
k:
	Q = Fn1825(m, l0, g, 1, 0)
	a = m.M
	i = Q
	goto d
c:
	Fn4147(m, 16960634, 4369)
	a = m.M
	i = -1
	goto d
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		b = w
		goto a
	}
	k = Fn565(m, x)
	a = m.M
	if k < 0 {
		goto n
	}
	if k == 0 {
		goto f
	}
	o = 0
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = Fn506(m, S, o)
	a = m.M
	if d != 0 {
		goto p
	}
	p = -1
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		b = p
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	if B == 0 {
		e = q
		f = p
		goto b
	}
	b = p
	goto a
b:
	Fn2144(m, e)
	a = m.M
	b = f
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H <= 1073741823 {
		goto q
	}
	b = 0
	goto a
n:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		b = -1
		goto a
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z == 0 {
		e = l
		f = n
		goto b
	}
	b = n
	goto a
r:
	r = -1
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		b = r
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	if G == 0 {
		e = s
		f = r
		goto b
	}
	b = r
	goto a
p:
	T = Fn2752(m, l0, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	if T <= -1 {
		goto r
	}
	E = o + 1
	if k == E {
		goto f
	}
	o = E
	goto o
q:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	J = 0
	if I != 0 {
		b = J
		goto a
	}
	e = t
	f = J
	goto b
}
func Fn2885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, X, b, s, t, Y, Z, u, aa, v, ab, ac, i, w, j, x int32
	var y, ad, k, z, l, A, B, C, D, E, ae, af, F, ag, d, ah int32
	var ai, G, p, H, aj, I, ak, J, al, q, am, K, an, ao, e, L int32
	var ap, aq, N, ar, as, at, c, n, O, P, o, Q, R, S, au, av int32
	var g, aw, T, U, f, V, W, h int32
	r = 0
	X = m.G0
	b = X - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 != 20214836 {
		goto k
	}
	s = 17019357
	t = Fn12685(m, s)
	a = m.M
	if -1 < t {
		goto l
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, Z, 16900328)
	a = m.M
	v = Y
m:
	c = v
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	if c != 0 {
		goto n
	}
	h = -1
b:
	m.G0 = b + 16
	return h
k:
	if l1 != 20198824 {
		goto o
	}
	ab = Fn3006(m, l0, 16920033, 4)
	a = m.M
	h = ab
	goto b
l:
	u = 0
	aa = Fn3050(m, s, t, 1, u, u)
	a = m.M
	v = aa
	goto m
o:
	ac = m.G0
	i = ac - 16
	m.G0 = i
	w = Fn2158(m, l1, 20280344, i+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	m.G0 = i + 16
	if w < 1 {
		C = w
		goto p
	}
	ad = m.G0
	k = ad - 16
	m.G0 = k
	z = Fn2158(m, l1, 20277068, k+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, l)
	a = m.M
g:
	m.G0 = k + 16
	if 0 < z {
		goto c
	}
	C = z
p:
	D = 0
	if C < D {
		c = D
		goto a
	}
	E = 0
	ae = Fn2158(m, l1, 20280564, b+12)
	a = m.M
	if ae < E {
		c = E
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 0 {
		goto c
	}
	F = 0
	ag = Fn2158(m, l1, 20279936, b+8)
	a = m.M
	if ag < F {
		c = F
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto c
	}
	if d == 20198636 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&16 == 0 {
		K = d
		goto q
	}
	G = 16835801
	p = 0
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if H&64 == p {
		q = p
		goto i
	}
	aj = Fn12685(m, G)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj != I {
		q = p
		goto i
	}
	if H&32 == 0 {
		goto r
	}
	J = d + 20
s:
	al = Fn12675(m, J, G, I)
	a = m.M
	q = base.B2i32(al == 0)
i:
	if q != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = am
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = m.G0
	e = ao - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	L = e + 12
	Fn2994(m, L)
	a = m.M
	ap = Fn3065(m, L, 16978840, b)
	a = m.M
	if -1 < ap {
		goto u
	}
	Fn2998(m, e+12)
	a = m.M
	N = 0
v:
	m.G0 = e + 48
	c = N
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = Fn2152(m, as)
	a = m.M
	c = at
	goto a
c:
	ar = Fn2153(m, l1)
	a = m.M
	c = ar
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(d+28)))
	J = ak
	goto s
u:
	aq = Fn3011(m, e+12)
	a = m.M
	N = aq
	goto v
n:
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if S != 20225472 {
		goto w
	}
	au = Fn3003(m, l0, c)
	a = m.M
	f = au
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		h = f
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		h = f
		goto b
	}
	Fn2144(m, c)
	a = m.M
	h = f
	goto b
w:
	if S == 20189268 {
		av = Fn1684(m, l0, c, 10, 0)
		a = m.M
		f = av
		goto h
	}
	g = Fn2152(m, c)
	a = m.M
	if g == 0 {
		f = -1
		goto h
	}
	aw = Fn3003(m, l0, g)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	f = aw
	goto h
}
func Fn3204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, d, S, e, s, l, n, o, T, b, f, t, u, v, U, V int32
	var w, W, x, X, Y, Z, g, y, aa, h, i, ab, ac, z, c, A int32
	var B, C, D, E, p, F, ad, G, ae, q, H, af, I, j, J, K int32
	var ag, ah, L, ai, N, k, O, P, r int32
	var aj, Q int64
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, _consts[48]))
	if l1 != S {
		goto i
	}
	e = 0
	aj = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	s = Fn4339(m, 1412, 1413, e, e, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = s
	if s == e {
		goto j
	}
	Fn3207(m)
	a = m.M
	l = e
	n = 20301252
	o = 20302276
k:
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(l) < 128 {
		goto l
	}
	b = n
m:
	f = Fn4337(m, T, b)
	a = m.M
	if f == 0 {
		goto c
	}
	if f == b {
		goto c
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
e:
	x = l + 1
	if x != 256 {
		l = x
		n = n + 32
		o = o + 24
		goto k
	}
i:
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	if l1 == X {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[51]))))
	if Y&32 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[48]))
	g = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		r = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	r = g
g:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[52]))) = r
h:
	m.G0 = d + 16
	return
j:
	L = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	N = ai + 88
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if k == L {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16798484
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16839052
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
n:
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	ah = Fn12625(m, ag)
	a = m.M
	Fn4723(m, ah, 1, 16959275, 16902510, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = *(*int32)(unsafe.Add(a, _consts[50]))
	V = Fn4336(m, U, b, b)
	a = m.M
	if V <= -1 {
		goto n
	}
	w = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W | 3
	goto e
l:
	b = o
	goto m
f:
	aa = 0
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	if i == aa {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))) = ac + -1
	Fn2197(m, i)
	a = m.M
	c = i
p:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	F = c + -4
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ad&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = A
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = A
	G = B + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	q = c
q:
	if q != 0 {
		r = q
		goto g
	}
	H = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	I = af + 88
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if j == H {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16798522
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16808720
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
o:
	z = Fn4220(m, 20190240)
	a = m.M
	if z != 0 {
		c = z
		goto p
	}
	Fn1777(m, 20193444)
	a = m.M
	q = 0
	goto q
}
func Fn3290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, j, v, ac, g, w, h, x, l, y, z, n, b, ad, ae, A int32
	var af, ag, ah, B, ai, aj, ak, C, al, D, o, E, F, G, p, H int32
	var I, q, c, am, an, J, ao, ap, aq, K, ar, as, at, L, au, N int32
	var r, O, P, av, aw, ax, e, ay, az, Q, aA, aB, aC, R, aD, S int32
	var s, T, U, t, d, aE, aF, V, aG, aH, aI, W, aJ, aK, aL, X int32
	var aM, Y, u, Z, aa, i, ab, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k&32 == 0 {
		goto j
	}
	if k&64 != 0 {
		goto k
	}
	v = 28
l:
	g = l0 + v
m:
	w = int32(uint32(k)>>2) & 7
	h = 20150632
	switch j {
	case 0:
		f = h
		goto a
	case 1:
		goto n
	default:
	}
	if 1 <= j {
		goto o
	}
	i = 0
b:
	if i != 0 {
		goto p
	}
	ab = 20150632
q:
	f = ab
a:
	return f
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = ac
	goto m
k:
	v = 20
	goto l
r:
	S = 0
	s = g
	T = S
	U = j
	t = S
s:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1114111 < uint32(d) {
		V = 0
		goto t
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[54]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<8|d&127<<1)+uint32(_consts[55]))))
	V = aF
t:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(V<<4)+uint32(_consts[56]))))
	if int32(uint32(aG)>>7)&1 != 0 {
		goto u
	}
	if 1114111 < uint32(d) {
		W = 0
		goto v
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[54]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<8|d&127<<1)+uint32(_consts[55]))))
	W = aI
v:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[56]))))
	if int32(uint32(aJ)>>6)&1 == 0 {
		goto w
	}
u:
	if t == 0 {
		goto c
	}
	f = h
	goto a
n:
	switch w + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	e = ax
d:
	if 1114111 < uint32(e) {
		Q = 0
		goto z
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[54]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<8|e&127<<1)+uint32(_consts[55]))))
	Q = az
z:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<4)+uint32(_consts[56]))))
	if int32(uint32(aA)>>6)&1 == 0 {
		goto A
	}
	i = 1
	goto b
o:
	switch w + -1 {
	case 0:
		goto B
	case 1:
	default:
		goto r
	}
	G = 0
	p = g
	H = G
	I = j
	q = G
C:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 1114111 < uint32(c) {
		J = 0
		goto D
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[54]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<8|c&127<<1)+uint32(_consts[55]))))
	J = an
D:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[56]))))
	if int32(uint32(ao)>>7)&1 != 0 {
		goto E
	}
	if 1114111 < uint32(c) {
		K = 0
		goto F
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[54]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8|c&127<<1)+uint32(_consts[55]))))
	K = aq
F:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[56]))))
	if int32(uint32(ar)>>6)&1 == 0 {
		goto G
	}
E:
	if q == 0 {
		goto e
	}
	f = h
	goto a
B:
	x = 0
	l = g
	y = x
	z = j
	n = x
H:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 1114111 < uint32(b) {
		A = 0
		goto I
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[54]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<8|b&127<<1)+uint32(_consts[55]))))
	A = ae
I:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[56]))))
	if int32(uint32(af)>>7)&1 != 0 {
		goto J
	}
	if 1114111 < uint32(b) {
		B = 0
		goto K
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[54]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<8|b&127<<1)+uint32(_consts[55]))))
	B = ah
K:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(B<<4)+uint32(_consts[56]))))
	if int32(uint32(ai)>>6)&1 == 0 {
		goto L
	}
J:
	if n == 0 {
		goto f
	}
	f = h
	goto a
g:
	F = z + -1
	if F != 0 {
		l = l + 1
		y = o
		z = F
		n = E
		goto H
	}
	i = o
	goto b
f:
	D = 1
	o = D
	E = D
	goto g
L:
	if 1114111 < uint32(b) {
		C = 0
		goto M
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[54]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8|b&127<<1)+uint32(_consts[55]))))
	C = ak
M:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[56]))))
	if int32(uint32(al)>>3)&1 == 0 {
		o = y
		E = 0
		goto g
	}
	if n == 0 {
		f = h
		goto a
	}
	goto f
h:
	P = I + -1
	if P != 0 {
		p = p + 2
		H = r
		I = P
		q = O
		goto C
	}
	i = r
	goto b
e:
	N = 1
	r = N
	O = N
	goto h
G:
	if 1114111 < uint32(c) {
		L = 0
		goto N
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[54]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<8|c&127<<1)+uint32(_consts[55]))))
	L = at
N:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(L<<4)+uint32(_consts[56]))))
	if int32(uint32(au)>>3)&1 == 0 {
		r = H
		O = 0
		goto h
	}
	if q == 0 {
		f = h
		goto a
	}
	goto e
y:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	e = aw
	goto d
x:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = av
	goto d
A:
	if 1114111 < uint32(e) {
		R = 0
		goto O
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[54]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<8|e&127<<1)+uint32(_consts[55]))))
	R = aC
O:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[56]))))
	i = base.B2i32(int32(uint32(aD)>>7)&1 != 0)
	goto b
P:
	i = u
	goto b
i:
	aa = U + -1
	if aa != 0 {
		s = s + 4
		T = u
		U = aa
		t = Z
		goto s
	}
	goto P
c:
	Y = 1
	u = Y
	Z = Y
	goto i
w:
	if 1114111 < uint32(d) {
		X = 0
		goto Q
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[54]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8|d&127<<1)+uint32(_consts[55]))))
	X = aL
Q:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(X<<4)+uint32(_consts[56]))))
	if int32(uint32(aM)>>3)&1 == 0 {
		u = T
		Z = 0
		goto i
	}
	if t == 0 {
		f = h
		goto a
	}
	goto c
p:
	ab = 20150616
	goto q
}
func Fn3329(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, ad, b, x, j, k, ae, af, y, e, z, A, B, C, p, D int32
	var ag, E, ah, f, g, d, F, G, H, I, q, J, ai, K, aj, r int32
	var L, N, ak, al, O, s, P, am, an, Q, t, R, S, u, T, U int32
	var h, l, V, W, ao, v, X, Y, w, Z, aa, i, n, ab, ac, ap int32
	var c int32
	o = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	x = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if k == x {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = af + -1
	Fn2197(m, k)
	a = m.M
	e = k
h:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	p = e + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	D = e + -4
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ag&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = o
	*(*int32)(unsafe.Add(a, uint32(e+8))) = o
	E = z + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	f = e
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		c = o
		goto a
	}
	g = 0
	d = Fn2624(m, 20213584, g)
	a = m.M
	if d == g {
		r = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	J = d + -4
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ai&3
	K = F + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	r = d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if r != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		c = g
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		c = g
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = g
a:
	m.G0 = b + 16
	return c
l:
	f = x
	goto i
g:
	y = Fn4220(m, 20187664)
	a = m.M
	if y == 0 {
		goto l
	}
	e = y
	goto h
k:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al != 20216096 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O < 1 {
		goto b
	}
	s = l0 + 16
	P = O
n:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	an = Fn3325(m, b, am)
	a = m.M
	if an == 0 {
		goto o
	}
	Q = P + -1
	if Q != 0 {
		s = s + 4
		P = Q
		goto n
	}
b:
	ap = Fn3326(m, b)
	a = m.M
	c = ap
	goto a
m:
	ao = Fn3325(m, b, l0)
	a = m.M
	if ao != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	if Y != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, w)
	a = m.M
d:
	i = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == i {
		c = i
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		c = i
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		c = i
		goto a
	}
	Fn2144(m, n)
	a = m.M
	c = i
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto f
	}
	Fn2144(m, u)
	a = m.M
f:
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == h {
		c = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		c = h
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		c = h
		goto a
	}
	Fn2144(m, l)
	a = m.M
	c = h
	goto a
}
func Fn4618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, b, n, aj, ak, al, B, u, v, am, an, ao, w, ap, aq, o int32
	var ar, as, at, p, C, au, D, E, F, G, f, av, aw, ax, c, x int32
	var H, I, J, K, y, L, ay, N, O, az, aA, aB, P, Q, q, R int32
	var S, T, aC, aD, k, r, U, aE, aF, aG, g, aH, aI, aJ, aK, aL int32
	var aM, aN, s, V, W, d, X, aO, t, i, Y, aP, z, Z, aa, aQ int32
	var aR, aS, aT, ab, aU, aV, aW, l, ac, ad, j, ae, af, h, A, aX int32
	var ag, aY, ah, aZ, a0, a1, a2, a3, a4, e int32
	var a5, a6, a7, a8, a9 int64
	_, _, _, _, _ = an, aq, aM, aW, a1
	ai = m.G0
	b = ai - 64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if n == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if l0 <= aj-n {
		goto k
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4116(m, al, 16789379)
	a = m.M
	e = ak
a:
	m.G0 = b + 64
	return e
j:
	B = l1 + 20
	u = *(*int32)(unsafe.Add(a, uint32(B)))
	if u != 0 {
		goto l
	}
	v = Fn2362(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	if v != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn1132(m, am)
	a = m.M
	e = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = n + l0
	e = n
	goto a
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ar != 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = Fn12639(m, o, 1, l0, as)
	a = m.M
	h = at
c:
	if h == l0 {
		goto o
	}
	A = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if ag == A {
		ah = A
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aY
p:
	if ah != 0 {
		e = A
		goto a
	}
	if h <= l0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = Fn4103(m, a0, 16951853, b)
	a = m.M
	e = aZ
	goto a
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if l0 <= ao {
		o = u
		goto e
	}
	w = Fn2364(m, u, l0)
	a = m.M
	if w != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn1132(m, ap)
	a = m.M
	e = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = l0
	o = v
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = l0
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = w
	o = w
	goto e
n:
	p = 0
	C = b + 20
	if C != 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, au, 16913812)
	a = m.M
	G = -1
t:
	if G == -1 {
		e = p
		goto a
	}
	f = b + 20
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av != 0 {
		goto u
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ax, 16986526)
	a = m.M
	q = aw
g:
	if q == 0 {
		e = p
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	S = 16
	T = b + S
	aC = 0
	aD = m.G0
	k = aD - S
	m.G0 = k
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if R == aC {
		goto v
	}
	g = Fn2167(m, R, 20297508)
	a = m.M
	if g != 0 {
		goto w
	}
	d = 0
b:
	m.G0 = k + 16
	if d != 0 {
		goto x
	}
	h = -1
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(b+36))) = p
	D = b + 28
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = p
	E = 1
	*(*int32)(unsafe.Add(a, uint32(b+32))) = E
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = E
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = F
	*(*int32)(unsafe.Add(a, uint32(b+52))) = F
	*(*int32)(unsafe.Add(a, uint32(b+48))) = -1 & D
	G = 0
	goto t
u:
	c = Fn4220(m, 20195516)
	a = m.M
	if c == 0 {
		q = 0
		goto g
	}
	x = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	y = c + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	L = c + -4
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | ay&3
	N = c + 20
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	O = H + 3824
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = y
	a5 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = a9
	aA = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c+56))) = aA
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	aB = Fn1996(m, c, x)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	q = aB
	goto g
x:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = m.G0
	t = aO - 16
	m.G0 = t
	i = Fn507(m, d)
	a = m.M
	if i != 0 {
		goto y
	}
	j = -1
f:
	m.G0 = t + 16
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		h = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		h = j
		goto c
	}
	Fn2144(m, d)
	a = m.M
	h = j
	goto c
v:
	U = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if U == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if aE != 0 {
		d = 0
		goto b
	}
z:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, r, aG, 16920368)
	a = m.M
	d = aF
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	aH = Fn2184(m, g)
	a = m.M
	if aH != 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = Fn4108(m, r, aL, 16927714, k)
	a = m.M
	s = aK
B:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		d = s
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		d = s
		goto b
	}
	Fn2144(m, g)
	a = m.M
	d = s
	goto b
A:
	aN = Fn868(m, r, g, 16985870, T)
	a = m.M
	s = aN
	goto B
y:
	Y = Fn1656(m, i)
	a = m.M
	if Y != -1 {
		l = Y
		goto i
	}
	aP = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if Z == aP {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aa == 0 {
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = Fn4118(m, aa, aR)
	a = m.M
	if aS == aQ {
		goto d
	}
	Fn4109(m, z)
	a = m.M
	if X != 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT&3 == 2 {
		goto D
	}
	ab = 2147483647
E:
	l = ab
i:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		j = l
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		j = l
		goto f
	}
	Fn2144(m, i)
	a = m.M
	j = l
	goto f
d:
	l = -1
	goto i
C:
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	aW = Fn4108(m, z, X, 16871016, t)
	a = m.M
	goto d
D:
	ab = -2147483648
	goto E
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = a4
	goto a
q:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4116(m, a3, 16949864)
	a = m.M
	e = a2
	goto a
}
func Fn4833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, o, b, D, p, aC, d, aD, aE, aF, aG, aH, aI, aJ, aK, E int32
	var aL, q, F, G, H, aM, aN, I, aO, e, J, aP, K, f, L, N int32
	var aQ, r, O, aR, s, aS, aT, aU, t, P, aV, Q, g, R, S, T int32
	var h, U, V, W, u, aW, X, i, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var Y, a5, v, Z, aa, ab, a6, a7, ac, a8, j, ad, a9, ae, k, af int32
	var ag, ba, w, ah, bb, x, bc, bd, be, y, ai, bf, aj, l, ak, al int32
	var am, n, an, ao, ap, aq, ar, z, bg, as, bh, at, A, bi, bj, au int32
	var bk, av, bl, aw, ax, ay, bm, bn, B, bo, bp, az, bq, aA, br, bs int32
	var C, c int32
	_, _ = aH, a1
	aB = m.G0
	o = 16
	b = aB - o
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 64424509440
	D = 20297172
	p = b + 4
	aC = m.G0
	d = aC - o
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, _consts[59]))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if aE&o != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = Fn4103(m, aG, 17050044, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	q = -1
i:
	m.G0 = d + 16
	if q < 0 {
		c = 0
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 0 {
		h = F
		goto p
	}
	G = 17052508
	H = Fn12685(m, G)
	a = m.M
	if -1 < H {
		goto q
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aN, 16900328)
	a = m.M
	e = aM
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e != 0 {
		r = e
		goto s
	}
	J = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aP + 88
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if f == J {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = aQ
s:
	O = 20297172
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(aR+3840)))
	if s != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn4116(m, aS, 16922840)
	a = m.M
	t = -1
j:
	if -1 < t {
		goto b
	}
	P = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aV + 88
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if g == P {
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
	Fn2144(m, g)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T == 0 {
		goto e
	}
	h = T
p:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	W = 20297196
	u = b + 4
	aW = m.G0
	X = 16
	i = aW - X
	m.G0 = i
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&X != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = Fn4103(m, a0, 17050044, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	v = -1
k:
	m.G0 = i + 16
	if v < 0 {
		c = 0
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z != 0 {
		n = Z
		goto v
	}
	aa = 17053257
	ab = Fn12685(m, aa)
	a = m.M
	if -1 < ab {
		goto w
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a7, 16900328)
	a = m.M
	j = a6
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j != 0 {
		w = j
		goto y
	}
	ad = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = a9 + 88
	k = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if k == ad {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = ba
y:
	ah = 20297196
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(bb+3840)))
	if x != 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn4116(m, bc, 16922840)
	a = m.M
	y = -1
l:
	if -1 < y {
		goto c
	}
	ai = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bf + 88
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	if l == ai {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if am == 0 {
		goto g
	}
	n = am
v:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	if l2 != 0 {
		goto A
	}
	ap = b + 8
B:
	aq = 0
C:
	ar = Fn4835(m, l0, l1, ap)
	a = m.M
	if ar != -1 {
		C = 0
		goto h
	}
	z = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if as == z {
		at = z
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bh
D:
	if at == 0 {
		C = z
		goto h
	}
	A = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if au == A {
		av = A
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = bk
E:
	bl = Fn4118(m, av, bi)
	a = m.M
	if bl == 0 {
		ax = A
		goto m
	}
	aw = aq + 1
	if aw <= 16 {
		ax = aw
		goto m
	}
	c = 0
a:
	m.G0 = b + 16
	return c
o:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	E = *(*int32)(unsafe.Add(a, uint32(aK+3840)))
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = aI
		goto i
	}
	aL = Fn1799(m, E, D, p)
	a = m.M
	q = aL
	goto i
q:
	I = 0
	aO = Fn3050(m, G, H, 1, I, I)
	a = m.M
	e = aO
	goto r
F:
	t = aU
	goto j
t:
	if r == 0 {
		aT = Fn1822(m, s, O, 0)
		a = m.M
		t = aT >> 31
		goto j
	}
	aU = Fn1807(m, s, O, r)
	a = m.M
	goto F
u:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(a4+3840)))
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = a2
		goto k
	}
	a5 = Fn1799(m, Y, W, u)
	a = m.M
	v = a5
	goto k
w:
	ac = 0
	a8 = Fn3050(m, aa, ab, 1, ac, ac)
	a = m.M
	j = a8
	goto x
G:
	y = be
	goto l
z:
	if w == 0 {
		bd = Fn1822(m, x, ah, 0)
		a = m.M
		y = bd >> 31
		goto l
	}
	be = Fn1807(m, x, ah, w)
	a = m.M
	goto G
A:
	ap = l2
	goto B
H:
	c = 20198636
	goto a
h:
	if ar != 11 {
		aq = C
		goto C
	}
	goto H
m:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if ay != 0 {
		goto I
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4836(m, bs, 1)
	a = m.M
	C = ax
	goto h
J:
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[62])))
	if bn != 0 {
		goto n
	}
	B = 0
	bo = *(*int32)(unsafe.Add(a, _consts[63]))
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if az == B {
		aA = B
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = bq
K:
	br = Fn4118(m, aA, bo)
	a = m.M
	if br != 0 {
		c = B
		goto a
	}
	goto n
I:
	bm = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	goto J
}
func Fn4873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, c, af, v, ag, w, ah, h, ai, aj, x, y, d, z, ak, A int32
	var r, al, B, C, D, E, am, F, an, G, H, I, ao, ap, J, aq int32
	var K, ar, as, at, L, au, N, av, O, aw, P, Q, ax, R, e int32
	var ay, S, g, s, az, aA, T, U, V int64
	var i, b, j, k, W, l, X, Y, t, n, o, p, Z, q, aa, ab float64
	var u, ac, ad, f, aB, aC float64
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = *(*int32)(unsafe.Add(a, uint32(af+48)))
	if v != 0 {
		goto k
	}
	w = 0
l:
	if w == 0 {
		goto m
	}
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if l1 != 0 {
		goto n
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	g = -1
d:
	m.G0 = h + 16
	if g != -1 {
		goto e
	}
	E = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if F == E {
		G = E
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = an
o:
	if G == 0 {
		goto e
	}
	H = -1
	I = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if J == I {
		K = I
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aq
p:
	ar = Fn4118(m, K, ao)
	a = m.M
	if ar == 0 {
		e = H
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, as, 16803517)
	a = m.M
	e = H
a:
	m.G0 = c + 16
	return e
m:
	i = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(i, float64(-1)) != 0 {
		goto q
	}
	L = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if N == L {
		O = L
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = av
r:
	if O != 0 {
		e = -1
		goto a
	}
q:
	if base.F64_eq(i, i) != 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aw, 17027819)
	a = m.M
	e = -1
	goto a
k:
	ag = *(*int32)(unsafe.Add(a, uint32(v+132)))
	w = base.B2i32(ag != 0)
	goto l
e:
	s = base.I64_extend_i32_u(l3)
	az = base.I64_div_u_s(int64(-9223372036854775807-1), s)
	if g < 0-az {
		goto t
	}
	aA = base.I64_div_u_s(int64(9223372036854775807), s)
	if g <= aA {
		goto u
	}
t:
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, at, 16803517)
	a = m.M
	e = -1
	goto a
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	x = aj & 16777216
	if x != 0 {
		d = l1
		goto f
	}
	y = Fn507(m, l1)
	a = m.M
	if y != 0 {
		d = y
		goto f
	}
	g = -1
	goto d
f:
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(ak * (1 - z&3))
	B = 0
w:
	if x != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	ay = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if B != 0 {
		goto x
	}
	S = ay
y:
	g = S
	goto d
v:
	A = 8
	r = 1
	al = Fn1664(m, d, h+A, A, r, r, r)
	a = m.M
	B = int32(uint32(al) >> 31)
	goto w
x:
	S = -1
	goto y
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g * s
	e = 0
	goto a
s:
	*(*float64)(unsafe.Add(a, uint32(c))) = i
	b = base.F64_mul(i, base.F64_convert_i32_u(l3))
	*(*float64)(unsafe.Add(a, uint32(c))) = b
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = b
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(b, float64(0)) != 0 {
		goto C
	}
	ad = base.F64_floor(ac)
D:
	f = ad
b:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(c))) = f
	if base.F64_ge(f, float64(-9.223372036854776e+18)) == 0 {
		goto E
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(aB, float64(9.223372036854776e+18)) != 0 {
		goto F
	}
E:
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ax, 16803517)
	a = m.M
	R = -1
	V = 0
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	e = R
	goto a
z:
	f = base.F64_floor(b)
	goto b
A:
	f = base.F64_ceil(b)
	goto b
B:
	T = base.I64_reinterpret_f64(b)
	P = base.I32_wrap_i64(int64(uint64(T)>>52)) & 2047
	if 1074 < uint32(P) {
		Y = b
		goto g
	}
	if 1021 < uint32(P) {
		goto H
	}
	t = base.F64_mul(b, float64(0))
I:
	if base.F64_ne(base.F64_abs(base.F64_sub(b, t)), float64(0.5)) != 0 {
		f = t
		goto b
	}
	n = base.F64_mul(b, float64(0.5))
	U = base.I64_reinterpret_f64(n)
	Q = base.I32_wrap_i64(int64(uint64(U)>>52)) & 2047
	if 1074 < uint32(Q) {
		ab = n
		goto h
	}
	if 1021 < uint32(Q) {
		goto J
	}
	u = base.F64_mul(n, float64(0))
K:
	f = base.F64_add(u, u)
	goto b
g:
	t = Y
	goto I
H:
	j = base.F64_abs(b)
	k = base.F64_sub(base.F64_add(base.F64_add(j, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), j)
	if base.F64_gt(k, float64(0.5)) == 0 {
		goto L
	}
	l = base.F64_add(base.F64_add(j, k), float64(-1))
i:
	if T < 0 {
		goto M
	}
	X = l
N:
	Y = X
	goto g
L:
	W = base.F64_add(j, k)
	if base.F64_le(k, float64(-0.5)) == 0 {
		l = W
		goto i
	}
	l = base.F64_add(W, float64(1))
	goto i
M:
	X = base.F64_neg(l)
	goto N
h:
	u = ab
	goto K
J:
	o = base.F64_abs(n)
	p = base.F64_sub(base.F64_add(base.F64_add(o, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), o)
	if base.F64_gt(p, float64(0.5)) == 0 {
		goto O
	}
	q = base.F64_add(base.F64_add(o, p), float64(-1))
j:
	if U < 0 {
		goto P
	}
	aa = q
Q:
	ab = aa
	goto h
O:
	Z = base.F64_add(o, p)
	if base.F64_le(p, float64(-0.5)) == 0 {
		q = Z
		goto j
	}
	q = base.F64_add(Z, float64(1))
	goto j
P:
	aa = base.F64_neg(q)
	goto Q
C:
	ad = base.F64_ceil(ac)
	goto D
F:
	aC = *(*float64)(unsafe.Add(a, uint32(c)))
	R = 0
	V = base.I64_trunc_sat_f64_s(aC)
	goto G
}
func Fn5021(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, ao, i, j, p, q, r, E, ap, F, G, aq, w, b, H, ar int32
	var as, at, I, au, av, x, J, s, K, L, k, N, O, aw, g, P int32
	var ax, ay, Q, y, az, l, h, aA, c, t, aB, z, R, aC, aD, aE int32
	var S, T, A, U, aF, aG, e, d, V, W, aH, aI, aJ, u, aK, X int32
	var Y, Z, aa, aL, B, C, ab, aM, v, ac, ad, aN, ae, n, af, ag int32
	var ah, aO, aP, aQ, o, ai, aj, ak, al, aR, am, an, f int32
	_, _, _, _ = aC, aD, aF, aG
	D = 0
	ao = m.G0
	i = ao - 16
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	p = -1
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if r&4096 != 0 {
		w = D
		goto h
	}
	if r&512 != 0 {
		F = r
		goto n
	}
	E = q + 84
	*(*int32)(unsafe.Add(a, uint32(E))) = r | 256
	Fn2199(m, q)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ap
n:
	if F&4096 != 0 {
		w = D
		goto h
	}
	G = 1
	aq = Fn2667(m, q, G, G)
	a = m.M
	w = aq
h:
	if w < 0 {
		f = p
		goto a
	}
	b = Fn2628(m, l0, 20281456)
	a = m.M
	if b != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if H == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ar != 0 {
		f = p
		goto a
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	I = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	av = m.G0
	x = av - 16
	m.G0 = x
	J = j + 88
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	if s == I {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	if L != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
d:
	k = Fn3064(m, 16966328, i)
	a = m.M
	if k == 0 {
		goto e
	}
	Fn4107(m, j, au, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	m.G0 = x + 16
	f = p
a:
	m.G0 = i + 16
	return f
o:
	aw = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P+85))))
	if ax&8 == aw {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	if Q != 0 {
		goto r
	}
q:
	y = 0
	az = Fn850(m, g, b, y, y, y)
	a = m.M
	d = az
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	if d == 0 {
		f = p
		goto a
	}
	if d != 0 {
		goto t
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	ae = -1
u:
	n = ae
k:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if n != -1 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if ah == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if aO == 0 {
		goto c
	}
	f = -1
	goto a
r:
	l = 0
	h = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, l, l, l)
	a = m.M
	aA = m.G0
	c = aA - 64
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h != 0 {
		goto w
	}
	if t == 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aB != 0 {
		e = 0
		goto b
	}
x:
	z = 0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	aC = Fn4108(m, g, R, 16878702, c+16)
	a = m.M
	e = z
b:
	m.G0 = c + 64
	d = e
	goto s
w:
	if t == 0 {
		e = h
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aE == 0 {
		e = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto m
	}
	Fn2144(m, h)
	a = m.M
m:
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	aF = Fn4133(m, g, U, 16797469, c+48)
	a = m.M
	e = A
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	aD = Fn4108(m, g, R, 16878656, c)
	a = m.M
	e = z
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aG = Fn4133(m, g, U, 16797426, c+32)
	a = m.M
	e = A
	goto b
t:
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&1 == 0 {
		aJ = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aJ, 16951298)
		a = m.M
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(u)) {
		aK = *(*int32)(unsafe.Add(a, uint32(d+12)))
		n = aK * (1 - u&3)
		goto k
	}
	X = 3
	Y = int32(uint32(u) >> (uint(X) % 32))
	Z = u & X
	aa = Y<<2 + d
	aL = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	B = aL
	C = aa + 4
	ab = Y + -1
A:
	if 3 < uint32(B) {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	v = aM | B<<30
	ac = ab + -1
	if 0 < ac {
		B = v
		C = C + -4
		ab = ac
		goto A
	}
	if v < 0 {
		goto B
	}
	n = v * (1 - Z)
	goto k
f:
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aN, 16803312)
	a = m.M
	goto j
B:
	if uint32(Z) < 2 {
		goto f
	}
	ad = -2147483648
	if v == ad {
		ae = ad
		goto u
	}
	goto f
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ak != 20217284 {
		goto D
	}
	al = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aR&2 == al {
		an = al
		goto E
	}
D:
	am = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	an = (int32(uint32(am)>>14)&1 + base.B2i32(am&24 != 0)) << 3
E:
	f = an + n
	goto a
c:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn3052(m, 17003406)
	a = m.M
	if o == aP {
		goto g
	}
	Fn4107(m, j, aQ, o)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
g:
	f = -1
	goto a
v:
	if -1 < n {
		goto C
	}
	goto c
	goto c
}
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, ao, h, o, A, ap, aq, f, B, ar, p, b, as, at, au, av int32
	var d, e, C, aw, ax, ay, D, E, F, G, u, H, az, I, aA, J int32
	var K, v, aB, q, w, aC, aD, L, aE, aF, aG, i, j, N, k, O int32
	var P, aH, Q, R, aI, aJ, aK, S, l, T, U, aL, V, W, aM, aN int32
	var aO, X, x, Y, Z, aa, ab, r, ac, ad, aP, ae, aQ, y, n, z int32
	var aR, af, ag, s, ah, ai, g, aj, ak, t, al, am, c int32
	an = 0
	ao = m.G0
	h = ao - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	A = 16936618
	ap = *(*int32)(unsafe.Add(a, _consts[64]))
	if ap != 0 {
		f = an
		goto k
	}
	aq = Fn12453(m, 16971637)
	a = m.M
	f = aq
k:
	if f == 0 {
		p = A
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B == 0 {
		p = A
		goto b
	}
	if B != 48 {
		goto l
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ar != 0 {
		p = f
		goto b
	}
	c = 20198636
a:
	m.G0 = h + 16
	return c
b:
	b = Fn2367(m, p)
	a = m.M
	if b != 0 {
		goto m
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if au == as {
		goto n
	}
	av = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if e == av {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 20309452
	C = e + 8
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = aw
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = ay + -1
	Fn2197(m, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	H = e + -4
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | az&3
	I = D + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = u
	v = e
h:
	Fn4100(m, o, v)
	a = m.M
	c = 0
	goto a
l:
	p = f
	goto b
m:
	aB = Fn12685(m, b)
	a = m.M
	q = Fn12676(m, b, 46, aB+1)
	a = m.M
	if q != 0 {
		goto p
	}
	j = 20285136
	N = b
q:
	k = Fn4396(m, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	if k != 0 {
		goto r
	}
	aH = 0
	Q = *(*int32)(unsafe.Add(a, _consts[68]))
	R = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if R != 0 {
		goto s
	}
	aI = Fn4118(m, 0, Q)
	a = m.M
	S = aI
t:
	if S != 0 {
		goto c
	}
	Fn2361(m, b)
	a = m.M
	c = aH
	goto a
n:
	Fn4734(m, 16782654, 16796668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = d + 114812
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if 1073741823 < K {
		v = J
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = K + 1
	v = J
	goto h
u:
	Fn2361(m, b)
	a = m.M
	c = 0
	goto a
c:
	aa = 0
	ab = o + 88
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	if r == aa {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	aP = 0
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	aQ = m.G0
	y = aQ - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	n = Fn3064(m, 17051695, h)
	a = m.M
	if n != 0 {
		goto v
	}
	t = -1
e:
	m.G0 = y + 16
	Fn2361(m, b)
	a = m.M
	al = 0
	if t < al {
		goto w
	}
	am = 20198636
x:
	c = am
	goto a
p:
	if q == b {
		goto c
	}
	w = q - b
	if -1 < w {
		goto y
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aD, 16907809)
	a = m.M
	i = aC
f:
	if i == 0 {
		goto u
	}
	j = i
	N = q + 1
	goto q
y:
	if b != 0 {
		L = 0
		aE = Fn3050(m, b, w, 1, L, L)
		a = m.M
		i = aE
		goto f
	}
	if w == 0 {
		i = 20275416
		goto f
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aG, 16907861)
	a = m.M
	i = aF
	goto f
r:
	l = Fn2166(m, k, N)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	if l != 0 {
		goto z
	}
	aL = 0
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	W = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if W != 0 {
		goto A
	}
	aM = Fn4118(m, 0, V)
	a = m.M
	X = aM
B:
	if X != 0 {
		goto c
	}
	Fn2361(m, b)
	a = m.M
	c = aL
	goto a
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aK = Fn4118(m, aJ, Q)
	a = m.M
	S = aK
	goto t
z:
	Fn2361(m, b)
	a = m.M
	x = Fn859(m, l, l1, l2, l3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		c = x
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		c = x
		goto a
	}
	Fn2144(m, l)
	a = m.M
	c = x
	goto a
A:
	aN = *(*int32)(unsafe.Add(a, uint32(W+4)))
	aO = Fn4118(m, aN, V)
	a = m.M
	X = aO
	goto B
v:
	z = 0
	aR = *(*int32)(unsafe.Add(a, _consts[65]))
	if ae != 0 {
		goto C
	}
	af = aR
D:
	ag = 0
	s = Fn3416(m, n, af, aP, ag, ag)
	a = m.M
	if s != 0 {
		goto E
	}
	g = -1
g:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		t = g
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		t = g
		goto e
	}
	Fn2144(m, n)
	a = m.M
	t = g
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		g = z
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		g = z
		goto g
	}
	Fn2144(m, s)
	a = m.M
	g = z
	goto g
C:
	af = ae
	goto D
w:
	am = al
	goto x
}
func Fn5245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, b, ae, D, h, E, F, G, i, af, f, g, a6, ag, H, ah int32
	var a7, a8, a9, ba, ai, I, j, aj, k, ak, al, bb, bc, bd, am, an int32
	var ao, be, ap, aq, c, J, K, L, N, ar, as, at, au, l, O, P int32
	var av, aw, bf, n, o, ax, p, q, bg, Q, R, r, ay, bh, az, aA int32
	var aB, bi, bj, bk, bl, aC, S, aD, bm, bn, bo, bp, aE, T, s, aF int32
	var t, aG, aH, bq, br, bs, aI, aJ, aK, bt, aL, aM, d, U, V, W int32
	var X, aN, aO, aP, aQ, u, Y, Z, aR, aS, bu, v, w, aT, x, y int32
	var bv, aa, ab, z, aU, bw, aV, aW, aX, bx, A, by, aY, B, bz, aZ int32
	var a0, a1, C, ac, a2, a3, ad, a4, e int32
	_, _, _, _ = bh, bi, bw, bx
	a5 = m.G0
	b = a5 - 20512
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		f = D
		g = h
		goto d
	}
	if h != D {
		f = D
		g = h
		goto d
	}
	E = l0 + 4
	F = 17504368
p:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		f = G
		g = i
		goto d
	}
	af = 4
	if i == G {
		E = E + af
		F = F + af
		goto p
	}
	f = G
	g = i
d:
	if base.B2i32(f < g)-base.B2i32(g < f) != 0 {
		goto q
	}
o:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = a6
	ag = b + 16400
	H = *(*int32)(unsafe.Add(a, _consts[72]))
	if ag != 0 {
		goto r
	}
	ah = Fn12683(m, H)
	a = m.M
	if ah != 0 {
		ai = ah
		goto k
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = 48
	I = a7
l:
	if I == 0 {
		goto e
	}
	j = b + 16400
	aj = b + 20508
	k = b + 16396
	ak = 0
	al = 2
	bb = *(*int32)(unsafe.Add(a, _consts[73]))
	if bb < 1 {
		goto s
	}
	bc = Fn12685(m, j)
	a = m.M
	bd = Fn3126(m, j, bc, aj, k, ak, al)
	a = m.M
	p = bd
f:
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if q == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if uint32(bg) < 4096 {
		goto t
	}
	Fn2361(m, q)
	a = m.M
e:
	e = -1
a:
	m.G0 = b + 20512
	return e
q:
	if ae != 47 {
		goto u
	}
	bk = Fn2366(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	e = 0
	goto a
t:
	Q = q
	R = 4096
	r = b
v:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ay != 0 {
		goto w
	}
	bh = Fn12710(m, r, 0, R)
	a = m.M
x:
	Fn2361(m, q)
	a = m.M
	bj = Fn2366(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj
	e = 0
	goto a
k:
	I = ai
	goto l
r:
	a8 = Fn12685(m, H)
	a = m.M
	if !(uint32(a8+1) <= 4096) {
		a9 = 0
		*(*int32)(unsafe.Add(a, _consts[38])) = 68
		I = a9
		goto l
	}
	ba = Fn12681(m, ag, H)
	a = m.M
	ai = ba
	goto k
g:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if k == ax {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = (o - c) >> 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	p = 0
	goto f
b:
	p = n
	goto f
z:
	bf = Fn5220(m, j, aj, k, ak, al)
	a = m.M
	n = bf
	goto b
s:
	am = *(*int32)(unsafe.Add(a, _consts[76]))
	if am != -1 {
		ao = am
		goto A
	}
	an = Fn5222(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = an
	ao = an
A:
	if ao == 0 {
		goto z
	}
	be = Fn12685(m, j)
	a = m.M
	switch int32(1) {
	case 0:
		goto B
	case 1:
		ap = 0
	default:
		n = -3
		goto b
	}
C:
	aq = be + 1
	if uint32(aq) <= 536870911 {
		goto D
	}
	p = -1
	goto f
B:
	ap = 1
	goto C
D:
	c = Fn2358(m, aq<<2)
	a = m.M
	if c == 0 {
		n = -1
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))))
	if J == 0 {
		o = c
		goto g
	}
	if ap != 0 {
		goto E
	}
	K = b + 16401
	L = c
	N = J
F:
	ar = N & 255
	if base.I32_extend8_s(N) < 0 {
		goto G
	}
	as = ar
H:
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	at = L + 4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if au != 0 {
		K = K + 1
		L = at
		N = au
		goto F
	}
	o = at
	goto g
E:
	l = 0
	O = c
	P = J
I:
	if base.I32_extend8_s(P) < 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P & 255
	av = O + 4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+16401+l))))
	if aw == 0 {
		o = av
		goto g
	}
	l = l + 1
	O = av
	P = aw
	goto I
G:
	as = ar | 56320
	goto H
J:
	Fn2361(m, c)
	a = m.M
	if k == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = l
K:
	n = -2
	goto b
L:
	bi = Fn12710(m, aA, 0, 0)
	a = m.M
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	az = 4
	aA = r + az
	aB = R + -1
	if aB != 0 {
		Q = Q + az
		R = aB
		r = aA
		goto v
	}
	goto L
u:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = bl
	aC = b + 16400
	S = *(*int32)(unsafe.Add(a, _consts[72]))
	if aC != 0 {
		goto M
	}
	aD = Fn12683(m, S)
	a = m.M
	if aD != 0 {
		aE = aD
		goto m
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = 48
	T = bm
n:
	if T == 0 {
		goto h
	}
	s = b + 16400
	aF = b + 20508
	t = b + 16396
	aG = 0
	aH = 2
	bq = *(*int32)(unsafe.Add(a, _consts[73]))
	if bq < 1 {
		goto N
	}
	br = Fn12685(m, s)
	a = m.M
	bs = Fn3126(m, s, br, aF, t, aG, aH)
	a = m.M
	x = bs
i:
	if x != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if y == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if uint32(bv) < 4096 {
		goto O
	}
	Fn2361(m, y)
	a = m.M
h:
	e = -1
	goto a
O:
	aa = y
	ab = 4096
	z = b
P:
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aU != 0 {
		goto Q
	}
	bw = Fn12710(m, z, 0, ab)
	a = m.M
R:
	Fn2361(m, y)
	a = m.M
	A = 0
S:
	by = *(*int32)(unsafe.Add(a, uint32(b+A)))
	if by != 0 {
		A = A + 4
		goto S
	}
	aY = (A + 0) >> 2
	B = 0
T:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if bz != 0 {
		B = B + 4
		goto T
	}
	aZ = (B + 0) >> 2
	a0 = aY + aZ + 2
	if uint32(a0) < 536870912 {
		goto U
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	e = a1
	goto a
m:
	T = aE
	goto n
M:
	bn = Fn12685(m, S)
	a = m.M
	if !(uint32(bn+1) <= 4096) {
		bo = 0
		*(*int32)(unsafe.Add(a, _consts[38])) = 68
		T = bo
		goto n
	}
	bp = Fn12681(m, aC, S)
	a = m.M
	aE = bp
	goto m
j:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if t == aT {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = (w - d) >> 2
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	x = 0
	goto i
c:
	x = v
	goto i
W:
	bu = Fn5220(m, s, aF, t, aG, aH)
	a = m.M
	v = bu
	goto c
N:
	aI = *(*int32)(unsafe.Add(a, _consts[76]))
	if aI != -1 {
		aK = aI
		goto X
	}
	aJ = Fn5222(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = aJ
	aK = aJ
X:
	if aK == 0 {
		goto W
	}
	bt = Fn12685(m, s)
	a = m.M
	switch int32(1) {
	case 0:
		goto Y
	case 1:
		aL = 0
	default:
		v = -3
		goto c
	}
Z:
	aM = bt + 1
	if uint32(aM) <= 536870911 {
		goto aa
	}
	x = -1
	goto i
Y:
	aL = 1
	goto Z
aa:
	d = Fn2358(m, aM<<2)
	a = m.M
	if d == 0 {
		v = -1
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))))
	if U == 0 {
		w = d
		goto j
	}
	if aL != 0 {
		goto ab
	}
	V = b + 16401
	W = d
	X = U
ac:
	aN = X & 255
	if base.I32_extend8_s(X) < 0 {
		goto ad
	}
	aO = aN
ae:
	*(*int32)(unsafe.Add(a, uint32(W))) = aO
	aP = W + 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aQ != 0 {
		V = V + 1
		W = aP
		X = aQ
		goto ac
	}
	w = aP
	goto j
ab:
	u = 0
	Y = d
	Z = U
af:
	if base.I32_extend8_s(Z) < 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z & 255
	aR = Y + 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+16401+u))))
	if aS == 0 {
		w = aR
		goto j
	}
	u = u + 1
	Y = aR
	Z = aS
	goto af
ad:
	aO = aN | 56320
	goto ae
ag:
	Fn2361(m, d)
	a = m.M
	if t == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = u
ah:
	v = -2
	goto c
ai:
	bx = Fn12710(m, aW, 0, 0)
	a = m.M
	goto R
Q:
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	aV = 4
	aW = z + aV
	aX = ab + -1
	if aX != 0 {
		aa = aa + aV
		ab = aX
		z = aW
		goto P
	}
	goto ai
U:
	C = Fn2358(m, a0<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	if C == 0 {
		e = 0
		goto a
	}
	ac = aY << 2
	if ac == 0 {
		goto aj
	}
	base.MemoryCopy(m, C, b, ac)
aj:
	a2 = C + ac
	*(*int32)(unsafe.Add(a, uint32(a2))) = 47
	a3 = a2 + 4
	ad = aZ << 2
	if ad == 0 {
		goto ak
	}
	base.MemoryCopy(m, a3, l0, ad)
ak:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3+ad))) = a4
	e = a4
	goto a
}
func Fn5265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, q, r, T, s, t, U, k, V, W, X, j, Y, l, Z int32
	var aa, ab, ac, ad, ae, u, n, v, af, ag, ah, ai, w, e, aj, x int32
	var o, ak, al, c, y, am, an, z, ao, f, A, B, ap, p, h, aq int32
	var ar, as, at, C, au, av, aw, ax, ay, az, g, D, E, F, G, H int32
	var I, aA, i, aB, J, K, L, N, O, P, Q, R, d int32
	_, _, _ = W, aa, ai
	S = m.G0
	b = S - 720
	m.G0 = b
	q = 47
	r = Fn12678(m, l2, q)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if T == q {
		goto i
	}
	s = 0
j:
	if s != 0 {
		j = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	t = 16
	U = m.G0
	k = U - t
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b + t
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = Fn12661(m, b+176, 260, 16847820, V)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b+435))) = uint8(X)
	m.G0 = k + 16
	j = b + 176
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Y = m.G0
	l = Y - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = Fn12661(m, b+448, 258, 16848456, Z)
	a = m.M
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b+705))) = uint8(ab)
	m.G0 = l + 16
	if l3 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if -1 < ac {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	n = ad
d:
	if -1 < n {
		v = n
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	v = -1
m:
	af = Fn4272(m)
	a = m.M
	ag = Fn12319(m, v, b+32)
	a = m.M
	Fn4273(m, af)
	a = m.M
	if ag != 0 {
		goto n
	}
	w = 0
o:
	if w != -1 {
		goto c
	}
	d = 0
a:
	m.G0 = b + 720
	return d
i:
	s = r
	goto j
c:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 16948863
	aj = 0
	x = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = aj
	if x != 0 {
		goto p
	}
	o = 16862856
q:
	ak = Fn12685(m, o)
	a = m.M
	al = Fn3039(m, 16918738)
	a = m.M
	c = Fn3105(m, o, ak, al, 1)
	a = m.M
	if c == 0 {
		d = e
		goto a
	}
	y = Fn12685(m, l1)
	a = m.M
	if -1 < y {
		goto r
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, an, 16900328)
	a = m.M
	f = am
s:
	if f != 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = e
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		d = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = e
	goto a
l:
	ae = Fn12614(m, l3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	if ae == 0 {
		n = u
		goto d
	}
	Fn12615(m, l3)
	a = m.M
	n = u
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	ai = Fn4141(m, ah)
	a = m.M
	w = -1
	goto o
p:
	o = x
	goto q
t:
	ap = 0
	p = Fn12685(m, j)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	if aq == ap {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	at = Fn3050(m, j, p, ar, as, 0)
	a = m.M
	g = at
e:
	if g != 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		d = e
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		d = e
		goto a
	}
	Fn2144(m, f)
	a = m.M
	d = e
	goto a
r:
	z = 0
	ao = Fn3050(m, l1, y, 1, z, z)
	a = m.M
	f = ao
	goto s
v:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, _consts[68]))
	i = Fn4143(m, I, aA, c, f, g, H)
	a = m.M
	if i == H {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4107(m, I, aB, i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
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
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		d = e
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		d = e
		goto a
	}
	Fn2144(m, g)
	a = m.M
	d = e
	goto a
u:
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	if C != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
		av = Fn3079(m, j, p, C, au)
		a = m.M
		g = av
		goto e
	}
	aw = Fn4789(m, h)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(aw+76)))
	ay = Fn3094(m, ax)
	a = m.M
	az = Fn3105(m, j, p, ay, 0)
	a = m.M
	g = az
	goto e
}
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, ac, ad, b, ae, af, ag, k, ah, y, z, A, B, ai, r, s int32
	var C, aj, l, D, E, ak, F, d, G, H, t, al, I, am, J, K int32
	var L, u, an, ao, v, n, N, e, O, ap, aq, o, ar, as, g, P int32
	var h, i, p, at, au, Q, av, w, R, S, aw, c, ax, ay, az, aA int32
	var aB, aC, aD, T, aE, U, V, W, aF, X, x, Y, aG, Z, aH, j int32
	var aa, ab, f int32
	_ = aH
	if uint32(l2) < 2 {
		goto m
	}
	q = 0
	ac = Fn4245(m, 16873848, l2, q, 1)
	a = m.M
	if ac == q {
		f = q
		goto a
	}
m:
	if l2 < 1 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn507(m, ad)
	a = m.M
	if b == 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	Fn4147(m, 16960771, 714)
	a = m.M
f:
	F = -1
q:
	d = F
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	if d != -1 {
		goto r
	}
o:
	t = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if I == t {
		J = t
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = am
s:
	if J != 0 {
		f = t
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if K == 0 {
		goto c
	}
	v = -1
	n = K
i:
	N = n + v
	if N < 0 {
		goto t
	}
	e = N
	O = n
u:
	if e < O {
		goto v
	}
t:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aq, 16929426)
	a = m.M
	return ap
a:
	return f
v:
	o = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	g = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if g == o {
		f = o
		goto a
	}
	P = e + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P < h {
		goto w
	}
	i = h
x:
	if e < h {
		goto y
	}
	p = h
z:
	if i == p {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if at < 1 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, au, 16811542)
	a = m.M
B:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		f = o
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		f = o
		goto a
	}
	Fn2144(m, g)
	a = m.M
	return 0
C:
	if -1 < d {
		e = d
		O = u
		goto u
	}
	v = d
	n = u
	goto i
c:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, ao, 16784521)
	a = m.M
	return an
r:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u != 0 {
		goto C
	}
	goto c
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if L == 0 {
		goto c
	}
	v = -1
	n = L
	goto i
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&1 == 0 {
		ag = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ag, 16951298)
		a = m.M
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(k)) {
		ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
		d = ah * (1 - k&3)
		goto g
	}
	y = 3
	z = int32(uint32(k) >> (uint(y) % 32))
	A = k & y
	B = z<<2 + b
	ai = *(*int32)(unsafe.Add(a, uint32(B+8)))
	r = ai
	s = B + 4
	C = z + -1
D:
	if 3 < uint32(r) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	l = aj | r<<30
	D = C + -1
	if 0 < D {
		r = l
		s = s + -4
		C = D
		goto D
	}
	if l < 0 {
		goto E
	}
	d = l * (1 - A)
	goto g
e:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ak, 16803312)
	a = m.M
	goto f
E:
	if uint32(A) < 2 {
		goto e
	}
	E = -2147483648
	if l == E {
		F = E
		goto q
	}
	goto e
d:
	f = g
	goto a
w:
	i = P
	goto x
y:
	p = e
	goto z
A:
	Q = i - p
	if Q < 1 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = *(*int32)(unsafe.Add(a, uint32(av+4)))
	R = w * (h - i)
	if R == 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, S+w*p, S+w*i, R)
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = aw - Q
	ax = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ax < 1 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, az, 16811542)
	a = m.M
	j = -1
b:
	if j == -1 {
		goto B
	}
	goto d
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aA < c {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c+16 <= aB {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aC != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
		j = 0
		goto b
	}
k:
	if c == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, aD)
		a = m.M
		T = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = T
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		j = T
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = 4
	V = *(*int32)(unsafe.Add(a, uint32(aE+U)))
	W = 7
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if W < aF {
		goto G
	}
	X = 3
H:
	x = c>>(uint(U)%32) + c + X
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(V)*base.I64_extend_i32_u(x))>>32)) != 0 {
		goto l
	}
	Y = x * V
	if Y < 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Z = Fn2364(m, aG, Y)
	a = m.M
	if Z != 0 {
		goto I
	}
l:
	aH = Fn4137(m)
	a = m.M
	j = -1
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = x
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = Z
	j = 0
	goto b
G:
	X = W
	goto H
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, am, c, z, an, ao, ap, i, A, f, B, o, C, D, aq, ar int32
	var E, F, b, G, as, p, q, H, at, r, I, au, av, aw, ax, j int32
	var ay, l, J, K, g, h, az, aA, L, aB, aC, aD, aE, aF, aG, N int32
	var O, s, P, Q, R, t, u, aH, aI, S, T, k, U, V, aJ, aK int32
	var aL, W, X, v, aM, aN, Y, w, aO, Z, aa, ab, ac, aP, aQ, ad int32
	var aR, aS, x, ae, af, n, aT, ag, ah, ai, aj, ak, aU, al, aV, d int32
	var y int64
	_ = ao
	e = 0
	am = m.G0
	c = am - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 20198044 {
		goto c
	}
	an = Fn2627(m, z, 20198044)
	a = m.M
	if an != 0 {
		goto c
	}
	ao = Fn4136(m)
	a = m.M
	i = 0
e:
	A = 16
	f = *(*int32)(unsafe.Add(a, uint32(i+A)))
	B = 0
	o = *(*int32)(unsafe.Add(a, uint32(f+84)))
	C = *(*int32)(unsafe.Add(a, uint32(f+A)))
	if o&4 == B {
		F = C
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+444)))
	aq = *(*int32)(unsafe.Add(a, uint32(D+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(D+12)))
	E = aq + ar
	F = C + E<<2 + (E+3)&-4 + 4
f:
	b = Fn4221(m, F, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != B))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
g:
	Fn2197(m, b)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if as&4 == 0 {
		goto d
	}
	Fn1893(m, b, f)
	a = m.M
d:
	if b == 0 {
		d = e
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = y
	*(*int64)(unsafe.Add(a, uint32(b+16))) = y
	p = b + 8
	*(*int64)(unsafe.Add(a, uint32(p))) = y
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	at = m.G0
	r = at - 16
	m.G0 = r
	I = 4
	au = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if av&I != 0 {
		goto i
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ax, 16924280)
	a = m.M
	k = aw
b:
	m.G0 = r + 16
	if k != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		d = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
a:
	m.G0 = c + 32
	return d
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = ap
	goto e
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aL = Fn2158(m, aJ, aK, p)
	a = m.M
	if -1 < aL {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		d = e
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ay = Fn4245(m, 16865473, j, 1, 2)
	a = m.M
	if ay == 0 {
		k = 0
		goto b
	}
	l = 1
	if j < l {
		k = l
		goto b
	}
	J = j & 3
	if uint32(j) < 4 {
		P = 0
		Q = c
		goto l
	}
	K = 0
	g = l1 + 28
	h = c
m:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	L = 4
	aB = *(*int32)(unsafe.Add(a, uint32(h+L)))
	aC = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	N = 16
	O = h + N
	s = K + L
	if j&2147483644 != s {
		K = s
		g = g + N
		h = O
		goto m
	}
	if J == 0 {
		k = l
		goto b
	}
	P = s
	Q = O
l:
	R = J
	t = P<<2 + l1 + 16
	u = Q
n:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	S = 4
	T = R + -1
	if T != 0 {
		R = T
		t = t + S
		u = u + S
		goto n
	}
	k = l
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v == 0 {
		goto o
	}
	if v != 0 {
		goto p
	}
	Y = 0
q:
	if Y != 0 {
		goto r
	}
o:
	w = 0
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aO, 16943583)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		d = w
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		d = w
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = w
	goto a
r:
	ab = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	if ac == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = Fn851(m, aP, ab, c+28, 1, l2)
	a = m.M
	x = aQ
t:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = x
	if x != 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		d = e
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
p:
	aM = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+64)))
	Y = base.B2i32(aN != 0)
	goto q
s:
	ad = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Fn851(m, aR, ab, ad, ad, l2)
	a = m.M
	x = aS
	goto t
u:
	n = b + -8
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if aT == 0 {
		goto v
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d = b
	goto a
v:
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	ak = b + -4
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | aU&3
	al = ag + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	goto w
}
func Fn5537(m *base.Module, l0 int32) int32 {
	a := m.M
	var aZ, t, T, a0, a1, a2, c, H, I, u, a3, v, U, a4, a5, V int32
	var a6, a7, W, a8, a9, ba, bb, h, J, K, bc, w, X, bd, be, Y int32
	var bf, bg, Z, bh, bi, bj, bk, i, L, N, bl, x, aa, bm, bn, ab int32
	var bo, bp, ac, bq, br, bs, bt, j, bu, y, z, bv, bw, ad, d, ae int32
	var af, ag, ah, ai, O, aj, bx, ak, by, A, bz, B, al, bA, bB, am int32
	var bC, bD, an, bE, bF, bG, bH, k, ao, l, bI, ap, aq, n, bJ, ar int32
	var as, o, bK, at, au, p, bL, av, aw, q, bM, ax, ay, C, r, bN int32
	var az, aA, bO, aB, bP, s, bQ, D, E, bR, bS, aC, e, aD, P, aE int32
	var aF, aG, F, bT, bU, Q, aH, aI, aJ, aK, aL, aM, R, aN, bV, aO int32
	var bW, f, aP, aQ, aR, aS, bX, g, bY, bZ, b0, b1, aT, aU, aV, b2 int32
	var b3, G, aW, b4, b5, b6, aX, S, aY, b int32
	_, _, _, _, _ = a1, ba, bj, bs, bG
	aZ = m.G0
	t = aZ - 16
	m.G0 = t
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if T == 20198044 {
		goto l
	}
	a0 = Fn2627(m, T, 20198044)
	a = m.M
	if a0 != 0 {
		goto l
	}
	a1 = Fn4136(m)
	a = m.M
	c = 0
s:
	H = 0
	I = Fn2642(m, H, 20436792, H, l0, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = I
	u = -1
	a3 = m.G0
	v = a3 - 16
	m.G0 = v
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if U == 20198044 {
		goto m
	}
	a4 = Fn2627(m, U, 20198044)
	a = m.M
	if a4 != 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a5, 16923486)
	a = m.M
	h = -1
b:
	m.G0 = v + 16
	if h < 0 {
		b = u
		goto a
	}
	J = 0
	K = Fn2642(m, J, 20436888, J, l0, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	bc = m.G0
	w = bc - 16
	m.G0 = w
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if X == 20198044 {
		goto n
	}
	bd = Fn2627(m, X, 20198044)
	a = m.M
	if bd != 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, be, 16923486)
	a = m.M
	i = -1
c:
	m.G0 = w + 16
	if i < 0 {
		b = u
		goto a
	}
	L = 0
	N = Fn2642(m, L, 20436968, L, l0, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+16))) = N
	bl = m.G0
	x = bl - 16
	m.G0 = x
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aa == 20198044 {
		goto o
	}
	bm = Fn2627(m, aa, 20198044)
	a = m.M
	if bm != 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bn, 16923486)
	a = m.M
	j = -1
d:
	m.G0 = x + 16
	if j < 0 {
		b = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 131072
	bu = 0
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	if z == bu {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))) = bw + -1
	Fn2197(m, z)
	a = m.M
	d = z
u:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	O = d + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = O
	aj = d + -4
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | bx&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ae
	ak = af + 3824
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = by + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = O
	A = d
v:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = A
	bz = m.G0
	B = bz - 16
	m.G0 = B
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al == 20198044 {
		goto p
	}
	bA = Fn2627(m, al, 20198044)
	a = m.M
	if bA != 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bB, 16923486)
	a = m.M
	k = -1
e:
	m.G0 = B + 16
	if k < 0 {
		b = u
		goto a
	}
	ao = 0
	l = Fn1648(m, ao)
	a = m.M
	bI = Fn4654(m, l0, 16986977, l)
	a = m.M
	if l == ao {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	if bI == -1 {
		b = -1
		goto a
	}
	n = Fn1648(m, 1)
	a = m.M
	bJ = Fn4654(m, l0, 16986624, n)
	a = m.M
	if n == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	if bJ == -1 {
		b = -1
		goto a
	}
	o = Fn1648(m, 2)
	a = m.M
	bK = Fn4654(m, l0, 16993311, o)
	a = m.M
	if o == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	if bK == -1 {
		b = -1
		goto a
	}
	p = Fn1648(m, 3)
	a = m.M
	bL = Fn4654(m, l0, 16990606, p)
	a = m.M
	if p == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto i
	}
	Fn2144(m, p)
	a = m.M
i:
	if bL == -1 {
		b = -1
		goto a
	}
	q = Fn1648(m, 4)
	a = m.M
	bM = Fn4654(m, l0, 16978251, q)
	a = m.M
	if q == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto j
	}
	Fn2144(m, q)
	a = m.M
j:
	if bM == -1 {
		b = -1
		goto a
	}
	C = -1
	r = Fn1648(m, 5)
	a = m.M
	bN = Fn4654(m, l0, 16986284, r)
	a = m.M
	if r == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto k
	}
	Fn2144(m, r)
	a = m.M
k:
	if bN == -1 {
		b = C
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	aB = 1
	bP = m.G0
	s = bP - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	bQ = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	if E == bQ {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85]))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86]))) = bS + -1
	Fn2197(m, E)
	a = m.M
	e = E
x:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	aD = aB
	P = e + 16
	aE = 0
y:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aF + 4
	aG = 1
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE&aG != 0 {
		Q = aG
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+85))))
	Q = int32(uint32(bU&64) >> 6)
z:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
A:
	*(*int32)(unsafe.Add(a, uint32(P))) = F
	aI = aD + -1
	if aI != 0 {
		aD = aI
		P = P + 4
		aE = Q
		goto y
	}
	if Q == 0 {
		f = e
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	R = e + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = R
	aN = e + -4
	bV = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bV&3
	aO = aJ + 3824
	bW = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bW + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = R
	f = e
q:
	m.G0 = s + 16
	if f == 0 {
		b = C
		goto a
	}
	aP = 0
	aQ = Fn2642(m, aP, 20436988, aP, l0, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		g = aQ
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	Fn2144(m, f)
	a = m.M
C:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bX
B:
	if g == 0 {
		b = C
		goto a
	}
	bY = Fn2608(m, g)
	a = m.M
	if bY != 0 {
		goto r
	}
	bZ = Fn2678(m, g)
	a = m.M
	if 0 <= bZ {
		goto r
	}
	aT = -1
D:
	if aT != 0 {
		b = C
		goto a
	}
	aU = 16913635
	aV = Fn12685(m, aU)
	a = m.M
	if -1 < aV {
		goto E
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b3, 16900328)
	a = m.M
	S = b2
F:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = S
	if S != 0 {
		goto G
	}
	aY = -1
H:
	b = aY
a:
	m.G0 = t + 16
	return b
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = a2
	goto s
m:
	if I != 0 {
		goto I
	}
	V = -1
	a6 = Fn4117(m)
	a = m.M
	if a6 != 0 {
		h = V
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, a7, 16986391)
	a = m.M
	h = V
	goto b
I:
	W = Fn2105(m, l0)
	a = m.M
	if W == 0 {
		a8 = *(*int32)(unsafe.Add(a, _consts[4]))
		a9 = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(v))) = a9
		ba = Fn4103(m, a8, 16964383, v)
		a = m.M
		h = -1
		goto b
	}
	bb = Fn1870(m, W, 16798836, I)
	a = m.M
	h = bb
	goto b
n:
	if K != 0 {
		goto J
	}
	Y = -1
	bf = Fn4117(m)
	a = m.M
	if bf != 0 {
		i = Y
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bg, 16986391)
	a = m.M
	i = Y
	goto c
J:
	Z = Fn2105(m, l0)
	a = m.M
	if Z == 0 {
		bh = *(*int32)(unsafe.Add(a, _consts[4]))
		bi = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(w))) = bi
		bj = Fn4103(m, bh, 16964383, w)
		a = m.M
		i = -1
		goto c
	}
	bk = Fn1870(m, Z, 16872092, K)
	a = m.M
	i = bk
	goto c
o:
	if N != 0 {
		goto K
	}
	ab = -1
	bo = Fn4117(m)
	a = m.M
	if bo != 0 {
		j = ab
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bp, 16986391)
	a = m.M
	j = ab
	goto d
K:
	ac = Fn2105(m, l0)
	a = m.M
	if ac == 0 {
		bq = *(*int32)(unsafe.Add(a, _consts[4]))
		br = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = br
		bs = Fn4103(m, bq, 16964383, x)
		a = m.M
		j = -1
		goto d
	}
	bt = Fn1870(m, ac, 16865561, N)
	a = m.M
	j = bt
	goto d
t:
	ad = Fn4220(m, 20190240)
	a = m.M
	if ad != 0 {
		d = ad
		goto u
	}
	Fn1777(m, 20193444)
	a = m.M
	A = 0
	goto v
p:
	if A != 0 {
		goto L
	}
	am = -1
	bC = Fn4117(m)
	a = m.M
	if bC != 0 {
		k = am
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bD, 16986391)
	a = m.M
	k = am
	goto e
L:
	an = Fn2105(m, l0)
	a = m.M
	if an == 0 {
		bE = *(*int32)(unsafe.Add(a, _consts[4]))
		bF = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(B))) = bF
		bG = Fn4103(m, bE, 16964383, B)
		a = m.M
		k = -1
		goto e
	}
	bH = Fn1870(m, an, 16808463, A)
	a = m.M
	k = bH
	goto e
M:
	f = 0
	goto q
w:
	aC = Fn4222(m, 20216096, aB)
	a = m.M
	if aC != 0 {
		e = aC
		goto x
	}
	goto M
r:
	b0 = Fn2619(m, g)
	a = m.M
	b1 = Fn4654(m, l0, b0, g)
	a = m.M
	aT = b1
	goto D
E:
	G = 0
	aW = Fn3050(m, aU, aV, 1, G, G)
	a = m.M
	if aW == G {
		aX = G
		goto N
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	b6 = Fn3053(m, b5, aW, b4)
	a = m.M
	aX = b6
N:
	S = aX
	goto F
G:
	aY = 0
	goto H
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, Q, u, l, R, n, h, S, v, T, w, U, V, W, x int32
	var X, Y, c, Z, i, y, aa, z, ab, A, ac, b, B, ad, ae, af int32
	var C, o, ag, p, j, ah, D, ai, E, aj, ak, al, F, am, an, d int32
	var ao, G, H, ap, q, I, J, f, K, L, k, aq, N, r, s, ar int32
	var O, t, as, at, g int32
	_ = at
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	u = l1 + 92
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q-l < l2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = l + l2
	R = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	i = R + l
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l2 == 1 {
		b = y
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	z = aa<<8 | y
	if l2 == 2 {
		b = z
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	A = ab<<16 | z
	if l2 == 3 {
		b = A
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	b = ac<<24 | A
d:
	B = -1
	if B < b {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, ad, 16790880)
	a = m.M
	g = B
c:
	m.G0 = e + 16
	return g
h:
	n = e + 12
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if h <= l2^2147483647 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, S, 17032977)
	a = m.M
	c = -1
a:
	if !(0 <= c) {
		g = -1
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = Z
	goto i
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if v < 0 {
		goto f
	}
	if v <= h {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, T, 16921336)
	a = m.M
	c = -1
	goto a
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if V != 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, W, 16950429)
	a = m.M
	c = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	w = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = w
	if w-h < l2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = h + l2
	U = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(n))) = U + h
	c = l2
	goto a
m:
	x = Fn5693(m, l0, l1, l2)
	a = m.M
	if !(0 <= x) {
		c = -1
		goto a
	}
	if !(uint32(l2) <= uint32(x)) {
		X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, X, 16950429)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	Y = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	c = l2
	goto a
j:
	if b != 0 {
		goto n
	}
	ae = Fn1648(m, 0)
	a = m.M
	q = ae
o:
	I = -1
	if q == 0 {
		g = I
		goto c
	}
	J = 8
	f = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = *(*int32)(unsafe.Add(a, uint32(f+12)))
	L = f + J
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if k != aq {
		O = K
		t = k
		goto p
	}
	N = int32(uint32(k)>>3) + 6
	if uint32(k^2147483647) < uint32(N) {
		goto e
	}
	r = N + k
	if 536870911 < uint32(r) {
		goto e
	}
	s = Fn2364(m, K, r<<2)
	a = m.M
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = r
	*(*int32)(unsafe.Add(a, uint32(f+12))) = s
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	O = s
	t = ar
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(O+t<<2))) = q
	g = 0
	goto c
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	C = l1 + 92
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if af-o < b {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = o + b
	ag = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	G = ag + o
r:
	H = 1
	ap = Fn1661(m, G, b, H, H)
	a = m.M
	q = ap
	goto o
q:
	p = e + 8
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if j <= b^2147483647 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, ah, 17032977)
	a = m.M
	d = -1
b:
	if !(0 <= d) {
		g = -1
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = ao
	goto r
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if D < 0 {
		goto g
	}
	if D <= j {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, ai, 16921336)
	a = m.M
	d = -1
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ak != 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, al, 16950429)
	a = m.M
	d = -1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = E
	if E-j < b {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = j + b
	aj = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + j
	d = b
	goto b
u:
	F = Fn5693(m, l0, l1, b)
	a = m.M
	if !(0 <= F) {
		d = -1
		goto b
	}
	if !(uint32(b) <= uint32(F)) {
		am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, am, 16950429)
		a = m.M
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b
	an = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	d = b
	goto b
e:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = Fn1132(m, as)
	a = m.M
	g = I
	goto c
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, d, l, n, B, C, aj, ak, al, D, E, b, o, p, am, e int32
	var q, an, ao, ap, F, G, f, aq, H, I, ar, J, as, K, L, at int32
	var N, O, P, au, g, Q, R, S, h, i, r, s, T, U, t, V int32
	var W, av, u, aw, v, w, ax, ay, az, j, x, y, aA, aB, aC, X int32
	var Y, aD, z, Z, aE, aa, k, ab, ac, ad, ae, aF, A, af, ag, ah int32
	var c int32
	_ = at
	ai = m.G0
	d = ai - 16
	m.G0 = d
	if l1 != 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	n = 1
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		c = n
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		c = n
		goto a
	}
	Fn2144(m, l)
	a = m.M
	c = n
a:
	m.G0 = d + 16
	return c
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&8 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	D = Fn3082(m, l1+16, al, 16918738)
	a = m.M
	if D != 0 {
		b = D
		goto c
	}
	c = 0
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = d + 12
	am = m.G0
	e = am - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if q == 20193232 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if an&536870912 != 0 {
		goto d
	}
	ao = Fn2627(m, q, 20193232)
	a = m.M
	if ao != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	r = -1
g:
	m.G0 = e + 16
	if -1 < r {
		goto o
	}
	s = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		c = s
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U == 0 {
		ah = s
		goto h
	}
	c = s
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		b = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto c
h:
	Fn2144(m, b)
	a = m.M
	c = ah
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		u = t
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		u = t
		goto i
	}
	Fn2144(m, b)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = av
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	c = 131072
	goto a
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ap != 20225472 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if F != -1 {
		P = F
		goto j
	}
q:
	G = Fn2165(m, b)
	a = m.M
	if G != -1 {
		P = G
		goto j
	}
	f = Fn4125(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if aq == H {
		goto r
	}
	Fn4105(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	r = -1
	goto g
j:
	au = Fn1781(m, o, b, P, e+12)
	a = m.M
	if au != -3 {
		goto s
	}
	h = 0
	i = -1
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	r = i
	goto g
r:
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if I != 20193232 {
		goto t
	}
	K = 17036955
	L = H
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	at = Fn4103(m, L, K, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
	goto e
t:
	ar = Fn2627(m, I, 20193232)
	a = m.M
	if ar != 0 {
		goto v
	}
	J = 17036996
w:
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	K = J
	L = as
	goto u
v:
	J = 17036955
	goto w
s:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		Q = 0
		h = Q
		i = Q
		goto f
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		h = g
		i = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	h = g
	i = R
	goto f
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = Fn862(m, aw, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	if v == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ax < 100 {
		j = v
		x = w
		goto y
	}
	Fn1819(m, w)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = az
	x = ay
y:
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aA&32 != 0 {
		goto z
	}
	if y == 20193232 {
		goto A
	}
	aB = Fn2627(m, y, 20193232)
	a = m.M
	if aB == 0 {
		goto B
	}
A:
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aC, 16792923)
	a = m.M
	z = -1
k:
	if z != -1 {
		goto b
	}
	Z = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aE + 88
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	if k == Z {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF
	c = 131072
	goto a
x:
	A = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		c = A
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		c = A
		goto a
	}
	ah = A
	goto h
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 1
C:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
D:
	aD = Fn1792(m, x, b, j)
	a = m.M
	z = aD
	goto k
B:
	Fn4147(m, 16960634, 2799)
	a = m.M
	z = -1
	goto k
}
func Fn5894(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, r, a5, e, a6, G, A, a7, b, l, H, a8, X, Y, a9, ba int32
	var bb, bc, Z, aa, I, bd, ab, ac, be, bf, bg, bh, B, ad, ae, bi int32
	var bj, bk, n, J, bl, af, ag, bm, bn, ah, bo, bp, bq, c, ai, br int32
	var bs, C, bt, D, aj, bu, bv, ak, bw, bx, al, by, bz, bA, bB, s int32
	var K, g, t, am, an, L, u, N, ao, ap, o, aq, ar, as, at, au int32
	var h, O, i, v, av, aw, P, w, Q, ax, ay, p, az, aA, aB, aC int32
	var aD, j, x, bC, aE, aF, R, bD, aG, aH, aI, bE, E, F, bF, bG int32
	var aJ, f, aK, aL, aM, aN, aO, S, aP, bH, aQ, bI, T, U, k, y int32
	var aR, aS, V, z, W, aT, aU, q, aV, aW, aX, aY, aZ, d, a0, a1 int32
	var a2, a3 int32
	_, _, _, _, _, _ = bb, bh, bk, bl, bp, bA
	a4 = *(*int32)(unsafe.Add(a, _consts[87]))
	if a4 != 0 {
		goto w
	}
	r = 16987679
	a5 = m.G0
	e = a5 - 48
	m.G0 = e
	a6 = Fn12685(m, r)
	a = m.M
	G = a6 + 1
	A = Fn2362(m, G)
	a = m.M
	if A != 0 {
		goto x
	}
	a7 = Fn4137(m)
	a = m.M
	J = a7
y:
	m.G0 = e + 48
	if J == 0 {
		goto z
	}
	bl = 0
	af = *(*int32)(unsafe.Add(a, _consts[87]))
	if af != 0 {
		goto A
	}
	ag = J
B:
	*(*int32)(unsafe.Add(a, _consts[87])) = ag
z:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[87]))
	if bn == bm {
		goto a
	}
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah == 20198044 {
		goto k
	}
	bo = Fn2627(m, ah, 20198044)
	a = m.M
	if bo != 0 {
		goto k
	}
	bp = Fn4136(m)
	a = m.M
	c = 0
C:
	ai = 0
	br = *(*int32)(unsafe.Add(a, _consts[87]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+16)))
	C = Fn2642(m, ai, 20444548, ai, l0, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto a
	}
	bt = m.G0
	D = bt - 16
	m.G0 = D
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aj == 20198044 {
		goto l
	}
	bu = Fn2627(m, aj, 20198044)
	a = m.M
	if bu != 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bv, 16923486)
	a = m.M
	s = -1
f:
	m.G0 = D + 16
	if s < 0 {
		goto a
	}
	K = 0
	g = Fn3052(m, 16898982)
	a = m.M
	if g == K {
		h = K
		goto b
	}
	t = Fn3052(m, 16925469)
	a = m.M
	if t != 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		h = K
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	L = 0
	if an == L {
		au = L
		goto m
	}
	h = L
b:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	if h == 0 {
		goto a
	}
	O = 0
	i = Fn3052(m, 16876253)
	a = m.M
	if i == O {
		j = O
		goto c
	}
	v = Fn3052(m, 16889973)
	a = m.M
	if v != 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		j = O
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	P = 0
	if aw == P {
		aD = P
		goto n
	}
	j = P
c:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	if j == 0 {
		goto a
	}
	x = Fn3052(m, 16877972)
	a = m.M
	if x != 0 {
		goto F
	}
	R = 0
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = R
	if R == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bD != 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < aG {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = aG + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 20198636
	aH = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < aH {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = aH + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 20198636
	aI = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < aI {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = aI + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 20198636
H:
	bE = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	if F == bE {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23]))) = bG + -1
	Fn2197(m, F)
	a = m.M
	f = F
M:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+3836)))
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = f + -8
	*(*int32)(unsafe.Add(a, uint32(aO))) = S
	aP = f + -4
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO | bH&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aK
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aK
	aQ = aL + 3824
	bI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bI + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = S
	T = f
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = T
	if T == 0 {
		goto a
	}
	U = 0
	k = Fn3052(m, 16906045)
	a = m.M
	if k == U {
		d = U
		goto d
	}
	y = Fn3052(m, 16782980)
	a = m.M
	if y != 0 {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		d = U
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	V = 0
	if aS == V {
		aZ = V
		goto o
	}
	d = V
d:
	if d != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
a:
	a3 = -1
Q:
	return a3
x:
	if G == 0 {
		goto R
	}
	base.MemoryCopy(m, A, r, G)
R:
	b = 0
	l = A
S:
	if l == 0 {
		goto T
	}
	H = Fn12677(m, l, 46)
	a = m.M
	if H != 0 {
		goto U
	}
	X = 0
V:
	if b != 0 {
		goto W
	}
	Y = Fn4395(m, l)
	a = m.M
	if Y != 0 {
		I = Y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[68]))
	bb = Fn4103(m, ba, 17051649, e+32)
	a = m.M
	n = a9
e:
	Fn2365(m, A)
	a = m.M
	J = n
	goto y
T:
	if b == 0 {
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bd != 20155396 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ab == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ac == 0 {
		goto g
	}
	be = Fn12679(m, ac, r)
	a = m.M
	if be == 0 {
		B = ab
		goto Y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[13]))
	bh = Fn4103(m, bg, 16946389, e+16)
	a = m.M
	B = bf
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		n = B
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		n = B
		goto e
	}
	Fn2144(m, b)
	a = m.M
	n = B
	goto e
Z:
	n = 0
	goto e
U:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a8)
	X = H + 1
	goto V
p:
	if I != 0 {
		b = I
		l = X
		goto S
	}
	goto Z
W:
	bc = Fn2166(m, b, l)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	I = bc
	goto p
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[13]))
	bk = Fn4103(m, bj, 16946389, e)
	a = m.M
	n = bi
	goto e
A:
	ag = af
	goto B
k:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = bq
	goto C
l:
	if C != 0 {
		goto aa
	}
	ak = -1
	bw = Fn4117(m)
	a = m.M
	if bw != 0 {
		s = ak
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bx, 16986391)
	a = m.M
	s = ak
	goto f
aa:
	al = Fn2105(m, l0)
	a = m.M
	if al == 0 {
		by = *(*int32)(unsafe.Add(a, _consts[4]))
		bz = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(D))) = bz
		bA = Fn4103(m, by, 16964383, D)
		a = m.M
		s = -1
		goto f
	}
	bB = Fn1870(m, al, 16876463, C)
	a = m.M
	s = bB
	goto f
m:
	Fn2144(m, g)
	a = m.M
	h = au
	goto b
D:
	u = Fn4396(m, g)
	a = m.M
	if u != 0 {
		goto ab
	}
	o = 0
h:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto r
	}
	Fn2144(m, t)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		h = o
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		h = o
		goto b
	}
	au = o
	goto m
ab:
	N = Fn2167(m, u, t)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		o = N
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		o = N
		goto h
	}
	Fn2144(m, u)
	a = m.M
	o = N
	goto h
n:
	Fn2144(m, i)
	a = m.M
	j = aD
	goto c
E:
	w = Fn4396(m, i)
	a = m.M
	if w != 0 {
		goto ac
	}
	p = 0
i:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto s
	}
	Fn2144(m, v)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		j = p
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		j = p
		goto c
	}
	aD = p
	goto n
ac:
	Q = Fn2167(m, w, v)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		p = Q
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		p = Q
		goto i
	}
	Fn2144(m, w)
	a = m.M
	p = Q
	goto i
F:
	bC = Fn4396(m, x)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto t
	}
	Fn2144(m, x)
	a = m.M
t:
	R = bC
	goto G
L:
	aJ = Fn4220(m, 20190240)
	a = m.M
	if aJ != 0 {
		f = aJ
		goto M
	}
	Fn1777(m, 20193444)
	a = m.M
	T = 0
	goto N
P:
	a0 = Fn849(m, d)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto u
	}
	Fn2144(m, d)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a0
	if a0 != 0 {
		a3 = 0
		goto Q
	}
	goto a
o:
	Fn2144(m, k)
	a = m.M
	d = aZ
	goto d
O:
	z = Fn4396(m, k)
	a = m.M
	if z != 0 {
		goto ad
	}
	q = 0
j:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto v
	}
	Fn2144(m, y)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		d = q
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		d = q
		goto d
	}
	aZ = q
	goto o
ad:
	W = Fn2167(m, z, y)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		q = W
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		q = W
		goto j
	}
	Fn2144(m, z)
	a = m.M
	q = W
	goto j
}
func Fn6146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, H, I, J, K, L, p, N, q, O, P, r, Q, R, S int32
	var T, U, l, c, n, s, V, t, u, v, W, X, Y, j, Z, w int32
	var x, g, e, aa, y, d, o, z, ab, A, B, C, ac, ad, ae, k int32
	var af, D, E, h, f, ag, F, i int32
	_, _, _, _, _, _, _, _, _, _ = V, X, Y, Z, aa, ab, ad, ae, af, ag
	G = m.G0
	b = G - 48
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&16 == 0 {
		goto f
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, K, 16904423)
	a = m.M
	i = J
a:
	m.G0 = b + 48
	return i
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(L+80)))
	if p != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, P, 16951514)
		a = m.M
		i = O
		goto a
	}
	r = 0
	Q = Fn516(m, l1, b+4, r)
	a = m.M
	if Q == -1 {
		i = r
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R < 2 {
		goto i
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, T, 16887575)
	a = m.M
	Fn515(m, b+4)
	a = m.M
	i = S
	goto a
g:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(N != 0)
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U < 2049 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, l)
	a = m.M
	c = l0 + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto k
	}
	s = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if n != 0 {
		V = Fn4595(m, c, -1, 1)
		a = m.M
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if W != 1 {
		goto m
	}
	X = Fn8207(m, t, v, u)
	a = m.M
n:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(j == 1)
	if j == 1 {
		goto o
	}
	w = j
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	if j == 1 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x&1 == 0 {
		goto d
	}
	g = x
q:
	if g&2 == 0 {
		goto r
	}
	Fn4674(m, c, 1904, c)
	a = m.M
c:
	if l != 0 {
		goto s
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn515(m, b+4)
	a = m.M
	i = 20198636
	goto a
j:
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto t
	}
	z = 1
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if o != 0 {
		ab = Fn4595(m, d, -1, 1)
		a = m.M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ac != 1 {
		goto v
	}
	ad = Fn8207(m, A, C, B)
	a = m.M
w:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	af = base.B2i32(k == 1)
	if k == 1 {
		goto x
	}
	D = k
y:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	if k == 1 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E&1 == 0 {
		goto e
	}
	h = E
z:
	if h&2 == 0 {
		goto A
	}
	Fn4674(m, d, 1904, d)
	a = m.M
B:
	goto b
k:
	s = n
	goto l
m:
	Y = Fn8194(m, t, v, u)
	a = m.M
	goto n
o:
	w = 0
	goto p
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto d
r:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = base.B2i32(e == g&255)
	if e == g&255 {
		goto D
	}
	y = e
E:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	if e == g&255 {
		goto c
	}
	if e&1 != 0 {
		g = e
		goto q
	}
	goto C
D:
	y = 0
	goto E
s:
	Fn4781(m, l)
	a = m.M
	goto b
t:
	z = o
	goto u
v:
	ae = Fn8194(m, A, C, B)
	a = m.M
	goto w
x:
	D = 0
	goto y
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto e
A:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ag = base.B2i32(f == h&255)
	if f == h&255 {
		goto G
	}
	F = f
H:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	if f == h&255 {
		goto B
	}
	if f&1 != 0 {
		h = f
		goto z
	}
	goto F
G:
	F = 0
	goto H
}
func Fn6329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, W, j, r, X, t, Y, Z, aa, ab, ac, u, v, w, b, ad int32
	var g, x, ae, d, af, s, y, ag, ah, ai, aj, ak, al, z, A, B int32
	var C, am, an, k, l, D, E, e, F, n, G, H, I, J, c, ao int32
	var o, K, L, h, ap, p, N, O, P, Q, i, R, S, T, U, V int32
	var f int32
	_ = ak
	q = l0 + 24
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if W == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if r != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+52)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(j+20)))
	Z = Fn6333(m, X, t, q, t+12, Y)
	a = m.M
	u = Z
j:
	v = 0
	if u < v {
		f = v
		goto a
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if w == 0 {
		goto k
	}
	b = Fn862(m, w, l1)
	a = m.M
	if b != 0 {
		goto l
	}
	return 0
a:
	return f
i:
	aa = *(*int32)(unsafe.Add(a, uint32(j+52)))
	ab = *(*int32)(unsafe.Add(a, uint32(j+24)))
	ac = Fn6333(m, aa, r, q, r+16, ab)
	a = m.M
	u = ac
	goto j
e:
	Fn2144(m, U)
	a = m.M
	f = V
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R <= 1073741823 {
		goto m
	}
	return 0
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ao == 0 {
		f = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if o == 0 {
		f = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
o:
	h = Fn2574(m, o, c)
	a = m.M
	if h == 0 {
		i = c
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = Fn862(m, ap, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	if p == 0 {
		i = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		f = c
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q == 0 {
		U = p
		V = c
		goto e
	}
	f = c
	goto a
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < J {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + 1
p:
	c = l1
	goto b
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+76))))
	if ad == 0 {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 20198636 {
		c = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	ae = m.G0
	d = ae - 16
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, uint32(g+4)))
	s = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if af != s {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if y == s {
		goto g
	}
	ag = Fn2627(m, y, s)
	a = m.M
	if ag != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = Fn4103(m, aj, 17051574, d)
	a = m.M
	e = -1
c:
	m.G0 = d + 16
	if e < 0 {
		i = b
		goto d
	}
	F = l0 + 20
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
r:
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	if n == 0 {
		c = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		c = b
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		c = b
		goto b
	}
	Fn2144(m, n)
	a = m.M
	c = b
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(x+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	k = 0
	l = Fn873(m, an, d+8, -2147483646, k)
	a = m.M
	if l != 0 {
		goto s
	}
	e = -1
	goto c
g:
	al = Fn6308(m, g, 1)
	a = m.M
	if !(0 <= al) {
		e = -1
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(g+20)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	am = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(am+C<<2))) = b
	e = 0
	goto c
s:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		e = k
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		e = k
		goto c
	}
	Fn2144(m, l)
	a = m.M
	e = k
	goto c
m:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	T = 0
	if S != 0 {
		f = T
		goto a
	}
	U = i
	V = T
	goto e
}
func Fn6351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a1, f, a2, y, l, Y, z, Z, e, a3, A, a4, t, a5, aa, ab int32
	var a6, a7, a8, a9, ba, B, bb, ac, n, C, ad, bc, b, j, bd, be int32
	var bf, D, bg, bh, bi, E, ae, bj, bk, bl, F, bm, bn, bo, G, H int32
	var af, I, bp, ag, bq, J, ah, ai, aj, ak, al, K, o, am, L, an int32
	var ao, ap, aq, ar, N, p, as, O, at, au, av, aw, ax, P, q, ay int32
	var Q, az, aA, aB, aC, aD, R, r, aE, c, S, T, aF, aG, aH, aI int32
	var aJ, br, d, u, aK, bs, bt, bu, aL, bv, s, bw, aM, U, v, bx int32
	var aN, by, aO, V, w, bz, aP, x, bA, aQ, g, aR, W, X, aS, bB int32
	var bC, h, aT, k, aU, aV, aW, aX, aY, aZ, a0, i int32
	_ = a9
	a1 = m.G0
	f = a1 - 32
	m.G0 = f
	if l4 == 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	y = a2 + l3
j:
	l = 0
	Y = Fn4244(m, l2, l3, l, l4, 20458304, 1, 2, l, l, f+24)
	a = m.M
	if Y == l {
		i = l
		goto c
	}
	z = Y
	Z = y
w:
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z == 1 {
		A = 20198636
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = a3
x:
	a4 = m.G0
	t = a4 - 16
	m.G0 = t
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if a5&2 != 0 {
		goto y
	}
	ab = 16917258
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = Fn4103(m, a8, ab, t)
	a = m.M
	B = a7
A:
	m.G0 = t + 16
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bb+84)))
	if ac&268435456 == 0 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	C = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if C&32 == 0 {
		goto C
	}
	if C&64 != 0 {
		goto D
	}
	ad = 28
E:
	b = e + ad
F:
	j = int32(uint32(C)>>2) & 7
	if n < 3 {
		goto G
	}
	switch j + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	D = bf
k:
	if D != 123 {
		goto h
	}
	switch j + -1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = bi
l:
	ae = 1
	if E == 125 {
		c = ae
		goto a
	}
	switch j + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = bl
m:
	if F != 42 {
		goto h
	}
	switch j + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+8)))
	G = bo
n:
	if G == 125 {
		c = ae
		goto a
	}
h:
	switch j + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	O = b
	at = n
	au = 1
R:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	switch aw + -123 {
	case 0:
		q = av
		goto d
	default:
	case 2:
		goto S
	}
	if au == 0 {
		q = av
		goto d
	}
	ax = aw + -42
	if 50 <= uint32(ax) {
		q = 1
		goto d
	}
	P = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(ax))%64)))&P != 0 {
		c = P
		goto a
	}
	q = P
d:
	ay = at + -1
	if ay != 0 {
		O = O + 4
		at = ay
		au = q
		goto R
	}
	c = 0
a:
	S = c
o:
	if A != 20198636 {
		goto p
	}
	if S != 0 {
		goto p
	}
	T = 20198636
	aF = l0 + 20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		i = T
		goto c
	}
	aR = -1
	W = aG
	X = 0
T:
	aS = aR + 1
	bB = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if bB <= aS {
		i = T
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(W+12)))
	h = *(*int32)(unsafe.Add(a, uint32(bC+X)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
U:
	k = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
V:
	aV = Fn2162(m, k, e, 2)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto q
	}
	Fn2144(m, k)
	a = m.M
q:
	if aV <= 0 {
		goto W
	}
	i = h
c:
	m.G0 = f + 32
	return i
v:
	if l2 == 0 {
		y = l3
		goto j
	}
	if 2 <= uint32(l3+-1) {
		y = l3
		goto j
	}
	z = l2
	Z = l3
	goto w
X:
	ba = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	B = ba
	goto A
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if aa != 0 {
		goto X
	}
	ab = 16923433
	goto z
B:
	H = 1
	if ac&134217728 == 0 {
		c = H
		goto a
	}
	af = e + 16
	I = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if I < 3 {
		goto Y
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bp != 123 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if ag == 125 {
		c = H
		goto a
	}
	if ag != 42 {
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	if bq == 125 {
		c = H
		goto a
	}
i:
	J = af
	ah = 1
	ai = I
Z:
	aj = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch ak + -123 {
	case 0:
		o = aj
		goto e
	default:
	case 2:
		goto aa
	}
	if ah == 0 {
		o = aj
		goto e
	}
	al = ak + -42
	if 50 <= uint32(al&255) {
		o = 1
		goto e
	}
	K = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(al)&255)%64)))&K != 0 {
		c = K
		goto a
	}
	o = K
e:
	am = ai + -1
	if am != 0 {
		J = J + 1
		ah = o
		ai = am
		goto Z
	}
	c = 0
	goto a
C:
	bc = *(*int32)(unsafe.Add(a, uint32(e+28)))
	b = bc
	goto F
D:
	ad = 20
	goto E
G:
	if 1 <= n {
		goto h
	}
	S = 0
	goto o
I:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	D = be
	goto k
H:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = bd
	goto k
K:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	E = bh
	goto l
J:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	E = bg
	goto l
M:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	F = bk
	goto m
L:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	F = bj
	goto m
O:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	G = bn
	goto n
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	G = bm
	goto n
Y:
	if 1 <= I {
		goto i
	}
	S = 0
	goto o
aa:
	o = 1
	goto e
Q:
	Q = b
	az = n
	aA = 1
ab:
	aB = 0
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	switch aC + -123 {
	case 0:
		r = aB
		goto f
	default:
	case 2:
		goto ac
	}
	if aA == 0 {
		r = aB
		goto f
	}
	aD = aC + -42
	if 50 <= uint32(aD&65535) {
		r = 1
		goto f
	}
	R = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aD)&65535)%64)))&R != 0 {
		c = R
		goto a
	}
	r = R
f:
	aE = az + -1
	if aE != 0 {
		Q = Q + 2
		az = aE
		aA = r
		goto ab
	}
	c = 0
	goto a
P:
	L = b
	an = n
	ao = j
ad:
	ap = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch aq + -123 {
	case 0:
		p = ap
		goto g
	default:
	case 2:
		goto ae
	}
	if ao == 0 {
		p = ap
		goto g
	}
	ar = aq + -42
	if 50 <= uint32(ar&255) {
		p = 1
		goto g
	}
	N = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(ar)&255)%64)))&N != 0 {
		c = N
		goto a
	}
	p = N
g:
	as = an + -1
	if as != 0 {
		L = L + 1
		an = as
		ao = p
		goto ad
	}
	c = 0
	goto a
ae:
	p = 1
	goto g
S:
	q = 1
	goto d
ac:
	r = 1
	goto f
p:
	aH = *(*int32)(unsafe.Add(a, uint32(B+32)))
	aI = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	br = m.G0
	d = br - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if aI == aJ {
		goto af
	}
	if aH != 0 {
		goto ag
	}
af:
	aK = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if aK == 0 {
		goto ah
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if bs != 0 {
		g = 0
		goto b
	}
ah:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, u, bu, 16920368)
	a = m.M
	g = bt
b:
	m.G0 = d + 16
	i = g
	goto c
ag:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI | aL
	bv = Fn2179(m, u, d+12, aH, d+8)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < bv {
		goto ai
	}
	if s&1 != 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto r
	}
	Fn2144(m, s)
	a = m.M
r:
	U = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v&1 != 0 {
		g = U
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	aN = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		g = U
		goto b
	}
	Fn2144(m, v)
	a = m.M
	g = U
	goto b
ai:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	aO = -2
	V = Fn875(m, u, by&aO, s&aO, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&1 != 0 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto s
	}
	Fn2144(m, w)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x&1 != 0 {
		g = V
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		g = V
		goto b
	}
	Fn2144(m, x)
	a = m.M
	g = V
	goto b
t:
	i = 0
	goto c
W:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto u
	}
	Fn2144(m, h)
	a = m.M
u:
	if aV != 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if a0 == 0 {
		i = T
		goto c
	}
	aR = aS
	W = a0
	X = X + 4
	goto T
	goto t
}
func Fn6494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, k, c, d, B, T, U, C, V, W, e, n, X, Y, o, D int32
	var E, Z, f, aa, ab, ac, F, ad, p, q, ae, l, G, r, j, af int32
	var ag, H, ah, ai, g, s, aj, ak, t, I, u, J, v, al, w, K int32
	var am, L, h, an, ao, N, ap, aq, i, x, ar, as, y, O, z, A int32
	var at, P, Q, R, b int32
	if !(1 <= l3) {
		return 0
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = l3
	c = S
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = base.I32_extend8_s(d)
	if B < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(T) < uint32(d) {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	C = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < U-C {
		e = C
		goto b
	}
m:
	V = Fn2996(m, l4, 1, d)
	a = m.M
	if 0 <= V {
		goto n
	}
	D = -1
o:
	if D < 0 {
		goto p
	}
	z = 1
	A = -1
c:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = at + z
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	Q = 0
	R = k + A
	if Q < R {
		k = R
		c = P
		goto k
	}
	b = Q
a:
	return b
q:
	return -4
l:
	E = -2
	if k == 1 {
		b = E
		goto a
	}
	if B != -92 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if Z != 212 {
		goto d
	}
	if uint32(k) < 8 {
		b = E
		goto a
	}
	f = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if aa != 164 {
		b = f
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ab != 164 {
		b = f
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if ac != 164 {
		b = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if 29 < uint32((F+95)&255) {
		p = 127
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[89]))))
	p = ad
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	if q != 212 {
		goto s
	}
	l = 0
e:
	if p == 127 {
		b = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if uint32((G+65)&255) < 21 {
		goto t
	}
	r = 127
u:
	if r == 127 {
		b = f
		goto a
	}
	if l == 127 {
		b = f
		goto a
	}
	j = p*588 + r*28 + l + 44032
	af = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(af) < uint32(j) {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	H = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ag-H {
		g = H
		goto f
	}
v:
	ah = Fn2996(m, l4, 1, j)
	a = m.M
	if 0 <= ah {
		goto w
	}
	I = -1
x:
	if I < 0 {
		goto y
	}
	z = 8
	A = -8
	goto c
p:
	return -4
b:
	n = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	X = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch X + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n+e<<2))) = d
	o = e
g:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = o + 1
	D = 0
	goto o
n:
	W = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = W
	goto b
A:
	*(*uint16)(unsafe.Add(a, uint32(n+e<<1))) = uint16(d)
	o = e
	goto g
z:
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(d)
	Y = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	o = Y
	goto g
d:
	u = d & 127 << 3
	J = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	if J != 0 {
		goto B
	}
	return 1
s:
	if !(uint32((q+95)&255) <= 29) {
		l = 127
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[91]))))
	l = ae
	goto e
t:
	r = (G + 65345) & 65535
	goto u
y:
	return -4
f:
	s = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aj + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s+g<<2))) = j
	t = g
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = t + 1
	I = 0
	goto x
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = ai
	goto f
D:
	*(*uint16)(unsafe.Add(a, uint32(s+g<<1))) = uint16(j)
	t = g
	goto h
C:
	*(*uint8)(unsafe.Add(a, uint32(s+g))) = uint8(j)
	ak = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	t = ak
	goto h
B:
	v = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	w = al ^ 128
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))))
	if uint32(w) < uint32(K) {
		b = v
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))))
	if uint32(am) < uint32(w) {
		b = v
		goto a
	}
	L = 1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(J+(w-K)<<(uint(L)%32)))))
	if h == 65534 {
		b = L
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(an) < uint32(h) {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	N = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ao-N {
		i = N
		goto i
	}
E:
	ap = Fn2996(m, l4, 1, h)
	a = m.M
	if 0 <= ap {
		goto F
	}
	O = -1
G:
	if O < 0 {
		goto q
	}
	z = 2
	A = -2
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ar + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(x+i<<2))) = h
	y = i
j:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = y + 1
	O = 0
	goto G
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = aq
	goto i
I:
	*(*uint16)(unsafe.Add(a, uint32(x+i<<1))) = uint16(h)
	y = i
	goto j
H:
	*(*uint8)(unsafe.Add(a, uint32(x+i))) = uint8(h)
	as = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	y = as
	goto j
}
func Fn6495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var p, d, e, B, C, D, b, E, f, i, q, j, r, F, s, g int32
	var G, t, H, I, J, K, h, L, u, N, O, v, P, w, k, Q int32
	var R, x, S, y, T, z, A, U, V, W, X, Y, l, n, Z, o int32
	var aa, c int32
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= p {
		goto c
	}
	d = l7
	e = p
e:
	switch l2 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3+e<<2)))
	b = D
d:
	if 127 < uint32(b) {
		goto h
	}
	if 1 <= d {
		goto i
	}
	return -1
a:
	return c
c:
	c = 0
	goto a
g:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))))
	b = C
	goto d
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	b = B
	goto d
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aa + n
	if o < l5 {
		d = d + l
		e = o
		goto e
	}
	goto c
h:
	f = 1
	if 65535 < uint32(b) {
		c = f
		goto a
	}
	if 2 <= d {
		goto j
	}
	return -1
i:
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(b)
	l = -1
	n = 1
	goto b
j:
	i = int32(uint32(b)>>5) & 134217720
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	if q == 0 {
		c = f
		goto a
	}
	j = b & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[95]))))
	if uint32(j) < uint32(r) {
		c = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[96]))))
	if uint32(F) < uint32(j) {
		c = f
		goto a
	}
	s = 1
	g = int32(*(*int16)(unsafe.Add(a, uint32(q+(j-r)<<(uint(s)%32)))))
	if g == -1 {
		c = s
		goto a
	}
	if !(g < 0) {
		G = *(*int32)(unsafe.Add(a, uint32(l6)))
		t = 128
		H = int32(uint32(g)>>8) | t
		*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
		I = *(*int32)(unsafe.Add(a, uint32(l6)))
		J = g | t
		*(*uint8)(unsafe.Add(a, uint32(I+1))) = uint8(J)
		l = -2
		n = 2
		goto b
	}
	if uint32(d) < 8 {
		c = -1
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	h = 164
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(h)
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = 1
	N = 212
	*(*uint8)(unsafe.Add(a, uint32(L+u))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l6)))
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(O+v))) = uint8(h)
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = 3
	k = b + -44032
	Q = base.I32_div_u_s(k, int32(588))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(P+w))) = uint8(R)
	x = 4
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	y = S + x
	*(*int32)(unsafe.Add(a, uint32(l6))) = y
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(h)
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	z = 28
	A = base.I32_div_u_s(k, z)
	U = base.I32_rem_u_s(A, int32(21))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(T+u))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(W+v))) = uint8(h)
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k-A*z)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(X+w))) = uint8(Y)
	l = -8
	n = x
	goto b
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, at, Q, f, au, g, R, av, aw, ax, ay, az, aA, S, aB, b int32
	var c, T, aC, h, aD, y, aE, U, V, z, W, X, aF, A, aG, Y int32
	var aH, aI, aJ, aK, i, Z, aL, aM, aN, aa, aO, aP, aQ, ab, ac, ad int32
	var ae, d, B, j, C, D, E, k, af, l, n, F, o, G, H, I int32
	var p, ag, q, r, J, s, K, L, N, t, ah, u, v, w, ai, aR int32
	var aS, aj, aT, O, aU, P, ak, aV, al, am, an, ao, ap, aq, ar, as int32
	var e int32
	_, _ = aK, aM
	x = 0
	at = m.G0
	Q = 16
	f = at - Q
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	au = m.G0
	g = au - Q
	m.G0 = g
	if l1 == x {
		goto b
	}
	R = 4
	av = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&R == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if ay&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aA = Fn4235(m, l1+16, az, l2, 0, 16871660, 20460868, g+12)
	a = m.M
	S = aA
o:
	m.G0 = g + 16
	if S == 0 {
		e = x
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto p
	}
	e = 0
a:
	m.G0 = f + 16
	return e
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	S = 0
	goto o
p:
	c = Fn2166(m, l0, 16960379)
	a = m.M
	if c == 0 {
		goto c
	}
	T = 20460100
	aC = m.G0
	h = aC - 16
	m.G0 = h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aD&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if y == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aE == T {
		i = y
		goto i
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V < 2 {
		goto h
	}
	z = U + 20
	W = V + -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if aF&2 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(X+448)))
	if A == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if aG == T {
		i = A
		goto i
	}
j:
	Y = W + -1
	if Y != 0 {
		z = z + 4
		W = Y
		goto r
	}
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = Fn4103(m, aJ, 16923199, h)
	a = m.M
	i = aI
i:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 20198044 {
		goto k
	}
	aL = Fn2627(m, Z, 20198044)
	a = m.M
	if aL != 0 {
		goto k
	}
	aM = Fn4136(m)
	a = m.M
	aa = 0
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if aO == aP {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aQ, 16917665)
	a = m.M
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	if c != 0 {
		goto u
	}
	e = 0
	goto a
m:
	Fn2144(m, c)
	a = m.M
	e = as
	goto a
k:
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aa = aN
	goto s
t:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ab
	ac = 8
	ad = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	*(*int32)(unsafe.Add(a, uint32(b+ac))) = ad
	ae = 1
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == ab {
		w = ae
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		l = B
		n = j
		goto e
	}
	if j != B&255 {
		l = B
		n = j
		goto e
	}
	C = d + 1
	D = 16798101
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if k == 0 {
		l = E
		n = k
		goto e
	}
	af = 1
	if k == E&255 {
		C = C + af
		D = D + af
		goto v
	}
	l = E
	n = k
e:
	if n-l&255 == 0 {
		w = ae
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 0 {
		q = F
		r = o
		goto f
	}
	if o != F&255 {
		q = F
		r = o
		goto f
	}
	G = d + 1
	H = 16916141
w:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if p == 0 {
		q = I
		r = p
		goto f
	}
	ag = 1
	if p == I&255 {
		G = G + ag
		H = H + ag
		goto w
	}
	q = I
	r = p
f:
	if r-q&255 != 0 {
		goto x
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	P = ad
y:
	ak = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if ak == 0 {
		goto z
	}
	aV = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, b+12, P)
	a = m.M
	if aV != 0 {
		goto c
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		e = b
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am == 0 {
		as = b
		goto m
	}
	e = b
	goto a
A:
	ai = Fn12685(m, d)
	a = m.M
	if -1 < ai {
		goto B
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aS, 16900328)
	a = m.M
	O = aR
C:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O
	if O == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	P = aU
	goto y
x:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		u = J
		v = s
		goto g
	}
	if s != J&255 {
		u = J
		v = s
		goto g
	}
	K = d + 1
	L = 16936859
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if t == 0 {
		u = N
		v = t
		goto g
	}
	ah = 1
	if t == N&255 {
		K = K + ah
		L = L + ah
		goto D
	}
	u = N
	v = t
g:
	if v-u&255 != 0 {
		goto A
	}
	w = 3
	goto d
B:
	aj = 0
	aT = Fn3050(m, d, ai, 1, aj, aj)
	a = m.M
	O = aT
	goto C
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		e = 0
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	ar = 0
	if aq != 0 {
		e = ar
		goto a
	}
	as = ar
	goto m
}
func Fn6538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, at, Q, f, au, g, R, av, aw, ax, ay, az, aA, S, aB, b int32
	var c, T, aC, h, aD, y, aE, U, V, z, W, X, aF, A, aG, Y int32
	var aH, aI, aJ, aK, i, Z, aL, aM, aN, aa, aO, aP, aQ, ab, ac, ad int32
	var ae, d, B, j, C, D, E, k, af, l, n, F, o, G, H, I int32
	var p, ag, q, r, J, s, K, L, N, t, ah, u, v, w, ai, aR int32
	var aS, aj, aT, O, aU, P, ak, aV, al, am, an, ao, ap, aq, ar, as int32
	var e int32
	_, _ = aK, aM
	x = 0
	at = m.G0
	Q = 16
	f = at - Q
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	au = m.G0
	g = au - Q
	m.G0 = g
	if l1 == x {
		goto b
	}
	R = 4
	av = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&R == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if ay&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aA = Fn4235(m, l1+16, az, l2, 0, 16871759, 20460868, g+12)
	a = m.M
	S = aA
o:
	m.G0 = g + 16
	if S == 0 {
		e = x
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto p
	}
	e = 0
a:
	m.G0 = f + 16
	return e
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	S = 0
	goto o
p:
	c = Fn2166(m, l0, 16960379)
	a = m.M
	if c == 0 {
		goto c
	}
	T = 20460100
	aC = m.G0
	h = aC - 16
	m.G0 = h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aD&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if y == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aE == T {
		i = y
		goto i
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V < 2 {
		goto h
	}
	z = U + 20
	W = V + -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if aF&2 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(X+448)))
	if A == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if aG == T {
		i = A
		goto i
	}
j:
	Y = W + -1
	if Y != 0 {
		z = z + 4
		W = Y
		goto r
	}
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = Fn4103(m, aJ, 16923199, h)
	a = m.M
	i = aI
i:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 20198044 {
		goto k
	}
	aL = Fn2627(m, Z, 20198044)
	a = m.M
	if aL != 0 {
		goto k
	}
	aM = Fn4136(m)
	a = m.M
	aa = 0
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if aO == aP {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aQ, 16917665)
	a = m.M
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	if c != 0 {
		goto u
	}
	e = 0
	goto a
m:
	Fn2144(m, c)
	a = m.M
	e = as
	goto a
k:
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aa = aN
	goto s
t:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ab
	ac = 8
	ad = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	*(*int32)(unsafe.Add(a, uint32(b+ac))) = ad
	ae = 1
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == ab {
		w = ae
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		l = B
		n = j
		goto e
	}
	if j != B&255 {
		l = B
		n = j
		goto e
	}
	C = d + 1
	D = 16798101
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if k == 0 {
		l = E
		n = k
		goto e
	}
	af = 1
	if k == E&255 {
		C = C + af
		D = D + af
		goto v
	}
	l = E
	n = k
e:
	if n-l&255 == 0 {
		w = ae
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 0 {
		q = F
		r = o
		goto f
	}
	if o != F&255 {
		q = F
		r = o
		goto f
	}
	G = d + 1
	H = 16916141
w:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if p == 0 {
		q = I
		r = p
		goto f
	}
	ag = 1
	if p == I&255 {
		G = G + ag
		H = H + ag
		goto w
	}
	q = I
	r = p
f:
	if r-q&255 != 0 {
		goto x
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	P = ad
y:
	ak = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if ak == 0 {
		goto z
	}
	aV = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, b+12, P)
	a = m.M
	if aV != 0 {
		goto c
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		e = b
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am == 0 {
		as = b
		goto m
	}
	e = b
	goto a
A:
	ai = Fn12685(m, d)
	a = m.M
	if -1 < ai {
		goto B
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aS, 16900328)
	a = m.M
	O = aR
C:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O
	if O == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	P = aU
	goto y
x:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		u = J
		v = s
		goto g
	}
	if s != J&255 {
		u = J
		v = s
		goto g
	}
	K = d + 1
	L = 16936859
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if t == 0 {
		u = N
		v = t
		goto g
	}
	ah = 1
	if t == N&255 {
		K = K + ah
		L = L + ah
		goto D
	}
	u = N
	v = t
g:
	if v-u&255 != 0 {
		goto A
	}
	w = 3
	goto d
B:
	aj = 0
	aT = Fn3050(m, d, ai, 1, aj, aj)
	a = m.M
	O = aT
	goto C
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		e = 0
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	ar = 0
	if aq != 0 {
		e = ar
		goto a
	}
	as = ar
	goto m
}
func Fn6567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, f, aA, aB, aC, g, aD, aE, aF, A, aG, B, aH, c, aI, aJ int32
	var aK, j, aL, C, D, E, F, aM, t, u, G, aN, k, H, I, aO int32
	var J, l, K, L, N, aP, O, aQ, P, n, aR, d, aS, aT, aU, o int32
	var aV, Q, R, S, T, aW, v, w, U, aX, p, V, W, aY, X, q int32
	var Y, Z, aa, aZ, ab, a0, ac, h, i, a1, ad, e, ae, x, af, ag int32
	var a2, a3, ah, ai, b, aj, a4, r, ak, al, am, y, an, ao, ap, z int32
	var aq, s, a5, ar, as, at, au, av, a6, aw, a7, ax int32
	var ay int64
	_ = aG
	if uint32(l2+-1) < 3 {
		goto n
	}
	az = Fn4245(m, 16844252, l2, 1, 3)
	a = m.M
	if az == 0 {
		return 0
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&16 != 0 {
		goto o
	}
	aC = m.G0
	g = aC - 16
	m.G0 = g
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if f != 20198636 {
		goto p
	}
	A = 16920033
q:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(g))) = 16844252
	aG = Fn4103(m, aD, 16847981, g)
	a = m.M
	m.G0 = g + 16
	return 0
o:
	B = 2147483647
	if 2 <= l2 {
		goto r
	}
	h = B
	i = 0
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ad = 4
	e = *(*int32)(unsafe.Add(a, uint32(a1+ad)))
	ae = 0
	x = *(*int32)(unsafe.Add(a, uint32(e+84)))
	af = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if x&ad == ae {
		ai = af
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+444)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	ah = a2 + a3
	ai = af + ah<<2 + (ah+3)&-4 + 4
s:
	b = Fn4221(m, ai, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != ae))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
t:
	Fn2197(m, b)
	a = m.M
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if a4&4 == 0 {
		goto d
	}
	Fn1893(m, b, e)
	a = m.M
d:
	if b == 0 {
		ax = 0
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if r < h {
		y = r
		goto f
	}
	if h <= -1 {
		goto u
	}
	y = h
f:
	an = r + i
	ao = 0
	if ao < an {
		goto v
	}
	ap = ao
w:
	if i < 0 {
		goto x
	}
	z = i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = z
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	*(*int64)(unsafe.Add(a, uint32(b+29))) = ay
	s = b + -8
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a5 == 0 {
		goto A
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	A = aF
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn507(m, aH)
	a = m.M
	if c == 0 {
		goto B
	}
	if c != 0 {
		goto C
	}
	Fn4147(m, 16960771, 714)
	a = m.M
g:
	J = -1
D:
	l = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	if l != -1 {
		n = l
		goto j
	}
B:
	N = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if O == N {
		P = N
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aQ
E:
	if P == 0 {
		goto F
	}
	return 0
j:
	if l2 == 2 {
		h = B
		i = n
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = Fn507(m, aR)
	a = m.M
	if d == 0 {
		goto G
	}
	if d != 0 {
		goto H
	}
	Fn4147(m, 16960771, 714)
	a = m.M
k:
	X = -1
I:
	q = X
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	if q != -1 {
		h = q
		i = n
		goto a
	}
G:
	aa = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if ab == aa {
		ac = aa
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = a0
J:
	if ac == 0 {
		goto K
	}
	return 0
C:
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&1 == 0 {
		aK = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aK, 16951298)
		a = m.M
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(j)) {
		aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
		l = aL * (1 - j&3)
		goto h
	}
	C = 3
	D = int32(uint32(j) >> (uint(C) % 32))
	E = j & C
	F = D<<2 + c
	aM = *(*int32)(unsafe.Add(a, uint32(F+8)))
	t = aM
	u = F + 4
	G = D + -1
L:
	if 3 < uint32(t) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	k = aN | t<<30
	H = G + -1
	if 0 < H {
		t = k
		u = u + -4
		G = H
		goto L
	}
	if k < 0 {
		goto M
	}
	l = k * (1 - E)
	goto h
b:
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aO, 16803312)
	a = m.M
	goto g
M:
	if uint32(E) < 2 {
		goto b
	}
	I = -2147483648
	if k == I {
		J = I
		goto D
	}
	goto b
F:
	n = -1
	goto j
H:
	aS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&1 == 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aU, 16951298)
		a = m.M
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(o)) {
		aV = *(*int32)(unsafe.Add(a, uint32(d+12)))
		q = aV * (1 - o&3)
		goto l
	}
	Q = 3
	R = int32(uint32(o) >> (uint(Q) % 32))
	S = o & Q
	T = R<<2 + d
	aW = *(*int32)(unsafe.Add(a, uint32(T+8)))
	v = aW
	w = T + 4
	U = R + -1
N:
	if 3 < uint32(v) {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	p = aX | v<<30
	V = U + -1
	if 0 < V {
		v = p
		w = w + -4
		U = V
		goto N
	}
	if p < 0 {
		goto O
	}
	q = p * (1 - S)
	goto l
c:
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aY, 16803312)
	a = m.M
	goto k
O:
	if uint32(S) < 2 {
		goto c
	}
	W = -2147483648
	if p == W {
		X = W
		goto I
	}
	goto c
K:
	h = -1
	i = n
	goto a
e:
	return ax
u:
	ak = r + h
	al = 0
	if al < ak {
		goto P
	}
	am = al
Q:
	y = am
	goto f
P:
	am = ak
	goto Q
v:
	ap = an
	goto w
x:
	z = ap
	goto y
R:
	ax = b
	goto e
A:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3836)))
	at = as + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = b + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au | a6&3
	aw = ar + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	goto R
}
func Fn6607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, W, X, Y, w, x, i, y, z, Z, aa, ab, ac int32
	var j, c, k, A, B, o, C, D, E, F, d, G, H, h, b, p int32
	var l, f, I, ad, ae, af, J, e, K, g, L, q, r, ag, N, O int32
	var n, P, ah, Q, R, S, T, U, V int32
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if l0 != 0 {
		goto i
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if v == t {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if W != 0 {
		h = t
		goto a
	}
j:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, u, Y, 16920368)
	a = m.M
	b = X
d:
	if b == 0 {
		return -1
	}
	p = l1 + 4
	l = -1
	f = 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&2 != 0 {
		goto l
	}
	if f < I {
		J = b + 16
		goto e
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	return l + 1
a:
	b = h
	goto d
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w == 20187664 {
		goto n
	}
	if w != 20216096 {
		goto o
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto d
o:
	i = Fn571(m, l0)
	a = m.M
	if i != 0 {
		goto p
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = Fn4121(m, z, Z)
	a = m.M
	if aa == y {
		h = y
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, z, ac, 16845575)
	a = m.M
	b = ab
	goto d
p:
	j = 0
	c = Fn1558(m, j)
	a = m.M
	if c == j {
		d = j
		goto b
	}
	k = Fn1575(m, c, i)
	a = m.M
	if k != 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = j
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		F = c
		goto g
	}
	d = o
b:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		h = d
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		h = d
		goto a
	}
	Fn2144(m, i)
	a = m.M
	h = d
	goto a
g:
	Fn2144(m, F)
	a = m.M
	d = E
	goto b
q:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(C <= 1073741823) {
		d = c
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		d = c
		goto b
	}
	E = c
	F = k
	goto g
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S <= 1073741823 {
		goto r
	}
	return -1
h:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
s:
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ah, P)
	a = m.M
	goto h
e:
	e = *(*int32)(unsafe.Add(a, uint32(J+f<<2)))
	if e == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
t:
	g = Fn1322(m, e)
	a = m.M
	if g == -1 {
		goto h
	}
	if uint32(g) <= 1023 {
		goto u
	}
	P = 17039187
v:
	goto s
l:
	if I <= f {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = af
	goto e
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + L<<2
	if uint32(q) <= uint32(p) {
		goto w
	}
	r = p
x:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if ag == g {
		goto y
	}
	N = r + 4
	if uint32(N) < uint32(q) {
		r = N
		goto x
	}
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
y:
	if f == 1024 {
		P = 17039149
		goto v
	}
	if l < g {
		goto z
	}
	O = l
A:
	n = l2 + f*12
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+4))) = g
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	l = O
	f = f + 1
	goto k
z:
	O = g
	goto A
r:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto B
	}
	Fn2144(m, b)
	a = m.M
B:
	return -1
}
func Fn6645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, al, am, an, D, w, ao, k, ap, aq, n, o, x, E, ar int32
	var as, at, y, F, e, G, au, H, av, I, aw, ax, J, K, ay, az int32
	var L, aA, h, N, O, P, z, aB, c, p, aC, aD, aE, i, Q, R int32
	var q, S, T, U, aF, d, r, aG, aH, aI, s, l, j, aJ, t, u int32
	var aK, aL, V, W, X, A, Y, Z, f, aM, aN, aO, aP, aa, ab, ac int32
	var ad, B, ae, aQ, af, aR, v, ag, C, ah, ai, g int32
	var aj, aS int64
	_, _ = at, ax
	ak = m.G0
	b = ak - 80
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al == 1 {
		goto j
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn4116(m, an, 16783659)
	a = m.M
	g = am
a:
	m.G0 = b + 80
	return g
j:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	D = 32
	aS = *(*int64)(unsafe.Add(a, uint32(l0+D)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	w = 0
	ao = Fn6647(m, l0, w, 3251, b+D, aS)
	a = m.M
	if ao < w {
		g = w
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, _consts[103]))
	if ap != 0 {
		goto g
	}
	aq = m.G0
	n = aq - 32
	m.G0 = n
	o = 0
	x = Fn12311(m, k, 1, o)
	a = m.M
	if x < o {
		goto k
	}
	E = x | 1
	if E == x {
		y = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	ar = Fn12311(m, k, 2, n)
	a = m.M
	if -1 < ar {
		y = o
		goto h
	}
k:
	as = *(*int32)(unsafe.Add(a, _consts[83]))
	at = Fn4141(m, as)
	a = m.M
	y = -1
h:
	m.G0 = n + 32
	if -1 < y {
		goto g
	}
	Fn12440(m)
	a = m.M
	F = Fn12344(m, k)
	a = m.M
	if F != 0 {
		goto l
	}
m:
	g = 0
	goto a
g:
	e = Fn1648(m, k)
	a = m.M
	if e != 0 {
		goto n
	}
	Fn12440(m)
	a = m.M
	G = Fn12344(m, k)
	a = m.M
	if G != 0 {
		goto o
	}
p:
	g = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[38])) = F
	goto m
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if au != 0 {
		goto q
	}
	j = 20198636
r:
	aJ = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	if u == aJ {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105]))) = aL + -1
	Fn2197(m, u)
	a = m.M
	f = u
t:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = j
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	aM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+85))))
	if aN&64 != 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+85))))
	if aP&64 == 0 {
		v = f
		goto b
	}
u:
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	B = f + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = B
	ae = f + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aQ&3
	af = aa + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	ag = f
v:
	g = ag
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[38])) = G
	goto p
d:
	C = 0
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		g = C
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		g = C
		goto a
	}
	Fn2144(m, e)
	a = m.M
	g = C
	goto a
q:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if H != 1 {
		goto w
	}
	av = Fn12468(m, 1, b+48|4, b+64, 16)
	a = m.M
	if av != 0 {
		goto x
	}
	I = 0
	aw = *(*int32)(unsafe.Add(a, _consts[83]))
	ax = Fn4139(m, aw, I, I)
	a = m.M
	goto d
c:
	if l == 0 {
		goto d
	}
	j = l
	goto r
w:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 48 | 2
	S = 17051484
	T = 16
	U = b + T
	aF = m.G0
	d = aF - T
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	r = Fn4648(m, S, q)
	a = m.M
	if r < q {
		s = q
		goto e
	}
	if r != 0 {
		goto y
	}
	s = 20198636
e:
	m.G0 = d + 16
	l = s
	goto c
x:
	J = b + 64
	K = Fn12685(m, J)
	a = m.M
	if -1 < K {
		goto z
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, az, 16900328)
	a = m.M
	h = ay
A:
	if h == 0 {
		goto d
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	O = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (N<<(uint(O)%32) | int32(uint32(N)>>(uint(O)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	P = 16898118
	z = 0
	aB = m.G0
	c = aB - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	p = Fn4648(m, P, z)
	a = m.M
	if p < z {
		i = z
		goto f
	}
	if p != 0 {
		goto B
	}
	i = 20198636
f:
	m.G0 = c + 16
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		l = i
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		l = i
		goto c
	}
	Fn2144(m, h)
	a = m.M
	l = i
	goto c
z:
	L = 0
	aA = Fn3050(m, J, K, 1, L, L)
	a = m.M
	h = aA
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
	if p == 1 {
		aD = Fn4649(m, c+8, c+4)
		a = m.M
		i = aD
		goto f
	}
	aE = Fn4650(m, c+8, c+4, 0, p)
	a = m.M
	i = aE
	goto f
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	if r == 1 {
		aH = Fn4649(m, d+8, d+4)
		a = m.M
		s = aH
		goto e
	}
	aI = Fn4650(m, d+8, d+4, 0, r)
	a = m.M
	s = aI
	goto e
b:
	ag = v
	goto v
s:
	V = Fn4222(m, 20216096, 2)
	a = m.M
	if V != 0 {
		f = V
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	A = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		v = A
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		v = A
		goto b
	}
	Fn2144(m, j)
	a = m.M
	v = A
	goto b
}
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var aD, f, r, aE, Q, aF, g, s, R, aG, aH, aI, aJ, aK, aL, t int32
	var S, T, u, aM, h, aN, v, aO, i, aP, w, aQ, aR, x, U, V int32
	var y, aS, j, W, aT, X, Y, aU, z, A, aV, Z, aW, k, B, aa int32
	var aX, aY, aZ, a0, a1, a2, C, a3, ab, l, D, ac, a4, a5, a6, a7 int32
	var a8, a9, E, ba, bb, bc, bd, be, F int32
	var bf, n, ad, G, o, H, ae, p, af, ag, I, q, J, ah, d, ai int64
	var aj, K, L, b, ak, e, al, am, an, ao, bg, bh, ap, bi, bj, N int64
	var aq, ar, as, at, au, av, O, aw, ax, ay, az, P, c, aA, aB, aC int64
	var bk int64
	_, _ = bb, bd
	aD = m.G0
	f = aD - 16
	m.G0 = f
	if 0 < l4 {
		goto z
	}
l:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, r)
	a = m.M
	aE = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	if r != 0 {
		goto A
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = f + 16
	return F
b:
	F = -1
	goto d
m:
	be = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn4116(m, be, 16787846)
	a = m.M
	goto b
c:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bd = m.T0[bc].(func(*base.Module) int32)(m)
	a = m.M
	goto b
z:
	if l1 != 0 {
		goto B
	}
	S = 1
C:
	T = l0 + 8
	u = 1
	n = 0
n:
	if u&1 != 0 {
		goto D
	}
	aM = m.G0
	h = aM - 16
	m.G0 = h
	aN = Fn12324(m, 20130272, h)
	a = m.M
	if aN != 0 {
		p = 0
		goto e
	}
	ad = 9223372036854775807
	G = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(G+9223372036) < 18446744073 {
		goto E
	}
	o = G>>63 ^ ad
F:
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = base.I64_extend_i32_s(v)
	if v < 1 {
		goto G
	}
	if o <= H^9223372036854775807 {
		goto f
	}
	p = ad
e:
	m.G0 = h + 16
	af = n - p
	if -1 < af {
		L = n
		b = af
		goto o
	}
	goto m
H:
	if aE != 0 {
		F = 0
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[38]))
	if Q != 27 {
		goto I
	}
	aF = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	s = g + 12
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R&16 == aF {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aG & -17
	Fn4219(m, g)
	a = m.M
J:
	if R&8 == 0 {
		goto p
	}
	aH = Fn4282(m, g)
	a = m.M
	if 0 <= aH {
		goto p
	}
	t = -1
q:
	if t == 0 {
		goto l
	}
	goto b
A:
	Fn4781(m, r)
	a = m.M
	goto H
I:
	if Q != 6 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	if 0 < bf {
		goto l
	}
	goto c
p:
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aJ = Fn4829(m)
	a = m.M
	if aJ == 0 {
		goto r
	}
	aK = Fn4809(m)
	a = m.M
	if aI != aK {
		goto r
	}
	aL = Fn6924(m, g)
	a = m.M
	if !(0 <= aL) {
		t = -1
		goto q
	}
r:
	t = 0
	goto q
B:
	S = 2
	goto C
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bb = m.T0[ba].(func(*base.Module) int32)(m)
	a = m.M
	goto b
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if aQ == -1 {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(S)
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aR
	switch int32(1) {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	if b < 0 {
		goto O
	}
	au = 1000000
	av = base.I64_div_u_s(b, au)
	c = av + base.I64_extend_i32_u(base.B2i32(b-av*au != 0))
a:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, x)
	a = m.M
	U = f + 8
	V = 1
	aA = c | c>>63
	aB = 2147483647
	if aA < aB {
		goto P
	}
	aC = aB
Q:
	y = base.I32_wrap_i64(aC)
	aS = m.G0
	j = aS - 16
	m.G0 = j
	if -1 < y {
		goto R
	}
	W = 0
	aT = Fn12438(m, U, V, W, W)
	a = m.M
	z = aT
S:
	m.G0 = j + 16
	if x != 0 {
		goto T
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aO = m.G0
	i = aO - 16
	m.G0 = i
	aP = Fn12324(m, 20130272, i)
	a = m.M
	if aP != 0 {
		d = 0
		goto h
	}
	ag = 9223372036854775807
	I = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(I+9223372036) < 18446744073 {
		goto U
	}
	q = I>>63 ^ ag
V:
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = base.I64_extend_i32_s(w)
	if w < 1 {
		goto W
	}
	if q <= J^9223372036854775807 {
		goto i
	}
	d = ag
h:
	if l4 < 1 {
		goto X
	}
	ai = 9223372036854775807
	if d <= l4^ai {
		goto j
	}
	K = ai
s:
	m.G0 = i + 16
	L = K
	b = l4
	goto o
E:
	o = G * 1000000000
	goto F
f:
	p = o + H
	goto e
G:
	if v == 0 {
		goto f
	}
	ae = int64(-9223372036854775807 - 1)
	if o < ae-H {
		p = ae
		goto e
	}
	goto f
U:
	q = I * 1000000000
	goto V
i:
	d = q + J
	goto h
W:
	if w == 0 {
		goto i
	}
	ah = int64(-9223372036854775807 - 1)
	if q < ah-J {
		d = ah
		goto h
	}
	goto i
j:
	K = d + l4
	goto s
X:
	if l4 == 0 {
		goto j
	}
	aj = int64(-9223372036854775807 - 1)
	if d < aj-l4 {
		K = aj
		goto s
	}
	goto j
Y:
	a3 = *(*int32)(unsafe.Add(a, _consts[38]))
	if a3 != 27 {
		goto K
	}
	ab = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	D = l + 12
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac&16 == ab {
		goto Z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 & -17
	Fn4219(m, l)
	a = m.M
Z:
	if ac&8 == 0 {
		goto t
	}
	a5 = Fn4282(m, l)
	a = m.M
	if 0 <= a5 {
		goto t
	}
	E = -1
u:
	if E == 0 {
		u = ab
		n = L
		goto n
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, A)
	a = m.M
	aV = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	if A != 0 {
		goto aa
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = P
	goto a
L:
	if b < 0 {
		goto ab
	}
	bj = base.I64_div_u_s(b, int64(1000000))
	c = bj
	goto a
M:
	if b < 0 {
		goto ac
	}
	ao = 1000000
	bg = base.I64_div_u_s(b, ao)
	bh = base.I64_rem_u_s(b, ao)
	c = bg + base.I64_extend_i32_u(base.B2i32(bh != 0))
	goto a
N:
	ak = 1000000
	e = base.I64_div_s(b, ak)
	al = b - e*ak
	am = al >> 63
	an = al ^ am - am
	if 500000 < uint64(an) {
		goto ad
	}
	if e&1 == 0 {
		P = e
		goto k
	}
	if an != 500000 {
		P = e
		goto k
	}
ad:
	if !(b < 0) {
		c = e + 1
		goto a
	}
	c = e + -1
	goto a
ac:
	ap = 0
	bi = base.I64_div_u_s(ap-b, int64(1000000))
	c = ap - bi
	goto a
ab:
	N = 0
	aq = N - b
	ar = 1000000
	as = base.I64_div_u_s(aq, ar)
	if aq-as*ar != N {
		goto ae
	}
	at = N
af:
	c = at - as
	goto a
ae:
	at = -1
	goto af
O:
	O = 0
	aw = O - b
	ax = 1000000
	ay = base.I64_div_u_s(aw, ax)
	if aw-ay*ax != O {
		goto ag
	}
	az = O
ah:
	P = az - ay
	goto k
ag:
	az = -1
	goto ah
P:
	aC = aA
	goto Q
R:
	X = 1000
	Y = base.I32_div_u_s(y, X)
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(Y)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = (y - Y*X) * 1000000
	aU = Fn12438(m, U, V, j, 0)
	a = m.M
	z = aU
	goto S
ai:
	if z < 0 {
		goto Y
	}
	if z == 0 {
		goto m
	}
	goto g
T:
	Fn4781(m, x)
	a = m.M
	goto ai
aj:
	if aV == 0 {
		goto ak
	}
	F = 0
	goto d
aa:
	Fn4781(m, A)
	a = m.M
	goto aj
ak:
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	if Z == 27 {
		goto al
	}
	if Z != 6 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	if 0 < bk {
		u = 0
		n = L
		goto n
	}
	goto c
al:
	aW = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	B = k + 12
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa&16 == aW {
		goto am
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aX & -17
	Fn4219(m, k)
	a = m.M
am:
	if aa&8 == 0 {
		goto v
	}
	aY = Fn4282(m, k)
	a = m.M
	if 0 <= aY {
		goto v
	}
	C = -1
w:
	if C == 0 {
		goto g
	}
	goto b
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a0 = Fn4829(m)
	a = m.M
	if a0 == 0 {
		goto x
	}
	a1 = Fn4809(m)
	a = m.M
	if aZ != a1 {
		goto x
	}
	a2 = Fn6924(m, k)
	a = m.M
	if !(0 <= a2) {
		C = -1
		goto w
	}
x:
	C = 0
	goto w
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	a7 = Fn4829(m)
	a = m.M
	if a7 == 0 {
		goto y
	}
	a8 = Fn4809(m)
	a = m.M
	if a6 != a8 {
		goto y
	}
	a9 = Fn6924(m, l)
	a = m.M
	if !(0 <= a9) {
		E = -1
		goto u
	}
y:
	E = 0
	goto u
}
func Fn6717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, Z, aa, ab, w, x, ac, ad, g, y, ae, h, af, l, ag int32
	var z, A, n, B, C, ah, o, ai, D, aj, ak, al, am, p, an, ao int32
	var i, E, F, ap, aq, d, G, H, I, J, q, K, e, r, L, f int32
	var N, O, P, ar, as, at, Q, j, R, au, k, av, s, aw, S, T int32
	var t, U, V, ax, u, ay, W, az, aA, aB, aC, v, aD, aE, X, c int32
	_, _, _ = ab, am, aC
	Y = m.G0
	b = Y - 16
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	aa = *(*int32)(unsafe.Add(a, _consts[60]))
	ab = Fn4103(m, aa, 16947000, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
m:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = w
	*(*uint16)(unsafe.Add(a, uint32(l0+56))) = uint16(w)
	x = l0 + 58
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ad = ac & 252
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ad)
	if l1 != 20198636 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = 20463968
	ae = m.G0
	h = ae - 16
	m.G0 = h
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if af&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+448)))
	if l == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if ag == y {
		p = l
		goto d
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A < 2 {
		goto c
	}
	n = z + 20
	B = A + -1
p:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if ah&2 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(C+448)))
	if o == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o+44)))
	if ai == y {
		p = o
		goto d
	}
e:
	D = B + -1
	if D != 0 {
		n = n + 4
		B = D
		goto p
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = Fn4103(m, al, 16923199, h)
	a = m.M
	p = ak
d:
	m.G0 = h + 16
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(ao+804)))
	if i == an {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E < 1073741824 {
		q = i
		K = E
		goto f
	}
	e = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	r = -1
	L = 0
	f = Fn873(m, 20290704, b+12, -2147483647, L)
	a = m.M
	if f == L {
		c = r
		goto a
	}
	N = Fn2163(m, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	if N < 0 {
		c = r
		goto a
	}
	if N == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, _consts[107]))
	if as != 0 {
		Q = 1
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(ar+3724)))
	Q = base.B2i32(at != 0)
r:
	if Q != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = 20463968
	au = m.G0
	k = au - 16
	m.G0 = k
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if av&2 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if s == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if aw == R {
		v = s
		goto j
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(j+172)))
	T = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if T < 2 {
		goto i
	}
	t = S + 20
	U = T + -1
t:
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(V+85))))
	if ax&2 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(V+448)))
	if u == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if ay == R {
		v = u
		goto j
	}
k:
	W = U + -1
	if W != 0 {
		t = t + 4
		U = W
		goto t
	}
i:
	az = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn4103(m, aB, 16923199, k)
	a = m.M
	v = aA
j:
	m.G0 = k + 16
	aD = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+68)))
	X = Fn849(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = X
	if X == 0 {
		c = r
		goto a
	}
h:
	c = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
	e = q
	goto b
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < J {
		e = l1
		goto b
	}
	q = l1
	K = J
	goto f
q:
	F = -1
	ap = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+36)))
	d = Fn849(m, aq)
	a = m.M
	if d == 0 {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	G = Fn873(m, 20290736, b+8, -2147483647, 0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if G != 0 {
		e = G
		goto b
	}
	c = F
	goto a
}
func Fn6839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, aq, d, U, ar, as, at, V, g, au, av, B, aw, ax, ay, h int32
	var az, e, aA, W, aB, aC, aD, aE, aF, C, q, aG, X, aH, aI, aJ int32
	var aK, aL, D, Y, i, Z, b, aM, r, E, aN, aO, s, aP, aa, j int32
	var F, ab, ac, G, aQ, t, H, aR, aS, u, aT, ad, k, I, ae, af int32
	var aU, v, J, aV, aW, w, aX, ag, l, K, L, ah, ai, aY, x, N int32
	var aZ, a0, y, a1, aj, n, O, P, ak, al, a2, z, Q, a3, a4, A int32
	var a5, am, o, R, S, an, ao, c int32
	var T, a6, a7, ap, a8, a9, ba, bb int64
	var p float64
	_, _, _, _ = au, ax, aF, aL
	f = 0
	T = 0
	aq = m.G0
	d = aq - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, _consts[38])) = f
	U = l0 + 12
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+40)))
	at = m.G0
	V = 16
	g = at - V
	m.G0 = g
	a6 = Fn8070(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(d))) = a6
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	au = Fn12324(m, 20130272, g)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + V
	ap = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i64_s(a7), float64(1e+09)), base.F64_convert_i32_s(av)))
	if ap != -1 {
		goto i
	}
	B = 0
	aw = *(*int32)(unsafe.Add(a, _consts[83]))
	ax = Fn4139(m, aw, B, B)
	a = m.M
	c = B
a:
	m.G0 = d + 32
	return c
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	h = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	az = m.G0
	e = az - 32
	m.G0 = e
	aA = Fn2608(m, h)
	a = m.M
	W = Fn1801(m, aA, 20294820)
	a = m.M
	if W != 0 {
		goto j
	}
	aB = Fn4117(m)
	a = m.M
	if aB != 0 {
		b = 0
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = Fn4103(m, aE, 16858998, e)
	a = m.M
	b = aD
b:
	m.G0 = e + 32
	if b == 0 {
		c = f
		goto a
	}
	p = base.F64_convert_i32_s(as)
	aM = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	if E == aM {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))) = aO + -1
	j = E
c:
	Fn2197(m, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j+8))) = base.F64_div(base.F64_convert_i64_s(bb), p)
	F = j
l:
	if F != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		c = f
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		c = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = f
	goto a
j:
	C = 0
	q = Fn1656(m, W)
	a = m.M
	if q < C {
		b = C
		goto b
	}
	aG = Fn2608(m, h)
	a = m.M
	X = Fn1801(m, aG, 20294852)
	a = m.M
	if X != 0 {
		goto n
	}
	aH = Fn4117(m)
	a = m.M
	if aH != 0 {
		b = C
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = Fn4103(m, aK, 16858998, e+16)
	a = m.M
	b = aJ
	goto b
n:
	D = 0
	Y = Fn1656(m, X)
	a = m.M
	if Y < D {
		b = D
		goto b
	}
	i = Fn4222(m, h, q)
	a = m.M
	if i == 0 {
		b = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	if q == 0 {
		goto d
	}
	Z = q << 2
	if Z == 0 {
		goto d
	}
	base.MemoryFill(m, i+16, int32(0), Z)
d:
	b = i
	goto b
m:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = F
	aQ = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	if H == aQ {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19]))) = aS + -1
	k = H
e:
	Fn2197(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = base.F64_div(base.F64_convert_i64_s(ba), p)
	I = k
p:
	if I != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		c = G
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		c = G
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = G
	goto a
k:
	s = Fn2372(m, 16)
	a = m.M
	if s == 0 {
		aP = Fn4137(m)
		a = m.M
		F = aP
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20182860
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aa {
		j = s
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aa + 1
	j = s
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	aU = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	if J == aU {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))) = aW + -1
	l = J
f:
	Fn2197(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = base.F64_div(base.F64_convert_i64_s(a9), p)
	K = l
s:
	if K != 0 {
		goto t
	}
	L = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		c = L
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		c = L
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = L
	goto a
o:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		aT = Fn4137(m)
		a = m.M
		I = aT
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20182860
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < ad {
		k = u
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = ad + 1
	k = u
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = K
	aY = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	N = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	if N == aY {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))) = a0 + -1
	n = N
g:
	Fn2197(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = base.F64_div(base.F64_convert_i64_s(a8), p)
	O = n
v:
	if O != 0 {
		goto w
	}
	P = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		c = P
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		c = P
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = P
	goto a
r:
	w = Fn2372(m, 16)
	a = m.M
	if w == 0 {
		aX = Fn4137(m)
		a = m.M
		K = aX
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20182860
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < ag {
		l = w
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = ag + 1
	l = w
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = O
	a2 = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	if Q == a2 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))) = a4 + -1
	o = Q
h:
	Fn2197(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = base.F64_div(base.F64_convert_i64_s(ap), p)
	R = o
y:
	if R != 0 {
		goto z
	}
	S = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		c = S
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		c = S
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = S
	goto a
u:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		a1 = Fn4137(m)
		a = m.M
		O = a1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20182860
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aj {
		n = y
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aj + 1
	n = y
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = R
	c = b
	goto a
x:
	A = Fn2372(m, 16)
	a = m.M
	if A == 0 {
		a5 = Fn4137(m)
		a = m.M
		R = a5
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20182860
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < am {
		o = A
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = am + 1
	o = A
	goto h
}
func Fn6872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, L, b, N, i, s, t, l, O, P, n, d, Q, R, e, u int32
	var v, w, S, T, x, c, U, V, W, y, X, o, z, A, p, B int32
	var q, Y, Z, C, aa, f, ab, ac, D, E, ad, ae, af, ag, ah, ai int32
	var r, aj, F, ak, G, al, g, am, j, H, I, k, J, K int32
	var an, ao, ap, aq, ar, as, at int64
	_, _, _ = ab, ae, ai
	h = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	an = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	if l1 == h {
		goto f
	}
	if l2 != 2 {
		goto f
	}
	if l3 == 0 {
		l = l1
		goto l
	}
f:
	i = 0
	s = 2
	t = Fn4244(m, l1, l2, i, l3, 20471280, s, s, i, i, b+72)
	a = m.M
	if t == i {
		g = h
		goto a
	}
	l = t
l:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = Fn6812(m, O, b+8)
	a = m.M
	if P == 0 {
		g = h
		goto a
	}
	n = 4
	d = *(*int32)(unsafe.Add(a, uint32(l+n)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+n)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&16 == 0 {
		goto m
	}
	e = Fn2166(m, l0, 16844428)
	a = m.M
	if e != 0 {
		goto n
	}
	p = 0
g:
	if p == 0 {
		g = h
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = B
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if Y&1 == B {
		goto o
	}
	if uint32(q) < 21 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	C = -1
q:
	f = C
r:
	ab = base.B2i32(f != -1)
	if f != -1 {
		goto h
	}
	ac = 0
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	if D == ac {
		goto h
	}
	if D != 28 {
		goto s
	}
	E = 0
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	ae = Fn4139(m, ad, E, E)
	a = m.M
b:
	r = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if F == r {
		G = r
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ak
t:
	if G != 0 {
		g = r
		goto a
	}
u:
	al = Fn1648(m, f)
	a = m.M
	g = al
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2365(m, am)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	m.G0 = b + 80
	return g
e:
	U = Fn559(m, c)
	a = m.M
	if U != 0 {
		goto v
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, W, 16811188)
	a = m.M
	o = V
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	p = o
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	c = d
	goto e
n:
	u = Fn504(m, e, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
k:
	if u != 0 {
		c = u
		goto e
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, T, 16922086)
	a = m.M
	p = S
	goto g
v:
	y = Fn1655(m, c)
	a = m.M
	if y != -1 {
		goto w
	}
	X = Fn4117(m)
	a = m.M
	if X != 0 {
		o = 0
		goto i
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+n))) = y
	o = 1
	goto i
o:
	aa = Fn12536(m, -1, q)
	a = m.M
	f = aa
	goto r
p:
	Z = int32(*(*int16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[116]))))
	C = Z
	goto q
h:
	if f != -1 {
		goto u
	}
	goto b
s:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = Fn4139(m, ag, ah, af)
	a = m.M
	goto b
	goto b
}
func Fn7044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, B, C, d, D, E, F, n, G, g, o, H, p, q int32
	var r, e, i, I, J, K, s, L, N, O, j, P, Q, f, t, u int32
	var v, R, k, w, S, l, T, U, h, x, y, V, W, c int32
	_, _ = G, K
	z = m.G0
	b = z - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&16 != 0 {
		goto c
	}
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20198636 {
		goto d
	}
	n = 16920033
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(d))) = 16802756
	G = Fn4103(m, D, 16847981, d)
	a = m.M
	m.G0 = d + 16
	c = 0
a:
	m.G0 = b + 64
	return c
c:
	g = Fn3114(m, l1, b+60)
	a = m.M
	if g == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H != 84 {
		q = g
		r = o
		goto g
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	q = g + 1
	r = p
g:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	i = Fn7045(m, q, r, b+56, b+52, b+48, b+44, b+40, b+36)
	a = m.M
	if -1 < i {
		goto h
	}
	if i == -6 {
		c = e
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = Fn4103(m, J, 16983450, b)
	a = m.M
	c = I
	goto a
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	n = F
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s != 24 {
		j = s
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if O != 0 {
		goto b
	}
	j = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = Fn7046(m, i, P, Q)
	a = m.M
	if f != 0 {
		goto j
	}
	c = 0
	goto a
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, W, 17000975)
	a = m.M
	c = V
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l0 != 20476700 {
		goto k
	}
	R = Fn6957(m, j, v, u, t, f, 0, 20476700)
	a = m.M
	h = R
l:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		c = h
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		c = h
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = h
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	k = 16
	w = b + k
	S = m.G0
	l = S - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn868(m, T, l0, 16984608, w)
	a = m.M
	m.G0 = l + k
	h = U
	goto l
}
func Fn7113(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, b, i, w, c, x, Z, aa, y, z, ab, ac, A, ad, B, p int32
	var ae, C, af, ag, D, j, q, n, r, s, E, k, e, l, o, F int32
	var G, H, I, J, K, L, N, O, t, u, v, P, Q, ah, f, R int32
	var ai, aj, S, T, ak, g, U, al, am, V, an, h, W, ao, ap, X int32
	var d int32
	Y = m.G0
	b = Y - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	d = i
a:
	m.G0 = b + 64
	return d
e:
	if l0 == 20474300 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if x != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if Z != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aa != 0 {
		goto c
	}
f:
	y = 16993091
	z = Fn12685(m, y)
	a = m.M
	if -1 < z {
		goto h
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ac, 16900328)
	a = m.M
	B = ab
i:
	d = B
	goto a
b:
	o = 60
	F = base.I32_div_s(k, o)
	G = -60
	H = F*G + k
	I = 31
	J = H >> (uint(I) % 32)
	K = J + F
	L = base.I32_div_s(K, o)
	N = L*G + K
	O = N >> (uint(I) % 32)
	t = O&o + N
	u = O + L
	v = J&o + H
	if l == 0 {
		goto j
	}
	P = 48
	*(*int32)(unsafe.Add(a, uint32(b+P))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Q = b + 32
	ah = m.G0
	f = ah - P
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	R = f + 12
	Fn2994(m, R)
	a = m.M
	ai = Fn3065(m, R, 16956274, Q)
	a = m.M
	if -1 < ai {
		goto k
	}
	Fn2998(m, f+12)
	a = m.M
	S = 0
l:
	m.G0 = f + 48
	d = S
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(j+16)))
	s = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if 1073741823 < q {
		k = r
		e = n
		l = s
		goto b
	}
	E = q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		k = r
		e = n
		l = s
		goto b
	}
	Fn2144(m, j)
	a = m.M
	k = r
	e = n
	l = s
	goto b
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C < 1073741824 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+20)))
	k = af
	e = 43
	l = ag
	goto b
g:
	if -1 < x {
		goto c
	}
	p = Fn6988(m, c)
	a = m.M
	if p != 0 {
		goto n
	}
	d = 0
	goto a
h:
	A = 0
	ad = Fn3050(m, y, z, 1, A, A)
	a = m.M
	B = ad
	goto i
n:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	j = p
	q = ae
	n = 45
	goto d
m:
	D = C + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	j = c
	q = D
	n = 43
	goto d
j:
	if v == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = b + 16
	ak = m.G0
	g = ak - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	U = g + 12
	Fn2994(m, U)
	a = m.M
	al = Fn3065(m, U, 16956531, T)
	a = m.M
	if -1 < al {
		goto p
	}
	Fn2998(m, g+12)
	a = m.M
	V = 0
q:
	m.G0 = g + 48
	d = V
	goto a
k:
	aj = Fn3011(m, f+12)
	a = m.M
	S = aj
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	an = m.G0
	h = an - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	W = h + 12
	Fn2994(m, W)
	a = m.M
	ao = Fn3065(m, W, 16956485, b)
	a = m.M
	if -1 < ao {
		goto r
	}
	Fn2998(m, h+12)
	a = m.M
	X = 0
s:
	m.G0 = h + 48
	d = X
	goto a
p:
	am = Fn3011(m, g+12)
	a = m.M
	V = am
	goto q
r:
	ap = Fn3011(m, h+12)
	a = m.M
	X = ap
	goto s
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ar, b, as, w, at, au, C, D, p, av, aw, E, F, G, H int32
	var I, J, K, ax, L, k, ay, az, c, aA, q, aB, r, aC, N, s int32
	var aD, x, j, O, P, Q, R, y, S, T, U, z, V, W, aE, l int32
	var X, aF, aG, aH, i, aI, aJ, aK, Y, aL, A, Z, aM, aa, aN, ab int32
	var ac, ad, aO, ae, af, ag, ah, ai, aP, e, f, t, aj, aQ, ak, al int32
	var am, aR, an, ao, ap, g, aS, aq, B, aT, d, u, aU, aV, aW, v int32
	var h, aX int32
	var n int64
	_ = aL
	o = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	if uint32(l2+-1) < 3 {
		goto k
	}
	as = Fn4245(m, 16934313, l2, 1, 3)
	a = m.M
	if as == 0 {
		h = o
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(w+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == 0 {
		goto l
	}
	C = Fn3114(m, w, b+60)
	a = m.M
	if C == 0 {
		h = o
		goto a
	}
	D = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D != 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, aw, 16913812)
	a = m.M
	J = -1
n:
	if -1 < J {
		goto f
	}
	h = o
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aX == 0 {
		goto o
	}
	Fn515(m, b+16)
	a = m.M
o:
	m.G0 = b + 64
	return h
f:
	L = 0
	if l2 < 2 {
		ad = L
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k != 20198636 {
		goto p
	}
	A = 0
q:
	if l2 == 2 {
		ad = A
		goto g
	}
	Z = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aa = Fn2163(m, aM)
	a = m.M
	if aa < Z {
		h = Z
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if aa != 0 {
		goto r
	}
	ac = b + 60
s:
	af = ab
	ag = aN
	ah = ac
	ai = A
t:
	aP = m.G0
	e = aP - 32
	m.G0 = e
	f = Fn3132(m, ag, af, ai, ah, e+28, e+24)
	a = m.M
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if t != -1 {
		goto u
	}
	g = f
b:
	m.G0 = e + 32
	if g != 0 {
		goto v
	}
	h = 0
	goto a
l:
	K = 0
	ax = Fn516(m, w, b+16, K)
	a = m.M
	if ax != 0 {
		h = K
		goto a
	}
	goto f
m:
	if p == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
i:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	F = b + 24
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = G
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = H
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = I & F
	J = I
	goto n
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = ae
	ag = aO
	ah = L
	ai = ad
	goto t
p:
	ay = *(*int32)(unsafe.Add(a, uint32(k+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&16 == 0 {
		goto w
	}
	c = Fn3114(m, k, b+60)
	a = m.M
	if c == 0 {
		goto x
	}
	if c&3 == 0 {
		j = c
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA != 0 {
		goto y
	}
	X = c - c
z:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == aF {
		A = c
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aG, 16867040)
	a = m.M
x:
	h = 0
	goto a
w:
	aH = m.G0
	i = aH - 16
	m.G0 = i
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	if k != 20198636 {
		goto A
	}
	Y = 16920033
B:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(i))) = 16934313
	aL = Fn4103(m, aI, 16847981, i)
	a = m.M
	m.G0 = i + 16
	h = 0
	goto a
d:
	X = l - c
	goto z
c:
	O = j + -5
	P = j + -4
C:
	Q = 4
	R = O + Q
	y = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = y
		goto C
	}
	U = R
	z = y
D:
	V = 1
	W = U + V
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aE != 0 {
		U = W
		z = z + V
		goto D
	}
	l = W
	goto d
y:
	q = c + 1
	if q&3 == 0 {
		j = q
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aB == 0 {
		l = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		j = r
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aC == 0 {
		l = r
		goto d
	}
	N = 3
	s = c + N
	if s&N == 0 {
		j = s
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aD == 0 {
		l = s
		goto d
	}
	x = c + 4
	if x&3 != 0 {
		l = x
		goto d
	}
	j = x
	goto c
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	Y = aK
	goto B
r:
	ac = 0
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aq = 16890631
	B = 0
	aT = m.G0
	d = aT - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	u = Fn4648(m, aq, B)
	a = m.M
	if u < B {
		v = B
		goto e
	}
	if u != 0 {
		goto E
	}
	v = 20198636
e:
	m.G0 = d + 16
	h = v
	goto a
h:
	g = 0
	goto b
u:
	aj = *(*int32)(unsafe.Add(a, _consts[117]))
	if t < 256 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	aQ = Fn3415(m, aj, 1, 17053086, e)
	a = m.M
	if aQ <= -1 {
		goto G
	}
	g = f
	goto b
j:
	Fn2144(m, f)
	a = m.M
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	aR = Fn3415(m, aj, 1, 17053175, e+16)
	a = m.M
	if aR <= -1 {
		goto H
	}
	g = f
	goto b
G:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		g = ak
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am == 0 {
		goto j
	}
	g = ak
	goto b
H:
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		g = an
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		g = an
		goto b
	}
	goto j
E:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	if u == 1 {
		aV = Fn4649(m, d+8, d+4)
		a = m.M
		v = aV
		goto e
	}
	aW = Fn4650(m, d+8, d+4, 0, u)
	a = m.M
	v = aW
	goto e
}
func Fn7167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, ah, b, ai, s, aj, ak, y, z, l, al, am, A, B, C, D int32
	var E, F, G, an, H, h, ao, ap, c, aq, n, ar, o, as, I, p int32
	var at, t, g, J, K, L, N, u, O, P, Q, v, R, S, au, i int32
	var T, av, aw, ax, f, ay, az, aA, U, aB, w, V, aC, W, aD, X int32
	var Y, Z, aE, aa, ab, ac, ad, ae, af, aF, ag, x, aG, d, q, aH int32
	var aI, aJ, r, e, aK int32
	var j int64
	_ = aB
	k = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	if uint32(l2+-1) < 3 {
		goto h
	}
	ai = Fn4245(m, 16934309, l2, 1, 3)
	a = m.M
	if ai == 0 {
		e = k
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 == 0 {
		goto i
	}
	y = Fn3114(m, s, b+60)
	a = m.M
	if y == 0 {
		e = k
		goto a
	}
	z = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4116(m, am, 16913812)
	a = m.M
	F = -1
k:
	if -1 < F {
		goto e
	}
	e = k
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == 0 {
		goto l
	}
	Fn515(m, b+16)
	a = m.M
l:
	m.G0 = b + 64
	return e
e:
	H = 0
	if l2 < 2 {
		Z = H
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 20198636 {
		goto m
	}
	w = 0
n:
	if l2 == 2 {
		Z = w
		goto f
	}
	V = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = Fn2163(m, aC)
	a = m.M
	if W < V {
		e = V
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if W != 0 {
		goto o
	}
	Y = b + 60
p:
	ab = X
	ac = aD
	ad = Y
	ae = w
q:
	af = Fn3135(m, ac, ab, ae, ad)
	a = m.M
	if af != 0 {
		goto r
	}
	e = 0
	goto a
i:
	G = 0
	an = Fn516(m, s, b+16, G)
	a = m.M
	if an != 0 {
		e = G
		goto a
	}
	goto e
j:
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
g:
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	B = b + 24
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = C
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = D
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = E & B
	F = E
	goto k
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = aa
	ac = aE
	ad = H
	ae = Z
	goto q
m:
	ao = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&16 == 0 {
		goto s
	}
	c = Fn3114(m, h, b+60)
	a = m.M
	if c == 0 {
		goto t
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aq != 0 {
		goto u
	}
	T = c - c
v:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == av {
		w = c
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aw, 16867040)
	a = m.M
t:
	e = 0
	goto a
s:
	ax = m.G0
	f = ax - 16
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	if h != 20198636 {
		goto w
	}
	U = 16920033
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16934309
	aB = Fn4103(m, ay, 16847981, f)
	a = m.M
	m.G0 = f + 16
	e = 0
	goto a
c:
	T = i - c
	goto v
b:
	J = g + -5
	K = g + -4
y:
	L = 4
	N = J + L
	u = K + L
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = u
		goto y
	}
	Q = N
	v = u
z:
	R = 1
	S = Q + R
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if au != 0 {
		Q = S
		v = v + R
		goto z
	}
	i = S
	goto c
u:
	n = c + 1
	if n&3 == 0 {
		g = n
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar == 0 {
		i = n
		goto c
	}
	o = c + 2
	if o&3 == 0 {
		g = o
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if as == 0 {
		i = o
		goto c
	}
	I = 3
	p = c + I
	if p&I == 0 {
		g = p
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if at == 0 {
		i = p
		goto c
	}
	t = c + 4
	if t&3 != 0 {
		i = t
		goto c
	}
	g = t
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	U = aA
	goto x
o:
	Y = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	ag = 16890631
	x = 0
	aG = m.G0
	d = aG - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	q = Fn4648(m, ag, x)
	a = m.M
	if q < x {
		r = x
		goto d
	}
	if q != 0 {
		goto A
	}
	r = 20198636
d:
	m.G0 = d + 16
	e = r
	goto a
A:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	if q == 1 {
		aI = Fn4649(m, d+8, d+4)
		a = m.M
		r = aI
		goto d
	}
	aJ = Fn4650(m, d+8, d+4, 0, q)
	a = m.M
	r = aJ
	goto d
}
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, V, W, c, X, Y, Z, e, aa, q, r, s, t, ab, j, k int32
	var u, ac, f, v, w, ad, x, g, y, z, A, ae, B, af, C, d int32
	var l, n, ag, ah, b, D, ai, E, F, aj, G, H, ak, I, J, al int32
	var K, L, am, N, O, P, an, ao, Q, R, ap, aq, o, h, S, T int32
	var ar, U, i int32
	if l2 == 2 {
		goto i
	}
	p = 2
	V = Fn4245(m, 16789772, l2, p, p)
	a = m.M
	if V == 0 {
		return 0
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn507(m, W)
	a = m.M
	if c == 0 {
		goto j
	}
	if c != 0 {
		goto k
	}
	Fn4147(m, 16960771, 714)
	a = m.M
c:
	x = -1
l:
	g = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	if g != -1 {
		d = g
		goto f
	}
j:
	A = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if B == A {
		C = A
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = af
m:
	if C == 0 {
		goto n
	}
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l != n {
		goto o
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, ah, 16907413)
	a = m.M
	return ag
k:
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Z, 16951298)
		a = m.M
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(e)) {
		aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
		g = aa * (1 - e&3)
		goto d
	}
	q = 3
	r = int32(uint32(e) >> (uint(q) % 32))
	s = e & q
	t = r<<2 + c
	ab = *(*int32)(unsafe.Add(a, uint32(t+8)))
	j = ab
	k = t + 4
	u = r + -1
p:
	if 3 < uint32(j) {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	f = ac | j<<30
	v = u + -1
	if 0 < v {
		j = f
		k = k + -4
		u = v
		goto p
	}
	if f < 0 {
		goto q
	}
	g = f * (1 - s)
	goto d
a:
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ad, 16803312)
	a = m.M
	goto c
q:
	if uint32(s) < 2 {
		goto a
	}
	w = -2147483648
	if f == w {
		x = w
		goto l
	}
	goto a
n:
	d = -1
	goto f
o:
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d < n {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		E = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	E = ai
s:
	F = 0
	aj = Fn7208(m, l0, b, E)
	a = m.M
	if aj < F {
		goto t
	}
	G = 20198636
u:
	return G
r:
	if d == 0 {
		goto v
	}
	if 0-n < d {
		goto w
	}
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		I = l
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	I = ak
x:
	J = 0
	al = Fn7212(m, l0, b, I)
	a = m.M
	if al < J {
		goto y
	}
	K = 20198636
z:
	return K
t:
	G = F
	goto u
w:
	L = 0
	am = Fn7221(m, l0, L-d)
	a = m.M
	if am != 0 {
		i = L
		goto b
	}
	N = 0
	if d < N {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
B:
	P = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ao = Fn7212(m, l0, b, an)
	a = m.M
	if P <= ao {
		h = 20198636
		goto g
	}
	i = P
b:
	return i
y:
	K = J
	goto z
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	ar = Fn7221(m, l0, d)
	a = m.M
	if ar != 0 {
		goto C
	}
	U = 20198636
D:
	i = U
	goto b
A:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 1
E:
	R = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aq = Fn7208(m, l0, b, ap)
	a = m.M
	if aq < R {
		goto F
	}
	o = 20198636
G:
	if o == 0 {
		i = N
		goto b
	}
	h = o
	goto g
F:
	o = R
	goto G
C:
	U = 0
	goto D
}
func Fn7300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, c, x, aw, ax, g, ay, az, aA, p, aB, F, G, H, I, aC int32
	var y, z, J, aD, q, K, L, aE, N, h, O, P, A, aF, Q, aG int32
	var R, aH, aI, aJ, f, S, r, T, U, V, W, X, aK, d, Y, Z int32
	var aa, aL, e, s, ab, aM, aN, aO, ac, aP, n, aQ, ad, B, t, aR int32
	var ae, aS, af, C, u, aT, ag, v, aU, ah, b, ai, aV, w, l, aj int32
	var aW, D, ak, al, aX, aY, aZ, a0, am, a1, a2, a3, o, an, ao, j int32
	var ap, aq, E, a4, ar, a5, as, a6, a7, a8, a9, ba, i, at, au, k int32
	_, _ = a3, a8
	av = m.G0
	c = av - 32
	m.G0 = c
	if uint32(l2) < 2 {
		goto q
	}
	x = 0
	aw = Fn4245(m, 16956163, l2, x, 1)
	a = m.M
	if aw == x {
		k = x
		goto b
	}
q:
	if l2 < 1 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = Fn507(m, ax)
	a = m.M
	if g == 0 {
		goto r
	}
	if g != 0 {
		goto s
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	N = -1
t:
	h = N
k:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	if h != -1 {
		goto u
	}
r:
	A = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if Q == A {
		R = A
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = aG
v:
	if R == 0 {
		goto f
	}
	k = A
b:
	m.G0 = c + 32
	return k
w:
	if -1 < h {
		goto x
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aJ, 16907705)
	a = m.M
	d = aI
c:
	if d == 0 {
		k = 0
		goto b
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	Z = 16
	aa = c + Z
	aL = m.G0
	e = aL - Z
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == Y {
		goto y
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 | ac
	aP = Fn2179(m, s, e+12, 20297508, e+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < aP {
		goto z
	}
	if n&1 != 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto m
	}
	Fn2144(m, n)
	a = m.M
m:
	B = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t&1 != 0 {
		b = B
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		b = B
		goto a
	}
	Fn2144(m, t)
	a = m.M
	b = B
a:
	m.G0 = e + 16
	if b == 0 {
		i = b
		goto d
	}
	if b == 20198636 {
		i = b
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = m.G0
	w = aV - 16
	m.G0 = w
	l = Fn507(m, b)
	a = m.M
	if l != 0 {
		goto A
	}
	j = -1
g:
	m.G0 = w + 16
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	if j != -1 {
		goto B
	}
	E = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ar == E {
		as = E
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = a5
C:
	if as == 0 {
		goto h
	}
	i = E
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		k = i
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		k = i
		goto b
	}
	Fn2144(m, d)
	a = m.M
	k = i
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	aH = Fn873(m, 20297480, c+28, -2147483647, 0)
	a = m.M
	k = aH
	goto b
u:
	if -1 < h {
		goto w
	}
	goto f
s:
	ay = *(*int32)(unsafe.Add(a, uint32(g+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&1 == 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aA, 16951298)
		a = m.M
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(p)) {
		aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
		h = aB * (1 - p&3)
		goto k
	}
	F = 3
	G = int32(uint32(p) >> (uint(F) % 32))
	H = p & F
	I = G<<2 + g
	aC = *(*int32)(unsafe.Add(a, uint32(I+8)))
	y = aC
	z = I + 4
	J = G + -1
D:
	if 3 < uint32(y) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	q = aD | y<<30
	K = J + -1
	if 0 < K {
		y = q
		z = z + -4
		J = K
		goto D
	}
	if q < 0 {
		goto E
	}
	h = q * (1 - H)
	goto k
i:
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aE, 16803312)
	a = m.M
	goto j
E:
	if uint32(H) < 2 {
		goto i
	}
	L = -2147483648
	if q == L {
		N = L
		goto t
	}
	goto i
x:
	f = Fn2147(m, 20152128)
	a = m.M
	if f == 0 {
		d = 0
		goto c
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = S
	r = Fn740(m, S, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+28))) = r
	if r != 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T <= 1073741823 {
		goto G
	}
	d = 0
	goto c
F:
	V = 16
	W = r + V
	*(*int32)(unsafe.Add(a, uint32(f+20))) = W
	*(*int32)(unsafe.Add(a, uint32(f+V))) = W
	X = 8
	aK = *(*int32)(unsafe.Add(a, uint32(r+X)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aK
	*(*int32)(unsafe.Add(a, uint32(f+X))) = h
	d = f
	goto c
G:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		d = 0
		goto c
	}
	Fn2144(m, f)
	a = m.M
	d = 0
	goto c
y:
	ab = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if ab == 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if aM != 0 {
		b = 0
		goto a
	}
H:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, s, aO, 16920368)
	a = m.M
	b = aN
	goto a
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	af = -2
	C = Fn875(m, s, aS&af, n&af, aa)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u&1 != 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto o
	}
	Fn2144(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v&1 != 0 {
		b = C
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		b = C
		goto a
	}
	Fn2144(m, v)
	a = m.M
	b = C
	goto a
A:
	aj = Fn1656(m, l)
	a = m.M
	if aj != -1 {
		o = aj
		goto p
	}
	aW = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if ak == aW {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if al == 0 {
		goto e
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = Fn4118(m, al, aY)
	a = m.M
	if aZ == aX {
		goto e
	}
	Fn4109(m, D)
	a = m.M
	if ai != 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a0&3 == 2 {
		goto J
	}
	am = 2147483647
K:
	o = am
p:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		j = o
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		j = o
		goto g
	}
	Fn2144(m, l)
	a = m.M
	j = o
	goto g
e:
	o = -1
	goto p
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	a3 = Fn4108(m, D, ai, 16871016, w)
	a = m.M
	goto e
J:
	am = -2147483648
	goto K
L:
	a9 = Fn644(m, d, j)
	a = m.M
	if a9 < 0 {
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	ba = Fn873(m, 20300280, c+28, -2147483647, 0)
	a = m.M
	i = ba
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = Fn4103(m, a7, 16942216, c)
	a = m.M
	i = a6
	goto d
B:
	if uint32(j) <= uint32(h) {
		goto L
	}
	goto h
	goto h
}
func Fn7382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, u, c, aB, i, v, w, x, G, y, H, d, aC, b, aD, aE int32
	var aF, j, aG, I, J, K, L, aH, z, A, N, aI, k, O, P, aJ int32
	var Q, l, R, S, T, U, aK, V, aL, W, e, X, n, Y, aM, o int32
	var aN, B, aO, Z, aa, C, ab, ac, aP, D, aQ, ad, aR, aS, aT, aU int32
	var E, ae, F, p, aV, q, f, af, ag, aW, ah, ai, aj, g, ak, r int32
	var al, am, an, ao, aX, ap, aq, aY, ar, as, aZ, at, au, av, a0, a1 int32
	var aw, s, ax, ay, t, a2, a3, a4, a5, az, h int32
	var a6 int64
	_, _ = aU, aZ
	aA = m.G0
	u = aA - 16
	m.G0 = u
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	v = l1 + 16
	w = aB + c
f:
	x = 0
	G = Fn4244(m, v, c, l2, x, 20486188, 1, 2, x, x, u+8)
	a = m.M
	if G != 0 {
		y = G
		H = w
		goto g
	}
	h = -1
a:
	m.G0 = u + 16
	return h
g:
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if H == 1 {
		e = 131072
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y+4)))
	b = Fn507(m, aC)
	a = m.M
	if b == 0 {
		goto q
	}
	if b != 0 {
		goto r
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	Q = -1
s:
	l = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	if l != -1 {
		e = l
		goto h
	}
q:
	T = -1
	U = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if V == U {
		W = U
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aL
t:
	if W != 0 {
		h = T
		goto a
	}
	e = T
h:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	X = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = 20482280
	aM = m.G0
	o = aM - 16
	m.G0 = o
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if aN&2 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if B == 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if aO == Y {
		E = B
		goto m
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(n+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aa < 2 {
		goto l
	}
	C = Z + 20
	ab = aa + -1
v:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if aP&2 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(ac+448)))
	if D == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if aQ == Y {
		E = D
		goto m
	}
n:
	ad = ab + -1
	if ad != 0 {
		C = C + 4
		ab = ad
		goto v
	}
l:
	aR = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	aU = Fn4103(m, aT, 16923199, o)
	a = m.M
	E = aS
m:
	m.G0 = o + 16
	ae = 12
	F = *(*int32)(unsafe.Add(a, uint32(E+ae)))
	p = 0
	aV = m.G0
	q = aV - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	f = Fn873(m, 20297448, q+ae, -2147483647, p)
	a = m.M
	if f == p {
		g = p
		goto b
	}
	if f == 20150616 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	Fn2144(m, f)
	a = m.M
o:
	aW = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Fn4116(m, aW, 17015541)
	a = m.M
	g = p
b:
	m.G0 = q + 16
	if g == 0 {
		h = X
		goto a
	}
	ak = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
x:
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	if r == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto c
	}
	Fn2144(m, r)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = e
	ao = 0
	if ao < e {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aX, 16908063)
	a = m.M
	t = -1
d:
	if t < 0 {
		h = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(F+32)))
	if a2 != a3 {
		az = ao
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(F+48)))
	az = base.B2i32(a4 == a5)
z:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = az
	h = 0
	goto a
p:
	i = l1 + 16
	if i == 0 {
		v = i
		w = c
		goto f
	}
	if 2 <= uint32(c+-1) {
		v = i
		w = c
		goto f
	}
	y = i
	H = c
	goto g
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if aE&1 == 0 {
		aF = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, aF, 16951298)
		a = m.M
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		aG = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = aG * (1 - j&3)
		goto j
	}
	I = 3
	J = int32(uint32(j) >> (uint(I) % 32))
	K = j & I
	L = J<<2 + b
	aH = *(*int32)(unsafe.Add(a, uint32(L+8)))
	z = aH
	A = L + 4
	N = J + -1
A:
	if 3 < uint32(z) {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	k = aI | z<<30
	O = N + -1
	if 0 < O {
		z = k
		A = A + -4
		N = O
		goto A
	}
	if k < 0 {
		goto B
	}
	l = k * (1 - K)
	goto j
e:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aJ, 16803312)
	a = m.M
	goto i
B:
	if uint32(K) < 2 {
		goto e
	}
	P = -2147483648
	if k == P {
		Q = P
		goto s
	}
	goto e
w:
	ah = *(*int32)(unsafe.Add(a, _consts[118]))
	if !(ah <= 1073741823) {
		g = 20150616
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, _consts[118])) = ai
	if ai != 0 {
		g = 20150616
		goto b
	}
	aj = 20150616
	Fn2144(m, aj)
	a = m.M
	g = aj
	goto b
y:
	ap = l0 + 48
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		ar = e
		goto C
	}
	Fn2365(m, aq)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ar = aY
C:
	as = Fn2362(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap))) = as
	if as == 0 {
		aZ = Fn4137(m)
		a = m.M
		t = -1
		goto d
	}
	at = l0 + 96
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto D
	}
	Fn5122(m, au)
	a = m.M
D:
	av = Fn5121(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = av
	if av == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[60]))
		Fn4116(m, a0, 16896606)
		a = m.M
		t = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aw = a1 + -1
	s = aw
E:
	ax = 1
	if s&ax != 0 {
		s = s >> (uint(ax) % 32)
		goto E
	}
	if s != 0 {
		goto F
	}
	ay = aw
G:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ay
	a6 = Fn7407(m, l0)
	a = m.M
	if a6 != -1 {
		goto H
	}
	Fn4127(m)
	a = m.M
H:
	t = 0
	goto d
F:
	ay = 0
	goto G
}
func Fn7512(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, an, e, ao, ap, aq, ar, as, F, at, G, au, c, H, I, q int32
	var f, s, av, J, K, l, L, aw, t, ax, ay, N, O, P, Q, az int32
	var R, S, T, n, U, aA, aB, aC, u, v, w, aD, x, i, V, aE int32
	var aF, y, aG, aH, W, X, Y, Z, aa, r, aI, ab, aJ, aK, aL, g int32
	var ac, aM, b, aN, aO, ad, ae, af, z, o, ag, p, ah, aP, A, aQ int32
	var B, j, ai, aj, aR, ak, aS, aT, aU, aV, C, h, D, k, aW, al int32
	var am, d int32
	_, _ = ax, aH
	E = 0
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if E < ao {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ap, 16801249)
	a = m.M
	d = E
a:
	m.G0 = e + 16
	return d
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if aq != 0 {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, as, 16925711)
		a = m.M
		d = ar
		goto a
	}
	F = l0 + 24
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if at == 1 {
		n = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	G = l0 + 28
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	c = Fn3012(m, au)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = -1
	if c == H {
		n = I
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = q + 1
	if f < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(s)>>1)) <= uint32(f) {
		goto l
	}
	l = q + 2
f:
	if 1073741823 < uint32(l) {
		goto e
	}
	L = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	t = Fn2364(m, aw, l<<2)
	a = m.M
	if t != 0 {
		goto m
	}
	ax = Fn4137(m)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		n = I
		goto c
	}
	O = -1
	P = N + O
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		n = O
		goto c
	}
	Fn2144(m, c)
	a = m.M
	U = -1
o:
	if U < 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if aA != aC {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < u {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	D = aD
r:
	if D == 0 {
		goto d
	}
	k = D
s:
	aW = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aW == 0 {
		goto t
	}
	d = k
	goto a
d:
	d = 0
	goto a
c:
	U = n
	goto o
g:
	az = Fn3061(m, c, Q, q, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	if az != 0 {
		goto u
	}
	T = -1
v:
	n = T
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l
	Q = t
	goto g
e:
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ay, 16929141)
	a = m.M
	goto n
l:
	if !(uint32(s) <= uint32(f)) {
		av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Q = av
		goto g
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(s), float64(1.125)), base.F64_convert_i32_u(f)) != 0 {
		goto w
	}
	J = 3
	if uint32(f) < 9 {
		goto x
	}
	K = 6
y:
	l = int32(uint32(f)>>(uint(J)%32)) + f + K
	goto f
w:
	l = q + 2
	goto f
x:
	K = J
	goto y
u:
	T = 0
	goto v
q:
	Y = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	aa = 2
	r = Z + u<<(uint(aa)%32)
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l0+35))))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l0+34))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	g = Z + w<<(uint(aa)%32)
	ac = Fn7437(m, aJ, aK, aL, 4, g, r, e+Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac < ab {
		goto z
	}
	b = ac
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + b
	if -1 < b {
		goto B
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aO, 16908232)
	a = m.M
	h = aN
b:
	D = h
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	x = 0
	i = Fn873(m, 20297572, e+12, -2147483647, x)
	a = m.M
	if i == x {
		d = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if aE&16 != 0 {
		k = i
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	y = 0
	aG = *(*int32)(unsafe.Add(a, _consts[83]))
	aH = Fn4103(m, aG, 17043645, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = y
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		d = y
		goto a
	}
	Fn2144(m, i)
	a = m.M
	d = y
	goto a
z:
	b = u - w
	goto A
B:
	switch int32(3) {
	case 0:
		goto C
	case 1:
		goto D
	default:
	case 3:
		goto E
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aV, 16944782)
	a = m.M
	C = aU
i:
	h = C
	goto b
E:
	aT = Fn3058(m, g, b)
	a = m.M
	h = aT
	goto b
D:
	aS = Fn3057(m, g, b)
	a = m.M
	h = aS
	goto b
C:
	switch b {
	case 0:
		C = 20275416
		goto i
	case 1:
		goto F
	default:
	}
	z = g + b
	o = g
G:
	ag = 127
	if uint32(z) <= uint32(o) {
		B = ag
		goto j
	}
	if o&3 == 0 {
		goto H
	}
	A = o
I:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if -1 < aQ {
		o = A + 1
		goto G
	}
J:
	B = 255
j:
	j = Fn3042(m, b, B)
	a = m.M
	if j != 0 {
		goto K
	}
	h = 0
	goto b
F:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	ae = ad & 255
	if ad < 0 {
		goto L
	}
	af = ae*24 + 20302276
M:
	h = af
	goto b
L:
	af = ae<<5 + 20301252
	goto M
H:
	p = o
N:
	ah = p + 4
	if uint32(z) < uint32(ah) {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if aP&-2139062144 == 0 {
		p = ah
		goto N
	}
	goto J
O:
	if p == z {
		B = ag
		goto j
	}
	A = p
	goto I
K:
	ai = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ai&32 == 0 {
		goto P
	}
	if ai&64 != 0 {
		goto Q
	}
	aj = 28
R:
	ak = j + aj
S:
	if b == 0 {
		C = j
		goto i
	}
	base.MemoryCopy(m, ak, g, b)
	h = j
	goto b
P:
	aR = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ak = aR
	goto S
Q:
	aj = 20
	goto R
t:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
	goto d
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, n, u, ai, aj, v, D, ak, al, am, an, ao, ap, aq, o, p int32
	var ar, as, w, at, E, au, F, av, aw, ax, b, ay, x, G, az, H int32
	var aA, c, I, J, q, e, y, aB, K, L, g, N, aC, z, aD, aE int32
	var O, P, Q, R, aF, S, T, U, h, V, W, i, A, X, Y, j int32
	var Z, aG, aa, aH, aI, aJ, r, s, aK, aL, k, aM, ab, t, ac, ad int32
	var f, aN, ae, af, B, C, ag, l, aO, aP, d int32
	_, _, _, _, _ = ax, aD, aI, aM, aN
	ah = m.G0
	n = ah - 16
	m.G0 = n
	if uint32(l2) < 2 {
		goto l
	}
	u = 0
	ai = Fn4245(m, 16915039, l2, u, 1)
	a = m.M
	if ai == u {
		d = u
		goto a
	}
l:
	if 1 <= l2 {
		goto m
	}
	v = 20198636
n:
	D = 0
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if D < ak {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, al, 16801249)
	a = m.M
	d = D
a:
	m.G0 = n + 16
	return d
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = aj
	goto n
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if am != 0 {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ao, 16925711)
		a = m.M
		d = an
		goto a
	}
	if v != 20198636 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = ap
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ay <= b {
		goto d
	}
	x = 0
	G = l0 + 24
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if az == 1 {
		h = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	H = l0 + 28
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	c = Fn3012(m, aA)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = -1
	if c == I {
		h = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = q + 1
	if e < 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(y)>>1)) <= uint32(e) {
		goto r
	}
	g = q + 2
f:
	if 1073741823 < uint32(g) {
		goto e
	}
	N = l0 + 8
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	z = Fn2364(m, aC, g<<2)
	a = m.M
	if z != 0 {
		goto s
	}
	aD = Fn4137(m)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		h = J
		goto b
	}
	P = -1
	Q = O + P
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		h = P
		goto b
	}
	Fn2144(m, c)
	a = m.M
	V = -1
u:
	if V < 0 {
		d = x
		goto a
	}
	if b < -1 {
		goto g
	}
	W = 1
	i = b + W
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(A)>>(uint(W)%32))) <= uint32(i) {
		goto v
	}
	j = b + 2
h:
	if 1073741823 < uint32(j) {
		goto g
	}
	Z = l0 + 8
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = Fn2364(m, aG, j<<2)
	a = m.M
	if aa != 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = Fn1132(m, aH)
	a = m.M
	d = x
	goto a
p:
	aq = m.G0
	o = aq - 16
	m.G0 = o
	p = Fn1653(m, v, o+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ar == 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, as, 16900847)
	a = m.M
x:
	m.G0 = o + 16
	if p != -1 {
		goto y
	}
	w = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if E == w {
		F = w
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = au
z:
	if F != 0 {
		d = w
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = Fn4103(m, aw, 16942597, n)
	a = m.M
	d = av
	goto a
y:
	if -1 < p {
		b = p
		goto q
	}
	goto A
g:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aP, 16929141)
	a = m.M
	d = aO
	goto a
d:
	if 1029 < uint32(b+5) {
		goto B
	}
	l = b<<4 + 20252432
c:
	d = l
	goto a
b:
	V = h
	goto u
i:
	aF = Fn3061(m, c, R, q, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if aF != 0 {
		goto C
	}
	U = -1
D:
	h = U
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = g
	R = z
	goto i
e:
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aE, 16929141)
	a = m.M
	goto t
r:
	if !(uint32(y) <= uint32(e)) {
		aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		R = aB
		goto i
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(y), float64(1.125)), base.F64_convert_i32_u(e)) != 0 {
		goto E
	}
	K = 3
	if uint32(e) < 9 {
		goto F
	}
	L = 6
G:
	g = int32(uint32(e)>>(uint(K)%32)) + e + L
	goto f
E:
	g = q + 2
	goto f
F:
	L = K
	goto G
C:
	U = 0
	goto D
k:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
	goto d
v:
	if uint32(i) < uint32(A) {
		goto k
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(A), float64(1.125)), base.F64_convert_i32_u(i)) != 0 {
		goto H
	}
	X = 3
	if b < 8 {
		goto I
	}
	Y = 6
J:
	j = int32(uint32(i)>>(uint(X)%32)) + i + Y
	goto h
H:
	j = b + 2
	goto h
I:
	Y = X
	goto J
w:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = j
	goto k
B:
	if 2147483646 < uint32(b+1073741823) {
		goto K
	}
	aJ = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	if s == aJ {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43]))) = aL + -1
	Fn2197(m, s)
	a = m.M
	t = s
M:
	ac = b >> 31
	*(*int32)(unsafe.Add(a, uint32(t+12))) = b ^ ac - ac
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(t+ad))) = int32(uint32(b)>>30)&2 | ad
	l = t
	goto c
K:
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto N
	}
	aN = Fn4137(m)
	a = m.M
	l = 0
	goto c
L:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		aM = Fn4137(m)
		a = m.M
		l = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	ab = *(*int32)(unsafe.Add(a, _consts[119]))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = ab + 1
O:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	t = k
	goto M
N:
	ae = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	af = *(*int32)(unsafe.Add(a, _consts[119]))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = af + 1
P:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	B = f + 12
	C = b ^ ae - ae
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	ag = int32(uint32(C) >> 30)
	if ag != 0 {
		B = B + 4
		C = ag
		goto Q
	}
	l = f
	goto c
}
func Fn7844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, aa, w, b, ab, ac, ad, ae, g, af, x, y, z, ag, A, ah int32
	var ai, h, aj, c, ak, al, B, am, C, D, E, F, l, n, o, G int32
	var d, H, i, I, p, J, j, K, L, N, q, O, r, P, Q, R int32
	var S, s, t, e, T, k, U, V, an, W, ao, ap, aq, u, X, Y int32
	var Z, f int32
	var ar int64
	if l2 == 2 {
		goto k
	}
	v = 2
	aa = Fn4245(m, 16865245, l2, v, v)
	a = m.M
	if aa == 0 {
		return 0
	}
k:
	w = 4
	b = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	ab = *(*int32)(unsafe.Add(a, uint32(b+w)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+84)))
	if !(ac < 0) {
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ae, 16842296)
		a = m.M
		return ad
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Fn589(m, af, b, g)
	a = m.M
	if x < 1 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
c:
	f = b
a:
	return f
l:
	z = 0
	if x < z {
		f = z
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Fn589(m, ag, g, b)
	a = m.M
	if !(A < 1) {
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[60]))
		Fn4116(m, ai, 16926156)
		a = m.M
		return ah
	}
	h = 0
	if A < h {
		f = h
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = Fn2167(m, g, 20282204)
	a = m.M
	if c == 0 {
		f = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+4)))
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == al {
		goto m
	}
	B = 0
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, am, 16917519)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		f = B
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		f = B
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
m:
	E = c + 8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		n = F
		goto e
	}
	l = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	if l != 0 {
		n = l
		goto e
	}
	T = -1
n:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < T {
		goto o
	}
	if 1073741823 < k {
		f = h
		goto a
	}
	U = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
e:
	o = -1
	G = 0
	d = Fn3363(m, n, G)
	a = m.M
	if d == G {
		e = o
		goto b
	}
	H = 0
	i = Fn2068(m, 20498648, d, H, H)
	a = m.M
	if i != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		e = o
		goto b
	}
	p = -1
	J = I + p
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J == 0 {
		s = d
		t = p
		goto d
	}
	e = p
b:
	T = e
	goto n
d:
	Fn2144(m, s)
	a = m.M
	e = t
	goto b
p:
	j = Fn3363(m, b, i)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	if j != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		e = o
		goto b
	}
	q = -1
	O = N + q
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		s = d
		t = q
		goto d
	}
	e = q
	goto b
q:
	r = Fn2469(m, n, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		e = r
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		e = r
		goto b
	}
	s = j
	t = r
	goto d
o:
	if 1073741823 < k {
		goto h
	}
	V = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = an + 8
	ar = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = ar + 1
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	if -1 < ap {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+84)))
	u = aq & 96
	if u == 0 {
		goto i
	}
	X = 96
	Y = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if Y&256 != 0 {
		goto j
	}
	if Y&X == u {
		goto j
	}
	Fn2618(m, b)
	a = m.M
j:
	Fn2674(m, b, X, u)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	goto c
}
func Fn7992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, W, g, X, u, v, d, w, l, Y, n, x, y, z, Z, aa int32
	var ab, h, i, ac, ad, A, B, o, e, C, D, E, F, G, p, H int32
	var ae, I, af, c, q, ag, J, j, ah, K, L, f, r, N, ai, s int32
	var O, P, Q, R, S, T, U, t, V, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 1 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(W+16)))
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if X != 20216096 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
l:
	if 1 <= u {
		goto m
	}
	return l1
a:
	return k
j:
	if b != 0 {
		goto n
	}
	c = 20309452
b:
	if c != 0 {
		goto o
	}
	return 0
k:
	Z = Fn2167(m, l1, g)
	a = m.M
	return Z
m:
	d = l1
	w = u
	l = g + 16
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = Fn2167(m, d, Y)
	a = m.M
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
	if n == 0 {
		goto q
	}
	z = w + -1
	if z == 0 {
		k = n
		goto a
	}
	d = n
	w = z
	l = l + 4
	goto p
q:
	return 0
o:
	if b < 1 {
		goto f
	}
	q = 0
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = q << 2
	j = *(*int32)(unsafe.Add(a, uint32(ag+J+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ah != 20216096 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
t:
	if K < 1 {
		t = l1
		goto c
	}
	f = l1
	r = j + 16
	N = K
u:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Fn2167(m, f, ai)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	if s == 0 {
		goto d
	}
	Q = N + -1
	if Q == 0 {
		t = s
		goto c
	}
	f = s
	r = r + 4
	N = Q
	goto u
n:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(b) {
		goto v
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	h = ab + b<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	if i == aa {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = ad + -1
	Fn2197(m, i)
	a = m.M
	o = i
w:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	e = o
x:
	C = b << 2
	if C == 0 {
		goto y
	}
	base.MemoryFill(m, e+16, int32(0), C)
y:
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = e + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	H = e + -4
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ae&3
	I = D + 3824
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	c = e
	goto b
i:
	c = 0
	goto b
z:
	B = Fn4137(m)
	a = m.M
	if B != 0 {
		e = B
		goto x
	}
	goto i
h:
	A = Fn4222(m, 20216096, b)
	a = m.M
	if A != 0 {
		o = A
		goto w
	}
	goto i
v:
	if 536870907 < uint32(b) {
		goto z
	}
	goto h
f:
	k = c
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c+16+J))) = t
	V = q + 1
	if V != b {
		q = V
		goto r
	}
	goto f
d:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		k = S
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		k = S
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
s:
	R = Fn2167(m, l1, j)
	a = m.M
	if R != 0 {
		t = R
		goto c
	}
	goto d
	goto d
}
func Fn8090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, s, Z, v, t, aa, w, x, y, o, z, A, b, B, ab, ac int32
	var ad, ae, p, c, C, h, i, q, D, af, ag, ah, ai, aj, ak, l int32
	var d, E, F, al, e, am, G, H, an, ao, I, J, ap, aq, K, L int32
	var ar, as, N, O, at, au, P, Q, av, aw, R, S, ax, ay, T, U int32
	var az, aA, f, V, n, aB, aC, g, j, k, W, X, r, Y int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(s) < uint32(Z) {
		goto d
	}
	v = int32(uint32(u) >> 2)
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = t - aa + 262
	if uint32(t) < uint32(w) {
		goto f
	}
	x = w
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(y) < uint32(o) {
		goto h
	}
	z = o
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = A + t
	B = b + s
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B+-1))))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = l1
	c = s
	C = v
	h = ab
	i = ac
j:
	q = A + p
	D = q + c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if af != h&255 {
		g = c
		j = h
		k = i
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D+-1))))
	if ag != i&255 {
		g = c
		j = h
		k = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ah != ai {
		g = c
		j = h
		k = i
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aj != ak {
		g = c
		j = h
		k = i
		goto b
	}
	l = 0
k:
	d = b + l
	E = 3
	F = d + E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	e = q + l
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+E))))
	if al != am {
		f = F
		goto a
	}
	G = 4
	H = d + G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+G))))
	if an != ao {
		f = H
		goto a
	}
	I = 5
	J = d + I
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	if ap != aq {
		f = J
		goto a
	}
	K = 6
	L = d + K
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+K))))
	if ar != as {
		f = L
		goto a
	}
	N = 7
	O = d + N
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	if at != au {
		f = O
		goto a
	}
	P = 8
	Q = d + P
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+P))))
	if av != aw {
		f = Q
		goto a
	}
	R = 9
	S = d + R
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e+R))))
	if ax != ay {
		f = S
		goto a
	}
	T = l + 8
	U = 10
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+U))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	if az != aA {
		goto l
	}
	if uint32(l+2) < 250 {
		l = T
		goto k
	}
l:
	f = b + T + 2
a:
	V = f - (b + 258)
	n = V + 258
	if n <= c {
		g = c
		j = h
		k = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = p
	if n < z {
		goto m
	}
	r = n
c:
	if uint32(r) < uint32(o) {
		goto n
	}
	Y = o
o:
	return Y
d:
	v = u
	goto e
f:
	x = 0
	goto g
h:
	z = y
	goto i
p:
	r = g
	goto c
b:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(ae+p&ad<<1))))
	if uint32(W) <= uint32(x) {
		r = g
		goto c
	}
	X = C + -1
	if X != 0 {
		p = W
		c = g
		C = X
		h = j
		i = k
		goto j
	}
	goto p
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+V+257))))
	g = n
	j = aB
	k = aC
	goto b
n:
	Y = r
	goto o
}
func Fn8124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, f, D, ac, E, ad, F, ae, G, af, ag, i, j, k, l, n int32
	var o, H, I, p, b, q, r, J, ah, ai, aj, ak, K, L, N, c int32
	var s, O, t, g, u, d, v, w, x, h, y, e, z, al, A, P int32
	var Q, R, B, C, S, T, U, V, W, X, Y, Z, aa int32
	ab = m.G0
	f = ab - 320
	m.G0 = f
	if l2 == 0 {
		goto b
	}
	D = l0 + 16
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	E = l0 + 12
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	F = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	G = l0 + 4
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = l1
	j = ac
	k = ad
	l = ae
	n = af
	o = ag
	H = 0
c:
	I = 0
	base.MemoryFill(m, f, I, int32(320))
	p = i
	b = f + -64
	q = I
d:
	if 15 < uint32(q) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	J = 8
	K = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(J)%32)) ^ base.I32_rotr(r, J)
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	L = 4
	N = q + 1
	if N != 80 {
		p = p + L
		b = b + L
		q = N
		goto d
	}
	s = k
	t = j
	u = -40
	v = l
	x = f
	y = o
	z = n
	c = s
	O = t
	g = u
	d = v
	w = x
	h = y
	e = z
g:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	A = g + 40
	if uint32(A) < 20 {
		goto h
	}
	if 19 < uint32(g) {
		goto i
	}
	Q = (d^e)&c ^ d&e
j:
	if uint32(A) < 60 {
		goto k
	}
	R = -899497514
l:
	B = R
	C = Q
a:
	S = base.I32_rotl(e, int32(30))
	T = O + base.I32_rotl(h, int32(5)) + al + C + B
	U = g + 1
	if U != 40 {
		s = d
		t = c
		u = U
		v = S
		x = w + 4
		y = T
		z = h
		c = s
		O = t
		g = u
		d = v
		w = x
		h = y
		e = z
		goto g
	}
	V = c + j
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	W = d + k
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	X = S + l
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	Y = h + n
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	Z = T + o
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	aa = H + 1
	if aa != l2 {
		i = i + 64
		j = V
		k = W
		l = X
		n = Y
		o = Z
		H = aa
		goto c
	}
b:
	m.G0 = f + 320
	return
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+52)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	K = base.I32_rotl(ah^ai^aj^ak, int32(1))
	goto f
i:
	P = d ^ e ^ c
	if uint32(A) < 40 {
		B = 1859775393
		C = P
		goto a
	}
	Q = P
	goto j
h:
	B = 1518500249
	C = (d^c)&e ^ c
	goto a
k:
	R = -1894007588
	goto l
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, f, p, q, g, r, s, t, x, u, v, h, d, e, c int32
	var i, j, k, l, n, o int32
	w = m.G0
	b = w - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(b))) = 3926247204440088280
	f = l2 & 63
	p = int32(uint32(l2) >> 6)
	if p == 0 {
	} else {
		q = p
		g = l1
		for {
			Fn8134(m, g, b)
			a = m.M
			r = q + -1
			if r != 0 {
				q = r
				g = g + 64
				continue
			}
			break
			break
		}
	}
	s = 0
	base.MemoryFill(m, b+32, s, int32(128))
	if f == s {
	} else {
		base.MemoryCopy(m, b+32, l1+l2-f, f)
	}
	t = b + 32
	x = 128
	*(*uint8)(unsafe.Add(a, uint32(t+f))) = uint8(x)
	if 55 < uint32(f) {
		u = 120
	} else {
		u = 56
	}
	v = int32(uint32(l2) >> 5)
	*(*int64)(unsafe.Add(a, uint32(t+u))) = base.I64_extend_i32_u(int32(uint32(l2)>>21)&255|l2<<27|v&65280|l2<<11&16711680)<<32 | base.I64_extend_i32_u(v&117440512)
	Fn8134(m, b+32, b)
	a = m.M
	if uint32(f) < 56 {
	} else {
		Fn8134(m, b+96, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = 16
	e = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((h^base.I32_rotr(h, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(h, c)
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((i^base.I32_rotr(i, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(i, c)
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((j^base.I32_rotr(j, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(j, c)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((k^base.I32_rotr(k, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(k, c)
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((l^base.I32_rotr(l, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(l, c)
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((n^base.I32_rotr(n, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(n, c)
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((o^base.I32_rotr(o, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(o, c)
	m.G0 = b + 160
	return
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, f, v, g, d, w, h, e, x, i, b, y, c, n, o, p int32
	var j, z, q, A, B, C, D, k, l, E, F, G, H, I, r int32
	var s, t int64
	u = l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	d = Fn12723(m, g)
	a = m.M
	if d == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if w&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), g)
a:
	if d == 0 {
		r = 0
		goto d
	}
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	e = Fn12723(m, h)
	a = m.M
	if e == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4))))
	if x&3 == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), h)
b:
	if e == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	b = Fn12723(m, i)
	a = m.M
	if b == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if y&3 == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), i)
c:
	if b != 0 {
		goto f
	}
	Fn12726(m, e)
	a = m.M
e:
	Fn12726(m, d)
	a = m.M
	return 0
g:
	Fn12726(m, e)
	a = m.M
	Fn12726(m, b)
	a = m.M
	Fn12726(m, d)
	a = m.M
	return 0
d:
	return r
f:
	c = Fn12723(m, 24)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	if f != 0 {
		goto h
	}
	s = 0
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	if f == 0 {
		o = n
		goto j
	}
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, d, l2, f)
k:
	o = f << 8
j:
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b+48))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b+40))) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(b+32))) = -4942790177982912921
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = 4
	z = *(*int32)(unsafe.Add(a, uint32(p+j)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(q+j)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_wrap_i64(t) ^ 1013904242
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b+j))) = D ^ -1150833019
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A ^ 1541459225
	k = 24
	*(*int32)(unsafe.Add(a, uint32(b+k))) = C ^ 528734635
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z ^ -1694144372
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b+l))) = B ^ 1359893119
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = E<<(uint(k)%32) | F<<(uint(l)%32) ^ base.I32_wrap_i64(int64(uint64(t)>>32)) ^ -1521486534
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G<<(uint(l)%32) | (o | H) | I<<(uint(k)%32) ^ 1779033703
	r = c
	goto d
h:
	s = 64
	goto i
}
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, N, R, O, Q, k, am, S, T, an, U, V, W, j, X, Y int32
	var v, Z, aa, ab, ac, P, ad, b, ae, af, u, ag, ah, ai, aj, ak int32
	var w, av, ao, aw, x, ap, ax, l, ay, az, aq, al, aA, aB, ar, aC int32
	var as, aD, at, aE int32
	var y, z, A, B, C, D, n, o, p, q, r, s, t, E, F, G int64
	var H, I, J, K, L, c, d, e, f, g, h, i, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	_ = aA
	au = m.G0
	N = au - 16
	m.G0 = N
	switch l0 & 255 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11, 13:
		goto a
	case 12:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1070
	*(*int32)(unsafe.Add(a, uint32(N))) = 16961410
	ay = *(*int32)(unsafe.Add(a, _consts[53]))
	az = m.G0
	aq = 16
	al = az - aq
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = N
	aA = Fn12717(m, ay, 17054609, N)
	a = m.M
	m.G0 = al + aq
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = N + 16
	return
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	ar = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l1+ar)))
	*(*int32)(unsafe.Add(a, uint32(l2+ar))) = aC
	as = 8
	aD = *(*int32)(unsafe.Add(a, uint32(l1+as)))
	*(*int32)(unsafe.Add(a, uint32(l2+as))) = aD
	at = 12
	aE = *(*int32)(unsafe.Add(a, uint32(l1+at)))
	*(*int32)(unsafe.Add(a, uint32(l2+at))) = aE
	goto a
m:
	ap = 64
	ax = m.G0
	l = ax - ap
	m.G0 = l
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = bb
	base.MemoryCopy(m, l2, l, ap)
	Fn8214(m, l, 64)
	a = m.M
	m.G0 = l + 64
	goto a
l:
	ao = 32
	aw = m.G0
	x = aw - ao
	m.G0 = x
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(x))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = a3
	base.MemoryCopy(m, l2, x, ao)
	Fn8214(m, x, 32)
	a = m.M
	m.G0 = x + 32
	goto a
k:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l2))) = aS
	goto a
j:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	goto a
i:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l2))) = aI
	goto a
h:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l2))) = aF
	goto a
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	F = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	G = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	H = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	I = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	J = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	K = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	*(*int64)(unsafe.Add(a, uint32(l2))) = L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	goto a
f:
	y = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	z = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	A = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	B = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	C = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = 56
	o = 65280
	p = 40
	q = 16711680
	r = 24
	s = 4278190080
	t = 8
	*(*int64)(unsafe.Add(a, uint32(l2))) = D<<(uint(n)%64) | D&o<<(uint(p)%64) | (D&q<<(uint(r)%64) | D&s<<(uint(t)%64)) | (int64(uint64(D)>>(uint(t)%64))&s | int64(uint64(D)>>(uint(r)%64))&q | (int64(uint64(D)>>(uint(p)%64))&o | int64(uint64(D)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = C<<(uint(n)%64) | C&o<<(uint(p)%64) | (C&q<<(uint(r)%64) | C&s<<(uint(t)%64)) | (int64(uint64(C)>>(uint(t)%64))&s | int64(uint64(C)>>(uint(r)%64))&q | (int64(uint64(C)>>(uint(p)%64))&o | int64(uint64(C)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = B<<(uint(n)%64) | B&o<<(uint(p)%64) | (B&q<<(uint(r)%64) | B&s<<(uint(t)%64)) | (int64(uint64(B)>>(uint(t)%64))&s | int64(uint64(B)>>(uint(r)%64))&q | (int64(uint64(B)>>(uint(p)%64))&o | int64(uint64(B)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = A<<(uint(n)%64) | A&o<<(uint(p)%64) | (A&q<<(uint(r)%64) | A&s<<(uint(t)%64)) | (int64(uint64(A)>>(uint(t)%64))&s | int64(uint64(A)>>(uint(r)%64))&q | (int64(uint64(A)>>(uint(p)%64))&o | int64(uint64(A)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = z<<(uint(n)%64) | z&o<<(uint(p)%64) | (z&q<<(uint(r)%64) | z&s<<(uint(t)%64)) | (int64(uint64(z)>>(uint(t)%64))&s | int64(uint64(z)>>(uint(r)%64))&q | (int64(uint64(z)>>(uint(p)%64))&o | int64(uint64(z)>>(uint(n)%64))))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y<<(uint(n)%64) | y&o<<(uint(p)%64) | (y&q<<(uint(r)%64) | y&s<<(uint(t)%64)) | (int64(uint64(y)>>(uint(t)%64))&s | int64(uint64(y)>>(uint(r)%64))&q | (int64(uint64(y)>>(uint(p)%64))&o | int64(uint64(y)>>(uint(n)%64))))
	goto a
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = 8
	ae = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	af = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	u = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = -16711936
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((ak^base.I32_rotr(ak, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ak, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = int32(uint32((aj^base.I32_rotr(aj, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(aj, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = int32(uint32((ai^base.I32_rotr(ai, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ai, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = int32(uint32((ah^base.I32_rotr(ah, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ah, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = int32(uint32((ag^base.I32_rotr(ag, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ag, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = int32(uint32((af^base.I32_rotr(af, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(af, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = int32(uint32((ae^base.I32_rotr(ae, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ae, b)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = int32(uint32((ad^base.I32_rotr(ad, u))&w)>>(uint(b)%32)) ^ base.I32_rotr(ad, b)
	goto a
d:
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = 8
	X = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	v = 16
	Z = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = -16711936
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((ac^base.I32_rotr(ac, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(ac, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = int32(uint32((ab^base.I32_rotr(ab, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(ab, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = int32(uint32((aa^base.I32_rotr(aa, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(aa, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = int32(uint32((Z^base.I32_rotr(Z, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(Z, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = int32(uint32((Y^base.I32_rotr(Y, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(Y, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = int32(uint32((X^base.I32_rotr(X, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(X, j)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = int32(uint32((W^base.I32_rotr(W, v))&P)>>(uint(j)%32)) ^ base.I32_rotr(W, j)
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = 16
	Q = -16711936
	k = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((R^base.I32_rotr(R, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(R, k)
	am = 4
	S = *(*int32)(unsafe.Add(a, uint32(l1+am)))
	*(*int32)(unsafe.Add(a, uint32(l2+am))) = int32(uint32((S^base.I32_rotr(S, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(S, k)
	T = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	*(*int32)(unsafe.Add(a, uint32(l2+k))) = int32(uint32((T^base.I32_rotr(T, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(T, k)
	an = 12
	U = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	*(*int32)(unsafe.Add(a, uint32(l2+an))) = int32(uint32((U^base.I32_rotr(U, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(U, k)
	V = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	*(*int32)(unsafe.Add(a, uint32(l2+O))) = int32(uint32((V^base.I32_rotr(V, O))&Q)>>(uint(k)%32)) ^ base.I32_rotr(V, k)
	goto a
	goto a
}
func Fn8490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var q, f, r, g, a, p, b, s, z, A, B, C, t, u, k, D int32
	var E, l, F, G, v, w, n, H, I, o, J, K, x, h, i, c int32
	var e, y, j int32
	q = l2 - l1
	if q&1 != 0 {
		goto f
	}
	f = l2
g:
	r = f - l1
	if r < 2 {
		goto h
	}
	g = 0
	a = l1
	p = r
	b = g
i:
	s = int32(*(*uint8)(unsafe.Add(d, uint32(a+1))))
	switch s + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		h = a
		i = g
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto j
	default:
	}
	if s != 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	B = int32(*(*uint8)(unsafe.Add(d, uint32(l0+72+A))))
	switch B {
	case 0, 1, 8:
		h = a
		i = g
		goto b
	case 2:
		goto k
	default:
	case 4:
		goto l
	case 6:
		goto m
	case 7:
		goto e
	}
d:
	c = a + 2
	e = b
a:
	y = f - c
	if 1 < y {
		a = c
		p = y
		b = e
		goto i
	}
h:
	j = -1
c:
	return j
f:
	f = l1 + q&-2
	goto g
n:
	c = x
	e = b + -1
	goto a
b:
	*(*int32)(unsafe.Add(d, uint32(l3))) = h
	return i
l:
	v = -1
	w = 2
	n = a + w
	if f-n < w {
		j = v
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if H == 0 {
		goto o
	}
	c = n
	e = b
	goto a
k:
	t = -1
	u = 2
	k = a + u
	if f-k < u {
		j = t
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if D == 0 {
		goto p
	}
	c = k
	e = b
	goto a
e:
	if 4 <= uint32(p) {
		goto q
	}
	return -2
j:
	z = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if 253 < uint32(z) {
		h = a
		i = g
		goto b
	}
	goto d
m:
	if p == 2 {
		return -2
	}
	c = a + 3
	e = b
	goto a
q:
	C = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if C&252 != 220 {
		h = a
		i = g
		goto b
	}
	c = a + 4
	e = b
	goto a
p:
	E = int32(*(*uint8)(unsafe.Add(d, uint32(k))))
	if E != 33 {
		c = k
		e = b
		goto a
	}
	l = a + 4
	if f-l < 2 {
		j = t
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(d, uint32(a+5))))
	if F != 0 {
		c = l
		e = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if G != 91 {
		c = l
		e = b
		goto a
	}
	c = a + 6
	e = b + 1
	goto a
o:
	I = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if I != 93 {
		c = n
		e = b
		goto a
	}
	o = a + 4
	if f-o < 2 {
		j = v
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(a+5))))
	if J != 0 {
		c = o
		e = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if K != 62 {
		c = o
		e = b
		goto a
	}
	x = a + 6
	if b != 0 {
		goto n
	}
	h = x
	i = 42
	goto b
}
func Fn8518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var q, f, r, g, a, p, b, s, z, A, B, C, t, u, k, D int32
	var E, l, F, G, v, w, n, H, I, o, J, K, x, h, i, c int32
	var e, y, j int32
	q = l2 - l1
	if q&1 != 0 {
		goto f
	}
	f = l2
g:
	r = f - l1
	if r < 2 {
		goto h
	}
	g = 0
	a = l1
	p = r
	b = g
i:
	s = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	switch s + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		h = a
		i = g
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto j
	default:
	}
	if s != 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(a+1))))
	B = int32(*(*uint8)(unsafe.Add(d, uint32(l0+72+A))))
	switch B {
	case 0, 1, 8:
		h = a
		i = g
		goto b
	case 2:
		goto k
	default:
	case 4:
		goto l
	case 6:
		goto m
	case 7:
		goto e
	}
d:
	c = a + 2
	e = b
a:
	y = f - c
	if 1 < y {
		a = c
		p = y
		b = e
		goto i
	}
h:
	j = -1
c:
	return j
f:
	f = l1 + q&-2
	goto g
n:
	c = x
	e = b + -1
	goto a
b:
	*(*int32)(unsafe.Add(d, uint32(l3))) = h
	return i
l:
	v = -1
	w = 2
	n = a + w
	if f-n < w {
		j = v
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	if H == 0 {
		goto o
	}
	c = n
	e = b
	goto a
k:
	t = -1
	u = 2
	k = a + u
	if f-k < u {
		j = t
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(k))))
	if D == 0 {
		goto p
	}
	c = k
	e = b
	goto a
e:
	if 4 <= uint32(p) {
		goto q
	}
	return -2
j:
	z = int32(*(*uint8)(unsafe.Add(d, uint32(a+1))))
	if 253 < uint32(z) {
		h = a
		i = g
		goto b
	}
	goto d
m:
	if p == 2 {
		return -2
	}
	c = a + 3
	e = b
	goto a
q:
	C = int32(*(*uint8)(unsafe.Add(d, uint32(a+2))))
	if C&252 != 220 {
		h = a
		i = g
		goto b
	}
	c = a + 4
	e = b
	goto a
p:
	E = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if E != 33 {
		c = k
		e = b
		goto a
	}
	l = a + 4
	if f-l < 2 {
		j = t
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if F != 0 {
		c = l
		e = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(d, uint32(a+5))))
	if G != 91 {
		c = l
		e = b
		goto a
	}
	c = a + 6
	e = b + 1
	goto a
o:
	I = int32(*(*uint8)(unsafe.Add(d, uint32(a+3))))
	if I != 93 {
		c = n
		e = b
		goto a
	}
	o = a + 4
	if f-o < 2 {
		j = v
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if J != 0 {
		c = o
		e = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(a+5))))
	if K != 62 {
		c = o
		e = b
		goto a
	}
	x = a + 6
	if b != 0 {
		goto n
	}
	h = x
	i = 42
	goto b
}
func Fn8692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, g, t, c, u, o, v, w, x, y, z, A, B, p, C int32
	var l, D, E, F, G, n, h, H, d, I, J, K, L, N, O, P int32
	var Q, R, S, i, T, q, r, U, j, V, e, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, k int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	s = m.G0
	b = s - 160
	m.G0 = b
	g = b + 8
	t = m.G0
	c = t - 16
	m.G0 = c
	switch l4 + -7 {
	case 0:
		goto k
	default:
	case 5:
		goto l
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn9351(m, b+16, 17052175, c+8)
	a = m.M
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
a:
	m.G0 = c + 16
	p = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != p {
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	k = p
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.G0 = b + 160
	return
n:
	B = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(B)
	goto a
l:
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l3+8))))
	if af^7162257679030446445|(ag^1935961711) == 0 {
		goto n
	}
	goto h
k:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = l3 + 3
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if u^946828137|(v^825243192) == 0 {
		w = 0
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if x^1868785011|(y^1935961711) != 0 {
		goto h
	}
	z = 256
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(z)
	goto a
o:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l != 0 {
		n = l
		goto c
	}
	switch l2 + -5 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+128)
	Fn8591(m, b+148, 17052008, b+136)
	a = m.M
	i = Fn12723(m, 12)
	a = m.M
	if i == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	al = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(i))) = al
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578024
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(q)
	k = r
	goto b
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
	k = 0
	goto b
j:
	ao = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	k = 1
	goto b
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	j = b + 88
	V = m.G0
	e = V - 16
	m.G0 = e
	switch l8 + -4 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l8
	*(*int32)(unsafe.Add(a, uint32(e))) = l7
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn9351(m, b+96, 17052087, e+8)
	a = m.M
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
e:
	m.G0 = e + 16
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ad == 0 {
		goto r
	}
	f = b + 88
	goto j
c:
	h = b + 48
	H = m.G0
	d = H - 16
	m.G0 = d
	switch l6 + -3 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	case 3:
		goto y
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(d))) = l5
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn9351(m, b+56, 17051928, d+8)
	a = m.M
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
g:
	m.G0 = d + 16
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if S == 0 {
		goto s
	}
	f = b + 48
	goto j
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if F^1634692198|(G^116) != 0 {
		goto i
	}
	n = 1
	goto c
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if D^946828137|(E^825243192) != 0 {
		goto i
	}
	n = 0
	goto c
z:
	R = 512
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	goto g
w:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l5+2))))
	if (O^25960|(P^120))&65535 == 0 {
		goto z
	}
	goto f
y:
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l5+4))))
	if K^1702060386|(L^13366) != 0 {
		goto f
	}
	N = 256
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(N)
	goto g
x:
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	if I != 946238581 {
		goto f
	}
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(J)
	goto g
A:
	ac = 512
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ac)
	goto e
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l7)))
	aa = *(*int32)(unsafe.Add(a, uint32(l7+3)))
	if Z^1769108595|(aa^1936158313) == 0 {
		goto A
	}
	goto d
v:
	am = *(*int64)(unsafe.Add(a, uint32(l7)))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(l7+8))))
	if am^8389750308618530659|(an^115) != 0 {
		goto d
	}
	Y = 256
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Y)
	goto e
t:
	W = *(*int32)(unsafe.Add(a, uint32(l7)))
	if W != 1819047278 {
		goto d
	}
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(X)
	goto e
}
func Fn8809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, b, r, ab, ac, ad, ae, k, s, A, af, B, C, D, E, F int32
	var G, ag, t, u, H, I, J, ah, ai, aj, ak, g, c, al, d, am int32
	var an, K, L, l, N, O, P, v, f, n, w, x, ao, ap, aq, ar int32
	var Q, R, as, S, at, T, U, V, o, j, h, au, av, W, p, X int32
	var Y, aw, ax, ay, i, q, y, az, aA, aB, z, aC, e, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, Z int64
	_, _ = af, az
	aa = m.G0
	b = aa - 128
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	if r <= -1 {
		goto h
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = r + 1
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ac == ab {
		goto i
	}
	ad = 0
	ae = m.G0
	k = ae - 16
	m.G0 = k
	s = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if s == 1 {
		goto j
	}
	A = s
k:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(A)
	if s != 1 {
		goto a
	}
	af = 0
	B = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(B)
	if B == C {
		goto l
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	if E == D {
		goto m
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[124]))
	ag = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[125])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[123])) = F
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(F)
	t = D
n:
	u = *(*int32)(unsafe.Add(a, uint32(G+t)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	if I != 0 {
		goto d
	}
	Fn2144(m, u)
	a = m.M
d:
	J = t + 4
	if E<<2 != J {
		t = J
		goto n
	}
	if ag == 0 {
		goto a
	}
	Fn12725(m, G)
	a = m.M
a:
	m.G0 = k + 16
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn8609(m, b+88, 19595300, l1, l2, b+12, 1)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if aE != 1 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = ak
	j = aj
	h = ai
b:
	if o != 1 {
		goto p
	}
	if j != 0 {
		goto q
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	W = av + 88
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	if p == au {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	y = 0
e:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = aA + -1
	m.G0 = b + 128
	return y
r:
	aC = m.G0
	e = aC - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19759420
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = m.G0
	z = aB - 16
	m.G0 = z
	if r != -1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, z+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = ad
	goto k
m:
	ah = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(ah)
	goto a
l:
	Fn10203(m, k+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = S
	y = q
	goto e
o:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto r
	}
	c = b + 88
	al = m.G0
	d = al - 48
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if an&16 != 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = K + 1
v:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
w:
	l = Fn12722(m, 8)
	a = m.M
	if l == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	x = O
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.G0 = d + 48
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		goto y
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	Fn8641(m, b+24, 20110394, 7, b+56)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = ar
	j = aq
	h = ap
	goto b
z:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	P = Fn3114(m, g, d+44)
	a = m.M
	if P == 0 {
		Fn8616(m, d+8)
		a = m.M
		aF = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF
		v = d + 16
		aG = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(v)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aI
		x = 1
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if f != 0 {
		goto A
	}
	w = 1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	x = 0
	goto f
A:
	n = Fn12722(m, f)
	a = m.M
	if n == 0 {
		goto z
	}
	if f == 0 {
		w = n
		goto g
	}
	base.MemoryCopy(m, n, P, f)
	w = n
	goto g
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = Z
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn8599(m, b+88, as, l0)
	a = m.M
	S = base.I32_wrap_i64(Z)
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at != 1 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		o = V
		j = U
		h = T
		goto b
	}
	Fn12726(m, R)
	a = m.M
	o = V
	j = U
	h = T
	goto b
p:
	ay = m.G0
	i = ay - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(i))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16780778, i+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn8567(m, j, aw, ax)
	a = m.M
	y = 0
	goto e
s:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, h, o, p, q, r, H, c, i, s, t, I, J, u, K int32
	var j, f, v, w, x, k, y, l, z, e, L, d, A, g, N, B int32
	var n, C, D, E int32
	var F, O, P, Q, R, S, T int64
	G = m.G0
	b = G - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(o) < uint32(q) {
		goto c
	}
	r = q
d:
	if uint32(r) <= uint32(h) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = *(*int32)(unsafe.Add(a, uint32(H+h<<2)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		t = i
		goto f
	}
	s = i + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = s
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h + 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&4 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < u {
		j = t
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = u + 1
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	j = K
h:
	if 1073741823 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
i:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(v)
	n = w
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
k:
	m.G0 = b + 48
	return
l:
	E = 16
	e = b + E
	L = m.G0
	d = L - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	F = base.I64_extend_i32_u(int32(4630)) << 32
	A = 12
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F | base.I64_extend_i32_u(d+A)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F | base.I64_extend_i32_u(d+8)
	Fn8591(m, d+36, 16778685, d+E)
	a = m.M
	g = Fn12722(m, A)
	a = m.M
	if g != 0 {
		goto m
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto k
c:
	r = o
	goto d
g:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x != 2 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
n:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	n = 0
	goto a
p:
	n = 1
	goto a
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(B)
	m.G0 = d + 48
	goto p
}
func Fn8973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, c, W, X, v, d, Y, Z, w, n, x, y, z, o, p, A int32
	var B, q, r, aa, ab, C, ac, ad, ae, e, D, E, i, F, G, s int32
	var af, ag, H, ah, ai, aj, f, I, J, j, K, L, t, ak, k, l int32
	var al, am, N, g, O, P, Q, R, u, S, an, T, ao, b, U, ap int32
	var h int32
	V = m.G0
	c = V - 48
	m.G0 = c
	W = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if W == 3 {
		w = 20514912
		goto h
	}
	X = m.G0
	v = 16
	d = X - v
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8573(m, c+8, 20514872, 4618, 19579947, 36, d+4)
	a = m.M
	m.G0 = d + v
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = Z
h:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == -1 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < r {
		goto l
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ab, 16907809)
	a = m.M
	e = aa
a:
	if e == 0 {
		goto m
	}
	if B == 0 {
		i = e
		goto b
	}
	Fn12726(m, q)
	a = m.M
	i = e
b:
	if z != 0 {
		s = z
		goto e
	}
	F = 20198636
	G = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < G {
		s = F
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = G + 1
	s = F
e:
	if A == -1 {
		goto n
	}
	if -1 < o {
		goto o
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ag, 16907809)
	a = m.M
	f = af
c:
	if f == 0 {
		goto p
	}
	if A == 0 {
		j = f
		goto d
	}
	Fn12726(m, p)
	a = m.M
	j = f
d:
	if y != 0 {
		t = y
		goto f
	}
	K = 20198636
	L = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < L {
		t = K
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = L + 1
	t = K
f:
	ak = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	if l == ak {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))) = am + -1
	Fn2197(m, l)
	a = m.M
	g = l
r:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	base.MemoryFill(m, g+16, int32(0), int32(16))
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = g + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = u
	S = g + -4
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | an&3
	T = O + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	b = g
s:
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = c + 48
		return
	}
	Fn8544(m, 19763332)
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
m:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	U = 16
	ap = m.G0
	h = ap - U
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(h))) = 19579947
	Fn11408(m, c+U)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8594(m, 16963262, h+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = 20198636
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < E {
		i = D
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = E + 1
	i = D
	goto b
l:
	if q != 0 {
		C = 0
		ac = Fn3050(m, q, r, 1, C, C)
		a = m.M
		e = ac
		goto a
	}
	if r == 0 {
		e = 20275416
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ae, 16907861)
	a = m.M
	e = ad
	goto a
n:
	I = 20198636
	J = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < J {
		j = I
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = J + 1
	j = I
	goto d
o:
	if p != 0 {
		H = 0
		ah = Fn3050(m, p, o, 1, H, H)
		a = m.M
		f = ah
		goto c
	}
	if o == 0 {
		f = 20275416
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aj, 16907861)
	a = m.M
	f = ai
	goto c
g:
	b = 0
	goto s
q:
	N = Fn4222(m, 20216096, 4)
	a = m.M
	if N != 0 {
		g = N
		goto r
	}
	goto g
	goto g
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, i, j, r, s, k, l, e, f, g, n, d, t, c int32
	var o, u, p int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	i = l1 & 255
	if 8 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&267 != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn8720(m, l4, j, -1)
	a = m.M
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	k = s + 1
	l = 255
	if uint32(k) < uint32(l) {
		goto e
	}
	e = l
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(e)
	if uint32(e) < 50 {
		goto g
	}
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 19598721
	n = 36
	d = f
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	Fn8999(m, l0, b)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9613(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(c))) = 19598721
	if h&1 != 0 {
		goto n
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	Fn8999(m, l0, b)
	a = m.M
	goto a
g:
	Fn9613(m, l0, l1, l2, l3, l4)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	u = o - base.B2i32(o != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(u)
	Fn8793(m, l4, j, -1)
	a = m.M
	goto a
j:
	Fn9023(m, l0, l3, 19577860, 3)
	a = m.M
	Fn12726(m, d)
	a = m.M
	goto a
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	if uint32(t) < 49 {
		goto l
	}
	c = Fn12723(m, 8)
	a = m.M
	if c != 0 {
		goto m
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn12723(m, 8)
	a = m.M
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 19581864
	n = 41
	d = g
	goto i
e:
	e = k
	goto f
n:
	Fn9023(m, l0, l3, 19577860, 3)
	a = m.M
	Fn12726(m, c)
	a = m.M
	goto a
	goto a
}
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, z, an, h, P, Q, R, d, S, ao, A, ap, j, l, T int32
	var B, r, C, aq, ar, as, at, U, V, au, av, W, X, aw, f, D int32
	var n, E, Y, ax, ay, Z, k, aa, s, az, t, ab, aA, F, aB, aC int32
	var aD, ac, aE, aF, o, ad, G, e, u, v, w, ae, aG, aH, H, aI int32
	var I, af, ag, aJ, x, J, ah, aK, K, aL, L, aM, N, p, y, aN int32
	var ai, q, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, i int32
	var aY, aZ, g, c, O, aj, a0, ak, a1, a2, al int64
	am = m.G0
	b = am - 80
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	o = b + 12
	if l3 == 0 {
		goto i
	}
	ad = l3 + -7
	if uint32(l3) < uint32(ad) {
		goto o
	}
	G = ad
p:
	e = 0
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	v = base.I32_extend8_s(u)
	if v < 0 {
		goto r
	}
	if ((l2+3)&-4-l2-e)&3 != 0 {
		goto s
	}
	if uint32(G) <= uint32(e) {
		p = e
		goto j
	}
	w = e
t:
	ae = l2 + w
	aG = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if (aG|aH)&-2139062144 != 0 {
		p = w
		goto j
	}
	H = w + 8
	if uint32(H) < uint32(G) {
		w = H
		goto t
	}
	p = H
j:
	if uint32(l3) <= uint32(p) {
		q = p
		goto c
	}
	y = p
u:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l2+y))))
	if aN < 0 {
		q = y
		goto c
	}
	ai = y + 1
	if l3 != ai {
		y = ai
		goto u
	}
i:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO != 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9023(m, l0, l4, aP, aQ)
	a = m.M
b:
	m.G0 = b + 80
	return
k:
	aX = m.G0
	i = aX - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 79
	al = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(al)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(al)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = b + 56
	X = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 4294967296
	if l3 == X {
		goto x
	}
	D = 1
	Fn8631(m, f+4, 0, l3<<(uint(D)%32), D, D)
	a = m.M
x:
	n = l2
	E = -1
y:
	if E == -1 {
		goto z
	}
	Z = n
	k = E
	aa = -1
A:
	if uint32(k) < 128 {
		goto B
	}
	s = 2
C:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) <= uint32(az-t) {
		goto D
	}
	ab = 1
	Fn8631(m, f+4, t, s, ab, ab)
	a = m.M
D:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = aA + t
	if 127 < uint32(k) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(k)
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + t
	n = Z
	E = aa
	goto y
m:
	z = b + 56
	an = m.G0
	h = an - 32
	m.G0 = h
	P = 3
	Q = base.I32_div_u_s(l3, P)
	R = Q << 2
	if l3-Q*P != 0 {
		goto G
	}
	d = R
H:
	if d <= -1 {
		goto I
	}
	if d != 0 {
		goto J
	}
	S = 1
	ao = Fn9200(m, l2, l3, S, 0)
	a = m.M
	j = ao
	l = S
K:
	if uint32(d) < uint32(j) {
		goto L
	}
	T = 0
	B = (T - j) & 3
	if B == T {
		goto e
	}
	r = d - j
	if d == j {
		goto f
	}
	C = l + j
	aq = 61
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aq)
	if B == 1 {
		goto e
	}
	if r == 1 {
		goto f
	}
	ar = 61
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(ar)
	if B == 2 {
		goto e
	}
	if r == 2 {
		goto f
	}
	as = 61
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(as)
e:
	Fn8838(m, h+12, l, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if at == 1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	m.G0 = h + 32
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9023(m, l0, l4, V, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto b
	}
	Fn12726(m, V)
	a = m.M
	goto b
M:
	aY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	U = 12
	Fn8600(m, 19580288, U, h+U, 19580272, 19580300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8611(m, r, r, 19578168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8618(m, j, d, d, 19578184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d = R + 4
	goto H
J:
	A = Fn12727(m, d, 1)
	a = m.M
	if A == 0 {
		goto N
	}
	ap = Fn9200(m, l2, l3, A, d)
	a = m.M
	j = ap
	l = A
	goto K
O:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9023(m, l0, l4, ac, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto b
	}
	Fn12726(m, ac)
	a = m.M
	goto b
P:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aD
	aZ = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(W))) = aZ
	m.G0 = f + 16
	goto O
z:
	if n == l2+l3 {
		goto P
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Y&15)+uint32(_consts[130]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>4))+uint32(_consts[130]))))
	Z = n + 1
	k = ay
	aa = ax
	goto A
B:
	s = 1
	goto C
E:
	aB = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(aB)
	aC = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aC)
	goto F
o:
	G = 0
	goto p
c:
	if uint32(q) < uint32(l3) {
		e = q
		goto q
	}
	goto i
s:
	q = e + 1
	goto c
r:
	g = 1103806595072
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[131]))))
	switch aI + -2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto v
g:
	q = N + 1
	goto c
d:
	L = e + 2
	if uint32(l3) <= uint32(L) {
		c = 0
		goto a
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(l2+L))))
	if aM <= -65 {
		N = L
		goto g
	}
	c = 2203318222848
	goto a
T:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l2+ag))))
	switch u + -240 {
	case 0:
		goto U
	default:
	case 4:
		goto V
	}
	if 2 < uint32((v+15)&255) {
		c = g
		goto a
	}
	if J < -64 {
		goto h
	}
	c = g
	goto a
W:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l2+af))))
	switch u + -224 {
	case 0:
		goto X
	default:
	case 13:
		goto Y
	}
	if uint32((v+31)&255) < 12 {
		goto Z
	}
	if v&-2 != -18 {
		c = g
		goto a
	}
	if x < -64 {
		goto d
	}
	c = g
	goto a
aa:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l2+I))))
	if -65 < aJ {
		c = g
		goto a
	}
	N = I
	goto g
S:
	ag = e + 1
	if uint32(ag) < uint32(l3) {
		goto T
	}
	c = 0
	goto a
R:
	af = e + 1
	if uint32(af) < uint32(l3) {
		goto W
	}
	c = 0
	goto a
Q:
	I = e + 1
	if uint32(I) < uint32(l3) {
		goto aa
	}
	c = 0
	goto a
Y:
	if -97 < x {
		c = g
		goto a
	}
	goto d
X:
	if x&-32 == -96 {
		goto d
	}
	c = g
	goto a
Z:
	if x < -64 {
		goto d
	}
	c = g
	goto a
h:
	ah = e + 2
	if uint32(ah) < uint32(l3) {
		goto ab
	}
	c = 0
	goto a
V:
	if -113 < J {
		c = g
		goto a
	}
	goto h
U:
	if uint32((J+112)&255) < 48 {
		goto h
	}
	c = g
	goto a
ab:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l2+ah))))
	if !(aK <= -65) {
		c = 2203318222848
		goto a
	}
	K = e + 3
	if uint32(l3) <= uint32(K) {
		c = 0
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l2+K))))
	if aL < -64 {
		N = K
		goto g
	}
	c = 3302829850624
	goto a
w:
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aj = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aj
	if O&aj == 0 {
		goto ac
	}
	a0 = int64(uint64(O) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a0)
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4630))<<(uint(ak)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4662))<<(uint(ak)%64) | base.I64_extend_i32_u(b+48)
	aR = Fn8682(m, b+36, 19618064, 16777511, b+56)
	a = m.M
	if aR != 0 {
		goto k
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+56)
	Fn8591(m, b+36, 16780778, b+48)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, aV)
		a = m.M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+24)
	aS = Fn8682(m, b+36, 19618064, 16777560, b+56)
	a = m.M
	if aS != 0 {
		goto k
	}
	goto l
	goto l
}
func Fn9047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, i, j, r, s, k, l, e, f, g, n, d, t, c int32
	var o, u, p int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	i = l1 & 255
	if 8 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&267 != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn8720(m, l4, j, -1)
	a = m.M
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	k = s + 1
	l = 255
	if uint32(k) < uint32(l) {
		goto e
	}
	e = l
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(e)
	if uint32(e) < 50 {
		goto g
	}
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 19598721
	n = 36
	d = f
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	Fn8999(m, l0, b)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9606(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(c))) = 19598721
	if h&1 != 0 {
		goto n
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	Fn8999(m, l0, b)
	a = m.M
	goto a
g:
	Fn9606(m, l0, l1, l2, l3, l4)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	u = o - base.B2i32(o != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(u)
	Fn8793(m, l4, j, -1)
	a = m.M
	goto a
j:
	Fn9052(m, l0, l3, 19577860, 3)
	a = m.M
	Fn12726(m, d)
	a = m.M
	goto a
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	if uint32(t) < 49 {
		goto l
	}
	c = Fn12723(m, 8)
	a = m.M
	if c != 0 {
		goto m
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn12723(m, 8)
	a = m.M
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 19581864
	n = 41
	d = g
	goto i
e:
	e = k
	goto f
n:
	Fn9052(m, l0, l3, 19577860, 3)
	a = m.M
	Fn12726(m, c)
	a = m.M
	goto a
	goto a
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, z, an, h, P, Q, R, d, S, ao, A, ap, j, l, T int32
	var B, r, C, aq, ar, as, at, U, V, au, av, W, X, aw, f, D int32
	var n, E, Y, ax, ay, Z, k, aa, s, az, t, ab, aA, F, aB, aC int32
	var aD, ac, aE, aF, o, ad, G, e, u, v, w, ae, aG, aH, H, aI int32
	var I, af, ag, aJ, x, J, ah, aK, K, aL, L, aM, N, p, y, aN int32
	var ai, q, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, i int32
	var aY, aZ, g, c, O, aj, a0, ak, a1, a2, al int64
	am = m.G0
	b = am - 80
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	o = b + 12
	if l3 == 0 {
		goto i
	}
	ad = l3 + -7
	if uint32(l3) < uint32(ad) {
		goto o
	}
	G = ad
p:
	e = 0
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	v = base.I32_extend8_s(u)
	if v < 0 {
		goto r
	}
	if ((l2+3)&-4-l2-e)&3 != 0 {
		goto s
	}
	if uint32(G) <= uint32(e) {
		p = e
		goto j
	}
	w = e
t:
	ae = l2 + w
	aG = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if (aG|aH)&-2139062144 != 0 {
		p = w
		goto j
	}
	H = w + 8
	if uint32(H) < uint32(G) {
		w = H
		goto t
	}
	p = H
j:
	if uint32(l3) <= uint32(p) {
		q = p
		goto c
	}
	y = p
u:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l2+y))))
	if aN < 0 {
		q = y
		goto c
	}
	ai = y + 1
	if l3 != ai {
		y = ai
		goto u
	}
i:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO != 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9052(m, l0, l4, aP, aQ)
	a = m.M
b:
	m.G0 = b + 80
	return
k:
	aX = m.G0
	i = aX - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 79
	al = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(al)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(al)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = b + 56
	X = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 4294967296
	if l3 == X {
		goto x
	}
	D = 1
	Fn8631(m, f+4, 0, l3<<(uint(D)%32), D, D)
	a = m.M
x:
	n = l2
	E = -1
y:
	if E == -1 {
		goto z
	}
	Z = n
	k = E
	aa = -1
A:
	if uint32(k) < 128 {
		goto B
	}
	s = 2
C:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) <= uint32(az-t) {
		goto D
	}
	ab = 1
	Fn8631(m, f+4, t, s, ab, ab)
	a = m.M
D:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = aA + t
	if 127 < uint32(k) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(k)
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + t
	n = Z
	E = aa
	goto y
m:
	z = b + 56
	an = m.G0
	h = an - 32
	m.G0 = h
	P = 3
	Q = base.I32_div_u_s(l3, P)
	R = Q << 2
	if l3-Q*P != 0 {
		goto G
	}
	d = R
H:
	if d <= -1 {
		goto I
	}
	if d != 0 {
		goto J
	}
	S = 1
	ao = Fn9200(m, l2, l3, S, 0)
	a = m.M
	j = ao
	l = S
K:
	if uint32(d) < uint32(j) {
		goto L
	}
	T = 0
	B = (T - j) & 3
	if B == T {
		goto e
	}
	r = d - j
	if d == j {
		goto f
	}
	C = l + j
	aq = 61
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aq)
	if B == 1 {
		goto e
	}
	if r == 1 {
		goto f
	}
	ar = 61
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(ar)
	if B == 2 {
		goto e
	}
	if r == 2 {
		goto f
	}
	as = 61
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(as)
e:
	Fn8838(m, h+12, l, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if at == 1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	m.G0 = h + 32
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9052(m, l0, l4, V, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto b
	}
	Fn12726(m, V)
	a = m.M
	goto b
M:
	aY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	U = 12
	Fn8600(m, 19580288, U, h+U, 19580272, 19580300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8611(m, r, r, 19578168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8618(m, j, d, d, 19578184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d = R + 4
	goto H
J:
	A = Fn12727(m, d, 1)
	a = m.M
	if A == 0 {
		goto N
	}
	ap = Fn9200(m, l2, l3, A, d)
	a = m.M
	j = ap
	l = A
	goto K
O:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9052(m, l0, l4, ac, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto b
	}
	Fn12726(m, ac)
	a = m.M
	goto b
P:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aD
	aZ = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(W))) = aZ
	m.G0 = f + 16
	goto O
z:
	if n == l2+l3 {
		goto P
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Y&15)+uint32(_consts[130]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>4))+uint32(_consts[130]))))
	Z = n + 1
	k = ay
	aa = ax
	goto A
B:
	s = 1
	goto C
E:
	aB = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(aB)
	aC = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aC)
	goto F
o:
	G = 0
	goto p
c:
	if uint32(q) < uint32(l3) {
		e = q
		goto q
	}
	goto i
s:
	q = e + 1
	goto c
r:
	g = 1103806595072
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[131]))))
	switch aI + -2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto v
g:
	q = N + 1
	goto c
d:
	L = e + 2
	if uint32(l3) <= uint32(L) {
		c = 0
		goto a
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(l2+L))))
	if aM <= -65 {
		N = L
		goto g
	}
	c = 2203318222848
	goto a
T:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l2+ag))))
	switch u + -240 {
	case 0:
		goto U
	default:
	case 4:
		goto V
	}
	if 2 < uint32((v+15)&255) {
		c = g
		goto a
	}
	if J < -64 {
		goto h
	}
	c = g
	goto a
W:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l2+af))))
	switch u + -224 {
	case 0:
		goto X
	default:
	case 13:
		goto Y
	}
	if uint32((v+31)&255) < 12 {
		goto Z
	}
	if v&-2 != -18 {
		c = g
		goto a
	}
	if x < -64 {
		goto d
	}
	c = g
	goto a
aa:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l2+I))))
	if -65 < aJ {
		c = g
		goto a
	}
	N = I
	goto g
S:
	ag = e + 1
	if uint32(ag) < uint32(l3) {
		goto T
	}
	c = 0
	goto a
R:
	af = e + 1
	if uint32(af) < uint32(l3) {
		goto W
	}
	c = 0
	goto a
Q:
	I = e + 1
	if uint32(I) < uint32(l3) {
		goto aa
	}
	c = 0
	goto a
Y:
	if -97 < x {
		c = g
		goto a
	}
	goto d
X:
	if x&-32 == -96 {
		goto d
	}
	c = g
	goto a
Z:
	if x < -64 {
		goto d
	}
	c = g
	goto a
h:
	ah = e + 2
	if uint32(ah) < uint32(l3) {
		goto ab
	}
	c = 0
	goto a
V:
	if -113 < J {
		c = g
		goto a
	}
	goto h
U:
	if uint32((J+112)&255) < 48 {
		goto h
	}
	c = g
	goto a
ab:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l2+ah))))
	if !(aK <= -65) {
		c = 2203318222848
		goto a
	}
	K = e + 3
	if uint32(l3) <= uint32(K) {
		c = 0
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l2+K))))
	if aL < -64 {
		N = K
		goto g
	}
	c = 3302829850624
	goto a
w:
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aj = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aj
	if O&aj == 0 {
		goto ac
	}
	a0 = int64(uint64(O) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a0)
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4630))<<(uint(ak)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4662))<<(uint(ak)%64) | base.I64_extend_i32_u(b+48)
	aR = Fn8682(m, b+36, 19618064, 16777511, b+56)
	a = m.M
	if aR != 0 {
		goto k
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+56)
	Fn8591(m, b+36, 16780778, b+48)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, aV)
		a = m.M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+24)
	aS = Fn8682(m, b+36, 19618064, 16777560, b+56)
	a = m.M
	if aS != 0 {
		goto k
	}
	goto l
	goto l
}
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, i, j, r, s, k, l, e, f, g, n, d, t, c int32
	var o, u, p int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	i = l1 & 255
	if 8 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&267 != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn8720(m, l4, j, -1)
	a = m.M
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	k = s + 1
	l = 255
	if uint32(k) < uint32(l) {
		goto e
	}
	e = l
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(e)
	if uint32(e) < 50 {
		goto g
	}
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 19598721
	n = 36
	d = f
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	Fn8999(m, l0, b)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9596(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(c))) = 19598721
	if h&1 != 0 {
		goto n
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	Fn8999(m, l0, b)
	a = m.M
	goto a
g:
	Fn9596(m, l0, l1, l2, l3, l4)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	u = o - base.B2i32(o != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(u)
	Fn8793(m, l4, j, -1)
	a = m.M
	goto a
j:
	Fn9094(m, l0, l3, 19577860, 3)
	a = m.M
	Fn12726(m, d)
	a = m.M
	goto a
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	if uint32(t) < 49 {
		goto l
	}
	c = Fn12723(m, 8)
	a = m.M
	if c != 0 {
		goto m
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn12723(m, 8)
	a = m.M
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 19581864
	n = 41
	d = g
	goto i
e:
	e = k
	goto f
n:
	Fn9094(m, l0, l3, 19577860, 3)
	a = m.M
	Fn12726(m, c)
	a = m.M
	goto a
	goto a
}
func Fn9089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, z, an, h, P, Q, R, d, S, ao, A, ap, j, l, T int32
	var B, r, C, aq, ar, as, at, U, V, au, av, W, X, aw, f, D int32
	var n, E, Y, ax, ay, Z, k, aa, s, az, t, ab, aA, F, aB, aC int32
	var aD, ac, aE, aF, o, ad, G, e, u, v, w, ae, aG, aH, H, aI int32
	var I, af, ag, aJ, x, J, ah, aK, K, aL, L, aM, N, p, y, aN int32
	var ai, q, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, i int32
	var aY, aZ, g, c, O, aj, a0, ak, a1, a2, al int64
	am = m.G0
	b = am - 80
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	o = b + 12
	if l3 == 0 {
		goto i
	}
	ad = l3 + -7
	if uint32(l3) < uint32(ad) {
		goto o
	}
	G = ad
p:
	e = 0
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	v = base.I32_extend8_s(u)
	if v < 0 {
		goto r
	}
	if ((l2+3)&-4-l2-e)&3 != 0 {
		goto s
	}
	if uint32(G) <= uint32(e) {
		p = e
		goto j
	}
	w = e
t:
	ae = l2 + w
	aG = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if (aG|aH)&-2139062144 != 0 {
		p = w
		goto j
	}
	H = w + 8
	if uint32(H) < uint32(G) {
		w = H
		goto t
	}
	p = H
j:
	if uint32(l3) <= uint32(p) {
		q = p
		goto c
	}
	y = p
u:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l2+y))))
	if aN < 0 {
		q = y
		goto c
	}
	ai = y + 1
	if l3 != ai {
		y = ai
		goto u
	}
i:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO != 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9094(m, l0, l4, aP, aQ)
	a = m.M
b:
	m.G0 = b + 80
	return
k:
	aX = m.G0
	i = aX - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 79
	al = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(al)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(al)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = b + 56
	X = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 4294967296
	if l3 == X {
		goto x
	}
	D = 1
	Fn8631(m, f+4, 0, l3<<(uint(D)%32), D, D)
	a = m.M
x:
	n = l2
	E = -1
y:
	if E == -1 {
		goto z
	}
	Z = n
	k = E
	aa = -1
A:
	if uint32(k) < 128 {
		goto B
	}
	s = 2
C:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) <= uint32(az-t) {
		goto D
	}
	ab = 1
	Fn8631(m, f+4, t, s, ab, ab)
	a = m.M
D:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = aA + t
	if 127 < uint32(k) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(k)
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + t
	n = Z
	E = aa
	goto y
m:
	z = b + 56
	an = m.G0
	h = an - 32
	m.G0 = h
	P = 3
	Q = base.I32_div_u_s(l3, P)
	R = Q << 2
	if l3-Q*P != 0 {
		goto G
	}
	d = R
H:
	if d <= -1 {
		goto I
	}
	if d != 0 {
		goto J
	}
	S = 1
	ao = Fn9200(m, l2, l3, S, 0)
	a = m.M
	j = ao
	l = S
K:
	if uint32(d) < uint32(j) {
		goto L
	}
	T = 0
	B = (T - j) & 3
	if B == T {
		goto e
	}
	r = d - j
	if d == j {
		goto f
	}
	C = l + j
	aq = 61
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aq)
	if B == 1 {
		goto e
	}
	if r == 1 {
		goto f
	}
	ar = 61
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(ar)
	if B == 2 {
		goto e
	}
	if r == 2 {
		goto f
	}
	as = 61
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(as)
e:
	Fn8838(m, h+12, l, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if at == 1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	m.G0 = h + 32
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9094(m, l0, l4, V, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto b
	}
	Fn12726(m, V)
	a = m.M
	goto b
M:
	aY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	U = 12
	Fn8600(m, 19580288, U, h+U, 19580272, 19580300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8611(m, r, r, 19578168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8618(m, j, d, d, 19578184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d = R + 4
	goto H
J:
	A = Fn12727(m, d, 1)
	a = m.M
	if A == 0 {
		goto N
	}
	ap = Fn9200(m, l2, l3, A, d)
	a = m.M
	j = ap
	l = A
	goto K
O:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9094(m, l0, l4, ac, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto b
	}
	Fn12726(m, ac)
	a = m.M
	goto b
P:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aD
	aZ = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(W))) = aZ
	m.G0 = f + 16
	goto O
z:
	if n == l2+l3 {
		goto P
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Y&15)+uint32(_consts[130]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>4))+uint32(_consts[130]))))
	Z = n + 1
	k = ay
	aa = ax
	goto A
B:
	s = 1
	goto C
E:
	aB = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(aB)
	aC = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aC)
	goto F
o:
	G = 0
	goto p
c:
	if uint32(q) < uint32(l3) {
		e = q
		goto q
	}
	goto i
s:
	q = e + 1
	goto c
r:
	g = 1103806595072
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[131]))))
	switch aI + -2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto v
g:
	q = N + 1
	goto c
d:
	L = e + 2
	if uint32(l3) <= uint32(L) {
		c = 0
		goto a
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(l2+L))))
	if aM <= -65 {
		N = L
		goto g
	}
	c = 2203318222848
	goto a
T:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l2+ag))))
	switch u + -240 {
	case 0:
		goto U
	default:
	case 4:
		goto V
	}
	if 2 < uint32((v+15)&255) {
		c = g
		goto a
	}
	if J < -64 {
		goto h
	}
	c = g
	goto a
W:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l2+af))))
	switch u + -224 {
	case 0:
		goto X
	default:
	case 13:
		goto Y
	}
	if uint32((v+31)&255) < 12 {
		goto Z
	}
	if v&-2 != -18 {
		c = g
		goto a
	}
	if x < -64 {
		goto d
	}
	c = g
	goto a
aa:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l2+I))))
	if -65 < aJ {
		c = g
		goto a
	}
	N = I
	goto g
S:
	ag = e + 1
	if uint32(ag) < uint32(l3) {
		goto T
	}
	c = 0
	goto a
R:
	af = e + 1
	if uint32(af) < uint32(l3) {
		goto W
	}
	c = 0
	goto a
Q:
	I = e + 1
	if uint32(I) < uint32(l3) {
		goto aa
	}
	c = 0
	goto a
Y:
	if -97 < x {
		c = g
		goto a
	}
	goto d
X:
	if x&-32 == -96 {
		goto d
	}
	c = g
	goto a
Z:
	if x < -64 {
		goto d
	}
	c = g
	goto a
h:
	ah = e + 2
	if uint32(ah) < uint32(l3) {
		goto ab
	}
	c = 0
	goto a
V:
	if -113 < J {
		c = g
		goto a
	}
	goto h
U:
	if uint32((J+112)&255) < 48 {
		goto h
	}
	c = g
	goto a
ab:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l2+ah))))
	if !(aK <= -65) {
		c = 2203318222848
		goto a
	}
	K = e + 3
	if uint32(l3) <= uint32(K) {
		c = 0
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l2+K))))
	if aL < -64 {
		N = K
		goto g
	}
	c = 3302829850624
	goto a
w:
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aj = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aj
	if O&aj == 0 {
		goto ac
	}
	a0 = int64(uint64(O) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a0)
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4630))<<(uint(ak)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4662))<<(uint(ak)%64) | base.I64_extend_i32_u(b+48)
	aR = Fn8682(m, b+36, 19618064, 16777511, b+56)
	a = m.M
	if aR != 0 {
		goto k
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+56)
	Fn8591(m, b+36, 16780778, b+48)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, aV)
		a = m.M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+24)
	aS = Fn8682(m, b+36, 19618064, 16777560, b+56)
	a = m.M
	if aS != 0 {
		goto k
	}
	goto l
	goto l
}
func Fn9102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, i, j, r, s, k, l, e, f, g, n, d, t, c int32
	var o, u, p int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	i = l1 & 255
	if 8 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&267 != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn8720(m, l4, j, -1)
	a = m.M
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	k = s + 1
	l = 255
	if uint32(k) < uint32(l) {
		goto e
	}
	e = l
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(e)
	if uint32(e) < 50 {
		goto g
	}
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 19598721
	n = 36
	d = f
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	Fn8999(m, l0, b)
	a = m.M
a:
	m.G0 = b + 32
	return
k:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9139(m, l0, l1, l2, l3, l4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(c))) = 19598721
	if h&1 != 0 {
		goto n
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	Fn8999(m, l0, b)
	a = m.M
	goto a
g:
	Fn9139(m, l0, l1, l2, l3, l4)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	u = o - base.B2i32(o != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(u)
	Fn8793(m, l4, j, -1)
	a = m.M
	goto a
j:
	Fn9121(m, l0, l3, 19577860, 3)
	a = m.M
	Fn12726(m, d)
	a = m.M
	goto a
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	if uint32(t) < 49 {
		goto l
	}
	c = Fn12723(m, 8)
	a = m.M
	if c != 0 {
		goto m
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn12723(m, 8)
	a = m.M
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 19581864
	n = 41
	d = g
	goto i
e:
	e = k
	goto f
n:
	Fn9121(m, l0, l3, 19577860, 3)
	a = m.M
	Fn12726(m, c)
	a = m.M
	goto a
	goto a
}
func Fn9117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, z, an, h, P, Q, R, d, S, ao, A, ap, j, l, T int32
	var B, r, C, aq, ar, as, at, U, V, au, av, W, X, aw, f, D int32
	var n, E, Y, ax, ay, Z, k, aa, s, az, t, ab, aA, F, aB, aC int32
	var aD, ac, aE, aF, o, ad, G, e, u, v, w, ae, aG, aH, H, aI int32
	var I, af, ag, aJ, x, J, ah, aK, K, aL, L, aM, N, p, y, aN int32
	var ai, q, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, i int32
	var aY, aZ, g, c, O, aj, a0, ak, a1, a2, al int64
	am = m.G0
	b = am - 80
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	o = b + 12
	if l3 == 0 {
		goto i
	}
	ad = l3 + -7
	if uint32(l3) < uint32(ad) {
		goto o
	}
	G = ad
p:
	e = 0
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	v = base.I32_extend8_s(u)
	if v < 0 {
		goto r
	}
	if ((l2+3)&-4-l2-e)&3 != 0 {
		goto s
	}
	if uint32(G) <= uint32(e) {
		p = e
		goto j
	}
	w = e
t:
	ae = l2 + w
	aG = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if (aG|aH)&-2139062144 != 0 {
		p = w
		goto j
	}
	H = w + 8
	if uint32(H) < uint32(G) {
		w = H
		goto t
	}
	p = H
j:
	if uint32(l3) <= uint32(p) {
		q = p
		goto c
	}
	y = p
u:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l2+y))))
	if aN < 0 {
		q = y
		goto c
	}
	ai = y + 1
	if l3 != ai {
		y = ai
		goto u
	}
i:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO != 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9121(m, l0, l4, aP, aQ)
	a = m.M
b:
	m.G0 = b + 80
	return
k:
	aX = m.G0
	i = aX - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 79
	al = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(al)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(al)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = b + 56
	X = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 4294967296
	if l3 == X {
		goto x
	}
	D = 1
	Fn8631(m, f+4, 0, l3<<(uint(D)%32), D, D)
	a = m.M
x:
	n = l2
	E = -1
y:
	if E == -1 {
		goto z
	}
	Z = n
	k = E
	aa = -1
A:
	if uint32(k) < 128 {
		goto B
	}
	s = 2
C:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) <= uint32(az-t) {
		goto D
	}
	ab = 1
	Fn8631(m, f+4, t, s, ab, ab)
	a = m.M
D:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = aA + t
	if 127 < uint32(k) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(k)
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + t
	n = Z
	E = aa
	goto y
m:
	z = b + 56
	an = m.G0
	h = an - 32
	m.G0 = h
	P = 3
	Q = base.I32_div_u_s(l3, P)
	R = Q << 2
	if l3-Q*P != 0 {
		goto G
	}
	d = R
H:
	if d <= -1 {
		goto I
	}
	if d != 0 {
		goto J
	}
	S = 1
	ao = Fn9200(m, l2, l3, S, 0)
	a = m.M
	j = ao
	l = S
K:
	if uint32(d) < uint32(j) {
		goto L
	}
	T = 0
	B = (T - j) & 3
	if B == T {
		goto e
	}
	r = d - j
	if d == j {
		goto f
	}
	C = l + j
	aq = 61
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aq)
	if B == 1 {
		goto e
	}
	if r == 1 {
		goto f
	}
	ar = 61
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(ar)
	if B == 2 {
		goto e
	}
	if r == 2 {
		goto f
	}
	as = 61
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(as)
e:
	Fn8838(m, h+12, l, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if at == 1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	m.G0 = h + 32
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9121(m, l0, l4, V, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto b
	}
	Fn12726(m, V)
	a = m.M
	goto b
M:
	aY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	U = 12
	Fn8600(m, 19580288, U, h+U, 19580272, 19580300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8611(m, r, r, 19578168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8618(m, j, d, d, 19578184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d = R + 4
	goto H
J:
	A = Fn12727(m, d, 1)
	a = m.M
	if A == 0 {
		goto N
	}
	ap = Fn9200(m, l2, l3, A, d)
	a = m.M
	j = ap
	l = A
	goto K
O:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9121(m, l0, l4, ac, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto b
	}
	Fn12726(m, ac)
	a = m.M
	goto b
P:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aD
	aZ = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(W))) = aZ
	m.G0 = f + 16
	goto O
z:
	if n == l2+l3 {
		goto P
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Y&15)+uint32(_consts[130]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>4))+uint32(_consts[130]))))
	Z = n + 1
	k = ay
	aa = ax
	goto A
B:
	s = 1
	goto C
E:
	aB = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(aB)
	aC = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aC)
	goto F
o:
	G = 0
	goto p
c:
	if uint32(q) < uint32(l3) {
		e = q
		goto q
	}
	goto i
s:
	q = e + 1
	goto c
r:
	g = 1103806595072
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[131]))))
	switch aI + -2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto v
g:
	q = N + 1
	goto c
d:
	L = e + 2
	if uint32(l3) <= uint32(L) {
		c = 0
		goto a
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(l2+L))))
	if aM <= -65 {
		N = L
		goto g
	}
	c = 2203318222848
	goto a
T:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l2+ag))))
	switch u + -240 {
	case 0:
		goto U
	default:
	case 4:
		goto V
	}
	if 2 < uint32((v+15)&255) {
		c = g
		goto a
	}
	if J < -64 {
		goto h
	}
	c = g
	goto a
W:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l2+af))))
	switch u + -224 {
	case 0:
		goto X
	default:
	case 13:
		goto Y
	}
	if uint32((v+31)&255) < 12 {
		goto Z
	}
	if v&-2 != -18 {
		c = g
		goto a
	}
	if x < -64 {
		goto d
	}
	c = g
	goto a
aa:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l2+I))))
	if -65 < aJ {
		c = g
		goto a
	}
	N = I
	goto g
S:
	ag = e + 1
	if uint32(ag) < uint32(l3) {
		goto T
	}
	c = 0
	goto a
R:
	af = e + 1
	if uint32(af) < uint32(l3) {
		goto W
	}
	c = 0
	goto a
Q:
	I = e + 1
	if uint32(I) < uint32(l3) {
		goto aa
	}
	c = 0
	goto a
Y:
	if -97 < x {
		c = g
		goto a
	}
	goto d
X:
	if x&-32 == -96 {
		goto d
	}
	c = g
	goto a
Z:
	if x < -64 {
		goto d
	}
	c = g
	goto a
h:
	ah = e + 2
	if uint32(ah) < uint32(l3) {
		goto ab
	}
	c = 0
	goto a
V:
	if -113 < J {
		c = g
		goto a
	}
	goto h
U:
	if uint32((J+112)&255) < 48 {
		goto h
	}
	c = g
	goto a
ab:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l2+ah))))
	if !(aK <= -65) {
		c = 2203318222848
		goto a
	}
	K = e + 3
	if uint32(l3) <= uint32(K) {
		c = 0
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l2+K))))
	if aL < -64 {
		N = K
		goto g
	}
	c = 3302829850624
	goto a
w:
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aj = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aj
	if O&aj == 0 {
		goto ac
	}
	a0 = int64(uint64(O) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a0)
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4630))<<(uint(ak)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4662))<<(uint(ak)%64) | base.I64_extend_i32_u(b+48)
	aR = Fn8682(m, b+36, 19618064, 16777511, b+56)
	a = m.M
	if aR != 0 {
		goto k
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+56)
	Fn8591(m, b+36, 16780778, b+48)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, aV)
		a = m.M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+24)
	aS = Fn8682(m, b+36, 19618064, 16777560, b+56)
	a = m.M
	if aS != 0 {
		goto k
	}
	goto l
	goto l
}
func Fn9151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, p, L, h, q, r, s, t, N, u, e, O, P, v, i int32
	var Q, R, S, T, f, w, x, U, V, W, X, j, y, Y, z, c int32
	var Z, A, B, C, aa, o, k, ab, ac, ad, D, ae, af, E, F, ag int32
	var g, l, G, n, ah, d, H, I int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, J int64
	K = m.G0
	b = K - 112
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if L&2 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+432)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		u = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	e = h
g:
	if e != 0 {
		goto h
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	v = P + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if i == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int32)(unsafe.Add(a, _consts[132]))
	if R == 2 {
		goto j
	}
	S = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = S
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 111
	U = *(*int32)(unsafe.Add(a, _consts[132]))
	if U != 2 {
		goto k
	}
	Fn4273(m, x)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = w
	W = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if W == V {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = f + 16
j:
	X = *(*int32)(unsafe.Add(a, _consts[133]))
	if Q == X {
		goto l
	}
	j = b + 72
	y = 0
	Y = m.G0
	z = 48
	c = Y - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Z)
	Fn11411(m, c+36, c+47)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = al
	m.G0 = c + z
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = b + 72
	as = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn8816(m, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, l1)
	a = m.M
c:
	m.G0 = b + 112
	return
o:
	ah = m.G0
	d = ah - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	J = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(J)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(J)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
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
	g = b + 72
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto p
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	B = Fn2152(m, e)
	a = m.M
	if B != 0 {
		goto q
	}
	C = b + 72
	aa = m.G0
	o = aa - 16
	m.G0 = o
	k = Fn4125(m)
	a = m.M
	if k == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[132]))
	if ac == 2 {
		goto s
	}
	Fn8564(m, o+15)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, _consts[133]))
	if ab == ad {
		goto t
	}
	Fn8565(m, C, k)
	a = m.M
u:
	m.G0 = o + 16
	am = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	D = 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	ae = Fn8801(m, e, b+24, b+12, 19618064)
	a = m.M
	if ae != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	aq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	ar = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto n
a:
	e = u
	goto g
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	s = Fn12692(m, r, 46)
	a = m.M
	if s != 0 {
		goto w
	}
	t = r
x:
	N = Fn3052(m, t)
	a = m.M
	u = N
	goto a
w:
	t = s + 1
	goto x
k:
	Fn11406(m, f+4)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	D = A
	goto v
t:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8566(m, C)
	a = m.M
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	goto m
}
func Fn9175(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var ac, b, y, n, z, A, f, ad, B, C, D, d, o, p, E, F int32
	var G, H, I, J, ae, af, K, q, L, N, O, P, Q, R, ag, r int32
	var S, T, ah, g, h, i, U, V, ai, c, s, W, X, aj, Y, Z int32
	var t, u, ak, al, am, an, ao, ap, aa, j, v int32
	var e, k, ab, w, l, x, aq int64
	ac = m.G0
	b = ac - 32
	m.G0 = b
	if l1 < 0 {
		goto c
	}
	y = 19
	n = Fn12723(m, y)
	a = m.M
	if n == 0 {
		goto d
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19
	e = l1
	C = y
	D = n
	d = z
e:
	if uint64(e) < 1000 {
		q = 19
		l = e
		goto f
	}
	o = 19
	k = e
g:
	p = 1
	E = b + p + o
	F = -4
	ab = 10000
	w = base.I64_div_u_s(k, ab)
	G = base.I32_wrap_i64(k - w*ab)
	H = 65535
	I = 100
	J = base.I32_div_u_s(G&H, I)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(p)%32))+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(E+F))) = uint16(ae)
	af = int32(*(*uint16)(unsafe.Add(a, uint32((G-J*I)&H<<(uint(p)%32))+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(E+-2))) = uint16(af)
	K = o + F
	if 9999999 < uint64(k) {
		o = K
		k = w
		goto g
	}
	q = K
	l = w
f:
	if uint64(l) <= 9 {
		r = q
		x = l
		goto h
	}
	L = 1
	N = q + -2
	O = base.I32_wrap_i64(l)
	P = 65535
	Q = 100
	R = base.I32_div_u_s(O&P, Q)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32((O-R*Q)&P<<(uint(L)%32))+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(b+L+N))) = uint16(ag)
	r = N
	x = base.I64_extend_i32_u(R)
h:
	if e == 0 {
		goto i
	}
	if x == 0 {
		g = r
		goto j
	}
i:
	S = 1
	T = r + -1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)<<(uint(S)%32))+uint32(_consts[135]))))
	*(*uint8)(unsafe.Add(a, uint32(b+S+T))) = uint8(ah)
	g = T
j:
	h = 19 - g
	if uint32(h) <= uint32(C-d) {
		goto k
	}
	i = b + 20
	U = 19
	V = 1
	ai = m.G0
	c = ai - 16
	m.G0 = c
	s = U + d
	if uint32(U) <= uint32(s) {
		goto l
	}
	W = 0
	Fn8633(m, W, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 1, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8571(m, 1, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = 20
	f = Fn12723(m, A)
	a = m.M
	if f == 0 {
		goto m
	}
	ad = 45
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	e = 0 - l1
	C = A
	D = f
	d = B
	goto e
a:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + h
	m.G0 = b + 32
	return
b:
	if h == 0 {
		v = j
		goto a
	}
	base.MemoryCopy(m, aa+j, b+1+g, h)
	v = j
	goto a
k:
	if g == 19 {
		v = d
		goto a
	}
	aa = D
	j = d
	goto b
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = ao
	j = ap
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = 8
	Z = X << 1
	if uint32(s) < uint32(Z) {
		goto o
	}
	t = s
p:
	if uint32(t) < uint32(Y) {
		goto q
	}
	u = t
r:
	Fn8635(m, c+4, X, aj, u, V, V)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ak != 1 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	t = Z
	goto p
q:
	u = Y
	goto r
s:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = an
	m.G0 = c + 16
	goto n
}
func Fn9209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, c, i, R, S, j, v, T, k, w, U, V, l, n int32
	var W, o, x, X, p, y, z, e, Y, Z, q, g, A, B, C, aa int32
	var ab, ac, D, r, s, E, F, ad, ae, af, ag, G, ah, ai, aj, ak int32
	var al, H, t, am, f, I, an, J, ao, K, L, N, ap, aq, ar, as int32
	var at, au, d, av, h int32
	var u, aw, ax, O int64
	P = m.G0
	b = P - 64
	m.G0 = b
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q == 1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = c + 12
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if R == 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(S-j) {
		k = j
		goto f
	}
	v = 1
	Fn8631(m, c, j, 2, v, v)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = T
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = 2604
	*(*uint16)(unsafe.Add(a, uint32(w+k))) = uint16(U)
	p = k + 2
	y = w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if z == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Z
	g = p
	A = y
	B = z
h:
	if uint32(e) <= uint32(q-g) {
		D = q
		r = g
		s = A
		goto i
	}
	C = 1
	Fn8631(m, c, g, e, C, C)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = ab
	r = ac
	s = aa
i:
	if e == 0 {
		goto j
	}
	base.MemoryCopy(m, s+r, Y, e)
j:
	E = r + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	F = B + -1
	if F != 0 {
		q = D
		g = E
		A = s
		B = F
		goto h
	}
a:
	ad = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ae == 255 {
		goto k
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	af = Fn9132(m, b+24, b+44)
	a = m.M
	if af != 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	if u&255 != 3 {
		goto m
	}
	G = base.I32_wrap_i64(int64(uint64(u) >> 32))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.T0[ah].(func(*base.Module, int32))(m, G)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
b:
	m.G0 = b + 64
	return
n:
	av = m.G0
	h = av - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(h+15)
	Fn8594(m, 16780778, h, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	au = m.G0
	d = au - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	O = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(O)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(O)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != l {
		o = l
		goto o
	}
	n = 1
	Fn8631(m, c, l, n, n, n)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = W
o:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = 10
	*(*uint8)(unsafe.Add(a, uint32(x+o))) = uint8(X)
	p = o + 1
	y = x
	goto g
k:
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ak != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(al)+180))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(am)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	an = Fn8694(m, H, t, b+44)
	a = m.M
	J = an & 255
	if J != 39 {
		K = J
		goto q
	}
	ao = Fn8695(m, H, t)
	a = m.M
	K = ao & 255
q:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9102(m, l0, K, ap, c, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as != -1 {
		goto b
	}
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(at)
	goto b
}
func Fn9219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, Q, q, e, R, r, f, d, S, s, t, i, u, T int32
	var g, v, U, w, x, y, j, k, l, z, A, n, B, C, o, D int32
	var E, F, V, W, G, H, I, X, J, K, Y, c int32
	var Z, p, aa, L, N, h int64
	_ = O
	O = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = -1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = q
e:
	R = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if R != 4678 {
		goto f
	}
	r = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(r)+128))
	if f != 0 {
		goto h
	}
	s = 0
	t = 4678
i:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if s != 0 {
		g = i
		goto b
	}
	if i == 0 {
		u = t
		goto c
	}
	g = i
b:
	if g != 0 {
		c = g
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = 8
	x = Fn9221(m, U+w, b+w)
	a = m.M
	if x != 0 {
		c = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	k = j
	l = j + 8
	z = y
	p = (Z ^ -1) & -9187201950435737472
k:
	if p != 0 {
		o = k
		D = l
		h = p
		goto l
	}
	A = k
	n = l
m:
	B = n + 8
	C = A + -96
	aa = *(*int64)(unsafe.Add(a, uint32(n)))
	L = -9187201950435737472
	N = aa & L
	if N == L {
		A = C
		n = B
		goto m
	}
	o = C
	D = B
	h = N ^ -9187201950435737472
l:
	E = 3
	F = *(*int32)(unsafe.Add(a, uint32(o+(0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>(uint(E)%32)))*12+-8)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if V != E {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = 8
	H = Fn9221(m, W+G, b+G)
	a = m.M
	if H != 0 {
		c = H
		goto a
	}
n:
	I = z + -1
	if I != 0 {
		k = o
		l = D
		z = I
		p = (h + -1) & h
		goto k
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	J = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, X, l2)
	a = m.M
	if J != 0 {
		c = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if K != 0 {
		goto o
	}
	c = 0
a:
	*(*int32)(unsafe.Add(a, _consts[120])) = Q
	m.G0 = b + 16
	return c
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if v != 0 {
		e = v
		goto e
	}
	goto d
c:
	T = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = T
	goto b
p:
	if d == 0 {
		goto d
	}
	u = d
	goto c
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if S&2 != 0 {
		goto p
	}
	s = base.B2i32(d == 0)
	t = d
	goto i
h:
	d = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if d == 4678 {
		r = f
		goto g
	}
	goto q
o:
	Y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, K, l2)
	a = m.M
	c = Y
	goto a
}
func Fn9286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, r, s, h, t, d, i, e, u, I, j, k, v, w, l int32
	var x, n, y, z, o, A, p, f, J, B, K, L, N, O, P, Q int32
	var R, S, T, c, C, D, U, E int32
	var V, q, W, F, G, g int64
	H = m.G0
	b = H - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r+12)))
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	t = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631682, t)
	a = m.M
	if s == 0 {
		D = u
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	j = h
	k = 0
	v = s
	w = u
	l = h + 8
	q = (V ^ -1) & -9187201950435737472
d:
	if q != 0 {
		o = j
		A = l
		g = q
		goto e
	}
	x = j
	n = l
f:
	y = n + 8
	z = x + -96
	W = *(*int64)(unsafe.Add(a, uint32(n)))
	F = -9187201950435737472
	G = W & F
	if G == F {
		x = z
		n = y
		goto f
	}
	o = z
	A = y
	g = G ^ -9187201950435737472
e:
	p = 1
	if w&p != 0 {
		c = p
		goto a
	}
	f = o + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(g)))>>3))*12
	if I&8388608 != 0 {
		goto g
	}
	if k&1 == 0 {
		goto b
	}
	J = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774836, 2)
	a = m.M
	if J == 0 {
		goto b
	}
	c = 1
a:
	C = v + -1
	if C != 0 {
		j = o
		k = p
		v = C
		w = c
		l = A
		q = (g + -1) & g
		goto d
	}
	D = c
c:
	if D != 0 {
		E = t
		goto h
	}
	U = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
	a = m.M
	E = U
h:
	m.G0 = b + 16
	return E
b:
	R = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	S = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	T = Fn9162(m, R, S, d, i)
	a = m.M
	c = T
	goto a
g:
	if k&1 != 0 {
		goto i
	}
	B = 1
	K = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775650, B)
	a = m.M
	if K != 0 {
		c = B
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	N = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	O = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	P = Fn9162(m, N, O, b, 19630584)
	a = m.M
	if P != 0 {
		c = 1
		goto a
	}
	Q = Fn9216(m, b, 19630309, 2)
	a = m.M
	c = Q
	goto a
}
func Fn9365(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, i, G, H, I, J, f, j, q, K, r, s, t, u, v int32
	var w, L, k, l, x, y, z, N, O, d, g, A, P, B, n, o int32
	var Q, R, C, S, T, U, e, V, W, X, Y, h, Z, D, aa, ab int32
	var ac, p, ad, c int32
	var ae, af, E int64
	_, _ = K, aa
	F = m.G0
	b = F - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[120]))
	if i <= -1 {
		goto d
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = i + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if H == G {
		goto e
	}
	I = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if j == 1 {
		goto f
	}
	q = j
g:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(q)
	if j != 1 {
		goto a
	}
	K = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(r)
	if r == s {
		goto h
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[123]))
	if u == t {
		goto i
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[124]))
	L = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[125])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[123])) = v
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(v)
	k = t
j:
	l = *(*int32)(unsafe.Add(a, uint32(w+k)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	z = k + 4
	if u<<2 != z {
		k = z
		goto j
	}
	if L == 0 {
		goto a
	}
	Fn12725(m, w)
	a = m.M
a:
	m.G0 = f + 16
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = O
k:
	if d == -1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g == d {
		goto m
	}
	A = g
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = A
	if g != d {
		d = g
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P == -1 {
		goto o
	}
	Fn9364(m, b+4, l0+36, 19592828, 0)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < o {
		goto q
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, R, 16907809)
	a = m.M
	e = Q
b:
	if e == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V != 0 {
		Fn12726(m, n)
		a = m.M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = W + -1
	D = e
s:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = ab + -1
	m.G0 = b + 64
	return D
t:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	E = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G0
	p = ac - 16
	m.G0 = p
	if i != -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = I
	goto g
i:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(N)
	goto a
h:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	X = Fn8815(m, b+40, 19766285, 24)
	a = m.M
	if X != 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = af
	Fn8567(m, h, 12, 4657)
	a = m.M
	D = 0
	goto s
m:
	A = d + 1
	goto n
o:
	B = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4692))<<32 | base.I64_extend_i32_u(b+28)
	Fn8591(m, b+4, 17041252, b+B)
	a = m.M
	goto p
q:
	if n != 0 {
		C = 0
		S = Fn3050(m, n, o, 1, C, C)
		a = m.M
		e = S
		goto b
	}
	if o == 0 {
		e = 20275416
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, U, 16907861)
	a = m.M
	e = T
	goto b
v:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, d, s, Z, e, t, aa, ab, ac, v, w, f, ad, x, y, ae int32
	var z, af, A, B, ag, C, D, E, ah, i, F, G, H, j, k, l int32
	var I, c, ai, aj, J, n, ak, al, am, an, g, K, L, ao, ap, aq int32
	var ar, o, N, as, O, b, at, h, p, P, q, au, av, Q, R, r int32
	var S, T, U, u, V, W, X int32
	var aw, ax, ay, az, aA, aB, aC, aD int64
	_ = ag
	Y = m.G0
	d = Y - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	s = d + 12
	Z = m.G0
	e = Z - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20193232 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aa&536870912 != 0 {
		goto b
	}
	ab = Fn2627(m, t, 20193232)
	a = m.M
	if ab != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
e:
	m.G0 = e + 16
	if l < 0 {
		goto i
	}
	if l == 0 {
		goto j
	}
	I = 0
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 20198636 {
		goto k
	}
	u = I
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	V = I
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	m.G0 = d + 64
	return
m:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, _consts[126]))
	if 1073741823 < Q {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = Q + 1
p:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
q:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	V = T
	goto l
i:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aj + 88
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	if n == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	al = *(*int32)(unsafe.Add(a, _consts[132]))
	if al == 2 {
		goto s
	}
	am = 0
	an = m.G0
	g = an - 16
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = am
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 63
	ao = *(*int32)(unsafe.Add(a, _consts[132]))
	if ao != 2 {
		goto t
	}
	Fn4273(m, L)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = K
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if aq == ap {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = g + 16
s:
	ar = *(*int32)(unsafe.Add(a, _consts[133]))
	if ak == ar {
		goto n
	}
	o = d + 24
	N = 0
	as = m.G0
	O = 48
	b = as - O
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(N)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(at)
	Fn11411(m, b+36, b+47)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = az
	m.G0 = b + O
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = d + 24
	aA = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	goto a
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ac != 20225472 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if v != -1 {
		E = v
		goto h
	}
v:
	w = Fn2165(m, l2)
	a = m.M
	if w != -1 {
		E = w
		goto h
	}
	f = Fn4125(m)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if ad == x {
		goto w
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = -1
	goto e
h:
	ah = Fn1781(m, l1, l2, E, e+12)
	a = m.M
	if ah != -3 {
		goto x
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	l = k
	goto e
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y != 20193232 {
		goto y
	}
	A = 17036955
	B = x
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	ag = Fn4103(m, B, A, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
y:
	ae = Fn2627(m, y, 20193232)
	a = m.M
	if ae != 0 {
		goto A
	}
	z = 17036996
B:
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	A = z
	B = af
	goto z
A:
	z = 17036955
	goto B
x:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		F = 0
		j = F
		k = F
		goto d
	}
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		j = i
		k = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	j = i
	k = G
	goto d
r:
	h = d + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto C
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11406(m, g+4)
	a = m.M
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	goto u
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		u = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	u = c
	goto f
}
func Fn9525(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, c, J, b, K, g, L, s, h, p, i, t, u, v, w, q int32
	var r, x, y, z, N, O, j, k, A, B, C, D, E, F, l, G int32
	var P, d, n, o, e, f int32
	var H int64
	_ = K
	I = m.G0
	c = I - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	K = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto g
	}
	g = b
h:
	if uint32(l2) < uint32(g) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l1 + 4
	if 1 < uint32(b) {
		goto j
	}
	h = s
k:
	if 1 < uint32(b) {
		goto l
	}
	p = 1
m:
	if uint32(l2) < 2 {
		goto n
	}
	if b == l2 {
		q = -1
		goto c
	}
	i = l2 * 24
	t = 0
	if uint32(l2) <= 89478485 {
		goto o
	}
	e = i
	f = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = c + 16
	return
d:
	e = i
	f = 4
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	e = n
	f = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p * 24
	G = 8
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19575720
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + G
	H = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(d+G)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8594(m, 19759952, 65, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = J
	goto h
j:
	h = L
	goto k
l:
	p = b
	goto m
o:
	if uint32(b) < 2 {
		goto q
	}
	if uint32(b) <= 89478485 {
		goto r
	}
	e = p * 24
	f = t
	goto a
c:
	e = b
	f = q
	goto a
n:
	u = -1
	if uint32(b) < 2 {
		q = u
		goto c
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	w = g * 24
	if w == v {
		goto s
	}
	base.MemoryCopy(m, s, h, w)
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	if 89478486 <= uint32(b) {
		goto p
	}
	Fn12726(m, h)
	a = m.M
	q = u
	goto c
t:
	l = g * 24
	if l == 0 {
		n = l
		o = j
		goto b
	}
	base.MemoryCopy(m, j, h, l)
	n = l
	o = j
	goto b
r:
	if i != 0 {
		goto u
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	A = 4
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		C = 28
		goto e
	}
	B = Fn12731(m, 16, k)
	a = m.M
	if B != 0 {
		goto v
	}
	D = 48
w:
	if D != 0 {
		e = k
		f = A
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		e = k
		f = A
		goto a
	}
	Fn12726(m, h)
	a = m.M
	n = k
	o = E
	goto b
q:
	if i != 0 {
		goto x
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		y = 28
		goto f
	}
	x = Fn12731(m, 16, r)
	a = m.M
	if x != 0 {
		goto y
	}
	z = 48
z:
	if z != 0 {
		e = r
		f = 4
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = N
A:
	if j != 0 {
		goto t
	}
	goto d
x:
	O = Fn12723(m, i)
	a = m.M
	j = O
	goto A
f:
	z = y
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = x
	y = 0
	goto f
u:
	F = Fn12728(m, h, i)
	a = m.M
	if F == 0 {
		goto d
	}
	n = b
	o = F
	goto b
e:
	D = C
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B
	C = 0
	goto e
}
func Fn9717(m *base.Module, l0 int32) int32 {
	a := m.M
	var a7, c, k, a8, a9, ba, bb, l, y, K, bc, L, N, O, P, Q int32
	var R, bd, z, A, S, T, U, be, bf, V, bg, b, d, e, bh, n int32
	var i, bi, o, g, p, j, W, q, X, B, C, r, Y, h, s, Z int32
	var aa, ab, bj, D int32
	var t, bk, E, bl, F, bm, ac, bn, G, bo, bp, ad, ae, af, bq, ag int64
	var ah, ai, aj, ak, al, br, bs, bt, bu, H, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, bv, I, bw, J, bx, aC int64
	var by, aD, bz, bA, bB, bC, aE, aF, u, aG, aH, v, aI, f, aJ, aK int64
	var w, aL, aM, aN, aO, x, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6 int64
	_, _ = bc, bi
	a7 = m.G0
	c = a7 - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[120]))
	if k <= -1 {
		goto c
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = k + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if a9 == a8 {
		V = k
		goto d
	}
	ba = 0
	bb = m.G0
	l = bb - 16
	m.G0 = l
	y = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if y == 1 {
		goto e
	}
	K = y
f:
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(K)
	if y != 1 {
		goto a
	}
	bc = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(L)
	if L == N {
		goto g
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[123]))
	if P == O {
		goto h
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[124]))
	bd = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, _consts[125])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[123])) = Q
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(Q)
	z = O
i:
	A = *(*int32)(unsafe.Add(a, uint32(R+z)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	if T != 0 {
		goto b
	}
	Fn2144(m, A)
	a = m.M
b:
	U = z + 4
	if P<<2 != U {
		z = U
		goto i
	}
	if bd == 0 {
		goto a
	}
	Fn12725(m, R)
	a = m.M
a:
	m.G0 = l + 16
	bf = *(*int32)(unsafe.Add(a, _consts[120]))
	V = bf + -1
d:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 8317987319222330741
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bg
	b = c + 8
	d = c + 76
	e = 4
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n != 0 {
		goto j
	}
	j = 0
k:
	W = e - j
	q = W & 7
	X = W & -8
	if uint32(X) <= uint32(j) {
		r = j
		goto l
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	B = j
	H = bs
	am = br
	an = bt
	ao = bu
m:
	ap = *(*int64)(unsafe.Add(a, uint32(d+B)))
	aq = an ^ ap
	ar = am + aq
	as = H + ao
	at = base.I64_rotl(H, int64(13)) ^ as
	au = ar + at
	av = au ^ base.I64_rotl(at, int64(17))
	aw = ar ^ base.I64_rotl(aq, int64(16))
	ax = 32
	ay = aw + base.I64_rotl(as, ax)
	az = base.I64_rotl(aw, int64(21)) ^ ay
	aA = base.I64_rotl(au, ax)
	aB = ay ^ ap
	C = B + 8
	if uint32(C) < uint32(X) {
		B = C
		H = av
		am = aA
		an = az
		ao = aB
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	r = C
l:
	Y = 4
	if uint32(Y) <= uint32(q) {
		goto n
	}
	h = 0
	I = 0
o:
	if uint32(q) <= uint32(h|1) {
		s = h
		J = I
		goto p
	}
	bw = int64(*(*uint16)(unsafe.Add(a, uint32(d+r+h))))
	s = h | 2
	J = bw<<(uint(base.I64_extend_i32_u(h<<3))%64) | I
p:
	if uint32(q) <= uint32(s) {
		aC = J
		goto q
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(d+(s+r)))))
	aC = bx<<(uint(base.I64_extend_i32_u(s<<3))%64) | J
q:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
r:
	*(*int32)(unsafe.Add(a, _consts[120])) = V
	by = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	bA = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 80
	aE = bA | bz<<56
	aF = bB ^ aE
	u = 16
	aG = aF + bC
	aH = base.I64_rotl(aF, u) ^ aG
	v = 21
	aI = aD + by
	f = 32
	aJ = aH + base.I64_rotl(aI, f)
	aK = base.I64_rotl(aH, v) ^ aJ
	w = 13
	aL = base.I64_rotl(aD, w) ^ aI
	aM = aG + aL
	aN = aK + (base.I64_rotl(aM, f) ^ 255)
	aO = base.I64_rotl(aK, u) ^ aN
	x = 17
	aP = aM ^ base.I64_rotl(aL, x)
	aQ = aJ ^ aE + aP
	aR = aO + base.I64_rotl(aQ, f)
	aS = base.I64_rotl(aO, v) ^ aR
	aT = aQ ^ base.I64_rotl(aP, w)
	aU = aT + aN
	aV = aS + base.I64_rotl(aU, f)
	aW = base.I64_rotl(aS, u) ^ aV
	aX = aU ^ base.I64_rotl(aT, x)
	aY = aX + aR
	aZ = aW + base.I64_rotl(aY, f)
	a0 = base.I64_rotl(aW, v) ^ aZ
	a1 = base.I64_rotl(aX, w) ^ aY
	a2 = a1 + aV
	a3 = a0 + base.I64_rotl(a2, f)
	a4 = base.I64_rotl(a1, x) ^ a2
	a5 = base.I64_rotl(a4, w) ^ (a4 + aZ)
	a6 = a5 + a3
	Z = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(a0, u)^a3, v) ^ base.I64_rotl(a5, x) ^ int64(uint64(a6)>>(uint(f)%64)) ^ a6)
	aa = -2
	if uint32(Z) < uint32(aa) {
		goto s
	}
	ab = aa
t:
	return ab
c:
	bj = m.G0
	D = bj - 16
	m.G0 = D
	if k != -1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, D+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = ba
	goto f
h:
	be = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(be)
	goto a
g:
	Fn10203(m, l+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = 8 - n
	bi = base.B2i32(uint32(e) < uint32(i))
	if uint32(e) < uint32(i) {
		goto v
	}
	o = i
w:
	if 4 <= uint32(o) {
		goto x
	}
	g = 0
	E = 0
y:
	if uint32(o) <= uint32(g|1) {
		p = g
		F = E
		goto z
	}
	bl = int64(*(*uint16)(unsafe.Add(a, uint32(d+g))))
	p = g | 2
	F = bl<<(uint(base.I64_extend_i32_u(g<<3))%64) | E
z:
	if uint32(o) <= uint32(p) {
		ac = F
		goto A
	}
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	ac = bm<<(uint(base.I64_extend_i32_u(p<<3))%64) | F
A:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	G = bn | ac<<(uint(base.I64_extend_i32_u(n<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	if uint32(e) < uint32(i) {
		goto B
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ad = bp ^ G
	ae = bo + ad
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = af + bq
	ah = base.I64_rotl(af, int64(13)) ^ ag
	ai = ae + ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai ^ base.I64_rotl(ah, int64(17))
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ai, aj)
	ak = ae ^ base.I64_rotl(ad, int64(16))
	al = ak + base.I64_rotl(ag, aj)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ak, int64(21)) ^ al
	*(*int64)(unsafe.Add(a, uint32(b))) = al ^ G
	j = i
	goto k
x:
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	g = 4
	E = bk
	goto y
v:
	o = e
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + e
	goto r
n:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(d+r))))
	h = Y
	I = bv
	goto o
s:
	ab = Z
	goto t
u:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, Q, q, e, R, r, f, d, S, s, t, i, u, T int32
	var g, v, U, w, x, y, j, k, l, z, A, n, B, C, o, D int32
	var E, F, V, W, G, H, I, X, J, K, Y, c int32
	var Z, p, aa, L, N, h int64
	_ = O
	O = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = -1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = q
e:
	R = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if R != 4764 {
		goto f
	}
	r = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(r)+128))
	if f != 0 {
		goto h
	}
	s = 0
	t = 4764
i:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if s != 0 {
		g = i
		goto b
	}
	if i == 0 {
		u = t
		goto c
	}
	g = i
b:
	if g != 0 {
		c = g
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = 8
	x = Fn9732(m, U+w, b+w)
	a = m.M
	if x != 0 {
		c = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	k = j
	l = j + 8
	z = y
	p = (Z ^ -1) & -9187201950435737472
k:
	if p != 0 {
		o = k
		D = l
		h = p
		goto l
	}
	A = k
	n = l
m:
	B = n + 8
	C = A + -96
	aa = *(*int64)(unsafe.Add(a, uint32(n)))
	L = -9187201950435737472
	N = aa & L
	if N == L {
		A = C
		n = B
		goto m
	}
	o = C
	D = B
	h = N ^ -9187201950435737472
l:
	E = 3
	F = *(*int32)(unsafe.Add(a, uint32(o+(0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>(uint(E)%32)))*12+-8)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if V != E {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = 8
	H = Fn9732(m, W+G, b+G)
	a = m.M
	if H != 0 {
		c = H
		goto a
	}
n:
	I = z + -1
	if I != 0 {
		k = o
		l = D
		z = I
		p = (h + -1) & h
		goto k
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, X, l2)
	a = m.M
	if J != 0 {
		c = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if K != 0 {
		goto o
	}
	c = 0
a:
	*(*int32)(unsafe.Add(a, _consts[120])) = Q
	m.G0 = b + 16
	return c
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if v != 0 {
		e = v
		goto e
	}
	goto d
c:
	T = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = T
	goto b
p:
	if d == 0 {
		goto d
	}
	u = d
	goto c
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if S&2 != 0 {
		goto p
	}
	s = base.B2i32(d == 0)
	t = d
	goto i
h:
	d = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if d == 4764 {
		r = f
		goto g
	}
	goto q
o:
	Y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, K, l2)
	a = m.M
	c = Y
	goto a
}
func Fn9885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, r, h, s, d, i, e, t, H, j, k, u, v, l, w int32
	var n, x, y, o, z, p, f, I, A, J, K, L, N, O, P, Q int32
	var R, S, c, B, C, T, D int32
	var U, q, V, E, F, g int64
	G = m.G0
	b = G - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631682, s)
	a = m.M
	if r == 0 {
		C = t
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	j = h
	k = 0
	u = r
	v = t
	l = h + 8
	q = (U ^ -1) & -9187201950435737472
d:
	if q != 0 {
		o = j
		z = l
		g = q
		goto e
	}
	w = j
	n = l
f:
	x = n + 8
	y = w + -96
	V = *(*int64)(unsafe.Add(a, uint32(n)))
	E = -9187201950435737472
	F = V & E
	if F == E {
		w = y
		n = x
		goto f
	}
	o = y
	z = x
	g = F ^ -9187201950435737472
e:
	p = 1
	if v&p != 0 {
		c = p
		goto a
	}
	f = o + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(g)))>>3))*12
	if H&8388608 != 0 {
		goto g
	}
	if k&1 == 0 {
		goto b
	}
	I = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774836, 2)
	a = m.M
	if I == 0 {
		goto b
	}
	c = 1
a:
	B = u + -1
	if B != 0 {
		j = o
		k = p
		u = B
		v = c
		l = z
		q = (g + -1) & g
		goto d
	}
	C = c
c:
	if C != 0 {
		D = s
		goto h
	}
	T = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19774971, 1)
	a = m.M
	D = T
h:
	m.G0 = b + 16
	return D
b:
	Q = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	R = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	S = Fn9162(m, Q, R, d, i)
	a = m.M
	c = S
	goto a
g:
	if k&1 != 0 {
		goto i
	}
	A = 1
	J = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775650, A)
	a = m.M
	if J != 0 {
		c = A
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	L = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	N = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	O = Fn9162(m, L, N, b, 19630584)
	a = m.M
	if O != 0 {
		c = 1
		goto a
	}
	P = Fn9216(m, b, 19630309, 2)
	a = m.M
	c = P
	goto a
}
func Fn9914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, j, d, k, e, t, l, u, f, v, g, n, w, x int32
	var y, z, A, h, i, o, B, C, D, E, F, p, q, G, H, I int32
	var J, K, c int32
	var L int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s == 2 {
		goto b
	}
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if t != 0 {
		c = j
		goto a
	}
	l = l0 + 12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u&128 != 0 {
		goto c
	}
	f = 1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if v != 0 {
		c = f
		goto a
	}
	g = 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + g
	n = 4637
	w = Fn9276(m, l1, 19613468, g, 19613476, g, l, 4693, 19600846, 3, l0, n, 19600866, 6, l0+4, n, 19600872, 11, b+28, 4711)
	a = m.M
	if w != 0 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = x
	q = z
d:
	G = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, p, 19775928, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 48
	return c
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 20102543, 4)
	a = m.M
	c = K
	goto a
c:
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if A != 0 {
		c = j
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	i = 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + i
	o = 4637
	B = Fn9276(m, b+28, 19613468, i, 19613476, i, l, 4693, 19600846, 3, l0, o, 19600866, 6, l0+4, o, 19600872, 11, b+44, 4711)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
	a = m.M
	if F != 0 {
		c = h
		goto a
	}
	p = d
	q = e
	goto d
}
func Fn9915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, c, t, k, e, l, f, u, n, v, g, w, h, o, x int32
	var y, z, A, B, i, j, p, C, D, E, F, G, q, r, H, I int32
	var J, K, L, d int32
	var N int64
	s = m.G0
	b = s - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if t == 2 {
		goto b
	}
	k = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 20102547, 4)
	a = m.M
	if u != 0 {
		d = k
		goto a
	}
	n = c + 12
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto c
	}
	g = 1
	w = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630311, g)
	a = m.M
	if w != 0 {
		d = g
		goto a
	}
	h = 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + h
	o = 4637
	x = Fn9276(m, l1, 19613468, h, 19613476, h, n, 4693, 19600846, 3, c, o, 19600866, 6, c+4, o, 19600872, 11, b+28, 4711)
	a = m.M
	if x != 0 {
		d = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	q = y
	r = A
d:
	H = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, q, 19775928, 1)
	a = m.M
	d = H
a:
	m.G0 = b + 48
	return d
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 20102543, 4)
	a = m.M
	d = L
	goto a
c:
	B = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630312, 2)
	a = m.M
	if B != 0 {
		d = k
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + j
	p = 4637
	C = Fn9276(m, b+28, 19613468, j, 19613476, j, n, 4693, 19600846, 3, c, p, 19600866, 6, c+4, p, 19600872, 11, b+44, 4711)
	a = m.M
	if C != 0 {
		d = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19630309, 2)
	a = m.M
	if G != 0 {
		d = i
		goto a
	}
	q = e
	r = f
	goto d
}
func Fn9943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, L, b, f, D, h, N, O, i, P, Q, R, j, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, d, k, E, ad, ae, l, n, af int32
	var o, F, ag, ah, p, q, ai, r, G, aj, s, t, H, g, ak, e int32
	var u, I, al, am, v, w, an, x, J, ao, ap, y, z, aq, A, K int32
	var ar, B, as, at, au, av, aw, ax, ay, az, c int32
	var aA, aB, aC int64
	C = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	N = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	if N == C {
		goto e
	}
	c = 1
a:
	m.G0 = b + 48
	return c
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if O&128 != 0 {
		goto f
	}
	i = 1
	P = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, i)
	a = m.M
	if P != 0 {
		c = i
		goto a
	}
	Q = Fn9300(m, b+8, l1)
	a = m.M
	if Q != 0 {
		c = i
		goto a
	}
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if X&128 != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19774836, 2)
	a = m.M
	if ab == 0 {
		goto i
	}
	c = 1
	goto a
f:
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if R != 0 {
		c = 1
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	S = Fn9300(m, b+8, b+32)
	a = m.M
	if S != 0 {
		c = j
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630309, 2)
	a = m.M
	if W != 0 {
		c = j
		goto a
	}
	goto g
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, 19775928, 1)
	a = m.M
	c = az
	goto a
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	g = b + 32
	ak = m.G0
	e = ak - H
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I&33554432 != 0 {
		goto j
	}
	if I&67108864 != 0 {
		goto k
	}
	al = Fn8900(m, u, g)
	a = m.M
	B = al
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, 19630309, 2)
	a = m.M
	if av != 0 {
		c = t
		goto a
	}
	goto b
i:
	ac = m.G0
	d = ac - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto l
	}
	if E&67108864 != 0 {
		goto m
	}
	ad = Fn8900(m, k, l1)
	a = m.M
	s = ad
d:
	m.G0 = d + 16
	if s == 0 {
		goto b
	}
	c = 1
	goto a
m:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = ah
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(ai)
	r = p + -1
	G = int32(uint32(q) >> 4)
	if G != 0 {
		p = r
		q = G
		goto n
	}
	aj = Fn9165(m, l1, 1, 20106596, 2, d+8+r+-1, 9-r)
	a = m.M
	s = aj
	goto d
l:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = ae
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(af)
	o = l + -1
	F = int32(uint32(n) >> 4)
	if F != 0 {
		l = o
		n = F
		goto o
	}
	ag = Fn9165(m, l1, 1, 20106596, 2, d+8+o+-1, 9-o)
	a = m.M
	s = ag
	goto d
k:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = ap
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(aq)
	A = y + -1
	K = int32(uint32(z) >> 4)
	if K != 0 {
		y = A
		z = K
		goto p
	}
	ar = Fn9165(m, g, 1, 20106596, 2, e+8+A+-1, 9-A)
	a = m.M
	B = ar
	goto c
j:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = am
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(an)
	x = v + -1
	J = int32(uint32(w) >> 4)
	if J != 0 {
		v = x
		w = J
		goto q
	}
	ao = Fn9165(m, g, 1, 20106596, 2, e+8+x+-1, 9-x)
	a = m.M
	B = ao
	goto c
}
func Fn10001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, z, b, A, B, n, C, D, e, o, p, E, F, G, H, l int32
	var d, I, q, J, c, K, r, j, L, N, O, k, g, i, P, h int32
	var Q, s, t, u, f, R, v, w int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, x int64
	var ah int64
	_ = y
	y = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	S = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = S
	A = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if A == 2 {
		l = 20510212
		goto e
	}
	B = 20510208
	n = b + 64
	C = 0
	D = m.G0
	e = D - 32
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = C
	p = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = T
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	if F != 2 {
		goto f
	}
	Fn4273(m, p)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = o
	H = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if H == G {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 32
	l = 20510212
e:
	d = b + 16
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 0
	J = m.G0
	c = J - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	r = Fn1799(m, I, K, c+8)
	a = m.M
	if r < q {
		goto g
	}
	if r != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+24, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
a:
	m.G0 = c + 64
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P != 1 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 80
	return
f:
	Fn8670(m, B, e+8)
	a = m.M
	goto c
j:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i < 1073741824 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	goto a
g:
	j = Fn4125(m)
	a = m.M
	if j == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, _consts[132]))
	if N == 2 {
		goto m
	}
	Fn8564(m, c+63)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, _consts[133]))
	if L == O {
		goto j
	}
	Fn8565(m, c+24, j)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	k = c + 24
	U = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	goto a
l:
	Fn8566(m, c+24)
	a = m.M
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = i + 1
	if i == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
o:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn9804(m, b+16, b+12, l2, l3)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q != 1 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto b
	}
d:
	Fn2144(m, h)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9805(m, b, u+8)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	x = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(int32(19608192))
	Fn8591(m, b+64, 16968084, b+16)
	a = m.M
	f = Fn12723(m, 112)
	a = m.M
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	ah = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = ah
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn10424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, x, y, i, o, z, j, b, p, f, g, q, r, k, A, c int32
	var l, s, B, t, n, C, D, E, F, u, G, h, d, v, w int32
	var H, I, J, K, L, N, O, P, Q, R int64
	if l3 == 0 {
		goto g
	}
	e = Fn12723(m, l3)
	a = m.M
	if e != 0 {
		goto h
	}
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	Fn12726(m, e)
	a = m.M
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if l3 == w {
		goto a
	}
	Fn12726(m, i)
	a = m.M
	return
j:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		goto b
	}
	b = o + 56
	p = j * 72
m:
	if l3 == 0 {
		g = 1
		goto d
	}
	f = Fn12723(m, l3)
	a = m.M
	if f == 0 {
		goto k
	}
	if l3 == 0 {
		g = f
		goto d
	}
	base.MemoryCopy(m, f, i, l3)
	g = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == -1 {
		goto n
	}
	r = b + 8
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	if k != q {
		goto e
	}
	A = m.G0
	c = A - 16
	m.G0 = c
	l = 4
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = s << 1
	if uint32(l) < uint32(t) {
		goto o
	}
	n = l
p:
	Fn8635(m, c+l, s, B, n, 8, 16)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 1 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, D, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l3 == 0 {
		goto r
	}
	base.MemoryCopy(m, e, l2, l3)
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != 0 {
		goto i
	}
	i = e
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x != 0 {
		goto l
	}
	i = 1
	goto c
f:
	v = p + -72
	if v != 0 {
		b = b + 72
		p = v
		goto m
	}
	goto b
n:
	d = Fn12723(m, 48)
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = k + 1
	u = 4
	G = *(*int32)(unsafe.Add(a, uint32(b+u)))
	h = G + k<<(uint(u)%32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto f
o:
	n = t
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	m.G0 = c + 16
	goto e
}
func Fn10607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, ab, s, c, I, J, ac, ad, i, ae, j, k, t, K, e int32
	var L, af, u, v, w, x, N, y, O, P, Q, f, ag, l, z, g int32
	var ah, n, A, o, ai, aj, R, B, d, S, T, ak, al, p, am, q int32
	var r, C, U, h, V, an, D, E, F, G, W, H, X, Y, Z int32
	var ao, ap, aq, ar, as, at, au int64
	var av, aw float64
	aa = m.G0
	b = aa - 128
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab == -1 {
		goto l
	}
	Fn9666(m, b, l1)
	a = m.M
	s = Fn12723(m, 72)
	a = m.M
	if s == 0 {
		goto m
	}
	c = b + 112
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I < 0 {
		goto n
	}
	J = 3
o:
	switch J {
	default:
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
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	P = b + 40
	Fn10560(m, P, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	ap = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	base.MemoryCopy(m, s, P, int32(72))
	Z = s
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = b + 128
	return
x:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		z = Q
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn12723(m, f)
	a = m.M
	if l == 0 {
		goto A
	}
	if f == 0 {
		z = l
		goto c
	}
	base.MemoryCopy(m, l, ag, f)
	z = l
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		A = Q
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = Fn12723(m, g)
	a = m.M
	if n == 0 {
		goto z
	}
	if g == 0 {
		A = n
		goto d
	}
	base.MemoryCopy(m, n, ah, g)
	A = n
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if o == 0 {
		goto e
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[120]))
	if aj <= ai {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
e:
	B = Fn12723(m, 72)
	a = m.M
	if B == 0 {
		goto x
	}
	d = b + 112
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S < 0 {
		goto B
	}
	T = 3
C:
	switch T {
	default:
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
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
b:
	Y = b + 40
	Fn10560(m, Y, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -2147483588
	base.MemoryCopy(m, B, Y, int32(72))
	Z = B
	goto w
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	goto a
f:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8633(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
	if O < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	goto a
u:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
	if 0 <= N {
		goto K
	}
	goto f
t:
	K = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if af != K {
		goto N
	}
	v = L
	w = K
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	av = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = av
	goto a
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto O
	}
	t = 4
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ac)
	goto a
n:
	J = I ^ -2147483648
	goto o
O:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = i << 2
	k = Fn12722(m, j)
	a = m.M
	if k == 0 {
		goto M
	}
	if j == 0 {
		t = k
		goto h
	}
	base.MemoryCopy(m, k, ae, j)
	t = k
	goto h
N:
	if e == 0 {
		v = 1
		w = 0
		goto g
	}
	u = Fn12722(m, e)
	a = m.M
	if u == 0 {
		goto L
	}
	if e == 0 {
		goto P
	}
	base.MemoryCopy(m, u, L, e)
P:
	v = u
	w = e
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	goto b
i:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8633(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
	if X < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	goto b
I:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
	if 0 <= W {
		goto Q
	}
	goto i
H:
	U = -1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if an != U {
		goto T
	}
	E = V
	F = U
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	aw = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aw
	goto b
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto U
	}
	C = 4
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = au
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ak)
	goto b
B:
	T = S ^ -2147483648
	goto C
U:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = p << 2
	r = Fn12722(m, q)
	a = m.M
	if r == 0 {
		goto S
	}
	if q == 0 {
		C = r
		goto k
	}
	base.MemoryCopy(m, r, am, q)
	C = r
	goto k
T:
	if h == 0 {
		E = 1
		F = 0
		goto j
	}
	D = Fn12722(m, h)
	a = m.M
	if D == 0 {
		goto R
	}
	if h == 0 {
		goto V
	}
	base.MemoryCopy(m, D, V, h)
V:
	E = D
	F = h
	goto j
}
func Fn11031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, q, w, h, f, D, E, d, F, G, l, am, n, an, ao, ap int32
	var aq, ar, as, at, x, H, I, J, K, y, L, N, O, au, P, Q int32
	var z, av, R, aw, c, r, S, T, ax, s, U, ay, t, V, i, az int32
	var W, o, j, k, A, X, B, C, aA, aB, Y, Z, aC, aD, aE, aF int32
	var aG, aa, aH, ab, aI, aJ, aK, aL, g, aM, ac, ad, aN, ae, aO, af int32
	var ag, aP, p, ah, u, aQ, b, aR, e int32
	var v, ai, aj, ak int64
	al = m.G0
	q = al - 16
	m.G0 = q
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	if w != 64 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = h + l4
	if uint32(l3) < uint32(f) {
		goto c
	}
	if uint32(f) < uint32(l4) {
		goto g
	}
	if h != 0 {
		goto h
	}
	z = 0
d:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l4
	r = z
i:
	S = aw + r&63*12
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s = ax
	U = T << 3
k:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if ay != r {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	V = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if uint32(V) <= uint32(t) {
		goto m
	}
	if uint32(l3) < uint32(c) {
		goto n
	}
	i = 0
	az = *(*int32)(unsafe.Add(a, uint32(R)+12))
	W = az + t*12
	o = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(l3-c) < uint32(o) {
		g = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(W)+4))
	k = l2 + c
	if uint32(o) < 4 {
		goto o
	}
	A = o + -4
	X = k + A
	if A == 0 {
		goto p
	}
	B = j
	C = k
q:
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aA != aB {
		g = i
		goto a
	}
	Y = 4
	Z = C + Y
	if uint32(Z) < uint32(X) {
		B = B + Y
		C = Z
		goto q
	}
p:
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	aD = *(*int32)(unsafe.Add(a, uint32(j+A)))
	if aC == aD {
		goto b
	}
	g = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM != 0 {
		goto e
	}
l:
	ac = U + -8
	if ac != 0 {
		s = s + 8
		U = ac
		goto k
	}
j:
	ad = c + h
	if uint32(l3) <= uint32(ad) {
		goto c
	}
	if c != l3 {
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
		ae = 1
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ad))))
		c = c + ae
		r = (r-av*aN)<<(uint(ae)%32) + aO
		goto i
	}
	aR = m.G0
	e = aR - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	ak = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ak | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19621200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = 19621216
	aQ = m.G0
	b = aQ - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto r
	}
	if uint32(l3) < uint32(f) {
		goto s
	}
	v = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(f) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = 0
	ag = 12
	aP = m.G0
	p = aP - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q + ag
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 19621196
	ah = 19630168
	Fn9160(m, af, p+8, ah, p+ag, ah, af, w, 19621232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = q + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
h:
	D = l2 + l4
	E = h & 7
	if uint32(h) < 8 {
		J = D
		K = 0
		goto u
	}
	d = D
	F = 0
	G = h & -8
v:
	l = 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	x = (((F<<(uint(l)%32)+am<<(uint(n)%32)+an)<<(uint(l)%32)+ao<<(uint(n)%32)+ap)<<(uint(l)%32)+aq<<(uint(n)%32)+ar)<<(uint(l)%32) + as<<(uint(n)%32) + at
	H = d + 8
	I = G + -8
	if I != 0 {
		d = H
		F = x
		G = I
		goto v
	}
	if E == 0 {
		z = x
		goto d
	}
	J = H
	K = x
u:
	y = J
	L = K
	N = E
w:
	O = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	P = L<<(uint(O)%32) + au
	Q = N + -1
	if Q != 0 {
		y = y + O
		L = P
		N = Q
		goto w
	}
	z = P
	goto d
n:
	Fn8618(m, c, l3, l3, 19621180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8611(m, t, V, 19621164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + c
	g = 1
	goto a
o:
	switch o {
	default:
		goto b
	case 1:
	case 2:
		goto x
	case 3:
		goto y
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aK != aL {
		g = i
		goto a
	}
	goto b
y:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aa = 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(k+aa))))
	ab = 16
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+aa))))
	if aG|aH<<(uint(ab)%32) == aI|aJ<<(uint(ab)%32) {
		goto b
	}
	g = i
	goto a
x:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aE == aF {
		goto b
	}
	g = i
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ai = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, N, A, l, B, aa, O, ab, f, P, g, h, p, C, ac, D int32
	var ad, Q, R, q, E, ae, F, S, T, U, G, i, af, H, V, ag int32
	var r, W, I, s, J, ah, K, n, j, t, ai, X, u, v, w, k int32
	var L, aj, d, e, x, o, y, ak, b int32
	var z, Y, Z int64
	c = 0
	N = -8
	A = l2 + l3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	B = l * 16843009
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	f = c
	P = c
e:
	if uint32(f) < uint32(l3) {
		goto f
	}
	d = c
	e = P
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
g:
	y = 19761248
	ak = m.G0
	b = ak - 32
	m.G0 = b
	if uint32(l3) < uint32(o) {
		goto h
	}
	if uint32(l3) < uint32(l3) {
		goto i
	}
	z = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(o) <= uint32(l3) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = w + 1
	if uint32(w) < uint32(l3) {
		f = o
		P = x
		goto e
	}
	goto g
f:
	g = l2 + f
	h = l3 - f
	if 3 < uint32(h) {
		goto k
	}
	p = g
	C = h
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l == ac {
		u = p
		v = C
		goto c
	}
	D = C + -1
	if D != 0 {
		p = p + 1
		C = D
		goto l
	}
	d = c
	e = D
	goto a
c:
	w = u - g + f
	if uint32(w) < uint32(O) {
		x = v
		goto b
	}
	k = w - O
	L = k + aa
	if uint32(L) < uint32(k) {
		x = k
		goto b
	}
	if uint32(l3) <= uint32(L) {
		x = k
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+L))))
	if aj != ab&255 {
		x = k
		goto b
	}
	d = 1
	e = k
	goto a
k:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = ad ^ B
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		goto m
	}
	q = g
	E = h
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if l == ae {
		u = q
		v = E
		goto c
	}
	F = E + -1
	if F != 0 {
		q = q + 1
		E = F
		goto n
	}
	d = c
	e = F
	goto a
m:
	S = g & 3
	T = 4 - S
	U = T + f
	G = g + T
	if uint32(h) < 9 {
		goto o
	}
	if l3+N < U {
		n = G
		j = h
		goto d
	}
	i = G
p:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	H = af ^ B
	V = -2139062144
	if (16843008-H|H)&V != V {
		n = i
		j = H
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	r = ag ^ B
	W = -2139062144
	if (16843008-r|r)&W != W {
		n = i
		j = r
		goto d
	}
	I = i + 8
	if uint32(I) <= uint32(A+N) {
		i = I
		goto p
	}
	n = I
	j = r
d:
	if uint32(n) < uint32(A) {
		goto q
	}
	d = c
	e = j
	goto a
o:
	if !(uint32(U) < uint32(l3)) {
		d = c
		e = h
		goto a
	}
	s = G
	J = l3 + -4 + S - f
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if l == ah {
		u = s
		v = J
		goto c
	}
	K = J + -1
	if K != 0 {
		s = s + 1
		J = K
		goto r
	}
	d = c
	e = K
	goto a
q:
	t = n
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if l == ai {
		u = t
		v = j
		goto c
	}
	X = t + 1
	if X != A {
		t = X
		goto s
	}
	d = c
	e = j
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, T, i, U, j, V, k, l, e, n, y, o, z, A, B, C int32
	var D, E, F, G, H, p, f, q, I, J, r, K, g, s, L, N int32
	var O, P, Q, R, t, d, u, h, v, S, w, b, c int32
	x = 0
	if uint32(l2) < uint32(l3) {
		goto e
	}
	b = l2
	c = x
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
e:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 3 < uint32(l3-l2) {
		goto f
	}
	l = 1
	e = l2
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == n {
		b = e
		c = l
		goto a
	}
	if k == n {
		b = e
		c = l
		goto a
	}
	if j == n {
		b = e
		c = l
		goto a
	}
	y = e + 1
	if y != l3 {
		e = y
		goto g
	}
	w = l3 + -1
c:
	b = w
	c = 0
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = k * 16843009
	A = o ^ z
	B = -2139062144
	if (16843008-A|A)&B != B {
		goto d
	}
	C = j * 16843009
	D = o ^ C
	E = -2139062144
	if (16843008-D|D)&E != E {
		goto d
	}
	F = i * 16843009
	G = o ^ F
	H = -2139062144
	if (16843008-G|G)&H == H {
		goto h
	}
d:
	p = 1
	f = l2
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i == q {
		b = f
		c = p
		goto a
	}
	if k == q {
		b = f
		c = p
		goto a
	}
	if j == q {
		b = f
		c = p
		goto a
	}
	I = f + 1
	if I != l3 {
		f = I
		goto i
	}
	w = l3 + -1
	goto c
h:
	J = -4
	r = l2&J + 4
	K = l3 + J
	if uint32(K) < uint32(r) {
		d = r
		goto b
	}
	g = r
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	L = s ^ z
	N = -2139062144
	if (16843008-L|L)&N != N {
		d = g
		goto b
	}
	O = s ^ C
	P = -2139062144
	if (16843008-O|O)&P != P {
		d = g
		goto b
	}
	Q = s ^ F
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		d = g
		goto b
	}
	t = g + 4
	if uint32(t) <= uint32(K) {
		g = t
		goto j
	}
	d = t
b:
	if !(uint32(d) < uint32(l3)) {
		b = d
		c = x
		goto a
	}
	u = 1
	h = d
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == v {
		b = h
		c = u
		goto a
	}
	if k == v {
		b = h
		c = u
		goto a
	}
	if j == v {
		b = h
		c = u
		goto a
	}
	S = h + 1
	if S != l3 {
		h = S
		goto k
	}
	w = l3 + -1
	goto c
}
func Fn11052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, o, p, d, s, w, h, x, y, z, A, B, C, D, E, F int32
	var t, G, H, i, I, J, K, L, N, u, q, Y, b, j, k, O int32
	var P, Q, l, R, S, e, n, Z, aa, T, v, U, f, ab, c int32
	var r, V, W, X int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	g = 0
	if uint32(l5) <= uint32(l4) {
		f = g
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+257)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+256)))
	d = l2 + l4
	s = l5 - l4
	if 3 < uint32(s) {
		goto f
	}
	w = s
	h = d
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == x {
		e = h
		goto a
	}
	if o == x {
		e = h
		goto a
	}
	y = w + -1
	if y != 0 {
		w = y
		h = h + 1
		goto g
	}
	f = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
h:
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	X = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19620940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = e - d + l4
	if uint32(l3) <= uint32(n) {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Z))))
	T = n - aa
	if uint32(n) < uint32(T) {
		goto i
	}
	v = T
j:
	if uint32(v) < uint32(l4) {
		goto k
	}
	U = v
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	f = 2
	goto b
e:
	Q = s
	l = d
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if p == R {
		e = l
		goto a
	}
	if o == R {
		e = l
		goto a
	}
	S = Q + -1
	if S != 0 {
		Q = S
		l = l + 1
		goto m
	}
	f = g
	goto b
c:
	if uint32(t) <= uint32(j) {
		f = g
		goto b
	}
	k = j
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p == O {
		e = k
		goto a
	}
	if o == O {
		e = k
		goto a
	}
	P = k + 1
	if P != t {
		k = P
		goto n
	}
	f = g
	goto b
d:
	q = 19623868
	Y = m.G0
	b = Y - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto o
	}
	if uint32(l3) < uint32(l5) {
		goto p
	}
	r = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = p * 16843009
	B = z ^ A
	C = -2139062144
	if (16843008-B|B)&C != C {
		goto e
	}
	D = o * 16843009
	E = z ^ D
	F = -2139062144
	if (16843008-E|E)&F != F {
		goto e
	}
	t = l2 + l5
	G = 4 - d&3
	H = d + G
	if l5+-4 < G+l4 {
		j = H
		goto c
	}
	i = H
r:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = I ^ A
	K = -2139062144
	if (16843008-J|J)&K != K {
		j = i
		goto c
	}
	L = I ^ D
	N = -2139062144
	if (16843008-L|L)&N != N {
		j = i
		goto c
	}
	u = i + 4
	if uint32(u) <= uint32(t+-4) {
		i = u
		goto r
	}
	j = u
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	W = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	V = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = 0
	goto j
k:
	U = l4
	goto l
}
func Fn11071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, N, b, f, D, h, O, P, i, Q, R, d, j, E, S, T int32
	var k, l, U, n, F, V, W, o, p, X, q, G, Y, r, Z, s int32
	var H, g, aa, e, t, I, ab, ac, u, v, ad, w, J, ae, af, x int32
	var y, ag, z, K, ah, A, ai, aj, ak, al, L, am, an, ao, ap, aq int32
	var ar, B, as, at, au, av, aw, ax, ay, az, aA, c int32
	var aB, aC, aD int64
	C = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if O == C {
		goto e
	}
	c = 1
a:
	m.G0 = b + 48
	return c
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto f
	}
	i = 1
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, i)
	a = m.M
	if Q != 0 {
		c = i
		goto a
	}
	R = m.G0
	d = R - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto g
	}
	if E&67108864 != 0 {
		goto h
	}
	S = Fn8900(m, j, l1)
	a = m.M
	r = S
b:
	m.G0 = d + 16
	if r != 0 {
		c = i
		goto a
	}
i:
	L = l0 + 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if am&128 != 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 19774836, 2)
	a = m.M
	if aq == 0 {
		goto k
	}
	c = 1
	goto a
f:
	Z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if Z == 0 {
		goto l
	}
	c = 1
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 9
	p = W
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+o+-2))) = uint8(X)
	q = o + -1
	G = int32(uint32(p) >> 4)
	if G != 0 {
		o = q
		p = G
		goto m
	}
	Y = Fn9165(m, l1, 1, 20106596, 2, d+8+q+-1, 9-q)
	a = m.M
	r = Y
	goto b
g:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 9
	l = T
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+k+-2))) = uint8(U)
	n = k + -1
	F = int32(uint32(l) >> 4)
	if F != 0 {
		k = n
		l = F
		goto n
	}
	V = Fn9165(m, l1, 1, 20106596, 2, d+8+n+-1, 9-n)
	a = m.M
	r = V
	goto b
l:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	g = b + 32
	aa = m.G0
	e = aa - H
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I&33554432 != 0 {
		goto o
	}
	if I&67108864 != 0 {
		goto p
	}
	ab = Fn8900(m, t, g)
	a = m.M
	A = ab
c:
	m.G0 = e + 16
	if A != 0 {
		c = s
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19630309, 2)
	a = m.M
	if al != 0 {
		c = s
		goto a
	}
	goto i
p:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	x = 9
	y = af
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+x+-2))) = uint8(ag)
	z = x + -1
	K = int32(uint32(y) >> 4)
	if K != 0 {
		x = z
		y = K
		goto q
	}
	ah = Fn9165(m, g, 1, 20106596, 2, e+8+z+-1, 9-z)
	a = m.M
	A = ah
	goto c
o:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 9
	v = ac
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+u+-2))) = uint8(ad)
	w = u + -1
	J = int32(uint32(v) >> 4)
	if J != 0 {
		u = w
		v = J
		goto r
	}
	ae = Fn9165(m, g, 1, 20106596, 2, e+8+w+-1, 9-w)
	a = m.M
	A = ae
	goto c
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 19775928, 1)
	a = m.M
	c = aA
	goto a
j:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	as = Fn11072(m, L, b+32)
	a = m.M
	if as != 0 {
		c = B
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 19630309, 2)
	a = m.M
	if aw != 0 {
		c = B
		goto a
	}
	goto d
k:
	ar = Fn11072(m, L, l1)
	a = m.M
	if ar == 0 {
		goto d
	}
	c = 1
	goto a
}
func Fn11109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, P, d, Q, j, f, v, w, R, x, n, e, y, z, A, B int32
	var g, i, C, S, D, T, E, U, F, G, o, H, p, q, I, J int32
	var K, r, s, V, b, L, t, u, W, c int32
	var k, N, l, O int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	d = Fn12723(m, 100)
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = Q + (j ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(f)
	if 12 <= uint32(f) {
		goto b
	}
	v = 2
	w = h + j<<(uint(v)%32)
	R = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = f << (uint(v) % 32)
	if x == 0 {
		goto c
	}
	base.MemoryCopy(m, d+4, w+8, x)
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+50)) = uint16(j)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	e = n + 1
	if 12 <= uint32(n) {
		goto d
	}
	if P-j != e {
		goto e
	}
	y = e << 2
	if y == 0 {
		goto f
	}
	base.MemoryCopy(m, d+52, h+j<<2+56, y)
f:
	z = 3
	A = e & z
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(n) < uint32(z) {
		o = 0
		goto g
	}
	g = 3
	i = d + 64
h:
	C = *(*int32)(unsafe.Add(a, uint32(i+-12)))
	S = g + -3
	*(*uint16)(unsafe.Add(a, uint32(C)+48)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	D = *(*int32)(unsafe.Add(a, uint32(i+-8)))
	T = g + -2
	*(*uint16)(unsafe.Add(a, uint32(D)+48)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	E = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	U = g + -1
	*(*uint16)(unsafe.Add(a, uint32(E)+48)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint16)(unsafe.Add(a, uint32(F)+48)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	G = g + 4
	if 0-e&28+G != 3 {
		g = G
		i = i + 16
		goto h
	}
	if A == 0 {
		goto i
	}
	o = g + 1
g:
	H = A
	p = o
	q = o<<2 + d + 52
j:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*uint16)(unsafe.Add(a, uint32(I)+48)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	J = H + -1
	if J != 0 {
		H = J
		p = p + 1
		q = q + 4
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return
e:
	Fn8594(m, 19620692, 81, 19620732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = 0
	t = 12
	u = 19620444
	W = m.G0
	c = W - 32
	m.G0 = c
	if uint32(t) < uint32(e) {
		goto k
	}
	l = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(L) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 0
	r = 11
	s = 19622632
	V = m.G0
	b = V - 32
	m.G0 = b
	if uint32(r) < uint32(f) {
		goto m
	}
	k = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(K) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn11121(m, 100, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	O = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, j, s, e, t, as, Q, at, u, R, C, S, T, U, f, au int32
	var k, av, b, aw, g, ax, V, l, h, i, v, W, X, Y, Z, w int32
	var aa, x, ab, D, E, F, c, d, G, ay, y, n, az, aA, z, ac int32
	var o, H, p, I, J, aB, aC, ad, ae, K, af, A, aD, aE, ag, B int32
	var ah, aF, q, ai, aj, ak, L, aG, aH, N, aI, aJ, r, al, am, an int32
	var O, aK, aL, aM, P, ao, ap, aN, aq, aO int32
	_, _ = as, aw
	ar = m.G0
	j = ar - 16
	m.G0 = j
	s = l0 + 72
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = 17
	as = base.B2i32(uint32(t) < uint32(e))
	if uint32(t) < uint32(e) {
		goto k
	}
	Q = t
l:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(e) {
		goto m
	}
	u = e
n:
	R = base.I32_div_u_s(l2-l1, int32(3))
	if uint32(R) <= uint32(Q-u) {
		y = e
		goto e
	}
	C = u + R
	if uint32(C) < uint32(u) {
		goto f
	}
	S = 0
	T = C - base.B2i32(C != S)
	if T < S {
		goto f
	}
	U = j + 8
	f = int32(1) << (uint(32-base.I32_clz(T)) % 32)
	au = m.G0
	k = au - 16
	m.G0 = k
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aw = base.B2i32(17 < uint32(b))
	if 17 < uint32(b) {
		goto o
	}
	g = b
p:
	if uint32(f) < uint32(g) {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = l0 + 4
	if 17 < uint32(b) {
		goto r
	}
	l = V
s:
	if 17 < uint32(b) {
		goto t
	}
	h = 17
u:
	if uint32(f) < 18 {
		goto v
	}
	if b == f {
		D = -1
		goto b
	}
	i = f << 2
	v = 0
	if uint32(f) <= 1073741823 {
		goto w
	}
	c = v
	d = i
a:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	m.G0 = k + 16
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if G == -1 {
		goto x
	}
	if G != 0 {
		goto y
	}
f:
	Fn8594(m, 19759052, 35, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = j + 16
	return
y:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11121(m, aO, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = l0 + 4
	if 18 <= uint32(y) {
		goto z
	}
	z = 17
	ac = n
	o = y
	H = s
A:
	if uint32(z) <= uint32(o) {
		K = l1
		af = o
		goto B
	}
	p = l1
	I = ac + o<<2
	J = o
C:
	if p == l2 {
		goto D
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	*(*int32)(unsafe.Add(a, uint32(I))) = aB | aC<<16 | -16777216
	ad = p + 3
	ae = J + 1
	if z != ae {
		p = ad
		I = I + 4
		J = ae
		goto C
	}
	K = ad
	af = z
B:
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	if K == l2 {
		goto c
	}
	A = K
E:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	ag = aD | aE<<16 | -16777216
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(B) < 18 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah != B {
		N = ah
		goto g
	}
	aF = m.G0
	q = aF - 16
	m.G0 = q
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ai) < 18 {
		ak = ai
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj < 0 {
		goto H
	}
	ak = aj
G:
	Fn11242(m, q+8, l0, int32(1)<<(uint(32-base.I32_clz(ak))%32))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L == -1 {
		goto I
	}
	if L != 0 {
		goto J
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = e
	goto l
m:
	u = at
	goto n
x:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	y = ay
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c = -1
	d = F
	goto a
q:
	Fn8672(m, 19759952, 32, 19759984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g = av
	goto p
r:
	l = ax
	goto s
t:
	h = b
	goto u
b:
	c = D
	d = h
	goto a
K:
	Fn12725(m, l)
	a = m.M
	D = W
	goto b
w:
	if uint32(i) <= 2147483644 {
		goto L
	}
	c = v
	d = i
	goto a
v:
	W = -1
	if uint32(b) < 18 {
		D = W
		goto b
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	Y = g << 2
	if Y == X {
		goto M
	}
	base.MemoryCopy(m, V, l, Y)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	Z = h << 2
	if 1073741823 < uint32(b) {
		goto N
	}
	if uint32(Z) < 2147483645 {
		goto K
	}
N:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	Fn8600(m, 20105300, 43, k+8, 19697296, 19759036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if uint32(b) < 18 {
		goto O
	}
	w = h << 2
	if 1073741823 < uint32(b) {
		c = v
		d = w
		goto a
	}
	if 2147483645 <= uint32(w) {
		c = v
		d = w
		goto a
	}
	aa = Fn12728(m, l, i)
	a = m.M
	if aa == 0 {
		goto h
	}
	E = aa
	F = w
	goto d
P:
	ab = g << 2
	if ab == 0 {
		E = x
		F = h
		goto d
	}
	base.MemoryCopy(m, x, l, ab)
	E = x
	F = h
	goto d
h:
	c = 4
	d = i
	goto a
O:
	x = Fn12722(m, i)
	a = m.M
	if x != 0 {
		goto P
	}
	goto h
z:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = y
	ac = aA
	o = az
	H = n
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	goto c
i:
	aq = A + 3
	if aq != l2 {
		A = aq
		goto E
	}
	goto c
F:
	if B != 17 {
		P = s
		ao = B
		ap = n
		goto j
	}
	aJ = m.G0
	r = aJ - 16
	m.G0 = r
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(al) < 18 {
		an = al
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am < 0 {
		goto R
	}
	an = am
Q:
	Fn11242(m, r+8, l0, int32(1)<<(uint(32-base.I32_clz(an))%32))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if O == -1 {
		goto S
	}
	if O != 0 {
		goto T
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aI+N<<2))) = ag
	goto i
U:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = aH
	goto g
J:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8571(m, L, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = q + 16
	goto U
j:
	*(*int32)(unsafe.Add(a, uint32(ap+ao<<2))) = ag
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
	goto i
V:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = n
	ao = aL
	ap = aM
	goto j
T:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8571(m, O, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.G0 = r + 16
	goto V
}
func Fn11430(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, n, c, d, t, g, j, e, h, u, i, k, f, o, p int32
	var q, l, r, v int32
	var w, x, y, z int64
	s = m.G0
	b = s - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.T0[n].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if w^2375203474875045480|(x^3458144129655688005) == 0 {
		goto c
	}
	m.T0[n].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(y^-5046843186896832932|(z^2648505749699871217) == 0) == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto e
	}
	k = 1
a:
	f = Fn12723(m, 12)
	a = m.M
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	o = f
g:
	p = o
	q = 19764120
h:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == l {
		goto i
	}
	m.T0[r].(func(*base.Module, int32))(m, l1)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v != 0 {
		Fn12726(m, l1)
		a = m.M
	}
	m.G0 = b + 16
	return
f:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn12723(m, c)
	a = m.M
	if i == 0 {
		goto j
	}
	if c == 0 {
		k = i
		goto a
	}
	base.MemoryCopy(m, i, u, c)
	k = i
	goto a
d:
	h = Fn12723(m, 8)
	a = m.M
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(h))) = 19764081
	p = h
	q = 19764104
	goto h
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto n
	}
	j = 1
b:
	e = Fn12723(m, 12)
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	o = e
	goto g
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = Fn12723(m, d)
	a = m.M
	if g == 0 {
		goto m
	}
	if d == 0 {
		j = g
		goto b
	}
	base.MemoryCopy(m, g, t, d)
	j = g
	goto b
}
func Fn11497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aB, b, aC, Y, g, C, v, aD, aE, c, D, Z, aa, ab, w int32
	var E, aF, ac, x, ad, F, G, h, H, ae, i, af, y, z, aG, o int32
	var ag, I, ah, ai, aj, ak, al, d, am, J, an, ao, A, ap, aq, ar int32
	var aH, aI, p, aJ, K, j, e, as, aK, L, aL, q, N, O, P, at int32
	var aM, k, Q, aN, aO, R, r, au, B, l, f, av, aP, S, aQ, s int32
	var T, U, V, aw, aR, n, W, aS, aT, X, t, ax, aU int32
	var ay, az, aA, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	u = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aC)
	Y = 10
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	v = u
h:
	Fn12188(m, b+8, b+16)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aD != 0 {
		v = v + 1
		goto h
	}
	if g == 0 {
		c = v
		goto i
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C+g+-1))))
	c = v + base.B2i32(aE == 10)
i:
	if uint32(c) < 2 {
		F = 0
		goto f
	}
	if uint32(c) < 1000 {
		w = c
		E = 10
		goto j
	}
	D = c
	Z = 10
k:
	aa = base.I32_div_u_s(D, int32(10000))
	ab = Z + -4
	if 9999999 < uint32(D) {
		D = aa
		Z = ab
		goto k
	}
	w = aa
	E = ab
j:
	if uint32(w) <= 9 {
		ac = w
		x = E
		goto l
	}
	aF = base.I32_div_u_s(w&65535, int32(100))
	ac = aF
	x = E + -2
l:
	if ac == 0 {
		goto m
	}
	ad = x + -1
n:
	F = 10 - ad
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 17179869184
	G = b + 16
	h = b + 56
	if 178956971 <= uint32(c) {
		goto o
	}
	H = c * 12
	if H != 0 {
		goto p
	}
	i = 4
	af = 0
q:
	if uint32(c) < 2 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if y == 0 {
		goto s
	}
	z = y * 24
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = i
	ag = c + -1
t:
	I = Fn12722(m, z)
	a = m.M
	if I == 0 {
		goto u
	}
	if z == 0 {
		goto v
	}
	base.MemoryCopy(m, I, aG, z)
v:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = y
	*(*int32)(unsafe.Add(a, uint32(o+4))) = I
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	ah = o + 12
	ai = ag + -1
	if ai != 0 {
		o = ah
		ag = ai
		goto t
	}
	p = ah
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aJ
	aV = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aV
g:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 17179869184
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	j = b + 16
	e = b + 56
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if as == aK {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L != aL {
		goto x
	}
	Fn11593(m, b+28)
	a = m.M
x:
	q = L + 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	O = N + L*24
	aZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(O))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = a1
	if uint32(q) < 2 {
		goto c
	}
	if uint32(q) < 21 {
		goto y
	}
	Fn12050(m, N, q)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	l = b + 16
	f = b + 56
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if av == aP {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if S != aQ {
		goto A
	}
	Fn11593(m, b+28)
	a = m.M
A:
	s = S + 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	U = T + S*24
	a8 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(U))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = ba
	if uint32(s) < 2 {
		goto e
	}
	if uint32(s) < 21 {
		goto B
	}
	Fn12050(m, T, s)
	a = m.M
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aU
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	m.G0 = b + 80
	return
m:
	if x == 10 {
		F = 0
		goto f
	}
	ad = x
	goto n
u:
	Fn8633(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8633(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ae = Fn12722(m, H)
	a = m.M
	if ae == 0 {
		goto C
	}
	i = ae
	af = c
	goto q
r:
	if c != 0 {
		p = i
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if aH == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn12725(m, aI)
	a = m.M
	goto g
s:
	aj = c + -1
	ak = 3
	al = aj & ak
	if uint32(c+-2) < uint32(ak) {
		ao = i
		goto D
	}
	d = i
	am = aj & -4
E:
	ay = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	az = 4
	*(*int64)(unsafe.Add(a, uint32(d+40))) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d+32))) = aA
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ay
	*(*int64)(unsafe.Add(a, uint32(d+16))) = az
	*(*int64)(unsafe.Add(a, uint32(d+8))) = aA
	J = d + 48
	an = am + -4
	if an != 0 {
		d = J
		am = an
		goto E
	}
	if al == 0 {
		p = J
		goto b
	}
	ao = J
D:
	A = ao
	ap = al
F:
	*(*int64)(unsafe.Add(a, uint32(A))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(A+8))) = 0
	aq = A + 12
	ar = ap + -1
	if ar != 0 {
		A = aq
		ap = ar
		goto F
	}
	p = aq
	goto b
c:
	goto d
w:
	P = as + -1
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(at) <= uint32(P) {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = aM + P*12
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != aN {
		goto H
	}
	Fn11593(m, k)
	a = m.M
H:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = aO + Q*24
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(R))) = a4
	r = Q + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	if uint32(r) < 2 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(r) < 21 {
		goto I
	}
	Fn12050(m, au, r)
	a = m.M
	goto d
y:
	Fn12187(m, N, q)
	a = m.M
	goto c
G:
	Fn8611(m, P, at, 19830532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn12187(m, au, r)
	a = m.M
	goto d
e:
	goto a
z:
	V = av + -1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aw) <= uint32(V) {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aR + V*12
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if W != aS {
		goto K
	}
	Fn11593(m, n)
	a = m.M
K:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = aT + W*24
	bb = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bd
	t = W + 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	if uint32(t) < 2 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(t) < 21 {
		goto L
	}
	Fn12050(m, ax, t)
	a = m.M
	goto a
B:
	Fn12187(m, T, s)
	a = m.M
	goto e
J:
	Fn8611(m, V, aw, 19830532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn12187(m, ax, t)
	a = m.M
	goto a
}
func Fn11557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, r, A, B, d, k, C, D, e, l, s, f, n, o int32
	var g, E, p, q, t, u, v, F, w, h, i, j, G, c, H int32
	var x int64
	y = m.G0
	b = y - 64
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(r) <= uint32(l4) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int8)(unsafe.Add(a, uint32(A+l4))))
	if B <= -65 {
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 64
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<(uint(x)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4956))<<(uint(x)%64) | base.I64_extend_i32_u(b+36)
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16778523
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
j:
	if uint32(l4) < uint32(d) {
		goto k
	}
	if l4 != d {
		goto d
	}
	h = l2
	i = l3
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	if l4 == r {
		goto i
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = l + -1
	if uint32(d) < uint32(s) {
		goto j
	}
	f = l
	n = l2
	o = l3
	g = l4
l:
	if uint32(d) <= uint32(g) {
		goto m
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(k+g))))
	if -65 < E {
		h = n
		i = o
		goto b
	}
n:
	p = 0
	if f == p {
		j = p
		goto a
	}
	q = f + -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if uint32(f) < uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	Fn11558(m, b+48, l5, l6, b+8)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u == 2 {
		goto o
	}
	if u != 1 {
		j = p
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = q
	n = t
	o = v
	g = v
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	j = 2
	goto a
m:
	if g == d {
		h = n
		i = o
		goto b
	}
	goto n
d:
	w = 0
	if l == w {
		j = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	goto f
k:
	F = int32(*(*int8)(unsafe.Add(a, uint32(k+l4))))
	if -65 < F {
		h = l2
		i = l3
		goto b
	}
	goto d
	goto d
}
func Fn11632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	a := m.M
	var K, q, b, g, L, c, r, N, s, i, t, u, O, j, P, Q int32
	var v, w, x, R, y, z, S, A, T, e, k, l, B, h, C, D int32
	var U, E, n, o, V, p, F, W, f, X, Y, d int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, G int64
	var H, I, J int64
	K = m.G0
	q = 64
	b = K - q
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = m.G0
	c = L - q
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(r) <= uint32(g) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	s = *(*int32)(unsafe.Add(a, uint32(N+g<<2)))
	if s != 0 {
		goto f
	}
	Fn11629(m, c, l1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == -2 {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = t
a:
	m.G0 = c + 64
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == -2 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
b:
	m.G0 = b + 64
	return
i:
	Fn8611(m, g, u, 19768788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	goto a
e:
	Fn8611(m, g, r, 19768772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(u) <= uint32(g) {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	*(*int32)(unsafe.Add(a, uint32(O+g<<2))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if j != P {
		goto j
	}
	Fn11551(m, l1+328)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+336)) = j + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	*(*int32)(unsafe.Add(a, uint32(Q+j<<2))) = g
	goto a
h:
	an = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+652)))
	G = base.I64_extend_i32_u(v)<<43 | l4 | an<<42
	x = l1 + 396
	R = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	z = y + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	e = T
	k = 0
	l = l3
c:
	if k&1 == 0 {
		goto k
	}
	if uint32(e) < uint32(z) {
		goto l
	}
	B = e
m:
	h = e
n:
	if B == h {
		goto d
	}
	if h == 256 {
		goto o
	}
	C = h + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(x+h))))
	if l&255 == D {
		h = C
		goto n
	}
	E = h + 0
	n = D
	o = C
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+44+E))))
	p = int32(int64(l2<<(uint(R)%32)) + int64(V))
	if uint32(A) <= uint32(p) {
		goto q
	}
	F = S + p<<3
	H = *(*int64)(unsafe.Add(a, uint32(F)))
	if 8796093022208 <= uint64(H) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = G
	e = o
	k = 1
	l = n
	goto c
o:
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(X)
	Y = m.G0
	d = Y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19767240
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	J = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(J)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(J)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19776148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = m.G0
	f = W - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	I = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = I | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = I | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19771484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 22
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19768748
	*(*int32)(unsafe.Add(a, uint32(l0))) = 46
	goto b
r:
	if H == G {
		e = o
		k = 1
		l = n
		goto c
	}
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto b
k:
	if uint32(y) < uint32(e) {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x+e))))
	E = e
	n = U
	o = e + 1
	goto p
l:
	B = z
	goto m
}
func Fn11668(m *base.Module, l0 int32) {
	a := m.M
	var U, V, s, t, g, c, h, u, i, v, j, k, w, l, x, y int32
	var n, z, A, B, C, D, d, W, E, F, G, X, H, Y, I, J int32
	var o, p, K, L, b, N, q, O, e, Z, P, Q, aa, R, ab int32
	var ac, r, ad, S, T, f int64
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12726(m, V)
		a = m.M
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
	} else {
		g = 0
		for {
			c = s + g<<5
			h = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if h == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if u == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(c)))
					ac = *(*int64)(unsafe.Add(a, uint32(i)))
					v = u
					j = i
					k = i + 8
					r = (ac ^ -1) & -9187201950435737472
					for {
						if r != 0 {
							n = j
							z = k
							f = r
						} else {
							w = j
							l = k
							for {
								x = l + 8
								y = w + -96
								ad = *(*int64)(unsafe.Add(a, uint32(l)))
								S = -9187201950435737472
								T = ad & S
								if T == S {
									w = y
									l = x
									continue
								}
								break
								break
							}
							n = y
							z = x
							f = T ^ -9187201950435737472
						}
						A = n + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(f)))>>3))*12
						B = A + -12
						C = *(*int32)(unsafe.Add(a, uint32(B)))
						D = *(*int32)(unsafe.Add(a, uint32(C)))
						*(*int32)(unsafe.Add(a, uint32(C))) = D + -1
						if D != 1 {
						} else {
							d = *(*int32)(unsafe.Add(a, uint32(B)))
							W = *(*int32)(unsafe.Add(a, uint32(A+-8)))
							if d == -1 {
							} else {
								E = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = E + -1
								if E != 1 {
								} else {
									if uint32(W+11) < 4 {
									} else {
										Fn12725(m, d)
										a = m.M
									}
								}
							}
						}
						F = v + -1
						if F != 0 {
							v = F
							j = n
							k = z
							r = (f + -1) & f
							continue
						}
						break
						break
					}
				}
				G = h * 12 & -8
				if G+h == -25 {
				} else {
					X = *(*int32)(unsafe.Add(a, uint32(c)))
					Fn12726(m, X-G+-16)
					a = m.M
				}
			}
			H = g + 1
			if H != t {
				g = H
				continue
			}
			break
			break
		}
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Y == 0 {
	} else {
		Fn12726(m, s)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J == 0 {
	} else {
		o = 0
		for {
			p = I + o*12
			K = *(*int32)(unsafe.Add(a, uint32(p)+4))
			L = *(*int32)(unsafe.Add(a, uint32(p)+8))
			if L == 0 {
			} else {
				b = K
				N = L
				for {
					q = *(*int32)(unsafe.Add(a, uint32(b)))
					if q == 0 {
					} else {
						O = *(*int32)(unsafe.Add(a, uint32(q)))
						*(*int32)(unsafe.Add(a, uint32(q))) = O + -1
						if O != 1 {
						} else {
							e = *(*int32)(unsafe.Add(a, uint32(b)))
							Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
							if e == -1 {
							} else {
								P = *(*int32)(unsafe.Add(a, uint32(e)+4))
								*(*int32)(unsafe.Add(a, uint32(e)+4)) = P + -1
								if P != 1 {
								} else {
									if uint32(Z+11) < 4 {
									} else {
										Fn12725(m, e)
										a = m.M
									}
								}
							}
						}
					}
					Q = N + -1
					if Q != 0 {
						b = b + 8
						N = Q
						continue
					}
					break
					break
				}
			}
			aa = *(*int32)(unsafe.Add(a, uint32(p)))
			if aa == 0 {
			} else {
				Fn12726(m, K)
				a = m.M
			}
			R = o + 1
			if R != J {
				o = R
				continue
			}
			break
			break
		}
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab == 0 {
	} else {
		Fn12726(m, I)
		a = m.M
	}
	return
}
func Fn11719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, c, n, ag, ah, h, ai, d, C, aj, ak, D, p, E, q, F int32
	var G, al, H, r, i, am, e, I, an, ao, J, s, K, t, L, N int32
	var ap, u, j, v, O, k, aq, f, P, ar, as, Q, w, R, x, S int32
	var T, l, U, V, at, g, W, au, av, X, y, Y, z, Z, aa, ab int32
	var ac, ad, A, B, aw, b int32
	var o, ae int64
	af = m.G0
	c = af - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+354)))
	if ag != 1 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+355)))
	if ah != 0 {
		goto g
	}
f:
	h = c + 20
	ai = m.G0
	d = ai - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+354)))
	if aj != 1 {
		D = 0
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+355)))
	D = ak
h:
	Fn11531(m, d, l1, l2, l3, l4, l5)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != 2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
b:
	m.G0 = d + 16
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G != 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
a:
	m.G0 = c + 32
	return
g:
	al = *(*int32)(unsafe.Add(a, uint32(n)+324))
	H = *(*int32)(unsafe.Add(a, uint32(al)+16))
	r = H << 1
	if uint32(l5) < uint32(r) {
		goto k
	}
	i = c + 20
	am = m.G0
	e = am - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+354)))
	if an != 1 {
		J = 0
		goto l
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I)+355)))
	J = ao
l:
	Fn11531(m, e, l1, l2, l3, l4, l5)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K != 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
c:
	m.G0 = e + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N != 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto a
i:
	if E != 1 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Fn11530(m, h, l3, p, q, q, d)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto a
r:
	ad = 0
	A = 2
	B = 19770576
	aw = m.G0
	b = aw - 32
	m.G0 = b
	if uint32(A) < uint32(l5) {
		goto s
	}
	o = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ad) <= uint32(l5) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	goto a
k:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+348))
	if ap == 1 {
		goto v
	}
	u = H << 3
	j = Fn12723(m, u)
	a = m.M
	if j == 0 {
		goto u
	}
	v = u + -4
	if v == 0 {
		goto w
	}
	base.MemoryFill(m, j, int32(0), v)
w:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(v+j))) = O
	k = c + 20
	aq = m.G0
	f = aq - 16
	m.G0 = f
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+354)))
	if ar != 1 {
		Q = O
		goto x
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+355)))
	Q = as
x:
	Fn11531(m, f, l1, l2, l3, j, r)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != 2 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
d:
	m.G0 = f + 16
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T != 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
A:
	Fn12726(m, j)
	a = m.M
	goto a
m:
	if K != 1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	Fn11530(m, i, l3, s, t, t, e)
	a = m.M
	goto c
z:
	ac = l5 << 2
	if ac == 0 {
		goto D
	}
	base.MemoryCopy(m, l4, j, ac)
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto A
v:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	l = c + 20
	U = c + 12
	V = 2
	at = m.G0
	g = at - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(W)+354)))
	if au != 1 {
		X = 0
		goto E
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(W)+355)))
	X = av
E:
	Fn11531(m, g, l1, l2, l3, U, V)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
e:
	m.G0 = g + 16
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aa == 2 {
		goto q
	}
	if 3 <= uint32(l5) {
		goto r
	}
	ab = l5 << 2
	if ab == 0 {
		goto G
	}
	base.MemoryCopy(m, l4, c+12, ab)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	goto a
y:
	if R != 1 {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Q&1 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	Fn11530(m, k, l3, w, x, x, f)
	a = m.M
	goto d
F:
	if Y != 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X&1 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	Fn11530(m, l, l3, y, z, z, g)
	a = m.M
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, aA, b, aB, aC, aD, aE, aF, g, k, o, h, R, S, T, U int32
	var aG, V, aH, aI, aJ, aK, W, X, p, aL, aM, aN, q, l, aO, c int32
	var Y, i, Z, aa, ab, aP, r, s, ac, aQ, t, ad, aR, aS, u, v int32
	var ae, aT, w, af, aU, aV, x, y, ag, aW, z, ah, aX, A, ai, aY int32
	var aZ, a0, a1, B, a2, d, aj, j, ak, al, am, a3, C, D, an, a4 int32
	var E, ao, a5, a6, F, G, ap, a7, H, aq, a8, a9, I, J, ar, ba int32
	var K, as, bb, L, f, e, at, N, au, bc, bd, be, bf, av int32
	var n, aw, ax, O, P, bg, bh, bi, bj, ay, az, bk int64
	Q = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aC, 19631682, 1)
	a = m.M
	g = Q
	k = Q
	o = aF
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	n = 1
	aw = 0
	h = g & 127
	if h&64 == 0 {
		goto f
	}
	O = 0
	P = n << (uint(base.I64_extend_i32_u(h+-64)) % 64)
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	R = aB + int32(uint32(g&128)>>3)
	bg = *(*int64)(unsafe.Add(a, uint32(R)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(R+8)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ay = bg&bh | bi&bj
	az = 0
	S = base.B2i32(ay != az)
	T = S | k
	U = S | o
	if base.B2i32(ay == az) == 0 {
		goto g
	}
	f = T
	e = U
a:
	at = 255
	N = g&at + 1
	if N&at == N {
		g = N
		k = f
		o = e
		goto e
	}
	au = 1
	if e&au != 0 {
		av = au
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, bc, 19774971, 1)
	a = m.M
	av = bf
h:
	m.G0 = b + 64
	return av
f:
	if h == 0 {
		O = n
		P = aw
		goto b
	}
	ax = base.I64_extend_i32_u(h)
	O = n << (uint(ax) % 64)
	P = int64(uint64(n)>>(uint(base.I64_extend_i32_u(64-h))%64)) | aw<<(uint(ax)%64)
	goto b
g:
	if o&1 != 0 {
		f = T
		e = U
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aG&128 != 0 {
		goto i
	}
	if k&1 == 0 {
		goto j
	}
	V = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, 19774836, 2)
	a = m.M
	if aK != 0 {
		f = V
		e = V
		goto a
	}
j:
	B = b + 31
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj&33554432 != 0 {
		goto k
	}
	if aj&67108864 != 0 {
		goto l
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(j) < 10 {
		C = 3
		D = j
		goto m
	}
	ak = 1
	al = 100
	am = base.I32_div_u_s(j, al)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32((j-am*al)&255<<(uint(ak)%32))+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(a3)
	C = ak
	D = am
m:
	if j == 0 {
		goto n
	}
	if D == 0 {
		E = C
		goto o
	}
n:
	an = C + -1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[135]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+an))) = uint8(a4)
	E = an
o:
	ao = 1
	a5 = Fn9165(m, l1, ao, ao, 0, d+11+E, E^3)
	a = m.M
	L = a5
c:
	m.G0 = d + 16
	f = 1
	e = L
	goto a
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&1 != 0 {
		goto p
	}
	p = 1
	aL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, X, 19775650, p)
	a = m.M
	if aM != 0 {
		f = p
		e = p
		goto a
	}
p:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19630584
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	q = b + 31
	l = b + 48
	aO = m.G0
	c = aO - 16
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Y&33554432 != 0 {
		goto q
	}
	if Y&67108864 != 0 {
		goto r
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(i) < 10 {
		r = 3
		s = i
		goto s
	}
	Z = 1
	aa = 100
	ab = base.I32_div_u_s(i, aa)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32((i-ab*aa)&255<<(uint(Z)%32))+uint32(_consts[134]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aP)
	r = Z
	s = ab
s:
	if i == 0 {
		goto t
	}
	if s == 0 {
		t = r
		goto u
	}
t:
	ac = r + -1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[135]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+ac))) = uint8(aQ)
	t = ac
u:
	ad = 1
	aR = Fn9165(m, l, ad, ad, 0, c+11+t, t^3)
	a = m.M
	A = aR
d:
	m.G0 = c + 16
	if A != 0 {
		ai = 1
		f = ai
		e = ai
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aY, 19630309, 2)
	a = m.M
	f = 1
	e = a1
	goto a
r:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = 3
	y = aV
v:
	ag = 15
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y&ag)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+x+-2))) = uint8(aW)
	z = x + -1
	ah = int32(uint32(y)>>4) & ag
	if ah != 0 {
		x = z
		y = ah
		goto v
	}
	aX = Fn9165(m, l, 1, 20106596, 2, c+14+z+-1, 3-z)
	a = m.M
	A = aX
	goto d
q:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 3
	v = aS
w:
	ae = 15
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v&ae)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+u+-2))) = uint8(aT)
	w = u + -1
	af = int32(uint32(v)>>4) & ae
	if af != 0 {
		u = w
		v = af
		goto w
	}
	aU = Fn9165(m, l, 1, 20106596, 2, c+9+w+-1, 3-w)
	a = m.M
	A = aU
	goto d
l:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	I = 3
	J = a9
x:
	ar = 15
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J&ar)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+I+-2))) = uint8(ba)
	K = I + -1
	as = int32(uint32(J)>>4) & ar
	if as != 0 {
		I = K
		J = as
		goto x
	}
	bb = Fn9165(m, l1, 1, 20106596, 2, d+14+K+-1, 3-K)
	a = m.M
	L = bb
	goto c
k:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	F = 3
	G = a6
y:
	ap = 15
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G&ap)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+F+-2))) = uint8(a7)
	H = F + -1
	aq = int32(uint32(G)>>4) & ap
	if aq != 0 {
		F = H
		G = aq
		goto y
	}
	a8 = Fn9165(m, l1, 1, 20106596, 2, d+9+H+-1, 3-H)
	a = m.M
	L = a8
	goto c
}
func Fn11759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, c, d, z, A, B, V, C, W, p, b, q, D, E, X, h int32
	var F, j, r, k, G, Y, g, s, H, I, Z, J, K, t, u, aa int32
	var ab, ac, ad, ae, af, l, n, v, w, L, N, x, O, o, y, ag int32
	var i, ah, P, Q, R, S, T, ai, e, aj, ak, f, al int32
	var am int64
	U = m.G0
	c = U - 16
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = 12
	A = l2 * z
	B = A + -12
	V = base.I32_div_u_s(B, z)
	C = d + V<<1
	if uint32(C) < uint32(d) {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = B
	b = C
	q = l1 + 12
f:
	if p == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+8)))
	E = D + b
	if uint32(D) <= uint32(E) {
		p = p + -12
		b = E
		q = q + 12
		goto f
	}
e:
	X = m.G0
	h = X - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(h))) = 19778660
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8594(m, 16780778, h+8, 19778716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return
h:
	ak = m.G0
	f = ak - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19778828
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ai = m.G0
	e = ai - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19778828
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
g:
	if b <= -1 {
		goto k
	}
	if b != 0 {
		goto l
	}
	j = 1
m:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	if uint32(d) <= uint32(b) {
		goto n
	}
	k = c + 4
	G = 1
	Y = m.G0
	g = Y - 16
	m.G0 = g
	s = d + 0
	if uint32(d) <= uint32(s) {
		goto o
	}
	H = 0
	Fn8633(m, H, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = Fn12723(m, b)
	a = m.M
	if F == 0 {
		goto j
	}
	j = F
	goto m
a:
	L = w + d
	N = b - L
	if l2 == 1 {
		T = N
		goto p
	}
	x = v + L
	O = A + -12
	o = l1 + 20
	y = N
q:
	if uint32(y) <= 1 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = 8236
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ah)
	P = y + -2
	if uint32(P) < uint32(i) {
		goto h
	}
	Q = x + 2
	if i == 0 {
		goto r
	}
	base.MemoryCopy(m, Q, ag, i)
r:
	R = P - i
	S = O + -12
	if S != 0 {
		x = Q + i
		O = S
		o = o + 12
		y = R
		goto q
	}
	T = R
p:
	am = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - T
	goto b
c:
	if d == 0 {
		v = l
		w = n
		goto a
	}
	base.MemoryCopy(m, l+n, W, d)
	v = l
	w = n
	goto a
n:
	if d == 0 {
		v = j
		w = r
		goto a
	}
	l = j
	n = r
	goto c
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ae
	n = af
	goto c
o:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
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
	Fn11529(m, g+4, I, Z, u, G, G)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa != 1 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, ab, ac)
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
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ad
	m.G0 = g + 16
	goto s
}
func Fn11853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, N, b, f, D, h, O, P, i, Q, R, d, j, E, S, T int32
	var k, l, U, n, F, V, W, o, p, X, q, G, Y, r, Z, s int32
	var H, g, aa, e, t, I, ab, ac, u, v, ad, w, J, ae, af, x int32
	var y, ag, z, K, ah, A, ai, aj, ak, al, L, am, an, ao, ap, aq int32
	var ar, B, as, at, au, av, aw, ax, ay, az, aA, c int32
	var aB, aC, aD int64
	C = 0
	N = m.G0
	b = N - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if O == C {
		goto e
	}
	c = 1
a:
	m.G0 = b + 48
	return c
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto f
	}
	i = 1
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, i)
	a = m.M
	if Q != 0 {
		c = i
		goto a
	}
	R = m.G0
	d = R - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto g
	}
	if E&67108864 != 0 {
		goto h
	}
	S = Fn8900(m, j, l1)
	a = m.M
	r = S
b:
	m.G0 = d + 16
	if r != 0 {
		c = i
		goto a
	}
i:
	L = l0 + 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if am&128 != 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 19774836, 2)
	a = m.M
	if aq == 0 {
		goto k
	}
	c = 1
	goto a
f:
	Z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if Z == 0 {
		goto l
	}
	c = 1
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 9
	p = W
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+o+-2))) = uint8(X)
	q = o + -1
	G = int32(uint32(p) >> 4)
	if G != 0 {
		o = q
		p = G
		goto m
	}
	Y = Fn9165(m, l1, 1, 20106596, 2, d+8+q+-1, 9-q)
	a = m.M
	r = Y
	goto b
g:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 9
	l = T
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+k+-2))) = uint8(U)
	n = k + -1
	F = int32(uint32(l) >> 4)
	if F != 0 {
		k = n
		l = F
		goto n
	}
	V = Fn9165(m, l1, 1, 20106596, 2, d+8+n+-1, 9-n)
	a = m.M
	r = V
	goto b
l:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	g = b + 32
	aa = m.G0
	e = aa - H
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I&33554432 != 0 {
		goto o
	}
	if I&67108864 != 0 {
		goto p
	}
	ab = Fn8900(m, t, g)
	a = m.M
	A = ab
c:
	m.G0 = e + 16
	if A != 0 {
		c = s
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19630309, 2)
	a = m.M
	if al != 0 {
		c = s
		goto a
	}
	goto i
p:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	x = 9
	y = af
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+x+-2))) = uint8(ag)
	z = x + -1
	K = int32(uint32(y) >> 4)
	if K != 0 {
		x = z
		y = K
		goto q
	}
	ah = Fn9165(m, g, 1, 20106596, 2, e+8+z+-1, 9-z)
	a = m.M
	A = ah
	goto c
o:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 9
	v = ac
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+u+-2))) = uint8(ad)
	w = u + -1
	J = int32(uint32(v) >> 4)
	if J != 0 {
		u = w
		v = J
		goto r
	}
	ae = Fn9165(m, g, 1, 20106596, 2, e+8+w+-1, 9-w)
	a = m.M
	A = ae
	goto c
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 19775928, 1)
	a = m.M
	c = aA
	goto a
j:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	as = Fn11854(m, L, b+32)
	a = m.M
	if as != 0 {
		c = B
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 19630309, 2)
	a = m.M
	if aw != 0 {
		c = B
		goto a
	}
	goto d
k:
	ar = Fn11854(m, L, l1)
	a = m.M
	if ar == 0 {
		goto d
	}
	c = 1
	goto a
}
func Fn11985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, k, b, d, j, e, l, n, f, o, p, q, g, r, s, t int32
	var u, v, w, x, y, z, A, B, h, C, D, E, F, G, H, I int32
	var J, K, c int32
	var L, N, O int64
	i = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	if l == i {
		goto c
	}
	c = 1
a:
	m.G0 = b + 48
	return c
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	f = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	p = Fn11984(m, b+8, l1)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19774836, 2)
	a = m.M
	if A == 0 {
		goto g
	}
	c = 1
	goto a
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if q != 0 {
		c = 1
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	r = Fn11984(m, b+8, b+32)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19630309, 2)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	goto e
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19775928, 1)
	a = m.M
	c = K
	goto a
f:
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	C = Fn11984(m, b+12, b+32)
	a = m.M
	if C != 0 {
		c = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19630309, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	goto b
g:
	B = Fn11984(m, b+12, l1)
	a = m.M
	if B == 0 {
		goto b
	}
	c = 1
	goto a
}
func Fn12178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, G, f, V, g, k, z, W, c, X, s, l, Y, H, A, Z int32
	var I, aa, t, u, b, ab, h, n, B, ac, v, o, ad, J, C, ae int32
	var K, af, i, L, w, N, O, ag, ah, j, p, D, ai, d, aj, x int32
	var q, ak, P, E, al, Q, am, r, R, an, e, ao, y, F, ap, S int32
	var aq, T, ar, as, at, au, av, aw, ax int32
	var ay, az int64
	U = m.G0
	G = 16
	f = U - G
	m.G0 = f
	V = m.G0
	g = V - G
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(W)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(k) {
		goto j
	}
	if c == k {
		goto b
	}
k:
	Fn8634(m, z, k, c, k, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ax = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ax)
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aw = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aw)
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	av = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(av)
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	au = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(au)
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(at)
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(as)
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ar)
	goto a
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(u)+80))
	ab = m.G0
	h = ab - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(n) {
		goto w
	}
	if b == n {
		goto c
	}
x:
	Fn8634(m, B, n, b, n, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	switch t + -82 {
	case 0:
		goto p
	default:
		goto v
	case 3:
		goto r
	case 23:
		goto u
	case 27:
		goto t
	case 33:
		goto s
	case 35:
		goto q
	case 38:
		goto o
	}
b:
	if c == k {
		goto z
	}
	s = z + c
	l = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if l <= -1 {
		goto A
	}
	t = l & 255
d:
	m.G0 = g + 16
	goto y
j:
	X = int32(*(*int8)(unsafe.Add(a, uint32(z+c))))
	if X < -64 {
		goto k
	}
	goto b
B:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	t = I<<6 | aa&63 | A<<18&1835008
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(g+4)
	Fn8594(m, 16778016, g+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	H = Y & 63
	A = l & 31
	if !(4294967263 < uint32(l)) {
		t = A<<6 | H
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	I = H<<6 | Z&63
	if 4294967280 <= uint32(l) {
		goto B
	}
	t = I | A<<12
	goto d
e:
	N = w + b
	if uint32(N) < uint32(w) {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if O == -1 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+84))
	ah = m.G0
	j = ah - 16
	m.G0 = j
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(ai)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	if d == 0 {
		goto f
	}
	if uint32(d) < uint32(p) {
		goto C
	}
	if d == p {
		goto f
	}
D:
	Fn8634(m, D, p, d, p, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if 2048 <= uint32(i) {
		goto F
	}
	w = 2
	goto e
G:
	if 128 <= uint32(i) {
		goto E
	}
	w = 1
	goto e
c:
	if b == n {
		goto H
	}
	v = B + b
	o = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if o <= -1 {
		goto I
	}
	i = o & 255
g:
	m.G0 = h + 16
	goto G
w:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(B+b))))
	if ac < -64 {
		goto x
	}
	goto c
J:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	i = K<<6 | af&63 | C<<18&1835008
	goto g
H:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(h+4)
	Fn8594(m, 16778016, h+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	J = ad & 63
	C = o & 31
	if !(4294967263 < uint32(o)) {
		i = C<<6 | J
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	K = J<<6 | ae&63
	if 4294967280 <= uint32(o) {
		goto J
	}
	i = K | C<<12
	goto g
F:
	if uint32(i) < 65536 {
		goto K
	}
	L = 4
L:
	w = L
	goto e
K:
	L = 3
	goto L
M:
	R = u + 80
	an = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	ay = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ay
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		F = 1
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = Fn12723(m, e)
	a = m.M
	if y == 0 {
		goto l
	}
	if e == 0 {
		F = y
		goto i
	}
	base.MemoryCopy(m, y, ao, e)
	F = y
i:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ap
	az = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = az
	S = 1
	aq = base.B2i32(r == 10)
	if r == 10 {
		goto N
	}
	T = O + S
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ag + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 16
	goto a
f:
	if d == p {
		goto P
	}
	x = D + d
	q = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if q <= -1 {
		goto Q
	}
	r = q & 255
h:
	m.G0 = j + 16
	goto M
C:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(D+d))))
	if aj < -64 {
		goto D
	}
	goto f
R:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	r = Q<<6 | am&63 | E<<18&1835008
	goto h
P:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(j+4)
	Fn8594(m, 16778016, j+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	P = ak & 63
	E = q & 31
	if !(4294967263 < uint32(q)) {
		r = E<<6 | P
		goto h
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	Q = P<<6 | al&63
	if 4294967280 <= uint32(q) {
		goto R
	}
	r = Q | E<<12
	goto h
N:
	T = S
	goto O
}
func Fn12298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, A, b, t, j, c, u, k, v, B, w, o, x, C, y int32
	var z, D, e, l, E, F, p, h, G, q, i, H, I, J, r, s int32
	var f, g int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == d {
		A = 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(A)
		return
	}
	b = n - d
	t = l1 + 8
	j = n
	c = d
e:
	u = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if -1 < base.I32_extend8_s(k) {
		e = u
		l = k
		goto b
	}
	v = c + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	w = B & 63
	o = k & 31
	if 223 < uint32(k) {
		goto f
	}
	e = v
	l = o<<6 | w
b:
	switch l + -9 {
	case 0, 1, 4:
		goto g
	default:
	case 26:
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != 0 {
		goto j
	}
	r = j
	s = e
k:
	if s != r {
		j = r
		c = s
		goto e
	}
	f = b
	g = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
	return
c:
	Fn11158(m, d, b, 0, h, 20106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11158(m, d, b, 0, i, 20106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = c + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	y = w<<6 | C&63
	if !(240 <= uint32(k)) {
		e = x
		l = y | o<<12
		goto b
	}
	z = c + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	e = z
	l = y<<6 | D&63 | o<<18&1835008
	goto b
j:
	Fn12284(m, t, 5033, l, e, j)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = I
	s = J
	goto k
l:
	q = 1
	i = b + (j ^ -1) + e
	if i != 0 {
		goto m
	}
	f = 0
	g = q
	goto a
g:
	p = 0
	h = b + (j ^ -1) + e
	if h != 0 {
		goto n
	}
	f = 0
	g = p
	goto a
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E != 0 {
		goto l
	}
	goto i
n:
	if uint32(h) < uint32(b) {
		goto o
	}
	if h == b {
		f = b
		g = p
		goto a
	}
	goto c
o:
	G = int32(*(*int8)(unsafe.Add(a, uint32(d+h))))
	if G <= -65 {
		goto c
	}
	f = h
	g = p
	goto a
m:
	if uint32(i) < uint32(b) {
		goto p
	}
	if i == b {
		f = b
		g = q
		goto a
	}
	goto d
p:
	H = int32(*(*int8)(unsafe.Add(a, uint32(d+i))))
	if H <= -65 {
		goto d
	}
	f = i
	g = q
	goto a
}
func Fn12719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, t, f, g, h, i, j, u, k, l, v, n, w int32
	var o, p, q, x, r, y, s, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q float64
	_ = y
	switch l1 + -9 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	default:
	}
s:
	return
a:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto s
r:
	y = Fn12638(m, 17057343, 20515272)
	a = m.M
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = (x + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
	Q = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	return
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
	P = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	return
o:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
	O = int64(*(*int32)(unsafe.Add(a, uint32(p))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	return
n:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = (w + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 8
	N = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	return
m:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = (v + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 8
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	return
l:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = (u + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 8
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
	I = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
	H = int64(*(*int8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
	G = int64(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 4
	F = int64(*(*int16)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = (t + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 8
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 4
	D = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + 4
	C = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 4
	B = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 4
	A = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
}
