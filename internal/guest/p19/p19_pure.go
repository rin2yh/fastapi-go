//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p18"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, e, f, r, s, P, t, u, v, w, Q, R, x, S, i int32
	var y, z, T, U, V, j, W, A, X, B, C, g, Y, Z, k, aa int32
	var ab, ac, b, ad, l, D, c, n, o, E, ae, F, af, ag, ah, ai int32
	var aj, G, H, I, ak, J, al, am, d, an, K, ao, L, ap, N, h int32
	var O, aq int32
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		h = 0
		goto a
	}
	x = l0 + 8
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	i = Fn409(m, l0)
	a = m.M
	if i == 0 {
		goto b
	}
	y = 12
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	if z != T {
		j = z
		goto h
	}
	U = Fn64(m, l0)
	a = m.M
	if U < 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = V
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(W+j<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X != y {
		B = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	B = A
j:
	C = B
k:
	if C == 0 {
		goto b
	}
	g = Fn410(m, l0)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y != 0 {
		goto b
	}
	if g != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn3603(m, 1, Z)
	a = m.M
	if k != 0 {
		goto m
	}
	d = 0
c:
	if d == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an == 0 {
		h = d
		goto a
	}
n:
	K = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if L == K {
		N = K
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ap
o:
	if N == 0 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	h = 0
a:
	O = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + -1
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Q, 16915269)
	a = m.M
	goto e
g:
	f = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(e+788)))
	s = 8192
	if uint32(r+s) < uint32(f) {
		w = 0
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if P != 0 {
		u = 1
		v = r
		goto r
	}
	Fn3722(m, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e+788)))
	u = base.B2i32(uint32(f) <= uint32(t+s))
	v = t
r:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(f))
q:
	m.G0 = f
	if w == 0 {
		goto e
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn3603(m, ab+1, ac)
	a = m.M
	if b != 0 {
		goto s
	}
	d = 0
	goto c
m:
	aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = i
	d = k
	goto c
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l < 2 {
		goto f
	}
	if l == 2 {
		H = 1
		goto t
	}
	D = l + -1
	c = 4
	n = 0
u:
	o = 4
	E = b + o
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = g + o
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+c+-4)))
	*(*int32)(unsafe.Add(a, uint32(ae+c))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+c)))
	*(*int32)(unsafe.Add(a, uint32(ah+c+o))) = aj
	G = n + 2
	if D&-2 != G {
		c = c + 8
		n = G
		goto u
	}
	if D&1 == 0 {
		goto f
	}
	H = n + 3
t:
	I = 4
	ak = *(*int32)(unsafe.Add(a, uint32(b+I)))
	J = H << 2
	al = *(*int32)(unsafe.Add(a, uint32(g+I)))
	am = *(*int32)(unsafe.Add(a, uint32(al+J+-4)))
	*(*int32)(unsafe.Add(a, uint32(ak+J))) = am
f:
	d = b
	goto c
}
func Fn408(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, e, i, z, A, aw, B, C, D, E, ax, ay, az, F, G int32
	var n, f, j, H, I, aA, J, K, L, N, aB, aC, o, aD, aE, aF int32
	var aG, O, aH, aI, P, Q, aJ, aK, aL, p, aM, R, aN, S, T, U int32
	var V, aO, aP, aQ, W, aR, q, aS, X, Y, aT, r, aU, aV, c, Z int32
	var aW, aa, s, aX, t, ab, u, ac, ad, g, aY, ae, aZ, a0, a1, b int32
	var a2, af, a3, a4, a5, a6, k, ag, ah, a7, a8, a9, ai, aj, ba, bb int32
	var h, ak, bc, bd, be, bf, bg, bh, bi, bj, bk, d, bl, bm, bn, bo int32
	var bp, bq, br, bs, al, bt, am, bu, an, ao, bv, ap, bw, aq, bx, ar int32
	var as, by, at, au, bz, av, l, bA, v, w int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto r
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ay == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ar = az
t:
	v = 0
	w = ar
k:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = w + -1
	return v
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ax, 16915269)
	a = m.M
	goto j
r:
	i = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	A = 8192
	if uint32(z+A) < uint32(i) {
		E = 0
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if aw != 0 {
		C = 1
		D = z
		goto v
	}
	Fn3722(m, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	C = base.B2i32(uint32(i) <= uint32(B+A))
	D = B
v:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(i))
u:
	m.G0 = i
	if E == 0 {
		goto j
	}
	goto i
c:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	v = l
	w = bA
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz != 0 {
		v = 0
		w = au
		goto k
	}
	av = Fn411(m, l0)
	a = m.M
	if av != 0 {
		l = av
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	l = 0
	goto c
w:
	as = l0 + 88
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	at = by + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if b != 0 {
		l = b
		goto c
	}
	au = at
	goto l
s:
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G == 4000 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto x
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != aD {
		goto y
	}
	aE = Fn64(m, l0)
	a = m.M
	if aE < 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		goto a
	}
y:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aG+o<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(O+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = Fn411(m, l0)
	a = m.M
	if P == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != aJ {
		p = Q
		goto z
	}
	aK = Fn64(m, l0)
	a = m.M
	if aK < 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aL
z:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aM+p<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if aN != 698 {
		S = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	S = R
B:
	T = S
C:
	if T == 0 {
		goto e
	}
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto D
	}
	aO = Fn4805(m)
	a = m.M
	aP = Fn3721(m, aO, 1)
	a = m.M
	if aP == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		c = 0
		goto d
	}
	W = l0 + 8
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	q = 0
	aS = Fn69(m, q, 16, l0, 16967169)
	a = m.M
	if aS == q {
		goto f
	}
	X = Fn74(m, l0)
	a = m.M
	if X == 0 {
		goto f
	}
	Y = 0
	aT = Fn66(m, Y, 34, l0)
	a = m.M
	if aT == Y {
		goto f
	}
	r = Fn110(m, l0, X, 2)
	a = m.M
	if r == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		c = r
		goto d
	}
F:
	aV = Fn4117(m)
	a = m.M
	if aV == 0 {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
d:
	Z = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + -1
	if c == 0 {
		goto e
	}
	aa = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < aa {
		g = aa
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + aX + -4
	ab = s
G:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ac+-4) < 3 {
		goto H
	}
	if ac != 0 {
		g = u
		goto p
	}
H:
	ad = ab + -1
	if 0 < ad {
		t = t + -4
		ab = ad
		goto G
	}
	g = u
p:
	if g == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ae = 20
	aZ = *(*int32)(unsafe.Add(a, uint32(g+ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	b = Fn4698(m, a1, 36)
	a = m.M
	if b == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = a0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aH
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(b+4))) = P
I:
	if b == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 != 0 {
		goto q
	}
	af = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 + -1
	l = b
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aB, 16915269)
	a = m.M
	goto n
x:
	j = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(f+788)))
	I = 8192
	if uint32(H+I) < uint32(j) {
		N = 0
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if aA != 0 {
		K = 1
		L = H
		goto K
	}
	Fn3722(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f+788)))
	K = base.B2i32(uint32(j) <= uint32(J+I))
	L = J
K:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(j))
J:
	m.G0 = j
	if N == 0 {
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	bx = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ar = bx + -1
	goto t
q:
	ao = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(bv+88)))
	if ap == ao {
		aq = ao
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bw
L:
	if aq == 0 {
		goto w
	}
	goto o
a:
	am = l0 + 88
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	au = an
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if a4 == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 != 0 {
		goto a
	}
	a6 = m.G0
	k = a6 - 16
	m.G0 = k
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto M
	}
	a7 = Fn4805(m)
	a = m.M
	a8 = Fn3721(m, a7, 1)
	a = m.M
	if a8 == 0 {
		goto N
	}
M:
	Fn95(m, l0)
	a = m.M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 != 0 {
		goto b
	}
	ai = l0 + 8
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ba = Fn411(m, l0)
	a = m.M
	if ba == 0 {
		goto g
	}
	bb = Fn70(m, l0, 698)
	a = m.M
	if bb == 0 {
		goto g
	}
	h = Fn73(m, l0, 16967169)
	a = m.M
	if h == 0 {
		goto g
	}
	ak = 0
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = *(*int32)(unsafe.Add(a, uint32(h+20)))
	be = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(h+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(h+32)))
	Fn198(m, l0, bc, bd, be, bf, bg, 16797840, ak)
	a = m.M
	bh = Fn4117(m)
	a = m.M
	if bh == ak {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	al = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + -1
	m.G0 = k + 16
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = 0
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(W))) = aR
	c = q
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto b
	}
	bj = Fn411(m, l0)
	a = m.M
	if bj == 0 {
		goto h
	}
	bk = Fn70(m, l0, 698)
	a = m.M
	if bk == 0 {
		goto h
	}
	d = Fn165(m, l0)
	a = m.M
	if d == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bn = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bo = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = Fn142(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	Fn198(m, l0, bq, bo, bn, bm, bl, 16797770, k)
	a = m.M
	bs = Fn4117(m)
	a = m.M
	if bs == bp {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj
	goto b
}
func Fn409(m *base.Module, l0 int32) int32 {
	a := m.M
	var a9, b, I, J, h, p, K, L, ba, N, O, P, Q, bb, bc, R int32
	var S, T, i, q, U, V, bd, W, X, Y, Z, be, bf, aa, bg, ab int32
	var ac, ad, bh, bi, bj, ae, bk, bl, af, j, bm, ag, bn, bo, ah, s int32
	var k, bp, bq, br, bs, ai, aj, ak, al, am, an, bt, bu, bv, t, bw int32
	var ao, bx, ap, aq, ar, as, by, bz, bA, at, bB, u, bC, au, av, bD int32
	var v, bE, bF, f, aw, bG, ax, w, bH, x, ay, y, az, aA, l, bI int32
	var aB, bJ, bK, bL, c, bM, aC, bN, aD, bO, aE, bP, aF, bQ, bR, bS int32
	var z, bT, aG, bU, aH, aI, aJ, aK, bV, bW, n, bX, A, bY, bZ, b0 int32
	var b1, aL, b2, b3, b4, B, C, aM, b5, b6, b7, D, b8, b9, e, aN int32
	var ca, aO, E, cb, F, aP, G, aQ, aR, o, aS, aT, cc, cd, ce, d int32
	var cf, aU, cg, aV, ch, aW, ci, cj, g, aX, ck, aY, cl, aZ, cm, a0 int32
	var cn, co, a1, cp, a2, a3, a4, cq, a5, H, cr, a6, r, cs, a7, a8 int32
	a9 = m.G0
	b = a9 - 16
	m.G0 = b
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc != 0 {
		r = 0
		goto c
	}
	R = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S == 4000 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bb, 16915269)
	a = m.M
	goto h
v:
	p = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(h+788)))
	L = 8192
	if uint32(K+L) < uint32(p) {
		Q = 0
		goto x
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if ba != 0 {
		O = 1
		P = K
		goto y
	}
	Fn3722(m, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h+788)))
	O = base.B2i32(uint32(p) <= uint32(N+L))
	P = N
y:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(p))
x:
	m.G0 = p
	if Q == 0 {
		goto h
	}
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = a8 + -1
	m.G0 = b + 16
	return a7
c:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a7 = r
	a8 = cs
	goto j
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == 0 {
		goto z
	}
	aa = l0 + 88
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	H = ab
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	cr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cr != 0 {
		a7 = 0
		a8 = H
		goto j
	}
	a6 = Fn408(m, l0)
	a = m.M
	if a6 != 0 {
		r = a6
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	r = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, be, 16915269)
	a = m.M
	goto k
w:
	q = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = 8192
	if uint32(U+V) < uint32(q) {
		Z = 0
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if bd != 0 {
		X = 1
		Y = U
		goto B
	}
	Fn3722(m, i)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i+788)))
	X = base.B2i32(uint32(q) <= uint32(W+V))
	Y = W
B:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(q))
A:
	m.G0 = q
	if Z == 0 {
		goto k
	}
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ac = 12
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	if ad != bh {
		ae = ad
		goto C
	}
	bi = Fn64(m, l0)
	a = m.M
	if bi < 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = bj
C:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+ae<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(bl+28)))
	if af == 0 {
		goto m
	}
	j = af
E:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if bm != 1092 {
		goto F
	}
	ag = 8
	bn = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	*(*int32)(unsafe.Add(a, uint32(l0+ag))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(b+ac))) = bo
	s = 1
n:
	if s != 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != bp {
		goto G
	}
	bq = Fn64(m, l0)
	a = m.M
	if bq < 0 {
		goto p
	}
G:
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if br != 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bs+k<<2)))
	aj = 16
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj)))
	al = 12
	am = *(*int32)(unsafe.Add(a, uint32(ai+al)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	if an != bt {
		t = an
		goto H
	}
	bu = Fn64(m, l0)
	a = m.M
	if bu < 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bv
H:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(bw+t<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bx != aj {
		ap = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ap = ao
J:
	aq = ap
K:
	if aq == 0 {
		goto q
	}
	ar = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as + 1
	if as == 4000 {
		goto L
	}
	by = Fn4805(m)
	a = m.M
	bz = Fn3721(m, by, 1)
	a = m.M
	if bz == 0 {
		goto M
	}
L:
	Fn95(m, l0)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA != 0 {
		f = 0
		goto e
	}
	at = l0 + 8
	bB = *(*int32)(unsafe.Add(a, uint32(at)))
	u = 0
	bC = Fn69(m, u, 16, l0, 16967169)
	a = m.M
	if bC == u {
		goto f
	}
	au = Fn74(m, l0)
	a = m.M
	if au == 0 {
		goto f
	}
	av = 0
	bD = Fn66(m, av, 34, l0)
	a = m.M
	if bD == av {
		goto f
	}
	v = Fn110(m, l0, au, 2)
	a = m.M
	if v == 0 {
		goto N
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE == 0 {
		f = v
		goto e
	}
N:
	bF = Fn4117(m)
	a = m.M
	if bF == 0 {
		f = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
e:
	aw = l0 + 88
	bG = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG + -1
	if f == 0 {
		goto q
	}
	ax = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w+-1 < ax {
		l = ax
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = w<<2 + bH + -4
	ay = w
O:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(az+-4) < 3 {
		goto P
	}
	if az != 0 {
		l = y
		goto r
	}
P:
	aA = ay + -1
	if 0 < aA {
		x = x + -4
		ay = aA
		goto O
	}
	l = y
r:
	if l == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aB = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(l+aB)))
	bK = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aB)))
	c = Fn4698(m, bL, 36)
	a = m.M
	if c == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bK
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bJ
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ak
	*(*int32)(unsafe.Add(a, uint32(c+20))) = am
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bI
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM == 0 {
		goto b
	}
R:
	aC = 0
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, uint32(bN+88)))
	if aD == aC {
		aE = aC
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = bO
S:
	if aE == 0 {
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	a4 = l0 + 88
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	H = a5
	goto l
o:
	a1 = l0 + 88
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = cp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a3 != 0 {
		r = a3
		goto c
	}
	H = a2
	goto l
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = -1
	goto n
m:
	s = 0
	goto n
F:
	ah = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ah != 0 {
		j = ah
		goto E
	}
	goto m
b:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, cj, 16)
	a = m.M
	if g != 0 {
		goto T
	}
U:
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aF != bQ {
		z = aF
		goto V
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto W
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = bS
V:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(bT+z<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bU != 16 {
		aH = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aH = aG
X:
	aI = aH
Y:
	if aI == 0 {
		goto s
	}
	aJ = l0 + 88
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK + 1
	if aK == 4000 {
		goto Z
	}
	bV = Fn4805(m)
	a = m.M
	bW = Fn3721(m, bV, 1)
	a = m.M
	if bW == 0 {
		goto aa
	}
Z:
	Fn95(m, l0)
	a = m.M
aa:
	n = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		e = n
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != bY {
		goto t
	}
	bZ = Fn64(m, l0)
	a = m.M
	if -1 < bZ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = n
a:
	aN = l0 + 88
	ca = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca + -1
	if e == 0 {
		goto s
	}
	aO = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E+-1 < aO {
		o = aO
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = E<<2 + cb + -4
	aP = E
ac:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aQ+-4) < 3 {
		goto ad
	}
	if aQ != 0 {
		o = G
		goto u
	}
ad:
	aR = aP + -1
	if 0 < aR {
		F = F + -4
		aP = aR
		goto ac
	}
	o = G
u:
	if o == 0 {
		goto d
	}
	aS = 0
	aT = 20
	cc = *(*int32)(unsafe.Add(a, uint32(o+aT)))
	cd = *(*int32)(unsafe.Add(a, uint32(o+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	d = Fn4698(m, ce, 36)
	a = m.M
	if d == aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 6
	*(*int32)(unsafe.Add(a, uint32(d+32))) = cd
	*(*int32)(unsafe.Add(a, uint32(d+28))) = cc
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ak
	*(*int32)(unsafe.Add(a, uint32(d+20))) = am
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aS
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		goto af
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cf == 0 {
		goto b
	}
af:
	aU = 0
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, uint32(cg+88)))
	if aV == aU {
		aW = aU
		goto ag
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	aW = ch
ag:
	if aW != 0 {
		goto p
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = 0
	goto K
f:
	*(*int32)(unsafe.Add(a, uint32(at))) = bB
	f = u
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = 0
	goto Y
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(b1+A<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	b4 = Fn73(m, l0, 16967169)
	a = m.M
	if b4 == 0 {
		goto ah
	}
	B = Fn76(m, l0)
	a = m.M
	if B == 0 {
		e = n
		goto a
	}
	C = 0
	aM = 20
	b5 = *(*int32)(unsafe.Add(a, uint32(B+aM)))
	b6 = *(*int32)(unsafe.Add(a, uint32(B+24)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	D = Fn3528(m, C, C, b3, b2, b5, b6, b7)
	a = m.M
	if D == C {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 == 0 {
		e = D
		goto a
	}
ai:
	b9 = Fn4117(m)
	a = m.M
	if b9 == 0 {
		e = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto a
ab:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		e = n
		goto a
	}
	goto t
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	e = n
	goto a
T:
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(g+aX))) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	aY = ck + k<<2
	cl = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 28
	cm = *(*int32)(unsafe.Add(a, uint32(cl+aZ)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = cm
	*(*int32)(unsafe.Add(a, uint32(g))) = 1092
	a0 = 8
	cn = *(*int32)(unsafe.Add(a, uint32(l0+a0)))
	*(*int32)(unsafe.Add(a, uint32(g+a0))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(co+aZ))) = g
	goto U
}
func Fn410(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, i, q, W, X, a4, Y, Z, aa, ab, a5, a6, ac, ad, a7 int32
	var j, r, ae, af, a8, ag, ah, ai, aj, a9, ba, bb, y, ak, z, k int32
	var s, al, am, bc, an, ao, ap, aq, bd, be, bf, A, bg, bh, bi, ar int32
	var as, bj, bk, bl, B, bm, at, bn, au, av, aw, C, ax, l, ay, D int32
	var E, n, F, G, bo, az, bp, aA, bq, aB, aC, br, bs, o, aD, aE int32
	var aF, aG, bt, bu, bv, H, bw, aH, bx, aI, aJ, aK, b, e, I, by int32
	var bz, J, bA, K, f, bB, c, aL, aM, d, aN, t, u, bC, v, bD int32
	var bE, bF, bG, aO, bH, bI, aP, bJ, L, aQ, w, aR, aS, bK, bL, aT int32
	var x, bM, bN, N, bO, bP, bQ, g, bR, O, aU, h, P, Q, aV, bS int32
	var aW, bT, bU, bV, bW, bX, aX, aY, aZ, bY, a0, bZ, b0, p, b1, a1 int32
	var a2, b2, b3, b4, R, b5, b6, b7, b8, b9, ca, cb, S, T, a3, cc int32
	_, _, _, _, _, _ = bh, bs, bz, bA, bB, ca
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		T = 0
		goto b
	}
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad == 4000 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a5, 16915269)
	a = m.M
	goto g
s:
	q = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(i+788)))
	X = 8192
	if uint32(W+X) < uint32(q) {
		ab = 0
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if a4 != 0 {
		Z = 1
		aa = W
		goto v
	}
	Fn3722(m, i)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Z = base.B2i32(uint32(q) <= uint32(Y+X))
	aa = Y
v:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(q))
u:
	m.G0 = q
	if ab == 0 {
		goto g
	}
	goto f
b:
	a3 = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cc + -1
	return T
i:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = bb
j:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = S + -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a7
	T = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a9, 16915269)
	a = m.M
	goto i
t:
	r = m.G0
	ae = *(*int32)(unsafe.Add(a, uint32(j+788)))
	af = 8192
	if uint32(ae+af) < uint32(r) {
		aj = 0
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if a8 != 0 {
		ah = 1
		ai = ae
		goto y
	}
	Fn3722(m, j)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ah = base.B2i32(uint32(r) <= uint32(ag+af))
	ai = ag
y:
	aj = ah & base.B2i32(uint32(ai+-16384) <= uint32(r))
x:
	m.G0 = r
	if aj == 0 {
		goto i
	}
	goto h
w:
	y = Fn409(m, l0)
	a = m.M
	ak = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	if y == 0 {
		S = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = z + 1
	if z == 4000 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2362(m, 4)
	a = m.M
	if A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = Fn1132(m, bg)
	a = m.M
a:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = cb + -1
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bd, 16915269)
	a = m.M
	goto m
z:
	s = m.G0
	al = *(*int32)(unsafe.Add(a, uint32(k+788)))
	am = 8192
	if uint32(al+am) < uint32(s) {
		aq = 0
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bc != 0 {
		ao = 1
		ap = al
		goto C
	}
	Fn3722(m, k)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ao = base.B2i32(uint32(s) <= uint32(an+am))
	ap = an
C:
	aq = ao & base.B2i32(uint32(ap+-16384) <= uint32(s))
B:
	m.G0 = s
	if aq == 0 {
		goto m
	}
	goto l
A:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto a
	}
	ar = 12
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	if as != bj {
		B = as
		goto D
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bl
D:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bm+B<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	if bn != ar {
		au = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	au = at
F:
	av = au
G:
	if av == 0 {
		goto n
	}
	aw = Fn409(m, l0)
	a = m.M
	if aw == 0 {
		goto n
	}
	C = 0
	ax = 1
	l = A
	ay = aw
	D = C
	E = C
	n = ax
	F = C
	G = ax
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo == 0 {
		goto o
	}
	az = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aA == az {
		aB = az
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bq
I:
	if aB == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, l)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto J
	}
	bz = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto K
	}
	if b < 1 {
		goto p
	}
	aL = b & 3
	if uint32(b) < 4 {
		aQ = 0
		goto L
	}
	aM = 0
	d = aM
	aN = aM
M:
	t = 4
	u = c + t
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	v = e + d
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bC+d))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bE+d+t))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = 8
	bH = *(*int32)(unsafe.Add(a, uint32(v+aO)))
	*(*int32)(unsafe.Add(a, uint32(bG+d+aO))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(v+aP)))
	*(*int32)(unsafe.Add(a, uint32(bI+d+aP))) = bJ
	L = aN + t
	if b&2147483644 != L {
		d = d + 16
		aN = L
		goto M
	}
	if aL == 0 {
		goto p
	}
	aQ = L
L:
	w = aQ << 2
	aR = aL
N:
	aS = 4
	bK = *(*int32)(unsafe.Add(a, uint32(c+aS)))
	bL = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(bK+w))) = bL
	aT = aR + -1
	if aT != 0 {
		w = w + aS
		aR = aT
		goto N
	}
p:
	Fn2365(m, e)
	a = m.M
	x = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + -1
	if c != 0 {
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3603(m, 1, bN)
	a = m.M
	if N != 0 {
		goto P
	}
	p = 0
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b1 + -1
	if p == 0 {
		goto k
	}
	a1 = 12
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+a1)))
	if a2 != b2 {
		R = a2
		goto Q
	}
	b3 = Fn64(m, l0)
	a = m.M
	if b3 < 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = b4
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+R<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != a1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 != 0 {
		goto k
	}
	T = p
	goto b
n:
	b = 0
	e = A
	I = bf
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = 0
	goto G
o:
	if n+-1 == G {
		goto S
	}
	o = l
	aD = G
T:
	*(*int32)(unsafe.Add(a, uint32(o+F))) = ay
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = 12
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	if aG != bt {
		H = aG
		goto U
	}
	bu = Fn64(m, l0)
	a = m.M
	if bu < 0 {
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bv
U:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(bw+H<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bx != aF {
		aI = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aI = aH
W:
	aJ = aI
X:
	if aJ == 0 {
		b = n
		e = o
		I = aE
		goto c
	}
	aK = Fn409(m, l0)
	a = m.M
	if aK == 0 {
		b = n
		e = o
		I = aE
		goto c
	}
	l = o
	ay = aK
	D = D + 2
	E = E + 8
	n = n + 1
	F = F + 4
	G = aD
	goto H
S:
	aC = Fn2364(m, l, E)
	a = m.M
	if aC != 0 {
		o = aC
		aD = D
		goto T
	}
	Fn2365(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = Fn1132(m, br)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aJ = 0
	goto X
K:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = Fn1132(m, b9)
	a = m.M
	goto a
J:
	if b != 0 {
		goto Y
	}
	J = 0
Z:
	if !(uint32(J) < 4294967284) {
		bA = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	K = J + 12
	f = Fn4698(m, by, K)
	a = m.M
	if f != 0 {
		goto aa
	}
	bB = Fn4137(m)
	a = m.M
	c = 0
	goto d
Y:
	J = b<<2 + -4
	goto Z
aa:
	if K == 0 {
		goto ab
	}
	base.MemoryFill(m, f, int32(0), K)
ab:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
O:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bP+1, bQ)
	a = m.M
	if g != 0 {
		goto ac
	}
	p = 0
	goto e
P:
	bO = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = y
	p = N
	goto e
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = y
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O < 2 {
		goto r
	}
	if O == 2 {
		aY = 1
		goto ad
	}
	aU = O + -1
	h = 4
	P = 0
ae:
	Q = 4
	aV = g + Q
	bS = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = c + Q
	bT = *(*int32)(unsafe.Add(a, uint32(aW)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bS+h))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(aV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+h)))
	*(*int32)(unsafe.Add(a, uint32(bV+h+Q))) = bX
	aX = P + 2
	if aU&-2 != aX {
		h = h + 8
		P = aX
		goto ae
	}
	if aU&1 == 0 {
		goto r
	}
	aY = P + 3
ad:
	aZ = 4
	bY = *(*int32)(unsafe.Add(a, uint32(g+aZ)))
	a0 = aY << 2
	bZ = *(*int32)(unsafe.Add(a, uint32(c+aZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+a0+-4)))
	*(*int32)(unsafe.Add(a, uint32(bY+a0))) = b0
r:
	p = g
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
}
func Fn411(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, ae, n, u, af, ag, bn, ah, ai, aj, ak, bo, bp, bq, D, br int32
	var bs, bt, bu, bv, al, am, bw, an, bx, by, o, v, ao, ap, bz, aq int32
	var ar, as, at, bA, bB, bC, E, au, F, p, w, av, aw, bD, ax, ay int32
	var az, aA, bE, bF, aB, bG, aC, bH, G, bI, bJ, bK, bL, aD, bM, bN int32
	var bO, H, bP, aE, bQ, aF, aG, aH, I, aI, q, aJ, J, K, r, L int32
	var N, bR, aK, bS, aL, bT, aM, bU, aN, bV, bW, bX, s, aO, aP, aQ int32
	var bY, bZ, b0, O, b1, aR, b2, aS, aT, aU, aV, b3, aW, b, h, P int32
	var b4, b5, Q, b6, R, i, b7, c, aX, aY, e, aZ, x, y, b8, z int32
	var b9, ca, cb, cc, a0, cd, ce, a1, cf, S, a2, A, a3, a4, cg, ch int32
	var a5, B, ci, cj, T, ck, cl, cm, j, cn, U, a6, k, V, W, a7 int32
	var co, a8, cp, cq, cr, cs, ct, a9, ba, bb, cu, bc, cv, cw, f, cx int32
	var bd, be, X, cy, Y, bf, Z, bg, bh, t, cz, cA, cB, bi, cC, cD int32
	var cE, d, C, cF, cG, bj, cH, bk, cI, bl, bm, cJ, cK, cL, g, aa int32
	var l, ab, ac int32
	_, _, _, _, _, _ = bJ, bW, b5, b6, b7, cK
	ad = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	if ae == 4000 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	l = bq
b:
	ab = l
	ac = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ab + -1
	return ac
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bo, 16915269)
	a = m.M
	goto g
u:
	u = m.G0
	af = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ag = 8192
	if uint32(af+ag) < uint32(u) {
		ak = 0
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bn != 0 {
		ai = 1
		aj = af
		goto x
	}
	Fn3722(m, n)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ai = base.B2i32(uint32(u) <= uint32(ah+ag))
	aj = ah
x:
	ak = ai & base.B2i32(uint32(aj+-16384) <= uint32(u))
w:
	m.G0 = u
	if ak == 0 {
		goto g
	}
	goto f
v:
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != br {
		goto i
	}
	bs = Fn64(m, l0)
	a = m.M
	if -1 < bs {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	l = bt
	goto b
i:
	al = l0 + 88
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bw+D<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(an+16)))
	by = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if am == 4000 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	l = bv
	goto b
k:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aa = bC + -1
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	l = aa
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bA, 16915269)
	a = m.M
	goto k
z:
	v = m.G0
	ao = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ap = 8192
	if uint32(ao+ap) < uint32(v) {
		at = 0
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bz != 0 {
		ar = 1
		as = ao
		goto C
	}
	Fn3722(m, o)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ar = base.B2i32(uint32(v) <= uint32(aq+ap))
	as = aq
C:
	at = ar & base.B2i32(uint32(as+-16384) <= uint32(v))
B:
	m.G0 = v
	if at == 0 {
		goto k
	}
	goto j
A:
	E = Fn416(m, l0)
	a = m.M
	au = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	if E == 0 {
		g = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = F + 1
	if F == 4000 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p != 0 {
		goto D
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = g + -1
	goto l
n:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF == 0 {
		goto E
	}
	aB = l0 + 88
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	g = aC
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bE, 16915269)
	a = m.M
	goto n
D:
	w = m.G0
	av = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aw = 8192
	if uint32(av+aw) < uint32(w) {
		aA = 0
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if bD != 0 {
		ay = 1
		az = av
		goto G
	}
	Fn3722(m, p)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(p+788)))
	ay = base.B2i32(uint32(w) <= uint32(ax+aw))
	az = ax
G:
	aA = ay & base.B2i32(uint32(az+-16384) <= uint32(w))
F:
	m.G0 = w
	if aA == 0 {
		goto n
	}
	goto m
E:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = Fn2362(m, 4)
	a = m.M
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		bI = *(*int32)(unsafe.Add(a, _consts[1]))
		bJ = Fn1132(m, bI)
		a = m.M
		bK = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		g = bK + -1
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL != 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aD != bM {
		H = aD
		goto I
	}
	bN = Fn64(m, l0)
	a = m.M
	if bN < 0 {
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bO
I:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bP+H<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bQ != 18 {
		aF = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aF = aE
K:
	aG = aF
L:
	if aG == 0 {
		goto o
	}
	aH = Fn416(m, l0)
	a = m.M
	if aH == 0 {
		goto o
	}
	I = 0
	aI = 1
	q = G
	aJ = aH
	J = I
	K = I
	r = aI
	L = I
	N = aI
M:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		goto p
	}
	aK = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aL == aK {
		aM = aK
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = bT
N:
	if aM == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, q)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	g = bU + -1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto O
	}
	b5 = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto P
	}
	if b < 1 {
		goto q
	}
	aX = b & 3
	if uint32(b) < 4 {
		a2 = 0
		goto Q
	}
	aY = 0
	e = aY
	aZ = aY
R:
	x = 4
	y = c + x
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	z = h + e
	b9 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b8+e))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	cb = *(*int32)(unsafe.Add(a, uint32(z+x)))
	*(*int32)(unsafe.Add(a, uint32(ca+e+x))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = 8
	cd = *(*int32)(unsafe.Add(a, uint32(z+a0)))
	*(*int32)(unsafe.Add(a, uint32(cc+e+a0))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = 12
	cf = *(*int32)(unsafe.Add(a, uint32(z+a1)))
	*(*int32)(unsafe.Add(a, uint32(ce+e+a1))) = cf
	S = aZ + x
	if b&2147483644 != S {
		e = e + 16
		aZ = S
		goto R
	}
	if aX == 0 {
		goto q
	}
	a2 = S
Q:
	A = a2 << 2
	a3 = aX
S:
	a4 = 4
	cg = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	ch = *(*int32)(unsafe.Add(a, uint32(h+A)))
	*(*int32)(unsafe.Add(a, uint32(cg+A))) = ch
	a5 = a3 + -1
	if a5 != 0 {
		A = A + a4
		a3 = a5
		goto S
	}
q:
	Fn2365(m, h)
	a = m.M
	B = l0 + 88
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ci + -1
	if c != 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	T = Fn3603(m, 1, cj)
	a = m.M
	if T != 0 {
		goto U
	}
	f = 0
e:
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	bd = cx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if f == 0 {
		aa = bd
		goto l
	}
	be = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if X+-1 < be {
		t = be
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = X<<2 + cy + -4
	bf = X
V:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bg+-4) < 3 {
		goto W
	}
	if bg != 0 {
		t = Z
		goto r
	}
W:
	bh = bf + -1
	if 0 < bh {
		Y = Y + -4
		bf = bh
		goto V
	}
	t = Z
r:
	if t != 0 {
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	l = cz
	goto b
o:
	b = 0
	h = G
	P = bH
	goto c
H:
	aV = l0 + 88
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	g = aW
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = 0
	goto L
p:
	if r+-1 == N {
		goto Y
	}
	s = q
	aO = N
Z:
	*(*int32)(unsafe.Add(a, uint32(s+L))) = aJ
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aQ != bY {
		O = aQ
		goto aa
	}
	bZ = Fn64(m, l0)
	a = m.M
	if bZ < 0 {
		goto ab
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = b0
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(b1+O<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b2 != 18 {
		aS = 0
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
	aS = aR
ac:
	aT = aS
ad:
	if aT == 0 {
		b = r
		h = s
		P = aP
		goto c
	}
	aU = Fn416(m, l0)
	a = m.M
	if aU == 0 {
		b = r
		h = s
		P = aP
		goto c
	}
	q = s
	aJ = aU
	J = J + 2
	K = K + 8
	r = r + 1
	L = L + 4
	N = aO
	goto M
Y:
	aN = Fn2364(m, q, K)
	a = m.M
	if aN != 0 {
		s = aN
		aO = J
		goto Z
	}
	Fn2365(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = Fn1132(m, bV)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	g = bX + -1
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = 0
	goto ad
P:
	Fn2365(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = Fn1132(m, cJ)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	g = cL + -1
	goto a
O:
	if b != 0 {
		goto ae
	}
	Q = 0
af:
	if !(uint32(Q) < 4294967284) {
		b6 = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	R = Q + 12
	i = Fn4698(m, b4, R)
	a = m.M
	if i != 0 {
		goto ag
	}
	b7 = Fn4137(m)
	a = m.M
	c = 0
	goto d
ae:
	Q = b<<2 + -4
	goto af
ag:
	if R == 0 {
		goto ah
	}
	base.MemoryFill(m, i, int32(0), R)
ah:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = i
	goto d
T:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3603(m, cl+1, cm)
	a = m.M
	if j != 0 {
		goto ai
	}
	f = 0
	goto e
U:
	ck = *(*int32)(unsafe.Add(a, uint32(T+4)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = E
	f = T
	goto e
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = E
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if U < 2 {
		goto s
	}
	if U == 2 {
		ba = 1
		goto aj
	}
	a6 = U + -1
	k = 4
	V = 0
ak:
	W = 4
	a7 = j + W
	co = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = c + W
	cp = *(*int32)(unsafe.Add(a, uint32(a8)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(co+k))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(a7)))
	cs = *(*int32)(unsafe.Add(a, uint32(a8)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+k)))
	*(*int32)(unsafe.Add(a, uint32(cr+k+W))) = ct
	a9 = V + 2
	if a6&-2 != a9 {
		k = k + 8
		V = a9
		goto ak
	}
	if a6&1 == 0 {
		goto s
	}
	ba = V + 3
aj:
	bb = 4
	cu = *(*int32)(unsafe.Add(a, uint32(j+bb)))
	bc = ba << 2
	cv = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+bc+-4)))
	*(*int32)(unsafe.Add(a, uint32(cu+bc))) = cw
s:
	f = j
	goto e
X:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if cA != 1 {
		goto al
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f+8)))
	C = cB
am:
	if C == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cF != 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ab = cG
	ac = C
	goto h
al:
	bi = 20
	cC = *(*int32)(unsafe.Add(a, uint32(t+bi)))
	cD = *(*int32)(unsafe.Add(a, uint32(t+24)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	d = Fn4698(m, cE, 36)
	a = m.M
	if d == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	*(*int32)(unsafe.Add(a, uint32(d+32))) = cD
	*(*int32)(unsafe.Add(a, uint32(d+28))) = cC
	*(*int32)(unsafe.Add(a, uint32(d+24))) = bx
	*(*int32)(unsafe.Add(a, uint32(d+20))) = by
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
an:
	C = d
	goto am
t:
	bj = 0
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, uint32(cH+88)))
	if bk == bj {
		bl = bj
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	bl = cI
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if bl == 0 {
		ab = bm
		ac = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = bm
	goto b
}
func Fn413(m *base.Module, l0 int32) {
	a := m.M
	var ae, d, l, n, e, f, o, p, af, q, r, s, t, ag, ah, u int32
	var v, ai, w, aj, ak, al, g, am, x, an, y, z, A, ao, ap, aq int32
	var B, C, ar, D, as, at, E, au, av, h, b, F, aw, ax, G, ay int32
	var H, az, i, I, J, K, L, aA, N, aB, O, aC, P, aD, aE, Q int32
	var aF, aG, aH, j, aI, R, aJ, S, T, c, U, aK, V, aL, aM, aN int32
	var aO, k, W, X, Y, Z, aP, aa, aQ, ab, aR, ac, ad, aS int32
	_, _ = aA, aP
	ae = m.G0
	d = ae - 16
	m.G0 = d
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ah != 0 {
		goto a
	}
	u = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = Fn411(m, l0)
	a = m.M
	if ai == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w != aj {
		g = w
		goto i
	}
	ak = Fn64(m, l0)
	a = m.M
	if ak < 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = al
i:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(am+g<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an != 698 {
		y = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	y = x
k:
	z = y
l:
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != ao {
		B = A
		goto m
	}
	ap = Fn64(m, l0)
	a = m.M
	if ap < 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = aq
m:
	C = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ar+B<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if as != 1 {
		h = C
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = Fn759(m, at)
	a = m.M
	if E != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
g:
	if b == 0 {
		goto b
	}
	F = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, uint32(b+20)))
	G = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+28)))
	H = *(*int32)(unsafe.Add(a, uint32(b+32)))
	az = m.G0
	i = az - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	I = -5
	if G == I {
		goto p
	}
	J = G + 1
q:
	K = -5
	if H == K {
		goto r
	}
	L = H + 1
s:
	aA = Fn89(m, l0, aw, ax, J, ay, L, 16797840, F)
	a = m.M
	m.G0 = i + 16
	N = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if O == N {
		P = N
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aC
t:
	if P == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	ad = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aS + -1
	m.G0 = d + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ag, 16915269)
	a = m.M
	goto f
h:
	f = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(e+788)))
	p = 8192
	if uint32(o+p) < uint32(f) {
		t = 0
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if af != 0 {
		r = 1
		s = o
		goto v
	}
	Fn3722(m, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e+788)))
	r = base.B2i32(uint32(f) <= uint32(q+p))
	s = q
v:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(f))
u:
	m.G0 = f
	if t == 0 {
		goto f
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		goto a
	}
	aE = Fn411(m, l0)
	a = m.M
	if aE == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != aF {
		j = Q
		goto w
	}
	aG = Fn64(m, l0)
	a = m.M
	if aG < 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = aH
w:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aI+j<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aJ != 698 {
		S = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	S = R
y:
	T = S
z:
	if T == 0 {
		goto d
	}
	c = Fn165(m, l0)
	a = m.M
	if c == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+28)))
	V = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = Fn142(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	aO = m.G0
	k = aO - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	W = -5
	if V == W {
		goto A
	}
	X = V + 1
B:
	Y = -5
	if U == Y {
		goto C
	}
	Z = U + 1
D:
	aP = Fn89(m, l0, aM, aL, X, aK, Z, 16797770, d)
	a = m.M
	m.G0 = k + 16
	aa = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aQ+88)))
	if ab == aa {
		ac = aa
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aR
E:
	if ac == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto g
c:
	b = h
	goto g
o:
	au = Fn12679(m, E, 16967169)
	a = m.M
	if au != 0 {
		h = C
		goto c
	}
	av = Fn74(m, l0)
	a = m.M
	h = av
	goto c
p:
	J = I
	goto q
r:
	L = K
	goto s
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = 0
	goto z
A:
	X = W
	goto B
C:
	Z = Y
	goto D
}
func Fn416(m *base.Module, l0 int32) int32 {
	a := m.M
	var de, s, aO, aP, x, P, aQ, aR, df, aS, aT, aU, aV, dg, dh, aW int32
	var di, aX, aY, dj, dk, dl, aZ, dm, dn, a0, y, do, a1, dp, dq, a2 int32
	var W, a3, dr, X, Y, ds, e, z, Q, a4, a5, dt, a6, a7, a8, a9 int32
	var du, dv, i, dw, dx, dy, dz, ba, t, u, bb, bc, dA, dB, dC, A int32
	var dD, dE, dF, dG, bd, be, bf, bg, dH, dI, bh, Z, bi, dJ, dK, dL int32
	var aa, dM, dN, dO, dP, bj, ab, bk, dQ, dR, dS, ac, dT, dU, j, bl int32
	var dV, bm, dW, bn, ad, dX, ae, bo, af, bp, bq, B, br, dY, dZ, d0 int32
	var d1, d2, k, C, d3, bs, d4, bt, d5, bu, d6, bv, bw, d7, d8, D int32
	var d9, R, ea, eb, ec, ed, bx, by, bz, bA, ee, bB, ag, bC, ef, eg int32
	var eh, ah, ei, ej, ek, bD, el, bE, ai, bF, em, en, eo, aj, ep, eq int32
	var b, bG, er, bH, ak, es, al, bI, am, bJ, bK, E, bL, et, eu, ev int32
	var ew, ex, l, F, ey, bM, ez, bN, eA, bO, eB, an, bP, ao, eC, ap int32
	var bQ, aq, bR, bS, G, bT, eD, eE, eF, eG, eH, n, H, eI, bU, eJ int32
	var bV, eK, bW, eL, bX, eM, eN, eO, ar, eP, bY, eQ, bZ, b0, b1, as int32
	var eR, at, b2, au, b3, b4, I, b5, eS, eT, eU, o, S, eV, b6, eW int32
	var b7, eX, b8, eY, b9, eZ, e0, e1, av, e2, ca, e3, cb, cc, cd, aw int32
	var e4, ax, ce, ay, cf, cg, J, ch, e5, e6, e7, p, T, e8, ci, e9 int32
	var cj, fa, ck, fb, cl, fc, fd, fe, az, ff, cm, fg, cn, co, cp, aA int32
	var fh, aB, cq, aC, cr, cs, K, ct, fi, fj, fk, q, U, fl, cu, fm int32
	var cv, fn, cw, cx, fo, cy, v, cz, fp, r, cA, fq, cB, cC, fr, cD int32
	var cE, fs, ft, L, fu, aD, fv, fw, fx, fy, cF, fz, fA, cG, aE, cH int32
	var fB, cI, fC, fD, fE, aF, fF, fG, f, cJ, fH, fI, cK, fJ, cL, cM int32
	var fK, fL, N, fM, aG, fN, fO, fP, fQ, cN, fR, fS, fT, aH, aI, cO int32
	var fU, fV, fW, aJ, fX, fY, g, cP, fZ, f0, cQ, f1, cR, cS, f2, f3 int32
	var V, f4, aK, f5, f6, f7, f8, cT, f9, ga, cU, cV, gb, aL, cW, gc int32
	var gd, ge, aM, gf, gg, h, cX, gh, gi, cY, gj, cZ, c0, gk, gl, gm int32
	var c1, gn, gp, aN, gq, gr, gs, O, c2, gt, gu, c3, gv, c4, gw, c5 int32
	var gx, c6, gy, c7, gz, c8, c, gA, w, c9, gB, da, gC, db, gD, dc int32
	var gE, gF, dd, gG, gH, d int32
	de = m.G0
	s = de - 16
	m.G0 = s
	aO = l0 + 88
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP + 1
	if aP == 4000 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if x != 0 {
		goto P
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dh == 0 {
		goto Q
	}
	aW = l0 + 88
	di = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = di + -1
	d = 0
c:
	m.G0 = s + 16
	return d
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dg, 16915269)
	a = m.M
	goto r
P:
	P = m.G0
	aQ = *(*int32)(unsafe.Add(a, uint32(x+788)))
	aR = 8192
	if uint32(aQ+aR) < uint32(P) {
		aV = 0
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if df != 0 {
		aT = 1
		aU = aQ
		goto S
	}
	Fn3722(m, x)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(x+788)))
	aT = base.B2i32(uint32(P) <= uint32(aS+aR))
	aU = aS
S:
	aV = aT & base.B2i32(uint32(aU+-16384) <= uint32(P))
R:
	m.G0 = P
	if aV == 0 {
		goto r
	}
	goto q
Q:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	aX = 12
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	if aY != dj {
		aZ = aY
		goto T
	}
	dk = Fn64(m, l0)
	a = m.M
	if dk < 0 {
		goto U
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = dl
T:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+aZ<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(dn+28)))
	if a0 == 0 {
		goto s
	}
	y = a0
V:
	do = *(*int32)(unsafe.Add(a, uint32(y)))
	if do != 1073 {
		goto W
	}
	a1 = 8
	dp = *(*int32)(unsafe.Add(a, uint32(y+a1)))
	*(*int32)(unsafe.Add(a, uint32(l0+a1))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(s+aX))) = dq
	W = 1
t:
	if W == 0 {
		goto X
	}
	a3 = l0 + 88
	dr = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = dr + -1
Y:
	gH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d = gH
	goto c
X:
	X = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	ds = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ds == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + -1
	d = 0
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = -1
	goto t
s:
	W = 0
	goto t
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if a2 != 0 {
		y = a2
		goto V
	}
	goto s
Z:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	if Y == 4000 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z != 0 {
		goto aa
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dv != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != dw {
		goto w
	}
	dx = Fn64(m, l0)
	a = m.M
	if -1 < dx {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	cx = l0 + 88
	fo = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fo + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	cC = cy
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	fr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fr == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = cC + -1
	d = 0
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, du, 16915269)
	a = m.M
	goto v
aa:
	Q = m.G0
	a4 = *(*int32)(unsafe.Add(a, uint32(z+788)))
	a5 = 8192
	if uint32(a4+a5) < uint32(Q) {
		a9 = 0
		goto ae
	}
	dt = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if dt != 0 {
		a7 = 1
		a8 = a4
		goto af
	}
	Fn3722(m, z)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(z+788)))
	a7 = base.B2i32(uint32(Q) <= uint32(a6+a5))
	a8 = a6
af:
	a9 = a7 & base.B2i32(uint32(a8+-16384) <= uint32(Q))
ae:
	m.G0 = Q
	if a9 == 0 {
		goto v
	}
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	gA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn4698(m, gA, 16)
	a = m.M
	if w != 0 {
		goto ag
	}
ah:
	dd = l0 + 88
	gG = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = gG + -1
	goto Y
i:
	cA = l0 + 88
	fq = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if r != 0 {
		c = r
		goto b
	}
	cC = cB
	goto ac
j:
	cz = l0 + 88
	fp = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = fp + -1
	c = v
	goto b
w:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(dz+i<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	u = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	bb = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + 1
	if bc == 4000 {
		goto ai
	}
	dA = Fn4805(m)
	a = m.M
	dB = Fn3721(m, dA, 1)
	a = m.M
	if dB == 0 {
		goto aj
	}
ai:
	Fn95(m, l0)
	a = m.M
aj:
	dC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dC != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != dD {
		goto x
	}
	dE = Fn64(m, l0)
	a = m.M
	if -1 < dE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	j = 0
k:
	bl = l0 + 88
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = dV + -1
	if j == 0 {
		goto y
	}
	bm = 0
	dW = Fn66(m, bm, 35, l0)
	a = m.M
	if dW == bm {
		goto y
	}
	bn = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad+-1 < bn {
		B = bn
		goto z
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = ad<<2 + dX + -4
	bo = ad
al:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(bp+-4) < 3 {
		goto am
	}
	if bp != 0 {
		B = af
		goto z
	}
am:
	bq = bo + -1
	if 0 < bq {
		ae = ae + -4
		bo = bq
		goto al
	}
	B = af
z:
	if B == 0 {
		goto a
	}
	br = 20
	dY = *(*int32)(unsafe.Add(a, uint32(B+br)))
	dZ = *(*int32)(unsafe.Add(a, uint32(B+24)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+br)))
	if j != 0 {
		goto an
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d2, 16912146)
	a = m.M
	C = d1
A:
	if C == 0 {
		goto ao
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d3 == 0 {
		v = C
		goto j
	}
ao:
	bs = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = *(*int32)(unsafe.Add(a, uint32(d4+88)))
	if bt == bs {
		bu = bs
		goto ap
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	bu = d5
ap:
	if bu == 0 {
		r = C
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
ab:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dy != 0 {
		goto a
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d6 != 0 {
		goto a
	}
	bv = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw + 1
	if bw == 4000 {
		goto aq
	}
	d7 = Fn4805(m)
	a = m.M
	d8 = Fn3721(m, d7, 1)
	a = m.M
	if d8 == 0 {
		goto ar
	}
aq:
	Fn95(m, l0)
	a = m.M
ar:
	D = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d9 != 0 {
		b = D
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ea = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if R != ea {
		goto B
	}
	eb = Fn64(m, l0)
	a = m.M
	if -1 < eb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	b = 0
e:
	bG = l0 + 88
	er = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = er + -1
	if b == 0 {
		goto at
	}
	bH = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ak+-1 < bH {
		E = bH
		goto C
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = ak<<2 + es + -4
	bI = ak
au:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	bJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(bJ+-4) < 3 {
		goto av
	}
	if bJ != 0 {
		E = am
		goto C
	}
av:
	bK = bI + -1
	if 0 < bK {
		al = al + -4
		bI = bK
		goto au
	}
	E = am
C:
	if E == 0 {
		goto a
	}
	bL = 20
	et = *(*int32)(unsafe.Add(a, uint32(E+bL)))
	eu = *(*int32)(unsafe.Add(a, uint32(E+24)))
	ev = *(*int32)(unsafe.Add(a, uint32(l0+bL)))
	if b != 0 {
		goto aw
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ex, 16912146)
	a = m.M
	F = ew
D:
	if F == 0 {
		goto ax
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ey == 0 {
		v = F
		goto j
	}
ax:
	bM = 0
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*int32)(unsafe.Add(a, uint32(ez+88)))
	if bN == bM {
		bO = bM
		goto ay
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	bO = eA
ay:
	if bO == 0 {
		r = F
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
x:
	dG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(dG+A<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	bg = Fn79(m, l0)
	a = m.M
	if bg != 0 {
		j = bg
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	dH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dH != 0 {
		goto d
	}
	dI = Fn70(m, l0, 14)
	a = m.M
	if dI == 0 {
		goto E
	}
	bh = Fn79(m, l0)
	a = m.M
	if bh == 0 {
		goto E
	}
	Z = Fn76(m, l0)
	a = m.M
	if Z == 0 {
		goto d
	}
	bi = 20
	dJ = *(*int32)(unsafe.Add(a, uint32(Z+bi)))
	dK = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	dL = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	aa = Fn3488(m, 3, bh, bf, be, dJ, dK, dL)
	a = m.M
	if aa == 0 {
		goto az
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dM == 0 {
		j = aa
		goto k
	}
az:
	dN = Fn4117(m)
	a = m.M
	if dN == 0 {
		j = aa
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
ak:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dF != 0 {
		goto d
	}
	goto x
E:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	dO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dO != 0 {
		goto d
	}
	dP = Fn70(m, l0, 15)
	a = m.M
	if dP == 0 {
		goto F
	}
	bj = Fn79(m, l0)
	a = m.M
	if bj == 0 {
		goto F
	}
	ab = Fn76(m, l0)
	a = m.M
	if ab == 0 {
		goto d
	}
	bk = 20
	dQ = *(*int32)(unsafe.Add(a, uint32(ab+bk)))
	dR = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	dS = *(*int32)(unsafe.Add(a, uint32(l0+bk)))
	ac = Fn3488(m, 4, bj, bf, be, dQ, dR, dS)
	a = m.M
	if ac == 0 {
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dT == 0 {
		j = ac
		goto k
	}
aA:
	dU = Fn4117(m)
	a = m.M
	if dU == 0 {
		j = ac
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	goto d
an:
	k = Fn4698(m, d0, 36)
	a = m.M
	if k == 0 {
		C = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*int32)(unsafe.Add(a, uint32(k+32))) = dZ
	*(*int32)(unsafe.Add(a, uint32(k+28))) = dY
	*(*int32)(unsafe.Add(a, uint32(k+24))) = t
	*(*int32)(unsafe.Add(a, uint32(k+20))) = u
	*(*int32)(unsafe.Add(a, uint32(k+4))) = j
	C = k
	goto A
at:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	eB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eB != 0 {
		goto a
	}
	an = Fn249(m, l0)
	a = m.M
	if an == 0 {
		goto aB
	}
	bP = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao+-1 < bP {
		G = bP
		goto G
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = ao<<2 + eC + -4
	bQ = ao
aC:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(bR+-4) < 3 {
		goto aD
	}
	if bR != 0 {
		G = aq
		goto G
	}
aD:
	bS = bQ + -1
	if 0 < bS {
		ap = ap + -4
		bQ = bS
		goto aC
	}
	G = aq
G:
	if G == 0 {
		goto a
	}
	bT = 20
	eD = *(*int32)(unsafe.Add(a, uint32(G+bT)))
	eE = *(*int32)(unsafe.Add(a, uint32(G+24)))
	eF = *(*int32)(unsafe.Add(a, uint32(l0+bT)))
	if an != 0 {
		goto aE
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, eH, 16912146)
	a = m.M
	H = eG
H:
	if H == 0 {
		goto aF
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eI == 0 {
		v = H
		goto j
	}
aF:
	bU = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*int32)(unsafe.Add(a, uint32(eJ+88)))
	if bV == bU {
		bW = bU
		goto aG
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	bW = eK
aG:
	if bW == 0 {
		r = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
B:
	ed = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(ed+R<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	bA = Fn434(m, l0)
	a = m.M
	if bA == 0 {
		goto m
	}
	ee = Fn70(m, l0, 14)
	a = m.M
	if ee == 0 {
		goto m
	}
	bB = Fn435(m, l0)
	a = m.M
	if bB == 0 {
		goto m
	}
	ag = Fn76(m, l0)
	a = m.M
	if ag == 0 {
		b = D
		goto e
	}
	bC = 20
	ef = *(*int32)(unsafe.Add(a, uint32(ag+bC)))
	eg = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	eh = *(*int32)(unsafe.Add(a, uint32(l0+bC)))
	ah = Fn3487(m, bA, 1, bB, bz, by, ef, eg, eh)
	a = m.M
	if ah == 0 {
		goto aH
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ei == 0 {
		b = ah
		goto e
	}
aH:
	ej = Fn4117(m)
	a = m.M
	if ej == 0 {
		b = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
as:
	ec = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ec != 0 {
		b = D
		goto e
	}
	goto B
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R
	ek = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ek != 0 {
		b = D
		goto e
	}
	bD = Fn434(m, l0)
	a = m.M
	if bD == 0 {
		goto n
	}
	el = Fn70(m, l0, 15)
	a = m.M
	if el == 0 {
		goto n
	}
	bE = Fn435(m, l0)
	a = m.M
	if bE == 0 {
		goto n
	}
	ai = Fn76(m, l0)
	a = m.M
	if ai == 0 {
		b = D
		goto e
	}
	bF = 20
	em = *(*int32)(unsafe.Add(a, uint32(ai+bF)))
	en = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	eo = *(*int32)(unsafe.Add(a, uint32(l0+bF)))
	aj = Fn3487(m, bD, 2, bE, bz, by, em, en, eo)
	a = m.M
	if aj == 0 {
		goto aI
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ep == 0 {
		b = aj
		goto e
	}
aI:
	eq = Fn4117(m)
	a = m.M
	if eq == 0 {
		b = aj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R
	goto l
aw:
	l = Fn4698(m, ev, 36)
	a = m.M
	if l == 0 {
		F = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(l+32))) = eu
	*(*int32)(unsafe.Add(a, uint32(l+28))) = et
	*(*int32)(unsafe.Add(a, uint32(l+24))) = t
	*(*int32)(unsafe.Add(a, uint32(l+20))) = u
	*(*int32)(unsafe.Add(a, uint32(l+4))) = b
	F = l
	goto D
aB:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	eL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eL != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bX != eM {
		ar = bX
		goto aJ
	}
	eN = Fn64(m, l0)
	a = m.M
	if eN < 0 {
		goto aK
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = eO
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(eP+ar<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if eQ != 628 {
		bZ = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar + 1
	bZ = bY
aL:
	b0 = bZ
aM:
	if b0 == 0 {
		goto aN
	}
	b1 = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if as+-1 < b1 {
		I = b1
		goto I
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = as<<2 + eR + -4
	b2 = as
aO:
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(b3+-4) < 3 {
		goto aP
	}
	if b3 != 0 {
		I = au
		goto I
	}
aP:
	b4 = b2 + -1
	if 0 < b4 {
		at = at + -4
		b2 = b4
		goto aO
	}
	I = au
I:
	if I == 0 {
		goto a
	}
	b5 = 20
	eS = *(*int32)(unsafe.Add(a, uint32(I+b5)))
	eT = *(*int32)(unsafe.Add(a, uint32(I+24)))
	eU = *(*int32)(unsafe.Add(a, uint32(l0+b5)))
	o = Fn4698(m, eU, 36)
	a = m.M
	if o != 0 {
		goto aQ
	}
	S = 0
aR:
	if S == 0 {
		goto aS
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eV == 0 {
		v = S
		goto j
	}
aS:
	b6 = 0
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*int32)(unsafe.Add(a, uint32(eW+88)))
	if b7 == b6 {
		b8 = b6
		goto aT
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	b8 = eX
aT:
	if b8 == 0 {
		r = S
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
aE:
	n = Fn4698(m, eF, 36)
	a = m.M
	if n == 0 {
		H = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*int32)(unsafe.Add(a, uint32(n+32))) = eE
	*(*int32)(unsafe.Add(a, uint32(n+28))) = eD
	*(*int32)(unsafe.Add(a, uint32(n+24))) = t
	*(*int32)(unsafe.Add(a, uint32(n+20))) = u
	*(*int32)(unsafe.Add(a, uint32(n+4))) = an
	H = n
	goto H
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	eY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eY != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b9 != eZ {
		av = b9
		goto aU
	}
	e0 = Fn64(m, l0)
	a = m.M
	if e0 < 0 {
		goto aV
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = e1
aU:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(e2+av<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if e3 != 627 {
		cb = 0
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = av + 1
	cb = ca
aW:
	cc = cb
aX:
	if cc == 0 {
		goto aY
	}
	cd = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aw+-1 < cd {
		J = cd
		goto J
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = aw<<2 + e4 + -4
	ce = aw
aZ:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(cf+-4) < 3 {
		goto a0
	}
	if cf != 0 {
		J = ay
		goto J
	}
a0:
	cg = ce + -1
	if 0 < cg {
		ax = ax + -4
		ce = cg
		goto aZ
	}
	J = ay
J:
	if J == 0 {
		goto a
	}
	ch = 20
	e5 = *(*int32)(unsafe.Add(a, uint32(J+ch)))
	e6 = *(*int32)(unsafe.Add(a, uint32(J+24)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+ch)))
	p = Fn4698(m, e7, 36)
	a = m.M
	if p != 0 {
		goto a1
	}
	T = 0
a2:
	if T == 0 {
		goto a3
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e8 == 0 {
		v = T
		goto j
	}
a3:
	ci = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*int32)(unsafe.Add(a, uint32(e9+88)))
	if cj == ci {
		ck = ci
		goto a4
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	ck = fa
a4:
	if ck == 0 {
		r = T
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b0 = 0
	goto aM
aQ:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	*(*int32)(unsafe.Add(a, uint32(o+32))) = eT
	*(*int32)(unsafe.Add(a, uint32(o+28))) = eS
	*(*int32)(unsafe.Add(a, uint32(o+24))) = t
	*(*int32)(unsafe.Add(a, uint32(o+20))) = u
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20198636
	S = o
	goto aR
aY:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	fb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fb != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cl != fc {
		az = cl
		goto a5
	}
	fd = Fn64(m, l0)
	a = m.M
	if fd < 0 {
		goto a6
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = fe
a5:
	ff = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(ff+az<<2)))
	fg = *(*int32)(unsafe.Add(a, uint32(cm)))
	if fg != 629 {
		cn = 0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az + 1
	cn = cm
a7:
	co = cn
a8:
	if co == 0 {
		goto a9
	}
	cp = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aA+-1 < cp {
		K = cp
		goto K
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = aA<<2 + fh + -4
	cq = aA
ba:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(cr+-4) < 3 {
		goto bb
	}
	if cr != 0 {
		K = aC
		goto K
	}
bb:
	cs = cq + -1
	if 0 < cs {
		aB = aB + -4
		cq = cs
		goto ba
	}
	K = aC
K:
	if K == 0 {
		goto a
	}
	ct = 20
	fi = *(*int32)(unsafe.Add(a, uint32(K+ct)))
	fj = *(*int32)(unsafe.Add(a, uint32(K+24)))
	fk = *(*int32)(unsafe.Add(a, uint32(l0+ct)))
	q = Fn4698(m, fk, 36)
	a = m.M
	if q != 0 {
		goto bc
	}
	U = 0
bd:
	if U == 0 {
		goto be
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fl == 0 {
		v = U
		goto j
	}
be:
	cu = 0
	fm = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = *(*int32)(unsafe.Add(a, uint32(fm+88)))
	if cv == cu {
		cw = cu
		goto bf
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = fn
bf:
	if cw == 0 {
		r = U
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cc = 0
	goto aX
a1:
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*int32)(unsafe.Add(a, uint32(p+32))) = e6
	*(*int32)(unsafe.Add(a, uint32(p+28))) = e5
	*(*int32)(unsafe.Add(a, uint32(p+24))) = t
	*(*int32)(unsafe.Add(a, uint32(p+20))) = u
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20150616
	T = p
	goto a2
a9:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	co = 0
	goto a8
bc:
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	*(*int32)(unsafe.Add(a, uint32(q+32))) = fj
	*(*int32)(unsafe.Add(a, uint32(q+28))) = fi
	*(*int32)(unsafe.Add(a, uint32(q+24))) = t
	*(*int32)(unsafe.Add(a, uint32(q+20))) = u
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20150632
	U = q
	goto bd
ad:
	cD = l0 + 88
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE + 1
	if cE == 4000 {
		goto bg
	}
	fs = Fn4805(m)
	a = m.M
	ft = Fn3721(m, fs, 1)
	a = m.M
	if ft == 0 {
		goto bh
	}
bg:
	Fn95(m, l0)
	a = m.M
bh:
	L = 0
	fu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fu != 0 {
		f = L
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aD != fv {
		goto L
	}
	fw = Fn64(m, l0)
	a = m.M
	if -1 < fw {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = L
f:
	cJ = l0 + 88
	fH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fH + -1
	if f != 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	fI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fI == 0 {
		goto bj
	}
	cK = l0 + 88
	fJ = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = fJ + -1
	d = 0
	goto c
L:
	fy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(fy+aD<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(cF+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	cG = Fn412(m, l0)
	a = m.M
	if cG == 0 {
		goto bk
	}
	aE = Fn76(m, l0)
	a = m.M
	if aE == 0 {
		f = L
		goto f
	}
	cH = 0
	fB = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cI = 20
	fC = *(*int32)(unsafe.Add(a, uint32(aE+cI)))
	fD = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	fE = *(*int32)(unsafe.Add(a, uint32(l0+cI)))
	aF = Fn3528(m, cH, fB, fA, fz, fC, fD, fE)
	a = m.M
	if aF == cH {
		goto bl
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fF == 0 {
		f = aF
		goto f
	}
bl:
	fG = Fn4117(m)
	a = m.M
	if fG == 0 {
		f = aF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto f
bi:
	fx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fx != 0 {
		f = L
		goto f
	}
	goto L
bk:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	f = L
	goto f
bj:
	cL = l0 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM + 1
	if cM == 4000 {
		goto bm
	}
	fK = Fn4805(m)
	a = m.M
	fL = Fn3721(m, fK, 1)
	a = m.M
	if fL == 0 {
		goto bn
	}
bm:
	Fn95(m, l0)
	a = m.M
bn:
	N = 0
	fM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fM != 0 {
		g = N
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aG != fN {
		goto M
	}
	fO = Fn64(m, l0)
	a = m.M
	if -1 < fO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = N
g:
	cP = l0 + 88
	fZ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fZ + -1
	if g != 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f0 == 0 {
		goto bp
	}
	cQ = l0 + 88
	f1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = f1 + -1
	d = 0
	goto c
M:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(fQ+aG<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(cN+16)))
	fS = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	fT = Fn73(m, l0, 16967169)
	a = m.M
	if fT == 0 {
		goto bq
	}
	aH = Fn76(m, l0)
	a = m.M
	if aH == 0 {
		g = N
		goto g
	}
	aI = 0
	cO = 20
	fU = *(*int32)(unsafe.Add(a, uint32(aH+cO)))
	fV = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	fW = *(*int32)(unsafe.Add(a, uint32(l0+cO)))
	aJ = Fn3528(m, aI, aI, fS, fR, fU, fV, fW)
	a = m.M
	if aJ == aI {
		goto br
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fX == 0 {
		g = aJ
		goto g
	}
br:
	fY = Fn4117(m)
	a = m.M
	if fY == 0 {
		g = aJ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto g
bo:
	fP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fP != 0 {
		g = N
		goto g
	}
	goto M
bq:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aG
	g = N
	goto g
bp:
	cR = l0 + 88
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS + 1
	if cS == 4000 {
		goto bs
	}
	f2 = Fn4805(m)
	a = m.M
	f3 = Fn3721(m, f2, 1)
	a = m.M
	if f3 == 0 {
		goto bt
	}
bs:
	Fn95(m, l0)
	a = m.M
bt:
	V = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f4 != 0 {
		h = V
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != f5 {
		goto N
	}
	f6 = Fn64(m, l0)
	a = m.M
	if -1 < f6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = V
h:
	cX = l0 + 88
	gh = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = gh + -1
	if h != 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	gi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gi == 0 {
		goto bv
	}
	cY = l0 + 88
	gj = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = gj + -1
	d = 0
	goto c
N:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(f8+aK<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cT+16)))
	ga = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	cU = Fn426(m, l0)
	a = m.M
	if cU == 0 {
		goto O
	}
	cV = 0
	gb = Fn66(m, cV, 34, l0)
	a = m.M
	if gb == cV {
		goto O
	}
	aL = Fn76(m, l0)
	a = m.M
	if aL != 0 {
		goto bw
	}
	h = 0
	goto h
bu:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f7 != 0 {
		h = V
		goto h
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aK
	h = V
	goto h
bw:
	cW = 20
	gc = *(*int32)(unsafe.Add(a, uint32(aL+cW)))
	gd = *(*int32)(unsafe.Add(a, uint32(aL+24)))
	ge = *(*int32)(unsafe.Add(a, uint32(l0+cW)))
	aM = Fn3522(m, cU, ga, f9, gc, gd, ge)
	a = m.M
	if aM == 0 {
		goto bx
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gf == 0 {
		h = aM
		goto h
	}
bx:
	gg = Fn4117(m)
	a = m.M
	if gg == 0 {
		h = aM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto h
bv:
	cZ = l0 + 88
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0 + 1
	if c0 == 4000 {
		goto by
	}
	gk = Fn4805(m)
	a = m.M
	gl = Fn3721(m, gk, 1)
	a = m.M
	if gl == 0 {
		goto bz
	}
by:
	Fn95(m, l0)
	a = m.M
bz:
	gm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gm != 0 {
		O = 0
		goto o
	}
	c1 = l0 + 8
	gn = *(*int32)(unsafe.Add(a, uint32(c1)))
	gp = Fn70(m, l0, 7)
	a = m.M
	if gp == 0 {
		goto p
	}
	aN = Fn408(m, l0)
	a = m.M
	if aN == 0 {
		goto p
	}
	gq = Fn70(m, l0, 8)
	a = m.M
	if gq == 0 {
		goto p
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gr == 0 {
		O = aN
		goto o
	}
	gs = Fn4117(m)
	a = m.M
	if gs == 0 {
		O = aN
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bA:
	O = 0
o:
	c2 = l0 + 88
	gt = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = gt + -1
	if O != 0 {
		c = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	gu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gu == 0 {
		goto bB
	}
	c3 = l0 + 88
	gv = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = gv + -1
	d = 0
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c1))) = gn
	goto bA
bB:
	c4 = Fn423(m, l0)
	a = m.M
	if c4 != 0 {
		c = c4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	gw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gw != 0 {
		c5 = l0 + 88
		gx = *(*int32)(unsafe.Add(a, uint32(c5)))
		*(*int32)(unsafe.Add(a, uint32(c5))) = gx + -1
		d = 0
		goto c
	}
	c6 = Fn424(m, l0)
	a = m.M
	if c6 != 0 {
		c = c6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	gy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gy != 0 {
		c7 = l0 + 88
		gz = *(*int32)(unsafe.Add(a, uint32(c7)))
		*(*int32)(unsafe.Add(a, uint32(c7))) = gz + -1
		d = 0
		goto c
	}
	c8 = Fn425(m, l0)
	a = m.M
	if c8 != 0 {
		c = c8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	c = 0
	goto b
ag:
	c9 = 4
	*(*int32)(unsafe.Add(a, uint32(w+c9))) = c
	gB = *(*int32)(unsafe.Add(a, uint32(l0+c9)))
	da = gB + e<<2
	gC = *(*int32)(unsafe.Add(a, uint32(da)))
	db = 28
	gD = *(*int32)(unsafe.Add(a, uint32(gC+db)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = gD
	*(*int32)(unsafe.Add(a, uint32(w))) = 1073
	dc = 8
	gE = *(*int32)(unsafe.Add(a, uint32(l0+dc)))
	*(*int32)(unsafe.Add(a, uint32(w+dc))) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(gF+db))) = w
	goto ah
}
func Fn422(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, c, k, l, E, n, o, p, q, F, G, r, e, H int32
	var I, J, f, K, s, L, t, u, g, v, w, N, O, P, h, Q int32
	var x, R, y, z, S, A, T, B, U, C, d, D, V int32
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		d = 0
		goto a
	}
	r = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != H {
		f = e
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L != 7 {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto b
	}
	g = Fn408(m, l0)
	a = m.M
	if g == 0 {
		goto b
	}
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w != N {
		h = w
		goto j
	}
	O = Fn64(m, l0)
	a = m.M
	if O < 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = P
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R != v {
		y = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	y = x
l:
	z = y
m:
	if z == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S == 0 {
		d = g
		goto a
	}
	A = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if B == A {
		C = A
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = U
n:
	if C == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	d = 0
a:
	D = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = V + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, F, 16915269)
	a = m.M
	goto d
e:
	c = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = 8192
	if uint32(k+l) < uint32(c) {
		q = 0
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		o = 1
		p = k
		goto q
	}
	Fn3722(m, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b+788)))
	o = base.B2i32(uint32(c) <= uint32(n+l))
	p = n
q:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(c))
p:
	m.G0 = c
	if q == 0 {
		goto d
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto m
}
func Fn423(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, e, j, z, A, ax, B, C, D, E, ay, f, az, g, aA int32
	var aB, aC, aD, F, G, H, I, J, aE, aF, aG, l, aH, K, aI, L int32
	var N, aJ, aK, O, aL, aM, aN, n, aO, P, aP, Q, R, S, o, aQ int32
	var p, T, q, U, V, h, W, aR, aS, aT, b, aU, X, aV, Y, aW int32
	var Z, aX, aa, aY, aZ, a0, r, a1, ab, a2, ac, ad, ae, af, a3, a4 int32
	var a5, ag, a6, ah, a7, a8, a9, s, ba, bb, k, ai, bc, bd, aj, ak int32
	var be, bf, bg, t, bh, al, bi, am, an, ao, u, bj, v, ap, w, aq int32
	var ar, i, as, bk, bl, bm, c, bn, at, bo, au, bp, av, d, aw, bq int32
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az != 0 {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != aA {
		goto h
	}
	aB = Fn64(m, l0)
	a = m.M
	if -1 < aB {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	d = 0
a:
	aw = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bq + -1
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ay, 16915269)
	a = m.M
	goto g
l:
	j = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	A = 8192
	if uint32(z+A) < uint32(j) {
		E = 0
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ax != 0 {
		C = 1
		D = z
		goto o
	}
	Fn3722(m, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	C = base.B2i32(uint32(j) <= uint32(B+A))
	D = B
o:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(j))
n:
	m.G0 = j
	if E == 0 {
		goto g
	}
	goto f
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(aD+g<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(F+16)))
	H = 12
	I = *(*int32)(unsafe.Add(a, uint32(F+H)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if J != aE {
		l = J
		goto p
	}
	aF = Fn64(m, l0)
	a = m.M
	if aF < 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = aG
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aH+l<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if aI != 9 {
		L = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	L = K
r:
	N = L
s:
	if N == 0 {
		goto i
	}
	aJ = Fn410(m, l0)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto b
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		d = f
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	aX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aX != 0 {
		d = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != aY {
		r = aa
		goto u
	}
	aZ = Fn64(m, l0)
	a = m.M
	if aZ < 0 {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = a0
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(a1+r<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a2 != 7 {
		ac = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ac = ab
w:
	ad = ac
x:
	if ad == 0 {
		goto c
	}
	ae = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	if af == 4000 {
		goto y
	}
	a3 = Fn4805(m)
	a = m.M
	a4 = Fn3721(m, a3, 1)
	a = m.M
	if a4 == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a5 != 0 {
		k = 0
		goto d
	}
	ag = l0 + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = Fn409(m, l0)
	a = m.M
	if ah == 0 {
		goto e
	}
	a7 = Fn70(m, l0, 12)
	a = m.M
	if a7 == 0 {
		goto e
	}
	a8 = Fn410(m, l0)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 != 0 {
		goto e
	}
	s = Fn98(m, l0, ah, a8)
	a = m.M
	if s == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		k = s
		goto d
	}
A:
	bb = Fn4117(m)
	a = m.M
	if bb == 0 {
		k = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
B:
	k = 0
d:
	ai = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bc + -1
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd != 0 {
		goto c
	}
	aj = 8
	ak = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ak != be {
		t = ak
		goto C
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto D
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bg
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bh+t<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	if bi != aj {
		am = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	am = al
E:
	an = am
F:
	if an == 0 {
		goto c
	}
	ao = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u+-1 < ao {
		i = ao
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = u<<2 + bj + -4
	ap = u
G:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aq+-4) < 3 {
		goto H
	}
	if aq != 0 {
		i = w
		goto j
	}
H:
	ar = ap + -1
	if 0 < ar {
		v = v + -4
		ap = ar
		goto G
	}
	i = w
j:
	if i == 0 {
		d = f
		goto a
	}
	as = 20
	bk = *(*int32)(unsafe.Add(a, uint32(i+as)))
	bl = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+as)))
	c = Fn4698(m, bm, 36)
	a = m.M
	if c == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bl
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bk
	*(*int32)(unsafe.Add(a, uint32(c+24))) = G
	*(*int32)(unsafe.Add(a, uint32(c+20))) = I
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
I:
	if c == 0 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn == 0 {
		d = c
		goto a
	}
J:
	at = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if au == at {
		av = at
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = bp
K:
	if av == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != aL {
		n = O
		goto L
	}
	aM = Fn64(m, l0)
	a = m.M
	if aM < 0 {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aN
L:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aO+n<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if aP != 10 {
		Q = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	Q = P
N:
	R = Q
O:
	if R == 0 {
		goto i
	}
	S = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o+-1 < S {
		h = S
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = o<<2 + aQ + -4
	T = o
P:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(U+-4) < 3 {
		goto Q
	}
	if U != 0 {
		h = q
		goto k
	}
Q:
	V = T + -1
	if 0 < V {
		p = p + -4
		T = V
		goto P
	}
	h = q
k:
	if h == 0 {
		d = f
		goto a
	}
	W = 20
	aR = *(*int32)(unsafe.Add(a, uint32(h+W)))
	aS = *(*int32)(unsafe.Add(a, uint32(h+24)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	b = Fn4698(m, aT, 36)
	a = m.M
	if b == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aS
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aR
	*(*int32)(unsafe.Add(a, uint32(b+24))) = G
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aJ
R:
	if b == 0 {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		d = b
		goto a
	}
S:
	X = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if Y == X {
		Z = X
		goto T
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aW
T:
	if Z == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto O
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = 0
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = 0
	goto F
}
func Fn424(m *base.Module, l0 int32) int32 {
	a := m.M
	var aL, aM, r, C, aN, aO, dh, aP, aQ, aR, aS, di, g, dj, h, dk int32
	var dl, dm, dn, aT, D, aU, E, aV, do, dp, dq, T, dr, aW, ds, aX int32
	var aY, aZ, dt, du, dv, U, dw, a0, dx, a1, a2, V, W, dy, X, a3 int32
	var Y, a4, a5, s, F, a6, dz, dA, dB, c, a7, dC, a8, dD, a9, dE int32
	var ba, dF, bb, dG, dH, dI, Z, dJ, bc, dK, bd, be, bf, bg, dL, dM int32
	var dN, bh, dO, dP, aa, dQ, dR, t, bi, dS, bj, bk, dT, dU, dV, ab int32
	var dW, dX, dY, dZ, bl, d0, d1, d2, ac, d3, bm, d4, bn, bo, ad, ae int32
	var d5, af, bp, ag, bq, br, u, ah, d6, bs, d7, d8, d9, d, bt, ea int32
	var bu, eb, bv, ec, bw, ed, bx, ee, ef, eg, ai, eh, by, ei, bz, bA int32
	var bB, bC, ej, ek, el, bD, em, bE, i, bF, en, bG, bH, eo, ep, eq int32
	var aj, er, bI, es, bJ, bK, bL, bM, et, eu, ev, bN, ew, ex, ak, ey int32
	var ez, v, bO, eA, bP, bQ, eB, eC, eD, al, eE, eF, eG, eH, bR, eI int32
	var eJ, eK, am, eL, bS, eM, bT, bU, bV, an, eN, ao, bW, ap, bX, bY int32
	var w, eO, eP, eQ, k, eR, x, bZ, b0, b1, b2, G, b3, H, b4, I int32
	var eS, eT, b5, b6, eU, eV, b7, eW, eX, eY, eZ, aq, b8, b9, ar, as int32
	var ca, e0, e1, cb, cc, e2, l, e3, y, cd, ce, cf, cg, J, ch, K int32
	var ci, L, e4, n, e5, cj, e6, e7, ck, e8, e9, fa, fb, at, cl, cm int32
	var au, av, cn, fc, aw, fd, co, fe, ff, e, cp, fg, cq, fh, cr, fi int32
	var cs, fj, ct, fk, fl, fm, ax, fn, cu, fo, cv, cw, cx, cy, fp, fq int32
	var fr, cz, fs, cA, j, cB, ft, cC, cD, fu, fv, fw, ay, fx, fy, fz int32
	var fA, cE, fB, fC, fD, az, fE, cF, fF, cG, cH, aA, aB, fG, aC, cI int32
	var aD, cJ, cK, z, fH, fI, fJ, o, fK, A, cL, cM, cN, cO, N, cP int32
	var O, cQ, P, fL, fM, cR, cS, fN, fO, cT, fP, fQ, fR, fS, aE, cU int32
	var cV, aF, aG, cW, fT, fU, cX, cY, fV, p, fW, B, cZ, c0, c1, c2 int32
	var Q, c3, R, c4, S, fX, q, fY, c5, fZ, f0, c6, f1, f2, f3, f4 int32
	var aH, c7, c8, aI, aJ, c9, f5, aK, f6, da, db, f7, f, dc, f8, dd int32
	var f9, de, ga, df, gb, gc, b, dg, gd int32
	aL = l0 + 88
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	if aM == 4000 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r != 0 {
		goto z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dj != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != dk {
		goto m
	}
	dl = Fn64(m, l0)
	a = m.M
	if -1 < dl {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	dg = l0 + 88
	gd = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = gd + -1
	return b
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, di, 16915269)
	a = m.M
	goto l
z:
	C = m.G0
	aN = *(*int32)(unsafe.Add(a, uint32(r+788)))
	aO = 8192
	if uint32(aN+aO) < uint32(C) {
		aS = 0
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if dh != 0 {
		aQ = 1
		aR = aN
		goto C
	}
	Fn3722(m, r)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(r+788)))
	aQ = base.B2i32(uint32(C) <= uint32(aP+aO))
	aR = aP
C:
	aS = aQ & base.B2i32(uint32(aR+-16384) <= uint32(C))
B:
	m.G0 = C
	if aS == 0 {
		goto l
	}
	goto k
m:
	dn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(dn+h<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	aU = 12
	E = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	do = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	if aV != do {
		T = aV
		goto D
	}
	dp = Fn64(m, l0)
	a = m.M
	if dp < 0 {
		goto E
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = dq
D:
	dr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(dr+T<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ds != 25 {
		aX = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T + 1
	aX = aW
F:
	aY = aX
G:
	if aY == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aZ != dt {
		U = aZ
		goto H
	}
	du = Fn64(m, l0)
	a = m.M
	if du < 0 {
		goto I
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = dv
H:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(dw+U<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dx != 26 {
		a1 = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	a1 = a0
J:
	a2 = a1
K:
	if a2 == 0 {
		goto n
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if W+-1 < V {
		s = V
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = W<<2 + dy + -4
	a3 = W
L:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(a4+-4) < 3 {
		goto M
	}
	if a4 != 0 {
		s = Y
		goto o
	}
M:
	a5 = a3 + -1
	if 0 < a5 {
		X = X + -4
		a3 = a5
		goto L
	}
	s = Y
o:
	if s == 0 {
		b = V
		goto a
	}
	F = 0
	a6 = 20
	dz = *(*int32)(unsafe.Add(a, uint32(s+a6)))
	dA = *(*int32)(unsafe.Add(a, uint32(s+24)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	c = Fn4698(m, dB, 36)
	a = m.M
	if c == F {
		goto N
	}
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+32))) = dA
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dz
	*(*int32)(unsafe.Add(a, uint32(c+24))) = D
	*(*int32)(unsafe.Add(a, uint32(c+20))) = E
	*(*int32)(unsafe.Add(a, uint32(c+12))) = F
	*(*int32)(unsafe.Add(a, uint32(c+8))) = F
	*(*int32)(unsafe.Add(a, uint32(c+a7))) = F
N:
	if c == 0 {
		goto O
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dC == 0 {
		b = c
		goto a
	}
O:
	a8 = 0
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, uint32(dD+88)))
	if a9 == a8 {
		ba = a8
		goto P
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = dE
P:
	if ba == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
A:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dm != 0 {
		b = g
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	dF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dF != 0 {
		b = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != dG {
		Z = bb
		goto Q
	}
	dH = Fn64(m, l0)
	a = m.M
	if dH < 0 {
		goto R
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = dI
Q:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(dJ+Z<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dK != 25 {
		bd = 0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z + 1
	bd = bc
S:
	be = bd
T:
	if be == 0 {
		goto d
	}
	bf = l0 + 88
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg + 1
	if bg == 4000 {
		goto U
	}
	dL = Fn4805(m)
	a = m.M
	dM = Fn3721(m, dL, 1)
	a = m.M
	if dM == 0 {
		goto V
	}
U:
	Fn95(m, l0)
	a = m.M
V:
	dN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dN != 0 {
		t = 0
		goto e
	}
	bh = l0 + 8
	dO = *(*int32)(unsafe.Add(a, uint32(bh)))
	dP = Fn70(m, l0, 35)
	a = m.M
	if dP == 0 {
		goto p
	}
	aa = Fn412(m, l0)
	a = m.M
	if aa == 0 {
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dQ == 0 {
		t = aa
		goto e
	}
	dR = Fn4117(m)
	a = m.M
	if dR == 0 {
		t = aa
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
W:
	t = 0
e:
	bi = l0 + 88
	dS = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = dS + -1
	if t == 0 {
		goto d
	}
	bj = 12
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	if bk != dT {
		ab = bk
		goto X
	}
	dU = Fn64(m, l0)
	a = m.M
	if dU < 0 {
		goto Y
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = dV
X:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+ab<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if dY != bj {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
q:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dZ == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	b = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a2 = 0
	goto K
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	ed = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ed != 0 {
		b = g
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bx != ee {
		ai = bx
		goto aa
	}
	ef = Fn64(m, l0)
	a = m.M
	if ef < 0 {
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = eg
aa:
	eh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	by = *(*int32)(unsafe.Add(a, uint32(eh+ai<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(by)))
	if ei != 25 {
		bz = 0
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ai + 1
	bz = by
ac:
	bA = bz
ad:
	if bA == 0 {
		goto b
	}
	bB = l0 + 88
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC + 1
	if bC == 4000 {
		goto ae
	}
	ej = Fn4805(m)
	a = m.M
	ek = Fn3721(m, ej, 1)
	a = m.M
	if ek == 0 {
		goto af
	}
ae:
	Fn95(m, l0)
	a = m.M
af:
	el = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if el != 0 {
		i = 0
		goto r
	}
	bD = l0 + 8
	em = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = Fn437(m, l0)
	a = m.M
	if bE != 0 {
		i = bE
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = em
	i = 0
r:
	bF = l0 + 88
	en = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = en + -1
	if i == 0 {
		goto b
	}
	bG = 12
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eo = *(*int32)(unsafe.Add(a, uint32(l0+bG)))
	if bH != eo {
		aj = bH
		goto ag
	}
	ep = Fn64(m, l0)
	a = m.M
	if ep < 0 {
		goto ah
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = eq
ag:
	er = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(er+aj<<2)))
	es = *(*int32)(unsafe.Add(a, uint32(bI)))
	if es != bG {
		bJ = 0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj + 1
	bJ = bI
ai:
	bK = bJ
aj:
	if bK == 0 {
		goto b
	}
	bL = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM + 1
	if bM == 4000 {
		goto ak
	}
	et = Fn4805(m)
	a = m.M
	eu = Fn3721(m, et, 1)
	a = m.M
	if eu == 0 {
		goto al
	}
ak:
	Fn95(m, l0)
	a = m.M
al:
	ev = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ev != 0 {
		v = 0
		goto f
	}
	bN = l0 + 8
	ew = *(*int32)(unsafe.Add(a, uint32(bN)))
	ex = Fn70(m, l0, 35)
	a = m.M
	if ex == 0 {
		goto s
	}
	ak = Fn412(m, l0)
	a = m.M
	if ak == 0 {
		goto s
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ey == 0 {
		v = ak
		goto f
	}
	ez = Fn4117(m)
	a = m.M
	if ez == 0 {
		v = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
am:
	v = 0
f:
	bO = l0 + 88
	eA = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = eA + -1
	if v == 0 {
		goto b
	}
	bP = 12
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eB = *(*int32)(unsafe.Add(a, uint32(l0+bP)))
	if bQ != eB {
		al = bQ
		goto an
	}
	eC = Fn64(m, l0)
	a = m.M
	if eC < 0 {
		goto ao
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = eD
an:
	eE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+al<<2)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if eG != bP {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
t:
	eH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eH == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	b = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = 0
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(bh))) = dO
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bl != d0 {
		ac = bl
		goto aq
	}
	d1 = Fn64(m, l0)
	a = m.M
	if d1 < 0 {
		goto ar
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = d2
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(d3+ac<<2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if d4 != 26 {
		bn = 0
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac + 1
	bn = bm
as:
	bo = bn
at:
	if bo == 0 {
		goto d
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ae+-1 < ad {
		u = ad
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = ae<<2 + d5 + -4
	bp = ae
au:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(bq+-4) < 3 {
		goto av
	}
	if bq != 0 {
		u = ag
		goto u
	}
av:
	br = bp + -1
	if 0 < br {
		af = af + -4
		bp = br
		goto au
	}
	u = ag
u:
	if u == 0 {
		b = ad
		goto a
	}
	ah = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bs = 20
	d7 = *(*int32)(unsafe.Add(a, uint32(u+bs)))
	d8 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+bs)))
	d = Fn4698(m, d9, 36)
	a = m.M
	if d == ah {
		goto aw
	}
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	*(*int32)(unsafe.Add(a, uint32(d+32))) = d8
	*(*int32)(unsafe.Add(a, uint32(d+28))) = d7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = D
	*(*int32)(unsafe.Add(a, uint32(d+20))) = E
	*(*int32)(unsafe.Add(a, uint32(d+12))) = d6
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(d+bt))) = ah
aw:
	if d == 0 {
		goto ax
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ea == 0 {
		b = d
		goto a
	}
ax:
	bu = 0
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(eb+88)))
	if bv == bu {
		bw = bu
		goto ay
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = ec
ay:
	if bw == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = 0
	goto at
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	fj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fj != 0 {
		b = g
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ct != fk {
		ax = ct
		goto az
	}
	fl = Fn64(m, l0)
	a = m.M
	if fl < 0 {
		goto aA
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = fm
az:
	fn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(fn+ax<<2)))
	fo = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fo != 25 {
		cv = 0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ax + 1
	cv = cu
aB:
	cw = cv
aC:
	if cw == 0 {
		goto c
	}
	cx = l0 + 88
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy + 1
	if cy == 4000 {
		goto aD
	}
	fp = Fn4805(m)
	a = m.M
	fq = Fn3721(m, fp, 1)
	a = m.M
	if fq == 0 {
		goto aE
	}
aD:
	Fn95(m, l0)
	a = m.M
aE:
	fr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fr != 0 {
		j = 0
		goto v
	}
	cz = l0 + 8
	fs = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = Fn437(m, l0)
	a = m.M
	if cA != 0 {
		j = cA
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fs
	j = 0
v:
	cB = l0 + 88
	ft = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ft + -1
	if j == 0 {
		goto c
	}
	cC = 12
	cD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fu = *(*int32)(unsafe.Add(a, uint32(l0+cC)))
	if cD != fu {
		ay = cD
		goto aF
	}
	fv = Fn64(m, l0)
	a = m.M
	if fv < 0 {
		goto aG
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = fw
aF:
	fx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+ay<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if fz != cC {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ay + 1
w:
	fA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fA != 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cE != fB {
		az = cE
		goto aH
	}
	fC = Fn64(m, l0)
	a = m.M
	if fC < 0 {
		goto aI
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = fD
aH:
	fE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(fE+az<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fF != 26 {
		cG = 0
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az + 1
	cG = cF
aJ:
	cH = cG
aK:
	if cH == 0 {
		goto c
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aB+-1 < aA {
		z = aA
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = aB<<2 + fG + -4
	cI = aB
aL:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(cJ+-4) < 3 {
		goto aM
	}
	if cJ != 0 {
		z = aD
		goto x
	}
aM:
	cK = cI + -1
	if 0 < cK {
		aC = aC + -4
		cI = cK
		goto aL
	}
	z = aD
x:
	if z == 0 {
		b = aA
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(z+24)))
	fI = *(*int32)(unsafe.Add(a, uint32(z+20)))
	if j != 0 {
		goto aN
	}
	o = 0
aO:
	fK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = Fn3442(m, o, fK)
	a = m.M
	if A == 0 {
		goto g
	}
	if o < 1 {
		goto g
	}
	cL = o & 3
	cM = 4
	cN = *(*int32)(unsafe.Add(a, uint32(j+cM)))
	if uint32(o) < uint32(cM) {
		cU = 0
		goto aP
	}
	cO = 0
	N = cO
	cP = cO
aQ:
	O = A + N
	cQ = 8
	P = cN + N
	fL = *(*int32)(unsafe.Add(a, uint32(P)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(O+cQ))) = fM
	cR = 12
	cS = 4
	fN = *(*int32)(unsafe.Add(a, uint32(P+cS)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(O+cR))) = fO
	cT = 16
	fP = *(*int32)(unsafe.Add(a, uint32(P+cQ)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(O+cT))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(P+cR)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(O+20))) = fS
	aE = cP + cS
	if o&2147483644 != aE {
		N = N + cT
		cP = aE
		goto aQ
	}
	if cL == 0 {
		goto g
	}
	cU = aE
aP:
	cV = cU << 2
	aF = cV + A + 8
	aG = cN + cV
	cW = cL
aR:
	fT = *(*int32)(unsafe.Add(a, uint32(aG)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = fU
	cX = 4
	cY = cW + -1
	if cY != 0 {
		aF = aF + cX
		aG = aG + cX
		cW = cY
		goto aR
	}
g:
	if A != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aS:
	if j != 0 {
		goto aT
	}
	p = 0
aU:
	fW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = Fn3450(m, p, fW)
	a = m.M
	if B == 0 {
		goto h
	}
	if p < 1 {
		goto h
	}
	cZ = p & 3
	c0 = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(j+c0)))
	if uint32(p) < uint32(c0) {
		c7 = 0
		goto aV
	}
	c2 = 0
	Q = c2
	c3 = c2
aW:
	R = B + Q
	c4 = 8
	S = c1 + Q
	fX = *(*int32)(unsafe.Add(a, uint32(S)))
	q = 4
	fY = *(*int32)(unsafe.Add(a, uint32(fX+q)))
	*(*int32)(unsafe.Add(a, uint32(R+c4))) = fY
	c5 = 12
	fZ = *(*int32)(unsafe.Add(a, uint32(S+q)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+q)))
	*(*int32)(unsafe.Add(a, uint32(R+c5))) = f0
	c6 = 16
	f1 = *(*int32)(unsafe.Add(a, uint32(S+c4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+q)))
	*(*int32)(unsafe.Add(a, uint32(R+c6))) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(S+c5)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+q)))
	*(*int32)(unsafe.Add(a, uint32(R+20))) = f4
	aH = c3 + q
	if p&2147483644 != aH {
		Q = Q + c6
		c3 = aH
		goto aW
	}
	if cZ == 0 {
		goto h
	}
	c7 = aH
aV:
	c8 = c7 << 2
	aI = c8 + B + 8
	aJ = c1 + c8
	c9 = cZ
aX:
	f5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = 4
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+aK)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = f6
	da = c9 + -1
	if da != 0 {
		aI = aI + aK
		aJ = aJ + aK
		c9 = da
		goto aX
	}
h:
	if B != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aY:
	db = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn4698(m, f7, 36)
	a = m.M
	if f == db {
		goto aZ
	}
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	*(*int32)(unsafe.Add(a, uint32(f+32))) = fH
	*(*int32)(unsafe.Add(a, uint32(f+28))) = fI
	*(*int32)(unsafe.Add(a, uint32(f+24))) = D
	*(*int32)(unsafe.Add(a, uint32(f+20))) = E
	*(*int32)(unsafe.Add(a, uint32(f+12))) = db
	*(*int32)(unsafe.Add(a, uint32(f+8))) = B
	*(*int32)(unsafe.Add(a, uint32(f+dc))) = A
aZ:
	if f == 0 {
		goto a0
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f8 == 0 {
		b = f
		goto a
	}
a0:
	dd = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	de = *(*int32)(unsafe.Add(a, uint32(f9+88)))
	if de == dd {
		df = dd
		goto a1
	}
	ga = *(*int32)(unsafe.Add(a, uint32(de+4)))
	df = ga
a1:
	if df == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bA = 0
	goto ad
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = 0
	goto aj
s:
	*(*int32)(unsafe.Add(a, uint32(bN))) = ew
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto t
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bR != eI {
		am = bR
		goto a2
	}
	eJ = Fn64(m, l0)
	a = m.M
	if eJ < 0 {
		goto a3
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = eK
a2:
	eL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(eL+am<<2)))
	eM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if eM != 26 {
		bT = 0
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am + 1
	bT = bS
a4:
	bU = bT
a5:
	if bU == 0 {
		goto b
	}
	bV = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if an+-1 < bV {
		w = bV
		goto y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = an<<2 + eN + -4
	bW = an
a6:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(bX+-4) < 3 {
		goto a7
	}
	if bX != 0 {
		w = ap
		goto y
	}
a7:
	bY = bW + -1
	if 0 < bY {
		ao = ao + -4
		bW = bY
		goto a6
	}
	w = ap
y:
	if w == 0 {
		b = g
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w+24)))
	eP = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if i != 0 {
		goto a8
	}
	k = 0
a9:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = Fn3442(m, k, eR)
	a = m.M
	if x == 0 {
		goto i
	}
	if k < 1 {
		goto i
	}
	bZ = k & 3
	b0 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(i+b0)))
	if uint32(k) < uint32(b0) {
		b8 = 0
		goto ba
	}
	b2 = 0
	G = b2
	b3 = b2
bb:
	H = x + G
	b4 = 8
	I = b1 + G
	eS = *(*int32)(unsafe.Add(a, uint32(I)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(H+b4))) = eT
	b5 = 12
	b6 = 4
	eU = *(*int32)(unsafe.Add(a, uint32(I+b6)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(H+b5))) = eV
	b7 = 16
	eW = *(*int32)(unsafe.Add(a, uint32(I+b4)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(H+b7))) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(I+b5)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(H+20))) = eZ
	aq = b3 + b6
	if k&2147483644 != aq {
		G = G + b7
		b3 = aq
		goto bb
	}
	if bZ == 0 {
		goto i
	}
	b8 = aq
ba:
	b9 = b8 << 2
	ar = b9 + x + 8
	as = b1 + b9
	ca = bZ
bc:
	e0 = *(*int32)(unsafe.Add(a, uint32(as)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = e1
	cb = 4
	cc = ca + -1
	if cc != 0 {
		ar = ar + cb
		as = as + cb
		ca = cc
		goto bc
	}
i:
	if x != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bd:
	if i != 0 {
		goto be
	}
	l = 0
bf:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn3450(m, l, e3)
	a = m.M
	if y == 0 {
		goto j
	}
	if l < 1 {
		goto j
	}
	cd = l & 3
	ce = 4
	cf = *(*int32)(unsafe.Add(a, uint32(i+ce)))
	if uint32(l) < uint32(ce) {
		cl = 0
		goto bg
	}
	cg = 0
	J = cg
	ch = cg
bh:
	K = y + J
	ci = 8
	L = cf + J
	e4 = *(*int32)(unsafe.Add(a, uint32(L)))
	n = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+n)))
	*(*int32)(unsafe.Add(a, uint32(K+ci))) = e5
	cj = 12
	e6 = *(*int32)(unsafe.Add(a, uint32(L+n)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+n)))
	*(*int32)(unsafe.Add(a, uint32(K+cj))) = e7
	ck = 16
	e8 = *(*int32)(unsafe.Add(a, uint32(L+ci)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+n)))
	*(*int32)(unsafe.Add(a, uint32(K+ck))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(L+cj)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+n)))
	*(*int32)(unsafe.Add(a, uint32(K+20))) = fb
	at = ch + n
	if l&2147483644 != at {
		J = J + ck
		ch = at
		goto bh
	}
	if cd == 0 {
		goto j
	}
	cl = at
bg:
	cm = cl << 2
	au = cm + y + 8
	av = cf + cm
	cn = cd
bi:
	fc = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 4
	fd = *(*int32)(unsafe.Add(a, uint32(fc+aw)))
	*(*int32)(unsafe.Add(a, uint32(au))) = fd
	co = cn + -1
	if co != 0 {
		au = au + aw
		av = av + aw
		cn = co
		goto bi
	}
j:
	if y != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bj:
	fe = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4698(m, ff, 36)
	a = m.M
	if e == 0 {
		goto bk
	}
	cp = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	*(*int32)(unsafe.Add(a, uint32(e+32))) = eO
	*(*int32)(unsafe.Add(a, uint32(e+28))) = eP
	*(*int32)(unsafe.Add(a, uint32(e+24))) = D
	*(*int32)(unsafe.Add(a, uint32(e+20))) = E
	*(*int32)(unsafe.Add(a, uint32(e+12))) = fe
	*(*int32)(unsafe.Add(a, uint32(e+8))) = y
	*(*int32)(unsafe.Add(a, uint32(e+cp))) = x
bk:
	if e == 0 {
		goto bl
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fg == 0 {
		b = e
		goto a
	}
bl:
	cq = 0
	fh = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(fh+88)))
	if cr == cq {
		cs = cq
		goto bm
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = fi
bm:
	if cs == 0 {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bU = 0
	goto a5
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	k = eQ
	goto a9
be:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)))
	l = e2
	goto bf
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	gb = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if gb == 0 {
		b = g
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gc != 0 {
		b = g
		goto a
	}
	Fn429(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	b = g
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cw = 0
	goto aC
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto w
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cH = 0
	goto aK
aN:
	fJ = *(*int32)(unsafe.Add(a, uint32(j)))
	o = fJ
	goto aO
aT:
	fV = *(*int32)(unsafe.Add(a, uint32(j)))
	p = fV
	goto aU
}
func Fn425(m *base.Module, l0 int32) int32 {
	a := m.M
	var ba, bb, v, P, bc, bd, eb, be, bf, bg, bh, ec, g, ed, h, ee int32
	var ef, eg, eh, bi, Q, R, bj, bk, ei, ej, ek, bl, bm, bn, el, bo int32
	var w, bp, em, bq, en, eo, ep, ak, eq, br, er, bs, bt, bu, bv, es int32
	var et, eu, al, ev, bw, ew, bx, by, am, an, ex, ao, bz, ap, bA, bB int32
	var x, aq, bC, ey, ez, eA, eB, eC, c, y, eD, bD, eE, bE, eF, bF int32
	var eG, bG, bH, eH, eI, eJ, bI, bJ, bK, eK, bL, z, bM, eL, bN, eM int32
	var eN, eO, ar, eP, bO, eQ, bP, bQ, bR, bS, bT, eR, eS, eT, as, eU int32
	var eV, eW, eX, bU, bV, eY, eZ, e0, at, e1, bW, e2, bX, bY, au, av int32
	var e3, aw, bZ, ax, b0, b1, A, b2, b3, e4, e5, e6, e7, e8, d, B int32
	var e9, b4, fa, b5, fb, b6, fc, b7, b8, fd, fe, ff, b9, ca, cb, fg int32
	var cc, C, cd, fh, ce, fi, fj, fk, ay, fl, cf, fm, cg, ch, k, ci int32
	var cj, fn, fo, fp, az, fq, fr, fs, ft, ck, cl, fu, fv, fw, aA, fx int32
	var cm, fy, cn, co, aB, aC, fz, aD, cp, aE, cq, cr, D, fA, fB, fC int32
	var n, fD, i, cs, ct, cu, cv, S, cw, T, cx, U, fE, fF, cy, cz int32
	var fG, fH, cA, fI, fJ, fK, fL, aF, cB, cC, aG, aH, cD, fM, fN, cE int32
	var cF, fO, o, fP, E, cG, cH, V, cI, W, cJ, X, fQ, F, fR, cK int32
	var fS, fT, aI, fU, fV, cL, fW, fX, aJ, cM, cN, aK, aL, cO, fY, aM int32
	var fZ, cP, f0, p, f1, G, cQ, cR, cS, cT, Y, cU, Z, cV, aa, f2 int32
	var q, f3, cW, f4, f5, cX, f6, f7, f8, f9, aN, cY, cZ, aO, aP, c0 int32
	var ga, aQ, gb, c1, gc, gd, ge, e, H, gf, c2, gg, c3, gh, c4, gi int32
	var c5, c6, gj, gk, gl, c7, c8, c9, gm, da, I, db, gn, dc, gp, gq int32
	var gr, aR, gs, dd, gt, de, df, dg, dh, di, gu, gv, gw, aS, gx, dj int32
	var gy, dk, dl, l, dm, dn, gz, gA, gB, aT, gC, gD, gE, gF, do, dp int32
	var gG, gH, gI, aU, gJ, dq, gK, dr, ds, dt, aV, gL, aW, du, aX, dv int32
	var dw, J, gM, gN, gO, r, gP, j, dx, dy, dz, dA, ab, dB, ac, dC int32
	var ad, gQ, gR, dD, dE, gS, gT, dF, gU, gV, gW, gX, aY, dG, dH, aZ int32
	var a0, dI, gY, gZ, dJ, dK, g0, s, g1, K, dL, dM, ae, dN, af, dO int32
	var ag, g2, L, g3, dP, g4, g5, a1, g6, g7, dQ, g8, g9, a2, dR, dS int32
	var a3, a4, dT, ha, a5, hb, dU, hc, t, hd, N, dV, dW, dX, dY, ah int32
	var dZ, ai, d0, aj, he, u, hf, d1, hg, hh, d2, hi, hj, hk, hl, a6 int32
	var d3, d4, a7, a8, d5, hm, a9, hn, d6, ho, hp, hq, f, O, hr, d7 int32
	var hs, d8, ht, d9, hu, hv, b, ea, hw int32
	ba = l0 + 88
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb + 1
	if bb == 4000 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto H
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = 0
	ed = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ed != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != ee {
		goto n
	}
	ef = Fn64(m, l0)
	a = m.M
	if -1 < ef {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	ea = l0 + 88
	hw = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = hw + -1
	return b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ec, 16915269)
	a = m.M
	goto m
H:
	P = m.G0
	bc = *(*int32)(unsafe.Add(a, uint32(v+788)))
	bd = 8192
	if uint32(bc+bd) < uint32(P) {
		bh = 0
		goto J
	}
	eb = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if eb != 0 {
		bf = 1
		bg = bc
		goto K
	}
	Fn3722(m, v)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(v+788)))
	bf = base.B2i32(uint32(P) <= uint32(be+bd))
	bg = be
K:
	bh = bf & base.B2i32(uint32(bg+-16384) <= uint32(P))
J:
	m.G0 = P
	if bh == 0 {
		goto m
	}
	goto l
n:
	eh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(eh+h<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(bi+16)))
	R = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	bj = l0 + 88
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk + 1
	if bk == 4000 {
		goto L
	}
	ei = Fn4805(m)
	a = m.M
	ej = Fn3721(m, ei, 1)
	a = m.M
	if ej == 0 {
		goto M
	}
L:
	Fn95(m, l0)
	a = m.M
M:
	ek = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ek != 0 {
		goto o
	}
	bl = l0 + 8
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = Fn426(m, l0)
	a = m.M
	if bn != 0 {
		w = bn
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	el = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if el != 0 {
		goto o
	}
	bo = Fn74(m, l0)
	a = m.M
	if bo != 0 {
		w = bo
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bm
o:
	w = 0
p:
	bp = l0 + 88
	em = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = em + -1
	if w == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	en = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bq != en {
		ak = bq
		goto N
	}
	eo = Fn64(m, l0)
	a = m.M
	if eo < 0 {
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = ep
N:
	eq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(eq+ak<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(br)))
	if er != 7 {
		bs = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	bs = br
P:
	bt = bs
Q:
	if bt == 0 {
		goto e
	}
	bu = 8
	bv = *(*int32)(unsafe.Add(a, uint32(l0+bu)))
	es = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bv != es {
		al = bv
		goto R
	}
	et = Fn64(m, l0)
	a = m.M
	if et < 0 {
		goto S
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = eu
R:
	ev = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(ev+al<<2)))
	ew = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ew != bu {
		bx = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
	bx = bw
T:
	by = bx
U:
	if by == 0 {
		goto e
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if an+-1 < am {
		x = am
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = an<<2 + ex + -4
	bz = an
V:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(bA+-4) < 3 {
		goto W
	}
	if bA != 0 {
		x = ap
		goto q
	}
W:
	bB = bz + -1
	if 0 < bB {
		ao = ao + -4
		bz = bB
		goto V
	}
	x = ap
q:
	if x == 0 {
		b = am
		goto a
	}
	aq = 0
	bC = 20
	ey = *(*int32)(unsafe.Add(a, uint32(x+bC)))
	ez = *(*int32)(unsafe.Add(a, uint32(x+24)))
	eA = *(*int32)(unsafe.Add(a, uint32(l0+bC)))
	if w != 0 {
		goto X
	}
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, eC, 16809579)
	a = m.M
	y = eB
r:
	if y == 0 {
		goto Y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eD == 0 {
		b = y
		goto a
	}
Y:
	bD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(eE+88)))
	if bE == bD {
		bF = bD
		goto Z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = eF
Z:
	if bF == 0 {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
I:
	eg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eg != 0 {
		b = g
		goto a
	}
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	eG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eG != 0 {
		b = g
		goto a
	}
	bG = l0 + 88
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH + 1
	if bH == 4000 {
		goto aa
	}
	eH = Fn4805(m)
	a = m.M
	eI = Fn3721(m, eH, 1)
	a = m.M
	if eI == 0 {
		goto ab
	}
aa:
	Fn95(m, l0)
	a = m.M
ab:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eJ != 0 {
		goto s
	}
	bI = l0 + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = Fn426(m, l0)
	a = m.M
	if bK != 0 {
		z = bK
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	eK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eK != 0 {
		goto s
	}
	bL = Fn74(m, l0)
	a = m.M
	if bL != 0 {
		z = bL
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bJ
s:
	z = 0
t:
	bM = l0 + 88
	eL = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = eL + -1
	if z == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bN != eM {
		ar = bN
		goto ac
	}
	eN = Fn64(m, l0)
	a = m.M
	if eN < 0 {
		goto ad
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = eO
ac:
	eP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(eP+ar<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if eQ != 7 {
		bP = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar + 1
	bP = bO
ae:
	bQ = bP
af:
	if bQ == 0 {
		goto c
	}
	bR = Fn431(m, l0)
	a = m.M
	if bR == 0 {
		goto c
	}
	bS = 12
	bT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eR = *(*int32)(unsafe.Add(a, uint32(l0+bS)))
	if bT != eR {
		as = bT
		goto ag
	}
	eS = Fn64(m, l0)
	a = m.M
	if eS < 0 {
		goto ah
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = eT
ag:
	eU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+as<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if eW != bS {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = as + 1
u:
	eX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eX == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	b = 0
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = 0
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = 0
	goto U
X:
	c = Fn4698(m, eA, 36)
	a = m.M
	if c == 0 {
		y = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ez
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ey
	*(*int32)(unsafe.Add(a, uint32(c+24))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+20))) = R
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
	y = c
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	fc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fc != 0 {
		b = g
		goto a
	}
	b7 = l0 + 88
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8 + 1
	if b8 == 4000 {
		goto aj
	}
	fd = Fn4805(m)
	a = m.M
	fe = Fn3721(m, fd, 1)
	a = m.M
	if fe == 0 {
		goto ak
	}
aj:
	Fn95(m, l0)
	a = m.M
ak:
	ff = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ff != 0 {
		goto v
	}
	b9 = l0 + 8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn426(m, l0)
	a = m.M
	if cb != 0 {
		C = cb
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	fg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fg != 0 {
		goto v
	}
	cc = Fn74(m, l0)
	a = m.M
	if cc != 0 {
		C = cc
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ca
v:
	C = 0
w:
	cd = l0 + 88
	fh = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = fh + -1
	if C == 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fi = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ce != fi {
		ay = ce
		goto al
	}
	fj = Fn64(m, l0)
	a = m.M
	if fj < 0 {
		goto am
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = fk
al:
	fl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(fl+ay<<2)))
	fm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fm != 7 {
		cg = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ay + 1
	cg = cf
an:
	ch = cg
ao:
	if ch == 0 {
		goto d
	}
	k = Fn432(m, l0)
	a = m.M
	if k == 0 {
		goto d
	}
	ci = 12
	cj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fn = *(*int32)(unsafe.Add(a, uint32(l0+ci)))
	if cj != fn {
		az = cj
		goto ap
	}
	fo = Fn64(m, l0)
	a = m.M
	if fo < 0 {
		goto aq
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = fp
ap:
	fq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+az<<2)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if fs != ci {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = az + 1
x:
	ft = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ft == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	b = 0
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bQ = 0
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto u
ai:
	bU = 8
	bV = *(*int32)(unsafe.Add(a, uint32(l0+bU)))
	eY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bV != eY {
		at = bV
		goto as
	}
	eZ = Fn64(m, l0)
	a = m.M
	if eZ < 0 {
		goto at
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = e0
as:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(e1+at<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if e2 != bU {
		bX = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = at + 1
	bX = bW
au:
	bY = bX
av:
	if bY == 0 {
		goto c
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if av+-1 < au {
		A = au
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = av<<2 + e3 + -4
	bZ = av
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(b0+-4) < 3 {
		goto ax
	}
	if b0 != 0 {
		A = ax
		goto y
	}
ax:
	b1 = bZ + -1
	if 0 < b1 {
		aw = aw + -4
		bZ = b1
		goto aw
	}
	A = ax
y:
	if A == 0 {
		b = au
		goto a
	}
	b2 = 0
	b3 = 20
	e4 = *(*int32)(unsafe.Add(a, uint32(A+b3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+b3)))
	if z != 0 {
		goto ay
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, e8, 16809579)
	a = m.M
	B = e7
z:
	if B == 0 {
		goto az
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e9 == 0 {
		b = B
		goto a
	}
az:
	b4 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*int32)(unsafe.Add(a, uint32(fa+88)))
	if b5 == b4 {
		b6 = b4
		goto aA
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	b6 = fb
aA:
	if b6 == 0 {
		b = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bY = 0
	goto av
ay:
	d = Fn4698(m, e6, 36)
	a = m.M
	if d == 0 {
		B = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int32)(unsafe.Add(a, uint32(d+32))) = e5
	*(*int32)(unsafe.Add(a, uint32(d+28))) = e4
	*(*int32)(unsafe.Add(a, uint32(d+24))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+20))) = R
	*(*int32)(unsafe.Add(a, uint32(d+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b2
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bR
	*(*int32)(unsafe.Add(a, uint32(d+4))) = z
	B = d
	goto z
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	gi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gi != 0 {
		b = g
		goto a
	}
	c5 = l0 + 88
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6 + 1
	if c6 == 4000 {
		goto aB
	}
	gj = Fn4805(m)
	a = m.M
	gk = Fn3721(m, gj, 1)
	a = m.M
	if gk == 0 {
		goto aC
	}
aB:
	Fn95(m, l0)
	a = m.M
aC:
	gl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gl != 0 {
		goto A
	}
	c7 = l0 + 8
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = Fn426(m, l0)
	a = m.M
	if c9 != 0 {
		I = c9
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	gm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gm != 0 {
		goto A
	}
	da = Fn74(m, l0)
	a = m.M
	if da != 0 {
		I = da
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c8
A:
	I = 0
B:
	db = l0 + 88
	gn = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = gn + -1
	if I == 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dc != gp {
		aR = dc
		goto aD
	}
	gq = Fn64(m, l0)
	a = m.M
	if gq < 0 {
		goto aE
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = gr
aD:
	gs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(gs+aR<<2)))
	gt = *(*int32)(unsafe.Add(a, uint32(dd)))
	if gt != 7 {
		de = 0
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aR + 1
	de = dd
aF:
	df = de
aG:
	if df == 0 {
		goto b
	}
	dg = Fn431(m, l0)
	a = m.M
	if dg == 0 {
		goto b
	}
	dh = 12
	di = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gu = *(*int32)(unsafe.Add(a, uint32(l0+dh)))
	if di != gu {
		aS = di
		goto aH
	}
	gv = Fn64(m, l0)
	a = m.M
	if gv < 0 {
		goto aI
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = gw
aH:
	gx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(gx+aS<<2)))
	gy = *(*int32)(unsafe.Add(a, uint32(dj)))
	if gy != dh {
		dk = 0
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS + 1
	dk = dj
aJ:
	dl = dk
aK:
	if dl == 0 {
		goto b
	}
	l = Fn432(m, l0)
	a = m.M
	if l == 0 {
		goto b
	}
	dm = 12
	dn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gz = *(*int32)(unsafe.Add(a, uint32(l0+dm)))
	if dn != gz {
		aT = dn
		goto aL
	}
	gA = Fn64(m, l0)
	a = m.M
	if gA < 0 {
		goto aM
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = gB
aL:
	gC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+aT<<2)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if gE != dm {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aT + 1
C:
	gF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gF != 0 {
		goto b
	}
	do = 8
	dp = *(*int32)(unsafe.Add(a, uint32(l0+do)))
	gG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dp != gG {
		aU = dp
		goto aN
	}
	gH = Fn64(m, l0)
	a = m.M
	if gH < 0 {
		goto aO
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = gI
aN:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(gJ+aU<<2)))
	gK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if gK != do {
		dr = 0
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aU + 1
	dr = dq
aP:
	ds = dr
aQ:
	if ds == 0 {
		goto b
	}
	dt = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aV+-1 < dt {
		J = dt
		goto D
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = aV<<2 + gL + -4
	du = aV
aR:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	dv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(dv+-4) < 3 {
		goto aS
	}
	if dv != 0 {
		J = aX
		goto D
	}
aS:
	dw = du + -1
	if 0 < dw {
		aW = aW + -4
		du = dw
		goto aR
	}
	J = aX
D:
	if J == 0 {
		b = g
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(J+24)))
	gN = *(*int32)(unsafe.Add(a, uint32(J+20)))
	if l != 0 {
		goto aT
	}
	r = 0
aU:
	gP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3442(m, r, gP)
	a = m.M
	if j == 0 {
		goto f
	}
	if r < 1 {
		goto f
	}
	dx = r & 3
	dy = 4
	dz = *(*int32)(unsafe.Add(a, uint32(l+dy)))
	if uint32(r) < uint32(dy) {
		dG = 0
		goto aV
	}
	dA = 0
	ab = dA
	dB = dA
aW:
	ac = j + ab
	dC = 8
	ad = dz + ab
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(ac+dC))) = gR
	dD = 12
	dE = 4
	gS = *(*int32)(unsafe.Add(a, uint32(ad+dE)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(ac+dD))) = gT
	dF = 16
	gU = *(*int32)(unsafe.Add(a, uint32(ad+dC)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(ac+dF))) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(ad+dD)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(ac+20))) = gX
	aY = dB + dE
	if r&2147483644 != aY {
		ab = ab + dF
		dB = aY
		goto aW
	}
	if dx == 0 {
		goto f
	}
	dG = aY
aV:
	dH = dG << 2
	aZ = dH + j + 8
	a0 = dz + dH
	dI = dx
aX:
	gY = *(*int32)(unsafe.Add(a, uint32(a0)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gZ
	dJ = 4
	dK = dI + -1
	if dK != 0 {
		aZ = aZ + dJ
		a0 = a0 + dJ
		dI = dK
		goto aX
	}
f:
	if j != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aY:
	if j != 0 {
		goto aZ
	}
	s = 0
a0:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	K = Fn3604(m, s, g1)
	a = m.M
	if K == 0 {
		goto g
	}
	if s < 1 {
		goto g
	}
	dL = s & 3
	if uint32(s) < 4 {
		dR = 0
		goto a1
	}
	dM = 0
	ae = dM
	dN = dM
a2:
	af = K + ae
	dO = 8
	ag = j + ae
	g2 = *(*int32)(unsafe.Add(a, uint32(ag+dO)))
	L = 4
	g3 = *(*int32)(unsafe.Add(a, uint32(g2+L)))
	*(*int32)(unsafe.Add(a, uint32(af+dO))) = g3
	dP = 12
	g4 = *(*int32)(unsafe.Add(a, uint32(ag+dP)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+L)))
	*(*int32)(unsafe.Add(a, uint32(af+dP))) = g5
	a1 = 16
	g6 = *(*int32)(unsafe.Add(a, uint32(ag+a1)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+L)))
	*(*int32)(unsafe.Add(a, uint32(af+a1))) = g7
	dQ = 20
	g8 = *(*int32)(unsafe.Add(a, uint32(ag+dQ)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+L)))
	*(*int32)(unsafe.Add(a, uint32(af+dQ))) = g9
	a2 = dN + L
	if s&2147483644 != a2 {
		ae = ae + a1
		dN = a2
		goto a2
	}
	if dL == 0 {
		goto g
	}
	dR = a2
a1:
	dS = dR<<2 + 8
	a3 = K + dS
	a4 = j + dS
	dT = dL
a3:
	ha = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 4
	hb = *(*int32)(unsafe.Add(a, uint32(ha+a5)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = hb
	dU = dT + -1
	if dU != 0 {
		a3 = a3 + a5
		a4 = a4 + a5
		dT = dU
		goto a3
	}
g:
	if K != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a4:
	if l != 0 {
		goto a5
	}
	t = 0
a6:
	hd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3450(m, t, hd)
	a = m.M
	if N == 0 {
		goto h
	}
	if t < 1 {
		goto h
	}
	dV = t & 3
	dW = 4
	dX = *(*int32)(unsafe.Add(a, uint32(l+dW)))
	if uint32(t) < uint32(dW) {
		d3 = 0
		goto a7
	}
	dY = 0
	ah = dY
	dZ = dY
a8:
	ai = N + ah
	d0 = 8
	aj = dX + ah
	he = *(*int32)(unsafe.Add(a, uint32(aj)))
	u = 4
	hf = *(*int32)(unsafe.Add(a, uint32(he+u)))
	*(*int32)(unsafe.Add(a, uint32(ai+d0))) = hf
	d1 = 12
	hg = *(*int32)(unsafe.Add(a, uint32(aj+u)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg+u)))
	*(*int32)(unsafe.Add(a, uint32(ai+d1))) = hh
	d2 = 16
	hi = *(*int32)(unsafe.Add(a, uint32(aj+d0)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+u)))
	*(*int32)(unsafe.Add(a, uint32(ai+d2))) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(aj+d1)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk+u)))
	*(*int32)(unsafe.Add(a, uint32(ai+20))) = hl
	a6 = dZ + u
	if t&2147483644 != a6 {
		ah = ah + d2
		dZ = a6
		goto a8
	}
	if dV == 0 {
		goto h
	}
	d3 = a6
a7:
	d4 = d3 << 2
	a7 = d4 + N + 8
	a8 = dX + d4
	d5 = dV
a9:
	hm = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = 4
	hn = *(*int32)(unsafe.Add(a, uint32(hm+a9)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = hn
	d6 = d5 + -1
	if d6 != 0 {
		a7 = a7 + a9
		a8 = a8 + a9
		d5 = d6
		goto a9
	}
h:
	if N != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
ba:
	ho = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if I != 0 {
		goto bb
	}
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, hq, 16809579)
	a = m.M
	O = hp
E:
	if O == 0 {
		goto bc
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hr == 0 {
		b = O
		goto a
	}
bc:
	d7 = 0
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = *(*int32)(unsafe.Add(a, uint32(hs+88)))
	if d8 == d7 {
		d9 = d7
		goto bd
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	d9 = ht
bd:
	if d9 == 0 {
		b = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ch = 0
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto x
ar:
	ck = 8
	cl = *(*int32)(unsafe.Add(a, uint32(l0+ck)))
	fu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cl != fu {
		aA = cl
		goto be
	}
	fv = Fn64(m, l0)
	a = m.M
	if fv < 0 {
		goto bf
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aA = fw
be:
	fx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(fx+aA<<2)))
	fy = *(*int32)(unsafe.Add(a, uint32(cm)))
	if fy != ck {
		cn = 0
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aA + 1
	cn = cm
bg:
	co = cn
bh:
	if co == 0 {
		goto d
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aC+-1 < aB {
		D = aB
		goto F
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = aC<<2 + fz + -4
	cp = aC
bi:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(cq+-4) < 3 {
		goto bj
	}
	if cq != 0 {
		D = aE
		goto F
	}
bj:
	cr = cp + -1
	if 0 < cr {
		aD = aD + -4
		cp = cr
		goto bi
	}
	D = aE
F:
	if D == 0 {
		b = aB
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(D+24)))
	fB = *(*int32)(unsafe.Add(a, uint32(D+20)))
	if k != 0 {
		goto bk
	}
	n = 0
bl:
	fD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn3442(m, n, fD)
	a = m.M
	if i == 0 {
		goto i
	}
	if n < 1 {
		goto i
	}
	cs = n & 3
	ct = 4
	cu = *(*int32)(unsafe.Add(a, uint32(k+ct)))
	if uint32(n) < uint32(ct) {
		cB = 0
		goto bm
	}
	cv = 0
	S = cv
	cw = cv
bn:
	T = i + S
	cx = 8
	U = cu + S
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(T+cx))) = fF
	cy = 12
	cz = 4
	fG = *(*int32)(unsafe.Add(a, uint32(U+cz)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(T+cy))) = fH
	cA = 16
	fI = *(*int32)(unsafe.Add(a, uint32(U+cx)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(T+cA))) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(U+cy)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(T+20))) = fL
	aF = cw + cz
	if n&2147483644 != aF {
		S = S + cA
		cw = aF
		goto bn
	}
	if cs == 0 {
		goto i
	}
	cB = aF
bm:
	cC = cB << 2
	aG = cC + i + 8
	aH = cu + cC
	cD = cs
bo:
	fM = *(*int32)(unsafe.Add(a, uint32(aH)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	cE = 4
	cF = cD + -1
	if cF != 0 {
		aG = aG + cE
		aH = aH + cE
		cD = cF
		goto bo
	}
i:
	if i != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bp:
	if i != 0 {
		goto bq
	}
	o = 0
br:
	fP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = Fn3604(m, o, fP)
	a = m.M
	if E == 0 {
		goto j
	}
	if o < 1 {
		goto j
	}
	cG = o & 3
	if uint32(o) < 4 {
		cM = 0
		goto bs
	}
	cH = 0
	V = cH
	cI = cH
bt:
	W = E + V
	cJ = 8
	X = i + V
	fQ = *(*int32)(unsafe.Add(a, uint32(X+cJ)))
	F = 4
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+F)))
	*(*int32)(unsafe.Add(a, uint32(W+cJ))) = fR
	cK = 12
	fS = *(*int32)(unsafe.Add(a, uint32(X+cK)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+F)))
	*(*int32)(unsafe.Add(a, uint32(W+cK))) = fT
	aI = 16
	fU = *(*int32)(unsafe.Add(a, uint32(X+aI)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+F)))
	*(*int32)(unsafe.Add(a, uint32(W+aI))) = fV
	cL = 20
	fW = *(*int32)(unsafe.Add(a, uint32(X+cL)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW+F)))
	*(*int32)(unsafe.Add(a, uint32(W+cL))) = fX
	aJ = cI + F
	if o&2147483644 != aJ {
		V = V + aI
		cI = aJ
		goto bt
	}
	if cG == 0 {
		goto j
	}
	cM = aJ
bs:
	cN = cM<<2 + 8
	aK = E + cN
	aL = i + cN
	cO = cG
bu:
	fY = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = 4
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+aM)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fZ
	cP = cO + -1
	if cP != 0 {
		aK = aK + aM
		aL = aL + aM
		cO = cP
		goto bu
	}
j:
	if E != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bv:
	if k != 0 {
		goto bw
	}
	p = 0
bx:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	G = Fn3450(m, p, f1)
	a = m.M
	if G == 0 {
		goto k
	}
	if p < 1 {
		goto k
	}
	cQ = p & 3
	cR = 4
	cS = *(*int32)(unsafe.Add(a, uint32(k+cR)))
	if uint32(p) < uint32(cR) {
		cY = 0
		goto by
	}
	cT = 0
	Y = cT
	cU = cT
bz:
	Z = G + Y
	cV = 8
	aa = cS + Y
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	q = 4
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+q)))
	*(*int32)(unsafe.Add(a, uint32(Z+cV))) = f3
	cW = 12
	f4 = *(*int32)(unsafe.Add(a, uint32(aa+q)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+q)))
	*(*int32)(unsafe.Add(a, uint32(Z+cW))) = f5
	cX = 16
	f6 = *(*int32)(unsafe.Add(a, uint32(aa+cV)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+q)))
	*(*int32)(unsafe.Add(a, uint32(Z+cX))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aa+cW)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+q)))
	*(*int32)(unsafe.Add(a, uint32(Z+20))) = f9
	aN = cU + q
	if p&2147483644 != aN {
		Y = Y + cX
		cU = aN
		goto bz
	}
	if cQ == 0 {
		goto k
	}
	cY = aN
by:
	cZ = cY << 2
	aO = cZ + G + 8
	aP = cS + cZ
	c0 = cQ
bA:
	ga = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = 4
	gb = *(*int32)(unsafe.Add(a, uint32(ga+aQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = gb
	c1 = c0 + -1
	if c1 != 0 {
		aO = aO + aQ
		aP = aP + aQ
		c0 = c1
		goto bA
	}
k:
	if G != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bB:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if C != 0 {
		goto bC
	}
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ge, 16809579)
	a = m.M
	H = gd
G:
	if H == 0 {
		goto bD
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gf == 0 {
		b = H
		goto a
	}
bD:
	c2 = 0
	gg = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = *(*int32)(unsafe.Add(a, uint32(gg+88)))
	if c3 == c2 {
		c4 = c2
		goto bE
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	c4 = gh
bE:
	if c4 == 0 {
		b = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	co = 0
	goto bh
bk:
	fC = *(*int32)(unsafe.Add(a, uint32(k)))
	n = fC
	goto bl
bq:
	fO = *(*int32)(unsafe.Add(a, uint32(i)))
	o = fO
	goto br
bw:
	f0 = *(*int32)(unsafe.Add(a, uint32(k)))
	p = f0
	goto bx
bC:
	e = Fn4698(m, gc, 36)
	a = m.M
	if e == 0 {
		H = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	*(*int32)(unsafe.Add(a, uint32(e+32))) = fA
	*(*int32)(unsafe.Add(a, uint32(e+28))) = fB
	*(*int32)(unsafe.Add(a, uint32(e+24))) = Q
	*(*int32)(unsafe.Add(a, uint32(e+20))) = R
	*(*int32)(unsafe.Add(a, uint32(e+16))) = G
	*(*int32)(unsafe.Add(a, uint32(e+12))) = E
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = C
	H = e
	goto G
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	hu = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if hu == 0 {
		b = g
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hv != 0 {
		b = g
		goto a
	}
	Fn433(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	b = g
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	df = 0
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dl = 0
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto C
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ds = 0
	goto aQ
aT:
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	r = gO
	goto aU
aZ:
	g0 = *(*int32)(unsafe.Add(a, uint32(j)))
	s = g0
	goto a0
a5:
	hc = *(*int32)(unsafe.Add(a, uint32(l)))
	t = hc
	goto a6
bb:
	f = Fn4698(m, ho, 36)
	a = m.M
	if f == 0 {
		O = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	*(*int32)(unsafe.Add(a, uint32(f+32))) = gM
	*(*int32)(unsafe.Add(a, uint32(f+28))) = gN
	*(*int32)(unsafe.Add(a, uint32(f+24))) = Q
	*(*int32)(unsafe.Add(a, uint32(f+20))) = R
	*(*int32)(unsafe.Add(a, uint32(f+16))) = N
	*(*int32)(unsafe.Add(a, uint32(f+12))) = K
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dg
	*(*int32)(unsafe.Add(a, uint32(f+4))) = I
	O = f
	goto E
}
func Fn428(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, q, i, j, k, l, r, s, n, t, o int32
	var d, p, u int32
	e = l0 + 88
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	if f == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto b
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if s != 0 {
		d = 0
		goto d
	}
	n = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	o = Fn437(m, l0)
	a = m.M
	if o != 0 {
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	d = 0
d:
	p = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u + -1
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, r, 16915269)
	a = m.M
	goto c
b:
	c = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(b+788)))
	h = 8192
	if uint32(g+h) < uint32(c) {
		l = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if q != 0 {
		j = 1
		k = g
		goto f
	}
	Fn3722(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b+788)))
	j = base.B2i32(uint32(c) <= uint32(i+h))
	k = i
f:
	l = j & base.B2i32(uint32(k+-16384) <= uint32(c))
e:
	m.G0 = c
	if l == 0 {
		goto c
	}
	goto a
	goto b
}
func Fn429(m *base.Module, l0 int32) {
	a := m.M
	var aR, g, w, x, c, h, y, z, aS, A, B, C, D, aT, aU, aV int32
	var E, n, aW, aX, aY, o, aZ, F, a0, G, H, I, J, d, i, K int32
	var L, a1, N, O, P, Q, a2, a3, R, S, a4, e, j, T, U, a5 int32
	var V, W, X, Y, a6, a7, Z, a8, aa, ab, a9, ac, ad, ba, bb, bc int32
	var p, bd, ae, be, af, q, ag, bf, bg, ah, ai, bh, bi, bj, aj, bk int32
	var bl, r, bm, bn, b, ak, bo, al, am, bp, bq, br, s, bs, an, bt int32
	var ao, ap, aq, ar, f, k, as, at, bu, au, av, aw, ax, bv, bw, bx int32
	var ay, by, az, aA, bz, bA, bB, t, bC, bD, bE, bF, aB, bG, bH, bI int32
	var u, bJ, aC, bK, aD, aE, aF, bL, bM, aG, bN, aH, bO, v, aI, aJ int32
	var aK, aL, bP, aM, bQ, aN, bR, aO, aP, aQ, bS, bT, l int32
	_ = bP
	aR = m.G0
	g = aR - 16
	m.G0 = g
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != 0 {
		goto p
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	l = aV
b:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = l + -1
	m.G0 = g + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aT, 16915269)
	a = m.M
	goto e
p:
	h = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(c+788)))
	z = 8192
	if uint32(y+z) < uint32(h) {
		D = 0
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aS != 0 {
		B = 1
		C = y
		goto s
	}
	Fn3722(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c+788)))
	B = base.B2i32(uint32(h) <= uint32(A+z))
	C = A
s:
	D = B & base.B2i32(uint32(C+-16384) <= uint32(h))
r:
	m.G0 = h
	if D == 0 {
		goto e
	}
	goto d
q:
	E = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != aW {
		o = n
		goto t
	}
	aX = Fn64(m, l0)
	a = m.M
	if aX < 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = aY
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(aZ+o<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a0 != 25 {
		G = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	G = F
v:
	H = G
w:
	if H == 0 {
		goto a
	}
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto x
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	bT = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	l = bT
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = 0
	goto w
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto h
	}
	R = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S == 4000 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto y
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a2, 16915269)
	a = m.M
	goto g
x:
	i = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(d+788)))
	L = 8192
	if uint32(K+L) < uint32(i) {
		Q = 0
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if a1 != 0 {
		O = 1
		P = K
		goto A
	}
	Fn3722(m, d)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d+788)))
	O = base.B2i32(uint32(i) <= uint32(N+L))
	P = N
A:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(i))
z:
	m.G0 = i
	if Q == 0 {
		goto g
	}
	goto f
h:
	aQ = l0 + 88
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bS + -1
	goto a
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		goto B
	}
	Z = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a4
C:
	ag = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bf + -1
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		goto a
	}
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	if ai == 4000 {
		goto D
	}
	bh = Fn4805(m)
	a = m.M
	bi = Fn3721(m, bh, 1)
	a = m.M
	if bi == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj != 0 {
		b = 0
		goto c
	}
	aj = l0 + 8
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	bl = Fn70(m, l0, 35)
	a = m.M
	if bl == 0 {
		goto l
	}
	r = Fn412(m, l0)
	a = m.M
	if r == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm == 0 {
		b = r
		goto c
	}
	bn = Fn4117(m)
	a = m.M
	if bn == 0 {
		b = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
F:
	b = 0
c:
	ak = l0 + 88
	bo = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bo + -1
	if b == 0 {
		goto a
	}
	al = 12
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	if am != bp {
		s = am
		goto G
	}
	bq = Fn64(m, l0)
	a = m.M
	if bq < 0 {
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = br
G:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bs+s<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	if bt != al {
		ao = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	ao = an
I:
	ap = ao
J:
	if ap == 0 {
		goto a
	}
	aq = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	if ar == 4000 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto K
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a6, 16915269)
	a = m.M
	goto j
y:
	j = m.G0
	T = *(*int32)(unsafe.Add(a, uint32(e+788)))
	U = 8192
	if uint32(T+U) < uint32(j) {
		Y = 0
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if a5 != 0 {
		W = 1
		X = T
		goto M
	}
	Fn3722(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e+788)))
	W = base.B2i32(uint32(j) <= uint32(V+U))
	X = V
M:
	Y = W & base.B2i32(uint32(X+-16384) <= uint32(j))
L:
	m.G0 = j
	if Y == 0 {
		goto j
	}
	goto i
B:
	aa = Fn437(m, l0)
	a = m.M
	ab = l0 + 88
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9 + -1
	if aa == 0 {
		goto k
	}
	ac = 12
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	if ad != ba {
		p = ad
		goto N
	}
	bb = Fn64(m, l0)
	a = m.M
	if bb < 0 {
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = bc
N:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bd+p<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if be != ac {
		af = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	af = ae
P:
	q = af
Q:
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	goto C
O:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
	goto Q
l:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = 0
	goto J
n:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		goto h
	}
	bx = Fn437(m, l0)
	a = m.M
	ay = l0 + 88
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = by + -1
	if bx == 0 {
		goto a
	}
	az = 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	if aA != bz {
		t = aA
		goto R
	}
	bA = Fn64(m, l0)
	a = m.M
	if bA < 0 {
		goto S
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bB
R:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+t<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE != az {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aB != bG {
		u = aB
		goto T
	}
	bH = Fn64(m, l0)
	a = m.M
	if bH < 0 {
		goto U
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bI
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ+u<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bK != 26 {
		aD = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	aD = aC
V:
	aE = aD
W:
	if aE == 0 {
		goto a
	}
	aF = 0
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	bM = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bO = m.G0
	v = bO - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aF
	aI = -5
	if aG == aI {
		goto X
	}
	aJ = aG + 1
Y:
	aK = -5
	if aH == aK {
		goto Z
	}
	aL = aH + 1
aa:
	bP = Fn89(m, l0, bL, bM, aJ, bN, aL, 16877335, aF)
	a = m.M
	m.G0 = v + 16
	aM = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*int32)(unsafe.Add(a, uint32(bQ+88)))
	if aN == aM {
		aO = aM
		goto ab
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = bR
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aO == 0 {
		l = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = aP
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bv, 16915269)
	a = m.M
	goto n
K:
	k = m.G0
	as = *(*int32)(unsafe.Add(a, uint32(f+788)))
	at = 8192
	if uint32(as+at) < uint32(k) {
		ax = 0
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if bu != 0 {
		av = 1
		aw = as
		goto ad
	}
	Fn3722(m, f)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f+788)))
	av = base.B2i32(uint32(k) <= uint32(au+at))
	aw = au
ad:
	ax = av & base.B2i32(uint32(aw+-16384) <= uint32(k))
ac:
	m.G0 = k
	if ax == 0 {
		goto n
	}
	goto m
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = 0
	goto W
X:
	aJ = aI
	goto Y
Z:
	aL = aK
	goto aa
}
func Fn431(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, X, j, q, Y, Z, a8, aa, ab, ac, ad, a9, ba, bb, ae, af int32
	var bc, k, r, ag, ah, bd, ai, aj, ak, al, be, bf, bg, y, am, z int32
	var l, s, an, ao, bh, ap, aq, ar, as, bi, bj, bk, A, bl, bm, bn int32
	var at, au, bo, bp, bq, B, br, av, bs, aw, ax, ay, C, az, n, aA int32
	var D, E, o, F, G, bt, aB, bu, aC, bv, aD, aE, bw, bx, p, aF int32
	var aG, aH, aI, by, bz, bA, H, bB, aJ, bC, aK, aL, aM, b, e, I int32
	var bD, bE, J, bF, K, f, bG, c, aN, aO, d, aP, t, u, bH, v int32
	var bI, bJ, bK, bL, aQ, bM, bN, aR, bO, L, aS, w, aT, aU, bP, bQ int32
	var aV, x, bR, bS, N, bT, bU, bV, g, bW, O, aW, h, P, Q, aX int32
	var bX, aY, bY, bZ, b0, b1, b2, aZ, a0, a1, b3, a2, b4, b5, i, b6 int32
	var R, b7, a3, b8, a4, b9, a5, a6, ca, cb, cc, a7, S, T, U, V int32
	_, _, _, _, _, _ = bm, bx, bE, bF, bG, cb
	W = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	if X == 4000 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	T = bb
g:
	U = 0
	V = T
h:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = V + -1
	return U
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a9, 16915269)
	a = m.M
	goto f
s:
	q = m.G0
	Y = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Z = 8192
	if uint32(Y+Z) < uint32(q) {
		ad = 0
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if a8 != 0 {
		ab = 1
		ac = Y
		goto v
	}
	Fn3722(m, j)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = base.B2i32(uint32(q) <= uint32(aa+Z))
	ac = aa
v:
	ad = ab & base.B2i32(uint32(ac+-16384) <= uint32(q))
u:
	m.G0 = q
	if ad == 0 {
		goto f
	}
	goto e
t:
	ae = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if af == 4000 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == 0 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = bg + -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bc
	T = S
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, be, 16915269)
	a = m.M
	goto j
w:
	r = m.G0
	ag = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ah = 8192
	if uint32(ag+ah) < uint32(r) {
		al = 0
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bd != 0 {
		aj = 1
		ak = ag
		goto z
	}
	Fn3722(m, k)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(k+788)))
	aj = base.B2i32(uint32(r) <= uint32(ai+ah))
	ak = ai
z:
	al = aj & base.B2i32(uint32(ak+-16384) <= uint32(r))
y:
	m.G0 = r
	if al == 0 {
		goto j
	}
	goto i
x:
	y = Fn408(m, l0)
	a = m.M
	am = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(am)))
	if y == 0 {
		a7 = z
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = z + 1
	if z == 4000 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != 0 {
		goto A
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	S = a7 + -1
	goto k
n:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2362(m, 4)
	a = m.M
	if A != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = Fn1132(m, bl)
	a = m.M
a:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a7 = cc + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bi, 16915269)
	a = m.M
	goto n
A:
	s = m.G0
	an = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ao = 8192
	if uint32(an+ao) < uint32(s) {
		as = 0
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bh != 0 {
		aq = 1
		ar = an
		goto D
	}
	Fn3722(m, l)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aq = base.B2i32(uint32(s) <= uint32(ap+ao))
	ar = ap
D:
	as = aq & base.B2i32(uint32(ar+-16384) <= uint32(s))
C:
	m.G0 = s
	if as == 0 {
		goto n
	}
	goto m
B:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		goto a
	}
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != bo {
		B = au
		goto E
	}
	bp = Fn64(m, l0)
	a = m.M
	if bp < 0 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bq
E:
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(br+B<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if bs != at {
		aw = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aw = av
G:
	ax = aw
H:
	if ax == 0 {
		goto o
	}
	ay = Fn408(m, l0)
	a = m.M
	if ay == 0 {
		goto o
	}
	C = 0
	az = 1
	n = A
	aA = ay
	D = C
	E = C
	o = az
	F = C
	G = az
I:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt == 0 {
		goto p
	}
	aB = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(bu+88)))
	if aC == aB {
		aD = aB
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bv
J:
	if aD == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, n)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I
	bD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto K
	}
	bE = Fn4137(m)
	a = m.M
	c = 0
c:
	if c == 0 {
		goto L
	}
	if b < 1 {
		goto q
	}
	aN = b & 3
	if uint32(b) < 4 {
		aS = 0
		goto M
	}
	aO = 0
	d = aO
	aP = aO
N:
	t = 4
	u = c + t
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	v = e + d
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bH+d))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bJ+d+t))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = 8
	bM = *(*int32)(unsafe.Add(a, uint32(v+aQ)))
	*(*int32)(unsafe.Add(a, uint32(bL+d+aQ))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = 12
	bO = *(*int32)(unsafe.Add(a, uint32(v+aR)))
	*(*int32)(unsafe.Add(a, uint32(bN+d+aR))) = bO
	L = aP + t
	if b&2147483644 != L {
		d = d + 16
		aP = L
		goto N
	}
	if aN == 0 {
		goto q
	}
	aS = L
M:
	w = aS << 2
	aT = aN
O:
	aU = 4
	bP = *(*int32)(unsafe.Add(a, uint32(c+aU)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(bP+w))) = bQ
	aV = aT + -1
	if aV != 0 {
		w = w + aU
		aT = aV
		goto O
	}
q:
	Fn2365(m, e)
	a = m.M
	x = l0 + 88
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + -1
	if c != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3603(m, 1, bS)
	a = m.M
	if N != 0 {
		goto Q
	}
	i = 0
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	R = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	if i == 0 {
		S = R
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		U = i
		V = R
		goto h
	}
	a3 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*int32)(unsafe.Add(a, uint32(b8+88)))
	if a4 == a3 {
		a5 = a3
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = b9
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if a5 == 0 {
		U = i
		V = a6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = a6
	goto g
o:
	b = 0
	e = A
	I = bk
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto H
p:
	if o+-1 == G {
		goto S
	}
	p = n
	aF = G
T:
	*(*int32)(unsafe.Add(a, uint32(p+F))) = aA
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = 12
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if aI != by {
		H = aI
		goto U
	}
	bz = Fn64(m, l0)
	a = m.M
	if bz < 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bB+H<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bC != aH {
		aK = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aK = aJ
W:
	aL = aK
X:
	if aL == 0 {
		b = o
		e = p
		I = aG
		goto b
	}
	aM = Fn408(m, l0)
	a = m.M
	if aM == 0 {
		b = o
		e = p
		I = aG
		goto b
	}
	n = p
	aA = aM
	D = D + 2
	E = E + 8
	o = o + 1
	F = F + 4
	G = aF
	goto I
S:
	aE = Fn2364(m, n, E)
	a = m.M
	if aE != 0 {
		p = aE
		aF = D
		goto T
	}
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = Fn1132(m, bw)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto X
L:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = Fn1132(m, ca)
	a = m.M
	goto a
K:
	if b != 0 {
		goto Y
	}
	J = 0
Z:
	if !(uint32(J) < 4294967284) {
		bF = Fn4137(m)
		a = m.M
		c = 0
		goto c
	}
	K = J + 12
	f = Fn4698(m, bD, K)
	a = m.M
	if f != 0 {
		goto aa
	}
	bG = Fn4137(m)
	a = m.M
	c = 0
	goto c
Y:
	J = b<<2 + -4
	goto Z
aa:
	if K == 0 {
		goto ab
	}
	base.MemoryFill(m, f, int32(0), K)
ab:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto c
P:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bU+1, bV)
	a = m.M
	if g != 0 {
		goto ac
	}
	i = 0
	goto d
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = y
	i = N
	goto d
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = y
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O < 2 {
		goto r
	}
	if O == 2 {
		a0 = 1
		goto ad
	}
	aW = O + -1
	h = 4
	P = 0
ae:
	Q = 4
	aX = g + Q
	bX = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = c + Q
	bY = *(*int32)(unsafe.Add(a, uint32(aY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bX+h))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+h)))
	*(*int32)(unsafe.Add(a, uint32(b0+h+Q))) = b2
	aZ = P + 2
	if aW&-2 != aZ {
		h = h + 8
		P = aZ
		goto ae
	}
	if aW&1 == 0 {
		goto r
	}
	a0 = P + 3
ad:
	a1 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	a2 = a0 << 2
	b4 = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+a2+-4)))
	*(*int32)(unsafe.Add(a, uint32(b3+a2))) = b5
r:
	i = g
	goto d
}
func Fn432(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, k, u, ae, af, bt, ag, ah, ai, aj, bu, B, C, bv, bw int32
	var l, v, ak, al, bx, am, an, ao, ap, by, bz, bA, aq, ar, bB, bC int32
	var bD, as, bE, at, bF, au, D, bG, bH, f, av, bI, aw, E, n, w int32
	var ax, ay, bJ, az, aA, aB, aC, bK, bL, aD, bM, aE, bN, F, bO, bP int32
	var bQ, bR, aF, aG, bS, bT, bU, G, bV, aH, bW, aI, aJ, aK, aL, bX int32
	var bY, bZ, aM, b0, aN, b1, aO, H, b2, b3, o, aP, b4, I, aQ, p int32
	var aR, J, K, q, L, N, b5, aS, b6, aT, b7, aU, b8, aV, b9, ca int32
	var cb, r, aW, aX, aY, aZ, cc, cd, ce, O, cf, a0, cg, a1, a2, a3 int32
	var a4, a5, ch, ci, cj, a6, ck, a7, cl, a8, P, cm, cn, s, a9, co int32
	var ba, cp, bb, b, g, Q, cq, cr, R, cs, S, h, ct, c, bc, bd int32
	var d, be, x, y, cu, z, cv, cw, cx, cy, bf, cz, cA, bg, cB, T int32
	var bh, A, bi, bj, cC, cD, bk, U, cE, cF, V, cG, cH, cI, i, cJ int32
	var W, bl, j, X, Y, bm, cK, bn, cL, cM, cN, cO, cP, bo, bp, bq int32
	var cQ, br, cR, cS, t, cT, bs, cU, cV, cW, e, Z, aa, ab int32
	_, _, _, _, _, _ = bP, ca, cr, cs, ct, cV
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	if ad == 4000 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv != 0 {
		aa = C
		ab = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C == 4000 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != 0 {
		goto x
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bu, 16915269)
	a = m.M
	goto m
w:
	u = m.G0
	ae = *(*int32)(unsafe.Add(a, uint32(k+788)))
	af = 8192
	if uint32(ae+af) < uint32(u) {
		aj = 0
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bt != 0 {
		ah = 1
		ai = ae
		goto z
	}
	Fn3722(m, k)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ah = base.B2i32(uint32(u) <= uint32(ag+af))
	ai = ag
z:
	aj = ah & base.B2i32(uint32(ai+-16384) <= uint32(u))
y:
	m.G0 = u
	if aj == 0 {
		goto m
	}
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + -1
	return ab
o:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz == 0 {
		goto A
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	Z = bA + -1
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bw
	aa = Z
	ab = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, by, 16915269)
	a = m.M
	goto o
x:
	v = m.G0
	ak = *(*int32)(unsafe.Add(a, uint32(l+788)))
	al = 8192
	if uint32(ak+al) < uint32(v) {
		ap = 0
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bx != 0 {
		an = 1
		ao = ak
		goto C
	}
	Fn3722(m, l)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l+788)))
	an = base.B2i32(uint32(v) <= uint32(am+al))
	ao = am
C:
	ap = an & base.B2i32(uint32(ao+-16384) <= uint32(v))
B:
	m.G0 = v
	if ap == 0 {
		goto o
	}
	goto n
A:
	aq = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	if ar == 4000 {
		goto D
	}
	bB = Fn4805(m)
	a = m.M
	bC = Fn3721(m, bB, 1)
	a = m.M
	if bC == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bD != 0 {
		f = 0
		goto c
	}
	as = l0 + 8
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	at = Fn74(m, l0)
	a = m.M
	if at == 0 {
		goto d
	}
	bF = Fn70(m, l0, 22)
	a = m.M
	if bF == 0 {
		goto d
	}
	au = Fn408(m, l0)
	a = m.M
	if au == 0 {
		goto d
	}
	D = Fn114(m, l0, at, au)
	a = m.M
	if D == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG == 0 {
		f = D
		goto c
	}
F:
	bH = Fn4117(m)
	a = m.M
	if bH == 0 {
		f = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
G:
	f = 0
c:
	av = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bI + -1
	aw = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(aw)))
	if f == 0 {
		e = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = E + 1
	if E == 4000 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto H
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(as))) = bE
	goto G
a:
	Z = e + -1
	goto p
r:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL == 0 {
		goto I
	}
	aD = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	e = aE
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bK, 16915269)
	a = m.M
	goto r
H:
	w = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ay = 8192
	if uint32(ax+ay) < uint32(w) {
		aC = 0
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bJ != 0 {
		aA = 1
		aB = ax
		goto K
	}
	Fn3722(m, n)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aA = base.B2i32(uint32(w) <= uint32(az+ay))
	aB = az
K:
	aC = aA & base.B2i32(uint32(aB+-16384) <= uint32(w))
J:
	m.G0 = w
	if aC == 0 {
		goto r
	}
	goto q
I:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn2362(m, 4)
	a = m.M
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		bO = *(*int32)(unsafe.Add(a, _consts[1]))
		bP = Fn1132(m, bO)
		a = m.M
		bQ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		e = bQ + -1
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR != 0 {
		goto L
	}
	aF = 12
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	if aG != bS {
		G = aG
		goto M
	}
	bT = Fn64(m, l0)
	a = m.M
	if bT < 0 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bU
M:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(bV+G<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bW != aF {
		aI = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aI = aH
O:
	aJ = aI
P:
	if aJ == 0 {
		goto s
	}
	aK = l0 + 88
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL + 1
	if aL == 4000 {
		goto Q
	}
	bX = Fn4805(m)
	a = m.M
	bY = Fn3721(m, bX, 1)
	a = m.M
	if bY == 0 {
		goto R
	}
Q:
	Fn95(m, l0)
	a = m.M
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		o = 0
		goto e
	}
	aM = l0 + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = Fn74(m, l0)
	a = m.M
	if aN == 0 {
		goto f
	}
	b1 = Fn70(m, l0, 22)
	a = m.M
	if b1 == 0 {
		goto f
	}
	aO = Fn408(m, l0)
	a = m.M
	if aO == 0 {
		goto f
	}
	H = Fn114(m, l0, aN, aO)
	a = m.M
	if H == 0 {
		goto S
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b2 == 0 {
		o = H
		goto e
	}
S:
	b3 = Fn4117(m)
	a = m.M
	if b3 == 0 {
		o = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
T:
	o = 0
e:
	aP = l0 + 88
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = b4 + -1
	if o == 0 {
		goto s
	}
	I = 0
	aQ = 1
	p = F
	aR = o
	J = I
	K = I
	q = aQ
	L = I
	N = aQ
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b5 == 0 {
		goto t
	}
	aS = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, uint32(b6+88)))
	if aT == aS {
		aU = aS
		goto V
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = b7
V:
	if aU == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, p)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	e = b8 + -1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	cq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto W
	}
	cr = Fn4137(m)
	a = m.M
	c = 0
h:
	if c == 0 {
		goto X
	}
	if b < 1 {
		goto u
	}
	bc = b & 3
	if uint32(b) < 4 {
		bh = 0
		goto Y
	}
	bd = 0
	d = bd
	be = bd
Z:
	x = 4
	y = c + x
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	z = g + d
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(cu+d))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	cx = *(*int32)(unsafe.Add(a, uint32(z+x)))
	*(*int32)(unsafe.Add(a, uint32(cw+d+x))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	bf = 8
	cz = *(*int32)(unsafe.Add(a, uint32(z+bf)))
	*(*int32)(unsafe.Add(a, uint32(cy+d+bf))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	bg = 12
	cB = *(*int32)(unsafe.Add(a, uint32(z+bg)))
	*(*int32)(unsafe.Add(a, uint32(cA+d+bg))) = cB
	T = be + x
	if b&2147483644 != T {
		d = d + 16
		be = T
		goto Z
	}
	if bc == 0 {
		goto u
	}
	bh = T
Y:
	A = bh << 2
	bi = bc
aa:
	bj = 4
	cC = *(*int32)(unsafe.Add(a, uint32(c+bj)))
	cD = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(cC+A))) = cD
	bk = bi + -1
	if bk != 0 {
		A = A + bj
		bi = bk
		goto aa
	}
u:
	Fn2365(m, g)
	a = m.M
	U = l0 + 88
	cE = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cE + -1
	if c != 0 {
		goto ab
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	V = Fn3603(m, 1, cF)
	a = m.M
	if V != 0 {
		goto ac
	}
	t = 0
i:
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	bs = cT + -1
	if t == 0 {
		Z = bs
		goto p
	}
	aa = bs
	ab = t
	goto b
s:
	b = 0
	g = F
	Q = bN
	goto g
L:
	ba = l0 + 88
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	e = bb
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aJ = 0
	goto P
f:
	*(*int32)(unsafe.Add(a, uint32(aM))) = b0
	goto T
t:
	if q+-1 == N {
		goto ad
	}
	r = p
	aW = N
ae:
	*(*int32)(unsafe.Add(a, uint32(r+L))) = aR
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aY = 12
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	if aZ != cc {
		O = aZ
		goto af
	}
	cd = Fn64(m, l0)
	a = m.M
	if cd < 0 {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = ce
af:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf+O<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cg != aY {
		a1 = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
	a1 = a0
ah:
	a2 = a1
ai:
	if a2 == 0 {
		b = q
		g = r
		Q = aX
		goto g
	}
	a3 = 1
	a4 = l0 + 88
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5 + a3
	if a5 == 4000 {
		goto aj
	}
	ch = Fn4805(m)
	a = m.M
	ci = Fn3721(m, ch, 1)
	a = m.M
	if ci == 0 {
		goto ak
	}
aj:
	Fn95(m, l0)
	a = m.M
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		s = 0
		goto j
	}
	a6 = l0 + 8
	ck = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = Fn74(m, l0)
	a = m.M
	if a7 == 0 {
		goto k
	}
	cl = Fn70(m, l0, 22)
	a = m.M
	if cl == 0 {
		goto k
	}
	a8 = Fn408(m, l0)
	a = m.M
	if a8 == 0 {
		goto k
	}
	P = Fn114(m, l0, a7, a8)
	a = m.M
	if P == 0 {
		goto al
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm == 0 {
		s = P
		goto j
	}
al:
	cn = Fn4117(m)
	a = m.M
	if cn == 0 {
		s = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
am:
	s = 0
j:
	a9 = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = co + -1
	if s == 0 {
		b = q
		g = r
		Q = aX
		goto g
	}
	p = r
	aR = s
	J = J + 2
	K = K + 8
	q = q + a3
	L = L + 4
	N = aW
	goto U
ad:
	aV = Fn2364(m, p, K)
	a = m.M
	if aV != 0 {
		r = aV
		aW = J
		goto ae
	}
	Fn2365(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = Fn1132(m, b9)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	e = cb + -1
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a2 = 0
	goto ai
k:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ck
	goto am
X:
	Fn2365(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = Fn1132(m, cU)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	e = cW + -1
	goto a
W:
	if b != 0 {
		goto an
	}
	R = 0
ao:
	if !(uint32(R) < 4294967284) {
		cs = Fn4137(m)
		a = m.M
		c = 0
		goto h
	}
	S = R + 12
	h = Fn4698(m, cq, S)
	a = m.M
	if h != 0 {
		goto ap
	}
	ct = Fn4137(m)
	a = m.M
	c = 0
	goto h
an:
	R = b<<2 + -4
	goto ao
ap:
	if S == 0 {
		goto aq
	}
	base.MemoryFill(m, h, int32(0), S)
aq:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	c = h
	goto h
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn3603(m, cH+1, cI)
	a = m.M
	if i != 0 {
		goto ar
	}
	t = 0
	goto i
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(V+4)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = f
	t = V
	goto i
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = f
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W < 2 {
		goto v
	}
	if W == 2 {
		bp = 1
		goto as
	}
	bl = W + -1
	j = 4
	X = 0
at:
	Y = 4
	bm = i + Y
	cK = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = c + Y
	cL = *(*int32)(unsafe.Add(a, uint32(bn)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+j+-4)))
	*(*int32)(unsafe.Add(a, uint32(cK+j))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(bm)))
	cO = *(*int32)(unsafe.Add(a, uint32(bn)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+j)))
	*(*int32)(unsafe.Add(a, uint32(cN+j+Y))) = cP
	bo = X + 2
	if bl&-2 != bo {
		j = j + 8
		X = bo
		goto at
	}
	if bl&1 == 0 {
		goto v
	}
	bp = X + 3
as:
	bq = 4
	cQ = *(*int32)(unsafe.Add(a, uint32(i+bq)))
	br = bp << 2
	cR = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+br+-4)))
	*(*int32)(unsafe.Add(a, uint32(cQ+br))) = cS
v:
	t = i
	goto i
}
func Fn433(m *base.Module, l0 int32) {
	a := m.M
	var aG, g, v, w, c, h, x, y, aH, z, A, B, C, aI, aJ, aK int32
	var aL, D, E, aM, aN, aO, F, G, H, aP, I, l, J, aQ, aR, K int32
	var aS, aT, aU, n, aV, L, aW, N, O, P, o, d, i, Q, R, aX int32
	var S, T, U, V, aY, W, p, aZ, e, j, X, Y, a0, Z, aa, ab int32
	var ac, a1, a2, ad, a3, ae, a4, af, ag, ah, a5, a6, a7, q, a8, ai int32
	var a9, aj, r, ak, ba, bb, bc, al, am, bd, be, bf, s, bg, an, bh int32
	var ao, ap, b, bi, aq, bj, ar, bk, as, bl, t, bm, bn, bo, bp, bq int32
	var br, bs, at, bt, au, bu, bv, bw, bx, av, by, bz, aw, ax, bA, u int32
	var ay, az, aA, aB, bB, aC, bC, aD, bD, aE, aF, bE, f, k int32
	_ = bB
	aG = m.G0
	g = aG - 16
	m.G0 = g
	v = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	if w == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = aK
c:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = k + -1
	m.G0 = g + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aI, 16915269)
	a = m.M
	goto e
n:
	h = m.G0
	x = *(*int32)(unsafe.Add(a, uint32(c+788)))
	y = 8192
	if uint32(x+y) < uint32(h) {
		C = 0
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aH != 0 {
		A = 1
		B = x
		goto q
	}
	Fn3722(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = base.B2i32(uint32(h) <= uint32(z+y))
	B = z
q:
	C = A & base.B2i32(uint32(B+-16384) <= uint32(h))
p:
	m.G0 = h
	if C == 0 {
		goto e
	}
	goto d
o:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto r
	}
	aM = Fn4805(m)
	a = m.M
	aN = Fn3721(m, aM, 1)
	a = m.M
	if aN == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto f
	}
	F = l0 + 8
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = Fn426(m, l0)
	a = m.M
	if H != 0 {
		l = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto f
	}
	I = Fn74(m, l0)
	a = m.M
	if I != 0 {
		l = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G
f:
	l = 0
g:
	J = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + -1
	if l != 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = aR
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aL
	k = f
	goto c
t:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != aS {
		n = K
		goto u
	}
	aT = Fn64(m, l0)
	a = m.M
	if aT < 0 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aU
u:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aV+n<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if aW != 7 {
		N = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	N = L
w:
	O = N
x:
	P = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	if O == 0 {
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = o + 1
	if o == 4000 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto y
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = 0
	goto x
i:
	W = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ == 0 {
		goto z
	}
	f = p + -1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aY, 16915269)
	a = m.M
	goto i
y:
	i = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(d+788)))
	R = 8192
	if uint32(Q+R) < uint32(i) {
		V = 0
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if aX != 0 {
		T = 1
		U = Q
		goto B
	}
	Fn3722(m, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d+788)))
	T = base.B2i32(uint32(i) <= uint32(S+R))
	U = S
B:
	V = T & base.B2i32(uint32(U+-16384) <= uint32(i))
A:
	m.G0 = i
	if V == 0 {
		goto i
	}
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(W))) = p + 1
	if p == 4000 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto C
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto D
	}
	ad = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + -1
b:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = bE + -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a1, 16915269)
	a = m.M
	goto k
C:
	j = m.G0
	X = *(*int32)(unsafe.Add(a, uint32(e+788)))
	Y = 8192
	if uint32(X+Y) < uint32(j) {
		ac = 0
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if a0 != 0 {
		aa = 1
		ab = X
		goto F
	}
	Fn3722(m, e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	aa = base.B2i32(uint32(j) <= uint32(Z+Y))
	ab = Z
F:
	ac = aa & base.B2i32(uint32(ab+-16384) <= uint32(j))
E:
	m.G0 = j
	if ac == 0 {
		goto k
	}
	goto j
D:
	ae = l0 + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = Fn431(m, l0)
	a = m.M
	if af == 0 {
		goto l
	}
	ag = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if ah != a5 {
		q = ah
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
	ai = *(*int32)(unsafe.Add(a, uint32(a8+q<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a9 != ag {
		aj = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	aj = ai
I:
	r = aj
J:
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = af
K:
	ak = l0 + 88
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba + -1
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb != 0 {
		goto b
	}
	bc = Fn432(m, l0)
	a = m.M
	if bc == 0 {
		goto b
	}
	al = 12
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	if am != bd {
		s = am
		goto L
	}
	be = Fn64(m, l0)
	a = m.M
	if be < 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = bf
L:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bg+s<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	if bh != al {
		ao = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	ao = an
N:
	ap = ao
O:
	if ap == 0 {
		goto b
	}
	b = Fn431(m, l0)
	a = m.M
	if b == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi == 0 {
		goto m
	}
	aq = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if ar == aq {
		as = aq
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = bk
P:
	if as == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = bl + -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = 0
	goto O
m:
	t = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bm + -1
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	br = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	at = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	if b != 0 {
		goto Q
	}
	au = -1
R:
	bu = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+au<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	if b != 0 {
		goto S
	}
	av = -1
T:
	by = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+av<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(bz+32)))
	ax = 0
	bA = m.G0
	u = bA - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	ay = -5
	if at == ay {
		goto U
	}
	az = at + 1
V:
	aA = -5
	if aw == aA {
		goto W
	}
	aB = aw + 1
X:
	bB = Fn89(m, l0, bn, bq, az, bw, aB, 16834743, ax)
	a = m.M
	m.G0 = u + 16
	aC = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aD == aC {
		aE = aC
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = bD
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if aE == 0 {
		k = aF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = aF
	goto c
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	au = bt + -1
	goto R
S:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	av = bx + -1
	goto T
U:
	az = ay
	goto V
W:
	aB = aA
	goto X
}
func Fn437(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, P, i, o, Q, R, aT, S, T, U, V, aU, W, aV, X, aW int32
	var v, Y, Z, j, p, aa, ab, aX, ac, ad, ae, af, aY, aZ, a0, w int32
	var a1, a2, a3, ag, ah, a4, a5, a6, x, a7, ai, a8, aj, ak, al, y int32
	var am, k, an, z, A, l, B, C, a9, ao, ba, ap, bb, aq, ar, bc int32
	var bd, n, as, at, au, av, be, bf, bg, D, bh, aw, bi, ax, ay, az int32
	var e, E, b, bj, bk, F, bl, G, f, bm, c, aA, aB, d, aC, q int32
	var r, bn, s, bo, bp, bq, br, aD, bs, bt, aE, bu, H, aF, t, aG int32
	var aH, bv, bw, aI, aJ, bx, by, I, bz, bA, bB, g, bC, J, aK, h int32
	var K, L, aL, bD, aM, bE, bF, bG, bH, bI, aN, aO, aP, bJ, aQ, bK int32
	var bL, u, bM, bN, aR, bO, N, aS, bP int32
	_, _, _, _, _, _ = a2, bd, bk, bl, bm, bN
	O = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		N = W
		goto b
	}
	X = l0 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	v = Fn438(m, l0)
	a = m.M
	if v == 0 {
		goto h
	}
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	if Z == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto p
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aU, 16915269)
	a = m.M
	goto g
o:
	o = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = 8192
	if uint32(Q+R) < uint32(o) {
		V = 0
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aT != 0 {
		T = 1
		U = Q
		goto r
	}
	Fn3722(m, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = base.B2i32(uint32(o) <= uint32(S+R))
	U = S
r:
	V = T & base.B2i32(uint32(U+-16384) <= uint32(o))
q:
	m.G0 = o
	if V == 0 {
		goto g
	}
	goto f
b:
	aS = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP + -1
	return N
h:
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	N = W
	goto b
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2362(m, 4)
	a = m.M
	if w != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = Fn1132(m, a1)
	a = m.M
a:
	aR = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aY, 16915269)
	a = m.M
	goto j
p:
	p = m.G0
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = 8192
	if uint32(aa+ab) < uint32(p) {
		af = 0
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aX != 0 {
		ad = 1
		ae = aa
		goto u
	}
	Fn3722(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ad = base.B2i32(uint32(p) <= uint32(ac+ab))
	ae = ac
u:
	af = ad & base.B2i32(uint32(ae+-16384) <= uint32(p))
t:
	m.G0 = p
	if af == 0 {
		goto j
	}
	goto i
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto a
	}
	ag = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if ah != a4 {
		x = ah
		goto v
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = a6
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a7+x<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a8 != ag {
		aj = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aj = ai
x:
	ak = aj
y:
	if ak == 0 {
		goto k
	}
	al = Fn438(m, l0)
	a = m.M
	if al == 0 {
		goto k
	}
	y = 0
	am = 1
	k = w
	an = al
	z = y
	A = y
	l = am
	B = y
	C = am
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		goto l
	}
	ao = 0
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ap == ao {
		aq = ao
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bb
A:
	if aq == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, k)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto B
	}
	bk = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto C
	}
	if b < 1 {
		goto m
	}
	aA = b & 3
	if uint32(b) < 4 {
		aF = 0
		goto D
	}
	aB = 0
	d = aB
	aC = aB
E:
	q = 4
	r = c + q
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	s = e + d
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bn+d))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bp+d+q))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = 8
	bs = *(*int32)(unsafe.Add(a, uint32(s+aD)))
	*(*int32)(unsafe.Add(a, uint32(br+d+aD))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = 12
	bu = *(*int32)(unsafe.Add(a, uint32(s+aE)))
	*(*int32)(unsafe.Add(a, uint32(bt+d+aE))) = bu
	H = aC + q
	if b&2147483644 != H {
		d = d + 16
		aC = H
		goto E
	}
	if aA == 0 {
		goto m
	}
	aF = H
D:
	t = aF << 2
	aG = aA
F:
	aH = 4
	bv = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(bv+t))) = bw
	aI = aG + -1
	if aI != 0 {
		t = t + aH
		aG = aI
		goto F
	}
m:
	Fn2365(m, e)
	a = m.M
	aJ = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + -1
	if c != 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = Fn3603(m, 1, by)
	a = m.M
	if I != 0 {
		goto H
	}
	u = 0
e:
	N = u
	goto b
k:
	e = w
	E = a0
	b = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto y
l:
	if l+-1 == C {
		goto I
	}
	n = k
	as = C
J:
	*(*int32)(unsafe.Add(a, uint32(n+B))) = an
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = 12
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if av != be {
		D = av
		goto K
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bg
K:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(bh+D<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bi != au {
		ax = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	ax = aw
M:
	ay = ax
N:
	if ay == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	az = Fn438(m, l0)
	a = m.M
	if az == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	k = n
	an = az
	z = z + 2
	A = A + 8
	l = l + 1
	B = B + 4
	C = as
	goto z
I:
	ar = Fn2364(m, k, A)
	a = m.M
	if ar != 0 {
		n = ar
		as = z
		goto J
	}
	Fn2365(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = Fn1132(m, bc)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto N
C:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = Fn1132(m, bM)
	a = m.M
	goto a
B:
	if b != 0 {
		goto O
	}
	F = 0
P:
	if !(uint32(F) < 4294967284) {
		bl = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	G = F + 12
	f = Fn4698(m, bj, G)
	a = m.M
	if f != 0 {
		goto Q
	}
	bm = Fn4137(m)
	a = m.M
	c = 0
	goto d
O:
	F = b<<2 + -4
	goto P
Q:
	if G == 0 {
		goto R
	}
	base.MemoryFill(m, f, int32(0), G)
R:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bA+1, bB)
	a = m.M
	if g != 0 {
		goto S
	}
	u = 0
	goto e
H:
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = v
	u = I
	goto e
S:
	bC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = v
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J < 2 {
		goto n
	}
	if J == 2 {
		aO = 1
		goto T
	}
	aK = J + -1
	h = 4
	K = 0
U:
	L = 4
	aL = g + L
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = c + L
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bD+h))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(aL)))
	bH = *(*int32)(unsafe.Add(a, uint32(aM)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+h)))
	*(*int32)(unsafe.Add(a, uint32(bG+h+L))) = bI
	aN = K + 2
	if aK&-2 != aN {
		h = h + 8
		K = aN
		goto U
	}
	if aK&1 == 0 {
		goto n
	}
	aO = K + 3
T:
	aP = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(g+aP)))
	aQ = aO << 2
	bK = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+aQ+-4)))
	*(*int32)(unsafe.Add(a, uint32(bJ+aQ))) = bL
n:
	u = g
	goto e
}
func Fn438(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, j, s, ae, af, bO, ag, ah, ai, aj, bP, bQ, ak, al, bR int32
	var k, t, am, an, bS, ao, ap, aq, ar, bT, bU, as, at, bV, l, u int32
	var au, av, bW, aw, ax, ay, az, bX, bY, f, bZ, b0, b1, b2, aA, B int32
	var C, aB, aC, b3, b4, b5, n, b6, b7, b8, b9, aD, aE, aF, aG, ca int32
	var cb, aH, D, aI, cc, cd, ce, E, cf, cg, ch, ci, aJ, F, aK, cj int32
	var ck, cl, G, cm, cn, g, aL, co, cp, cq, aM, aN, cr, cs, o, ct int32
	var v, cu, cv, cw, cx, aO, aP, aQ, aR, cy, aS, H, aT, cz, cA, cB int32
	var I, cC, cD, cE, aU, cF, aV, J, aW, cG, cH, cI, K, cJ, cK, b int32
	var aX, cL, cM, cN, aY, cO, aZ, cP, cQ, cR, L, cS, a0, cT, a1, a2 int32
	var a3, N, cU, O, a4, P, a5, a6, p, a7, cV, cW, cX, c, w, cY int32
	var a8, cZ, a9, c0, ba, c1, bb, c2, c3, c4, Q, c5, bc, c6, bd, be int32
	var bf, R, c7, S, bg, T, bh, bi, q, bj, c8, c9, da, d, x, db int32
	var bk, dc, bl, dd, bm, de, bn, df, dg, dh, U, di, bo, dj, bp, bq int32
	var br, V, dk, W, bs, X, bt, bu, r, bv, dl, dm, dn, e, y, do int32
	var bw, dp, bx, dq, by, bz, dr, bA, h, ds, z, bB, dt, Y, bC, du int32
	var bD, dv, Z, aa, bE, dw, dx, dy, ab, dz, bF, dA, bG, bH, bI, dB int32
	var i, dC, bJ, dD, bK, dE, bL, dF, bM, A, bN, dG int32
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	if ad == 4000 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto D
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		A = 0
		goto f
	}
	ak = l0 + 88
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if al == 4000 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bP, 16915269)
	a = m.M
	goto m
D:
	s = m.G0
	ae = *(*int32)(unsafe.Add(a, uint32(j+788)))
	af = 8192
	if uint32(ae+af) < uint32(s) {
		aj = 0
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if bO != 0 {
		ah = 1
		ai = ae
		goto G
	}
	Fn3722(m, j)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ah = base.B2i32(uint32(s) <= uint32(ag+af))
	ai = ag
G:
	aj = ah & base.B2i32(uint32(ai+-16384) <= uint32(s))
F:
	m.G0 = s
	if aj == 0 {
		goto m
	}
	goto l
f:
	bN = l0 + 88
	dG = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dG + -1
	return A
o:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU != 0 {
		goto p
	}
	as = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if at == 4000 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != 0 {
		goto H
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bT, 16915269)
	a = m.M
	goto o
E:
	t = m.G0
	am = *(*int32)(unsafe.Add(a, uint32(k+788)))
	an = 8192
	if uint32(am+an) < uint32(t) {
		ar = 0
		goto I
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bS != 0 {
		ap = 1
		aq = am
		goto J
	}
	Fn3722(m, k)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ap = base.B2i32(uint32(t) <= uint32(ao+an))
	aq = ao
J:
	ar = ap & base.B2i32(uint32(aq+-16384) <= uint32(t))
I:
	m.G0 = t
	if ar == 0 {
		goto o
	}
	goto n
r:
	A = 0
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bR
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bM + -1
	goto h
p:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bM = dF
	goto s
t:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bY != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != bZ {
		goto K
	}
	b0 = Fn64(m, l0)
	a = m.M
	if b0 < 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b1 != 0 {
		goto a
	}
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(b2+f<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	C = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	aB = l0 + 88
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + 1
	if aC == 4000 {
		goto L
	}
	b3 = Fn4805(m)
	a = m.M
	b4 = Fn3721(m, b3, 1)
	a = m.M
	if b4 == 0 {
		goto M
	}
L:
	Fn95(m, l0)
	a = m.M
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b5 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != b6 {
		goto u
	}
	b7 = Fn64(m, l0)
	a = m.M
	if -1 < b7 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	g = 0
e:
	aL = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = co + -1
	if g == 0 {
		goto O
	}
	cp = Fn66(m, 0, 35, l0)
	a = m.M
	if cp != 0 {
		h = g
		goto d
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	cq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cq != 0 {
		goto a
	}
	aM = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + 1
	if aN == 4000 {
		goto P
	}
	cr = Fn4805(m)
	a = m.M
	cs = Fn3721(m, cr, 1)
	a = m.M
	if cs == 0 {
		goto Q
	}
P:
	Fn95(m, l0)
	a = m.M
Q:
	o = 0
	ct = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ct != 0 {
		b = o
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != cu {
		goto v
	}
	cv = Fn64(m, l0)
	a = m.M
	if -1 < cv {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
i:
	b = 0
c:
	aX = l0 + 88
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cL + -1
	if b != 0 {
		h = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	cM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cM != 0 {
		goto a
	}
	cN = Fn66(m, 1, 20, l0)
	a = m.M
	if cN == 0 {
		goto S
	}
	aY = Fn249(m, l0)
	a = m.M
	if aY != 0 {
		h = aY
		goto d
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	cO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cO != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aZ != cP {
		L = aZ
		goto T
	}
	cQ = Fn64(m, l0)
	a = m.M
	if cQ < 0 {
		goto U
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = cR
T:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cS+L<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cT != 628 {
		a1 = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	a1 = a0
V:
	a2 = a1
W:
	if a2 == 0 {
		goto X
	}
	a3 = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if N+-1 < a3 {
		p = a3
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = N<<2 + cU + -4
	a4 = N
Y:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(a5+-4) < 3 {
		goto Z
	}
	if a5 != 0 {
		p = P
		goto w
	}
Z:
	a6 = a4 + -1
	if 0 < a6 {
		O = O + -4
		a4 = a6
		goto Y
	}
	p = P
w:
	if p == 0 {
		goto a
	}
	a7 = 20
	cV = *(*int32)(unsafe.Add(a, uint32(p+a7)))
	cW = *(*int32)(unsafe.Add(a, uint32(p+24)))
	cX = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	c = Fn4698(m, cX, 36)
	a = m.M
	if c != 0 {
		goto aa
	}
	w = 0
ab:
	if w == 0 {
		goto ac
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cY == 0 {
		h = w
		goto d
	}
ac:
	a8 = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if a9 == a8 {
		ba = a8
		goto ad
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = c0
ad:
	if ba != 0 {
		goto g
	}
	z = w
x:
	bB = l0 + 88
	dt = *(*int32)(unsafe.Add(a, uint32(bB)))
	Y = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Y
	if z != 0 {
		Z = Y
		aa = z
		goto y
	}
	bC = Y
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bV
	du = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if du != 0 {
		bM = bC
		goto s
	}
	bD = Fn426(m, l0)
	a = m.M
	if bD == 0 {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	Z = dv
	aa = bD
y:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = Z + -1
	bE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bE != dw {
		ab = bE
		goto af
	}
	dx = Fn64(m, l0)
	a = m.M
	if dx < 0 {
		goto ag
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = dy
af:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(dz+ab<<2)))
	dA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dA != 11 {
		bG = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	bG = bF
ah:
	bH = bG
ai:
	if bH == 0 {
		goto h
	}
	bI = Fn408(m, l0)
	a = m.M
	if bI == 0 {
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, dB, 8)
	a = m.M
	if i == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	*(*int32)(unsafe.Add(a, uint32(i+4))) = bI
aj:
	if i == 0 {
		goto ak
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dC == 0 {
		A = i
		goto f
	}
ak:
	bJ = 0
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = *(*int32)(unsafe.Add(a, uint32(dD+88)))
	if bK == bJ {
		bL = bJ
		goto al
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	bL = dE
al:
	if bL == 0 {
		A = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bX, 16915269)
	a = m.M
	goto t
H:
	u = m.G0
	au = *(*int32)(unsafe.Add(a, uint32(l+788)))
	av = 8192
	if uint32(au+av) < uint32(u) {
		az = 0
		goto am
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bW != 0 {
		ax = 1
		ay = au
		goto an
	}
	Fn3722(m, l)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ax = base.B2i32(uint32(u) <= uint32(aw+av))
	ay = aw
an:
	az = ax & base.B2i32(uint32(ay+-16384) <= uint32(u))
am:
	m.G0 = u
	if az == 0 {
		goto t
	}
	goto q
d:
	ds = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	Z = ds + -1
	aa = h
	goto y
a:
	bz = l0 + 88
	dr = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	bC = bA
	goto ae
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(b9+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	aG = Fn79(m, l0)
	a = m.M
	if aG != 0 {
		g = aG
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca != 0 {
		goto b
	}
	cb = Fn70(m, l0, 14)
	a = m.M
	if cb == 0 {
		goto z
	}
	aH = Fn79(m, l0)
	a = m.M
	if aH == 0 {
		goto z
	}
	D = Fn76(m, l0)
	a = m.M
	if D == 0 {
		goto b
	}
	aI = 20
	cc = *(*int32)(unsafe.Add(a, uint32(D+aI)))
	cd = *(*int32)(unsafe.Add(a, uint32(D+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+aI)))
	E = Fn3488(m, 3, aH, aF, aE, cc, cd, ce)
	a = m.M
	if E == 0 {
		goto ao
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cf == 0 {
		g = E
		goto e
	}
ao:
	cg = Fn4117(m)
	a = m.M
	if cg == 0 {
		g = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 != 0 {
		goto b
	}
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	ch = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ch != 0 {
		goto b
	}
	ci = Fn70(m, l0, 15)
	a = m.M
	if ci == 0 {
		goto A
	}
	aJ = Fn79(m, l0)
	a = m.M
	if aJ == 0 {
		goto A
	}
	F = Fn76(m, l0)
	a = m.M
	if F == 0 {
		goto b
	}
	aK = 20
	cj = *(*int32)(unsafe.Add(a, uint32(F+aK)))
	ck = *(*int32)(unsafe.Add(a, uint32(F+24)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	G = Fn3488(m, 4, aJ, aF, aE, cj, ck, cl)
	a = m.M
	if G == 0 {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm == 0 {
		g = G
		goto e
	}
ap:
	cn = Fn4117(m)
	a = m.M
	if cn == 0 {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto b
v:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(cx+v<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aR = Fn434(m, l0)
	a = m.M
	if aR == 0 {
		goto j
	}
	cy = Fn70(m, l0, 14)
	a = m.M
	if cy == 0 {
		goto j
	}
	aS = Fn435(m, l0)
	a = m.M
	if aS == 0 {
		goto j
	}
	H = Fn76(m, l0)
	a = m.M
	if H == 0 {
		b = o
		goto c
	}
	aT = 20
	cz = *(*int32)(unsafe.Add(a, uint32(H+aT)))
	cA = *(*int32)(unsafe.Add(a, uint32(H+24)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	I = Fn3487(m, aR, 1, aS, aQ, aP, cz, cA, cB)
	a = m.M
	if I == 0 {
		goto aq
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cC == 0 {
		b = I
		goto c
	}
aq:
	cD = Fn4117(m)
	a = m.M
	if cD == 0 {
		b = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
R:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cw != 0 {
		b = o
		goto c
	}
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	cE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cE != 0 {
		b = o
		goto c
	}
	aU = Fn434(m, l0)
	a = m.M
	if aU == 0 {
		goto k
	}
	cF = Fn70(m, l0, 15)
	a = m.M
	if cF == 0 {
		goto k
	}
	aV = Fn435(m, l0)
	a = m.M
	if aV == 0 {
		goto k
	}
	J = Fn76(m, l0)
	a = m.M
	if J == 0 {
		b = o
		goto c
	}
	aW = 20
	cG = *(*int32)(unsafe.Add(a, uint32(J+aW)))
	cH = *(*int32)(unsafe.Add(a, uint32(J+24)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0+aW)))
	K = Fn3487(m, aU, 2, aV, aQ, aP, cG, cH, cI)
	a = m.M
	if K == 0 {
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ == 0 {
		b = K
		goto c
	}
ar:
	cK = Fn4117(m)
	a = m.M
	if cK == 0 {
		b = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto i
X:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c1 != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != c2 {
		Q = bb
		goto as
	}
	c3 = Fn64(m, l0)
	a = m.M
	if c3 < 0 {
		goto at
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = c4
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(c5+Q<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if c6 != 627 {
		bd = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	bd = bc
au:
	be = bd
av:
	if be == 0 {
		goto aw
	}
	bf = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+-1 < bf {
		q = bf
		goto B
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + c7 + -4
	bg = R
ax:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bh+-4) < 3 {
		goto ay
	}
	if bh != 0 {
		q = T
		goto B
	}
ay:
	bi = bg + -1
	if 0 < bi {
		S = S + -4
		bg = bi
		goto ax
	}
	q = T
B:
	if q == 0 {
		goto a
	}
	bj = 20
	c8 = *(*int32)(unsafe.Add(a, uint32(q+bj)))
	c9 = *(*int32)(unsafe.Add(a, uint32(q+24)))
	da = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	d = Fn4698(m, da, 36)
	a = m.M
	if d != 0 {
		goto az
	}
	x = 0
aA:
	if x == 0 {
		goto aB
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if db == 0 {
		h = x
		goto d
	}
aB:
	bk = 0
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*int32)(unsafe.Add(a, uint32(dc+88)))
	if bl == bk {
		bm = bk
		goto aC
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = dd
aC:
	if bm == 0 {
		z = x
		goto x
	}
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a2 = 0
	goto W
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	*(*int32)(unsafe.Add(a, uint32(c+32))) = cW
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cV
	*(*int32)(unsafe.Add(a, uint32(c+24))) = B
	*(*int32)(unsafe.Add(a, uint32(c+20))) = C
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20198636
	w = c
	goto ab
aw:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	de = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if de != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	df = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bn != df {
		U = bn
		goto aD
	}
	dg = Fn64(m, l0)
	a = m.M
	if dg < 0 {
		goto aE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = dh
aD:
	di = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(di+U<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dj != 629 {
		bp = 0
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	bp = bo
aF:
	bq = bp
aG:
	if bq == 0 {
		goto a
	}
	br = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V+-1 < br {
		r = br
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = V<<2 + dk + -4
	bs = V
aH:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(bt+-4) < 3 {
		goto aI
	}
	if bt != 0 {
		r = X
		goto C
	}
aI:
	bu = bs + -1
	if 0 < bu {
		W = W + -4
		bs = bu
		goto aH
	}
	r = X
C:
	if r == 0 {
		goto a
	}
	bv = 20
	dl = *(*int32)(unsafe.Add(a, uint32(r+bv)))
	dm = *(*int32)(unsafe.Add(a, uint32(r+24)))
	dn = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	e = Fn4698(m, dn, 36)
	a = m.M
	if e != 0 {
		goto aJ
	}
	y = 0
aK:
	if y == 0 {
		goto aL
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if do == 0 {
		h = y
		goto d
	}
aL:
	bw = 0
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*int32)(unsafe.Add(a, uint32(dp+88)))
	if bx == bw {
		by = bw
		goto aM
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = dq
aM:
	if by == 0 {
		z = y
		goto x
	}
	goto g
at:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = 0
	goto av
az:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	*(*int32)(unsafe.Add(a, uint32(d+32))) = c9
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c8
	*(*int32)(unsafe.Add(a, uint32(d+24))) = B
	*(*int32)(unsafe.Add(a, uint32(d+20))) = C
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20150616
	x = d
	goto aA
aE:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bq = 0
	goto aG
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	*(*int32)(unsafe.Add(a, uint32(e+32))) = dm
	*(*int32)(unsafe.Add(a, uint32(e+28))) = dl
	*(*int32)(unsafe.Add(a, uint32(e+24))) = B
	*(*int32)(unsafe.Add(a, uint32(e+20))) = C
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20150632
	y = e
	goto aK
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bH = 0
	goto ai
}
func Fn439(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, d, f, n, o, H, p, q, r, s, I, J, t, h, K int32
	var L, N, i, O, b, P, Q, u, v, R, S, w, T, U, V, W int32
	var x, e, y, X, Y, Z, j, aa, z, ab, A, B, C, ac, c, ad int32
	var D, ae, E, af, F, g, G, ag int32
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		g = 0
		goto a
	}
	t = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != K {
		i = h
		goto h
	}
	L = Fn64(m, l0)
	a = m.M
	if L < 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = N
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(O+i<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P != 1 {
		x = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = Fn759(m, Q)
	a = m.M
	if u != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
b:
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if y != X {
		j = y
		goto k
	}
	Y = Fn64(m, l0)
	a = m.M
	if Y < 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Z
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(aa+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if ab != 22 {
		A = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	A = z
m:
	B = A
n:
	if B == 0 {
		goto c
	}
	C = Fn408(m, l0)
	a = m.M
	if C == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn4698(m, ac, 8)
	a = m.M
	if c == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
o:
	if c == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad == 0 {
		g = c
		goto a
	}
p:
	D = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if E == D {
		F = D
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = af
q:
	if F == 0 {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
r:
	g = 0
a:
	G = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + -1
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, I, 16915269)
	a = m.M
	goto e
g:
	f = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(d+788)))
	o = 8192
	if uint32(n+o) < uint32(f) {
		s = 0
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if H != 0 {
		q = 1
		r = n
		goto t
	}
	Fn3722(m, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d+788)))
	q = base.B2i32(uint32(f) <= uint32(p+o))
	r = p
t:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(f))
s:
	m.G0 = f
	if s == 0 {
		goto e
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto b
f:
	e = x
	goto b
j:
	v = Fn75(m, l0, u)
	a = m.M
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		e = 0
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+12)))
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	w = 20
	T = *(*int32)(unsafe.Add(a, uint32(b+w)))
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	W = Fn3510(m, v, 1, R, S, T, U, V)
	a = m.M
	x = W
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	B = 0
	goto n
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var jd, EI, b, mV, mW, g2, je, EJ, mX, EK, mY, mZ, m0, jf, jg, g3 int32
	var m1, jh, m2, b7, aT, aO, EL, EM, b8, m3, ji, EN, EO, EP, EQ, q int32
	var m4, m5, a6, ER, dY, m6, m7, dZ, ES, d0, m8, m9, d1, ET, d2, na int32
	var nb, nc, d3, EU, nd, a7, r, s, EV, g4, jj, EW, ne, nf, ng, jk int32
	var jl, g5, cv, cw, g6, nh, EX, ni, nj, nk, EY, nl, jm, nm, EZ, nn int32
	var E0, no, E1, np, nq, E2, E3, E4, nr, ns, nt, nu, nv, d4, nw, nx int32
	var E5, ny, E6, E7, nz, nA, nB, nC, nD, jn, E8, d5, d6, d7, E9, d8 int32
	var cx, cy, nE, nF, Fa, Fb, nG, Fc, Fd, Fe, nH, nI, nJ, jo, Ff, nK int32
	var Fg, Fh, Fi, nL, nM, nN, Fj, Fk, nO, Fl, Fm, Fn, nP, nQ, nR, nS int32
	var g7, jp, nT, nU, nV, Fo, Fp, nW, nX, Fq, nY, Fr, Fs, Ft, nZ, n0 int32
	var n1, Fu, Fv, n2, Fw, Fx, Fy, n3, n4, n5, n6, n7, n8, Fz, n9, FA int32
	var b9, ca, FB, FC, FD, FE, oa, FF, ob, FG, FH, FI, oc, od, oe, g8 int32
	var FJ, g9, of, d9, FK, FL, FM, og, oh, oi, FN, FO, oj, FP, jq, jr int32
	var FQ, FR, FS, ok, ol, om, FT, FU, on, FV, aP, ea, oo, js, FW, FX int32
	var FY, jt, t, op, oq, a8, FZ, eb, or, os, ec, F0, ed, ot, ou, ee int32
	var F1, ef, ov, ow, ox, eg, F2, oy, a9, u, v, F3, ha, ju, F4, oz int32
	var oA, oB, jv, jw, hb, cz, cA, hc, oC, F5, oD, oE, oF, F6, oG, jx int32
	var oH, jy, oI, oJ, F7, F8, F9, eh, ei, ej, aU, hd, o, aV, he, oK int32
	var aW, oL, oM, ba, ek, oN, oO, Ga, Gb, Gc, w, oP, oQ, bb, Gd, el int32
	var oR, oS, em, Ge, en, oT, oU, eo, Gf, ep, oV, oW, oX, eq, Gg, oY int32
	var bc, x, y, Gh, hf, jz, Gi, oZ, o0, o1, jA, jB, hg, cB, cC, hh int32
	var o2, Gj, o3, o4, o5, Gk, o6, jC, o7, o8, o9, pa, pb, jD, cb, er int32
	var es, pc, Gl, h, aQ, cc, pd, cD, et, pe, pf, pg, Gm, ph, Gn, Go int32
	var Gp, z, pi, pj, bd, Gq, eu, pk, pl, ev, Gr, ew, pm, pn, ex, Gs int32
	var ey, po, pp, pq, ez, Gt, pr, be, A, B, Gu, hi, jE, Gv, ps, pt int32
	var pu, jF, jG, hj, cE, cF, hk, pv, Gw, pw, px, py, Gx, pz, jH, pA int32
	var pB, Gy, pC, Gz, eA, GA, pD, GB, hl, cd, eB, pE, GC, hm, GD, hn int32
	var GE, ho, GF, hp, GG, pF, pG, aX, hq, pH, pI, hr, GH, GI, pJ, GJ int32
	var cG, pK, GK, GL, pL, GM, jI, pM, pN, pO, pP, GN, GO, GP, GQ, C int32
	var pQ, pR, bf, GR, eC, pS, pT, eD, GS, eE, pU, pV, eF, GT, eG, pW int32
	var pX, pY, eH, GU, pZ, bg, D, E, GV, hs, jJ, GW, p0, p1, p2, jK int32
	var jL, ht, cH, cI, hu, p3, GX, p4, p5, p6, GY, p7, jM, p8, GZ, G1 int32
	var G2, p9, G3, G4, qa, G5, G6, G7, G8, l, hv, G9, Ha, qb, Hb, jN int32
	var Hc, Hd, He, qc, qd, qe, Hf, Hg, Hh, Hi, Hj, Hk, jO, hw, aY, hx int32
	var qf, jP, Hl, Hm, Hn, qg, qh, qi, Ho, qj, Hp, Hq, Hr, qk, ql, qm int32
	var hy, qn, Hs, Ht, Hu, qo, qp, qq, eI, jQ, jR, cJ, cK, jS, cL, cM int32
	var cN, eJ, bh, aZ, a0, a1, cO, cP, eK, qr, qs, qt, Hv, qu, Hw, Hx int32
	var Hy, F, qv, qw, bi, Hz, eL, qx, qy, eM, HA, eN, qz, qA, eO, HB int32
	var eP, qB, qC, qD, eQ, HC, qE, bj, G, H, HD, hz, jT, HE, qF, qG int32
	var qH, jU, jV, hA, cQ, cR, hB, qI, HF, qJ, qK, qL, HG, qM, jW, qN int32
	var jX, ce, cf, cS, cg, HH, qO, qP, HI, qQ, jY, qR, HJ, HK, HL, qS int32
	var qT, qU, qV, jZ, qW, qX, ch, I, cT, eR, eS, cU, eT, qY, qZ, q0 int32
	var HM, q1, HN, HO, HP, J, q2, q3, bk, HQ, eU, q4, q5, eV, HR, eW int32
	var q6, q7, eX, HS, eY, q8, q9, ra, eZ, HT, rb, bl, K, L, HU, hC int32
	var j0, HV, rc, rd, re, j1, j2, hD, cV, cW, hE, rf, HW, rg, rh, ri int32
	var HX, rj, j3, rk, hF, HY, HZ, rl, H0, rm, H1, H2, rn, ro, g, rp int32
	var H3, H4, rq, H5, rr, H6, j4, cX, j5, j6, rs, H7, ci, H8, H9, Ia int32
	var hG, Ib, hH, Ic, Id, rt, j7, j8, Ie, If, ru, j9, ka, Ig, Ih, rv int32
	var cY, cZ, rw, e0, kb, rx, Ii, ry, Ij, rz, Ik, rA, Il, rB, Im, rC int32
	var In, bm, e1, e2, hI, Io, kc, Ip, Iq, rD, e3, hJ, Ir, rE, rF, rG int32
	var rH, rI, c0, rJ, rK, Is, rL, rM, rN, It, rO, Iu, hK, aR, rP, rQ int32
	var rR, kd, rS, rT, Iv, Iw, hL, rU, rV, Ix, Iy, rW, Iz, rX, IA, rY int32
	var ke, rZ, r0, IB, r1, kf, r2, r3, r4, r5, r6, IC, ID, IE, r7, r8 int32
	var r9, IF, IG, sa, IH, II, IJ, sb, sc, sd, IK, IL, IM, IN, kg, c1 int32
	var e4, se, IO, IP, IQ, N, sf, sg, bn, IR, e5, sh, si, e6, IS, e7 int32
	var sj, sk, e8, IT, e9, sl, sm, sn, fa, IU, so, bo, O, P, IV, hM int32
	var kh, IW, sp, sq, sr, ki, kj, hN, c2, c3, hO, ss, IX, st, su, sv int32
	var IY, sw, kk, sx, sy, sz, IZ, c4, bp, kl, hP, sA, sB, sC, sD, I0 int32
	var km, I1, I2, I3, I4, Q, sE, sF, bq, I5, fb, sG, sH, fc, I6, fd int32
	var sI, sJ, fe, I7, ff, sK, sL, sM, fg, I8, sN, br, R, S, I9, hQ int32
	var kn, Ja, sO, sP, sQ, ko, kp, hR, c5, c6, hS, sR, Jb, sS, sT, sU int32
	var Jc, sV, kq, sW, Jd, bs, Je, kr, sX, sY, Jf, Jg, Jh, sZ, s0, s1 int32
	var Ji, Jj, s2, Jk, ks, Jl, Jm, s3, Jn, kt, s4, Jo, ku, Jp, Jq, s5 int32
	var Jr, s6, s7, Js, Jt, Ju, s8, s9, ta, Jv, Jw, Jx, tb, Jy, cj, a2 int32
	var hT, tc, td, hU, kv, Jz, JA, hV, te, tf, tg, JB, kw, JC, JD, JE int32
	var JF, T, th, ti, bt, JG, fh, tj, tk, fi, JH, fj, tl, tm, fk, JI int32
	var fl, tn, to, tp, fm, JJ, tq, bu, U, V, JK, hW, kx, JL, tr, ts int32
	var tt, ky, kz, hX, c7, c8, hY, tu, JM, tv, tw, tx, JN, ty, kA, tz int32
	var JO, bv, JP, JQ, JR, c9, ck, tA, tB, tC, JS, tD, JT, JU, JV, W int32
	var tE, tF, bw, JW, fn, tG, tH, fo, JX, fp, tI, tJ, fq, JY, fr, tK int32
	var tL, tM, fs, JZ, tN, bx, X, Y, J0, hZ, kB, J1, tO, tP, tQ, kC int32
	var kD, h0, da, db, h1, tR, J2, tS, tT, tU, J3, tV, kE, tW, kF, cl int32
	var h2, h3, J4, tX, J5, tY, J6, J7, J8, tZ, t0, t1, J9, h4, dc, t2 int32
	var t3, t4, h5, kG, Ka, Kb, h6, t5, t6, kH, Kc, Kd, Ke, Kf, Z, t7 int32
	var t8, by, Kg, ft, t9, ua, fu, Kh, fv, ub, uc, fw, Ki, fx, ud, ue int32
	var uf, fy, Kj, ug, bz, aa, ab, Kk, h7, kI, Kl, uh, ui, uj, kJ, kK int32
	var h8, dd, de, h9, uk, Km, ul, um, un, Kn, uo, kL, up, Ko, uq, Kp int32
	var kM, Kq, Kr, ur, fz, us, kN, Ks, Kt, Ku, Kv, ac, ut, uu, bA, Kw int32
	var fA, uv, uw, fB, Kx, fC, ux, uy, fD, Ky, fE, uz, uA, uB, fF, Kz int32
	var uC, bB, ad, ae, KA, ia, kO, KB, uD, uE, uF, kP, kQ, ib, df, dg int32
	var ic, uG, KC, uH, uI, uJ, KD, uK, kR, uL, KE, uM, uN, kS, uO, bC int32
	var KF, uP, KG, uQ, kT, uR, uS, KH, KI, KJ, uT, uU, uV, KK, uW, KL int32
	var KM, KN, uX, uY, uZ, KO, u0, kU, u1, kV, KP, dh, KQ, KR, u2, fG int32
	var u3, kW, KS, KT, KU, KV, af, u4, u5, bD, KW, fH, u6, u7, fI, KX int32
	var fJ, u8, u9, fK, KY, fL, va, vb, vc, fM, KZ, vd, bE, ag, ah, K0 int32
	var id, kX, K1, ve, vf, vg, kY, kZ, ie, di, dj, ig, vh, K2, vi, vj int32
	var vk, K3, vl, k0, vm, K4, vn, vo, k1, vp, bF, K5, vq, K6, vr, k2 int32
	var vs, vt, K7, K8, K9, vu, vv, vw, La, vx, Lb, Lc, Ld, vy, vz, vA int32
	var ih, vB, vC, cm, ii, Le, vD, Lf, k3, Lg, Lh, vE, Li, vF, Lj, vG int32
	var k4, vH, vI, Lk, Ll, Lm, vJ, vK, vL, ij, fN, vM, Ln, vN, ik, vO int32
	var vP, Lo, k5, Lp, Lq, Lr, Ls, ai, vQ, vR, bG, Lt, fO, vS, vT, fP int32
	var Lu, fQ, vU, vV, fR, Lv, fS, vW, vX, vY, fT, Lw, vZ, bH, aj, ak int32
	var Lx, il, k6, Ly, v0, v1, v2, k7, k8, im, dk, dl, in, v3, Lz, v4 int32
	var v5, v6, LA, v7, k9, v8, LB, LC, v9, wa, wb, LD, LE, LF, wc, wd int32
	var we, bI, LG, wf, LH, la, LI, LJ, wg, LK, LL, wh, wi, LM, wj, lb int32
	var wk, LN, LO, LP, wl, wm, wn, LQ, wo, LR, LS, LT, wp, wq, wr, ws int32
	var LU, lc, LV, LW, wt, LX, wu, LY, wv, ld, ww, wx, LZ, L0, L2, wy int32
	var wz, wA, L4, wB, Ma, wC, le, wD, wE, Mb, Mc, Md, wF, wG, wH, wI int32
	var Me, lf, Mf, Mg, wJ, Mh, wK, Mi, wL, lg, wM, wN, Mj, Mk, Ml, wO int32
	var wP, wQ, bJ, Mm, wR, Mn, wS, lh, wT, wU, Mo, Mp, Mq, wV, wW, wX int32
	var wY, Mr, li, Ms, Mt, wZ, Mu, w0, Mv, w1, lj, w2, w3, Mw, Mx, My int32
	var w4, w5, w6, w7, Mz, MA, w8, MB, w9, MC, MD, ME, xa, xb, xc, MF int32
	var MG, MH, MI, lk, MJ, MK, ML, MM, xd, xe, xf, MN, MO, ll, xg, MP int32
	var MQ, MR, xh, xi, xj, MS, MT, lm, ln, lo, lp, xk, MU, MV, MW, xl int32
	var xm, xn, dm, al, dn, MX, MY, MZ, xo, M0, lq, M1, xp, xq, M2, M3 int32
	var M4, xr, xs, xt, fU, xu, io, ip, lr, M5, xv, M6, ls, M7, M8, xw int32
	var M9, xx, Na, xy, lt, xz, xA, Nb, Nc, Nd, xB, xC, xD, Ne, xE, Nf int32
	var lu, Ng, Nh, xF, Ni, Nj, xG, Nk, Nl, Nm, xH, xI, xJ, xK, Nn, lv int32
	var No, Np, xL, Nq, xM, xN, Nr, Ns, Nt, xO, xP, xQ, Nu, Nv, lw, lx int32
	var xR, bK, aS, ly, xS, Nw, xT, Nx, Ny, Nz, xU, xV, xW, NA, xX, NB int32
	var NC, ND, xY, xZ, x0, k, n, do, cn, x1, NE, lz, NF, NG, x2, NH int32
	var x3, x4, NI, NJ, NK, x5, x6, x7, NL, NM, NN, x8, NO, dp, fV, x9 int32
	var ya, yb, yc, NP, yd, NQ, NR, NS, ye, am, yf, yg, bL, NT, fW, yh int32
	var yi, fX, NU, fY, yj, yk, fZ, NV, f0, yl, ym, yn, f1, NW, yo, bM int32
	var an, ao, NX, iq, lA, NY, yp, yq, yr, lB, lC, ir, dq, dr, is, ys int32
	var NZ, yt, yu, yv, N0, yw, lD, yx, yy, lE, ds, dt, it, du, yz, yA int32
	var yB, yC, yD, N1, lF, N2, N3, N4, yE, ap, yF, yG, bN, N5, f2, yH int32
	var yI, f3, N6, f4, yJ, yK, f5, N7, f6, yL, yM, yN, f7, N8, yO, bO int32
	var aq, ar, N9, iu, lG, Oa, yP, yQ, yR, lH, lI, iv, dv, dw, iw, yS int32
	var Ob, yT, yU, yV, Oc, yW, lJ, yX, yY, co, cp, ix, Od, Oe, yZ, Of int32
	var lK, iy, Og, Oh, Oi, Oj, iz, Ok, Ol, y0, y1, Om, lL, cq, y2, as int32
	var On, lM, y3, Oo, y4, lN, y5, Op, Oq, Or, y6, y7, y8, Os, Ot, i int32
	var Ou, Ov, Ow, y9, Ox, za, Oy, zb, Oz, OA, OB, OC, OD, zc, zd, ze int32
	var OE, OF, OG, OH, OI, OJ, OK, zf, zg, zh, OL, OM, bP, e, iA, ON int32
	var zi, OO, dx, f8, zj, zk, zl, zm, OP, zn, OQ, OR, OS, zo, at, zp int32
	var zq, bQ, OT, f9, zr, zs, ga, OU, gb, zt, zu, gc, OV, gd, zv, zw int32
	var zx, ge, OW, zy, bR, au, av, OX, iB, lO, OY, zz, zA, zB, lP, lQ int32
	var iC, dy, dz, iD, zC, OZ, zD, zE, zF, O0, zG, lR, zH, zI, lS, gf int32
	var gg, gh, zJ, zK, dA, gi, zL, zM, zN, zO, O1, zP, O2, O3, O4, zQ int32
	var aw, zR, zS, bS, O5, gj, zT, zU, gk, O6, gl, zV, zW, gm, O7, gn int32
	var zX, zY, zZ, gp, O8, z0, bT, ax, ay, O9, iE, lT, Pa, z1, z2, z3 int32
	var lU, lV, iF, dB, dC, iG, z4, Pb, z5, z6, z7, Pc, z8, lW, z9, Aa int32
	var lX, iH, cr, iI, Pd, Ab, Ac, Ad, iJ, iK, lY, Ae, iL, Af, iM, Pe int32
	var Pf, Ag, Pg, gq, dD, lZ, a3, dE, l3, dF, l4, dG, Ah, gr, dH, Ai int32
	var Aj, Ak, Ph, Al, Pi, Pj, p, Am, An, bU, Pk, gs, Ao, Ap, gt, Pl int32
	var gu, Aq, Ar, gv, Pm, gw, As, At, Au, gx, Pn, Av, bV, az, aA, Po int32
	var iN, l5, Pp, Aw, Ax, Ay, l6, l7, iO, dI, dJ, iP, Az, Pq, AA, AB int32
	var AC, Pr, AD, l8, AE, l9, ma, AF, AG, Ps, gy, mb, gz, iQ, AH, AI int32
	var Pt, Pu, Pv, AJ, AK, AL, mc, iR, Pw, AM, AN, AO, Px, AP, AQ, gA int32
	var Py, Pz, PA, md, PB, PC, AR, PD, AS, AT, PE, AU, me, AV, AW, PF int32
	var PG, PH, AX, AY, AZ, A0, PI, A1, mf, A2, A3, PJ, PK, PL, A4, A5 int32
	var A6, A7, PM, A8, mg, A9, Ba, PN, PO, PP, Bb, Bc, Bd, Be, Bf, PQ int32
	var Bg, mh, Bh, Bi, PR, PS, PT, Bj, Bk, Bl, cs, dK, dL, Bm, PU, PV int32
	var PW, aB, Bn, Bo, bW, PX, gB, Bp, Bq, gC, PY, gD, Br, Bs, gE, PZ int32
	var gF, Bt, Bu, Bv, gG, P0, Bw, bX, aC, aD, P1, iS, mi, P2, Bx, By int32
	var Bz, mj, mk, iT, dM, dN, iU, BA, P3, BB, BC, BD, P4, BE, ml, BF int32
	var mm, iV, mn, BG, mo, iW, BH, dO, ct, gH, BI, BJ, mp, P5, P6, P7 int32
	var aE, BK, BL, bY, P8, gI, BM, BN, gJ, P9, gK, BO, BP, gL, Qa, gM int32
	var BQ, BR, BS, gN, Qb, BT, bZ, aF, aG, Qc, iX, mq, Qd, BU, BV, BW int32
	var mr, ms, iY, dP, dQ, iZ, BX, Qe, BY, BZ, mt, Qf, B0, mu, B1, B2 int32
	var i0, a4, b0, a5, b1, b2, i1, B3, Qg, Qh, Qi, B4, B5, B6, Qj, Qk int32
	var Ql, B7, Qm, Qn, Qo, B8, B9, Ca, Qp, Qq, Qr, Cb, Qs, Qt, mv, Qu int32
	var Qv, Cc, Cd, Qw, Ce, Qx, Qy, Qz, Cf, Cg, Ch, QA, mw, QB, Ci, Cj int32
	var mx, QC, QD, QE, Ck, Cl, Cm, QF, QG, Cn, QH, QI, QJ, Co, Cp, Cq int32
	var QK, QL, QM, QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ int32
	var Q0, Q1, dR, Cr, Q2, i2, Cs, Ct, Cu, Cv, Q3, my, Q4, Q5, Q6, Q7 int32
	var aH, Cw, Cx, b3, Q8, gO, Cy, Cz, gP, Q9, gQ, CA, CB, gR, Ra, gS int32
	var CC, CD, CE, gT, Rb, CF, b4, aI, aJ, Rc, i3, mz, Rd, CG, CH, CI int32
	var mA, mB, i4, dS, dT, i5, CJ, Re, CK, CL, CM, Rf, CN, mC, CO, Rg int32
	var f, CP, CQ, CR, CS, CT, CU, CV, CW, CX, Rh, j, Ri, CY, Rj, CZ int32
	var Rk, i6, C0, C1, C2, C3, Rl, mD, Rm, Rn, Ro, Rp, aK, C4, C5, b5 int32
	var Rq, gU, C6, C7, gV, Rr, gW, C8, C9, gX, Rs, gY, Da, Db, Dc, gZ int32
	var Rt, Dd, b6, aL, aM, Ru, i7, mE, Rv, De, Df, Dg, mF, mG, i8, dU int32
	var dV, i9, Dh, Rw, Di, Dj, Dk, Rx, Dl, mH, Dm, Ry, aN, cu, Rz, Dn int32
	var Do, ja, RA, RB, Dp, RC, Dq, RD, mI, RE, RF, Dr, RG, g0, Ds, Dt int32
	var RH, Du, mJ, Dv, Dw, RI, RJ, RK, Dx, Dy, Dz, RL, DA, RM, RN, RO int32
	var RP, RQ, DB, RR, DC, RS, dW, RT, RU, DD, mK, DE, RV, mL, DF, DG int32
	var RW, RX, RY, DH, DI, DJ, DK, mM, DL, RZ, DM, mN, DN, DO, R0, R1 int32
	var R2, DP, DQ, DR, mO, dX, R3, R4, R5, DS, DT, R6, DU, mP, DV, DW int32
	var R7, R8, R9, DX, DY, DZ, D0, Sa, D1, Sb, D2, mQ, D3, D4, Sc, Sd int32
	var Se, D5, D6, D7, D8, Sf, D9, mR, Ea, Eb, Sg, Sh, Si, Ec, Ed, Ee int32
	var Ef, Eg, Eh, mS, Sj, Ei, Ej, Sk, Ek, mT, El, Em, Sl, Sm, Sn, En int32
	var Eo, Ep, Eq, So, Sp, Sq, Er, Sr, Ss, Es, mU, Et, Eu, St, Su, Sv int32
	var Ev, Ew, Ex, Sw, Sx, Ey, Ez, EA, Sy, jb, Sz, SA, SB, EB, EC, ED int32
	var SC, SD, SE, SF, SG, SH, SI, SJ, SK, SL, jc, g1, EE, SM, SN, SO int32
	var EF, EG, EH, SP, SQ, c, d int32
	jd = 0
	EI = m.G0
	b = EI - 272
	m.G0 = b
	mV = l0 + 472
	*(*int32)(unsafe.Add(a, uint32(mV))) = -1
	mW = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(mW))) = jd
	g2 = l0 + 2292
	je = l0 + 48
	EJ = *(*int32)(unsafe.Add(a, _consts[4]))
	mX = l0 + 448
	EK = *(*int32)(unsafe.Add(a, uint32(mX)))
	if EK != 0 {
		goto dp
	}
	mY = 1
	mZ = 1
dq:
	m0 = jd
	jf = mY
	jg = mZ
bn:
	switch jg {
	case 0:
		goto dr
	default:
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = g8
	FJ = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = FJ
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+452)))
	if g9 == 0 {
		goto ds
	}
	of = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if -1 < g9 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0+452))) = g9 + 1
	if of != 0 {
		goto du
	}
	d9 = 0
dv:
	FK = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = FK
	switch int32(-54) {
	case 0, 3:
		goto dw
	case 1, 2:
	default:
	}
	og = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = og
	oh = og
dx:
	oi = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = oi
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = oh
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = d9
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = d9
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = oi
	if d9 == 0 {
		goto bo
	}
	if d9 == 0 {
		goto bo
	}
	FN = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = FN
	FO = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = FO
bo:
	c = b
	d = 6
a:
	m.G0 = c + 272
	return d
dp:
	mY = jd
	mZ = 0
	goto dq
G:
	Cr = l0 + 8
	Q2 = *(*int32)(unsafe.Add(a, uint32(Cr)))
	i2 = dR
	Cs = Q2
dy:
	if i2 == Cs {
		goto dz
	}
	Ct = l0 + 476
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	if uint32(Cu) < 2147483647 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	f = -1
ar:
	switch e + -33 {
	case 0:
		goto dB
	default:
	case 4:
		goto dC
	case 5:
		goto dD
	case 9:
		goto dE
	case 10:
		goto dF
	case 12:
		goto dG
	case 14:
		goto dH
	case 25:
		goto dI
	case 27:
		goto dJ
	case 28:
		goto dK
	case 29:
		goto dL
	case 31:
		goto dM
	case 61:
		goto dN
	case 91:
		goto dO
	}
d:
	j = 55
b:
	if e != 60 {
		goto bp
	}
	if f != 62 {
		goto bp
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if Ri == 0 {
		goto bq
	}
	if j != 55 {
		goto br
	}
bq:
	Dq = l0 + 4
	RD = *(*int32)(unsafe.Add(a, uint32(Dq)))
	mI = RD + -1
	*(*int32)(unsafe.Add(a, uint32(Dq))) = mI
	RE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(mI) < uint32(RE) {
		goto dP
	}
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(mI))))
	if RF != f&255 {
		goto dQ
	}
	Dr = l0 + 476
	RG = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = RG + -1
dR:
	switch e + -91 {
	case 0, 32:
		goto bs
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33:
		goto D
	case 2, 34:
		goto bt
	default:
	}
	switch e + -40 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
D:
	if 1114111 < uint32(e) {
		Er = 0
		goto dS
	}
	Sp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&67108862)+uint32(_consts[7]))))
	Sq = int32(*(*uint16)(unsafe.Add(a, uint32(Sp<<8|e&127<<1)+uint32(_consts[8]))))
	Er = Sq
dS:
	Sr = int32(*(*uint16)(unsafe.Add(a, uint32(Er<<4)+uint32(_consts[9]))))
	if int32(uint32(Sr)>>10)&1 != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Ss = m.G0
	Es = 16
	mU = Ss - Es
	m.G0 = mU
	*(*int32)(unsafe.Add(a, uint32(mU)+12)) = b
	Et = -1
	Fn485(m, l0, 16969770, Et, Et, b)
	a = m.M
	m.G0 = mU + Es
	Eu = 0
	St = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = St
	switch int32(7) {
	case 0, 3:
		goto dU
	case 1, 2:
	default:
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Ev
	Ew = Ev
dV:
	Ex = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Ex
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Ew
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Eu
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Eu
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Ex
	c = b
	d = 67
	goto a
dW:
	Q0 = *(*int32)(unsafe.Add(a, _consts[10]))
	Q1 = Fn12625(m, Q0)
	a = m.M
	Fn4723(m, Q1, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	QY = *(*int32)(unsafe.Add(a, _consts[10]))
	QZ = Fn12625(m, QY)
	a = m.M
	Fn4723(m, QZ, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	QW = *(*int32)(unsafe.Add(a, _consts[10]))
	QX = Fn12625(m, QW)
	a = m.M
	Fn4723(m, QX, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	QU = *(*int32)(unsafe.Add(a, _consts[10]))
	QV = Fn12625(m, QU)
	a = m.M
	Fn4723(m, QV, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	QS = *(*int32)(unsafe.Add(a, _consts[10]))
	QT = Fn12625(m, QS)
	a = m.M
	Fn4723(m, QT, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	QQ = *(*int32)(unsafe.Add(a, _consts[10]))
	QR = Fn12625(m, QQ)
	a = m.M
	Fn4723(m, QR, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	QO = *(*int32)(unsafe.Add(a, _consts[10]))
	QP = Fn12625(m, QO)
	a = m.M
	Fn4723(m, QP, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	QM = *(*int32)(unsafe.Add(a, _consts[10]))
	QN = Fn12625(m, QM)
	a = m.M
	Fn4723(m, QN, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	QK = *(*int32)(unsafe.Add(a, _consts[10]))
	QL = Fn12625(m, QK)
	a = m.M
	Fn4723(m, QL, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	Cn = 0
	QH = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = QH
	switch int32(7) {
	case 0, 3:
		goto d6
	case 1, 2:
	default:
	}
	Co = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Co
	Cp = Co
d7:
	Cq = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Cq
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Cp
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Cn
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Cn
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Cq
	c = b
	d = 67
	goto a
d8:
	switch e + -123 {
	case 0, 2:
		goto bu
	case 1:
		dR = bP
		goto G
	default:
	}
	if e == 58 {
		goto bu
	}
	if e != 33 {
		dR = bP
		goto G
	}
bu:
	Qr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if Qr < 1 {
		dR = bP
		goto G
	}
	Cb = 0
	Qs = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Qs < Cb {
		dR = bP
		goto G
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	mv = Qt - base.B2i32(e != 123)
	if mv != 1 {
		Cc = Cb
		goto d9
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	Qv = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	Cc = base.B2i32(Qu|Qv != 0)
d9:
	if e == 123 {
		goto aG
	}
	Cd = 0
	if (base.B2i32(mv == Cd)|Cc)&1 == Cd {
		goto aG
	}
	Qw = Fn458(m, l0, l2)
	a = m.M
	if Qw == 0 {
		goto aG
	}
	Ce = 0
	Qx = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Qx
	switch int32(7) {
	case 0, 3:
		goto ea
	case 1, 2:
	default:
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Cf
	Cg = Cf
eb:
	Ch = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Ch
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Cg
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Ce
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Ce
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Ch
	c = b
	d = 67
	goto a
dr:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(mX))) = g3
	m1 = l0 + 8
	jh = l0 + 4
	m2 = l0 + 476
	b7 = g3
	aT = g3
	aO = g3
as:
	EL = *(*int32)(unsafe.Add(a, uint32(m1)))
	EM = *(*int32)(unsafe.Add(a, uint32(jh)))
	b8 = EM
	m3 = EL
ec:
	if b8 == m3 {
		goto ed
	}
	ji = *(*int32)(unsafe.Add(a, uint32(m2)))
	if uint32(ji) < 2147483647 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
aH:
	nn = 0
	E0 = *(*int32)(unsafe.Add(a, _consts[1]))
	no = *(*int32)(unsafe.Add(a, uint32(E0+88)))
	if no == nn {
		np = nn
		goto ef
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(no+4)))
	np = E1
ef:
	if np == 0 {
		d5 = aO
		d6 = aT
		goto J
	}
	nq = 0
	E2 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E2
	switch int32(7) {
	case 0, 3:
		goto eg
	case 1, 2:
	default:
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = nr
	ns = nr
eh:
	nt = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = nt
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = ns
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nq
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = nq
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = nt
	c = b
	d = 67
	goto a
ei:
	ob = 0
	FG = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = FG
	switch int32(7) {
	case 0, 3:
		goto ej
	case 1, 2:
	default:
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = oc
	od = oc
ek:
	oe = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = oe
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = od
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ob
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = ob
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = oe
	c = b
	d = 67
	goto a
el:
	if b7 != 0 {
		goto em
	}
	oa = aO
en:
	FF = Fn455(m, l0)
	a = m.M
	if FF != -1 {
		b7 = oa
		goto as
	}
	goto ei
eo:
	FD = *(*int32)(unsafe.Add(a, _consts[10]))
	FE = Fn12625(m, FD)
	a = m.M
	Fn4723(m, FE, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	FB = *(*int32)(unsafe.Add(a, _consts[10]))
	FC = Fn12625(m, FB)
	a = m.M
	Fn4723(m, FC, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m0 = b9
	jf = ca
	jg = 1
	goto bn
J:
	d7 = 0
	E9 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	if E9 == d7 {
		goto eq
	}
	b9 = d7
	ca = 1
	goto E
ee:
	nu = 1
	*(*int32)(unsafe.Add(a, uint32(jh))) = b8 + nu
	*(*int32)(unsafe.Add(a, uint32(m2))) = ji + nu
	nv = 0
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	switch d4 + -9 {
	case 0:
		goto er
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto es
	case 3:
		aT = nv
		aO = nv
		goto as
	case 23:
		goto et
	default:
	}
	if d4 == 92 {
		goto el
	}
es:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b8
	E6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b8) < uint32(E6) {
		goto ep
	}
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if E7 != d4 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = ji
	nz = d4 + -10
	if 25 < uint32(nz) {
		d5 = aO
		d6 = aT
		goto J
	}
	if int32(1)<<(uint(nz)%32)&33554441 == 0 {
		d5 = aO
		d6 = aT
		goto J
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	if aO != 0 {
		goto bv
	}
	if d4 != 10 {
		goto bv
	}
	nB = 0
	if nA != 0 {
		d5 = nB
		d6 = aT
		goto J
	}
	b9 = 1
	ca = nB
	goto E
eu:
	nk = 0
	EY = m.G0
	nl = 16
	jm = EY - nl
	m.G0 = jm
	*(*int32)(unsafe.Add(a, uint32(jm)+12)) = nk
	nm = -1
	Fn485(m, l0, 16841349, nm, nm, nk)
	a = m.M
	m.G0 = jm + nl
	EZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = EZ
	goto aH
ed:
	EN = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if EN != 10 {
		goto aH
	}
	EO = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	EP = m.T0[EO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if EP == 0 {
		EQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = EQ
		goto aH
	}
	q = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = q
	m4 = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(m1)))
	a6 = m5 - q
	if q&3 == m4 {
		goto bw
	}
	if a6 == 0 {
		goto bw
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ER != 0 {
		goto ev
	}
	cv = q
	cw = a6
K:
	g6 = cv
	nh = cw
ew:
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if EX != 0 {
		goto ex
	}
	nj = g6
ey:
	if nj == 0 {
		b8 = q
		m3 = m5
		goto ec
	}
	goto eu
aI:
	nj = 0
	goto ey
f:
	if a7 == 0 {
		goto aI
	}
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if EV == 0 {
		jl = r
		g5 = s
		goto bx
	}
	if uint32(s) < 4 {
		jl = r
		g5 = s
		goto bx
	}
	g4 = r
	jj = s
ez:
	EW = *(*int32)(unsafe.Add(a, uint32(g4)))
	ne = EW ^ 0
	nf = -2139062144
	if (16843008-ne|ne)&nf != nf {
		cv = g4
		cw = jj
		goto K
	}
	ng = g4 + 4
	jk = jj + -4
	if 3 < uint32(jk) {
		g4 = ng
		jj = jk
		goto ez
	}
	jl = ng
	g5 = jk
bx:
	if g5 == 0 {
		goto aI
	}
	cv = jl
	cw = g5
	goto K
bw:
	a7 = base.B2i32(a6 != m4)
	r = q
	s = a6
	goto f
ev:
	dY = a6 + -1
	m6 = 0
	m7 = base.B2i32(dY != m6)
	dZ = q + 1
	if dZ&3 == m6 {
		a7 = m7
		r = dZ
		s = dY
		goto f
	}
	if dY == 0 {
		a7 = m7
		r = dZ
		s = dY
		goto f
	}
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if ES == 0 {
		cv = dZ
		cw = dY
		goto K
	}
	d0 = a6 + -2
	m8 = 0
	m9 = base.B2i32(d0 != m8)
	d1 = q + 2
	if d1&3 == m8 {
		a7 = m9
		r = d1
		s = d0
		goto f
	}
	if d0 == 0 {
		a7 = m9
		r = d1
		s = d0
		goto f
	}
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if ET == 0 {
		cv = d1
		cw = d0
		goto K
	}
	d2 = a6 + -3
	na = 0
	nb = base.B2i32(d2 != na)
	nc = 3
	d3 = q + nc
	if d3&nc == na {
		a7 = nb
		r = d3
		s = d2
		goto f
	}
	if d2 == 0 {
		a7 = nb
		r = d3
		s = d2
		goto f
	}
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if EU == 0 {
		cv = d3
		cw = d2
		goto K
	}
	nd = a6 + -4
	a7 = base.B2i32(nd != 0)
	r = q + 4
	s = nd
	goto f
ex:
	ni = nh + -1
	if ni != 0 {
		g6 = g6 + 1
		nh = ni
		goto ew
	}
	goto aI
eg:
	E3 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = E3
	E4 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	ns = E4
	goto eh
er:
	nx = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	E5 = base.I32_div_s(aO, nx)
	ny = 1
	aT = aT + ny
	aO = (E5 + ny) * nx
	goto as
et:
	nw = 1
	aT = aT + nw
	aO = aO + nw
	goto as
bv:
	nC = 0
	if nA == nC {
		b9 = 1
		ca = nC
		goto E
	}
	nD = 1
	jn = 0
	E8 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if E8 != nD {
		b9 = nD
		ca = jn
		goto E
	}
	d5 = jn
	d6 = jn
	goto J
eq:
	if b7 != 0 {
		goto eA
	}
	d8 = d6
eB:
	if b7 != 0 {
		goto eC
	}
	cx = d5
eD:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	nE = cy << 2
	nF = *(*int32)(unsafe.Add(a, uint32(je+nE)))
	if cx != nF {
		goto eE
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(g2+nE)))
	if d8 == Fa {
		b9 = d7
		ca = 1
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 18
	Fb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Fb
	nG = 0
	Fc = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Fc
	switch int32(7) {
	case 0, 3:
		goto eF
	case 1, 2:
	default:
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = nH
	nI = nH
eG:
	nJ = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = nJ
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = nI
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nG
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = nG
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = nJ
	c = b
	d = 67
	goto a
eA:
	d8 = b7
	goto eB
eE:
	if cx <= nF {
		goto eH
	}
	jo = cy + 1
	if jo < 100 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 20
	Ff = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Ff
	nK = 0
	Fg = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Fg
	switch int32(7) {
	case 0, 3:
		goto eJ
	case 1, 2:
	default:
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = nL
	nM = nL
eK:
	nN = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = nN
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = nM
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nK
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = nK
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = nN
	c = b
	d = 67
	goto a
eC:
	cx = b7
	goto eD
eF:
	Fd = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Fd
	Fe = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	nI = Fe
	goto eG
eL:
	n6 = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(n6))) = jo
	n7 = 1
	n8 = l0 + 452
	Fz = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = Fz + n7
	n9 = 2
	*(*int32)(unsafe.Add(a, uint32(je+jo<<(uint(n9)%32)))) = cx
	FA = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(g2+FA<<(uint(n9)%32)))) = d8
	b9 = d7
	ca = n7
	goto E
eH:
	if cy < 1 {
		goto eM
	}
	nS = l0 + 452
	g7 = cy
	jp = cy<<2 + l0 + 48
eN:
	nT = *(*int32)(unsafe.Add(a, uint32(jp)))
	if nT <= cx {
		nW = g7
		nX = nT
		goto eO
	}
	nU = -1
	nV = g7 + nU
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = nV
	Fo = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = Fo + nU
	if 1 < g7 {
		g7 = nV
		jp = jp + -4
		goto eN
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(je)))
	nW = 0
	nX = Fp
eO:
	if cx == nX {
		goto eP
	}
eM:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 21
	Fq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Fq
	nY = 0
	Fr = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Fr
	switch int32(7) {
	case 0, 3:
		goto eQ
	case 1, 2:
	default:
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = nZ
	n0 = nZ
eR:
	n1 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = n1
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = n0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nY
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = nY
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = n1
	c = b
	d = 67
	goto a
eI:
	Fj = *(*int32)(unsafe.Add(a, uint32(g2+cy<<2)))
	if Fj < d8 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 18
	Fk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Fk
	nO = 0
	Fl = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Fl
	switch int32(7) {
	case 0, 3:
		goto eS
	case 1, 2:
	default:
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = nP
	nQ = nP
eT:
	nR = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = nR
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = nQ
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = nO
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = nO
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = nR
	c = b
	d = 67
	goto a
eJ:
	Fh = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Fh
	Fi = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	nM = Fi
	goto eK
eS:
	Fm = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Fm
	Fn = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	nQ = Fn
	goto eT
eP:
	Fu = *(*int32)(unsafe.Add(a, uint32(g2+nW<<2)))
	if d8 == Fu {
		b9 = d7
		ca = 1
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 18
	Fv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Fv
	n2 = 0
	Fw = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Fw
	switch int32(7) {
	case 0, 3:
		goto eU
	case 1, 2:
	default:
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = n3
	n4 = n3
eV:
	n5 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = n5
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = n4
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = n2
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = n2
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = n5
	c = b
	d = 67
	goto a
eQ:
	Fs = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Fs
	Ft = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	n0 = Ft
	goto eR
eU:
	Fx = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Fx
	Fy = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	n4 = Fy
	goto eV
em:
	oa = b7
	goto en
ej:
	FH = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = FH
	FI = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	od = FI
	goto ek
ds:
	on = l0 + 8
	FV = *(*int32)(unsafe.Add(a, uint32(on)))
	aP = g8
	ea = FV
eW:
	if aP == ea {
		goto eX
	}
	oo = l0 + 476
	js = *(*int32)(unsafe.Add(a, uint32(oo)))
	if uint32(js) < 2147483647 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	eh = aP
	ei = ea
at:
	ej = l0 + 28
	aU = l0 + 32
	hd = l0 + 2748
	o = l0 + 4
	aV = l0 + 8
	he = l0 + 2708
	oK = l0 + 472
	aW = l0 + 476
	oL = eh
	oM = ei
eZ:
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ba = oL
	ek = oM
by:
	if ba == ek {
		goto e0
	}
	oN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(oN) < 2147483647 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 29
	cb = ba
	er = -1
	es = ek
aJ:
	if cb != 0 {
		goto e2
	}
	pc = 0
e3:
	*(*int32)(unsafe.Add(a, uint32(ej))) = pc
	Gl = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = Gl + -1
	if er != 35 {
		hw = cb
		aY = er
		hx = es
		goto bz
	}
	h = cb
	aQ = 35
	cc = es
au:
	pd = aQ + 1
	if 14 < uint32(pd) {
		goto e4
	}
	if int32(1)<<(uint(pd)%32)&18433 != 0 {
		goto e5
	}
e4:
	cD = h
	et = cc
e6:
	if cD == et {
		goto e7
	}
	pe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(pe) < 2147483647 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 29
	h = cD
	aQ = -1
	cc = et
	goto au
dt:
	if of != 0 {
		goto e9
	}
	oj = 0
	jq = oj
	jr = oj
fa:
	*(*int32)(unsafe.Add(a, uint32(l0+452))) = g9 + -1
	FQ = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = FQ
	switch int32(-55) {
	case 0, 3:
		goto fb
	case 1, 2:
	default:
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = ok
	ol = ok
fc:
	om = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = om
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = ol
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = jq
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = jr
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = om
	if jr == 0 {
		goto bA
	}
	if jq == 0 {
		goto bA
	}
	FT = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = FT
	FU = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = FU
bA:
	c = b
	d = 5
	goto a
du:
	d9 = g8
	goto dv
dw:
	FL = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = FL
	FM = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	oh = FM
	goto dx
e9:
	FP = *(*int32)(unsafe.Add(a, uint32(l0)))
	jq = g8
	jr = FP
	goto fa
fb:
	FR = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = FR
	FS = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	ol = FS
	goto fc
eY:
	oI = l0 + 4
	oJ = 1
	*(*int32)(unsafe.Add(a, uint32(oI))) = aP + oJ
	*(*int32)(unsafe.Add(a, uint32(oo))) = js + oJ
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*int32)(unsafe.Add(a, uint32(oI))) = aP
	F8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aP) < uint32(F8) {
		goto dW
	}
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if F9 != F7&255 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = js
	eh = aP
	ei = ea
	goto at
fd:
	oF = 0
	F6 = m.G0
	oG = 16
	jx = F6 - oG
	m.G0 = jx
	*(*int32)(unsafe.Add(a, uint32(jx)+12)) = oF
	oH = -1
	Fn485(m, l0, 16841349, oH, oH, oF)
	a = m.M
	m.G0 = jx + oG
	jy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = jy
	eh = jy
	ei = jy
	goto at
eX:
	FW = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if FW != 10 {
		eh = aP
		ei = ea
		goto at
	}
	FX = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	FY = m.T0[FX].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if FY == 0 {
		jt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = jt
		eh = jt
		ei = jt
		goto at
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = t
	op = 0
	oq = *(*int32)(unsafe.Add(a, uint32(on)))
	a8 = oq - t
	if t&3 == op {
		goto bB
	}
	if a8 == 0 {
		goto bB
	}
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if FZ != 0 {
		goto fe
	}
	cz = t
	cA = a8
L:
	hc = cz
	oC = cA
ff:
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	if F5 != 0 {
		goto fg
	}
	oE = hc
fh:
	if oE == 0 {
		aP = t
		ea = oq
		goto eW
	}
	goto fd
aK:
	oE = 0
	goto fh
g:
	if a9 == 0 {
		goto aK
	}
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if F3 == 0 {
		jw = u
		hb = v
		goto bC
	}
	if uint32(v) < 4 {
		jw = u
		hb = v
		goto bC
	}
	ha = u
	ju = v
fi:
	F4 = *(*int32)(unsafe.Add(a, uint32(ha)))
	oz = F4 ^ 0
	oA = -2139062144
	if (16843008-oz|oz)&oA != oA {
		cz = ha
		cA = ju
		goto L
	}
	oB = ha + 4
	jv = ju + -4
	if 3 < uint32(jv) {
		ha = oB
		ju = jv
		goto fi
	}
	jw = oB
	hb = jv
bC:
	if hb == 0 {
		goto aK
	}
	cz = jw
	cA = hb
	goto L
bB:
	a9 = base.B2i32(a8 != op)
	u = t
	v = a8
	goto g
fe:
	eb = a8 + -1
	or = 0
	os = base.B2i32(eb != or)
	ec = t + 1
	if ec&3 == or {
		a9 = os
		u = ec
		v = eb
		goto g
	}
	if eb == 0 {
		a9 = os
		u = ec
		v = eb
		goto g
	}
	F0 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if F0 == 0 {
		cz = ec
		cA = eb
		goto L
	}
	ed = a8 + -2
	ot = 0
	ou = base.B2i32(ed != ot)
	ee = t + 2
	if ee&3 == ot {
		a9 = ou
		u = ee
		v = ed
		goto g
	}
	if ed == 0 {
		a9 = ou
		u = ee
		v = ed
		goto g
	}
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if F1 == 0 {
		cz = ee
		cA = ed
		goto L
	}
	ef = a8 + -3
	ov = 0
	ow = base.B2i32(ef != ov)
	ox = 3
	eg = t + ox
	if eg&ox == ov {
		a9 = ow
		u = eg
		v = ef
		goto g
	}
	if ef == 0 {
		a9 = ow
		u = eg
		v = ef
		goto g
	}
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if F2 == 0 {
		cz = eg
		cA = ef
		goto L
	}
	oy = a8 + -4
	a9 = base.B2i32(oy != 0)
	u = t + 4
	v = oy
	goto g
fg:
	oD = oC + -1
	if oD != 0 {
		hc = hc + 1
		oC = oD
		goto ff
	}
	goto aK
bD:
	jD = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = jD
	cb = jD
	er = oO
	es = jD
	goto aJ
fj:
	cb = ba + 1
	er = pa
	es = ek
	goto aJ
e1:
	o8 = 1
	o9 = ba + o8
	*(*int32)(unsafe.Add(a, uint32(o))) = o9
	*(*int32)(unsafe.Add(a, uint32(aW))) = oN + o8
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	pb = pa + -9
	if 23 < uint32(pb) {
		goto fk
	}
	if int32(1)<<(uint(pb)%32)&8388617 != 0 {
		ba = o9
		goto by
	}
fk:
	goto fj
e0:
	oO = -1
	Ga = *(*int32)(unsafe.Add(a, uint32(aU)))
	if Ga != 10 {
		cb = ba
		er = oO
		es = ek
		goto aJ
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(hd)))
	Gc = m.T0[Gb].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Gc == 0 {
		goto bD
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(he))) = w
	oP = 0
	oQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	bb = oQ - w
	if w&3 == oP {
		goto bE
	}
	if bb == 0 {
		goto bE
	}
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Gd != 0 {
		goto fl
	}
	cB = w
	cC = bb
M:
	hh = cB
	o2 = cC
fm:
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	if Gj != 0 {
		goto fn
	}
	o4 = hh
fo:
	if o4 == 0 {
		ba = w
		ek = oQ
		goto by
	}
	o5 = 0
	Gk = m.G0
	o6 = 16
	jC = Gk - o6
	m.G0 = jC
	*(*int32)(unsafe.Add(a, uint32(jC)+12)) = o5
	o7 = -1
	Fn485(m, l0, 16841349, o7, o7, o5)
	a = m.M
	m.G0 = jC + o6
	goto bD
aL:
	o4 = 0
	goto fo
h:
	if bc == 0 {
		goto aL
	}
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Gh == 0 {
		jB = x
		hg = y
		goto bF
	}
	if uint32(y) < 4 {
		jB = x
		hg = y
		goto bF
	}
	hf = x
	jz = y
fp:
	Gi = *(*int32)(unsafe.Add(a, uint32(hf)))
	oZ = Gi ^ 0
	o0 = -2139062144
	if (16843008-oZ|oZ)&o0 != o0 {
		cB = hf
		cC = jz
		goto M
	}
	o1 = hf + 4
	jA = jz + -4
	if 3 < uint32(jA) {
		hf = o1
		jz = jA
		goto fp
	}
	jB = o1
	hg = jA
bF:
	if hg == 0 {
		goto aL
	}
	cB = jB
	cC = hg
	goto M
bE:
	bc = base.B2i32(bb != oP)
	x = w
	y = bb
	goto h
fl:
	el = bb + -1
	oR = 0
	oS = base.B2i32(el != oR)
	em = w + 1
	if em&3 == oR {
		bc = oS
		x = em
		y = el
		goto h
	}
	if el == 0 {
		bc = oS
		x = em
		y = el
		goto h
	}
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if Ge == 0 {
		cB = em
		cC = el
		goto M
	}
	en = bb + -2
	oT = 0
	oU = base.B2i32(en != oT)
	eo = w + 2
	if eo&3 == oT {
		bc = oU
		x = eo
		y = en
		goto h
	}
	if en == 0 {
		bc = oU
		x = eo
		y = en
		goto h
	}
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if Gf == 0 {
		cB = eo
		cC = en
		goto M
	}
	ep = bb + -3
	oV = 0
	oW = base.B2i32(ep != oV)
	oX = 3
	eq = w + oX
	if eq&oX == oV {
		bc = oW
		x = eq
		y = ep
		goto h
	}
	if ep == 0 {
		bc = oW
		x = eq
		y = ep
		goto h
	}
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if Gg == 0 {
		cB = eq
		cC = ep
		goto M
	}
	oY = bb + -4
	bc = base.B2i32(oY != 0)
	x = w + 4
	y = oY
	goto h
fn:
	o3 = o2 + -1
	if o3 != 0 {
		hh = hh + 1
		o2 = o3
		goto fm
	}
	goto aL
e2:
	pc = cb + -1
	goto e3
bz:
	qf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if qf != 28 {
		goto fq
	}
	jP = 0
	Hl = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Hl
	switch int32(-60) {
	case 0, 3:
		goto fr
	case 1, 2:
	default:
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = qg
	qh = qg
fs:
	qi = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = qi
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = qh
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = jP
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = jP
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = qi
	c = b
	d = jP
	goto a
bG:
	jO = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = jO
	h = jO
	aQ = ph
	cc = jO
	goto au
e5:
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if pB != 0 {
		goto ft
	}
	pC = 0
fu:
	Gz = *(*int32)(unsafe.Add(a, uint32(l0+2740)))
	if Gz == 0 {
		l = pC
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ej)))
	if uint32(h) <= uint32(eA) {
		goto bH
	}
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if GA != 35 {
		goto bH
	}
	pD = eA + 1
	if uint32(h) <= uint32(pD) {
		l = pD
		goto c
	}
	GB = *(*int32)(unsafe.Add(a, uint32(oK)))
	hl = 0
fv:
	cd = eA + hl
	eB = cd + 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if pE == 32 {
		goto fw
	}
	if pE != 9 {
		goto fx
	}
fw:
	hl = hl + 1
	goto fv
fy:
	py = 0
	Gx = m.G0
	pz = 16
	jH = Gx - pz
	m.G0 = jH
	*(*int32)(unsafe.Add(a, uint32(jH)+12)) = py
	pA = -1
	Fn485(m, l0, 16841349, pA, pA, py)
	a = m.M
	m.G0 = jH + pz
	goto bG
e7:
	ph = -1
	Gn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if Gn != 10 {
		h = cD
		aQ = ph
		cc = et
		goto au
	}
	Go = *(*int32)(unsafe.Add(a, uint32(hd)))
	Gp = m.T0[Go].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Gp == 0 {
		goto bG
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(he))) = z
	pi = 0
	pj = *(*int32)(unsafe.Add(a, uint32(aV)))
	bd = pj - z
	if z&3 == pi {
		goto bI
	}
	if bd == 0 {
		goto bI
	}
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Gq != 0 {
		goto fz
	}
	cE = z
	cF = bd
N:
	hk = cE
	pv = cF
fA:
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(hk))))
	if Gw != 0 {
		goto fB
	}
	px = hk
fC:
	if px == 0 {
		cD = z
		et = pj
		goto e6
	}
	goto fy
e8:
	pf = 1
	pg = cD + pf
	*(*int32)(unsafe.Add(a, uint32(o))) = pg
	*(*int32)(unsafe.Add(a, uint32(aW))) = pe + pf
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	h = pg
	aQ = Gm
	cc = et
	goto au
aM:
	px = 0
	goto fC
i:
	if be == 0 {
		goto aM
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Gu == 0 {
		jG = A
		hj = B
		goto bJ
	}
	if uint32(B) < 4 {
		jG = A
		hj = B
		goto bJ
	}
	hi = A
	jE = B
fD:
	Gv = *(*int32)(unsafe.Add(a, uint32(hi)))
	ps = Gv ^ 0
	pt = -2139062144
	if (16843008-ps|ps)&pt != pt {
		cE = hi
		cF = jE
		goto N
	}
	pu = hi + 4
	jF = jE + -4
	if 3 < uint32(jF) {
		hi = pu
		jE = jF
		goto fD
	}
	jG = pu
	hj = jF
bJ:
	if hj == 0 {
		goto aM
	}
	cE = jG
	cF = hj
	goto N
bI:
	be = base.B2i32(bd != pi)
	A = z
	B = bd
	goto i
fz:
	eu = bd + -1
	pk = 0
	pl = base.B2i32(eu != pk)
	ev = z + 1
	if ev&3 == pk {
		be = pl
		A = ev
		B = eu
		goto i
	}
	if eu == 0 {
		be = pl
		A = ev
		B = eu
		goto i
	}
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if Gr == 0 {
		cE = ev
		cF = eu
		goto N
	}
	ew = bd + -2
	pm = 0
	pn = base.B2i32(ew != pm)
	ex = z + 2
	if ex&3 == pm {
		be = pn
		A = ex
		B = ew
		goto i
	}
	if ew == 0 {
		be = pn
		A = ex
		B = ew
		goto i
	}
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if Gs == 0 {
		cE = ex
		cF = ew
		goto N
	}
	ey = bd + -3
	po = 0
	pp = base.B2i32(ey != po)
	pq = 3
	ez = z + pq
	if ez&pq == po {
		be = pp
		A = ez
		B = ey
		goto i
	}
	if ey == 0 {
		be = pp
		A = ez
		B = ey
		goto i
	}
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if Gt == 0 {
		cE = ez
		cF = ey
		goto N
	}
	pr = bd + -4
	be = base.B2i32(pr != 0)
	A = z + 4
	B = pr
	goto i
fB:
	pw = pv + -1
	if pw != 0 {
		hk = hk + 1
		pv = pw
		goto fA
	}
	goto aM
ft:
	Gy = *(*int32)(unsafe.Add(a, uint32(ej)))
	pC = Gy
	goto fu
c:
	if pB == 0 {
		hw = h
		aY = aQ
		hx = cc
		goto bz
	}
	if aQ == -1 {
		jN = h
		goto fE
	}
	hv = h + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = hv
	G9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(hv) < uint32(G9) {
		goto fF
	}
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if Ha != aQ&255 {
		goto fG
	}
	qb = l0 + 476
	Hb = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = Hb + -1
	jN = hv
fE:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = m0
	Hc = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Hc
	switch int32(5) {
	case 0, 3:
		goto fH
	case 1, 2:
	default:
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = qc
	qd = qc
fI:
	qe = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = qe
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = qd
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = jN
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = l
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = qe
	if l == 0 {
		goto bK
	}
	if jN == 0 {
		goto bK
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Hg
bK:
	c = b
	d = 65
	goto a
bH:
	l = eA
	goto c
fx:
	if uint32(h) <= uint32(eB) {
		l = eB
		goto c
	}
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if GC != 116 {
		l = eB
		goto c
	}
	hm = cd + 2
	if uint32(h) <= uint32(hm) {
		l = hm
		goto c
	}
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if GD != 121 {
		l = hm
		goto c
	}
	hn = cd + 3
	if uint32(h) <= uint32(hn) {
		l = hn
		goto c
	}
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	if GE != 112 {
		l = hn
		goto c
	}
	ho = cd + 4
	if uint32(h) <= uint32(ho) {
		l = ho
		goto c
	}
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	if GF != 101 {
		l = ho
		goto c
	}
	hp = cd + 5
	if uint32(h) <= uint32(hp) {
		l = hp
		goto c
	}
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if GG != 58 {
		l = hp
		goto c
	}
	pF = cd + 6
	if uint32(h) <= uint32(pF) {
		l = pF
		goto c
	}
	pG = 12
	aX = cd + pG
	hq = GB + hl + pG
fJ:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(aX+-6))))
	if pH == 32 {
		goto fK
	}
	if pH != 9 {
		goto fL
	}
fK:
	pI = 1
	aX = aX + pI
	hq = hq + pI
	goto fJ
fL:
	if aQ == -1 {
		cG = h
		goto fM
	}
	hr = h + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = hr
	GH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(hr) < uint32(GH) {
		goto fN
	}
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if GI != aQ&255 {
		goto fO
	}
	pJ = l0 + 476
	GJ = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = GJ + -1
	cG = hr
fM:
	pK = aX + -6
	if uint32(cG) < uint32(aX) {
		goto av
	}
	GK = *(*int32)(unsafe.Add(a, uint32(pK)))
	GL = int32(*(*uint16)(unsafe.Add(a, uint32(aX+-2))))
	if GK^1869506409|(GL^25970) != 0 {
		goto av
	}
	if uint32(cG) <= uint32(aX) {
		goto fP
	}
	pL = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if pL < 0 {
		goto av
	}
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(pL<<2)+uint32(_consts[13]))))
	if GM&7 != 0 {
		goto av
	}
fP:
	if jf&1 != 0 {
		goto fQ
	}
	jI = cG
	pM = cc
fR:
	if jI == pM {
		goto fS
	}
	pN = l0 + 476
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	if uint32(pO) < 2147483647 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
aw:
	*(*int32)(unsafe.Add(a, uint32(l0+448))) = 1
fQ:
	G1 = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = cG
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = aX
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = G1
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = hq
	G2 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G2
	p9 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = p9
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = p9
	c = b
	d = 56
	goto a
fO:
	G7 = *(*int32)(unsafe.Add(a, _consts[10]))
	G8 = Fn12625(m, G7)
	a = m.M
	Fn4723(m, G8, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fN:
	G5 = *(*int32)(unsafe.Add(a, _consts[10]))
	G6 = Fn12625(m, G5)
	a = m.M
	Fn4723(m, G6, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	G3 = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = cG
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = pK
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = G3
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = hq + -6
	G4 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G4
	qa = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = qa
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = qa
	c = b
	d = 57
	goto a
fU:
	p6 = 0
	GY = m.G0
	p7 = 16
	jM = GY - p7
	m.G0 = jM
	*(*int32)(unsafe.Add(a, uint32(jM)+12)) = p6
	p8 = -1
	Fn485(m, l0, 16841349, p8, p8, p6)
	a = m.M
	m.G0 = jM + p7
	GZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = GZ
	goto aw
fS:
	GN = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if GN != 10 {
		goto aw
	}
	GO = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	GP = m.T0[GO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if GP != 0 {
		goto fV
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = GQ
	goto aw
fT:
	pP = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = jI + pP
	*(*int32)(unsafe.Add(a, uint32(pN))) = pO + pP
	goto aw
fV:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = C
	pQ = 0
	pR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = pR - C
	if C&3 == pQ {
		goto bL
	}
	if bf == 0 {
		goto bL
	}
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if GR != 0 {
		goto fW
	}
	cH = C
	cI = bf
O:
	hu = cH
	p3 = cI
fX:
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	if GX != 0 {
		goto fY
	}
	p5 = hu
fZ:
	if p5 == 0 {
		jI = C
		pM = pR
		goto fR
	}
	goto fU
aN:
	p5 = 0
	goto fZ
j:
	if bg == 0 {
		goto aN
	}
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if GV == 0 {
		jL = D
		ht = E
		goto bM
	}
	if uint32(E) < 4 {
		jL = D
		ht = E
		goto bM
	}
	hs = D
	jJ = E
f0:
	GW = *(*int32)(unsafe.Add(a, uint32(hs)))
	p0 = GW ^ 0
	p1 = -2139062144
	if (16843008-p0|p0)&p1 != p1 {
		cH = hs
		cI = jJ
		goto O
	}
	p2 = hs + 4
	jK = jJ + -4
	if 3 < uint32(jK) {
		hs = p2
		jJ = jK
		goto f0
	}
	jL = p2
	ht = jK
bM:
	if ht == 0 {
		goto aN
	}
	cH = jL
	cI = ht
	goto O
bL:
	bg = base.B2i32(bf != pQ)
	D = C
	E = bf
	goto j
fW:
	eC = bf + -1
	pS = 0
	pT = base.B2i32(eC != pS)
	eD = C + 1
	if eD&3 == pS {
		bg = pT
		D = eD
		E = eC
		goto j
	}
	if eC == 0 {
		bg = pT
		D = eD
		E = eC
		goto j
	}
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if GS == 0 {
		cH = eD
		cI = eC
		goto O
	}
	eE = bf + -2
	pU = 0
	pV = base.B2i32(eE != pU)
	eF = C + 2
	if eF&3 == pU {
		bg = pV
		D = eF
		E = eE
		goto j
	}
	if eE == 0 {
		bg = pV
		D = eF
		E = eE
		goto j
	}
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if GT == 0 {
		cH = eF
		cI = eE
		goto O
	}
	eG = bf + -3
	pW = 0
	pX = base.B2i32(eG != pW)
	pY = 3
	eH = C + pY
	if eH&pY == pW {
		bg = pX
		D = eH
		E = eG
		goto j
	}
	if eG == 0 {
		bg = pX
		D = eH
		E = eG
		goto j
	}
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if GU == 0 {
		cH = eH
		cI = eG
		goto O
	}
	pZ = bf + -4
	bg = base.B2i32(pZ != 0)
	D = C + 4
	E = pZ
	goto j
fY:
	p4 = p3 + -1
	if p4 != 0 {
		hu = hu + 1
		p3 = p4
		goto fX
	}
	goto aN
fG:
	Hj = *(*int32)(unsafe.Add(a, _consts[10]))
	Hk = Fn12625(m, Hj)
	a = m.M
	Fn4723(m, Hk, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	Hh = *(*int32)(unsafe.Add(a, _consts[10]))
	Hi = Fn12625(m, Hh)
	a = m.M
	Fn4723(m, Hi, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	Hd = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Hd
	He = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	qd = He
	goto fI
fq:
	if aY != -1 {
		goto f1
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	if Ho == 0 {
		goto f2
	}
	qj = 0
	Hp = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Hp
	switch int32(7) {
	case 0, 3:
		goto f3
	case 1, 2:
	default:
	}
	qk = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = qk
	ql = qk
f4:
	qm = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = qm
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = ql
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = qj
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = qj
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = qm
	c = b
	d = 67
	goto a
fr:
	Hm = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Hm
	Hn = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	qh = Hn
	goto fs
f1:
	if uint32(aY+-97) < 26 {
		goto aO
	}
	if 127 < aY {
		goto aO
	}
	if aY == 95 {
		goto aO
	}
	if 25 < uint32(aY+-65) {
		goto f5
	}
aO:
	eI = 0
	jQ = hw
	jR = aY
	cJ = eI
	cK = eI
	jS = hx
	cL = eI
	cM = eI
	cN = eI
f6:
	eJ = jR & -33
	if cJ != 0 {
		goto bN
	}
	if eJ != 66 {
		goto bN
	}
	bh = 1
	aZ = cK
	a0 = cL
	a1 = cM
	cO = cN
ax:
	cP = jQ
	eK = jS
f7:
	if cP == eK {
		goto f8
	}
	qr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(qr) < 2147483647 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 29
	ce = cP
	cf = -1
	cS = eK
aP:
	switch cf + -34 {
	case 0, 5:
		goto ga
	default:
		jQ = ce
		jR = cf
		cJ = bh
		cK = aZ
		jS = cS
		cL = a0
		cM = a1
		cN = cO
		goto f6
	}
f2:
	if qf == 11 {
		goto gb
	}
	hy = 67
gc:
	qn = 0
	Hs = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Hs
	switch hy + -60 {
	case 0, 3:
		goto gd
	case 1, 2:
		goto bO
	default:
	}
	if hy != 3 {
		goto bO
	}
gd:
	Ht = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	qp = Hu
ge:
	qq = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = qq
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = qp
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = qn
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = qn
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = qq
	c = b
	d = hy
	goto a
f3:
	Hq = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	ql = Hr
	goto f4
gb:
	hy = 0
	goto gc
bO:
	qo = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = qo
	qp = qo
	goto ge
ay:
	if e == 92 {
		goto gf
	}
	switch e + -34 {
	case 0, 5:
		goto gg
	default:
	}
	goto d8
gh:
	NN = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l0+468))) = NN
	x8 = l0 + 2708
	NO = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(l0+2712))) = NO
	dp = dm
	fV = dn
gi:
	if dp == fV {
		goto gj
	}
	x9 = l0 + 476
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	if uint32(ya) < 2147483647 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	ds = dp
	dt = -1
	it = fV
aQ:
	if dt != al {
		goto gl
	}
	du = ds
	yz = it
gm:
	if du == yz {
		goto gn
	}
	yA = l0 + 476
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	if uint32(yB) < 2147483647 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	co = du
	cp = -1
az:
	if cp != al {
		goto gq
	}
	cq = co
	y2 = 3
gr:
	as = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	On = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	lM = On + 1
	if lM < 150 {
		goto gs
	}
	y3 = 0
	Oo = m.G0
	y4 = 16
	lN = Oo - y4
	m.G0 = lN
	*(*int32)(unsafe.Add(a, uint32(lN)+12)) = y3
	y5 = -1
	Fn485(m, l0, 16839081, y5, y5, y3)
	a = m.M
	m.G0 = lN + y4
	Op = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Op
	switch int32(7) {
	case 0, 3:
		goto gt
	case 1, 2:
	default:
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = y6
	y7 = y6
gu:
	y8 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = y8
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = y7
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = cq
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = as
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = y8
	if as == 0 {
		goto bP
	}
	if cq == 0 {
		goto bP
	}
	Os = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Os
	Ot = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Ot
bP:
	c = b
	d = 67
	goto a
H:
	if cn == -1 {
		goto gv
	}
	x1 = k + 4
	NE = *(*int32)(unsafe.Add(a, uint32(x1)))
	lz = NE + -1
	*(*int32)(unsafe.Add(a, uint32(x1))) = lz
	NF = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(lz) < uint32(NF) {
		goto gw
	}
	NG = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	if NG != cn&255 {
		goto gx
	}
	x2 = k + 476
	NH = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = NH + -1
gv:
	x3 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	x4 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	NI = *(*int32)(unsafe.Add(a, uint32(k+480)))
	*(*int32)(unsafe.Add(a, uint32(n))) = NI
	switch int32(-58) {
	case 0, 3:
		goto gy
	case 1, 2:
	default:
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(k+464)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = x5
	x6 = x5
gz:
	x7 = -1
	*(*int32)(unsafe.Add(a, uint32(n+16))) = x7
	*(*int32)(unsafe.Add(a, uint32(n+12))) = x6
	*(*int32)(unsafe.Add(a, uint32(n+24))) = x4
	*(*int32)(unsafe.Add(a, uint32(n+20))) = x3
	*(*int32)(unsafe.Add(a, uint32(n+8))) = x7
	if x3 == 0 {
		goto bQ
	}
	if x4 == 0 {
		goto bQ
	}
	NL = *(*int32)(unsafe.Add(a, uint32(k+472)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = NL
	NM = *(*int32)(unsafe.Add(a, uint32(k+476)))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = NM
bQ:
	c = do
	d = 2
	goto a
gA:
	NA = Fn456(m, l0, lx, 16894858)
	a = m.M
	if NA != 0 {
		k = l0
		n = l2
		do = b
		cn = lx
		goto H
	}
	xX = 0
	NB = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = NB
	switch int32(7) {
	case 0, 3:
		goto gB
	case 1, 2:
	default:
	}
	xY = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xY
	xZ = xY
gC:
	x0 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = x0
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xZ
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = xX
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = xX
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = x0
	c = b
	d = 67
	goto a
bR:
	xS = Fn454(m, bK)
	a = m.M
	Nw = Fn456(m, bK, xS, 16783000)
	a = m.M
	if Nw != 0 {
		k = bK
		n = aS
		do = ly
		cn = xS
		goto H
	}
	xT = 0
	Nx = *(*int32)(unsafe.Add(a, uint32(bK+480)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Nx
	switch int32(7) {
	case 0, 3:
		goto gD
	case 1, 2:
	default:
	}
	xU = *(*int32)(unsafe.Add(a, uint32(bK+464)))
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = xU
	xV = xU
gE:
	xW = -1
	*(*int32)(unsafe.Add(a, uint32(aS+16))) = xW
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = xV
	*(*int32)(unsafe.Add(a, uint32(aS+24))) = xT
	*(*int32)(unsafe.Add(a, uint32(aS+20))) = xT
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = xW
	c = ly
	d = 67
	goto a
bS:
	if xR != 74 {
		goto gA
	}
	bK = l0
	aS = l2
	ly = b
	goto bR
bT:
	ip = Fn454(m, l0)
	a = m.M
	switch ip + -43 {
	case 0, 2:
		goto gF
	default:
	}
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(ip&255<<2)+uint32(_consts[13]))))
	if Ne&4 != 0 {
		goto bU
	}
	if ip == -1 {
		goto gG
	}
	xE = l0 + 4
	Nf = *(*int32)(unsafe.Add(a, uint32(xE)))
	lu = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(xE))) = lu
	Ng = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(lu) < uint32(Ng) {
		goto gH
	}
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	if Nh != ip&255 {
		goto gI
	}
	xF = l0 + 476
	Ni = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = Ni + -1
gG:
	Nj = Fn456(m, l0, io, 16894858)
	a = m.M
	if Nj != 0 {
		goto gJ
	}
	xG = 0
	Nk = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Nk
	switch int32(7) {
	case 0, 3:
		goto gK
	case 1, 2:
	default:
	}
	xH = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xH
	xI = xH
gL:
	xJ = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xJ
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xI
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = xG
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = xG
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = xJ
	c = b
	d = 67
	goto a
aR:
	xu = fU & -33
	if xu != 69 {
		lx = fU
		xR = xu
		goto bS
	}
	io = fU
	goto bT
bV:
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(lq&255<<2)+uint32(_consts[13]))))
	if M1&4 == 0 {
		fU = lq
		goto aR
	}
	xp = Fn457(m, l0)
	a = m.M
	if xp != 0 {
		fU = xp
		goto aR
	}
	xq = 0
	M2 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = M2
	switch int32(7) {
	case 0, 3:
		goto gM
	case 1, 2:
	default:
	}
	xr = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xr
	xs = xr
gN:
	xt = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xt
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xs
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = xq
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = xq
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = xt
	c = b
	d = 67
	goto a
bW:
	M0 = Fn454(m, l0)
	a = m.M
	lq = M0
	goto bV
aS:
	MX = *(*int32)(unsafe.Add(a, uint32(ej)))
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(MX))))
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(MY)+uint32(_consts[14]))))
	xo = MZ + -102
	if 14 < uint32(xo) {
		bP = dm
		e = al
		iA = dn
		goto ay
	}
	if int32(1)<<(uint(xo)%32)&20481 == 0 {
		bP = dm
		e = al
		iA = dn
		goto ay
	}
	switch al + -34 {
	case 0, 5:
		goto gh
	default:
		bP = dm
		e = al
		iA = dn
		goto ay
	}
f5:
	if aY == 13 {
		goto gO
	}
	c4 = aY
	bp = hw
	kl = hx
gP:
	if c4 == 10 {
		goto gQ
	}
	if c4 != 46 {
		goto gR
	}
	hP = bp
	sA = kl
gS:
	if hP == sA {
		goto gT
	}
	sB = l0 + 476
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	if uint32(sC) < 2147483647 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	bs = -1
aA:
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(bs&255<<2)+uint32(_consts[13]))))
	if Je&4 != 0 {
		lq = bs
		goto bV
	}
	if bs != 46 {
		kt = bs
		goto bX
	}
	kr = Fn454(m, l0)
	a = m.M
	if kr != 46 {
		goto gV
	}
	sX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	sY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Jf = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Jf
	switch int32(-8) {
	case 0, 3:
		goto gW
	case 1, 2:
	default:
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = sZ
	s0 = sZ
gX:
	s1 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = s1
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = s0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = sY
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = sX
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = s1
	if sX == 0 {
		goto bY
	}
	if sY == 0 {
		goto bY
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Ji
	Jj = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Jj
bY:
	c = b
	d = 52
	goto a
bZ:
	if a0|a1 != 0 {
		dm = ce
		al = cf
		dn = cS
		goto aS
	}
	bP = ce
	e = cf
	iA = cS
	goto ay
b0:
	qV = l0 + 32
	jZ = l0 + 4
	qW = l0 + 8
	qX = l0 + 476
	ch = jQ
	I = jR
	cT = 0
	eR = jS
aB:
	if uint32(I&-33+-65) < 26 {
		goto aT
	}
	if 127 < I {
		goto aT
	}
	if I == 95 {
		goto aT
	}
	if 9 < uint32(I+-48) {
		goto gY
	}
aT:
	if 127 < uint32(I) {
		goto gZ
	}
	eS = cT
g0:
	cU = ch
	eT = eR
g1:
	if cU == eT {
		goto g2
	}
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	if uint32(qY) < 2147483647 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(qV))) = 29
	ch = cU
	I = -1
	cT = eS
	eR = eT
	goto aB
ga:
	if aZ == 0 {
		goto b1
	}
	if bh == 0 {
		goto b1
	}
	cg = 16926463
I:
	HH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	qO = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	qP = 0
	HI = m.G0
	qQ = 16
	jY = HI - qQ
	m.G0 = jY
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = qP
	Fn485(m, l0, cg, HH-qO+1, ce-qO, qP)
	a = m.M
	m.G0 = jY + qQ
	qR = 0
	HJ = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = HJ
	switch int32(7) {
	case 0, 3:
		goto g4
	case 1, 2:
	default:
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = qS
	qT = qS
g5:
	qU = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = qU
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = qT
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = qR
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = qR
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = qU
	c = b
	d = 67
	goto a
bN:
	if cK != 0 {
		goto g6
	}
	if eJ == 85 {
		bh = cJ
		aZ = 1
		a0 = cL
		a1 = cM
		cO = cN
		goto ax
	}
g6:
	if cN != 0 {
		goto g7
	}
	if eJ == 82 {
		bh = cJ
		aZ = cK
		a0 = cL
		a1 = cM
		cO = 1
		goto ax
	}
g7:
	if cL != 0 {
		goto g8
	}
	if eJ == 70 {
		bh = cJ
		aZ = cK
		a0 = 1
		a1 = cM
		cO = cN
		goto ax
	}
g8:
	if cM != 0 {
		goto b0
	}
	if eJ != 84 {
		goto b0
	}
	bh = cJ
	aZ = cK
	a0 = cL
	a1 = 1
	cO = cN
	goto ax
b2:
	jX = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = jX
	ce = jX
	cf = qu
	cS = jX
	goto aP
g9:
	qL = 0
	HG = m.G0
	qM = 16
	jW = HG - qM
	m.G0 = jW
	*(*int32)(unsafe.Add(a, uint32(jW)+12)) = qL
	qN = -1
	Fn485(m, l0, 16841349, qN, qN, qL)
	a = m.M
	m.G0 = jW + qM
	goto b2
f8:
	qu = -1
	Hw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if Hw != 10 {
		ce = cP
		cf = qu
		cS = eK
		goto aP
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(hd)))
	Hy = m.T0[Hx].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Hy == 0 {
		goto b2
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(he))) = F
	qv = 0
	qw = *(*int32)(unsafe.Add(a, uint32(aV)))
	bi = qw - F
	if F&3 == qv {
		goto b3
	}
	if bi == 0 {
		goto b3
	}
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Hz != 0 {
		goto ha
	}
	cQ = F
	cR = bi
P:
	hB = cQ
	qI = cR
hb:
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if HF != 0 {
		goto hc
	}
	qK = hB
hd:
	if qK == 0 {
		cP = F
		eK = qw
		goto f7
	}
	goto g9
f9:
	qs = 1
	qt = cP + qs
	*(*int32)(unsafe.Add(a, uint32(o))) = qt
	*(*int32)(unsafe.Add(a, uint32(aW))) = qr + qs
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	ce = qt
	cf = Hv
	cS = eK
	goto aP
aU:
	qK = 0
	goto hd
k:
	if bj == 0 {
		goto aU
	}
	HD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if HD == 0 {
		jV = G
		hA = H
		goto b4
	}
	if uint32(H) < 4 {
		jV = G
		hA = H
		goto b4
	}
	hz = G
	jT = H
he:
	HE = *(*int32)(unsafe.Add(a, uint32(hz)))
	qF = HE ^ 0
	qG = -2139062144
	if (16843008-qF|qF)&qG != qG {
		cQ = hz
		cR = jT
		goto P
	}
	qH = hz + 4
	jU = jT + -4
	if 3 < uint32(jU) {
		hz = qH
		jT = jU
		goto he
	}
	jV = qH
	hA = jU
b4:
	if hA == 0 {
		goto aU
	}
	cQ = jV
	cR = hA
	goto P
b3:
	bj = base.B2i32(bi != qv)
	G = F
	H = bi
	goto k
ha:
	eL = bi + -1
	qx = 0
	qy = base.B2i32(eL != qx)
	eM = F + 1
	if eM&3 == qx {
		bj = qy
		G = eM
		H = eL
		goto k
	}
	if eL == 0 {
		bj = qy
		G = eM
		H = eL
		goto k
	}
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if HA == 0 {
		cQ = eM
		cR = eL
		goto P
	}
	eN = bi + -2
	qz = 0
	qA = base.B2i32(eN != qz)
	eO = F + 2
	if eO&3 == qz {
		bj = qA
		G = eO
		H = eN
		goto k
	}
	if eN == 0 {
		bj = qA
		G = eO
		H = eN
		goto k
	}
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if HB == 0 {
		cQ = eO
		cR = eN
		goto P
	}
	eP = bi + -3
	qB = 0
	qC = base.B2i32(eP != qB)
	qD = 3
	eQ = F + qD
	if eQ&qD == qB {
		bj = qC
		G = eQ
		H = eP
		goto k
	}
	if eP == 0 {
		bj = qC
		G = eQ
		H = eP
		goto k
	}
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if HC == 0 {
		cQ = eQ
		cR = eP
		goto P
	}
	qE = bi + -4
	bj = base.B2i32(qE != 0)
	G = F + 4
	H = qE
	goto k
hc:
	qJ = qI + -1
	if qJ != 0 {
		hB = hB + 1
		qI = qJ
		goto hb
	}
	goto aU
b1:
	if aZ == 0 {
		goto hf
	}
	if cO != 0 {
		cg = 16926349
		goto I
	}
hf:
	if a0 == 0 {
		goto hg
	}
	if aZ != 0 {
		cg = 16926387
		goto I
	}
hg:
	if a1 == 0 {
		goto hh
	}
	if aZ != 0 {
		cg = 16926235
		goto I
	}
hh:
	if a0 == 0 {
		goto hi
	}
	if bh != 0 {
		cg = 16926425
		goto I
	}
hi:
	if a1 == 0 {
		goto hj
	}
	if bh != 0 {
		cg = 16926311
		goto I
	}
hj:
	if a1 == 0 {
		goto bZ
	}
	if a0 == 0 {
		goto bZ
	}
	cg = 16926273
	goto I
g4:
	HK = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = HK
	HL = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	qT = HL
	goto g5
b5:
	kg = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = kg
	ch = kg
	I = q1
	cT = eS
	eR = kg
	goto aB
gY:
	if I == -1 {
		rm = ch
		goto hk
	}
	hF = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = hF
	HY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(hF) < uint32(HY) {
		goto hl
	}
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if HZ != I&255 {
		goto hm
	}
	rl = l0 + 476
	H0 = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = H0 + -1
	rm = hF
hk:
	if cT == 0 {
		goto Q
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if H1 != 0 {
		goto Q
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(l0+2696)))
	if H2 != 0 {
		goto R
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ro = 0
	g = Fn3050(m, rn, rm-rn, 1, ro, ro)
	a = m.M
	if g != 0 {
		goto hn
	}
	rp = 0
	H3 = *(*int32)(unsafe.Add(a, _consts[15]))
	H4 = *(*int32)(unsafe.Add(a, _consts[1]))
	rq = *(*int32)(unsafe.Add(a, uint32(H4+88)))
	if rq == rp {
		rr = rp
		goto ho
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(rq+4)))
	rr = H5
ho:
	H6 = Fn4118(m, rr, H3)
	a = m.M
	if H6 == 0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
R:
	sa = 0
	IH = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = IH
	switch int32(7) {
	case 0, 3:
		goto hq
	case 1, 2:
	default:
	}
	sb = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = sb
	sc = sb
hr:
	sd = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = sd
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = sc
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = sa
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = sa
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = sd
	c = b
	d = 67
	goto a
gZ:
	eS = 1
	goto g0
hs:
	ri = 0
	HX = m.G0
	rj = 16
	j3 = HX - rj
	m.G0 = j3
	*(*int32)(unsafe.Add(a, uint32(j3)+12)) = ri
	rk = -1
	Fn485(m, l0, 16841349, rk, rk, ri)
	a = m.M
	m.G0 = j3 + rj
	goto b5
g2:
	q1 = -1
	HN = *(*int32)(unsafe.Add(a, uint32(qV)))
	if HN != 10 {
		ch = cU
		I = q1
		cT = eS
		eR = eT
		goto aB
	}
	HO = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	HP = m.T0[HO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if HP == 0 {
		goto b5
	}
	J = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = J
	q2 = 0
	q3 = *(*int32)(unsafe.Add(a, uint32(qW)))
	bk = q3 - J
	if J&3 == q2 {
		goto b6
	}
	if bk == 0 {
		goto b6
	}
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if HQ != 0 {
		goto ht
	}
	cV = J
	cW = bk
S:
	hE = cV
	rf = cW
hu:
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	if HW != 0 {
		goto hv
	}
	rh = hE
hw:
	if rh == 0 {
		cU = J
		eT = q3
		goto g1
	}
	goto hs
g3:
	qZ = 1
	q0 = cU + qZ
	*(*int32)(unsafe.Add(a, uint32(jZ))) = q0
	*(*int32)(unsafe.Add(a, uint32(qX))) = qY + qZ
	HM = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	ch = q0
	I = HM
	cT = eS
	eR = eT
	goto aB
aV:
	rh = 0
	goto hw
l:
	if bl == 0 {
		goto aV
	}
	HU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if HU == 0 {
		j2 = K
		hD = L
		goto b7
	}
	if uint32(L) < 4 {
		j2 = K
		hD = L
		goto b7
	}
	hC = K
	j0 = L
hx:
	HV = *(*int32)(unsafe.Add(a, uint32(hC)))
	rc = HV ^ 0
	rd = -2139062144
	if (16843008-rc|rc)&rd != rd {
		cV = hC
		cW = j0
		goto S
	}
	re = hC + 4
	j1 = j0 + -4
	if 3 < uint32(j1) {
		hC = re
		j0 = j1
		goto hx
	}
	j2 = re
	hD = j1
b7:
	if hD == 0 {
		goto aV
	}
	cV = j2
	cW = hD
	goto S
b6:
	bl = base.B2i32(bk != q2)
	K = J
	L = bk
	goto l
ht:
	eU = bk + -1
	q4 = 0
	q5 = base.B2i32(eU != q4)
	eV = J + 1
	if eV&3 == q4 {
		bl = q5
		K = eV
		L = eU
		goto l
	}
	if eU == 0 {
		bl = q5
		K = eV
		L = eU
		goto l
	}
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if HR == 0 {
		cV = eV
		cW = eU
		goto S
	}
	eW = bk + -2
	q6 = 0
	q7 = base.B2i32(eW != q6)
	eX = J + 2
	if eX&3 == q6 {
		bl = q7
		K = eX
		L = eW
		goto l
	}
	if eW == 0 {
		bl = q7
		K = eX
		L = eW
		goto l
	}
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if HS == 0 {
		cV = eX
		cW = eW
		goto S
	}
	eY = bk + -3
	q8 = 0
	q9 = base.B2i32(eY != q8)
	ra = 3
	eZ = J + ra
	if eZ&ra == q8 {
		bl = q9
		K = eZ
		L = eY
		goto l
	}
	if eY == 0 {
		bl = q9
		K = eZ
		L = eY
		goto l
	}
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if HT == 0 {
		cV = eZ
		cW = eY
		goto S
	}
	rb = bk + -4
	bl = base.B2i32(rb != 0)
	K = J + 4
	L = rb
	goto l
hv:
	rg = rf + -1
	if rg != 0 {
		hE = hE + 1
		rf = rg
		goto hu
	}
	goto aV
hm:
	IM = *(*int32)(unsafe.Add(a, _consts[10]))
	IN = Fn12625(m, IM)
	a = m.M
	Fn4723(m, IN, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	IK = *(*int32)(unsafe.Add(a, _consts[10]))
	IL = Fn12625(m, IK)
	a = m.M
	Fn4723(m, IL, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 17
	goto R
Q:
	r5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	r6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	IC = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = IC
	switch int32(-59) {
	case 0, 3:
		goto hy
	case 1, 2:
	default:
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = r7
	r8 = r7
hz:
	r9 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = r9
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = r8
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = r6
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = r5
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = r9
	if r5 == 0 {
		goto b8
	}
	if r6 == 0 {
		goto b8
	}
	IF = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = IG
b8:
	c = b
	d = 1
	goto a
hn:
	j4 = 0
	cX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if cX == j4 {
		cY = j4
		goto T
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	j6 = int32(uint32(j5)>>2) & 7
	if j5&32 == 0 {
		goto hA
	}
	if j5&64 != 0 {
		goto hB
	}
	rs = 28
hC:
	ci = g + rs
hD:
	switch j6 + -1 {
	case 0:
		goto hE
	case 1:
		goto hF
	default:
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(ci)))
	hG = Ia
b9:
	Ib = Fn3017(m, hG)
	a = m.M
	if hG == 95 {
		goto hG
	}
	if Ib == 0 {
		cY = j4
		goto T
	}
hG:
	if cX < 2 {
		cY = 1
		goto T
	}
	switch j6 + -1 {
	case 0:
		goto hH
	case 1:
		goto hI
	default:
	}
	j9 = 1
	ka = ci + 4
hJ:
	Ig = *(*int32)(unsafe.Add(a, uint32(ka)))
	Ih = Fn3018(m, Ig)
	a = m.M
	if Ih == 0 {
		cY = j9
		goto T
	}
	rv = j9 + 1
	if cX != rv {
		j9 = rv
		ka = ka + 4
		goto hJ
	}
ca:
	cY = cX
T:
	cZ = cY
hK:
	rw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if rw <= cZ {
		goto hL
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	kb = e0 & 32
	switch int32(uint32(e0)>>2)&7 + -1 {
	case 0:
		goto hM
	case 1:
		goto hN
	default:
	}
	if kb == 0 {
		goto hO
	}
	if e0&64 != 0 {
		goto hP
	}
	rB = 28
hQ:
	rC = g + rB
hR:
	In = *(*int32)(unsafe.Add(a, uint32(rC+cZ<<2)))
	bm = In
cb:
	e1 = cZ + 1
	if rw <= e1 {
		hL = g
		goto cc
	}
	e2 = 0
	hI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if e1 < hI {
		goto hS
	}
	Io = Fn3182(m, g)
	a = m.M
	aR = Io
U:
	rP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rP {
		goto cd
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = rQ
	if rQ != 0 {
		goto cd
	}
	Fn2144(m, g)
	a = m.M
cd:
	if aR == 0 {
		goto hT
	}
	rR = 0
	kd = Fn3092(m, aR, rR, rR)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < rS {
		goto ce
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = rT
	if rT != 0 {
		goto ce
	}
	Fn2144(m, aR)
	a = m.M
ce:
	if kd != 0 {
		goto hU
	}
hT:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 17
	goto R
hL:
	r3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r3 {
		goto Q
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r4
	if r4 != 0 {
		goto Q
	}
	Fn2144(m, g)
	a = m.M
	goto Q
hA:
	H7 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ci = H7
	goto hD
hB:
	rs = 20
	goto hC
hF:
	H9 = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	hG = H9
	goto b9
hE:
	H8 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	hG = H8
	goto b9
hI:
	j7 = 1
	j8 = ci + 2
hV:
	Ie = int32(*(*uint16)(unsafe.Add(a, uint32(j8))))
	If = Fn3018(m, Ie)
	a = m.M
	if If == 0 {
		cY = j7
		goto T
	}
	ru = j7 + 1
	if cX != ru {
		j7 = ru
		j8 = j8 + 2
		goto hV
	}
	goto ca
hH:
	hH = j6
hW:
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(ci+hH))))
	Id = Fn3018(m, Ic)
	a = m.M
	if Id == 0 {
		cZ = hH
		goto hK
	}
	rt = hH + 1
	if cX != rt {
		hH = rt
		goto hW
	}
	goto ca
hN:
	if kb == 0 {
		goto hX
	}
	if e0&64 != 0 {
		goto hY
	}
	rz = 28
hZ:
	rA = g + rz
h0:
	Il = int32(*(*uint16)(unsafe.Add(a, uint32(rA+cZ<<1))))
	bm = Il
	goto cb
hM:
	if kb == 0 {
		goto h1
	}
	if e0&64 != 0 {
		goto h2
	}
	rx = 28
h3:
	ry = g + rx
h4:
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(ry+cZ))))
	bm = Ij
	goto cb
h1:
	Ii = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ry = Ii
	goto h4
h2:
	rx = 20
	goto h3
hX:
	Ik = *(*int32)(unsafe.Add(a, uint32(g+28)))
	rA = Ik
	goto h0
hY:
	rz = 20
	goto hZ
hO:
	Im = *(*int32)(unsafe.Add(a, uint32(g+28)))
	rC = Im
	goto hR
hP:
	rB = 20
	goto hQ
cc:
	rU = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < rU {
		goto cf
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = rV
	if rV != 0 {
		goto cf
	}
	Fn2144(m, hL)
	a = m.M
cf:
	if 1114111 < uint32(bm) {
		rW = 0
		goto h5
	}
	Ix = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bm)>>6)&67108862)+uint32(_consts[7]))))
	Iy = int32(*(*uint16)(unsafe.Add(a, uint32(Ix<<8|bm&127<<1)+uint32(_consts[8]))))
	rW = Iy
h5:
	Iz = int32(*(*uint16)(unsafe.Add(a, uint32(rW<<4)+uint32(_consts[9]))))
	if int32(uint32(Iz)>>10)&1 == 0 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bm
	rX = b + 192
	IA = m.G0
	rY = 16
	ke = IA - rY
	m.G0 = ke
	*(*int32)(unsafe.Add(a, uint32(ke)+12)) = rX
	rZ = -1
	Fn485(m, l0, 17036644, rZ, rZ, rX)
	a = m.M
	m.G0 = ke + rY
	goto R
hS:
	if e1 < hI {
		goto h7
	}
	kc = hI
h8:
	if !(-1 < kc) {
		Ip = 0
		Iq = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, Iq, 16929449)
		a = m.M
		aR = Ip
		goto U
	}
	rD = 20275416
	if e1 < e2 {
		hK = rD
		goto aC
	}
	if hI <= e2 {
		hK = rD
		goto aC
	}
	e3 = kc - e2
	hJ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if hJ&64 == 0 {
		goto h9
	}
	if hJ&32 == 0 {
		goto ia
	}
	rE = g + 20
ib:
	rF = rE + e2
	if e3 != 1 {
		goto ic
	}
	rG = int32(*(*int8)(unsafe.Add(a, uint32(rF))))
	rH = rG & 255
	if rG < 0 {
		goto id
	}
	rI = rH*24 + 20302276
ie:
	aR = rI
	goto U
h7:
	kc = e1
	goto h8
aC:
	aR = hK
	goto U
h9:
	rM = g + 28
	rN = int32(uint32(hJ)>>2) & 7
	if hJ&32 != 0 {
		rO = rM
		goto ig
	}
	It = *(*int32)(unsafe.Add(a, uint32(rM)))
	rO = It
ig:
	Iu = Fn3056(m, rN, rO+rN*e2, e3)
	a = m.M
	hK = Iu
	goto aC
ia:
	Ir = *(*int32)(unsafe.Add(a, uint32(g+28)))
	rE = Ir
	goto ib
ic:
	c0 = Fn3042(m, e3, 127)
	a = m.M
	if c0 != 0 {
		goto ih
	}
	aR = 0
	goto U
id:
	rI = rH<<5 + 20301252
	goto ie
ih:
	rJ = *(*int32)(unsafe.Add(a, uint32(c0+16)))
	if rJ&32 == 0 {
		goto ii
	}
	if rJ&64 != 0 {
		goto ij
	}
	rK = 28
ik:
	rL = c0 + rK
il:
	if e3 == 0 {
		hK = c0
		goto aC
	}
	base.MemoryCopy(m, rL, rF, e3)
	aR = c0
	goto U
ii:
	Is = *(*int32)(unsafe.Add(a, uint32(c0+28)))
	rL = Is
	goto il
ij:
	rK = 20
	goto ik
hU:
	Iv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Iw = *(*int32)(unsafe.Add(a, uint32(kd+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Iv + Iw
	hL = kd
	goto cc
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	r0 = b + 176
	IB = m.G0
	r1 = 16
	kf = IB - r1
	m.G0 = kf
	*(*int32)(unsafe.Add(a, uint32(kf)+12)) = r0
	r2 = -1
	Fn485(m, l0, 16969770, r2, r2, r0)
	a = m.M
	m.G0 = kf + r1
	goto R
hy:
	ID = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = ID
	IE = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	r8 = IE
	goto hz
hq:
	II = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = II
	IJ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	sc = IJ
	goto hr
cg:
	lp = Fn457(m, l0)
	a = m.M
	if lp == 46 {
		goto bW
	}
	if lp != 0 {
		fU = lp
		goto aR
	}
	xk = 0
	MU = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = MU
	switch int32(7) {
	case 0, 3:
		goto im
	case 1, 2:
	default:
	}
	xl = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xl
	xm = xl
in:
	xn = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xn
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xm
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = xk
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = xk
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = xn
	c = b
	d = 67
	goto a
aW:
	if EJ&4 == 0 {
		dm = ln
		al = -1
		dn = lo
		goto aS
	}
	goto cg
ch:
	lm = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = lm
	ln = lm
	lo = lm
	goto aW
gO:
	c1 = hw
	e4 = hx
io:
	if c1 == e4 {
		goto ip
	}
	se = *(*int32)(unsafe.Add(a, uint32(aW)))
	if !(uint32(se) < 2147483647) {
		*(*int32)(unsafe.Add(a, uint32(aU))) = 29
		ln = c1
		lo = e4
		goto aW
	}
	sy = 1
	sz = c1 + sy
	*(*int32)(unsafe.Add(a, uint32(o))) = sz
	*(*int32)(unsafe.Add(a, uint32(aW))) = se + sy
	IZ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	c4 = IZ
	bp = sz
	kl = e4
	goto gP
iq:
	sv = 0
	IY = m.G0
	sw = 16
	kk = IY - sw
	m.G0 = kk
	*(*int32)(unsafe.Add(a, uint32(kk)+12)) = sv
	sx = -1
	Fn485(m, l0, 16841349, sx, sx, sv)
	a = m.M
	m.G0 = kk + sw
	goto ch
ip:
	IO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if IO != 10 {
		ln = c1
		lo = e4
		goto aW
	}
	IP = *(*int32)(unsafe.Add(a, uint32(hd)))
	IQ = m.T0[IP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if IQ == 0 {
		goto ch
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(he))) = N
	sf = 0
	sg = *(*int32)(unsafe.Add(a, uint32(aV)))
	bn = sg - N
	if N&3 == sf {
		goto ci
	}
	if bn == 0 {
		goto ci
	}
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if IR != 0 {
		goto ir
	}
	c2 = N
	c3 = bn
V:
	hO = c2
	ss = c3
is:
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	if IX != 0 {
		goto it
	}
	su = hO
iu:
	if su == 0 {
		c1 = N
		e4 = sg
		goto io
	}
	goto iq
aX:
	su = 0
	goto iu
m:
	if bo == 0 {
		goto aX
	}
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if IV == 0 {
		kj = O
		hN = P
		goto cj
	}
	if uint32(P) < 4 {
		kj = O
		hN = P
		goto cj
	}
	hM = O
	kh = P
iv:
	IW = *(*int32)(unsafe.Add(a, uint32(hM)))
	sp = IW ^ 0
	sq = -2139062144
	if (16843008-sp|sp)&sq != sq {
		c2 = hM
		c3 = kh
		goto V
	}
	sr = hM + 4
	ki = kh + -4
	if 3 < uint32(ki) {
		hM = sr
		kh = ki
		goto iv
	}
	kj = sr
	hN = ki
cj:
	if hN == 0 {
		goto aX
	}
	c2 = kj
	c3 = hN
	goto V
ci:
	bo = base.B2i32(bn != sf)
	O = N
	P = bn
	goto m
ir:
	e5 = bn + -1
	sh = 0
	si = base.B2i32(e5 != sh)
	e6 = N + 1
	if e6&3 == sh {
		bo = si
		O = e6
		P = e5
		goto m
	}
	if e5 == 0 {
		bo = si
		O = e6
		P = e5
		goto m
	}
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if IS == 0 {
		c2 = e6
		c3 = e5
		goto V
	}
	e7 = bn + -2
	sj = 0
	sk = base.B2i32(e7 != sj)
	e8 = N + 2
	if e8&3 == sj {
		bo = sk
		O = e8
		P = e7
		goto m
	}
	if e7 == 0 {
		bo = sk
		O = e8
		P = e7
		goto m
	}
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if IT == 0 {
		c2 = e8
		c3 = e7
		goto V
	}
	e9 = bn + -3
	sl = 0
	sm = base.B2i32(e9 != sl)
	sn = 3
	fa = N + sn
	if fa&sn == sl {
		bo = sm
		O = fa
		P = e9
		goto m
	}
	if e9 == 0 {
		bo = sm
		O = fa
		P = e9
		goto m
	}
	IU = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if IU == 0 {
		c2 = fa
		c3 = e9
		goto V
	}
	so = bn + -4
	bo = base.B2i32(so != 0)
	O = N + 4
	P = so
	goto m
it:
	st = ss + -1
	if st != 0 {
		hO = hO + 1
		ss = st
		goto is
	}
	goto aX
gQ:
	w7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0+448))) = w7
	if jf&w7 == 0 {
		goto iw
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	if Mz < 1 {
		goto ix
	}
iw:
	MA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if MA != 0 {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(l0+472))) = -1
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = w8
	jg = w8
	goto bn
gR:
	Jx = int32(*(*uint8)(unsafe.Add(a, uint32(c4<<2)+uint32(_consts[13]))))
	if Jx&4 != 0 {
		goto iz
	}
	dm = bp
	al = c4
	dn = kl
	goto aS
iA:
	sU = 0
	Jc = m.G0
	sV = 16
	kq = Jc - sV
	m.G0 = kq
	*(*int32)(unsafe.Add(a, uint32(kq)+12)) = sU
	sW = -1
	Fn485(m, l0, 16841349, sW, sW, sU)
	a = m.M
	m.G0 = kq + sV
	Jd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Jd
	bs = km
	goto aA
gT:
	km = -1
	I1 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if I1 != 10 {
		bs = km
		goto aA
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	I3 = m.T0[I2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if I3 != 0 {
		goto iB
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = I4
	bs = km
	goto aA
gU:
	sD = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = hP + sD
	*(*int32)(unsafe.Add(a, uint32(sB))) = sC + sD
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	bs = I0
	goto aA
iB:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = Q
	sE = 0
	sF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bq = sF - Q
	if Q&3 == sE {
		goto ck
	}
	if bq == 0 {
		goto ck
	}
	I5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if I5 != 0 {
		goto iC
	}
	c5 = Q
	c6 = bq
W:
	hS = c5
	sR = c6
iD:
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	if Jb != 0 {
		goto iE
	}
	sT = hS
iF:
	if sT == 0 {
		hP = Q
		sA = sF
		goto gS
	}
	goto iA
aY:
	sT = 0
	goto iF
n:
	if br == 0 {
		goto aY
	}
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if I9 == 0 {
		kp = R
		hR = S
		goto cl
	}
	if uint32(S) < 4 {
		kp = R
		hR = S
		goto cl
	}
	hQ = R
	kn = S
iG:
	Ja = *(*int32)(unsafe.Add(a, uint32(hQ)))
	sO = Ja ^ 0
	sP = -2139062144
	if (16843008-sO|sO)&sP != sP {
		c5 = hQ
		c6 = kn
		goto W
	}
	sQ = hQ + 4
	ko = kn + -4
	if 3 < uint32(ko) {
		hQ = sQ
		kn = ko
		goto iG
	}
	kp = sQ
	hR = ko
cl:
	if hR == 0 {
		goto aY
	}
	c5 = kp
	c6 = hR
	goto W
ck:
	br = base.B2i32(bq != sE)
	R = Q
	S = bq
	goto n
iC:
	fb = bq + -1
	sG = 0
	sH = base.B2i32(fb != sG)
	fc = Q + 1
	if fc&3 == sG {
		br = sH
		R = fc
		S = fb
		goto n
	}
	if fb == 0 {
		br = sH
		R = fc
		S = fb
		goto n
	}
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if I6 == 0 {
		c5 = fc
		c6 = fb
		goto W
	}
	fd = bq + -2
	sI = 0
	sJ = base.B2i32(fd != sI)
	fe = Q + 2
	if fe&3 == sI {
		br = sJ
		R = fe
		S = fd
		goto n
	}
	if fd == 0 {
		br = sJ
		R = fe
		S = fd
		goto n
	}
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if I7 == 0 {
		c5 = fe
		c6 = fd
		goto W
	}
	ff = bq + -3
	sK = 0
	sL = base.B2i32(ff != sK)
	sM = 3
	fg = Q + sM
	if fg&sM == sK {
		br = sL
		R = fg
		S = ff
		goto n
	}
	if ff == 0 {
		br = sL
		R = fg
		S = ff
		goto n
	}
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if I8 == 0 {
		c5 = fg
		c6 = ff
		goto W
	}
	sN = bq + -4
	br = base.B2i32(sN != 0)
	R = Q + 4
	S = sN
	goto n
iE:
	sS = sR + -1
	if sS != 0 {
		hS = hS + 1
		sR = sS
		goto iD
	}
	goto aY
bX:
	if kt == -1 {
		goto iH
	}
	s4 = l0 + 4
	Jo = *(*int32)(unsafe.Add(a, uint32(s4)))
	ku = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(s4))) = ku
	Jp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ku) < uint32(Jp) {
		goto iI
	}
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	if Jq != kt&255 {
		goto iJ
	}
	s5 = l0 + 476
	Jr = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = Jr + -1
iH:
	s6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Js = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Js
	switch int32(-37) {
	case 0, 3:
		goto iK
	case 1, 2:
	default:
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = s8
	s9 = s8
iL:
	ta = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = ta
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = s9
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = s7
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = s6
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = ta
	if s6 == 0 {
		goto cm
	}
	if s7 == 0 {
		goto cm
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Jv
	Jw = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Jw
cm:
	c = b
	d = 23
	goto a
gV:
	if kr == -1 {
		goto iM
	}
	s2 = l0 + 4
	Jk = *(*int32)(unsafe.Add(a, uint32(s2)))
	ks = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(s2))) = ks
	Jl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ks) < uint32(Jl) {
		goto iN
	}
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	if Jm != kr&255 {
		goto iO
	}
	s3 = l0 + 476
	Jn = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = Jn + -1
iM:
	kt = 46
	goto bX
gW:
	Jg = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	s0 = Jh
	goto gX
iO:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iN:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iJ:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iI:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iK:
	Jt = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Jt
	Ju = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	s9 = Ju
	goto iL
iz:
	if c4 != 48 {
		goto cg
	}
	tb = Fn454(m, l0)
	a = m.M
	switch tb&-33 + -66 {
	case 0:
		goto iP
	default:
	case 13:
		goto iQ
	case 22:
		goto iR
	}
	ih = l0 + 8
	vB = l0 + 32
	vC = l0 + 476
	cm = tb
X:
	if cm != 95 {
		ij = cm
		goto cn
	}
	ii = Fn454(m, l0)
	a = m.M
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(ii&255<<2)+uint32(_consts[13]))))
	if Le&4 != 0 {
		ij = ii
		goto cn
	}
	if ii == -1 {
		goto iS
	}
	vD = l0 + 4
	Lf = *(*int32)(unsafe.Add(a, uint32(vD)))
	k3 = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(vD))) = k3
	Lg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(k3) < uint32(Lg) {
		goto iT
	}
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	if Lh != ii&255 {
		goto iU
	}
	vE = l0 + 476
	Li = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = Li + -1
iS:
	vF = 0
	Lj = m.G0
	vG = 16
	k4 = Lj - vG
	m.G0 = k4
	*(*int32)(unsafe.Add(a, uint32(k4)+12)) = vF
	vH = -1
	Fn485(m, l0, 16894548, vH, vH, vF)
	a = m.M
	m.G0 = k4 + vG
	vI = 0
	Lk = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Lk
	switch int32(7) {
	case 0, 3:
		goto iV
	case 1, 2:
	default:
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = vJ
	vK = vJ
iW:
	vL = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = vL
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = vK
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = vI
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = vI
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = vL
	c = b
	d = 67
	goto a
Y:
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(bJ&255<<2)+uint32(_consts[13]))))
	if Mm&4 == 0 {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bJ
	wR = b + 208
	Mn = m.G0
	wS = 16
	lh = Mn - wS
	m.G0 = lh
	*(*int32)(unsafe.Add(a, uint32(lh)+12)) = wR
	wT = -1
	Fn485(m, l0, 16894462, wT, wT, wR)
	a = m.M
	m.G0 = lh + wS
	wU = 0
	Mo = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Mo
	switch int32(7) {
	case 0, 3:
		goto iY
	case 1, 2:
	default:
	}
	wV = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = wV
	wW = wV
iZ:
	wX = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = wX
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = wW
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = wU
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = wU
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = wX
	c = b
	d = 67
	goto a
i0:
	L4 = int32(*(*uint8)(unsafe.Add(a, uint32(dh&255<<2)+uint32(_consts[13]))))
	if L4&4 == 0 {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dh
	wB = b + 240
	Ma = m.G0
	wC = 16
	le = Ma - wC
	m.G0 = le
	*(*int32)(unsafe.Add(a, uint32(le)+12)) = wB
	wD = -1
	Fn485(m, l0, 16894285, wD, wD, wB)
	a = m.M
	m.G0 = le + wC
	wE = 0
	Mb = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Mb
	switch int32(7) {
	case 0, 3:
		goto i2
	case 1, 2:
	default:
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = wF
	wG = wF
i3:
	wH = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = wH
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = wG
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = wE
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = wE
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = wH
	c = b
	d = 67
	goto a
i4:
	if bv == -1 {
		goto i5
	}
	ws = l0 + 4
	LU = *(*int32)(unsafe.Add(a, uint32(ws)))
	lc = LU + -1
	*(*int32)(unsafe.Add(a, uint32(ws))) = lc
	LV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(lc) < uint32(LV) {
		goto i6
	}
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(lc))))
	if LW != bv&255 {
		goto i7
	}
	wt = l0 + 476
	LX = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = LX + -1
i5:
	wu = 0
	LY = m.G0
	wv = 16
	ld = LY - wv
	m.G0 = ld
	*(*int32)(unsafe.Add(a, uint32(ld)+12)) = wu
	ww = -1
	Fn485(m, l0, 16894520, ww, ww, wu)
	a = m.M
	m.G0 = ld + wv
	wx = 0
	LZ = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = LZ
	switch int32(7) {
	case 0, 3:
		goto i8
	case 1, 2:
	default:
	}
	wy = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = wy
	wz = wy
i9:
	wA = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = wA
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = wz
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = wx
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = wx
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = wA
	c = b
	d = 67
	goto a
iP:
	KO = Fn454(m, l0)
	a = m.M
	u0 = l0 + 8
	kU = l0 + 4
	u1 = l0 + 476
	kV = KO
ja:
	if kV != 95 {
		dh = kV
		goto jb
	}
	KP = Fn454(m, l0)
	a = m.M
	dh = KP
jb:
	if uint32(dh+-50) < 4294967294 {
		goto i0
	}
	KQ = *(*int32)(unsafe.Add(a, uint32(u0)))
	KR = *(*int32)(unsafe.Add(a, uint32(kU)))
	u2 = KQ
	fG = KR
co:
	if fG == u2 {
		goto jc
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(u1)))
	if uint32(u3) < 2147483647 {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	bF = -1
aD:
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(bF&255<<2)+uint32(_consts[13]))))
	if K5&4 == 0 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bF
	vq = b + 256
	K6 = m.G0
	vr = 16
	k2 = K6 - vr
	m.G0 = k2
	*(*int32)(unsafe.Add(a, uint32(k2)+12)) = vq
	vs = -1
	Fn485(m, l0, 16894285, vs, vs, vq)
	a = m.M
	m.G0 = k2 + vr
	vt = 0
	K7 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K7
	switch int32(7) {
	case 0, 3:
		goto jf
	case 1, 2:
	default:
	}
	vu = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = vu
	vv = vu
jg:
	vw = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = vw
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = vv
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = vt
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = vt
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = vw
	c = b
	d = 67
	goto a
iQ:
	J9 = Fn454(m, l0)
	a = m.M
	h4 = l0 + 8
	dc = l0 + 4
	t2 = l0 + 32
	t3 = l0 + 2748
	t4 = l0 + 2708
	h5 = l0 + 476
	kG = J9
jh:
	if kG != 95 {
		kM = kG
		goto cp
	}
	Ka = *(*int32)(unsafe.Add(a, uint32(h4)))
	Kb = *(*int32)(unsafe.Add(a, uint32(dc)))
	h6 = Kb
	t5 = Ka
ji:
	if h6 == t5 {
		goto jj
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if uint32(t6) < 2147483647 {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	bJ = -1
	goto Y
iR:
	Jy = Fn454(m, l0)
	a = m.M
	cj = l0 + 8
	a2 = l0 + 4
	hT = l0 + 32
	tc = l0 + 2748
	td = l0 + 2708
	hU = l0 + 476
	kv = Jy
jl:
	if kv != 95 {
		bv = kv
		goto Z
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(cj)))
	JA = *(*int32)(unsafe.Add(a, uint32(a2)))
	hV = JA
	te = Jz
jm:
	if hV == te {
		goto jn
	}
	tf = *(*int32)(unsafe.Add(a, uint32(hU)))
	if uint32(tf) < 2147483647 {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = 29
	bv = -1
Z:
	JP = int32(*(*uint8)(unsafe.Add(a, uint32(bv&255<<2)+uint32(_consts[13]))))
	if JP&16 == 0 {
		goto i4
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(cj)))
	JR = *(*int32)(unsafe.Add(a, uint32(a2)))
	c9 = JQ
	ck = JR
cq:
	if ck == c9 {
		goto jp
	}
	tA = *(*int32)(unsafe.Add(a, uint32(hU)))
	if uint32(tA) < 2147483647 {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = 29
	cl = -1
	h2 = c9
	h3 = ck
aZ:
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(cl&255<<2)+uint32(_consts[13]))))
	if J4&16 != 0 {
		c9 = h2
		ck = h3
		goto cq
	}
	tX = 95
	if cl == tX {
		kv = tX
		goto jl
	}
	J5 = Fn456(m, l0, cl, 16894829)
	a = m.M
	if J5 != 0 {
		k = l0
		n = l2
		do = b
		cn = cl
		goto H
	}
	tY = 0
	J6 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J6
	switch int32(7) {
	case 0, 3:
		goto jr
	case 1, 2:
	default:
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = tZ
	t0 = tZ
js:
	t1 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = t1
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = t0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = tY
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = tY
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = t1
	c = b
	d = 67
	goto a
jt:
	tx = 0
	JN = m.G0
	ty = 16
	kA = JN - ty
	m.G0 = kA
	*(*int32)(unsafe.Add(a, uint32(kA)+12)) = tx
	tz = -1
	Fn485(m, l0, 16841349, tz, tz, tx)
	a = m.M
	m.G0 = kA + ty
	JO = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = JO
	bv = kw
	goto Z
jn:
	kw = -1
	JC = *(*int32)(unsafe.Add(a, uint32(hT)))
	if JC != 10 {
		bv = kw
		goto Z
	}
	JD = *(*int32)(unsafe.Add(a, uint32(tc)))
	JE = m.T0[JD].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if JE != 0 {
		goto ju
	}
	JF = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = JF
	bv = kw
	goto Z
jo:
	tg = 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hV + tg
	*(*int32)(unsafe.Add(a, uint32(hU))) = tf + tg
	JB = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	bv = JB
	goto Z
ju:
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(td))) = T
	th = 0
	ti = *(*int32)(unsafe.Add(a, uint32(cj)))
	bt = ti - T
	if T&3 == th {
		goto cr
	}
	if bt == 0 {
		goto cr
	}
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if JG != 0 {
		goto jv
	}
	c7 = T
	c8 = bt
aa:
	hY = c7
	tu = c8
jw:
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	if JM != 0 {
		goto jx
	}
	tw = hY
jy:
	if tw == 0 {
		hV = T
		te = ti
		goto jm
	}
	goto jt
a0:
	tw = 0
	goto jy
o:
	if bu == 0 {
		goto a0
	}
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if JK == 0 {
		kz = U
		hX = V
		goto cs
	}
	if uint32(V) < 4 {
		kz = U
		hX = V
		goto cs
	}
	hW = U
	kx = V
jz:
	JL = *(*int32)(unsafe.Add(a, uint32(hW)))
	tr = JL ^ 0
	ts = -2139062144
	if (16843008-tr|tr)&ts != ts {
		c7 = hW
		c8 = kx
		goto aa
	}
	tt = hW + 4
	ky = kx + -4
	if 3 < uint32(ky) {
		hW = tt
		kx = ky
		goto jz
	}
	kz = tt
	hX = ky
cs:
	if hX == 0 {
		goto a0
	}
	c7 = kz
	c8 = hX
	goto aa
cr:
	bu = base.B2i32(bt != th)
	U = T
	V = bt
	goto o
jv:
	fh = bt + -1
	tj = 0
	tk = base.B2i32(fh != tj)
	fi = T + 1
	if fi&3 == tj {
		bu = tk
		U = fi
		V = fh
		goto o
	}
	if fh == 0 {
		bu = tk
		U = fi
		V = fh
		goto o
	}
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if JH == 0 {
		c7 = fi
		c8 = fh
		goto aa
	}
	fj = bt + -2
	tl = 0
	tm = base.B2i32(fj != tl)
	fk = T + 2
	if fk&3 == tl {
		bu = tm
		U = fk
		V = fj
		goto o
	}
	if fj == 0 {
		bu = tm
		U = fk
		V = fj
		goto o
	}
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	if JI == 0 {
		c7 = fk
		c8 = fj
		goto aa
	}
	fl = bt + -3
	tn = 0
	to = base.B2i32(fl != tn)
	tp = 3
	fm = T + tp
	if fm&tp == tn {
		bu = to
		U = fm
		V = fl
		goto o
	}
	if fl == 0 {
		bu = to
		U = fm
		V = fl
		goto o
	}
	JJ = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if JJ == 0 {
		c7 = fm
		c8 = fl
		goto aa
	}
	tq = bt + -4
	bu = base.B2i32(tq != 0)
	U = T + 4
	V = tq
	goto o
jx:
	tv = tu + -1
	if tv != 0 {
		hY = hY + 1
		tu = tv
		goto jw
	}
	goto a0
jp:
	tD = -1
	JT = *(*int32)(unsafe.Add(a, uint32(hT)))
	if JT != 10 {
		cl = tD
		h2 = c9
		h3 = ck
		goto aZ
	}
	JU = *(*int32)(unsafe.Add(a, uint32(tc)))
	JV = m.T0[JU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if JV == 0 {
		goto jA
	}
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(td))) = W
	tE = 0
	tF = *(*int32)(unsafe.Add(a, uint32(cj)))
	bw = tF - W
	if W&3 == tE {
		goto ct
	}
	if bw == 0 {
		goto ct
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if JW != 0 {
		goto jB
	}
	da = W
	db = bw
ab:
	h1 = da
	tR = db
jC:
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if J2 != 0 {
		goto jD
	}
	tT = h1
jE:
	if tT == 0 {
		c9 = tF
		ck = W
		goto cq
	}
	tU = 0
	J3 = m.G0
	tV = 16
	kE = J3 - tV
	m.G0 = kE
	*(*int32)(unsafe.Add(a, uint32(kE)+12)) = tU
	tW = -1
	Fn485(m, l0, 16841349, tW, tW, tU)
	a = m.M
	m.G0 = kE + tV
jA:
	kF = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = kF
	cl = tD
	h2 = kF
	h3 = kF
	goto aZ
jq:
	tB = 1
	tC = ck + tB
	*(*int32)(unsafe.Add(a, uint32(a2))) = tC
	*(*int32)(unsafe.Add(a, uint32(hU))) = tA + tB
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	cl = JS
	h2 = c9
	h3 = tC
	goto aZ
a1:
	tT = 0
	goto jE
p:
	if bx == 0 {
		goto a1
	}
	J0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if J0 == 0 {
		kD = X
		h0 = Y
		goto cu
	}
	if uint32(Y) < 4 {
		kD = X
		h0 = Y
		goto cu
	}
	hZ = X
	kB = Y
jF:
	J1 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	tO = J1 ^ 0
	tP = -2139062144
	if (16843008-tO|tO)&tP != tP {
		da = hZ
		db = kB
		goto ab
	}
	tQ = hZ + 4
	kC = kB + -4
	if 3 < uint32(kC) {
		hZ = tQ
		kB = kC
		goto jF
	}
	kD = tQ
	h0 = kC
cu:
	if h0 == 0 {
		goto a1
	}
	da = kD
	db = h0
	goto ab
ct:
	bx = base.B2i32(bw != tE)
	X = W
	Y = bw
	goto p
jB:
	fn = bw + -1
	tG = 0
	tH = base.B2i32(fn != tG)
	fo = W + 1
	if fo&3 == tG {
		bx = tH
		X = fo
		Y = fn
		goto p
	}
	if fn == 0 {
		bx = tH
		X = fo
		Y = fn
		goto p
	}
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if JX == 0 {
		da = fo
		db = fn
		goto ab
	}
	fp = bw + -2
	tI = 0
	tJ = base.B2i32(fp != tI)
	fq = W + 2
	if fq&3 == tI {
		bx = tJ
		X = fq
		Y = fp
		goto p
	}
	if fp == 0 {
		bx = tJ
		X = fq
		Y = fp
		goto p
	}
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if JY == 0 {
		da = fq
		db = fp
		goto ab
	}
	fr = bw + -3
	tK = 0
	tL = base.B2i32(fr != tK)
	tM = 3
	fs = W + tM
	if fs&tM == tK {
		bx = tL
		X = fs
		Y = fr
		goto p
	}
	if fr == 0 {
		bx = tL
		X = fs
		Y = fr
		goto p
	}
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if JZ == 0 {
		da = fs
		db = fr
		goto ab
	}
	tN = bw + -4
	bx = base.B2i32(tN != 0)
	X = W + 4
	Y = tN
	goto p
jD:
	tS = tR + -1
	if tS != 0 {
		h1 = h1 + 1
		tR = tS
		goto jC
	}
	goto a1
jr:
	J7 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = J7
	J8 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	t0 = J8
	goto js
jG:
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(bC&255<<2)+uint32(_consts[13]))))
	if KF&4 == 0 {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bC
	uP = b + 224
	KG = m.G0
	uQ = 16
	kT = KG - uQ
	m.G0 = kT
	*(*int32)(unsafe.Add(a, uint32(kT)+12)) = uP
	uR = -1
	Fn485(m, l0, 16894462, uR, uR, uP)
	a = m.M
	m.G0 = kT + uQ
	uS = 0
	KH = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = KH
	switch int32(7) {
	case 0, 3:
		goto jI
	case 1, 2:
	default:
	}
	uT = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = uT
	uU = uT
jJ:
	uV = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = uV
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = uU
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = uS
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = uS
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = uV
	c = b
	d = 67
	goto a
cp:
	if uint32(kM+-56) < 4294967288 {
		bJ = kM
		goto Y
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(h4)))
	Kr = *(*int32)(unsafe.Add(a, uint32(dc)))
	ur = Kq
	fz = Kr
cv:
	if fz == ur {
		goto jK
	}
	us = *(*int32)(unsafe.Add(a, uint32(h5)))
	if uint32(us) < 2147483647 {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	bC = -1
aE:
	goto jG
jk:
	uq = 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = h6 + uq
	*(*int32)(unsafe.Add(a, uint32(h5))) = t6 + uq
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	kM = Kp
	goto cp
jM:
	un = 0
	Kn = m.G0
	uo = 16
	kL = Kn - uo
	m.G0 = kL
	*(*int32)(unsafe.Add(a, uint32(kL)+12)) = un
	up = -1
	Fn485(m, l0, 16841349, up, up, un)
	a = m.M
	m.G0 = kL + uo
	Ko = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Ko
	bJ = kH
	goto Y
jj:
	kH = -1
	Kc = *(*int32)(unsafe.Add(a, uint32(t2)))
	if Kc != 10 {
		bJ = kH
		goto Y
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(t3)))
	Ke = m.T0[Kd].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Ke == 0 {
		Kf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = Kf
		bJ = kH
		goto Y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = Z
	t7 = 0
	t8 = *(*int32)(unsafe.Add(a, uint32(h4)))
	by = t8 - Z
	if Z&3 == t7 {
		goto cw
	}
	if by == 0 {
		goto cw
	}
	Kg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if Kg != 0 {
		goto jN
	}
	dd = Z
	de = by
ac:
	h9 = dd
	uk = de
jO:
	Km = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	if Km != 0 {
		goto jP
	}
	um = h9
jQ:
	if um == 0 {
		h6 = Z
		t5 = t8
		goto ji
	}
	goto jM
a2:
	um = 0
	goto jQ
q:
	if bz == 0 {
		goto a2
	}
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if Kk == 0 {
		kK = aa
		h8 = ab
		goto cx
	}
	if uint32(ab) < 4 {
		kK = aa
		h8 = ab
		goto cx
	}
	h7 = aa
	kI = ab
jR:
	Kl = *(*int32)(unsafe.Add(a, uint32(h7)))
	uh = Kl ^ 0
	ui = -2139062144
	if (16843008-uh|uh)&ui != ui {
		dd = h7
		de = kI
		goto ac
	}
	uj = h7 + 4
	kJ = kI + -4
	if 3 < uint32(kJ) {
		h7 = uj
		kI = kJ
		goto jR
	}
	kK = uj
	h8 = kJ
cx:
	if h8 == 0 {
		goto a2
	}
	dd = kK
	de = h8
	goto ac
cw:
	bz = base.B2i32(by != t7)
	aa = Z
	ab = by
	goto q
jN:
	ft = by + -1
	t9 = 0
	ua = base.B2i32(ft != t9)
	fu = Z + 1
	if fu&3 == t9 {
		bz = ua
		aa = fu
		ab = ft
		goto q
	}
	if ft == 0 {
		bz = ua
		aa = fu
		ab = ft
		goto q
	}
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	if Kh == 0 {
		dd = fu
		de = ft
		goto ac
	}
	fv = by + -2
	ub = 0
	uc = base.B2i32(fv != ub)
	fw = Z + 2
	if fw&3 == ub {
		bz = uc
		aa = fw
		ab = fv
		goto q
	}
	if fv == 0 {
		bz = uc
		aa = fw
		ab = fv
		goto q
	}
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if Ki == 0 {
		dd = fw
		de = fv
		goto ac
	}
	fx = by + -3
	ud = 0
	ue = base.B2i32(fx != ud)
	uf = 3
	fy = Z + uf
	if fy&uf == ud {
		bz = ue
		aa = fy
		ab = fx
		goto q
	}
	if fx == 0 {
		bz = ue
		aa = fy
		ab = fx
		goto q
	}
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if Kj == 0 {
		dd = fy
		de = fx
		goto ac
	}
	ug = by + -4
	bz = base.B2i32(ug != 0)
	aa = Z + 4
	ab = ug
	goto q
jP:
	ul = uk + -1
	if ul != 0 {
		h9 = h9 + 1
		uk = ul
		goto jO
	}
	goto a2
jS:
	uO = 95
	if kS == uO {
		kG = uO
		goto jh
	}
	bC = kS
	goto aE
jL:
	uM = 1
	uN = fz + uM
	*(*int32)(unsafe.Add(a, uint32(dc))) = uN
	*(*int32)(unsafe.Add(a, uint32(h5))) = us + uM
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if kS&248 == 48 {
		fz = uN
		goto cv
	}
	goto jS
jK:
	kN = -1
	Ks = *(*int32)(unsafe.Add(a, uint32(t2)))
	if Ks != 10 {
		bC = kN
		goto aE
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(t3)))
	Ku = m.T0[Kt].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Ku == 0 {
		Kv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = Kv
		bC = kN
		goto aE
	}
	ac = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = ac
	ut = 0
	uu = *(*int32)(unsafe.Add(a, uint32(h4)))
	bA = uu - ac
	if ac&3 == ut {
		goto cy
	}
	if bA == 0 {
		goto cy
	}
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if Kw != 0 {
		goto jT
	}
	df = ac
	dg = bA
ad:
	ic = df
	uG = dg
jU:
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	if KC != 0 {
		goto jV
	}
	uI = ic
jW:
	if uI == 0 {
		ur = uu
		fz = ac
		goto cv
	}
	uJ = 0
	KD = m.G0
	uK = 16
	kR = KD - uK
	m.G0 = kR
	*(*int32)(unsafe.Add(a, uint32(kR)+12)) = uJ
	uL = -1
	Fn485(m, l0, 16841349, uL, uL, uJ)
	a = m.M
	m.G0 = kR + uK
	KE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = KE
	bC = kN
	goto aE
a3:
	uI = 0
	goto jW
r:
	if bB == 0 {
		goto a3
	}
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if KA == 0 {
		kQ = ad
		ib = ae
		goto cz
	}
	if uint32(ae) < 4 {
		kQ = ad
		ib = ae
		goto cz
	}
	ia = ad
	kO = ae
jX:
	KB = *(*int32)(unsafe.Add(a, uint32(ia)))
	uD = KB ^ 0
	uE = -2139062144
	if (16843008-uD|uD)&uE != uE {
		df = ia
		dg = kO
		goto ad
	}
	uF = ia + 4
	kP = kO + -4
	if 3 < uint32(kP) {
		ia = uF
		kO = kP
		goto jX
	}
	kQ = uF
	ib = kP
cz:
	if ib == 0 {
		goto a3
	}
	df = kQ
	dg = ib
	goto ad
cy:
	bB = base.B2i32(bA != ut)
	ad = ac
	ae = bA
	goto r
jT:
	fA = bA + -1
	uv = 0
	uw = base.B2i32(fA != uv)
	fB = ac + 1
	if fB&3 == uv {
		bB = uw
		ad = fB
		ae = fA
		goto r
	}
	if fA == 0 {
		bB = uw
		ad = fB
		ae = fA
		goto r
	}
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	if Kx == 0 {
		df = fB
		dg = fA
		goto ad
	}
	fC = bA + -2
	ux = 0
	uy = base.B2i32(fC != ux)
	fD = ac + 2
	if fD&3 == ux {
		bB = uy
		ad = fD
		ae = fC
		goto r
	}
	if fC == 0 {
		bB = uy
		ad = fD
		ae = fC
		goto r
	}
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if Ky == 0 {
		df = fD
		dg = fC
		goto ad
	}
	fE = bA + -3
	uz = 0
	uA = base.B2i32(fE != uz)
	uB = 3
	fF = ac + uB
	if fF&uB == uz {
		bB = uA
		ad = fF
		ae = fE
		goto r
	}
	if fE == 0 {
		bB = uA
		ad = fF
		ae = fE
		goto r
	}
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if Kz == 0 {
		df = fF
		dg = fE
		goto ad
	}
	uC = bA + -4
	bB = base.B2i32(uC != 0)
	ad = ac + 4
	ae = uC
	goto r
jV:
	uH = uG + -1
	if uH != 0 {
		ic = ic + 1
		uG = uH
		goto jU
	}
	goto a3
jH:
	KK = Fn456(m, l0, bC, 16894279)
	a = m.M
	if KK != 0 {
		k = l0
		n = l2
		do = b
		cn = bC
		goto H
	}
	uW = 0
	KL = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = KL
	switch int32(7) {
	case 0, 3:
		goto jY
	case 1, 2:
	default:
	}
	uX = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = uX
	uY = uX
jZ:
	uZ = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = uZ
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = uY
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = uW
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = uW
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = uZ
	c = b
	d = 67
	goto a
jI:
	KI = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = KI
	KJ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	uU = KJ
	goto jJ
jY:
	KM = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = KM
	KN = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	uY = KN
	goto jZ
j0:
	vp = 95
	if k1 == vp {
		kV = vp
		goto ja
	}
	bF = k1
	goto aD
jd:
	vn = 1
	vo = fG + vn
	*(*int32)(unsafe.Add(a, uint32(kU))) = vo
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + vn
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if k1&254 == 48 {
		fG = vo
		goto co
	}
	goto j0
jc:
	kW = -1
	KS = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if KS != 10 {
		bF = kW
		goto aD
	}
	KT = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	KU = m.T0[KT].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if KU == 0 {
		KV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = KV
		bF = kW
		goto aD
	}
	af = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = af
	u4 = 0
	u5 = *(*int32)(unsafe.Add(a, uint32(u0)))
	bD = u5 - af
	if af&3 == u4 {
		goto cA
	}
	if bD == 0 {
		goto cA
	}
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if KW != 0 {
		goto j1
	}
	di = af
	dj = bD
ae:
	ig = di
	vh = dj
j2:
	K2 = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if K2 != 0 {
		goto j3
	}
	vj = ig
j4:
	if vj == 0 {
		u2 = u5
		fG = af
		goto co
	}
	vk = 0
	K3 = m.G0
	vl = 16
	k0 = K3 - vl
	m.G0 = k0
	*(*int32)(unsafe.Add(a, uint32(k0)+12)) = vk
	vm = -1
	Fn485(m, l0, 16841349, vm, vm, vk)
	a = m.M
	m.G0 = k0 + vl
	K4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = K4
	bF = kW
	goto aD
a4:
	vj = 0
	goto j4
s:
	if bE == 0 {
		goto a4
	}
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if K0 == 0 {
		kZ = ag
		ie = ah
		goto cB
	}
	if uint32(ah) < 4 {
		kZ = ag
		ie = ah
		goto cB
	}
	id = ag
	kX = ah
j5:
	K1 = *(*int32)(unsafe.Add(a, uint32(id)))
	ve = K1 ^ 0
	vf = -2139062144
	if (16843008-ve|ve)&vf != vf {
		di = id
		dj = kX
		goto ae
	}
	vg = id + 4
	kY = kX + -4
	if 3 < uint32(kY) {
		id = vg
		kX = kY
		goto j5
	}
	kZ = vg
	ie = kY
cB:
	if ie == 0 {
		goto a4
	}
	di = kZ
	dj = ie
	goto ae
cA:
	bE = base.B2i32(bD != u4)
	ag = af
	ah = bD
	goto s
j1:
	fH = bD + -1
	u6 = 0
	u7 = base.B2i32(fH != u6)
	fI = af + 1
	if fI&3 == u6 {
		bE = u7
		ag = fI
		ah = fH
		goto s
	}
	if fH == 0 {
		bE = u7
		ag = fI
		ah = fH
		goto s
	}
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if KX == 0 {
		di = fI
		dj = fH
		goto ae
	}
	fJ = bD + -2
	u8 = 0
	u9 = base.B2i32(fJ != u8)
	fK = af + 2
	if fK&3 == u8 {
		bE = u9
		ag = fK
		ah = fJ
		goto s
	}
	if fJ == 0 {
		bE = u9
		ag = fK
		ah = fJ
		goto s
	}
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if KY == 0 {
		di = fK
		dj = fJ
		goto ae
	}
	fL = bD + -3
	va = 0
	vb = base.B2i32(fL != va)
	vc = 3
	fM = af + vc
	if fM&vc == va {
		bE = vb
		ag = fM
		ah = fL
		goto s
	}
	if fL == 0 {
		bE = vb
		ag = fM
		ah = fL
		goto s
	}
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if KZ == 0 {
		di = fM
		dj = fL
		goto ae
	}
	vd = bD + -4
	bE = base.B2i32(vd != 0)
	ag = af + 4
	ah = vd
	goto s
j3:
	vi = vh + -1
	if vi != 0 {
		ig = ig + 1
		vh = vi
		goto j2
	}
	goto a4
je:
	La = Fn456(m, l0, bF, 16783010)
	a = m.M
	if La != 0 {
		k = l0
		n = l2
		do = b
		cn = bF
		goto H
	}
	vx = 0
	Lb = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Lb
	switch int32(7) {
	case 0, 3:
		goto j6
	case 1, 2:
	default:
	}
	vy = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = vy
	vz = vy
j7:
	vA = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = vA
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = vz
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = vx
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = vx
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = vA
	c = b
	d = 67
	goto a
jf:
	K8 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = K8
	K9 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	vv = K9
	goto jg
j6:
	Lc = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Lc
	Ld = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	vz = Ld
	goto j7
j8:
	LC = *(*int32)(unsafe.Add(a, uint32(ij&255<<2)+uint32(_consts[13])))
	v9 = LC & 4
	if v9 == 0 {
		bI = ij
		goto cC
	}
	wa = Fn457(m, l0)
	a = m.M
	if wa != 0 {
		bI = wa
		goto cC
	}
	wb = 0
	LD = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = LD
	switch int32(7) {
	case 0, 3:
		goto j9
	case 1, 2:
	default:
	}
	wc = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = wc
	wd = wc
ka:
	we = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = we
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = wd
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = wb
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = wb
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = we
	c = b
	d = 67
	goto a
cn:
	fN = l0 + 4
	vM = *(*int32)(unsafe.Add(a, uint32(fN)))
	if ij != 48 {
		goto j8
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(ih)))
	vN = Ln
	ik = vM
kb:
	if ik == vN {
		goto kc
	}
	vO = *(*int32)(unsafe.Add(a, uint32(vC)))
	if uint32(vO) < 2147483647 {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(vB))) = 29
	cm = -1
	goto X
iU:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iV:
	Ll = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	vK = Lm
	goto iW
ke:
	v6 = 0
	LA = m.G0
	v7 = 16
	k9 = LA - v7
	m.G0 = k9
	*(*int32)(unsafe.Add(a, uint32(k9)+12)) = v6
	v8 = -1
	Fn485(m, l0, 16841349, v8, v8, v6)
	a = m.M
	m.G0 = k9 + v7
	LB = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = LB
	cm = k5
	goto X
kc:
	k5 = -1
	Lp = *(*int32)(unsafe.Add(a, uint32(vB)))
	if Lp != 10 {
		cm = k5
		goto X
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	Lr = m.T0[Lq].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Lr != 0 {
		goto kf
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = Ls
	cm = k5
	goto X
kd:
	vP = 1
	*(*int32)(unsafe.Add(a, uint32(fN))) = ik + vP
	*(*int32)(unsafe.Add(a, uint32(vC))) = vO + vP
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	cm = Lo
	goto X
kf:
	ai = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = ai
	vQ = 0
	vR = *(*int32)(unsafe.Add(a, uint32(ih)))
	bG = vR - ai
	if ai&3 == vQ {
		goto cD
	}
	if bG == 0 {
		goto cD
	}
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if Lt != 0 {
		goto kg
	}
	dk = ai
	dl = bG
af:
	in = dk
	v3 = dl
kh:
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if Lz != 0 {
		goto ki
	}
	v5 = in
kj:
	if v5 == 0 {
		vN = vR
		ik = ai
		goto kb
	}
	goto ke
a5:
	v5 = 0
	goto kj
t:
	if bH == 0 {
		goto a5
	}
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if Lx == 0 {
		k8 = aj
		im = ak
		goto cE
	}
	if uint32(ak) < 4 {
		k8 = aj
		im = ak
		goto cE
	}
	il = aj
	k6 = ak
kk:
	Ly = *(*int32)(unsafe.Add(a, uint32(il)))
	v0 = Ly ^ 0
	v1 = -2139062144
	if (16843008-v0|v0)&v1 != v1 {
		dk = il
		dl = k6
		goto af
	}
	v2 = il + 4
	k7 = k6 + -4
	if 3 < uint32(k7) {
		il = v2
		k6 = k7
		goto kk
	}
	k8 = v2
	im = k7
cE:
	if im == 0 {
		goto a5
	}
	dk = k8
	dl = im
	goto af
cD:
	bH = base.B2i32(bG != vQ)
	aj = ai
	ak = bG
	goto t
kg:
	fO = bG + -1
	vS = 0
	vT = base.B2i32(fO != vS)
	fP = ai + 1
	if fP&3 == vS {
		bH = vT
		aj = fP
		ak = fO
		goto t
	}
	if fO == 0 {
		bH = vT
		aj = fP
		ak = fO
		goto t
	}
	Lu = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	if Lu == 0 {
		dk = fP
		dl = fO
		goto af
	}
	fQ = bG + -2
	vU = 0
	vV = base.B2i32(fQ != vU)
	fR = ai + 2
	if fR&3 == vU {
		bH = vV
		aj = fR
		ak = fQ
		goto t
	}
	if fQ == 0 {
		bH = vV
		aj = fR
		ak = fQ
		goto t
	}
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if Lv == 0 {
		dk = fR
		dl = fQ
		goto af
	}
	fS = bG + -3
	vW = 0
	vX = base.B2i32(fS != vW)
	vY = 3
	fT = ai + vY
	if fT&vY == vW {
		bH = vX
		aj = fT
		ak = fS
		goto t
	}
	if fS == 0 {
		bH = vX
		aj = fT
		ak = fS
		goto t
	}
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if Lw == 0 {
		dk = fT
		dl = fS
		goto af
	}
	vZ = bG + -4
	bH = base.B2i32(vZ != 0)
	aj = ai + 4
	ak = vZ
	goto t
ki:
	v4 = v3 + -1
	if v4 != 0 {
		in = in + 1
		v3 = v4
		goto kh
	}
	goto a5
cC:
	if bI == 46 {
		goto bW
	}
	switch bI&-33 + -69 {
	case 0:
		io = bI
		goto bT
	default:
	case 5:
		bK = l0
		aS = l2
		ly = b
		goto bR
	}
	if v9 == 0 {
		goto cF
	}
	LG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if LG != 0 {
		goto cF
	}
	if bI == -1 {
		goto kl
	}
	wf = l0 + 4
	LH = *(*int32)(unsafe.Add(a, uint32(wf)))
	la = LH + -1
	*(*int32)(unsafe.Add(a, uint32(wf))) = la
	LI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(la) < uint32(LI) {
		goto km
	}
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	if LJ != bI&255 {
		goto kn
	}
	wg = l0 + 476
	LK = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = LK + -1
kl:
	LL = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	wh = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	wi = 0
	LM = m.G0
	wj = 16
	lb = LM - wj
	m.G0 = lb
	*(*int32)(unsafe.Add(a, uint32(lb)+12)) = wi
	Fn485(m, l0, 16811236, LL-wh+1, vM-wh, wi)
	a = m.M
	m.G0 = lb + wj
	wk = 0
	LN = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = LN
	switch int32(7) {
	case 0, 3:
		goto ko
	case 1, 2:
	default:
	}
	wl = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = wl
	wm = wl
kp:
	wn = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = wn
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = wm
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = wk
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = wk
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = wn
	c = b
	d = 67
	goto a
j9:
	LE = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = LE
	LF = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	wd = LF
	goto ka
cF:
	LQ = Fn456(m, l0, bI, 16894858)
	a = m.M
	if LQ != 0 {
		k = l0
		n = l2
		do = b
		cn = bI
		goto H
	}
	wo = 0
	LR = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = LR
	switch int32(7) {
	case 0, 3:
		goto kq
	case 1, 2:
	default:
	}
	wp = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = wp
	wq = wp
kr:
	wr = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = wr
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = wq
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = wo
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = wo
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = wr
	c = b
	d = 67
	goto a
kn:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
km:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ko:
	LO = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = LO
	LP = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	wm = LP
	goto kp
kq:
	LS = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = LS
	LT = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	wq = LT
	goto kr
i7:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i6:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i8:
	L0 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = L0
	L2 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	wz = L2
	goto i9
i1:
	if dh == -1 {
		goto ks
	}
	wI = l0 + 4
	Me = *(*int32)(unsafe.Add(a, uint32(wI)))
	lf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(wI))) = lf
	Mf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(lf) < uint32(Mf) {
		goto kt
	}
	Mg = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	if Mg != dh&255 {
		goto ku
	}
	wJ = l0 + 476
	Mh = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = Mh + -1
ks:
	wK = 0
	Mi = m.G0
	wL = 16
	lg = Mi - wL
	m.G0 = lg
	*(*int32)(unsafe.Add(a, uint32(lg)+12)) = wK
	wM = -1
	Fn485(m, l0, 16894322, wM, wM, wK)
	a = m.M
	m.G0 = lg + wL
	wN = 0
	Mj = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Mj
	switch int32(7) {
	case 0, 3:
		goto kv
	case 1, 2:
	default:
	}
	wO = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = wO
	wP = wO
kw:
	wQ = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = wQ
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = wP
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = wN
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = wN
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = wQ
	c = b
	d = 67
	goto a
i2:
	Mc = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Mc
	Md = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	wG = Md
	goto i3
ku:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kv:
	Mk = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Mk
	Ml = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	wP = Ml
	goto kw
iX:
	if bJ == -1 {
		goto kx
	}
	wY = l0 + 4
	Mr = *(*int32)(unsafe.Add(a, uint32(wY)))
	li = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(wY))) = li
	Ms = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(li) < uint32(Ms) {
		goto ky
	}
	Mt = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	if Mt != bJ&255 {
		goto kz
	}
	wZ = l0 + 476
	Mu = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = Mu + -1
kx:
	w0 = 0
	Mv = m.G0
	w1 = 16
	lj = Mv - w1
	m.G0 = lj
	*(*int32)(unsafe.Add(a, uint32(lj)+12)) = w0
	w2 = -1
	Fn485(m, l0, 16894498, w2, w2, w0)
	a = m.M
	m.G0 = lj + w1
	w3 = 0
	Mw = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Mw
	switch int32(7) {
	case 0, 3:
		goto kA
	case 1, 2:
	default:
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = w4
	w5 = w4
kB:
	w6 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = w6
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = w5
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = w3
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = w3
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = w6
	c = b
	d = 67
	goto a
iY:
	Mp = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Mp
	Mq = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	wW = Mq
	goto iZ
kz:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ky:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kA:
	Mx = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Mx
	My = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	w5 = My
	goto kB
ix:
	MH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if MH != 0 {
		goto kC
	}
	MI = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ll = MI
kD:
	*(*int32)(unsafe.Add(a, uint32(l0+2704))) = 0
	xg = bp + -1
	MP = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = MP
	switch int32(-56) {
	case 0, 3:
		goto kE
	case 1, 2:
	default:
	}
	xh = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xh
	xi = xh
kF:
	xj = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xj
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xi
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = xg
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = ll
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = xj
	if ll == 0 {
		goto cG
	}
	if xg == 0 {
		goto cG
	}
	MS = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = MS
	MT = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = MT
cG:
	c = b
	d = 4
	goto a
iy:
	MB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if MB == 0 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = 0
kG:
	w9 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	MC = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = MC
	switch int32(6) {
	case 0, 3:
		goto kH
	case 1, 2:
	default:
	}
	xa = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xa
	xb = xa
kI:
	xc = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xc
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xb
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = bp
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = w9
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = xc
	if w9 == 0 {
		goto cH
	}
	if bp == 0 {
		goto cH
	}
	MF = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = MF
	MG = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = MG
cH:
	c = b
	d = 66
	goto a
kH:
	MD = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = MD
	ME = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xb = ME
	goto kI
kC:
	lk = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	MJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if MJ == 0 {
		ll = lk
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = 0
	MK = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = MK
	switch int32(6) {
	case 0, 3:
		goto kJ
	case 1, 2:
	default:
	}
	xd = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xd
	xe = xd
kK:
	xf = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xf
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xe
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = bp
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = lk
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = xf
	if lk == 0 {
		goto cI
	}
	if bp == 0 {
		goto cI
	}
	MN = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = MN
	MO = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = MO
cI:
	c = b
	d = 66
	goto a
kJ:
	ML = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = ML
	MM = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xe = MM
	goto kK
kE:
	MQ = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = MQ
	MR = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xi = MR
	goto kF
im:
	MV = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = MV
	MW = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xm = MW
	goto in
gM:
	M3 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = M3
	M4 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xs = M4
	goto gN
bU:
	lw = Fn457(m, l0)
	a = m.M
	if lw == 0 {
		goto d5
	}
	lx = lw
	xR = lw & -33
	goto bS
gF:
	lr = Fn454(m, l0)
	a = m.M
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(lr&255<<2)+uint32(_consts[13]))))
	if M5&4 != 0 {
		goto bU
	}
	if lr == -1 {
		goto kL
	}
	xv = l0 + 4
	M6 = *(*int32)(unsafe.Add(a, uint32(xv)))
	ls = M6 + -1
	*(*int32)(unsafe.Add(a, uint32(xv))) = ls
	M7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ls) < uint32(M7) {
		goto kM
	}
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(ls))))
	if M8 != lr&255 {
		goto kN
	}
	xw = l0 + 476
	M9 = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = M9 + -1
kL:
	xx = 0
	Na = m.G0
	xy = 16
	lt = Na - xy
	m.G0 = lt
	*(*int32)(unsafe.Add(a, uint32(lt)+12)) = xx
	xz = -1
	Fn485(m, l0, 16894548, xz, xz, xx)
	a = m.M
	m.G0 = lt + xy
	xA = 0
	Nb = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Nb
	switch int32(7) {
	case 0, 3:
		goto kO
	case 1, 2:
	default:
	}
	xB = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xB
	xC = xB
kP:
	xD = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xD
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xC
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = xA
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = xA
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = xD
	c = b
	d = 67
	goto a
kN:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kM:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kO:
	Nc = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Nc
	Nd = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xC = Nd
	goto kP
gI:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	if io == -1 {
		goto kQ
	}
	xK = l0 + 4
	Nn = *(*int32)(unsafe.Add(a, uint32(xK)))
	lv = Nn + -1
	*(*int32)(unsafe.Add(a, uint32(xK))) = lv
	No = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(lv) < uint32(No) {
		goto kR
	}
	Np = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	if Np != io&255 {
		goto kS
	}
	xL = l0 + 476
	Nq = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = Nq + -1
kQ:
	xM = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	xN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Nr = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Nr
	switch int32(-58) {
	case 0, 3:
		goto kT
	case 1, 2:
	default:
	}
	xO = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = xO
	xP = xO
kU:
	xQ = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = xQ
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = xP
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = xN
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = xM
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = xQ
	if xM == 0 {
		goto cJ
	}
	if xN == 0 {
		goto cJ
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Nu
	Nv = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Nv
cJ:
	c = b
	d = 2
	goto a
gK:
	Nl = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Nl
	Nm = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xI = Nm
	goto gL
kS:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kR:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kT:
	Ns = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Ns
	Nt = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xP = Nt
	goto kU
gD:
	Ny = *(*int32)(unsafe.Add(a, uint32(bK+468)))
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = Ny
	Nz = *(*int32)(unsafe.Add(a, uint32(bK+464)))
	xV = Nz
	goto gE
gB:
	NC = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = NC
	ND = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	xZ = ND
	goto gC
gx:
	Fn4734(m, 16873717, 16867111)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	Fn4734(m, 16873717, 16871403)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	NJ = *(*int32)(unsafe.Add(a, uint32(k+468)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = NJ
	NK = *(*int32)(unsafe.Add(a, uint32(k+464)))
	x6 = NK
	goto gz
cK:
	ds = lE
	dt = yd
	it = lE
	goto aQ
kV:
	yv = 0
	N0 = m.G0
	yw = 16
	lD = N0 - yw
	m.G0 = lD
	*(*int32)(unsafe.Add(a, uint32(lD)+12)) = yv
	yx = -1
	Fn485(m, l0, 16841349, yx, yx, yv)
	a = m.M
	m.G0 = lD + yw
	yy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = yy
	lE = yy
	goto cK
gj:
	yd = -1
	NQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if NQ != 10 {
		ds = dp
		dt = yd
		it = fV
		goto aQ
	}
	NR = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	NS = m.T0[NR].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if NS != 0 {
		goto kW
	}
	ye = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ye
	lE = ye
	goto cK
gk:
	yb = 1
	yc = dp + yb
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = yc
	*(*int32)(unsafe.Add(a, uint32(x9))) = ya + yb
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	ds = yc
	dt = NP
	it = fV
	goto aQ
kW:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = am
	yf = 0
	yg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bL = yg - am
	if am&3 == yf {
		goto cL
	}
	if bL == 0 {
		goto cL
	}
	NT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if NT != 0 {
		goto kX
	}
	dq = am
	dr = bL
ag:
	is = dq
	ys = dr
kY:
	NZ = int32(*(*uint8)(unsafe.Add(a, uint32(is))))
	if NZ != 0 {
		goto kZ
	}
	yu = is
k0:
	if yu == 0 {
		dp = am
		fV = yg
		goto gi
	}
	goto kV
a6:
	yu = 0
	goto k0
u:
	if bM == 0 {
		goto a6
	}
	NX = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if NX == 0 {
		lC = an
		ir = ao
		goto cM
	}
	if uint32(ao) < 4 {
		lC = an
		ir = ao
		goto cM
	}
	iq = an
	lA = ao
k1:
	NY = *(*int32)(unsafe.Add(a, uint32(iq)))
	yp = NY ^ 0
	yq = -2139062144
	if (16843008-yp|yp)&yq != yq {
		dq = iq
		dr = lA
		goto ag
	}
	yr = iq + 4
	lB = lA + -4
	if 3 < uint32(lB) {
		iq = yr
		lA = lB
		goto k1
	}
	lC = yr
	ir = lB
cM:
	if ir == 0 {
		goto a6
	}
	dq = lC
	dr = ir
	goto ag
cL:
	bM = base.B2i32(bL != yf)
	an = am
	ao = bL
	goto u
kX:
	fW = bL + -1
	yh = 0
	yi = base.B2i32(fW != yh)
	fX = am + 1
	if fX&3 == yh {
		bM = yi
		an = fX
		ao = fW
		goto u
	}
	if fW == 0 {
		bM = yi
		an = fX
		ao = fW
		goto u
	}
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if NU == 0 {
		dq = fX
		dr = fW
		goto ag
	}
	fY = bL + -2
	yj = 0
	yk = base.B2i32(fY != yj)
	fZ = am + 2
	if fZ&3 == yj {
		bM = yk
		an = fZ
		ao = fY
		goto u
	}
	if fY == 0 {
		bM = yk
		an = fZ
		ao = fY
		goto u
	}
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	if NV == 0 {
		dq = fZ
		dr = fY
		goto ag
	}
	f0 = bL + -3
	yl = 0
	ym = base.B2i32(f0 != yl)
	yn = 3
	f1 = am + yn
	if f1&yn == yl {
		bM = ym
		an = f1
		ao = f0
		goto u
	}
	if f0 == 0 {
		bM = ym
		an = f1
		ao = f0
		goto u
	}
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if NW == 0 {
		dq = f1
		dr = f0
		goto ag
	}
	yo = bL + -4
	bM = base.B2i32(yo != 0)
	an = am + 4
	ao = yo
	goto u
kZ:
	yt = ys + -1
	if yt != 0 {
		is = is + 1
		ys = yt
		goto kY
	}
	goto a6
a7:
	cq = lL
	y2 = 1
	goto gr
cN:
	y1 = l0 + 476
	Om = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = Om + -1
	lL = y0
	goto a7
gl:
	if dt == -1 {
		lL = ds
		goto a7
	}
	iz = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = iz
	Ok = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(iz) < uint32(Ok) {
		goto d1
	}
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if Ol != dt&255 {
		goto d0
	}
	y0 = iz
	goto cN
k2:
	yV = 0
	Oc = m.G0
	yW = 16
	lJ = Oc - yW
	m.G0 = lJ
	*(*int32)(unsafe.Add(a, uint32(lJ)+12)) = yV
	yX = -1
	Fn485(m, l0, 16841349, yX, yX, yV)
	a = m.M
	m.G0 = lJ + yW
	yY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = yY
	co = yY
	cp = lF
	goto az
gn:
	lF = -1
	N2 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if N2 != 10 {
		co = du
		cp = lF
		goto az
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	N4 = m.T0[N3].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if N4 != 0 {
		goto k3
	}
	yE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = yE
	co = yE
	cp = lF
	goto az
gp:
	yC = 1
	yD = du + yC
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = yD
	*(*int32)(unsafe.Add(a, uint32(yA))) = yB + yC
	N1 = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	co = yD
	cp = N1
	goto az
k3:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = ap
	yF = 0
	yG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bN = yG - ap
	if ap&3 == yF {
		goto cO
	}
	if bN == 0 {
		goto cO
	}
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if N5 != 0 {
		goto k4
	}
	dv = ap
	dw = bN
ah:
	iw = dv
	yS = dw
k5:
	Ob = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	if Ob != 0 {
		goto k6
	}
	yU = iw
k7:
	if yU == 0 {
		du = ap
		yz = yG
		goto gm
	}
	goto k2
a8:
	yU = 0
	goto k7
v:
	if bO == 0 {
		goto a8
	}
	N9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if N9 == 0 {
		lI = aq
		iv = ar
		goto cP
	}
	if uint32(ar) < 4 {
		lI = aq
		iv = ar
		goto cP
	}
	iu = aq
	lG = ar
k8:
	Oa = *(*int32)(unsafe.Add(a, uint32(iu)))
	yP = Oa ^ 0
	yQ = -2139062144
	if (16843008-yP|yP)&yQ != yQ {
		dv = iu
		dw = lG
		goto ah
	}
	yR = iu + 4
	lH = lG + -4
	if 3 < uint32(lH) {
		iu = yR
		lG = lH
		goto k8
	}
	lI = yR
	iv = lH
cP:
	if iv == 0 {
		goto a8
	}
	dv = lI
	dw = iv
	goto ah
cO:
	bO = base.B2i32(bN != yF)
	aq = ap
	ar = bN
	goto v
k4:
	f2 = bN + -1
	yH = 0
	yI = base.B2i32(f2 != yH)
	f3 = ap + 1
	if f3&3 == yH {
		bO = yI
		aq = f3
		ar = f2
		goto v
	}
	if f2 == 0 {
		bO = yI
		aq = f3
		ar = f2
		goto v
	}
	N6 = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	if N6 == 0 {
		dv = f3
		dw = f2
		goto ah
	}
	f4 = bN + -2
	yJ = 0
	yK = base.B2i32(f4 != yJ)
	f5 = ap + 2
	if f5&3 == yJ {
		bO = yK
		aq = f5
		ar = f4
		goto v
	}
	if f4 == 0 {
		bO = yK
		aq = f5
		ar = f4
		goto v
	}
	N7 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if N7 == 0 {
		dv = f5
		dw = f4
		goto ah
	}
	f6 = bN + -3
	yL = 0
	yM = base.B2i32(f6 != yL)
	yN = 3
	f7 = ap + yN
	if f7&yN == yL {
		bO = yM
		aq = f7
		ar = f6
		goto v
	}
	if f6 == 0 {
		bO = yM
		aq = f7
		ar = f6
		goto v
	}
	N8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if N8 == 0 {
		dv = f7
		dw = f6
		goto ah
	}
	yO = bN + -4
	bO = base.B2i32(yO != 0)
	aq = ap + 4
	ar = yO
	goto v
k6:
	yT = yS + -1
	if yT != 0 {
		iw = iw + 1
		yS = yT
		goto k5
	}
	goto a8
gq:
	if cp == -1 {
		lK = co
		goto k9
	}
	ix = co + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ix
	Od = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ix) < uint32(Od) {
		goto d4
	}
	Oe = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	if Oe != cp&255 {
		goto d3
	}
	yZ = l0 + 476
	Of = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = Of + -1
	lK = ix
k9:
	if al == -1 {
		lL = lK
		goto a7
	}
	iy = lK + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = iy
	Og = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(iy) < uint32(Og) {
		goto d2
	}
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if Oh == al&255 {
		y0 = iy
		goto cN
	}
	Oi = *(*int32)(unsafe.Add(a, _consts[10]))
	Oj = Fn12625(m, Oi)
	a = m.M
	Fn4723(m, Oj, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = lM
	i = l0 + lM<<6
	*(*int64)(unsafe.Add(a, uint32(i+2800))) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(i+2792))) = -1
	Ou = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(i+2788))) = Ou
	*(*int32)(unsafe.Add(a, uint32(i+2780))) = as
	*(*int32)(unsafe.Add(a, uint32(i+2772))) = y2
	*(*uint8)(unsafe.Add(a, uint32(i+2768))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(i+2756))) = 1
	Ov = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	*(*int32)(unsafe.Add(a, uint32(i+2784))) = Ov
	*(*int64)(unsafe.Add(a, uint32(i+2808))) = 0
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	switch Ow + -70 {
	default:
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45:
		goto la
	case 12, 44:
		goto lb
	case 14, 46:
		goto lc
	}
	OG = int32(*(*uint8)(unsafe.Add(a, uint32(as+1))))
	*(*int32)(unsafe.Add(a, uint32(i+2816))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+2760))) = -4294967296
	OH = int32(*(*uint8)(unsafe.Add(a, uint32(OG)+uint32(_consts[14]))))
	*(*int32)(unsafe.Add(a, uint32(i+2776))) = base.B2i32(OH == 114)
ld:
	OI = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = OI
	switch int32(-1) {
	case 0, 3:
		goto le
	case 1, 2:
	default:
	}
	zf = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = zf
	zg = zf
lf:
	zh = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = zh
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = zg
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = cq
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = as
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = zh
	if as == 0 {
		goto cQ
	}
	if cq == 0 {
		goto cQ
	}
	OL = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = OL
	OM = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = OM
cQ:
	c = b
	d = 59
	goto a
gt:
	Oq = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Oq
	Or = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	y7 = Or
	goto gu
cR:
	OB = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = OB
	switch int32(2) {
	case 0, 3:
		goto lg
	case 1, 2:
	default:
	}
	zc = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = zc
	zd = zc
lh:
	ze = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = ze
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = zd
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = cq
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = as
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = ze
	if as == 0 {
		goto cS
	}
	if cq == 0 {
		goto cS
	}
	OE = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = OE
	OF = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = OF
cS:
	c = b
	d = 62
	goto a
lc:
	zb = 1
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(as+zb))))
	*(*int32)(unsafe.Add(a, uint32(i+2816))) = zb
	*(*int64)(unsafe.Add(a, uint32(i+2760))) = -4294967296
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(Oz)+uint32(_consts[14]))))
	*(*int32)(unsafe.Add(a, uint32(i+2776))) = base.B2i32(OA == 114)
	goto cR
la:
	base.Wasm_trap_unreachable()
	for {
	}
lb:
	y9 = 1
	*(*int32)(unsafe.Add(a, uint32(i+2776))) = y9
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(as+y9))))
	*(*int64)(unsafe.Add(a, uint32(i+2760))) = -4294967296
	za = int32(*(*uint8)(unsafe.Add(a, uint32(Ox)+uint32(_consts[14]))))
	Oy = base.B2i32(za == 116)
	*(*int32)(unsafe.Add(a, uint32(i+2816))) = Oy
	if za == 116 {
		goto cR
	}
	goto ld
lg:
	OC = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = OC
	OD = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	zd = OD
	goto lh
le:
	OJ = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = OJ
	OK = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	zg = OK
	goto lf
gf:
	Ql = Fn455(m, l0)
	a = m.M
	if Ql != -1 {
		goto li
	}
	B7 = 0
	Qm = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Qm
	switch int32(7) {
	case 0, 3:
		goto lj
	case 1, 2:
	default:
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = B8
	B9 = B8
lk:
	Ca = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Ca
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = B9
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = B7
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = B7
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Ca
	c = b
	d = 67
	goto a
gg:
	ON = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l0+468))) = ON
	zi = l0 + 2708
	OO = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(l0+2712))) = OO
	dx = bP
	f8 = iA
ll:
	if dx == f8 {
		goto lm
	}
	zj = l0 + 476
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	if uint32(zk) < 2147483647 {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	gf = dx
	gg = -1
	gh = f8
a9:
	if gg == e {
		goto lo
	}
	zJ = 0
	zK = 1
	Ad = zJ
	iJ = gf
	iK = gg
	lY = zJ
	Ae = gh
	iL = zK
	Af = zK
lp:
	if iK == e {
		gq = iJ
		goto cT
	}
	if iK == -1 {
		gq = iJ
		goto cT
	}
	iM = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = iM
	Pe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(iM) < uint32(Pe) {
		goto dZ
	}
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(iM))))
	if Pf != iK&255 {
		goto dY
	}
	Ag = l0 + 476
	Pg = *(*int32)(unsafe.Add(a, uint32(Ag)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Pg + -1
	gq = iM
cT:
	if lY == iL {
		i1 = gq
		goto ba
	}
	dD = l0 + 32
	lZ = l0 + 2748
	a3 = l0 + 4
	dE = l0 + 8
	l3 = l0 + 2708
	dF = l0 + 476
	l4 = gq
	dG = gq
	Ah = lY
	gr = Ae
	dH = 0
cU:
	if dG == gr {
		goto lq
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uint32(Ai) < 2147483647 {
		goto lr
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	iR = 0
cV:
	Pw = *(*int32)(unsafe.Add(a, uint32(l0+2712)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = Pw
	AM = l0 + 464
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	AO = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO
	Px = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	AP = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Px + AP
	AQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if AQ < AP {
		goto bb
	}
	gA = l0 + AQ<<6
	Py = int32(*(*int8)(unsafe.Add(a, uint32(gA+2768))))
	if e != Py {
		goto bb
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(gA+2772)))
	if Pz != iL {
		goto bb
	}
	PA = *(*int32)(unsafe.Add(a, uint32(gA+2816)))
	if PA == 1 {
		goto ls
	}
	md = 102
lt:
	PB = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	PC = *(*int32)(unsafe.Add(a, uint32(gA+2760)))
	AR = 2
	PD = *(*int32)(unsafe.Add(a, uint32(gA+2764)))
	AS = *(*int32)(unsafe.Add(a, uint32(l0+(PB-PC)<<(uint(AR)%32)+PD<<(uint(AR)%32)+684)))
	if AS == AO {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = AS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = md
	AT = b + 128
	PE = m.G0
	AU = 16
	me = PE - AU
	m.G0 = me
	*(*int32)(unsafe.Add(a, uint32(me)+12)) = AT
	AV = -1
	Fn485(m, l0, 16958187, AV, AV, AT)
	a = m.M
	m.G0 = me + AU
	AW = 0
	PF = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = PF
	switch int32(7) {
	case 0, 3:
		goto lv
	case 1, 2:
	default:
	}
	AX = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = AX
	AY = AX
lw:
	AZ = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = AZ
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = AY
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = AW
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = AW
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = AZ
	c = b
	d = 67
	goto a
cW:
	gf = lS
	gg = zn
	gh = lS
	goto a9
lx:
	zF = 0
	O0 = m.G0
	zG = 16
	lR = O0 - zG
	m.G0 = lR
	*(*int32)(unsafe.Add(a, uint32(lR)+12)) = zF
	zH = -1
	Fn485(m, l0, 16841349, zH, zH, zF)
	a = m.M
	m.G0 = lR + zG
	zI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = zI
	lS = zI
	goto cW
lm:
	zn = -1
	OQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if OQ != 10 {
		gf = dx
		gg = zn
		gh = f8
		goto a9
	}
	OR = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	OS = m.T0[OR].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if OS != 0 {
		goto ly
	}
	zo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = zo
	lS = zo
	goto cW
ln:
	zl = 1
	zm = dx + zl
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = zm
	*(*int32)(unsafe.Add(a, uint32(zj))) = zk + zl
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	gf = zm
	gg = OP
	gh = f8
	goto a9
ly:
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = at
	zp = 0
	zq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = zq - at
	if at&3 == zp {
		goto cX
	}
	if bQ == 0 {
		goto cX
	}
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if OT != 0 {
		goto lz
	}
	dy = at
	dz = bQ
ai:
	iD = dy
	zC = dz
lA:
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	if OZ != 0 {
		goto lB
	}
	zE = iD
lC:
	if zE == 0 {
		dx = at
		f8 = zq
		goto ll
	}
	goto lx
bc:
	zE = 0
	goto lC
w:
	if bR == 0 {
		goto bc
	}
	OX = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if OX == 0 {
		lQ = au
		iC = av
		goto cY
	}
	if uint32(av) < 4 {
		lQ = au
		iC = av
		goto cY
	}
	iB = au
	lO = av
lD:
	OY = *(*int32)(unsafe.Add(a, uint32(iB)))
	zz = OY ^ 0
	zA = -2139062144
	if (16843008-zz|zz)&zA != zA {
		dy = iB
		dz = lO
		goto ai
	}
	zB = iB + 4
	lP = lO + -4
	if 3 < uint32(lP) {
		iB = zB
		lO = lP
		goto lD
	}
	lQ = zB
	iC = lP
cY:
	if iC == 0 {
		goto bc
	}
	dy = lQ
	dz = iC
	goto ai
cX:
	bR = base.B2i32(bQ != zp)
	au = at
	av = bQ
	goto w
lz:
	f9 = bQ + -1
	zr = 0
	zs = base.B2i32(f9 != zr)
	ga = at + 1
	if ga&3 == zr {
		bR = zs
		au = ga
		av = f9
		goto w
	}
	if f9 == 0 {
		bR = zs
		au = ga
		av = f9
		goto w
	}
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if OU == 0 {
		dy = ga
		dz = f9
		goto ai
	}
	gb = bQ + -2
	zt = 0
	zu = base.B2i32(gb != zt)
	gc = at + 2
	if gc&3 == zt {
		bR = zu
		au = gc
		av = gb
		goto w
	}
	if gb == 0 {
		bR = zu
		au = gc
		av = gb
		goto w
	}
	OV = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	if OV == 0 {
		dy = gc
		dz = gb
		goto ai
	}
	gd = bQ + -3
	zv = 0
	zw = base.B2i32(gd != zv)
	zx = 3
	ge = at + zx
	if ge&zx == zv {
		bR = zw
		au = ge
		av = gd
		goto w
	}
	if gd == 0 {
		bR = zw
		au = ge
		av = gd
		goto w
	}
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if OW == 0 {
		dy = ge
		dz = gd
		goto ai
	}
	zy = bQ + -4
	bR = base.B2i32(zy != 0)
	au = at + 4
	av = zy
	goto w
lB:
	zD = zC + -1
	if zD != 0 {
		iD = iD + 1
		zC = zD
		goto lA
	}
	goto bc
lo:
	dA = gf
	gi = gh
lE:
	if dA == gi {
		goto lF
	}
	zL = l0 + 476
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	if uint32(zM) < 2147483647 {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	iH = dA
	cr = -1
	iI = gi
bd:
	Pd = base.B2i32(cr == e)
	if cr == e {
		goto lH
	}
	Ab = 1
lI:
	Ac = base.B2i32(cr != e)
	Ad = Pd
	iJ = iH
	iK = cr
	lY = Ac
	Ae = iI
	iL = Ab
	Af = Ac
	goto lp
cZ:
	iH = lX
	cr = zP
	iI = lX
	goto bd
lJ:
	z7 = 0
	Pc = m.G0
	z8 = 16
	lW = Pc - z8
	m.G0 = lW
	*(*int32)(unsafe.Add(a, uint32(lW)+12)) = z7
	z9 = -1
	Fn485(m, l0, 16841349, z9, z9, z7)
	a = m.M
	m.G0 = lW + z8
	Aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Aa
	lX = Aa
	goto cZ
lF:
	zP = -1
	O2 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if O2 != 10 {
		iH = dA
		cr = zP
		iI = gi
		goto bd
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	O4 = m.T0[O3].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if O4 != 0 {
		goto lK
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = zQ
	lX = zQ
	goto cZ
lG:
	zN = 1
	zO = dA + zN
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = zO
	*(*int32)(unsafe.Add(a, uint32(zL))) = zM + zN
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	iH = zO
	cr = O1
	iI = gi
	goto bd
lK:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = aw
	zR = 0
	zS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bS = zS - aw
	if aw&3 == zR {
		goto c0
	}
	if bS == 0 {
		goto c0
	}
	O5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if O5 != 0 {
		goto lL
	}
	dB = aw
	dC = bS
aj:
	iG = dB
	z4 = dC
lM:
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if Pb != 0 {
		goto lN
	}
	z6 = iG
lO:
	if z6 == 0 {
		dA = aw
		gi = zS
		goto lE
	}
	goto lJ
be:
	z6 = 0
	goto lO
x:
	if bT == 0 {
		goto be
	}
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if O9 == 0 {
		lV = ax
		iF = ay
		goto c1
	}
	if uint32(ay) < 4 {
		lV = ax
		iF = ay
		goto c1
	}
	iE = ax
	lT = ay
lP:
	Pa = *(*int32)(unsafe.Add(a, uint32(iE)))
	z1 = Pa ^ 0
	z2 = -2139062144
	if (16843008-z1|z1)&z2 != z2 {
		dB = iE
		dC = lT
		goto aj
	}
	z3 = iE + 4
	lU = lT + -4
	if 3 < uint32(lU) {
		iE = z3
		lT = lU
		goto lP
	}
	lV = z3
	iF = lU
c1:
	if iF == 0 {
		goto be
	}
	dB = lV
	dC = iF
	goto aj
c0:
	bT = base.B2i32(bS != zR)
	ax = aw
	ay = bS
	goto x
lL:
	gj = bS + -1
	zT = 0
	zU = base.B2i32(gj != zT)
	gk = aw + 1
	if gk&3 == zT {
		bT = zU
		ax = gk
		ay = gj
		goto x
	}
	if gj == 0 {
		bT = zU
		ax = gk
		ay = gj
		goto x
	}
	O6 = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if O6 == 0 {
		dB = gk
		dC = gj
		goto aj
	}
	gl = bS + -2
	zV = 0
	zW = base.B2i32(gl != zV)
	gm = aw + 2
	if gm&3 == zV {
		bT = zW
		ax = gm
		ay = gl
		goto x
	}
	if gl == 0 {
		bT = zW
		ax = gm
		ay = gl
		goto x
	}
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	if O7 == 0 {
		dB = gm
		dC = gl
		goto aj
	}
	gn = bS + -3
	zX = 0
	zY = base.B2i32(gn != zX)
	zZ = 3
	gp = aw + zZ
	if gp&zZ == zX {
		bT = zY
		ax = gp
		ay = gn
		goto x
	}
	if gn == 0 {
		bT = zY
		ax = gp
		ay = gn
		goto x
	}
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if O8 == 0 {
		dB = gp
		dC = gn
		goto aj
	}
	z0 = bS + -4
	bT = base.B2i32(z0 != 0)
	ax = aw + 4
	ay = z0
	goto x
lN:
	z5 = z4 + -1
	if z5 != 0 {
		iG = iG + 1
		z4 = z5
		goto lM
	}
	goto be
lH:
	Ab = 3
	goto lI
ba:
	B3 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Qg = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Qg
	switch int32(-57) {
	case 0, 3:
	case 1, 2:
		goto lQ
	default:
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Qh
	Qi = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	B5 = Qi
lR:
	B6 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = B6
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = B5
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = i1
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = B3
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = B6
	if B3 == 0 {
		goto c2
	}
	if i1 == 0 {
		goto c2
	}
	Qj = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Qj
	Qk = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Qk
c2:
	c = b
	d = 3
	goto a
lS:
	i1 = a4
	goto ba
lT:
	if gz != e {
		goto lU
	}
	a4 = gy
	b0 = mb
	a5 = Ah + 1
	b1 = iQ
	b2 = dH
F:
	if a5 != iL {
		l4 = a4
		dG = b0
		Ah = a5
		gr = b1
		dH = b2
		goto cU
	}
	goto lS
c3:
	switch AH + -17 {
	case 0:
		goto lV
	default:
	case 5:
		i1 = gy
		goto ba
	}
	mc = base.B2i32(gz == 10)
	if gz == -1 {
		iR = mc
		goto cV
	}
	if Af&mc == 0 {
		goto lT
	}
	iR = mc
	goto cV
c4:
	Ps = *(*int32)(unsafe.Add(a, uint32(dD)))
	gy = ma
	mb = ma
	gz = AF
	iQ = AG
	AH = Ps
	goto c3
lq:
	Al = *(*int32)(unsafe.Add(a, uint32(dD)))
	if Al == 10 {
		goto lW
	}
	gy = l4
	mb = dG
	gz = -1
	iQ = gr
	AH = Al
	goto c3
lr:
	Aj = 1
	Ak = dG + Aj
	*(*int32)(unsafe.Add(a, uint32(a3))) = Ak
	*(*int32)(unsafe.Add(a, uint32(dF))) = Ai + Aj
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	ma = Ak
	AF = Ph
	AG = gr
	goto c4
lW:
	Pi = *(*int32)(unsafe.Add(a, uint32(lZ)))
	Pj = m.T0[Pi].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Pj == 0 {
		goto lX
	}
	p = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	Am = 0
	An = *(*int32)(unsafe.Add(a, uint32(dE)))
	bU = An - p
	if p&3 == Am {
		goto c5
	}
	if bU == 0 {
		goto c5
	}
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Pk != 0 {
		goto lY
	}
	dI = p
	dJ = bU
ak:
	iP = dI
	Az = dJ
lZ:
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	if Pq != 0 {
		goto l0
	}
	AB = iP
l1:
	if AB == 0 {
		l4 = p
		dG = p
		gr = An
		goto cU
	}
	AC = 0
	Pr = m.G0
	AD = 16
	l8 = Pr - AD
	m.G0 = l8
	*(*int32)(unsafe.Add(a, uint32(l8)+12)) = AC
	AE = -1
	Fn485(m, l0, 16841349, AE, AE, AC)
	a = m.M
	m.G0 = l8 + AD
lX:
	l9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = l9
	ma = l9
	AF = -1
	AG = l9
	goto c4
bf:
	AB = 0
	goto l1
y:
	if bV == 0 {
		goto bf
	}
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if Po == 0 {
		l7 = az
		iO = aA
		goto c6
	}
	if uint32(aA) < 4 {
		l7 = az
		iO = aA
		goto c6
	}
	iN = az
	l5 = aA
l2:
	Pp = *(*int32)(unsafe.Add(a, uint32(iN)))
	Aw = Pp ^ 0
	Ax = -2139062144
	if (16843008-Aw|Aw)&Ax != Ax {
		dI = iN
		dJ = l5
		goto ak
	}
	Ay = iN + 4
	l6 = l5 + -4
	if 3 < uint32(l6) {
		iN = Ay
		l5 = l6
		goto l2
	}
	l7 = Ay
	iO = l6
c6:
	if iO == 0 {
		goto bf
	}
	dI = l7
	dJ = iO
	goto ak
c5:
	bV = base.B2i32(bU != Am)
	az = p
	aA = bU
	goto y
lY:
	gs = bU + -1
	Ao = 0
	Ap = base.B2i32(gs != Ao)
	gt = p + 1
	if gt&3 == Ao {
		bV = Ap
		az = gt
		aA = gs
		goto y
	}
	if gs == 0 {
		bV = Ap
		az = gt
		aA = gs
		goto y
	}
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if Pl == 0 {
		dI = gt
		dJ = gs
		goto ak
	}
	gu = bU + -2
	Aq = 0
	Ar = base.B2i32(gu != Aq)
	gv = p + 2
	if gv&3 == Aq {
		bV = Ar
		az = gv
		aA = gu
		goto y
	}
	if gu == 0 {
		bV = Ar
		az = gv
		aA = gu
		goto y
	}
	Pm = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	if Pm == 0 {
		dI = gv
		dJ = gu
		goto ak
	}
	gw = bU + -3
	As = 0
	At = base.B2i32(gw != As)
	Au = 3
	gx = p + Au
	if gx&Au == As {
		bV = At
		az = gx
		aA = gw
		goto y
	}
	if gw == 0 {
		bV = At
		az = gx
		aA = gw
		goto y
	}
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	if Pn == 0 {
		dI = gx
		dJ = gw
		goto ak
	}
	Av = bU + -4
	bV = base.B2i32(Av != 0)
	az = p + 4
	aA = Av
	goto y
l0:
	AA = Az + -1
	if AA != 0 {
		iP = iP + 1
		Az = AA
		goto lZ
	}
	goto bf
lV:
	AI = 0
	Pt = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Pt
	switch int32(7) {
	case 0, 3:
		goto l3
	case 1, 2:
	default:
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = AJ
	AK = AJ
l4:
	AL = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = AL
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = AK
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = AI
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = AI
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = AL
	c = b
	d = 67
	goto a
l3:
	Pu = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Pu
	Pv = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	AK = Pv
	goto l4
bb:
	if Ad == 0 {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = AN
	A7 = b + 144
	PM = m.G0
	A8 = 16
	mg = PM - A8
	m.G0 = mg
	*(*int32)(unsafe.Add(a, uint32(mg)+12)) = A7
	A9 = -1
	Fn485(m, l0, 17036060, A9, A9, A7)
	a = m.M
	m.G0 = mg + A8
	if iR != 0 {
		goto l6
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 23
l6:
	Ba = 0
	PN = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = PN
	switch int32(7) {
	case 0, 3:
		goto l7
	case 1, 2:
	default:
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Bb
	Bc = Bb
l8:
	Bd = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Bd
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Bc
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Ba
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Ba
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Bd
	c = b
	d = 67
	goto a
ls:
	md = 116
	goto lt
lu:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = md
	A0 = b + 112
	PI = m.G0
	A1 = 16
	mf = PI - A1
	m.G0 = mf
	*(*int32)(unsafe.Add(a, uint32(mf)+12)) = A0
	A2 = -1
	Fn485(m, l0, 17042179, A2, A2, A0)
	a = m.M
	m.G0 = mf + A1
	A3 = 0
	PJ = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = PJ
	switch int32(7) {
	case 0, 3:
		goto l9
	case 1, 2:
	default:
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = A4
	A5 = A4
ma:
	A6 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = A6
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = A5
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = A3
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = A3
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = A6
	c = b
	d = 67
	goto a
lv:
	PG = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = PG
	PH = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	AY = PH
	goto lw
l9:
	PK = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = PK
	PL = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	A5 = PL
	goto ma
l5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = AN
	if dH != 0 {
		goto mb
	}
	Be = 17036124
mc:
	Bf = b + 160
	PQ = m.G0
	Bg = 16
	mh = PQ - Bg
	m.G0 = mh
	*(*int32)(unsafe.Add(a, uint32(mh)+12)) = Bf
	Bh = -1
	Fn485(m, l0, Be, Bh, Bh, Bf)
	a = m.M
	m.G0 = mh + Bg
	if iR != 0 {
		goto md
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 24
md:
	Bi = 0
	PR = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = PR
	switch int32(7) {
	case 0, 3:
		goto me
	case 1, 2:
	default:
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Bj
	Bk = Bj
mf:
	Bl = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Bl
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Bk
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Bi
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Bi
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Bl
	c = b
	d = 67
	goto a
l7:
	PO = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = PO
	PP = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Bc = PP
	goto l8
mb:
	Be = 16994933
	goto mc
me:
	PS = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = PS
	PT = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Bk = PT
	goto mf
lU:
	cs = 0
	if gz != 92 {
		a4 = gy
		b0 = mb
		a5 = cs
		b1 = iQ
		b2 = dH
		goto F
	}
	dK = gy
	dL = iQ
mg:
	if dK == dL {
		goto mh
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uint32(Bm) < 2147483647 {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = 29
	iV = dK
	mn = dL
c7:
	if e == -1 {
		goto mj
	}
	BG = dH
mk:
	a4 = iV
	b0 = iV
	a5 = cs
	b1 = mn
	b2 = BG
	goto F
mi:
	mo = 1
	iW = dK + mo
	*(*int32)(unsafe.Add(a, uint32(a3))) = iW
	*(*int32)(unsafe.Add(a, uint32(dF))) = Bm + mo
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if e == BH {
		goto ml
	}
	dO = dH
mm:
	if BH == 13 {
		goto mn
	}
	a4 = iW
	b0 = iW
	a5 = cs
	b1 = dL
	b2 = dO
	goto F
c8:
	mm = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = mm
	iV = mm
	mn = mm
	goto c7
mo:
	BD = 0
	P4 = m.G0
	BE = 16
	ml = P4 - BE
	m.G0 = ml
	*(*int32)(unsafe.Add(a, uint32(ml)+12)) = BD
	BF = -1
	Fn485(m, l0, 16841349, BF, BF, BD)
	a = m.M
	m.G0 = ml + BE
	goto c8
mh:
	PU = *(*int32)(unsafe.Add(a, uint32(dD)))
	if PU != 10 {
		iV = dK
		mn = dL
		goto c7
	}
	PV = *(*int32)(unsafe.Add(a, uint32(lZ)))
	PW = m.T0[PV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if PW == 0 {
		goto c8
	}
	aB = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aB
	Bn = 0
	Bo = *(*int32)(unsafe.Add(a, uint32(dE)))
	bW = Bo - aB
	if aB&3 == Bn {
		goto c9
	}
	if bW == 0 {
		goto c9
	}
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if PX != 0 {
		goto mp
	}
	dM = aB
	dN = bW
al:
	iU = dM
	BA = dN
mq:
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	if P3 != 0 {
		goto mr
	}
	BC = iU
ms:
	if BC == 0 {
		dK = aB
		dL = Bo
		goto mg
	}
	goto mo
bg:
	BC = 0
	goto ms
z:
	if bX == 0 {
		goto bg
	}
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if P1 == 0 {
		mk = aC
		iT = aD
		goto da
	}
	if uint32(aD) < 4 {
		mk = aC
		iT = aD
		goto da
	}
	iS = aC
	mi = aD
mt:
	P2 = *(*int32)(unsafe.Add(a, uint32(iS)))
	Bx = P2 ^ 0
	By = -2139062144
	if (16843008-Bx|Bx)&By != By {
		dM = iS
		dN = mi
		goto al
	}
	Bz = iS + 4
	mj = mi + -4
	if 3 < uint32(mj) {
		iS = Bz
		mi = mj
		goto mt
	}
	mk = Bz
	iT = mj
da:
	if iT == 0 {
		goto bg
	}
	dM = mk
	dN = iT
	goto al
c9:
	bX = base.B2i32(bW != Bn)
	aC = aB
	aD = bW
	goto z
mp:
	gB = bW + -1
	Bp = 0
	Bq = base.B2i32(gB != Bp)
	gC = aB + 1
	if gC&3 == Bp {
		bX = Bq
		aC = gC
		aD = gB
		goto z
	}
	if gB == 0 {
		bX = Bq
		aC = gC
		aD = gB
		goto z
	}
	PY = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if PY == 0 {
		dM = gC
		dN = gB
		goto al
	}
	gD = bW + -2
	Br = 0
	Bs = base.B2i32(gD != Br)
	gE = aB + 2
	if gE&3 == Br {
		bX = Bs
		aC = gE
		aD = gD
		goto z
	}
	if gD == 0 {
		bX = Bs
		aC = gE
		aD = gD
		goto z
	}
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	if PZ == 0 {
		dM = gE
		dN = gD
		goto al
	}
	gF = bW + -3
	Bt = 0
	Bu = base.B2i32(gF != Bt)
	Bv = 3
	gG = aB + Bv
	if gG&Bv == Bt {
		bX = Bu
		aC = gG
		aD = gF
		goto z
	}
	if gF == 0 {
		bX = Bu
		aC = gG
		aD = gF
		goto z
	}
	P0 = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	if P0 == 0 {
		dM = gG
		dN = gF
		goto al
	}
	Bw = bW + -4
	bX = base.B2i32(Bw != 0)
	aC = aB + 4
	aD = Bw
	goto z
mr:
	BB = BA + -1
	if BB != 0 {
		iU = iU + 1
		BA = BB
		goto mq
	}
	goto bg
mj:
	BG = 1
	goto mk
ml:
	dO = mo
	goto mm
mn:
	ct = iW
	gH = dL
mu:
	if ct == gH {
		goto mv
	}
	BI = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uint32(BI) < 2147483647 {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = 29
	a4 = ct
	b0 = ct
	a5 = cs
	b1 = gH
	b2 = dO
	goto F
db:
	i0 = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = i0
	a4 = i0
	b0 = i0
	a5 = B2
	b1 = i0
	b2 = dO
	goto F
mx:
	mt = 0
	Qf = m.G0
	B0 = 16
	mu = Qf - B0
	m.G0 = mu
	*(*int32)(unsafe.Add(a, uint32(mu)+12)) = mt
	B1 = -1
	Fn485(m, l0, 16841349, B1, B1, mt)
	a = m.M
	m.G0 = mu + B0
	B2 = mt
	goto db
mv:
	P5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if P5 == 10 {
		goto my
	}
	a4 = ct
	b0 = ct
	a5 = cs
	b1 = gH
	b2 = dO
	goto F
mw:
	BJ = 1
	mp = ct + BJ
	*(*int32)(unsafe.Add(a, uint32(a3))) = mp
	*(*int32)(unsafe.Add(a, uint32(dF))) = BI + BJ
	a4 = mp
	b0 = mp
	a5 = cs
	b1 = gH
	b2 = dO
	goto F
my:
	P6 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	P7 = m.T0[P6].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if P7 == 0 {
		B2 = cs
		goto db
	}
	aE = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aE
	BK = 0
	BL = *(*int32)(unsafe.Add(a, uint32(dE)))
	bY = BL - aE
	if aE&3 == BK {
		goto dc
	}
	if bY == 0 {
		goto dc
	}
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if P8 != 0 {
		goto mz
	}
	dP = aE
	dQ = bY
am:
	iZ = dP
	BX = dQ
mA:
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	if Qe != 0 {
		goto mB
	}
	BZ = iZ
mC:
	if BZ == 0 {
		ct = aE
		gH = BL
		goto mu
	}
	goto mx
bh:
	BZ = 0
	goto mC
A:
	if bZ == 0 {
		goto bh
	}
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if Qc == 0 {
		ms = aF
		iY = aG
		goto dd
	}
	if uint32(aG) < 4 {
		ms = aF
		iY = aG
		goto dd
	}
	iX = aF
	mq = aG
mD:
	Qd = *(*int32)(unsafe.Add(a, uint32(iX)))
	BU = Qd ^ 0
	BV = -2139062144
	if (16843008-BU|BU)&BV != BV {
		dP = iX
		dQ = mq
		goto am
	}
	BW = iX + 4
	mr = mq + -4
	if 3 < uint32(mr) {
		iX = BW
		mq = mr
		goto mD
	}
	ms = BW
	iY = mr
dd:
	if iY == 0 {
		goto bh
	}
	dP = ms
	dQ = iY
	goto am
dc:
	bZ = base.B2i32(bY != BK)
	aF = aE
	aG = bY
	goto A
mz:
	gI = bY + -1
	BM = 0
	BN = base.B2i32(gI != BM)
	gJ = aE + 1
	if gJ&3 == BM {
		bZ = BN
		aF = gJ
		aG = gI
		goto A
	}
	if gI == 0 {
		bZ = BN
		aF = gJ
		aG = gI
		goto A
	}
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if P9 == 0 {
		dP = gJ
		dQ = gI
		goto am
	}
	gK = bY + -2
	BO = 0
	BP = base.B2i32(gK != BO)
	gL = aE + 2
	if gL&3 == BO {
		bZ = BP
		aF = gL
		aG = gK
		goto A
	}
	if gK == 0 {
		bZ = BP
		aF = gL
		aG = gK
		goto A
	}
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if Qa == 0 {
		dP = gL
		dQ = gK
		goto am
	}
	gM = bY + -3
	BQ = 0
	BR = base.B2i32(gM != BQ)
	BS = 3
	gN = aE + BS
	if gN&BS == BQ {
		bZ = BR
		aF = gN
		aG = gM
		goto A
	}
	if gM == 0 {
		bZ = BR
		aF = gN
		aG = gM
		goto A
	}
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if Qb == 0 {
		dP = gN
		dQ = gM
		goto am
	}
	BT = bY + -4
	bZ = base.B2i32(BT != 0)
	aF = aE + 4
	aG = BT
	goto A
mB:
	BY = BX + -1
	if BY != 0 {
		iZ = iZ + 1
		BX = BY
		goto mA
	}
	goto bh
lQ:
	B4 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = B4
	B5 = B4
	goto lR
li:
	*(*int32)(unsafe.Add(a, uint32(l0+2704))) = 1
	Qp = *(*int32)(unsafe.Add(a, uint32(aV)))
	Qq = *(*int32)(unsafe.Add(a, uint32(o)))
	oL = Qq
	oM = Qp
	goto eZ
lj:
	Qn = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Qn
	Qo = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	B9 = Qo
	goto lk
aG:
	if e == 58 {
		goto mE
	}
	QA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dR = QA
	goto G
ea:
	Qy = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Qy
	Qz = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Cg = Qz
	goto eb
mE:
	mw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	QB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if mv != QB {
		dR = mw
		goto G
	}
	Ci = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Ci
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = Ci
	Cj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	mx = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	QC = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = QC
	switch mx + -60 {
	case 0, 3:
		goto mF
	case 1, 2:
		goto de
	default:
	}
	if mx != 3 {
		goto de
	}
mF:
	QD = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = QD
	QE = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Cl = QE
mG:
	Cm = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Cm
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Cl
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = mw
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Cj
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Cm
	if Cj == 0 {
		goto df
	}
	if mw == 0 {
		goto df
	}
	QF = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = QF
	QG = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = QG
df:
	c = b
	d = mx
	goto a
de:
	Ck = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Ck
	Cl = Ck
	goto mG
d6:
	QI = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = QI
	QJ = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Cp = QJ
	goto d7
mH:
	CM = 0
	Rf = m.G0
	CN = 16
	mC = Rf - CN
	m.G0 = mC
	*(*int32)(unsafe.Add(a, uint32(mC)+12)) = CM
	CO = -1
	Fn485(m, l0, 16841349, CO, CO, CM)
	a = m.M
	m.G0 = mC + CN
	Rg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Rg
	f = my
	goto ar
dz:
	my = -1
	Q4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if Q4 != 10 {
		f = my
		goto ar
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	Q6 = m.T0[Q5].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Q6 != 0 {
		goto mI
	}
	Q7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Q7
	f = my
	goto ar
dA:
	Cv = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = i2 + Cv
	*(*int32)(unsafe.Add(a, uint32(Ct))) = Cu + Cv
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	f = Q3
	goto ar
mI:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = aH
	Cw = 0
	Cx = *(*int32)(unsafe.Add(a, uint32(Cr)))
	b3 = Cx - aH
	if aH&3 == Cw {
		goto dg
	}
	if b3 == 0 {
		goto dg
	}
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if Q8 != 0 {
		goto mJ
	}
	dS = aH
	dT = b3
an:
	i5 = dS
	CJ = dT
mK:
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if Re != 0 {
		goto mL
	}
	CL = i5
mM:
	if CL == 0 {
		i2 = aH
		Cs = Cx
		goto dy
	}
	goto mH
bi:
	CL = 0
	goto mM
B:
	if b4 == 0 {
		goto bi
	}
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if Rc == 0 {
		mB = aI
		i4 = aJ
		goto dh
	}
	if uint32(aJ) < 4 {
		mB = aI
		i4 = aJ
		goto dh
	}
	i3 = aI
	mz = aJ
mN:
	Rd = *(*int32)(unsafe.Add(a, uint32(i3)))
	CG = Rd ^ 0
	CH = -2139062144
	if (16843008-CG|CG)&CH != CH {
		dS = i3
		dT = mz
		goto an
	}
	CI = i3 + 4
	mA = mz + -4
	if 3 < uint32(mA) {
		i3 = CI
		mz = mA
		goto mN
	}
	mB = CI
	i4 = mA
dh:
	if i4 == 0 {
		goto bi
	}
	dS = mB
	dT = i4
	goto an
dg:
	b4 = base.B2i32(b3 != Cw)
	aI = aH
	aJ = b3
	goto B
mJ:
	gO = b3 + -1
	Cy = 0
	Cz = base.B2i32(gO != Cy)
	gP = aH + 1
	if gP&3 == Cy {
		b4 = Cz
		aI = gP
		aJ = gO
		goto B
	}
	if gO == 0 {
		b4 = Cz
		aI = gP
		aJ = gO
		goto B
	}
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	if Q9 == 0 {
		dS = gP
		dT = gO
		goto an
	}
	gQ = b3 + -2
	CA = 0
	CB = base.B2i32(gQ != CA)
	gR = aH + 2
	if gR&3 == CA {
		b4 = CB
		aI = gR
		aJ = gQ
		goto B
	}
	if gQ == 0 {
		b4 = CB
		aI = gR
		aJ = gQ
		goto B
	}
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if Ra == 0 {
		dS = gR
		dT = gQ
		goto an
	}
	gS = b3 + -3
	CC = 0
	CD = base.B2i32(gS != CC)
	CE = 3
	gT = aH + CE
	if gT&CE == CC {
		b4 = CD
		aI = gT
		aJ = gS
		goto B
	}
	if gS == 0 {
		b4 = CD
		aI = gT
		aJ = gS
		goto B
	}
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if Rb == 0 {
		dS = gT
		dT = gS
		goto an
	}
	CF = b3 + -4
	b4 = base.B2i32(CF != 0)
	aI = aH + 4
	aJ = CF
	goto B
mL:
	CK = CJ + -1
	if CK != 0 {
		i5 = i5 + 1
		CJ = CK
		goto mK
	}
	goto bi
mO:
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(CX)+uint32(_consts[18]))))
	j = Rh
	goto b
dJ:
	CX = f + -60
	if uint32(CX) < 3 {
		goto mO
	}
	goto d
dO:
	if f != 61 {
		goto d
	}
	j = 42
	goto b
dN:
	if f != 61 {
		goto d
	}
	j = 43
	goto b
dM:
	if f != 61 {
		goto d
	}
	j = 50
	goto b
dL:
	if f == 62 {
		goto mP
	}
	CV = 55
mQ:
	if f == 61 {
		goto mR
	}
	CW = CV
mS:
	j = CW
	goto b
dK:
	if f != 61 {
		goto d
	}
	j = 27
	goto b
dI:
	if f != 61 {
		goto d
	}
	j = 53
	goto b
dH:
	if f == 61 {
		goto mT
	}
	CT = 55
mU:
	if f == 47 {
		goto mV
	}
	CU = CT
mW:
	j = CU
	goto b
dG:
	if f == 62 {
		goto mX
	}
	CR = 55
mY:
	if f == 61 {
		goto mZ
	}
	CS = CR
m0:
	j = CS
	goto b
dF:
	if f != 61 {
		goto d
	}
	j = 36
	goto b
dE:
	if f == 61 {
		goto m1
	}
	CP = 55
m2:
	if f == 42 {
		goto m3
	}
	CQ = CP
m4:
	j = CQ
	goto b
dD:
	if f != 61 {
		goto d
	}
	j = 41
	goto b
dC:
	if f != 61 {
		goto d
	}
	j = 40
	goto b
dB:
	if f != 61 {
		goto d
	}
	j = 28
	goto b
m1:
	CP = 38
	goto m2
m3:
	CQ = 35
	goto m4
mX:
	CR = 51
	goto mY
mZ:
	CS = 37
	goto m0
mT:
	CT = 39
	goto mU
mV:
	CU = 47
	goto mW
mP:
	CV = 34
	goto mQ
mR:
	CW = 30
	goto mS
bj:
	EE = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	SM = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = SM
	switch g1 + -60 {
	case 0, 3:
		goto m5
	case 1, 2:
		goto di
	default:
	}
	if g1 != 3 {
		goto di
	}
m5:
	SN = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = SN
	SO = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	EG = SO
m6:
	EH = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = EH
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = EG
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = jc
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = EE
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = EH
	if EE == 0 {
		goto dj
	}
	if jc == 0 {
		goto dj
	}
	SP = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = SP
	SQ = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = SQ
dj:
	c = b
	d = g1
	goto a
dQ:
	SK = *(*int32)(unsafe.Add(a, _consts[10]))
	SL = Fn12625(m, SK)
	a = m.M
	Fn4723(m, SL, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	SI = *(*int32)(unsafe.Add(a, _consts[10]))
	SJ = Fn12625(m, SI)
	a = m.M
	Fn4723(m, SJ, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m7:
	SG = *(*int32)(unsafe.Add(a, _consts[10]))
	SH = Fn12625(m, SG)
	a = m.M
	Fn4723(m, SH, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m8:
	SE = *(*int32)(unsafe.Add(a, _consts[10]))
	SF = Fn12625(m, SE)
	a = m.M
	Fn4723(m, SF, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m9:
	if f == -1 {
		goto dR
	}
	goto bq
br:
	CY = l0 + 8
	Rj = *(*int32)(unsafe.Add(a, uint32(CY)))
	CZ = l0 + 4
	Rk = *(*int32)(unsafe.Add(a, uint32(CZ)))
	i6 = Rk
	C0 = Rj
na:
	if i6 == C0 {
		goto nb
	}
	C1 = l0 + 476
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	if uint32(C2) < 2147483647 {
		goto nc
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	aN = -1
aF:
	switch e + -42 {
	case 0:
		goto nd
	default:
	case 4:
		goto ne
	case 5:
		goto nf
	case 18:
		goto ng
	case 20:
		goto nh
	}
e:
	cu = 55
ao:
	if cu == 55 {
		goto ni
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jc = Rz
	g1 = cu
	goto bj
bp:
	if j == 55 {
		goto m9
	}
	goto br
nj:
	Dk = 0
	Rx = m.G0
	Dl = 16
	mH = Rx - Dl
	m.G0 = mH
	*(*int32)(unsafe.Add(a, uint32(mH)+12)) = Dk
	Dm = -1
	Fn485(m, l0, 16841349, Dm, Dm, Dk)
	a = m.M
	m.G0 = mH + Dl
	Ry = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Ry
	aN = mD
	goto aF
nb:
	mD = -1
	Rm = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if Rm != 10 {
		aN = mD
		goto aF
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	Ro = m.T0[Rn].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if Ro != 0 {
		goto nk
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = Rp
	aN = mD
	goto aF
nc:
	C3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = i6 + C3
	*(*int32)(unsafe.Add(a, uint32(C1))) = C2 + C3
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	aN = Rl
	goto aF
nk:
	aK = *(*int32)(unsafe.Add(a, uint32(CZ)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = aK
	C4 = 0
	C5 = *(*int32)(unsafe.Add(a, uint32(CY)))
	b5 = C5 - aK
	if aK&3 == C4 {
		goto dk
	}
	if b5 == 0 {
		goto dk
	}
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if Rq != 0 {
		goto nl
	}
	dU = aK
	dV = b5
ap:
	i9 = dU
	Dh = dV
nm:
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if Rw != 0 {
		goto nn
	}
	Dj = i9
no:
	if Dj == 0 {
		i6 = aK
		C0 = C5
		goto na
	}
	goto nj
bk:
	Dj = 0
	goto no
C:
	if b6 == 0 {
		goto bk
	}
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if Ru == 0 {
		mG = aL
		i8 = aM
		goto dl
	}
	if uint32(aM) < 4 {
		mG = aL
		i8 = aM
		goto dl
	}
	i7 = aL
	mE = aM
np:
	Rv = *(*int32)(unsafe.Add(a, uint32(i7)))
	De = Rv ^ 0
	Df = -2139062144
	if (16843008-De|De)&Df != Df {
		dU = i7
		dV = mE
		goto ap
	}
	Dg = i7 + 4
	mF = mE + -4
	if 3 < uint32(mF) {
		i7 = Dg
		mE = mF
		goto np
	}
	mG = Dg
	i8 = mF
dl:
	if i8 == 0 {
		goto bk
	}
	dU = mG
	dV = i8
	goto ap
dk:
	b6 = base.B2i32(b5 != C4)
	aL = aK
	aM = b5
	goto C
nl:
	gU = b5 + -1
	C6 = 0
	C7 = base.B2i32(gU != C6)
	gV = aK + 1
	if gV&3 == C6 {
		b6 = C7
		aL = gV
		aM = gU
		goto C
	}
	if gU == 0 {
		b6 = C7
		aL = gV
		aM = gU
		goto C
	}
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	if Rr == 0 {
		dU = gV
		dV = gU
		goto ap
	}
	gW = b5 + -2
	C8 = 0
	C9 = base.B2i32(gW != C8)
	gX = aK + 2
	if gX&3 == C8 {
		b6 = C9
		aL = gX
		aM = gW
		goto C
	}
	if gW == 0 {
		b6 = C9
		aL = gX
		aM = gW
		goto C
	}
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	if Rs == 0 {
		dU = gX
		dV = gW
		goto ap
	}
	gY = b5 + -3
	Da = 0
	Db = base.B2i32(gY != Da)
	Dc = 3
	gZ = aK + Dc
	if gZ&Dc == Da {
		b6 = Db
		aL = gZ
		aM = gY
		goto C
	}
	if gY == 0 {
		b6 = Db
		aL = gZ
		aM = gY
		goto C
	}
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if Rt == 0 {
		dU = gZ
		dV = gY
		goto ap
	}
	Dd = b5 + -4
	b6 = base.B2i32(Dd != 0)
	aL = aK + 4
	aM = Dd
	goto C
nn:
	Di = Dh + -1
	if Di != 0 {
		i9 = i9 + 1
		Dh = Di
		goto nm
	}
	goto bk
ni:
	Dn = l0 + 4
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	if aN != -1 {
		goto nq
	}
	jc = Do
	g1 = j
	goto bj
nh:
	if f != 62 {
		goto e
	}
	if aN != 61 {
		goto e
	}
	cu = 45
	goto ao
ng:
	if f != 60 {
		goto e
	}
	if aN != 61 {
		goto e
	}
	cu = 44
	goto ao
nf:
	if f != 47 {
		goto e
	}
	if aN != 61 {
		goto e
	}
	cu = 48
	goto ao
ne:
	if f != 46 {
		goto e
	}
	if aN != 46 {
		goto e
	}
	cu = 52
	goto ao
nd:
	if f != 42 {
		goto e
	}
	if aN != 61 {
		goto e
	}
	cu = 46
	goto ao
nq:
	ja = Do + -1
	*(*int32)(unsafe.Add(a, uint32(Dn))) = ja
	RA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ja) < uint32(RA) {
		goto m8
	}
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	if RB != aN&255 {
		goto m7
	}
	Dp = l0 + 476
	RC = *(*int32)(unsafe.Add(a, uint32(Dp)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = RC + -1
	jc = ja
	g1 = j
	goto bj
bt:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if dW < 1 {
		goto bl
	}
	if e != 125 {
		goto bl
	}
	RT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if RT != 0 {
		goto bl
	}
	RU = *(*int32)(unsafe.Add(a, uint32(l0+dW<<6+2816)))
	if RU == 1 {
		goto nr
	}
	DD = 102
ns:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = DD
	mK = 16
	DE = b + mK
	RV = m.G0
	mL = RV - mK
	m.G0 = mL
	*(*int32)(unsafe.Add(a, uint32(mL)+12)) = DE
	DF = -1
	Fn485(m, l0, 16947543, DF, DF, DE)
	a = m.M
	m.G0 = mL + mK
	DG = 0
	RW = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = RW
	switch int32(7) {
	case 0, 3:
		goto nt
	case 1, 2:
	default:
	}
	DH = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = DH
	DI = DH
nu:
	DJ = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = DJ
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = DI
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = DG
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = DG
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = DJ
	c = b
	d = 67
	goto a
bs:
	g0 = l0 + 480
	Ds = *(*int32)(unsafe.Add(a, uint32(g0)))
	if Ds < 200 {
		goto nv
	}
	Dt = 0
	RH = m.G0
	Du = 16
	mJ = RH - Du
	m.G0 = mJ
	*(*int32)(unsafe.Add(a, uint32(mJ)+12)) = Dt
	Dv = -1
	Fn485(m, l0, 16842554, Dv, Dv, Dt)
	a = m.M
	m.G0 = mJ + Du
	Dw = 0
	RI = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = RI
	switch int32(7) {
	case 0, 3:
		goto nw
	case 1, 2:
	default:
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Dx
	Dy = Dx
nx:
	Dz = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Dz
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Dy
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Dw
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Dw
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Dz
	c = b
	d = 67
	goto a
nv:
	*(*uint8)(unsafe.Add(a, uint32(l0+Ds+484))) = uint8(e)
	RL = *(*int32)(unsafe.Add(a, uint32(g0)))
	DA = 2
	RM = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l0+RL<<(uint(DA)%32)+684))) = RM
	RN = *(*int32)(unsafe.Add(a, uint32(g0)))
	RO = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	RP = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	*(*int32)(unsafe.Add(a, uint32(l0+RN<<(uint(DA)%32)+1484))) = RO - RP
	RQ = *(*int32)(unsafe.Add(a, uint32(g0)))
	DB = 1
	*(*int32)(unsafe.Add(a, uint32(g0))) = RQ + DB
	RR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if RR < DB {
		goto D
	}
	DC = l1 + 4
	RS = *(*int32)(unsafe.Add(a, uint32(DC)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = RS + 1
	goto D
nw:
	RJ = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = RJ
	RK = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Dy = RK
	goto nx
bl:
	DK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	mM = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	if DK|mM != 0 {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	DL = b + 32
	RZ = m.G0
	DM = 16
	mN = RZ - DM
	m.G0 = mN
	*(*int32)(unsafe.Add(a, uint32(mN)+12)) = DL
	DN = -1
	Fn485(m, l0, 17049048, DN, DN, DL)
	a = m.M
	m.G0 = mN + DM
	DO = 0
	R0 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = R0
	switch int32(7) {
	case 0, 3:
		goto nz
	case 1, 2:
	default:
	}
	DP = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = DP
	DQ = DP
nA:
	DR = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = DR
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = DQ
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = DO
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = DO
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = DR
	c = b
	d = 67
	goto a
nr:
	DD = 116
	goto ns
nt:
	RX = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = RX
	RY = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	DI = RY
	goto nu
ny:
	if mM < 1 {
		goto aq
	}
	mO = mM + -1
	*(*int32)(unsafe.Add(a, uint32(l0+480))) = mO
	dX = int32(*(*int8)(unsafe.Add(a, uint32(l0+mO+484))))
	if e != 41 {
		goto nB
	}
	if dX == 40 {
		goto aq
	}
nB:
	if e != 93 {
		goto nC
	}
	if dX == 91 {
		goto aq
	}
nC:
	if e != 125 {
		goto nD
	}
	if dX == 123 {
		goto aq
	}
nD:
	if dW < 1 {
		goto bm
	}
	if dX != 123 {
		goto bm
	}
	R3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	R4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if R3+-1 != R4 {
		goto bm
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(l0+dW<<6+2816)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if R5 == 1 {
		goto nE
	}
	DS = 102
nF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DS
	DT = b + 64
	R6 = m.G0
	DU = 16
	mP = R6 - DU
	m.G0 = mP
	*(*int32)(unsafe.Add(a, uint32(mP)+12)) = DT
	DV = -1
	Fn485(m, l0, 17049037, DV, DV, DT)
	a = m.M
	m.G0 = mP + DU
	DW = 0
	R7 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = R7
	switch int32(7) {
	case 0, 3:
		goto nG
	case 1, 2:
	default:
	}
	DX = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = DX
	DY = DX
nH:
	DZ = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = DZ
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = DY
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = DW
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = DW
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = DZ
	c = b
	d = 67
	goto a
nz:
	R1 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = R1
	R2 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	DQ = R2
	goto nA
aq:
	if dW < 1 {
		goto D
	}
	Ef = l1 + 4
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	Eh = -1
	mS = Eg + Eh
	*(*int32)(unsafe.Add(a, uint32(Ef))) = mS
	if Eh < mS {
		goto nI
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(l0+dW<<6+2816)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	if Sj == 1 {
		goto nJ
	}
	Ei = 102
nK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ei
	Ej = b + 48
	Sk = m.G0
	Ek = 16
	mT = Sk - Ek
	m.G0 = mT
	*(*int32)(unsafe.Add(a, uint32(mT)+12)) = Ej
	El = -1
	Fn485(m, l0, 17049037, El, El, Ej)
	a = m.M
	m.G0 = mT + Ek
	Em = 0
	Sl = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Sl
	switch int32(7) {
	case 0, 3:
		goto nL
	case 1, 2:
	default:
	}
	En = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = En
	Eo = En
nM:
	Ep = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Ep
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Eo
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Em
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Em
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Ep
	c = b
	d = 67
	goto a
bm:
	if DK != 0 {
		goto aq
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(l0+mO<<2+684)))
	Sa = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if D0 == Sa {
		goto nN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	D1 = b + 96
	Sb = m.G0
	D2 = 16
	mQ = Sb - D2
	m.G0 = mQ
	*(*int32)(unsafe.Add(a, uint32(mQ)+12)) = D1
	D3 = -1
	Fn485(m, l0, 16958236, D3, D3, D1)
	a = m.M
	m.G0 = mQ + D2
	D4 = 0
	Sc = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Sc
	switch int32(7) {
	case 0, 3:
		goto nO
	case 1, 2:
	default:
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = D5
	D6 = D5
nP:
	D7 = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = D7
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = D6
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = D4
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = D4
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = D7
	c = b
	d = 67
	goto a
nE:
	DS = 116
	goto nF
nG:
	R8 = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = R8
	R9 = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	DY = R9
	goto nH
nN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	D8 = b + 80
	Sf = m.G0
	D9 = 16
	mR = Sf - D9
	m.G0 = mR
	*(*int32)(unsafe.Add(a, uint32(mR)+12)) = D8
	Ea = -1
	Fn485(m, l0, 17048947, Ea, Ea, D8)
	a = m.M
	m.G0 = mR + D9
	Eb = 0
	Sg = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Sg
	switch int32(7) {
	case 0, 3:
		goto nQ
	case 1, 2:
	default:
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Ec
	Ed = Ec
nR:
	Ee = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = Ee
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = Ed
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Eb
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Eb
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = Ee
	c = b
	d = 67
	goto a
nO:
	Sd = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Sd
	Se = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	D6 = Se
	goto nP
nQ:
	Sh = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Sh
	Si = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Ed = Si
	goto nR
nI:
	if e != 125 {
		goto D
	}
	Eq = l1 + 8
	So = *(*int32)(unsafe.Add(a, uint32(Eq)))
	if mS != So {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	*(*int32)(unsafe.Add(a, uint32(Eq))) = Eg + -2
	*(*int64)(unsafe.Add(a, uint32(l1+52))) = 0
	goto D
nJ:
	Ei = 116
	goto nK
nL:
	Sm = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Sm
	Sn = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Eo = Sn
	goto nM
dT:
	if e != 61 {
		goto dm
	}
	Sw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Sx = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Sw-Sx != 1 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = 1
dm:
	Ey = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Ez = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	EA = e + -33
	if 93 < uint32(EA) {
		jb = 55
		goto nS
	}
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(EA)+uint32(_consts[19]))))
	jb = Sy
nS:
	Sz = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Sz
	switch jb + -60 {
	case 0, 3:
		goto nT
	case 1, 2:
		goto dn
	default:
	}
	if jb != 3 {
		goto dn
	}
nT:
	SA = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = SA
	SB = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	EC = SB
nU:
	ED = -1
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = ED
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = EC
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = Ey
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = Ez
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = ED
	if Ez == 0 {
		goto do
	}
	if Ey == 0 {
		goto do
	}
	SC = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = SC
	SD = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = SD
do:
	c = b
	d = jb
	goto a
dU:
	Su = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = Su
	Sv = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Ew = Sv
	goto dV
dn:
	EB = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = EB
	EC = EB
	goto nU
di:
	EF = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = EF
	EG = EF
	goto m6
}
func Fn7663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var pL, H, p, a1, Y, gQ, gR, dy, pM, pN, gS, gT, gU, pO, dz, F int32
	var pP, dA, aA, aB, dB, Z, dC, bl, L, T, U, V, W, gV, pQ, gW int32
	var gX, pR, gY, gZ, g0, g1, e, dD, X, d, c, b, cz, f, pS, bL int32
	var dE, g2, pT, pU, pV, pW, pX, pY, dF, o, J, aC, pZ, a2, cA, dG int32
	var g3, p0, g4, g5, cB, bm, g6, cC, p1, g7, cD, p2, p3, p4, g8, g9 int32
	var p5, dH, p6, p7, dI, p8, p9, qa, qb, qc, qd, qe, aM, qf, qg, qh int32
	var ha, qi, qj, qk, ql, dJ, qm, dK, qn, cE, qo, dL, qp, cF, dM, qq int32
	var dN, qr, cG, qs, dO, qt, cH, hb, qu, dP, dQ, qv, dR, dS, hc, qw int32
	var dT, dU, qx, dV, dW, hd, qy, cI, he, ai, qz, qA, hf, qB, hg, qC int32
	var qD, hh, qE, qF, hi, qG, qH, qI, hj, qJ, qK, bn, qL, cJ, aj, qM int32
	var qN, hk, qO, hl, qP, qQ, hm, qR, qS, hn, qT, qU, qV, ho, qW, qX int32
	var bo, hp, qY, cK, hq, ak, qZ, q0, hr, q1, hs, q2, q3, ht, q4, q5 int32
	var hu, q6, q7, q8, hv, q9, ra, bp, rb, cL, al, rc, rd, hw, re, hx int32
	var rf, rg, hy, rh, ri, hz, rj, rk, rl, hA, rm, rn, bq, ro, dX, rp int32
	var rq, rr, dY, rs, dZ, hB, ac, hC, hD, N, ap, aN, rt, ru, rv, rw int32
	var rx, ry, rz, rA, rB, hE, rC, rD, rE, hF, rF, rG, hG, aO, rH, hH int32
	var hI, d0, rI, hJ, rJ, d1, cM, rK, rL, hK, hL, hM, rM, rN, hN, rO int32
	var d2, d3, a3, hO, hP, hQ, hR, d4, rP, hS, rQ, d5, cN, rR, rS, hT int32
	var hU, hV, rT, rU, hW, rV, bM, d6, a4, hX, hY, hZ, h0, d7, rW, aa int32
	var h1, h2, O, aq, aP, rX, rY, rZ, r0, r1, r2, r3, r4, r5, h3, r6 int32
	var r7, r8, h4, r9, sa, h5, aQ, sb, d8, cO, sc, sd, h6, h7, h8, se int32
	var sf, ab, h9, ia, P, ar, aR, sg, sh, si, sj, sk, sl, sm, sn, so int32
	var ib, sp, sq, sr, ic, ss, st, id, aS, su, a5, bN, br, r, K, ie int32
	var ig, ih, ii, ad, am, a6, sv, ij, sw, sx, sy, sz, sA, sB, sC, sD int32
	var ik, ae, as, bs, sE, il, sF, sG, sH, sI, sJ, sK, sL, im, af, at int32
	var bt, sM, in, sN, sO, sP, sQ, sR, sS, sT, io, ag, aD, bO, sU, ip int32
	var sV, sW, sX, sY, iq, sZ, s0, ir, is, Q, au, aT, s1, s2, s3, s4 int32
	var s5, s6, s7, s8, s9, it, ta, tb, tc, iu, td, te, iv, aU, tf, d9 int32
	var tg, th, bP, ti, tj, tk, tl, tm, ea, eb, tn, to, iw, ix, iy, iz int32
	var iA, iB, ec, iC, iD, iE, iF, ed, tp, tq, tr, ee, ts, cP, tt, bQ int32
	var iG, av, tu, bR, tv, tw, tx, ty, tz, tA, ef, tB, tC, bS, tD, cQ int32
	var tE, tF, tG, eg, eh, tH, tI, iH, iI, iJ, iK, iL, iM, ei, iN, iO int32
	var iP, iQ, tJ, tK, tL, a7, tM, iR, tN, tO, iS, tP, tQ, ej, ek, bT int32
	var tR, el, tS, an, aE, cR, tT, tU, tV, tW, tX, tY, tZ, em, t0, t1 int32
	var bU, t2, t3, t4, t5, t6, en, eo, t7, t8, iT, iU, iV, iW, iX, iY int32
	var ep, iZ, i0, i1, i2, eq, t9, ua, ub, uc, i3, i4, ud, s, q, S int32
	var i5, z, G, aw, n, i6, er, i7, ue, uf, i8, i9, ja, ug, jb, es int32
	var jc, uh, ui, jd, je, jf, uj, uk, jg, jh, ji, et, jj, ul, um, jk int32
	var jl, jm, un, uo, jn, jo, jp, eu, jq, jr, js, jt, ju, jv, up, ev int32
	var uq, cS, ur, jw, cT, ew, ex, us, jx, ut, jy, cU, jz, jA, jB, ey int32
	var jC, ez, uu, uv, uw, jD, ux, jE, jF, uy, uz, uA, uB, jG, jH, uC int32
	var eA, jI, eB, uD, jJ, jK, eC, uE, uF, jL, bu, jM, eD, jN, eE, uG int32
	var jO, uH, uI, uJ, uK, uL, eF, eG, uM, uN, jP, jQ, jR, jS, jT, jU int32
	var eH, jV, uO, jW, bV, jX, jY, jZ, uP, j0, uQ, uR, bW, uS, uT, uU int32
	var uV, uW, uX, eI, eJ, uY, uZ, j1, j2, j3, j4, j5, j6, eK, j7, u0 int32
	var eL, j8, j9, eM, ka, u1, bX, kb, u2, u3, kc, u4, u5, kd, bY, ke int32
	var kf, u6, kg, kh, eN, u7, u8, u9, ki, va, kj, eO, kk, bv, bZ, vb int32
	var vc, kl, km, eP, vd, ve, vf, vg, kn, vh, ko, vi, vj, eQ, eR, vk int32
	var kp, vl, kq, vm, vn, eS, kr, cV, eT, vo, vp, ks, vq, vr, kt, vs int32
	var vt, ku, vu, vv, eU, kv, cW, eV, vw, vx, vy, vz, vA, vB, vC, vD int32
	var vE, vF, B, C, D, A, kw, vG, kx, ky, kz, kA, kB, b0, a8, aF int32
	var kC, ax, kD, cX, eW, aV, vH, cY, vI, vJ, vK, ah, kE, kF, R, ay int32
	var aW, vL, vM, vN, vO, vP, vQ, vR, vS, vT, kG, vU, vV, vW, kH, vX int32
	var vY, kI, aX, kJ, b1, vZ, kK, kL, v0, kM, eX, kN, kO, eY, kP, kQ int32
	var kR, b2, kS, v1, v2, v3, kT, v4, eZ, kU, v5, v6, kV, e0, v7, e1 int32
	var v8, b3, v9, wa, wb, wc, e2, e3, wd, we, kW, kX, kY, kZ, k0, k1 int32
	var e4, k2, k3, k4, k5, e5, wf, wg, wh, k6, bw, cZ, wi, wj, wk, e6 int32
	var e7, wl, wm, k7, k8, k9, la, lb, lc, e8, wn, ld, wo, c0, le, lf int32
	var lg, lh, e9, li, lj, wp, wq, lk, ll, c1, wr, ws, wt, fa, fb, wu int32
	var wv, lm, ln, lo, lp, lq, lr, fc, ww, ls, wx, c2, lt, wy, lu, wz int32
	var wA, wB, lv, lw, lx, wC, a9, wD, ly, wE, wF, lz, b4, b5, fd, bx int32
	var fe, lA, ff, lB, lC, lD, lE, ba, wG, lF, wH, wI, lG, c3, c4, fg int32
	var by, c5, wJ, wK, lH, lI, lJ, wL, wM, lK, c6, wN, wO, lL, lM, lN int32
	var wP, wQ, lO, lP, lQ, lR, lS, bz, wR, lT, wS, wT, lU, b6, b7, fh int32
	var bA, lV, lW, wU, lX, lY, lZ, wV, l3, l4, l5, l6, bb, wW, l7, wX int32
	var wY, l8, b8, b9, fi, bB, wZ, w0, l9, ma, mb, mc, c7, w1, w2, w3 int32
	var fj, fk, w4, w5, md, me, mf, mg, mh, mi, fl, w6, mj, w7, c8, mk int32
	var ca, ml, fm, w8, mm, bC, mn, fn, c9, da, w9, xa, mo, xb, xc, xd int32
	var fo, fp, fq, db, cb, mp, fr, xe, mq, bc, xf, mr, ms, xg, mt, fs int32
	var mu, mv, xh, ft, fu, dc, mw, mx, my, dd, aY, bD, bE, de, mz, mA int32
	var fv, xi, fw, fx, cc, xj, mB, fy, xk, mC, fz, mD, mE, fA, mF, mG int32
	var mH, xl, xm, xn, mI, xo, xp, fB, aZ, fC, mJ, xq, mK, mL, xr, mM int32
	var fD, mN, mO, xs, fE, fF, df, mP, fG, fH, dg, dh, fI, mQ, xt, xu int32
	var fJ, mR, di, fK, xv, xw, xx, mS, mT, dj, xy, fL, mU, xz, xA, xB int32
	var fM, xC, xD, xE, fN, fO, xF, xG, mV, mW, mX, mY, mZ, m0, fP, m1 int32
	var m2, fQ, m3, m4, xH, dk, m5, xI, cd, m6, xJ, xK, m7, xL, xM, m8 int32
	var m9, fR, xN, fS, ce, xO, xP, xQ, xR, fT, fU, xS, xT, na, nb, nc int32
	var nd, ne, nf, fV, ng, nh, ni, nj, fW, xU, xV, xW, nk, cf, bF, xX int32
	var xY, xZ, x0, fX, fY, x1, x2, nl, nm, nn, no, np, nq, fZ, nr, ns int32
	var nt, nu, cg, nv, x3, nw, x4, nx, ny, bd, x5, ch, nz, nA, x6, x7 int32
	var f0, x8, x9, ya, f1, f2, yb, yc, nB, nC, nD, nE, nF, nG, f3, nH int32
	var nI, f4, nJ, nK, yd, f5, nL, ye, ci, nM, yf, yg, nN, yh, yi, nO int32
	var yj, f6, yk, f7, yl, cj, ym, yn, yo, yp, f8, f9, yq, yr, nP, nQ int32
	var nR, nS, nT, nU, ga, nV, nW, nX, nY, gb, ys, yt, yu, nZ, n0, gc int32
	var yv, yw, yx, yy, gd, ge, yz, yA, n1, n2, n3, n4, n5, n6, gf, n7 int32
	var n8, n9, bG, gg, yB, oa, ob, yC, oc, yD, yE, dl, yF, yG, yH, yI int32
	var yJ, yK, gh, gi, yL, yM, od, oe, of, og, oh, oi, gj, oj, ok, gk int32
	var ol, om, yN, gl, on, yO, ck, oo, yP, yQ, op, yR, yS, cl, be, gm int32
	var cm, bH, gn, gp, gq, yT, oq, yU, or, os, yV, ot, gr, ou, ov, gs int32
	var ow, ox, oy, cn, oz, yW, yX, co, oA, gt, yY, oB, bI, oC, gu, dm int32
	var yZ, y0, oD, y1, y2, y3, y4, gv, y5, y6, y7, gw, gx, y8, y9, oE int32
	var oF, oG, oH, oI, oJ, gy, oK, oL, oM, oN, za, cp, oO, zb, oP, zc int32
	var oQ, zd, ze, cq, zf, cr, zg, aG, zh, a0, zi, bf, zj, zk, zl, zm int32
	var zn, aH, aI, az, dn, cs, bg, aJ, aK, bJ, do, oR, zo, zp, gz, zq int32
	var zr, zs, gA, gB, zt, zu, oS, oT, oU, oV, oW, oX, gC, oY, oZ, o0 int32
	var o1, zv, ct, o2, zw, zx, o3, zy, dp, dq, dr, cu, ds, o4, zz, gD int32
	var o5, zA, dt, o6, cv, bh, ao, bi, gE, du, o7, o8, bK, o9, zB, zC int32
	var pa, gF, gG, zD, pb, zE, gH, zF, zG, zH, gI, gJ, zI, zJ, pc, pd int32
	var pe, pf, pg, ph, gK, pi, pj, pk, pl, zK, cw, pm, zL, zM, pn, zN int32
	var dv, gL, cx, bj, aL, bk, po, dw, pp, zO, zP, gM, zQ, zR, zS, gN int32
	var gO, zT, zU, pq, pr, ps, pt, pu, pv, gP, pw, px, py, pz, zV, cy int32
	var pA, zW, zX, pB, zY, pC, zZ, pD, pE, pF, pG, pH, pI, pJ, pK, z0 int32
	var dx, E, z1, g, h, i, j, k, l, t, u, v, w, x, y, I int32
	var z2, z3, z4, z5, z6, z7 int64
	pL = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = l0 + 112
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = l0 + 108
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 35 < uint32(gQ-a1) {
		dz = a1
		goto F
	}
	gR = a1 + 36
	if gR <= gQ {
		dz = a1
		goto F
	}
	dy = l0 + 104
	pM = *(*int32)(unsafe.Add(a, uint32(dy)))
	pN = base.I32_div_s(gR, int32(4))
	gS = a1 + pN + 1060
	gT = Fn2364(m, pM, gS)
	a = m.M
	if gT != 0 {
		goto a0
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if gU == 0 {
		goto a1
	}
	Fn2365(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
a1:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
i:
	I = -9
e:
	return I
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = dz + 36
	F = l0 + 104
	pP = *(*int32)(unsafe.Add(a, uint32(F)))
	dA = pP + a1
	*(*int64)(unsafe.Add(a, uint32(dA+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(dA+24))) = l2
	aA = l0 + 100
	aB = l0 + 92
	dB = l0 + 96
	Z = l0 + 116
	dC = l0 + 120
	bl = l0 + 124
	L = l1
	T = pL
	U = a1
	V = dA
	W = 0
f:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)))
	pQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if pQ != 14 {
		gY = L
		goto R
	}
	gW = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if gW == 0 {
		goto S
	}
	if uint32(gW) <= uint32(H-gV) {
		goto S
	}
	gZ = L
	g0 = 1
	g1 = 0
a2:
	e = gZ
	dD = g0
	X = T
	d = U
	c = V
	b = gV
	cz = g1
T:
	switch dD {
	case 0:
		goto a3
	default:
	}
	uc = *(*int32)(unsafe.Add(a, uint32(p)))
	i3 = uc + -36
	*(*int32)(unsafe.Add(a, uint32(p))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if i4 == -1 {
		ky = cz
		goto U
	}
	ud = *(*int32)(unsafe.Add(a, uint32(c+28)))
	s = e
	q = i3
	S = i4
	i5 = ud
	z = b
	G = cz
a4:
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	n = aw + S
	switch i5 + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	case 4:
		goto a9
	case 5:
		goto ba
	case 6:
		goto bb
	case 7:
		goto bc
	case 8:
		goto bd
	case 9:
		goto be
	case 10:
		goto bf
	case 11:
		goto bg
	case 12:
		goto bh
	case 13:
		goto bi
	case 14:
		goto bj
	case 15:
		goto bk
	default:
		kz = G
	}
bl:
	return kz
a0:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = gS
	*(*int32)(unsafe.Add(a, uint32(dy))) = gT
	pO = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	dz = pO
	goto F
R:
	gZ = gY
	g0 = 0
	g1 = W
	goto a2
S:
	gX = L + 4
	pR = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = gX + pR<<2
	goto R
b:
	e = t
	dD = 0
	X = u
	d = v
	c = w
	b = x
	cz = y
	goto T
a:
	e = g
	dD = 1
	X = h
	d = i
	c = j
	b = k
	cz = l
	goto T
c:
	if E == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + z1<<2
	u = f
	v = d
	w = c
	x = b + 1
	y = a5
	goto b
C:
	E = base.B2i32(dx == 0)
	goto c
V:
	z0 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z0 - pG<<2 + -4
	g = pF
	h = pH
	i = pI
	j = pJ
	k = pK
	l = 0
	goto a
W:
	zO = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if po < zO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gL
	*(*int32)(unsafe.Add(a, uint32(aL+20))) = gL
	*(*int32)(unsafe.Add(a, uint32(aL+16))) = bk
	zP = *(*int32)(unsafe.Add(a, uint32(Y)))
	gM = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(zP-gM) < 36 {
		goto bn
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(F)))
	py = zQ
	pz = aL
bo:
	zV = *(*int32)(unsafe.Add(a, uint32(bk)))
	cy = py + gM
	pA = 24
	zW = *(*int32)(unsafe.Add(a, uint32(pz+pA)))
	*(*int32)(unsafe.Add(a, uint32(cy+pA))) = zW
	zX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = zX + 36
	*(*int32)(unsafe.Add(a, uint32(cy+28))) = 9
	*(*int32)(unsafe.Add(a, uint32(cy+32))) = bj
	pB = 2
	*(*int32)(unsafe.Add(a, uint32(cy+16))) = bk + zV<<(uint(pB)%32)
	zY = *(*int32)(unsafe.Add(a, uint32(bk)))
	L = bk + zY<<(uint(pB)%32)
	T = cx
	U = gM
	V = cy
	W = pp
	goto f
X:
	o8 = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	if gE < o8 {
		goto bp
	}
	bK = o6
	o9 = gE
bq:
	if uint32(H) <= uint32(bK) {
		goto br
	}
	zB = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if zB == zC {
		goto bs
	}
br:
	pa = -1
	gF = o9 + pa
	*(*int32)(unsafe.Add(a, uint32(ao))) = gF
	if o8 <= gF {
		bK = bK + pa
		o9 = gF
		goto bq
	}
bp:
	gG = 0
	zD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if zD == gG {
		g = dt
		h = cv
		i = bh
		j = ao
		k = du
		l = gG
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if -1 < pb {
		pF = dt
		pG = pb
		pH = cv
		pI = bh
		pJ = ao
		pK = du
		goto V
	}
	g = dt
	h = cv
	i = bh
	j = ao
	k = du
	l = gG
	goto a
Y:
	o4 = 0
	zz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if zz == o4 {
		g = dp
		h = dq
		i = dr
		j = cu
		k = ds
		l = o4
		goto a
	}
	gD = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	if o5 < gD {
		g = dp
		h = dq
		i = dr
		j = cu
		k = ds
		l = gD
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = zA - o5<<2 + -4
	g = dp
	h = dq
	i = dr
	j = cu
	k = ds
	l = gD
	goto a
D:
	oR = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if oR == 2147483647 {
		goto bt
	}
	zo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if oR < zo {
		dp = dn
		dq = cs
		dr = bg
		cu = aJ
		ds = bJ
		goto Y
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aJ+20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aJ+16))) = aK
	zp = *(*int32)(unsafe.Add(a, uint32(Y)))
	gz = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(zp-gz) < 36 {
		goto bu
	}
	zq = *(*int32)(unsafe.Add(a, uint32(F)))
	o0 = zq
	o1 = aJ
bv:
	zv = *(*int32)(unsafe.Add(a, uint32(aK)))
	ct = o0 + gz
	o2 = 24
	zw = *(*int32)(unsafe.Add(a, uint32(o1+o2)))
	*(*int32)(unsafe.Add(a, uint32(ct+o2))) = zw
	zx = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = zx + 36
	*(*int32)(unsafe.Add(a, uint32(ct+28))) = 10
	*(*int32)(unsafe.Add(a, uint32(ct+32))) = bg
	o3 = 2
	*(*int32)(unsafe.Add(a, uint32(ct+16))) = aK + zv<<(uint(o3)%32)
	zy = *(*int32)(unsafe.Add(a, uint32(aK)))
	L = aK + zy<<(uint(o3)%32)
	T = cs
	U = gz
	V = ct
	W = do
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	g = aH
	h = f
	i = d
	j = aI
	k = az
	l = 1
	goto a
bw:
	ze = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(b+ze) <= uint32(H) {
		goto bx
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
by:
	co = c + 4
	oA = l0 + 124
	gt = *(*int32)(unsafe.Add(a, uint32(oA)))
	if gt == 0 {
		goto bz
	}
	yY = *(*int32)(unsafe.Add(a, uint32(gt+20)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = yY
	bI = gt
bA:
	oC = l0 + 120
	gu = *(*int32)(unsafe.Add(a, uint32(oC)))
	if gu == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(gu+16))) = bI
bB:
	*(*int32)(unsafe.Add(a, uint32(bI+20))) = gu
	*(*int32)(unsafe.Add(a, uint32(bI+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(oC))) = bI
	dm = bI
bC:
	*(*int32)(unsafe.Add(a, uint32(co))) = dm
	if dm == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = -1
	yZ = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(yZ+4))) = o
	y0 = *(*int32)(unsafe.Add(a, uint32(co)))
	oD = l0 + 116
	y1 = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(y0+12))) = y1
	y2 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(y2+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	y3 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(oD))) = y3
	y4 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	gv = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(y4-gv) < 36 {
		goto bD
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	oM = y5
	oN = c
bE:
	za = *(*int32)(unsafe.Add(a, uint32(o)))
	cp = oM + gv
	oO = 24
	zb = *(*int32)(unsafe.Add(a, uint32(oN+oO)))
	*(*int32)(unsafe.Add(a, uint32(cp+oO))) = zb
	oP = l0 + 112
	zc = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = zc + 36
	*(*int32)(unsafe.Add(a, uint32(cp+28))) = 7
	*(*int32)(unsafe.Add(a, uint32(cp+32))) = d
	oQ = 2
	*(*int32)(unsafe.Add(a, uint32(cp+16))) = o + za<<(uint(oQ)%32)
	zd = *(*int32)(unsafe.Add(a, uint32(o)))
	L = o + zd<<(uint(oQ)%32)
	T = f
	U = gv
	V = cp
	W = J
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(bH+20))) = gp
	*(*int32)(unsafe.Add(a, uint32(bH+16))) = cl
	yT = *(*int32)(unsafe.Add(a, uint32(gn+12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = yT
	oq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(oq-be) < 36 {
		goto bF
	}
	yU = *(*int32)(unsafe.Add(a, uint32(F)))
	ox = yU
	oy = bH
bG:
	cn = ox + be
	*(*int32)(unsafe.Add(a, uint32(cn+16))) = cl
	oz = 24
	yW = *(*int32)(unsafe.Add(a, uint32(oy+oz)))
	*(*int32)(unsafe.Add(a, uint32(cn+oz))) = yW
	*(*int32)(unsafe.Add(a, uint32(cn+32))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn+28))) = 3
	yX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = yX + 36
	L = cl
	T = gm
	U = be
	V = cn
	W = gq
	goto f
bH:
	nx = c + 4
	ny = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = ny
	if ny != 0 {
		goto bI
	}
	return -2
bJ:
	mS = c + 4
	mT = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mT
	if mT != 0 {
		goto bK
	}
	return -2
H:
	mQ = dg + 4
	xt = *(*int32)(unsafe.Add(a, uint32(mQ)))
	xu = *(*int32)(unsafe.Add(a, uint32(xt+12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = xu
	fJ = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = fJ + 20
	di = *(*int32)(unsafe.Add(a, uint32(mR)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+16)))
	if fK == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(fK+20))) = di
bM:
	if di == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(di+16))) = fK
bN:
	xv = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = xv
	*(*int32)(unsafe.Add(a, uint32(bl))) = fJ
	xw = *(*int32)(unsafe.Add(a, uint32(dh)))
	xx = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = dh + xw<<2 + 4
	u = fG
	v = fH
	w = dg
	x = xx
	y = fI
	goto b
Z:
	mz = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	if my < mz {
		goto aa
	}
	if mz == 2147483647 {
		goto aa
	}
	fG = dd
	fH = bE
	dg = aY
	dh = bD
	fI = de
	goto H
ab:
	xe = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if xe <= fo {
		mx = 0
		my = fo
		dd = fp
		aY = db
		bD = cb
		bE = fq
		de = fr
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(db+20))) = mp
	*(*int32)(unsafe.Add(a, uint32(db+16))) = cb
	mq = *(*int32)(unsafe.Add(a, uint32(Y)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(mq-bc) < 36 {
		goto bO
	}
	xf = *(*int32)(unsafe.Add(a, uint32(F)))
	ft = bc
	fu = xf
ac:
	*(*int32)(unsafe.Add(a, uint32(p))) = ft + 36
	dc = fu + bc
	*(*int32)(unsafe.Add(a, uint32(dc+32))) = fq
	*(*int64)(unsafe.Add(a, uint32(dc+24))) = 60129542144
	mw = cb + 12
	*(*int32)(unsafe.Add(a, uint32(dc+16))) = mw
	L = mw
	T = fp
	U = bc
	V = dc
	W = fr
	goto f
bP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	ca = c + 4
	ml = l0 + 124
	fm = *(*int32)(unsafe.Add(a, uint32(ml)))
	if fm == 0 {
		goto bQ
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(fm+20)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = w8
	bC = fm
bR:
	mn = l0 + 120
	fn = *(*int32)(unsafe.Add(a, uint32(mn)))
	if fn == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(fn+16))) = bC
bS:
	*(*int32)(unsafe.Add(a, uint32(bC+20))) = fn
	*(*int32)(unsafe.Add(a, uint32(bC+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(mn))) = bC
	c9 = bC
bT:
	*(*int32)(unsafe.Add(a, uint32(ca))) = c9
	if c9 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = -1
	da = 0
	w9 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(w9+4))) = da
	xa = *(*int32)(unsafe.Add(a, uint32(ca)))
	mo = l0 + 116
	xb = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(xa+12))) = xb
	xc = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(xc+8))) = da
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	xd = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = xd
	fo = da
	fp = f
	fq = d
	db = c
	cb = o
	mp = b
	fr = J
	goto ab
bU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	mc = l0 + 112
	c7 = *(*int32)(unsafe.Add(a, uint32(mc)))
	w1 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(w1-c7) {
		mj = c7
		goto bV
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	w3 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fj = w3 + 36
	if fj <= w2 {
		fl = 0
		goto bW
	}
	fk = l0 + 104
	w4 = *(*int32)(unsafe.Add(a, uint32(fk)))
	w5 = base.I32_div_s(fj, int32(4))
	md = fj + w5 + 1024
	me = Fn2364(m, w4, md)
	a = m.M
	if me != 0 {
		goto bX
	}
	mf = *(*int32)(unsafe.Add(a, uint32(fk)))
	if mf == 0 {
		goto bY
	}
	Fn2365(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
bY:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mg
	mh = mg
	mi = -9
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mh
	fl = mi
bW:
	if fl < 0 {
		I = fl
		goto e
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	mj = w6
bV:
	*(*int32)(unsafe.Add(a, uint32(mc))) = mj + 36
	w7 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	c8 = w7 + c7
	*(*int32)(unsafe.Add(a, uint32(c8+32))) = d
	*(*int64)(unsafe.Add(a, uint32(c8+24))) = 68719476736
	mk = e + 8
	*(*int32)(unsafe.Add(a, uint32(c8+16))) = mk
	L = mk
	T = f
	U = c7
	V = c8
	W = J
	goto f
b0:
	bb = 0
	wW = *(*int32)(unsafe.Add(a, uint32(o)))
	l7 = wW << 1
	wX = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if wX <= l7 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bb
		goto a
	}
	wY = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	l8 = wY + l7<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if b8 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bb
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	if b9 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bb
		goto a
	}
	if uint32(b9) < uint32(b8) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bb
		goto a
	}
	if uint32(b9) <= uint32(b8) {
		mb = b
		goto b1
	}
	fi = b8
	bB = b
b2:
	if uint32(H) <= uint32(bB) {
		g = e
		h = f
		i = d
		j = c
		k = bB
		l = bb
		goto a
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if wZ != w0 {
		g = e
		h = f
		i = d
		j = c
		k = bB
		l = bb
		goto a
	}
	l9 = 1
	ma = fi + l9
	if ma != b9 {
		fi = ma
		bB = bB + l9
		goto b2
	}
	mb = b + (b9 - b8)
b1:
	t = e + 8
	u = f
	v = d
	w = c
	x = mb
	y = bb
	goto b
b3:
	bz = 0
	wR = *(*int32)(unsafe.Add(a, uint32(o)))
	lT = wR << 1
	wS = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if wS <= lT {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bz
		goto a
	}
	wT = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	lU = wT + lT<<2
	b6 = *(*int32)(unsafe.Add(a, uint32(lU)))
	if b6 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bz
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(lU+4)))
	if b7 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bz
		goto a
	}
	if uint32(b7) < uint32(b6) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bz
		goto a
	}
	if uint32(b7) <= uint32(b6) {
		l6 = b
		goto ad
	}
	fh = b6
	bA = b
b4:
	if uint32(H) <= uint32(bA) {
		g = e
		h = f
		i = d
		j = c
		k = bA
		l = bz
		goto a
	}
	lV = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	lW = lV & 255
	if lV < 0 {
		lX = lW
		goto b5
	}
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[14]))))
	lX = wU
b5:
	lY = int32(*(*int8)(unsafe.Add(a, uint32(fh))))
	lZ = lY & 255
	if lY < 0 {
		l3 = lZ
		goto b6
	}
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(lZ)+uint32(_consts[14]))))
	l3 = wV
b6:
	if lX == l3 {
		goto b7
	}
	g = e
	h = f
	i = d
	j = c
	k = bA
	l = 0
	goto a
b8:
	ba = 0
	wG = *(*int32)(unsafe.Add(a, uint32(o)))
	lF = wG << 1
	wH = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if wH <= lF {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = ba
		goto a
	}
	wI = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	lG = wI + lF<<2
	c3 = *(*int32)(unsafe.Add(a, uint32(lG)))
	if c3 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = ba
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(lG+4)))
	if c4 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = ba
		goto a
	}
	if uint32(c4) < uint32(c3) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = ba
		goto a
	}
	if uint32(c4) <= uint32(c3) {
		lS = b
		goto b9
	}
	fg = c3
	by = b
ca:
	if uint32(H) <= uint32(by) {
		g = e
		h = f
		i = d
		j = c
		k = by
		l = ba
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if 1114111 < uint32(c5) {
		lH = 0
		goto cb
	}
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c5)>>6)&67108862)+uint32(_consts[7]))))
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(wJ<<8|c5&127<<1)+uint32(_consts[8]))))
	lH = wK
cb:
	lI = lH << 4
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[20])))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(lI)+uint32(_consts[21]))))
	if wL&64 == 0 {
		goto cc
	}
	wM = *(*int32)(unsafe.Add(a, uint32(lJ&65535<<2)+uint32(_consts[22])))
	lK = wM
cd:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if 1114111 < uint32(c6) {
		lL = 0
		goto ce
	}
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c6)>>6)&67108862)+uint32(_consts[7]))))
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(wN<<8|c6&127<<1)+uint32(_consts[8]))))
	lL = wO
ce:
	lM = lL << 4
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[20])))
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+uint32(_consts[21]))))
	if wP&64 == 0 {
		goto cf
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(lN&65535<<2)+uint32(_consts[22])))
	lO = wQ
cg:
	if lK != lO {
		g = e
		h = f
		i = d
		j = c
		k = by
		l = ba
		goto a
	}
	lP = 1
	lQ = by + lP
	lR = fg + lP
	if lR != c4 {
		fg = lR
		by = lQ
		goto ca
	}
	lS = lQ
b9:
	t = e + 8
	u = f
	v = d
	w = c
	x = lS
	y = ba
	goto b
ch:
	a9 = 0
	wD = *(*int32)(unsafe.Add(a, uint32(o)))
	ly = wD << 1
	wE = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if wE <= ly {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a9
		goto a
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	lz = wF + ly<<2
	b4 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if b4 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a9
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(lz+4)))
	if b5 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a9
		goto a
	}
	if uint32(b5) < uint32(b4) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a9
		goto a
	}
	if uint32(b5) <= uint32(b4) {
		lE = b
		goto ci
	}
	fd = b4
	bx = b
cj:
	if uint32(H) <= uint32(bx) {
		g = e
		h = f
		i = d
		j = c
		k = bx
		l = a9
		goto a
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if uint32(fe+-65) < 26 {
		goto ck
	}
	lA = fe
cl:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if uint32(ff+-65) < 26 {
		goto cm
	}
	lB = ff
cn:
	if lA != lB {
		g = e
		h = f
		i = d
		j = c
		k = bx
		l = a9
		goto a
	}
	lC = 1
	lD = fd + lC
	if lD != b5 {
		fd = lD
		bx = bx + lC
		goto cj
	}
	lE = b + (b5 - b4)
ci:
	t = e + 8
	u = f
	v = d
	w = c
	x = lE
	y = a9
	goto b
co:
	wy = *(*int32)(unsafe.Add(a, uint32(o)))
	lu = wy << 1
	wz = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if lu < wz {
		goto cp
	}
	wA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	t = o + wA<<2
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
cq:
	wq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	lk = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(lk) <= uint32(b-wq) {
		goto cr
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
ae:
	wp = *(*int32)(unsafe.Add(a, uint32(e9)))
	t = e9 + wp<<2
	u = lf
	v = lg
	w = lh
	x = li
	y = lj
	goto b
cs:
	v6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	kV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(b-v6) < uint32(kV) {
		lf = f
		lg = d
		lh = c
		e9 = o
		li = b
		lj = J
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - kV
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e0
	v7 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v7
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	v8 = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if v8 == 0 {
		bw = e1
		cZ = c
		goto af
	}
	if e0 < 0 {
		bw = e1
		cZ = c
		goto af
	}
	b3 = e0<<2 + 4
	v9 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(v9-e1) < uint32(b3) {
		goto ct
	}
	wa = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	k4 = wa
	k5 = c
cu:
	e5 = l0 + 112
	if b3 == 0 {
		goto cv
	}
	wf = *(*int32)(unsafe.Add(a, uint32(e5)))
	wg = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, k4+wf, wg, b3)
cv:
	wh = *(*int32)(unsafe.Add(a, uint32(e5)))
	k6 = wh + b3
	*(*int32)(unsafe.Add(a, uint32(e5))) = k6
	bw = k6
	cZ = k5
af:
	*(*int32)(unsafe.Add(a, uint32(cZ+20))) = b
	*(*int32)(unsafe.Add(a, uint32(cZ+16))) = o
	wi = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(wi-bw) {
		ld = bw
		goto cw
	}
	wj = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wk = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	e6 = wk + 36
	if e6 <= wj {
		e8 = 0
		goto cx
	}
	e7 = l0 + 104
	wl = *(*int32)(unsafe.Add(a, uint32(e7)))
	wm = base.I32_div_s(e6, int32(4))
	k7 = e6 + wm + 1024
	k8 = Fn2364(m, wl, k7)
	a = m.M
	if k8 != 0 {
		goto cy
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if k9 == 0 {
		goto cz
	}
	Fn2365(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
cz:
	la = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = la
	lb = la
	lc = -9
cA:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = lb
	e8 = lc
cx:
	if e8 < 0 {
		I = e8
		goto e
	}
	wn = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ld = wn
cw:
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = ld + 36
	wo = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	c0 = wo + bw
	*(*int32)(unsafe.Add(a, uint32(c0+32))) = d
	*(*int64)(unsafe.Add(a, uint32(c0+24))) = 55834574848
	le = e + 12
	*(*int32)(unsafe.Add(a, uint32(c0+16))) = le
	L = le
	T = f
	U = bw
	V = c0
	W = J
	goto f
ag:
	cX = kA
	eW = kB
	aV = kC
ah:
	switch eW {
	case 0:
		goto cB
	default:
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	eW = 0
	aV = aV + v3<<2
	goto ah
a3:
	f = X + 1
	if f&4095 != 0 {
		goto cC
	}
	pS = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = bL + 12
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if g2&16 == pS {
		goto cD
	}
	pT = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = pT & -17
	Fn4219(m, bL)
	a = m.M
cD:
	if g2&8 == 0 {
		goto ai
	}
	pU = Fn4282(m, bL)
	a = m.M
	if 0 <= pU {
		goto ai
	}
	dF = -1
aj:
	if dF != 0 {
		return -10
	}
cC:
	o = e + 4
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	switch J {
	case 0:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = J
		goto a
	case 1:
		goto cE
	case 2:
		goto cF
	case 3:
		goto cG
	case 4:
		goto cq
	case 5:
		goto cs
	case 6:
		goto cH
	case 7:
		goto cI
	case 8:
		goto cJ
	default:
		I = -1
		goto e
	case 11:
		goto b0
	case 12:
		goto co
	case 13:
		goto cK
	case 14, 15:
		goto cL
	case 16:
		goto cM
	case 17:
		goto cN
	case 18:
		goto bH
	case 19:
		goto bJ
	case 20:
		goto cO
	case 23:
		goto by
	case 24:
		goto cP
	case 26:
		goto cQ
	case 27:
		goto bU
	case 28:
		goto bP
	case 29:
		goto bw
	case 30:
		goto b3
	case 31:
		goto cR
	case 32:
		goto cS
	case 33:
		goto cT
	case 34:
		goto ch
	case 35:
		goto cU
	case 36:
		goto cV
	case 37:
		goto cW
	case 38:
		goto b8
	case 39:
		goto cX
	case 40:
		goto cY
	case 41:
		goto cZ
	}
ai:
	pV = *(*int32)(unsafe.Add(a, uint32(bL+8)))
	pW = Fn4829(m)
	a = m.M
	if pW == 0 {
		goto ak
	}
	pX = Fn4809(m)
	a = m.M
	if pV != pX {
		goto ak
	}
	pY = Fn6924(m, bL)
	a = m.M
	if !(0 <= pY) {
		dF = -1
		goto aj
	}
ak:
	dF = 0
	goto aj
cQ:
	ej = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ej <= H-b {
		goto c0
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cP:
	ts = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ts <= H-b {
		goto c1
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cI:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d9
	tg = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = tg
	th = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if th == 0 {
		ee = c
		goto al
	}
	if d9 < 0 {
		ee = c
		goto al
	}
	bP = d9<<2 + 4
	ti = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tj = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(ti-tj) < uint32(bP) {
		goto c2
	}
	tk = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	iE = c
	iF = tk
c3:
	ed = l0 + 112
	if bP == 0 {
		goto c4
	}
	tp = *(*int32)(unsafe.Add(a, uint32(ed)))
	tq = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, iF+tp, tq, bP)
c4:
	tr = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = tr + bP
	ee = iE
al:
	kA = e
	kB = 0
	b0 = f
	a8 = d
	aF = ee
	kC = o
	ax = b
	kD = J
	goto ag
cL:
	tf = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + tf<<2
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
cU:
	a5 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	}
	bN = e + 8
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(br+-65) < 26 {
		goto c5
	}
	r = br
c6:
	if uint32(br+-97) < 26 {
		goto c7
	}
	K = br
c8:
	if r == K {
		goto c9
	}
	ie = int32(1) << (uint(K) % 32)
	ig = int32(uint32(K) >> 5)
	if 255 < uint32(r) {
		goto da
	}
	ih = int32(1) << (uint(r) % 32)
	ii = int32(uint32(r) >> 5)
	if uint32(K) < 256 {
		goto db
	}
	ae = bN
	as = 1
t:
	bs = ae + 4
	sE = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch sE {
	case 0:
		dx = as
		goto C
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	case 8:
		goto dc
	case 9:
		goto dd
	case 16:
		goto de
	case 21:
		goto df
	case 22:
		goto dg
	}
cX:
	d8 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d8
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(cO) {
		h6 = 0
		goto dh
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cO)>>6)&67108862)+uint32(_consts[7]))))
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(sc<<8|cO&127<<1)+uint32(_consts[8]))))
	h6 = sd
dh:
	h7 = h6 << 4
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[20])))
	se = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+uint32(_consts[21]))))
	if se&64 == 0 {
		goto di
	}
	sf = *(*int32)(unsafe.Add(a, uint32(h8&65535<<2)+uint32(_consts[22])))
	ab = sf
dj:
	h9 = 1
	ia = h9 << (uint(ab) % 32)
	P = e + 8
	ar = h9
j:
	aR = P + 4
	sg = *(*int32)(unsafe.Add(a, uint32(P)))
	switch sg {
	case 0:
		goto dk
	default:
		id = 0
	case 8:
		goto dl
	case 9:
		goto dm
	case 10:
		goto dn
	case 16:
		goto do
	case 21:
		goto dp
	case 22:
		goto dq
	case 42:
		goto dr
	}
ds:
	aS = id
k:
	if aS == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d8
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + su<<2
	u = f
	v = d
	w = c
	x = b + 1
	y = d8
	goto b
cR:
	if uint32(b) < uint32(H) {
		goto dt
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cW:
	bM = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bM
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d6 == a4 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bM
		goto a
	}
	if uint32(a4+-65) < 26 {
		goto du
	}
	hX = a4
dv:
	if hX == d6 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bM
		goto a
	}
	if uint32(a4+-97) < 26 {
		goto dw
	}
	hY = a4
dx:
	if hY == d6 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = bM
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = bM
	goto b
cZ:
	d5 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d5
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(cN) {
		hT = 0
		goto dy
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cN)>>6)&67108862)+uint32(_consts[7]))))
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(rR<<8|cN&127<<1)+uint32(_consts[8]))))
	hT = rS
dy:
	hU = hT << 4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[20])))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+uint32(_consts[21]))))
	if rT&64 == 0 {
		goto dz
	}
	rU = *(*int32)(unsafe.Add(a, uint32(hV&65535<<2)+uint32(_consts[22])))
	hW = rU
dA:
	rV = *(*int32)(unsafe.Add(a, uint32(o)))
	if hW == rV {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d5
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d5
	goto b
cT:
	if uint32(b) < uint32(H) {
		goto dB
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cV:
	d2 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d2
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d3 == a3 {
		goto am
	}
	if uint32(a3+-65) < 26 {
		goto dC
	}
	hO = a3
dD:
	if hO == d3 {
		goto am
	}
	if uint32(a3+-97) < 26 {
		goto dE
	}
	hP = a3
dF:
	if hP != d3 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d2
		goto a
	}
am:
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d2
	goto b
cY:
	d1 = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d1
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(cM) {
		hK = 0
		goto dG
	}
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cM)>>6)&67108862)+uint32(_consts[7]))))
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(rK<<8|cM&127<<1)+uint32(_consts[8]))))
	hK = rL
dG:
	hL = hK << 4
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[20])))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[21]))))
	if rM&64 == 0 {
		goto dH
	}
	rN = *(*int32)(unsafe.Add(a, uint32(hM&65535<<2)+uint32(_consts[22])))
	hN = rN
dI:
	rO = *(*int32)(unsafe.Add(a, uint32(o)))
	if hN != rO {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d1
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d1
	goto b
cS:
	if uint32(b) < uint32(H) {
		goto dJ
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cK:
	dZ = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dZ
		goto a
	}
	hB = 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hC = 1
	hD = hC << (uint(ac) % 32)
	N = e + hB
	ap = hC
l:
	aN = N + 4
	rt = *(*int32)(unsafe.Add(a, uint32(N)))
	switch rt {
	case 0:
		goto dK
	default:
		hG = 0
	case 8:
		goto dL
	case 9:
		goto dM
	case 10:
		goto dN
	case 16:
		goto dO
	case 21:
		goto dP
	case 22:
		goto dQ
	case 42:
		goto dR
	}
dS:
	aO = hG
m:
	if aO == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dZ
		goto a
	}
	rH = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + rH<<2
	u = f
	v = d
	w = c
	x = b + 1
	y = dZ
	goto b
cG:
	if uint32(b) < uint32(H) {
		goto dT
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cF:
	dY = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dY
		goto a
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if rs == 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dY
		goto a
	}
	t = o
	u = f
	v = d
	w = c
	x = b + 1
	y = dY
	goto b
cJ:
	dX = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dX
		goto a
	}
	rp = *(*int32)(unsafe.Add(a, uint32(o)))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	rr = Fn7682(m, rp, rq)
	a = m.M
	if rr == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dX
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = dX
	goto b
cH:
	aM = 0
	qf = *(*int32)(unsafe.Add(a, uint32(o)))
	switch qf {
	case 0, 2:
		goto dU
	case 1:
		goto dV
	case 3:
		goto dW
	case 4:
		goto dX
	case 5:
		goto dY
	case 6:
		goto dZ
	case 7:
		goto d0
	case 8:
		goto d1
	case 9:
		goto d2
	case 10:
		goto d3
	case 11:
		goto d4
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aM
		goto a
	}
cE:
	qa = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if qa == 0 {
		aH = e
		aI = c
		az = b
		goto h
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if qb == 0 {
		goto an
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == qc {
		goto an
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
cO:
	dI = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dI
		goto a
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(o)))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p8 == p9 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dI
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = dI
	goto b
cM:
	dH = 0
	if uint32(H) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dH
		goto a
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(o)))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p6 != p7 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = dH
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = dH
	goto b
cN:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if aC&1 == 0 {
		goto d5
	}
	pZ = base.I32_div_s(aC, int32(2))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = pZ + 1
d5:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aC <= a2 {
		goto d6
	}
	if aC <= a2+1 {
		goto ao
	}
	cA = (aC + (a2 ^ -1)) & 3
	if cA == 0 {
		goto d7
	}
	dG = a2<<2 + 4
	g3 = cA
d8:
	p0 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(p0+dG))) = 0
	g4 = g3 + -1
	if g4 != 0 {
		dG = dG + 4
		g3 = g4
		goto d8
	}
d7:
	if uint32(aC-a2+-2) < 3 {
		goto ao
	}
	g5 = 2
	cB = cA << (uint(g5) % 32)
	bm = a2 << (uint(g5) % 32)
	g6 = a2 + cA - aC + 1
d9:
	cC = l0 + 100
	p1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	g7 = 4
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(p1+cB+bm+g7))) = cD
	p2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(p2+cB+bm+8))) = cD
	p3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(p3+cB+bm+12))) = cD
	p4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	g8 = 16
	*(*int32)(unsafe.Add(a, uint32(p4+cB+bm+g8))) = cD
	g9 = g6 + g7
	if g9 != 0 {
		bm = bm + g8
		g6 = g9
		goto d9
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = aC
d6:
	p5 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(p5+aC<<2))) = b
	t = e + 8
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
an:
	qd = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if qd == 0 {
		aH = e
		aI = c
		az = b
		goto h
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != qe {
		aH = e
		aI = c
		az = b
		goto h
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
g:
	t = e + 8
	u = f
	v = d
	w = c
	x = b
	y = aM
	goto b
dU:
	ro = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b != ro {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aM
		goto a
	}
	goto g
d4:
	hp = 0
	qY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qY) {
		bp = hp
		goto u
	}
	cK = 1
	hq = b + -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if 1114111 < uint32(ak) {
		hr = 0
		goto ea
	}
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ak)>>6)&67108862)+uint32(_consts[7]))))
	q0 = int32(*(*uint16)(unsafe.Add(a, uint32(qZ<<8|ak&127<<1)+uint32(_consts[8]))))
	hr = q0
ea:
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(hr<<4)+uint32(_consts[9]))))
	if q1&1 != 0 {
		bp = cK
		goto u
	}
	if 1114111 < uint32(ak) {
		goto eb
	}
	hs = 1
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ak)>>6)&67108862)+uint32(_consts[7]))))
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(q2<<8|ak&127<<(uint(hs)%32))+uint32(_consts[8]))))
	if 65525 < uint32((q3+-16)&65535) {
		ht = hs
		goto ec
	}
eb:
	ht = 0
ec:
	if ht != 0 {
		bp = cK
		goto u
	}
	if 1114111 < uint32(ak) {
		hu = 0
		goto ed
	}
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ak)>>6)&67108862)+uint32(_consts[7]))))
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(q4<<8|ak&127<<1)+uint32(_consts[8]))))
	hu = q5
ed:
	q6 = int32(*(*uint16)(unsafe.Add(a, uint32(hu<<4)+uint32(_consts[9]))))
	if int32(uint32(q6)>>2)&1 != 0 {
		bp = cK
		goto u
	}
	if 1114111 < uint32(ak) {
		hv = 0
		goto ee
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ak)>>6)&67108862)+uint32(_consts[7]))))
	q8 = int32(*(*uint16)(unsafe.Add(a, uint32(q7<<8|ak&127<<1)+uint32(_consts[8]))))
	hv = q8
ee:
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(hv<<4)+uint32(_consts[9]))))
	if int32(uint32(q9)>>11)&1 != 0 {
		bp = cK
		goto u
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	bp = base.B2i32(ra == 95)
u:
	rb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(rb) <= uint32(b) {
		bq = hp
		goto v
	}
	cL = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(al) {
		hw = 0
		goto ef
	}
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(al)>>6)&67108862)+uint32(_consts[7]))))
	rd = int32(*(*uint16)(unsafe.Add(a, uint32(rc<<8|al&127<<1)+uint32(_consts[8]))))
	hw = rd
ef:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(hw<<4)+uint32(_consts[9]))))
	if re&1 != 0 {
		bq = cL
		goto v
	}
	if 1114111 < uint32(al) {
		goto eg
	}
	hx = 1
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(al)>>6)&67108862)+uint32(_consts[7]))))
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(rf<<8|al&127<<(uint(hx)%32))+uint32(_consts[8]))))
	if 65525 < uint32((rg+-16)&65535) {
		hy = hx
		goto eh
	}
eg:
	hy = 0
eh:
	if hy != 0 {
		bq = cL
		goto v
	}
	if 1114111 < uint32(al) {
		hz = 0
		goto ei
	}
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(al)>>6)&67108862)+uint32(_consts[7]))))
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(rh<<8|al&127<<1)+uint32(_consts[8]))))
	hz = ri
ei:
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(hz<<4)+uint32(_consts[9]))))
	if int32(uint32(rj)>>2)&1 != 0 {
		bq = cL
		goto v
	}
	if 1114111 < uint32(al) {
		hA = 0
		goto ej
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(al)>>6)&67108862)+uint32(_consts[7]))))
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(rk<<8|al&127<<1)+uint32(_consts[8]))))
	hA = rl
ej:
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(hA<<4)+uint32(_consts[9]))))
	if int32(uint32(rm)>>11)&1 != 0 {
		bq = cL
		goto v
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bq = base.B2i32(rn == 95)
v:
	if bq == bp {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
d3:
	hd = 0
	qy = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qy) {
		bn = hd
		goto w
	}
	cI = 1
	he = b + -1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if 1114111 < uint32(ai) {
		hf = 0
		goto ek
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ai)>>6)&67108862)+uint32(_consts[7]))))
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(qz<<8|ai&127<<1)+uint32(_consts[8]))))
	hf = qA
ek:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(hf<<4)+uint32(_consts[9]))))
	if qB&1 != 0 {
		bn = cI
		goto w
	}
	if 1114111 < uint32(ai) {
		goto el
	}
	hg = 1
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ai)>>6)&67108862)+uint32(_consts[7]))))
	qD = int32(*(*uint16)(unsafe.Add(a, uint32(qC<<8|ai&127<<(uint(hg)%32))+uint32(_consts[8]))))
	if 65525 < uint32((qD+-16)&65535) {
		hh = hg
		goto em
	}
el:
	hh = 0
em:
	if hh != 0 {
		bn = cI
		goto w
	}
	if 1114111 < uint32(ai) {
		hi = 0
		goto en
	}
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ai)>>6)&67108862)+uint32(_consts[7]))))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(qE<<8|ai&127<<1)+uint32(_consts[8]))))
	hi = qF
en:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(hi<<4)+uint32(_consts[9]))))
	if int32(uint32(qG)>>2)&1 != 0 {
		bn = cI
		goto w
	}
	if 1114111 < uint32(ai) {
		hj = 0
		goto eo
	}
	qH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ai)>>6)&67108862)+uint32(_consts[7]))))
	qI = int32(*(*uint16)(unsafe.Add(a, uint32(qH<<8|ai&127<<1)+uint32(_consts[8]))))
	hj = qI
eo:
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(hj<<4)+uint32(_consts[9]))))
	if int32(uint32(qJ)>>11)&1 != 0 {
		bn = cI
		goto w
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	bn = base.B2i32(qK == 95)
w:
	qL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qL) <= uint32(b) {
		bo = hd
		goto x
	}
	cJ = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(aj) {
		hk = 0
		goto ep
	}
	qM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[7]))))
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(qM<<8|aj&127<<1)+uint32(_consts[8]))))
	hk = qN
ep:
	qO = int32(*(*uint16)(unsafe.Add(a, uint32(hk<<4)+uint32(_consts[9]))))
	if qO&1 != 0 {
		bo = cJ
		goto x
	}
	if 1114111 < uint32(aj) {
		goto eq
	}
	hl = 1
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[7]))))
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(qP<<8|aj&127<<(uint(hl)%32))+uint32(_consts[8]))))
	if 65525 < uint32((qQ+-16)&65535) {
		hm = hl
		goto er
	}
eq:
	hm = 0
er:
	if hm != 0 {
		bo = cJ
		goto x
	}
	if 1114111 < uint32(aj) {
		hn = 0
		goto es
	}
	qR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[7]))))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(qR<<8|aj&127<<1)+uint32(_consts[8]))))
	hn = qS
es:
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(hn<<4)+uint32(_consts[9]))))
	if int32(uint32(qT)>>2)&1 != 0 {
		bo = cJ
		goto x
	}
	if 1114111 < uint32(aj) {
		ho = 0
		goto et
	}
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[7]))))
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(qU<<8|aj&127<<1)+uint32(_consts[8]))))
	ho = qV
et:
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(ho<<4)+uint32(_consts[9]))))
	if int32(uint32(qW)>>11)&1 != 0 {
		bo = cJ
		goto x
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bo = base.B2i32(qX == 95)
x:
	if bo != bn {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
d2:
	hc = 0
	qw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qw) {
		dU = hc
		goto ap
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if base.B2i32(uint32(dT+-48) < 10)|base.B2i32(uint32(dT|32+-97) < 26) != 0 {
		dU = 1
		goto ap
	}
	dU = base.B2i32(dT == 95)
ap:
	qx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qx) <= uint32(b) {
		dW = hc
		goto aq
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(uint32(dV+-48) < 10)|base.B2i32(uint32(dV|32+-97) < 26) != 0 {
		dW = 1
		goto aq
	}
	dW = base.B2i32(dV == 95)
aq:
	if dW == dU {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
d1:
	hb = 0
	qu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qu) {
		dQ = hb
		goto ar
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if base.B2i32(uint32(dP+-48) < 10)|base.B2i32(uint32(dP|32+-97) < 26) != 0 {
		dQ = 1
		goto ar
	}
	dQ = base.B2i32(dP == 95)
ar:
	qv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qv) <= uint32(b) {
		dS = hb
		goto as
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(uint32(dR+-48) < 10)|base.B2i32(uint32(dR|32+-97) < 26) != 0 {
		dS = 1
		goto as
	}
	dS = base.B2i32(dR == 95)
as:
	if dS != dQ {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
dX:
	dM = 0
	qq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qq) {
		cG = dM
		goto I
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if 122 < uint32(dN) {
		cG = 0
		goto I
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[13]))))
	if qr&7 != 0 {
		cG = 1
		goto I
	}
	cG = base.B2i32(dN == 95)
I:
	qs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qs) <= uint32(b) {
		cH = dM
		goto J
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 122 < uint32(dO) {
		cH = dM
		goto J
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(dO<<2)+uint32(_consts[13]))))
	if qt&7 != 0 {
		cH = 1
		goto J
	}
	cH = base.B2i32(dO == 95)
J:
	if cH == cG {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
dW:
	dJ = 0
	qm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(qm) {
		cE = dJ
		goto K
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if 122 < uint32(dK) {
		cE = 0
		goto K
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(dK<<2)+uint32(_consts[13]))))
	if qn&7 != 0 {
		cE = 1
		goto K
	}
	cE = base.B2i32(dK == 95)
K:
	qo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qo) <= uint32(b) {
		cF = dJ
		goto L
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 122 < uint32(dL) {
		cF = dJ
		goto L
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(dL<<2)+uint32(_consts[13]))))
	if qp&7 != 0 {
		cF = 1
		goto L
	}
	cF = base.B2i32(dL == 95)
L:
	if cF != cE {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = 0
	goto a
d0:
	ql = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == ql {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
dZ:
	qj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == qj {
		goto g
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if qk == 10 {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
dY:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ha-b != 1 {
		goto eu
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if qi == 10 {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
dV:
	qg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == qg {
		goto g
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	if qh == 10 {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
eu:
	if b == ha {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = aM
	goto a
dT:
	t = o
	u = f
	v = d
	w = c
	x = b + 1
	y = J
	goto b
dK:
	hG = base.B2i32(ap == 0)
	goto dS
dN:
	rE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 65535 < uint32(ac) {
		goto at
	}
	hF = 8
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(ac)>>(uint(hB)%32))+hF))))
	rG = *(*int32)(unsafe.Add(a, uint32(N+int32(uint32(rF<<(uint(hF)%32)|ac&224)>>3)+264)))
	if rG&hD == 0 {
		goto at
	}
	aO = ap
	goto m
dP:
	N = aN
	ap = ap ^ 1
	goto l
dR:
	rA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(ac) < uint32(rA) {
		goto au
	}
	rB = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if uint32(rB) < uint32(ac) {
		goto au
	}
	aO = ap
	goto m
dQ:
	ry = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(ac) < uint32(ry) {
		goto av
	}
	rz = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if uint32(rz) < uint32(ac) {
		goto av
	}
	aO = ap
	goto m
dM:
	if 255 < uint32(ac) {
		goto aw
	}
	rx = *(*int32)(unsafe.Add(a, uint32(aN+int32(uint32(ac)>>5)<<2)))
	if rx&hD == 0 {
		goto aw
	}
	aO = ap
	goto m
dL:
	rv = *(*int32)(unsafe.Add(a, uint32(aN)))
	rw = Fn7682(m, rv, ac)
	a = m.M
	if rw == 0 {
		goto ev
	}
	aO = ap
	goto m
dO:
	ru = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ac == ru {
		aO = ap
		goto m
	}
	N = N + 8
	goto l
ev:
	N = N + 8
	goto l
aw:
	N = N + 36
	goto l
av:
	N = N + 12
	goto l
au:
	hE = Fn3027(m, ac)
	a = m.M
	rC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(hE) < uint32(rC) {
		goto ew
	}
	rD = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if !(uint32(rD) < uint32(hE)) {
		aO = ap
		goto m
	}
ew:
	N = N + 12
	goto l
at:
	N = N + rE<<5 + 264
	goto l
dJ:
	hH = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	hI = hH & 255
	d0 = 0
	if hH < d0 {
		hJ = hI
		goto ex
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[14]))))
	hJ = rI
ex:
	rJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if hJ != rJ {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d0
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d0
	goto b
dH:
	hN = hM + cM
	goto dI
dC:
	hO = a3 | 32
	goto dD
dE:
	hP = a3 & 95
	goto dF
dB:
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	hR = hQ & 255
	d4 = 0
	if hQ < d4 {
		hS = hR
		goto ey
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+uint32(_consts[14]))))
	hS = rP
ey:
	rQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if hS == rQ {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d4
		goto a
	}
	t = e + 8
	u = f
	v = d
	w = c
	x = b + 1
	y = d4
	goto b
dz:
	hW = hV + cN
	goto dA
du:
	hX = a4 | 32
	goto dv
dw:
	hY = a4 & 95
	goto dx
dt:
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h0 = hZ & 255
	d7 = 0
	if hZ < d7 {
		aa = h0
		goto ez
	}
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+uint32(_consts[14]))))
	aa = rW
ez:
	h1 = 1
	h2 = h1 << (uint(aa) % 32)
	O = e + 8
	aq = h1
n:
	aP = O + 4
	rX = *(*int32)(unsafe.Add(a, uint32(O)))
	switch rX {
	case 0:
		goto eA
	default:
		h5 = 0
	case 8:
		goto eB
	case 9:
		goto eC
	case 10:
		goto eD
	case 16:
		goto eE
	case 21:
		goto eF
	case 22:
		goto eG
	case 42:
		goto eH
	}
eI:
	aQ = h5
o:
	if aQ == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = d7
		goto a
	}
	sb = *(*int32)(unsafe.Add(a, uint32(o)))
	t = o + sb<<2
	u = f
	v = d
	w = c
	x = b + 1
	y = d7
	goto b
eA:
	h5 = base.B2i32(aq == 0)
	goto eI
eD:
	r8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 65535 < uint32(aa) {
		goto ax
	}
	h4 = 8
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(aa)>>8)+h4))))
	sa = *(*int32)(unsafe.Add(a, uint32(O+int32(uint32(r9<<(uint(h4)%32)|aa&224)>>3)+264)))
	if sa&h2 == 0 {
		goto ax
	}
	aQ = aq
	goto o
eF:
	O = aP
	aq = aq ^ 1
	goto n
eH:
	r4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aa) < uint32(r4) {
		goto ay
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if uint32(r5) < uint32(aa) {
		goto ay
	}
	aQ = aq
	goto o
eG:
	r2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aa) < uint32(r2) {
		goto az
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if uint32(r3) < uint32(aa) {
		goto az
	}
	aQ = aq
	goto o
eC:
	if 255 < uint32(aa) {
		goto aA
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(aP+int32(uint32(aa)>>5)<<2)))
	if r1&h2 == 0 {
		goto aA
	}
	aQ = aq
	goto o
eB:
	rZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	r0 = Fn7682(m, rZ, aa)
	a = m.M
	if r0 == 0 {
		goto eJ
	}
	aQ = aq
	goto o
eE:
	rY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aa == rY {
		aQ = aq
		goto o
	}
	O = O + 8
	goto n
eJ:
	O = O + 8
	goto n
aA:
	O = O + 36
	goto n
az:
	O = O + 12
	goto n
ay:
	h3 = Fn3027(m, aa)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(h3) < uint32(r6) {
		goto eK
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if !(uint32(r7) < uint32(h3)) {
		aQ = aq
		goto o
	}
eK:
	O = O + 12
	goto n
ax:
	O = O + r8<<5 + 264
	goto n
di:
	ab = h8 + cO
	goto dj
dk:
	id = base.B2i32(ar == 0)
	goto ds
dn:
	sr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 65535 < uint32(ab) {
		goto aB
	}
	ic = 8
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(ab)>>8)+ic))))
	st = *(*int32)(unsafe.Add(a, uint32(P+int32(uint32(ss<<(uint(ic)%32)|ab&224)>>3)+264)))
	if st&ia == 0 {
		goto aB
	}
	aS = ar
	goto k
dp:
	P = aR
	ar = ar ^ 1
	goto j
dr:
	sn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ab) < uint32(sn) {
		goto aC
	}
	so = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if uint32(so) < uint32(ab) {
		goto aC
	}
	aS = ar
	goto k
dq:
	sl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ab) < uint32(sl) {
		goto aD
	}
	sm = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if uint32(sm) < uint32(ab) {
		goto aD
	}
	aS = ar
	goto k
dm:
	if 255 < uint32(ab) {
		goto aE
	}
	sk = *(*int32)(unsafe.Add(a, uint32(aR+int32(uint32(ab)>>5)<<2)))
	if sk&ia == 0 {
		goto aE
	}
	aS = ar
	goto k
dl:
	si = *(*int32)(unsafe.Add(a, uint32(aR)))
	sj = Fn7682(m, si, ab)
	a = m.M
	if sj == 0 {
		goto eL
	}
	aS = ar
	goto k
do:
	sh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ab == sh {
		aS = ar
		goto k
	}
	P = P + 8
	goto j
eL:
	P = P + 8
	goto j
aE:
	P = P + 36
	goto j
aD:
	P = P + 12
	goto j
aC:
	ib = Fn3027(m, ab)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ib) < uint32(sp) {
		goto eM
	}
	sq = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if !(uint32(sq) < uint32(ib)) {
		aS = ar
		goto k
	}
eM:
	P = P + 12
	goto j
aB:
	P = P + sr<<5 + 264
	goto j
c9:
	ir = 1
	is = ir << (uint(r) % 32)
	Q = bN
	au = ir
p:
	aT = Q + 4
	s1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch s1 {
	case 0:
		goto eN
	default:
		iv = 0
	case 8:
		goto eO
	case 9:
		goto eP
	case 10:
		goto eQ
	case 16:
		goto eR
	case 21:
		goto eS
	case 22:
		goto eT
	case 42:
		goto eU
	}
eV:
	aU = iv
q:
	E = aU
	goto c
c5:
	r = br | 32
	goto c6
c7:
	K = br & 95
	goto c8
da:
	if uint32(K) < 256 {
		goto eW
	}
	ag = bN
	aD = 1
y:
	bO = ag + 4
	sU = *(*int32)(unsafe.Add(a, uint32(ag)))
	switch sU {
	case 0:
		dx = aD
		goto C
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	case 8:
		goto eX
	case 9:
		goto eY
	case 16:
		goto eZ
	case 21:
		goto e0
	case 22:
		goto e1
	}
db:
	ad = bN
	am = 1
z:
	a6 = ad + 4
	sv = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch sv {
	case 0:
		dx = am
		goto C
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	case 8:
		goto e2
	case 9:
		goto e3
	case 16:
	case 21:
		goto e4
	case 22:
		goto e5
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a6)))
	if r == ik {
		E = am
		goto c
	}
	if K == ik {
		E = am
		goto c
	}
	ad = ad + 8
	goto z
e2:
	sA = *(*int32)(unsafe.Add(a, uint32(a6)))
	sB = Fn7682(m, sA, r)
	a = m.M
	if sB != 0 {
		E = am
		goto c
	}
	sC = *(*int32)(unsafe.Add(a, uint32(a6)))
	sD = Fn7682(m, sC, K)
	a = m.M
	if sD != 0 {
		E = am
		goto c
	}
	ad = ad + 8
	goto z
e3:
	sy = *(*int32)(unsafe.Add(a, uint32(a6+ii<<2)))
	if sy&ih != 0 {
		E = am
		goto c
	}
	sz = *(*int32)(unsafe.Add(a, uint32(a6+ig<<2)))
	if sz&ie != 0 {
		E = am
		goto c
	}
	ad = ad + 36
	goto z
e5:
	ij = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(r) < uint32(ij) {
		goto e6
	}
	sw = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if uint32(r) <= uint32(sw) {
		E = am
		goto c
	}
e6:
	if uint32(K) < uint32(ij) {
		goto e7
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if uint32(K) <= uint32(sx) {
		E = am
		goto c
	}
e7:
	ad = ad + 12
	goto z
e4:
	ad = a6
	am = am ^ 1
	goto z
de:
	im = *(*int32)(unsafe.Add(a, uint32(bs)))
	if r == im {
		E = as
		goto c
	}
	if K == im {
		E = as
		goto c
	}
	ae = ae + 8
	goto t
dc:
	sI = *(*int32)(unsafe.Add(a, uint32(bs)))
	sJ = Fn7682(m, sI, r)
	a = m.M
	if sJ != 0 {
		E = as
		goto c
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bs)))
	sL = Fn7682(m, sK, K)
	a = m.M
	if sL != 0 {
		E = as
		goto c
	}
	ae = ae + 8
	goto t
dd:
	sH = *(*int32)(unsafe.Add(a, uint32(bs+ii<<2)))
	if sH&ih != 0 {
		E = as
		goto c
	}
	ae = ae + 36
	goto t
dg:
	il = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(r) < uint32(il) {
		goto e8
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if uint32(r) <= uint32(sF) {
		E = as
		goto c
	}
e8:
	if uint32(K) < uint32(il) {
		goto e9
	}
	sG = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if uint32(K) <= uint32(sG) {
		E = as
		goto c
	}
e9:
	ae = ae + 12
	goto t
df:
	ae = bs
	as = as ^ 1
	goto t
eW:
	af = bN
	at = 1
A:
	bt = af + 4
	sM = *(*int32)(unsafe.Add(a, uint32(af)))
	switch sM {
	case 0:
		dx = at
		goto C
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = a5
		goto a
	case 8:
		goto fa
	case 9:
		goto fb
	case 16:
	case 21:
		goto fc
	case 22:
		goto fd
	}
	io = *(*int32)(unsafe.Add(a, uint32(bt)))
	if r == io {
		E = at
		goto c
	}
	if K == io {
		E = at
		goto c
	}
	af = af + 8
	goto A
fa:
	sQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	sR = Fn7682(m, sQ, r)
	a = m.M
	if sR != 0 {
		E = at
		goto c
	}
	sS = *(*int32)(unsafe.Add(a, uint32(bt)))
	sT = Fn7682(m, sS, K)
	a = m.M
	if sT != 0 {
		E = at
		goto c
	}
	af = af + 8
	goto A
fb:
	sP = *(*int32)(unsafe.Add(a, uint32(bt+ig<<2)))
	if sP&ie != 0 {
		E = at
		goto c
	}
	af = af + 36
	goto A
fd:
	in = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(r) < uint32(in) {
		goto fe
	}
	sN = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if uint32(r) <= uint32(sN) {
		E = at
		goto c
	}
fe:
	if uint32(K) < uint32(in) {
		goto ff
	}
	sO = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if uint32(K) <= uint32(sO) {
		E = at
		goto c
	}
ff:
	af = af + 12
	goto A
fc:
	af = bt
	at = at ^ 1
	goto A
e0:
	ag = bO
	aD = aD ^ 1
	goto y
e1:
	iq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(r) < uint32(iq) {
		goto fg
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if uint32(r) <= uint32(sZ) {
		E = aD
		goto c
	}
fg:
	if uint32(K) < uint32(iq) {
		goto fh
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if uint32(K) <= uint32(s0) {
		E = aD
		goto c
	}
fh:
	ag = ag + 12
	goto y
eY:
	ag = ag + 36
	goto y
eX:
	sV = *(*int32)(unsafe.Add(a, uint32(bO)))
	sW = Fn7682(m, sV, r)
	a = m.M
	if sW != 0 {
		E = aD
		goto c
	}
	sX = *(*int32)(unsafe.Add(a, uint32(bO)))
	sY = Fn7682(m, sX, K)
	a = m.M
	if sY != 0 {
		E = aD
		goto c
	}
	ag = ag + 8
	goto y
eZ:
	ip = *(*int32)(unsafe.Add(a, uint32(bO)))
	if r == ip {
		E = aD
		goto c
	}
	if K == ip {
		E = aD
		goto c
	}
	ag = ag + 8
	goto y
eN:
	iv = base.B2i32(au == 0)
	goto eV
eQ:
	tc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 65535 < uint32(r) {
		goto aF
	}
	iu = 8
	td = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(r)>>8)+iu))))
	te = *(*int32)(unsafe.Add(a, uint32(Q+int32(uint32(td<<(uint(iu)%32)|r&224)>>3)+264)))
	if te&is == 0 {
		goto aF
	}
	aU = au
	goto q
eS:
	Q = aT
	au = au ^ 1
	goto p
eU:
	s8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(r) < uint32(s8) {
		goto aG
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if uint32(s9) < uint32(r) {
		goto aG
	}
	aU = au
	goto q
eT:
	s6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(r) < uint32(s6) {
		goto aH
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if uint32(s7) < uint32(r) {
		goto aH
	}
	aU = au
	goto q
eP:
	if 255 < uint32(r) {
		goto aI
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(aT+int32(uint32(r)>>5)<<2)))
	if s5&is == 0 {
		goto aI
	}
	aU = au
	goto q
eO:
	s3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	s4 = Fn7682(m, s3, r)
	a = m.M
	if s4 == 0 {
		goto fi
	}
	aU = au
	goto q
eR:
	s2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if r == s2 {
		aU = au
		goto q
	}
	Q = Q + 8
	goto p
fi:
	Q = Q + 8
	goto p
aI:
	Q = Q + 36
	goto p
aH:
	Q = Q + 12
	goto p
aG:
	it = Fn3027(m, r)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(it) < uint32(ta) {
		goto fj
	}
	tb = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if !(uint32(tb) < uint32(it)) {
		aU = au
		goto q
	}
fj:
	Q = Q + 12
	goto p
aF:
	Q = Q + tc<<5 + 264
	goto p
c2:
	tl = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tm = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ea = tm + bP
	if ea <= tl {
		ec = 0
		goto fk
	}
	eb = l0 + 104
	tn = *(*int32)(unsafe.Add(a, uint32(eb)))
	to = base.I32_div_s(ea, int32(4))
	iw = ea + to + 1024
	ix = Fn2364(m, tn, iw)
	a = m.M
	if ix != 0 {
		goto fl
	}
	iy = *(*int32)(unsafe.Add(a, uint32(eb)))
	if iy == 0 {
		goto fm
	}
	Fn2365(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fm:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iz
	iA = iz
	iB = -9
fn:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iA
	ec = iB
fk:
	if ec < 0 {
		I = ec
		goto e
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto fo
	}
	iD = iC + d
fp:
	iE = iD
	iF = iC
	goto c3
fl:
	*(*int32)(unsafe.Add(a, uint32(eb))) = ix
	iA = iw
	iB = 0
	goto fn
fo:
	iD = c
	goto fp
c1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	cP = 0
	tt = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bQ = Fn7685(m, l0, e+16, tt)
	a = m.M
	if bQ < cP {
		I = bQ
		goto e
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	av = iG + d
	*(*int32)(unsafe.Add(a, uint32(av))) = bQ
	tu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bQ < tu {
		g = e
		h = f
		i = d
		j = av
		k = b
		l = cP
		goto a
	}
	bR = b + bQ
	tv = *(*int32)(unsafe.Add(a, uint32(o)))
	tw = *(*int32)(unsafe.Add(a, uint32(o+tv<<2)))
	if tw != 1 {
		goto M
	}
	tx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bR != tx {
		goto M
	}
	ty = *(*int32)(unsafe.Add(a, uint32(av+24)))
	if ty == 0 {
		goto aJ
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if tz == 0 {
		goto aJ
	}
	tA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bR == tA {
		goto M
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bR
	g = e
	h = f
	i = d
	j = av
	k = b
	l = 1
	goto a
M:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = ef
	tB = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(av+12))) = tB
	tC = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if tC == 0 {
		a7 = av
		goto aK
	}
	if ef < 0 {
		a7 = av
		goto aK
	}
	bS = ef<<2 + 4
	tD = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	cQ = l0 + 112
	tE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if uint32(bS) <= uint32(tD-tE) {
		iP = av
		iQ = iG
		goto fq
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eg = tG + bS
	if eg <= tF {
		ei = 0
		goto fr
	}
	eh = l0 + 104
	tH = *(*int32)(unsafe.Add(a, uint32(eh)))
	tI = base.I32_div_s(eg, int32(4))
	iH = eg + tI + 1024
	iI = Fn2364(m, tH, iH)
	a = m.M
	if iI != 0 {
		goto fs
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if iJ == 0 {
		goto ft
	}
	Fn2365(m, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ft:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iK
	iL = iK
	iM = -9
fu:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iL
	ei = iM
fr:
	if ei < 0 {
		I = ei
		goto e
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto fv
	}
	iO = iN + d
fw:
	iP = iO
	iQ = iN
fq:
	if bS == 0 {
		goto fx
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	tK = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, iQ+tJ, tK, bS)
fx:
	tL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = tL + bS
	a7 = iP
aK:
	tM = *(*int32)(unsafe.Add(a, uint32(o)))
	iR = o + tM<<2
	tN = *(*int32)(unsafe.Add(a, uint32(iR)))
	if tN == 16 {
		goto fy
	}
	tO = *(*int32)(unsafe.Add(a, uint32(a7)))
	dv = e
	gL = bR
	cx = f
	bj = d
	aL = a7
	bk = o
	po = tO
	dw = b
	pp = cP
	goto W
fs:
	*(*int32)(unsafe.Add(a, uint32(eh))) = iI
	iL = iH
	iM = 0
	goto fu
fv:
	iO = av
	goto fw
fy:
	iS = 4
	tP = *(*int32)(unsafe.Add(a, uint32(iR+iS)))
	*(*int32)(unsafe.Add(a, uint32(a7+iS))) = tP
	tQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	dt = e
	o6 = bR
	cv = f
	bh = d
	ao = a7
	bi = o
	gE = tQ
	du = b
	o7 = cP
	goto X
c0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if ej != 0 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	an = c
	aE = b
	cR = J
fA:
	tT = *(*int32)(unsafe.Add(a, uint32(o)))
	tU = *(*int32)(unsafe.Add(a, uint32(o+tT<<2)))
	if tU != 1 {
		goto aL
	}
	tV = *(*int32)(unsafe.Add(a, uint32(an+24)))
	if tV == 0 {
		aH = e
		aI = an
		az = aE
		goto h
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if tW == 0 {
		goto fB
	}
	tX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE != tX {
		goto aL
	}
fB:
	tY = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if tY == 0 {
		aH = e
		aI = an
		az = aE
		goto h
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aE != tZ {
		aH = e
		aI = an
		az = aE
		goto h
	}
aL:
	em = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = em
	t0 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(an+12))) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if t1 == 0 {
		dn = e
		cs = f
		bg = d
		aJ = an
		aK = o
		bJ = aE
		do = cR
		goto D
	}
	if em < 0 {
		dn = e
		cs = f
		bg = d
		aJ = an
		aK = o
		bJ = aE
		do = cR
		goto D
	}
	bU = em<<2 + 4
	t2 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	t3 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(t2-t3) < uint32(bU) {
		goto fC
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	i1 = an
	i2 = t4
fD:
	eq = l0 + 112
	if bU == 0 {
		goto fE
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(eq)))
	ua = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, i2+t9, ua, bU)
fE:
	ub = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = ub + bU
	dn = e
	cs = f
	bg = d
	aJ = i1
	aK = o
	bJ = aE
	do = cR
	goto D
fz:
	ek = 0
	bT = Fn7685(m, l0, e+16, ej)
	a = m.M
	if bT < ek {
		I = bT
		goto e
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	el = tR + d
	tS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bT < tS {
		g = e
		h = f
		i = d
		j = el
		k = b
		l = ek
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = bT
	an = el
	aE = b + bT
	cR = ek
	goto fA
fC:
	t5 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	t6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	en = t6 + bU
	if en <= t5 {
		ep = 0
		goto fF
	}
	eo = l0 + 104
	t7 = *(*int32)(unsafe.Add(a, uint32(eo)))
	t8 = base.I32_div_s(en, int32(4))
	iT = en + t8 + 1024
	iU = Fn2364(m, t7, iT)
	a = m.M
	if iU != 0 {
		goto fG
	}
	iV = *(*int32)(unsafe.Add(a, uint32(eo)))
	if iV == 0 {
		goto fH
	}
	Fn2365(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fH:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iW
	iX = iW
	iY = -9
fI:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iX
	ep = iY
fF:
	if ep < 0 {
		I = ep
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto fJ
	}
	i0 = iZ + d
fK:
	i1 = i0
	i2 = iZ
	goto fD
fG:
	*(*int32)(unsafe.Add(a, uint32(eo))) = iU
	iX = iT
	iY = 0
	goto fI
fJ:
	i0 = an
	goto fK
U:
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = X
	kz = ky
	goto bl
fL:
	ky = A
	goto U
d:
	kw = C + -36
	*(*int32)(unsafe.Add(a, uint32(p))) = kw
	vG = *(*int32)(unsafe.Add(a, uint32(n+28)))
	kx = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if kx != -1 {
		s = B
		q = kw
		S = kx
		i5 = vG
		z = D
		G = A
		goto a4
	}
	goto fL
fM:
	vD = *(*int32)(unsafe.Add(a, uint32(n+4)))
	vE = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vE + -1
	vF = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = vF
	B = s
	C = q
	D = z
	A = 0
	goto d
fN:
	vC = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = vC
	B = s
	C = q
	D = z
	A = 0
	goto d
fO:
	vz = *(*int32)(unsafe.Add(a, uint32(n+4)))
	vA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vA + -1
	vB = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = vB
	B = s
	C = q
	D = z
	A = 0
	goto d
fP:
	vx = *(*int32)(unsafe.Add(a, uint32(kn)))
	vy = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = vg
	B = s
	C = eQ
	D = z
	A = 0
	goto d
fQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eR
	ku = n + 4
	vu = *(*int32)(unsafe.Add(a, uint32(ku)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu+12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = vv
	eU = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = eU + 20
	cW = *(*int32)(unsafe.Add(a, uint32(kv)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+16)))
	if eV == 0 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(eV+20))) = cW
fS:
	if cW == 0 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cW+16))) = eV
fT:
	vw = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = vw
	*(*int32)(unsafe.Add(a, uint32(bl))) = eU
	B = s
	C = q
	D = eR
	A = 0
	goto d
fU:
	kt = *(*int32)(unsafe.Add(a, uint32(n+16)))
	vs = *(*int32)(unsafe.Add(a, uint32(kt)))
	vt = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = kt + vs<<2
	u = X
	v = S
	w = n
	x = vt
	y = G
	goto b
bg:
	if G != 0 {
		goto fV
	}
	B = s
	C = q
	D = z
	A = 0
	goto d
bk:
	if G != 0 {
		goto fU
	}
	vp = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = vp
	B = s
	C = q
	D = z
	A = 0
	goto d
bb:
	kq = n + 4
	vm = *(*int32)(unsafe.Add(a, uint32(kq)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm+12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = vn
	eS = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = eS + 20
	cV = *(*int32)(unsafe.Add(a, uint32(kr)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+16)))
	if eT == 0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(eT+20))) = cV
fX:
	if cV == 0 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(cV+16))) = eT
fY:
	vo = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = vo
	*(*int32)(unsafe.Add(a, uint32(bl))) = eS
	B = s
	C = q
	D = z
	A = G
	goto d
bi:
	eR = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if G == 0 {
		goto fQ
	}
	vk = *(*int32)(unsafe.Add(a, uint32(n)))
	kp = vk + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = kp
	vl = *(*int32)(unsafe.Add(a, uint32(n+16)))
	fo = kp
	fp = X
	fq = S
	db = n
	cb = vl
	mp = eR
	fr = G
	goto ab
a8:
	if G == 0 {
		goto fO
	}
	B = s
	C = q
	D = z
	A = 1
	goto d
a5:
	if G == 0 {
		goto fM
	}
	B = s
	C = q
	D = z
	A = 1
	goto d
ba:
	vg = *(*int32)(unsafe.Add(a, uint32(n+20)))
	kn = n + 4
	vh = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = -4
	vi = *(*int32)(unsafe.Add(a, uint32(aw+q+ko)))
	*(*int32)(unsafe.Add(a, uint32(vh+8))) = vi
	vj = *(*int32)(unsafe.Add(a, uint32(p)))
	eQ = vj + ko
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if G == 0 {
		goto fP
	}
	B = s
	C = eQ
	D = z
	A = 1
	goto d
a7:
	vf = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = vf
	if G == 0 {
		goto fN
	}
	B = s
	C = q
	D = z
	A = 1
	goto d
fZ:
	vb = *(*int32)(unsafe.Add(a, uint32(n+20)))
	vc = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if kj == 0 {
		goto aM
	}
	kl = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if kl < 0 {
		goto aM
	}
	km = kl << 2
	eP = km + 4
	if eP == 0 {
		goto f0
	}
	vd = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, vd, aw+q-km+-4, eP)
f0:
	ve = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ve - eP
aM:
	z7 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z7
	lf = X
	lg = S
	lh = n
	e9 = vc
	li = vb
	lj = G
	goto ae
B:
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	B = s
	C = bv
	D = z
	A = bZ
	goto d
bh:
	kj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto fZ
	}
	if kj != 0 {
		goto f1
	}
	B = s
	C = q
	D = z
	A = 0
	goto d
bj:
	kd = n + 8
	bY = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = *(*int32)(unsafe.Add(a, uint32(n+20)))
	kf = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if G == 0 {
		goto f2
	}
	if bY < 0 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = q - bY<<2 + -4
f3:
	u6 = *(*int32)(unsafe.Add(a, uint32(n)))
	kg = u6 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = kg
	mx = ke
	my = kg
	dd = X
	aY = n
	bD = kf
	bE = S
	de = G
	goto Z
a9:
	jG = *(*int32)(unsafe.Add(a, uint32(Z)))
	jH = n + 4
	uC = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = uC
	if G == 0 {
		goto f4
	}
	eA = 1
	if jG == 0 {
		B = s
		C = q
		D = z
		A = eA
		goto d
	}
	jI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jI < 0 {
		B = s
		C = q
		D = z
		A = eA
		goto d
	}
	B = s
	C = q - jI<<2 + -4
	D = z
	A = eA
	goto d
a6:
	cT = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ew = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ex = n + 4
	us = *(*int32)(unsafe.Add(a, uint32(ex)))
	jx = -4
	ut = *(*int32)(unsafe.Add(a, uint32(aw+q+jx)))
	*(*int32)(unsafe.Add(a, uint32(us+8))) = ut
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	cU = jy + jx
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if G == 0 {
		goto f5
	}
	jz = 1
	jA = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jA < 0 {
		B = ew
		C = cU
		D = cT
		A = jz
		goto d
	}
	B = ew
	C = jy - jA<<2 + -8
	D = cT
	A = jz
	goto d
be:
	jp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto f6
	}
	eu = 1
	if jp == 0 {
		B = s
		C = q
		D = z
		A = eu
		goto d
	}
	jq = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jq < 0 {
		B = s
		C = q
		D = z
		A = eu
		goto d
	}
	bv = q - jq<<2 + -4
	bZ = eu
	goto B
bd:
	ji = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto f7
	}
	et = 1
	if ji == 0 {
		B = s
		C = q
		D = z
		A = et
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jj < 0 {
		B = s
		C = q
		D = z
		A = et
		goto d
	}
	bv = q - jj<<2 + -4
	bZ = et
	goto B
bc:
	jb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto f8
	}
	es = 1
	if jb == 0 {
		B = s
		C = q
		D = z
		A = es
		goto d
	}
	jc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jc < 0 {
		B = s
		C = q
		D = z
		A = es
		goto d
	}
	bv = q - jc<<2 + -4
	bZ = es
	goto B
bf:
	i6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if G == 0 {
		goto f9
	}
	er = 1
	if i6 == 0 {
		B = s
		C = q
		D = z
		A = er
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if i7 < 0 {
		B = s
		C = q
		D = z
		A = er
		goto d
	}
	bv = q - i7<<2 + -4
	bZ = er
	goto B
f9:
	ue = *(*int32)(unsafe.Add(a, uint32(n+20)))
	uf = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if i6 == 0 {
		goto N
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if i8 < 0 {
		goto N
	}
	i9 = i8 << 2
	ja = i9 + 4
	if ja == 0 {
		goto N
	}
	ug = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, ug, aw+q-i9+-4, ja)
N:
	z2 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z2
	kA = s
	kB = 1
	b0 = X
	a8 = S
	aF = n
	kC = uf
	ax = ue
	kD = G
	goto ag
f8:
	uh = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ui = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if jb == 0 {
		goto O
	}
	jd = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jd < 0 {
		goto O
	}
	je = jd << 2
	jf = je + 4
	if jf == 0 {
		goto O
	}
	uj = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, uj, aw+q-je+-4, jf)
O:
	z3 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z3
	uk = *(*int32)(unsafe.Add(a, uint32(n)))
	jg = -1
	jh = uk + jg
	*(*int32)(unsafe.Add(a, uint32(n))) = jh
	dt = s
	o6 = uh + jg
	cv = X
	bh = S
	ao = n
	bi = ui
	gE = jh
	du = z
	o7 = G
	goto X
f7:
	ul = *(*int32)(unsafe.Add(a, uint32(n+20)))
	um = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ji == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jk < 0 {
		goto P
	}
	jl = jk << 2
	jm = jl + 4
	if jm == 0 {
		goto P
	}
	un = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, un, aw+q-jl+-4, jm)
P:
	z4 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z4
	uo = *(*int32)(unsafe.Add(a, uint32(n)))
	jn = -1
	jo = uo + jn
	*(*int32)(unsafe.Add(a, uint32(n))) = jo
	dv = s
	gL = ul + jn
	cx = X
	bj = S
	aL = n
	bk = um
	po = jo
	dw = z
	pp = G
	goto W
f6:
	jr = *(*int32)(unsafe.Add(a, uint32(n+20)))
	js = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if jp == 0 {
		goto Q
	}
	jt = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jt < 0 {
		goto Q
	}
	ju = jt << 2
	jv = ju + 4
	if jv == 0 {
		goto Q
	}
	up = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, up, aw+q-ju+-4, jv)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jr
	z5 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z5
	ev = Fn7685(m, l0, js+12, 1)
	a = m.M
	if ev < 0 {
		I = ev
		goto e
	}
	uq = *(*int32)(unsafe.Add(a, uint32(F)))
	cS = uq + S
	if ev == 0 {
		dp = s
		dq = X
		dr = S
		cu = cS
		ds = z
		goto Y
	}
	ur = *(*int32)(unsafe.Add(a, uint32(cS)))
	jw = 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ur + jw
	dn = s
	cs = X
	bg = S
	aJ = cS
	aK = js
	bJ = jr + jw
	do = G
	goto D
f5:
	jB = n + 8
	ey = *(*int32)(unsafe.Add(a, uint32(jB)))
	if ey < 0 {
		jE = cU
		jF = ey
		goto ga
	}
	jC = ey << 2
	ez = jC + 4
	if ez == 0 {
		goto gb
	}
	uu = *(*int32)(unsafe.Add(a, uint32(aA)))
	uv = *(*int32)(unsafe.Add(a, uint32(F)))
	base.MemoryCopy(m, uu, uv+cU-jC+-4, ez)
gb:
	uw = *(*int32)(unsafe.Add(a, uint32(p)))
	jD = uw - ez
	*(*int32)(unsafe.Add(a, uint32(p))) = jD
	ux = *(*int32)(unsafe.Add(a, uint32(jB)))
	jE = jD
	jF = ux
ga:
	*(*int32)(unsafe.Add(a, uint32(aB))) = jF
	uy = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = uy
	uz = *(*int32)(unsafe.Add(a, uint32(ex)))
	uA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cT
	uB = *(*int32)(unsafe.Add(a, uint32(ex)))
	cl = ew
	be = jE
	gm = X
	cm = S
	bH = n
	gn = uB
	gp = cT
	gq = G
	goto G
f4:
	eB = *(*int32)(unsafe.Add(a, uint32(n+20)))
	uD = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if jG == 0 {
		bu = q
		goto aN
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if jJ < 0 {
		bu = q
		goto aN
	}
	jK = jJ << 2
	eC = jK + 4
	if eC == 0 {
		goto gc
	}
	uE = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, uE, aw+q-jK+-4, eC)
gc:
	uF = *(*int32)(unsafe.Add(a, uint32(p)))
	jL = uF - eC
	*(*int32)(unsafe.Add(a, uint32(p))) = jL
	bu = jL
aN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eB
	jM = 8
	z6 = *(*int64)(unsafe.Add(a, uint32(n+jM)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = z6
	eD = 0
	jN = *(*int32)(unsafe.Add(a, uint32(n)))
	eE = *(*int32)(unsafe.Add(a, uint32(jH)))
	uG = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	jO = *(*int32)(unsafe.Add(a, uint32(uG+jM)))
	if jN < jO {
		goto gd
	}
	if jO != 2147483647 {
		B = s
		C = bu
		D = z
		A = eD
		goto d
	}
gd:
	uH = *(*int32)(unsafe.Add(a, uint32(eE+8)))
	if eB == uH {
		B = s
		C = bu
		D = z
		A = eD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = jN
	uI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(uI-bu) < 4 {
		goto ge
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(F)))
	jW = bu
	bV = n
	jX = uJ
gf:
	jY = 4
	jZ = bV + jY
	uP = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = 8
	uQ = *(*int32)(unsafe.Add(a, uint32(uP+j0)))
	*(*int32)(unsafe.Add(a, uint32(jX+jW))) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(p)))
	bW = uR + jY
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	*(*int32)(unsafe.Add(a, uint32(bV+20))) = eB
	*(*int32)(unsafe.Add(a, uint32(bV+16))) = uD
	uS = *(*int32)(unsafe.Add(a, uint32(jZ)))
	uT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(uS+j0))) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(uU-bW) < 36 {
		goto gg
	}
	uV = *(*int32)(unsafe.Add(a, uint32(F)))
	eL = bV
	j8 = uV
	j9 = bW
gh:
	*(*int32)(unsafe.Add(a, uint32(p))) = j9 + 36
	eM = 4
	ka = eL + eM
	u1 = *(*int32)(unsafe.Add(a, uint32(ka)))
	bX = j8 + bW
	kb = 24
	u2 = *(*int32)(unsafe.Add(a, uint32(eL+kb)))
	*(*int32)(unsafe.Add(a, uint32(bX+kb))) = u2
	*(*int32)(unsafe.Add(a, uint32(bX+32))) = S
	*(*int32)(unsafe.Add(a, uint32(bX+28))) = 6
	u3 = *(*int32)(unsafe.Add(a, uint32(u1+eM)))
	kc = 12
	*(*int32)(unsafe.Add(a, uint32(bX+16))) = u3 + kc
	u4 = *(*int32)(unsafe.Add(a, uint32(ka)))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4+eM)))
	L = u5 + kc
	T = X
	U = bW
	V = bX
	W = eD
	goto f
ge:
	uK = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uL = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eF = uL + 4
	if eF <= uK {
		eH = 0
		goto gi
	}
	eG = l0 + 104
	uM = *(*int32)(unsafe.Add(a, uint32(eG)))
	uN = base.I32_div_s(eF, int32(4))
	jP = eF + uN + 1024
	jQ = Fn2364(m, uM, jP)
	a = m.M
	if jQ != 0 {
		goto gj
	}
	jR = *(*int32)(unsafe.Add(a, uint32(eG)))
	if jR == 0 {
		goto gk
	}
	Fn2365(m, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gk:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = jS
	jT = jS
	jU = -9
gl:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = jT
	eH = jU
gi:
	if eH < 0 {
		I = eH
		goto e
	}
	jV = *(*int32)(unsafe.Add(a, uint32(F)))
	uO = *(*int32)(unsafe.Add(a, uint32(p)))
	jW = uO
	bV = jV + S
	jX = jV
	goto gf
gj:
	*(*int32)(unsafe.Add(a, uint32(eG))) = jQ
	jT = jP
	jU = 0
	goto gl
gg:
	uW = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uX = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eI = uX + 36
	if eI <= uW {
		eK = 0
		goto gm
	}
	eJ = l0 + 104
	uY = *(*int32)(unsafe.Add(a, uint32(eJ)))
	uZ = base.I32_div_s(eI, int32(4))
	j1 = eI + uZ + 1024
	j2 = Fn2364(m, uY, j1)
	a = m.M
	if j2 != 0 {
		goto gn
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if j3 == 0 {
		goto gp
	}
	Fn2365(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gp:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = j4
	j5 = j4
	j6 = -9
gq:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = j5
	eK = j6
gm:
	if eK < 0 {
		I = eK
		goto e
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(F)))
	u0 = *(*int32)(unsafe.Add(a, uint32(p)))
	eL = j7 + S
	j8 = j7
	j9 = u0
	goto gh
gn:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = j2
	j5 = j1
	j6 = 0
	goto gq
f2:
	if bY < 0 {
		ki = bY
		goto gr
	}
	kh = bY << 2
	eN = kh + 4
	if eN == 0 {
		goto gs
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, u7, aw+q-kh+-4, eN)
gs:
	u8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u8 - eN
	u9 = *(*int32)(unsafe.Add(a, uint32(kd)))
	ki = u9
gr:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ke
	*(*int32)(unsafe.Add(a, uint32(aB))) = ki
	va = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = va
	fG = X
	fH = S
	dg = n
	dh = kf
	fI = G
	goto H
f1:
	eO = 0
	kk = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if kk < eO {
		B = s
		C = q
		D = z
		A = eO
		goto d
	}
	bv = q - kk<<2 + -4
	bZ = eO
	goto B
fW:
	*(*int32)(unsafe.Add(a, uint32(dC))) = cV
	goto fX
fV:
	ks = *(*int32)(unsafe.Add(a, uint32(n+16)))
	vq = *(*int32)(unsafe.Add(a, uint32(ks)))
	vr = *(*int32)(unsafe.Add(a, uint32(n+20)))
	t = ks + vq<<2
	u = X
	v = S
	w = n
	x = vr
	y = G
	goto b
fR:
	*(*int32)(unsafe.Add(a, uint32(dC))) = cW
	goto fS
E:
	cX = cY
	eW = 1
	goto ah
gt:
	kT = 0
	v4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if v4 == kT {
		g = cX
		h = b0
		i = a8
		j = aF
		k = ax
		l = kT
		goto a
	}
	eZ = 0
	kU = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if kU < eZ {
		g = cX
		h = b0
		i = a8
		j = aF
		k = ax
		l = eZ
		goto a
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v5 - kU<<2 + -4
	g = cX
	h = b0
	i = a8
	j = aF
	k = ax
	l = eZ
	goto a
cB:
	vH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if vH == 0 {
		goto gt
	}
	cY = aV + 4
	vI = *(*int32)(unsafe.Add(a, uint32(cY)))
	switch vI + -13 {
	case 0:
		goto gu
	default:
	case 3:
		goto gv
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	*(*int32)(unsafe.Add(a, uint32(aF+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = aV
	kJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(kJ-b1) < 36 {
		goto gw
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(F)))
	kQ = vZ
	kR = aF
gx:
	b2 = kQ + b1
	*(*int32)(unsafe.Add(a, uint32(b2+16))) = cY
	kS = 24
	v1 = *(*int32)(unsafe.Add(a, uint32(kR+kS)))
	*(*int32)(unsafe.Add(a, uint32(b2+kS))) = v1
	*(*int32)(unsafe.Add(a, uint32(b2+32))) = a8
	*(*int32)(unsafe.Add(a, uint32(b2+28))) = 11
	v2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v2 + 36
	L = cY
	T = b0
	U = b1
	V = b2
	W = kD
	goto f
gu:
	if uint32(H) <= uint32(ax) {
		goto E
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	kE = 1
	kF = kE << (uint(ah) % 32)
	R = aV + 12
	ay = kE
r:
	aW = R + 4
	vL = *(*int32)(unsafe.Add(a, uint32(R)))
	switch vL {
	case 0:
		goto gy
	default:
		kI = 0
	case 8:
		goto gz
	case 9:
		goto gA
	case 10:
		goto gB
	case 16:
		goto gC
	case 21:
		goto gD
	case 22:
		goto gE
	case 42:
		goto gF
	}
gG:
	aX = kI
s:
	if aX == 0 {
		goto E
	}
	goto aO
gv:
	if uint32(H) <= uint32(ax) {
		goto E
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if vJ == vK {
		goto aO
	}
	goto E
gy:
	kI = base.B2i32(ay == 0)
	goto gG
gB:
	vW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 65535 < uint32(ah) {
		goto aP
	}
	kH = 8
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(ah)>>8)+kH))))
	vY = *(*int32)(unsafe.Add(a, uint32(R+int32(uint32(vX<<(uint(kH)%32)|ah&224)>>3)+264)))
	if vY&kF == 0 {
		goto aP
	}
	aX = ay
	goto s
gD:
	R = aW
	ay = ay ^ 1
	goto r
gF:
	vS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(ah) < uint32(vS) {
		goto aQ
	}
	vT = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if uint32(vT) < uint32(ah) {
		goto aQ
	}
	aX = ay
	goto s
gE:
	vQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(ah) < uint32(vQ) {
		goto aR
	}
	vR = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if uint32(vR) < uint32(ah) {
		goto aR
	}
	aX = ay
	goto s
gA:
	if 255 < uint32(ah) {
		goto aS
	}
	vP = *(*int32)(unsafe.Add(a, uint32(aW+int32(uint32(ah)>>5)<<2)))
	if vP&kF == 0 {
		goto aS
	}
	aX = ay
	goto s
gz:
	vN = *(*int32)(unsafe.Add(a, uint32(aW)))
	vO = Fn7682(m, vN, ah)
	a = m.M
	if vO == 0 {
		goto gH
	}
	aX = ay
	goto s
gC:
	vM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ah == vM {
		aX = ay
		goto s
	}
	R = R + 8
	goto r
gH:
	R = R + 8
	goto r
aS:
	R = R + 36
	goto r
aR:
	R = R + 12
	goto r
aQ:
	kG = Fn3027(m, ah)
	a = m.M
	vU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(kG) < uint32(vU) {
		goto gI
	}
	vV = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if !(uint32(vV) < uint32(kG)) {
		aX = ay
		goto s
	}
gI:
	R = R + 12
	goto r
aP:
	R = R + vW<<5 + 264
	goto r
gw:
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	kL = b1 + 36
	if kL <= kJ {
		eY = kK
		goto aT
	}
	v0 = base.I32_div_s(kL, int32(4))
	kM = b1 + v0 + 1060
	eX = Fn2364(m, kK, kM)
	a = m.M
	if eX != 0 {
		goto gJ
	}
	kN = l0 + 104
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	if kO == 0 {
		goto gK
	}
	Fn2365(m, kO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN))) = 0
gK:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
aT:
	if a8 == -1 {
		goto gL
	}
	kP = eY + a8
gM:
	kQ = eY
	kR = kP
	goto gx
gJ:
	*(*int32)(unsafe.Add(a, uint32(Y))) = kM
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	eY = eX
	goto aT
gL:
	kP = aF
	goto gM
ct:
	wb = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wc = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	e2 = wc + b3
	if e2 <= wb {
		e4 = 0
		goto gN
	}
	e3 = l0 + 104
	wd = *(*int32)(unsafe.Add(a, uint32(e3)))
	we = base.I32_div_s(e2, int32(4))
	kW = e2 + we + 1024
	kX = Fn2364(m, wd, kW)
	a = m.M
	if kX != 0 {
		goto gO
	}
	kY = *(*int32)(unsafe.Add(a, uint32(e3)))
	if kY == 0 {
		goto gP
	}
	Fn2365(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gP:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = kZ
	k0 = kZ
	k1 = -9
gQ:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = k0
	e4 = k1
gN:
	if e4 < 0 {
		I = e4
		goto e
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gR
	}
	k3 = k2 + d
gS:
	k4 = k2
	k5 = k3
	goto cu
gO:
	*(*int32)(unsafe.Add(a, uint32(e3))) = kX
	k0 = kW
	k1 = 0
	goto gQ
gR:
	k3 = c
	goto gS
cy:
	*(*int32)(unsafe.Add(a, uint32(e7))) = k8
	lb = k7
	lc = 0
	goto cA
cr:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - lk
	ll = l0 + 112
	c1 = *(*int32)(unsafe.Add(a, uint32(ll)))
	wr = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(wr-c1) {
		ls = c1
		goto gT
	}
	ws = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wt = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fa = wt + 36
	if fa <= ws {
		fc = 0
		goto gU
	}
	fb = l0 + 104
	wu = *(*int32)(unsafe.Add(a, uint32(fb)))
	wv = base.I32_div_s(fa, int32(4))
	lm = fa + wv + 1024
	ln = Fn2364(m, wu, lm)
	a = m.M
	if ln != 0 {
		goto gV
	}
	lo = *(*int32)(unsafe.Add(a, uint32(fb)))
	if lo == 0 {
		goto gW
	}
	Fn2365(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gW:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lp
	lq = lp
	lr = -9
gX:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = lq
	fc = lr
gU:
	if fc < 0 {
		I = fc
		goto e
	}
	ww = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ls = ww
gT:
	*(*int32)(unsafe.Add(a, uint32(ll))) = ls + 36
	wx = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	c2 = wx + c1
	*(*int32)(unsafe.Add(a, uint32(c2+32))) = d
	*(*int64)(unsafe.Add(a, uint32(c2+24))) = 51539607552
	lt = e + 12
	*(*int32)(unsafe.Add(a, uint32(c2+16))) = lt
	L = lt
	T = f
	U = c1
	V = c2
	W = J
	goto f
gV:
	*(*int32)(unsafe.Add(a, uint32(fb))) = ln
	lq = lm
	lr = 0
	goto gX
cp:
	wB = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	lv = wB + lu<<2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	if lw == 0 {
		goto aU
	}
	lx = *(*int32)(unsafe.Add(a, uint32(lv+4)))
	if lx == 0 {
		goto aU
	}
	if uint32(lw) <= uint32(lx) {
		goto gY
	}
aU:
	wC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	t = o + wC<<2
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
gY:
	t = e + 12
	u = f
	v = d
	w = c
	x = b
	y = J
	goto b
ck:
	lA = fe | 32
	goto cl
cm:
	lB = ff | 32
	goto cn
cc:
	lK = lJ + c5
	goto cd
cf:
	lO = lN + c6
	goto cg
ad:
	t = e + 8
	u = f
	v = d
	w = c
	x = l6
	y = bz
	goto b
gZ:
	l6 = b + (b7 - b6)
	goto ad
b7:
	l4 = 1
	l5 = fh + l4
	if l5 != b7 {
		fh = l5
		bA = bA + l4
		goto b4
	}
	goto gZ
bX:
	*(*int32)(unsafe.Add(a, uint32(fk))) = me
	mh = md
	mi = 0
	goto bZ
bQ:
	mm = Fn2362(m, 24)
	a = m.M
	if mm != 0 {
		bC = mm
		goto bR
	}
	c9 = 0
	goto bT
bO:
	mr = *(*int32)(unsafe.Add(a, uint32(F)))
	ms = bc + 36
	if !(mq < ms) {
		ft = bc
		fu = mr
		goto ac
	}
	xg = base.I32_div_s(ms, int32(4))
	mt = bc + xg + 1060
	fs = Fn2364(m, mr, mt)
	a = m.M
	if fs != 0 {
		goto g0
	}
	mu = l0 + 104
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	if mv == 0 {
		goto g1
	}
	Fn2365(m, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mu))) = 0
g1:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
g0:
	*(*int32)(unsafe.Add(a, uint32(Y))) = mt
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	xh = *(*int32)(unsafe.Add(a, uint32(p)))
	ft = xh
	fu = fs
	goto ac
aa:
	mA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if mA == mx {
		fG = dd
		fH = bE
		dg = aY
		dh = bD
		fI = de
		goto H
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = fv
	xi = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = xi
	fw = *(*int32)(unsafe.Add(a, uint32(Y)))
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if fv < 0 {
		fB = fw
		aZ = fx
		fC = aY
		mJ = mA
		goto g2
	}
	cc = fv<<2 + 4
	if uint32(fw-fx) < uint32(cc) {
		goto g3
	}
	xj = *(*int32)(unsafe.Add(a, uint32(F)))
	mG = xj
	mH = aY
g4:
	if cc == 0 {
		goto g5
	}
	xl = *(*int32)(unsafe.Add(a, uint32(p)))
	xm = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, mG+xl, xm, cc)
g5:
	xn = *(*int32)(unsafe.Add(a, uint32(p)))
	mI = xn + cc
	*(*int32)(unsafe.Add(a, uint32(p))) = mI
	xo = *(*int32)(unsafe.Add(a, uint32(Y)))
	xp = *(*int32)(unsafe.Add(a, uint32(l0)))
	fB = xo
	aZ = mI
	fC = mH
	mJ = xp
g2:
	*(*int32)(unsafe.Add(a, uint32(fC+20))) = mJ
	*(*int32)(unsafe.Add(a, uint32(fC+16))) = bD
	if uint32(fB-aZ) < 36 {
		goto g6
	}
	xq = *(*int32)(unsafe.Add(a, uint32(F)))
	fE = aZ
	fF = xq
aV:
	*(*int32)(unsafe.Add(a, uint32(p))) = fE + 36
	df = fF + aZ
	*(*int32)(unsafe.Add(a, uint32(df+32))) = bE
	*(*int64)(unsafe.Add(a, uint32(df+24))) = 64424509440
	mP = bD + 12
	*(*int32)(unsafe.Add(a, uint32(df+16))) = mP
	L = mP
	T = dd
	U = aZ
	V = df
	W = de
	goto f
g3:
	mB = *(*int32)(unsafe.Add(a, uint32(F)))
	fy = fx + cc
	if fy <= fw {
		fA = mB
		goto aW
	}
	xk = base.I32_div_s(fy, int32(4))
	mC = fy + xk + 1024
	fz = Fn2364(m, mB, mC)
	a = m.M
	if fz != 0 {
		goto g7
	}
	mD = l0 + 104
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	if mE == 0 {
		goto g8
	}
	Fn2365(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mD))) = 0
g8:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
aW:
	if bE == -1 {
		goto g9
	}
	mF = fA + bE
ha:
	mG = fA
	mH = mF
	goto g4
g7:
	*(*int32)(unsafe.Add(a, uint32(Y))) = mC
	*(*int32)(unsafe.Add(a, uint32(F))) = fz
	fA = fz
	goto aW
g9:
	mF = aY
	goto ha
g6:
	mK = *(*int32)(unsafe.Add(a, uint32(F)))
	mL = aZ + 36
	if !(fB < mL) {
		fE = aZ
		fF = mK
		goto aV
	}
	xr = base.I32_div_s(mL, int32(4))
	mM = aZ + xr + 1060
	fD = Fn2364(m, mK, mM)
	a = m.M
	if fD != 0 {
		goto hb
	}
	mN = l0 + 104
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	if mO == 0 {
		goto hc
	}
	Fn2365(m, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mN))) = 0
hc:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
hb:
	*(*int32)(unsafe.Add(a, uint32(Y))) = mM
	*(*int32)(unsafe.Add(a, uint32(F))) = fD
	xs = *(*int32)(unsafe.Add(a, uint32(p)))
	fE = xs
	fF = fD
	goto aV
bL:
	*(*int32)(unsafe.Add(a, uint32(dC))) = di
	goto bM
bK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	dj = *(*int32)(unsafe.Add(a, uint32(mS)))
	xy = *(*int32)(unsafe.Add(a, uint32(dj)))
	fL = xy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fL
	mU = 4
	xz = *(*int32)(unsafe.Add(a, uint32(dj+mU)))
	xA = *(*int32)(unsafe.Add(a, uint32(xz+mU)))
	if xA <= fL {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fL
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	xB = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	fM = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(xB-fM) < 36 {
		goto he
	}
	xC = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	fQ = c
	m3 = xC
hf:
	m4 = l0 + 112
	xH = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = xH + 36
	dk = 4
	m5 = fQ + dk
	xI = *(*int32)(unsafe.Add(a, uint32(m5)))
	cd = m3 + fM
	m6 = 24
	xJ = *(*int32)(unsafe.Add(a, uint32(fQ+m6)))
	*(*int32)(unsafe.Add(a, uint32(cd+m6))) = xJ
	*(*int32)(unsafe.Add(a, uint32(cd+32))) = d
	*(*int32)(unsafe.Add(a, uint32(cd+28))) = dk
	xK = *(*int32)(unsafe.Add(a, uint32(xI+dk)))
	m7 = 12
	*(*int32)(unsafe.Add(a, uint32(cd+16))) = xK + m7
	xL = *(*int32)(unsafe.Add(a, uint32(m5)))
	xM = *(*int32)(unsafe.Add(a, uint32(xL+dk)))
	L = xM + m7
	T = f
	U = fM
	V = cd
	W = J
	goto f
hd:
	m8 = 12
	m9 = *(*int32)(unsafe.Add(a, uint32(dj+m8)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = m9
	fR = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = fR
	xN = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+m8))) = xN
	fS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if m9 == 0 {
		cf = fS
		bF = c
		goto aX
	}
	if fR < 0 {
		cf = fS
		bF = c
		goto aX
	}
	ce = fR<<2 + 4
	xO = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(xO-fS) < uint32(ce) {
		goto hg
	}
	xP = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ni = xP
	nj = c
hh:
	fW = l0 + 112
	if ce == 0 {
		goto hi
	}
	xU = *(*int32)(unsafe.Add(a, uint32(fW)))
	xV = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, ni+xU, xV, ce)
hi:
	xW = *(*int32)(unsafe.Add(a, uint32(fW)))
	nk = xW + ce
	*(*int32)(unsafe.Add(a, uint32(fW))) = nk
	cf = nk
	bF = nj
aX:
	*(*int32)(unsafe.Add(a, uint32(bF+20))) = b
	*(*int32)(unsafe.Add(a, uint32(bF+16))) = o
	xX = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(xX-cf) < 36 {
		goto hj
	}
	xY = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	nt = xY
	nu = bF
hk:
	cg = nt + cf
	*(*int32)(unsafe.Add(a, uint32(cg+16))) = o
	nv = 24
	x3 = *(*int32)(unsafe.Add(a, uint32(nu+nv)))
	*(*int32)(unsafe.Add(a, uint32(cg+nv))) = x3
	*(*int32)(unsafe.Add(a, uint32(cg+32))) = d
	*(*int32)(unsafe.Add(a, uint32(cg+28))) = 5
	nw = l0 + 112
	x4 = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = x4 + 36
	L = o
	T = f
	U = cf
	V = cg
	W = J
	goto f
he:
	xD = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xE = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fN = xE + 36
	if fN <= xD {
		fP = 0
		goto hl
	}
	fO = l0 + 104
	xF = *(*int32)(unsafe.Add(a, uint32(fO)))
	xG = base.I32_div_s(fN, int32(4))
	mV = fN + xG + 1024
	mW = Fn2364(m, xF, mV)
	a = m.M
	if mW != 0 {
		goto hm
	}
	mX = *(*int32)(unsafe.Add(a, uint32(fO)))
	if mX == 0 {
		goto hn
	}
	Fn2365(m, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hn:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mY
	mZ = mY
	m0 = -9
ho:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mZ
	fP = m0
hl:
	if fP < 0 {
		I = fP
		goto e
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hp
	}
	m2 = m1 + d
hq:
	fQ = m2
	m3 = m1
	goto hf
hm:
	*(*int32)(unsafe.Add(a, uint32(fO))) = mW
	mZ = mV
	m0 = 0
	goto ho
hp:
	m2 = c
	goto hq
hg:
	xQ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xR = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fT = xR + ce
	if fT <= xQ {
		fV = 0
		goto hr
	}
	fU = l0 + 104
	xS = *(*int32)(unsafe.Add(a, uint32(fU)))
	xT = base.I32_div_s(fT, int32(4))
	na = fT + xT + 1024
	nb = Fn2364(m, xS, na)
	a = m.M
	if nb != 0 {
		goto hs
	}
	nc = *(*int32)(unsafe.Add(a, uint32(fU)))
	if nc == 0 {
		goto ht
	}
	Fn2365(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ht:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nd
	ne = nd
	nf = -9
hu:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ne
	fV = nf
hr:
	if fV < 0 {
		I = fV
		goto e
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hv
	}
	nh = ng + d
hw:
	ni = ng
	nj = nh
	goto hh
hs:
	*(*int32)(unsafe.Add(a, uint32(fU))) = nb
	ne = na
	nf = 0
	goto hu
hv:
	nh = c
	goto hw
hj:
	xZ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	x0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fX = x0 + 36
	if fX <= xZ {
		fZ = 0
		goto hx
	}
	fY = l0 + 104
	x1 = *(*int32)(unsafe.Add(a, uint32(fY)))
	x2 = base.I32_div_s(fX, int32(4))
	nl = fX + x2 + 1024
	nm = Fn2364(m, x1, nl)
	a = m.M
	if nm != 0 {
		goto hy
	}
	nn = *(*int32)(unsafe.Add(a, uint32(fY)))
	if nn == 0 {
		goto hz
	}
	Fn2365(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hz:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = no
	np = no
	nq = -9
hA:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = np
	fZ = nq
hx:
	if fZ < 0 {
		I = fZ
		goto e
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hB
	}
	ns = nr + d
hC:
	nt = nr
	nu = ns
	goto hk
hy:
	*(*int32)(unsafe.Add(a, uint32(fY))) = nm
	np = nl
	nq = 0
	goto hA
hB:
	ns = bF
	goto hC
bI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	bd = *(*int32)(unsafe.Add(a, uint32(nx)))
	x5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	ch = x5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	nz = 4
	nA = *(*int32)(unsafe.Add(a, uint32(bd+nz)))
	x6 = *(*int32)(unsafe.Add(a, uint32(nA+nz)))
	if x6 <= ch {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = o
	x7 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(x7-f0) < 36 {
		goto hE
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	f4 = c
	nJ = x8
hF:
	nK = l0 + 112
	yd = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = yd + 36
	f5 = 4
	nL = f4 + f5
	ye = *(*int32)(unsafe.Add(a, uint32(nL)))
	ci = nJ + f0
	nM = 24
	yf = *(*int32)(unsafe.Add(a, uint32(f4+nM)))
	*(*int32)(unsafe.Add(a, uint32(ci+nM))) = yf
	*(*int32)(unsafe.Add(a, uint32(ci+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ci+28))) = 1
	yg = *(*int32)(unsafe.Add(a, uint32(ye+f5)))
	nN = 12
	*(*int32)(unsafe.Add(a, uint32(ci+16))) = yg + nN
	yh = *(*int32)(unsafe.Add(a, uint32(nL)))
	yi = *(*int32)(unsafe.Add(a, uint32(yh+f5)))
	L = yi + nN
	T = f
	U = f0
	V = ci
	W = J
	goto f
hD:
	nO = *(*int32)(unsafe.Add(a, uint32(nA+8)))
	if ch < nO {
		goto aY
	}
	if nO == 2147483647 {
		goto aY
	}
	yj = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	cl = o
	be = yj
	gm = f
	cm = d
	bH = c
	gn = bd
	gp = b
	gq = J
	goto G
hE:
	x9 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	ya = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f1 = ya + 36
	if f1 <= x9 {
		f3 = 0
		goto hG
	}
	f2 = l0 + 104
	yb = *(*int32)(unsafe.Add(a, uint32(f2)))
	yc = base.I32_div_s(f1, int32(4))
	nB = f1 + yc + 1024
	nC = Fn2364(m, yb, nB)
	a = m.M
	if nC != 0 {
		goto hH
	}
	nD = *(*int32)(unsafe.Add(a, uint32(f2)))
	if nD == 0 {
		goto hI
	}
	Fn2365(m, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hI:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nE
	nF = nE
	nG = -9
hJ:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nF
	f3 = nG
hG:
	if f3 < 0 {
		I = f3
		goto e
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hK
	}
	nI = nH + d
hL:
	f4 = nI
	nJ = nH
	goto hF
hH:
	*(*int32)(unsafe.Add(a, uint32(f2))) = nC
	nF = nB
	nG = 0
	goto hJ
hK:
	nI = c
	goto hL
aY:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	yk = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	if b == yk {
		cl = o
		be = f6
		gm = f
		cm = d
		bH = c
		gn = bd
		gp = b
		gq = J
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f7
	yl = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = yl
	if f7 < 0 {
		n0 = f6
		gc = c
		goto hM
	}
	cj = f7<<2 + 4
	ym = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(ym-f6) < uint32(cj) {
		goto hN
	}
	yn = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	nX = yn
	nY = c
hO:
	gb = l0 + 112
	if cj == 0 {
		goto hP
	}
	ys = *(*int32)(unsafe.Add(a, uint32(gb)))
	yt = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, nX+ys, yt, cj)
hP:
	yu = *(*int32)(unsafe.Add(a, uint32(gb)))
	nZ = yu + cj
	*(*int32)(unsafe.Add(a, uint32(gb))) = nZ
	n0 = nZ
	gc = nY
hM:
	yv = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(yv-n0) < 4 {
		goto hQ
	}
	yw = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	n9 = yw
	bG = gc
hR:
	gg = l0 + 112
	yB = *(*int32)(unsafe.Add(a, uint32(gg)))
	oa = 4
	ob = bG + oa
	yC = *(*int32)(unsafe.Add(a, uint32(ob)))
	oc = 8
	yD = *(*int32)(unsafe.Add(a, uint32(yC+oc)))
	*(*int32)(unsafe.Add(a, uint32(n9+yB))) = yD
	yE = *(*int32)(unsafe.Add(a, uint32(gg)))
	dl = yE + oa
	*(*int32)(unsafe.Add(a, uint32(gg))) = dl
	*(*int32)(unsafe.Add(a, uint32(bG+20))) = b
	*(*int32)(unsafe.Add(a, uint32(bG+16))) = o
	yF = *(*int32)(unsafe.Add(a, uint32(ob)))
	yG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(yF+oc))) = yG
	yH = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(yH-dl) < 36 {
		goto hS
	}
	yI = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	gk = bG
	ol = yI
hT:
	om = l0 + 112
	yN = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(om))) = yN + 36
	gl = 4
	on = gk + gl
	yO = *(*int32)(unsafe.Add(a, uint32(on)))
	ck = ol + dl
	oo = 24
	yP = *(*int32)(unsafe.Add(a, uint32(gk+oo)))
	*(*int32)(unsafe.Add(a, uint32(ck+oo))) = yP
	*(*int32)(unsafe.Add(a, uint32(ck+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ck+28))) = 2
	yQ = *(*int32)(unsafe.Add(a, uint32(yO+gl)))
	op = 12
	*(*int32)(unsafe.Add(a, uint32(ck+16))) = yQ + op
	yR = *(*int32)(unsafe.Add(a, uint32(on)))
	yS = *(*int32)(unsafe.Add(a, uint32(yR+gl)))
	L = yS + op
	T = f
	U = dl
	V = ck
	W = J
	goto f
hN:
	yo = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	yp = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f8 = yp + cj
	if f8 <= yo {
		ga = 0
		goto hU
	}
	f9 = l0 + 104
	yq = *(*int32)(unsafe.Add(a, uint32(f9)))
	yr = base.I32_div_s(f8, int32(4))
	nP = f8 + yr + 1024
	nQ = Fn2364(m, yq, nP)
	a = m.M
	if nQ != 0 {
		goto hV
	}
	nR = *(*int32)(unsafe.Add(a, uint32(f9)))
	if nR == 0 {
		goto hW
	}
	Fn2365(m, nR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hW:
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nS
	nT = nS
	nU = -9
hX:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nT
	ga = nU
hU:
	if ga < 0 {
		I = ga
		goto e
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hY
	}
	nW = nV + d
hZ:
	nX = nV
	nY = nW
	goto hO
hV:
	*(*int32)(unsafe.Add(a, uint32(f9))) = nQ
	nT = nP
	nU = 0
	goto hX
hY:
	nW = c
	goto hZ
hQ:
	yx = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	yy = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gd = yy + 4
	if gd <= yx {
		gf = 0
		goto h0
	}
	ge = l0 + 104
	yz = *(*int32)(unsafe.Add(a, uint32(ge)))
	yA = base.I32_div_s(gd, int32(4))
	n1 = gd + yA + 1024
	n2 = Fn2364(m, yz, n1)
	a = m.M
	if n2 != 0 {
		goto h1
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if n3 == 0 {
		goto h2
	}
	Fn2365(m, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
h2:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = n4
	n5 = n4
	n6 = -9
h3:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = n5
	gf = n6
h0:
	if gf < 0 {
		I = gf
		goto e
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto h4
	}
	n8 = n7 + d
h5:
	n9 = n7
	bG = n8
	goto hR
h1:
	*(*int32)(unsafe.Add(a, uint32(ge))) = n2
	n5 = n1
	n6 = 0
	goto h3
h4:
	n8 = gc
	goto h5
hS:
	yJ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	yK = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gh = yK + 36
	if gh <= yJ {
		gj = 0
		goto h6
	}
	gi = l0 + 104
	yL = *(*int32)(unsafe.Add(a, uint32(gi)))
	yM = base.I32_div_s(gh, int32(4))
	od = gh + yM + 1024
	oe = Fn2364(m, yL, od)
	a = m.M
	if oe != 0 {
		goto h7
	}
	of = *(*int32)(unsafe.Add(a, uint32(gi)))
	if of == 0 {
		goto h8
	}
	Fn2365(m, of)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
h8:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = og
	oh = og
	oi = -9
h9:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oh
	gj = oi
h6:
	if gj < 0 {
		I = gj
		goto e
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto ia
	}
	ok = oj + d
ib:
	gk = ok
	ol = oj
	goto hT
h7:
	*(*int32)(unsafe.Add(a, uint32(gi))) = oe
	oh = od
	oi = 0
	goto h9
ia:
	ok = bG
	goto ib
bF:
	or = *(*int32)(unsafe.Add(a, uint32(F)))
	os = be + 36
	if os <= oq {
		gs = or
		goto aZ
	}
	yV = base.I32_div_s(os, int32(4))
	ot = be + yV + 1060
	gr = Fn2364(m, or, ot)
	a = m.M
	if gr != 0 {
		goto ic
	}
	ou = l0 + 104
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	if ov == 0 {
		goto id
	}
	Fn2365(m, ov)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ou))) = 0
id:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto i
aZ:
	if cm == -1 {
		goto ie
	}
	ow = gs + cm
ig:
	ox = gs
	oy = ow
	goto bG
ic:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ot
	*(*int32)(unsafe.Add(a, uint32(F))) = gr
	gs = gr
	goto aZ
ie:
	ow = bH
	goto ig
bz:
	oB = Fn2362(m, 24)
	a = m.M
	if oB != 0 {
		bI = oB
		goto bA
	}
	dm = 0
	goto bC
bD:
	y6 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	y7 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gw = y7 + 36
	if gw <= y6 {
		gy = 0
		goto ih
	}
	gx = l0 + 104
	y8 = *(*int32)(unsafe.Add(a, uint32(gx)))
	y9 = base.I32_div_s(gw, int32(4))
	oE = gw + y9 + 1024
	oF = Fn2364(m, y8, oE)
	a = m.M
	if oF != 0 {
		goto ii
	}
	oG = *(*int32)(unsafe.Add(a, uint32(gx)))
	if oG == 0 {
		goto ij
	}
	Fn2365(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ij:
	oH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oH
	oI = oH
	oJ = -9
ik:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oI
	gy = oJ
ih:
	if gy < 0 {
		I = gy
		goto e
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto il
	}
	oL = oK + d
im:
	oM = oK
	oN = oL
	goto bE
ii:
	*(*int32)(unsafe.Add(a, uint32(gx))) = oF
	oI = oE
	oJ = 0
	goto ik
il:
	oL = c
	goto im
bx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	cq = 0
	zf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cr = Fn7685(m, l0, e+16, zf)
	a = m.M
	if cr < cq {
		I = cr
		goto e
	}
	zg = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aG = zg + d
	*(*int32)(unsafe.Add(a, uint32(aG))) = cr
	zh = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cr < zh {
		g = e
		h = f
		i = d
		j = aG
		k = b
		l = cq
		goto a
	}
	a0 = b + cr
	zi = *(*int32)(unsafe.Add(a, uint32(o)))
	bf = o + zi<<2
	zj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if zj != 1 {
		t = bf
		u = f
		v = d
		w = aG
		x = a0
		y = cq
		goto b
	}
	zk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a0 != zk {
		t = bf
		u = f
		v = d
		w = aG
		x = a0
		y = cq
		goto b
	}
	zl = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	if zl == 0 {
		aH = bf
		aI = aG
		az = a0
		goto h
	}
	zm = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if zm == 0 {
		aH = bf
		aI = aG
		az = a0
		goto h
	}
	zn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a0 == zn {
		t = bf
		u = f
		v = d
		w = aG
		x = a0
		y = cq
		goto b
	}
	aH = bf
	aI = aG
	az = a0
	goto h
bu:
	zr = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	zs = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gA = zs + 36
	if gA <= zr {
		gC = 0
		goto in
	}
	gB = l0 + 104
	zt = *(*int32)(unsafe.Add(a, uint32(gB)))
	zu = base.I32_div_s(gA, int32(4))
	oS = gA + zu + 1024
	oT = Fn2364(m, zt, oS)
	a = m.M
	if oT != 0 {
		goto io
	}
	oU = *(*int32)(unsafe.Add(a, uint32(gB)))
	if oU == 0 {
		goto ip
	}
	Fn2365(m, oU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ip:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oV
	oW = oV
	oX = -9
iq:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oW
	gC = oX
in:
	if gC < 0 {
		I = gC
		goto e
	}
	oY = *(*int32)(unsafe.Add(a, uint32(F)))
	if bg == -1 {
		goto ir
	}
	oZ = oY + bg
is:
	o0 = oY
	o1 = oZ
	goto bv
io:
	*(*int32)(unsafe.Add(a, uint32(gB))) = oT
	oW = oS
	oX = 0
	goto iq
ir:
	oZ = aJ
	goto is
bs:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bK
	*(*int32)(unsafe.Add(a, uint32(ao+20))) = bK
	*(*int32)(unsafe.Add(a, uint32(ao+16))) = bi
	zE = *(*int32)(unsafe.Add(a, uint32(Y)))
	gH = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(zE-gH) < 36 {
		goto it
	}
	zF = *(*int32)(unsafe.Add(a, uint32(F)))
	pk = zF
	pl = ao
iu:
	zK = *(*int32)(unsafe.Add(a, uint32(bi)))
	cw = pk + gH
	pm = 24
	zL = *(*int32)(unsafe.Add(a, uint32(pl+pm)))
	*(*int32)(unsafe.Add(a, uint32(cw+pm))) = zL
	zM = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = zM + 36
	*(*int32)(unsafe.Add(a, uint32(cw+28))) = 8
	*(*int32)(unsafe.Add(a, uint32(cw+32))) = bh
	pn = 2
	*(*int32)(unsafe.Add(a, uint32(cw+16))) = bi + zK<<(uint(pn)%32)
	zN = *(*int32)(unsafe.Add(a, uint32(bi)))
	L = bi + zN<<(uint(pn)%32)
	T = cv
	U = gH
	V = cw
	W = o7
	goto f
it:
	zG = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	zH = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gI = zH + 36
	if gI <= zG {
		gK = 0
		goto iv
	}
	gJ = l0 + 104
	zI = *(*int32)(unsafe.Add(a, uint32(gJ)))
	zJ = base.I32_div_s(gI, int32(4))
	pc = gI + zJ + 1024
	pd = Fn2364(m, zI, pc)
	a = m.M
	if pd != 0 {
		goto iw
	}
	pe = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if pe == 0 {
		goto ix
	}
	Fn2365(m, pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
ix:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = pf
	pg = pf
	ph = -9
iy:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = pg
	gK = ph
iv:
	if gK < 0 {
		I = gK
		goto e
	}
	pi = *(*int32)(unsafe.Add(a, uint32(F)))
	if bh == -1 {
		goto iz
	}
	pj = pi + bh
iA:
	pk = pi
	pl = pj
	goto iu
iw:
	*(*int32)(unsafe.Add(a, uint32(gJ))) = pd
	pg = pc
	ph = 0
	goto iy
iz:
	pj = ao
	goto iA
bm:
	pC = 0
	zZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if zZ == pC {
		g = dv
		h = cx
		i = bj
		j = aL
		k = dw
		l = pC
		goto a
	}
	pD = 0
	pE = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	if pE < pD {
		g = dv
		h = cx
		i = bj
		j = aL
		k = dw
		l = pD
		goto a
	}
	pF = dv
	pG = pE
	pH = cx
	pI = bj
	pJ = aL
	pK = dw
	goto V
bn:
	zR = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	zS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gN = zS + 36
	if gN <= zR {
		gP = 0
		goto iB
	}
	gO = l0 + 104
	zT = *(*int32)(unsafe.Add(a, uint32(gO)))
	zU = base.I32_div_s(gN, int32(4))
	pq = gN + zU + 1024
	pr = Fn2364(m, zT, pq)
	a = m.M
	if pr != 0 {
		goto iC
	}
	ps = *(*int32)(unsafe.Add(a, uint32(gO)))
	if ps == 0 {
		goto iD
	}
	Fn2365(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
iD:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = pt
	pu = pt
	pv = -9
iE:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = pu
	gP = pv
iB:
	if gP < 0 {
		I = gP
		goto e
	}
	pw = *(*int32)(unsafe.Add(a, uint32(F)))
	if bj == -1 {
		goto iF
	}
	px = pw + bj
iG:
	py = pw
	pz = px
	goto bo
iC:
	*(*int32)(unsafe.Add(a, uint32(gO))) = pr
	pu = pq
	pv = 0
	goto iE
iF:
	px = aL
	goto iG
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var hx, qX, K, r, be, ao, hy, hz, d0, qY, qZ, hA, hB, hC, q0, d1 int32
	var L, q1, d2, aH, aI, d3, ad, d4, bx, Q, Y, Z, aa, W, ab, hD int32
	var q2, hE, d5, hF, hG, q3, hH, hI, hJ, hK, hL, hM, e, d6, ac, d int32
	var c, b, d7, cM, f, q4, bV, d8, hN, q5, q6, q7, q8, q9, ra, d9 int32
	var q, p, N, aJ, rb, bf, cN, ea, hO, rc, hP, hQ, cO, by, hR, cP int32
	var rd, hS, cQ, re, rf, rg, hT, hU, rh, eb, ri, rj, ec, rk, rl, rm int32
	var rn, ro, rp, rq, aT, rr, rs, hV, hW, rt, u, s, X, hX, t, E int32
	var ah, aw, o, hY, ed, ee, hZ, h0, ru, rv, h1, h2, h3, rw, h4, ef int32
	var eg, h5, h6, rx, ry, h7, h8, h9, rz, rA, ia, ib, eh, ei, ic, id int32
	var rB, rC, ie, ig, ih, rD, rE, ii, ij, ej, ek, ik, il, im, in, io int32
	var ip, iq, rF, el, rG, cR, rH, cS, em, en, rI, ir, rJ, is, cT, eo int32
	var it, iu, iv, ep, iw, eq, rK, rL, rM, ix, rN, iy, iz, rO, rP, rQ int32
	var rR, iA, iB, rS, er, es, iC, et, rT, iD, iE, eu, rU, rV, iF, bz int32
	var iG, ev, ew, iH, ex, rW, iI, rX, rY, rZ, r0, r1, ey, ez, r2, r3 int32
	var iJ, iK, iL, iM, iN, iO, eA, iP, r4, iQ, bW, iR, iS, iT, r5, iU int32
	var r6, r7, bX, r8, r9, sa, sb, sc, sd, eB, eC, se, sf, iV, iW, iX int32
	var iY, iZ, i0, eD, i1, sg, i2, eE, i3, eF, i4, sh, bY, i5, si, sj int32
	var i6, sk, sl, i7, bZ, i8, i9, sm, ja, jb, eG, sn, so, sp, jc, sq int32
	var jd, eH, eI, je, jf, sr, ss, jg, jh, eJ, st, su, sv, ji, sw, jj int32
	var sx, jk, sy, sz, eK, jl, jm, jn, eL, sA, jo, sB, jp, sC, sD, eM int32
	var jq, cU, eN, sE, sF, jr, sG, sH, js, sI, sJ, jt, sK, sL, eO, ju int32
	var cV, eP, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, bg, bh, G, H int32
	var I, J, F, jv, sW, jw, jx, jy, sX, jz, eQ, sY, eR, eS, sZ, b0 int32
	var s0, s1, s2, eT, eU, s3, s4, jA, jB, jC, jD, jE, jF, eV, jG, jH int32
	var jI, jJ, eW, s5, s6, s7, jK, s8, bA, cW, eX, s9, ta, eY, eZ, tb int32
	var tc, jL, jM, jN, jO, jP, jQ, e0, td, jR, te, cX, jS, jT, jU, jV int32
	var e1, jW, jX, jY, tf, e2, tg, jZ, j0, cY, th, ti, tj, e3, e4, tk int32
	var tl, j1, j2, j3, j4, j5, j6, e5, tm, j7, tn, cZ, j8, to, j9, tp int32
	var tq, tr, ka, kb, kc, ts, aU, bi, tt, kd, tu, tv, ke, c0, c1, e6 int32
	var bB, b1, kf, kg, b2, kh, ki, kj, kk, kl, km, aV, bj, tw, kn, tx int32
	var ty, ko, c2, c3, e7, bC, c4, tz, tA, kp, kq, kr, tB, tC, ks, c5 int32
	var tD, tE, kt, ku, kv, tF, tG, kw, kx, ky, kz, kA, aW, bk, tH, kB int32
	var tI, tJ, kC, c6, c7, e8, bD, e9, tK, kD, fa, tL, kE, kF, kG, kH int32
	var kI, aX, bl, tM, kJ, tN, tO, kK, c8, c9, fb, bE, tP, tQ, kL, kM int32
	var kN, kO, kP, da, tR, tS, tT, fc, fd, tU, tV, kQ, kR, kS, kT, kU int32
	var kV, fe, tW, kW, tX, db, kX, b3, kY, ff, tY, kZ, bF, k0, fg, dc int32
	var dd, tZ, t0, k1, t1, t2, t3, fh, fi, fj, de, b4, k2, fk, fl, t4 int32
	var df, t5, t6, t7, fm, fn, t8, t9, k3, k4, k5, k6, k7, k8, fo, ua int32
	var k9, ub, dg, la, bG, lb, dh, aY, bH, di, dj, lc, ld, le, fp, uc int32
	var lf, lg, b5, ud, ue, uf, fq, fr, ug, uh, lh, li, lj, lk, ll, lm int32
	var fs, ln, lo, lp, lq, ui, uj, uk, lr, ul, um, ls, b6, ft, lt, un int32
	var uo, fu, fv, up, uq, lu, lv, lw, lx, ly, lz, fw, ur, lA, us, dk int32
	var lB, fx, fy, dl, dm, fz, fA, lC, ut, uu, fB, lD, dn, fC, uv, uw int32
	var ux, lE, lF, do, uy, fD, lG, uz, uA, uB, fE, uC, uD, uE, fF, fG int32
	var uF, uG, lH, lI, lJ, lK, lL, lM, fH, lN, lO, lP, fI, lQ, uH, dp int32
	var lR, uI, b7, lS, uJ, uK, lT, uL, uM, lU, lV, fJ, uN, fK, b8, uO int32
	var uP, uQ, uR, fL, fM, uS, uT, lW, lX, lY, lZ, l3, l4, fN, l5, l6 int32
	var l7, l8, fO, uU, uV, uW, l9, b9, bI, uX, uY, uZ, u0, fP, fQ, u1 int32
	var u2, ma, mb, mc, md, me, mf, fR, mg, mh, mi, mj, ca, mk, u3, ml int32
	var u4, mm, mn, bm, u5, cb, mo, mp, u6, u7, fS, u8, u9, va, fT, fU int32
	var vb, vc, mq, mr, ms, mt, mu, mv, fV, mw, mx, fW, my, mz, vd, fX int32
	var mA, ve, cc, mB, vf, vg, mC, vh, vi, mD, vj, fY, vk, fZ, vl, cd int32
	var vm, vn, vo, vp, f0, f1, vq, vr, mE, mF, mG, mH, mI, mJ, f2, mK int32
	var mL, mM, mN, f3, vs, vt, vu, mO, mP, f4, vv, vw, vx, vy, f5, f6 int32
	var vz, vA, mQ, mR, mS, mT, mU, mV, f7, mW, mX, mY, bJ, f8, vB, mZ int32
	var m0, vC, m1, vD, vE, dq, vF, vG, vH, vI, vJ, vK, f9, ga, vL, vM int32
	var m2, m3, m4, m5, m6, m7, gb, m8, m9, gc, na, nb, vN, gd, nc, vO int32
	var ce, nd, vP, vQ, ne, vR, vS, cf, cg, ge, ch, bK, gf, gg, gh, gi int32
	var vT, vU, vV, vW, vX, gj, gk, vY, vZ, nf, ng, nh, ni, nj, nk, gl int32
	var nl, nm, nn, no, ci, np, v0, v1, cj, nq, gm, v2, nr, bL, ns, gn int32
	var dr, v3, v4, nt, v5, v6, v7, v8, gp, v9, wa, wb, gq, gr, wc, wd int32
	var nu, nv, nw, nx, ny, nz, gs, nA, nB, nC, nD, we, ck, nE, wf, nF int32
	var wg, nG, wh, nH, wi, cl, wj, cm, wk, aK, ds, wl, nI, aZ, wm, bn int32
	var wn, wo, wp, wq, wr, bM, gt, gu, cn, ws, gv, wt, at, aL, dt, wu int32
	var wv, ww, wx, wy, wz, wA, aM, aN, ax, gw, wB, wC, co, wD, wE, wF int32
	var wG, wH, gx, gy, wI, wJ, nJ, nK, nL, nM, nN, nO, gz, nP, nQ, nR int32
	var nS, gA, wK, wL, wM, du, cp, bo, aO, aP, bN, dv, dw, nT, wN, wO int32
	var gB, wP, wQ, wR, gC, gD, wS, wT, nU, nV, nW, nX, nY, nZ, gE, n0 int32
	var n1, n2, n3, wU, cq, n4, wV, wW, n5, wX, dx, dy, dz, cr, dA, n6 int32
	var gF, wY, gG, n7, wZ, n8, w0, dB, w1, cs, n9, ay, gH, w2, oa, ct int32
	var w3, w4, w5, w6, w7, w8, ob, oc, od, gI, w9, xa, cu, xb, dC, xc int32
	var xd, xe, gJ, gK, xf, xg, oe, of, og, oh, oi, oj, gL, ok, ol, om int32
	var on, xh, xi, xj, bp, xk, oo, xl, xm, dD, gM, cv, bq, aQ, br, op int32
	var dE, oq, or, xn, xo, gN, xp, os, xq, xr, dF, ot, cw, bs, au, bt int32
	var gO, dG, ou, ov, ow, bO, ox, xs, xt, gP, gQ, oy, xu, oz, xv, gR int32
	var xw, xx, xy, gS, gT, xz, xA, oA, oB, oC, oD, oE, oF, gU, oG, oH int32
	var oI, oJ, xB, cx, oK, xC, xD, oL, xE, xF, xG, gV, gW, xH, xI, oM int32
	var oN, oO, oP, oQ, oR, gX, oS, oT, oU, oV, xJ, cy, oW, xK, xL, oX int32
	var xM, oY, oZ, xN, o0, o1, o2, o3, o4, o5, o6, o7, xO, gY, xP, xQ int32
	var cz, xR, xS, xT, xU, xV, gZ, g0, xW, xX, o8, o9, pa, pb, pc, pd int32
	var g1, pe, pf, pg, ph, g2, xY, xZ, x0, g3, pi, pj, cA, bu, aR, pk int32
	var az, pl, pm, dH, g4, a0, x1, dI, x2, x3, x4, ai, pn, po, R, aA int32
	var a1, x5, x6, x7, x8, x9, ya, yb, yc, yd, pp, ye, yf, yg, pq, yh int32
	var yi, pr, a2, ps, cB, yj, pt, pu, yk, pv, g5, pw, px, g6, py, pz int32
	var pA, cC, pB, yl, ym, yn, pC, g7, yo, g8, pD, yp, yq, bv, cD, a3 int32
	var O, P, ae, pE, pF, S, aB, a4, yr, ys, yt, yu, yv, yw, yx, yy int32
	var yz, pG, yA, yB, yC, pH, yD, yE, pI, a5, pJ, pK, pL, pM, aj, av int32
	var bw, yF, pN, yG, yH, yI, yJ, yK, yL, yM, yN, pO, ak, aC, bP, yO int32
	var pP, yP, yQ, yR, yS, yT, yU, yV, pQ, al, aD, bQ, yW, pR, yX, yY int32
	var yZ, y0, y1, y2, y3, pS, am, aS, cE, y4, pT, y5, y6, y7, y8, pU int32
	var y9, za, dJ, C, pV, zb, g9, dK, zc, zd, pW, pX, pY, ze, zf, af int32
	var pZ, p0, T, aE, a6, zg, zh, zi, zj, zk, zl, zm, zn, zo, p1, zp int32
	var zq, zr, p2, zs, zt, p3, a7, p4, zu, ha, hb, zv, ag, p5, p6, U int32
	var aF, a8, zw, zx, zy, zz, zA, zB, zC, zD, zE, p7, zF, zG, zH, p8 int32
	var zI, zJ, p9, a9, qa, zK, cF, hc, ba, qb, qc, hd, dL, zL, zM, qd int32
	var qe, qf, zN, zO, qg, zP, he, hf, zQ, qh, zR, dM, hg, bb, qi, qj int32
	var hh, dN, zS, zT, qk, ql, qm, zU, zV, qn, zW, hi, hj, zX, qo, zY int32
	var hk, qp, an, qq, qr, V, aG, bc, zZ, z0, z1, z2, z3, z4, z5, z6 int32
	var z7, qs, z8, z9, Aa, qt, Ab, Ac, qu, bd, qv, Ad, hl, Ae, hm, Af int32
	var Ag, Ah, Ai, qw, Aj, dO, qx, ap, Ak, Al, qy, Am, qz, An, Ao, qA int32
	var Ap, Aq, qB, Ar, As, At, qC, Au, Av, bR, Aw, dP, aq, Ax, Ay, qD int32
	var Az, qE, AA, AB, qF, AC, AD, qG, AE, AF, AG, qH, AH, AI, bS, qI int32
	var AJ, dQ, qJ, ar, AK, AL, qK, AM, qL, AN, AO, qM, AP, AQ, qN, AR int32
	var AS, AT, qO, AU, AV, bT, AW, dR, as, AX, AY, qP, AZ, qQ, A0, A1 int32
	var qR, A2, A3, qS, A4, A5, A6, qT, A7, A8, bU, qU, A9, dS, hn, Ba int32
	var dT, ho, qV, Bb, dU, hp, Bc, dV, hq, hr, Bd, hs, Be, dW, Bf, ht int32
	var Bg, dX, hu, Bh, hv, Bi, dY, Bj, hw, Bk, dZ, Bl, Bm, Bn, qW, Bo int32
	var Bp, Bq, v, w, x, y, z, A, B, cG, cH, cI, cJ, cK, cL, g int32
	var h, i, j, k, l, n, D int32
	var Br, Bs, Bt, Bu, Bv, Bw int64
	hx = 0
	qX = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = l0 + 112
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = l0 + 108
	hy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 35 < uint32(hy-be) {
		d1 = be
		goto F
	}
	hz = be + 36
	if hz <= hy {
		d1 = be
		goto F
	}
	d0 = l0 + 104
	qY = *(*int32)(unsafe.Add(a, uint32(d0)))
	qZ = base.I32_div_s(hz, int32(4))
	hA = be + qZ + 1060
	hB = Fn2364(m, qY, hA)
	a = m.M
	if hB != 0 {
		goto aY
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if hC == 0 {
		goto aZ
	}
	Fn2365(m, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
aZ:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
G:
	D = -9
c:
	return D
F:
	*(*int32)(unsafe.Add(a, uint32(r))) = d1 + 36
	L = l0 + 104
	q1 = *(*int32)(unsafe.Add(a, uint32(L)))
	d2 = q1 + be
	*(*int64)(unsafe.Add(a, uint32(d2+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(d2+24))) = l2
	aH = l0 + 100
	aI = l0 + 92
	d3 = l0 + 96
	ad = l0 + 116
	d4 = l0 + 120
	bx = l0 + 124
	Q = l1
	Y = qX
	Z = be
	aa = d2
	W = hx
	ab = hx
f:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q2 != 14 {
		hH = Q
		hI = W
		goto T
	}
	hE = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if hE == 0 {
		hF = W
		goto U
	}
	d5 = 1
	if uint32(hE) <= uint32((K-hD)>>(uint(d5)%32)) {
		hF = d5
		goto U
	}
	hJ = Q
	hK = 1
	hL = d5
	hM = 0
a0:
	e = hJ
	d6 = hK
	ac = Y
	d = Z
	c = aa
	b = hD
	d7 = hL
	cM = hM
V:
	switch d6 {
	case 0:
		goto a1
	default:
	}
	rs = *(*int32)(unsafe.Add(a, uint32(r)))
	hV = rs + -36
	*(*int32)(unsafe.Add(a, uint32(r))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if hW == -1 {
		jx = cM
		goto W
	}
	rt = *(*int32)(unsafe.Add(a, uint32(c+28)))
	u = e
	s = hV
	X = hW
	hX = rt
	t = b
	E = d7
	ah = cM
a2:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	o = aw + X
	switch hX + -1 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	case 3:
		goto a6
	case 4:
		goto a7
	case 5:
		goto a8
	case 6:
		goto a9
	case 7:
		goto ba
	case 8:
		goto bb
	case 9:
		goto bc
	case 10:
		goto bd
	case 11:
		goto be
	case 12:
		goto bf
	case 13:
		goto bg
	case 14:
		goto bh
	case 15:
		goto bi
	default:
		jy = ah
	}
bj:
	return jy
aY:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = hA
	*(*int32)(unsafe.Add(a, uint32(d0))) = hB
	q0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	d1 = q0
	goto F
T:
	hJ = hH
	hK = 0
	hL = hI
	hM = ab
	goto a0
U:
	hG = Q + 4
	q3 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = hG + q3<<2
	hI = hF
	goto T
a:
	e = g
	d6 = 1
	ac = h
	d = i
	c = j
	b = k
	d7 = l
	cM = n
	goto V
t:
	g = cG
	h = cH
	i = cI
	j = cJ
	k = cK
	l = 1
	n = cL
	goto a
b:
	e = v
	d6 = 0
	ac = w
	d = x
	c = y
	b = z
	d7 = A
	cM = B
	goto V
g:
	v = e + 8
	w = f
	x = d
	y = c
	z = b
	A = p
	B = aT
	goto b
bk:
	Bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == Bp {
		goto g
	}
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if Bq != 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bl:
	qW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if qW-b != 2 {
		goto bm
	}
	Bo = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if Bo != 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bn:
	Bm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == Bm {
		goto g
	}
	Bn = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if Bn != 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bo:
	Bl = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != Bl {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bp:
	hu = 0
	Bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(Bh) {
		dY = hu
		goto H
	}
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if 122 < uint32(hv) {
		dY = 0
		goto H
	}
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(hv<<2)+uint32(_consts[13]))))
	if Bi&7 != 0 {
		dY = 1
		goto H
	}
	dY = base.B2i32(hv == 95)
H:
	Bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Bj) <= uint32(b) {
		dZ = hu
		goto I
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 122 < uint32(hw) {
		dZ = hu
		goto I
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(hw<<2)+uint32(_consts[13]))))
	if Bk&7 != 0 {
		dZ = 1
		goto I
	}
	dZ = base.B2i32(hw == 95)
I:
	if dZ != dY {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bq:
	hr = 0
	Bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(Bd) {
		dW = hr
		goto J
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if 122 < uint32(hs) {
		dW = 0
		goto J
	}
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(hs<<2)+uint32(_consts[13]))))
	if Be&7 != 0 {
		dW = 1
		goto J
	}
	dW = base.B2i32(hs == 95)
J:
	Bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Bf) <= uint32(b) {
		dX = hr
		goto K
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 122 < uint32(ht) {
		dX = hr
		goto K
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(ht<<2)+uint32(_consts[13]))))
	if Bg&7 != 0 {
		dX = 1
		goto K
	}
	dX = base.B2i32(ht == 95)
K:
	if dX == dW {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
br:
	qV = 0
	Bb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(Bb) {
		hp = qV
		goto X
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if 255 < uint32(dU) {
		goto bs
	}
	if base.B2i32(uint32(dU+-48) < 10)|base.B2i32(uint32(dU|32+-97) < 26) != 0 {
		hp = 1
		goto X
	}
bs:
	hp = base.B2i32(dU == 95)
X:
	Bc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Bc) <= uint32(b) {
		hq = qV
		goto Y
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 255 < uint32(dV) {
		goto bt
	}
	if base.B2i32(uint32(dV+-48) < 10)|base.B2i32(uint32(dV|32+-97) < 26) != 0 {
		hq = 1
		goto Y
	}
bt:
	hq = base.B2i32(dV == 95)
Y:
	if hq != hp {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bu:
	qU = 0
	A9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(A9) {
		hn = qU
		goto Z
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(b+-2))))
	if 255 < uint32(dS) {
		goto bv
	}
	if base.B2i32(uint32(dS+-48) < 10)|base.B2i32(uint32(dS|32+-97) < 26) != 0 {
		hn = 1
		goto Z
	}
bv:
	hn = base.B2i32(dS == 95)
Z:
	Ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Ba) <= uint32(b) {
		ho = qU
		goto aa
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 255 < uint32(dT) {
		goto bw
	}
	if base.B2i32(uint32(dT+-48) < 10)|base.B2i32(uint32(dT|32+-97) < 26) != 0 {
		ho = 1
		goto aa
	}
bw:
	ho = base.B2i32(dT == 95)
aa:
	if ho == hn {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bx:
	qI = 0
	AJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(AJ) {
		bT = qI
		goto u
	}
	dQ = 1
	qJ = b + -2
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(qJ))))
	if 1114111 < uint32(ar) {
		qK = 0
		goto by
	}
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ar)>>6)&67108862)+uint32(_consts[7]))))
	AL = int32(*(*uint16)(unsafe.Add(a, uint32(AK<<8|ar&127<<1)+uint32(_consts[8]))))
	qK = AL
by:
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(qK<<4)+uint32(_consts[9]))))
	if AM&1 != 0 {
		bT = dQ
		goto u
	}
	if 1114111 < uint32(ar) {
		goto bz
	}
	qL = 1
	AN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ar)>>6)&67108862)+uint32(_consts[7]))))
	AO = int32(*(*uint16)(unsafe.Add(a, uint32(AN<<8|ar&127<<(uint(qL)%32))+uint32(_consts[8]))))
	if 65525 < uint32((AO+-16)&65535) {
		qM = qL
		goto bA
	}
bz:
	qM = 0
bA:
	if qM != 0 {
		bT = dQ
		goto u
	}
	if 1114111 < uint32(ar) {
		qN = 0
		goto bB
	}
	AP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ar)>>6)&67108862)+uint32(_consts[7]))))
	AQ = int32(*(*uint16)(unsafe.Add(a, uint32(AP<<8|ar&127<<1)+uint32(_consts[8]))))
	qN = AQ
bB:
	AR = int32(*(*uint16)(unsafe.Add(a, uint32(qN<<4)+uint32(_consts[9]))))
	if int32(uint32(AR)>>2)&1 != 0 {
		bT = dQ
		goto u
	}
	if 1114111 < uint32(ar) {
		qO = 0
		goto bC
	}
	AS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ar)>>6)&67108862)+uint32(_consts[7]))))
	AT = int32(*(*uint16)(unsafe.Add(a, uint32(AS<<8|ar&127<<1)+uint32(_consts[8]))))
	qO = AT
bC:
	AU = int32(*(*uint16)(unsafe.Add(a, uint32(qO<<4)+uint32(_consts[9]))))
	if int32(uint32(AU)>>11)&1 != 0 {
		bT = dQ
		goto u
	}
	AV = int32(*(*uint16)(unsafe.Add(a, uint32(qJ))))
	bT = base.B2i32(AV == 95)
u:
	AW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(AW) <= uint32(b) {
		bU = qI
		goto v
	}
	dR = 1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(as) {
		qP = 0
		goto bD
	}
	AX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>6)&67108862)+uint32(_consts[7]))))
	AY = int32(*(*uint16)(unsafe.Add(a, uint32(AX<<8|as&127<<1)+uint32(_consts[8]))))
	qP = AY
bD:
	AZ = int32(*(*uint16)(unsafe.Add(a, uint32(qP<<4)+uint32(_consts[9]))))
	if AZ&1 != 0 {
		bU = dR
		goto v
	}
	if 1114111 < uint32(as) {
		goto bE
	}
	qQ = 1
	A0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>6)&67108862)+uint32(_consts[7]))))
	A1 = int32(*(*uint16)(unsafe.Add(a, uint32(A0<<8|as&127<<(uint(qQ)%32))+uint32(_consts[8]))))
	if 65525 < uint32((A1+-16)&65535) {
		qR = qQ
		goto bF
	}
bE:
	qR = 0
bF:
	if qR != 0 {
		bU = dR
		goto v
	}
	if 1114111 < uint32(as) {
		qS = 0
		goto bG
	}
	A2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>6)&67108862)+uint32(_consts[7]))))
	A3 = int32(*(*uint16)(unsafe.Add(a, uint32(A2<<8|as&127<<1)+uint32(_consts[8]))))
	qS = A3
bG:
	A4 = int32(*(*uint16)(unsafe.Add(a, uint32(qS<<4)+uint32(_consts[9]))))
	if int32(uint32(A4)>>2)&1 != 0 {
		bU = dR
		goto v
	}
	if 1114111 < uint32(as) {
		qT = 0
		goto bH
	}
	A5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(as)>>6)&67108862)+uint32(_consts[7]))))
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(A5<<8|as&127<<1)+uint32(_consts[8]))))
	qT = A6
bH:
	A7 = int32(*(*uint16)(unsafe.Add(a, uint32(qT<<4)+uint32(_consts[9]))))
	if int32(uint32(A7)>>11)&1 != 0 {
		bU = dR
		goto v
	}
	A8 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bU = base.B2i32(A8 == 95)
v:
	if bU != bT {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bI:
	qw = 0
	Aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(b) <= uint32(Aj) {
		bR = qw
		goto w
	}
	dO = 1
	qx = b + -2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(qx))))
	if 1114111 < uint32(ap) {
		qy = 0
		goto bJ
	}
	Ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&67108862)+uint32(_consts[7]))))
	Al = int32(*(*uint16)(unsafe.Add(a, uint32(Ak<<8|ap&127<<1)+uint32(_consts[8]))))
	qy = Al
bJ:
	Am = int32(*(*uint16)(unsafe.Add(a, uint32(qy<<4)+uint32(_consts[9]))))
	if Am&1 != 0 {
		bR = dO
		goto w
	}
	if 1114111 < uint32(ap) {
		goto bK
	}
	qz = 1
	An = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&67108862)+uint32(_consts[7]))))
	Ao = int32(*(*uint16)(unsafe.Add(a, uint32(An<<8|ap&127<<(uint(qz)%32))+uint32(_consts[8]))))
	if 65525 < uint32((Ao+-16)&65535) {
		qA = qz
		goto bL
	}
bK:
	qA = 0
bL:
	if qA != 0 {
		bR = dO
		goto w
	}
	if 1114111 < uint32(ap) {
		qB = 0
		goto bM
	}
	Ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&67108862)+uint32(_consts[7]))))
	Aq = int32(*(*uint16)(unsafe.Add(a, uint32(Ap<<8|ap&127<<1)+uint32(_consts[8]))))
	qB = Aq
bM:
	Ar = int32(*(*uint16)(unsafe.Add(a, uint32(qB<<4)+uint32(_consts[9]))))
	if int32(uint32(Ar)>>2)&1 != 0 {
		bR = dO
		goto w
	}
	if 1114111 < uint32(ap) {
		qC = 0
		goto bN
	}
	As = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&67108862)+uint32(_consts[7]))))
	At = int32(*(*uint16)(unsafe.Add(a, uint32(As<<8|ap&127<<1)+uint32(_consts[8]))))
	qC = At
bN:
	Au = int32(*(*uint16)(unsafe.Add(a, uint32(qC<<4)+uint32(_consts[9]))))
	if int32(uint32(Au)>>11)&1 != 0 {
		bR = dO
		goto w
	}
	Av = int32(*(*uint16)(unsafe.Add(a, uint32(qx))))
	bR = base.B2i32(Av == 95)
w:
	Aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(Aw) <= uint32(b) {
		bS = qw
		goto x
	}
	dP = 1
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(aq) {
		qD = 0
		goto bO
	}
	Ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aq)>>6)&67108862)+uint32(_consts[7]))))
	Ay = int32(*(*uint16)(unsafe.Add(a, uint32(Ax<<8|aq&127<<1)+uint32(_consts[8]))))
	qD = Ay
bO:
	Az = int32(*(*uint16)(unsafe.Add(a, uint32(qD<<4)+uint32(_consts[9]))))
	if Az&1 != 0 {
		bS = dP
		goto x
	}
	if 1114111 < uint32(aq) {
		goto bP
	}
	qE = 1
	AA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aq)>>6)&67108862)+uint32(_consts[7]))))
	AB = int32(*(*uint16)(unsafe.Add(a, uint32(AA<<8|aq&127<<(uint(qE)%32))+uint32(_consts[8]))))
	if 65525 < uint32((AB+-16)&65535) {
		qF = qE
		goto bQ
	}
bP:
	qF = 0
bQ:
	if qF != 0 {
		bS = dP
		goto x
	}
	if 1114111 < uint32(aq) {
		qG = 0
		goto bR
	}
	AC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aq)>>6)&67108862)+uint32(_consts[7]))))
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(AC<<8|aq&127<<1)+uint32(_consts[8]))))
	qG = AD
bR:
	AE = int32(*(*uint16)(unsafe.Add(a, uint32(qG<<4)+uint32(_consts[9]))))
	if int32(uint32(AE)>>2)&1 != 0 {
		bS = dP
		goto x
	}
	if 1114111 < uint32(aq) {
		qH = 0
		goto bS
	}
	AF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aq)>>6)&67108862)+uint32(_consts[7]))))
	AG = int32(*(*uint16)(unsafe.Add(a, uint32(AF<<8|aq&127<<1)+uint32(_consts[8]))))
	qH = AG
bS:
	AH = int32(*(*uint16)(unsafe.Add(a, uint32(qH<<4)+uint32(_consts[9]))))
	if int32(uint32(AH)>>11)&1 != 0 {
		bS = dP
		goto x
	}
	AI = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bS = base.B2i32(AI == 95)
x:
	if bS == bR {
		goto g
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bT:
	Ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b != Ai {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
bU:
	hm = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hm
		goto a
	}
	Af = *(*int32)(unsafe.Add(a, uint32(q)))
	Ag = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	Ah = Fn7682(m, Af, Ag)
	a = m.M
	if Ah == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hm
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hm
	goto b
bV:
	hl = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hl
		goto a
	}
	Ae = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if Ae == 10 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hl
		goto a
	}
	v = q
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hl
	goto b
bW:
	if uint32(b) < uint32(K) {
		goto bX
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
bY:
	hk = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hk
		goto a
	}
	qp = 8
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	qq = 1
	qr = qq << (uint(an) % 32)
	V = e + qp
	aG = qq
i:
	bc = V + 4
	zZ = *(*int32)(unsafe.Add(a, uint32(V)))
	switch zZ {
	case 0:
		goto bZ
	default:
		qu = 0
	case 8:
		goto b0
	case 9:
		goto b1
	case 10:
		goto b2
	case 16:
		goto b3
	case 21:
		goto b4
	case 22:
		goto b5
	case 42:
		goto b6
	}
b7:
	bd = qu
j:
	if bd == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hk
		goto a
	}
	qv = 2
	Ad = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + Ad<<(uint(qv)%32)
	w = f
	x = d
	y = c
	z = b + qv
	A = p
	B = hk
	goto b
b8:
	hi = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hi
		goto a
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 127 < uint32(hj) {
		qo = hj
		goto b9
	}
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[14]))))
	qo = zX
b9:
	zY = *(*int32)(unsafe.Add(a, uint32(q)))
	if qo != zY {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hi
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hi
	goto b
ca:
	hh = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hh
		goto a
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(dN) {
		qk = 0
		goto cb
	}
	zS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dN)>>6)&67108862)+uint32(_consts[7]))))
	zT = int32(*(*uint16)(unsafe.Add(a, uint32(zS<<8|dN&127<<1)+uint32(_consts[8]))))
	qk = zT
cb:
	ql = qk << 4
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[20])))
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+uint32(_consts[21]))))
	if zU&64 == 0 {
		goto cc
	}
	zV = *(*int32)(unsafe.Add(a, uint32(qm&65535<<2)+uint32(_consts[22])))
	qn = zV
cd:
	zW = *(*int32)(unsafe.Add(a, uint32(q)))
	if qn != zW {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hh
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hh
	goto b
ce:
	dM = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = dM
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(q)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if hg == bb {
		goto ab
	}
	if 255 < uint32(bb) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = dM
		goto a
	}
	if uint32(bb+-65) < 26 {
		goto cf
	}
	qi = bb
cg:
	if qi == hg {
		goto ab
	}
	if uint32(bb+-97) < 26 {
		goto ch
	}
	qj = bb
ci:
	if qj != hg {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = dM
		goto a
	}
ab:
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = dM
	goto b
cj:
	he = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = he
		goto a
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 127 < uint32(hf) {
		qh = hf
		goto ck
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[14]))))
	qh = zQ
ck:
	zR = *(*int32)(unsafe.Add(a, uint32(q)))
	if qh == zR {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = he
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = he
	goto b
cl:
	hd = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hd
		goto a
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(dL) {
		qd = 0
		goto cm
	}
	zL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dL)>>6)&67108862)+uint32(_consts[7]))))
	zM = int32(*(*uint16)(unsafe.Add(a, uint32(zL<<8|dL&127<<1)+uint32(_consts[8]))))
	qd = zM
cm:
	qe = qd << 4
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[20])))
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(qe)+uint32(_consts[21]))))
	if zN&64 == 0 {
		goto cn
	}
	zO = *(*int32)(unsafe.Add(a, uint32(qf&65535<<2)+uint32(_consts[22])))
	qg = zO
co:
	zP = *(*int32)(unsafe.Add(a, uint32(q)))
	if qg == zP {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = hd
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = hd
	goto b
cp:
	cF = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = cF
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if hc == ba {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = cF
		goto a
	}
	if 255 < uint32(ba) {
		goto cq
	}
	if uint32(ba+-65) < 26 {
		goto cr
	}
	qb = ba
cs:
	if qb == hc {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = cF
		goto a
	}
	if uint32(ba+-97) < 26 {
		goto ct
	}
	qc = ba
cu:
	if qc == hc {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = cF
		goto a
	}
cq:
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = cF
	goto b
cv:
	ha = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = ha
		goto a
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 127 < uint32(hb) {
		ag = hb
		goto cw
	}
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[14]))))
	ag = zv
cw:
	p5 = 1
	p6 = p5 << (uint(ag) % 32)
	U = e + 8
	aF = p5
k:
	a8 = U + 4
	zw = *(*int32)(unsafe.Add(a, uint32(U)))
	switch zw {
	case 0:
		goto cx
	default:
		p9 = 0
	case 8:
		goto cy
	case 9:
		goto cz
	case 10:
		goto cA
	case 16:
		goto cB
	case 21:
		goto cC
	case 22:
		goto cD
	case 42:
		goto cE
	}
cF:
	a9 = p9
l:
	if a9 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = ha
		goto a
	}
	qa = 2
	zK = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + zK<<(uint(qa)%32)
	w = f
	x = d
	y = c
	z = b + qa
	A = p
	B = ha
	goto b
cG:
	g9 = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = g9
		goto a
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1114111 < uint32(dK) {
		pW = 0
		goto cH
	}
	zc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dK)>>6)&67108862)+uint32(_consts[7]))))
	zd = int32(*(*uint16)(unsafe.Add(a, uint32(zc<<8|dK&127<<1)+uint32(_consts[8]))))
	pW = zd
cH:
	pX = pW << 4
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[20])))
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(pX)+uint32(_consts[21]))))
	if ze&64 == 0 {
		goto cI
	}
	zf = *(*int32)(unsafe.Add(a, uint32(pY&65535<<2)+uint32(_consts[22])))
	af = zf
cJ:
	pZ = 1
	p0 = pZ << (uint(af) % 32)
	T = e + 8
	aE = pZ
m:
	a6 = T + 4
	zg = *(*int32)(unsafe.Add(a, uint32(T)))
	switch zg {
	case 0:
		goto cK
	default:
		p3 = 0
	case 8:
		goto cL
	case 9:
		goto cM
	case 10:
		goto cN
	case 16:
		goto cO
	case 21:
		goto cP
	case 22:
		goto cQ
	case 42:
		goto cR
	}
cS:
	a7 = p3
n:
	if a7 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = g9
		goto a
	}
	p4 = 2
	zu = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + zu<<(uint(p4)%32)
	w = f
	x = d
	y = c
	z = b + p4
	A = p
	B = g9
	goto b
cT:
	bv = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = bv
		goto a
	}
	cD = e + 8
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 255 < uint32(a3) {
		ae = a3
		goto cU
	}
	if uint32(a3+-65) < 26 {
		goto cV
	}
	O = a3
cW:
	if uint32(a3+-97) < 26 {
		goto cX
	}
	P = a3
cY:
	if O != P {
		goto cZ
	}
	ae = O
cU:
	pE = 1
	pF = pE << (uint(ae) % 32)
	S = cD
	aB = pE
o:
	a4 = S + 4
	yr = *(*int32)(unsafe.Add(a, uint32(S)))
	switch yr {
	case 0:
		goto c0
	default:
		pI = 0
	case 8:
		goto c1
	case 9:
		goto c2
	case 10:
		goto c3
	case 16:
		goto c4
	case 21:
		goto c5
	case 22:
		goto c6
	case 42:
		goto c7
	}
c8:
	a5 = pI
p:
	C = a5
d:
	if C == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = bv
		goto a
	}
	pV = 2
	zb = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + zb<<(uint(pV)%32)
	w = f
	x = d
	y = c
	z = b + pV
	A = p
	B = bv
	goto b
c9:
	yq = *(*int32)(unsafe.Add(a, uint32(q)))
	v = q + yq<<2
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
ac:
	dH = pi
	g4 = pj
	a0 = pk
ad:
	switch g4 {
	case 0:
		goto da
	default:
	}
	yn = *(*int32)(unsafe.Add(a, uint32(a0)))
	g4 = 0
	a0 = a0 + yn<<2
	goto ad
db:
	gY = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = gY
	xP = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = xP
	xQ = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if xQ == 0 {
		g3 = c
		goto ae
	}
	if gY < 0 {
		g3 = c
		goto ae
	}
	cz = gY<<2 + 4
	xR = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(xR-xS) < uint32(cz) {
		goto dc
	}
	xT = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	pg = c
	ph = xT
dd:
	g2 = l0 + 112
	if cz == 0 {
		goto de
	}
	xY = *(*int32)(unsafe.Add(a, uint32(g2)))
	xZ = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, ph+xY, xZ, cz)
de:
	x0 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = x0 + cz
	g3 = pg
ae:
	pi = e
	pj = 0
	cA = f
	bu = d
	aR = g3
	pk = q
	az = b
	pl = p
	pm = N
	goto ac
af:
	xO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = xO - o3<<2 + -4
	cG = o2
	cH = o4
	cI = o5
	cJ = o6
	cK = o7
	cL = 0
	goto t
df:
	oY = 0
	oZ = 1
	xN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if xN == oY {
		g = dD
		h = cv
		i = bq
		j = aQ
		k = dE
		l = oZ
		n = oY
		goto a
	}
	o0 = 0
	o1 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if o1 < o0 {
		g = dD
		h = cv
		i = bq
		j = aQ
		k = dE
		l = oZ
		n = o0
		goto a
	}
	o2 = dD
	o3 = o1
	o4 = cv
	o5 = bq
	o6 = aQ
	o7 = dE
	goto af
ag:
	xJ = *(*int32)(unsafe.Add(a, uint32(br)))
	cy = oU + gN
	oW = 24
	xK = *(*int32)(unsafe.Add(a, uint32(oV+oW)))
	*(*int32)(unsafe.Add(a, uint32(cy+oW))) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = xL + 36
	*(*int32)(unsafe.Add(a, uint32(cy+28))) = 9
	*(*int32)(unsafe.Add(a, uint32(cy+32))) = bq
	oX = 2
	*(*int32)(unsafe.Add(a, uint32(cy+16))) = br + xJ<<(uint(oX)%32)
	xM = *(*int32)(unsafe.Add(a, uint32(br)))
	Q = br + xM<<(uint(oX)%32)
	Y = cv
	Z = gN
	aa = cy
	W = oq
	ab = or
	goto f
dg:
	xF = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gV = xG + 36
	if gV <= xF {
		gX = 0
		goto dh
	}
	gW = l0 + 104
	xH = *(*int32)(unsafe.Add(a, uint32(gW)))
	xI = base.I32_div_s(gV, int32(4))
	oM = gV + xI + 1024
	oN = Fn2364(m, xH, oM)
	a = m.M
	if oN != 0 {
		goto di
	}
	oO = *(*int32)(unsafe.Add(a, uint32(gW)))
	if oO == 0 {
		goto dj
	}
	Fn2365(m, oO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
dj:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oP
	oQ = oP
	oR = -9
dk:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oQ
	gX = oR
dh:
	if gX < 0 {
		D = gX
		goto c
	}
	oS = *(*int32)(unsafe.Add(a, uint32(L)))
	if bq == -1 {
		goto dl
	}
	oT = oS + bq
dm:
	oU = oS
	oV = oT
	goto ag
ah:
	ow = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if gO < ow {
		goto dn
	}
	bO = ot
	ox = gO
do:
	if uint32(K) <= uint32(bO) {
		goto dp
	}
	xs = *(*int32)(unsafe.Add(a, uint32(au+4)))
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	if xs == xt {
		goto dq
	}
dp:
	gP = ox + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gP
	if ow <= gP {
		bO = bO + -2
		ox = gP
		goto do
	}
dn:
	gQ = 0
	oy = 1
	xu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if xu == gQ {
		g = dF
		h = cw
		i = bs
		j = au
		k = dG
		l = oy
		n = gQ
		goto a
	}
	oz = *(*int32)(unsafe.Add(a, uint32(au+8)))
	if oz <= -1 {
		g = dF
		h = cw
		i = bs
		j = au
		k = dG
		l = oy
		n = gQ
		goto a
	}
	o2 = dF
	o3 = oz
	o4 = cw
	o5 = bs
	o6 = au
	o7 = dG
	goto af
dr:
	os = 4
	xq = *(*int32)(unsafe.Add(a, uint32(oo+os)))
	*(*int32)(unsafe.Add(a, uint32(bp+os))) = xq
	xr = *(*int32)(unsafe.Add(a, uint32(bp)))
	dF = e
	ot = ct
	cw = f
	bs = d
	au = bp
	bt = q
	gO = xr
	dG = b
	ou = gH
	ov = dB
	goto ah
ai:
	xn = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if op < xn {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gM
	*(*int32)(unsafe.Add(a, uint32(aQ+20))) = gM
	*(*int32)(unsafe.Add(a, uint32(aQ+16))) = br
	xo = *(*int32)(unsafe.Add(a, uint32(ao)))
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(xo-gN) < 36 {
		goto dg
	}
	xp = *(*int32)(unsafe.Add(a, uint32(L)))
	oU = xp
	oV = aQ
	goto ag
L:
	gI = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = gI
	w9 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = w9
	xa = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if xa == 0 {
		bp = ay
		goto aj
	}
	if gI < 0 {
		bp = ay
		goto aj
	}
	cu = gI<<2 + 4
	xb = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dC = l0 + 112
	xc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if uint32(cu) <= uint32(xb-xc) {
		om = ay
		on = n9
		goto ds
	}
	xd = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xe = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gJ = xe + cu
	if gJ <= xd {
		gL = 0
		goto dt
	}
	gK = l0 + 104
	xf = *(*int32)(unsafe.Add(a, uint32(gK)))
	xg = base.I32_div_s(gJ, int32(4))
	oe = gJ + xg + 1024
	of = Fn2364(m, xf, oe)
	a = m.M
	if of != 0 {
		goto du
	}
	og = *(*int32)(unsafe.Add(a, uint32(gK)))
	if og == 0 {
		goto dv
	}
	Fn2365(m, og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
dv:
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oh
	oi = oh
	oj = -9
dw:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oi
	gL = oj
dt:
	if gL < 0 {
		D = gL
		goto c
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto dx
	}
	ol = ok + d
dy:
	om = ol
	on = ok
ds:
	if cu == 0 {
		goto dz
	}
	xh = *(*int32)(unsafe.Add(a, uint32(dC)))
	xi = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, on+xh, xi, cu)
dz:
	xj = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = xj + cu
	bp = om
aj:
	xk = *(*int32)(unsafe.Add(a, uint32(q)))
	oo = q + xk<<2
	xl = *(*int32)(unsafe.Add(a, uint32(oo)))
	if xl == 16 {
		goto dr
	}
	xm = *(*int32)(unsafe.Add(a, uint32(bp)))
	dD = e
	gM = ct
	cv = f
	bq = d
	aQ = bp
	br = q
	op = xm
	dE = b
	oq = gH
	or = dB
	goto ai
ak:
	g = ob
	h = f
	i = d
	j = oc
	k = od
	l = 0
	n = 1
	goto a
dA:
	n8 = 1
	w0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if w0 <= (K-b)>>(uint(n8)%32) {
		goto dB
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = n8
	n = 0
	goto a
al:
	n6 = 0
	gF = 1
	wY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if wY == n6 {
		g = dx
		h = dy
		i = dz
		j = cr
		k = dA
		l = gF
		n = n6
		goto a
	}
	gG = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(cr+8)))
	if n7 < gG {
		g = dx
		h = dy
		i = dz
		j = cr
		k = dA
		l = gF
		n = gG
		goto a
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = wZ - n7<<2 + -4
	g = dx
	h = dy
	i = dz
	j = cr
	k = dA
	l = gF
	n = gG
	goto a
C:
	nT = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if nT == 2147483647 {
		goto dC
	}
	wN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if nT < wN {
		dx = du
		dy = cp
		dz = bo
		cr = aO
		dA = bN
		goto al
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN
	*(*int32)(unsafe.Add(a, uint32(aO+20))) = bN
	*(*int32)(unsafe.Add(a, uint32(aO+16))) = aP
	wO = *(*int32)(unsafe.Add(a, uint32(ao)))
	gB = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(wO-gB) < 36 {
		goto dD
	}
	wP = *(*int32)(unsafe.Add(a, uint32(L)))
	n2 = wP
	n3 = aO
dE:
	wU = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = n2 + gB
	n4 = 24
	wV = *(*int32)(unsafe.Add(a, uint32(n3+n4)))
	*(*int32)(unsafe.Add(a, uint32(cq+n4))) = wV
	wW = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = wW + 36
	*(*int32)(unsafe.Add(a, uint32(cq+28))) = 10
	*(*int32)(unsafe.Add(a, uint32(cq+32))) = bo
	n5 = 2
	*(*int32)(unsafe.Add(a, uint32(cq+16))) = aP + wU<<(uint(n5)%32)
	wX = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aP + wX<<(uint(n5)%32)
	Y = cp
	Z = gB
	aa = cq
	W = dv
	ab = dw
	goto f
M:
	gw = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = gw
	wB = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if wC == 0 {
		du = e
		cp = f
		bo = d
		aO = at
		aP = q
		bN = aL
		dv = bM
		dw = dt
		goto C
	}
	if gw < 0 {
		du = e
		cp = f
		bo = d
		aO = at
		aP = q
		bN = aL
		dv = bM
		dw = dt
		goto C
	}
	co = gw<<2 + 4
	wD = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wE = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(wD-wE) < uint32(co) {
		goto dF
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	nR = at
	nS = wF
dG:
	gA = l0 + 112
	if co == 0 {
		goto dH
	}
	wK = *(*int32)(unsafe.Add(a, uint32(gA)))
	wL = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, nS+wK, wL, co)
dH:
	wM = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = wM + co
	du = e
	cp = f
	bo = d
	aO = nR
	aP = q
	bN = aL
	dv = bM
	dw = dt
	goto C
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	ob = aM
	oc = aN
	od = ax
	goto ak
dI:
	bM = 1
	gt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if gt <= (K-b)>>(uint(bM)%32) {
		goto dJ
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = bM
	n = 0
	goto a
dK:
	nH = 1
	wi = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(b+wi<<(uint(nH)%32)) <= uint32(K) {
		goto dL
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = nH
	n = 0
	goto a
dM:
	cj = c + 4
	nq = l0 + 124
	gm = *(*int32)(unsafe.Add(a, uint32(nq)))
	if gm == 0 {
		goto dN
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(gm+20)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = v2
	bL = gm
dO:
	ns = l0 + 120
	gn = *(*int32)(unsafe.Add(a, uint32(ns)))
	if gn == 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(gn+16))) = bL
dP:
	*(*int32)(unsafe.Add(a, uint32(bL+20))) = gn
	*(*int32)(unsafe.Add(a, uint32(bL+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ns))) = bL
	dr = bL
dQ:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dr
	if dr == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = -1
	v3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(v3+4))) = q
	v4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	nt = l0 + 116
	v5 = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(v4+12))) = v5
	v6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(v6+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	v7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(nt))) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	gp = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(v8-gp) < 36 {
		goto dR
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	nC = v9
	nD = c
dS:
	we = *(*int32)(unsafe.Add(a, uint32(q)))
	ck = nC + gp
	nE = 24
	wf = *(*int32)(unsafe.Add(a, uint32(nD+nE)))
	*(*int32)(unsafe.Add(a, uint32(ck+nE))) = wf
	nF = l0 + 112
	wg = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = wg + 36
	*(*int32)(unsafe.Add(a, uint32(ck+28))) = 7
	*(*int32)(unsafe.Add(a, uint32(ck+32))) = d
	nG = 2
	*(*int32)(unsafe.Add(a, uint32(ck+16))) = q + we<<(uint(nG)%32)
	wh = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = q + wh<<(uint(nG)%32)
	Y = f
	Z = gp
	aa = ck
	W = p
	ab = N
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(bK+20))) = gg
	*(*int32)(unsafe.Add(a, uint32(bK+16))) = cf
	vT = *(*int32)(unsafe.Add(a, uint32(gf+12)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = vT
	vU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(vU-cg) < 36 {
		goto dT
	}
	vV = *(*int32)(unsafe.Add(a, uint32(L)))
	nn = vV
	no = bK
dU:
	ci = nn + cg
	*(*int32)(unsafe.Add(a, uint32(ci+16))) = cf
	np = 24
	v0 = *(*int32)(unsafe.Add(a, uint32(no+np)))
	*(*int32)(unsafe.Add(a, uint32(ci+np))) = v0
	*(*int32)(unsafe.Add(a, uint32(ci+32))) = ch
	*(*int32)(unsafe.Add(a, uint32(ci+28))) = 3
	v1 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = v1 + 36
	Q = cf
	Y = ge
	Z = cg
	aa = ci
	W = gh
	ab = gi
	goto f
dV:
	mm = c + 4
	mn = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mn
	if mn != 0 {
		goto dW
	}
	return -2
dX:
	lE = c + 4
	lF = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lF
	if lF != 0 {
		goto dY
	}
	return -2
O:
	lC = dl + 4
	ut = *(*int32)(unsafe.Add(a, uint32(lC)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut+12)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = uu
	fB = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = fB + 20
	dn = *(*int32)(unsafe.Add(a, uint32(lD)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+16)))
	if fC == 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fC+20))) = dn
d0:
	if dn == 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dn+16))) = fC
d1:
	uv = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = uv
	*(*int32)(unsafe.Add(a, uint32(bx))) = fB
	uw = *(*int32)(unsafe.Add(a, uint32(dm)))
	ux = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = dm + uw<<2 + 4
	w = fx
	x = fy
	y = dl
	z = ux
	A = fz
	B = fA
	goto b
am:
	ld = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	if lb < ld {
		goto an
	}
	if ld == 2147483647 {
		goto an
	}
	fx = dh
	fy = bG
	dl = aY
	dm = bH
	fz = di
	fA = dj
	goto O
ao:
	t4 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if t4 <= fh {
		bG = fj
		lb = fh
		dh = fi
		aY = de
		bH = b4
		di = fk
		dj = fl
		lc = 0
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(de+20))) = k2
	*(*int32)(unsafe.Add(a, uint32(de+16))) = b4
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	t5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 35 < uint32(t5-df) {
		k9 = df
		goto d2
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	t7 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fm = t7 + 36
	if fm <= t6 {
		fo = 0
		goto d3
	}
	fn = l0 + 104
	t8 = *(*int32)(unsafe.Add(a, uint32(fn)))
	t9 = base.I32_div_s(fm, int32(4))
	k3 = fm + t9 + 1024
	k4 = Fn2364(m, t8, k3)
	a = m.M
	if k4 != 0 {
		goto d4
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if k5 == 0 {
		goto d5
	}
	Fn2365(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
d5:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = k6
	k7 = k6
	k8 = -9
d6:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = k7
	fo = k8
d3:
	if fo < 0 {
		D = fo
		goto c
	}
	ua = *(*int32)(unsafe.Add(a, uint32(r)))
	k9 = ua
d2:
	*(*int32)(unsafe.Add(a, uint32(r))) = k9 + 36
	ub = *(*int32)(unsafe.Add(a, uint32(L)))
	dg = ub + df
	*(*int32)(unsafe.Add(a, uint32(dg+32))) = fj
	*(*int64)(unsafe.Add(a, uint32(dg+24))) = 60129542144
	la = b4 + 12
	*(*int32)(unsafe.Add(a, uint32(dg+16))) = la
	Q = la
	Y = fi
	Z = df
	aa = dg
	W = fk
	ab = fl
	goto f
d7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	b3 = c + 4
	kY = l0 + 124
	ff = *(*int32)(unsafe.Add(a, uint32(kY)))
	if ff == 0 {
		goto d8
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ff+20)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = tY
	bF = ff
d9:
	k0 = l0 + 120
	fg = *(*int32)(unsafe.Add(a, uint32(k0)))
	if fg == 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(fg+16))) = bF
ea:
	*(*int32)(unsafe.Add(a, uint32(bF+20))) = fg
	*(*int32)(unsafe.Add(a, uint32(bF+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k0))) = bF
	dc = bF
eb:
	*(*int32)(unsafe.Add(a, uint32(b3))) = dc
	if dc == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = -1
	dd = 0
	tZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(tZ+4))) = dd
	t0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	k1 = l0 + 116
	t1 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(t0+12))) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(t2+8))) = dd
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	t3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = t3
	fh = dd
	fi = f
	fj = d
	de = c
	b4 = q
	k2 = b
	fk = p
	fl = N
	goto ao
ec:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	kP = l0 + 112
	da = *(*int32)(unsafe.Add(a, uint32(kP)))
	tR = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(tR-da) {
		kW = da
		goto ed
	}
	tS = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tT = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fc = tT + 36
	if fc <= tS {
		fe = 0
		goto ee
	}
	fd = l0 + 104
	tU = *(*int32)(unsafe.Add(a, uint32(fd)))
	tV = base.I32_div_s(fc, int32(4))
	kQ = fc + tV + 1024
	kR = Fn2364(m, tU, kQ)
	a = m.M
	if kR != 0 {
		goto ef
	}
	kS = *(*int32)(unsafe.Add(a, uint32(fd)))
	if kS == 0 {
		goto eg
	}
	Fn2365(m, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
eg:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = kT
	kU = kT
	kV = -9
eh:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = kU
	fe = kV
ee:
	if fe < 0 {
		D = fe
		goto c
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	kW = tW
ed:
	*(*int32)(unsafe.Add(a, uint32(kP))) = kW + 36
	tX = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	db = tX + da
	*(*int32)(unsafe.Add(a, uint32(db+32))) = d
	*(*int64)(unsafe.Add(a, uint32(db+24))) = 68719476736
	kX = e + 8
	*(*int32)(unsafe.Add(a, uint32(db+16))) = kX
	Q = kX
	Y = f
	Z = da
	aa = db
	W = p
	ab = N
	goto f
ei:
	aX = 1
	bl = 0
	tM = *(*int32)(unsafe.Add(a, uint32(q)))
	kJ = tM << (uint(aX) % 32)
	tN = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if tN <= kJ {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aX
		n = bl
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	kK = tO + kJ<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if c8 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aX
		n = bl
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(kK+4)))
	if c9 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aX
		n = bl
		goto a
	}
	if uint32(c9) < uint32(c8) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aX
		n = bl
		goto a
	}
	if uint32(c9) <= uint32(c8) {
		kO = b
		goto ej
	}
	fb = c8
	bE = b
ek:
	if uint32(K) <= uint32(bE) {
		g = e
		h = f
		i = d
		j = c
		k = bE
		l = aX
		n = bl
		goto a
	}
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	if tP != tQ {
		g = e
		h = f
		i = d
		j = c
		k = bE
		l = aX
		n = bl
		goto a
	}
	kL = 2
	kM = bE + kL
	kN = fb + kL
	if uint32(kN) < uint32(c9) {
		fb = kN
		bE = kM
		goto ek
	}
	kO = kM
ej:
	v = e + 8
	w = f
	x = d
	y = c
	z = kO
	A = aX
	B = bl
	goto b
el:
	aW = 1
	bk = 0
	tH = *(*int32)(unsafe.Add(a, uint32(q)))
	kB = tH << (uint(aW) % 32)
	tI = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if tI <= kB {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aW
		n = bk
		goto a
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	kC = tJ + kB<<2
	c6 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if c6 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aW
		n = bk
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(kC+4)))
	if c7 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aW
		n = bk
		goto a
	}
	if uint32(c7) < uint32(c6) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aW
		n = bk
		goto a
	}
	if uint32(c7) <= uint32(c6) {
		kI = b
		goto em
	}
	e8 = c6
	bD = b
en:
	if uint32(K) <= uint32(bD) {
		g = e
		h = f
		i = d
		j = c
		k = bD
		l = aW
		n = bk
		goto a
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if 127 < uint32(e9) {
		kD = e9
		goto eo
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[14]))))
	kD = tK
eo:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	if 127 < uint32(fa) {
		kE = fa
		goto ep
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[14]))))
	kE = tL
ep:
	if kD != kE {
		g = e
		h = f
		i = d
		j = c
		k = bD
		l = aW
		n = bk
		goto a
	}
	kF = 2
	kG = bD + kF
	kH = e8 + kF
	if uint32(kH) < uint32(c7) {
		e8 = kH
		bD = kG
		goto en
	}
	kI = kG
em:
	v = e + 8
	w = f
	x = d
	y = c
	z = kI
	A = aW
	B = bk
	goto b
eq:
	aV = 1
	bj = 0
	tw = *(*int32)(unsafe.Add(a, uint32(q)))
	kn = tw << (uint(aV) % 32)
	tx = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if tx <= kn {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aV
		n = bj
		goto a
	}
	ty = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ko = ty + kn<<2
	c2 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if c2 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aV
		n = bj
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ko+4)))
	if c3 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aV
		n = bj
		goto a
	}
	if uint32(c3) < uint32(c2) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aV
		n = bj
		goto a
	}
	if uint32(c3) <= uint32(c2) {
		kA = b
		goto er
	}
	e7 = c2
	bC = b
es:
	if uint32(K) <= uint32(bC) {
		g = e
		h = f
		i = d
		j = c
		k = bC
		l = aV
		n = bj
		goto a
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if 1114111 < uint32(c4) {
		kp = 0
		goto et
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c4)>>6)&67108862)+uint32(_consts[7]))))
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(tz<<8|c4&127<<1)+uint32(_consts[8]))))
	kp = tA
et:
	kq = kp << 4
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[20])))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[21]))))
	if tB&64 == 0 {
		goto eu
	}
	tC = *(*int32)(unsafe.Add(a, uint32(kr&65535<<2)+uint32(_consts[22])))
	ks = tC
ev:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(e7))))
	if 1114111 < uint32(c5) {
		kt = 0
		goto ew
	}
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c5)>>6)&67108862)+uint32(_consts[7]))))
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(tD<<8|c5&127<<1)+uint32(_consts[8]))))
	kt = tE
ew:
	ku = kt << 4
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[20])))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[21]))))
	if tF&64 == 0 {
		goto ex
	}
	tG = *(*int32)(unsafe.Add(a, uint32(kv&65535<<2)+uint32(_consts[22])))
	kw = tG
ey:
	if ks != kw {
		g = e
		h = f
		i = d
		j = c
		k = bC
		l = aV
		n = bj
		goto a
	}
	kx = 2
	ky = bC + kx
	kz = e7 + kx
	if uint32(kz) < uint32(c3) {
		e7 = kz
		bC = ky
		goto es
	}
	kA = ky
er:
	v = e + 8
	w = f
	x = d
	y = c
	z = kA
	A = aV
	B = bj
	goto b
ez:
	aU = 1
	bi = 0
	tt = *(*int32)(unsafe.Add(a, uint32(q)))
	kd = tt << (uint(aU) % 32)
	tu = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if tu <= kd {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aU
		n = bi
		goto a
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ke = tv + kd<<2
	c0 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if c0 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aU
		n = bi
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ke+4)))
	if c1 == 0 {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aU
		n = bi
		goto a
	}
	if uint32(c1) < uint32(c0) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = aU
		n = bi
		goto a
	}
	if uint32(c1) <= uint32(c0) {
		km = b
		goto eA
	}
	e6 = c0
	bB = b
eB:
	if uint32(K) <= uint32(bB) {
		g = e
		h = f
		i = d
		j = c
		k = bB
		l = aU
		n = bi
		goto a
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if 255 < uint32(b1) {
		kg = b1
		goto eC
	}
	if uint32(b1+-65) < 26 {
		goto eD
	}
	kf = b1
eE:
	kg = kf
eC:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if 255 < uint32(b2) {
		ki = b2
		goto eF
	}
	if uint32(b2+-65) < 26 {
		goto eG
	}
	kh = b2
eH:
	ki = kh
eF:
	if kg != ki {
		g = e
		h = f
		i = d
		j = c
		k = bB
		l = aU
		n = bi
		goto a
	}
	kj = 2
	kk = bB + kj
	kl = e6 + kj
	if uint32(kl) < uint32(c1) {
		e6 = kl
		bB = kk
		goto eB
	}
	km = kk
eA:
	v = e + 8
	w = f
	x = d
	y = c
	z = km
	A = aU
	B = bi
	goto b
eI:
	to = *(*int32)(unsafe.Add(a, uint32(q)))
	j9 = to << 1
	tp = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if j9 < tp {
		goto eJ
	}
	tq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = q + tq<<2
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
eK:
	e2 = 1
	tg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(jZ) <= uint32((b-tg)>>(uint(e2)%32)) {
		goto eL
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = e2
	n = 0
	goto a
ap:
	tf = *(*int32)(unsafe.Add(a, uint32(e1)))
	v = e1 + tf<<2
	w = jT
	x = jU
	y = jV
	z = jW
	A = jX
	B = jY
	goto b
eM:
	sX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	jz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32((b-sX)>>1) < uint32(jz) {
		jT = f
		jU = d
		jV = c
		e1 = q
		jW = b
		jX = p
		jY = N
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - jz<<1
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = eQ
	sY = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = sY
	eR = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	eS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	sZ = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if sZ == 0 {
		bA = eS
		cW = c
		eX = eR
		goto aq
	}
	if eQ < 0 {
		bA = eS
		cW = c
		eX = eR
		goto aq
	}
	b0 = eQ<<2 + 4
	if uint32(eR-eS) < uint32(b0) {
		goto eN
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	jI = s0
	jJ = c
eO:
	eW = l0 + 112
	if b0 == 0 {
		goto eP
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(eW)))
	s6 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, jI+s5, s6, b0)
eP:
	s7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	jK = s7 + b0
	*(*int32)(unsafe.Add(a, uint32(eW))) = jK
	s8 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	bA = jK
	cW = jJ
	eX = s8
aq:
	*(*int32)(unsafe.Add(a, uint32(cW+20))) = b
	*(*int32)(unsafe.Add(a, uint32(cW+16))) = q
	if 35 < uint32(eX-bA) {
		jR = bA
		goto eQ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	ta = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eY = ta + 36
	if eY <= s9 {
		e0 = 0
		goto eR
	}
	eZ = l0 + 104
	tb = *(*int32)(unsafe.Add(a, uint32(eZ)))
	tc = base.I32_div_s(eY, int32(4))
	jL = eY + tc + 1024
	jM = Fn2364(m, tb, jL)
	a = m.M
	if jM != 0 {
		goto eS
	}
	jN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if jN == 0 {
		goto eT
	}
	Fn2365(m, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
eT:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = jO
	jP = jO
	jQ = -9
eU:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = jP
	e0 = jQ
eR:
	if e0 < 0 {
		D = e0
		goto c
	}
	td = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	jR = td
eQ:
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = jR + 36
	te = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	cX = te + bA
	*(*int32)(unsafe.Add(a, uint32(cX+32))) = d
	*(*int64)(unsafe.Add(a, uint32(cX+24))) = 55834574848
	jS = e + 12
	*(*int32)(unsafe.Add(a, uint32(cX+16))) = jS
	Q = jS
	Y = f
	Z = bA
	aa = cX
	W = p
	ab = N
	goto f
a1:
	f = ac + 1
	if f&4095 != 0 {
		goto eV
	}
	q4 = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = bV + 12
	hN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if hN&16 == q4 {
		goto eW
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = q5 & -17
	Fn4219(m, bV)
	a = m.M
eW:
	if hN&8 == 0 {
		goto ar
	}
	q6 = Fn4282(m, bV)
	a = m.M
	if 0 <= q6 {
		goto ar
	}
	d9 = -1
as:
	if d9 != 0 {
		return -10
	}
eV:
	q = e + 4
	p = 1
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	switch N {
	case 0:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = N
		goto a
	case 1:
		goto eX
	case 2:
		goto bV
	case 3:
		goto bW
	case 4:
		goto eK
	case 5:
		goto eM
	case 6:
		goto eY
	case 7:
		goto db
	case 8:
		goto bU
	default:
		D = -1
		goto c
	case 11:
		goto ei
	case 12:
		goto eI
	case 13:
		goto bY
	case 14, 15:
		goto c9
	case 16:
		goto eZ
	case 17:
		goto e0
	case 18:
		goto dV
	case 19:
		goto dX
	case 20:
		goto e1
	case 23:
		goto dM
	case 24:
		goto dA
	case 26:
		goto dI
	case 27:
		goto ec
	case 28:
		goto d7
	case 29:
		goto dK
	case 30:
		goto el
	case 31:
		goto cv
	case 32:
		goto b8
	case 33:
		goto cj
	case 34:
		goto ez
	case 35:
		goto cT
	case 36:
		goto ce
	case 37:
		goto cp
	case 38:
		goto eq
	case 39:
		goto cG
	case 40:
		goto ca
	case 41:
		goto cl
	}
ar:
	q7 = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	q8 = Fn4829(m)
	a = m.M
	if q8 == 0 {
		goto at
	}
	q9 = Fn4809(m)
	a = m.M
	if q7 != q9 {
		goto at
	}
	ra = Fn6924(m, bV)
	a = m.M
	if !(0 <= ra) {
		d9 = -1
		goto as
	}
at:
	d9 = 0
	goto as
eY:
	aT = 0
	rr = *(*int32)(unsafe.Add(a, uint32(q)))
	switch rr {
	case 0, 2:
		goto bT
	case 1:
		goto bk
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto bl
	case 6:
		goto bn
	case 7:
		goto bo
	case 8:
		goto br
	case 9:
		goto bu
	case 10:
		goto bx
	case 11:
		goto bI
	default:
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
eX:
	rm = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if rm == 0 {
		aM = e
		aN = c
		ax = b
		goto h
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if rn == 0 {
		goto au
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == ro {
		goto au
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
e1:
	ec = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = ec
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(q)))
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if rk == rl {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = ec
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = ec
	goto b
eZ:
	eb = 0
	if uint32(K) <= uint32(b) {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = eb
		goto a
	}
	ri = *(*int32)(unsafe.Add(a, uint32(q)))
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ri != rj {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = eb
		goto a
	}
	v = e + 8
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = eb
	goto b
e0:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ&1 == 0 {
		goto e2
	}
	rb = base.I32_div_s(aJ, int32(2))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = rb + 1
e2:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aJ <= bf {
		goto e3
	}
	if aJ <= bf+1 {
		goto av
	}
	cN = (aJ + (bf ^ -1)) & 3
	if cN == 0 {
		goto e4
	}
	ea = bf<<2 + 4
	hO = cN
e5:
	rc = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(rc+ea))) = 0
	hP = hO + -1
	if hP != 0 {
		ea = ea + 4
		hO = hP
		goto e5
	}
e4:
	if uint32(aJ-bf+-2) < 3 {
		goto av
	}
	hQ = 2
	cO = cN << (uint(hQ) % 32)
	by = bf << (uint(hQ) % 32)
	hR = bf + cN - aJ + 1
e6:
	cP = l0 + 100
	rd = *(*int32)(unsafe.Add(a, uint32(cP)))
	hS = 4
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(rd+cO+by+hS))) = cQ
	re = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(re+cO+by+8))) = cQ
	rf = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(rf+cO+by+12))) = cQ
	rg = *(*int32)(unsafe.Add(a, uint32(cP)))
	hT = 16
	*(*int32)(unsafe.Add(a, uint32(rg+cO+by+hT))) = cQ
	hU = hR + hS
	if hU != 0 {
		by = by + hT
		hR = hU
		goto e6
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = aJ
e3:
	rh = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	*(*int32)(unsafe.Add(a, uint32(rh+aJ<<2))) = b
	v = e + 8
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
au:
	rp = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if rp == 0 {
		aM = e
		aN = c
		ax = b
		goto h
	}
	rq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != rq {
		aM = e
		aN = c
		ax = b
		goto h
	}
	g = e
	h = f
	i = d
	j = c
	k = b
	l = p
	n = 0
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = ac
	jy = jx
	goto bj
e7:
	jx = F
	goto W
e:
	jv = H + -36
	*(*int32)(unsafe.Add(a, uint32(r))) = jv
	sW = *(*int32)(unsafe.Add(a, uint32(o+28)))
	jw = *(*int32)(unsafe.Add(a, uint32(o+32)))
	if jw != -1 {
		u = G
		s = jv
		X = jw
		hX = sW
		t = I
		E = J
		ah = F
		goto a2
	}
	goto e7
q:
	G = u
	H = bg
	I = bh
	J = 1
	F = 0
	goto e
e8:
	sT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	sU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sU + -1
	sV = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = sV
	bg = s
	bh = t
	goto q
e9:
	sS = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = sS
	bg = s
	bh = t
	goto q
fa:
	sP = *(*int32)(unsafe.Add(a, uint32(o+4)))
	sQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sQ + -1
	sR = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = sR
	bg = s
	bh = t
	goto q
fb:
	sN = *(*int32)(unsafe.Add(a, uint32(jj)))
	sO = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sO + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = sw
	bg = eK
	bh = t
	goto q
fc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eL
	jt = o + 4
	sK = *(*int32)(unsafe.Add(a, uint32(jt)))
	sL = *(*int32)(unsafe.Add(a, uint32(sK+12)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = sL
	eO = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = eO + 20
	cV = *(*int32)(unsafe.Add(a, uint32(ju)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+16)))
	if eP == 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eP+20))) = cV
fe:
	if cV == 0 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(cV+16))) = eP
ff:
	sM = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = sM
	*(*int32)(unsafe.Add(a, uint32(bx))) = eO
	bg = s
	bh = eL
	goto q
fg:
	js = *(*int32)(unsafe.Add(a, uint32(o+16)))
	sI = *(*int32)(unsafe.Add(a, uint32(js)))
	sJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = js + sI<<2
	w = ac
	x = X
	y = o
	z = sJ
	A = E
	B = ah
	goto b
be:
	if E&1 != 0 {
		bg = s
		bh = t
		goto q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(o+16)))
	sG = *(*int32)(unsafe.Add(a, uint32(jr)))
	sH = *(*int32)(unsafe.Add(a, uint32(o+20)))
	v = jr + sG<<2
	w = ac
	x = X
	y = o
	z = sH
	A = E
	B = ah
	goto b
bi:
	if E&1 == 0 {
		goto fg
	}
	sF = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = sF
	bg = s
	bh = t
	goto q
a9:
	jp = o + 4
	sC = *(*int32)(unsafe.Add(a, uint32(jp)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC+12)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = sD
	eM = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = eM + 20
	cU = *(*int32)(unsafe.Add(a, uint32(jq)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+16)))
	if eN == 0 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eN+20))) = cU
fi:
	if cU == 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(cU+16))) = eN
fj:
	sE = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = sE
	*(*int32)(unsafe.Add(a, uint32(bx))) = eM
	G = u
	H = s
	I = t
	J = E
	F = (E ^ -1) & 1
	goto e
bg:
	eL = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if E&1 != 0 {
		goto fc
	}
	sA = *(*int32)(unsafe.Add(a, uint32(o)))
	jo = sA + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = jo
	sB = *(*int32)(unsafe.Add(a, uint32(o+16)))
	fh = jo
	fi = ac
	fj = X
	de = o
	b4 = sB
	k2 = eL
	fk = E
	fl = ah
	goto ao
a6:
	jn = 1
	if E&jn != 0 {
		goto fa
	}
	G = u
	H = s
	I = t
	J = 0
	F = jn
	goto e
a3:
	jm = 1
	if E&jm != 0 {
		goto e8
	}
	G = u
	H = s
	I = t
	J = 0
	F = jm
	goto e
a8:
	sw = *(*int32)(unsafe.Add(a, uint32(o+20)))
	jj = o + 4
	sx = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = -4
	sy = *(*int32)(unsafe.Add(a, uint32(aw+s+jk)))
	*(*int32)(unsafe.Add(a, uint32(sx+8))) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(r)))
	eK = sz + jk
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	jl = 1
	if E&jl != 0 {
		goto fb
	}
	G = u
	H = eK
	I = t
	J = 0
	F = jl
	goto e
a5:
	sv = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = sv
	ji = 1
	if E&ji != 0 {
		goto e9
	}
	G = u
	H = s
	I = t
	J = 0
	F = ji
	goto e
bf:
	jd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto fk
	}
	eH = 1
	if jd != 0 {
		goto fl
	}
	G = u
	H = s
	I = t
	J = eH
	F = 0
	goto e
bh:
	i7 = o + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	i9 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if E&1 != 0 {
		goto fm
	}
	if bZ < 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = s - bZ<<2 + -4
fn:
	sm = *(*int32)(unsafe.Add(a, uint32(o)))
	ja = sm + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ja
	bG = X
	lb = ja
	dh = ac
	aY = o
	bH = i9
	di = E
	dj = ah
	lc = i8
	goto am
a7:
	iA = *(*int32)(unsafe.Add(a, uint32(ad)))
	iB = o + 4
	rS = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = rS
	if E&1 != 0 {
		goto fo
	}
	er = 1
	if iA != 0 {
		goto fp
	}
	G = u
	H = s
	I = t
	J = 0
	F = er
	goto e
a4:
	cS = *(*int32)(unsafe.Add(a, uint32(o+20)))
	em = *(*int32)(unsafe.Add(a, uint32(o+16)))
	en = o + 4
	rI = *(*int32)(unsafe.Add(a, uint32(en)))
	ir = -4
	rJ = *(*int32)(unsafe.Add(a, uint32(aw+s+ir)))
	*(*int32)(unsafe.Add(a, uint32(rI+8))) = rJ
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	cT = is + ir
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if E&1 != 0 {
		goto fq
	}
	eo = 0
	it = 1
	iu = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if iu < eo {
		G = em
		H = cT
		I = cS
		J = eo
		F = it
		goto e
	}
	G = em
	H = is - iu<<2 + -8
	I = cS
	J = eo
	F = it
	goto e
bc:
	ij = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto fr
	}
	ej = 1
	if ij != 0 {
		goto fs
	}
	G = u
	H = s
	I = t
	J = 0
	F = ej
	goto e
bb:
	ib = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto ft
	}
	eh = 1
	if ib != 0 {
		goto fu
	}
	G = u
	H = s
	I = t
	J = 0
	F = eh
	goto e
ba:
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto fv
	}
	ef = 1
	if h4 != 0 {
		goto fw
	}
	G = u
	H = s
	I = t
	J = 0
	F = ef
	goto e
bd:
	hY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if E&1 != 0 {
		goto fx
	}
	ed = 1
	if hY != 0 {
		goto fy
	}
	G = u
	H = s
	I = t
	J = 0
	F = ed
	goto e
fx:
	ru = *(*int32)(unsafe.Add(a, uint32(o+20)))
	rv = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if hY == 0 {
		goto P
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if h1 < 0 {
		goto P
	}
	h2 = h1 << 2
	h3 = h2 + 4
	if h3 == 0 {
		goto P
	}
	rw = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rw, aw+s-h2+-4, h3)
P:
	Br = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Br
	pi = u
	pj = 1
	cA = ac
	bu = X
	aR = o
	pk = rv
	az = ru
	pl = E
	pm = ah
	goto ac
fy:
	ee = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if hZ < ee {
		G = u
		H = s
		I = t
		J = ee
		F = ed
		goto e
	}
	h0 = s - hZ<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	G = u
	H = h0
	I = t
	J = ee
	F = ed
	goto e
fv:
	rx = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ry = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if h4 == 0 {
		goto Q
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if h7 < 0 {
		goto Q
	}
	h8 = h7 << 2
	h9 = h8 + 4
	if h9 == 0 {
		goto Q
	}
	rz = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rz, aw+s-h8+-4, h9)
Q:
	Bs = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bs
	rA = *(*int32)(unsafe.Add(a, uint32(o)))
	ia = rA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ia
	dF = u
	ot = rx + -2
	cw = ac
	bs = X
	au = o
	bt = ry
	gO = ia
	dG = t
	ou = E
	ov = ah
	goto ah
fw:
	eg = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if h5 < eg {
		G = u
		H = s
		I = t
		J = eg
		F = ef
		goto e
	}
	h6 = s - h5<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = h6
	G = u
	H = h6
	I = t
	J = eg
	F = ef
	goto e
ft:
	rB = *(*int32)(unsafe.Add(a, uint32(o+20)))
	rC = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ib == 0 {
		goto R
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ie < 0 {
		goto R
	}
	ig = ie << 2
	ih = ig + 4
	if ih == 0 {
		goto R
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rD, aw+s-ig+-4, ih)
R:
	Bt = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bt
	rE = *(*int32)(unsafe.Add(a, uint32(o)))
	ii = rE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ii
	dD = u
	gM = rB + -2
	cv = ac
	bq = X
	aQ = o
	br = rC
	op = ii
	dE = t
	oq = E
	or = ah
	goto ai
fu:
	ei = 0
	ic = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ic < ei {
		G = u
		H = s
		I = t
		J = ei
		F = eh
		goto e
	}
	id = s - ic<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = id
	G = u
	H = id
	I = t
	J = ei
	F = eh
	goto e
fr:
	im = *(*int32)(unsafe.Add(a, uint32(o+20)))
	in = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ij == 0 {
		goto S
	}
	io = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if io < 0 {
		goto S
	}
	ip = io << 2
	iq = ip + 4
	if iq == 0 {
		goto S
	}
	rF = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rF, aw+s-ip+-4, iq)
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = im
	Bu = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bu
	el = Fn7687(m, l0, in+12, 1)
	a = m.M
	if el < 0 {
		D = el
		goto c
	}
	rG = *(*int32)(unsafe.Add(a, uint32(L)))
	cR = rG + X
	if el == 0 {
		dx = u
		dy = ac
		dz = X
		cr = cR
		dA = t
		goto al
	}
	rH = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = rH + 1
	du = u
	cp = ac
	bo = X
	aO = cR
	aP = in
	bN = im + 2
	dv = E
	dw = ah
	goto C
fs:
	ek = 0
	ik = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ik < ek {
		G = u
		H = s
		I = t
		J = ek
		F = ej
		goto e
	}
	il = s - ik<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = il
	G = u
	H = il
	I = t
	J = ek
	F = ej
	goto e
fq:
	iv = o + 8
	ep = *(*int32)(unsafe.Add(a, uint32(iv)))
	if ep < 0 {
		iy = cT
		iz = ep
		goto fz
	}
	iw = ep << 2
	eq = iw + 4
	if eq == 0 {
		goto fA
	}
	rK = *(*int32)(unsafe.Add(a, uint32(aH)))
	rL = *(*int32)(unsafe.Add(a, uint32(L)))
	base.MemoryCopy(m, rK, rL+cT-iw+-4, eq)
fA:
	rM = *(*int32)(unsafe.Add(a, uint32(r)))
	ix = rM - eq
	*(*int32)(unsafe.Add(a, uint32(r))) = ix
	rN = *(*int32)(unsafe.Add(a, uint32(iv)))
	iy = ix
	iz = rN
fz:
	*(*int32)(unsafe.Add(a, uint32(aI))) = iz
	rO = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(en)))
	rQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS
	rR = *(*int32)(unsafe.Add(a, uint32(en)))
	cf = em
	cg = iy
	ge = ac
	ch = X
	bK = o
	gf = rR
	gg = cS
	gh = E
	gi = ah
	goto N
fo:
	et = *(*int32)(unsafe.Add(a, uint32(o+20)))
	rT = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if iA == 0 {
		bz = s
		goto aw
	}
	iD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if iD < 0 {
		bz = s
		goto aw
	}
	iE = iD << 2
	eu = iE + 4
	if eu == 0 {
		goto fB
	}
	rU = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, rU, aw+s-iE+-4, eu)
fB:
	rV = *(*int32)(unsafe.Add(a, uint32(r)))
	iF = rV - eu
	*(*int32)(unsafe.Add(a, uint32(r))) = iF
	bz = iF
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = et
	iG = 8
	Bv = *(*int64)(unsafe.Add(a, uint32(o+iG)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bv
	ev = 0
	ew = 1
	iH = *(*int32)(unsafe.Add(a, uint32(o)))
	ex = *(*int32)(unsafe.Add(a, uint32(iB)))
	rW = *(*int32)(unsafe.Add(a, uint32(ex+4)))
	iI = *(*int32)(unsafe.Add(a, uint32(rW+iG)))
	if iH < iI {
		goto fC
	}
	if iI != 2147483647 {
		G = u
		H = bz
		I = t
		J = ew
		F = ev
		goto e
	}
fC:
	rX = *(*int32)(unsafe.Add(a, uint32(ex+8)))
	if et == rX {
		G = u
		H = bz
		I = t
		J = ew
		F = ev
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = iH
	rY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(rY-bz) < 4 {
		goto fD
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(L)))
	iQ = bz
	bW = o
	iR = rZ
fE:
	iS = 4
	iT = bW + iS
	r5 = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = 8
	r6 = *(*int32)(unsafe.Add(a, uint32(r5+iU)))
	*(*int32)(unsafe.Add(a, uint32(iR+iQ))) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(r)))
	bX = r7 + iS
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	*(*int32)(unsafe.Add(a, uint32(bW+20))) = et
	*(*int32)(unsafe.Add(a, uint32(bW+16))) = rT
	r8 = *(*int32)(unsafe.Add(a, uint32(iT)))
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r8+iU))) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(sa-bX) < 36 {
		goto fF
	}
	sb = *(*int32)(unsafe.Add(a, uint32(L)))
	i2 = sb
	eE = bW
	i3 = bX
fG:
	*(*int32)(unsafe.Add(a, uint32(r))) = i3 + 36
	eF = 4
	i4 = eE + eF
	sh = *(*int32)(unsafe.Add(a, uint32(i4)))
	bY = i2 + bX
	i5 = 24
	si = *(*int32)(unsafe.Add(a, uint32(eE+i5)))
	*(*int32)(unsafe.Add(a, uint32(bY+i5))) = si
	*(*int32)(unsafe.Add(a, uint32(bY+32))) = X
	*(*int32)(unsafe.Add(a, uint32(bY+28))) = 6
	sj = *(*int32)(unsafe.Add(a, uint32(sh+eF)))
	i6 = 12
	*(*int32)(unsafe.Add(a, uint32(bY+16))) = sj + i6
	sk = *(*int32)(unsafe.Add(a, uint32(i4)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk+eF)))
	Q = sl + i6
	Y = ac
	Z = bX
	aa = bY
	W = ew
	ab = ev
	goto f
fp:
	es = 0
	iC = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if iC < es {
		G = u
		H = s
		I = t
		J = es
		F = er
		goto e
	}
	G = u
	H = s - iC<<2 + -4
	I = t
	J = es
	F = er
	goto e
fD:
	r0 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ey = r1 + 4
	if ey <= r0 {
		eA = 0
		goto fH
	}
	ez = l0 + 104
	r2 = *(*int32)(unsafe.Add(a, uint32(ez)))
	r3 = base.I32_div_s(ey, int32(4))
	iJ = ey + r3 + 1024
	iK = Fn2364(m, r2, iJ)
	a = m.M
	if iK != 0 {
		goto fI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ez)))
	if iL == 0 {
		goto fJ
	}
	Fn2365(m, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fJ:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iM
	iN = iM
	iO = -9
fK:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iN
	eA = iO
fH:
	if eA < 0 {
		D = eA
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	r4 = *(*int32)(unsafe.Add(a, uint32(r)))
	iQ = r4
	bW = iP + X
	iR = iP
	goto fE
fI:
	*(*int32)(unsafe.Add(a, uint32(ez))) = iK
	iN = iJ
	iO = 0
	goto fK
fF:
	sc = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	sd = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eB = sd + 36
	if eB <= sc {
		eD = 0
		goto fL
	}
	eC = l0 + 104
	se = *(*int32)(unsafe.Add(a, uint32(eC)))
	sf = base.I32_div_s(eB, int32(4))
	iV = eB + sf + 1024
	iW = Fn2364(m, se, iV)
	a = m.M
	if iW != 0 {
		goto fM
	}
	iX = *(*int32)(unsafe.Add(a, uint32(eC)))
	if iX == 0 {
		goto fN
	}
	Fn2365(m, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fN:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = iY
	iZ = iY
	i0 = -9
fO:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = iZ
	eD = i0
fL:
	if eD < 0 {
		D = eD
		goto c
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(L)))
	sg = *(*int32)(unsafe.Add(a, uint32(r)))
	i2 = i1
	eE = i1 + X
	i3 = sg
	goto fG
fM:
	*(*int32)(unsafe.Add(a, uint32(eC))) = iW
	iZ = iV
	i0 = 0
	goto fO
fm:
	if bZ < 0 {
		jc = bZ
		goto fP
	}
	jb = bZ << 2
	eG = jb + 4
	if eG == 0 {
		goto fQ
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, sn, aw+s-jb+-4, eG)
fQ:
	so = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = so - eG
	sp = *(*int32)(unsafe.Add(a, uint32(i7)))
	jc = sp
fP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i8
	*(*int32)(unsafe.Add(a, uint32(aI))) = jc
	sq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = sq
	fx = ac
	fy = X
	dl = o
	dm = i9
	fz = E
	fA = ah
	goto O
fk:
	sr = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ss = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if jd == 0 {
		goto ax
	}
	jg = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if jg < 0 {
		goto ax
	}
	jh = jg << 2
	eJ = jh + 4
	if eJ == 0 {
		goto fR
	}
	st = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, st, aw+s-jh+-4, eJ)
fR:
	su = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = su - eJ
ax:
	Bw = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Bw
	jT = ac
	jU = X
	jV = o
	e1 = ss
	jW = sr
	jX = E
	jY = ah
	goto ap
fl:
	eI = 0
	je = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if je < eI {
		G = u
		H = s
		I = t
		J = eH
		F = eI
		goto e
	}
	jf = s - je<<2 + -4
	*(*int32)(unsafe.Add(a, uint32(r))) = jf
	G = u
	H = jf
	I = t
	J = eH
	F = eI
	goto e
fh:
	*(*int32)(unsafe.Add(a, uint32(d4))) = cU
	goto fi
fd:
	*(*int32)(unsafe.Add(a, uint32(d4))) = cV
	goto fe
eN:
	s1 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	s2 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eT = s2 + b0
	if eT <= s1 {
		eV = 0
		goto fS
	}
	eU = l0 + 104
	s3 = *(*int32)(unsafe.Add(a, uint32(eU)))
	s4 = base.I32_div_s(eT, int32(4))
	jA = eT + s4 + 1024
	jB = Fn2364(m, s3, jA)
	a = m.M
	if jB != 0 {
		goto fT
	}
	jC = *(*int32)(unsafe.Add(a, uint32(eU)))
	if jC == 0 {
		goto fU
	}
	Fn2365(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
fU:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = jD
	jE = jD
	jF = -9
fV:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = jE
	eV = jF
fS:
	if eV < 0 {
		D = eV
		goto c
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto fW
	}
	jH = jG + d
fX:
	jI = jG
	jJ = jH
	goto eO
fT:
	*(*int32)(unsafe.Add(a, uint32(eU))) = jB
	jE = jA
	jF = 0
	goto fV
fW:
	jH = c
	goto fX
eS:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jM
	jP = jL
	jQ = 0
	goto eU
eL:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - jZ<<1
	j0 = l0 + 112
	cY = *(*int32)(unsafe.Add(a, uint32(j0)))
	th = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if 35 < uint32(th-cY) {
		j7 = cY
		goto fY
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	tj = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	e3 = tj + 36
	if e3 <= ti {
		e5 = 0
		goto fZ
	}
	e4 = l0 + 104
	tk = *(*int32)(unsafe.Add(a, uint32(e4)))
	tl = base.I32_div_s(e3, int32(4))
	j1 = e3 + tl + 1024
	j2 = Fn2364(m, tk, j1)
	a = m.M
	if j2 != 0 {
		goto f0
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if j3 == 0 {
		goto f1
	}
	Fn2365(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
f1:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = j4
	j5 = j4
	j6 = -9
f2:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = j5
	e5 = j6
fZ:
	if e5 < 0 {
		D = e5
		goto c
	}
	tm = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	j7 = tm
fY:
	*(*int32)(unsafe.Add(a, uint32(j0))) = j7 + 36
	tn = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	cZ = tn + cY
	*(*int32)(unsafe.Add(a, uint32(cZ+32))) = d
	*(*int64)(unsafe.Add(a, uint32(cZ+24))) = 51539607552
	j8 = e + 12
	*(*int32)(unsafe.Add(a, uint32(cZ+16))) = j8
	Q = j8
	Y = f
	Z = cY
	aa = cZ
	W = e2
	ab = N
	goto f
f0:
	*(*int32)(unsafe.Add(a, uint32(e4))) = j2
	j5 = j1
	j6 = 0
	goto f2
eJ:
	tr = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	ka = tr + j9<<2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	if kb == 0 {
		goto ay
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ka+4)))
	if kc == 0 {
		goto ay
	}
	if uint32(kb) <= uint32(kc) {
		goto f3
	}
ay:
	ts = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = q + ts<<2
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
f3:
	v = e + 12
	w = f
	x = d
	y = c
	z = b
	A = p
	B = N
	goto b
eD:
	kf = b1 | 32
	goto eE
eG:
	kh = b2 | 32
	goto eH
eu:
	ks = kr + c4
	goto ev
ex:
	kw = kv + c5
	goto ey
ef:
	*(*int32)(unsafe.Add(a, uint32(fd))) = kR
	kU = kQ
	kV = 0
	goto eh
d8:
	kZ = Fn2362(m, 24)
	a = m.M
	if kZ != 0 {
		bF = kZ
		goto d9
	}
	dc = 0
	goto eb
d4:
	*(*int32)(unsafe.Add(a, uint32(fn))) = k4
	k7 = k3
	k8 = 0
	goto d6
an:
	le = *(*int32)(unsafe.Add(a, uint32(l0)))
	if le == lc {
		fx = dh
		fy = bG
		dl = aY
		dm = bH
		fz = di
		fA = dj
		goto O
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = fp
	uc = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = uc
	lf = *(*int32)(unsafe.Add(a, uint32(ao)))
	lg = *(*int32)(unsafe.Add(a, uint32(r)))
	if fp < 0 {
		ls = lf
		b6 = lg
		ft = aY
		lt = le
		goto f4
	}
	b5 = fp<<2 + 4
	if uint32(lf-lg) < uint32(b5) {
		goto f5
	}
	ud = *(*int32)(unsafe.Add(a, uint32(L)))
	lp = ud
	lq = aY
f6:
	if b5 == 0 {
		goto f7
	}
	ui = *(*int32)(unsafe.Add(a, uint32(r)))
	uj = *(*int32)(unsafe.Add(a, uint32(aH)))
	base.MemoryCopy(m, lp+ui, uj, b5)
f7:
	uk = *(*int32)(unsafe.Add(a, uint32(r)))
	lr = uk + b5
	*(*int32)(unsafe.Add(a, uint32(r))) = lr
	ul = *(*int32)(unsafe.Add(a, uint32(ao)))
	um = *(*int32)(unsafe.Add(a, uint32(l0)))
	ls = ul
	b6 = lr
	ft = lq
	lt = um
f4:
	*(*int32)(unsafe.Add(a, uint32(ft+20))) = lt
	*(*int32)(unsafe.Add(a, uint32(ft+16))) = bH
	if 35 < uint32(ls-b6) {
		lA = b6
		goto f8
	}
	un = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uo = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fu = uo + 36
	if fu <= un {
		fw = 0
		goto f9
	}
	fv = l0 + 104
	up = *(*int32)(unsafe.Add(a, uint32(fv)))
	uq = base.I32_div_s(fu, int32(4))
	lu = fu + uq + 1024
	lv = Fn2364(m, up, lu)
	a = m.M
	if lv != 0 {
		goto ga
	}
	lw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if lw == 0 {
		goto gb
	}
	Fn2365(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gb:
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lx
	ly = lx
	lz = -9
gc:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ly
	fw = lz
f9:
	if fw < 0 {
		D = fw
		goto c
	}
	ur = *(*int32)(unsafe.Add(a, uint32(r)))
	lA = ur
f8:
	*(*int32)(unsafe.Add(a, uint32(r))) = lA + 36
	us = *(*int32)(unsafe.Add(a, uint32(L)))
	dk = us + b6
	*(*int32)(unsafe.Add(a, uint32(dk+32))) = bG
	*(*int64)(unsafe.Add(a, uint32(dk+24))) = 64424509440
	lB = bH + 12
	*(*int32)(unsafe.Add(a, uint32(dk+16))) = lB
	Q = lB
	Y = dh
	Z = b6
	aa = dk
	W = di
	ab = dj
	goto f
f5:
	ue = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uf = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fq = uf + b5
	if fq <= ue {
		fs = 0
		goto gd
	}
	fr = l0 + 104
	ug = *(*int32)(unsafe.Add(a, uint32(fr)))
	uh = base.I32_div_s(fq, int32(4))
	lh = fq + uh + 1024
	li = Fn2364(m, ug, lh)
	a = m.M
	if li != 0 {
		goto ge
	}
	lj = *(*int32)(unsafe.Add(a, uint32(fr)))
	if lj == 0 {
		goto gf
	}
	Fn2365(m, lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gf:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lk
	ll = lk
	lm = -9
gg:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ll
	fs = lm
gd:
	if fs < 0 {
		D = fs
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(L)))
	if bG == -1 {
		goto gh
	}
	lo = ln + bG
gi:
	lp = ln
	lq = lo
	goto f6
ge:
	*(*int32)(unsafe.Add(a, uint32(fr))) = li
	ll = lh
	lm = 0
	goto gg
gh:
	lo = aY
	goto gi
ga:
	*(*int32)(unsafe.Add(a, uint32(fv))) = lv
	ly = lu
	lz = 0
	goto gc
dZ:
	*(*int32)(unsafe.Add(a, uint32(d4))) = dn
	goto d0
dY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	do = *(*int32)(unsafe.Add(a, uint32(lE)))
	uy = *(*int32)(unsafe.Add(a, uint32(do)))
	fD = uy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	lG = 4
	uz = *(*int32)(unsafe.Add(a, uint32(do+lG)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz+lG)))
	if uA <= fD {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fD
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	uB = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	fE = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(uB-fE) < 36 {
		goto gk
	}
	uC = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	lP = uC
	fI = c
gl:
	lQ = l0 + 112
	uH = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = uH + 36
	dp = 4
	lR = fI + dp
	uI = *(*int32)(unsafe.Add(a, uint32(lR)))
	b7 = lP + fE
	lS = 24
	uJ = *(*int32)(unsafe.Add(a, uint32(fI+lS)))
	*(*int32)(unsafe.Add(a, uint32(b7+lS))) = uJ
	*(*int32)(unsafe.Add(a, uint32(b7+32))) = d
	*(*int32)(unsafe.Add(a, uint32(b7+28))) = dp
	uK = *(*int32)(unsafe.Add(a, uint32(uI+dp)))
	lT = 12
	*(*int32)(unsafe.Add(a, uint32(b7+16))) = uK + lT
	uL = *(*int32)(unsafe.Add(a, uint32(lR)))
	uM = *(*int32)(unsafe.Add(a, uint32(uL+dp)))
	Q = uM + lT
	Y = f
	Z = fE
	aa = b7
	W = p
	ab = N
	goto f
gj:
	lU = 12
	lV = *(*int32)(unsafe.Add(a, uint32(do+lU)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = lV
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = fJ
	uN = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+lU))) = uN
	fK = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if lV == 0 {
		b9 = fK
		bI = c
		goto az
	}
	if fJ < 0 {
		b9 = fK
		bI = c
		goto az
	}
	b8 = fJ<<2 + 4
	uO = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(uO-fK) < uint32(b8) {
		goto gm
	}
	uP = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	l7 = uP
	l8 = c
gn:
	fO = l0 + 112
	if b8 == 0 {
		goto gp
	}
	uU = *(*int32)(unsafe.Add(a, uint32(fO)))
	uV = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, l7+uU, uV, b8)
gp:
	uW = *(*int32)(unsafe.Add(a, uint32(fO)))
	l9 = uW + b8
	*(*int32)(unsafe.Add(a, uint32(fO))) = l9
	b9 = l9
	bI = l8
az:
	*(*int32)(unsafe.Add(a, uint32(bI+20))) = b
	*(*int32)(unsafe.Add(a, uint32(bI+16))) = q
	uX = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(uX-b9) < 36 {
		goto gq
	}
	uY = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	mi = uY
	mj = bI
gr:
	ca = mi + b9
	*(*int32)(unsafe.Add(a, uint32(ca+16))) = q
	mk = 24
	u3 = *(*int32)(unsafe.Add(a, uint32(mj+mk)))
	*(*int32)(unsafe.Add(a, uint32(ca+mk))) = u3
	*(*int32)(unsafe.Add(a, uint32(ca+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ca+28))) = 5
	ml = l0 + 112
	u4 = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = u4 + 36
	Q = q
	Y = f
	Z = b9
	aa = ca
	W = p
	ab = N
	goto f
gk:
	uD = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uE = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fF = uE + 36
	if fF <= uD {
		fH = 0
		goto gs
	}
	fG = l0 + 104
	uF = *(*int32)(unsafe.Add(a, uint32(fG)))
	uG = base.I32_div_s(fF, int32(4))
	lH = fF + uG + 1024
	lI = Fn2364(m, uF, lH)
	a = m.M
	if lI != 0 {
		goto gt
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if lJ == 0 {
		goto gu
	}
	Fn2365(m, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gu:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lK
	lL = lK
	lM = -9
gv:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = lL
	fH = lM
gs:
	if fH < 0 {
		D = fH
		goto c
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gw
	}
	lO = lN + d
gx:
	lP = lN
	fI = lO
	goto gl
gt:
	*(*int32)(unsafe.Add(a, uint32(fG))) = lI
	lL = lH
	lM = 0
	goto gv
gw:
	lO = c
	goto gx
gm:
	uQ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	uR = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fL = uR + b8
	if fL <= uQ {
		fN = 0
		goto gy
	}
	fM = l0 + 104
	uS = *(*int32)(unsafe.Add(a, uint32(fM)))
	uT = base.I32_div_s(fL, int32(4))
	lW = fL + uT + 1024
	lX = Fn2364(m, uS, lW)
	a = m.M
	if lX != 0 {
		goto gz
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fM)))
	if lY == 0 {
		goto gA
	}
	Fn2365(m, lY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gA:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = lZ
	l3 = lZ
	l4 = -9
gB:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = l3
	fN = l4
gy:
	if fN < 0 {
		D = fN
		goto c
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gC
	}
	l6 = l5 + d
gD:
	l7 = l5
	l8 = l6
	goto gn
gz:
	*(*int32)(unsafe.Add(a, uint32(fM))) = lX
	l3 = lW
	l4 = 0
	goto gB
gC:
	l6 = c
	goto gD
gq:
	uZ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	u0 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fP = u0 + 36
	if fP <= uZ {
		fR = 0
		goto gE
	}
	fQ = l0 + 104
	u1 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	u2 = base.I32_div_s(fP, int32(4))
	ma = fP + u2 + 1024
	mb = Fn2364(m, u1, ma)
	a = m.M
	if mb != 0 {
		goto gF
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if mc == 0 {
		goto gG
	}
	Fn2365(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gG:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = md
	me = md
	mf = -9
gH:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = me
	fR = mf
gE:
	if fR < 0 {
		D = fR
		goto c
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gI
	}
	mh = mg + d
gJ:
	mi = mg
	mj = mh
	goto gr
gF:
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mb
	me = ma
	mf = 0
	goto gH
gI:
	mh = bI
	goto gJ
dW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	bm = *(*int32)(unsafe.Add(a, uint32(mm)))
	u5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	cb = u5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	mo = 4
	mp = *(*int32)(unsafe.Add(a, uint32(bm+mo)))
	u6 = *(*int32)(unsafe.Add(a, uint32(mp+mo)))
	if u6 <= cb {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cb
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	u7 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	fS = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if uint32(u7-fS) < 36 {
		goto gL
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	fW = c
	my = u8
gM:
	mz = l0 + 112
	vd = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = vd + 36
	fX = 4
	mA = fW + fX
	ve = *(*int32)(unsafe.Add(a, uint32(mA)))
	cc = my + fS
	mB = 24
	vf = *(*int32)(unsafe.Add(a, uint32(fW+mB)))
	*(*int32)(unsafe.Add(a, uint32(cc+mB))) = vf
	*(*int32)(unsafe.Add(a, uint32(cc+32))) = d
	*(*int32)(unsafe.Add(a, uint32(cc+28))) = 1
	vg = *(*int32)(unsafe.Add(a, uint32(ve+fX)))
	mC = 12
	*(*int32)(unsafe.Add(a, uint32(cc+16))) = vg + mC
	vh = *(*int32)(unsafe.Add(a, uint32(mA)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh+fX)))
	Q = vi + mC
	Y = f
	Z = fS
	aa = cc
	W = p
	ab = N
	goto f
gK:
	mD = *(*int32)(unsafe.Add(a, uint32(mp+8)))
	if cb < mD {
		goto aA
	}
	if mD == 2147483647 {
		goto aA
	}
	vj = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	cf = q
	cg = vj
	ge = f
	ch = d
	bK = c
	gf = bm
	gg = b
	gh = p
	gi = N
	goto N
gL:
	u9 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	va = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fT = va + 36
	if fT <= u9 {
		fV = 0
		goto gN
	}
	fU = l0 + 104
	vb = *(*int32)(unsafe.Add(a, uint32(fU)))
	vc = base.I32_div_s(fT, int32(4))
	mq = fT + vc + 1024
	mr = Fn2364(m, vb, mq)
	a = m.M
	if mr != 0 {
		goto gO
	}
	ms = *(*int32)(unsafe.Add(a, uint32(fU)))
	if ms == 0 {
		goto gP
	}
	Fn2365(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
gP:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mt
	mu = mt
	mv = -9
gQ:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mu
	fV = mv
gN:
	if fV < 0 {
		D = fV
		goto c
	}
	mw = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto gR
	}
	mx = mw + d
gS:
	fW = mx
	my = mw
	goto gM
gO:
	*(*int32)(unsafe.Add(a, uint32(fU))) = mr
	mu = mq
	mv = 0
	goto gQ
gR:
	mx = c
	goto gS
aA:
	fY = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	vk = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if b == vk {
		cf = q
		cg = fY
		ge = f
		ch = d
		bK = c
		gf = bm
		gg = b
		gh = p
		gi = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cb
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = fZ
	vl = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = vl
	if fZ < 0 {
		mP = fY
		f4 = c
		goto gT
	}
	cd = fZ<<2 + 4
	vm = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(vm-fY) < uint32(cd) {
		goto gU
	}
	vn = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	mM = vn
	mN = c
gV:
	f3 = l0 + 112
	if cd == 0 {
		goto gW
	}
	vs = *(*int32)(unsafe.Add(a, uint32(f3)))
	vt = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	base.MemoryCopy(m, mM+vs, vt, cd)
gW:
	vu = *(*int32)(unsafe.Add(a, uint32(f3)))
	mO = vu + cd
	*(*int32)(unsafe.Add(a, uint32(f3))) = mO
	mP = mO
	f4 = mN
gT:
	vv = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(vv-mP) < 4 {
		goto gX
	}
	vw = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	mY = vw
	bJ = f4
gY:
	f8 = l0 + 112
	vB = *(*int32)(unsafe.Add(a, uint32(f8)))
	mZ = 4
	m0 = bJ + mZ
	vC = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = 8
	vD = *(*int32)(unsafe.Add(a, uint32(vC+m1)))
	*(*int32)(unsafe.Add(a, uint32(mY+vB))) = vD
	vE = *(*int32)(unsafe.Add(a, uint32(f8)))
	dq = vE + mZ
	*(*int32)(unsafe.Add(a, uint32(f8))) = dq
	*(*int32)(unsafe.Add(a, uint32(bJ+20))) = b
	*(*int32)(unsafe.Add(a, uint32(bJ+16))) = q
	vF = *(*int32)(unsafe.Add(a, uint32(m0)))
	vG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(vF+m1))) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if uint32(vH-dq) < 36 {
		goto gZ
	}
	vI = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	gc = bJ
	na = vI
g0:
	nb = l0 + 112
	vN = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = vN + 36
	gd = 4
	nc = gc + gd
	vO = *(*int32)(unsafe.Add(a, uint32(nc)))
	ce = na + dq
	nd = 24
	vP = *(*int32)(unsafe.Add(a, uint32(gc+nd)))
	*(*int32)(unsafe.Add(a, uint32(ce+nd))) = vP
	*(*int32)(unsafe.Add(a, uint32(ce+32))) = d
	*(*int32)(unsafe.Add(a, uint32(ce+28))) = 2
	vQ = *(*int32)(unsafe.Add(a, uint32(vO+gd)))
	ne = 12
	*(*int32)(unsafe.Add(a, uint32(ce+16))) = vQ + ne
	vR = *(*int32)(unsafe.Add(a, uint32(nc)))
	vS = *(*int32)(unsafe.Add(a, uint32(vR+gd)))
	Q = vS + ne
	Y = f
	Z = dq
	aa = ce
	W = p
	ab = N
	goto f
gU:
	vo = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	vp = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f0 = vp + cd
	if f0 <= vo {
		f2 = 0
		goto g1
	}
	f1 = l0 + 104
	vq = *(*int32)(unsafe.Add(a, uint32(f1)))
	vr = base.I32_div_s(f0, int32(4))
	mE = f0 + vr + 1024
	mF = Fn2364(m, vq, mE)
	a = m.M
	if mF != 0 {
		goto g2
	}
	mG = *(*int32)(unsafe.Add(a, uint32(f1)))
	if mG == 0 {
		goto g3
	}
	Fn2365(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
g3:
	mH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mH
	mI = mH
	mJ = -9
g4:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mI
	f2 = mJ
g1:
	if f2 < 0 {
		D = f2
		goto c
	}
	mK = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto g5
	}
	mL = mK + d
g6:
	mM = mK
	mN = mL
	goto gV
g2:
	*(*int32)(unsafe.Add(a, uint32(f1))) = mF
	mI = mE
	mJ = 0
	goto g4
g5:
	mL = c
	goto g6
gX:
	vx = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	vy = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f5 = vy + 4
	if f5 <= vx {
		f7 = 0
		goto g7
	}
	f6 = l0 + 104
	vz = *(*int32)(unsafe.Add(a, uint32(f6)))
	vA = base.I32_div_s(f5, int32(4))
	mQ = f5 + vA + 1024
	mR = Fn2364(m, vz, mQ)
	a = m.M
	if mR != 0 {
		goto g8
	}
	mS = *(*int32)(unsafe.Add(a, uint32(f6)))
	if mS == 0 {
		goto g9
	}
	Fn2365(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
g9:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = mT
	mU = mT
	mV = -9
ha:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = mU
	f7 = mV
g7:
	if f7 < 0 {
		D = f7
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hb
	}
	mX = mW + d
hc:
	mY = mW
	bJ = mX
	goto gY
g8:
	*(*int32)(unsafe.Add(a, uint32(f6))) = mR
	mU = mQ
	mV = 0
	goto ha
hb:
	mX = f4
	goto hc
gZ:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	vK = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	f9 = vK + 36
	if f9 <= vJ {
		gb = 0
		goto hd
	}
	ga = l0 + 104
	vL = *(*int32)(unsafe.Add(a, uint32(ga)))
	vM = base.I32_div_s(f9, int32(4))
	m2 = f9 + vM + 1024
	m3 = Fn2364(m, vL, m2)
	a = m.M
	if m3 != 0 {
		goto he
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if m4 == 0 {
		goto hf
	}
	Fn2365(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hf:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = m5
	m6 = m5
	m7 = -9
hg:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = m6
	gb = m7
hd:
	if gb < 0 {
		D = gb
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hh
	}
	m9 = m8 + d
hi:
	gc = m9
	na = m8
	goto g0
he:
	*(*int32)(unsafe.Add(a, uint32(ga))) = m3
	m6 = m2
	m7 = 0
	goto hg
hh:
	m9 = bJ
	goto hi
dT:
	vW = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	vX = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gj = vX + 36
	if gj <= vW {
		gl = 0
		goto hj
	}
	gk = l0 + 104
	vY = *(*int32)(unsafe.Add(a, uint32(gk)))
	vZ = base.I32_div_s(gj, int32(4))
	nf = gj + vZ + 1024
	ng = Fn2364(m, vY, nf)
	a = m.M
	if ng != 0 {
		goto hk
	}
	nh = *(*int32)(unsafe.Add(a, uint32(gk)))
	if nh == 0 {
		goto hl
	}
	Fn2365(m, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hl:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = ni
	nj = ni
	nk = -9
hm:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nj
	gl = nk
hj:
	if gl < 0 {
		D = gl
		goto c
	}
	nl = *(*int32)(unsafe.Add(a, uint32(L)))
	if ch == -1 {
		goto hn
	}
	nm = nl + ch
ho:
	nn = nl
	no = nm
	goto dU
hk:
	*(*int32)(unsafe.Add(a, uint32(gk))) = ng
	nj = nf
	nk = 0
	goto hm
hn:
	nm = bK
	goto ho
dN:
	nr = Fn2362(m, 24)
	a = m.M
	if nr != 0 {
		bL = nr
		goto dO
	}
	dr = 0
	goto dQ
dR:
	wa = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wb = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gq = wb + 36
	if gq <= wa {
		gs = 0
		goto hp
	}
	gr = l0 + 104
	wc = *(*int32)(unsafe.Add(a, uint32(gr)))
	wd = base.I32_div_s(gq, int32(4))
	nu = gq + wd + 1024
	nv = Fn2364(m, wc, nu)
	a = m.M
	if nv != 0 {
		goto hq
	}
	nw = *(*int32)(unsafe.Add(a, uint32(gr)))
	if nw == 0 {
		goto hr
	}
	Fn2365(m, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hr:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nx
	ny = nx
	nz = -9
hs:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = ny
	gs = nz
hp:
	if gs < 0 {
		D = gs
		goto c
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto ht
	}
	nB = nA + d
hu:
	nC = nA
	nD = nB
	goto dS
hq:
	*(*int32)(unsafe.Add(a, uint32(gr))) = nv
	ny = nu
	nz = 0
	goto hs
ht:
	nB = c
	goto hu
dL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	cl = 0
	wj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cm = Fn7687(m, l0, e+16, wj)
	a = m.M
	if cm < cl {
		D = cm
		goto c
	}
	wk = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aK = wk + d
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm
	ds = 1
	wl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cm < wl {
		g = e
		h = f
		i = d
		j = aK
		k = b
		l = ds
		n = cl
		goto a
	}
	nI = 1
	aZ = b + cm<<(uint(nI)%32)
	wm = *(*int32)(unsafe.Add(a, uint32(q)))
	bn = q + wm<<2
	wn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if wn != nI {
		v = bn
		w = f
		x = d
		y = aK
		z = aZ
		A = ds
		B = cl
		goto b
	}
	wo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aZ != wo {
		v = bn
		w = f
		x = d
		y = aK
		z = aZ
		A = ds
		B = cl
		goto b
	}
	wp = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	if wp == 0 {
		aM = bn
		aN = aK
		ax = aZ
		goto h
	}
	wq = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if wq == 0 {
		aM = bn
		aN = aK
		ax = aZ
		goto h
	}
	wr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aZ == wr {
		v = bn
		w = f
		x = d
		y = aK
		z = aZ
		A = ds
		B = cl
		goto b
	}
	aM = bn
	aN = aK
	ax = aZ
	goto h
dJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if gt != 0 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	at = c
	aL = b
	dt = N
hw:
	wu = *(*int32)(unsafe.Add(a, uint32(q)))
	wv = *(*int32)(unsafe.Add(a, uint32(q+wu<<2)))
	if wv != 1 {
		goto M
	}
	ww = *(*int32)(unsafe.Add(a, uint32(at+24)))
	if ww == 0 {
		aM = e
		aN = at
		ax = aL
		goto h
	}
	wx = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if wx == 0 {
		goto hx
	}
	wy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != wy {
		goto M
	}
hx:
	wz = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if wz == 0 {
		aM = e
		aN = at
		ax = aL
		goto h
	}
	wA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aL == wA {
		goto M
	}
	aM = e
	aN = at
	ax = aL
	goto h
hv:
	gu = 0
	cn = Fn7687(m, l0, e+16, gt)
	a = m.M
	if cn < gu {
		D = cn
		goto c
	}
	ws = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	gv = ws + d
	wt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cn < wt {
		g = e
		h = f
		i = d
		j = gv
		k = b
		l = bM
		n = gu
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = cn
	at = gv
	aL = b + cn<<1
	dt = gu
	goto hw
dF:
	wG = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wH = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gx = wH + co
	if gx <= wG {
		gz = 0
		goto hy
	}
	gy = l0 + 104
	wI = *(*int32)(unsafe.Add(a, uint32(gy)))
	wJ = base.I32_div_s(gx, int32(4))
	nJ = gx + wJ + 1024
	nK = Fn2364(m, wI, nJ)
	a = m.M
	if nK != 0 {
		goto hz
	}
	nL = *(*int32)(unsafe.Add(a, uint32(gy)))
	if nL == 0 {
		goto hA
	}
	Fn2365(m, nL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hA:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nM
	nN = nM
	nO = -9
hB:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nN
	gz = nO
hy:
	if gz < 0 {
		D = gz
		goto c
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hC
	}
	nQ = nP + d
hD:
	nR = nQ
	nS = nP
	goto dG
hz:
	*(*int32)(unsafe.Add(a, uint32(gy))) = nK
	nN = nJ
	nO = 0
	goto hB
hC:
	nQ = at
	goto hD
dD:
	wQ = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	wR = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gC = wR + 36
	if gC <= wQ {
		gE = 0
		goto hE
	}
	gD = l0 + 104
	wS = *(*int32)(unsafe.Add(a, uint32(gD)))
	wT = base.I32_div_s(gC, int32(4))
	nU = gC + wT + 1024
	nV = Fn2364(m, wS, nU)
	a = m.M
	if nV != 0 {
		goto hF
	}
	nW = *(*int32)(unsafe.Add(a, uint32(gD)))
	if nW == 0 {
		goto hG
	}
	Fn2365(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hG:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = nX
	nY = nX
	nZ = -9
hH:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = nY
	gE = nZ
hE:
	if gE < 0 {
		D = gE
		goto c
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if bo == -1 {
		goto hI
	}
	n1 = n0 + bo
hJ:
	n2 = n0
	n3 = n1
	goto dE
hF:
	*(*int32)(unsafe.Add(a, uint32(gD))) = nV
	nY = nU
	nZ = 0
	goto hH
hI:
	n1 = aO
	goto hJ
dB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	dB = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cs = Fn7687(m, l0, e+16, w1)
	a = m.M
	if cs < dB {
		D = cs
		goto c
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ay = n9 + d
	*(*int32)(unsafe.Add(a, uint32(ay))) = cs
	gH = 1
	w2 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cs < w2 {
		g = e
		h = f
		i = d
		j = ay
		k = b
		l = gH
		n = dB
		goto a
	}
	oa = 1
	ct = b + cs<<(uint(oa)%32)
	w3 = *(*int32)(unsafe.Add(a, uint32(q)))
	w4 = *(*int32)(unsafe.Add(a, uint32(q+w3<<2)))
	if w4 != oa {
		goto L
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ct != w5 {
		goto L
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(ay+24)))
	if w6 == 0 {
		goto aB
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if w7 == 0 {
		goto aB
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ct == w8 {
		goto L
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct
	ob = e
	oc = ay
	od = b
	goto ak
du:
	*(*int32)(unsafe.Add(a, uint32(gK))) = of
	oi = oe
	oj = 0
	goto dw
dx:
	ol = ay
	goto dy
dq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO
	*(*int32)(unsafe.Add(a, uint32(au+20))) = bO
	*(*int32)(unsafe.Add(a, uint32(au+16))) = bt
	xv = *(*int32)(unsafe.Add(a, uint32(ao)))
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(xv-gR) < 36 {
		goto hK
	}
	xw = *(*int32)(unsafe.Add(a, uint32(L)))
	oI = xw
	oJ = au
hL:
	xB = *(*int32)(unsafe.Add(a, uint32(bt)))
	cx = oI + gR
	oK = 24
	xC = *(*int32)(unsafe.Add(a, uint32(oJ+oK)))
	*(*int32)(unsafe.Add(a, uint32(cx+oK))) = xC
	xD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = xD + 36
	*(*int32)(unsafe.Add(a, uint32(cx+28))) = 8
	*(*int32)(unsafe.Add(a, uint32(cx+32))) = bs
	oL = 2
	*(*int32)(unsafe.Add(a, uint32(cx+16))) = bt + xB<<(uint(oL)%32)
	xE = *(*int32)(unsafe.Add(a, uint32(bt)))
	Q = bt + xE<<(uint(oL)%32)
	Y = cw
	Z = gR
	aa = cx
	W = ou
	ab = ov
	goto f
hK:
	xx = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xy = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gS = xy + 36
	if gS <= xx {
		gU = 0
		goto hM
	}
	gT = l0 + 104
	xz = *(*int32)(unsafe.Add(a, uint32(gT)))
	xA = base.I32_div_s(gS, int32(4))
	oA = gS + xA + 1024
	oB = Fn2364(m, xz, oA)
	a = m.M
	if oB != 0 {
		goto hN
	}
	oC = *(*int32)(unsafe.Add(a, uint32(gT)))
	if oC == 0 {
		goto hO
	}
	Fn2365(m, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hO:
	oD = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = oD
	oE = oD
	oF = -9
hP:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = oE
	gU = oF
hM:
	if gU < 0 {
		D = gU
		goto c
	}
	oG = *(*int32)(unsafe.Add(a, uint32(L)))
	if bs == -1 {
		goto hQ
	}
	oH = oG + bs
hR:
	oI = oG
	oJ = oH
	goto hL
hN:
	*(*int32)(unsafe.Add(a, uint32(gT))) = oB
	oE = oA
	oF = 0
	goto hP
hQ:
	oH = au
	goto hR
di:
	*(*int32)(unsafe.Add(a, uint32(gW))) = oN
	oQ = oM
	oR = 0
	goto dk
dl:
	oT = aQ
	goto dm
dc:
	xU = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	xV = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	gZ = xV + cz
	if gZ <= xU {
		g1 = 0
		goto hS
	}
	g0 = l0 + 104
	xW = *(*int32)(unsafe.Add(a, uint32(g0)))
	xX = base.I32_div_s(gZ, int32(4))
	o8 = gZ + xX + 1024
	o9 = Fn2364(m, xW, o8)
	a = m.M
	if o9 != 0 {
		goto hT
	}
	pa = *(*int32)(unsafe.Add(a, uint32(g0)))
	if pa == 0 {
		goto hU
	}
	Fn2365(m, pa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
hU:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = pb
	pc = pb
	pd = -9
hV:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = pc
	g1 = pd
hS:
	if g1 < 0 {
		D = g1
		goto c
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d == -1 {
		goto hW
	}
	pf = pe + d
hX:
	pg = pf
	ph = pe
	goto dd
hT:
	*(*int32)(unsafe.Add(a, uint32(g0))) = o9
	pc = o8
	pd = 0
	goto hV
hW:
	pf = c
	goto hX
D:
	dH = dI
	g4 = 1
	goto ad
hY:
	pC = 0
	g7 = 1
	yo = *(*int32)(unsafe.Add(a, uint32(ad)))
	if yo == pC {
		g = dH
		h = cA
		i = bu
		j = aR
		k = az
		l = g7
		n = pC
		goto a
	}
	g8 = 0
	pD = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	if pD < g8 {
		g = dH
		h = cA
		i = bu
		j = aR
		k = az
		l = g7
		n = g8
		goto a
	}
	yp = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = yp - pD<<2 + -4
	g = dH
	h = cA
	i = bu
	j = aR
	k = az
	l = g7
	n = g8
	goto a
da:
	x1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if x1 == 0 {
		goto hY
	}
	dI = a0 + 4
	x2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	switch x2 + -13 {
	case 0:
		goto hZ
	default:
	case 3:
		goto h0
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	*(*int32)(unsafe.Add(a, uint32(aR+20))) = az
	*(*int32)(unsafe.Add(a, uint32(aR+16))) = a0
	ps = *(*int32)(unsafe.Add(a, uint32(ao)))
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ps-cB) < 36 {
		goto h1
	}
	yj = *(*int32)(unsafe.Add(a, uint32(L)))
	pz = yj
	pA = aR
h2:
	cC = pz + cB
	*(*int32)(unsafe.Add(a, uint32(cC+16))) = dI
	pB = 24
	yl = *(*int32)(unsafe.Add(a, uint32(pA+pB)))
	*(*int32)(unsafe.Add(a, uint32(cC+pB))) = yl
	*(*int32)(unsafe.Add(a, uint32(cC+32))) = bu
	*(*int32)(unsafe.Add(a, uint32(cC+28))) = 11
	ym = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ym + 36
	Q = dI
	Y = cA
	Z = cB
	aa = cC
	W = pl
	ab = pm
	goto f
hZ:
	if uint32(K) <= uint32(az) {
		goto D
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	pn = 1
	po = pn << (uint(ai) % 32)
	R = a0 + 12
	aA = pn
r:
	a1 = R + 4
	x5 = *(*int32)(unsafe.Add(a, uint32(R)))
	switch x5 {
	case 0:
		goto h3
	default:
		pr = 0
	case 8:
		goto h4
	case 9:
		goto h5
	case 10:
		goto h6
	case 16:
		goto h7
	case 21:
		goto h8
	case 22:
		goto h9
	case 42:
		goto ia
	}
ib:
	a2 = pr
s:
	if a2 == 0 {
		goto D
	}
	goto aC
h0:
	if uint32(K) <= uint32(az) {
		goto D
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	x4 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if x3 == x4 {
		goto aC
	}
	goto D
h3:
	pr = base.B2i32(aA == 0)
	goto ib
h6:
	yg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 65535 < uint32(ai) {
		goto aD
	}
	pq = 8
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(ai)>>8)+pq))))
	yi = *(*int32)(unsafe.Add(a, uint32(R+int32(uint32(yh<<(uint(pq)%32)|ai&224)>>3)+264)))
	if yi&po == 0 {
		goto aD
	}
	a2 = aA
	goto s
h8:
	R = a1
	aA = aA ^ 1
	goto r
ia:
	yc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(ai) < uint32(yc) {
		goto aE
	}
	yd = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if uint32(yd) < uint32(ai) {
		goto aE
	}
	a2 = aA
	goto s
h9:
	ya = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(ai) < uint32(ya) {
		goto aF
	}
	yb = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if uint32(yb) < uint32(ai) {
		goto aF
	}
	a2 = aA
	goto s
h5:
	if 255 < uint32(ai) {
		goto aG
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(a1+int32(uint32(ai)>>5)<<2)))
	if x9&po == 0 {
		goto aG
	}
	a2 = aA
	goto s
h4:
	x7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x8 = Fn7682(m, x7, ai)
	a = m.M
	if x8 == 0 {
		goto ic
	}
	a2 = aA
	goto s
h7:
	x6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ai == x6 {
		a2 = aA
		goto s
	}
	R = R + 8
	goto r
ic:
	R = R + 8
	goto r
aG:
	R = R + 36
	goto r
aF:
	R = R + 12
	goto r
aE:
	pp = Fn3027(m, ai)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(pp) < uint32(ye) {
		goto id
	}
	yf = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if !(uint32(yf) < uint32(pp)) {
		a2 = aA
		goto s
	}
id:
	R = R + 12
	goto r
aD:
	R = R + yg<<5 + 264
	goto r
h1:
	pt = *(*int32)(unsafe.Add(a, uint32(L)))
	pu = cB + 36
	if pu <= ps {
		g6 = pt
		goto aH
	}
	yk = base.I32_div_s(pu, int32(4))
	pv = cB + yk + 1060
	g5 = Fn2364(m, pt, pv)
	a = m.M
	if g5 != 0 {
		goto ie
	}
	pw = l0 + 104
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	if px == 0 {
		goto ig
	}
	Fn2365(m, px)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pw))) = 0
ig:
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	goto G
aH:
	if bu == -1 {
		goto ih
	}
	py = g6 + bu
ii:
	pz = g6
	pA = py
	goto h2
ie:
	*(*int32)(unsafe.Add(a, uint32(ao))) = pv
	*(*int32)(unsafe.Add(a, uint32(L))) = g5
	g6 = g5
	goto aH
ih:
	py = aR
	goto ii
cZ:
	pJ = int32(1) << (uint(P) % 32)
	pK = int32(uint32(P) >> 5)
	if 255 < uint32(O) {
		goto ij
	}
	pL = int32(1) << (uint(O) % 32)
	pM = int32(uint32(O) >> 5)
	if uint32(P) < 256 {
		goto ik
	}
	ak = cD
	aC = 1
y:
	bP = ak + 4
	yO = *(*int32)(unsafe.Add(a, uint32(ak)))
	switch yO {
	case 0:
		dJ = aC
		goto E
	default:
		cG = e
		cH = f
		cI = d
		cJ = c
		cK = b
		cL = bv
		goto t
	case 8:
		goto il
	case 9:
		goto im
	case 16:
		goto in
	case 21:
		goto io
	case 22:
		goto ip
	}
cV:
	O = a3 | 32
	goto cW
cX:
	P = a3 & 95
	goto cY
c0:
	pI = base.B2i32(aB == 0)
	goto c8
c3:
	yC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 65535 < uint32(ae) {
		goto aI
	}
	pH = 8
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(ae)>>8)+pH))))
	yE = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(yD<<(uint(pH)%32)|ae&224)>>3)+264)))
	if yE&pF == 0 {
		goto aI
	}
	a5 = aB
	goto p
c5:
	S = a4
	aB = aB ^ 1
	goto o
c7:
	yy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(ae) < uint32(yy) {
		goto aJ
	}
	yz = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if uint32(yz) < uint32(ae) {
		goto aJ
	}
	a5 = aB
	goto p
c6:
	yw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(ae) < uint32(yw) {
		goto aK
	}
	yx = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if uint32(yx) < uint32(ae) {
		goto aK
	}
	a5 = aB
	goto p
c2:
	if 255 < uint32(ae) {
		goto aL
	}
	yv = *(*int32)(unsafe.Add(a, uint32(a4+int32(uint32(ae)>>5)<<2)))
	if yv&pF == 0 {
		goto aL
	}
	a5 = aB
	goto p
c1:
	yt = *(*int32)(unsafe.Add(a, uint32(a4)))
	yu = Fn7682(m, yt, ae)
	a = m.M
	if yu == 0 {
		goto iq
	}
	a5 = aB
	goto p
c4:
	ys = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ae == ys {
		a5 = aB
		goto p
	}
	S = S + 8
	goto o
iq:
	S = S + 8
	goto o
aL:
	S = S + 36
	goto o
aK:
	S = S + 12
	goto o
aJ:
	pG = Fn3027(m, ae)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(pG) < uint32(yA) {
		goto ir
	}
	yB = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if !(uint32(yB) < uint32(pG)) {
		a5 = aB
		goto p
	}
ir:
	S = S + 12
	goto o
aI:
	S = S + yC<<5 + 264
	goto o
E:
	C = base.B2i32(dJ == 0)
	goto d
ij:
	if uint32(P) < 256 {
		goto is
	}
	am = cD
	aS = 1
z:
	cE = am + 4
	y4 = *(*int32)(unsafe.Add(a, uint32(am)))
	switch y4 {
	case 0:
		dJ = aS
		goto E
	default:
		cG = e
		cH = f
		cI = d
		cJ = c
		cK = b
		cL = bv
		goto t
	case 8:
		goto it
	case 9:
		goto iu
	case 16:
		goto iv
	case 21:
		goto iw
	case 22:
		goto ix
	}
ik:
	aj = cD
	av = 1
A:
	bw = aj + 4
	yF = *(*int32)(unsafe.Add(a, uint32(aj)))
	switch yF {
	case 0:
		dJ = av
		goto E
	default:
		cG = e
		cH = f
		cI = d
		cJ = c
		cK = b
		cL = bv
		goto t
	case 8:
		goto iy
	case 9:
		goto iz
	case 16:
	case 21:
		goto iA
	case 22:
		goto iB
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if O == pO {
		C = av
		goto d
	}
	if P == pO {
		C = av
		goto d
	}
	aj = aj + 8
	goto A
iy:
	yK = *(*int32)(unsafe.Add(a, uint32(bw)))
	yL = Fn7682(m, yK, O)
	a = m.M
	if yL != 0 {
		C = av
		goto d
	}
	yM = *(*int32)(unsafe.Add(a, uint32(bw)))
	yN = Fn7682(m, yM, P)
	a = m.M
	if yN != 0 {
		C = av
		goto d
	}
	aj = aj + 8
	goto A
iz:
	yI = *(*int32)(unsafe.Add(a, uint32(bw+pM<<2)))
	if yI&pL != 0 {
		C = av
		goto d
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(bw+pK<<2)))
	if yJ&pJ != 0 {
		C = av
		goto d
	}
	aj = aj + 36
	goto A
iB:
	pN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(O) < uint32(pN) {
		goto iC
	}
	yG = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if uint32(O) <= uint32(yG) {
		C = av
		goto d
	}
iC:
	if uint32(P) < uint32(pN) {
		goto iD
	}
	yH = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if uint32(P) <= uint32(yH) {
		C = av
		goto d
	}
iD:
	aj = aj + 12
	goto A
iA:
	aj = bw
	av = av ^ 1
	goto A
in:
	pQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if O == pQ {
		C = aC
		goto d
	}
	if P == pQ {
		C = aC
		goto d
	}
	ak = ak + 8
	goto y
il:
	yS = *(*int32)(unsafe.Add(a, uint32(bP)))
	yT = Fn7682(m, yS, O)
	a = m.M
	if yT != 0 {
		C = aC
		goto d
	}
	yU = *(*int32)(unsafe.Add(a, uint32(bP)))
	yV = Fn7682(m, yU, P)
	a = m.M
	if yV != 0 {
		C = aC
		goto d
	}
	ak = ak + 8
	goto y
im:
	yR = *(*int32)(unsafe.Add(a, uint32(bP+pM<<2)))
	if yR&pL != 0 {
		C = aC
		goto d
	}
	ak = ak + 36
	goto y
ip:
	pP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(O) < uint32(pP) {
		goto iE
	}
	yP = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if uint32(O) <= uint32(yP) {
		C = aC
		goto d
	}
iE:
	if uint32(P) < uint32(pP) {
		goto iF
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if uint32(P) <= uint32(yQ) {
		C = aC
		goto d
	}
iF:
	ak = ak + 12
	goto y
io:
	ak = bP
	aC = aC ^ 1
	goto y
is:
	al = cD
	aD = 1
B:
	bQ = al + 4
	yW = *(*int32)(unsafe.Add(a, uint32(al)))
	switch yW {
	case 0:
		dJ = aD
		goto E
	default:
		cG = e
		cH = f
		cI = d
		cJ = c
		cK = b
		cL = bv
		goto t
	case 8:
		goto iG
	case 9:
		goto iH
	case 16:
	case 21:
		goto iI
	case 22:
		goto iJ
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if O == pS {
		C = aD
		goto d
	}
	if P == pS {
		C = aD
		goto d
	}
	al = al + 8
	goto B
iG:
	y0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	y1 = Fn7682(m, y0, O)
	a = m.M
	if y1 != 0 {
		C = aD
		goto d
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	y3 = Fn7682(m, y2, P)
	a = m.M
	if y3 != 0 {
		C = aD
		goto d
	}
	al = al + 8
	goto B
iH:
	yZ = *(*int32)(unsafe.Add(a, uint32(bQ+pK<<2)))
	if yZ&pJ != 0 {
		C = aD
		goto d
	}
	al = al + 36
	goto B
iJ:
	pR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(O) < uint32(pR) {
		goto iK
	}
	yX = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if uint32(O) <= uint32(yX) {
		C = aD
		goto d
	}
iK:
	if uint32(P) < uint32(pR) {
		goto iL
	}
	yY = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if uint32(P) <= uint32(yY) {
		C = aD
		goto d
	}
iL:
	al = al + 12
	goto B
iI:
	al = bQ
	aD = aD ^ 1
	goto B
iw:
	am = cE
	aS = aS ^ 1
	goto z
ix:
	pU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if uint32(O) < uint32(pU) {
		goto iM
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if uint32(O) <= uint32(y9) {
		C = aS
		goto d
	}
iM:
	if uint32(P) < uint32(pU) {
		goto iN
	}
	za = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if uint32(P) <= uint32(za) {
		C = aS
		goto d
	}
iN:
	am = am + 12
	goto z
iu:
	am = am + 36
	goto z
it:
	y5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	y6 = Fn7682(m, y5, O)
	a = m.M
	if y6 != 0 {
		C = aS
		goto d
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	y8 = Fn7682(m, y7, P)
	a = m.M
	if y8 != 0 {
		C = aS
		goto d
	}
	am = am + 8
	goto z
iv:
	pT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if O == pT {
		C = aS
		goto d
	}
	if P == pT {
		C = aS
		goto d
	}
	am = am + 8
	goto z
cI:
	af = pY + dK
	goto cJ
cK:
	p3 = base.B2i32(aE == 0)
	goto cS
cN:
	zr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 65535 < uint32(af) {
		goto aM
	}
	p2 = 8
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(af)>>8)+p2))))
	zt = *(*int32)(unsafe.Add(a, uint32(T+int32(uint32(zs<<(uint(p2)%32)|af&224)>>3)+264)))
	if zt&p0 == 0 {
		goto aM
	}
	a7 = aE
	goto n
cP:
	T = a6
	aE = aE ^ 1
	goto m
cR:
	zn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(af) < uint32(zn) {
		goto aN
	}
	zo = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if uint32(zo) < uint32(af) {
		goto aN
	}
	a7 = aE
	goto n
cQ:
	zl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(af) < uint32(zl) {
		goto aO
	}
	zm = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if uint32(zm) < uint32(af) {
		goto aO
	}
	a7 = aE
	goto n
cM:
	if 255 < uint32(af) {
		goto aP
	}
	zk = *(*int32)(unsafe.Add(a, uint32(a6+int32(uint32(af)>>5)<<2)))
	if zk&p0 == 0 {
		goto aP
	}
	a7 = aE
	goto n
cL:
	zi = *(*int32)(unsafe.Add(a, uint32(a6)))
	zj = Fn7682(m, zi, af)
	a = m.M
	if zj == 0 {
		goto iO
	}
	a7 = aE
	goto n
cO:
	zh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if af == zh {
		a7 = aE
		goto n
	}
	T = T + 8
	goto m
iO:
	T = T + 8
	goto m
aP:
	T = T + 36
	goto m
aO:
	T = T + 12
	goto m
aN:
	p1 = Fn3027(m, af)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(p1) < uint32(zp) {
		goto iP
	}
	zq = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if !(uint32(zq) < uint32(p1)) {
		a7 = aE
		goto n
	}
iP:
	T = T + 12
	goto m
aM:
	T = T + zr<<5 + 264
	goto m
cx:
	p9 = base.B2i32(aF == 0)
	goto cF
cA:
	zH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 65535 < uint32(ag) {
		goto aQ
	}
	p8 = 8
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(ag)>>8)+p8))))
	zJ = *(*int32)(unsafe.Add(a, uint32(U+int32(uint32(zI<<(uint(p8)%32)|ag&224)>>3)+264)))
	if zJ&p6 == 0 {
		goto aQ
	}
	a9 = aF
	goto l
cC:
	U = a8
	aF = aF ^ 1
	goto k
cE:
	zD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(ag) < uint32(zD) {
		goto aR
	}
	zE = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if uint32(zE) < uint32(ag) {
		goto aR
	}
	a9 = aF
	goto l
cD:
	zB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(ag) < uint32(zB) {
		goto aS
	}
	zC = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if uint32(zC) < uint32(ag) {
		goto aS
	}
	a9 = aF
	goto l
cz:
	if 255 < uint32(ag) {
		goto aT
	}
	zA = *(*int32)(unsafe.Add(a, uint32(a8+int32(uint32(ag)>>5)<<2)))
	if zA&p6 == 0 {
		goto aT
	}
	a9 = aF
	goto l
cy:
	zy = *(*int32)(unsafe.Add(a, uint32(a8)))
	zz = Fn7682(m, zy, ag)
	a = m.M
	if zz == 0 {
		goto iQ
	}
	a9 = aF
	goto l
cB:
	zx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ag == zx {
		a9 = aF
		goto l
	}
	U = U + 8
	goto k
iQ:
	U = U + 8
	goto k
aT:
	U = U + 36
	goto k
aS:
	U = U + 12
	goto k
aR:
	p7 = Fn3027(m, ag)
	a = m.M
	zF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(p7) < uint32(zF) {
		goto iR
	}
	zG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if !(uint32(zG) < uint32(p7)) {
		a9 = aF
		goto l
	}
iR:
	U = U + 12
	goto k
aQ:
	U = U + zH<<5 + 264
	goto k
cr:
	qb = ba | 32
	goto cs
ct:
	qc = ba & 95
	goto cu
cn:
	qg = qf + dL
	goto co
cf:
	qi = bb | 32
	goto cg
ch:
	qj = bb & 95
	goto ci
cc:
	qn = qm + dN
	goto cd
bZ:
	qu = base.B2i32(aG == 0)
	goto b7
b2:
	Aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 65535 < uint32(an) {
		goto aU
	}
	qt = 8
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(an)>>(uint(qp)%32))+qt))))
	Ac = *(*int32)(unsafe.Add(a, uint32(V+int32(uint32(Ab<<(uint(qt)%32)|an&224)>>3)+264)))
	if Ac&qr == 0 {
		goto aU
	}
	bd = aG
	goto j
b4:
	V = bc
	aG = aG ^ 1
	goto i
b6:
	z6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(an) < uint32(z6) {
		goto aV
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if uint32(z7) < uint32(an) {
		goto aV
	}
	bd = aG
	goto j
b5:
	z4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(an) < uint32(z4) {
		goto aW
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if uint32(z5) < uint32(an) {
		goto aW
	}
	bd = aG
	goto j
b1:
	if 255 < uint32(an) {
		goto aX
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(bc+int32(uint32(an)>>5)<<2)))
	if z3&qr == 0 {
		goto aX
	}
	bd = aG
	goto j
b0:
	z1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	z2 = Fn7682(m, z1, an)
	a = m.M
	if z2 == 0 {
		goto iS
	}
	bd = aG
	goto j
b3:
	z0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if an == z0 {
		bd = aG
		goto j
	}
	V = V + 8
	goto i
iS:
	V = V + 8
	goto i
aX:
	V = V + 36
	goto i
aW:
	V = V + 12
	goto i
aV:
	qs = Fn3027(m, an)
	a = m.M
	z8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(qs) < uint32(z8) {
		goto iT
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if !(uint32(z9) < uint32(qs)) {
		bd = aG
		goto j
	}
iT:
	V = V + 12
	goto i
aU:
	V = V + Aa<<5 + 264
	goto i
bX:
	v = q
	w = f
	x = d
	y = c
	z = b + 2
	A = p
	B = N
	goto b
bm:
	if b != qW {
		g = e
		h = f
		i = d
		j = c
		k = b
		l = p
		n = aT
		goto a
	}
	goto g
	goto g
}
func Fn7685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, C, c, ar, o, as, D, p, f, E, F, e, h, i, at, au int32
	var av, aw, ax, ay, az, aA, aB, G, aC, aD, aE, H, aF, aG, I, j int32
	var J, K, q, aH, L, aI, r, N, O, aJ, P, Q, aK, s, t, aL int32
	var aM, R, S, T, aN, aO, U, V, z, u, k, W, X, Y, Z, v int32
	var aP, aa, aQ, w, ab, ac, aR, ad, ae, aS, x, y, aT, aU, af, ag int32
	var ah, aV, aW, ai, aj, A, n, l, ak, al, am, an, ao, B, aX, ap int32
	var aq, d, g, aY int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l2 < C-b {
		goto j
	}
	c = C
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ar + -2 {
	case 0:
		goto l
	case 1:
		g = c
		goto b
	default:
	case 11:
		goto m
	case 14:
		goto n
	case 18:
		goto o
	case 30:
		goto p
	case 31:
		goto q
	case 34:
		goto r
	case 35:
		goto s
	case 38:
		goto t
	case 39:
		goto u
	}
v:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= uint32(an) {
		ap = an
		goto w
	}
	ao = 0
	B = Fn7663(m, l0, l1, ao)
	a = m.M
	if B < ao {
		aq = B
		goto x
	}
	if B != 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = aX
w:
	aq = ap - b
x:
	return aq
j:
	c = b + l2
	goto k
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	return g - aY
a:
	g = d
	goto b
s:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b
y:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A == l {
		d = n
		goto a
	}
	if uint32(l+-65) < 26 {
		goto z
	}
	ak = l
A:
	if ak == A {
		d = n
		goto a
	}
	if uint32(l+-97) < 26 {
		goto B
	}
	al = l
C:
	if al == A {
		d = n
		goto a
	}
	am = n + 1
	if am == c {
		g = c
		goto b
	}
	n = am
	goto y
u:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = b
D:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 1114111 < uint32(y) {
		af = 0
		goto E
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(y)>>6)&67108862)+uint32(_consts[7]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<8|y&127<<1)+uint32(_consts[8]))))
	af = aU
E:
	ag = af << 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[21]))))
	if aV&64 == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ah&65535<<2)+uint32(_consts[22])))
	ai = aW
G:
	if ai == aS {
		d = x
		goto a
	}
	aj = x + 1
	if aj != c {
		x = aj
		goto D
	}
	g = c
	goto b
q:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = b
H:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ac = ab & 255
	if ab < 0 {
		ad = ac
		goto I
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[14]))))
	ad = aR
I:
	if ad == aQ {
		d = w
		goto a
	}
	ae = w + 1
	if ae != c {
		w = ae
		goto H
	}
	g = c
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if 255 < uint32(Z) {
		g = c
		goto b
	}
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	v = b
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aP == Z&255 {
		d = v
		goto a
	}
	aa = v + 1
	if aa != c {
		v = aa
		goto J
	}
	g = c
	goto b
r:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = b
K:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if z == k {
		goto e
	}
	if uint32(k+-65) < 26 {
		goto L
	}
	W = k
M:
	if W == z {
		goto e
	}
	if uint32(k+-97) < 26 {
		goto N
	}
	X = k
O:
	if X != z {
		d = u
		goto a
	}
e:
	Y = u + 1
	if Y != c {
		u = Y
		goto K
	}
	g = c
	goto b
t:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = b
P:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 1114111 < uint32(t) {
		R = 0
		goto Q
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&67108862)+uint32(_consts[7]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<8|t&127<<1)+uint32(_consts[8]))))
	R = aM
Q:
	S = R << 4
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[21]))))
	if aN&64 == 0 {
		goto R
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T&65535<<2)+uint32(_consts[22])))
	U = aO
S:
	if U != aK {
		d = s
		goto a
	}
	V = s + 1
	if V != c {
		s = V
		goto P
	}
	g = c
	goto b
p:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = b
T:
	N = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	O = N & 255
	if N < 0 {
		P = O
		goto U
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[14]))))
	P = aJ
U:
	if P != aI {
		d = r
		goto a
	}
	Q = r + 1
	if Q != c {
		r = Q
		goto T
	}
	g = c
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if 255 < uint32(K) {
		d = b
		goto a
	}
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	q = b
V:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aH != K&255 {
		d = q
		goto a
	}
	L = q + 1
	if L != c {
		q = L
		goto V
	}
	g = c
	goto b
m:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	p = b
W:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = 1
	F = E << (uint(f) % 32)
	e = l1 + 8
	h = E
c:
	i = e + 4
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	switch at {
	case 0:
		goto X
	default:
		I = 0
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	case 16:
		goto ab
	case 21:
		goto ac
	case 22:
		goto ad
	case 42:
		goto ae
	}
af:
	j = I
d:
	if j == 0 {
		d = p
		goto a
	}
	J = p + 1
	if J != c {
		p = J
		goto W
	}
	g = c
	goto b
l:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	o = b
ag:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if as == 10 {
		d = o
		goto a
	}
	D = o + 1
	if D != c {
		o = D
		goto ag
	}
	g = c
	goto b
X:
	I = base.B2i32(h == 0)
	goto af
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 65535 < uint32(f) {
		goto f
	}
	H = 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(f)>>8)+H))))
	aG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aF<<(uint(H)%32)|f&224)>>3)+264)))
	if aG&F == 0 {
		goto f
	}
	j = h
	goto d
ac:
	e = i
	h = h ^ 1
	goto c
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(f) < uint32(aA) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(aB) < uint32(f) {
		goto g
	}
	j = h
	goto d
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(f) < uint32(ay) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(az) < uint32(f) {
		goto h
	}
	j = h
	goto d
Z:
	if 255 < uint32(f) {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>5)<<2)))
	if ax&F == 0 {
		goto i
	}
	j = h
	goto d
Y:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = Fn7682(m, av, f)
	a = m.M
	if aw == 0 {
		goto ah
	}
	j = h
	goto d
ab:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == au {
		j = h
		goto d
	}
	e = e + 8
	goto c
ah:
	e = e + 8
	goto c
i:
	e = e + 36
	goto c
h:
	e = e + 12
	goto c
g:
	G = Fn3027(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(G) < uint32(aC) {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(uint32(aD) < uint32(G)) {
		j = h
		goto d
	}
ai:
	e = e + 12
	goto c
f:
	e = e + aE<<5 + 264
	goto c
R:
	U = T + t
	goto S
L:
	W = k | 32
	goto M
N:
	X = k & 95
	goto O
F:
	ai = ah + y
	goto G
z:
	ak = l | 32
	goto A
B:
	al = l & 95
	goto C
}
func Fn7687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, O, P, d, ap, o, f, Q, R, e, g, h, aq, ar, as, at int32
	var au, av, aw, ax, ay, S, az, aA, aB, T, aC, aD, U, i, y, p int32
	var aE, z, V, q, aF, A, aG, r, B, aH, W, C, aI, s, t, aJ int32
	var aK, X, Y, Z, aL, aM, aa, D, E, n, j, ab, ac, F, ad, u int32
	var aN, G, aO, v, H, aP, ae, I, aQ, w, x, aR, aS, af, ag, ah int32
	var aT, aU, ai, J, K, l, k, aj, ak, L, b, aV, al, am, N, aW int32
	var an, ao int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l2 < (P-c)>>(uint(O)%32) {
		goto i
	}
	d = P
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ap + -2 {
	case 0:
		goto k
	case 1:
		b = d
		goto a
	default:
	case 11:
		goto l
	case 14:
		goto m
	case 18:
		goto n
	case 30:
		goto o
	case 31:
		goto p
	case 34:
		goto q
	case 35:
		goto r
	case 38:
		goto s
	case 39:
		goto t
	}
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(d) <= uint32(al) {
		an = al
		goto v
	}
	am = 0
	N = Fn7664(m, l0, l1, am)
	a = m.M
	if N < am {
		ao = N
		goto w
	}
	if N != 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = aW
v:
	ao = (an - c) >> 1
w:
	return ao
i:
	d = c + l2<<(uint(O)%32)
	goto j
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	return (b - aV) >> 1
r:
	if uint32(c) < uint32(d) {
		goto x
	}
	b = c
	goto a
t:
	if uint32(c) < uint32(d) {
		goto y
	}
	b = c
	goto a
p:
	if uint32(c) < uint32(d) {
		goto z
	}
	b = c
	goto a
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(ad) <= 65535 {
		goto A
	}
	b = d
	goto a
q:
	if uint32(c) < uint32(d) {
		goto B
	}
	b = c
	goto a
s:
	if uint32(c) < uint32(d) {
		goto C
	}
	b = c
	goto a
o:
	if uint32(c) < uint32(d) {
		goto D
	}
	b = c
	goto a
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(V) <= 65535 {
		goto E
	}
	b = c
	goto a
F:
	p = c
G:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if aE == 10 {
		b = p
		goto a
	}
	z = p + 2
	if uint32(z) < uint32(d) {
		p = z
		goto G
	}
	b = z
	goto a
l:
	if uint32(c) < uint32(d) {
		goto H
	}
	b = c
	goto a
k:
	if uint32(c) < uint32(d) {
		goto F
	}
	b = c
	goto a
H:
	o = c
I:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	Q = 1
	R = Q << (uint(f) % 32)
	e = l1 + 8
	g = Q
b:
	h = e + 4
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aq {
	case 0:
		goto J
	default:
		U = 0
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 16:
		goto N
	case 21:
		goto O
	case 22:
		goto P
	case 42:
		goto Q
	}
R:
	i = U
c:
	if i == 0 {
		b = o
		goto a
	}
	y = o + 2
	if uint32(y) < uint32(d) {
		o = y
		goto I
	}
	b = y
	goto a
J:
	U = base.B2i32(g == 0)
	goto R
M:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 65535 < uint32(f) {
		goto d
	}
	T = 8
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(f)>>8)+T))))
	aD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aC<<(uint(T)%32)|f&224)>>3)+264)))
	if aD&R == 0 {
		goto d
	}
	i = g
	goto c
O:
	e = h
	g = g ^ 1
	goto b
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) < uint32(ax) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(ay) < uint32(f) {
		goto e
	}
	i = g
	goto c
P:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) < uint32(av) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(aw) < uint32(f) {
		goto f
	}
	i = g
	goto c
L:
	if 255 < uint32(f) {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(f)>>5)<<2)))
	if au&R == 0 {
		goto g
	}
	i = g
	goto c
K:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = Fn7682(m, as, f)
	a = m.M
	if at == 0 {
		goto S
	}
	i = g
	goto c
N:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == ar {
		i = g
		goto c
	}
	e = e + 8
	goto b
S:
	e = e + 8
	goto b
g:
	e = e + 36
	goto b
f:
	e = e + 12
	goto b
e:
	S = Fn3027(m, f)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(S) < uint32(az) {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(uint32(aA) < uint32(S)) {
		i = g
		goto c
	}
T:
	e = e + 12
	goto b
d:
	e = e + aB<<5 + 264
	goto b
E:
	if !(uint32(c) < uint32(d)) {
		b = c
		goto a
	}
	q = c
U:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if aF != V&65535 {
		b = q
		goto a
	}
	A = q + 2
	if uint32(A) < uint32(d) {
		q = A
		goto U
	}
	b = A
	goto a
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = c
V:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 127 < uint32(B) {
		W = B
		goto W
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[14]))))
	W = aH
W:
	if W != aG {
		b = r
		goto a
	}
	C = r + 2
	if uint32(C) < uint32(d) {
		r = C
		goto V
	}
	b = C
	goto a
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = c
X:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if 1114111 < uint32(t) {
		X = 0
		goto Y
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&67108862)+uint32(_consts[7]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<8|t&127<<1)+uint32(_consts[8]))))
	X = aK
Y:
	Y = X << 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[21]))))
	if aL&64 == 0 {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Z&65535<<2)+uint32(_consts[22])))
	aa = aM
aa:
	if aa != aI {
		b = s
		goto a
	}
	D = s + 2
	if uint32(D) < uint32(d) {
		s = D
		goto X
	}
	b = D
	goto a
Z:
	aa = Z + t
	goto aa
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = c
ab:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if E == j {
		goto h
	}
	if 255 < uint32(j) {
		b = n
		goto a
	}
	if uint32(j+-65) < 26 {
		goto ac
	}
	ab = j
ad:
	if ab == E {
		goto h
	}
	if uint32(j+-97) < 26 {
		goto ae
	}
	ac = j
af:
	if ac != E {
		b = n
		goto a
	}
h:
	F = n + 2
	if uint32(F) < uint32(d) {
		n = F
		goto ab
	}
	b = F
	goto a
ac:
	ab = j | 32
	goto ad
ae:
	ac = j & 95
	goto af
A:
	if !(uint32(c) < uint32(d)) {
		b = c
		goto a
	}
	u = c
ag:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aN == ad&65535 {
		b = u
		goto a
	}
	G = u + 2
	if uint32(G) < uint32(d) {
		u = G
		goto ag
	}
	b = G
	goto a
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = c
ah:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if 127 < uint32(H) {
		ae = H
		goto ai
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[14]))))
	ae = aP
ai:
	if ae == aO {
		b = v
		goto a
	}
	I = v + 2
	if uint32(I) < uint32(d) {
		v = I
		goto ah
	}
	b = I
	goto a
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = c
aj:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 1114111 < uint32(x) {
		af = 0
		goto ak
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(x)>>6)&67108862)+uint32(_consts[7]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<8|x&127<<1)+uint32(_consts[8]))))
	af = aS
ak:
	ag = af << 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[21]))))
	if aT&64 == 0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ah&65535<<2)+uint32(_consts[22])))
	ai = aU
am:
	if ai == aQ {
		b = w
		goto a
	}
	J = w + 2
	if uint32(J) < uint32(d) {
		w = J
		goto aj
	}
	b = J
	goto a
al:
	ai = ah + x
	goto am
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = c
an:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if K == k {
		b = l
		goto a
	}
	if 255 < uint32(k) {
		goto ao
	}
	if uint32(k+-65) < 26 {
		goto ap
	}
	aj = k
aq:
	if aj == K {
		b = l
		goto a
	}
	if uint32(k+-97) < 26 {
		goto ar
	}
	ak = k
as:
	if ak == K {
		b = l
		goto a
	}
ao:
	L = l + 2
	if uint32(L) < uint32(d) {
		l = L
		goto an
	}
	b = L
	goto a
ap:
	aj = k | 32
	goto aq
ar:
	ak = k & 95
	goto as
}
func Fn12723(m *base.Module, l0 int32) int32 {
	a := m.M
	var eQ, at, bQ, bR, bS, bT, bU, bV, eR, bW, aL, k, bX, bY, bZ, b0 int32
	var b1, eS, eT, b2, A, P, o, b3, au, av, b4, b5, ac, b6, aw, aM int32
	var b7, eU, B, b8, b9, ad, ca, ae, aN, cb, aO, aP, cc, aQ, cd, ax int32
	var ce, eV, aR, eW, eX, aS, aT, eY, aU, u, g, cf, cg, ay, eZ, az int32
	var e0, ch, ci, af, aA, cj, ck, cl, cm, cn, C, ag, aV, ah, co, cp int32
	var cq, p, e1, D, cr, cs, ai, ct, cu, cv, cw, cx, E, aW, aX, aY int32
	var cy, e2, aZ, a0, a1, a2, a3, cz, a4, a5, a6, a7, a8, cA, cB, e3 int32
	var a9, ba, cC, cD, cE, aj, ak, cF, e4, aB, e5, cG, e6, bb, bc, bd int32
	var j, h, e7, al, aC, cH, cI, cJ, cK, cL, F, am, be, an, cM, cN int32
	var d, ao, Q, aD, cO, cP, e8, cQ, cR, cS, e9, bf, cT, cU, fa, fb int32
	var fc, fd, bg, cV, bh, cW, cX, cY, cZ, z, fe, c0, c1, c2, ff, fg int32
	var R, c3, fh, c4, S, fi, c5, c6, x, fj, c7, c8, c9, da, db, dc int32
	var aE, G, dd, de, df, T, fk, fl, U, H, fm, dg, V, dh, di, dj int32
	var bi, aF, dk, dl, fn, fo, fp, dm, dn, do, W, bj, dp, l, f, fq int32
	var fr, bk, fs, ft, c, X, dq, dr, ds, fu, dt, fv, fw, n, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, fx, fy, fz, dD, dE, fA, fB, dF, dG int32
	var fC, fD, I, bl, dH, fE, aG, dI, fF, aH, fG, dJ, dK, dL, dM, dN int32
	var dO, v, fH, fI, bm, dP, fJ, y, bn, dQ, dR, dS, fK, bo, dT, dU int32
	var Y, bp, dV, dW, dX, fL, bq, J, fM, dY, dZ, d0, br, bs, bt, bu int32
	var d1, fN, bv, d2, d3, fO, fP, d4, d5, bw, i, b, aI, fQ, fR, fS int32
	var d6, fT, fU, fV, aJ, ap, d7, K, bx, fW, fX, aq, d8, d9, ea, eb int32
	var ec, L, ar, by, as, ed, ee, q, ef, eg, fY, fZ, f0, f1, bz, bA int32
	var eh, f2, r, ei, ej, bB, ek, el, em, f3, bC, en, eo, Z, bD, ep int32
	var eq, er, f4, bE, N, f5, es, et, eu, s, ev, ew, f6, ex, f7, bF int32
	var bG, aa, ey, ez, f8, e, bH, eA, eB, eC, f9, bI, eD, eE, ab, bJ int32
	var eF, eG, ga, O, bK, gb, eH, eI, eJ, t, eK, eL, gc, gd, bL, bM int32
	var eM, eN, ge, bN, bO, eO, aK, eP, gf, bP, gg, w int32
	var gh, gi int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eR, eS, eW, e0, e5, e9, fa, fo, fq, fx, fA, fN, fR, fU, fW, fZ
	_ = gg
	eQ = m.G0
	at = eQ - 16
	m.G0 = at
	bQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if bQ != 0 {
		A = bQ
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, _consts[24]))
	if bR != 0 {
		bV = bR
		goto M
	}
	bS = 0
	bT = 65536
	*(*int32)(unsafe.Add(a, _consts[25])) = bT
	*(*int64)(unsafe.Add(a, _consts[26])) = -1
	*(*int32)(unsafe.Add(a, _consts[27])) = bT
	bU = (at+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[24])) = bU
	*(*int32)(unsafe.Add(a, _consts[28])) = bS
	*(*int32)(unsafe.Add(a, _consts[29])) = bS
	bV = bU
M:
	eR = 0
	bW = 20544208
	*(*int32)(unsafe.Add(a, _consts[30])) = bW
	*(*int32)(unsafe.Add(a, _consts[31])) = bW
	*(*int32)(unsafe.Add(a, _consts[32])) = bV
	*(*int32)(unsafe.Add(a, _consts[33])) = -1
	aL = 21398832
	*(*int32)(unsafe.Add(a, _consts[34])) = aL
	*(*int32)(unsafe.Add(a, _consts[35])) = aL
	*(*int32)(unsafe.Add(a, _consts[36])) = aL
	k = -256
N:
	bX = k + 20544008
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37]))) = bX
	bY = k + 20544000
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = bY
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = bY
	bZ = k + 20544016
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = bX
	b0 = k + 20544024
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))) = b0
	b1 = k + 32
	if b1 != 0 {
		k = b1
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 56
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[47])) = eT
	b2 = 20544216
	*(*int32)(unsafe.Add(a, _consts[23])) = b2
	*(*int32)(unsafe.Add(a, _consts[48])) = 21398768
	*(*int32)(unsafe.Add(a, _consts[49])) = 21398769
	A = b2
L:
	if 236 < uint32(l0) {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(l0) < 11 {
		goto P
	}
	o = (l0 + 19) & 496
Q:
	b3 = 3
	au = int32(uint32(o) >> (uint(b3) % 32))
	av = int32(uint32(P) >> (uint(au) % 32))
	if av&b3 == 0 {
		goto R
	}
	b4 = 1
	b5 = av&b4 | au ^ b4
	ac = b5 << 3
	b6 = ac + 20543744
	aw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51])))
	aM = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if b6 != aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = P & base.I32_rotl(int32(-2), b5)
T:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ac | 3
	b7 = aw + ac
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = eU | 1
	w = aw + 8
a:
	m.G0 = at + 16
	return w
l:
	if af == 0 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eL = eK << 2
	gc = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[38])))
	if g != gc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[38]))) = t
	if t != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = aS & base.I32_rotl(int32(-2), eK)
h:
	if 15 < uint32(u) {
		goto V
	}
	eM = u | o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eM | 3
	eN = g + eM
	ge = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = ge | 1
W:
	w = g + 8
	goto a
m:
	if al == 0 {
		aa = D
		goto i
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ew = ev << 2
	f6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[38])))
	if h != f6 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[38]))) = s
	if s != 0 {
		goto p
	}
	ex = D & base.I32_rotl(int32(-2), ev)
	*(*int32)(unsafe.Add(a, _consts[52])) = ex
	aa = ex
i:
	if 15 < uint32(j) {
		goto Y
	}
	ey = j | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ey | 3
	ez = h + ey
	f8 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = f8 | 1
j:
	w = h + 8
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	fP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fP + l
	d4 = -8
	d5 = 15
	bw = f + (d4-f)&d5
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = d | 3
	i = bl + (d4-bl)&d5
	b = bw + d
	aI = i - b
	fQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if i != fQ {
		goto aa
	}
	fR = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = b
	fS = *(*int32)(unsafe.Add(a, _consts[48]))
	d6 = fS + aI
	*(*int32)(unsafe.Add(a, _consts[48])) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6 | 1
g:
	w = bw + 8
	goto a
d:
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	w = fO
	goto a
e:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[36]))
	bk = fr + l
	*(*int32)(unsafe.Add(a, _consts[36])) = bk
	fs = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(bk) <= uint32(fs) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = bk
ab:
	ft = 0
	c = *(*int32)(unsafe.Add(a, _consts[23]))
	if c == ft {
		goto ac
	}
	X = 20544152
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(X)))
	dr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if f == dq+dr {
		goto ae
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if ds != 0 {
		X = ds
		goto ad
	}
n:
	fD = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(fD) <= uint32(f) {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = f
af:
	I = 20544152
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if bl == f+l {
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if dH != 0 {
		I = dH
		goto ag
	}
ai:
	aG = 20544152
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(c) < uint32(dI) {
		goto ak
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = dI + fF
	if uint32(c) < uint32(aH) {
		goto al
	}
ak:
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aG = fG
	goto aj
q:
	if 2147483646 < uint32(z) {
		goto d
	}
	if z != 0 {
		goto am
	}
	W = base.MemorySize(m) * 65536
r:
	bj = base.MemorySize(m) * 65536
	if W == -1 {
		goto d
	}
	if bj == -1 {
		goto d
	}
	if uint32(bj) <= uint32(W) {
		goto d
	}
	dp = bj - W
	if uint32(dp) <= uint32(d+56) {
		goto d
	}
	l = dp
	f = W
	goto e
b:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = fp | 4
	goto q
an:
	if T != -1 {
		l = G
		f = T
		goto e
	}
	goto b
ao:
	s = 0
	goto m
ap:
	t = 0
	goto l
c:
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(ao) < uint32(d) {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, _consts[55]))
	aD = ao - d
	if uint32(aD) < 16 {
		goto ar
	}
	cO = Q + d
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aD | 1
	*(*int32)(unsafe.Add(a, uint32(Q+ao))) = aD
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d | 3
	cR = aD
	cS = cO
as:
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = cR
	*(*int32)(unsafe.Add(a, _consts[55])) = cS
	w = Q + 8
	goto a
O:
	if 4294967231 < uint32(l0) {
		d = -1
		goto c
	}
	cq = l0 + 19
	p = cq & -16
	e1 = 0
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	if D == e1 {
		d = p
		goto c
	}
	if 16777196 < uint32(l0) {
		ai = 31
		goto at
	}
	cr = base.I32_clz(int32(uint32(cq) >> 8))
	cs = 1
	ai = int32(uint32(p)>>(uint(38-cr)%32))&cs - cr<<(uint(cs)%32) + 62
at:
	ct = 0 - p
	cu = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[38])))
	if cu != 0 {
		goto au
	}
	cv = 0
	a5 = cv
	a6 = ct
	a7 = cv
av:
	if a5|a7 != 0 {
		a9 = a5
		ba = a7
		goto aw
	}
	a8 = 0
	cA = int32(2) << (uint(ai) % 32)
	cB = int32(int64(cA)|int64(a8-cA)) & D
	if cB == a8 {
		d = p
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cB)<<2)+uint32(_consts[38])))
	a9 = e3
	ba = a8
aw:
	if a9 == 0 {
		j = a6
		h = ba
		goto ax
	}
	cC = a9
	cD = a6
	cE = ba
ay:
	aj = cC
	ak = cD
	cF = cE
az:
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aB = e4&-8 - p
	e5 = base.B2i32(uint32(aB) < uint32(ak))
	cG = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if cG != 0 {
		bb = cG
		goto aA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bb = e6
aA:
	if uint32(aB) < uint32(ak) {
		goto aB
	}
	bc = ak
aC:
	if uint32(aB) < uint32(ak) {
		goto aD
	}
	bd = cF
aE:
	if bb != 0 {
		aj = bb
		ak = bc
		cF = bd
		goto az
	}
	j = bc
	h = bd
ax:
	if h == 0 {
		d = p
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(e7-p) <= uint32(j) {
		d = p
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aC == h {
		goto aF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cH
	s = aC
	goto m
R:
	B = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(o) <= uint32(B) {
		d = o
		goto c
	}
	if av == 0 {
		goto aG
	}
	b8 = int32(2) << (uint(au) % 32)
	b9 = base.I32_ctz(av << (uint(au) % 32) & int32(int64(b8)|int64(0-b8)))
	ad = b9 << 3
	ca = ad + 20543744
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if ca != aN {
		goto aH
	}
	cb = P & base.I32_rotl(int32(-2), b9)
	*(*int32)(unsafe.Add(a, _consts[50])) = cb
	aO = cb
aI:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = o | 3
	aP = ad - o
	*(*int32)(unsafe.Add(a, uint32(ae+ad))) = aP
	cc = ae + o
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aP | 1
	if B == 0 {
		goto aJ
	}
	aQ = B & -8
	cd = aQ + 20543744
	ax = *(*int32)(unsafe.Add(a, _consts[55]))
	ce = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if aO&ce != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = int32(int64(aO) | int64(ce))
	aR = cd
aL:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[51]))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aR
aJ:
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = cc
	*(*int32)(unsafe.Add(a, _consts[54])) = aP
	w = ae + 8
	goto a
P:
	o = 16
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51]))) = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = b6
	goto T
aG:
	eX = 0
	aS = *(*int32)(unsafe.Add(a, _consts[52]))
	if aS == eX {
		d = o
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aS)<<2)+uint32(_consts[38])))
	eY = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = aT
	u = eY&-8 - o
	g = aT
aM:
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if cf != 0 {
		ay = cf
		goto aN
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if cg == 0 {
		goto aO
	}
	ay = cg
aN:
	eZ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = eZ&-8 - o
	e0 = base.B2i32(uint32(az) < uint32(u))
	if uint32(az) < uint32(u) {
		goto aP
	}
	ch = u
aQ:
	if uint32(az) < uint32(u) {
		goto aR
	}
	ci = g
aS:
	aU = ay
	u = ch
	g = ci
	goto aM
aH:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ca
	aO = P
	goto aI
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[51])))
	aR = eV
	goto aL
aO:
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA == g {
		goto aT
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cj
	t = aA
	goto l
aP:
	ch = az
	goto aQ
aR:
	ci = ay
	goto aS
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ck == 0 {
		goto aU
	}
	cm = ck
	cn = g + 20
aV:
	ag = cm
	ah = cn
	C = ag
	aV = ah
s:
	co = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if co != 0 {
		ag = co
		ah = C + 20
		C = ag
		aV = ah
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cp != 0 {
		ag = cp
		ah = C + 16
		C = ag
		aV = ah
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	t = C
	goto l
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cl == 0 {
		goto ap
	}
	cm = cl
	cn = g + 16
	goto aV
au:
	cw = 0
	if ai == 31 {
		goto aW
	}
	cx = 25 - int32(uint32(ai)>>1)
aX:
	E = cu
	aW = cw
	aX = ct
	aY = p << (uint(cx) % 32)
	cy = 0
aY:
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = e2&-8 - p
	if uint32(aX) <= uint32(aZ) {
		a0 = aX
		a1 = cy
		goto t
	}
	if aZ != 0 {
		a0 = aZ
		a1 = E
		goto t
	}
	cC = E
	cD = 0
	cE = E
	goto ay
aW:
	cx = cw
	goto aX
aZ:
	a5 = a4
	a6 = a0
	a7 = a1
	goto av
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(E+int32(uint32(aY)>>29)&4)+16))
	if a2 == a3 {
		goto a0
	}
	cz = a2
a1:
	if a2 != 0 {
		goto a2
	}
	a4 = aW
a3:
	if a3 != 0 {
		E = a3
		aW = a4
		aX = a0
		aY = aY << 1
		cy = a1
		goto aY
	}
	goto aZ
a0:
	cz = aW
	goto a1
a2:
	a4 = cz
	goto a3
aB:
	bc = aB
	goto aC
aD:
	bd = aj
	goto aE
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cI == 0 {
		goto a4
	}
	cK = cI
	cL = h + 20
a5:
	am = cK
	an = cL
	F = am
	be = an
u:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cM != 0 {
		am = cM
		an = F + 20
		F = am
		be = an
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cN != 0 {
		am = cN
		an = F + 16
		F = am
		be = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	s = F
	goto m
a4:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cJ == 0 {
		goto ao
	}
	cK = cJ
	cL = h + 16
	goto a5
aq:
	bf = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(bf) <= uint32(d) {
		goto a6
	}
	cT = A + d
	cU = bf - d
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cU | 1
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cT
	*(*int32)(unsafe.Add(a, _consts[48])) = cU
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d | 3
	w = A + 8
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao | 3
	cP = Q + ao
	e8 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = e8 | 1
	cQ = 0
	cR = cQ
	cS = cQ
	goto as
a6:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[24]))
	if fc == fb {
		goto a7
	}
	fd = *(*int32)(unsafe.Add(a, _consts[25]))
	bh = fd
a8:
	cW = 0
	cX = d + 71
	cY = bh + cX
	cZ = cW - bh
	z = cY & cZ
	if uint32(d) < uint32(z) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	w = cW
	goto a
a7:
	bg = 65536
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bg
	*(*int64)(unsafe.Add(a, _consts[26])) = -1
	*(*int32)(unsafe.Add(a, _consts[27])) = bg
	*(*int32)(unsafe.Add(a, _consts[24])) = (at+12)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[28])) = cV
	*(*int32)(unsafe.Add(a, _consts[29])) = cV
	bh = bg
	goto a8
a9:
	fe = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[56]))
	if c0 == fe {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[36]))
	c2 = c1 + z
	if uint32(c2) <= uint32(c1) {
		goto ba
	}
	if uint32(c2) <= uint32(c0) {
		goto v
	}
ba:
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	w = ff
	goto a
v:
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if fg&4 != 0 {
		goto q
	}
	if A == 0 {
		goto bb
	}
	R = 20544152
bc:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(A) < uint32(c3) {
		goto bd
	}
	fh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(A) < uint32(c3+fh) {
		goto be
	}
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c4 != 0 {
		R = c4
		goto bc
	}
bb:
	S = base.MemorySize(m) * 65536
	if S == -1 {
		goto b
	}
	fi = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[27]))
	c6 = c5 + -1
	if c6&S == fi {
		x = z
		goto bf
	}
	x = z - S + (c6+S)&(0-c5)
bf:
	if uint32(x) <= uint32(d) {
		goto b
	}
	if 2147483646 < uint32(x) {
		goto b
	}
	fj = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[56]))
	if c7 == fj {
		goto bg
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[36]))
	c9 = c8 + x
	if uint32(c9) <= uint32(c8) {
		goto b
	}
	if uint32(c7) < uint32(c9) {
		goto b
	}
bg:
	if x != 0 {
		goto bh
	}
	aE = base.MemorySize(m) * 65536
w:
	if aE != S {
		U = aE
		H = x
		goto x
	}
	l = x
	f = S
	goto e
x:
	if uint32(d+72) <= uint32(H) {
		goto y
	}
	if U == -1 {
		goto y
	}
	fm = 0
	dg = *(*int32)(unsafe.Add(a, _consts[25]))
	V = (cX - H + dg) & (fm - dg)
	if uint32(V) <= 2147483646 {
		goto bi
	}
	l = H
	f = U
	goto e
be:
	G = (cY - bf) & cZ
	if 2147483646 < uint32(G) {
		goto b
	}
	if G != 0 {
		goto bj
	}
	T = base.MemorySize(m) * 65536
z:
	fk = *(*int32)(unsafe.Add(a, uint32(R)))
	fl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if T == fk+fl {
		goto an
	}
	U = T
	H = G
	goto x
bh:
	da = 65536
	db = base.I32_div_u_s(x, da)
	if x-db*da != 0 {
		goto A
	}
	if x <= -1 {
		goto A
	}
	dc = base.MemoryGrow(m, db)
	a = m.M
	if dc != -1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	aE = -1
	goto w
A:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	aE = dc * 65536
	goto w
bj:
	dd = 65536
	de = base.I32_div_u_s(G, dd)
	if G-de*dd != 0 {
		goto B
	}
	if G <= -1 {
		goto B
	}
	df = base.MemoryGrow(m, de)
	a = m.M
	if df != -1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	T = -1
	goto z
B:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	T = df * 65536
	goto z
y:
	if U != -1 {
		l = H
		f = U
		goto e
	}
	goto b
bi:
	if V != 0 {
		goto bm
	}
	bi = base.MemorySize(m) * 65536
C:
	if bi != -1 {
		l = V + H
		f = U
		goto e
	}
	aF = 0 - H
	if aF != 0 {
		goto bn
	}
D:
	goto b
bm:
	dh = 65536
	di = base.I32_div_u_s(V, dh)
	if V-di*dh != 0 {
		goto E
	}
	if V <= -1 {
		goto E
	}
	dj = base.MemoryGrow(m, di)
	a = m.M
	if dj != -1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	bi = -1
	goto C
E:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	bi = dj * 65536
	goto C
bn:
	dk = 65536
	dl = base.I32_div_u_s(aF, dk)
	if aF-dl*dk != 0 {
		goto F
	}
	if aF <= -1 {
		goto F
	}
	fn = base.MemoryGrow(m, dl)
	a = m.M
	if fn != -1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	goto D
F:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	goto D
am:
	dm = 65536
	dn = base.I32_div_u_s(z, dm)
	if z-dn*dm != 0 {
		goto G
	}
	if z <= -1 {
		goto G
	}
	do = base.MemoryGrow(m, dn)
	a = m.M
	if do != -1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 48
	W = -1
	goto r
G:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	W = do * 65536
	goto r
k:
	d1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(d1) <= uint32(d) {
		goto d
	}
	fN = 0
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	d2 = bv + d
	d3 = d1 - d
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d3 | 1
	*(*int32)(unsafe.Add(a, _consts[48])) = d3
	*(*int32)(unsafe.Add(a, _consts[23])) = d2
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = d | 3
	w = bv + 8
	goto a
ae:
	if uint32(f) <= uint32(c) {
		goto n
	}
	if uint32(c) < uint32(dq) {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if fz&8 != 0 {
		goto n
	}
	dD = (-8 - c) & 15
	dE = c + dD
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[48]))
	dF = fB + l
	dG = dF - dD
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dG | 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dr + l
	fC = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[47])) = fC
	*(*int32)(unsafe.Add(a, _consts[48])) = dG
	*(*int32)(unsafe.Add(a, _consts[23])) = dE
	*(*int32)(unsafe.Add(a, uint32(c+dF)+4)) = 56
	goto k
ac:
	fu = 0
	dt = *(*int32)(unsafe.Add(a, _consts[31]))
	if dt == fu {
		goto br
	}
	if uint32(dt) <= uint32(f) {
		goto bs
	}
br:
	*(*int32)(unsafe.Add(a, _consts[31])) = f
bs:
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = l
	*(*int32)(unsafe.Add(a, _consts[30])) = f
	*(*int32)(unsafe.Add(a, _consts[33])) = -1
	fw = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[32])) = fw
	*(*int32)(unsafe.Add(a, _consts[57])) = fv
	n = -256
bt:
	du = n + 20544008
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))) = du
	dv = n + 20544000
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38]))) = dv
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = dv
	dw = n + 20544016
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41]))) = du
	dx = n + 20544024
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42]))) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = dx
	dy = n + 32
	if dy != 0 {
		n = dy
		goto bt
	}
	dz = (-8 - f) & 15
	dA = f + dz
	dB = l + -56
	dC = dB - dz
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dC | 1
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[47])) = fy
	*(*int32)(unsafe.Add(a, _consts[48])) = dC
	*(*int32)(unsafe.Add(a, _consts[23])) = dA
	*(*int32)(unsafe.Add(a, uint32(f+dB)+4)) = 56
	goto k
ah:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if fE&8 == 0 {
		goto Z
	}
	goto ai
al:
	dJ = 15
	dK = (-8 - f) & dJ
	dL = f + dK
	dM = l + -56
	dN = dM - dK
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dN | 1
	*(*int32)(unsafe.Add(a, uint32(f+dM)+4)) = 56
	dO = aH + (55-aH)&dJ + -63
	if uint32(dO) < uint32(c+16) {
		goto bu
	}
	v = dO
bv:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 35
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[47])) = fI
	*(*int32)(unsafe.Add(a, _consts[48])) = dN
	*(*int32)(unsafe.Add(a, _consts[23])) = dL
	gh = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gi
	*(*int32)(unsafe.Add(a, _consts[58])) = v + 8
	*(*int32)(unsafe.Add(a, _consts[34])) = l
	*(*int32)(unsafe.Add(a, _consts[30])) = f
	*(*int32)(unsafe.Add(a, _consts[57])) = fH
	bm = v + 36
bw:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 7
	dP = bm + 4
	if uint32(dP) < uint32(aH) {
		bm = dP
		goto bw
	}
	if v == c {
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fJ & -2
	y = v - c
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y | 1
	if 255 < uint32(y) {
		goto bx
	}
	bn = y & 248
	dQ = bn + 20543744
	dR = *(*int32)(unsafe.Add(a, _consts[50]))
	dS = int32(1) << (uint(int32(uint32(y)>>3)) % 32)
	if dR&dS != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = int32(int64(dR) | int64(dS))
	bo = dQ
bz:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[51]))) = c
	br = bo
	bs = dQ
	bt = 12
	bu = 8
H:
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = br
	*(*int32)(unsafe.Add(a, uint32(c+bt))) = bs
	goto k
bu:
	v = c
	goto bv
bx:
	if 16777215 < uint32(y) {
		Y = 31
		goto bA
	}
	dT = base.I32_clz(int32(uint32(y) >> 8))
	dU = 1
	Y = int32(uint32(y)>>(uint(38-dT)%32))&dU | dT<<(uint(dU)%32) ^ 62
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bp = Y << 2
	dV = *(*int32)(unsafe.Add(a, _consts[52]))
	dW = int32(1) << (uint(Y) % 32)
	if dV&dW != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[38]))) = c
	*(*int32)(unsafe.Add(a, _consts[52])) = int32(int64(dV) | int64(dW))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bp + 20544008
bC:
	br = c
	bs = c
	bt = 8
	bu = 12
	goto H
by:
	fK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[51])))
	bo = fK
	goto bz
bD:
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0
	br = J
	bs = 0
	bt = 24
	bu = 12
	goto H
bB:
	if Y == 31 {
		goto bE
	}
	dX = 25 - int32(uint32(Y)>>1)
bF:
	fL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[38])))
	bq = y << (uint(dX) % 32)
	J = fL
bG:
	fM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fM&-8 == y {
		goto bD
	}
	dY = J + int32(uint32(bq)>>29)&4
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if dZ != 0 {
		bq = bq << 1
		J = dZ
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dY+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	goto bC
bE:
	dX = 0
	goto bF
aa:
	fT = *(*int32)(unsafe.Add(a, _consts[55]))
	if i == fT {
		fU = 0
		*(*int32)(unsafe.Add(a, _consts[55])) = b
		fV = *(*int32)(unsafe.Add(a, _consts[54]))
		aJ = fV + aI
		*(*int32)(unsafe.Add(a, _consts[54])) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ | 1
		*(*int32)(unsafe.Add(a, uint32(b+aJ))) = aJ
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&3 != 1 {
		r = aI
		ei = ap
		ej = i
		goto bH
	}
	d7 = ap & -8
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 255 < uint32(ap) {
		goto bI
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != bx {
		goto bJ
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = fX & base.I32_rotl(int32(-2), int32(uint32(ap)>>3))
f:
	eh = i + d7
	f2 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	r = d7 + aI
	ei = f2
	ej = eh
bH:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ei & -2
	*(*int32)(unsafe.Add(a, uint32(b+r))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r | 1
	if 255 < uint32(r) {
		goto bK
	}
	bB = r & 248
	ek = bB + 20543744
	el = *(*int32)(unsafe.Add(a, _consts[50]))
	em = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if el&em != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = int32(int64(el) | int64(em))
	bC = ek
bM:
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[51]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	goto g
bI:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if K == i {
		goto bN
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d8
	q = K
I:
	if aq == 0 {
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eg = ef << 2
	fY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[38])))
	if i != fY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[38]))) = q
	if q != 0 {
		goto J
	}
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = f0 & base.I32_rotl(int32(-2), ef)
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = K
	goto f
bN:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if d9 == 0 {
		goto bP
	}
	eb = d9
	ec = i + 20
bQ:
	ar = eb
	as = ec
	L = ar
	by = as
K:
	ed = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ed != 0 {
		ar = ed
		as = L + 20
		L = ar
		by = as
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ee != 0 {
		ar = ee
		as = L + 16
		L = ar
		by = as
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	q = L
	goto I
bR:
	q = 0
	goto I
bP:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ea == 0 {
		goto bR
	}
	eb = ea
	ec = i + 16
	goto bQ
J:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aq
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bz == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = q
bS:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bA == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = q
	goto f
bO:
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if f1 != i {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = q
bU:
	if q == 0 {
		goto f
	}
	goto J
bT:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = q
	goto bU
bK:
	if 16777215 < uint32(r) {
		Z = 31
		goto bV
	}
	en = base.I32_clz(int32(uint32(r) >> 8))
	eo = 1
	Z = int32(uint32(r)>>(uint(38-en)%32))&eo | en<<(uint(eo)%32) ^ 62
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bD = Z << 2
	ep = *(*int32)(unsafe.Add(a, _consts[52]))
	eq = int32(1) << (uint(Z) % 32)
	if ep&eq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[38]))) = b
	*(*int32)(unsafe.Add(a, _consts[52])) = int32(int64(ep) | int64(eq))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD + 20544008
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto g
bL:
	f3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[51])))
	bC = f3
	goto bM
bW:
	if Z == 31 {
		goto bX
	}
	er = 25 - int32(uint32(Z)>>1)
bY:
	f4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[38])))
	bE = r << (uint(er) % 32)
	N = f4
bZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if f5&-8 == r {
		goto b0
	}
	es = N + int32(uint32(bE)>>29)&4
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	if et != 0 {
		bE = bE << 1
		N = et
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(es+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto g
bX:
	er = 0
	goto bY
b0:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = al
	bF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bF == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = s
b1:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bG == 0 {
		aa = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = s
	aa = D
	goto i
X:
	f7 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if f7 != h {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = s
b3:
	if s == 0 {
		aa = D
		goto i
	}
	goto p
b2:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = s
	goto b3
Y:
	e = h + p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(e+j))) = j
	if 255 < uint32(j) {
		goto b4
	}
	bH = j & 248
	eA = bH + 20543744
	eB = *(*int32)(unsafe.Add(a, _consts[50]))
	eC = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if eB&eC != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = int32(int64(eB) | int64(eC))
	bI = eA
b6:
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[51]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI
	goto j
b4:
	if 16777215 < uint32(j) {
		ab = 31
		goto b7
	}
	eD = base.I32_clz(int32(uint32(j) >> 8))
	eE = 1
	ab = int32(uint32(j)>>(uint(38-eD)%32))&eE | eD<<(uint(eE)%32) ^ 62
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bJ = ab << 2
	eF = int32(1) << (uint(ab) % 32)
	if aa&eF != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[38]))) = e
	*(*int32)(unsafe.Add(a, _consts[52])) = int32(int64(aa) | int64(eF))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bJ + 20544008
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	goto j
b5:
	f9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[51])))
	bI = f9
	goto b6
b8:
	if ab == 31 {
		goto b9
	}
	eG = 25 - int32(uint32(ab)>>1)
ca:
	ga = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[38])))
	O = ga
	bK = j << (uint(eG) % 32)
cb:
	gb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if gb&-8 == j {
		goto cc
	}
	eH = O + int32(uint32(bK)>>29)&4
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	if eI != 0 {
		O = eI
		bK = bK << 1
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eH+16))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	goto j
b9:
	eG = 0
	goto ca
cc:
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eJ
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = af
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bL == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = t
cd:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = t
	goto h
U:
	gd = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if gd != g {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = t
cf:
	if t == 0 {
		goto h
	}
	goto o
ce:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = t
	goto cf
V:
	bN = g + o
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = u | 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o | 3
	*(*int32)(unsafe.Add(a, uint32(bN+u))) = u
	if B == 0 {
		goto cg
	}
	bO = B & -8
	eO = bO + 20543744
	aK = *(*int32)(unsafe.Add(a, _consts[55]))
	eP = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if eP&P != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = int32(int64(eP) | int64(P))
	bP = eO
ci:
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[51]))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = eO
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bP
cg:
	gg = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bN
	*(*int32)(unsafe.Add(a, _consts[54])) = u
	goto W
ch:
	gf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[51])))
	bP = gf
	goto ci
}
