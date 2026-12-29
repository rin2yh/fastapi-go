//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80"
	"math"
	"unsafe"
)

func Fn164(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, i, p, N, O, aS, P, Q, R, S, aT, T, aU, U, aV int32
	var y, V, W, j, q, X, Y, aW, Z, aa, ab, ac, aX, aY, ad, r int32
	var aZ, a0, a1, ae, af, ag, a2, a3, a4, z, a5, ah, a6, ai, aj, ak int32
	var al, k, l, am, A, n, a7, an, a8, ao, a9, ap, aq, o, ar, as int32
	var at, au, ba, bb, bc, B, bd, av, be, aw, ax, ay, d, s, b, bf int32
	var bg, C, bh, D, f, bi, c, az, aA, e, aB, t, u, bj, v, bk int32
	var bl, bm, bn, aC, bo, bp, aD, bq, E, aE, w, aF, aG, br, bs, aH int32
	var aI, bt, bu, F, bv, bw, bx, g, by, G, aJ, h, H, I, aK, bz int32
	var aL, bA, bB, bC, bD, bE, aM, aN, aO, bF, aP, bG, bH, x, bI, bJ int32
	var bK, bL, aQ, bM, J, aR, bN int32
	_, _, _, _, _, _ = a0, bg, bh, bi, bJ, bL
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		J = T
		goto c
	}
	U = l0 + 8
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	y = Fn165(m, l0)
	a = m.M
	if y == 0 {
		goto h
	}
	V = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	if W == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aT, 16915269)
	a = m.M
	goto g
n:
	p = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(i+788)))
	O = 8192
	if uint32(N+O) < uint32(p) {
		S = 0
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aS != 0 {
		Q = 1
		R = N
		goto q
	}
	Fn3722(m, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Q = base.B2i32(uint32(p) <= uint32(P+O))
	R = P
q:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(p))
p:
	m.G0 = p
	if S == 0 {
		goto g
	}
	goto f
c:
	aR = l0 + 88
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + -1
	return J
h:
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	J = T
	goto c
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = Fn2362(m, 4)
	a = m.M
	if r != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1132(m, aZ)
	a = m.M
a:
	aQ = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aX, 16915269)
	a = m.M
	goto j
o:
	q = m.G0
	X = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Y = 8192
	if uint32(X+Y) < uint32(q) {
		ac = 0
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aW != 0 {
		aa = 1
		ab = X
		goto t
	}
	Fn3722(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j+788)))
	aa = base.B2i32(uint32(q) <= uint32(Z+Y))
	ab = Z
t:
	ac = aa & base.B2i32(uint32(ab+-16384) <= uint32(q))
s:
	m.G0 = q
	if ac == 0 {
		goto j
	}
	goto i
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		goto a
	}
	ae = 0
	af = 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if ag != a2 {
		z = ag
		goto u
	}
	a3 = Fn64(m, l0)
	a = m.M
	if a3 < 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = a4
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(a5+z<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 != af {
		ai = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	ai = ah
w:
	aj = ai
x:
	if aj == 0 {
		d = r
		s = ad
		b = ae
		goto b
	}
	ak = Fn165(m, l0)
	a = m.M
	if ak == 0 {
		d = r
		s = ad
		b = ae
		goto b
	}
	al = 0
	k = r
	l = al
	am = ak
	A = al
	n = 1
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		goto k
	}
	an = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ao == an {
		ap = an
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = a9
z:
	if ap == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, k)
	a = m.M
	goto a
A:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn1132(m, bK)
	a = m.M
	goto a
B:
	Fn2365(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = Fn1132(m, bI)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	bf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto C
	}
	bg = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto A
	}
	if b < 1 {
		goto l
	}
	az = b & 3
	if uint32(b) < 4 {
		aE = 0
		goto D
	}
	aA = 0
	e = aA
	aB = aA
E:
	t = 4
	u = c + t
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	v = d + e
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bj+e))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bl+e+t))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = 8
	bo = *(*int32)(unsafe.Add(a, uint32(v+aC)))
	*(*int32)(unsafe.Add(a, uint32(bn+e+aC))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = 12
	bq = *(*int32)(unsafe.Add(a, uint32(v+aD)))
	*(*int32)(unsafe.Add(a, uint32(bp+e+aD))) = bq
	E = aB + t
	if b&2147483644 != E {
		e = e + 16
		aB = E
		goto E
	}
	if az == 0 {
		goto l
	}
	aE = E
D:
	w = aE << 2
	aF = az
F:
	aG = 4
	br = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	bs = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(br+w))) = bs
	aH = aF + -1
	if aH != 0 {
		w = w + aG
		aF = aH
		goto F
	}
l:
	Fn2365(m, d)
	a = m.M
	aI = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + -1
	if c != 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = Fn3603(m, 1, bu)
	a = m.M
	if F != 0 {
		goto H
	}
	x = 0
e:
	J = x
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto x
I:
	d = o
	s = as
	b = l + 1
	goto b
J:
	d = o
	s = as
	b = l + 1
	goto b
k:
	if l != n {
		o = k
		ar = n
		goto K
	}
	aq = Fn2364(m, k, n<<3)
	a = m.M
	if aq == 0 {
		goto B
	}
	o = aq
	ar = n << 1
K:
	*(*int32)(unsafe.Add(a, uint32(o+A))) = am
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != ba {
		B = au
		goto L
	}
	bb = Fn64(m, l0)
	a = m.M
	if bb < 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bc
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bd+B<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if be != at {
		aw = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aw = av
N:
	ax = aw
O:
	if ax == 0 {
		goto J
	}
	ay = Fn165(m, l0)
	a = m.M
	if ay == 0 {
		goto I
	}
	k = o
	l = l + 1
	am = ay
	A = A + 4
	n = ar
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto O
C:
	if b != 0 {
		goto P
	}
	C = 0
Q:
	if !(uint32(C) < 4294967284) {
		bh = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	D = C + 12
	f = Fn4698(m, bf, D)
	a = m.M
	if f != 0 {
		goto R
	}
	bi = Fn4137(m)
	a = m.M
	c = 0
	goto d
P:
	C = b<<2 + -4
	goto Q
R:
	if D == 0 {
		goto S
	}
	base.MemoryFill(m, f, int32(0), D)
S:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bw+1, bx)
	a = m.M
	if g != 0 {
		goto T
	}
	x = 0
	goto e
H:
	bv = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	x = F
	goto e
T:
	by = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(by))) = y
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G < 2 {
		goto m
	}
	if G == 2 {
		aN = 1
		goto U
	}
	aJ = G + -1
	h = 4
	H = 0
V:
	I = 4
	aK = g + I
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = c + I
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bz+h))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+h)))
	*(*int32)(unsafe.Add(a, uint32(bC+h+I))) = bE
	aM = H + 2
	if aJ&-2 != aM {
		h = h + 8
		H = aM
		goto V
	}
	if aJ&1 == 0 {
		goto m
	}
	aN = H + 3
U:
	aO = 4
	bF = *(*int32)(unsafe.Add(a, uint32(g+aO)))
	aP = aN << 2
	bG = *(*int32)(unsafe.Add(a, uint32(c+aO)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+aP+-4)))
	*(*int32)(unsafe.Add(a, uint32(bF+aP))) = bH
m:
	x = g
	goto e
}
func Fn187(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, i, p, N, O, aS, P, Q, R, S, aT, T, aU, U, aV int32
	var y, V, W, j, q, X, Y, aW, Z, aa, ab, ac, aX, aY, ad, r int32
	var aZ, a0, a1, ae, af, ag, a2, a3, a4, z, a5, ah, a6, ai, aj, ak int32
	var al, k, l, am, A, n, a7, an, a8, ao, a9, ap, aq, o, ar, as int32
	var at, au, ba, bb, bc, B, bd, av, be, aw, ax, ay, d, s, b, bf int32
	var bg, C, bh, D, f, bi, c, az, aA, e, aB, t, u, bj, v, bk int32
	var bl, bm, bn, aC, bo, bp, aD, bq, E, aE, w, aF, aG, br, bs, aH int32
	var aI, bt, bu, F, bv, bw, bx, g, by, G, aJ, h, H, I, aK, bz int32
	var aL, bA, bB, bC, bD, bE, aM, aN, aO, bF, aP, bG, bH, x, bI, bJ int32
	var bK, bL, aQ, bM, J, aR, bN int32
	_, _, _, _, _, _ = a0, bg, bh, bi, bJ, bL
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		J = T
		goto c
	}
	U = l0 + 8
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	y = Fn402(m, l0)
	a = m.M
	if y == 0 {
		goto h
	}
	V = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	if W == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aT, 16915269)
	a = m.M
	goto g
n:
	p = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(i+788)))
	O = 8192
	if uint32(N+O) < uint32(p) {
		S = 0
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aS != 0 {
		Q = 1
		R = N
		goto q
	}
	Fn3722(m, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Q = base.B2i32(uint32(p) <= uint32(P+O))
	R = P
q:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(p))
p:
	m.G0 = p
	if S == 0 {
		goto g
	}
	goto f
c:
	aR = l0 + 88
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + -1
	return J
h:
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	J = T
	goto c
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = Fn2362(m, 4)
	a = m.M
	if r != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1132(m, aZ)
	a = m.M
a:
	aQ = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aX, 16915269)
	a = m.M
	goto j
o:
	q = m.G0
	X = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Y = 8192
	if uint32(X+Y) < uint32(q) {
		ac = 0
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aW != 0 {
		aa = 1
		ab = X
		goto t
	}
	Fn3722(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j+788)))
	aa = base.B2i32(uint32(q) <= uint32(Z+Y))
	ab = Z
t:
	ac = aa & base.B2i32(uint32(ab+-16384) <= uint32(q))
s:
	m.G0 = q
	if ac == 0 {
		goto j
	}
	goto i
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		goto a
	}
	ae = 0
	af = 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if ag != a2 {
		z = ag
		goto u
	}
	a3 = Fn64(m, l0)
	a = m.M
	if a3 < 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = a4
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(a5+z<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 != af {
		ai = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	ai = ah
w:
	aj = ai
x:
	if aj == 0 {
		d = r
		s = ad
		b = ae
		goto b
	}
	ak = Fn402(m, l0)
	a = m.M
	if ak == 0 {
		d = r
		s = ad
		b = ae
		goto b
	}
	al = 0
	k = r
	l = al
	am = ak
	A = al
	n = 1
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		goto k
	}
	an = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ao == an {
		ap = an
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = a9
z:
	if ap == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, k)
	a = m.M
	goto a
A:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn1132(m, bK)
	a = m.M
	goto a
B:
	Fn2365(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = Fn1132(m, bI)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	bf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto C
	}
	bg = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto A
	}
	if b < 1 {
		goto l
	}
	az = b & 3
	if uint32(b) < 4 {
		aE = 0
		goto D
	}
	aA = 0
	e = aA
	aB = aA
E:
	t = 4
	u = c + t
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	v = d + e
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bj+e))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bl+e+t))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = 8
	bo = *(*int32)(unsafe.Add(a, uint32(v+aC)))
	*(*int32)(unsafe.Add(a, uint32(bn+e+aC))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = 12
	bq = *(*int32)(unsafe.Add(a, uint32(v+aD)))
	*(*int32)(unsafe.Add(a, uint32(bp+e+aD))) = bq
	E = aB + t
	if b&2147483644 != E {
		e = e + 16
		aB = E
		goto E
	}
	if az == 0 {
		goto l
	}
	aE = E
D:
	w = aE << 2
	aF = az
F:
	aG = 4
	br = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	bs = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(br+w))) = bs
	aH = aF + -1
	if aH != 0 {
		w = w + aG
		aF = aH
		goto F
	}
l:
	Fn2365(m, d)
	a = m.M
	aI = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + -1
	if c != 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = Fn3603(m, 1, bu)
	a = m.M
	if F != 0 {
		goto H
	}
	x = 0
e:
	J = x
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto x
I:
	d = o
	s = as
	b = l + 1
	goto b
J:
	d = o
	s = as
	b = l + 1
	goto b
k:
	if l != n {
		o = k
		ar = n
		goto K
	}
	aq = Fn2364(m, k, n<<3)
	a = m.M
	if aq == 0 {
		goto B
	}
	o = aq
	ar = n << 1
K:
	*(*int32)(unsafe.Add(a, uint32(o+A))) = am
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != ba {
		B = au
		goto L
	}
	bb = Fn64(m, l0)
	a = m.M
	if bb < 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bc
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bd+B<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if be != at {
		aw = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aw = av
N:
	ax = aw
O:
	if ax == 0 {
		goto J
	}
	ay = Fn402(m, l0)
	a = m.M
	if ay == 0 {
		goto I
	}
	k = o
	l = l + 1
	am = ay
	A = A + 4
	n = ar
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto O
C:
	if b != 0 {
		goto P
	}
	C = 0
Q:
	if !(uint32(C) < 4294967284) {
		bh = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	D = C + 12
	f = Fn4698(m, bf, D)
	a = m.M
	if f != 0 {
		goto R
	}
	bi = Fn4137(m)
	a = m.M
	c = 0
	goto d
P:
	C = b<<2 + -4
	goto Q
R:
	if D == 0 {
		goto S
	}
	base.MemoryFill(m, f, int32(0), D)
S:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bw+1, bx)
	a = m.M
	if g != 0 {
		goto T
	}
	x = 0
	goto e
H:
	bv = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	x = F
	goto e
T:
	by = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(by))) = y
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G < 2 {
		goto m
	}
	if G == 2 {
		aN = 1
		goto U
	}
	aJ = G + -1
	h = 4
	H = 0
V:
	I = 4
	aK = g + I
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = c + I
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bz+h))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+h)))
	*(*int32)(unsafe.Add(a, uint32(bC+h+I))) = bE
	aM = H + 2
	if aJ&-2 != aM {
		h = h + 8
		H = aM
		goto V
	}
	if aJ&1 == 0 {
		goto m
	}
	aN = H + 3
U:
	aO = 4
	bF = *(*int32)(unsafe.Add(a, uint32(g+aO)))
	aP = aN << 2
	bG = *(*int32)(unsafe.Add(a, uint32(c+aO)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+aP+-4)))
	*(*int32)(unsafe.Add(a, uint32(bF+aP))) = bH
m:
	x = g
	goto e
}
func Fn229(m *base.Module, l0 int32) int32 {
	a := m.M
	var bb, e, S, T, n, v, U, V, bc, W, X, Y, Z, bd, aa, ab int32
	var be, bf, bg, ac, bh, bi, ad, o, bj, ae, bk, bl, af, z, ag, bm int32
	var f, h, ah, ai, bn, bo, aj, p, bp, ak, bq, i, al, br, am, bs int32
	var an, bt, ao, bu, bv, ap, bw, A, w, g, B, aq, q, x, ar, as int32
	var bx, at, au, av, aw, by, y, bz, r, bA, bB, bC, bD, ax, ay, az int32
	var C, aA, bE, bF, bG, D, bH, aB, bI, aC, aD, E, F, G, bJ, H int32
	var aE, I, aF, aG, s, aH, bK, bL, bM, bN, bO, bP, bQ, c, j, bR int32
	var aI, bS, aJ, bT, aK, bU, J, aL, bV, bW, bX, K, bY, aM, bZ, aN int32
	var aO, L, N, O, b0, P, aP, Q, aQ, aR, t, aS, b1, b2, b3, b4 int32
	var b5, b6, b7, d, k, b8, aT, b9, aU, ca, aV, cb, aW, b, aX, aY int32
	var cc, aZ, a0, cd, ce, a1, u, cf, a2, cg, l, a3, ch, a4, ci, a5 int32
	var cj, a6, ck, cl, a7, cm, R, a8, cn, co, cp, a9, ba int32
	bb = m.G0
	e = bb - 16
	m.G0 = e
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aa = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if ab != be {
		ac = ab
		goto v
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = bg
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+ac<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if ad == 0 {
		goto i
	}
	o = ad
x:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if bj != 1139 {
		goto y
	}
	ae = 8
	bk = *(*int32)(unsafe.Add(a, uint32(o+ae)))
	*(*int32)(unsafe.Add(a, uint32(l0+ae))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(e+aa))) = bl
	z = 1
j:
	if z == 0 {
		goto z
	}
	ag = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm + -1
k:
	co = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = co
A:
	m.G0 = e + 16
	return ba
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bd, 16915269)
	a = m.M
	goto h
u:
	v = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(n+788)))
	V = 8192
	if uint32(U+V) < uint32(v) {
		Z = 0
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bc != 0 {
		X = 1
		Y = U
		goto C
	}
	Fn3722(m, n)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n+788)))
	X = base.B2i32(uint32(v) <= uint32(W+V))
	Y = W
C:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(v))
B:
	m.G0 = v
	if Z == 0 {
		goto h
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = a9 + -1
	ba = 0
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cp = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a9 = cp + -1
	goto l
z:
	f = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = 1139
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if aj == 0 {
		goto D
	}
	p = aj
E:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp == ah {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ak != 0 {
		p = ak
		goto E
	}
D:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, bq, 16)
	a = m.M
	if i != 0 {
		goto G
	}
	A = -1
m:
	if A != 0 {
		goto n
	}
	w = l0 + 88
	g = l0 + 60
	B = h
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	if aq == 4000 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto I
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = -1
	goto j
i:
	z = 0
	goto j
y:
	af = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if af != 0 {
		o = af
		goto x
	}
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aX + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	goto k
n:
	a8 = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cn + -1
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = ai
	ap = 8
	bw = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	*(*int32)(unsafe.Add(a, uint32(p+ap))) = bw
	A = 0
	goto m
G:
	al = 4
	*(*int32)(unsafe.Add(a, uint32(i+al))) = ai
	br = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	am = br + h<<2
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 28
	bt = *(*int32)(unsafe.Add(a, uint32(bs+an)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bt
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ao = 8
	bu = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	*(*int32)(unsafe.Add(a, uint32(i+ao))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(bv+an))) = i
	A = 0
	goto m
q:
	y = 0
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if bz != 0 {
		b = y
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if r != bA {
		goto J
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC != 0 {
		b = y
		goto a
	}
J:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(bD+r<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	C = Fn229(m, l0)
	a = m.M
	if C == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bE {
		D = aA
		goto K
	}
	bF = Fn64(m, l0)
	a = m.M
	if bF < 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bG
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bH+D<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bI != 14 {
		aC = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aC = aB
M:
	aD = aC
N:
	if aD == 0 {
		goto c
	}
	E = Fn231(m, l0)
	a = m.M
	if E == 0 {
		goto c
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G+-1 < F {
		s = F
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = G<<2 + bJ + -4
	aE = G
O:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aF+-4) < 3 {
		goto P
	}
	if aF != 0 {
		s = I
		goto r
	}
P:
	aG = aE + -1
	if 0 < aG {
		H = H + -4
		aE = aG
		goto O
	}
	s = I
r:
	if s == 0 {
		b = F
		goto a
	}
	aH = 20
	bK = *(*int32)(unsafe.Add(a, uint32(s+aH)))
	bL = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if C != 0 {
		goto Q
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bO, 16875078)
	a = m.M
	j = bN
d:
	if j == 0 {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if bR == 0 {
		b = j
		goto a
	}
R:
	aI = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aJ == aI {
		aK = aI
		goto S
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bT
S:
	if aK == 0 {
		b = j
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, by, 16915269)
	a = m.M
	goto q
I:
	x = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(q+788)))
	as = 8192
	if uint32(ar+as) < uint32(x) {
		aw = 0
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bx != 0 {
		au = 1
		av = ar
		goto U
	}
	Fn3722(m, q)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q+788)))
	au = base.B2i32(uint32(x) <= uint32(at+as))
	av = at
U:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(x))
T:
	m.G0 = x
	if aw == 0 {
		goto q
	}
	goto o
a:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if cc != 0 {
		a9 = aY
		goto l
	}
	if b == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ <= B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	a0 = 1139
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+h<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if a1 == 0 {
		goto V
	}
	u = a1
W:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if cf == a0 {
		goto X
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if a2 != 0 {
		u = a2
		goto W
	}
V:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, cg, 16)
	a = m.M
	if l != 0 {
		goto Y
	}
	R = -1
s:
	if R == 0 {
		B = aZ
		goto H
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if bU != 0 {
		b = y
		goto a
	}
	J = Fn229(m, l0)
	a = m.M
	if J == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != bV {
		K = aL
		goto Z
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = bX
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(bY+K<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bZ != 15 {
		aN = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	aN = aM
ab:
	aO = aN
ac:
	if aO == 0 {
		goto e
	}
	L = Fn231(m, l0)
	a = m.M
	if L == 0 {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O+-1 < N {
		t = N
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = O<<2 + b0 + -4
	aP = O
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aQ+-4) < 3 {
		goto ae
	}
	if aQ != 0 {
		t = Q
		goto t
	}
ae:
	aR = aP + -1
	if 0 < aR {
		P = P + -4
		aP = aR
		goto ad
	}
	t = Q
t:
	if t == 0 {
		b = N
		goto a
	}
	aS = 20
	b1 = *(*int32)(unsafe.Add(a, uint32(t+aS)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	if J != 0 {
		goto af
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, b5, 16875078)
	a = m.M
	k = b4
f:
	if k == 0 {
		goto ag
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b8 == 0 {
		b = k
		goto a
	}
ag:
	aT = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aU == aT {
		aV = aT
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = ca
ah:
	if aV != 0 {
		goto b
	}
	b = k
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = 0
	goto N
Q:
	if E == 0 {
		bP = 0
		bQ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bQ, 16875042)
		a = m.M
		j = bP
		goto d
	}
	c = Fn4698(m, bM, 36)
	a = m.M
	if c == 0 {
		j = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bL
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bK
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+20))) = az
	*(*int32)(unsafe.Add(a, uint32(c+12))) = E
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	j = c
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if cb != 0 {
		b = y
		goto a
	}
	aW = Fn231(m, l0)
	a = m.M
	if aW != 0 {
		b = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	b = 0
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = 0
	goto ac
af:
	if L == 0 {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, b7, 16875042)
		a = m.M
		k = b6
		goto f
	}
	d = Fn4698(m, b3, 36)
	a = m.M
	if d == 0 {
		k = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b2
	*(*int32)(unsafe.Add(a, uint32(d+28))) = b1
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+20))) = az
	*(*int32)(unsafe.Add(a, uint32(d+12))) = L
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(d+4))) = J
	k = d
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = b
	a7 = 8
	cm = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	*(*int32)(unsafe.Add(a, uint32(u+a7))) = cm
	R = 0
	goto s
Y:
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(l+a3))) = b
	ch = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	a4 = ch + h<<2
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 28
	cj = *(*int32)(unsafe.Add(a, uint32(ci+a5)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cj
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	a6 = 8
	ck = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	*(*int32)(unsafe.Add(a, uint32(l+a6))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(cl+a5))) = l
	R = 0
	goto s
}
func Fn308(m *base.Module, l0 int32) {
	a := m.M
	var H, I, d, e, J, K, bx, L, N, O, P, by, bz, Q, c, bA int32
	var bB, bC, k, bD, R, bE, S, f, T, U, bF, bG, l, bH, n, bI int32
	var bJ, bK, bL, V, bM, bN, W, bO, X, bP, Y, o, Z, bQ, bR, bS int32
	var p, bT, bU, b, aa, bV, ab, bW, bX, ac, ad, bY, ae, bZ, q, af int32
	var ag, ah, ai, b0, aj, b1, ak, b2, al, b3, am, b4, b5, b6, r, b7 int32
	var an, b8, ao, g, s, ap, b9, ca, cb, t, cc, aq, cd, ar, as, ce int32
	var at, cf, cg, au, av, ch, aw, ci, u, ax, ay, az, aA, cj, aB, ck int32
	var aC, cl, aD, cm, aE, cn, co, cp, v, cq, aF, cr, aG, h, w, aH int32
	var cs, ct, cu, x, cv, aI, cw, aJ, aK, cx, aL, cy, cz, aM, aN, cA int32
	var aO, cB, y, aP, aQ, aR, aS, cC, aT, cD, aU, cE, aV, cF, cG, aW int32
	var cH, cI, cJ, z, cK, aX, cL, aY, aZ, a0, cM, cN, cO, A, cP, a1 int32
	var cQ, a2, i, B, a3, cR, cS, a4, a5, cT, a6, cU, C, a7, a8, a9 int32
	var ba, cV, bb, cW, bc, cX, bd, cY, cZ, be, c0, c1, c2, D, c3, bf int32
	var c4, bg, bh, bi, c5, c6, c7, E, c8, bj, c9, bk, j, F, bl, da int32
	var db, bm, bn, dc, bo, dd, G, bp, bq, br, bs, de, bt, df, bu, dg int32
	var bv, bw, dh int32
	_, _, _, _, _ = b0, cj, cC, cV, de
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto m
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz != 0 {
		goto a
	}
	Q = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != bA {
		k = c
		goto n
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = bC
n:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(bD+k<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if bE != 35 {
		S = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	S = R
p:
	f = S
q:
	if f == 0 {
		goto j
	}
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto r
	}
	bF = Fn4805(m)
	a = m.M
	bG = Fn3721(m, bF, 1)
	a = m.M
	if bG == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	l = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH != 0 {
		b = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != bI {
		goto k
	}
	bJ = Fn64(m, l0)
	a = m.M
	if -1 < bJ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	b = 0
b:
	aa = l0 + 88
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV + -1
	if b == 0 {
		goto j
	}
	ab = 0
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	bX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ac = 16
	ad = *(*int32)(unsafe.Add(a, uint32(f+ac)))
	bY = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bZ = m.G0
	q = bZ - ac
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	af = -5
	if ad == af {
		goto u
	}
	ag = ad + 1
v:
	ah = -5
	if ae == ah {
		goto w
	}
	ai = ae + 1
x:
	b0 = Fn89(m, l0, bW, bX, ag, bY, ai, 16994549, ab)
	a = m.M
	m.G0 = q + 16
	aj = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(b1+88)))
	if ak == aj {
		al = aj
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = b2
y:
	if al == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	bw = l0 + 88
	dh = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = dh + -1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, by, 16915269)
	a = m.M
	goto i
m:
	e = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(d+788)))
	K = 8192
	if uint32(J+K) < uint32(e) {
		P = 0
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if bx != 0 {
		N = 1
		O = J
		goto A
	}
	Fn3722(m, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d+788)))
	N = base.B2i32(uint32(e) <= uint32(L+K))
	O = L
A:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(e))
z:
	m.G0 = e
	if P == 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != b4 {
		r = am
		goto B
	}
	b5 = Fn64(m, l0)
	a = m.M
	if b5 < 0 {
		goto C
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = b6
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(b7+r<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if b8 != 16 {
		ao = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ao = an
D:
	g = ao
E:
	if g == 0 {
		goto d
	}
	s = Fn210(m, l0)
	a = m.M
	if s == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ap != b9 {
		t = ap
		goto F
	}
	ca = Fn64(m, l0)
	a = m.M
	if ca < 0 {
		goto G
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = cb
F:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(cc+t<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cd != 11 {
		ar = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ar = aq
H:
	as = ar
I:
	if as == 0 {
		goto d
	}
	ce = Fn165(m, l0)
	a = m.M
	if ce == 0 {
		goto d
	}
	at = 0
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	cg = *(*int32)(unsafe.Add(a, uint32(g+12)))
	au = 16
	av = *(*int32)(unsafe.Add(a, uint32(g+au)))
	ch = *(*int32)(unsafe.Add(a, uint32(s+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(s+32)))
	ci = m.G0
	u = ci - au
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	ax = -5
	if av == ax {
		goto J
	}
	ay = av + 1
K:
	az = -5
	if aw == az {
		goto L
	}
	aA = aw + 1
M:
	cj = Fn89(m, l0, cf, cg, ay, ch, aA, 16783844, at)
	a = m.M
	m.G0 = u + 16
	aB = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(ck+88)))
	if aC == aB {
		aD = aB
		goto N
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = cl
N:
	if aD == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto q
k:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bL+n<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(V+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(V+12)))
	W = Fn213(m, l0)
	a = m.M
	if W == 0 {
		goto c
	}
	bO = Fn70(m, l0, 700)
	a = m.M
	if bO == 0 {
		goto c
	}
	X = Fn213(m, l0)
	a = m.M
	if X == 0 {
		goto c
	}
	bP = Fn70(m, l0, 704)
	a = m.M
	if bP == 0 {
		goto c
	}
	Y = Fn165(m, l0)
	a = m.M
	if Y == 0 {
		goto c
	}
	o = Fn76(m, l0)
	a = m.M
	if o == 0 {
		b = l
		goto b
	}
	Z = 20
	bQ = *(*int32)(unsafe.Add(a, uint32(o+Z)))
	bR = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	p = Fn3490(m, X, W, Y, bN, bM, bQ, bR, bS)
	a = m.M
	if p == 0 {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT == 0 {
		b = p
		goto b
	}
O:
	bU = Fn4117(m)
	a = m.M
	if bU == 0 {
		b = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
t:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK != 0 {
		b = l
		goto b
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto l
u:
	ag = af
	goto v
w:
	ai = ah
	goto x
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE != cn {
		v = aE
		goto P
	}
	co = Fn64(m, l0)
	a = m.M
	if co < 0 {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = cp
P:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(cq+v<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cr != 35 {
		aG = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	aG = aF
R:
	h = aG
S:
	if h == 0 {
		goto e
	}
	w = Fn210(m, l0)
	a = m.M
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aH != cs {
		x = aH
		goto T
	}
	ct = Fn64(m, l0)
	a = m.M
	if ct < 0 {
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = cu
T:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(cv+x<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cw != 11 {
		aJ = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aJ = aI
V:
	aK = aJ
W:
	if aK == 0 {
		goto e
	}
	cx = Fn165(m, l0)
	a = m.M
	if cx == 0 {
		goto e
	}
	aL = 0
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	cz = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aM = 16
	aN = *(*int32)(unsafe.Add(a, uint32(h+aM)))
	cA = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(w+32)))
	cB = m.G0
	y = cB - aM
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aL
	aP = -5
	if aN == aP {
		goto X
	}
	aQ = aN + 1
Y:
	aR = -5
	if aO == aR {
		goto Z
	}
	aS = aO + 1
aa:
	cC = Fn89(m, l0, cy, cz, aQ, cA, aS, 16783896, aL)
	a = m.M
	m.G0 = y + 16
	aT = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(cD+88)))
	if aU == aT {
		aV = aT
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = cE
ab:
	if aV == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	as = 0
	goto I
J:
	ay = ax
	goto K
L:
	aA = az
	goto M
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cF != 0 {
		goto a
	}
	cG = Fn165(m, l0)
	a = m.M
	if cG == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aW != cH {
		z = aW
		goto ac
	}
	cI = Fn64(m, l0)
	a = m.M
	if cI < 0 {
		goto ad
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = cJ
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(cK+z<<2)))
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cL != 11 {
		aY = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aY = aX
ae:
	aZ = aY
af:
	if aZ == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a0 != cM {
		A = a0
		goto ag
	}
	cN = Fn64(m, l0)
	a = m.M
	if cN < 0 {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = cO
ag:
	cP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cP+A<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cQ != 16 {
		a2 = 0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	a2 = a1
ai:
	i = a2
aj:
	if i == 0 {
		goto f
	}
	B = Fn210(m, l0)
	a = m.M
	if B == 0 {
		goto f
	}
	a3 = 0
	cR = *(*int32)(unsafe.Add(a, _consts[3]))
	cS = *(*int32)(unsafe.Add(a, uint32(i+12)))
	a4 = 16
	a5 = *(*int32)(unsafe.Add(a, uint32(i+a4)))
	cT = *(*int32)(unsafe.Add(a, uint32(B+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(B+32)))
	cU = m.G0
	C = cU - a4
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a3
	a7 = -5
	if a5 == a7 {
		goto ak
	}
	a8 = a5 + 1
al:
	a9 = -5
	if a6 == a9 {
		goto am
	}
	ba = a6 + 1
an:
	cV = Fn89(m, l0, cR, cS, a8, cT, ba, 16911274, a3)
	a = m.M
	m.G0 = C + 16
	bb = 0
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(cW+88)))
	if bc == bb {
		bd = bb
		goto ao
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = cX
ao:
	if bd == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aK = 0
	goto W
X:
	aQ = aP
	goto Y
Z:
	aS = aR
	goto aa
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cY != 0 {
		goto a
	}
	cZ = Fn165(m, l0)
	a = m.M
	if cZ == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if be != c0 {
		D = be
		goto ap
	}
	c1 = Fn64(m, l0)
	a = m.M
	if c1 < 0 {
		goto aq
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = c2
ap:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(c3+D<<2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if c4 != 11 {
		bg = 0
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	bg = bf
ar:
	bh = bg
as:
	if bh == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bi != c5 {
		E = bi
		goto at
	}
	c6 = Fn64(m, l0)
	a = m.M
	if c6 < 0 {
		goto au
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = c7
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(c8+E<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if c9 != 35 {
		bk = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	bk = bj
av:
	j = bk
aw:
	if j == 0 {
		goto g
	}
	F = Fn210(m, l0)
	a = m.M
	if F == 0 {
		goto g
	}
	bl = 0
	da = *(*int32)(unsafe.Add(a, _consts[3]))
	db = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bm = 16
	bn = *(*int32)(unsafe.Add(a, uint32(j+bm)))
	dc = *(*int32)(unsafe.Add(a, uint32(F+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(F+32)))
	dd = m.G0
	G = dd - bm
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bl
	bp = -5
	if bn == bp {
		goto ax
	}
	bq = bn + 1
ay:
	br = -5
	if bo == br {
		goto az
	}
	bs = bo + 1
aA:
	de = Fn89(m, l0, da, db, bq, dc, bs, 16911328, bl)
	a = m.M
	m.G0 = G + 16
	bt = 0
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*int32)(unsafe.Add(a, uint32(df+88)))
	if bu == bt {
		bv = bt
		goto aB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	bv = dg
aB:
	if bv == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = 0
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto aj
ak:
	a8 = a7
	goto al
am:
	ba = a9
	goto an
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bh = 0
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto aw
ax:
	bq = bp
	goto ay
az:
	bs = br
	goto aA
}
func Fn426(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, d, I, J, j, t, K, L, a3, N, O, P, Q, a4, R, S int32
	var a5, a6, a7, T, a8, a9, U, k, ba, V, bb, bc, W, y, X, bd int32
	var l, e, Y, Z, be, bf, aa, n, bg, ab, bh, f, ac, bi, ad, bj int32
	var ae, bk, af, bl, bm, ag, bn, z, u, v, A, ah, o, w, ai, aj int32
	var bo, ak, al, am, an, bp, x, bq, B, br, bs, bt, bu, ao, bv, bw int32
	var ap, aq, bx, by, bz, ar, as, at, bA, au, p, av, bB, aw, bC, bD int32
	var bE, C, bF, ax, bG, ay, az, aA, bH, bI, bJ, D, bK, g, bL, bM int32
	var aB, aC, bN, bO, aD, bP, bQ, bR, bS, aE, q, aF, E, bT, F, aG int32
	var G, aH, aI, r, aJ, aK, bU, bV, bW, bX, bY, bZ, b0, b, h, b1 int32
	var aL, b2, aM, b3, aN, b4, c, aO, aP, b5, aQ, aR, aS, b6, b7, aT int32
	var s, b8, aU, b9, i, aV, ca, aW, cb, aX, cc, aY, cd, ce, aZ, cf int32
	var H, a0, cg, ch, a1 int32
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	R = 12
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	if S != a5 {
		T = S
		goto u
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = a7
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+T<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	if U == 0 {
		goto g
	}
	k = U
w:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if ba != 1085 {
		goto x
	}
	V = 8
	bb = *(*int32)(unsafe.Add(a, uint32(k+V)))
	*(*int32)(unsafe.Add(a, uint32(l0+V))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(d+R))) = bc
	y = 1
h:
	if y == 0 {
		goto y
	}
	X = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd + -1
i:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = ch
z:
	m.G0 = d + 16
	return a1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, a4, 16915269)
	a = m.M
	goto f
t:
	t = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(j+788)))
	L = 8192
	if uint32(K+L) < uint32(t) {
		Q = 0
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if a3 != 0 {
		O = 1
		P = K
		goto B
	}
	Fn3722(m, j)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = base.B2i32(uint32(t) <= uint32(N+L))
	P = N
B:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(t))
A:
	m.G0 = t
	if Q == 0 {
		goto f
	}
	goto e
y:
	l = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = 1085
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+e<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if aa == 0 {
		goto C
	}
	n = aa
D:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if bg == Y {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ab != 0 {
		n = ab
		goto D
	}
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn4698(m, bh, 16)
	a = m.M
	if f != 0 {
		goto F
	}
	z = -1
j:
	if z != 0 {
		goto k
	}
	u = l0 + 88
	v = l0 + 60
	A = e
G:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	if ah == 4000 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto H
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = -1
	goto h
g:
	y = 0
	goto h
x:
	W = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if W != 0 {
		k = W
		goto w
	}
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aO + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	goto i
k:
	a0 = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cg + -1
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = Z
	ag = 8
	bn = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	*(*int32)(unsafe.Add(a, uint32(n+ag))) = bn
	z = 0
	goto j
F:
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(f+ac))) = Z
	bi = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	ad = bi + e<<2
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = 28
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ae)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bk
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	af = 8
	bl = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	*(*int32)(unsafe.Add(a, uint32(f+af))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(bm+ae))) = f
	z = 0
	goto j
n:
	x = 0
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if bq != 0 {
		c = x
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B != br {
		goto I
	}
	bs = Fn64(m, l0)
	a = m.M
	if bs < 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if bt != 0 {
		c = x
		goto a
	}
I:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(bu+B<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	if aq == 4000 {
		goto K
	}
	bx = Fn4805(m)
	a = m.M
	by = Fn3721(m, bx, 1)
	a = m.M
	if by == 0 {
		goto L
	}
K:
	Fn95(m, l0)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz != 0 {
		goto o
	}
	ar = l0 + 8
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn426(m, l0)
	a = m.M
	if at != 0 {
		p = at
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA != 0 {
		goto o
	}
	au = Fn74(m, l0)
	a = m.M
	if au != 0 {
		p = au
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = as
o:
	p = 0
p:
	av = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bB + -1
	if p == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aw != bC {
		C = aw
		goto M
	}
	bD = Fn64(m, l0)
	a = m.M
	if bD < 0 {
		goto N
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = bE
M:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(bF+C<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bG != 23 {
		ay = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	ay = ax
O:
	az = ay
P:
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bH {
		D = aA
		goto Q
	}
	bI = Fn64(m, l0)
	a = m.M
	if bI < 0 {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bJ
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(bK+D<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if bL != 1 {
		aE = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	bM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aB = Fn759(m, bM)
	a = m.M
	if aB != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
c:
	if q == 0 {
		goto b
	}
	aF = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E+-1 < aF {
		r = aF
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = E<<2 + bT + -4
	aG = E
T:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aH+-4) < 3 {
		goto U
	}
	if aH != 0 {
		r = G
		goto r
	}
U:
	aI = aG + -1
	if 0 < aI {
		F = F + -4
		aG = aI
		goto T
	}
	r = G
r:
	if r == 0 {
		c = x
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aK = 20
	bU = *(*int32)(unsafe.Add(a, uint32(r+aK)))
	bV = *(*int32)(unsafe.Add(a, uint32(r+24)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	if p != 0 {
		goto V
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bY, 16913400)
	a = m.M
	h = bX
d:
	if h == 0 {
		goto W
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 == 0 {
		c = h
		goto a
	}
W:
	aL = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if aM == aL {
		aN = aL
		goto X
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = b3
X:
	if aN == 0 {
		c = h
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aQ = b4 + -1
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aQ + -1
	a1 = 0
	goto z
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bp, 16915269)
	a = m.M
	goto n
H:
	w = m.G0
	ai = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aj = 8192
	if uint32(ai+aj) < uint32(w) {
		an = 0
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bo != 0 {
		al = 1
		am = ai
		goto aa
	}
	Fn3722(m, o)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(o+788)))
	al = base.B2i32(uint32(w) <= uint32(ak+aj))
	am = ak
aa:
	an = al & base.B2i32(uint32(am+-16384) <= uint32(w))
Z:
	m.G0 = w
	if an == 0 {
		goto n
	}
	goto l
ab:
	if c == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if aR <= A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aS = 1085
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+e<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	if aT == 0 {
		goto ac
	}
	s = aT
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b8 == aS {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if aU != 0 {
		s = aU
		goto ad
	}
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, b9, 16)
	a = m.M
	if i != 0 {
		goto af
	}
	H = -1
s:
	if H == 0 {
		A = aR
		goto G
	}
	goto k
a:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b5 == 0 {
		goto ab
	}
	aQ = aP
	goto Y
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	c = x
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = 0
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
	goto c
q:
	q = aE
	goto c
S:
	aC = Fn75(m, l0, aB)
	a = m.M
	if aC == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		q = 0
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aD = 20
	bP = *(*int32)(unsafe.Add(a, uint32(g+aD)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	bS = Fn3510(m, aC, 1, bN, bO, bP, bQ, bR)
	a = m.M
	aE = bS
	goto q
V:
	if aJ == 0 {
		bZ = 0
		b0 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, b0, 16913361)
		a = m.M
		h = bZ
		goto d
	}
	b = Fn4698(m, bW, 36)
	a = m.M
	if b == 0 {
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bV
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bU
	*(*int32)(unsafe.Add(a, uint32(b+24))) = bv
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bw
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b+4))) = p
	h = b
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = c
	aZ = 8
	cf = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	*(*int32)(unsafe.Add(a, uint32(s+aZ))) = cf
	H = 0
	goto s
af:
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(i+aV))) = c
	ca = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	aW = ca + e<<2
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 28
	cc = *(*int32)(unsafe.Add(a, uint32(cb+aX)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = cc
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	aY = 8
	cd = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	*(*int32)(unsafe.Add(a, uint32(i+aY))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ce+aX))) = i
	H = 0
	goto s
}
func Fn430(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, c, e, j, k, z, l, n, o, p, A, B, q, r, s int32
	var C, t, D, E, F, f, G, b, H, I, u, v, J, K, w, L int32
	var N, O, P, x, d, g, y, Q int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto d
	}
	q = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn426(m, l0)
	a = m.M
	if s != 0 {
		g = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	C = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if C != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t != D {
		f = t
		goto h
	}
	E = Fn64(m, l0)
	a = m.M
	if E < 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = F
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(G+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 1 {
		x = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = Fn759(m, I)
	a = m.M
	if u != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
d:
	g = 0
e:
	y = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + -1
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, A, 16915269)
	a = m.M
	goto c
g:
	e = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(c+788)))
	k = 8192
	if uint32(j+k) < uint32(e) {
		p = 0
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if z != 0 {
		n = 1
		o = j
		goto l
	}
	Fn3722(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c+788)))
	n = base.B2i32(uint32(e) <= uint32(l+k))
	o = l
l:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(e))
k:
	m.G0 = e
	if p == 0 {
		goto c
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto a
f:
	d = x
	goto a
j:
	v = Fn75(m, l0, u)
	a = m.M
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	K = *(*int32)(unsafe.Add(a, uint32(b+16)))
	w = 20
	L = *(*int32)(unsafe.Add(a, uint32(b+w)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	P = Fn3510(m, v, 1, J, K, L, N, O)
	a = m.M
	x = P
	goto f
}
func Fn467(m *base.Module, l0 int32) int32 {
	a := m.M
	var bz, bA, Z, bB, aa, bC, bD, bE, k, ab, bF, ac, e, ad, bG, r int32
	var s, t, ae, af, ag, C, l, bH, ah, ai, aj, ak, al, u, bI, D int32
	var am, an, d, ao, bJ, E, bK, n, F, ap, aq, c, bL, o, ar, as int32
	var bM, at, au, b, bN, av, aw, G, ax, ay, bO, az, aA, v, aB, bP int32
	var bQ, aC, aD, bR, bS, bT, bU, bV, H, I, aE, f, aF, bW, aG, aH int32
	var aI, bX, aJ, aK, bY, aL, aM, bZ, w, b0, x, b1, aN, y, b2, J int32
	var g, aO, aP, aQ, aR, K, aS, aT, aU, L, aV, aW, b3, p, N, aX int32
	var b4, aY, O, b5, b6, aZ, b7, a0, b8, b9, P, Q, a1, h, a2, ca int32
	var a3, a4, a5, cb, a6, a7, cc, a8, a9, ba, bb, cd, ce, cf, z, cg int32
	var A, ch, bc, B, ci, R, i, bd, be, bf, bg, S, bh, bi, bj, T int32
	var bk, bl, cj, q, bm, bn, U, V, bo, W, j, bp, ck, bq, br, cl int32
	var bs, bt, bu, cm, bv, bw, cn, co, X, cp, bx, Y, cq, by int32
	_, _ = bG, bM
	bz = *(*int32)(unsafe.Add(a, uint32(l0+2744)))
	if bz == 1 {
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = 28
		return 1
	}
	bA = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	if Z != 0 {
		goto r
	}
	aa = bB
s:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	k = Fn499(m, aa, bD, bE)
	a = m.M
	if k == bC {
		b = bA
		goto a
	}
	ab = 0
	bF = Fn12685(m, k)
	a = m.M
	ac = bF + 2
	e = Fn2362(m, ac)
	a = m.M
	if e == ab {
		goto t
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad != 0 {
		goto u
	}
	u = e
h:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bI)
	D = u - e + 1
	if uint32(D) < uint32(ac) {
		goto v
	}
	d = e
i:
	Fn2365(m, k)
	a = m.M
	if d == 0 {
		by = ab
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if ao == 0 {
		b = d
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bJ == 0 {
		b = d
		goto a
	}
	E = 0
	bK = Fn12685(m, d)
	a = m.M
	n = Fn3079(m, d, bK, ao, E)
	a = m.M
	if n == E {
		c = E
		goto f
	}
	F = Fn3129(m, n)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		c = F
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		c = F
		goto f
	}
	Fn2144(m, n)
	a = m.M
	c = F
f:
	Fn2365(m, d)
	a = m.M
	if c != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	return 0
j:
	return by
a:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bN == 0 {
		goto k
	}
	if b == 0 {
		goto l
	}
	av = l0 + 16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	G = Fn12685(m, b)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G-base.B2i32(0 < G)))))
	ay = G + base.B2i32(ax != 10)
	bO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	az = bO - aw
	aA = ay + az
	v = Fn2364(m, aw, aA+1)
	a = m.M
	if v != 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(av)))
	if aB == 0 {
		goto y
	}
	Fn2365(m, aB)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	aC = -1
z:
	if aC != -1 {
		goto k
	}
	Fn2365(m, b)
	a = m.M
	return 0
r:
	aa = Z
	goto s
m:
	d = an
	goto i
n:
	an = 0
	goto m
u:
	r = k
	s = e
	t = ad
	ae = 0
A:
	if ae&1 == 0 {
		C = r
		l = t
		goto g
	}
	if t&255 != 10 {
		C = r
		l = t
		goto g
	}
	af = r + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag != 0 {
		C = af
		l = ag
		goto g
	}
	u = s
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	bG = Fn4137(m)
	a = m.M
	goto n
B:
	u = aj
	goto h
g:
	bH = base.B2i32(l&255 == 13)
	if l&255 == 13 {
		goto C
	}
	ah = l
D:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ah)
	ai = 1
	aj = s + ai
	ak = C + ai
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al != 0 {
		r = ak
		s = aj
		t = al
		ae = bH
		goto A
	}
	goto B
C:
	ah = 10
	goto D
v:
	if D == 0 {
		d = e
		goto i
	}
	am = Fn2364(m, e, D)
	a = m.M
	if am != 0 {
		an = am
		goto m
	}
	Fn2365(m, e)
	a = m.M
	goto n
w:
	bL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = Fn2362(m, bL+1)
	a = m.M
	if o != 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	return 0
E:
	bM = Fn12680(m, o, c+16)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		b = o
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		b = o
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = o
	goto a
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+460)))
	if aD == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+456))) = aD
F:
	if b != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 12
p:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cn != 10 {
		goto H
	}
	return 1
l:
	aC = 0
	goto z
x:
	bP = Fn12681(m, v+az, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = 0
	if ax == 10 {
		goto I
	}
	bQ = 10
	*(*uint16)(unsafe.Add(a, uint32(v+aA+-1))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bP + ay
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = v
	goto l
G:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bR == 0 {
		Fn2365(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bS != 0 {
		goto J
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if bT < 1 {
		goto K
	}
J:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+2712)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if H < 0 {
		goto L
	}
	I = H << 6
	aE = H + 1
M:
	f = l0 + I
	aF = *(*int32)(unsafe.Add(a, uint32(f+2780)))
	if aF == 0 {
		aG = -1
		goto N
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = aF - bW
N:
	*(*int32)(unsafe.Add(a, uint32(f+2792))) = aG
	aH = -1
	aI = *(*int32)(unsafe.Add(a, uint32(f+2784)))
	if aI == 0 {
		aJ = aH
		goto O
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = aI - bX
O:
	*(*int32)(unsafe.Add(a, uint32(f+2796))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f+2800)))
	if aK == 0 {
		aL = aH
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = aK - bY
P:
	*(*int32)(unsafe.Add(a, uint32(f+2804))) = aL
	aM = aE + -1
	if 0 < aM {
		I = I + -64
		aE = aM
		goto M
	}
L:
	if b&3 == 0 {
		g = b
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bZ != 0 {
		goto Q
	}
	N = b - b
R:
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = 0
	aX = l0 + 464
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = b4 + aY
	O = N + aY
	b5 = Fn450(m, l0, O)
	a = m.M
	if b5 != 0 {
		goto S
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2365(m, b6)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	Fn2365(m, b)
	a = m.M
	return aZ
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if U < 0 {
		goto T
	}
	V = U << 6
	bo = U + 1
U:
	W = 0
	j = l0 + V
	bp = *(*int32)(unsafe.Add(a, uint32(j+2792)))
	if bp < W {
		bq = W
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = ck + bp
V:
	*(*int32)(unsafe.Add(a, uint32(j+2780))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(j+2796)))
	if br < 0 {
		bs = W
		goto W
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = cl + br
W:
	*(*int32)(unsafe.Add(a, uint32(j+2784))) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(j+2804)))
	if bu < bt {
		bv = bt
		goto X
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = cm + bu
X:
	*(*int32)(unsafe.Add(a, uint32(j+2800))) = bv
	bw = bo + -1
	if 0 < bw {
		V = V + -64
		bo = bw
		goto U
	}
T:
	goto p
K:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if P < 0 {
		goto Y
	}
	Q = P << 6
	a1 = P + 1
Z:
	h = l0 + Q
	a2 = *(*int32)(unsafe.Add(a, uint32(h+2780)))
	if a2 == 0 {
		a3 = -1
		goto aa
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = a2 - ca
aa:
	*(*int32)(unsafe.Add(a, uint32(h+2792))) = a3
	a4 = -1
	a5 = *(*int32)(unsafe.Add(a, uint32(h+2784)))
	if a5 == 0 {
		a6 = a4
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = a5 - cb
ab:
	*(*int32)(unsafe.Add(a, uint32(h+2796))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h+2800)))
	if a7 == 0 {
		a8 = a4
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = a7 - cc
ac:
	*(*int32)(unsafe.Add(a, uint32(h+2804))) = a8
	a9 = a1 + -1
	if 0 < a9 {
		Q = Q + -64
		a1 = a9
		goto Z
	}
Y:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = ba
	bb = l0 + 464
	cd = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cd + 1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2365(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b&3 == ba {
		i = b
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cf != 0 {
		goto ad
	}
	bm = b - b
ae:
	bn = b + bm
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = bn + 1
	goto q
d:
	N = p - b
	goto R
b:
	aO = g + -5
	aP = g + -4
af:
	aQ = 4
	aR = aO + aQ
	K = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = K
		goto af
	}
	aU = aR
	L = K
ag:
	aV = 1
	aW = aU + aV
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b3 != 0 {
		aU = aW
		L = L + aV
		goto ag
	}
	p = aW
	goto d
Q:
	w = b + 1
	if w&3 == 0 {
		g = w
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b0 == 0 {
		p = w
		goto d
	}
	x = b + 2
	if x&3 == 0 {
		g = x
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b1 == 0 {
		p = x
		goto d
	}
	aN = 3
	y = b + aN
	if y&aN == 0 {
		g = y
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if b2 == 0 {
		p = y
		goto d
	}
	J = b + 4
	if J&3 != 0 {
		p = J
		goto d
	}
	g = J
	goto b
S:
	if O == 0 {
		goto ah
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	base.MemoryCopy(m, b7, b, O)
ah:
	Fn2365(m, b)
	a = m.M
	a0 = l0 + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = b8 + N
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0+2712))) = b9 + (bU - bV)
	goto q
e:
	bm = q - b
	goto ae
c:
	bd = i + -5
	be = i + -4
ai:
	bf = 4
	bg = bd + bf
	S = be + bf
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	bi = -2139062144
	if (16843008-bh|bh)&bi == bi {
		bd = bg
		be = S
		goto ai
	}
	bj = bg
	T = S
aj:
	bk = 1
	bl = bj + bk
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cj != 0 {
		bj = bl
		T = T + bk
		goto aj
	}
	q = bl
	goto e
ad:
	z = b + 1
	if z&3 == 0 {
		i = z
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cg == 0 {
		q = z
		goto e
	}
	A = b + 2
	if A&3 == 0 {
		i = A
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ch == 0 {
		q = A
		goto e
	}
	bc = 3
	B = b + bc
	if B&bc == 0 {
		i = B
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ci == 0 {
		q = B
		goto e
	}
	R = b + 4
	if R&3 != 0 {
		q = R
		goto e
	}
	i = R
	goto c
H:
	co = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	if co == 0 {
		return 0
	}
	X = 0
	cp = m.G0
	bx = 16
	Y = cp - bx
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = X
	cq = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn5016(m, 20299796, cq, 17063705, X)
	a = m.M
	m.G0 = Y + bx
	by = X
	goto j
}
func Fn476(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, i, at, au, v, av, c, w, aw, ax, x, ay, y, az, z, aA int32
	var A, l, B, C, aB, aC, D, aD, E, F, aE, G, H, I, aF, aG int32
	var J, d, K, aH, aI, L, aJ, aK, r, N, aL, aM, aN, O, aO, aP int32
	var P, Q, n, aQ, R, aR, aS, aT, aU, aV, S, T, U, aW, V, W int32
	var aX, aY, aZ, X, a0, Y, a1, s, a2, e, Z, o, p, j, b, f int32
	var t, a3, aa, a4, ab, a5, g, k, a6, a7, a8, q, ac, a9, ad, ae int32
	var af, ag, ba, ah, ai, aj, bb, u, bc, bd, ak, be, al, am, h int32
	var an, ao, ap, aq, ar int64
	_, _ = aT, bb
	as = m.G0
	i = as - 16
	m.G0 = i
	at = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if at != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if 0 < au {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = v
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	c = Fn849(m, av)
	a = m.M
	if c != 0 {
		goto t
	}
	w = 0
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if x == w {
		y = w
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = ay
u:
	az = Fn4118(m, y, aw)
	a = m.M
	if az == 0 {
		goto v
	}
	z = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aA + 88
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if l == z {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n != aQ {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
	h = 0
c:
	m.G0 = i + 16
	return h
d:
	h = 0
	goto c
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	h = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if aW == 10 {
		goto x
	}
	V = l0 + 8
	W = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = n + W
	aX = 10
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = W
x:
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = 0
	X = l0 + 464
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if a1 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = m.G0
	e = a2 - 32
	m.G0 = e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Z != 0 {
		goto y
	}
	u = 1
j:
	m.G0 = e + 32
	if u != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bc != 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if bd == 0 {
		goto k
	}
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto k
	}
	Fn2365(m, ak)
	a = m.M
k:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = ar
	h = 0
	goto c
l:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	aT = Fn4103(m, aS, R, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aU != 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if aV == 0 {
		goto m
	}
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
		goto m
	}
	Fn2365(m, S)
	a = m.M
m:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = aq
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
B:
	R = 16800021
	goto l
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if F == 0 {
		goto C
	}
	if E&134217728 != 0 {
		goto D
	}
	R = 16799247
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aB != 0 {
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if aC == 0 {
		goto n
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		goto n
	}
	Fn2365(m, D)
	a = m.M
n:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = an
	h = 0
	goto c
o:
	K = Fn3114(m, d, i+12)
	a = m.M
	if K != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aH != 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if aI == 0 {
		goto p
	}
G:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto p
	}
	Fn2365(m, L)
	a = m.M
p:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = ap
	goto h
C:
	if E&268435456 == 0 {
		goto B
	}
	d = c
	goto o
D:
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	G = Fn3079(m, c+16, aE, F, 16936858)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	if G != 0 {
		d = G
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aF != 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if aG == 0 {
		goto r
	}
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto r
	}
	Fn2365(m, J)
	a = m.M
r:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = ao
	h = 0
	goto c
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = Fn450(m, l0, aJ+2)
	a = m.M
	if aK == 0 {
		goto h
	}
	r = l0 + 8
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, aL, K, N)
I:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = aM + aN
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = aP
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
i:
	be = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = base.B2i32(be == 10)
	goto c
y:
	o = s
	p = Y
	j = Z
	b = s
J:
	if -1 < base.I32_extend8_s(j) {
		q = 1
		goto f
	}
	f = j & 255
	if 223 < uint32(f) {
		goto K
	}
	if uint32(f) < 194 {
		goto a
	}
	g = 2
	k = 0
e:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a6 {
		goto a
	}
	if uint32(f) < 224 {
		q = g
		goto f
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < a7 {
		goto a
	}
	if k != 0 {
		q = g
		goto f
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	if -65 < a8 {
		goto a
	}
	q = g
f:
	ac = 1
	a9 = base.B2i32(j&255 == 10)
	if j&255 == 10 {
		goto L
	}
	ad = o
M:
	ae = b + q
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af != 0 {
		o = ad
		p = p + a9
		j = af
		b = ae
		goto J
	}
	u = ac
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+464))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	ah = 17063712
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	if ag != 0 {
		goto N
	}
	ai = ah
O:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	aj = b - o + 1
	bb = Fn486(m, l0, aj, aj, 16837047, e)
	a = m.M
	u = 0
	goto j
K:
	if 239 < uint32(f) {
		goto P
	}
	t = 3
	switch f + -224 {
	case 0:
		goto Q
	default:
		g = t
		k = 1
		goto e
	case 13:
		goto R
	}
s:
	g = 4
	k = 0
	goto e
Q:
	ab = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+ab))))
	if 160 <= uint32(a5) {
		g = t
		k = ab
		goto e
	}
	goto a
R:
	aa = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aa))))
	if 159 < uint32(a4) {
		goto a
	}
	g = t
	k = aa
	goto e
P:
	if 244 < uint32(f) {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 143 < uint32(a3) {
		goto S
	}
	if f == 240 {
		goto a
	}
	goto s
S:
	if f != 244 {
		goto s
	}
	goto a
L:
	ad = b + ac
	goto M
N:
	ai = 17052385
	goto O
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, f, ad, y, g, ae, af, ag, l, z, ah, ai, aj, A, n int32
	var o, B, C, D, p, E, ak, F, q, r, G, h, al, am, an, s int32
	var H, ao, ap, aq, ar, as, I, at, J, K, au, av, L, N, d, i int32
	var aw, O, P, Q, R, S, ax, t, u, T, ay, j, U, V, k, W int32
	var X, e, v, az, Y, aA, Z, aB, aC, aD, w, aa, aE, aF, aG, aH int32
	var aI, x, ab, aJ, aK, c int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ag, ah, ai, an, ao, ap, aD, aE, aF, aI, aJ, aK
	ac = m.G0
	b = ac - 192
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if ad&8 == 0 {
		goto j
	}
	y = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == y {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = Fn4103(m, af, 16939946, b+176)
	a = m.M
	c = ae
a:
	m.G0 = b + 192
	return c
j:
	if f == 20152128 {
		goto m
	}
	A = 20152128
	n = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if n != 0 {
		goto n
	}
	o = f
o:
	if o != A {
		goto p
	}
	r = 1
f:
	if r == 0 {
		goto q
	}
m:
	G = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == G {
		goto r
	}
	if l2 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = Fn4103(m, am, 16939340, b+32)
	a = m.M
	c = al
	goto a
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aj)
	c = y
	goto a
l:
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	if !(l1 < l) {
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
		ah = Fn4103(m, z, 16939836, b+144)
		a = m.M
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	ai = Fn4103(m, z, 16939730, b+160)
	a = m.M
	c = l
	goto a
q:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(as+48)))
	if I != 0 {
		goto t
	}
	J = 0
u:
	if J == 0 {
		goto v
	}
	K = b + 188
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	if l0 != 0 {
		goto w
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	e = -1
g:
	if e != -1 {
		goto x
	}
	v = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if Y == v {
		Z = v
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aA
y:
	if Z == 0 {
		goto h
	}
	c = v
	goto a
b:
	r = q
	goto f
n:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if D < 1 {
		q = C
		goto b
	}
	p = n + 16
	E = D
z:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak == A {
		goto A
	}
	F = E + -1
	if F == 0 {
		q = C
		goto b
	}
	p = p + 4
	E = F
	goto z
B:
	q = 0
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if B != 0 {
		o = B
		goto o
	}
	goto B
A:
	r = 1
	goto f
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ar)
	c = G
	goto a
s:
	s = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	if !(l1 < s) {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		ao = Fn4103(m, H, 16939226, b)
		a = m.M
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	ap = Fn4103(m, H, 16939116, b+16)
	a = m.M
	c = s
	goto a
v:
	if l2 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	aI = Fn4103(m, aH, 16975704, b+80)
	a = m.M
	c = aG
	goto a
t:
	at = *(*int32)(unsafe.Add(a, uint32(I+132)))
	J = base.B2i32(at != 0)
	goto u
D:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	c = 1
	goto a
h:
	if l2 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 17063712
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	aD = Fn4103(m, aC, 16857326, b+128)
	a = m.M
	c = aB
	goto a
x:
	if uint32(e) < 256 {
		goto D
	}
	goto h
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+84)))
	L = av & 16777216
	if L != 0 {
		d = l0
		goto i
	}
	N = Fn507(m, l0)
	a = m.M
	if N != 0 {
		d = N
		goto i
	}
	e = -1
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(i) {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	k = aw * (1 - i&3)
c:
	if L != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	e = k
	goto g
F:
	O = 3
	P = int32(uint32(i) >> (uint(O) % 32))
	Q = i & O
	R = 1 - Q
	S = P<<2 + d
	ax = *(*int32)(unsafe.Add(a, uint32(S+8)))
	t = ax
	u = S + 4
	T = P + -1
G:
	if 4 <= uint32(t) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	j = ay | t<<30
	U = T + -1
	if 0 < U {
		t = j
		u = u + -4
		T = U
		goto G
	}
	if j < 0 {
		goto H
	}
	k = j * R
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(K))) = R
	k = -1
	goto c
H:
	if uint32(Q) < 2 {
		goto e
	}
	V = -2147483648
	if j == V {
		k = V
		goto c
	}
	goto e
E:
	w = 0
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if !(l1 < w) {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
		aE = Fn4103(m, aa, 16857272, b+96)
		a = m.M
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 17063712
	aF = Fn4103(m, aa, 16857222, b+112)
	a = m.M
	c = w
	goto a
C:
	x = 0
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	if !(l1 < x) {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
		aJ = Fn4103(m, ab, 16975620, b+48)
		a = m.M
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	aK = Fn4103(m, ab, 16975540, b+64)
	a = m.M
	c = x
	goto a
}
func Fn1084(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, O, a1, a2, b, c, f, P, Q, k, a3, R, B, C, S int32
	var p, g, a4, T, U, V, a5, W, D, X, E, Y, Z, aa, ab, q int32
	var a6, ac, ad, ae, af, ag, a7, ah, a8, a9, r, s, ba, bb, ai, aj int32
	var ak, F, al, am, h, bc, bd, be, bf, an, ao, ap, aq, G, ar, bg int32
	var as, bh, t, at, bi, u, v, bj, bk, o, bl, au, w, av, aw, l int32
	var bm, ax, ay, H, I, az, d, aA, aB, aC, bn, aD, J, aE, K, aF int32
	var aG, aH, aI, x, bo, aJ, aK, aL, aM, aN, bp, aO, bq, br, y, z int32
	var bs, bt, aP, aQ, aR, L, aS, aT, i, bu, bv, bw, bx, aU, aV, aW int32
	var aX, N, aY, by, aZ, bz, A, a0, n int32
	_, _, _ = a3, bl, bm
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+112)))
	b = m.T0[a2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if b == j {
		n = j
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 2147483647 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = l0 + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		g = Q
		goto l
	}
	k = Fn2372(m, 20)
	a = m.M
	if k != 0 {
		goto m
	}
	a3 = Fn4137(m)
	a = m.M
	p = 0
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	if p == 0 {
		goto o
	}
	g = p
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	T = Fn531(m, g, a4)
	a = m.M
	if T != 0 {
		goto p
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		n = j
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		n = j
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return n
k:
	if 1029 < uint32(c+5) {
		goto q
	}
	d = c<<4 + 20252432
b:
	if d != 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		n = j
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		n = j
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = T
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 != 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	W = f + 16
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	X = f + 20
	E = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = b
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	if Z != 0 {
		goto e
	}
	Fn2144(m, D)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	if ab != 0 {
		goto f
	}
	Fn2144(m, E)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	q = f + -8
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a6 == 0 {
		goto t
	}
	return f
m:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < R {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = R + 1
u:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 16
	B = k + 12
	C = 2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	S = int32(uint32(C) >> 30)
	if S != 0 {
		B = B + 4
		C = S
		goto v
	}
	p = k
	goto n
s:
	a9 = 0
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if s == a9 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17]))) = bb + -1
	Fn2197(m, s)
	a = m.M
	h = s
x:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = b
	*(*int32)(unsafe.Add(a, uint32(h+16))) = g
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	bc = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+85))))
	if bd&64 != 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+85))))
	if bf&64 == 0 {
		t = h
		goto c
	}
y:
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = h + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	ar = h + -4
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bg&3
	as = an + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = G
	at = h
z:
	return at
t:
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	ag = f + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | a7&3
	ah = ac + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	return f
c:
	at = t
	goto z
w:
	ai = Fn4222(m, 20216096, 2)
	a = m.M
	if ai != 0 {
		h = ai
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	F = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		t = F
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		t = F
		goto c
	}
	Fn2144(m, b)
	a = m.M
	t = F
	goto c
r:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c + aC
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn != aC {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	aD = e + 16
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = d
	aE = e + 20
	K = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto h
	}
	Fn2144(m, J)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto i
	}
	Fn2144(m, K)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	x = e + -8
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if bo == 0 {
		goto B
	}
	return e
q:
	if 2147483646 < uint32(c+1073741823) {
		goto C
	}
	bi = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	if v == bi {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))) = bk + -1
	Fn2197(m, v)
	a = m.M
	w = v
E:
	av = c >> 31
	*(*int32)(unsafe.Add(a, uint32(w+12))) = c ^ av - av
	aw = 8
	*(*int32)(unsafe.Add(a, uint32(w+aw))) = int32(uint32(c)>>30)&2 | aw
	d = w
	goto b
C:
	l = Fn2372(m, 20)
	a = m.M
	if l != 0 {
		goto F
	}
	bm = Fn4137(m)
	a = m.M
	d = 0
	goto b
D:
	o = Fn2372(m, 16)
	a = m.M
	if o == 0 {
		bl = Fn4137(m)
		a = m.M
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < au {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = au + 1
G:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	w = o
	goto E
F:
	ax = c >> 31
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ay + 1
H:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = int32(uint32(c)>>30)&2 | 16
	H = l + 12
	I = c ^ ax - ax
I:
	*(*int32)(unsafe.Add(a, uint32(H))) = I & 1073741823
	az = int32(uint32(I) >> 30)
	if az != 0 {
		H = H + 4
		I = az
		goto I
	}
	d = l
	goto b
A:
	br = 0
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	if z == br {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17]))) = bt + -1
	Fn2197(m, z)
	a = m.M
	i = z
K:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = b
	*(*int32)(unsafe.Add(a, uint32(i+16))) = d
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	bu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+85))))
	if bv&64 != 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+85))))
	if bx&64 == 0 {
		A = i
		goto d
	}
L:
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	N = i + -8
	*(*int32)(unsafe.Add(a, uint32(aX))) = N
	aY = i + -4
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | by&3
	aZ = aU + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	a0 = i
M:
	n = a0
	goto a
B:
	aJ = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = x
	aN = e + -4
	bp = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bp&3
	aO = aJ + 3824
	bq = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = x
	return e
d:
	a0 = A
	goto M
J:
	aP = Fn4222(m, 20216096, 2)
	a = m.M
	if aP != 0 {
		i = aP
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	L = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		A = L
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		A = L
		goto d
	}
	Fn2144(m, b)
	a = m.M
	A = L
	goto d
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, c, J, aH, l, K, L, f, N, s, O, aI, P, aJ, Q, aK int32
	var t, aL, aM, aN, R, S, n, T, u, U, aO, V, aP, W, aQ, v int32
	var g, X, w, Y, aR, Z, aS, aa, aT, x, aU, aV, aW, aX, aY, aZ int32
	var h, ab, y, ac, a0, ad, a1, ae, a2, z, a3, a4, a5, i, af, A int32
	var ag, a6, ah, a7, ai, a8, B, a9, ba, bb, bc, bd, be, aj, j, ak int32
	var C, al, bf, am, bg, an, bh, D, bi, bj, bk, bl, E, bm, d, k int32
	var ao, ap, aq, o, bn, p, q, bo, bp, ar, as, at, F, au, av, e int32
	var bq, br, bs, bt, aw, ax, ay, az, G, aA, bu, aB, bv, r, H, I int32
	var aC, aD, aE, aF, bw, b int32
	_, _, _, _, _, _ = aN, aW, a5, bb, bk, bw
	aG = m.G0
	c = aG - 96
	m.G0 = c
	J = l2 & 2147483647
	if l3 != 0 {
		goto l
	}
	l = 0
m:
	K = l + J
	switch K + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	if J != 0 {
		goto p
	}
	Fn4116(m, aF, 17048563)
	a = m.M
	b = aE
a:
	m.G0 = c + 96
	return b
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = aH
	goto m
n:
	if l != 1 {
		goto c
	}
	aj = 16
	j = *(*int32)(unsafe.Add(a, uint32(l3+aj)))
	ak = 16927589
	C = 0
	al = *(*int32)(unsafe.Add(a, uint32(j+aj)))
	if al&64 == C {
		D = C
		goto d
	}
	bf = Fn12685(m, ak)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bf != am {
		D = C
		goto d
	}
	if al&32 == 0 {
		goto q
	}
	an = j + 20
r:
	bh = Fn12675(m, an, ak, am)
	a = m.M
	D = base.B2i32(bh == 0)
d:
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	bk = Fn4103(m, bj, 17039712, c+80)
	a = m.M
	b = bi
	goto a
o:
	switch l + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
e:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	be = Fn1086(m, l0, bc, bd)
	a = m.M
	b = be
	goto a
t:
	R = 16
	S = l3 + R
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 16789872
	u = 0
	U = *(*int32)(unsafe.Add(a, uint32(n+R)))
	if U&64 == u {
		v = u
		goto f
	}
	aO = Fn12685(m, T)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aO != V {
		v = u
		goto f
	}
	if U&32 == 0 {
		goto u
	}
	W = n + 20
v:
	aQ = Fn12675(m, W, T, V)
	a = m.M
	v = base.B2i32(aQ == 0)
f:
	if v == 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	X = 16927589
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Y&64 == w {
		x = w
		goto g
	}
	aR = Fn12685(m, X)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aR != Z {
		x = w
		goto g
	}
	if Y&32 == 0 {
		goto x
	}
	aa = g + 20
y:
	aT = Fn12675(m, aa, X, Z)
	a = m.M
	x = base.B2i32(aT == 0)
g:
	if x != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = Fn4103(m, aV, 17039712, c+64)
	a = m.M
	b = aU
	goto a
s:
	L = 16
	f = *(*int32)(unsafe.Add(a, uint32(l3+L)))
	N = 16789872
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(f+L)))
	if O&64 == s {
		t = s
		goto h
	}
	aI = Fn12685(m, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI != P {
		t = s
		goto h
	}
	if O&32 == 0 {
		goto A
	}
	Q = f + 20
B:
	aK = Fn12675(m, Q, N, P)
	a = m.M
	t = base.B2i32(aK == 0)
h:
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	aN = Fn4103(m, aM, 17039712, c+16)
	a = m.M
	b = aL
	goto a
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	Q = aJ
	goto B
w:
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	ab = 16927589
	y = 0
	ac = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if ac&64 == y {
		z = y
		goto i
	}
	a0 = Fn12685(m, ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a0 != ad {
		z = y
		goto i
	}
	if ac&32 == 0 {
		goto C
	}
	ae = h + 20
D:
	a2 = Fn12675(m, ae, ab, ad)
	a = m.M
	z = base.B2i32(a2 == 0)
i:
	if z != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	a5 = Fn4103(m, a4, 17039712, c+32)
	a = m.M
	b = a3
	goto a
u:
	aP = *(*int32)(unsafe.Add(a, uint32(n+28)))
	W = aP
	goto v
z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = Fn1086(m, l0, aX, aY)
	a = m.M
	b = aZ
	goto a
x:
	aS = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aa = aS
	goto y
E:
	i = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	af = 16789872
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ag&64 == A {
		B = A
		goto j
	}
	a6 = Fn12685(m, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a6 != ah {
		B = A
		goto j
	}
	if ag&32 == 0 {
		goto F
	}
	ai = i + 20
G:
	a8 = Fn12675(m, ai, af, ah)
	a = m.M
	B = base.B2i32(a8 == 0)
j:
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	bb = Fn4103(m, ba, 17039712, c+48)
	a = m.M
	b = a9
	goto a
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ae = a1
	goto D
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	ai = a7
	goto G
c:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	d = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l0, E)
	a = m.M
	if d == E {
		b = E
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = k
	*(*int32)(unsafe.Add(a, uint32(d+8))) = k
	ao = Fn571(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ao
	if ao != 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		b = k
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		b = k
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = k
	goto a
q:
	bg = *(*int32)(unsafe.Add(a, uint32(j+28)))
	an = bg
	goto r
H:
	o = 20198636
	bn = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	if q == bn {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = bp + -1
	Fn2197(m, q)
	a = m.M
	e = q
J:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = o
	*(*int32)(unsafe.Add(a, uint32(e+16))) = o
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	bq = *(*int32)(unsafe.Add(a, _consts[18]))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+85))))
	if br&64 != 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, _consts[18]))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+85))))
	if bt&64 == 0 {
		r = e
		goto b
	}
K:
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	G = e + -8
	*(*int32)(unsafe.Add(a, uint32(az))) = G
	aA = e + -4
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | bu&3
	aB = aw + 3824
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = G
	H = e
L:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = H
	if H != 0 {
		goto M
	}
	I = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		b = I
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		b = I
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = I
	goto a
b:
	H = r
	goto L
I:
	ar = Fn4222(m, 20216096, 2)
	a = m.M
	if ar != 0 {
		e = ar
		goto J
	}
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	F = 0
	au = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < au {
		r = F
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = av
	if av != 0 {
		r = F
		goto b
	}
	Fn2144(m, o)
	a = m.M
	r = F
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20252448
	b = d
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	bw = Fn4103(m, aF, 17029810, c)
	a = m.M
	b = aE
	goto a
}
func Fn1378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, o, aY, E, W, F, G, X, Y, Z, H, aa, aZ, ab, I, J int32
	var a0, a1, a2, u, a3, a4, a5, ac, a6, a7, K, a8, ad, a9, ae, af int32
	var ag, ba, bb, bc, bd, p, ah, L, be, ai, N, aj, q, h, bf, v int32
	var bg, bh, bi, bj, bk, bl, O, w, r, ak, al, P, am, an, ao, ap int32
	var b, f, aq, d, ar, as, at, au, av, aw, ax, i, j, ay, az, bm int32
	var x, y, bn, bo, aA, aB, aC, Q, aD, aE, g, bp, bq, br, bs, aF int32
	var aG, aH, aI, R, aJ, bt, aK, bu, z, aL, S, T, aM, aN, A, B int32
	var aO, aP, s, C, aQ, aR, c int32
	var bv, bw, bx, k, t, l, by, aS, n, U, D, e, aT, aU, bz, bA float64
	var V, bB float64
	var aV, aW int64
	aX = m.G0
	o = aX - 16
	m.G0 = o
	aY = *(*int32)(unsafe.Add(a, _consts[20]))
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20182860 {
		goto q
	}
	W = 20182860
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if F != 0 {
		goto r
	}
	G = E
s:
	if G != W {
		goto t
	}
	J = 1
g:
	if J == 0 {
		goto u
	}
q:
	bv = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	t = bv
v:
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bb, 16876133)
	a = m.M
	c = ba
a:
	m.G0 = o + 16
	return c
h:
	p = o + 12
	aW = base.I64_reinterpret_f64(l)
	ah = 2047
	L = base.I32_wrap_i64(int64(uint64(aW)>>52)) & ah
	if L == ah {
		aS = l
		goto i
	}
	if L != 0 {
		goto x
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	n = l
j:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.F64_eq(n, base.F64_trunc(n)) != 0 {
		e = n
		q = ai
		goto z
	}
	N = 0
	U = n
A:
	aj = N + 1
	D = base.F64_add(U, U)
	if 298 < uint32(N) {
		goto B
	}
	if base.F64_ne(base.F64_trunc(D), D) != 0 {
		N = aj
		U = D
		goto A
	}
B:
	e = D
	q = ai - aj
z:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	h = 0
	bf = m.G0
	v = bf - 16
	m.G0 = v
	aT = base.F64_abs(e)
	if base.F64_lt(aT, float64(2.147483648e+09)) == h {
		goto C
	}
	bg = Fn1648(m, base.I32_trunc_sat_f64_s(e))
	a = m.M
	b = bg
b:
	m.G0 = v + 16
	if b == 0 {
		c = h
		goto a
	}
	f = Fn1648(m, 1)
	a = m.M
	if f == 0 {
		C = b
		goto D
	}
	aq = q >> 31
	d = Fn1648(m, q^aq-aq)
	a = m.M
	if d == 0 {
		A = b
		B = f
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aY+44)))
	if q < 1 {
		goto F
	}
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	if as != 0 {
		i = as
		j = f
		goto l
	}
	S = 0
	T = f
G:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	if T == 0 {
		s = S
		goto e
	}
	A = S
	B = T
E:
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		s = A
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		s = A
		goto e
	}
	Fn2144(m, B)
	a = m.M
	s = A
e:
	if s == 0 {
		c = h
		goto a
	}
	C = s
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		c = h
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		c = h
		goto a
	}
	Fn2144(m, C)
	a = m.M
	c = h
	goto a
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&1 == 0 {
		goto H
	}
	a2 = m.G0
	u = a2 - 16
	m.G0 = u
	if l0 != 0 {
		goto I
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	k = float64(-1)
c:
	m.G0 = u + 16
	if base.F64_ne(k, float64(-1)) != 0 {
		t = k
		goto v
	}
	K = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ad == K {
		ae = K
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a9
J:
	if ae != 0 {
		c = K
		goto a
	}
	l = float64(-1)
	goto h
f:
	J = I
	goto g
r:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if Z < 1 {
		I = Y
		goto f
	}
	H = F + 16
	aa = Z
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if aZ == W {
		goto L
	}
	ab = aa + -1
	if ab == 0 {
		I = Y
		goto f
	}
	H = H + 4
	aa = ab
	goto K
M:
	I = 0
	goto f
t:
	X = *(*int32)(unsafe.Add(a, uint32(G+128)))
	if X != 0 {
		G = X
		goto s
	}
	goto M
L:
	J = 1
	goto g
H:
	af = 20199428
	ag = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < ag {
		c = af
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ag + 1
	c = af
	goto a
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&1 == 0 {
		a5 = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, a5, 16951298)
		a = m.M
		k = float64(-1)
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(ac)) {
		a6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		k = base.F64_convert_i32_s(a6 * (1 - ac&3))
		goto c
	}
	bw = Fn1695(m, l0, u+8)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if !(aV < 1025) {
		a7 = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, a7, 16802109)
		a = m.M
		k = float64(-1)
		goto c
	}
	bx = Fn12583(m, bw, base.I32_wrap_i64(aV))
	a = m.M
	k = bx
	goto c
w:
	if base.F64_eq(t, t) != 0 {
		l = t
		goto h
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bd, 16876174)
	a = m.M
	c = bc
	goto a
i:
	n = aS
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(p))) = L + -1022
	aS = base.F64_reinterpret_i64(aW&-9218868437227405313 | 4602678819172646912)
	goto i
y:
	by = Fn12581(m, base.F64_mul(l, float64(1.8446744073709552e+19)), p)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = be + -64
	n = by
	goto j
C:
	if base.F64_ne(aT, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, bi, 16870035)
		a = m.M
		b = bh
		goto b
	}
	if base.F64_eq(e, e) == 0 {
		bj = 0
		bk = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bk, 16870076)
		a = m.M
		b = bj
		goto b
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto N
	}
	aU = e
O:
	bz = Fn12581(m, aU, v+12)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = bl + -1
	w = base.I32_div_s(O, int32(30))
	r = Fn1646(m, w+1)
	a = m.M
	if r != 0 {
		goto P
	}
	b = 0
	goto b
N:
	aU = base.F64_neg(e)
	goto O
P:
	if O < -29 {
		goto Q
	}
	ak = 2
	bA = Fn12583(m, bz, O-w*30+1)
	a = m.M
	V = bA
	al = w + ak
	P = w<<(uint(ak)%32) + r + 12
R:
	am = base.I32_trunc_sat_f64_u(V)
	*(*int32)(unsafe.Add(a, uint32(P))) = am
	bB = Fn12583(m, base.F64_sub(V, base.F64_convert_i32_u(am)), 30)
	a = m.M
	an = al + -1
	if 1 < an {
		V = bB
		al = an
		P = P + -4
		goto R
	}
Q:
	if base.F64_lt(e, float64(0)) == 0 {
		b = r
		goto b
	}
	ao = r + 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 2 - ap&3 | ap&-8
	b = r
	goto b
S:
	S = b
	T = 0
	goto G
l:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	bm = 0
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	if y == bm {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17]))) = bo + -1
	Fn2197(m, y)
	a = m.M
	g = y
U:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = j
	*(*int32)(unsafe.Add(a, uint32(g+16))) = i
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	bp = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+85))))
	if bq&64 != 0 {
		goto V
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+85))))
	if bs&64 == 0 {
		z = g
		goto d
	}
V:
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+3836)))
	aH = aG + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	R = g + -8
	*(*int32)(unsafe.Add(a, uint32(aI))) = R
	aJ = g + -4
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI | bt&3
	aK = aF + 3824
	bu = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	aL = g
W:
	c = aL
	goto a
F:
	av = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto o
	}
	Fn2144(m, f)
	a = m.M
o:
	if av == 0 {
		goto S
	}
	i = b
	j = av
	goto l
d:
	aL = z
	goto W
T:
	aA = Fn4222(m, 20216096, 2)
	a = m.M
	if aA != 0 {
		g = aA
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto p
	}
	Fn2144(m, i)
	a = m.M
p:
	Q = 0
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		z = Q
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		z = Q
		goto d
	}
	Fn2144(m, j)
	a = m.M
	z = Q
	goto d
}
func Fn1402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, e, aj, l, p, ak, al, am, w, i, x, f, n, y, q, z int32
	var an, ao, g, A, ap, B, c, C, d, D, E, aq, ar, as, r, s int32
	var at, au, F, G, j, H, I, b, J, K, L, av, N, O, t, k int32
	var P, Q, R, S, o, T, U, V, W, u, X, Y, aw, ax, ay, Z int32
	var aa, ab, ac, ad, ae, v, af, az, ag, aA, h int32
	var ah, aB int64
	ai = m.G0
	e = ai - 32
	m.G0 = e
	aj = m.G0
	l = aj - 16
	m.G0 = l
	p = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if p == 20193232 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if ak&536870912 != 0 {
		goto c
	}
	al = Fn2627(m, p, 20193232)
	a = m.M
	if al != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2698)
	a = m.M
	c = 0
a:
	m.G0 = l + 16
	if c != 0 {
		goto h
	}
	h = 0
b:
	m.G0 = e + 32
	return h
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	d = Fn1442(m, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	if d != 0 {
		goto i
	}
	h = 0
	goto b
c:
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	w = Fn1781(m, l2, 20277264, am, l+12)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if i == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x < 1073741824 {
		goto k
	}
	f = i | 1
l:
	if w != -3 {
		goto m
	}
	c = 0
	goto a
n:
	q = f & -2
	z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if z == 20198044 {
		goto o
	}
	an = Fn2627(m, z, 20198044)
	a = m.M
	if an == 0 {
		g = q
		goto p
	}
o:
	ao = *(*int32)(unsafe.Add(a, uint32(q+8)))
	g = ao
p:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
q:
	if f&1 != 0 {
		c = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	B = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		c = g
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = g
	goto a
e:
	n = Fn3776(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto a
m:
	if f != 1 {
		goto n
	}
	goto e
j:
	if w != -3 {
		goto e
	}
	c = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	f = i
	goto l
i:
	aq = 20184124
	ar = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	r = ar + as
	if -1 < r {
		goto r
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	b = 0
s:
	if b != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J <= 1073741823 {
		goto u
	}
	h = 0
	goto b
t:
	L = 24
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(b+L))) = uint16(av)
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = N
	*(*int32)(unsafe.Add(a, uint32(b+36))) = N
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = ah
	*(*int64)(unsafe.Add(a, uint32(b+16))) = ah
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O < 1073741824 {
		goto v
	}
	t = d | 1
w:
	k = *(*int32)(unsafe.Add(a, uint32(d+L)))
	if l3 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < P {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q < 1073741824 {
		goto x
	}
	R = k | 1
y:
	S = b + 40
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(b+60))) = l3
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+79))) = uint8(o)
	*(*uint16)(unsafe.Add(a, uint32(b+76))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b+64))) = o
	aB = *(*int64)(unsafe.Add(a, uint32(t&-2+8)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = aB
	T = b + 80
	U = k + 48
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = T + V<<2
	if V < 1 {
		goto z
	}
	W = o
	u = T
A:
	X = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	Y = W + X
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if Y < aw {
		W = Y
		u = u + 4
		goto A
	}
z:
	ax = 2
	*(*uint8)(unsafe.Add(a, uint32(b+78))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = S
	ay = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = l1 + ay<<1 + 130
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	v = b + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	af = b + -4
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | az&3
	ag = ab + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = v
	h = b
	goto b
r:
	s = 0
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	F = 3
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	j = Fn4221(m, (at+au*r+F)&-4, (int32(uint32(G)>>14)&1+base.B2i32(G&24 != s))<<(uint(F)%32))
	a = m.M
	if j == s {
		I = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = aq
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = H + 1
C:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = r
	I = j
B:
	b = I
	goto s
u:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		h = 0
		goto b
	}
	Fn2144(m, d)
	a = m.M
	h = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	t = d
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	R = k
	goto y
}
func Fn1604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, Z, aa, ab, ac, u, v, k, w, x, l, o, g, ad, y, ae int32
	var d, af, e, z, A, B, C, D, E, F, G, H, n, p, q, r int32
	var ag, b, c, h, I, J, K, L, N, O, P, ah, Q, i, ai, j int32
	var R, S, T, aj, U, ak, al, am, s, V, W, X, Y, f int32
	t = 20199428
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&2 == 0 {
		f = t
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&2 == 0 {
		f = t
		goto a
	}
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	if l2&-2 != 2 {
		goto f
	}
	if k != v {
		goto g
	}
f:
	if 1 <= k {
		goto h
	}
	b = v
	c = k
	h = 0
i:
	if c <= h {
		goto j
	}
	if h < b {
		goto k
	}
j:
	switch l2 {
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
	}
	if c < b {
		goto q
	}
	K = 20150632
r:
	return K
a:
	return f
h:
	x = 0
	l = x
	o = k
	g = x
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ad <= g {
		q = o
		r = g
		goto b
	}
	y = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	d = *(*int32)(unsafe.Add(a, uint32(ae+l)))
	af = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	e = *(*int32)(unsafe.Add(a, uint32(af+l)))
	if d == e {
		n = o
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
u:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
v:
	B = Fn2162(m, d, e, 2)
	a = m.M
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
	G = 0
	if B < G {
		f = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B == 0 {
		q = H
		r = g
		goto b
	}
	n = H
t:
	p = g + 1
	if p < n {
		l = l + 4
		o = n
		g = p
		goto s
	}
	q = n
	r = p
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	b = ag
	c = q
	h = r
	goto i
g:
	if l2 == 2 {
		goto w
	}
	w = 20150616
x:
	return w
w:
	w = 20150632
	goto x
k:
	switch l2 + -2 {
	case 0:
		f = 20150632
		goto a
	case 1:
		goto y
	default:
	}
	P = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	Q = h << 2
	i = *(*int32)(unsafe.Add(a, uint32(ah+Q)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	j = *(*int32)(unsafe.Add(a, uint32(ai+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
z:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
A:
	T = 12
	aj = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	U = h << 2
	ak = *(*int32)(unsafe.Add(a, uint32(aj+U)))
	al = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	am = *(*int32)(unsafe.Add(a, uint32(al+U)))
	s = Fn2159(m, ak, am, l2)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		f = s
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		f = s
		goto a
	}
	Fn2144(m, i)
	a = m.M
	f = s
	goto a
p:
	if c < b {
		goto B
	}
	O = 20150616
C:
	return O
l:
	if b < c {
		goto D
	}
	N = 20150616
E:
	return N
o:
	if b < c {
		goto F
	}
	L = 20150632
G:
	return L
n:
	if c == b {
		goto H
	}
	J = 20150616
I:
	return J
m:
	if c == b {
		goto J
	}
	I = 20150632
K:
	return I
J:
	I = 20150616
	goto K
H:
	J = 20150632
	goto I
q:
	K = 20150616
	goto r
F:
	L = 20150616
	goto G
D:
	N = 20150632
	goto E
B:
	O = 20150632
	goto C
y:
	return 20150616
}
func Fn1689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, J float64
	var aB, aC, d, aD, aE, aF, aG, s, t, aH, aI, K, l, aJ, L, z int32
	var g, N, O, b, n, u, P, Q, R, A, B, C, S, c, h, T int32
	var U, V, W, X, Y, Z, aa, ab, i, o, ac, ad, ae, af, v, D int32
	var ag, e, aK, aL, aM, aN, w, x, aO, aP, ah, p, aQ, ai, E, q int32
	var aj, ak, al, F, am, an, G, ao, ap int32
	var aR, f, aq, ar, as, H, aS, j, at, au, I, av, aw, k, r, ax int64
	var aT, ay, az, y int64
	_, _, _, _ = aF, aJ, aM, aQ
	aA = *(*float64)(unsafe.Add(a, uint32(l3<<3)+uint32(_consts[27])))
	J = base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), aA), float64(1))
	if base.F64_gt(J, float64(5.36870908e+08)) != 0 {
		aB = 0
		aC = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, aC, 16870112)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l4))) = aB
		return
	}
	d = base.I32_trunc_sat_f64_s(J)
	if d < 536870909 {
		goto h
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aE, 16870112)
	a = m.M
	g = aD
b:
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
		return
	}
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 1
	if uint32(l1) <= uint32(l0) {
		ap = g
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3<<3)+uint32(_consts[28])))
	N = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[29])))
	f = base.I64_extend_i32_s(l3)
	aq = f * f
	ar = aq * aq
	O = l0
	b = g
	n = d
i:
	u = O
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P != 95 {
		goto k
	}
	Q = u + 1
	if uint32(Q) < uint32(l1) {
		u = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	return
h:
	aF = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto d
	}
	aG = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	if t == aG {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))) = aI + -1
	Fn2197(m, t)
	a = m.M
	z = t
l:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = d<<3 | base.B2i32(d == 0)
	g = z
	goto b
d:
	if 1 < uint32(d) {
		goto m
	}
	K = 1
n:
	l = Fn2372(m, K<<2+12)
	a = m.M
	if l == 0 {
		aJ = Fn4137(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = L + 1
o:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	z = l
	goto l
m:
	K = d
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	return
p:
	ap = G
	goto c
k:
	as = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[30]))))
	R = 1
	A = u + R
	if (base.B2i32(A == l1)|(base.I32_wrap_i64(int64(base.Ui64(int64(133143920360))>>(uint(base.I64_extend_i32_u(l3&1073741823))%64)))^-1))&R == 0 {
		goto q
	}
	i = A
	k = as
	r = f
a:
	o = b + 12
	ac = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = int32(uint32(ad) >> 3)
	af = o + ae<<2
	if uint32(o) < uint32(af) {
		goto r
	}
	ag = o
	y = k
s:
	if y == 0 {
		goto t
	}
	if n <= ae {
		goto u
	}
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(y)
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad&-8 + 8
t:
	G = b
	ao = n
v:
	if uint32(i) < uint32(l1) {
		O = i
		b = G
		n = ao
		goto i
	}
	goto p
q:
	B = A
	C = 1
	H = as
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if S == 95 {
		c = C
		j = H
		goto x
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[30]))))
	c = C + 1
	j = H*f + aS
x:
	h = B + 1
	if N <= c {
		goto y
	}
	if h != l1 {
		B = h
		C = c
		H = j
		goto w
	}
y:
	if c == N {
		i = h
		k = j
		r = aR
		goto a
	}
	if !(2 <= c) {
		i = h
		k = j
		r = f
		goto a
	}
	T = (c + -1) & 7
	if T == 0 {
		Z = c
		I = f
		goto z
	}
	U = c
	V = T
	at = f
A:
	W = -1
	X = U + W
	au = at * f
	Y = V + W
	if Y != 0 {
		U = X
		V = Y
		at = au
		goto A
	}
	Z = X
	I = au
z:
	if uint32(c+-2) < 7 {
		i = h
		k = j
		r = I
		goto a
	}
	aa = Z + 8
	av = I
B:
	aw = av * (ar * ar)
	ab = aa + -8
	if 9 < ab {
		aa = ab
		av = aw
		goto B
	}
	i = h
	k = j
	r = aw
	goto a
r:
	v = o
	ax = k
C:
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	ay = r*aT + ax
	*(*int32)(unsafe.Add(a, uint32(v))) = base.I32_wrap_i64(ay) & 1073741823
	az = int64(uint64(ay) >> 30)
	D = v + 4
	if uint32(D) < uint32(af) {
		v = D
		ax = az
		goto C
	}
	ag = D
	y = az
	goto s
u:
	e = n + 1
	if e < 536870909 {
		goto D
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aL, 16870112)
	a = m.M
	q = aK
e:
	if q != 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj <= 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	return
E:
	al = q + 12
	F = n << 2
	if F == 0 {
		goto G
	}
	base.MemoryCopy(m, al, o, F)
G:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	*(*uint32)(unsafe.Add(a, uint32(al+F))) = uint32(y)
	G = q
	ao = e
	goto v
D:
	aM = base.B2i32(1 < uint32(e))
	if 1 < uint32(e) {
		goto g
	}
	aN = 0
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	if x == aN {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))) = aP + -1
	Fn2197(m, x)
	a = m.M
	E = x
H:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = e<<3 | base.B2i32(e == 0)
	q = E
	goto e
g:
	if 1 < uint32(e) {
		goto I
	}
	ah = 1
J:
	p = Fn2372(m, ah<<2+12)
	a = m.M
	if p == 0 {
		aQ = Fn4137(m)
		a = m.M
		q = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ai {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ai + 1
K:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	E = p
	goto H
I:
	ah = e
	goto J
F:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
		return
	}
	Fn2144(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	return
}
func Fn1712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, aC, N, e, aD, j, O, g, k, l, n, aE, P, Q, f, b int32
	var w, c, o, aF, aG, aH, aI, p, q, aJ, aK, R, h, aL, S, x int32
	var d, T, y, U, i, V, W, z, X, aM, Y, aN, Z, aa, A, aO int32
	var ab, ac, aP, ad, B, C, ae, af, D, E, aQ, aR, ag, r, ah, ai int32
	var aj, ak, aS, al, F, am, an, s, t, ao, ap, aq, aT, ar, as, at int32
	var aU, au, av, aw, u, G, ax, H, I, ay, az, v, J, aV, aA, aB int32
	var aW, K int32
	_, _ = aH, aL
	L = 8
	aC = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	N = 3
	e = int32(uint32(aC) >> (uint(N) % 32))
	aD = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	j = int32(uint32(aD) >> (uint(N) % 32))
	if uint32(j) <= uint32(e) {
		goto h
	}
	f = l1
	b = j
	w = 1
	c = e
	o = l0
b:
	if b < 536870909 {
		goto i
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aG, 16870112)
	a = m.M
	d = aF
c:
	if d != 0 {
		goto j
	}
	return 0
a:
	return K
h:
	if e != j {
		f = l0
		b = e
		w = 0
		c = j
		o = l1
		goto b
	}
	O = 20252432
	if e == 0 {
		K = O
		goto a
	}
	g = e
	k = e<<2 + 8
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	if l != n {
		goto l
	}
	if g < 2 {
		K = O
		goto a
	}
	g = g + -1
	k = k + -4
	goto k
l:
	aE = base.B2i32(uint32(l) < uint32(n))
	if uint32(l) < uint32(n) {
		goto m
	}
	P = l1
n:
	if uint32(l) < uint32(n) {
		goto o
	}
	Q = l0
p:
	f = Q
	b = g
	w = aE
	c = g
	o = P
	goto b
m:
	P = l0
	goto n
o:
	Q = l1
	goto p
j:
	if c != 0 {
		goto q
	}
	r = 0
d:
	if uint32(b) <= uint32(c) {
		goto e
	}
	ah = 1
	ai = c + ah
	if (b-c)&ah == 0 {
		F = c
		am = r
		goto r
	}
	aj = 12
	ak = c << 2
	aS = *(*int32)(unsafe.Add(a, uint32(f+aj+ak)))
	al = aS - r
	*(*int32)(unsafe.Add(a, uint32(d+aj+ak))) = al & 1073741823
	F = ai
	am = int32(uint32(al)>>30) & 1
r:
	if b == ai {
		goto e
	}
	an = F<<2 + 16
	s = d + an
	t = f + an
	ao = am
	ap = b - F
s:
	aq = -4
	aT = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	ar = aT - ao
	as = 1073741823
	*(*int32)(unsafe.Add(a, uint32(s+aq))) = ar & as
	at = 1
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	au = ar<<(uint(at)%32)>>31 + aU
	*(*int32)(unsafe.Add(a, uint32(s))) = au & as
	av = 8
	aw = ap + -2
	if aw != 0 {
		s = s + av
		t = t + av
		ao = int32(uint32(au)>>30) & at
		ap = aw
		goto s
	}
e:
	u = d + 8
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if w == 0 {
		H = G
		goto t
	}
	ax = 2 - G&3 | G&-8
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	H = ax
t:
	I = int32(uint32(H) >> 3)
	if I == 0 {
		goto f
	}
	ay = 3
	az = I << 2
	v = 0
	J = I<<(uint(ay)%32) | H&ay
u:
	aV = *(*int32)(unsafe.Add(a, uint32(u+az+v)))
	if aV != 0 {
		goto v
	}
	aA = v + -4
	if az+aA != 0 {
		v = aA
		J = J + -8
		goto u
	}
	aB = 1
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
f:
	aW = Fn1662(m, d)
	a = m.M
	K = aW
	goto a
i:
	aH = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto g
	}
	aI = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if q == aI {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = aK + -1
	Fn2197(m, q)
	a = m.M
	x = q
x:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = b<<3 | base.B2i32(b == 0)
	d = x
	goto c
g:
	if 1 < uint32(b) {
		goto y
	}
	R = 1
z:
	h = Fn2372(m, R<<2+12)
	a = m.M
	if h == 0 {
		aL = Fn4137(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = S + 1
A:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	x = h
	goto x
y:
	R = b
	goto z
q:
	T = 0
	if c == 1 {
		ae = T
		af = T
		goto B
	}
	y = 0
	U = y
	i = y
	V = y
C:
	W = d + i
	z = 12
	X = f + i
	aM = *(*int32)(unsafe.Add(a, uint32(X+z)))
	Y = o + i
	aN = *(*int32)(unsafe.Add(a, uint32(Y+z)))
	Z = aM - (V + aN)
	aa = 1073741823
	*(*int32)(unsafe.Add(a, uint32(W+z))) = Z & aa
	A = 16
	aO = *(*int32)(unsafe.Add(a, uint32(X+A)))
	ab = 30
	ac = 1
	aP = *(*int32)(unsafe.Add(a, uint32(Y+A)))
	ad = aO - (int32(uint32(Z)>>(uint(ab)%32))&ac + aP)
	*(*int32)(unsafe.Add(a, uint32(W+A))) = ad & aa
	B = int32(uint32(ad)>>(uint(ab)%32)) & ac
	C = U + 2
	if c&-2 != C {
		U = C
		i = i + 8
		V = B
		goto C
	}
	if c&1 == 0 {
		r = B
		goto d
	}
	ae = C
	af = B
B:
	D = 12
	E = ae << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(f+D+E)))
	aR = *(*int32)(unsafe.Add(a, uint32(o+D+E)))
	ag = aQ - (af + aR)
	*(*int32)(unsafe.Add(a, uint32(d+D+E))) = ag & 1073741823
	r = int32(uint32(ag)>>30) & 1
	goto d
v:
	if v == 0 {
		goto f
	}
	aB = J
	goto w
}
func Fn1905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, y, p, af, ag, i, z, A, ah, q, ai, j, B, k, C int32
	var D, E, aj, c, ak, r, F, d, G, H, I, al, s, J, f, K int32
	var l, n, L, o, am, N, an, O, ao, t, ap, P, Q, R, u, v int32
	var S, aq, T, U, ar, as, w, V, W, X, Y, x, Z, aa, ab, g int32
	var ac, ad, ae, e, at, au int32
	_ = au
	h = l0 + -12
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	y = 4
	p = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p+84))))
	if af&y == 0 {
		goto i
	}
	if b != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p+16)))
	i = l0 + ag
	if l1 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	A = i + 3
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ah != 0 {
		goto k
	}
	return 0
l:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = Fn1132(m, at)
	a = m.M
	return -1
a:
	return e
e:
	Fn2144(m, b)
	a = m.M
	e = ae
	goto a
i:
	if l1 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ab {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 1
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	g = 0
	if b == g {
		e = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		e = g
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		e = g
		goto a
	}
	ae = g
	goto e
j:
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if c != l0+ak {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = r << 2
	d = Fn2362(m, F+(r+3)&508+4)
	a = m.M
	if d == 0 {
		goto l
	}
	G = 1
	H = d + G
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(I)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(al)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s == I {
		goto m
	}
	J = 4
	base.MemoryCopy(m, d+F+J, c+s<<2+J, s)
m:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 0 {
		goto g
	}
	K = f & 3
	if uint32(f) < 4 {
		Q = 0
		goto n
	}
	l = 0
o:
	n = d + l
	L = 4
	o = c + l
	am = *(*int32)(unsafe.Add(a, uint32(o+L)))
	*(*int32)(unsafe.Add(a, uint32(n+L))) = am
	N = 8
	an = *(*int32)(unsafe.Add(a, uint32(o+N)))
	*(*int32)(unsafe.Add(a, uint32(n+N))) = an
	O = 12
	ao = *(*int32)(unsafe.Add(a, uint32(o+O)))
	*(*int32)(unsafe.Add(a, uint32(n+O))) = ao
	t = 16
	ap = *(*int32)(unsafe.Add(a, uint32(o+t)))
	*(*int32)(unsafe.Add(a, uint32(n+t))) = ap
	P = l + t
	if f<<2&1008 != P {
		l = P
		goto o
	}
	if K == 0 {
		goto g
	}
	Q = f & 252
n:
	R = Q<<2 + 4
	u = c + R
	v = d + R
	S = K
p:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	T = 4
	U = S + -1
	if U != 0 {
		u = u + T
		v = v + T
		S = U
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	w = l0 + as
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if W == V {
		goto b
	}
	X = W << 2
	if X == 0 {
		goto b
	}
	base.MemoryFill(m, w+4, int32(0), X)
b:
	if l1 == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y + 1
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	x = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		e = x
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa == 0 {
		ae = x
		goto e
	}
	e = x
	goto a
k:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(q)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai == q {
		e = q
		goto a
	}
	j = i + 4
	B = 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	E = B + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(E) < uint32(aj) {
		j = j + 4
		B = E
		goto q
	}
	return 0
}
func Fn1996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, da, db, dc, P, Q, dd, de, aU, aV, o, aW, aX, b, aY int32
	var df, aZ, a0, a1, a2, a3, R, a4, dg, a5, S, a6, a7, dh, di, dj int32
	var dk, dl, dm, a8, a9, dn, f, ba, bb, bc, bd, be, t, u, v, do int32
	var T, dp, bf, dq, bg, dr, U, bh, bi, bj, V, W, ds, bk, bl, X int32
	var bm, bn, bo, bp, w, x, y, dt, Y, du, bq, dv, br, dw, Z, bs int32
	var bt, bu, aa, ab, dx, bv, bw, bx, dy, dz, dA, dB, by, dC, dD, bz int32
	var bA, dE, dF, z, p, dG, A, bB, bC, bD, dH, dI, ac, bE, B, C int32
	var bF, dJ, dK, bG, bH, bI, dL, bJ, ad, D, bK, bL, bM, E, bN, F int32
	var G, dM, ae, dN, bO, dO, bP, dP, af, bQ, bR, ag, ah, bS, dQ, bT int32
	var bU, dR, dS, dT, dU, dV, dW, H, dX, I, dY, bV, ai, dZ, bW, d0 int32
	var aj, ak, al, bX, bY, d1, bZ, b0, d2, i, b1, b2, b3, b4, b5, j int32
	var b6, b7, d3, J, b8, d4, d5, d6, am, an, b9, ca, ao, cb, cc, d7 int32
	var cd, ce, cf, d8, d9, ap, aq, ar, cg, ch, ea, ci, cj, K, eb, as int32
	var q, ck, cl, cm, at, au, av, cn, co, ec, cp, cq, aw, ax, cr, ay int32
	var az, cs, ed, ct, cu, d, g, aA, aB, ee, L, ef, cv, aC, eg, cw int32
	var eh, aD, aE, aF, cx, cy, ei, cz, cA, ej, k, cB, cC, cD, cE, cF int32
	var l, cG, cH, ek, N, cI, el, em, en, aG, aH, cJ, cK, aI, cL, cM int32
	var eo, cN, cO, cP, ep, eq, aJ, aK, aL, cQ, cR, er, cS, cT, O, es int32
	var aM, r, cU, cV, cW, aN, aO, aP, cX, cY, et, cZ, c0, aQ, aR, c1 int32
	var aS, aT, c2, eu, c3, c4, e, h, c5, s, ev, c6, c7, c8, c9, ew int32
	if l1 != 0 {
		goto k
	}
	c = l0 + 16
l:
	n = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if !(n < 65) {
		da = 0
		db = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, db, 17000867)
		a = m.M
		return da
	}
	dc = 20196468
	P = n * 3
	if -1 < P {
		goto m
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	b = 0
n:
	if b != 0 {
		goto o
	}
	return 0
k:
	c = l1
	goto l
o:
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	aY = 12
	*(*int64)(unsafe.Add(a, uint32(b+aY))) = -4294967296
	df = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[13]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = 4
	a2 = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	R = b + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = R
	a4 = b + -4
	dg = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 3
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | dg&a5
	*(*int32)(unsafe.Add(a, uint32(b+72))) = df
	S = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+56))) = S
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	a6 = b + 64
	*(*int32)(unsafe.Add(a, uint32(a6))) = S + n<<(uint(a5)%32)
	*(*int32)(unsafe.Add(a, uint32(b+60))) = S + n<<2
	a7 = aZ + 3824
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = a0
	*(*int32)(unsafe.Add(a, uint32(a2))) = R
	di = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c+aY)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = dm
	a8 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if a8 != 0 {
		goto p
	}
	a9 = 16993976
q:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a9
	dn = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = dn
	f = *(*int32)(unsafe.Add(a, uint32(c+20)))
	switch f {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if f < 1 {
		goto t
	}
	ba = f & 3
	bb = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if uint32(f) < 4 {
		bh = 0
		goto u
	}
	bd = 0
	be = bd
	t = bd
v:
	u = bb + t
	v = bc + t
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = do
	T = 4
	dp = *(*int32)(unsafe.Add(a, uint32(v+T)))
	*(*int32)(unsafe.Add(a, uint32(u+T))) = dp
	bf = 8
	dq = *(*int32)(unsafe.Add(a, uint32(v+bf)))
	*(*int32)(unsafe.Add(a, uint32(u+bf))) = dq
	bg = 12
	dr = *(*int32)(unsafe.Add(a, uint32(v+bg)))
	*(*int32)(unsafe.Add(a, uint32(u+bg))) = dr
	U = be + T
	if f&2147483644 != U {
		be = U
		t = t + 16
		goto v
	}
	if ba == 0 {
		goto w
	}
	bh = U
u:
	bi = bh << 2
	bj = ba
	V = bc + bi
	W = bb + bi
x:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	bk = 4
	bl = bj + -1
	if bl != 0 {
		bj = bl
		V = V + bk
		W = W + bk
		goto x
	}
w:
	X = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if X == 0 {
		goto h
	}
	bm = f & 3
	bn = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if uint32(f) < 4 {
		bs = 0
		goto y
	}
	bo = 0
	bp = bo
	w = bo
z:
	x = bn + w
	y = X + w
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	Y = 4
	du = *(*int32)(unsafe.Add(a, uint32(y+Y)))
	*(*int32)(unsafe.Add(a, uint32(x+Y))) = du
	bq = 8
	dv = *(*int32)(unsafe.Add(a, uint32(y+bq)))
	*(*int32)(unsafe.Add(a, uint32(x+bq))) = dv
	br = 12
	dw = *(*int32)(unsafe.Add(a, uint32(y+br)))
	*(*int32)(unsafe.Add(a, uint32(x+br))) = dw
	Z = bp + Y
	if f&2147483644 != Z {
		bp = Z
		w = w + 16
		goto z
	}
	if bm == 0 {
		goto c
	}
	bs = Z
y:
	bt = bs << 2
	bu = bm
	aa = X + bt
	ab = bn + bt
A:
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = dx
	bv = 4
	bw = bu + -1
	if bw != 0 {
		bu = bw
		aa = aa + bv
		ab = ab + bv
		goto A
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if ad == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if D < 1 {
		goto f
	}
	bK = D & 3
	bL = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if uint32(D) < 4 {
		bQ = 0
		goto C
	}
	bM = 0
	E = bM
	bN = bM
D:
	F = bL + E
	G = ad + E
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	ae = 4
	dN = *(*int32)(unsafe.Add(a, uint32(G+ae)))
	*(*int32)(unsafe.Add(a, uint32(F+ae))) = dN
	bO = 8
	dO = *(*int32)(unsafe.Add(a, uint32(G+bO)))
	*(*int32)(unsafe.Add(a, uint32(F+bO))) = dO
	bP = 12
	dP = *(*int32)(unsafe.Add(a, uint32(G+bP)))
	*(*int32)(unsafe.Add(a, uint32(F+bP))) = dP
	af = bN + ae
	if D&2147483644 != af {
		E = E + 16
		bN = af
		goto D
	}
	if bK == 0 {
		goto f
	}
	bQ = af
C:
	bR = bQ << 2
	ag = ad + bR
	ah = bL + bR
	bS = bK
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = dQ
	bT = 4
	bU = bS + -1
	if bU != 0 {
		ag = ag + bT
		ah = ah + bT
		bS = bU
		goto E
	}
f:
	dR = *(*int32)(unsafe.Add(a, uint32(b+48)))
	switch dR {
	case 0:
		s = 14
		goto g
	case 1:
		goto F
	default:
	}
	H = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if dX != 0 {
		d = H
		goto a
	}
	switch int32(2) {
	case 0:
		goto G
	default:
		d = H
	case 2:
		goto H
	case 5:
		goto I
	}
a:
	g = d
d:
	if g != 0 {
		goto J
	}
	aA = H
K:
	aB = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if ee != 0 {
		e = aB
		goto b
	}
	switch int32(5) {
	case 0:
		goto L
	default:
		e = aB
	case 2:
		goto M
	case 5:
		goto N
	}
b:
	h = e
e:
	if h != 0 {
		goto O
	}
	c5 = aA
P:
	s = c5
g:
	ev = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if ev != 0 {
		goto Q
	}
	c6 = s
R:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c7 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7 + 1
S:
	c8 = 12
	*(*int32)(unsafe.Add(a, uint32(b+c8))) = l0
	c9 = l0 + c8
	ew = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ew + 1
	return b
m:
	Q = 0
	dd = *(*int32)(unsafe.Add(a, _consts[31]))
	de = *(*int32)(unsafe.Add(a, _consts[32]))
	aU = 3
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	o = Fn4221(m, (dd+de*P+aU)&-4, (int32(uint32(aV)>>14)&1+base.B2i32(aV&24 != Q))<<(uint(aU)%32))
	a = m.M
	if o == Q {
		aX = Q
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = dc
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < aW {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aW + 1
U:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = P
	aX = o
T:
	b = aX
	goto n
p:
	a9 = a8
	goto q
h:
	z = *(*int32)(unsafe.Add(a, uint32(b+60)))
	p = *(*int32)(unsafe.Add(a, uint32(b+48)))
	dG = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(z+p<<2+-4))) = dG
	A = p + -2
	if A < 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if p&1 != 0 {
		ac = A
		goto V
	}
	bC = 2
	bD = p<<(uint(bC)%32) + -4
	dH = *(*int32)(unsafe.Add(a, uint32(bB+bD)))
	dI = *(*int32)(unsafe.Add(a, uint32(z+bD)))
	*(*int32)(unsafe.Add(a, uint32(z+A<<(uint(bC)%32)))) = dH * dI
	ac = p + -3
V:
	if A == 0 {
		goto c
	}
	bE = ac << 2
	B = bB + bE
	C = bE + z + 4
	bF = ac + 1
W:
	dJ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = dJ * dK
	*(*int32)(unsafe.Add(a, uint32(C+-4))) = bG
	bH = -8
	bI = C + bH
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dL * bG
	bJ = bF + -2
	if bJ != 0 {
		B = B + bH
		C = bI
		bF = bJ
		goto W
	}
	goto c
t:
	dF = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if dF != 0 {
		goto c
	}
	goto h
s:
	bx = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bx == 0 {
		goto X
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dy
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b+56)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = by
	dD = *(*int32)(unsafe.Add(a, uint32(b+60)))
	bz = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if bz != 0 {
		goto Z
	}
	bA = c + 12
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 0
	goto c
X:
	dz = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dB = base.I32_div_s(dz, dA)
	by = dB
	goto Y
Z:
	bA = bz
	goto aa
B:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	goto f
F:
	dS = *(*int32)(unsafe.Add(a, uint32(b+56)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dT == 1 {
		goto ab
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b+60)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if dV != dW {
		s = 0
		goto g
	}
ab:
	s = 6
	goto g
G:
	K = 1
	eb = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if eb == 0 {
		d = K
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if as == 0 {
		d = K
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if q+-1 < 0 {
		d = K
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cl = q<<2 + -4
	cm = *(*int32)(unsafe.Add(a, uint32(b+40)))
	at = cm
	au = ck + cl
	av = as + cl
	cn = q
ac:
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	if co < 2 {
		goto ad
	}
	ec = *(*int32)(unsafe.Add(a, uint32(av)))
	if ec != at {
		goto ae
	}
ad:
	cp = -4
	cq = cn + -1
	if 0 < cq {
		at = co * at
		au = au + cp
		av = av + cp
		cn = cq
		goto ac
	}
	d = K
	goto a
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if d2 != 0 {
		goto af
	}
	g = 1
	goto d
H:
	I = 1
	dY = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if dY == 0 {
		d = I
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if bV == 0 {
		d = I
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ai+-1 < 0 {
		d = I
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bW = ai<<2 + -4
	d0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aj = d0
	ak = dZ + bW
	al = bV + bW
	bX = ai
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bY < 2 {
		goto ah
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if d1 != aj {
		g = 0
		goto d
	}
ah:
	bZ = -4
	b0 = bX + -1
	if 0 < b0 {
		aj = bY * aj
		ak = ak + bZ
		al = al + bZ
		bX = b0
		goto ag
	}
	d = I
	goto a
af:
	i = *(*int32)(unsafe.Add(a, uint32(b+48)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if b1 != 0 {
		goto ai
	}
	if i < 2 {
		d = 1
		goto a
	}
	b2 = i & 3
	b3 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	b4 = 0
	if uint32(i) < 4 {
		b9 = b4
		ca = b4
		goto aj
	}
	b5 = 0
	j = b3
	b6 = b5
	b7 = b5
ak:
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	J = 1
	b8 = 4
	d4 = *(*int32)(unsafe.Add(a, uint32(j+b8)))
	d5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	d6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	am = b6 + base.B2i32(J < d3) + base.B2i32(J < d4) + base.B2i32(J < d5) + base.B2i32(J < d6)
	an = b7 + b8
	if i&2147483644 != an {
		j = j + 16
		b6 = am
		b7 = an
		goto ak
	}
	if b2 == 0 {
		cf = am
		goto al
	}
	b9 = am
	ca = an
aj:
	ao = b3 + ca<<2
	cb = b2
	cc = b9
am:
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	cd = cc + base.B2i32(1 < d7)
	ce = cb + -1
	if ce != 0 {
		ao = ao + 4
		cb = ce
		cc = cd
		goto am
	}
	cf = cd
al:
	g = base.B2i32(cf < 2)
	goto d
ai:
	if !(1 <= i) {
		g = 1
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ap = d9
	aq = d8
	ar = b1
	cg = i
an:
	ch = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ch < 2 {
		goto ao
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ea != ap {
		d = H
		goto a
	}
ao:
	ci = 4
	cj = cg + -1
	if cj != 0 {
		ap = ch * ap
		aq = aq + ci
		ar = ar + ci
		cg = cj
		goto an
	}
	g = 1
	goto d
ae:
	aw = 1
	if q < aw {
		d = aw
		goto a
	}
	ax = as
	cr = q
	ay = ck
	az = cm
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cs < 2 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ed == az {
		goto i
	}
	g = 0
	goto d
aq:
	d = aw
	goto a
i:
	ct = 4
	cu = cr + -1
	if cu != 0 {
		ax = ax + ct
		cr = cu
		ay = ay + ct
		az = cs * az
		goto ap
	}
	goto aq
J:
	aA = 2
	goto K
L:
	O = 1
	es = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if es == 0 {
		e = O
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if aM == 0 {
		e = O
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if r+-1 < 0 {
		e = O
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cV = r<<2 + -4
	cW = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aN = cW
	aO = cU + cV
	aP = aM + cV
	cX = r
ar:
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cY < 2 {
		goto as
	}
	et = *(*int32)(unsafe.Add(a, uint32(aP)))
	if et != aN {
		goto at
	}
as:
	cZ = -4
	c0 = cX + -1
	if 0 < c0 {
		aN = cY * aN
		aO = aO + cZ
		aP = aP + cZ
		cX = c0
		goto ar
	}
	e = O
	goto b
N:
	ej = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ej != 0 {
		goto au
	}
	h = 1
	goto e
M:
	L = 1
	ef = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ef == 0 {
		e = L
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if cv == 0 {
		e = L
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if aC+-1 < 0 {
		e = L
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cw = aC<<2 + -4
	eh = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aD = eh
	aE = eg + cw
	aF = cv + cw
	cx = aC
av:
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cy < 2 {
		goto aw
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ei != aD {
		h = 0
		goto e
	}
aw:
	cz = -4
	cA = cx + -1
	if 0 < cA {
		aD = cy * aD
		aE = aE + cz
		aF = aF + cz
		cx = cA
		goto av
	}
	e = L
	goto b
au:
	k = *(*int32)(unsafe.Add(a, uint32(b+48)))
	cB = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if cB != 0 {
		goto ax
	}
	if k < 2 {
		e = 1
		goto b
	}
	cC = k & 3
	cD = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cE = 0
	if uint32(k) < 4 {
		cJ = cE
		cK = cE
		goto ay
	}
	cF = 0
	l = cD
	cG = cF
	cH = cF
az:
	ek = *(*int32)(unsafe.Add(a, uint32(l)))
	N = 1
	cI = 4
	el = *(*int32)(unsafe.Add(a, uint32(l+cI)))
	em = *(*int32)(unsafe.Add(a, uint32(l+8)))
	en = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aG = cG + base.B2i32(N < ek) + base.B2i32(N < el) + base.B2i32(N < em) + base.B2i32(N < en)
	aH = cH + cI
	if k&2147483644 != aH {
		l = l + 16
		cG = aG
		cH = aH
		goto az
	}
	if cC == 0 {
		cP = aG
		goto aA
	}
	cJ = aG
	cK = aH
ay:
	aI = cD + cK<<2
	cL = cC
	cM = cJ
aB:
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	cN = cM + base.B2i32(1 < eo)
	cO = cL + -1
	if cO != 0 {
		aI = aI + 4
		cL = cO
		cM = cN
		goto aB
	}
	cP = cN
aA:
	h = base.B2i32(cP < 2)
	goto e
ax:
	if !(1 <= k) {
		h = 1
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b+56)))
	eq = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aJ = eq
	aK = ep
	aL = cB
	cQ = k
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cR < 2 {
		goto aD
	}
	er = *(*int32)(unsafe.Add(a, uint32(aL)))
	if er != aJ {
		e = aB
		goto b
	}
aD:
	cS = 4
	cT = cQ + -1
	if cT != 0 {
		aJ = cR * aJ
		aK = aK + cS
		aL = aL + cS
		cQ = cT
		goto aC
	}
	h = 1
	goto e
at:
	aQ = 1
	if r < aQ {
		e = aQ
		goto b
	}
	aR = aM
	c1 = r
	aS = cU
	aT = cW
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if c2 < 2 {
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eu == aT {
		goto j
	}
	h = 0
	goto e
aF:
	e = aQ
	goto b
j:
	c3 = 4
	c4 = c1 + -1
	if c4 != 0 {
		aR = aR + c3
		c1 = c4
		aS = aS + c3
		aT = c2 * aT
		goto aE
	}
	goto aF
O:
	c5 = aA | 4
	goto P
Q:
	c6 = s&9 | 16
	goto R
}
func Fn2262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, O, P, c, Q, j, R, S, T, U, V, W, X, Y, s, Z int32
	var t, u, v, w, aa, k, ab, ac, ad, ae, af, ag, ah, ai, x, aj int32
	var l, y, h, z, e, ak, A, B, b, C, D, al, am, g, n, E int32
	var F, o, G, an, p, H, ao, q, I, ap, aq, f, ar, r, i, J int32
	var as, K, d int32
	var at, au, av, aw, L, ax int64
	_, _, _ = Y, ai, ar
	N = l2
	O = l4
	P = m.G0
	c = P - 64
	m.G0 = c
	if l6 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
g:
	if 4194303 < uint32(l1) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	Q = m.G0
	j = Q - 16
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, _consts[35]))
	if R != 0 {
		goto i
	}
	Fn2216(m, 20205384)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, _consts[36]))
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	if T != 0 {
		goto j
	}
	Fn2216(m, 20205344)
	a = m.M
j:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	if V == U {
		goto d
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[39]))
	if X < W {
		goto c
	}
	Y = 0
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = s + 1
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	if Z < s {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	Fn2217(m, 17052964, 17057912, c)
	a = m.M
d:
	m.G0 = j + 16
	d = 0
a:
	m.G0 = c + 64
	return d
h:
	if !(-1 < l1) {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
		Fn2215(m, 61, 17058057, c+16)
		a = m.M
		d = 0
		goto a
	}
	if l0&4194303 != 0 {
		goto k
	}
	l = l1
	y = l0
l:
	h = int32(uint32(l) >> 22)
	z = h + 31
	e = int32(uint32(z) >> 5)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	if ak != 0 {
		goto m
	}
	A = 20
n:
	B = e*A + 112
	b = Fn2240(m, B, c+44)
	a = m.M
	if b != 0 {
		goto o
	}
	d = 0
	goto a
k:
	t = (l0 + 4194303) & -4194304
	u = t - l0
	if uint32(l1) <= uint32(u) {
		goto p
	}
	v = l1 - u
	if 4194303 < uint32(v) {
		l = v
		y = t
		goto l
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	w = c + 32
	aa = m.G0
	k = aa - 16
	m.G0 = k
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	if ab != 0 {
		goto q
	}
	Fn2216(m, 20205384)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	if ac != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[37]))
	if ad != 0 {
		goto r
	}
	Fn2216(m, 20205344)
	a = m.M
r:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[38]))
	if af == ae {
		goto f
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[39]))
	if ah < ag {
		goto e
	}
	ai = 0
	x = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = x + 1
	aj = *(*int32)(unsafe.Add(a, _consts[39]))
	if aj < x {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	Fn2217(m, 17052964, 17057970, w)
	a = m.M
f:
	m.G0 = k + 16
	d = 0
	goto a
o:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = at
	D = 12
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b+D))) = au
	al = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = al
	*(*uint8)(unsafe.Add(a, uint32(b+64))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = B
	av = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = aw
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = am
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	*(*uint8)(unsafe.Add(a, uint32(b+65))) = uint8(N)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b+80))) = L
	*(*int32)(unsafe.Add(a, uint32(b+60))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	*(*int64)(unsafe.Add(a, uint32(b+68))) = L
	g = b + 104
	n = e << 2
	*(*int32)(unsafe.Add(a, uint32(b+88))) = g + n
	*(*int32)(unsafe.Add(a, uint32(b+100))) = g + e<<3
	E = g + e*D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if F != 0 {
		goto s
	}
	o = E
t:
	*(*int32)(unsafe.Add(a, uint32(b+92))) = o
	if F != 0 {
		goto u
	}
	G = g + e<<4
v:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = G
	if o == 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	if an != 1 {
		goto b
	}
	if n == 0 {
		goto b
	}
	base.MemoryFill(m, E, int32(255), n)
b:
	p = z&2016 - h
	if p < 1 {
		goto w
	}
	H = g + int32(uint32(l)>>25)&124
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	q = -1
	if 31 < uint32(p) {
		goto x
	}
	I = int32(int64(q<<(uint(p)%32))^int64(q)) << (uint(h) % 32)
y:
	*(*int32)(unsafe.Add(a, uint32(H))) = ao | I
w:
	if l6 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = -1
z:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[41]))
	f = aq
A:
	if 131 < uint32(f) {
		d = ap
		goto a
	}
	ar = 0
	r = f + 1
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	if i == f {
		goto B
	}
	J = i
C:
	*(*int32)(unsafe.Add(a, _consts[41])) = J
	if i != f {
		f = i
		goto A
	}
	as = 0
	ax = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[42])) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[43]))) = b
	K = 1
	if l6 == as {
		d = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = r
	d = K
	goto a
m:
	A = 12
	goto n
s:
	o = C
	goto t
u:
	G = 0
	goto v
x:
	I = q
	goto y
B:
	J = r
	goto C
}
func Fn2283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var hF, hG, be, b, c, A, hH, C, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, hV, hW, hX, bf, bg, bh, bi, bj, bk, bl, bm int32
	var D, E, F, G, bn, bo, bp, bq, br, bs, d, bt, bu, e, bv, bw int32
	var bx, by, bz, bA, bB, f, bC, bD, g, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, H, I, J, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, K, L, N, b4, b5, b6, b7, b8, b9, ca int32
	var O, P, Q, cb, cc, cd, ce, cf, cg, R, S, T, ch, ci, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, cj, ck, cl, cm, cn, co int32
	var ia, cp, cq, cr, cs, ct, cu, ib, cv, z, cw, cx, ic, cy, cz, cA int32
	var cB, cC, cD, cE, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, cF, cG, cH, cI, cJ, cK, cL, cM, U, V, W, X, cN int32
	var cO, cP, cQ, cR, cS, h, cT, cU, i, cV, cW, cX, cY, cZ, c0, c1 int32
	var j, c2, c3, k, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, Y, Z, aa, dm, dn, do, dp, dq, dr, ds int32
	var dt, ab, ac, ad, du, dv, dw, dx, dy, dz, dA, ae, af, ag, dB, dC int32
	var dD, dE, dF, dG, ah, ai, aj, dH, dI, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, dJ, dK, dL, dM, dN, dO, iF, dP, ak, y, B int32
	var iG, al, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, dQ, dR, dS, dT, dU, dV, dW, dX, am, an, ao, ap, dY, dZ int32
	var d0, d1, d2, d3, l, d4, d5, n, d6, d7, d8, d9, ea, eb, ec, o int32
	var ed, ee, p, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, aq, ar, as, ex, ey, ez, eA, eB, eC, eD, eE int32
	var at, au, av, eF, eG, eH, eI, eJ, eK, eL, aw, ax, ay, eM, eN, eO int32
	var eP, eQ, eR, az, aA, aB, eS, eT, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, eU, eV, eW, eX, eY, eZ, i9, e0, e1, e2, e3, e4 int32
	var e5, ja, aC, aD, aE, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, e6, e7, e8, e9, fa, fb, fc, fd, aF, aG, aH int32
	var aI, fe, ff, fg, fh, fi, fj, q, fk, fl, r, fm, fn, fo, fp, fq int32
	var fr, fs, s, ft, fu, t, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, aJ, aK, aL, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, aM, aN, aO, fV, fW, fX, fY, fZ, f0, f1, aP, aQ, aR int32
	var f2, f3, f4, f5, f6, f7, aS, aT, aU, f8, f9, jr, js, jt, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, ga, gb, gc, gd, ge, gf, jD, gg, gh int32
	var gi, gj, gk, gl, jE, aV, aW, aX, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, gm, gn, gp, gq, gr, gs, gt, gu int32
	var aY, aZ, a0, a1, gv, gw, gx, gy, gz, gA, u, gB, gC, v, gD, gE int32
	var gF, gG, gH, gI, gJ, w, gK, gL, x, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, a2, a3, a4, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, a5, a6, a7, hc, hd, he, hf, hg, hh, hi int32
	var a8, a9, ba, hj, hk, hl, hm, hn, ho, bb, bc, bd, hp, hq, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, hr, hs, ht, hu, hv, hw int32
	var j7, hx, hy, hz, hA, hB, hC, j8, hD, j9, hE, ka int32
	var kb, kc, kd, ke, kf, kg int64
	hF = l3
	hG = l4
	base.MemoryCopy(m, l0, int32(17113984), int32(1612))
	*(*uint8)(unsafe.Add(a, uint32(l0+193))) = uint8(hG)
	*(*uint8)(unsafe.Add(a, uint32(l0+192))) = uint8(hF)
	be = 12
	*(*int32)(unsafe.Add(a, uint32(l0+be))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 20203648
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1+be)))
	if l0 != b {
		c = b + 28
		A = b + 156
		hH = *(*int32)(unsafe.Add(a, uint32(A)))
		C = hH
		for {
			if 0 < C {
				cr = C
			} else {
				hI = *(*int32)(unsafe.Add(a, uint32(b+88)))
				hJ = *(*int32)(unsafe.Add(a, uint32(b+84)))
				hK = *(*int32)(unsafe.Add(a, uint32(b+80)))
				hL = *(*int32)(unsafe.Add(a, uint32(b+76)))
				hM = *(*int32)(unsafe.Add(a, uint32(b+72)))
				hN = *(*int32)(unsafe.Add(a, uint32(b+68)))
				hO = *(*int32)(unsafe.Add(a, uint32(b+64)))
				hP = *(*int32)(unsafe.Add(a, uint32(b+60)))
				hQ = *(*int32)(unsafe.Add(a, uint32(b+56)))
				hR = *(*int32)(unsafe.Add(a, uint32(b+52)))
				hS = *(*int32)(unsafe.Add(a, uint32(b+48)))
				hT = *(*int32)(unsafe.Add(a, uint32(b+44)))
				hU = *(*int32)(unsafe.Add(a, uint32(b+40)))
				hV = *(*int32)(unsafe.Add(a, uint32(b+36)))
				hW = *(*int32)(unsafe.Add(a, uint32(b+32)))
				hX = *(*int32)(unsafe.Add(a, uint32(c)))
				bf = hI
				bg = hJ
				bh = hK
				bi = hL
				bj = hM
				bk = hN
				bl = hO
				bm = hP
				D = hQ
				E = hR
				F = hS
				G = hT
				bn = hU
				bo = hV
				bp = hW
				bq = hX
				br = -2
				for {
					bs = bn + D
					d = 16
					bt = base.I32_rotl(bf^bs, d)
					bu = bt + bj
					e = 12
					bv = base.I32_rotl(bu^D, e)
					bw = bv + bs
					bx = bq + G
					by = base.I32_rotl(bi^bx, d)
					bz = by + bm
					bA = base.I32_rotl(bz^G, e)
					bB = bA + bx
					f = 8
					bC = base.I32_rotl(bB^by, f)
					bD = bC + bz
					g = 7
					bE = base.I32_rotl(bD^bA, g)
					bF = bw + bE
					bG = bo + E
					bH = base.I32_rotl(bg^bG, d)
					bI = bH + bk
					bJ = base.I32_rotl(bI^E, e)
					bK = bJ + bG
					bL = base.I32_rotl(bK^bH, f)
					bM = base.I32_rotl(bF^bL, d)
					bN = bp + F
					bO = base.I32_rotl(bh^bN, d)
					bP = bO + bl
					bQ = base.I32_rotl(bP^F, e)
					bR = bQ + bN
					bS = base.I32_rotl(bR^bO, f)
					bT = bS + bP
					bU = bM + bT
					bV = base.I32_rotl(bU^bE, e)
					H = bV + bF
					I = base.I32_rotl(H^bM, f)
					J = I + bU
					bW = base.I32_rotl(J^bV, g)
					bX = base.I32_rotl(bw^bt, f)
					bY = bX + bu
					bZ = base.I32_rotl(bY^bv, g)
					b0 = bZ + bK
					b1 = base.I32_rotl(b0^bS, d)
					b2 = b1 + bD
					b3 = base.I32_rotl(b2^bZ, e)
					K = b3 + b0
					L = base.I32_rotl(K^b1, f)
					N = L + b2
					b4 = base.I32_rotl(N^b3, g)
					b5 = bL + bI
					b6 = base.I32_rotl(b5^bJ, g)
					b7 = b6 + bR
					b8 = base.I32_rotl(b7^bC, d)
					b9 = bY + b8
					ca = base.I32_rotl(b9^b6, e)
					O = ca + b7
					P = base.I32_rotl(O^b8, f)
					Q = P + b9
					cb = base.I32_rotl(Q^ca, g)
					cc = base.I32_rotl(bT^bQ, g)
					cd = cc + bB
					ce = base.I32_rotl(bX^cd, d)
					cf = ce + b5
					cg = base.I32_rotl(cf^cc, e)
					R = cg + cd
					S = base.I32_rotl(R^ce, f)
					T = S + cf
					ch = base.I32_rotl(T^cg, g)
					ci = br + 2
					if uint32(ci) < 18 {
						bf = S
						bg = I
						bh = L
						bi = P
						bj = Q
						bk = T
						bl = J
						bm = N
						D = b4
						E = cb
						F = ch
						G = bW
						bn = H
						bo = K
						bp = O
						bq = R
						br = ci
						continue
					}
					break
					break
				}
				hY = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(b+92))) = hY + R
				hZ = *(*int32)(unsafe.Add(a, uint32(b+32)))
				*(*int32)(unsafe.Add(a, uint32(b+96))) = hZ + O
				h0 = *(*int32)(unsafe.Add(a, uint32(b+36)))
				*(*int32)(unsafe.Add(a, uint32(b+100))) = h0 + K
				h1 = *(*int32)(unsafe.Add(a, uint32(b+40)))
				*(*int32)(unsafe.Add(a, uint32(b+104))) = h1 + H
				h2 = *(*int32)(unsafe.Add(a, uint32(b+44)))
				*(*int32)(unsafe.Add(a, uint32(b+108))) = h2 + bW
				h3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
				*(*int32)(unsafe.Add(a, uint32(b+112))) = h3 + ch
				h4 = *(*int32)(unsafe.Add(a, uint32(b+52)))
				*(*int32)(unsafe.Add(a, uint32(b+116))) = h4 + cb
				h5 = *(*int32)(unsafe.Add(a, uint32(b+56)))
				*(*int32)(unsafe.Add(a, uint32(b+120))) = h5 + b4
				h6 = *(*int32)(unsafe.Add(a, uint32(b+60)))
				*(*int32)(unsafe.Add(a, uint32(b+124))) = h6 + N
				h7 = *(*int32)(unsafe.Add(a, uint32(b+64)))
				*(*int32)(unsafe.Add(a, uint32(b+128))) = h7 + J
				*(*int32)(unsafe.Add(a, uint32(b+156))) = 16
				h8 = *(*int32)(unsafe.Add(a, uint32(b+68)))
				*(*int32)(unsafe.Add(a, uint32(b+132))) = h8 + T
				h9 = *(*int32)(unsafe.Add(a, uint32(b+72)))
				*(*int32)(unsafe.Add(a, uint32(b+136))) = h9 + Q
				cj = b + 76
				ck = *(*int32)(unsafe.Add(a, uint32(cj)))
				cl = ck + 1
				*(*int32)(unsafe.Add(a, uint32(cj))) = cl
				*(*int32)(unsafe.Add(a, uint32(b+140))) = ck + P
				cm = b + 80
				cn = *(*int32)(unsafe.Add(a, uint32(cm)))
				*(*int32)(unsafe.Add(a, uint32(b+144))) = cn + L
				co = *(*int32)(unsafe.Add(a, uint32(b+84)))
				*(*int32)(unsafe.Add(a, uint32(b+148))) = co + I
				ia = *(*int32)(unsafe.Add(a, uint32(b+88)))
				*(*int32)(unsafe.Add(a, uint32(b+152))) = ia + S
				if cl != 0 {
				} else {
					cp = cn + 1
					*(*int32)(unsafe.Add(a, uint32(cm))) = cp
					if cp != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b+84))) = co + 1
					}
				}
				cq = 16
				*(*int32)(unsafe.Add(a, uint32(A))) = cq
				cr = cq
			}
			cs = b + 92 + (16-cr)<<2
			ct = *(*int32)(unsafe.Add(a, uint32(cs)))
			cu = 0
			*(*int32)(unsafe.Add(a, uint32(cs))) = cu
			ib = *(*int32)(unsafe.Add(a, uint32(A)))
			cv = ib + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = cv
			if ct == cu {
				C = cv
				continue
			}
			break
			break
		}
		z = l0 + 28
		cw = 0
		base.MemoryFill(m, z, cw, int32(136))
		cx = 160
		ic = int32(*(*uint8)(unsafe.Add(a, uint32(b+cx))))
		*(*uint8)(unsafe.Add(a, uint32(l0+cx))) = uint8(ic)
		kb = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(z))) = kb
		cy = l0 + 36
		kc = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(cy))) = kc
		cz = l0 + 44
		kd = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(cz))) = kd
		cA = l0 + 52
		ke = *(*int64)(unsafe.Add(a, uint32(c)+24))
		*(*int64)(unsafe.Add(a, uint32(cA))) = ke
		cB = l0 + 60
		kf = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(cB))) = kf
		cC = l0 + 68
		kg = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(cC))) = kg
		cD = l0 + 88
		*(*int32)(unsafe.Add(a, uint32(cD))) = cw
		cE = ct ^ z
		*(*int32)(unsafe.Add(a, uint32(l0+84))) = cE
		id = *(*int32)(unsafe.Add(a, uint32(cD)))
		ie = *(*int32)(unsafe.Add(a, uint32(l0+80)))
		ig = *(*int32)(unsafe.Add(a, uint32(l0+76)))
		ih = *(*int32)(unsafe.Add(a, uint32(l0+72)))
		ii = *(*int32)(unsafe.Add(a, uint32(cC)))
		ij = *(*int32)(unsafe.Add(a, uint32(l0+64)))
		ik = *(*int32)(unsafe.Add(a, uint32(cB)))
		il = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		im = *(*int32)(unsafe.Add(a, uint32(cA)))
		in = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		io = *(*int32)(unsafe.Add(a, uint32(cz)))
		ip = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		iq = *(*int32)(unsafe.Add(a, uint32(cy)))
		ir = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		is = *(*int32)(unsafe.Add(a, uint32(z)))
		cF = id
		cG = cE
		cH = ie
		cI = ig
		cJ = ih
		cK = ii
		cL = ij
		cM = ik
		U = il
		V = im
		W = in
		X = io
		cN = ip
		cO = iq
		cP = ir
		cQ = is
		cR = -2
		for {
			cS = cN + U
			h = 16
			cT = base.I32_rotl(cF^cS, h)
			cU = cT + cJ
			i = 12
			cV = base.I32_rotl(cU^U, i)
			cW = cV + cS
			cX = cQ + X
			cY = base.I32_rotl(cI^cX, h)
			cZ = cY + cM
			c0 = base.I32_rotl(cZ^X, i)
			c1 = c0 + cX
			j = 8
			c2 = base.I32_rotl(c1^cY, j)
			c3 = c2 + cZ
			k = 7
			c4 = base.I32_rotl(c3^c0, k)
			c5 = cW + c4
			c6 = cO + V
			c7 = base.I32_rotl(cG^c6, h)
			c8 = c7 + cK
			c9 = base.I32_rotl(c8^V, i)
			da = c9 + c6
			db = base.I32_rotl(da^c7, j)
			dc = base.I32_rotl(c5^db, h)
			dd = cP + W
			de = base.I32_rotl(cH^dd, h)
			df = de + cL
			dg = base.I32_rotl(df^W, i)
			dh = dg + dd
			di = base.I32_rotl(dh^de, j)
			dj = di + df
			dk = dc + dj
			dl = base.I32_rotl(dk^c4, i)
			Y = dl + c5
			Z = base.I32_rotl(Y^dc, j)
			aa = Z + dk
			dm = base.I32_rotl(aa^dl, k)
			dn = base.I32_rotl(cW^cT, j)
			do = dn + cU
			dp = base.I32_rotl(do^cV, k)
			dq = dp + da
			dr = base.I32_rotl(dq^di, h)
			ds = dr + c3
			dt = base.I32_rotl(ds^dp, i)
			ab = dt + dq
			ac = base.I32_rotl(ab^dr, j)
			ad = ac + ds
			du = base.I32_rotl(ad^dt, k)
			dv = db + c8
			dw = base.I32_rotl(dv^c9, k)
			dx = dw + dh
			dy = base.I32_rotl(dx^c2, h)
			dz = do + dy
			dA = base.I32_rotl(dz^dw, i)
			ae = dA + dx
			af = base.I32_rotl(ae^dy, j)
			ag = af + dz
			dB = base.I32_rotl(ag^dA, k)
			dC = base.I32_rotl(dj^dg, k)
			dD = dC + c1
			dE = base.I32_rotl(dn^dD, h)
			dF = dE + dv
			dG = base.I32_rotl(dF^dC, i)
			ah = dG + dD
			ai = base.I32_rotl(ah^dE, j)
			aj = ai + dF
			dH = base.I32_rotl(aj^dG, k)
			dI = cR + 2
			if uint32(dI) < 18 {
				cF = ai
				cG = Z
				cH = ac
				cI = af
				cJ = ag
				cK = aj
				cL = aa
				cM = ad
				U = du
				V = dB
				W = dH
				X = dm
				cN = Y
				cO = ab
				cP = ae
				cQ = ah
				cR = dI
				continue
			}
			break
			break
		}
		it = *(*int32)(unsafe.Add(a, uint32(z)))
		*(*int32)(unsafe.Add(a, uint32(l0+92))) = it + ah
		iu = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		*(*int32)(unsafe.Add(a, uint32(l0+96))) = iu + ae
		iv = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		*(*int32)(unsafe.Add(a, uint32(l0+100))) = iv + ab
		iw = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		*(*int32)(unsafe.Add(a, uint32(l0+104))) = iw + Y
		ix = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		*(*int32)(unsafe.Add(a, uint32(l0+108))) = ix + dm
		iy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		*(*int32)(unsafe.Add(a, uint32(l0+112))) = iy + dH
		iz = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		*(*int32)(unsafe.Add(a, uint32(l0+116))) = iz + dB
		iA = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		*(*int32)(unsafe.Add(a, uint32(l0+120))) = iA + du
		iB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		*(*int32)(unsafe.Add(a, uint32(l0+124))) = iB + ad
		iC = *(*int32)(unsafe.Add(a, uint32(l0+64)))
		*(*int32)(unsafe.Add(a, uint32(l0+128))) = iC + aa
		*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
		iD = *(*int32)(unsafe.Add(a, uint32(l0+68)))
		*(*int32)(unsafe.Add(a, uint32(l0+132))) = iD + aj
		iE = *(*int32)(unsafe.Add(a, uint32(l0+72)))
		*(*int32)(unsafe.Add(a, uint32(l0+136))) = iE + ag
		dJ = l0 + 76
		dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
		dL = dK + 1
		*(*int32)(unsafe.Add(a, uint32(dJ))) = dL
		*(*int32)(unsafe.Add(a, uint32(l0+140))) = dK + af
		dM = l0 + 80
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		*(*int32)(unsafe.Add(a, uint32(l0+144))) = dN + ac
		dO = *(*int32)(unsafe.Add(a, uint32(l0+84)))
		*(*int32)(unsafe.Add(a, uint32(l0+148))) = dO + Z
		iF = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		*(*int32)(unsafe.Add(a, uint32(l0+152))) = iF + ai
		if dL != 0 {
		} else {
			dP = dN + 1
			*(*int32)(unsafe.Add(a, uint32(dM))) = dP
			if dP != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0+84))) = dO + 1
			}
		}
	} else {
		Fn2284(m, l0+28)
		a = m.M
	}
	ak = l0 + 92
	y = l0 + 28
	B = l0 + 156
	iG = *(*int32)(unsafe.Add(a, uint32(B)))
	al = iG
	for {
		if 0 < al {
			e2 = al
		} else {
			iH = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			iI = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			iJ = *(*int32)(unsafe.Add(a, uint32(l0+80)))
			iK = *(*int32)(unsafe.Add(a, uint32(l0+76)))
			iL = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			iM = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			iN = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			iO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			iP = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			iQ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			iR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			iS = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			iT = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			iU = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			iV = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			iW = *(*int32)(unsafe.Add(a, uint32(y)))
			dQ = iH
			dR = iI
			dS = iJ
			dT = iK
			dU = iL
			dV = iM
			dW = iN
			dX = iO
			am = iP
			an = iQ
			ao = iR
			ap = iS
			dY = iT
			dZ = iU
			d0 = iV
			d1 = iW
			d2 = -2
			for {
				d3 = dY + am
				l = 16
				d4 = base.I32_rotl(dQ^d3, l)
				d5 = d4 + dU
				n = 12
				d6 = base.I32_rotl(d5^am, n)
				d7 = d6 + d3
				d8 = d1 + ap
				d9 = base.I32_rotl(dT^d8, l)
				ea = d9 + dX
				eb = base.I32_rotl(ea^ap, n)
				ec = eb + d8
				o = 8
				ed = base.I32_rotl(ec^d9, o)
				ee = ed + ea
				p = 7
				ef = base.I32_rotl(ee^eb, p)
				eg = d7 + ef
				eh = dZ + an
				ei = base.I32_rotl(dR^eh, l)
				ej = ei + dV
				ek = base.I32_rotl(ej^an, n)
				el = ek + eh
				em = base.I32_rotl(el^ei, o)
				en = base.I32_rotl(eg^em, l)
				eo = d0 + ao
				ep = base.I32_rotl(dS^eo, l)
				eq = ep + dW
				er = base.I32_rotl(eq^ao, n)
				es = er + eo
				et = base.I32_rotl(es^ep, o)
				eu = et + eq
				ev = en + eu
				ew = base.I32_rotl(ev^ef, n)
				aq = ew + eg
				ar = base.I32_rotl(aq^en, o)
				as = ar + ev
				ex = base.I32_rotl(as^ew, p)
				ey = base.I32_rotl(d7^d4, o)
				ez = ey + d5
				eA = base.I32_rotl(ez^d6, p)
				eB = eA + el
				eC = base.I32_rotl(eB^et, l)
				eD = eC + ee
				eE = base.I32_rotl(eD^eA, n)
				at = eE + eB
				au = base.I32_rotl(at^eC, o)
				av = au + eD
				eF = base.I32_rotl(av^eE, p)
				eG = em + ej
				eH = base.I32_rotl(eG^ek, p)
				eI = eH + es
				eJ = base.I32_rotl(eI^ed, l)
				eK = ez + eJ
				eL = base.I32_rotl(eK^eH, n)
				aw = eL + eI
				ax = base.I32_rotl(aw^eJ, o)
				ay = ax + eK
				eM = base.I32_rotl(ay^eL, p)
				eN = base.I32_rotl(eu^er, p)
				eO = eN + ec
				eP = base.I32_rotl(ey^eO, l)
				eQ = eP + eG
				eR = base.I32_rotl(eQ^eN, n)
				az = eR + eO
				aA = base.I32_rotl(az^eP, o)
				aB = aA + eQ
				eS = base.I32_rotl(aB^eR, p)
				eT = d2 + 2
				if uint32(eT) < 18 {
					dQ = aA
					dR = ar
					dS = au
					dT = ax
					dU = ay
					dV = aB
					dW = as
					dX = av
					am = eF
					an = eM
					ao = eS
					ap = ex
					dY = aq
					dZ = at
					d0 = aw
					d1 = az
					d2 = eT
					continue
				}
				break
				break
			}
			iX = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(l0+92))) = iX + az
			iY = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			*(*int32)(unsafe.Add(a, uint32(l0+96))) = iY + aw
			iZ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			*(*int32)(unsafe.Add(a, uint32(l0+100))) = iZ + at
			i0 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			*(*int32)(unsafe.Add(a, uint32(l0+104))) = i0 + aq
			i1 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			*(*int32)(unsafe.Add(a, uint32(l0+108))) = i1 + ex
			i2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			*(*int32)(unsafe.Add(a, uint32(l0+112))) = i2 + eS
			i3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			*(*int32)(unsafe.Add(a, uint32(l0+116))) = i3 + eM
			i4 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			*(*int32)(unsafe.Add(a, uint32(l0+120))) = i4 + eF
			i5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			*(*int32)(unsafe.Add(a, uint32(l0+124))) = i5 + av
			i6 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			*(*int32)(unsafe.Add(a, uint32(l0+128))) = i6 + as
			*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
			i7 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			*(*int32)(unsafe.Add(a, uint32(l0+132))) = i7 + aB
			i8 = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			*(*int32)(unsafe.Add(a, uint32(l0+136))) = i8 + ay
			eU = l0 + 76
			eV = *(*int32)(unsafe.Add(a, uint32(eU)))
			eW = eV + 1
			*(*int32)(unsafe.Add(a, uint32(eU))) = eW
			*(*int32)(unsafe.Add(a, uint32(l0+140))) = eV + ax
			eX = l0 + 80
			eY = *(*int32)(unsafe.Add(a, uint32(eX)))
			*(*int32)(unsafe.Add(a, uint32(l0+144))) = eY + au
			eZ = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			*(*int32)(unsafe.Add(a, uint32(l0+148))) = eZ + ar
			i9 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			*(*int32)(unsafe.Add(a, uint32(l0+152))) = i9 + aA
			if eW != 0 {
			} else {
				e0 = eY + 1
				*(*int32)(unsafe.Add(a, uint32(eX))) = e0
				if e0 != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+84))) = eZ + 1
				}
			}
			e1 = 16
			*(*int32)(unsafe.Add(a, uint32(B))) = e1
			e2 = e1
		}
		e3 = ak + (16-e2)<<2
		e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
		e5 = 0
		*(*int32)(unsafe.Add(a, uint32(e3))) = e5
		ja = *(*int32)(unsafe.Add(a, uint32(B)))
		aC = ja + -1
		*(*int32)(unsafe.Add(a, uint32(B))) = aC
		if e4 == e5 {
			al = aC
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e4 | 1
	aD = l0 + 156
	aE = aC
	for {
		if 0 < aE {
			gi = aE
		} else {
			jb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			jc = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			jd = *(*int32)(unsafe.Add(a, uint32(l0+80)))
			je = *(*int32)(unsafe.Add(a, uint32(l0+76)))
			jf = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			jg = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			jh = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			ji = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			jj = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			jk = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			jl = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			jm = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			jn = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			jo = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			jp = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			jq = *(*int32)(unsafe.Add(a, uint32(y)))
			e6 = jb
			e7 = jc
			e8 = jd
			e9 = je
			fa = jf
			fb = jg
			fc = jh
			fd = ji
			aF = jj
			aG = jk
			aH = jl
			aI = jm
			fe = jn
			ff = jo
			fg = jp
			fh = jq
			fi = -2
			for {
				fj = fe + aF
				q = 16
				fk = base.I32_rotl(e6^fj, q)
				fl = fk + fa
				r = 12
				fm = base.I32_rotl(fl^aF, r)
				fn = fm + fj
				fo = fh + aI
				fp = base.I32_rotl(e9^fo, q)
				fq = fp + fd
				fr = base.I32_rotl(fq^aI, r)
				fs = fr + fo
				s = 8
				ft = base.I32_rotl(fs^fp, s)
				fu = ft + fq
				t = 7
				fv = base.I32_rotl(fu^fr, t)
				fw = fn + fv
				fx = ff + aG
				fy = base.I32_rotl(e7^fx, q)
				fz = fy + fb
				fA = base.I32_rotl(fz^aG, r)
				fB = fA + fx
				fC = base.I32_rotl(fB^fy, s)
				fD = base.I32_rotl(fw^fC, q)
				fE = fg + aH
				fF = base.I32_rotl(e8^fE, q)
				fG = fF + fc
				fH = base.I32_rotl(fG^aH, r)
				fI = fH + fE
				fJ = base.I32_rotl(fI^fF, s)
				fK = fJ + fG
				fL = fD + fK
				fM = base.I32_rotl(fL^fv, r)
				aJ = fM + fw
				aK = base.I32_rotl(aJ^fD, s)
				aL = aK + fL
				fN = base.I32_rotl(aL^fM, t)
				fO = base.I32_rotl(fn^fk, s)
				fP = fO + fl
				fQ = base.I32_rotl(fP^fm, t)
				fR = fQ + fB
				fS = base.I32_rotl(fR^fJ, q)
				fT = fS + fu
				fU = base.I32_rotl(fT^fQ, r)
				aM = fU + fR
				aN = base.I32_rotl(aM^fS, s)
				aO = aN + fT
				fV = base.I32_rotl(aO^fU, t)
				fW = fC + fz
				fX = base.I32_rotl(fW^fA, t)
				fY = fX + fI
				fZ = base.I32_rotl(fY^ft, q)
				f0 = fP + fZ
				f1 = base.I32_rotl(f0^fX, r)
				aP = f1 + fY
				aQ = base.I32_rotl(aP^fZ, s)
				aR = aQ + f0
				f2 = base.I32_rotl(aR^f1, t)
				f3 = base.I32_rotl(fK^fH, t)
				f4 = f3 + fs
				f5 = base.I32_rotl(fO^f4, q)
				f6 = f5 + fW
				f7 = base.I32_rotl(f6^f3, r)
				aS = f7 + f4
				aT = base.I32_rotl(aS^f5, s)
				aU = aT + f6
				f8 = base.I32_rotl(aU^f7, t)
				f9 = fi + 2
				if uint32(f9) < 18 {
					e6 = aT
					e7 = aK
					e8 = aN
					e9 = aQ
					fa = aR
					fb = aU
					fc = aL
					fd = aO
					aF = fV
					aG = f2
					aH = f8
					aI = fN
					fe = aJ
					ff = aM
					fg = aP
					fh = aS
					fi = f9
					continue
				}
				break
				break
			}
			jr = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(l0+92))) = jr + aS
			js = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			*(*int32)(unsafe.Add(a, uint32(l0+96))) = js + aP
			jt = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			*(*int32)(unsafe.Add(a, uint32(l0+100))) = jt + aM
			ju = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			*(*int32)(unsafe.Add(a, uint32(l0+104))) = ju + aJ
			jv = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			*(*int32)(unsafe.Add(a, uint32(l0+108))) = jv + fN
			jw = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			*(*int32)(unsafe.Add(a, uint32(l0+112))) = jw + f8
			jx = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			*(*int32)(unsafe.Add(a, uint32(l0+116))) = jx + f2
			jy = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			*(*int32)(unsafe.Add(a, uint32(l0+120))) = jy + fV
			jz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			*(*int32)(unsafe.Add(a, uint32(l0+124))) = jz + aO
			jA = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			*(*int32)(unsafe.Add(a, uint32(l0+128))) = jA + aL
			*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
			jB = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			*(*int32)(unsafe.Add(a, uint32(l0+132))) = jB + aU
			jC = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			*(*int32)(unsafe.Add(a, uint32(l0+136))) = jC + aR
			ga = l0 + 76
			gb = *(*int32)(unsafe.Add(a, uint32(ga)))
			gc = gb + 1
			*(*int32)(unsafe.Add(a, uint32(ga))) = gc
			*(*int32)(unsafe.Add(a, uint32(l0+140))) = gb + aQ
			gd = l0 + 80
			ge = *(*int32)(unsafe.Add(a, uint32(gd)))
			*(*int32)(unsafe.Add(a, uint32(l0+144))) = ge + aN
			gf = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			*(*int32)(unsafe.Add(a, uint32(l0+148))) = gf + aK
			jD = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			*(*int32)(unsafe.Add(a, uint32(l0+152))) = jD + aT
			if gc != 0 {
			} else {
				gg = ge + 1
				*(*int32)(unsafe.Add(a, uint32(gd))) = gg
				if gg != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+84))) = gf + 1
				}
			}
			gh = 16
			*(*int32)(unsafe.Add(a, uint32(aD))) = gh
			gi = gh
		}
		gj = ak + (16-gi)<<2
		gk = *(*int32)(unsafe.Add(a, uint32(gj)))
		gl = 0
		*(*int32)(unsafe.Add(a, uint32(gj))) = gl
		jE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aV = jE + -1
		*(*int32)(unsafe.Add(a, uint32(aD))) = aV
		if gk == gl {
			aE = aV
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = gk
	aW = l0 + 156
	aX = aV
	for {
		if 0 < aX {
			hz = aX
		} else {
			jF = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			jG = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			jH = *(*int32)(unsafe.Add(a, uint32(l0+80)))
			jI = *(*int32)(unsafe.Add(a, uint32(l0+76)))
			jJ = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			jK = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			jL = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			jM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			jN = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			jO = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			jP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			jQ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			jR = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			jS = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			jT = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			jU = *(*int32)(unsafe.Add(a, uint32(y)))
			gm = jF
			gn = jG
			gp = jH
			gq = jI
			gr = jJ
			gs = jK
			gt = jL
			gu = jM
			aY = jN
			aZ = jO
			a0 = jP
			a1 = jQ
			gv = jR
			gw = jS
			gx = jT
			gy = jU
			gz = -2
			for {
				gA = gv + aY
				u = 16
				gB = base.I32_rotl(gm^gA, u)
				gC = gB + gr
				v = 12
				gD = base.I32_rotl(gC^aY, v)
				gE = gD + gA
				gF = gy + a1
				gG = base.I32_rotl(gq^gF, u)
				gH = gG + gu
				gI = base.I32_rotl(gH^a1, v)
				gJ = gI + gF
				w = 8
				gK = base.I32_rotl(gJ^gG, w)
				gL = gK + gH
				x = 7
				gM = base.I32_rotl(gL^gI, x)
				gN = gE + gM
				gO = gw + aZ
				gP = base.I32_rotl(gn^gO, u)
				gQ = gP + gs
				gR = base.I32_rotl(gQ^aZ, v)
				gS = gR + gO
				gT = base.I32_rotl(gS^gP, w)
				gU = base.I32_rotl(gN^gT, u)
				gV = gx + a0
				gW = base.I32_rotl(gp^gV, u)
				gX = gW + gt
				gY = base.I32_rotl(gX^a0, v)
				gZ = gY + gV
				g0 = base.I32_rotl(gZ^gW, w)
				g1 = g0 + gX
				g2 = gU + g1
				g3 = base.I32_rotl(g2^gM, v)
				a2 = g3 + gN
				a3 = base.I32_rotl(a2^gU, w)
				a4 = a3 + g2
				g4 = base.I32_rotl(a4^g3, x)
				g5 = base.I32_rotl(gE^gB, w)
				g6 = g5 + gC
				g7 = base.I32_rotl(g6^gD, x)
				g8 = g7 + gS
				g9 = base.I32_rotl(g8^g0, u)
				ha = g9 + gL
				hb = base.I32_rotl(ha^g7, v)
				a5 = hb + g8
				a6 = base.I32_rotl(a5^g9, w)
				a7 = a6 + ha
				hc = base.I32_rotl(a7^hb, x)
				hd = gT + gQ
				he = base.I32_rotl(hd^gR, x)
				hf = he + gZ
				hg = base.I32_rotl(hf^gK, u)
				hh = g6 + hg
				hi = base.I32_rotl(hh^he, v)
				a8 = hi + hf
				a9 = base.I32_rotl(a8^hg, w)
				ba = a9 + hh
				hj = base.I32_rotl(ba^hi, x)
				hk = base.I32_rotl(g1^gY, x)
				hl = hk + gJ
				hm = base.I32_rotl(g5^hl, u)
				hn = hm + hd
				ho = base.I32_rotl(hn^hk, v)
				bb = ho + hl
				bc = base.I32_rotl(bb^hm, w)
				bd = bc + hn
				hp = base.I32_rotl(bd^ho, x)
				hq = gz + 2
				if uint32(hq) < 18 {
					gm = bc
					gn = a3
					gp = a6
					gq = a9
					gr = ba
					gs = bd
					gt = a4
					gu = a7
					aY = hc
					aZ = hj
					a0 = hp
					a1 = g4
					gv = a2
					gw = a5
					gx = a8
					gy = bb
					gz = hq
					continue
				}
				break
				break
			}
			jV = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(l0+92))) = jV + bb
			jW = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			*(*int32)(unsafe.Add(a, uint32(l0+96))) = jW + a8
			jX = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			*(*int32)(unsafe.Add(a, uint32(l0+100))) = jX + a5
			jY = *(*int32)(unsafe.Add(a, uint32(l0+40)))
			*(*int32)(unsafe.Add(a, uint32(l0+104))) = jY + a2
			jZ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
			*(*int32)(unsafe.Add(a, uint32(l0+108))) = jZ + g4
			j0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			*(*int32)(unsafe.Add(a, uint32(l0+112))) = j0 + hp
			j1 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			*(*int32)(unsafe.Add(a, uint32(l0+116))) = j1 + hj
			j2 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
			*(*int32)(unsafe.Add(a, uint32(l0+120))) = j2 + hc
			j3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
			*(*int32)(unsafe.Add(a, uint32(l0+124))) = j3 + a7
			j4 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			*(*int32)(unsafe.Add(a, uint32(l0+128))) = j4 + a4
			*(*int32)(unsafe.Add(a, uint32(l0+156))) = 16
			j5 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			*(*int32)(unsafe.Add(a, uint32(l0+132))) = j5 + bd
			j6 = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			*(*int32)(unsafe.Add(a, uint32(l0+136))) = j6 + ba
			hr = l0 + 76
			hs = *(*int32)(unsafe.Add(a, uint32(hr)))
			ht = hs + 1
			*(*int32)(unsafe.Add(a, uint32(hr))) = ht
			*(*int32)(unsafe.Add(a, uint32(l0+140))) = hs + a9
			hu = l0 + 80
			hv = *(*int32)(unsafe.Add(a, uint32(hu)))
			*(*int32)(unsafe.Add(a, uint32(l0+144))) = hv + a6
			hw = *(*int32)(unsafe.Add(a, uint32(l0+84)))
			*(*int32)(unsafe.Add(a, uint32(l0+148))) = hw + a3
			j7 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
			*(*int32)(unsafe.Add(a, uint32(l0+152))) = j7 + bc
			if ht != 0 {
			} else {
				hx = hv + 1
				*(*int32)(unsafe.Add(a, uint32(hu))) = hx
				if hx != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+84))) = hw + 1
				}
			}
			hy = 16
			*(*int32)(unsafe.Add(a, uint32(aW))) = hy
			hz = hy
		}
		hA = ak + (16-hz)<<2
		hB = *(*int32)(unsafe.Add(a, uint32(hA)))
		hC = 0
		*(*int32)(unsafe.Add(a, uint32(hA))) = hC
		j8 = *(*int32)(unsafe.Add(a, uint32(aW)))
		hD = j8 + -1
		*(*int32)(unsafe.Add(a, uint32(aW))) = hD
		if hB == hC {
			aX = hD
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = hB
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hE = j9 + 16
	ka = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+188))) = ka
	return
}
func Fn2591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aA, c, aB, v, w, aC, aD, x, e, aE, aF, aG, y, z, A int32
	var B, aH, aI, h, i, aJ, aK, C, D, o, f, E, F, G, H, I int32
	var p, J, aL, K, aM, g, L, N, O, aN, aO, aP, aQ, P, q, aR int32
	var Q, R, S, T, aS, aT, U, aU, aV, j, V, k, W, X, Y, Z int32
	var aW, aX, r, aY, aZ, aa, ab, ac, l, a0, ad, a1, ae, d, af, s int32
	var ag, n, ah, ai, aj, a2, ak, al, t, am, a3, an, a4, ao, a5, a6 int32
	var ap, a7, a8, aq, ar, as, a9, at, au, av, aw, u, ax, ba, ay, bb int32
	var az int32
	_, _, _, _ = aC, aG, aO, aX
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	if l1 < 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aA != 20216096 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if c == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB == 1 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	aC = 0
	aD = m.G0
	x = 16
	e = aD - x
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16960884
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1058
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, _consts[44]))
	aG = Fn4108(m, aE, aF, 16879944, e)
	a = m.M
	m.G0 = e + x
	return -1
f:
	if c == l1 {
		az = 0
		goto g
	}
	if l1 != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20309452
	return 0
g:
	return az
o:
	if c != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	if l1 != 0 {
		goto q
	}
	g = 20309452
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g != 0 {
		goto r
	}
	L = -1
s:
	return L
p:
	if uint32(l1) < 536870908 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = Fn1132(m, aN)
	a = m.M
	return -1
q:
	if !(-1 < l1) {
		Fn4147(m, 16960884, 40)
		a = m.M
		g = 0
		goto b
	}
	if 20 < uint32(l1) {
		goto u
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	h = aI + l1<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if i == aH {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = aK + -1
	Fn2197(m, i)
	a = m.M
	o = i
v:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	f = o
w:
	E = l1 << 2
	if E == 0 {
		goto x
	}
	base.MemoryFill(m, f+16, int32(0), E)
x:
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = f + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	J = f + -4
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | aL&3
	K = F + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	g = f
	goto b
l:
	g = 0
	goto b
y:
	D = Fn4137(m)
	a = m.M
	if D != 0 {
		f = D
		goto w
	}
	goto l
k:
	C = Fn4222(m, 20216096, l1)
	a = m.M
	if C != 0 {
		o = C
		goto v
	}
	goto l
u:
	if 536870907 < uint32(l1) {
		goto y
	}
	goto k
r:
	L = 0
	goto s
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	if aP != 0 {
		aQ = 0
		P = -4
		q = b + P
		aR = *(*int32)(unsafe.Add(a, uint32(q)))
		Q = aR & P
		R = b + -8
		S = *(*int32)(unsafe.Add(a, uint32(R)))
		*(*int32)(unsafe.Add(a, uint32(Q))) = S
		T = S + 4
		aS = *(*int32)(unsafe.Add(a, uint32(T)))
		*(*int32)(unsafe.Add(a, uint32(T))) = aS&3 | Q
		*(*int32)(unsafe.Add(a, uint32(R))) = aQ
		aT = *(*int32)(unsafe.Add(a, _consts[13]))
		U = aT + 3824
		aU = *(*int32)(unsafe.Add(a, uint32(U)))
		*(*int32)(unsafe.Add(a, uint32(U))) = aU + -1
		aV = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = aV & 1
	}
	if c <= l1 {
		goto z
	}
	j = l1<<2 + b + 16
	V = c - l1
A:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	Y = V + -1
	if Y != 0 {
		j = j + 4
		V = Y
		goto A
	}
z:
	Z = *(*int32)(unsafe.Add(a, _consts[45]))
	if Z == 0 {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, _consts[46]))
	aX = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, aW)
	a = m.M
B:
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(r+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r+20)))
	aa = 3
	ab = (aY + aZ*l1 + aa) & -4
	ac = *(*int32)(unsafe.Add(a, uint32(r+84)))
	l = (int32(uint32(ac)>>14)&1 + base.B2i32(ac&24 != 0)) << (uint(aa) % 32)
	if uint32(ab) <= uint32(l^2147483647) {
		goto C
	}
	a0 = Fn4137(m)
	a = m.M
	d = a0
m:
	if d != 0 {
		goto D
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	if c+-1 < af {
		goto E
	}
	s = c<<2 + b + 12
	ag = c
F:
	n = *(*int32)(unsafe.Add(a, uint32(s)))
	if n == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	aj = ag + -1
	if 0 < aj {
		s = s + -4
		ag = aj
		goto F
	}
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(a2+84)))
	al = b + -8
	t = *(*int32)(unsafe.Add(a, uint32(al)))
	if t == 0 {
		goto G
	}
	am = -4
	a3 = *(*int32)(unsafe.Add(a, uint32(b+am)))
	an = a3 & am
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = a4
	ao = t + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5&3 | an
	a6 = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = a6 + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + -1
G:
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	aq = a8 + 3752
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar < 1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + -1
H:
	Fn2375(m, b+(ak<<17>>31-base.B2i32(ak&24 != 0))<<3)
	a = m.M
	return -1
D:
	Fn2198(m, d)
	a = m.M
	if l1 <= c {
		goto n
	}
	as = (l1 - c) << 2
	if as == 0 {
		goto n
	}
	base.MemoryFill(m, d+c<<2+16, int32(0), as)
n:
	a9 = 0
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = d + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = u
	ax = d + -4
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | ba&3
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	ay = at + 3824
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bb + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = u
	az = a9
	goto g
C:
	ad = Fn2374(m, b-l, l+ab)
	a = m.M
	if ad == 0 {
		a1 = Fn4137(m)
		a = m.M
		d = a1
		goto m
	}
	ae = ad + l
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = l1
	d = ae
	goto m
}
func Fn2681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, A, ax, r, c, ay, az, s, aA, aB, aC, B, t, C, D int32
	var aD, E, F, e, u, G, aE, H, k, I, J, K, aF, aG, aH, L int32
	var v, N, O, aI, P, Q, w, aJ, aK, f, l, R, h, n, S, aL int32
	var d, aM, i, aN, T, U, g, aO, V, W, aP, X, aQ, Y, Z, aR int32
	var aa, x, ab, ac, aS, j, ad, aT, ae, o, af, ag, ah, ai, y, aU int32
	var aV, aW, aj, aX, aY, aZ, ak, z, al, am, a0, an, ao, p, ap, aq int32
	var ar, q, as, at, au, av, a1 int32
	_ = aR
	aw = m.G0
	b = aw - 16
	m.G0 = b
	A = l1 + 8
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if ax < 1 {
		goto k
	}
	r = 0
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1+16+r<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if -1 < az {
		goto a
	}
	s = c + 84
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA&2 == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	aC = *(*int32)(unsafe.Add(a, uint32(c+180)))
	B = aC + -1
	t = aB + B*28
	C = t + 91548
	if 10 < uint32(B) {
		goto n
	}
	D = t + 97240
o:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	if aD == c {
		goto p
	}
	E = D
q:
	F = E + 20
r:
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	if e == 0 {
		goto a
	}
	u = Fn1649(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if u != 0 {
		d = u
		goto h
	}
	G = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aE + 88
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if k == G {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aF&2 == K {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = *(*int32)(unsafe.Add(a, uint32(c+180)))
	L = aH + -1
	v = aG + L*28
	N = v + 91548
	if 10 < uint32(L) {
		goto t
	}
	O = v + 97240
u:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	if aI == c {
		goto v
	}
	P = O
w:
	Q = P + 20
x:
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	if w == 0 {
		goto b
	}
	aJ = Fn1785(m, w, b+8, b+12, b+4, 0)
	a = m.M
	if aJ == 0 {
		goto b
	}
y:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if f == 20198636 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 1 {
		goto c
	}
	if 1073741823 < uint32(l) {
		h = l
		goto z
	}
	R = l + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	h = R
z:
	if f != l0 {
		goto A
	}
	if 1073741823 < uint32(h) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h + -1
B:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		d = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	d = n
h:
	aM = m.G0
	i = aM - 16
	m.G0 = i
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aN != 20225472 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if T != -1 {
		ac = T
		goto i
	}
C:
	U = Fn2165(m, d)
	a = m.M
	if U != -1 {
		ac = U
		goto i
	}
	g = Fn4125(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	if aO == V {
		goto D
	}
	Fn4105(m, g)
	a = m.M
	j = -1
d:
	m.G0 = i + 16
	if j == 0 {
		goto e
	}
	ad = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aT + 88
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if o == ad {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	if e == 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if y == 20193232 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if aU&536870912 != 0 {
		goto g
	}
	aV = Fn2627(m, y, 20193232)
	a = m.M
	if aV != 0 {
		goto g
	}
E:
	Fn4147(m, 16960634, 4611)
	a = m.M
	aj = -1
F:
	if aj != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX&2 == 0 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+180)))
	ak = aZ + -1
	z = aY + ak*28
	al = z + 91548
	if 10 < uint32(ak) {
		goto H
	}
	am = z + 97240
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	if a0 == c {
		goto J
	}
	an = am
K:
	ao = an + 20
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq == 0 {
		au = p
		goto j
	}
a:
	av = r + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if av < a1 {
		r = av
		goto l
	}
k:
	m.G0 = b + 16
	return
m:
	F = c + 180
	goto r
n:
	D = C
	goto o
p:
	E = C
	goto q
s:
	Q = c + 180
	goto x
t:
	O = N
	goto u
v:
	P = N
	goto w
c:
	aL = Fn1785(m, w, b+8, b+12, b+4, 0)
	a = m.M
	if aL != 0 {
		goto y
	}
	goto b
A:
	if 1073741823 < uint32(h) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h + -1
	goto c
i:
	aS = Fn1813(m, e, d, ac)
	a = m.M
	j = aS
	goto d
D:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if W != 20193232 {
		goto L
	}
	Y = 17036955
	Z = V
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	aR = Fn4103(m, Z, Y, i)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		j = -1
		goto d
	}
	x = -1
	ab = aa + x
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		j = x
		goto d
	}
	Fn2144(m, g)
	a = m.M
	j = x
	goto d
L:
	aP = Fn2627(m, W, 20193232)
	a = m.M
	if aP != 0 {
		goto N
	}
	X = 17036996
O:
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = X
	Z = aQ
	goto M
N:
	X = 17036955
	goto O
g:
	aW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aj = aW
	goto F
j:
	Fn2144(m, au)
	a = m.M
	goto a
G:
	ar = c + 180
	q = *(*int32)(unsafe.Add(a, uint32(ar)))
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto a
	}
	au = q
	goto j
H:
	am = al
	goto I
J:
	an = al
	goto K
}
func Fn3074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, x, i, ag, ah, ai, aj, ak, al, am, an, j, y, z, h int32
	var g, n, b, ao, ap, k, o, A, aq, B, C, ar, p, q, r, D int32
	var s, as, E, F, G, H, I, J, c, K, d, at, L, au, N, av int32
	var aw, ax, ay, az, aA, O, P, aB, t, u, v, Q, w, aC, R, S int32
	var T, U, V, W, e, X, f, aD, Y, aE, Z, aF, aa, aG, ab, aH int32
	var aI, aJ, aK, ac, l, aL, aM, aN, ad int32
	_, _, _ = ae, ai, ap
	if l0 == 0 {
		ae = 0
		af = m.G0
		x = 16
		i = af - x
		m.G0 = i
		*(*int32)(unsafe.Add(a, uint32(i))) = 16960939
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3347
		ag = *(*int32)(unsafe.Add(a, _consts[0]))
		ah = *(*int32)(unsafe.Add(a, _consts[44]))
		ai = Fn4108(m, ag, ah, 16879944, i)
		a = m.M
		m.G0 = i + x
		return 0
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 != 0 {
		goto c
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn3052(m, 16885718)
	a = m.M
	if j == al {
		goto b
	}
	Fn4107(m, an, am, j)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
b:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = h + 1
	if 536870911 < uint32(g) {
		goto d
	}
	n = g << 2
	b = Fn2362(m, n)
	a = m.M
	if b != 0 {
		goto e
	}
d:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = Fn1132(m, ao)
	a = m.M
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = k & 32
	switch int32(uint32(k)>>2)&7 + -1 {
	case 0:
		goto f
	default:
	case 3:
		goto g
	}
	if o == 0 {
		goto h
	}
	if k&64 != 0 {
		goto i
	}
	P = 28
j:
	t = l0 + P
k:
	if g == 0 {
		goto a
	}
	u = g & 7
	if u != 0 {
		goto l
	}
	U = t
	V = g
	W = b
m:
	if uint32(h) < 7 {
		goto a
	}
	e = U
	X = V
	f = W
n:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	Y = 4
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	*(*int32)(unsafe.Add(a, uint32(f+Y))) = aE
	Z = 8
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(e+Y))))
	*(*int32)(unsafe.Add(a, uint32(f+Z))) = aF
	aa = 12
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	*(*int32)(unsafe.Add(a, uint32(f+aa))) = aG
	ab = 16
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(e+Z))))
	*(*int32)(unsafe.Add(a, uint32(f+ab))) = aH
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e+10))))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aI
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+aa))))
	*(*int32)(unsafe.Add(a, uint32(f+24))) = aJ
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e+14))))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aK
	ac = X + -8
	if ac != 0 {
		e = e + ab
		X = ac
		f = f + 32
		goto n
	}
a:
	if l1 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return b
f:
	if o == 0 {
		goto p
	}
	if k&64 != 0 {
		goto q
	}
	C = 28
r:
	p = l0 + C
s:
	if g == 0 {
		goto a
	}
	q = g & 7
	if q != 0 {
		goto t
	}
	H = p
	I = g
	J = b
u:
	if uint32(h) < 7 {
		goto a
	}
	c = H
	K = I
	d = J
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	L = 4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*int32)(unsafe.Add(a, uint32(d+L))) = au
	N = 8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	*(*int32)(unsafe.Add(a, uint32(d+N))) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = aA
	O = K + -8
	if O != 0 {
		c = c + N
		K = O
		d = d + 32
		goto v
	}
	goto a
g:
	if o == 0 {
		goto w
	}
	if k&64 != 0 {
		goto x
	}
	A = 28
y:
	B = l0 + A
z:
	if n == 0 {
		goto a
	}
	base.MemoryCopy(m, b, B, n)
	goto a
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	B = aq
	goto z
x:
	A = 20
	goto y
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	p = ar
	goto s
q:
	C = 20
	goto r
t:
	r = p
	D = q
	s = b
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	E = s + 4
	F = r + 1
	G = D + -1
	if G != 0 {
		r = F
		D = G
		s = E
		goto A
	}
	H = F
	I = h - q + 1
	J = E
	goto u
h:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	t = aB
	goto k
i:
	P = 20
	goto j
l:
	v = t
	Q = u
	w = b
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	R = w + 4
	S = v + 2
	T = Q + -1
	if T != 0 {
		v = S
		Q = T
		w = R
		goto B
	}
	U = S
	V = h - u + 1
	W = R
	goto m
o:
	l = 0
C:
	aL = *(*int32)(unsafe.Add(a, uint32(b+l)))
	if aL != 0 {
		l = l + 4
		goto C
	}
	if (l+0)>>2 == h {
		ad = b
		goto D
	}
	Fn2365(m, b)
	a = m.M
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aN, 16867040)
	a = m.M
	ad = aM
D:
	return ad
}
func Fn3145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, r, A, aX, s, Y, Z, aa, aY, ab, ac, aZ, B, a0, ad, d int32
	var a1, ae, a2, af, t, u, a3, ag, a4, ah, ai, l, aj, a5, a6, C int32
	var a7, D, ak, i, E, a8, a9, F, al, h, ba, e, n, bb, am, an int32
	var o, ao, bc, bd, ap, aq, ar, as, G, be, H, at, au, bf, bg, I int32
	var bh, bi, J, av, aw, b, K, ax, ay, bj, bk, bl, L, bm, az, f int32
	var bn, aA, bo, aB, v, w, bp, aC, bq, aD, aE, p, aF, br, bs, N int32
	var bt, O, aG, j, aH, aI, P, bu, bv, Q, aJ, bw, bx, x, R, by int32
	var aK, g, bz, aL, bA, aM, y, z, bB, aN, bC, aO, aP, q, aQ, bD int32
	var bE, S, bF, T, aR, k, aS, aT, U, bG, bH, V, bI, bJ, W, aU int32
	var aV, X, c int32
	_ = bi
	aW = m.G0
	r = aW - 16
	m.G0 = r
	A = *(*int32)(unsafe.Add(a, uint32(l2+260)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aX != 20226272 {
		goto t
	}
	s = 1
	if 65535 < uint32(l0) {
		c = s
		goto a
	}
	if l0 != 0 {
		goto u
	}
	ac = 0
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = aZ + 1
	if B <= A {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2+260)))
	ad = a0 << 1
	if ad < B {
		goto x
	}
	d = ad
y:
	if -1 < d {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a1, 17003519)
	a = m.M
	i = -1
c:
	if i != 0 {
		c = 2
		goto a
	}
w:
	E = *(*int32)(unsafe.Add(a, uint32(l2+256)))
	if E == 0 {
		F = l2
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if a8 == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E+20)))
	F = a9
j:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = al + 1
	*(*uint8)(unsafe.Add(a, uint32(F+al))) = uint8(ac)
	c = 0
a:
	m.G0 = r + 16
	return c
t:
	h = 2
	ba = m.G0
	e = ba - 16
	m.G0 = e
	n = Fn1648(m, l0)
	a = m.M
	if n != 0 {
		goto B
	}
	b = 0
b:
	m.G0 = e + 16
	if b == 0 {
		c = h
		goto a
	}
	if b != 20198636 {
		goto C
	}
	K = 1
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ax {
		c = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ay
	if ay != 0 {
		c = K
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	c = K
	goto a
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l0)>>11)+8))))
	if Y == 255 {
		c = s
		goto a
	}
	Z = l1 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+Y<<4+int32(uint32(l0)>>7)&15))))
	if aa == 255 {
		c = s
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aY<<4+aa<<7+l0&127))))
	if ab == 0 {
		c = s
		goto a
	}
	ac = ab
	goto v
x:
	d = B
	goto y
z:
	ae = l2 + 260
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d <= a2 {
		goto f
	}
	af = 256
	t = l2 + af
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		ag = af
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	ag = a3
D:
	if d <= ag {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+268)))
	if a4 == 0 {
		l = d
		goto E
	}
	ah = int32(uint32(d) >> 2)
	if uint32(ah^2147483647) < uint32(d) {
		goto F
	}
	ai = ah
G:
	l = ai + d
E:
	aj = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if u == 0 {
		goto H
	}
	if aj == 0 {
		goto I
	}
	a5 = Fn643(m, u, l)
	a = m.M
	if a5 != 0 {
		i = -1
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(ae))) = d
	i = 0
	goto c
F:
	ai = 0
	goto G
H:
	if aj == 0 {
		goto J
	}
	C = Fn640(m, 0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	if C != 0 {
		goto K
	}
	i = -1
	goto c
I:
	a6 = Fn779(m, t, l)
	a = m.M
	if a6 == 0 {
		goto f
	}
	i = -1
	goto c
k:
	base.MemoryCopy(m, ak, l2, int32(256))
	goto f
J:
	D = Fn740(m, 0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	if D != 0 {
		goto L
	}
	i = -1
	goto c
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	ak = a7
	goto k
L:
	ak = D + 16
	goto k
A:
	F = E + 16
	goto j
B:
	bb = Fn508(m, l1, n, e+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	if bb == 0 {
		b = 20198636
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto M
	}
	ao = 0
	bc = *(*int32)(unsafe.Add(a, _consts[48]))
	bd = Fn4122(m, bc)
	a = m.M
	if bd == ao {
		b = ao
		goto b
	}
	Fn4127(m)
	a = m.M
	b = 20198636
	goto b
M:
	ap = 20198636
	if o == ap {
		b = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+84)))
	if ar&16777216 == 0 {
		goto N
	}
	as = Fn1654(m, o)
	a = m.M
	if uint32(as) < 256 {
		goto O
	}
	G = 0
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, be, 17038141)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		b = G
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	if au != 0 {
		b = G
		goto b
	}
	Fn2144(m, H)
	a = m.M
	b = G
	goto b
N:
	if ar&134217728 != 0 {
		b = o
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	I = 0
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	bi = Fn4103(m, bh, 16848290, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		b = I
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aw
	if aw != 0 {
		b = I
		goto b
	}
	Fn2144(m, J)
	a = m.M
	b = I
	goto b
O:
	*(*uint8)(unsafe.Add(a, uint32(r+15))) = uint8(as)
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = bf
	goto b
C:
	bj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&1 == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = bl + 1
	if L <= A {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2+260)))
	az = bm << 1
	if az < L {
		goto Q
	}
	f = az
R:
	if -1 < f {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bn, 17003519)
	a = m.M
	j = -1
d:
	if j == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = h
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI == 0 {
		X = h
		goto i
	}
	c = h
	goto a
i:
	Fn2144(m, b)
	a = m.M
	c = X
	goto a
n:
	W = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		c = W
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		c = W
		goto a
	}
	X = W
	goto i
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = bx + x
	if R <= A {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2+260)))
	aK = by << 1
	if aK < R {
		goto T
	}
	g = aK
U:
	if -1 < g {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bz, 17003519)
	a = m.M
	k = -1
e:
	if k == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		c = h
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT == 0 {
		X = h
		goto i
	}
	c = h
	goto a
m:
	P = *(*int32)(unsafe.Add(a, uint32(l2+256)))
	if P == 0 {
		Q = l2
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if bu == 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P+20)))
	Q = bv
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	*(*uint8)(unsafe.Add(a, uint32(Q+aJ))) = uint8(bw)
	goto n
Q:
	f = L
	goto R
S:
	aA = l2 + 260
	bo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if f <= bo {
		goto g
	}
	aB = 256
	v = l2 + aB
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		aC = aB
		goto X
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aC = bp
X:
	if f <= aC {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2+268)))
	if bq == 0 {
		p = f
		goto Y
	}
	aD = int32(uint32(f) >> 2)
	if uint32(aD^2147483647) < uint32(f) {
		goto Z
	}
	aE = aD
aa:
	p = aE + f
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if w == 0 {
		goto ab
	}
	if aF == 0 {
		goto ac
	}
	br = Fn643(m, w, p)
	a = m.M
	if br != 0 {
		j = -1
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(aA))) = f
	j = 0
	goto d
Z:
	aE = 0
	goto aa
ab:
	if aF == 0 {
		goto ad
	}
	N = Fn640(m, 0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if N != 0 {
		goto ae
	}
	j = -1
	goto d
ac:
	bs = Fn779(m, v, p)
	a = m.M
	if bs == 0 {
		goto g
	}
	j = -1
	goto d
q:
	base.MemoryCopy(m, aG, l2, int32(256))
	goto g
ad:
	O = Fn740(m, 0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if O != 0 {
		goto af
	}
	j = -1
	goto d
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(N+20)))
	aG = bt
	goto q
af:
	aG = O + 16
	goto q
W:
	Q = P + 16
	goto p
o:
	U = *(*int32)(unsafe.Add(a, uint32(l2+256)))
	if U == 0 {
		V = l2
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if bG == 0 {
		goto ag
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U+20)))
	V = bH
r:
	if x == 0 {
		goto ah
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, V+bI, b+16, x)
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bJ + x
	goto n
T:
	g = R
	goto U
V:
	aL = l2 + 260
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if g <= bA {
		goto h
	}
	aM = 256
	y = l2 + aM
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		aN = aM
		goto ai
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aN = bB
ai:
	if g <= aN {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2+268)))
	if bC == 0 {
		q = g
		goto aj
	}
	aO = int32(uint32(g) >> 2)
	if uint32(aO^2147483647) < uint32(g) {
		goto ak
	}
	aP = aO
al:
	q = aP + g
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if z == 0 {
		goto am
	}
	if aQ == 0 {
		goto an
	}
	bD = Fn643(m, z, q)
	a = m.M
	if bD != 0 {
		k = -1
		goto e
	}
h:
	*(*int32)(unsafe.Add(a, uint32(aL))) = g
	k = 0
	goto e
ak:
	aP = 0
	goto al
am:
	if aQ == 0 {
		goto ao
	}
	S = Fn640(m, 0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S != 0 {
		goto ap
	}
	k = -1
	goto e
an:
	bE = Fn779(m, y, q)
	a = m.M
	if bE == 0 {
		goto h
	}
	k = -1
	goto e
s:
	base.MemoryCopy(m, aR, l2, int32(256))
	goto h
ao:
	T = Fn740(m, 0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	if T != 0 {
		goto aq
	}
	k = -1
	goto e
ap:
	bF = *(*int32)(unsafe.Add(a, uint32(S+20)))
	aR = bF
	goto s
aq:
	aR = T + 16
	goto s
ag:
	V = U + 16
	goto r
}
func Fn3174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, l, O, at, au, av, aw, ax, ay, az, aA, P, Q, G, R, S int32
	var k, H, n, T, c, h, U, aB, b, V, aC, o, aD, aE, aF, d int32
	var p, A, aG, W, aH, X, Y, B, aI, Z, aJ, aa, t, aK, aL, aM int32
	var q, ab, C, ac, aN, ad, I, ae, aO, u, af, ag, v, aP, w, ah int32
	var ai, x, aQ, y, aj, ak, al, z, aR, am, i, f, g, aS, D, J int32
	var aT, an, ao, ap, K, L, E, r, s, F, aq, aU, ar, N, e, j int32
	_, _, _ = aw, aA, aJ
	as = m.G0
	l = as - 32
	m.G0 = l
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if at&16 != 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = Fn4103(m, av, 16855771, l)
	a = m.M
	j = -1
c:
	m.G0 = l + 32
	return j
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = l0
		az = *(*int32)(unsafe.Add(a, _consts[10]))
		aA = Fn4103(m, az, 16974082, l+16)
		a = m.M
		j = -1
		goto c
	}
	P = 0
	Q = 16
	G = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	R = 2
	S = 7
	k = int32(uint32(G)>>(uint(R)%32)) & S
	H = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	n = int32(uint32(H)>>(uint(R)%32)) & S
	if uint32(k) < uint32(n) {
		j = P
		goto c
	}
	T = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	if c < h {
		j = P
		goto c
	}
	if G&32 == 0 {
		goto n
	}
	if G&64 != 0 {
		goto o
	}
	U = 28
p:
	b = l0 + U
q:
	if H&32 == 0 {
		goto r
	}
	if H&64 != 0 {
		goto s
	}
	V = 28
t:
	o = l1 + V
u:
	if h != 1 {
		goto v
	}
	switch n + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	d = aF
g:
	p = -1
	switch k + p {
	default:
	case 1:
		goto y
	case 2:
		goto h
	case 3:
		goto z
	}
	if 255 < uint32(d) {
		e = p
		goto a
	}
	if 15 < c {
		goto A
	}
	if uint32(b+c) <= uint32(b) {
		e = p
		goto a
	}
	A = 0
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	if aG != d&255 {
		goto C
	}
	e = A
a:
	j = base.B2i32(e != -1)
	goto c
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = aB
	goto q
o:
	U = 20
	goto p
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = aC
	goto u
s:
	V = 20
	goto t
A:
	ae = 0
	if b&3 == ae {
		goto i
	}
	if c == 0 {
		goto i
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aO != d&255 {
		goto D
	}
	r = b
	s = c
e:
	F = r
	aq = s
E:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aU != d&255 {
		goto F
	}
	N = F
G:
	if N == 0 {
		e = p
		goto a
	}
	e = N - b
	goto a
H:
	if c == 0 {
		goto j
	}
	C = b
	ac = c
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN != d {
		goto J
	}
	I = C
K:
	if I != 0 {
		goto L
	}
	e = -1
	goto a
d:
	ab = base.B2i32(q != -1)
	if n == k {
		j = ab
		goto c
	}
	Fn2365(m, t)
	a = m.M
	j = ab
	goto c
M:
	aM = Fn3155(m, b, c, t, h, -1, 1)
	a = m.M
	q = aM
	goto d
h:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aJ = base.B2i32(n == k)
	if n == k {
		t = o
		goto k
	}
	aa = Fn3152(m, n, o, h, k)
	a = m.M
	if aa != 0 {
		t = aa
		goto k
	}
	j = -1
	goto c
x:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	d = aE
	goto g
w:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = aD
	goto g
z:
	if 15 < c {
		goto H
	}
	X = -1
	Y = b + c<<2
	if uint32(Y) <= uint32(b) {
		e = X
		goto a
	}
	B = 0
N:
	aI = *(*int32)(unsafe.Add(a, uint32(b+B)))
	if aI != d {
		goto O
	}
	e = B >> 2
	goto a
y:
	if 65535 < uint32(d) {
		e = p
		goto a
	}
	aH = Fn3113(m, b, c, d)
	a = m.M
	e = aH
	goto a
C:
	W = A + 1
	if c != W {
		A = W
		goto B
	}
	e = p
	goto a
O:
	Z = B + 4
	if uint32(b+Z) < uint32(Y) {
		B = Z
		goto N
	}
	e = X
	goto a
k:
	switch k + -1 {
	default:
	case 1:
		goto P
	case 2:
		goto h
	case 3:
		goto Q
	}
	if h != 0 {
		goto M
	}
	q = 0
	goto d
Q:
	if h != 0 {
		goto R
	}
	q = 0
	goto d
P:
	if h == 0 {
		q = 0
		goto d
	}
	aK = Fn3153(m, b, c, t, h, -1, 1)
	a = m.M
	q = aK
	goto d
R:
	aL = Fn3154(m, b, c, t, h, -1, 1)
	a = m.M
	q = aL
	goto d
L:
	e = (I - b) >> 2
	goto a
j:
	I = 0
	goto K
J:
	ad = ac + -1
	if ad != 0 {
		C = C + 4
		ac = ad
		goto I
	}
	goto j
f:
	N = 0
	goto G
b:
	if i == 0 {
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aS == d&255 {
		L = f
		E = g
		goto l
	}
	if uint32(g) < 4 {
		L = f
		E = g
		goto l
	}
	D = f
	J = g
S:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	an = aT ^ d&255*16843009
	ao = -2139062144
	if (16843008-an|an)&ao != ao {
		r = D
		s = J
		goto e
	}
	ap = D + 4
	K = J + -4
	if 3 < uint32(K) {
		D = ap
		J = K
		goto S
	}
	L = ap
	E = K
l:
	if E == 0 {
		goto f
	}
	r = L
	s = E
	goto e
i:
	i = base.B2i32(c != ae)
	f = b
	g = c
	goto b
D:
	u = c + -1
	af = 0
	ag = base.B2i32(u != af)
	v = b + 1
	if v&3 == af {
		i = ag
		f = v
		g = u
		goto b
	}
	if u == 0 {
		i = ag
		f = v
		g = u
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aP == d&255 {
		r = v
		s = u
		goto e
	}
	w = c + -2
	ah = 0
	ai = base.B2i32(w != ah)
	x = b + 2
	if x&3 == ah {
		i = ai
		f = x
		g = w
		goto b
	}
	if w == 0 {
		i = ai
		f = x
		g = w
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aQ == d&255 {
		r = x
		s = w
		goto e
	}
	y = c + -3
	aj = 0
	ak = base.B2i32(y != aj)
	al = 3
	z = b + al
	if z&al == aj {
		i = ak
		f = z
		g = y
		goto b
	}
	if y == 0 {
		i = ak
		f = z
		g = y
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aR == d&255 {
		r = z
		s = y
		goto e
	}
	am = c + -4
	i = base.B2i32(am != 0)
	f = b + 4
	g = am
	goto b
F:
	ar = aq + -1
	if ar != 0 {
		F = F + 1
		aq = ar
		goto E
	}
	goto f
	goto f
}
func Fn3659(m *base.Module, l0 int32) int32 {
	a := m.M
	var aN, aO, b, h, L, aP, f, N, aQ, aR, aS, aT, i, j, O, aU int32
	var aV, aW, P, Q, R, S, A, T, aX, U, aY, V, W, B, X, c int32
	var Y, e, v, aZ, Z, a0, a1, aa, a2, ab, s, t, g, ac, a3, a4 int32
	var ad, a5, ae, a6, af, a7, ag, C, a8, a9, ah, ba, ai, bb, aj, bc int32
	var ak, w, al, am, an, ao, D, u, bd, ap, be, bf, x, aq, ar, as int32
	var bg, bh, bi, at, bj, au, bk, av, E, bl, bm, aw, bn, ax, bo, ay int32
	var bp, az, y, aA, aB, aC, F, p, bq, d, z, br, G, aD, bs, bt int32
	var bu, aE, aF, H, aG, bv, bw, k, aH, aI, bx, by, bz, q, l, r int32
	var aJ, I, J, aK, aL, aM, n, o, K int32
	_, _, _, _, _, _ = bi, bs, bt, bv, bw, bz
	aN = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	L = 8
	aP = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	f = *(*int32)(unsafe.Add(a, uint32(aP+L)))
	if f < 6 {
		goto m
	}
	N = Fn2362(m, f<<2)
	a = m.M
	if N != 0 {
		c = N
		goto f
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if aS == aQ {
		goto n
	}
	aT = 0
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	if j == aT {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 20309452
	O = j + 8
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))) = aU
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50]))) = aW + -1
	Fn2197(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	A = j + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = A
	T = j + -4
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aX&3
	U = P + 3824
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = A
	B = j
g:
	Fn4100(m, h, B)
	a = m.M
	K = 0
h:
	m.G0 = b + 64
	return K
a:
	if n == b+32 {
		K = o
		goto h
	}
	Fn2365(m, n)
	a = m.M
	K = o
	goto h
c:
	if q < 1 {
		n = l
		o = r
		goto a
	}
	aJ = q
	I = l
p:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aL
	if aL != 0 {
		goto i
	}
	Fn2144(m, J)
	a = m.M
i:
	aM = aJ + -1
	if aM != 0 {
		aJ = aM
		I = I + 4
		goto p
	}
	n = l
	o = r
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + aH
	if e == aH {
		goto r
	}
	aI = 17022557
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = Fn4103(m, by, 16936957, b+16)
	a = m.M
	q = e
	l = c
	r = bx
	goto c
t:
	F = 0
	p = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, t, s, F)
	a = m.M
	bq = m.G0
	d = bq - 64
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if p != 0 {
		goto u
	}
	if z == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if br != 0 {
		k = 0
		goto b
	}
v:
	G = 0
	aD = *(*int32)(unsafe.Add(a, _consts[44]))
	if g == G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	bs = Fn4108(m, h, aD, 16878702, d+16)
	a = m.M
	k = G
b:
	m.G0 = d + 64
	q = s
	l = t
	r = k
	goto c
x:
	ae = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if af == ae {
		ag = ae
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = a7
y:
	if ag == 0 {
		goto d
	}
	C = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(a9+88)))
	if ah == C {
		ai = C
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = ba
z:
	bb = Fn4118(m, ai, a8)
	a = m.M
	if bb == 0 {
		q = e
		l = c
		r = C
		goto c
	}
	aj = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bc + 88
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	if w == aj {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto d
	}
	Fn2144(m, w)
	a = m.M
d:
	if e != 0 {
		goto q
	}
	if f == 1 {
		n = c
		o = 0
		goto a
	}
	an = 2
	if an < f {
		goto A
	}
	ao = an
B:
	D = 20
	u = 0
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(bd+D)))
	be = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+112)))
	x = m.T0[bf].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	if x == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto j
	}
	Fn2144(m, x)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 2
	if u != 0 {
		goto E
	}
	as = 17053428
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = Fn4103(m, bh, 16937054, b)
	a = m.M
	n = c
	o = bg
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if a3&8 == 0 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(g+a4)))
	if ad != 0 {
		goto t
	}
G:
	a5 = Fn850(m, h, g, t, s, 0)
	a = m.M
	q = s
	l = t
	r = a5
	goto c
f:
	Y = 0
	e = Y
	v = Y
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ+v+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+112)))
	aa = m.T0[a1].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if aa != 0 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if a2 != 0 {
		goto x
	}
	q = e
	l = c
	r = 0
	goto c
m:
	X = b + 32
	if f < 1 {
		s = aN
		t = X
		goto k
	}
	c = X
	goto f
n:
	Fn4734(m, 16782654, 16796668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	V = i + 114812
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	if 1073741823 < W {
		B = V
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))) = W + 1
	B = V
	goto g
J:
	s = f
	t = c
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(c+v))) = aa
	ab = e + 1
	if f != ab {
		e = ab
		v = v + 4
		goto H
	}
	goto J
A:
	ao = f
	goto B
D:
	at = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if au == at {
		av = at
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = bk
K:
	if av == 0 {
		goto e
	}
	E = 0
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if aw == E {
		ax = E
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bn
L:
	bo = Fn4118(m, ax, bl)
	a = m.M
	if bo == 0 {
		n = c
		o = E
		goto a
	}
	ay = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bp + 88
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if y == ay {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	aC = u + 1
	if ao+-1 != aC {
		D = D + 4
		u = aC
		goto C
	}
	n = c
	o = 0
	goto a
E:
	as = 17022557
	goto F
u:
	if z == 0 {
		k = p
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bu == 0 {
		k = p
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto l
	}
	Fn2144(m, p)
	a = m.M
l:
	H = 0
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	if g == H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	bv = Fn4133(m, h, aG, 16797469, d+48)
	a = m.M
	k = H
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	bt = Fn4108(m, h, aD, 16878656, d)
	a = m.M
	k = G
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	bw = Fn4133(m, h, aG, 16797426, d+32)
	a = m.M
	k = H
	goto b
r:
	aI = 17053428
	goto s
}
func Fn4123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ar, D, v, b, E, F, G, c, as, at, au, d, av, aw, H int32
	var p, I, J, K, L, N, O, P, Q, e, f, R, ax, S, T, U int32
	var V, ay, W, X, az, aA, Y, aB, i, Z, aa, q, j, ab, w, ac int32
	var k, ad, ae, af, x, ag, r, y, h, aC, ah, z, A, aD, s, aE int32
	var ai, aF, l, aj, ak, n, t, al, am, an, B, ao, aG, aH, ap, aq int32
	var aI, o, aJ, aK, aL, aM, aN, g, u, aO, aP, aQ, aR int32
	C = l0 + 44
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
	D = l0 + 88
	v = 34
o:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != 0 {
		c = E
		goto h
	}
	F = 20198636
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < G {
		c = F
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = G + 1
	c = F
h:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+84)))
	if at <= -1 {
		goto q
	}
	e = b
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
p:
	R = l0 + 44
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + -1
	return
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if r == y {
		g = y
		goto a
	}
	if h == 0 {
		g = y
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(aC+84)))
	if ah&67108864 == 0 {
		goto s
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn3721(m, A, 2)
	a = m.M
	if aD == z {
		goto t
	}
	s = A + 88
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	aF = *(*int32)(unsafe.Add(a, _consts[52]))
	l = Fn3052(m, 16924155)
	a = m.M
	if l == ai {
		goto f
	}
	Fn4107(m, A, aF, l)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	n = 0
	Fn4119(m, 16924106, n)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if t == n {
		g = n
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		g = n
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		g = n
		goto a
	}
	Fn2144(m, t)
	a = m.M
	u = 0
g:
	if u != 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = Fn12625(m, aO)
	a = m.M
	Fn4723(m, aP, 1, 16879097, 17009253, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	if v != 3 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[52]))
	W = 16878413
	X = Fn12685(m, W)
	a = m.M
	if -1 < X {
		goto v
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aA, 16900328)
	a = m.M
	i = az
w:
	if i == 0 {
		goto d
	}
	Fn4107(m, l0, ay, i)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	if q == ab {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	k = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if k == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if j == 0 {
		goto c
	}
	if k == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	ag = v + -1
	if ag != 0 {
		v = ag
		goto o
	}
	goto r
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if au&64 == 0 {
		e = b
		f = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if av&64 == 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn589(m, aw, d, b)
	a = m.M
	if H < 0 {
		goto i
	}
	if H != 0 {
		goto A
	}
z:
	p = Fn4102(m, b, c)
	a = m.M
	if p == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		e = b
		f = p
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		O = c
		P = b
		Q = p
		goto n
	}
	e = b
	f = p
	goto b
n:
	Fn2144(m, O)
	a = m.M
	e = P
	f = Q
	goto b
A:
	if d == b {
		e = b
		f = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(L <= 1073741823) {
		e = d
		f = c
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		e = d
		f = c
		goto b
	}
	O = b
	P = d
	Q = c
	goto n
v:
	Y = 0
	aB = Fn3050(m, W, X, 1, Y, Y)
	a = m.M
	i = aB
	goto w
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	goto c
x:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	if j == x {
		goto c
	}
	goto m
u:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = Fn12625(m, aQ)
	a = m.M
	Fn4723(m, aR, 1, 16879097, 17005921, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = g
	goto g
s:
	aq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if aI&64 != 0 {
		goto C
	}
	o = r
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
	if -1 < aK {
		goto e
	}
	if -1 < ah {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if aL&1073741824 == 0 {
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if aM&64 == 0 {
		goto e
	}
	aN = Fn2627(m, o, h)
	a = m.M
	u = aN
	goto g
t:
	an = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if an < 1 {
		g = z
		goto a
	}
	B = h + 16
	ao = an
E:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	aH = Fn4118(m, r, aG)
	a = m.M
	if aH != 0 {
		goto F
	}
	ap = ao + -1
	if ap == 0 {
		g = z
		goto a
	}
	B = B + 4
	ao = ap
	goto E
F:
	u = 1
	goto g
e:
	g = base.B2i32(o == h)
	goto a
C:
	o = aq
	goto D
}
func Fn4396(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, aJ, b, n, K, u, v, aK, aL, L, j, N, O, P, Q, C int32
	var R, aM, S, aN, o, D, aO, T, p, U, aP, aQ, V, aR, W, aS int32
	var d, X, E, Y, aT, aU, w, x, aV, aW, Z, e, aa, ab, ac, ad int32
	var ae, F, af, aX, ag, aY, r, ah, aZ, a0, y, f, a1, a2, ai, aj int32
	var ak, k, G, al, a3, H, a4, z, am, an, a5, c, a6, a7, s, ao int32
	var ap, aq, ar, as, a8, at, a9, ba, au, av, aw, ax, bb, I, J, bc int32
	var bd, ay, az, aA, g, h, i, aB, aC, q, l, A, aD, aE, aF, aG int32
	var aH, aI, B int32
	_ = a8
	t = 0
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	K = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	if v == K {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54]))) = aL + -1
	Fn2197(m, v)
	a = m.M
	j = v
q:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	C = j + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = C
	R = j + -4
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aM&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = t
	*(*int32)(unsafe.Add(a, uint32(j+8))) = t
	S = N + 3824
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = C
	o = j
r:
	if o == 0 {
		B = t
		goto c
	}
	D = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(aO+56)))
	if T == D {
		d = D
		goto h
	}
	p = T
s:
	U = int32(*(*int8)(unsafe.Add(a, uint32(p+38))))
	if 2 < U {
		goto t
	}
	if U == 1 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	V = aQ & -2
	aR = *(*int32)(unsafe.Add(a, uint32(V+120)))
	if uint32(V+aR<<1+128) <= uint32(aP) {
		goto i
	}
t:
	W = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if W != 0 {
		p = W
		goto s
	}
	d = D
h:
	if d == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
v:
	E = Fn504(m, d, 20277264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	if E != 0 {
		y = E
		f = d
		goto j
	}
	az = d
w:
	aA = 0
	g = aA
	h = az
	i = aA
a:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		q = g
		l = i
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		q = g
		l = i
		goto d
	}
	Fn2144(m, h)
	a = m.M
	q = g
	l = i
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto e
	}
	Fn2144(m, A)
	a = m.M
e:
	if l == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		B = q
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		B = q
		goto c
	}
	Fn2144(m, o)
	a = m.M
	B = q
c:
	m.G0 = b + 32
	return B
x:
	o = K
	goto r
p:
	L = Fn4220(m, 20187664)
	a = m.M
	if L == 0 {
		goto x
	}
	j = L
	goto q
k:
	ay = 0
	q = ay
	l = ay
	goto d
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&32 == 0 {
		goto y
	}
	ai = 20278948
	aj = Fn504(m, y, ai)
	a = m.M
	if aj != 0 {
		k = aj
		goto l
	}
	I = ai
	J = 0
m:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn4107(m, n, bd, I)
	a = m.M
	g = bc
	h = f
	i = J
	goto a
u:
	Y = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if Y == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if aT != 0 {
		goto k
	}
z:
	aU = 0
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	if x == aU {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56]))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57]))) = aW + -1
	Fn2197(m, x)
	a = m.M
	e = x
B:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	F = e + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = F
	af = e + -4
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aX&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = aa
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aa
	ag = ab + 3824
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = F
	r = e
C:
	if r == 0 {
		goto k
	}
	ah = 0
	aZ = Fn3782(m, n, r, b+24)
	a = m.M
	if ah <= aZ {
		goto D
	}
	g = ah
	h = r
	i = 0
	goto a
i:
	aS = *(*int32)(unsafe.Add(a, uint32(p+12)))
	d = aS
	goto h
A:
	Z = Fn4220(m, 20190240)
	a = m.M
	if Z != 0 {
		e = Z
		goto B
	}
	Fn1777(m, 20193444)
	a = m.M
	r = 0
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = a0
	f = r
	goto j
l:
	G = 16
	*(*int64)(unsafe.Add(a, uint32(b+G))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	al = 0
	a3 = m.G0
	H = a3 - G
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn868(m, a4, k, 16898115, b)
	a = m.M
	m.G0 = H + G
	if z == 0 {
		g = al
		h = f
		i = k
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	if an != 0 {
		goto n
	}
	Fn2144(m, z)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	c = *(*int32)(unsafe.Add(a, uint32(a5+3848)))
	if c != 0 {
		goto E
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[58]))
	s = Fn3052(m, 16844668)
	a = m.M
	if s == a6 {
		goto b
	}
	Fn4107(m, n, a7, s)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
b:
	ax = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if ax == 0 {
		I = l0
		J = k
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if bb != 0 {
		g = al
		h = f
		i = k
		goto a
	}
	I = l0
	J = k
	goto m
y:
	ak = Fn2167(m, y, 20278948)
	a = m.M
	if ak == 0 {
		az = f
		goto w
	}
	k = ak
	goto l
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
F:
	ar = b + 28
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if as == 20190240 {
		goto G
	}
	if as != 20193232 {
		goto H
	}
G:
	a8 = Fn1799(m, c, l0, ar)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw == 0 {
		goto b
	}
	g = aw
	h = f
	i = k
	goto a
H:
	at = Fn504(m, c, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = at
	if at != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[55]))
	ba = Fn4122(m, a9)
	a = m.M
	if ba == 0 {
		goto g
	}
	Fn4127(m)
	a = m.M
	goto g
}
func Fn4405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bY, g, ah, bZ, B, b0, c, T, U, ai, aj, ak, V, al, W, am int32
	var an, b1, ao, ap, aq, ar, h, as, at, X, u, C, b2, Y, b3, b4 int32
	var au, v, D, b5, av, aw, ax, ay, az, p, aA, aB, b6, aC, aD, aE int32
	var b7, aF, b8, E, b, l, F, b9, Z, ca, cb, aG, w, G, cc, aH int32
	var aI, aJ, aK, aL, q, aM, aN, cd, aO, aP, aQ, ce, aR, cf, H, d int32
	var aS, aa, aT, aU, cg, n, ch, aV, aW, r, ci, aX, aY, cj, aZ, ck int32
	var a0, a1, cl, a2, a3, a4, cm, x, a5, a6, a7, I, J, a8, cn, K int32
	var L, co, cp, a9, k, ba, bb, bc, bd, be, ab, bf, cq, bg, cr, N int32
	var ac, cs, O, bh, bi, bj, ct, e, bk, bl, s, P, cu, ad, cv, cw int32
	var bm, y, Q, cx, bn, bo, bp, bq, br, t, bs, bt, cy, bu, bv, bw int32
	var cz, bx, cA, R, f, cB, i, by, cC, z, bz, bA, bB, bC, bD, cD int32
	var bE, cE, cF, bF, bG, cG, S, bH, bI, j, bJ, bK, cH, bL, cI, bM int32
	var bN, bO, A, cJ, ae, cK, cL, cM, bP, bQ, cN, af, bR, ag, bS, bT int32
	var bU, bV, bW, bX, o int32
	_, _ = cl, cD
	bY = m.G0
	g = bY - 16
	m.G0 = g
	ah = l0 + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = *(*int32)(unsafe.Add(a, uint32(bZ+3892)))
	if B != 0 {
		goto y
	}
	o = 0
a:
	m.G0 = g + 16
	return o
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c = b0
z:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if U < c {
		V = U
		goto q
	}
	if c <= -1 {
		goto A
	}
	V = c
q:
	al = V - T
	if 1 <= al {
		goto B
	}
	h = -1
C:
	if -1 < h {
		goto D
	}
	as = -1
	if h != as {
		goto E
	}
	at = 0
F:
	o = at
	goto a
G:
	o = X
	goto a
D:
	X = -1
	u = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h < C {
		goto H
	}
	b2 = Fn3182(m, l1)
	a = m.M
	b = b2
b:
	if b == 0 {
		o = X
		goto a
	}
	l = h + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l != 0 {
		goto r
	}
	if c < F {
		goto r
	}
	b9 = Fn3182(m, l1)
	a = m.M
	d = b9
c:
	if d != 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		o = X
		goto a
	}
	aa = -1
	aT = aS + aa
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		o = aa
		goto a
	}
	Fn2144(m, b)
	a = m.M
	o = aa
	goto a
A:
	ai = U + c
	aj = 0
	if aj < ai {
		goto J
	}
	ak = aj
K:
	V = ak
	goto q
J:
	ak = ai
	goto K
B:
	W = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	am = int32(uint32(W)>>2) & 7
	if W&32 == 0 {
		goto L
	}
	if W&64 != 0 {
		goto M
	}
	an = 28
N:
	ao = l1 + an
O:
	ap = -1
	aq = Fn3112(m, ao+am*T, am, al, 46, -1)
	a = m.M
	if aq == ap {
		goto P
	}
	ar = aq + T
Q:
	h = ar
	goto C
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ao = b1
	goto O
M:
	an = 20
	goto N
P:
	ar = ap
	goto Q
E:
	at = as
	goto F
H:
	if h < C {
		goto R
	}
	Y = C
S:
	if !(-1 < Y) {
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[59]))
		Fn4116(m, b4, 16929449)
		a = m.M
		b = b3
		goto b
	}
	au = 20275416
	if h < u {
		E = au
		goto e
	}
	if C <= u {
		E = au
		goto e
	}
	v = Y - u
	D = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if D&64 == 0 {
		goto T
	}
	if D&32 == 0 {
		goto U
	}
	av = l1 + 20
V:
	aw = av + u
	if v != 1 {
		goto W
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	ay = ax & 255
	if ax < 0 {
		goto X
	}
	az = ay*24 + 20302276
Y:
	b = az
	goto b
R:
	Y = h
	goto S
e:
	b = E
	goto b
T:
	aD = l1 + 28
	aE = int32(uint32(D)>>2) & 7
	if D&32 != 0 {
		aF = aD
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = b7
Z:
	b8 = Fn3056(m, aE, aF+aE*u, v)
	a = m.M
	E = b8
	goto e
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = b5
	goto V
W:
	p = Fn3042(m, v, 127)
	a = m.M
	if p != 0 {
		goto aa
	}
	b = 0
	goto b
X:
	az = ay<<5 + 20301252
	goto Y
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aA&32 == 0 {
		goto ab
	}
	if aA&64 != 0 {
		goto ac
	}
	aB = 28
ad:
	aC = p + aB
ae:
	if v == 0 {
		E = p
		goto e
	}
	base.MemoryCopy(m, aC, aw, v)
	b = p
	goto b
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aC = b6
	goto ae
ac:
	aB = 20
	goto ad
I:
	aU = g + 8
	cg = m.G0
	n = cg - 16
	m.G0 = n
	ch = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ch != 20225472 {
		goto af
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aV != -1 {
		a4 = aV
		goto s
	}
af:
	aW = Fn2165(m, b)
	a = m.M
	if aW != -1 {
		a4 = aW
		goto s
	}
	r = Fn4125(m)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aX = *(*int32)(unsafe.Add(a, _consts[10]))
	if ci == aX {
		goto ag
	}
	Fn4105(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	a8 = -1
ah:
	m.G0 = n + 16
	if a8 != 0 {
		goto i
	}
	cn = 0
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56])))
	if L == cn {
		goto ai
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56]))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57]))) = cp + -1
	Fn2197(m, L)
	a = m.M
	k = L
aj:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[13]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+3836)))
	bd = bc + 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ab = k + -8
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = k + -4
	cq = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = be | cq&3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = ba
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+8))) = ba
	bg = bb + 3824
	cr = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd))) = ab
	N = k
ak:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	ac = 0
	if N == ac {
		e = ac
		goto j
	}
	cs = Fn1897(m, B, b, N)
	a = m.M
	if -1 < cs {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if O == 0 {
		e = ac
		goto j
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		e = bh
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto i
	}
	Fn2144(m, O)
	a = m.M
i:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = ct
j:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		goto t
	}
	Fn2144(m, b)
	a = m.M
t:
	s = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c < P {
		goto al
	}
	cu = Fn3182(m, l1)
	a = m.M
	f = cu
d:
	if f == 0 {
		j = s
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = *(*int32)(unsafe.Add(a, uint32(cB+3848)))
	if i != 0 {
		goto am
	}
	by = 0
	cC = *(*int32)(unsafe.Add(a, _consts[58]))
	z = Fn3052(m, 16844668)
	a = m.M
	if z == by {
		goto l
	}
	Fn4107(m, l0, cC, z)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto l
	}
	Fn2144(m, z)
	a = m.M
l:
	S = by
an:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		j = S
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		j = S
		goto k
	}
	Fn2144(m, f)
	a = m.M
	j = S
k:
	bJ = 1
	if e == 0 {
		ag = bJ
		goto u
	}
	bK = 0
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*int32)(unsafe.Add(a, uint32(cH+88)))
	if bL == bK {
		bM = bK
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bM = cI
ao:
	if bM != 0 {
		ag = bJ
		goto u
	}
	bN = 20198636
	if j != bN {
		goto ap
	}
	bO = l2
aq:
	if j != 0 {
		goto ar
	}
	A = l2
as:
	if l2 != 20198636 {
		goto at
	}
	cJ = Fn1839(m, e, d, A, 0, 1)
	a = m.M
	bR = cJ
au:
	ag = int32(uint32(bR) >> 31)
u:
	if j == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
m:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto v
	}
	Fn2144(m, d)
	a = m.M
v:
	if e == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	if ag == 0 {
		c = h
		goto z
	}
	goto G
r:
	if l < 0 {
		goto av
	}
	if c < F {
		goto aw
	}
	Z = F
ax:
	if -1 < Z {
		goto ay
	}
av:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn4116(m, cb, 16929449)
	a = m.M
	d = ca
	goto c
ay:
	aG = 20275416
	if c < l {
		H = aG
		goto f
	}
	if F <= l {
		H = aG
		goto f
	}
	w = Z - l
	G = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if G&64 == 0 {
		goto az
	}
	if G&32 == 0 {
		goto aA
	}
	aH = l1 + 20
aB:
	aI = aH + l
	if w != 1 {
		goto aC
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	aK = aJ & 255
	if aJ < 0 {
		goto aD
	}
	aL = aK*24 + 20302276
aE:
	d = aL
	goto c
aw:
	Z = c
	goto ax
f:
	d = H
	goto c
az:
	aP = l1 + 28
	aQ = int32(uint32(G)>>2) & 7
	if G&32 != 0 {
		aR = aP
		goto aF
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = ce
aF:
	cf = Fn3056(m, aQ, aR+aQ*l, w)
	a = m.M
	H = cf
	goto f
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aH = cc
	goto aB
aC:
	q = Fn3042(m, w, 127)
	a = m.M
	if q != 0 {
		goto aG
	}
	d = 0
	goto c
aD:
	aL = aK<<5 + 20301252
	goto aE
aG:
	aM = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if aM&32 == 0 {
		goto aH
	}
	if aM&64 != 0 {
		goto aI
	}
	aN = 28
aJ:
	aO = q + aN
aK:
	if w == 0 {
		H = q
		goto f
	}
	base.MemoryCopy(m, aO, aI, w)
	d = q
	goto c
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(q+28)))
	aO = cd
	goto aK
aI:
	aN = 20
	goto aJ
s:
	cm = Fn1781(m, B, b, a4, n+12)
	a = m.M
	if cm != -3 {
		goto aL
	}
	I = -1
	J = 0
o:
	*(*int32)(unsafe.Add(a, uint32(aU))) = J
	a8 = I
	goto ah
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aY != 20193232 {
		goto aM
	}
	a0 = 17036955
	a1 = aX
aN:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	cl = Fn4103(m, a1, a0, n)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
	goto h
aM:
	cj = Fn2627(m, aY, 20193232)
	a = m.M
	if cj != 0 {
		goto aO
	}
	aZ = 17036996
aP:
	ck = *(*int32)(unsafe.Add(a, _consts[10]))
	a0 = aZ
	a1 = ck
	goto aN
aO:
	aZ = 17036955
	goto aP
aL:
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if x == 0 {
		a5 = 0
		I = a5
		J = a5
		goto o
	}
	a6 = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		I = a6
		J = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a7 + 1
	I = a6
	J = x
	goto o
ai:
	a9 = Fn4220(m, 20190240)
	a = m.M
	if a9 != 0 {
		k = a9
		goto aj
	}
	Fn1777(m, 20193444)
	a = m.M
	N = 0
	goto ak
al:
	if c < P {
		goto aQ
	}
	ad = P
aR:
	if !(-1 < ad) {
		cv = 0
		cw = *(*int32)(unsafe.Add(a, _consts[59]))
		Fn4116(m, cw, 16929449)
		a = m.M
		f = cv
		goto d
	}
	bm = 20275416
	if c < s {
		R = bm
		goto g
	}
	if P <= s {
		R = bm
		goto g
	}
	y = ad - s
	Q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if Q&64 == 0 {
		goto aS
	}
	if Q&32 == 0 {
		goto aT
	}
	bn = l1 + 20
aU:
	bo = bn + s
	if y != 1 {
		goto aV
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	bq = bp & 255
	if bp < 0 {
		goto aW
	}
	br = bq*24 + 20302276
aX:
	f = br
	goto d
aQ:
	ad = c
	goto aR
g:
	f = R
	goto d
aS:
	bv = l1 + 28
	bw = int32(uint32(Q)>>2) & 7
	if Q&32 != 0 {
		bx = bv
		goto aY
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = cz
aY:
	cA = Fn3056(m, bw, bx+bw*s, y)
	a = m.M
	R = cA
	goto g
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bn = cx
	goto aU
aV:
	t = Fn3042(m, y, 127)
	a = m.M
	if t != 0 {
		goto aZ
	}
	f = 0
	goto d
aW:
	br = bq<<5 + 20301252
	goto aX
aZ:
	bs = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bs&32 == 0 {
		goto a0
	}
	if bs&64 != 0 {
		goto a1
	}
	bt = 28
a2:
	bu = t + bt
a3:
	if y == 0 {
		R = t
		goto g
	}
	base.MemoryCopy(m, bu, bo, y)
	f = t
	goto d
a0:
	cy = *(*int32)(unsafe.Add(a, uint32(t+28)))
	bu = cy
	goto a3
a1:
	bt = 20
	goto a2
am:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
a4:
	bC = g + 12
	bD = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bD == 20190240 {
		goto a5
	}
	if bD != 20193232 {
		goto a6
	}
a5:
	cD = Fn1799(m, i, f, bC)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto w
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = cG
	goto an
a6:
	bE = Fn504(m, i, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE
	if bE != 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, _consts[55]))
	cF = Fn4122(m, cE)
	a = m.M
	if cF == 0 {
		goto p
	}
	Fn4127(m)
	a = m.M
	goto p
ap:
	bO = bN
	goto aq
ar:
	A = bO
	goto as
at:
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if cK&32 != 0 {
		goto a7
	}
	if ae == 20193232 {
		goto a8
	}
	cL = Fn2627(m, ae, 20193232)
	a = m.M
	if cL == 0 {
		goto a9
	}
a8:
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cM, 16792923)
	a = m.M
	af = -1
x:
	bR = af
	goto au
a7:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
ba:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
bb:
	cN = Fn1792(m, e, d, A)
	a = m.M
	af = cN
	goto x
a9:
	Fn4147(m, 16960634, 2799)
	a = m.M
	af = -1
	goto x
}
func Fn4435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, J, h, i, aM, aN, K, g, L, N, O, P, n, Q, aO, R int32
	var aP, b, aQ, S, T, U, aR, j, aS, V, W, o, p, X, aT, aU int32
	var Y, aV, d, aW, aX, Z, aY, aa, q, aZ, a0, r, ab, ac, ad, a1 int32
	var s, ae, t, a2, a3, af, a4, u, v, ag, a5, a6, ah, a7, e, a8 int32
	var a9, ai, ba, aj, w, bb, bc, x, ak, al, am, bd, y, an, z, A int32
	var ao, be, bf, ap, bg, f, bh, bi, aq, bj, ar, B, bk, bl, C, as int32
	var at, au, av, D, bm, bn, E, aw, F, G, ax, bo, bp, ay, bq, c int32
	var az, aA, aB, aC, aD, br, bs, aE, bt, aF, H, bu, bv, I, aG, aH int32
	var aI, aJ, aK, aL, k int32
	l = 0
	J = 0
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	if i == J {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = aN + -1
	Fn2197(m, i)
	a = m.M
	g = i
u:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = g + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	Q = g + -4
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aO&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = l
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l
	R = L + 3824
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	b = g
v:
	if b == 0 {
		k = l
		goto b
	}
	aQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3860)))
	if aQ < T {
		j = 1
		goto f
	}
	U = 0
	if T < U {
		j = U
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[60])))
	j = base.B2i32(aR != 0)
f:
	aS = 0
	V = *(*int32)(unsafe.Add(a, _consts[61]))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == aS {
		goto w
	}
	o = W
	p = V + 16
x:
	X = Fn12685(m, o)
	a = m.M
	if -1 < X {
		goto y
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aU, 16900328)
	a = m.M
	d = aT
z:
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+84)))
	if aX&33554432 == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
A:
	aY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aa = b + 8
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aY <= q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = q + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aZ+q<<2))) = d
	r = 0
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if r != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if ad != 0 {
		o = ad
		p = p + 16
		goto x
	}
w:
	a1 = 0
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == a1 {
		goto j
	}
	if j != 0 {
		goto C
	}
	t = s + 16
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a2 != 0 {
		t = t + 16
		goto D
	}
	a3 = 0
	af = *(*int32)(unsafe.Add(a, _consts[63]))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a4 == a3 {
		goto c
	}
	av = af
E:
	D = av + 16
F:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if bm != 0 {
		D = D + 16
		goto F
	}
c:
	bn = 0
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	if E == bn {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if aw == 0 {
		goto d
	}
	F = aw
	G = E + 16
G:
	ax = Fn12685(m, F)
	a = m.M
	if -1 < ax {
		goto H
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bp, 16900328)
	a = m.M
	c = bo
I:
	if c == 0 {
		goto a
	}
	az = Fn577(m, b, c)
	a = m.M
	if -1 < az {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		k = aJ
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		k = aJ
		goto b
	}
	Fn2144(m, b)
	a = m.M
	return 0
b:
	return k
K:
	b = J
	goto v
t:
	K = Fn4220(m, 20187664)
	a = m.M
	if K == 0 {
		goto K
	}
	g = K
	goto u
y:
	Y = 0
	aV = Fn3050(m, o, X, 1, Y, Y)
	a = m.M
	d = aV
	goto z
g:
	Fn4147(m, 16960581, 569)
	a = m.M
	r = -1
	goto h
B:
	a0 = Fn1566(m, b, d)
	a = m.M
	r = a0
	goto h
j:
	bd = 0
	y = *(*int32)(unsafe.Add(a, _consts[63]))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if an == bd {
		goto c
	}
	if j == 0 {
		av = y
		goto E
	}
	z = an
	A = y + 16
L:
	ao = Fn12685(m, z)
	a = m.M
	if -1 < ao {
		goto M
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bf, 16900328)
	a = m.M
	f = be
N:
	if f == 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+84)))
	if bi&33554432 == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
O:
	bj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ar = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bj <= B {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = B + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bk+B<<2))) = f
	C = 0
l:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	if C != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au != 0 {
		z = au
		A = A + 16
		goto L
	}
	goto c
C:
	u = ae
	v = s + 16
Q:
	ag = Fn12685(m, u)
	a = m.M
	if -1 < ag {
		goto R
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, a6, 16900328)
	a = m.M
	e = a5
S:
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+84)))
	if a9&33554432 == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
T:
	ba = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aj = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ba <= w {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = w + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bb+w<<2))) = e
	x = 0
o:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	if x != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am != 0 {
		u = am
		v = v + 16
		goto Q
	}
	goto j
R:
	ah = 0
	a7 = Fn3050(m, u, ag, 1, ah, ah)
	a = m.M
	e = a7
	goto S
n:
	Fn4147(m, 16960581, 569)
	a = m.M
	x = -1
	goto o
U:
	bc = Fn1566(m, b, e)
	a = m.M
	x = bc
	goto o
M:
	ap = 0
	bg = Fn3050(m, z, ao, 1, ap, ap)
	a = m.M
	f = bg
	goto N
k:
	Fn4147(m, 16960581, 569)
	a = m.M
	C = -1
	goto l
P:
	bl = Fn1566(m, b, f)
	a = m.M
	C = bl
	goto l
d:
	k = b
	goto b
H:
	ay = 0
	bq = Fn3050(m, F, ax, 1, ay, ay)
	a = m.M
	c = bq
	goto I
J:
	if az == 0 {
		goto V
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if aI != 0 {
		F = aI
		G = G + 16
		goto G
	}
	goto d
V:
	if c == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+84)))
	if bs&33554432 == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
W:
	bt = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aF = b + 8
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bt <= H {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = H + 1
	bu = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bu+H<<2))) = c
	I = 0
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if I != 0 {
		goto a
	}
	goto e
q:
	Fn4147(m, 16960581, 569)
	a = m.M
	I = -1
	goto r
X:
	bv = Fn1566(m, b, c)
	a = m.M
	I = bv
	goto r
}
func Fn4685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, f, X, Y, Z, aF, aG, aa, aH, ab, aI, aJ, ac, aK, aL, aM int32
	var ad, ae, af, ag, ah, u, g, aN, aO, v, ai, b, aj, w, x, y int32
	var h, aP, i, z, A, B, ak, C, j, al, am, k, an, l, ao, n int32
	var D, aQ, aR, E, ap, F, G, aS, aq, aT, ar, c, H, aU, I, aV int32
	var J, as, d, at, K, L, N, o, aW, p, O, P, Q, au, R, q int32
	var av, aw, r, ax, s, ay, t, S, aX, aY, T, az, U, V, aZ, aA int32
	var a0, aB, e, W, a1 int32
	var aC, aD int64
	aE = m.G0
	f = aE - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if X == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = X
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if Y == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = Y
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if Z == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = Z
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aF == 0 {
		goto q
	}
	aG = 0
	aa = 1
	*(*int32)(unsafe.Add(a, _consts[65])) = aa
	*(*int32)(unsafe.Add(a, _consts[66])) = aa
	*(*int32)(unsafe.Add(a, _consts[67])) = 17503544
	*(*int32)(unsafe.Add(a, _consts[68])) = aG
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = aH
	ab = l1 + 8
a:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = Fn5192(m, aI, aJ, f+12)
	a = m.M
	switch ac + -69 {
	case 0:
		goto r
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 31, 32, 33, 34, 35, 36, 37, 38, 39:
		goto a
	case 4:
		goto s
	case 19:
		goto t
	case 30, 40:
		goto u
	default:
	}
	if ac != -1 {
		goto a
	}
u:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
q:
	ad = l1 + 16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if -1 < ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
h:
	af = l1 + 20
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if -1 < ag {
		u = ag
		goto w
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = ah
	u = ah
w:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if -1 < aN {
		goto x
	}
	if g < 1 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	v = aO
	ai = g
y:
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	aj = b + -4
z:
	w = aj + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto A
	}
	if x != 61 {
		aj = w
		goto z
	}
A:
	if x != 0 {
		goto B
	}
	y = 0
C:
	if y == 0 {
		goto D
	}
	i = (y - b) >> 2
E:
	z = 0
	if i == z {
		k = z
		goto d
	}
	A = b
	B = 17300772
	ak = i
F:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if j == 0 {
		goto j
	}
	if j != C {
		goto j
	}
	al = 4
	am = ak + -1
	if am != 0 {
		A = A + al
		B = B + al
		ak = am
		goto F
	}
	k = z
d:
	if k != 0 {
		goto G
	}
	if i&1073741823 == 3 {
		goto H
	}
G:
	an = ai + -1
	if an != 0 {
		v = v + 4
		ai = an
		goto y
	}
i:
	if u == 0 {
		goto e
	}
	l = 16991357
	Fn12408(m)
	a = m.M
	ao = Fn12678(m, l, 61)
	a = m.M
	if ao != l {
		goto I
	}
	H = 0
J:
	if H == 0 {
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aU == 0 {
		goto e
	}
	I = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = I
x:
	if g < 1 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	J = aV
	as = g
K:
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	at = d + -4
L:
	K = at + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto M
	}
	if L != 61 {
		at = K
		goto L
	}
M:
	if L != 0 {
		goto N
	}
	N = 0
O:
	if N == 0 {
		goto P
	}
	p = (N - d) >> 2
Q:
	O = 0
	if p == O {
		r = O
		goto f
	}
	P = d
	Q = 17300788
	au = p
R:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	if q == 0 {
		goto m
	}
	if q != R {
		goto m
	}
	av = 4
	aw = au + -1
	if aw != 0 {
		P = P + av
		Q = Q + av
		au = aw
		goto R
	}
	r = O
f:
	if r != 0 {
		goto S
	}
	if p&1073741823 == 21 {
		goto T
	}
S:
	ax = as + -1
	if ax != 0 {
		J = J + 4
		as = ax
		goto K
	}
l:
	if u == 0 {
		goto g
	}
	s = 16988714
	Fn12408(m)
	a = m.M
	ay = Fn12678(m, s, 61)
	a = m.M
	if ay != s {
		goto U
	}
	W = 0
V:
	if W == 0 {
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if a1 == 0 {
		goto g
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = 1
g:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
X:
	m.G0 = f + 16
	return
t:
	aK = *(*int32)(unsafe.Add(a, _consts[68]))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn4463(m, l0, ab, aL, aK)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto a
	}
	goto X
s:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = 0
	goto a
v:
	if ae == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = 0
	goto h
H:
	if b == 0 {
		goto i
	}
	I = 1
	goto k
D:
	h = 0
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(b+h)))
	if aP != 0 {
		h = h + 4
		goto Y
	}
	i = (h + 0) >> 2
	goto E
B:
	y = w
	goto C
j:
	if j < C {
		k = -1
		goto d
	}
	k = base.B2i32(C < j)
	goto d
e:
	I = 0
	goto k
I:
	n = 0
	D = ao - l
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[69]))))
	if aQ != 0 {
		c = n
		goto b
	}
	aR = 0
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	if E == aR {
		c = n
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if ap == 0 {
		c = n
		goto b
	}
	F = ap
	G = E + 4
Z:
	aS = Fn12687(m, l, F, D)
	a = m.M
	if aS != 0 {
		goto aa
	}
	aq = F + D
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if aT == 61 {
		goto ab
	}
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if ar != 0 {
		F = ar
		G = G + 4
		goto Z
	}
	c = n
b:
	H = c
	goto J
ab:
	c = aq + 1
	goto b
T:
	if d != 0 {
		goto W
	}
	goto l
P:
	o = 0
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(d+o)))
	if aW != 0 {
		o = o + 4
		goto ac
	}
	p = (o + 0) >> 2
	goto Q
N:
	N = K
	goto O
m:
	if q < R {
		r = -1
		goto f
	}
	r = base.B2i32(R < q)
	goto f
U:
	t = 0
	S = ay - s
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[71]))))
	if aX != 0 {
		e = t
		goto c
	}
	aY = 0
	T = *(*int32)(unsafe.Add(a, _consts[70]))
	if T == aY {
		e = t
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if az == 0 {
		e = t
		goto c
	}
	U = az
	V = T + 4
ad:
	aZ = Fn12687(m, s, U, S)
	a = m.M
	if aZ != 0 {
		goto ae
	}
	aA = U + S
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if a0 == 61 {
		goto af
	}
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if aB != 0 {
		U = aB
		V = V + 4
		goto ad
	}
	e = t
c:
	W = e
	goto V
af:
	e = aA + 1
	goto c
}
func Fn4732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, an, ao, f, ap, aq, ar, as, at, au, C, av, D, k, w int32
	var c, aw, E, ax, ay, az, F, aA, h, aB, aC, aD, G, aE, H, aF int32
	var x, aG, i, y, aH, z, I, A, g, l, n, o, p, q, r, J int32
	var aI, K, aJ, d, L, N, O, aK, P, aL, aM, Q, aN, s, B, t int32
	var R, S, aO, T, aP, aQ, U, aR, V, e, aS, aT, W, X, Y, aU int32
	var aV, Z, u, aa, ab, ac, ad, aW, ae, aX, aY, aZ, a0, j, v, af int32
	var ag, a1, ah int32
	var a2, ai, a3, a4, a5, a6, aj, a7, a8, a9, ba, bb, bc, bd, ak, be int64
	var bf, bg, al int64
	_ = az
	am = m.G0
	b = am - 64
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l1+792)))
	if an != 0 {
		goto k
	}
	ao = m.G0
	f = ao - 48
	m.G0 = f
	ap = Fn12488(m)
	a = m.M
	aq = Fn12479(m, ap, f)
	a = m.M
	if aq != 0 {
		goto h
	}
	ar = Fn12473(m, f, f+40)
	a = m.M
	as = Fn12474(m, f, f+36, f+44)
	a = m.M
	at = Fn12472(m, f)
	a = m.M
	if ar|as|at != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+44))
	C = *(*int32)(unsafe.Add(a, uint32(f)+36))
	av = *(*int32)(unsafe.Add(a, uint32(f)+40))
	k = av + C
	w = au + C
l:
	*(*int32)(unsafe.Add(a, uint32(l1+792))) = k + 8192
	*(*int32)(unsafe.Add(a, uint32(l1+784))) = w
	*(*int32)(unsafe.Add(a, uint32(l1+800))) = w
	*(*int32)(unsafe.Add(a, uint32(l1+796))) = k
	*(*int32)(unsafe.Add(a, uint32(l1+788))) = k + 16384
	m.G0 = f + 48
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn3204(m, b+32, c)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != 0 {
		goto m
	}
	ax = Fn4809(m)
	a = m.M
	if c != ax {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if ay != 0 {
		goto i
	}
	az = 0
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(F)
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(F)
i:
	aA = *(*int32)(unsafe.Add(a, _consts[74]))
	if c == aA {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[75])) = 20252448
		*(*int32)(unsafe.Add(a, _consts[76])) = 20252432
		aB = Fn3042(m, h, h)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[77])) = aB
		aC = Fn740(m, h, h)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[78])) = aC
		aD = Fn2567(m, h)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[79])) = aD
	}
	G = b + 32
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(G))) = ai
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if H == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a4
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF
b:
	m.G0 = b + 64
	return
h:
	D = (f + 4127) & -4096
	k = D + -4000000
	w = D
	goto l
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	goto b
n:
	x = b + 32
	aG = 0
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	if y == aG {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = aH
	g = y
p:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 625
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = g
	l = Fn5205(m, g, g)
	a = m.M
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = l
	n = Fn5205(m, l, l)
	a = m.M
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = n
	o = Fn5205(m, n, n)
	a = m.M
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = o
	p = Fn5205(m, o, o)
	a = m.M
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = p
	q = Fn5205(m, p, p)
	a = m.M
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = q
	r = Fn5205(m, q, q)
	a = m.M
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = r
	J = Fn5205(m, r, r)
	a = m.M
	if J == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = J
	Fn4455(m, x)
	a = m.M
j:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
	goto b
a:
	Fn4457(m, x)
	a = m.M
	goto j
r:
	Fn4457(m, x)
	a = m.M
	goto j
o:
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	if 288 < uint32((z-i+-6224)>>3+4) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89]))) = z + 32
	A = z
t:
	*(*int64)(unsafe.Add(a, uint32(A+4))) = 8589934593
	g = A
	goto p
s:
	I = Fn2362(m, 32)
	a = m.M
	if I == 0 {
		goto r
	}
	A = I
	goto t
q:
	d = b + 32
	L = Fn2359(m, 1, 848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+3804))) = L
	if L != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16795694
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a8
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL
	goto b
u:
	N = Fn1558(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+3816))) = N
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16952822
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16795694
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto d
	}
	O = Fn1558(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+3820))) = O
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16952822
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16795694
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto d
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	goto d
v:
	Fn4744(m, b+32, c)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q != 0 {
		j = Q
		goto c
	}
	aN = Fn3414(m, c)
	a = m.M
	if -1 < aN {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16839510
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795502
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bg
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1
	goto b
w:
	s = b + 32
	B = 0
	t = Fn1558(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = t
	if t != 0 {
		goto x
	}
	R = 16952822
y:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	if t != 0 {
		goto z
	}
	S = 16795582
A:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(s))) = base.B2i32(t == 0)
	ba = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if T == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
	goto b
x:
	R = B
	goto y
z:
	S = 0
	goto A
B:
	Fn5028(m, b+32, l1, b+12)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 0 {
		j = U
		goto c
	}
	Fn4745(m, b+32, l1)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 0 {
		j = V
		goto c
	}
	e = b + 32
	aS = Fn4809(m)
	a = m.M
	if c != aS {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+3720)))
	W = aT + 952
	if W == 0 {
		goto D
	}
	Fn4079(m, W)
	a = m.M
C:
	X = c + 5524
	if X != 0 {
		goto E
	}
	Y = 0
	Fn4848(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16914032
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16795683
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
f:
	be = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ae != 0 {
		j = ae
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	Fn4410(m, b+32, l1, aX, aY)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = a0
	goto c
D:
	ad = 0
	Fn4848(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16914143
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16795683
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto f
E:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = 0
	Fn4079(m, X)
	a = m.M
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = Fn4149(m, 16863733, aV, aU)
	a = m.M
	if Z != 0 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
g:
	ac = 0
	Fn4848(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16914084
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16795683
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto f
F:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = Z
	goto f
}
func Fn4763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, h, k, ad, B, t, u, C, ae, c, l, D, E, af, F, G int32
	var H, n, ag, I, J, i, f, ah, K, ai, d, e, b, v, L, aj int32
	var o, w, ak, al, am, N, an, ao, ap, aq, O, ar, as, p, at, P int32
	var Q, j, g, au, R, x, S, av, aw, T, y, U, V, W, q, X int32
	var ax, Y, z, ay, az, Z, aA, aa, aB, ab, aC, aD, aE, r, s, aF int32
	var aG, aH, aI, aJ, aK, aL, A, aM, aN int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ae, ag, ah, aj, at, au, aD, aF, aH, aI, aJ, aK, aL
	ac = m.G0
	h = ac - 16
	m.G0 = h
	k = l0 + 816
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad == k {
		goto b
	}
	B = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(B)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[94]))))
	if u != 0 {
		goto g
	}
	C = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[94]))) = uint8(C)
	if u != 0 {
		ae = Fn4595(m, t+5680, -1, 1)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	l = l0 + 816
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D == k {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(af+4))) = E
	F = l0 + 820
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = G
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 5672
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = l
i:
	H = c + 5680
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	ag = base.B2i32(n == 1)
	if n == 1 {
		goto j
	}
	I = n
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = uint8(I)
	if n == 1 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	if J&1 == 0 {
		goto d
	}
	i = J
l:
	if i&2 == 0 {
		goto m
	}
	Fn4674(m, H, 1904, H)
	a = m.M
b:
	if l2 != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == ai {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+3720)))
	b = e + 920
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if v != 0 {
		goto q
	}
	L = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	if v == 0 {
		goto s
	}
	aj = Fn4595(m, b, -1, 0)
	a = m.M
s:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = o
u:
	if o == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	switch ak + -2 {
	case 0, 2:
		goto a
	default:
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))))
	if al != 1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	N = am + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))) = N
	if N != 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[98]))))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[98]))) = uint8(ao)
	if uint32(an) < 2 {
		goto c
	}
	Fn4675(m, d+5620)
	a = m.M
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))))
	if ap != 1 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	O = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = O
	if O != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))) = uint8(as)
	if uint32(ar) < 2 {
		goto a
	}
	Fn4675(m, e+5804)
	a = m.M
a:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	at = base.B2i32(p == 1)
	if p == 1 {
		goto w
	}
	P = p
x:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	if p == 1 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q&1 == 0 {
		goto f
	}
	j = Q
y:
	if j&2 == 0 {
		goto z
	}
	Fn4674(m, b, 1904, b)
	a = m.M
e:
	x = l0 + 16
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S&8 == 0 {
		y = S
		goto A
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = av
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	T = aw & -9
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	y = T
A:
	if y&2 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = y | 4
B:
	U = l0 + 160
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	if V == W {
		goto C
	}
	q = V
D:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn2357(m, q, ax)
	a = m.M
	if X != 0 {
		q = X
		goto D
	}
C:
	Y = l0 + 172
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if z == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z+4)))
	Fn2357(m, z, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
E:
	if l1 != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4267(m, az, l0, 1)
		a = m.M
	}
	Z = l0 + 16
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA | 128
n:
	m.G0 = h + 16
	return
g:
	C = u
	goto h
j:
	I = 0
	goto k
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto d
m:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	ah = base.B2i32(f == i&255)
	if f == i&255 {
		goto G
	}
	K = f
H:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = uint8(K)
	if f == i&255 {
		goto b
	}
	if f&1 != 0 {
		i = f
		goto l
	}
	goto F
G:
	K = 0
	goto H
p:
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = Fn12625(m, aM)
	a = m.M
	Fn4723(m, aN, 1, 16877951, 16866261, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	aa = 16877951
	aB = m.G0
	ab = aB - 16
	m.G0 = ab
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aC != 0 {
		goto I
	}
	aD = 0
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(aE)
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn12625(m, r)
	a = m.M
	aF = Fn5242(m, s, 17052848, 20)
	a = m.M
	aG = Fn12685(m, aa)
	a = m.M
	aH = Fn5242(m, s, aa, aG)
	a = m.M
	aI = Fn5242(m, s, 17053073, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = h
	aJ = Fn12717(m, r, 16791537, h)
	a = m.M
	aK = Fn12637(m, 10, r)
	a = m.M
	aL = Fn12620(m, r)
	a = m.M
	A = 0
	Fn4723(m, s, A, A, A, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = v
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(d+3696))) = o
	goto u
w:
	P = 0
	goto x
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto f
z:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	au = base.B2i32(g == j&255)
	if g == j&255 {
		goto K
	}
	R = g
L:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if g == j&255 {
		goto e
	}
	if g&1 != 0 {
		j = g
		goto y
	}
	goto J
K:
	R = 0
	goto L
I:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, k, b, l, c, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var e, d, f int64
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if h != g {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(l0))) = e
		return
	}
	i = 0
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if k == i {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if b != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, _consts[111])) = d
	*(*int64)(unsafe.Add(a, _consts[119])) = d
	*(*int64)(unsafe.Add(a, _consts[127])) = d
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	return
c:
	c = 16
	n = int32(uint32(b*459708641+-449664168) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(n)
	o = int32(uint32(b*984011701+-728255879) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(o)
	p = int32(uint32(b*1014558745+2090033518) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(p)
	q = int32(uint32(b*748126541+-772776505) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(q)
	r = int32(uint32(b*-605770863+-1185402796) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(r)
	s = int32(uint32(b*-2027505627+-1951066587) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(s)
	t = int32(uint32(b*-939968183+-424843894) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(t)
	u = int32(uint32(b*-389939651+586225427) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(u)
	v = int32(uint32(b*1136269121+1043415696) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(v)
	w = int32(uint32(b*1454385557+1345953809) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(w)
	x = int32(uint32(b*1084380025+-2129044250) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(x)
	y = int32(uint32(b*1450893357+-2072587105) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(y)
	z = int32(uint32(b*-2144597007+-305857012) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(z)
	A = int32(uint32(b*2137790469+-1763861443) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(A)
	B = int32(uint32(b*1744563881+2006221698) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(B)
	C = int32(uint32(b*-1065380067+-1462599061) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(C)
	D = int32(uint32(b*-191841887+2115878600) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(D)
	E = int32(uint32(b*203977589+548247209) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(E)
	F = int32(uint32(b*257342169+773150046) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(F)
	G = int32(uint32(b*675975949+-1567142793) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(G)
	H = int32(uint32(b*-570470319+159719620) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(H)
	I = int32(uint32(b*1170746341+-755606699) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(I)
	J = int32(uint32(b*-1443076087+505908858) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(J)
	K = int32(uint32(b*214013+2531011) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(K)
	goto a
b:
	l = Fn4901(m, 20537544, 24, 0)
	a = m.M
	if -1 < l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16888324
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795618
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, N, d, r, O, aq, P, ar, u, v, e, f, k, l, Q, n int32
	var o, as, at, R, w, x, y, z, b, c, g, S, A, T, U, V int32
	var h, i, W, X, B, Y, C, Z, aa, D, ab, E, ac, s, p, ad int32
	var ae, t, af, F, G, H, ag, q, ah, ai, aj, I, ak, J, al, am int32
	var j, K, an, ao, ap int32
	if l0 == l2 {
		return 0
	}
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	L = -1
	N = 0
	d = N
	r = N
g:
	O = l0 + d
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = l2 + d
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aq != ar {
		goto h
	}
	u = r + -1
	v = d + 1
	if l1+L == d {
		goto i
	}
	if l3+L != d {
		d = v
		r = u
		goto g
	}
i:
	e = l1 + u
	f = l3 + u
	k = l0 + v
	l = l2 + v
c:
	if e == 0 {
		y = e
		z = f
		goto a
	}
	if f == 0 {
		y = e
		z = f
		goto a
	}
	Q = -1
	n = e
	o = f
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+Q+n))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l+Q+o))))
	if as != at {
		y = n
		z = o
		goto a
	}
	R = -1
	w = o + R
	x = n + R
	if n == 1 {
		b = w
		c = x
		goto d
	}
	if o != 1 {
		n = x
		o = w
		goto j
	}
	b = w
	c = x
d:
	if c == 0 {
		goto k
	}
	if b != 0 {
		goto l
	}
k:
	return (c + b) << 1
b:
	e = l1
	f = l3
	k = l0
	l = l2
	goto c
h:
	e = l1 + r
	f = l3 + r
	k = O
	l = P
	goto c
a:
	b = z
	c = y
	goto d
l:
	if 40 < uint32(c) {
		goto m
	}
	if uint32(b) < 41 {
		goto n
	}
m:
	return l4 + 1
n:
	if uint32(b) < uint32(c) {
		goto o
	}
	g = c
	S = k
	A = b
	T = l
p:
	if uint32(l4) < uint32((A-g)<<1) {
		goto q
	}
	U = 3
	V = g & U
	if uint32(g+-1) < uint32(U) {
		Z = 2
		aa = 0
		goto r
	}
	h = l5
	i = 2
	W = 0
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h+12))) = i + 6
	X = 8
	B = 4
	*(*int32)(unsafe.Add(a, uint32(h+X))) = i + B
	*(*int32)(unsafe.Add(a, uint32(h+B))) = i + 2
	Y = i + X
	C = W + B
	if g&60 != C {
		h = h + 16
		i = Y
		W = C
		goto s
	}
	if V == 0 {
		goto t
	}
	Z = Y
	aa = C
r:
	D = l5 + aa<<2
	ab = V
	E = Z
u:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	ac = ab + -1
	if ac != 0 {
		D = D + 4
		ab = ac
		E = E + 2
		goto u
	}
t:
	s = 0
v:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(T+s))))
	if uint32((p+-65)&255) < 26 {
		goto w
	}
	ad = p
x:
	ae = s << 1
	t = l5
	af = g
	F = -1
	G = ae
	H = S
	ag = ae
y:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if (q^p)&31 == 0 {
		goto z
	}
	I = 2
e:
	ak = I + ag
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(G) < uint32(J) {
		goto A
	}
	al = J
B:
	am = al + 2
	if uint32(am) < uint32(ak) {
		goto C
	}
	j = ak
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	if uint32(j) < uint32(F) {
		goto E
	}
	K = F
F:
	an = af + -1
	if an != 0 {
		t = t + 4
		af = an
		F = K
		G = j
		H = H + 1
		ag = J
		goto y
	}
	if uint32(K) <= uint32(l4) {
		goto G
	}
	return l4 + 1
o:
	g = b
	S = l
	A = c
	T = k
	goto p
f:
	return ap
q:
	ap = l4 + 1
	goto f
w:
	ad = p | 32
	goto x
z:
	ah = 255
	if p&ah == q&ah {
		I = 0
		goto e
	}
	if uint32((q+-65)&255) < 26 {
		goto H
	}
	ai = q
I:
	if ad&255 == ai&255 {
		goto J
	}
	aj = 2
K:
	I = aj
	goto e
H:
	ai = q | 32
	goto I
J:
	aj = 1
	goto K
A:
	al = G
	goto B
C:
	j = am
	goto D
E:
	K = j
	goto F
G:
	ao = s + 1
	if ao != A {
		s = ao
		goto v
	}
	ap = j
	goto f
}
func Fn5620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, e, L, a6, a7, h, a8, i, a9, ba, N, O, c, j, bb, bc int32
	var P, Q, b, R, S, bd, be, bf, bg, T, bh, bi, U, V, k, u int32
	var bj, W, X, Y, Z, aa, E, ab, ac, ad, ae, bk, af, bl, bm, ag int32
	var ah, l, v, bn, ai, aj, ak, al, am, F, an, ao, ap, aq, bo, bp int32
	var bq, br, p, ar, bs, as, at, au, bt, av, bu, bv, bw, bx, by, d int32
	var bz, aw, ax, bA, ay, az, aA, aB, aC, g, aD, bB, bC, aE, aF, n int32
	var w, bD, aG, aH, aI, aJ, aK, G, aL, aM, aN, aO, bE, bF, bG, o int32
	var aP, aQ, aR, aS, aT, bH, q, r, aU, aV, aW, aX, aY, aZ, f int32
	var bI, H, bJ, x, a0, y, t, bK, I, bL, z, a1, A, s, a2, B int64
	var bM, J, bN, C, a3, D, K, a4 int64
	_, _ = by, bG
	a5 = m.G0
	e = a5 - 16
	m.G0 = e
	if l2 == 2 {
		goto n
	}
	L = 2
	a6 = Fn4245(m, 16961610, l2, L, L)
	a = m.M
	if a6 != 0 {
		goto n
	}
	f = 0
a:
	m.G0 = e + 16
	return f
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn507(m, a8)
	a = m.M
	if i != 0 {
		goto F
	}
	c = 0
o:
	if c == 0 {
		f = h
		goto a
	}
	j = Fn507(m, a7)
	a = m.M
	if j != 0 {
		goto G
	}
	b = 0
p:
	if b != 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = h
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = h
	goto a
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a9 == 20189268 {
		c = i
		goto o
	}
	ba = Fn1647(m, i)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto q
	}
	Fn2144(m, i)
	a = m.M
q:
	c = ba
	goto o
H:
	bd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bd&3 != 2 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, be, 16870805)
	a = m.M
	o = b
b:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto r
	}
	Fn2144(m, c)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		f = h
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS == 0 {
		aY = h
		aZ = o
		goto s
	}
	f = h
	goto a
G:
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bb == 20189268 {
		b = j
		goto p
	}
	bc = Fn1647(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto t
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto t
	}
	Fn2144(m, j)
	a = m.M
t:
	b = bc
	goto p
s:
	Fn2144(m, aZ)
	a = m.M
	f = aY
	goto a
c:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		f = q
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		f = q
		goto a
	}
	aY = q
	aZ = r
	goto s
v:
	bH = Fn5622(m, c, a4, 1)
	a = m.M
	q = bH
	r = aT
	goto c
I:
	bf = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bf&3 == 2 {
		bg = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bg, 16870838)
		a = m.M
		o = b
		goto b
	}
	T = e + 12
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	if c != 0 {
		goto J
	}
	Fn4147(m, 16960771, 1748)
	a = m.M
	t = -1
w:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bk != 0 {
		goto K
	}
	af = e + 12
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	if b != 0 {
		goto L
	}
	Fn4147(m, 16960771, 1748)
	a = m.M
	s = -1
x:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bo != 0 {
		goto M
	}
	if s <= t {
		goto N
	}
M:
	bp = Fn1648(m, 0)
	a = m.M
	q = bp
	r = b
	goto c
J:
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+84)))
	U = bi & 16777216
	if U != 0 {
		k = c
		goto y
	}
	V = Fn507(m, c)
	a = m.M
	if V != 0 {
		k = V
		goto y
	}
	t = -1
	goto w
y:
	u = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(u) {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = base.I64_extend_i32_s(bj * (1 - u&3))
e:
	if U != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	t = y
	goto w
O:
	W = 3
	X = int32(uint32(u) >> (uint(W) % 32))
	Y = u & W
	Z = 1 - Y
	aa = X<<2 + k
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(aa+8))))
	E = aa + 4
	ab = X + -1
	H = bI
P:
	if 17179869184 <= uint64(H) {
		goto g
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	x = H<<30 + bJ
	ac = ab + -1
	if 0 < ac {
		E = E + -4
		ab = ac
		H = x
		goto P
	}
	if x < 0 {
		goto Q
	}
	y = x * base.I64_extend_i32_s(Z)
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(T))) = Z
	y = -1
	goto e
Q:
	if uint32(Y) < 2 {
		goto g
	}
	a0 = int64(-9223372036854775807 - 1)
	if x == a0 {
		y = a0
		goto e
	}
	goto g
K:
	br = m.G0
	p = br - 16
	m.G0 = p
	ar = Fn524(m, c, b, 4)
	a = m.M
	if ar != 20199428 {
		d = ar
		goto R
	}
	bs = 0
	as = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = at
	if at != 0 {
		goto z
	}
	Fn2144(m, 20199428)
	a = m.M
z:
	au = 4
	bt = *(*int32)(unsafe.Add(a, uint32(b+au)))
	av = 12
	bu = *(*int32)(unsafe.Add(a, uint32(bt+av)))
	bv = *(*int32)(unsafe.Add(a, uint32(c+au)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+av)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bu
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	by = Fn4103(m, bx, 17045799, p)
	a = m.M
	d = bs
R:
	m.G0 = p + 16
	if d == 0 {
		o = b
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bz&3 != 2 {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto A
	}
	Fn2144(m, d)
	a = m.M
A:
	bA = Fn1648(m, 0)
	a = m.M
	q = bA
	r = b
	goto c
L:
	bl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+84)))
	ag = bm & 16777216
	if ag != 0 {
		l = b
		goto B
	}
	ah = Fn507(m, b)
	a = m.M
	if ah != 0 {
		l = ah
		goto B
	}
	s = -1
	goto x
B:
	v = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(v) {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+12)))
	A = base.I64_extend_i32_s(bn * (1 - v&3))
h:
	if ag != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	s = A
	goto x
T:
	ai = 3
	aj = int32(uint32(v) >> (uint(ai) % 32))
	ak = v & ai
	al = 1 - ak
	am = aj<<2 + l
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(am+8))))
	F = am + 4
	an = aj + -1
	I = bK
U:
	if 17179869184 <= uint64(I) {
		goto j
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	z = I<<30 + bL
	ao = an + -1
	if 0 < ao {
		F = F + -4
		an = ao
		I = z
		goto U
	}
	if z < 0 {
		goto V
	}
	A = z * base.I64_extend_i32_s(al)
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(af))) = al
	A = -1
	goto h
V:
	if uint32(ak) < 2 {
		goto j
	}
	a1 = int64(-9223372036854775807 - 1)
	if z == a1 {
		A = a1
		goto h
	}
	goto j
N:
	a2 = t - s
	if s < a2 {
		goto W
	}
	B = a2
X:
	if B < 2 {
		aT = b
		a4 = B
		goto v
	}
	bq = Fn5621(m, t, B, 1)
	a = m.M
	q = bq
	r = b
	goto c
W:
	B = s
	goto X
S:
	ay = Fn2162(m, d, b, 0)
	a = m.M
	if ay < 1 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az <= 1073741823 {
		goto Z
	}
	g = d
k:
	aD = e + 12
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	if g != 0 {
		goto aa
	}
	Fn4147(m, 16960771, 1748)
	a = m.M
	K = -1
C:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bE == 0 {
		aT = g
		a4 = K
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 9223372036854775807
	bF = *(*int32)(unsafe.Add(a, _consts[11]))
	bG = Fn4103(m, bF, 16945335, e)
	a = m.M
	o = g
	goto b
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto D
	}
	Fn2144(m, d)
	a = m.M
D:
	if ay < 0 {
		o = b
		goto b
	}
	g = b
	goto k
Z:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		g = d
		goto k
	}
	Fn2144(m, b)
	a = m.M
	g = d
	goto k
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+84)))
	aE = bC & 16777216
	if aE != 0 {
		n = g
		goto E
	}
	aF = Fn507(m, g)
	a = m.M
	if aF != 0 {
		n = aF
		goto E
	}
	K = -1
	goto C
E:
	w = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 15 < uint32(w) {
		goto ab
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n+12)))
	D = base.I64_extend_i32_s(bD * (1 - w&3))
l:
	if aE != 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto m
	}
	Fn2144(m, n)
	a = m.M
m:
	K = D
	goto C
ab:
	aG = 3
	aH = int32(uint32(w) >> (uint(aG) % 32))
	aI = w & aG
	aJ = 1 - aI
	aK = aH<<2 + n
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(aK+8))))
	G = aK + 4
	aL = aH + -1
	J = bM
ac:
	if 17179869184 <= uint64(J) {
		goto d
	}
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	C = J<<30 + bN
	aM = aL + -1
	if 0 < aM {
		G = G + -4
		aL = aM
		J = C
		goto ac
	}
	if C < 0 {
		goto ad
	}
	D = C * base.I64_extend_i32_s(aJ)
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aJ
	D = -1
	goto l
ad:
	if uint32(aI) < 2 {
		goto d
	}
	a3 = int64(-9223372036854775807 - 1)
	if C == a3 {
		D = a3
		goto l
	}
	goto d
	goto d
}
func Fn5639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, au, H, l, I, n, av, J, K, L, u, N, v, O, P int32
	var Q, w, x, y, R, aw, z, j, S, T, U, f, ax, V, d, ay int32
	var o, az, c, W, X, Y, Z, A, b, B, aA, p, q, aB, aC, aa int32
	var aD, ab, aE, ac, aF, aG, i, C, ad, ae, D, aH, af, ag, aI, E int32
	var r, ah, aJ, s, aK, ai, aL, F, aM, aj, G, ak, al, am, aN, t int32
	var an, ao, aO, ap, aq, ar, as, g int32
	var h, k int64
	_, _, _ = ax, ay, aG
	at = m.G0
	e = at - 48
	m.G0 = e
	if l3 != 0 {
		goto m
	}
	H = 0
n:
	if l3 != 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if uint32(l2+-1) < 2 {
		n = l1
		goto o
	}
g:
	l = 0
	I = Fn4244(m, l1, l2, l, l3, 20440168, 1, 2, l, l, e+16)
	a = m.M
	if I == l {
		g = l
		goto a
	}
	n = I
o:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	J = 1
	K = H + l2
	L = K + -1
	if L != 0 {
		goto p
	}
	x = 20198636
	y = J
h:
	z = x
	j = 20198636
	S = y
q:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = Fn2362(m, 16)
	a = m.M
	if f != 0 {
		goto r
	}
	ax = Fn4137(m)
	a = m.M
	b = 0
b:
	if b == 0 {
		g = T
		goto a
	}
	B = 5
	if z == 20198636 {
		i = B
		goto d
	}
	aA = m.G0
	p = aA - 16
	m.G0 = p
	q = Fn1653(m, z, p+12)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aC, 16900847)
	a = m.M
s:
	m.G0 = p + 16
	if -1 < q {
		goto t
	}
	if q != -1 {
		i = B
		goto d
	}
	aa = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if ab == aa {
		ac = aa
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aE
u:
	if ac != 0 {
		goto c
	}
	i = B
d:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b+48))) = base.B2i32(i != C)
	*(*int32)(unsafe.Add(a, uint32(b+44))) = i
	*(*int32)(unsafe.Add(a, uint32(b+72))) = base.B2i32(S != C) & base.B2i32(uint32(i) < 3)
	if j == 20198636 {
		D = C
		goto i
	}
	ad = 0
	if j == ad {
		D = ad
		goto i
	}
	if uint32(i) < 5 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
w:
	D = j
i:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = D
	aH = Fn5637(m, U, b, av)
	a = m.M
	if aH < 0 {
		goto c
	}
	af = b + 32
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ag
	aI = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if aI == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if E == -1 {
		goto j
	}
	r = ag + E
	ah = r + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	s = aJ - E + -9
	if uint32(s) < 4 {
		goto x
	}
	aK = 149
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(r+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+17))) = s
y:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = -1
j:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	F = e + 44
	aM = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aj = Fn779(m, F, aM)
	a = m.M
	if -1 < aj {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	if al != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
e:
	am = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aj < am {
		goto z
	}
	t = aN
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		g = t
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao == 0 {
		as = t
		goto k
	}
	g = t
a:
	m.G0 = e + 48
	return g
m:
	au = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	H = au
	goto n
l:
	aw = *(*int32)(unsafe.Add(a, uint32(n+12)))
	z = v
	j = aw
	S = R
	goto q
p:
	u = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if u != 0 {
		goto B
	}
	v = 20198636
	O = L
C:
	P = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if P != 0 {
		goto D
	}
	R = 1
	goto l
B:
	N = K + -2
	if N == 0 {
		x = u
		y = J
		goto h
	}
	v = u
	O = N
	goto C
D:
	Q = 0
	w = Fn2163(m, P)
	a = m.M
	if w < Q {
		g = Q
		goto a
	}
	if O != 1 {
		R = w
		goto l
	}
	x = v
	y = w
	goto h
r:
	*(*int64)(unsafe.Add(a, uint32(f))) = 7
	V = 8
	*(*int32)(unsafe.Add(a, uint32(f+V))) = V
	d = Fn2362(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = d
	if d == 0 {
		Fn2365(m, f)
		a = m.M
		ay = Fn4137(m)
		a = m.M
		b = 0
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	o = Fn740(m, 0, 4096)
	a = m.M
	if o == 0 {
		Fn2365(m, f)
		a = m.M
		b = 0
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(U+56)))
	c = Fn4220(m, az)
	a = m.M
	if c != 0 {
		goto E
	}
	Fn2365(m, f)
	a = m.M
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		A = W
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		A = W
		goto f
	}
	Fn2144(m, o)
	a = m.M
	b = 0
	goto b
f:
	b = A
	goto b
E:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	*(*int64)(unsafe.Add(a, uint32(c+20))) = k
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = Z
	*(*int64)(unsafe.Add(a, uint32(c+60))) = k
	*(*int64)(unsafe.Add(a, uint32(c+52))) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c+44))) = k
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 17592186044416
	*(*int32)(unsafe.Add(a, uint32(c+32))) = o
	*(*int64)(unsafe.Add(a, uint32(c+68))) = k
	*(*int64)(unsafe.Add(a, uint32(c+76))) = k
	*(*int32)(unsafe.Add(a, uint32(c+84))) = Z
	Fn4215(m, c)
	a = m.M
	A = c
	goto f
k:
	Fn2144(m, b)
	a = m.M
	g = as
	goto a
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		g = T
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = 0
	if aq != 0 {
		g = ar
		goto a
	}
	as = ar
	goto k
t:
	if uint32(q) < 6 {
		i = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = Fn4103(m, aF, 16958537, e)
	a = m.M
	goto c
v:
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aO, 17000554)
	a = m.M
	goto c
x:
	if s == 0 {
		goto F
	}
	base.MemoryCopy(m, ah, r+25, s)
F:
	ai = b + 36
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + -9
	goto y
z:
	t = am
	goto A
}
func Fn5747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, d, P, E, o, F, Q, e, R, S, G, p, T, H, q, I int64
	var U, r, V int64
	var aF, b, W, aG, aH, aI, h, aJ, J, X, s, t, aK, u, f, aL int32
	var aM, aN, aO, Y, aP, aQ, Z, aR, aS, aT, aU, aV, aa, aW, aX, K int32
	var ab, ac, aY, v, aZ, ad, ae, a0, a1, a2, a3, af, a4, a5, a6, a7 int32
	var a8, i, a9, L, w, ba, x, g, bb, bc, bd, be, ag, bf, bg, ah int32
	var bh, bi, bj, bk, bl, ai, bm, bn, N, aj, ak, bo, y, bp, al, am int32
	var bq, br, bs, bt, an, bu, bv, bw, bx, by, z, bz, ao, ap, bA, bB int32
	var bC, bD, aq, bE, bF, bG, bH, bI, j, k, bJ, ar, as, l, A, B int32
	var at, au, av, n, aw, bK, bL, ax, ay, az, bM, aA, bN, aB, C, D int32
	var aC, aD, bO, bP, aE, bQ, c int32
	_, _, _ = a3, bt, bD
	O = 0
	aF = m.G0
	b = aF - 16
	m.G0 = b
	if l2 == 0 {
		p = O
		goto d
	}
	if l3 == 20198636 {
		p = O
		goto d
	}
	W = 0
	aG = Fn4873(m, b+8, l3, 1, 1000000000)
	a = m.M
	if aG < 0 {
		c = W
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if -1 < d {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aH, 16872300)
	a = m.M
	c = W
a:
	m.G0 = b + 16
	return c
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if X != 0 {
		j = X
		goto e
	}
	if l2 == 0 {
		goto u
	}
	s = l0 + 8
	if p == 0 {
		goto o
	}
v:
	a8 = m.G0
	i = a8 - 16
	m.G0 = i
	a9 = Fn12324(m, 20130272, i)
	a = m.M
	if a9 != 0 {
		r = 0
		goto f
	}
	T = 9223372036854775807
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(H+9223372036) < 18446744073 {
		goto w
	}
	q = H>>63 ^ T
x:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = base.I64_extend_i32_s(L)
	if L < 1 {
		goto y
	}
	if q <= I^9223372036854775807 {
		goto g
	}
	r = T
f:
	m.G0 = i + 16
	V = p - r
	if V < 0 {
		goto z
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ba = Fn4673(m, s, b+7, w, V, b, w)
	a = m.M
	switch ba + 3 {
	default:
	case 1:
		goto p
	case 2:
		goto A
	case 3:
		goto q
	}
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = Fn4829(m)
	a = m.M
	if bb == x {
		N = x
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bd = Fn4809(m)
	a = m.M
	if bc != bd {
		N = x
		goto h
	}
	be = Fn4829(m)
	a = m.M
	if be == 0 {
		goto b
	}
	ag = g + 8
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	bg = Fn4809(m)
	a = m.M
	if bf != bg {
		goto b
	}
	ah = g + 12
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh & -3
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	bj = Fn4829(m)
	a = m.M
	if bj == 0 {
		goto b
	}
	bk = Fn4809(m)
	a = m.M
	if bi != bk {
		goto b
	}
	bl = Fn6924(m, g)
	a = m.M
	if -1 < bl {
		goto b
	}
	ai = g + 12
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bm | 2
	aj = -1
B:
	if aj < 0 {
		c = x
		goto a
	}
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ak != 0 {
		j = ak
		goto e
	}
	goto v
t:
	aI = m.G0
	h = aI - 16
	m.G0 = h
	aJ = Fn12324(m, 20130272, h)
	a = m.M
	if aJ != 0 {
		e = 0
		goto i
	}
	P = 9223372036854775807
	E = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(E+9223372036) < 18446744073 {
		goto C
	}
	o = E>>63 ^ P
D:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = base.I64_extend_i32_s(J)
	if J < 1 {
		goto E
	}
	if o <= F^9223372036854775807 {
		goto j
	}
	e = P
i:
	if d < 1 {
		goto F
	}
	R = 9223372036854775807
	if e <= d^R {
		goto k
	}
	G = R
r:
	m.G0 = h + 16
	p = G
	goto d
C:
	o = E * 1000000000
	goto D
j:
	e = o + F
	goto i
E:
	if J == 0 {
		goto j
	}
	Q = int64(-9223372036854775807 - 1)
	if o < Q-F {
		e = Q
		goto i
	}
	goto j
k:
	G = e + d
	goto r
F:
	if d == 0 {
		goto k
	}
	S = int64(-9223372036854775807 - 1)
	if e < S-d {
		G = S
		goto r
	}
	goto k
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bJ = base.I32_div_s(k, int32(4))
	if bJ <= j {
		C = k
		D = j
		goto l
	}
	ar = base.I32_div_s(k, int32(2))
	as = 8
	if as < ar {
		goto G
	}
	l = as
H:
	if l == k {
		C = k
		D = j
		goto l
	}
	A = Fn2363(m, l, 4)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if A == 0 {
		C = at
		D = B
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	av = at - au
	if B < av {
		goto I
	}
	n = av
J:
	if n < 1 {
		ax = B
		goto K
	}
	aw = n << 2
	if aw == 0 {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, A, bK+au<<2, aw)
L:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ax = bL
K:
	ay = ax - n
	if ay < 1 {
		goto s
	}
	az = ay << 2
	if az == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, A+n<<2, bM, az)
s:
	aA = l0 + 20
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	Fn2365(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = l
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aB
	C = l
	D = aB
l:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = D + -1
	aC = l0 + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	bO = base.I32_rem_s(aD+1, C)
	*(*int32)(unsafe.Add(a, uint32(aC))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aE = bP + aD<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	c = bQ
	goto a
q:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	c = bI
	goto a
m:
	c = 0
	goto a
p:
	by = m.G0
	z = by - 16
	m.G0 = z
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bz&2 != 0 {
		goto M
	}
	ap = 16917258
N:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = Fn4103(m, bC, ap, z)
	a = m.M
	aq = bB
O:
	m.G0 = z + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, bH, bF, bG)
	a = m.M
	goto m
u:
	aY = m.G0
	v = aY - 16
	m.G0 = v
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aZ&2 != 0 {
		goto P
	}
	ae = 16917258
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	a3 = Fn4103(m, a2, ae, v)
	a = m.M
	af = a1
R:
	m.G0 = v + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, a7, a5, a6)
	a = m.M
	goto m
o:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aK = Fn4673(m, s, b+7, t, -1, b, t)
	a = m.M
	switch aK + 3 {
	default:
	case 1:
		goto p
	case 2:
		goto S
	case 3:
		goto q
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = Fn4829(m)
	a = m.M
	if aL == u {
		K = u
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aN = Fn4809(m)
	a = m.M
	if aM != aN {
		K = u
		goto n
	}
	aO = Fn4829(m)
	a = m.M
	if aO == 0 {
		goto c
	}
	Y = f + 8
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = Fn4809(m)
	a = m.M
	if aP != aQ {
		goto c
	}
	Z = f + 12
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR & -3
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	aT = Fn4829(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	aU = Fn4809(m)
	a = m.M
	if aS != aU {
		goto c
	}
	aV = Fn6924(m, f)
	a = m.M
	if -1 < aV {
		goto c
	}
	aa = f + 12
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW | 2
	ab = -1
T:
	if ab < 0 {
		c = u
		goto a
	}
S:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ac == 0 {
		goto o
	}
	j = ac
	goto e
n:
	ab = K
	goto T
c:
	aX = Fn4277(m, f)
	a = m.M
	K = aX
	goto n
P:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ad != 0 {
		af = ad
		goto R
	}
	ae = 16923433
	goto Q
z:
	bo = m.G0
	y = bo - 16
	m.G0 = y
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bp&2 != 0 {
		goto U
	}
	am = 16917258
V:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	bt = Fn4103(m, bs, am, y)
	a = m.M
	an = br
W:
	m.G0 = y + 16
	bu = *(*int32)(unsafe.Add(a, uint32(an+12)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, bx, bv, bw)
	a = m.M
	goto m
w:
	q = H * 1000000000
	goto x
g:
	r = q + I
	goto f
y:
	if L == 0 {
		goto g
	}
	U = int64(-9223372036854775807 - 1)
	if q < U-I {
		r = U
		goto f
	}
	goto g
h:
	aj = N
	goto B
b:
	bn = Fn4277(m, g)
	a = m.M
	N = bn
	goto h
U:
	al = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if al != 0 {
		an = al
		goto W
	}
	am = 16923433
	goto V
M:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ao != 0 {
		aq = ao
		goto O
	}
	ap = 16923433
	goto N
G:
	l = ar
	goto H
I:
	n = B
	goto J
}
func Fn5992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, U, bj, V, j, ak, al, v, am, W, bk, an, bl, ao, bm, ap int32
	var aq, X, bn, ar, bo, as, bp, at, au, bq, w, Y, br, bs, x, bt int32
	var av, k, aw, g, bu, bv, ax, ay, c, bw, Z, bx, az, aA, by, y int32
	var bz, bA, bB, aB, aC, bC, aD, aE, aF, bD, aG, aH, aI, bE, aJ, bF int32
	var aK, aa, bG, bH, aL, bI, aM, bJ, aN, bK, aO, z, aP, aQ, bL, A int32
	var ab, bM, bN, B, bO, aR, l, aS, bP, C, ac, bQ, bR, D, bS, aT int32
	var n, aU, bT, E, ad, bU, bV, F, bW, aV, o, aW, bX, G, ae, bY int32
	var bZ, H, b0, aX, p, aY, b1, I, af, b2, b3, J, b4, aZ, q, a0 int32
	var b5, K, ag, b6, b7, L, b8, a1, r, a2, b9, N, ah, ca, cb, O int32
	var cc, a3, s, a4, cd, P, ai, ce, cf, Q, cg, a5, t, a6, b int32
	var ch, a7, e, ci, a8, d, a9, ba, R float64
	var u, aj, bb, bc, bd, cj, be, f, bf, bg, h, S, bh, T, i int64
	bi = m.G0
	U = bi - 16
	m.G0 = U
	if l3 == 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	V = bj + l2
f:
	j = 0
	ak = 2
	al = Fn4244(m, l1, l2, j, l3, 20446544, ak, ak, j, j, U+4)
	a = m.M
	if al == j {
		b = j
		goto a
	}
	v = al
	am = V
w:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	bk = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if bk != 20182860 {
		goto x
	}
	ch = *(*float64)(unsafe.Add(a, uint32(W+8)))
	e = ch
g:
	aq = 4
	X = *(*int32)(unsafe.Add(a, uint32(v+aq)))
	bn = *(*int32)(unsafe.Add(a, uint32(X+aq)))
	if bn != 20182860 {
		goto y
	}
	ci = *(*float64)(unsafe.Add(a, uint32(X+8)))
	d = ci
h:
	if am == 2 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if au != 20198636 {
		goto A
	}
z:
	if base.F64_eq(e, e)&base.F64_eq(d, d) != 0 {
		goto B
	}
	R = base.F64_add(e, d)
d:
	bq = 0
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128])))
	if Y == bq {
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129]))) = bs + -1
	k = Y
i:
	Fn2197(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = R
	aw = k
D:
	b = aw
a:
	m.G0 = U + 16
	return b
v:
	if l1 == 0 {
		V = l2
		goto f
	}
	if l2 != 2 {
		V = l2
		goto f
	}
	v = l1
	am = 2
	goto w
x:
	a7 = Fn1341(m, W)
	a = m.M
	if base.F64_ne(a7, float64(-1)) != 0 {
		e = a7
		goto g
	}
	an = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(bl+88)))
	if ao == an {
		ap = an
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = bm
E:
	if ap == 0 {
		e = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	a8 = Fn1341(m, X)
	a = m.M
	if base.F64_ne(a8, float64(-1)) != 0 {
		d = a8
		goto h
	}
	ar = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if as == ar {
		at = ar
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bp
F:
	if at == 0 {
		d = float64(-1)
		goto h
	}
	b = 0
	goto a
A:
	g = Fn507(m, au)
	a = m.M
	if g != 0 {
		goto G
	}
	c = 0
j:
	if c != 0 {
		goto H
	}
	b = 0
	goto a
B:
	u = base.I64_reinterpret_f64(e)
	aj = base.I64_reinterpret_f64(d)
	if u == aj {
		ba = d
		goto k
	}
	bb = 9223372036854775807
	bc = aj & bb
	bd = u & bb
	if bd != 0 {
		goto I
	}
	if bc == 0 {
		goto J
	}
	a9 = base.F64_copysign(float64(5e-324), d)
K:
	R = a9
	goto d
k:
	R = ba
	goto d
I:
	if uint64(bc) < uint64(bd) {
		goto L
	}
	if -1 < aj^u {
		goto M
	}
L:
	R = base.F64_reinterpret_i64(u + -1)
	goto d
J:
	a9 = d
	goto K
M:
	ba = base.F64_reinterpret_i64(u + 1)
	goto k
C:
	x = Fn2372(m, 16)
	a = m.M
	if x == 0 {
		bt = Fn4137(m)
		a = m.M
		aw = bt
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20182860
	av = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < av {
		k = x
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = av + 1
	k = x
	goto i
H:
	bw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bw&3 != 2 {
		goto N
	}
	Z = 0
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bx, 16870768)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		b = Z
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		b = Z
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = Z
	goto a
G:
	bu = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bu == 20189268 {
		c = g
		goto j
	}
	bv = Fn1647(m, g)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	c = bv
	goto j
N:
	by = m.G0
	y = by - 16
	m.G0 = y
	if c != 0 {
		goto O
	}
	Fn4147(m, 16960771, 1635)
	a = m.M
	f = -1
e:
	m.G0 = y + 16
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	bf = 1
	bg = f + bf
	if uint64(bf) < uint64(bg) {
		goto b
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1:
		goto P
	}
	aI = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bE+88)))
	if aJ == aI {
		aK = aI
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bF
Q:
	if aK == 0 {
		goto b
	}
	aa = 0
	bG = *(*int32)(unsafe.Add(a, _consts[11]))
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if aL == aa {
		aM = aa
		goto R
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = bI
R:
	bJ = Fn4118(m, aM, bG)
	a = m.M
	if bJ == 0 {
		b = aa
		goto a
	}
	aN = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = bK + 88
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	if z == aN {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2144(m, z)
	a = m.M
b:
	if base.F64_eq(e, e) != 0 {
		goto S
	}
	bL = 0
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[128])))
	if ab == bL {
		goto T
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[128]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[129]))) = bN + -1
	l = ab
n:
	Fn2197(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = e
	aS = l
U:
	b = aS
	goto a
O:
	bz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+87))))
	if bA&1 == 0 {
		bB = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bB, 16951298)
		a = m.M
		f = -1
		goto e
	}
	aB = 8
	aC = *(*int32)(unsafe.Add(a, uint32(c+aB)))
	if !(uint32(aB) < uint32(aC&-5)) {
		bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
		f = base.I64_extend_i32_u(bC * (1 - aC&3))
		goto e
	}
	aD = 8
	aE = 1
	aF = 0
	bD = Fn1664(m, c, y+aD, aD, aE, aF, aE)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if bD < aF {
		goto V
	}
	be = cj
W:
	f = be
	goto e
V:
	be = -1
	goto W
P:
	cd = 0
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	if ai == cd {
		goto X
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129]))) = cf + -1
	t = ai
o:
	Fn2197(m, t)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t+8))) = e
	a6 = t
Y:
	b = a6
	goto a
S:
	if base.F64_ne(d, d) != 0 {
		goto c
	}
	h = base.I64_reinterpret_f64(e)
	S = base.I64_reinterpret_f64(d)
	if h != S {
		goto Z
	}
	bP = 0
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	if ac == bP {
		goto aa
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128]))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))) = bR + -1
	n = ac
p:
	Fn2197(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = e
	aU = n
ab:
	b = aU
	goto a
T:
	B = Fn2372(m, 16)
	a = m.M
	if B == 0 {
		bO = Fn4137(m)
		a = m.M
		aS = bO
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20182860
	aR = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < aR {
		l = B
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = aR + 1
	l = B
	goto n
c:
	b9 = 0
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	ah = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[128])))
	if ah == b9 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[128]))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[129]))) = cb + -1
	s = ah
q:
	Fn2197(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = d
	a4 = s
ad:
	b = a4
	goto a
Z:
	bh = 9223372036854775807
	T = S & bh
	i = h & bh
	if -1 < S^h {
		goto ae
	}
	if uint64(T+i) <= uint64(f) {
		goto c
	}
	if uint64(f) <= uint64(i) {
		goto af
	}
	bT = 0
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[128])))
	if ad == bT {
		goto ag
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[128]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129]))) = bV + -1
	o = ad
r:
	Fn2197(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = base.F64_reinterpret_i64(f - i | S&int64(-9223372036854775807-1))
	aW = o
ah:
	b = aW
	goto a
aa:
	D = Fn2372(m, 16)
	a = m.M
	if D == 0 {
		bS = Fn4137(m)
		a = m.M
		aU = bS
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20182860
	aT = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < aT {
		n = D
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = aT + 1
	n = D
	goto p
ae:
	if uint64(i) <= uint64(T) {
		goto ai
	}
	if uint64(i-T) < uint64(f) {
		goto c
	}
	b1 = 0
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	af = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[128])))
	if af == b1 {
		goto aj
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[128]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129]))) = b3 + -1
	q = af
s:
	Fn2197(m, q)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q+8))) = base.F64_reinterpret_i64(h - f)
	a0 = q
ak:
	b = a0
	goto a
af:
	bX = 0
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128])))
	if ae == bX {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128]))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129]))) = bZ + -1
	p = ae
t:
	Fn2197(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = base.F64_reinterpret_i64(h - f)
	aY = p
am:
	b = aY
	goto a
ag:
	F = Fn2372(m, 16)
	a = m.M
	if F == 0 {
		bW = Fn4137(m)
		a = m.M
		aW = bW
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20182860
	aV = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < aV {
		o = F
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = aV + 1
	o = F
	goto r
al:
	H = Fn2372(m, 16)
	a = m.M
	if H == 0 {
		b0 = Fn4137(m)
		a = m.M
		aY = b0
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20182860
	aX = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < aX {
		p = H
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = aX + 1
	p = H
	goto t
ai:
	if uint64(T-i) < uint64(f) {
		goto c
	}
	b5 = 0
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[128])))
	if ag == b5 {
		goto an
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[128]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129]))) = b7 + -1
	r = ag
u:
	Fn2197(m, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r+8))) = base.F64_reinterpret_i64(f + h)
	a2 = r
ao:
	b = a2
	goto a
aj:
	J = Fn2372(m, 16)
	a = m.M
	if J == 0 {
		b4 = Fn4137(m)
		a = m.M
		a0 = b4
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20182860
	aZ = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < aZ {
		q = J
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = aZ + 1
	q = J
	goto s
an:
	L = Fn2372(m, 16)
	a = m.M
	if L == 0 {
		b8 = Fn4137(m)
		a = m.M
		a2 = b8
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 20182860
	a1 = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < a1 {
		r = L
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = a1 + 1
	r = L
	goto u
ac:
	O = Fn2372(m, 16)
	a = m.M
	if O == 0 {
		cc = Fn4137(m)
		a = m.M
		a4 = cc
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 20182860
	a3 = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < a3 {
		s = O
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = a3 + 1
	s = O
	goto q
X:
	Q = Fn2372(m, 16)
	a = m.M
	if Q == 0 {
		cg = Fn4137(m)
		a = m.M
		a6 = cg
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 20182860
	a5 = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < a5 {
		t = Q
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = a5 + 1
	t = Q
	goto o
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, x, n, J, K, o, y, d, p, L, az, h, N, O int32
	var aA, i, aB, P, aC, Q, e, R, q, S, aD, j, T, U, aE, V int32
	var aF, W, aG, X, r, aH, Y, aI, Z, aJ, aa, z, aK, ab, aL, ac int32
	var aM, ad, s, ae, af, ag, A, aN, aO, aP, B, aQ, aR, aS, aT, aU int32
	var aV, C, aW, aX, ah, aY, ai, c, aj, f int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, ak, t, u, bk, al, am, g, k, an float64
	var ao, ap, aq, bl, bm, bn, bo, D, ar, bp, E, as, l, F, at, bq float64
	var G, au, v, H, av, br, I, aw, w float64
	ax = m.G0
	b = ax - 144
	m.G0 = b
	if l3 == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	x = ay + l2
i:
	n = 0
	J = 2
	K = Fn4244(m, l1, l2, n, l3, 20447120, J, J, n, n, b+112)
	a = m.M
	if K == n {
		f = n
		goto b
	}
	o = K
	y = x + -2
s:
	d = b + 96
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if L == 20158236 {
		goto t
	}
	az = Fn2627(m, L, 20158236)
	a = m.M
	if az == 0 {
		goto u
	}
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(p+16)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(p+8)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a0
d:
	i = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if P == i {
		Q = i
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aC
v:
	if Q != 0 {
		f = i
		goto b
	}
	e = b + 80
	R = 4
	q = *(*int32)(unsafe.Add(a, uint32(o+R)))
	S = *(*int32)(unsafe.Add(a, uint32(q+R)))
	if S == 20158236 {
		goto w
	}
	aD = Fn2627(m, S, 20158236)
	a = m.M
	if aD == 0 {
		goto x
	}
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(q+8)))
	*(*int64)(unsafe.Add(a, uint32(e))) = a2
e:
	V = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if W == V {
		X = V
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aG
y:
	if X != 0 {
		f = i
		goto b
	}
	if y != 0 {
		goto z
	}
	g = float64(1e-09)
	k = float64(0)
c:
	if base.F64_lt(g, float64(0)) != 0 {
		goto j
	}
	if base.F64_lt(k, float64(0)) != 0 {
		goto j
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+104))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+88))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(ap, aq) != 0 {
		goto k
	}
	if base.F64_ne(an, ao) != 0 {
		goto k
	}
	c = 1
a:
	if c != 0 {
		goto A
	}
	aj = 20150632
B:
	f = aj
b:
	m.G0 = b + 144
	return f
r:
	if l1 == 0 {
		x = l2
		goto i
	}
	if l2 == 2 {
		o = l1
		y = 0
		goto s
	}
	x = l2
	goto i
u:
	h = Fn974(m, p)
	a = m.M
	if h == 0 {
		goto C
	}
	bd = *(*float64)(unsafe.Add(a, uint32(h+16)))
	be = *(*float64)(unsafe.Add(a, uint32(h+8)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
l:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*float64)(unsafe.Add(a, uint32(d))) = be
	goto d
C:
	aA = Fn4117(m)
	a = m.M
	if aA != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(d))) = -4616189618054758400
		goto d
	}
	bf = Fn1341(m, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(d))) = bf
	goto d
x:
	j = Fn974(m, q)
	a = m.M
	if j == 0 {
		goto D
	}
	bg = *(*float64)(unsafe.Add(a, uint32(j+16)))
	bh = *(*float64)(unsafe.Add(a, uint32(j+8)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
m:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bg
	*(*float64)(unsafe.Add(a, uint32(e))) = bh
	goto e
D:
	aE = Fn4117(m)
	a = m.M
	if aE != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = -4616189618054758400
		goto e
	}
	bi = Fn1341(m, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(e))) = bi
	goto e
z:
	r = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if r != 0 {
		goto E
	}
	u = float64(1e-09)
F:
	z = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aK != 20182860 {
		goto G
	}
	bk = *(*float64)(unsafe.Add(a, uint32(z+8)))
	g = u
	k = bk
	goto c
E:
	aH = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aH != 20182860 {
		goto H
	}
	bj = *(*float64)(unsafe.Add(a, uint32(r+8)))
	t = bj
n:
	if y == 1 {
		g = t
		k = float64(0)
		goto c
	}
	u = t
	goto F
H:
	ak = Fn1341(m, r)
	a = m.M
	if base.F64_ne(ak, float64(-1)) != 0 {
		t = ak
		goto n
	}
	Y = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if Z == Y {
		aa = Y
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aJ
I:
	if aa != 0 {
		f = i
		goto b
	}
	t = float64(-1)
	goto n
G:
	al = float64(-1)
	am = Fn1341(m, z)
	a = m.M
	if base.F64_eq(am, al) == 0 {
		g = u
		k = am
		goto c
	}
	ab = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if ac == ab {
		ad = ab
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aM
J:
	if ad != 0 {
		f = i
		goto b
	}
	g = u
	k = al
	goto c
j:
	C = 0
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aW, 16908415)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if ah == C {
		ai = C
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = aY
K:
	if ai != 0 {
		f = C
		goto b
	}
	c = -1
	goto a
k:
	s = 0
	if base.F64_eq(base.F64_abs(ap), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = s
		goto a
	}
	if base.F64_eq(base.F64_abs(aq), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = s
		goto a
	}
	if base.F64_eq(base.F64_abs(an), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = s
		goto a
	}
	if base.F64_eq(base.F64_abs(ao), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = s
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	ae = b + 128
	af = b + 64
	ag = b + 48
	bl = *(*float64)(unsafe.Add(a, uint32(af)))
	bm = *(*float64)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_sub(bl, bm)
	bn = *(*float64)(unsafe.Add(a, uint32(af)+8))
	bo = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	*(*float64)(unsafe.Add(a, uint32(ae)+8)) = base.F64_sub(bn, bo)
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	A = b + 32
	D = *(*float64)(unsafe.Add(a, uint32(A)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(D)<<1) {
		goto L
	}
	ar = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if uint64(base.I64_reinterpret_f64(ar)<<1) < 18437736874454810624 {
		goto M
	}
L:
	if base.F64_ne(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aN
	l = math.Float64frombits(uint64(0x7ff0000000000000))
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	B = b + 16
	F = *(*float64)(unsafe.Add(a, uint32(B)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto O
	}
	at = *(*float64)(unsafe.Add(a, uint32(B)+8))
	if uint64(base.I64_reinterpret_f64(at)<<1) < 18437736874454810624 {
		goto P
	}
O:
	if base.F64_ne(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Q
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aQ
	v = math.Float64frombits(uint64(0x7ff0000000000000))
g:
	if base.F64_le(l, base.F64_mul(g, v)) == 0 {
		goto R
	}
	c = 1
	goto a
o:
	l = as
	goto f
M:
	E = Fn12582(m, D, ar)
	a = m.M
	if uint64(base.I64_reinterpret_f64(E)<<1) < 18437736874454810624 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 68
	l = E
	goto f
N:
	bp = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if base.F64_ne(base.F64_abs(bp), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		as = math.Float64frombits(uint64(0x7ff8000000000000))
		goto o
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aO
	l = math.Float64frombits(uint64(0x7ff0000000000000))
	goto f
S:
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aP
	as = E
	goto o
R:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(H)<<1) {
		goto T
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if uint64(base.I64_reinterpret_f64(av)<<1) < 18437736874454810624 {
		goto U
	}
T:
	if base.F64_ne(base.F64_abs(H), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto V
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aT
	w = math.Float64frombits(uint64(0x7ff0000000000000))
h:
	if base.F64_le(l, base.F64_mul(g, w)) != 0 {
		c = 1
		goto a
	}
	c = base.F64_le(l, k)
	goto a
p:
	v = au
	goto g
P:
	G = Fn12582(m, F, at)
	a = m.M
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 68
	v = G
	goto g
Q:
	bq = *(*float64)(unsafe.Add(a, uint32(B)+8))
	if base.F64_ne(base.F64_abs(bq), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		au = math.Float64frombits(uint64(0x7ff8000000000000))
		goto p
	}
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aR
	v = math.Float64frombits(uint64(0x7ff0000000000000))
	goto g
W:
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aS
	au = G
	goto p
q:
	w = aw
	goto h
U:
	I = Fn12582(m, H, av)
	a = m.M
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 68
	w = I
	goto h
V:
	br = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(base.F64_abs(br), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aw = math.Float64frombits(uint64(0x7ff8000000000000))
		goto q
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aU
	w = math.Float64frombits(uint64(0x7ff0000000000000))
	goto h
X:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aV
	aw = I
	goto q
A:
	aj = 20150616
	goto B
}
func Fn6017(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var bx, aw, ax, by, ay, O, az, aA, aB, P, aC, bz, bA, aa, aD, aE int32
	var Q, C, R, bB, aF, S, ab, aG, aH, T, D, U, bC int32
	var aI, aJ, aK, aL, e, f, aM, q, r, s, g, aN, aO, h, i, ac float64
	var aP, aQ, aR, aS, E, ad, aT, F, ae, aU, V, bD, aV, aW, bE, bF float64
	var t, u, v, j, aX, aY, k, l, af, aZ, a0, a1, a2, G, ag, a3 float64
	var H, ah, a4, W, bG, bH, bI, bJ, I, bK, ai, c, w, x, y, n float64
	var a5, a6, o, p, aj, a7, a8, a9, ba, J, ak, bb, K, al, bc, z float64
	var am, an, b, X, bd, be, bf, A, bg, bh, ao, bi, ap, B, bj, Y float64
	var bk, bL, Z, bM, bN, bO, L, bP, aq, d float64
	var bQ, bR, ar, bl, bm, bn, as, bo, bp, bq, br, at, au, bs, bt, bu int64
	var N, bv, bw, av int64
	_, _, _ = bz, bA, bB
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto w
	}
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto x
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = bx
	aI = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto y
	}
	if base.F64_eq(aI, float64(1)) != 0 {
		goto z
	}
	aw = 1
A:
	O = aw
c:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l2)<<1) {
		goto B
	}
	aK = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto C
	}
	if base.F64_eq(aK, float64(1)) != 0 {
		goto D
	}
	az = 1
E:
	P = az
d:
	aC = O*112 + 17580064 + P<<4
	bQ = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	return
x:
	e = base.F64_abs(l2)
	f = base.F64_abs(l1)
	if base.F64_gt(f, float64(4.4942328371557893e+307)) != 0 {
		goto F
	}
	if base.F64_gt(e, float64(4.4942328371557893e+307)) == 0 {
		goto G
	}
F:
	aM = float64(0.5)
	q = base.F64_abs(base.F64_mul(f, aM))
	r = base.F64_abs(base.F64_mul(e, aM))
	bz = base.B2i32(uint64(base.I64_reinterpret_f64(q)) < uint64(base.I64_reinterpret_f64(r)))
	if uint64(base.I64_reinterpret_f64(q)) < uint64(base.I64_reinterpret_f64(r)) {
		goto H
	}
	s = r
I:
	ar = base.I64_reinterpret_f64(s)
	bl = int64(uint64(ar) >> 52)
	if bl == 2047 {
		aU = s
		goto j
	}
	if uint64(base.I64_reinterpret_f64(q)) < uint64(base.I64_reinterpret_f64(r)) {
		goto J
	}
	g = q
K:
	if base.B2i32(ar == 0) == 0 {
		goto L
	}
	V = g
e:
	bD = Fn12586(m, V)
	a = m.M
	Z = base.F64_add(bD, float64(0.6931471805599453))
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = Z
	if base.F64_eq(l1, l1)&base.F64_eq(l2, l2) != 0 {
		goto M
	}
	d = base.F64_add(l2, l1)
a:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = d
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = bC
	return
w:
	by = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = by
	if base.F64_eq(l1, l1) != 0 {
		goto N
	}
	O = 6
	goto c
y:
	if base.F64_eq(aI, float64(1)) != 0 {
		goto O
	}
	ax = 2
P:
	O = ax
	goto c
z:
	aw = 4
	goto A
O:
	ax = 3
	goto P
N:
	aJ = float64(1)
	if base.F64_eq(base.F64_copysign(aJ, l1), aJ) != 0 {
		goto Q
	}
	ay = 0
R:
	O = ay
	goto c
Q:
	ay = 5
	goto R
B:
	if base.F64_eq(l2, l2) != 0 {
		goto S
	}
	P = 6
	goto d
C:
	if base.F64_eq(aK, float64(1)) != 0 {
		goto T
	}
	aA = 2
U:
	P = aA
	goto d
D:
	az = 4
	goto E
T:
	aA = 3
	goto U
S:
	aL = float64(1)
	if base.F64_eq(base.F64_copysign(aL, l2), aL) != 0 {
		goto V
	}
	aB = 0
W:
	P = aB
	goto d
V:
	aB = 5
	goto W
G:
	if base.F64_lt(f, float64(2.2250738585072014e-308)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.2250738585072014e-308)) == 0 {
		goto k
	}
	aV = float64(0)
	if base.F64_gt(l1, aV)|base.F64_lt(l1, aV) != 0 {
		goto X
	}
	aW = float64(0)
	if base.F64_gt(l2, aW)|base.F64_lt(l2, aW) != 1 {
		goto Y
	}
X:
	bE = Fn12596(m, f, 53)
	a = m.M
	bF = Fn12596(m, e, 53)
	a = m.M
	t = base.F64_abs(bE)
	u = base.F64_abs(bF)
	bA = base.B2i32(uint64(base.I64_reinterpret_f64(t)) < uint64(base.I64_reinterpret_f64(u)))
	if uint64(base.I64_reinterpret_f64(t)) < uint64(base.I64_reinterpret_f64(u)) {
		goto Z
	}
	v = u
aa:
	as = base.I64_reinterpret_f64(v)
	bo = int64(uint64(as) >> 52)
	if bo == 2047 {
		a4 = v
		goto l
	}
	if uint64(base.I64_reinterpret_f64(t)) < uint64(base.I64_reinterpret_f64(u)) {
		goto ab
	}
	j = t
ac:
	if base.B2i32(as == 0) == 0 {
		goto ad
	}
	W = j
g:
	bG = Fn12586(m, W)
	a = m.M
	Z = base.F64_add(bG, float64(-36.7368005696771))
	goto f
j:
	V = aU
	goto e
H:
	s = q
	goto I
J:
	g = r
	goto K
L:
	bm = base.I64_reinterpret_f64(g)
	bn = int64(uint64(bm) >> 52)
	if bn == 2047 {
		V = g
		goto e
	}
	if !(base.I32_wrap_i64(bn)-base.I32_wrap_i64(bl) < 65) {
		V = base.F64_add(q, r)
		goto e
	}
	if uint64(bm) < 6908521828386340864 {
		goto ae
	}
	aN = float64(1.90109156629516e-211)
	h = base.F64_mul(s, aN)
	i = base.F64_mul(g, aN)
	ac = float64(5.260135901548374e+210)
m:
	aP = base.F64_mul(i, i)
	aQ = base.F64_mul(h, h)
	aR = float64(1.34217729e+08)
	aS = base.F64_mul(h, aR)
	E = base.F64_add(aS, base.F64_sub(h, aS))
	ad = base.F64_sub(h, E)
	aT = base.F64_mul(i, aR)
	F = base.F64_add(aT, base.F64_sub(i, aT))
	ae = base.F64_sub(i, F)
	aU = base.F64_mul(ac, base.F64_sqrt(base.F64_add(aP, base.F64_add(aQ, base.F64_add(base.F64_add(base.F64_mul(ad, ad), base.F64_add(base.F64_mul(base.F64_add(E, E), ad), base.F64_sub(base.F64_mul(E, E), aQ))), base.F64_add(base.F64_mul(ae, ae), base.F64_add(base.F64_mul(base.F64_add(F, F), ae), base.F64_sub(base.F64_mul(F, F), aP))))))))
	goto j
ae:
	if 2580562586483294207 < uint64(ar) {
		h = s
		i = g
		ac = float64(1)
		goto m
	}
	aO = float64(5.260135901548374e+210)
	h = base.F64_mul(s, aO)
	i = base.F64_mul(g, aO)
	ac = float64(1.90109156629516e-211)
	goto m
k:
	w = base.F64_abs(f)
	x = base.F64_abs(e)
	bB = base.B2i32(uint64(base.I64_reinterpret_f64(w)) < uint64(base.I64_reinterpret_f64(x)))
	if uint64(base.I64_reinterpret_f64(w)) < uint64(base.I64_reinterpret_f64(x)) {
		goto af
	}
	y = x
ag:
	au = base.I64_reinterpret_f64(y)
	bs = int64(uint64(au) >> 52)
	if bs == 2047 {
		bc = y
		goto n
	}
	if uint64(base.I64_reinterpret_f64(w)) < uint64(base.I64_reinterpret_f64(x)) {
		goto ah
	}
	n = w
ai:
	if base.B2i32(au == 0) == 0 {
		goto aj
	}
	z = n
h:
	if base.F64_ge(z, float64(0.71)) == 0 {
		goto o
	}
	if base.F64_le(z, float64(1.73)) == 0 {
		goto o
	}
	aF = base.F64_gt(f, e)
	if aF != 0 {
		goto ak
	}
	am = e
al:
	if aF != 0 {
		goto am
	}
	an = f
an:
	b = base.F64_add(base.F64_mul(base.F64_add(am, float64(-1)), base.F64_add(am, float64(1))), base.F64_mul(an, an))
	if base.F64_eq(b, float64(0)) != 0 {
		bk = b
		goto ao
	}
	N = base.I64_reinterpret_f64(b)
	if 4601133429810003967 < N {
		goto ap
	}
	if uint64(N) < 13830554455654793216 {
		goto aq
	}
	if base.F64_eq(b, float64(-1)) != 0 {
		bj = math.Float64frombits(uint64(0xfff0000000000000))
		goto p
	}
	Y = base.F64_div(base.F64_sub(b, b), float64(0))
i:
	bk = Y
ao:
	Z = base.F64_mul(bk, float64(0.5))
	goto f
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	*(*int32)(unsafe.Add(a, _consts[131])) = 18
	if base.F64_eq(l1, l1)&base.F64_eq(l2, l2) != 0 {
		goto ar
	}
	c = base.F64_add(l2, l1)
b:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = c
	return
l:
	W = a4
	goto g
Z:
	v = t
	goto aa
ab:
	j = u
	goto ac
ad:
	bp = base.I64_reinterpret_f64(j)
	bq = int64(uint64(bp) >> 52)
	if bq == 2047 {
		W = j
		goto g
	}
	if !(base.I32_wrap_i64(bq)-base.I32_wrap_i64(bo) < 65) {
		W = base.F64_add(t, u)
		goto g
	}
	if uint64(bp) < 6908521828386340864 {
		goto as
	}
	aX = float64(1.90109156629516e-211)
	k = base.F64_mul(v, aX)
	l = base.F64_mul(j, aX)
	af = float64(5.260135901548374e+210)
q:
	aZ = base.F64_mul(l, l)
	a0 = base.F64_mul(k, k)
	a1 = float64(1.34217729e+08)
	a2 = base.F64_mul(k, a1)
	G = base.F64_add(a2, base.F64_sub(k, a2))
	ag = base.F64_sub(k, G)
	a3 = base.F64_mul(l, a1)
	H = base.F64_add(a3, base.F64_sub(l, a3))
	ah = base.F64_sub(l, H)
	a4 = base.F64_mul(af, base.F64_sqrt(base.F64_add(aZ, base.F64_add(a0, base.F64_add(base.F64_add(base.F64_mul(ag, ag), base.F64_add(base.F64_mul(base.F64_add(G, G), ag), base.F64_sub(base.F64_mul(G, G), a0))), base.F64_add(base.F64_mul(ah, ah), base.F64_add(base.F64_mul(base.F64_add(H, H), ah), base.F64_sub(base.F64_mul(H, H), aZ))))))))
	goto l
as:
	if 2580562586483294207 < uint64(as) {
		k = v
		l = j
		af = float64(1)
		goto q
	}
	aY = float64(5.260135901548374e+210)
	k = base.F64_mul(v, aY)
	l = base.F64_mul(j, aY)
	af = float64(1.90109156629516e-211)
	goto q
ar:
	br = base.I64_reinterpret_f64(l1)
	aa = base.I32_wrap_i64(int64(uint64(br) >> 32))
	aD = base.I32_wrap_i64(br)
	if aa+-1072693248|aD == 0 {
		bH = Fn12557(m, l2)
		a = m.M
		c = bH
		goto b
	}
	aE = int32(uint32(aa)>>30) & 2
	at = base.I64_reinterpret_f64(l2)
	Q = aE | base.I32_wrap_i64(int64(uint64(at)>>63))
	C = base.I32_wrap_i64(int64(uint64(at)>>32)) & 2147483647
	if C|base.I32_wrap_i64(at) != 0 {
		goto at
	}
	switch Q {
	default:
		ai = l2
	case 2:
		goto au
	case 3:
		goto av
	}
r:
	c = ai
	goto b
aw:
	bK = *(*float64)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[132])))
	ai = bK
	goto r
ax:
	if C == 2146435072 {
		goto ay
	}
	if uint32(C) <= uint32(R+67108864) {
		goto az
	}
ay:
	c = base.F64_copysign(float64(1.5707963267948966), l2)
	goto b
av:
	c = float64(-3.141592653589793)
	goto b
au:
	c = float64(3.141592653589793)
	goto b
at:
	R = aa & 2147483647
	if R|aD == 0 {
		c = base.F64_copysign(float64(1.5707963267948966), l2)
		goto b
	}
	if R != 2146435072 {
		goto ax
	}
	if C != 2146435072 {
		goto aw
	}
	bI = *(*float64)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[133])))
	c = bI
	goto b
az:
	if aE == 0 {
		goto aA
	}
	if uint32(C+67108864) < uint32(R) {
		I = float64(0)
		goto aB
	}
aA:
	bJ = Fn12557(m, base.F64_abs(base.F64_div(l2, l1)))
	a = m.M
	I = bJ
aB:
	switch Q {
	default:
		ai = I
		goto r
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
	}
	c = base.F64_add(base.F64_add(I, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
aD:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(I, float64(-1.2246467991473532e-16)))
	goto b
aC:
	c = base.F64_neg(I)
	goto b
o:
	bL = Fn12586(m, z)
	a = m.M
	Z = bL
	goto f
n:
	z = bc
	goto h
af:
	y = w
	goto ag
ah:
	n = x
	goto ai
aj:
	bt = base.I64_reinterpret_f64(n)
	bu = int64(uint64(bt) >> 52)
	if bu == 2047 {
		z = n
		goto h
	}
	if !(base.I32_wrap_i64(bu)-base.I32_wrap_i64(bs) < 65) {
		z = base.F64_add(w, x)
		goto h
	}
	if uint64(bt) < 6908521828386340864 {
		goto aE
	}
	a5 = float64(1.90109156629516e-211)
	o = base.F64_mul(y, a5)
	p = base.F64_mul(n, a5)
	aj = float64(5.260135901548374e+210)
s:
	a7 = base.F64_mul(p, p)
	a8 = base.F64_mul(o, o)
	a9 = float64(1.34217729e+08)
	ba = base.F64_mul(o, a9)
	J = base.F64_add(ba, base.F64_sub(o, ba))
	ak = base.F64_sub(o, J)
	bb = base.F64_mul(p, a9)
	K = base.F64_add(bb, base.F64_sub(p, bb))
	al = base.F64_sub(p, K)
	bc = base.F64_mul(aj, base.F64_sqrt(base.F64_add(a7, base.F64_add(a8, base.F64_add(base.F64_add(base.F64_mul(ak, ak), base.F64_add(base.F64_mul(base.F64_add(J, J), ak), base.F64_sub(base.F64_mul(J, J), a8))), base.F64_add(base.F64_mul(al, al), base.F64_add(base.F64_mul(base.F64_add(K, K), al), base.F64_sub(base.F64_mul(K, K), a7))))))))
	goto n
aE:
	if 2580562586483294207 < uint64(au) {
		o = y
		p = n
		aj = float64(1)
		goto s
	}
	a6 = float64(5.260135901548374e+210)
	o = base.F64_mul(y, a6)
	p = base.F64_mul(n, a6)
	aj = float64(1.90109156629516e-211)
	goto s
ak:
	am = f
	goto al
am:
	an = e
	goto an
p:
	Y = bj
	goto i
t:
	ao = base.F64_div(A, base.F64_add(A, float64(2)))
	bi = base.F64_mul(A, base.F64_mul(A, float64(0.5)))
	ap = base.F64_mul(ao, ao)
	B = base.F64_mul(ap, ap)
	bj = base.F64_add(base.F64_mul(bg, float64(0.6931471803691238)), base.F64_add(A, base.F64_sub(base.F64_add(base.F64_mul(ao, base.F64_add(bi, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(ap, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), bh), bi)))
	goto p
u:
	X = base.F64_add(b, float64(1))
	bv = base.I64_reinterpret_f64(X)
	S = base.I32_wrap_i64(int64(uint64(bv)>>32)) + 614242
	if 1129316351 < uint32(S) {
		be = float64(0)
		goto aF
	}
	if 1074790399 < uint32(S) {
		goto aG
	}
	bd = base.F64_sub(b, base.F64_add(X, float64(-1)))
aH:
	be = base.F64_div(bd, X)
aF:
	bf = base.F64_convert_i32_s(int32(uint32(S)>>20) + -1023)
	A = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(S&1048575+1072079006)<<32|bv&4294967295), float64(-1))
	bg = bf
	bh = base.F64_add(base.F64_mul(bf, float64(1.9082149292705877e-10)), be)
	goto t
ap:
	if uint64(N) <= 9218868437227405311 {
		goto u
	}
	Y = b
	goto i
aq:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(N)>>31)))) {
		Y = b
		goto i
	}
	if 13822319959671308288 <= uint64(N) {
		goto u
	}
	A = b
	bg = float64(0)
	bh = float64(0)
	goto t
aG:
	bd = base.F64_add(base.F64_sub(b, X), float64(1))
	goto aH
M:
	bw = base.I64_reinterpret_f64(l1)
	ab = base.I32_wrap_i64(int64(uint64(bw) >> 32))
	aG = base.I32_wrap_i64(bw)
	if ab+-1072693248|aG == 0 {
		bM = Fn12557(m, l2)
		a = m.M
		d = bM
		goto a
	}
	aH = int32(uint32(ab)>>30) & 2
	av = base.I64_reinterpret_f64(l2)
	T = aH | base.I32_wrap_i64(int64(uint64(av)>>63))
	D = base.I32_wrap_i64(int64(uint64(av)>>32)) & 2147483647
	if D|base.I32_wrap_i64(av) != 0 {
		goto aI
	}
	switch T {
	default:
		aq = l2
	case 2:
		goto aJ
	case 3:
		goto aK
	}
v:
	d = aq
	goto a
aL:
	bP = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[132])))
	aq = bP
	goto v
aM:
	if D == 2146435072 {
		goto aN
	}
	if uint32(D) <= uint32(U+67108864) {
		goto aO
	}
aN:
	d = base.F64_copysign(float64(1.5707963267948966), l2)
	goto a
aK:
	d = float64(-3.141592653589793)
	goto a
aJ:
	d = float64(3.141592653589793)
	goto a
aI:
	U = ab & 2147483647
	if U|aG == 0 {
		d = base.F64_copysign(float64(1.5707963267948966), l2)
		goto a
	}
	if U != 2146435072 {
		goto aM
	}
	if D != 2146435072 {
		goto aL
	}
	bN = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[133])))
	d = bN
	goto a
aO:
	if aH == 0 {
		goto aP
	}
	if uint32(D+67108864) < uint32(U) {
		L = float64(0)
		goto aQ
	}
aP:
	bO = Fn12557(m, base.F64_abs(base.F64_div(l2, l1)))
	a = m.M
	L = bO
aQ:
	switch T {
	default:
		aq = L
		goto v
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
	}
	d = base.F64_add(base.F64_add(L, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
aS:
	d = base.F64_sub(float64(3.141592653589793), base.F64_add(L, float64(-1.2246467991473532e-16)))
	goto a
aR:
	d = base.F64_neg(L)
	goto a
}
func Fn6023(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var O, ak, al, aJ, aK, P, Q, R, S int64
	var am, aL, s, t, aM, aN, aO, aP, b, an, aQ, u, v, aR, aS, aT float64
	var aU, e, aV, w, x, aW, aX, aY, aZ, f, ao, ap, aq, ar, y, z float64
	var T, as, at, au, a0, av, U, a1, A, B, a2, a3, a4, a5, g, C float64
	var V, c, a6, aw, W, a7, D, E, a8, a9, ba, bb, h, bc, F, G float64
	var bd, be, bf, bg, i, H, X, ax, ay, az, bh, aA, Y, bi, I, J float64
	var bj, bk, bl, bm, j, K, Z, d, bn, aB, aa, ab, ac float64
	var bo, k, ad, bp, bq, l, ae, br, bs, n, af, bt, aC, aD, aE, L int32
	var aF, aG, aH, N, aI, bu, bv, o, ag, bw, bx, p, ah, by, bz, q int32
	var ai, bA, bB, r, aj, bC, bD int32
	O = base.I64_reinterpret_f64(l2)
	am = base.F64_abs(l1)
	ak = base.I64_reinterpret_f64(l1)
	if 18437736874454810623 < uint64(ak<<1) {
		goto u
	}
	if uint64(O<<1) <= 18437736874454810623 {
		goto v
	}
u:
	if base.F64_ne(am, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	al = O & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(al+-1))&base.B2i32(9214364837600034815 < uint64(al+-4503599627370496)) != 0 {
		goto j
	}
	bo = m.G0
	k = bo - 16
	m.G0 = k
	ad = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ad) {
		goto w
	}
	if uint32(ad) < 1044816030 {
		b = float64(1)
		goto a
	}
	aL = Fn12561(m, l2, float64(0))
	a = m.M
	b = aL
a:
	m.G0 = k + 16
	if base.F64_gt(l1, float64(0)) == 0 {
		goto x
	}
	an = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(an, b)
	bq = m.G0
	l = bq - 16
	m.G0 = l
	ae = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ae) {
		goto y
	}
	if uint32(ae) < 1045430272 {
		e = l2
		goto b
	}
	aQ = Fn12564(m, l2, float64(0), 0)
	a = m.M
	e = aQ
b:
	m.G0 = l + 16
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_copysign(an, e)
k:
	if base.F64_ne(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto l
	}
	if base.F64_ne(l1, l1) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 18
	return
v:
	if base.F64_gt(am, float64(708.3964185322641)) == 0 {
		goto z
	}
	y = base.F64_sub(l1, base.F64_copysign(float64(1), l1))
	z = base.F64_abs(y)
	P = base.I64_reinterpret_f64(z)
	if 4604418530035630079 < uint64(P) {
		goto A
	}
	if uint64(P) < 4490088828488384512 {
		av = float64(1)
		goto m
	}
	T = Fn12578(m, z)
	a = m.M
	as = float64(1)
	at = base.F64_add(T, as)
	U = base.F64_add(base.F64_div(base.F64_mul(T, T), base.F64_add(at, at)), as)
n:
	bv = m.G0
	o = bv - 16
	m.G0 = o
	ag = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ag) {
		goto B
	}
	if uint32(ag) < 1045430272 {
		g = l2
		goto c
	}
	a1 = Fn12564(m, l2, float64(0), 0)
	a = m.M
	g = a1
c:
	m.G0 = o + 16
	C = base.F64_copysign(float64(0.5), y)
	V = base.F64_abs(y)
	Q = base.I64_reinterpret_f64(V)
	if 4649454526309335039 < uint64(Q) {
		goto C
	}
	c = Fn12578(m, V)
	a = m.M
	if 4607182418800017407 < uint64(Q) {
		goto D
	}
	if uint64(Q) < 4490088828488384512 {
		aw = y
		goto o
	}
	W = base.F64_mul(C, base.F64_sub(base.F64_add(c, c), base.F64_div(base.F64_mul(c, c), base.F64_add(c, float64(1)))))
p:
	bx = m.G0
	p = bx - 16
	m.G0 = p
	ah = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ah) {
		goto E
	}
	if uint32(ah) < 1044816030 {
		h = float64(1)
		goto d
	}
	a7 = Fn12561(m, l2, float64(0))
	a = m.M
	h = a7
d:
	m.G0 = p + 16
	ab = base.F64_mul(base.F64_mul(W, h), float64(2.718281828459045))
	ac = base.F64_mul(base.F64_mul(U, g), float64(2.718281828459045))
F:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*float64)(unsafe.Add(a, uint32(l0))) = ab
	if base.F64_eq(base.F64_abs(ab), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto G
	}
	if base.F64_ne(base.F64_abs(ac), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, _consts[131])) = 68
	return
j:
	if 18437736874454810623 < uint64(ak<<1) {
		goto I
	}
	ao = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto J
	}
	if base.F64_eq(ao, float64(1)) != 0 {
		goto K
	}
	aC = 1
L:
	L = aC
h:
	if 18437736874454810623 < uint64(O<<1) {
		goto M
	}
	aq = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto N
	}
	if base.F64_eq(aq, float64(1)) != 0 {
		goto O
	}
	aF = 1
P:
	N = aF
i:
	aI = L*112 + 17581632 + N<<4
	aJ = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto k
w:
	if !(uint32(ad) < 2146435072) {
		b = base.F64_sub(l2, l2)
		goto a
	}
	bp = Fn12563(m, l2, k)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(k)+8))
	t = *(*float64)(unsafe.Add(a, uint32(k)))
	switch bp & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	aM = Fn12561(m, t, s)
	a = m.M
	b = aM
	goto a
S:
	aP = Fn12564(m, t, s, 1)
	a = m.M
	b = aP
	goto a
R:
	aO = Fn12561(m, t, s)
	a = m.M
	b = base.F64_neg(aO)
	goto a
Q:
	aN = Fn12564(m, t, s, 1)
	a = m.M
	b = base.F64_neg(aN)
	goto a
x:
	bs = m.G0
	n = bs - 16
	m.G0 = n
	af = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(af) {
		goto T
	}
	if uint32(af) < 1045430272 {
		f = l2
		goto e
	}
	aV = Fn12564(m, l2, float64(0), 0)
	a = m.M
	f = aV
e:
	m.G0 = n + 16
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), f)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), base.F64_neg(b))
	goto k
y:
	if !(uint32(ae) < 2146435072) {
		e = base.F64_sub(l2, l2)
		goto b
	}
	br = Fn12563(m, l2, l)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(l)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l)))
	switch br & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	aR = Fn12564(m, v, u, 1)
	a = m.M
	e = aR
	goto b
W:
	aU = Fn12561(m, v, u)
	a = m.M
	e = base.F64_neg(aU)
	goto b
V:
	aT = Fn12564(m, v, u, 1)
	a = m.M
	e = base.F64_neg(aT)
	goto b
U:
	aS = Fn12561(m, v, u)
	a = m.M
	e = aS
	goto b
T:
	if !(uint32(af) < 2146435072) {
		f = base.F64_sub(l2, l2)
		goto e
	}
	bt = Fn12563(m, l2, n)
	a = m.M
	w = *(*float64)(unsafe.Add(a, uint32(n)+8))
	x = *(*float64)(unsafe.Add(a, uint32(n)))
	switch bt & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	aW = Fn12564(m, x, w, 1)
	a = m.M
	f = aW
	goto e
Z:
	aZ = Fn12561(m, x, w)
	a = m.M
	f = base.F64_neg(aZ)
	goto e
Y:
	aY = Fn12564(m, x, w, 1)
	a = m.M
	f = base.F64_neg(aY)
	goto e
X:
	aX = Fn12561(m, x, w)
	a = m.M
	f = aX
	goto e
I:
	if base.F64_eq(l1, l1) != 0 {
		goto aa
	}
	L = 6
	goto h
J:
	if base.F64_eq(ao, float64(1)) != 0 {
		goto ab
	}
	aD = 2
ac:
	L = aD
	goto h
K:
	aC = 4
	goto L
ab:
	aD = 3
	goto ac
aa:
	ap = float64(1)
	if base.F64_eq(base.F64_copysign(ap, l1), ap) != 0 {
		goto ad
	}
	aE = 0
ae:
	L = aE
	goto h
ad:
	aE = 5
	goto ae
M:
	if base.F64_eq(l2, l2) != 0 {
		goto af
	}
	N = 6
	goto i
N:
	if base.F64_eq(aq, float64(1)) != 0 {
		goto ag
	}
	aG = 2
ah:
	N = aG
	goto i
O:
	aF = 4
	goto P
ag:
	aG = 3
	goto ah
af:
	ar = float64(1)
	if base.F64_eq(base.F64_copysign(ar, l2), ar) != 0 {
		goto ai
	}
	aH = 0
aj:
	N = aH
	goto i
ai:
	aH = 5
	goto aj
l:
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = bu
	return
z:
	bz = m.G0
	q = bz - 16
	m.G0 = q
	ai = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ai) {
		goto ak
	}
	if uint32(ai) < 1045430272 {
		i = l2
		goto f
	}
	bc = Fn12564(m, l2, float64(0), 0)
	a = m.M
	i = bc
f:
	m.G0 = q + 16
	H = base.F64_abs(l1)
	R = base.I64_reinterpret_f64(H)
	if 4604418530035630079 < uint64(R) {
		goto al
	}
	if uint64(R) < 4490088828488384512 {
		aA = float64(1)
		goto q
	}
	X = Fn12578(m, H)
	a = m.M
	ax = float64(1)
	ay = base.F64_add(X, ax)
	Y = base.F64_add(base.F64_div(base.F64_mul(X, X), base.F64_add(ay, ay)), ax)
r:
	bB = m.G0
	r = bB - 16
	m.G0 = r
	aj = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(aj) {
		goto am
	}
	if uint32(aj) < 1044816030 {
		j = float64(1)
		goto g
	}
	bi = Fn12561(m, l2, float64(0))
	a = m.M
	j = bi
g:
	m.G0 = r + 16
	K = base.F64_copysign(float64(0.5), l1)
	Z = base.F64_abs(l1)
	S = base.I64_reinterpret_f64(Z)
	if 4649454526309335039 < uint64(S) {
		goto an
	}
	d = Fn12578(m, Z)
	a = m.M
	if 4607182418800017407 < uint64(S) {
		goto ao
	}
	if uint64(S) < 4490088828488384512 {
		aB = l1
		goto s
	}
	aa = base.F64_mul(K, base.F64_sub(base.F64_add(d, d), base.F64_div(base.F64_mul(d, d), base.F64_add(d, float64(1)))))
t:
	ab = base.F64_mul(j, aa)
	ac = base.F64_mul(i, Y)
	goto F
m:
	U = av
	goto n
A:
	if !(4649454526309335039 < uint64(P)) {
		au = Fn12574(m, z)
		a = m.M
		U = base.F64_mul(base.F64_add(au, base.F64_div(float64(1), au)), float64(0.5))
		goto n
	}
	a0 = Fn12566(m, z)
	a = m.M
	av = a0
	goto m
B:
	if !(uint32(ag) < 2146435072) {
		g = base.F64_sub(l2, l2)
		goto c
	}
	bw = Fn12563(m, l2, o)
	a = m.M
	A = *(*float64)(unsafe.Add(a, uint32(o)+8))
	B = *(*float64)(unsafe.Add(a, uint32(o)))
	switch bw & 3 {
	default:
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	}
	a2 = Fn12564(m, B, A, 1)
	a = m.M
	g = a2
	goto c
ar:
	a5 = Fn12561(m, B, A)
	a = m.M
	g = base.F64_neg(a5)
	goto c
aq:
	a4 = Fn12564(m, B, A, 1)
	a = m.M
	g = base.F64_neg(a4)
	goto c
ap:
	a3 = Fn12561(m, B, A)
	a = m.M
	g = a3
	goto c
o:
	W = aw
	goto p
C:
	a6 = Fn12566(m, V)
	a = m.M
	aw = base.F64_mul(base.F64_add(C, C), a6)
	goto o
D:
	W = base.F64_mul(C, base.F64_add(c, base.F64_div(c, base.F64_add(c, float64(1)))))
	goto p
E:
	if !(uint32(ah) < 2146435072) {
		h = base.F64_sub(l2, l2)
		goto d
	}
	by = Fn12563(m, l2, p)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(p)+8))
	E = *(*float64)(unsafe.Add(a, uint32(p)))
	switch by & 3 {
	default:
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	}
	a8 = Fn12561(m, E, D)
	a = m.M
	h = a8
	goto d
au:
	bb = Fn12564(m, E, D, 1)
	a = m.M
	h = bb
	goto d
at:
	ba = Fn12561(m, E, D)
	a = m.M
	h = base.F64_neg(ba)
	goto d
as:
	a9 = Fn12564(m, E, D, 1)
	a = m.M
	h = base.F64_neg(a9)
	goto d
ak:
	if !(uint32(ai) < 2146435072) {
		i = base.F64_sub(l2, l2)
		goto f
	}
	bA = Fn12563(m, l2, q)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(q)+8))
	G = *(*float64)(unsafe.Add(a, uint32(q)))
	switch bA & 3 {
	default:
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	}
	bd = Fn12564(m, G, F, 1)
	a = m.M
	i = bd
	goto f
ax:
	bg = Fn12561(m, G, F)
	a = m.M
	i = base.F64_neg(bg)
	goto f
aw:
	bf = Fn12564(m, G, F, 1)
	a = m.M
	i = base.F64_neg(bf)
	goto f
av:
	be = Fn12561(m, G, F)
	a = m.M
	i = be
	goto f
q:
	Y = aA
	goto r
al:
	if !(4649454526309335039 < uint64(R)) {
		az = Fn12574(m, H)
		a = m.M
		Y = base.F64_mul(base.F64_add(az, base.F64_div(float64(1), az)), float64(0.5))
		goto r
	}
	bh = Fn12566(m, H)
	a = m.M
	aA = bh
	goto q
am:
	if !(uint32(aj) < 2146435072) {
		j = base.F64_sub(l2, l2)
		goto g
	}
	bC = Fn12563(m, l2, r)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(r)+8))
	J = *(*float64)(unsafe.Add(a, uint32(r)))
	switch bC & 3 {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	}
	bj = Fn12561(m, J, I)
	a = m.M
	j = bj
	goto g
aA:
	bm = Fn12564(m, J, I, 1)
	a = m.M
	j = bm
	goto g
az:
	bl = Fn12561(m, J, I)
	a = m.M
	j = base.F64_neg(bl)
	goto g
ay:
	bk = Fn12564(m, J, I, 1)
	a = m.M
	j = base.F64_neg(bk)
	goto g
s:
	aa = aB
	goto t
an:
	bn = Fn12566(m, Z)
	a = m.M
	aB = base.F64_mul(base.F64_add(K, K), bn)
	goto s
ao:
	aa = base.F64_mul(K, base.F64_add(d, base.F64_div(d, base.F64_add(d, float64(1)))))
	goto t
H:
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = bD
	return
}
func Fn6027(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var E, F, V, aC, aD, G, H, aE, W, r, I int64
	var J, aF, s, t, aG, aH, aI, aJ, b, aK, u, v, aL, aM, aN, aO float64
	var d, X, Y, Z, aa, ab, aP, w, x, aQ, aR, aS, aT, e, aU, y float64
	var z, aV, aW, aX, aY, f, A, aZ, a0, a1, ac, ad, ae, a2, a3, j float64
	var K, a4, a5, a6, a7, a8, af, a9, ag, g, c, ah, ba, ai, aj, i float64
	var L, bb, bc, bd, be, h, N, ak, al, B, O, am, an, ao, bf, ap float64
	var P, aq, ar, as float64
	var bg, k, Q, bh, bi, l, R, bj, at, au, av, C, aw, ax, ay, D int32
	var az, bk, bl, n, S, bm, bn, o, T, bo, p, aA, bp, aB, bq, q int32
	var U, br, bs int32
	_ = bp
	E = base.I64_reinterpret_f64(l2)
	J = base.F64_abs(l1)
	F = base.I64_reinterpret_f64(l1)
	if 18437736874454810623 < uint64(F<<1) {
		goto o
	}
	if uint64(E<<1) <= 18437736874454810623 {
		goto p
	}
o:
	if base.F64_ne(J, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	V = E & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(V+-1))&base.B2i32(9214364837600034815 < uint64(V+-4503599627370496)) != 0 {
		goto j
	}
	bg = m.G0
	k = bg - 16
	m.G0 = k
	Q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(Q) {
		goto q
	}
	if uint32(Q) < 1045430272 {
		b = l2
		goto a
	}
	aF = Fn12564(m, l2, float64(0), 0)
	a = m.M
	b = aF
a:
	m.G0 = k + 16
	bi = m.G0
	l = bi - 16
	m.G0 = l
	R = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(R) {
		goto r
	}
	if uint32(R) < 1044816030 {
		d = float64(1)
		goto b
	}
	aK = Fn12561(m, l2, float64(0))
	a = m.M
	d = aK
b:
	m.G0 = l + 16
	X = base.F64_copysign(float64(0), base.F64_mul(d, base.F64_add(b, b)))
	if base.F64_gt(l1, float64(0)) == 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
k:
	if 18437736874454810623 < uint64(F<<1) {
		goto l
	}
	if base.F64_ne(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 18
	return
p:
	if base.F64_gt(J, float64(708.3964185322641)) == 0 {
		goto t
	}
	bl = m.G0
	n = bl - 16
	m.G0 = n
	S = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(S) {
		goto u
	}
	if uint32(S) < 1045430272 {
		e = l2
		goto c
	}
	aP = Fn12564(m, l2, float64(0), 0)
	a = m.M
	e = aP
c:
	m.G0 = n + 16
	bn = m.G0
	o = bn - 16
	m.G0 = o
	T = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(T) {
		goto v
	}
	if uint32(T) < 1044816030 {
		f = float64(1)
		goto d
	}
	aU = Fn12561(m, l2, float64(0))
	a = m.M
	f = aU
d:
	m.G0 = o + 16
	A = base.F64_mul(J, float64(-2))
	G = base.I64_reinterpret_f64(A)
	p = base.I32_wrap_i64(int64(uint64(G)>>52)) & 2047
	if 63 <= uint32(p+-969) {
		goto w
	}
	aA = p
x:
	bp = 0
	a1 = *(*float64)(unsafe.Add(a, _consts[134]))
	ac = *(*float64)(unsafe.Add(a, _consts[135]))
	ad = base.F64_add(base.F64_mul(A, a1), ac)
	ae = base.F64_sub(ad, ac)
	a2 = *(*float64)(unsafe.Add(a, _consts[136]))
	a3 = *(*float64)(unsafe.Add(a, _consts[137]))
	j = base.F64_add(base.F64_mul(ae, a2), base.F64_add(base.F64_mul(ae, a3), A))
	K = base.F64_mul(j, j)
	a4 = *(*float64)(unsafe.Add(a, _consts[138]))
	a5 = *(*float64)(unsafe.Add(a, _consts[139]))
	a6 = *(*float64)(unsafe.Add(a, _consts[140]))
	a7 = *(*float64)(unsafe.Add(a, _consts[141]))
	H = base.I64_reinterpret_f64(ad)
	aB = base.I32_wrap_i64(H) << 4 & 2032
	a8 = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[142])))
	af = base.F64_add(base.F64_mul(base.F64_mul(K, K), base.F64_add(base.F64_mul(j, a4), a5)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(j, a6), a7)), base.F64_add(a8, j)))
	aE = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[143])))
	W = aE + H<<45
	if aA != 0 {
		goto y
	}
	a9 = Fn12575(m, af, W, H)
	a = m.M
	g = a9
e:
	ar = base.F64_mul(g, base.F64_mul(f, base.F64_mul(e, float64(4))))
	as = base.F64_copysign(float64(1), l1)
z:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*float64)(unsafe.Add(a, uint32(l0))) = as
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = bs
	return
j:
	if 18437736874454810623 < uint64(F<<1) {
		goto A
	}
	Y = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto B
	}
	if base.F64_eq(Y, float64(1)) != 0 {
		goto C
	}
	at = 1
D:
	C = at
g:
	if 18437736874454810623 < uint64(E<<1) {
		goto E
	}
	aa = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto F
	}
	if base.F64_eq(aa, float64(1)) != 0 {
		goto G
	}
	aw = 1
H:
	D = aw
h:
	az = C*112 + 17582416 + D<<4
	aC = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto k
q:
	if !(uint32(Q) < 2146435072) {
		b = base.F64_sub(l2, l2)
		goto a
	}
	bh = Fn12563(m, l2, k)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(k)+8))
	t = *(*float64)(unsafe.Add(a, uint32(k)))
	switch bh & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	aG = Fn12564(m, t, s, 1)
	a = m.M
	b = aG
	goto a
K:
	aJ = Fn12561(m, t, s)
	a = m.M
	b = base.F64_neg(aJ)
	goto a
J:
	aI = Fn12564(m, t, s, 1)
	a = m.M
	b = base.F64_neg(aI)
	goto a
I:
	aH = Fn12561(m, t, s)
	a = m.M
	b = aH
	goto a
r:
	if !(uint32(R) < 2146435072) {
		d = base.F64_sub(l2, l2)
		goto b
	}
	bj = Fn12563(m, l2, l)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(l)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l)))
	switch bj & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	aL = Fn12561(m, v, u)
	a = m.M
	d = aL
	goto b
N:
	aO = Fn12564(m, v, u, 1)
	a = m.M
	d = aO
	goto b
M:
	aN = Fn12561(m, v, u)
	a = m.M
	d = base.F64_neg(aN)
	goto b
L:
	aM = Fn12564(m, v, u, 1)
	a = m.M
	d = base.F64_neg(aM)
	goto b
s:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto k
A:
	if base.F64_eq(l1, l1) != 0 {
		goto O
	}
	C = 6
	goto g
B:
	if base.F64_eq(Y, float64(1)) != 0 {
		goto P
	}
	au = 2
Q:
	C = au
	goto g
C:
	at = 4
	goto D
P:
	au = 3
	goto Q
O:
	Z = float64(1)
	if base.F64_eq(base.F64_copysign(Z, l1), Z) != 0 {
		goto R
	}
	av = 0
S:
	C = av
	goto g
R:
	av = 5
	goto S
E:
	if base.F64_eq(l2, l2) != 0 {
		goto T
	}
	D = 6
	goto h
F:
	if base.F64_eq(aa, float64(1)) != 0 {
		goto U
	}
	ax = 2
V:
	D = ax
	goto h
G:
	aw = 4
	goto H
U:
	ax = 3
	goto V
T:
	ab = float64(1)
	if base.F64_eq(base.F64_copysign(ab, l2), ab) != 0 {
		goto W
	}
	ay = 0
X:
	D = ay
	goto h
W:
	ay = 5
	goto X
l:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = bk
	return
t:
	c = base.F64_abs(l1)
	r = base.I64_reinterpret_f64(c)
	if uint64(r) < 4603122931675955200 {
		goto Y
	}
	if uint64(r) < 4626322721511309312 {
		goto Z
	}
	i = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), c), float64(1))
f:
	if base.I64_reinterpret_f64(l1) < 0 {
		goto aa
	}
	L = i
ab:
	bq = m.G0
	q = bq - 16
	m.G0 = q
	U = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(U) {
		goto ac
	}
	if uint32(U) < 1044381696 {
		h = l2
		goto i
	}
	bb = Fn12599(m, l2, float64(0), 0)
	a = m.M
	h = bb
i:
	m.G0 = q + 16
	N = float64(1)
	ak = base.F64_mul(L, h)
	al = base.F64_add(base.F64_mul(ak, ak), N)
	B = base.F64_abs(l1)
	I = base.I64_reinterpret_f64(B)
	if 4604418530035630079 < uint64(I) {
		goto ad
	}
	if uint64(I) < 4490088828488384512 {
		ap = float64(1)
		goto m
	}
	O = Fn12578(m, B)
	a = m.M
	am = float64(1)
	an = base.F64_add(O, am)
	P = base.F64_add(base.F64_div(base.F64_mul(O, O), base.F64_add(an, an)), am)
n:
	aq = base.F64_div(N, P)
	ar = base.F64_mul(aq, base.F64_mul(aq, base.F64_div(h, al)))
	as = base.F64_div(base.F64_mul(L, base.F64_add(base.F64_mul(h, h), N)), al)
	goto z
u:
	if !(uint32(S) < 2146435072) {
		e = base.F64_sub(l2, l2)
		goto c
	}
	bm = Fn12563(m, l2, n)
	a = m.M
	w = *(*float64)(unsafe.Add(a, uint32(n)+8))
	x = *(*float64)(unsafe.Add(a, uint32(n)))
	switch bm & 3 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	}
	aQ = Fn12564(m, x, w, 1)
	a = m.M
	e = aQ
	goto c
ag:
	aT = Fn12561(m, x, w)
	a = m.M
	e = base.F64_neg(aT)
	goto c
af:
	aS = Fn12564(m, x, w, 1)
	a = m.M
	e = base.F64_neg(aS)
	goto c
ae:
	aR = Fn12561(m, x, w)
	a = m.M
	e = aR
	goto c
v:
	if !(uint32(T) < 2146435072) {
		f = base.F64_sub(l2, l2)
		goto d
	}
	bo = Fn12563(m, l2, o)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(o)+8))
	z = *(*float64)(unsafe.Add(a, uint32(o)))
	switch bo & 3 {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	}
	aV = Fn12561(m, z, y)
	a = m.M
	f = aV
	goto d
aj:
	aY = Fn12564(m, z, y, 1)
	a = m.M
	f = aY
	goto d
ai:
	aX = Fn12561(m, z, y)
	a = m.M
	f = base.F64_neg(aX)
	goto d
ah:
	aW = Fn12564(m, z, y, 1)
	a = m.M
	f = base.F64_neg(aW)
	goto d
w:
	if !(969 <= uint32(p)) {
		g = float64(1)
		goto e
	}
	if uint32(p) < 1033 {
		aA = 0
		goto x
	}
	if G == -4503599627370496 {
		g = float64(0)
		goto e
	}
	if p == 2047 {
		g = base.F64_add(A, float64(1))
		goto e
	}
	if !(-1 < G) {
		aZ = Fn12572(m, 0)
		a = m.M
		g = aZ
		goto e
	}
	a0 = Fn12573(m, 0)
	a = m.M
	g = a0
	goto e
y:
	ag = base.F64_reinterpret_i64(W)
	g = base.F64_add(base.F64_mul(ag, af), ag)
	goto e
Y:
	if uint64(r) < 4598272728187797504 {
		goto ak
	}
	ai = Fn12578(m, base.F64_add(c, c))
	a = m.M
	i = base.F64_div(ai, base.F64_add(ai, float64(2)))
	goto f
Z:
	ah = float64(2)
	ba = Fn12578(m, base.F64_add(c, c))
	a = m.M
	i = base.F64_sub(float64(1), base.F64_div(ah, base.F64_add(ba, ah)))
	goto f
ak:
	if uint64(r) < 4503599627370496 {
		i = c
		goto f
	}
	aj = Fn12578(m, base.F64_mul(c, float64(-2)))
	a = m.M
	i = base.F64_div(base.F64_neg(aj), base.F64_add(aj, float64(2)))
	goto f
aa:
	L = base.F64_neg(i)
	goto ab
ac:
	if !(uint32(U) < 2146435072) {
		h = base.F64_sub(l2, l2)
		goto i
	}
	br = Fn12563(m, l2, q)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(q)))
	bd = *(*float64)(unsafe.Add(a, uint32(q)+8))
	be = Fn12599(m, bc, bd, br&1)
	a = m.M
	h = be
	goto i
m:
	P = ap
	goto n
ad:
	if !(4649454526309335039 < uint64(I)) {
		ao = Fn12574(m, B)
		a = m.M
		P = base.F64_mul(base.F64_add(ao, base.F64_div(float64(1), ao)), float64(0.5))
		goto n
	}
	bf = Fn12566(m, B)
	a = m.M
	ap = bf
	goto m
}
func Fn6093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, aA, w, h, G, p, q, H, l, I, J, K, L, aB, aC int32
	var i, N, O, P, aD, Q, n, x, aE, R, S, r, T, U, s, V int32
	var W, X, t, aF, aG, aH, aI, aJ, aK, Y, aL, Z, aM, aN, aa, aO int32
	var aP, aQ, aR, f, ab, y, ac, ad, aS, aT, ae, af, j, ag, aU, z int32
	var A, aV, aW, ah, aX, g, ai, B, aj, ak, aY, aZ, al, am, k, an int32
	var a0, C, c, ao, D, u, a1, ap, aq, ar, as, at, a2, au, a3, E int32
	var av, e, o, v, aw, ax, a4, a5, ay, F, a6, a7, a8, a9, ba, bb int32
	var d int32
	_, _ = a9, bb
	az = m.G0
	b = az - 64
	m.G0 = b
	if l3 == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	w = aA + l2
c:
	h = 0
	G = Fn4244(m, l1, l2, h, l3, 20450204, h, 1, h, h, b+8)
	a = m.M
	if G == h {
		d = h
		goto a
	}
	p = G
	q = w
q:
	if q != 0 {
		goto r
	}
	H = 1
	z = H
	A = H
d:
	if A == 0 {
		goto s
	}
	if z != 0 {
		goto t
	}
s:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aW, 17009833)
	a = m.M
	d = aV
a:
	m.G0 = b + 64
	return d
p:
	if l1 == 0 {
		w = l2
		goto c
	}
	if 2 <= uint32(l2) {
		w = l2
		goto c
	}
	p = l1
	q = l2
	goto q
u:
	if C != 0 {
		d = c
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ay < 2049 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, F)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = Fn8162(m, a6, a7, a8)
	a = m.M
	if F != 0 {
		goto w
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d = 0
	goto a
e:
	ao = c + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = D
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(D)
	u = c + -8
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a1 == D {
		goto y
	}
	Fn2141(m, c, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	if l == 0 {
		J = q
		goto f
	}
	I = q + -1
	if I != 0 {
		J = I
		goto f
	}
	i = 0
g:
	if l == 0 {
		goto h
	}
	if i != 0 {
		goto h
	}
	t = l
z:
	aF = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if aG&16 == 0 {
		goto A
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aI, 16904423)
	a = m.M
	d = aH
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if K == 0 {
		goto B
	}
	L = 0
	aB = Fn2163(m, K)
	a = m.M
	if aB < L {
		d = L
		goto a
	}
	if J == 1 {
		i = 0
		goto g
	}
B:
	aC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	i = aC
	goto g
h:
	N = 0
	O = base.B2i32(i == N)
	P = base.B2i32(l == N)
	if l != 0 {
		z = O
		A = P
		goto d
	}
	if i == 0 {
		z = O
		A = P
		goto d
	}
	aD = 0
	Q = *(*int32)(unsafe.Add(a, _consts[144]))
	n = Fn3052(m, 16955040)
	a = m.M
	if n != 0 {
		goto C
	}
	X = -1
D:
	if X < 0 {
		d = aD
		goto a
	}
	t = i
	goto z
C:
	x = 0
	aE = *(*int32)(unsafe.Add(a, _consts[145]))
	if Q != 0 {
		goto E
	}
	R = aE
F:
	S = 0
	r = Fn3416(m, n, R, 1, S, S)
	a = m.M
	if r != 0 {
		goto G
	}
	s = -1
b:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	X = s
	goto D
G:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		s = x
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		s = x
		goto b
	}
	Fn2144(m, r)
	a = m.M
	s = x
	goto b
E:
	R = Q
	goto F
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aK+80)))
	if Y != 0 {
		goto H
	}
	Z = 0
I:
	if Z == 0 {
		aM = 0
		aN = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, aN, 16951514)
		a = m.M
		d = aM
		goto a
	}
	aa = 0
	aO = Fn516(m, t, b+20, aa)
	a = m.M
	if aO == -1 {
		d = aa
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aP < 2 {
		goto J
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn4116(m, aR, 16887575)
	a = m.M
	Fn515(m, b+20)
	a = m.M
	d = aQ
	goto a
H:
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = base.B2i32(aL != 0)
	goto I
J:
	f = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	ab = 0
	y = *(*int32)(unsafe.Add(a, uint32(f+84)))
	ac = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if y&4 == ab {
		af = ac
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+444)))
	aS = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	ae = aS + aT
	af = ac + ae<<2 + (ae+3)&-4 + 4
K:
	j = Fn4221(m, af, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != ab))<<3)
	a = m.M
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
L:
	Fn2197(m, j)
	a = m.M
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if aU&4 == 0 {
		goto j
	}
	Fn1893(m, j, f)
	a = m.M
j:
	if j != 0 {
		C = 0
		c = j
		goto e
	}
	Fn515(m, b+20)
	a = m.M
	d = 0
	goto a
t:
	ah = 12
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	g = *(*int32)(unsafe.Add(a, uint32(aX+ah)))
	ai = 0
	B = *(*int32)(unsafe.Add(a, uint32(g+84)))
	aj = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if B&4 == ai {
		am = aj
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+444)))
	aY = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	al = aY + aZ
	am = aj + al<<2 + (al+3)&-4 + 4
M:
	k = Fn4221(m, am, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != ai))<<3)
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = g
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
N:
	Fn2197(m, k)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if a0&4 == 0 {
		goto k
	}
	Fn1893(m, k, g)
	a = m.M
k:
	if k == 0 {
		goto x
	}
	C = 1
	c = k
	goto e
O:
	E = Fn12727(m, 128, 1)
	a = m.M
	if E == 0 {
		goto l
	}
	av = 8
	e = Fn12727(m, av, av)
	a = m.M
	if e == 0 {
		goto m
	}
	o = Fn12722(m, 16)
	a = m.M
	if o == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int64)(unsafe.Add(a, uint32(e))) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(e+56))) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(e+48))) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(e+40))) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(e+24))) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(e+8))) = -4942790177534073029
	v = o
Q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 64
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	if v != 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	if C != 0 {
		goto R
	}
	Fn515(m, b+20)
	a = m.M
R:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = Fn1132(m, a4)
	a = m.M
	d = a5
	goto a
y:
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+3836)))
	ar = aq + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = u
	at = c + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as | a2&3
	au = ap + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	goto O
l:
	v = 0
	goto Q
m:
	Fn12725(m, E)
	a = m.M
	goto l
P:
	Fn12725(m, e)
	a = m.M
	goto m
o:
	Fn515(m, b+20)
	a = m.M
	d = c
	goto a
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = Fn8162(m, v, ba, ay)
	a = m.M
	goto o
w:
	Fn4781(m, F)
	a = m.M
	goto o
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, az, w, h, G, p, q, H, l, I, J, K, L, aA, aB int32
	var i, N, O, P, aC, Q, n, x, aD, R, S, r, T, U, s, V int32
	var W, X, t, aE, aF, aG, aH, aI, aJ, Y, aK, Z, aL, aM, aa, aN int32
	var aO, aP, aQ, f, ab, y, ac, ad, aR, aS, ae, af, j, ag, aT, z int32
	var A, aU, aV, aW, g, ah, B, ai, aj, aX, aY, ak, al, k, am, aZ int32
	var C, c, an, D, u, a0, ao, ap, aq, ar, as, a1, at, a2, E, au int32
	var e, o, v, av, aw, a3, a4, ax, F, a5, a6, a7, a8, a9, ba, d int32
	_, _ = a8, ba
	ay = m.G0
	b = ay - 64
	m.G0 = b
	if l3 == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	w = az + l2
c:
	h = 0
	G = Fn4244(m, l1, l2, h, l3, 20450284, h, 1, h, h, b+8)
	a = m.M
	if G == h {
		d = h
		goto a
	}
	p = G
	q = w
q:
	if q != 0 {
		goto r
	}
	H = 1
	z = H
	A = H
d:
	if A == 0 {
		goto s
	}
	if z != 0 {
		goto t
	}
s:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aV, 17009833)
	a = m.M
	d = aU
a:
	m.G0 = b + 64
	return d
p:
	if l1 == 0 {
		w = l2
		goto c
	}
	if 2 <= uint32(l2) {
		w = l2
		goto c
	}
	p = l1
	q = l2
	goto q
u:
	if C != 0 {
		d = c
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ax < 2049 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, F)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = Fn8162(m, a5, a6, a7)
	a = m.M
	if F != 0 {
		goto w
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d = 0
	goto a
e:
	an = c + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = D
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(D)
	u = c + -8
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a0 == D {
		goto y
	}
	Fn2141(m, c, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	if l == 0 {
		J = q
		goto f
	}
	I = q + -1
	if I != 0 {
		J = I
		goto f
	}
	i = 0
g:
	if l == 0 {
		goto h
	}
	if i != 0 {
		goto h
	}
	t = l
z:
	aE = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&16 == 0 {
		goto A
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aH, 16904423)
	a = m.M
	d = aG
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if K == 0 {
		goto B
	}
	L = 0
	aA = Fn2163(m, K)
	a = m.M
	if aA < L {
		d = L
		goto a
	}
	if J == 1 {
		i = 0
		goto g
	}
B:
	aB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	i = aB
	goto g
h:
	N = 0
	O = base.B2i32(i == N)
	P = base.B2i32(l == N)
	if l != 0 {
		z = O
		A = P
		goto d
	}
	if i == 0 {
		z = O
		A = P
		goto d
	}
	aC = 0
	Q = *(*int32)(unsafe.Add(a, _consts[144]))
	n = Fn3052(m, 16955040)
	a = m.M
	if n != 0 {
		goto C
	}
	X = -1
D:
	if X < 0 {
		d = aC
		goto a
	}
	t = i
	goto z
C:
	x = 0
	aD = *(*int32)(unsafe.Add(a, _consts[145]))
	if Q != 0 {
		goto E
	}
	R = aD
F:
	S = 0
	r = Fn3416(m, n, R, 1, S, S)
	a = m.M
	if r != 0 {
		goto G
	}
	s = -1
b:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto i
	}
	Fn2144(m, n)
	a = m.M
i:
	X = s
	goto D
G:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		s = x
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		s = x
		goto b
	}
	Fn2144(m, r)
	a = m.M
	s = x
	goto b
E:
	R = Q
	goto F
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aJ+80)))
	if Y != 0 {
		goto H
	}
	Z = 0
I:
	if Z == 0 {
		aL = 0
		aM = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, aM, 16951514)
		a = m.M
		d = aL
		goto a
	}
	aa = 0
	aN = Fn516(m, t, b+20, aa)
	a = m.M
	if aN == -1 {
		d = aa
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO < 2 {
		goto J
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn4116(m, aQ, 16887575)
	a = m.M
	Fn515(m, b+20)
	a = m.M
	d = aP
	goto a
H:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = base.B2i32(aK != 0)
	goto I
J:
	f = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	ab = 0
	y = *(*int32)(unsafe.Add(a, uint32(f+84)))
	ac = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if y&4 == ab {
		af = ac
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+444)))
	aR = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	ae = aR + aS
	af = ac + ae<<2 + (ae+3)&-4 + 4
K:
	j = Fn4221(m, af, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != ab))<<3)
	a = m.M
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
L:
	Fn2197(m, j)
	a = m.M
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if aT&4 == 0 {
		goto j
	}
	Fn1893(m, j, f)
	a = m.M
j:
	if j != 0 {
		C = 0
		c = j
		goto e
	}
	Fn515(m, b+20)
	a = m.M
	d = 0
	goto a
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	ah = 0
	B = *(*int32)(unsafe.Add(a, uint32(g+84)))
	ai = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if B&4 == ah {
		al = ai
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+444)))
	aX = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	ak = aX + aY
	al = ai + ak<<2 + (ak+3)&-4 + 4
M:
	k = Fn4221(m, al, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != ah))<<3)
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = g
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
N:
	Fn2197(m, k)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if aZ&4 == 0 {
		goto k
	}
	Fn1893(m, k, g)
	a = m.M
k:
	if k == 0 {
		goto x
	}
	C = 1
	c = k
	goto e
O:
	E = Fn12727(m, 128, 1)
	a = m.M
	if E == 0 {
		goto l
	}
	au = 8
	e = Fn12727(m, au, au)
	a = m.M
	if e == 0 {
		goto m
	}
	o = Fn12722(m, 16)
	a = m.M
	if o == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int64)(unsafe.Add(a, uint32(e))) = -3766243637369397544
	*(*int64)(unsafe.Add(a, uint32(e+56))) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(e+48))) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(e+40))) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(e+16))) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 7105036623409894663
	v = o
Q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 48
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	if v != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	if C != 0 {
		goto R
	}
	Fn515(m, b+20)
	a = m.M
R:
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = Fn1132(m, a3)
	a = m.M
	d = a4
	goto a
y:
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+3836)))
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = c + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | a1&3
	at = ao + 3824
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	goto O
l:
	v = 0
	goto Q
m:
	Fn12725(m, E)
	a = m.M
	goto l
P:
	Fn12725(m, e)
	a = m.M
	goto m
o:
	Fn515(m, b+20)
	a = m.M
	d = c
	goto a
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = Fn8162(m, v, a9, ax)
	a = m.M
	goto o
w:
	Fn4781(m, F)
	a = m.M
	goto o
}
func Fn6386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, bl, p, bm, aa, bn, ab, b, c, h, bo, ac, bp, bq, br, bs int32
	var bt, x, bu, y, bv, ad, z, bw, L, k, ae, af, ag, ah, N, ai int32
	var aj, ak, O, al, am, bx, q, an, d, by, A, bz, B, bA, ao, C int32
	var bB, P, l, ap, aq, ar, as, Q, at, au, av, R, aw, ax, bC, r int32
	var ay, i, az, aA, aB, bD, bE, aC, aD, j, D, aE, aF, aG, s, bF int32
	var E, aH, aI, aJ, aK, t, aL, aM, f, aN, aO, aP, aQ, bG, bH, F int32
	var bI, G, bJ, aR, H, bK, S, n, aS, aT, aU, aV, T, aW, aX, aY int32
	var U, aZ, a0, bL, u, a1, g, bM, I, bN, J, bO, a2, K, bP, V int32
	var o, a3, a4, a5, a6, W, a7, a8, a9, X, ba, bb, bQ, v, bc, w int32
	var bd, be, bR, Y, bf, bg, bh, bi, e, bj, bk int32
	Z = 0
	bl = m.G0
	p = bl - 16
	m.G0 = p
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if aa == Z {
		ab = Z
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = bn
q:
	if ab != 0 {
		goto a
	}
	if l1 != 0 {
		goto r
	}
	b = 17063712
s:
	if l2 != 0 {
		goto t
	}
	c = 17063712
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = 60
	bp = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+ac)))
	if bo != bq {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if br == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if bs == 0 {
		goto a
	}
	if b&3 == 0 {
		k = b
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bt != 0 {
		goto w
	}
	an = b - b
x:
	d = Fn3050(m, b, an, 0, 16798100, 0)
	a = m.M
	if d == 0 {
		goto a
	}
	if c&3 == 0 {
		l = c
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if by != 0 {
		goto y
	}
	ay = c - c
z:
	i = Fn3050(m, c, ay, 0, 16798100, 0)
	a = m.M
	if i != 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = p + 16
	return
r:
	b = l1
	goto s
t:
	c = l2
	goto u
b:
	if e == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
v:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bG == 0 {
		goto a
	}
	if b&3 == 0 {
		n = b
		goto e
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bH != 0 {
		goto B
	}
	a1 = b - b
C:
	g = Fn3050(m, b, a1, 0, 16798100, 0)
	a = m.M
	if g == 0 {
		goto a
	}
	if c&3 == 0 {
		o = c
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bM != 0 {
		goto D
	}
	bc = c - c
E:
	w = Fn3050(m, c, bc, 0, 16798100, 0)
	a = m.M
	if w != 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
g:
	an = q - b
	goto x
c:
	ae = k + -5
	af = k + -4
G:
	ag = 4
	ah = ae + ag
	N = af + ag
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = N
		goto G
	}
	ak = ah
	O = N
H:
	al = 1
	am = ak + al
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bx != 0 {
		ak = am
		O = O + al
		goto H
	}
	q = am
	goto g
w:
	x = b + 1
	if x&3 == 0 {
		k = x
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bu == 0 {
		q = x
		goto g
	}
	y = b + 2
	if y&3 == 0 {
		k = y
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bv == 0 {
		q = y
		goto g
	}
	ad = 3
	z = b + ad
	if z&ad == 0 {
		k = z
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bw == 0 {
		q = z
		goto g
	}
	L = b + 4
	if L&3 != 0 {
		q = L
		goto g
	}
	k = L
	goto c
A:
	aB = 20198636
	bD = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if bD == 0 {
		f = aB
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if bE == 0 {
		f = aB
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
I:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aD + 1
J:
	j = Fn2574(m, d, i)
	a = m.M
	if j != 0 {
		goto K
	}
	f = 0
h:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto m
	}
	Fn2144(m, i)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = f
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = f
		goto b
	}
	Fn2144(m, d)
	a = m.M
	e = f
	goto b
i:
	ay = r - c
	goto z
d:
	ap = l + -5
	aq = l + -4
L:
	ar = 4
	as = ap + ar
	Q = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = Q
		goto L
	}
	av = as
	R = Q
M:
	aw = 1
	ax = av + aw
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bC != 0 {
		av = ax
		R = R + aw
		goto M
	}
	r = ax
	goto i
y:
	A = c + 1
	if A&3 == 0 {
		l = A
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bz == 0 {
		r = A
		goto i
	}
	B = c + 2
	if B&3 == 0 {
		l = B
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bA == 0 {
		r = B
		goto i
	}
	ao = 3
	C = c + ao
	if C&ao == 0 {
		l = C
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB == 0 {
		r = C
		goto i
	}
	P = c + 4
	if P&3 != 0 {
		r = P
		goto i
	}
	l = P
	goto d
K:
	D = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if D == 0 {
		goto l
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
N:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
O:
	s = Fn2574(m, D, j)
	a = m.M
	if s == 0 {
		t = aE
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h+48)))
	E = Fn862(m, bF, s)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto o
	}
	Fn2144(m, s)
	a = m.M
o:
	if E == 0 {
		t = aE
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		goto l
	}
	Fn2144(m, E)
	a = m.M
l:
	t = 20198636
n:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		f = t
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		f = t
		goto h
	}
	Fn2144(m, j)
	a = m.M
	f = t
	goto h
j:
	a1 = u - b
	goto C
e:
	aS = n + -5
	aT = n + -4
P:
	aU = 4
	aV = aS + aU
	T = aT + aU
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = -2139062144
	if (16843008-aW|aW)&aX == aX {
		aS = aV
		aT = T
		goto P
	}
	aY = aV
	U = T
Q:
	aZ = 1
	a0 = aY + aZ
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bL != 0 {
		aY = a0
		U = U + aZ
		goto Q
	}
	u = a0
	goto j
B:
	F = b + 1
	if F&3 == 0 {
		n = F
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bI == 0 {
		u = F
		goto j
	}
	G = b + 2
	if G&3 == 0 {
		n = G
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bJ == 0 {
		u = G
		goto j
	}
	aR = 3
	H = b + aR
	if H&aR == 0 {
		n = H
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bK == 0 {
		u = H
		goto j
	}
	S = b + 4
	if S&3 != 0 {
		u = S
		goto j
	}
	n = S
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	bR = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	Y = Fn859(m, bR, p+8, 2, 0)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto p
	}
	Fn2144(m, w)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		e = Y
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		e = Y
		goto b
	}
	Fn2144(m, g)
	a = m.M
	e = Y
	goto b
k:
	bc = v - c
	goto E
f:
	a3 = o + -5
	a4 = o + -4
R:
	a5 = 4
	a6 = a3 + a5
	W = a4 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = W
		goto R
	}
	a9 = a6
	X = W
S:
	ba = 1
	bb = a9 + ba
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bQ != 0 {
		a9 = bb
		X = X + ba
		goto S
	}
	v = bb
	goto k
D:
	I = c + 1
	if I&3 == 0 {
		o = I
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bN == 0 {
		v = I
		goto k
	}
	J = c + 2
	if J&3 == 0 {
		o = J
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bO == 0 {
		v = J
		goto k
	}
	a2 = 3
	K = c + a2
	if K&a2 == 0 {
		o = K
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bP == 0 {
		v = K
		goto k
	}
	V = c + 4
	if V&3 != 0 {
		v = V
		goto k
	}
	o = V
	goto f
}
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var y, c, h, Q, R, S, b, T, U, i, k, z, A, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, B, C, d, l, D, n, E, ag int32
	var F, e, o, G, p, H, ah, I, f, q, ai, J, aj, ak, j, r int32
	var K, L, al, am, an, N, ao, ap, aq, ar, as, at, au, av, s, t int32
	var aw, g, ax, ay, O, P, az, u, v, aA, w, aB, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= y {
		goto f
	}
	c = l7
	h = y
k:
	switch l2 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3+h<<2)))
	b = S
g:
	if 127 < uint32(b) {
		goto n
	}
	if 1 <= c {
		goto o
	}
	return -1
b:
	return x
f:
	x = 0
	goto b
m:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l3+h<<1))))
	b = R
	goto g
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3+h))))
	b = Q
	goto g
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	w = aA + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = w
	aB = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aB + v
	if w < l5 {
		c = c + u
		h = w
		goto k
	}
	goto f
n:
	if uint32(b) < 65536 {
		goto p
	}
	if 4 <= c {
		goto q
	}
	return -1
o:
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b)
	u = -1
	v = 1
	goto c
h:
	u = -4
	v = 4
	goto c
p:
	B = -1
	if c < 2 {
		x = B
		goto b
	}
	C = 161
	switch b + -8212 {
	case 0:
		s = 170
		t = C
		goto d
	case 1:
		goto r
	default:
	}
	if b == 183 {
		goto s
	}
	if b != 12539 {
		goto t
	}
	e = int32(uint32(b) >> 8)
a:
	o = e << 3
	G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	if G == 0 {
		goto e
	}
	p = b & 255
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))))
	if uint32(p) < uint32(H) {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[149]))))
	if uint32(ah) < uint32(p) {
		goto e
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G+(p-H)<<1))))
	if I != 65535 {
		g = I
		goto i
	}
e:
	if uint32(c) < 4 {
		x = B
		goto b
	}
	f = 17718456
	q = 128
u:
	if uint32(b) < uint32(q) {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	if uint32(b) <= uint32(ai) {
		goto w
	}
v:
	J = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if J != 0 {
		f = f + 12
		q = J
		goto u
	}
	return 1
q:
	U = *(*int32)(unsafe.Add(a, uint32(l6)))
	i = b + -65536
	k = 10
	z = base.I32_div_u_s(i, k)
	A = 48
	V = i - z*k | A
	*(*uint8)(unsafe.Add(a, uint32(U+3))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l6)))
	X = base.I32_rem_u_s(z, int32(126))
	Y = X + -127
	*(*uint8)(unsafe.Add(a, uint32(W+2))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	aa = base.I32_div_u_s(i, int32(1260))
	ab = base.I32_rem_u_s(aa, k)
	ac = ab | A
	*(*uint8)(unsafe.Add(a, uint32(Z+1))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l6)))
	ae = base.I32_div_u_s(i, int32(12600))
	af = ae + -112
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(af)
	goto h
j:
	az = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(az+1))) = uint8(P)
	u = -2
	v = 2
	goto c
i:
	ax = *(*int32)(unsafe.Add(a, uint32(l6)))
	ay = int32(uint32(g)>>8) | 128
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if base.I32_extend16_s(g) < 0 {
		goto x
	}
	O = g | -128
y:
	P = O
	goto j
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(t)
	P = s
	goto j
r:
	s = 68
	t = 168
	goto d
t:
	d = int32(uint32(b) >> 8)
	l = d << 3
	D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	if D == 0 {
		e = d
		goto a
	}
	n = b & 255
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[151]))))
	if uint32(n) < uint32(E) {
		e = d
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[152]))))
	if uint32(ag) < uint32(n) {
		e = d
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D+(n-E)<<1))))
	if F != 65535 {
		g = F
		goto i
	}
	e = d
	goto a
s:
	s = 164
	t = C
	goto d
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l6)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	j = b - q + ak
	r = 10
	K = base.I32_div_u_s(j, r)
	L = 48
	al = j - K*r | L
	*(*uint8)(unsafe.Add(a, uint32(aj+3))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l6)))
	an = base.I32_rem_u_s(K, int32(126))
	N = -127
	ao = an + N
	*(*uint8)(unsafe.Add(a, uint32(am+2))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l6)))
	aq = base.I32_div_u_s(j, int32(1260))
	ar = base.I32_rem_u_s(aq, r)
	as = ar | L
	*(*uint8)(unsafe.Add(a, uint32(ap+1))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l6)))
	au = base.I32_div_u_s(j, int32(12600))
	av = au + N
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(av)
	goto h
x:
	O = g
	goto y
}
func Fn6493(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, g, v, O, P, Q, b, w, c, x, n, y, z, A, e, p int32
	var q, h, i, o, B, C, d, D, r, E, s, F, G, R, H, t int32
	var I, S, T, u, U, V, W, X, j, k, Y, J, K, L, Z, l int32
	var f int64
	_, _ = P, V
	N = m.G0
	g = N - 256
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 20198044 {
		goto c
	}
	O = Fn2627(m, v, 20198044)
	a = m.M
	if O != 0 {
		goto c
	}
	P = Fn4136(m)
	a = m.M
	b = 0
f:
	w = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	c = Fn2363(m, w, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	x = -1
	if c == 0 {
		l = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 18072000
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 17002198
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 18161680
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 16787527
	*(*int32)(unsafe.Add(a, uint32(c+20))) = n
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 18140320
	y = 12
	*(*int32)(unsafe.Add(a, uint32(c+y))) = 16999410
	z = b + 4
	A = 3
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	e = Fn2363(m, A, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+y))) = e
	if e == n {
		l = x
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3138
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3139
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = f
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = 16864603
	q = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(h+68))) = f
	*(*int32)(unsafe.Add(a, uint32(h+64))) = 3140
	*(*int64)(unsafe.Add(a, uint32(h+56))) = f
	*(*int32)(unsafe.Add(a, uint32(h+52))) = 3141
	*(*int64)(unsafe.Add(a, uint32(h+44))) = f
	*(*int32)(unsafe.Add(a, uint32(h+76))) = p
	*(*int32)(unsafe.Add(a, uint32(h+40))) = 16999410
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(i+116))) = p
	*(*int64)(unsafe.Add(a, uint32(i+108))) = f
	*(*int64)(unsafe.Add(a, uint32(i+96))) = f
	*(*int64)(unsafe.Add(a, uint32(i+84))) = f
	*(*int32)(unsafe.Add(a, uint32(i+104))) = 3142
	*(*int32)(unsafe.Add(a, uint32(i+92))) = 3143
	*(*int32)(unsafe.Add(a, uint32(i+80))) = 16961886
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if o < 1 {
		goto d
	}
	B = o & 7
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(o) < 8 {
		E = 0
		goto g
	}
	d = C
	D = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d+316))) = b
	*(*int32)(unsafe.Add(a, uint32(d+276))) = b
	*(*int32)(unsafe.Add(a, uint32(d+236))) = b
	*(*int32)(unsafe.Add(a, uint32(d+196))) = b
	*(*int32)(unsafe.Add(a, uint32(d+156))) = b
	*(*int32)(unsafe.Add(a, uint32(d+116))) = b
	*(*int32)(unsafe.Add(a, uint32(d+76))) = b
	*(*int32)(unsafe.Add(a, uint32(d+36))) = b
	r = D + 8
	if o&2147483640 != r {
		d = d + 320
		D = r
		goto h
	}
	if B == 0 {
		goto d
	}
	E = r
g:
	s = E*40 + C + 36
	F = B
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	G = F + -1
	if G != 0 {
		s = s + 40
		F = G
		goto i
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 <= R {
		goto j
	}
	l = 0
a:
	m.G0 = g + 256
	return l
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Q
	goto f
j:
	H = 0
	t = H
	I = H
k:
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryFill(m, g, int32(0), int32(256))
	T = 24432
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(g))) = 1634557791
	u = S + t
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = Fn12680(m, g|6, U)
	a = m.M
	if u != 0 {
		goto l
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, X, 16865333)
	a = m.M
	k = W
e:
	Y = Fn4654(m, l0, g, k)
	a = m.M
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	if Y <= -1 {
		l = -1
		goto a
	}
	L = I + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if L < Z {
		t = t + 12
		I = L
		goto k
	}
	l = 0
	goto a
l:
	j = Fn4220(m, 20155396)
	a = m.M
	if j == 0 {
		k = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(j+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 16874846
	*(*int32)(unsafe.Add(a, uint32(j+8))) = u
	k = j
	goto e
}
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, aa, b, ab, w, e, r, ac, x, y, i, z, A, j, B, C int32
	var D, s, t, E, F, G, f, u, H, k, I, ad, ae, g, d, J int32
	var K, af, h, L, c, l, N, ag, ah, ai, O, aj, P, Q, n, R int32
	var S, o, T, U, V, ak, p, W, X, q, Y, Z, al, am, an, ao int32
	v = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if uint32(l2+-1) < 3 {
		goto n
	}
	ab = Fn4245(m, 16785927, l2, 1, 3)
	a = m.M
	if ab == 0 {
		goto a
	}
n:
	if l2 < 2 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, _consts[144]))
	e = Fn3052(m, 17018265)
	a = m.M
	if e != 0 {
		goto p
	}
	D = -1
q:
	if D < 0 {
		goto a
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = 0
	switch l2 + -2 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		g = t
		d = t
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
t:
	if d == 0 {
		h = g
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = af
f:
	if h == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	N = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if -1 < N {
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if ag&64 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4123(m, ah, b+12, b+8, b+4)
	a = m.M
i:
	X = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4101(m, ao, al, am, an)
	a = m.M
a:
	m.G0 = b + 16
	return 0
p:
	r = 0
	ac = *(*int32)(unsafe.Add(a, _consts[145]))
	if w != 0 {
		goto u
	}
	x = ac
v:
	y = 0
	i = Fn3416(m, e, x, 1, y, y)
	a = m.M
	if i != 0 {
		goto w
	}
	j = -1
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	D = j
	goto q
w:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		j = r
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		j = r
		goto d
	}
	Fn2144(m, i)
	a = m.M
	j = r
	goto d
u:
	x = w
	goto v
k:
	if u != 20198636 {
		k = u
		goto x
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	k = H
x:
	if f != 20198636 {
		goto y
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	g = I
	d = k
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	f = 0
	u = G
	goto k
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	f = F
	u = E
	goto k
y:
	if f == 0 {
		g = t
		d = k
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ad == 20429180 {
		g = f
		d = k
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ae, 16897444)
	a = m.M
	goto a
h:
	if N&1073741824 != 0 {
		goto z
	}
	O = 16809439
A:
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aj, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
C:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if p == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto i
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai == 0 {
		goto B
	}
	O = 16911803
	goto A
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, e, aK, aL, N, O, f, P, Q, R, S, T, t, i, U int32
	var V, W, aM, g, h, aN, aO, X, u, Y, aP, Z, aQ, aa, aR, v int32
	var j, ab, w, ac, aS, ad, aT, ae, aU, x, k, af, y, ag, aV, ah int32
	var aW, ai, aX, z, l, aj, A, ak, aY, al, aZ, am, a0, B, n, an int32
	var C, ao, a1, ap, a2, aq, a3, D, o, ar, E, as, a4, at, a5, au int32
	var a6, F, p, av, G, aw, a7, ax, a8, ay, a9, H, q, az, I, aA int32
	var ba, aB, bb, aC, bc, J, r, aD, K, aE, bd, aF, be, aG, bf, L int32
	var d, bg, s, aH, aI, c int32
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e != 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aL < 1 {
		goto q
	}
	N = 16954031
r:
	Fn4116(m, aK, N)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = Fn873(m, 20302092, b+12, -2147483647, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f != 0 {
		goto t
	}
	c = -1
	goto a
q:
	N = 16801249
	goto r
t:
	R = Fn2163(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	switch R + 1 {
	case 0:
		c = R
		goto a
	default:
	case 2:
		goto u
	}
	c = 0
	goto a
u:
	t = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 0
	W = Fn3794(m, l1, l2, 16871574)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = W
	if W == 0 {
		c = -1
		goto a
	}
	aM = Fn2158(m, l1, 20294932, b+8)
	a = m.M
	if aM < 0 {
		c = -1
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == g {
		c = g
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&16 == 0 {
		goto f
	}
	X = 16897990
	u = 0
	Y = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if Y&64 == u {
		v = u
		goto g
	}
	aP = Fn12685(m, X)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP != Z {
		v = u
		goto g
	}
	if Y&32 == 0 {
		goto v
	}
	aa = h + 20
w:
	aR = Fn12675(m, aa, X, Z)
	a = m.M
	v = base.B2i32(aR == 0)
g:
	if v == 0 {
		goto x
	}
	d = 19031264
b:
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = bg
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		c = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		c = g
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		c = g
		goto a
	}
	Fn2144(m, s)
	a = m.M
	c = g
	goto a
x:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = 17002243
	w = 0
	ac = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ac&64 == w {
		x = w
		goto h
	}
	aS = Fn12685(m, ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aS != ad {
		x = w
		goto h
	}
	if ac&32 == 0 {
		goto y
	}
	ae = j + 20
z:
	aU = Fn12675(m, ae, ab, ad)
	a = m.M
	x = base.B2i32(aU == 0)
h:
	if x == 0 {
		goto A
	}
	d = 19031272
	goto b
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aa = aQ
	goto w
A:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = 16999566
	y = 0
	ag = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if ag&64 == y {
		z = y
		goto i
	}
	aV = Fn12685(m, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aV != ah {
		z = y
		goto i
	}
	if ag&32 == 0 {
		goto B
	}
	ai = k + 20
C:
	aX = Fn12675(m, ai, af, ah)
	a = m.M
	z = base.B2i32(aX == 0)
i:
	if z == 0 {
		goto D
	}
	d = 19031280
	goto b
y:
	aT = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ae = aT
	goto z
D:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = 16936872
	A = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if ak&64 == A {
		B = A
		goto j
	}
	aY = Fn12685(m, aj)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aY != al {
		B = A
		goto j
	}
	if ak&32 == 0 {
		goto E
	}
	am = l + 20
F:
	a0 = Fn12675(m, am, aj, al)
	a = m.M
	B = base.B2i32(a0 == 0)
j:
	if B == 0 {
		goto G
	}
	d = 19031288
	goto b
B:
	aW = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ai = aW
	goto C
G:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = 16928613
	C = 0
	ao = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ao&64 == C {
		D = C
		goto k
	}
	a1 = Fn12685(m, an)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a1 != ap {
		D = C
		goto k
	}
	if ao&32 == 0 {
		goto H
	}
	aq = n + 20
I:
	a3 = Fn12675(m, aq, an, ap)
	a = m.M
	D = base.B2i32(a3 == 0)
k:
	if D == 0 {
		goto J
	}
	d = 19031296
	goto b
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	am = aZ
	goto F
J:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = 17000156
	E = 0
	as = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if as&64 == E {
		F = E
		goto l
	}
	a4 = Fn12685(m, ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a4 != at {
		F = E
		goto l
	}
	if as&32 == 0 {
		goto K
	}
	au = o + 20
L:
	a6 = Fn12675(m, au, ar, at)
	a = m.M
	F = base.B2i32(a6 == 0)
l:
	if F == 0 {
		goto M
	}
	d = 19031304
	goto b
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aq = a2
	goto I
M:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = 16936882
	G = 0
	aw = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aw&64 == G {
		H = G
		goto m
	}
	a7 = Fn12685(m, av)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a7 != ax {
		H = G
		goto m
	}
	if aw&32 == 0 {
		goto N
	}
	ay = p + 20
O:
	a9 = Fn12675(m, ay, av, ax)
	a = m.M
	H = base.B2i32(a9 == 0)
m:
	if H == 0 {
		goto P
	}
	d = 19031312
	goto b
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	au = a5
	goto L
P:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = 16928623
	I = 0
	aA = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if aA&64 == I {
		J = I
		goto n
	}
	ba = Fn12685(m, az)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ba != aB {
		J = I
		goto n
	}
	if aA&32 == 0 {
		goto Q
	}
	aC = q + 20
R:
	bc = Fn12675(m, aC, az, aB)
	a = m.M
	J = base.B2i32(bc == 0)
n:
	if J == 0 {
		goto S
	}
	d = 19031320
	goto b
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ay = a8
	goto O
S:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = 17001678
	K = 0
	aE = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if aE&64 == K {
		L = K
		goto o
	}
	bd = Fn12685(m, aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bd != aF {
		L = K
		goto o
	}
	if aE&32 == 0 {
		goto T
	}
	aG = r + 20
U:
	bf = Fn12675(m, aG, aD, aF)
	a = m.M
	L = base.B2i32(bf == 0)
o:
	if L == 0 {
		goto f
	}
	d = 19031328
	goto b
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(q+28)))
	aC = bb
	goto R
T:
	be = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aG = be
	goto U
}
func Fn7536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f == 0 {
		goto c
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if w == 0 {
		goto k
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if y == 0 {
		goto l
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if A == 0 {
		goto m
	}
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if C == 0 {
		goto n
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if E == 0 {
		goto o
	}
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, E, l2)
	a = m.M
	if F != 0 {
		b = F
		goto a
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if G == 0 {
		goto p
	}
	H = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, G, l2)
	a = m.M
	if H != 0 {
		b = H
		goto a
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if I == 0 {
		goto q
	}
	J = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, I, l2)
	a = m.M
	if J != 0 {
		b = J
		goto a
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(c+64)))
	if K == 0 {
		goto r
	}
	L = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, K, l2)
	a = m.M
	if L != 0 {
		b = L
		goto a
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if N == 0 {
		goto s
	}
	O = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, N, l2)
	a = m.M
	if O != 0 {
		b = O
		goto a
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if P == 0 {
		goto t
	}
	Q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, P, l2)
	a = m.M
	if Q != 0 {
		b = Q
		goto a
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if R == 0 {
		goto u
	}
	S = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, R, l2)
	a = m.M
	if S != 0 {
		b = S
		goto a
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if T == 0 {
		goto v
	}
	U = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, T, l2)
	a = m.M
	if U != 0 {
		b = U
		goto a
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if V == 0 {
		goto w
	}
	W = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, V, l2)
	a = m.M
	if W != 0 {
		b = W
		goto a
	}
w:
	b = 0
a:
	return b
}
func Fn7727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, aV, c, S, z, aW, A, T, aX, aY, aZ, a0, k, a1, r, U int32
	var V, f, g, a2, a3, W, a4, a5, a6, a7, a8, a9, X, Y, B, Z int32
	var aa, ab, C, D, ba, bb, ac, ad, l, ae, bc, bd, af, be, bf, ag int32
	var ah, bg, bh, bi, bj, E, bk, bl, bm, bn, ai, bo, aj, bp, ak, F int32
	var bq, br, b, al, d, am, G, bs, H, an, bt, bu, ao, bv, s, bw int32
	var ap, aq, ar, n, h, bx, as, by, bz, bA, bB, at, bC, bD, au, av int32
	var bE, bF, I, aw, bG, t, bH, ax, ay, o, i, bI, az, aA, aB, bJ int32
	var J, aC, bK, K, aD, aE, aF, aG, bL, u, bM, aH, bN, bO, bP, bQ int32
	var bR, bS, bT, v, w, bU, bV, p, bW, aI, x, aJ, aK, L, N, q int32
	var bX, bY, aL, aM, bZ, O, aN, b0, P, aO, aP, aQ, aR, b1, y, b2 int32
	var aS, b3, b4, b5, b6, b7, b8, e int32
	var aT, j, Q, aU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bt, bu, bv, bw, bx, bG, bH, bI, bJ, bK, bL, bM, bS, bW, bY
	_, _, _, _, _ = bZ, b0, b1, b2, b8
	R = 0
	aV = m.G0
	c = aV - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 36
	S = 16
	z = c + S
	aW = m.G0
	A = aW - S
	m.G0 = A
	T = 4
	aX = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&T != 0 {
		goto l
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4116(m, a0, 16924280)
	a = m.M
	l = aZ
b:
	m.G0 = A + 16
	if l == 0 {
		e = R
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ae != 0 {
		goto m
	}
	af = 0
n:
	if af != 0 {
		goto o
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bf, 16927882)
	a = m.M
	e = be
a:
	m.G0 = c + 48
	return e
l:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a1 = Fn4245(m, 16955484, k, 2, 3)
	a = m.M
	if a1 == 0 {
		l = 0
		goto b
	}
	r = 1
	if k < r {
		l = r
		goto b
	}
	U = k & 3
	if uint32(k) < 4 {
		Z = 0
		aa = z
		goto p
	}
	V = 0
	f = l1 + 28
	g = z
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	W = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(g+W)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	X = 16
	Y = g + X
	B = V + W
	if k&2147483644 != B {
		V = B
		f = f + X
		g = Y
		goto q
	}
	if U == 0 {
		l = r
		goto b
	}
	Z = B
	aa = Y
p:
	ab = U
	C = Z<<2 + l1 + 16
	D = aa
r:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	ac = 4
	ad = ab + -1
	if ad != 0 {
		ab = ad
		C = C + ac
		D = D + ac
		goto r
	}
	l = r
	goto b
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ah = 4
	bg = *(*int32)(unsafe.Add(a, uint32(ag+ah)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+87))))
	if bh&ah != 0 {
		goto s
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bj, 16924710)
	a = m.M
	e = bi
	goto a
m:
	bc = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+64)))
	af = base.B2i32(bd != 0)
	goto n
s:
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if E != 0 {
		goto t
	}
	ai = 20198636
u:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = 0
	bp = m.G0
	ak = 16
	F = bp - ak
	m.G0 = F
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	br = Fn5018(m, bq, 16955476, 16984727, c)
	a = m.M
	m.G0 = F + ak
	if br < 0 {
		e = aj
		goto a
	}
	b = Fn2359(m, 1, 48)
	a = m.M
	if b == 0 {
		goto v
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b+38))) = uint8(al)
	d = b + 36
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(al)
	am = b + 16
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = aT
	*(*int64)(unsafe.Add(a, uint32(b+24))) = aT
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = G
	*(*int32)(unsafe.Add(a, uint32(b+32))) = G
	bs = 920
	H = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if H != 0 {
		goto w
	}
	an = G
x:
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(an)
	if H == 0 {
		goto y
	}
	bt = Fn4595(m, 20243960, -1, 0)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 20244212
	bu = 1176
	ao = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = b
	*(*int32)(unsafe.Add(a, _consts[154])) = b
	bv = 920
	s = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	bw = base.B2i32(s == 1)
	if s == 1 {
		goto z
	}
	ap = s
A:
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(ap)
	if s == 1 {
		goto d
	}
	aq = 20243960
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if ar&1 == 0 {
		goto e
	}
	n = ar
B:
	if n&2 == 0 {
		goto C
	}
	Fn4674(m, aq, 1904, aq)
	a = m.M
d:
	by = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bB = 0
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	bC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[155])))
	if bC&1024 != bB {
		goto D
	}
	au = 16810264
	av = 20162324
E:
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	Fn4116(m, bE, au)
	a = m.M
F:
	aL = b + 40
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + -1
	if 1 < aM {
		goto G
	}
	bZ = 920
	O = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if O != 0 {
		goto H
	}
	aN = 1
I:
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(aN)
	if O == 0 {
		goto J
	}
	b0 = Fn4595(m, 20243960, -1, 0)
	a = m.M
J:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P == 0 {
		goto K
	}
	aO = 4
	aP = b + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P
	*(*int32)(unsafe.Add(a, uint32(P+aO))) = aQ
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR
K:
	b1 = 920
	y = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	b2 = base.B2i32(y == 1)
	if y == 1 {
		goto L
	}
	aS = y
M:
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(aS)
	if y == 1 {
		goto N
	}
	Fn4611(m, 20243960)
	a = m.M
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if b3 != 3 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if b4 == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	b6 = Fn5113(m, b5)
	a = m.M
	if b6 == 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	b8 = Fn12646(m, 17055761, 39, 1, b7)
	a = m.M
f:
	Fn2361(m, b)
	a = m.M
G:
	e = 0
	goto a
t:
	bk = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&32 != 0 {
		ai = E
		goto u
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bn, 16782942)
	a = m.M
	e = bm
	goto a
v:
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = Fn1132(m, bX)
	a = m.M
	e = aj
	goto a
w:
	an = H
	goto x
z:
	ap = 0
	goto A
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto e
C:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	bx = base.B2i32(h == n&255)
	if h == n&255 {
		goto P
	}
	as = h
Q:
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(as)
	if h == n&255 {
		goto d
	}
	if h&1 != 0 {
		n = h
		goto B
	}
	goto O
P:
	as = 0
	goto Q
R:
	bF = Fn7728(m, b, bA, bz, by, 1)
	a = m.M
	if bF < 0 {
		goto F
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I != 0 {
		goto S
	}
	aw = 1
T:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aw)
	if I != 0 {
		bG = Fn4595(m, d, -1, 1)
		a = m.M
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bH = base.B2i32(t == 1)
	if t == 1 {
		goto U
	}
	ax = t
V:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ax)
	j = *(*int64)(unsafe.Add(a, uint32(am)))
	if t == 1 {
		goto h
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ay&1 == 0 {
		goto i
	}
	o = ay
W:
	if o&2 == 0 {
		goto X
	}
	Fn4674(m, d, 1904, d)
	a = m.M
h:
	aA = b + 40
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + -1
	if 1 < aB {
		goto Y
	}
	bJ = 920
	J = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if J != 0 {
		goto Z
	}
	aC = 1
aa:
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(aC)
	if J == 0 {
		goto ab
	}
	bK = Fn4595(m, 20243960, -1, 0)
	a = m.M
ab:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 0 {
		goto ac
	}
	aD = 4
	aE = b + aD
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = K
	*(*int32)(unsafe.Add(a, uint32(K+aD))) = aF
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
ac:
	bL = 920
	u = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	bM = base.B2i32(u == 1)
	if u == 1 {
		goto ad
	}
	aH = u
ae:
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(aH)
	if u == 1 {
		goto af
	}
	Fn4611(m, 20243960)
	a = m.M
af:
	bN = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if bN != 3 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if bO == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bQ = Fn5113(m, bP)
	a = m.M
	if bQ == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	bS = Fn12646(m, 17055761, 39, 1, bR)
	a = m.M
j:
	Fn2361(m, b)
	a = m.M
Y:
	if 1024 < uint64(j) {
		goto ag
	}
	q = base.I32_wrap_i64(j)<<4 + 20252432
c:
	e = q
	goto a
D:
	bD = *(*int32)(unsafe.Add(a, uint32(at+3724)))
	if bD == 0 {
		goto R
	}
	au = 16876649
	av = 20162332
	goto E
S:
	aw = I
	goto T
U:
	ax = 0
	goto V
i:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	goto i
X:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bI = base.B2i32(i == o&255)
	if i == o&255 {
		goto ai
	}
	az = i
aj:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(az)
	if i == o&255 {
		goto h
	}
	if i&1 != 0 {
		o = i
		goto W
	}
	goto ah
ai:
	az = 0
	goto aj
Z:
	aC = J
	goto aa
ad:
	aH = 0
	goto ae
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 4
	goto j
ag:
	if 1073741823 < uint64(j) {
		goto ak
	}
	bT = 0
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	if w == bT {
		goto al
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))) = bV + -1
	Fn2197(m, w)
	a = m.M
	x = w
am:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = base.I32_wrap_i64(j)
	aJ = 8
	*(*int32)(unsafe.Add(a, uint32(x+aJ))) = aJ
	q = x
	goto c
ak:
	if uint64(j) < 1152921504606846976 {
		goto an
	}
	aK = 3
ao:
	L = Fn1646(m, aK)
	a = m.M
	if L != 0 {
		goto ap
	}
	q = 0
	goto c
al:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		bW = Fn4137(m)
		a = m.M
		q = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = aI + 1
aq:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	x = p
	goto am
ap:
	Q = j
	N = L + 12
ar:
	*(*int32)(unsafe.Add(a, uint32(N))) = base.I32_wrap_i64(Q) & 1073741823
	aU = int64(uint64(Q) >> 30)
	if aU != 0 {
		Q = aU
		N = N + 4
		goto ar
	}
	q = L
	goto c
an:
	aK = 2
	goto ao
H:
	aN = O
	goto I
L:
	aS = 0
	goto M
g:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 4
	goto f
}
func Fn8016(m *base.Module, l0 int32) int32 {
	a := m.M
	var aW, b, E, V, F, aX, W, G, aY, t, H, aZ, I, X, a0, Y int32
	var a1, o, J, Z, a2, aa, a3, ab, ac, a4, g, ad, a5, a6, ae, af int32
	var a7, K, a8, u, c, a9, ag, ba, bb, bc, h, ah, bd, be, ai, bf int32
	var bg, v, w, bh, bi, aj, ak, L, p, al, am, an, ao, ap, N, aq int32
	var bj, ar, bk, d, bl, as, q, bm, bn, O, bo, P, x, bp, at, bq int32
	var au, y, br, bs, av, aw, z, ax, ay, bt, bu, Q, R, bv, bw, az int32
	var bx, i, aA, by, bz, j, aB, S, aC, aD, bA, bB, r, bC, aE, aF int32
	var aG, bD, bE, aH, bF, k, f, bG, bH, bI, aI, bJ, bK, aJ, aK, l int32
	var aL, aM, bL, aN, bM, bN, aO, bO, n, aP, bP, bQ, A, aQ, aR, e int32
	var aS, aT, B, bR, aU, s, bS, bT, T, bU, U, C, bV, aV, bW, D int32
	_, _ = bq, bW
	aW = m.G0
	b = aW - 64
	m.G0 = b
	E = Fn4796(m)
	a = m.M
	if E != 0 {
		goto n
	}
	J = 0
o:
	if J == 0 {
		goto p
	}
	Z = 0
	if J < Z {
		D = Z
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	ab = 48
	ac = b + ab
	a4 = m.G0
	g = a4 - ab
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	ad = g + aa
	Fn2994(m, ad)
	a = m.M
	a5 = Fn3065(m, ad, 17038878, ac)
	a = m.M
	if -1 < a5 {
		goto q
	}
	Fn2998(m, g+12)
	a = m.M
	ae = 0
r:
	m.G0 = g + 48
	D = ae
f:
	m.G0 = b + 64
	return D
p:
	af = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if af != 0 {
		goto s
	}
	K = 0
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	c = u + K
	if c != 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = 12
	ba = *(*int32)(unsafe.Add(a, uint32(a9+ag)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bc = m.G0
	h = bc - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	ah = h + ag
	Fn2994(m, ah)
	a = m.M
	bd = Fn3065(m, ah, 17037326, b)
	a = m.M
	if -1 < bd {
		goto v
	}
	Fn2998(m, h+12)
	a = m.M
	ai = 0
w:
	m.G0 = h + 48
	B = ai
g:
	bR = Fn4125(m)
	a = m.M
	aU = Fn4796(m)
	a = m.M
	if aU == 0 {
		goto a
	}
	s = Fn1801(m, aU, 20276392)
	a = m.M
	if s == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+87))))
	if bT&2 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if T+-1 < 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s+12)))
	U = T<<2 + bU + -4
	C = T
x:
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if bV == l0 {
		goto y
	}
	aV = C + -1
	if aV < 1 {
		goto a
	}
	U = U + -4
	C = aV
	goto x
n:
	V = Fn1801(m, E, 20276392)
	a = m.M
	if V != 0 {
		t = V
		goto z
	}
	F = -1
	aX = Fn4117(m)
	a = m.M
	if aX != 0 {
		o = F
		goto d
	}
	W = 0
	G = Fn1558(m, W)
	a = m.M
	if G == W {
		o = F
		goto d
	}
	aY = Fn1804(m, E, 20276392, G)
	a = m.M
	if aY < 0 {
		o = F
		goto d
	}
	t = G
z:
	H = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if H+-1 < 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	I = H<<2 + aZ + -4
	X = H
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == l0 {
		o = 1
		goto d
	}
	Y = X + -1
	if 1 <= Y {
		I = I + -4
		X = Y
		goto B
	}
A:
	a1 = Fn1567(m, t, l0)
	a = m.M
	o = a1 >> 31
d:
	J = o
	goto o
q:
	a6 = Fn3011(m, g+12)
	a = m.M
	ae = a6
	goto r
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	K = a7
	goto t
u:
	if c != 0 {
		goto C
	}
	d = 20309452
h:
	if d == 0 {
		goto D
	}
	if 1 <= u {
		goto E
	}
	z = 0
F:
	if K == 0 {
		goto i
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = l0 + 16
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	bu = Fn1785(m, bt, b+52, b+60, b+56, ax)
	a = m.M
	if bu == 0 {
		r = z
		goto e
	}
	Q = z<<2 + d + 16
	R = z
G:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	az = b + 32
	bx = m.G0
	i = bx - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = az
	aA = i + 12
	Fn2994(m, aA)
	a = m.M
	by = Fn3065(m, aA, 16979956, az)
	a = m.M
	if -1 < by {
		goto H
	}
	Fn2998(m, i+12)
	a = m.M
	j = 0
I:
	m.G0 = i + 48
	if j == 0 {
		goto J
	}
	if R < c {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		r = -1
		goto e
	}
	S = -1
	aC = aB + S
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		r = S
		goto e
	}
	Fn2144(m, j)
	a = m.M
	r = S
e:
	if r == c {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4116(m, bC, 16881576)
	a = m.M
J:
	e = 0
b:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		B = e
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		B = e
		goto g
	}
	Fn2144(m, d)
	a = m.M
	B = e
	goto g
v:
	be = Fn3011(m, h+12)
	a = m.M
	ai = be
	goto w
E:
	au = u
	y = 16
L:
	br = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+y)))
	av = Fn2153(m, bs)
	a = m.M
	if av != 0 {
		goto M
	}
	e = 0
	goto b
D:
	bl = Fn4125(m)
	a = m.M
	as = Fn4796(m)
	a = m.M
	if as == 0 {
		goto c
	}
	q = Fn1801(m, as, 20276392)
	a = m.M
	if q == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&2 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O+-1 < 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q+12)))
	P = O<<2 + bo + -4
	x = O
N:
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if bp == l0 {
		goto O
	}
	at = x + -1
	if at < 1 {
		goto c
	}
	P = P + -4
	x = at
	goto N
C:
	if !(-1 < c) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto h
	}
	if 20 < uint32(c) {
		goto P
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[13]))
	v = bg + c<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	if w == bf {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))) = bi + -1
	Fn2197(m, w)
	a = m.M
	L = w
Q:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	p = L
R:
	al = c << 2
	if al == 0 {
		goto S
	}
	base.MemoryFill(m, p+16, int32(0), al)
S:
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	an = *(*int32)(unsafe.Add(a, uint32(am+3836)))
	ao = an + 4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	N = p + -8
	*(*int32)(unsafe.Add(a, uint32(ap))) = N
	aq = p + -4
	bj = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap | bj&3
	ar = am + 3824
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	*(*int32)(unsafe.Add(a, uint32(ao))) = N
	d = p
	goto h
k:
	d = 0
	goto h
T:
	ak = Fn4137(m)
	a = m.M
	if ak != 0 {
		p = ak
		goto R
	}
	goto k
j:
	aj = Fn4222(m, 20216096, c)
	a = m.M
	if aj != 0 {
		L = aj
		goto Q
	}
	goto k
P:
	if 536870907 < uint32(c) {
		goto T
	}
	goto j
U:
	D = 0
	goto f
c:
	Fn4105(m, bl)
	a = m.M
	goto U
O:
	bq = Fn1573(m, q, x+-1, x, 0)
	a = m.M
	goto c
V:
	z = u
	goto F
M:
	*(*int32)(unsafe.Add(a, uint32(d+y))) = av
	aw = au + -1
	if aw != 0 {
		au = aw
		y = y + 4
		goto L
	}
	goto V
i:
	aE = 0
	aF = 17053331
	aG = Fn12685(m, aF)
	a = m.M
	if -1 < aG {
		goto W
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bE, 16900328)
	a = m.M
	k = bD
X:
	if k == 0 {
		e = aE
		goto b
	}
	f = Fn574(m, d, 16927446)
	a = m.M
	if f != 0 {
		goto Y
	}
	l = 0
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto l
	}
	Fn2144(m, k)
	a = m.M
l:
	if l == 0 {
		e = aE
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aN = 12
	bM = *(*int32)(unsafe.Add(a, uint32(bL+aN)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	aO = b + 16
	bO = m.G0
	n = bO - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aO
	aP = n + aN
	Fn2994(m, aP)
	a = m.M
	bP = Fn3065(m, aP, 17036829, aO)
	a = m.M
	if -1 < bP {
		goto aa
	}
	Fn2998(m, n+12)
	a = m.M
	A = 0
ab:
	m.G0 = n + 48
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		e = A
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		e = A
		goto b
	}
	Fn2144(m, l)
	a = m.M
	e = A
	goto b
ac:
	r = aD
	goto e
H:
	bz = Fn3011(m, i+12)
	a = m.M
	j = bz
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	aD = R + 1
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	bB = Fn1785(m, bA, b+52, b+60, b+56, 0)
	a = m.M
	if bB != 0 {
		Q = Q + 4
		R = aD
		goto G
	}
	goto ac
W:
	aH = 0
	bF = Fn3050(m, aF, aG, 1, aH, aH)
	a = m.M
	k = bF
	goto X
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if bH&2 == 0 {
		goto ad
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aI = bI
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bK = Fn3163(m, k, aI, bJ)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	l = bK
	goto Z
ad:
	aI = f + 16
	goto ae
aa:
	bQ = Fn3011(m, n+12)
	a = m.M
	A = bQ
	goto ab
af:
	D = B
	goto f
a:
	Fn4105(m, bR)
	a = m.M
	goto af
y:
	bW = Fn1573(m, s, C+-1, C, 0)
	a = m.M
	goto a
}
func Fn8082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, aa, ab, b, ac, i, k, ad, ae, af, D, ag, E, ah, l, F int32
	var G, n, ai, j, o, p, aj, ak, q, f, H, r, s, t, u, I int32
	var v, g, w, al, x, J, am, K, y, L, N, e, O, h, P, Q int32
	var an, z, R, ao, S, ap, A, T, aq, U, V, W, X, B, C, Y int32
	var ar, Z, c int32
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aa == 0 {
		c = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ab == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		c = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac != l0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch i + -57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		c = d
		goto a
	default:
	}
	if i == 666 {
		goto c
	}
	if i != 42 {
		c = d
		goto a
	}
c:
	if l1 == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		c = d
		goto a
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(E) <= uint32(l2) {
		goto f
	}
	o = l1
	p = l2
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	Fn8083(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(q) < 3 {
		C = q
		goto g
	}
	f = q
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if f&1 != 0 {
		goto i
	}
	K = H
	y = g
	L = f + -2
j:
	if f == 3 {
		W = y
		goto k
	}
	N = K
	e = y
	O = L
l:
	h = 1
	P = I + e
	Q = 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	z = int32(int64(N<<(uint(v)%32))^int64(an)) & u
	R = t + z<<(uint(h)%32)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*uint16)(unsafe.Add(a, uint32(s+r&e<<(uint(h)%32)))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(e)
	S = e + h
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	A = int32(int64(z<<(uint(v)%32))^int64(ap)) & u
	T = t + A<<(uint(h)%32)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(s+r&S<<(uint(h)%32)))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(S)
	U = e + Q
	V = O + -2
	if V != 0 {
		N = A
		e = U
		O = V
		goto l
	}
	W = U
k:
	X = 2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	Fn8083(m, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(X) < uint32(B) {
		f = B
		goto h
	}
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 8589934592
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = ar + C
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	c = Y
a:
	return c
b:
	o = l1 + (l2 - j)
	p = j
	goto d
e:
	if i != 42 {
		c = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ad != 0 {
		c = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	af = Fn8072(m, ae, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(D) <= uint32(l2) {
		j = D
		goto b
	}
	o = l1
	p = l2
	goto d
f:
	if k != 0 {
		j = E
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = ah<<1 + -2
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(l+F))) = uint16(G)
	if l == G {
		goto m
	}
	base.MemoryFill(m, F, int32(0), l)
m:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = ai
	goto b
i:
	w = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I+g+2))))
	x = int32(int64(H<<(uint(v)%32))^int64(al)) & u
	J = t + x<<(uint(w)%32)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(s+r&g<<(uint(w)%32)))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(g)
	K = x
	y = g + w
	L = f + -3
	goto j
}
func Fn8353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, b, e, c, K, d, k, l, L, N, n, O, P, Q, o, p int32
	var q, r, s, t, R, S, u, i, T, U, v, w, x, y, z, V int32
	var A, W, X, B, Y, C, Z, g, aa, h, ab, D, E, F, ac, ad int32
	var ae, af, G, ag, ah, ai, aj, j, H, ak, al, am, I, an, ao, ap int32
	var aq, f int32
	_ = T
	J = m.G0
	b = J - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	if e != 0 {
		goto e
	}
	f = 23
a:
	m.G0 = b + 64
	return f
e:
	c = *(*int32)(unsafe.Add(a, uint32(e+12)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+33))))
	if K != 0 {
		goto f
	}
	d = l0
g:
	k = *(*int32)(unsafe.Add(a, uint32(d+516)))
	if k != 0 {
		d = k
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+628)))
	if l == 0 {
		v = e
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+616)))
	N = *(*int32)(unsafe.Add(a, uint32(d+624)))
	n = *(*int32)(unsafe.Add(a, uint32(d+620)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 6807
	*(*int32)(unsafe.Add(a, uint32(b+40))) = P
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 16990337
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 17063712
	if O != 0 {
		goto i
	}
	o = 17051450
j:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = o
	p = n + -1
	q = base.B2i32(l == 1) & base.B2i32(10 < p)
	if q != 0 {
		goto k
	}
	r = 17063712
l:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = r
	s = 16
	if q != 0 {
		goto m
	}
	t = p << 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+s))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = m.G0
	u = 16
	i = S - u
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	T = Fn12717(m, R, 17058760, b)
	a = m.M
	m.G0 = i + u
	U = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	v = U
h:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(w)
	x = 8
	y = *(*int32)(unsafe.Add(a, uint32(v+x)))
	z = l0 + 332
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = V
	*(*int32)(unsafe.Add(a, uint32(l0+320))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	A = d + 620
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = W + -1
	if y != 0 {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	if X != 0 {
		goto p
	}
	B = 4468
q:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = B
o:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+632))) = uint8(Y)
	f = w
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = C + Z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = C + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	if ab != 1 {
		goto r
	}
	D = l0 + 244
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 60
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, E, g, h, F)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = 0
	ag = Fn8326(m, l0, ae, g, h, ad, af, F, G, G, 1)
	a = m.M
	j = ag
s:
	if j != 0 {
		f = j
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h == H {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch ak + -1 {
	case 0:
		goto t
	default:
	case 2:
		goto c
	}
b:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+33))) = uint8(I)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	if an != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	if ao == ap {
		goto d
	}
	f = 13
	goto a
i:
	o = 17051453
	goto j
k:
	r = 17052474
	goto l
m:
	t = s
	goto n
p:
	B = 4456
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+244)))
	aj = Fn8349(m, l0, ah, ai, g, h, b+60, 0, 1)
	a = m.M
	j = aj
	goto s
c:
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = H - am
	f = 0
	goto a
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+632))))
	if al == 0 {
		goto b
	}
	goto c
d:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+632))) = uint8(aq)
	f = I
	goto a
}
func Fn8694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, k, D, c, E, F, q, G, H, I, r, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, f, s, h, i, o, t, u, p, v, w, ah, ai, d, aj int32
	var ak, al, am, an, x, l, n, j, g, ao, ap, aq, ar, e, y, as int32
	var z, A, B, b int32
	var at, au, av, aw int64
	C = m.G0
	k = C - 16
	m.G0 = k
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D != c {
		goto f
	}
	b = 0
a:
	m.G0 = k + 16
	return b
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if E == c {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == c {
		b = 3
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if G == c {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if H == c {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if I != c {
		goto j
	}
	b = 12
	goto a
g:
	if l1 != 0 {
		goto k
	}
	q = 2
l:
	b = q
	goto a
k:
	q = 1
	goto l
h:
	if l1 != 0 {
		goto m
	}
	B = 5
n:
	b = B
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if J != c {
		goto o
	}
	b = 17
	goto a
i:
	if l1 != 0 {
		goto p
	}
	r = 9
q:
	b = r
	goto a
p:
	r = 8
	goto q
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if K == c {
		b = 18
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == L {
		b = 19
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == N {
		b = 20
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == O {
		b = 6
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == P {
		b = 7
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Q == c {
		b = 10
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if R == c {
		b = 13
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if S == c {
		b = 14
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if T == c {
		b = 15
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == U {
		b = 16
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if V == c {
		b = 21
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if W == c {
		b = 22
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if X == c {
		b = 23
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if Y == c {
		b = 24
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Z == c {
		b = 11
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aa == c {
		b = 25
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ab == c {
		b = 26
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ac == c {
		b = 34
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == ad {
		b = 33
		goto a
	}
	ae = Fn8705(m, l1)
	a = m.M
	if ae != 0 {
		b = 27
		goto a
	}
	af = Fn8706(m, l1)
	a = m.M
	if af != 0 {
		b = 28
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 != 0 {
		goto r
	}
	p = 0
d:
	v = p
s:
	if v != 0 {
		b = 29
		goto a
	}
	w = 30
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == ah {
		b = w
		goto a
	}
	ai = m.G0
	d = ai - 96
	m.G0 = d
	if l1 != 0 {
		goto t
	}
	g = 0
b:
	m.G0 = d + 96
	if g != 0 {
		b = w
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != ao {
		goto u
	}
	b = 31
	goto a
r:
	f = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
v:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	o = base.B2i32(h == f)
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		p = o
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		p = o
		goto d
	}
	Fn2144(m, f)
	a = m.M
	v = o
	goto s
w:
	at = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d))) = aw
	Fn8600(m, 20105300, 43, d, 19575860, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = Fn595(m, aj)
	a = m.M
	if !(ak <= 0) {
		g = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19759534
	al = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 95
	if al != 2 {
		goto x
	}
	x = 20539684
y:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j {
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = j + 1
	if j == 1073741823 {
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	if j != 0 {
		g = l
		goto b
	}
	Fn2144(m, n)
	a = m.M
	g = l
	goto b
x:
	Fn8825(m, d+48, 20539680, d)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if am != 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	x = an
	goto y
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == ap {
		b = 32
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == aq {
		b = 35
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c == ar {
		b = 36
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if e == 0 {
		b = 39
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	as = Fn8694(m, l0, 0, k+12)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	b = as & 255
	goto a
m:
	B = 4
	goto n
}
func Fn9181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch b {
	default:
		c = Fn8815(m, l1, 19760756, 4)
		a = m.M
		return c
	case 1:
		d = Fn8815(m, l1, 19761052, 3)
		a = m.M
		return d
	case 2:
		e = Fn8815(m, l1, 19619392, 12)
		a = m.M
		return e
	case 3:
		f = Fn8815(m, l1, 19764077, 4)
		a = m.M
		return f
	case 4:
		g = Fn8815(m, l1, 19760852, 5)
		a = m.M
		return g
	case 5:
		h = Fn8815(m, l1, 19619404, 14)
		a = m.M
		return h
	case 6:
		i = Fn8815(m, l1, 19760452, 7)
		a = m.M
		return i
	case 7:
		j = Fn8815(m, l1, 19593564, 8)
		a = m.M
		return j
	case 8:
		k = Fn8815(m, l1, 19593572, 3)
		a = m.M
		return k
	case 9:
		l = Fn8815(m, l1, 19619418, 12)
		a = m.M
		return l
	case 10:
		n = Fn8815(m, l1, 20088957, 5)
		a = m.M
		return n
	case 11:
		o = Fn8815(m, l1, 19619430, 9)
		a = m.M
		return o
	case 12:
		p = Fn8815(m, l1, 19593596, 4)
		a = m.M
		return p
	case 13:
		q = Fn8815(m, l1, 19593722, 5)
		a = m.M
		return q
	case 14:
		r = Fn8815(m, l1, 20087274, 3)
		a = m.M
		return r
	case 15:
		s = Fn8815(m, l1, 19593600, 9)
		a = m.M
		return s
	case 16:
		t = Fn8815(m, l1, 19582851, 5)
		a = m.M
		return t
	case 17:
		u = Fn8815(m, l1, 19593618, 4)
		a = m.M
		return u
	case 18:
		v = Fn8815(m, l1, 19593622, 10)
		a = m.M
		return v
	case 19:
		w = Fn8815(m, l1, 19619439, 12)
		a = m.M
		return w
	case 20:
		x = Fn8815(m, l1, 19593644, 7)
		a = m.M
		return x
	case 21:
		y = Fn8815(m, l1, 19593575, 8)
		a = m.M
		return y
	case 22:
		z = Fn8815(m, l1, 19593592, 4)
		a = m.M
		return z
	case 23:
		A = Fn8815(m, l1, 19590884, 4)
		a = m.M
		return A
	case 24:
		B = Fn8815(m, l1, 19593583, 9)
		a = m.M
		return B
	case 25:
		C = Fn8815(m, l1, 19580710, 3)
		a = m.M
		return C
	case 26:
		D = Fn8815(m, l1, 19619451, 14)
		a = m.M
		return D
	case 27:
		E = Fn8815(m, l1, 19619465, 21)
		a = m.M
		return E
	case 28:
		F = Fn8815(m, l1, 19579418, 9)
		a = m.M
		return F
	case 29:
		G = Fn8815(m, l1, 19582856, 4)
		a = m.M
		return G
	case 30:
		H = Fn8815(m, l1, 19593609, 9)
		a = m.M
		return H
	case 31:
		I = Fn8815(m, l1, 19594627, 4)
		a = m.M
		return I
	case 32:
		J = Fn8815(m, l1, 19778194, 7)
		a = m.M
		return J
	case 33:
		K = Fn8815(m, l1, 19581915, 4)
		a = m.M
		return K
	case 34:
		L = Fn8815(m, l1, 19593727, 7)
		a = m.M
		return L
	case 35:
		N = Fn8815(m, l1, 19619486, 12)
		a = m.M
		return N
	case 36:
		O = Fn8815(m, l1, 19619498, 12)
		a = m.M
		return O
	case 37:
		P = Fn8815(m, l1, 19619510, 12)
		a = m.M
		return P
	case 38:
		Q = Fn8815(m, l1, 19619522, 12)
		a = m.M
		return Q
	case 39:
		R = Fn8815(m, l1, 19944189, 7)
		a = m.M
		return R
	}
}
func Fn9190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, ax, b, ay, az, G, aA, aB, f, H, I, aC, aD, aE, aF, J int32
	var j, aG, aH, aI, d, D, K, L, N, E, O, k, F, P, s, aJ int32
	var aK, aL, t, Q, R, S, aM, g, aN, aO, aP, T, aQ, aR, h, U int32
	var V, aS, aT, aU, aV, W, l, X, e, aW, aX, Y, u, aY, aZ, a0 int32
	var a1, n, Z, aa, a2, a3, a4, a5, v, ab, a6, ac, c, a7, o, w int32
	var ad, ae, af, x, i, a8, y, a9, p, z, ba, bb, bc, q, ag, ah int32
	var ai, aj, ak, al, am, an, ao int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, ap, bB, bC, bD, bE, aq int64
	var ar, bF, r, A, B, as, C, at, au, av float64
	_, _ = aw, aN
	aw = 0
	ax = m.G0
	b = ax - 112
	m.G0 = b
	bd = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	ay = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if ay == 2 {
		J = 20507908
		goto o
	}
	az = 20507904
	G = b + 52
	aA = 0
	aB = m.G0
	f = aB - 32
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = aA
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	aC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	be = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = be
	aD = *(*int32)(unsafe.Add(a, _consts[158]))
	if aD != 2 {
		goto p
	}
	Fn4273(m, I)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = H
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if aF == aE {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 32
	J = 20507908
o:
	j = b + 8
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	aI = m.G0
	d = aI - 64
	m.G0 = d
	if l2 == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if K < 1073741824 {
		E = D
		O = K
		goto e
	}
	k = D
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	F = 0
	P = Fn873(m, aH, d+8, -2147483646, F)
	a = m.M
	if P == F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	Q = F
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	m.G0 = d + 64
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM != 1 {
		goto t
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
p:
	Fn8670(m, az, f+8)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
	k = E
	goto f
q:
	L = 20198636
	N = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < N {
		k = L
		goto f
	}
	E = L
	O = N
	goto e
r:
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[161]))
	if aK == 2 {
		goto v
	}
	Fn8564(m, d+63)
	a = m.M
v:
	aL = *(*int32)(unsafe.Add(a, _consts[162]))
	if aJ == aL {
		goto w
	}
	Fn8565(m, d+24, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1
x:
	t = d + 24
	bf = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bi
	Q = 1
	goto s
w:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	Fn8566(m, d+24)
	a = m.M
	goto x
t:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 20198636 {
		goto y
	}
	aN = 0
	bn = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	aO = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if aO == 2 {
		W = 20507924
		goto z
	}
	aP = 20507920
	T = b + 52
	aQ = 0
	aR = m.G0
	h = aR - 32
	m.G0 = h
	U = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = aQ
	V = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	aS = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aS
	bo = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bo
	aT = *(*int32)(unsafe.Add(a, _consts[164]))
	if aT != 2 {
		goto A
	}
	Fn4273(m, V)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = U
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if aV == aU {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = h + 32
	W = 20507924
z:
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	e = Fn873(m, l, b+52, -2147483647, 0)
	a = m.M
	if e != 0 {
		goto i
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aX + 88
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	if u == 0 {
		goto C
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aZ = *(*int32)(unsafe.Add(a, _consts[161]))
	if aZ == 2 {
		goto D
	}
	a0 = 0
	a1 = m.G0
	n = a1 - 16
	m.G0 = n
	Z = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = a0
	aa = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 111
	a2 = *(*int32)(unsafe.Add(a, _consts[161]))
	if a2 != 2 {
		goto E
	}
	Fn4273(m, aa)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = Z
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if a4 == a3 {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = n + 16
D:
	a5 = *(*int32)(unsafe.Add(a, _consts[162]))
	if aY == a5 {
		goto F
	}
	v = b + 72
	ab = 0
	a6 = m.G0
	ac = 48
	c = a6 - ac
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ab)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a7)
	Fn11411(m, c+36, c+47)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bs
	m.G0 = c + ac
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	if e != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = b + 72
	bt = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
b:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto a
	}
H:
	Fn2144(m, g)
	a = m.M
	goto a
F:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	o = b + 72
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto I
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
A:
	Fn8670(m, aP, h+8)
	a = m.M
	goto h
E:
	Fn11406(m, n+4)
	a = m.M
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ad)
	goto i
G:
	i = b + 8
	a8 = m.G0
	y = a8 - 48
	m.G0 = y
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a9 == 20182860 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = p + 1
	if p == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = p
	if p != 0 {
		goto c
	}
	Fn2144(m, 20182860)
	a = m.M
c:
	ar = Fn1341(m, e)
	a = m.M
	if base.F64_eq(ar, float64(-1)) != 0 {
		goto K
	}
L:
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = ar
M:
	ap = 0
N:
	*(*int64)(unsafe.Add(a, uint32(i))) = ap
	m.G0 = y + 48
	r = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bB != 1 {
		goto O
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
K:
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bb = *(*int32)(unsafe.Add(a, _consts[161]))
	if bb == 2 {
		goto P
	}
	Fn8564(m, y+47)
	a = m.M
P:
	bc = *(*int32)(unsafe.Add(a, _consts[162]))
	if ba != bc {
		goto Q
	}
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bF
	goto M
Q:
	q = y + 8
	Fn8565(m, q, z)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bA
	ap = 1
	goto N
O:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aq = base.I64_reinterpret_f64(r)
	ak = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if 1074 < uint32(ak) {
		au = r
		goto m
	}
	if 1021 < uint32(ak) {
		goto R
	}
	av = base.F64_mul(r, float64(0))
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_trunc_sat_f64_s(av)
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	goto H
m:
	av = au
	goto S
R:
	A = base.F64_abs(r)
	B = base.F64_sub(base.F64_add(base.F64_add(A, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), A)
	if base.F64_gt(B, float64(0.5)) == 0 {
		goto T
	}
	C = base.F64_add(base.F64_add(A, B), float64(-1))
n:
	if aq < 0 {
		goto U
	}
	at = C
V:
	au = at
	goto m
T:
	as = base.F64_add(A, B)
	if base.F64_le(B, float64(-0.5)) == 0 {
		C = as
		goto n
	}
	C = base.F64_add(as, float64(1))
	goto n
U:
	at = base.F64_neg(C)
	goto V
}
func Fn9443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, D, b, E, F, j, G, H, f, k, l, I, J, K, L, n int32
	var N, O, P, d, Q, o, p, R, S, T, U, h, V, W, X, q int32
	var r, Y, i, s, t, e, u, v, w, x, Z, aa, ab, ac, y, z int32
	var g, A, ad, ae, c, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, B, ar, as, at int64
	_, _ = C, W
	C = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	ag = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ag
	E = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if E == 2 {
		n = 20511356
		goto f
	}
	F = 20511352
	j = b + 64
	G = 0
	H = m.G0
	f = H - 32
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = G
	l = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	ah = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	J = *(*int32)(unsafe.Add(a, _consts[166]))
	if J != 2 {
		goto g
	}
	Fn4273(m, l)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = k
	L = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if L == K {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 32
	n = 20511356
f:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9338(m, b+24, N, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 1 {
		goto h
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
g:
	Fn8670(m, F, f+8)
	a = m.M
	goto d
i:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn9226(m, b+24, b+64, l2, l3)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 0 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
b:
	u = 8
	Fn9431(m, b+u, e+u)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	B = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B | base.I64_extend_i32_u(int32(19608912))
	v = b + 24
	Fn8591(m, b+64, 16968084, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Fn9480(m, v, l1)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = at
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + -1
	if z != y {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Fn8868(m, g+8)
	a = m.M
	if g == -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A + -1
	if A != 1 {
		goto c
	}
	Fn12725(m, g)
	a = m.M
c:
	if w == 0 {
		goto a
	}
	Fn12726(m, x)
	a = m.M
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		e = i
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		e = i
		goto b
	}
	Fn2144(m, d)
	a = m.M
	e = i
	goto b
j:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if R == 3 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	switch S {
	default:
	case 2:
		goto n
	case 3:
		goto e
	}
	T = 0
	U = 2
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(U)
	h = Fn12722(m, 112)
	a = m.M
	if h == T {
		goto o
	}
	V = 32
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	W = 0
	X = 3
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(X)
	*(*int32)(unsafe.Add(a, _consts[168])) = h
e:
	q = *(*int32)(unsafe.Add(a, _consts[168]))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r <= -1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[168]))
	e = Y
	goto b
n:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn12723(m, 112)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	af = 18
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn9444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, D, b, E, F, j, G, H, f, k, l, I, J, K, L, n int32
	var N, O, P, d, Q, o, p, R, S, T, U, h, V, W, X, q int32
	var r, Y, i, s, t, e, u, v, w, x, Z, aa, ab, ac, y, z int32
	var g, A, ad, ae, c, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, B, ar, as, at int64
	_, _ = C, W
	C = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	ag = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ag
	E = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if E == 2 {
		n = 20511372
		goto f
	}
	F = 20511368
	j = b + 64
	G = 0
	H = m.G0
	f = H - 32
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = G
	l = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	ah = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	J = *(*int32)(unsafe.Add(a, _consts[170]))
	if J != 2 {
		goto g
	}
	Fn4273(m, l)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = k
	L = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if L == K {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 32
	n = 20511372
f:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9338(m, b+24, N, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 1 {
		goto h
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
g:
	Fn8670(m, F, f+8)
	a = m.M
	goto d
i:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn9226(m, b+24, b+64, l2, l3)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 0 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
b:
	u = 8
	Fn9431(m, b+u, e+u)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	B = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B | base.I64_extend_i32_u(int32(19608920))
	v = b + 24
	Fn8591(m, b+64, 16968084, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Fn9480(m, v, l1)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = at
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + -1
	if z != y {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Fn8868(m, g+8)
	a = m.M
	if g == -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A + -1
	if A != 1 {
		goto c
	}
	Fn12725(m, g)
	a = m.M
c:
	if w == 0 {
		goto a
	}
	Fn12726(m, x)
	a = m.M
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		e = i
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		e = i
		goto b
	}
	Fn2144(m, d)
	a = m.M
	e = i
	goto b
j:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if R == 3 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	switch S {
	default:
	case 2:
		goto n
	case 3:
		goto e
	}
	T = 0
	U = 2
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(U)
	h = Fn12722(m, 112)
	a = m.M
	if h == T {
		goto o
	}
	V = 32
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	W = 0
	X = 3
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(X)
	*(*int32)(unsafe.Add(a, _consts[168])) = h
e:
	q = *(*int32)(unsafe.Add(a, _consts[168]))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r <= -1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[168]))
	e = Y
	goto b
n:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn12723(m, 112)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	af = 19
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn9497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bh, b, d, c, aH, aI, am, aJ, aK, aL, bi, bj, af, n, aM, ag int32
	var aN, aO, az, aP, bk, bl, aA, aB, aC, aQ, aR, aS, aT, aU, aD, an int32
	var aV, aW, bm, aX, ao, aY, bn, aZ, bo, a0, bp, bq, a1, a2, a3 int32
	var br, a4, bs, bt, aE, a5, a6, bu, bv, bw, bx, ap, aq, ah, ai, v int64
	var w, x, y, z, A, B, aj, ak, o, by, bz, bA, f, C, D, E int64
	var F, G, H, I, bB, bC, g, p, bD, a7, bE, h, J, K, L, N int64
	var O, P, Q, a8, bF, i, q, a9, ba, bG, j, R, S, T, U, V int64
	var W, X, bH, k, r, bb, u, al, ar, as, at, au, av, aw, ax, s int64
	var l, Y, Z, aa, ab, ac, ad, ae, e, t, bc, bd, aF, be, bf, ay int64
	var bg, aG, bI, bJ int64
	_ = bj
	bh = m.G0
	b = bh - 32
	m.G0 = b
	br = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = (a4 + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto e
	}
	if 1 < uint32(c) {
		goto f
	}
	a5 = 0
	if c != 1 {
		ap = a5
		aq = a5
		goto a
	}
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = a6
	aq = a6
a:
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = ah ^ ap
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ak = aj ^ aq
	o = (ai<<(uint(v)%64) | ai&w<<(uint(x)%64) | (ai&y<<(uint(z)%64) | ai&A<<(uint(B)%64)) | (int64(uint64(ah)>>(uint(B)%64))&A | int64(uint64(ah)>>(uint(z)%64))&y | (int64(uint64(ah)>>(uint(x)%64))&w | int64(uint64(ah)>>(uint(v)%64))))) * (ak ^ -1)
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_rotl(o<<(uint(v)%64)|o&w<<(uint(x)%64)|(o&y<<(uint(z)%64)|o&A<<(uint(B)%64))|(int64(uint64(o)>>(uint(B)%64))&A|int64(uint64(o)>>(uint(z)%64))&y|(int64(uint64(o)>>(uint(x)%64))&w|int64(uint64(o)>>(uint(v)%64))))^(by+aE)^(ak<<(uint(v)%64)|ak&w<<(uint(x)%64)|(ak&y<<(uint(z)%64)|ak&A<<(uint(B)%64))|(int64(uint64(aj)>>(uint(B)%64))&A|int64(uint64(aj)>>(uint(z)%64))&y|(int64(uint64(aj)>>(uint(x)%64))&w|int64(uint64(aj)>>(uint(v)%64)))))*ai, int64(23))
c:
	al = u ^ 255
	ar = 56
	as = 65280
	at = 40
	au = 16711680
	av = 24
	aw = 4278190080
	ax = 8
	s = (al<<(uint(ar)%64) | al&as<<(uint(at)%64) | (al&au<<(uint(av)%64) | al&aw<<(uint(ax)%64)) | (int64(uint64(u)>>(uint(ax)%64))&aw | int64(uint64(u)>>(uint(av)%64))&au | (int64(uint64(u)>>(uint(at)%64))&as | int64(uint64(u)>>(uint(ar)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s<<(uint(ar)%64) | s&as<<(uint(at)%64) | (s&au<<(uint(av)%64) | s&aw<<(uint(ax)%64)) | (int64(uint64(s)>>(uint(ax)%64))&aw | int64(uint64(s)>>(uint(av)%64))&au | (int64(uint64(s)>>(uint(at)%64))&as | int64(uint64(s)>>(uint(ar)%64)))) ^ al*3278503208170049880
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = (e<<(uint(Y)%64) | e&Z<<(uint(aa)%64) | (e&ab<<(uint(ac)%64) | e&ad<<(uint(ae)%64)) | (int64(uint64(e)>>(uint(ae)%64))&ad | int64(uint64(e)>>(uint(ac)%64))&ab | (int64(uint64(e)>>(uint(aa)%64))&Z | int64(uint64(e)>>(uint(Y)%64))))) * (l ^ -1)
	bc = base.I64_rotl((l<<(uint(Y)%64)|l&Z<<(uint(aa)%64)|(l&ab<<(uint(ac)%64)|l&ad<<(uint(ae)%64))|(int64(uint64(l)>>(uint(ae)%64))&ad|int64(uint64(l)>>(uint(ac)%64))&ab|(int64(uint64(l)>>(uint(aa)%64))&Z|int64(uint64(l)>>(uint(Y)%64)))))*e^(t<<(uint(Y)%64)|t&Z<<(uint(aa)%64)|(t&ab<<(uint(ac)%64)|t&ad<<(uint(ae)%64))|(int64(uint64(t)>>(uint(ae)%64))&ad|int64(uint64(t)>>(uint(ac)%64))&ab|(int64(uint64(t)>>(uint(aa)%64))&Z|int64(uint64(t)>>(uint(Y)%64))))), e)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bi != 0 {
		goto g
	}
	bj = Fn9522(m, l0, l0+16)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = int64(uint64(bc) >> 25)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = 0
	ag = af & base.I32_wrap_i64(bc)
	aN = aM
	aO = aM
	az = 0
h:
	aF = *(*int64)(unsafe.Add(a, uint32(n+ag)))
	be = aF ^ bd&127*72340172838076673
	bf = (be ^ -1) & (be + -72340172838076673) & -9187201950435737472
	if bf == 0 {
		goto i
	}
	ay = bf
j:
	aP = n + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(ay)))>>3)+ag)&af)*12
	bk = *(*int32)(unsafe.Add(a, uint32(aP+-4)))
	if c != bk {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aP+-8)))
	aA = 0
	if c == aA {
		aD = aA
		goto d
	}
	aB = d
	aC = bl
	aQ = c
l:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aR != aS {
		goto m
	}
	aT = 1
	aU = aQ + -1
	if aU != 0 {
		aB = aB + aT
		aC = aC + aT
		aQ = aU
		goto l
	}
	aD = aA
d:
	if aD == 0 {
		goto n
	}
k:
	bg = (ay + -1) & ay
	if bg != 0 {
		ay = bg
		goto j
	}
i:
	aG = aF & -9187201950435737472
	if aN == 1 {
		an = az
		goto o
	}
	if aG == 0 {
		goto p
	}
	an = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aG)))>>3) + ag) & af
o:
	if aG&(aF<<1) != 0 {
		goto q
	}
	a1 = 1
	a2 = an
r:
	a3 = aO + 8
	ag = (a3 + ag) & af
	aN = a1
	aO = a3
	az = a2
	goto h
e:
	if 16 < uint32(c) {
		goto s
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)))
	bA = *(*int64)(unsafe.Add(a, uint32(d)))
	f = bz ^ bA
	C = 56
	D = 65280
	E = 40
	F = 16711680
	G = 24
	H = 4278190080
	I = 8
	bB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(d+c+-8)))
	g = bB ^ bC
	p = (f<<(uint(C)%64) | f&D<<(uint(E)%64) | (f&F<<(uint(G)%64) | f&H<<(uint(I)%64)) | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))&F | (int64(uint64(f)>>(uint(E)%64))&D | int64(uint64(f)>>(uint(C)%64))))) * (g ^ -1)
	bD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_rotl(p<<(uint(C)%64)|p&D<<(uint(E)%64)|(p&F<<(uint(G)%64)|p&H<<(uint(I)%64))|(int64(uint64(p)>>(uint(I)%64))&H|int64(uint64(p)>>(uint(G)%64))&F|(int64(uint64(p)>>(uint(E)%64))&D|int64(uint64(p)>>(uint(C)%64))))^(bD+aE)^(g<<(uint(C)%64)|g&D<<(uint(E)%64)|(g&F<<(uint(G)%64)|g&H<<(uint(I)%64))|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64))&F|(int64(uint64(g)>>(uint(E)%64))&D|int64(uint64(g)>>(uint(C)%64)))))*f, int64(23))
	goto c
f:
	aH = d + c
	if !(3 < uint32(c)) {
		bu = int64(*(*uint8)(unsafe.Add(a, uint32(aH+-1))))
		bv = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
		ap = bv
		aq = bu
		goto a
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(aH+-4))))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ap = bx
	aq = bw
	goto a
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	aI = d + c + -16
	bE = *(*int64)(unsafe.Add(a, uint32(aI)))
	h = a7 ^ bE
	J = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	i = a8 ^ bF
	q = (h<<(uint(J)%64) | h&K<<(uint(L)%64) | (h&N<<(uint(O)%64) | h&P<<(uint(Q)%64)) | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))&N | (int64(uint64(h)>>(uint(L)%64))&K | int64(uint64(h)>>(uint(J)%64))))) * (i ^ -1)
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	am = d
	aJ = c
	ba = base.I64_rotl(q<<(uint(J)%64)|q&K<<(uint(L)%64)|(q&N<<(uint(O)%64)|q&P<<(uint(Q)%64))|(int64(uint64(q)>>(uint(Q)%64))&P|int64(uint64(q)>>(uint(O)%64))&N|(int64(uint64(q)>>(uint(L)%64))&K|int64(uint64(q)>>(uint(J)%64))))^(a9+aE)^(i<<(uint(J)%64)|i&K<<(uint(L)%64)|(i&N<<(uint(O)%64)|i&P<<(uint(Q)%64))|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64))&N|(int64(uint64(i)>>(uint(L)%64))&K|int64(uint64(i)>>(uint(J)%64)))))*h, int64(23))
t:
	bG = *(*int64)(unsafe.Add(a, uint32(am)))
	j = a7 ^ bG
	R = 56
	S = 65280
	T = 40
	U = 16711680
	V = 24
	W = 4278190080
	X = 8
	bH = *(*int64)(unsafe.Add(a, uint32(am)+8))
	k = a8 ^ bH
	r = (j<<(uint(R)%64) | j&S<<(uint(T)%64) | (j&U<<(uint(V)%64) | j&W<<(uint(X)%64)) | (int64(uint64(j)>>(uint(X)%64))&W | int64(uint64(j)>>(uint(V)%64))&U | (int64(uint64(j)>>(uint(T)%64))&S | int64(uint64(j)>>(uint(R)%64))))) * (k ^ -1)
	bb = base.I64_rotl(r<<(uint(R)%64)|r&S<<(uint(T)%64)|(r&U<<(uint(V)%64)|r&W<<(uint(X)%64))|(int64(uint64(r)>>(uint(X)%64))&W|int64(uint64(r)>>(uint(V)%64))&U|(int64(uint64(r)>>(uint(T)%64))&S|int64(uint64(r)>>(uint(R)%64))))^(ba+a9)^(k<<(uint(R)%64)|k&S<<(uint(T)%64)|(k&U<<(uint(V)%64)|k&W<<(uint(X)%64))|(int64(uint64(k)>>(uint(X)%64))&W|int64(uint64(k)>>(uint(V)%64))&U|(int64(uint64(k)>>(uint(T)%64))&S|int64(uint64(k)>>(uint(R)%64)))))*j, int64(23))
	aK = 16
	aL = aJ + -16
	if uint32(aK) < uint32(aL) {
		am = am + aK
		aJ = aL
		ba = bb
		goto t
	}
	u = bb
	goto c
p:
	a1 = 0
	a2 = az
	goto r
b:
	m.G0 = b + 32
	return
n:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bq == 0 {
		goto b
	}
	Fn12726(m, d)
	a = m.M
	goto b
m:
	aD = aR - aS
	goto d
q:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(n+an))))
	if aV < 0 {
		aX = aV
		ao = an
		goto u
	}
	bI = *(*int64)(unsafe.Add(a, uint32(n)))
	aW = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI&-9187201950435737472))) >> 3)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n+aW))))
	aX = bm
	ao = aW
u:
	aY = base.I32_wrap_i64(bd) & 127
	*(*uint8)(unsafe.Add(a, uint32(n+ao))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(n+(ao+-8)&af+8))) = uint8(aY)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn - aX&aZ
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bo + aZ
	a0 = n + (0-ao)*12 + -12
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bp
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = bJ
	goto b
}
func Fn9890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, h, r, i, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, e, J, K, L, N, O, P, Q, j, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var f, k, ai, aj, ak, al, am, an, c, l, ao, n, o, p, d, ap int32
	var aq, ar, as, at, au, av, aw, ax, g int32
	var ay, az int64
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19580037, 19)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if s != 0 {
		c = 1
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto d
	}
	u = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630303, 3)
	a = m.M
	if u != 0 {
		c = 1
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19589395, 10)
	a = m.M
	if y != 0 {
		c = 1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19776222, 2)
	a = m.M
	if C != 0 {
		c = 1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = Fn9162(m, D, E, F, G)
	a = m.M
	if H == 0 {
		goto c
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	ao = Fn8678(m, b+8, 19592732, 7, b+4, 4853)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	p = n | o
	if n != l {
		g = p
		goto b
	}
	if o&1 != 0 {
		g = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ap&128 != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 19630533, 2)
	a = m.M
	g = at
b:
	m.G0 = b + 32
	return g & 1
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Q&128 != 0 {
		goto f
	}
	j = 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19774836, 2)
	a = m.M
	if U != 0 {
		c = j
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19589405, 16)
	a = m.M
	if Y != 0 {
		c = j
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19776222, 2)
	a = m.M
	if ac != 0 {
		c = j
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = Fn9162(m, ad, ae, af, ag)
	a = m.M
	c = ah
	goto a
d:
	I = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630306, 3)
	a = m.M
	if I != 0 {
		c = 1
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	J = Fn9216(m, b+16, 19589395, 10)
	a = m.M
	if J != 0 {
		c = e
		goto a
	}
	K = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if K != 0 {
		c = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = Fn9162(m, L, N, b+16, 19630584)
	a = m.M
	if O != 0 {
		c = e
		goto a
	}
	P = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	if P != 0 {
		c = 1
		goto a
	}
	goto c
f:
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	k = 16
	ai = Fn9216(m, b+k, 19589405, k)
	a = m.M
	if ai != 0 {
		c = f
		goto a
	}
	aj = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if aj != 0 {
		c = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = Fn9162(m, ak, al, b+16, 19630584)
	a = m.M
	if am != 0 {
		c = f
		goto a
	}
	an = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	c = an
	goto a
e:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, 19774971, 1)
	a = m.M
	g = ax
	goto b
}
func Fn10048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, p, F, G, H, I, q, J, K, f, r, s, L, N, O int32
	var P, o, e, Q, t, R, c, S, u, l, T, U, V, n, i, j int32
	var W, g, X, v, w, h, Y, Z, aa, ab, ac, k, ad, ae, x, y int32
	var z, A, d, af, ag, B, C int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, D, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO int64
	_ = G
	E = m.G0
	b = E - 176
	m.G0 = b
	Fn10069(m, b+120, l1)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch p + 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	al = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ao
	F = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	G = 0
	ap = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ap
	H = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 175
	if H == 2 {
		o = 20513620
		goto h
	}
	I = 20513616
	q = b + 160
	J = 0
	K = m.G0
	f = K - 32
	m.G0 = f
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = J
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	N = *(*int32)(unsafe.Add(a, _consts[172]))
	if N != 2 {
		goto i
	}
	Fn4273(m, s)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = r
	P = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if P == O {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = f + 32
	o = 20513620
h:
	e = b + 72
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 0
	R = m.G0
	c = R - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = Fn1799(m, Q, S, c+8)
	a = m.M
	if u < t {
		goto j
	}
	if u != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+80, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
b:
	m.G0 = c + 64
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	h = b + 16
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y != -1 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Z == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn12725(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ab == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, ac)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if k == 0 {
		goto c
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[159]))
	if ad < ae {
		goto p
	}
	Fn8601(m, k)
	a = m.M
a:
	m.G0 = b + 176
	return
q:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8672(m, 19631636, 43, 19618112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
i:
	Fn8670(m, I, f+8)
	a = m.M
	goto e
r:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 1073741824 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	goto b
j:
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = *(*int32)(unsafe.Add(a, _consts[161]))
	if U == 2 {
		goto u
	}
	Fn8564(m, c+63)
	a = m.M
u:
	V = *(*int32)(unsafe.Add(a, _consts[162]))
	if T == V {
		goto r
	}
	Fn8565(m, c+24, l)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	n = c + 24
	ar = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	goto b
t:
	Fn8566(m, c+24)
	a = m.M
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
w:
	z = 8
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9805(m, b+z, A+z)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	D = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D | base.I64_extend_i32_u(b+64)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D | base.I64_extend_i32_u(int32(19618128))
	Fn8591(m, b+160, 16968084, b+72)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aI
	d = Fn12723(m, 112)
	a = m.M
	if d == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 59
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = aN
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = aO
	ag = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	Fn9804(m, b+72, b+60, l2, l3)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 1 {
		goto w
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
c:
	goto a
m:
	Fn9357(m, h)
	a = m.M
	goto c
p:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
	goto a
}
func Fn10049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, an, b, ao, ap, B, aq, ar, e, C, D, as, at, au, av, E int32
	var k, y, F, z, aw, f, A, ax, ay, az, G, H, h, aA, I, J int32
	var aB, K, aC, L, N, aD, O, P, Q, aE, l, R, S, T, r, s int32
	var t, d, n, aF, U, V, aG, aH, W, u, aI, aJ, aK, aL, i, X int32
	var Y, aM, aN, aO, aP, v, Z, aQ, aa, c, aR, j, w, ab, x, o int32
	var aS, ac, ad, p, ae, q, af, ag, ah, aT, aU, ai, aj, ak, g, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, al, ba int64
	_, _ = am, aD
	am = 0
	an = m.G0
	b = an - 128
	m.G0 = b
	aW = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aW
	ao = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 127
	if ao == 2 {
		E = 20509508
		goto o
	}
	ap = 20509504
	B = b + 16
	aq = 0
	ar = m.G0
	e = ar - 32
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = aq
	D = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	as = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = as
	aX = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aX
	at = *(*int32)(unsafe.Add(a, _consts[174]))
	if at != 2 {
		goto p
	}
	Fn4273(m, D)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = C
	av = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if av == au {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = e + 32
	E = 20509508
o:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	F = 16
	z = b + F
	aw = m.G0
	f = aw - F
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if A == 20193232 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if ax&536870912 != 0 {
		goto b
	}
	ay = Fn2627(m, A, 20193232)
	a = m.M
	if ay != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	t = -1
h:
	m.G0 = f + 16
	if t < 0 {
		goto q
	}
	if t == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Fn9804(m, b+16, b+60, l2, l3)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aF == 0 {
		goto r
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 128
	return
p:
	Fn8670(m, ap, e+8)
	a = m.M
	goto g
s:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	al = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al | base.I64_extend_i32_u(b+60)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al | base.I64_extend_i32_u(int32(19607908))
	Fn8591(m, b+68, 16968084, b+16)
	a = m.M
	g = Fn12723(m, 112)
	a = m.M
	if g == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 60
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	ba = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ba
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
t:
	ah = 8
	Fn9805(m, b+ah, q+ah)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = q
	aj = aU
	ak = aT
	goto j
i:
	ai = 0
	aj = 19830868
	ak = 3
	goto j
d:
	if q != 0 {
		goto t
	}
	goto i
u:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aS != 42 {
		q = o
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + -1
	ad = 0
	if ac != 1 {
		q = ad
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+68)))
	Fn9752(m, p+8)
	a = m.M
	if p == -1 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ae + -1
	if ae != 1 {
		goto l
	}
	Fn12725(m, p)
	a = m.M
l:
	q = ad
k:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	goto d
q:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aH + 88
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	if u == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aJ = *(*int32)(unsafe.Add(a, _consts[161]))
	if aJ == 2 {
		goto w
	}
	aK = 0
	aL = m.G0
	i = aL - 16
	m.G0 = i
	X = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = aK
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 127
	aM = *(*int32)(unsafe.Add(a, _consts[161]))
	if aM != 2 {
		goto x
	}
	Fn4273(m, Y)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = X
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if aO == aN {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = i + 16
w:
	aP = *(*int32)(unsafe.Add(a, _consts[162]))
	if aI == aP {
		goto u
	}
	v = b + 88
	Z = 0
	aQ = m.G0
	aa = 48
	c = aQ - aa
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Z)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aR)
	Fn11411(m, c+36, c+47)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = a5
	m.G0 = c + aa
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = b + 88
	a6 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	goto a
b:
	az = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if az != 20225472 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if G != -1 {
		Q = G
		goto n
	}
z:
	H = Fn2165(m, k)
	a = m.M
	if H != -1 {
		Q = H
		goto n
	}
	h = Fn4125(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(h+4)))
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	if aA == I {
		goto A
	}
	Fn4105(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	t = -1
	goto h
n:
	aE = Fn1781(m, y, k, Q, f+12)
	a = m.M
	if aE != -3 {
		goto B
	}
	r = 0
	s = -1
f:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	t = s
	goto h
A:
	J = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if J != 20193232 {
		goto C
	}
	L = 17036955
	N = I
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	aD = Fn4103(m, N, L, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
	goto e
C:
	aB = Fn2627(m, J, 20193232)
	a = m.M
	if aB != 0 {
		goto E
	}
	K = 17036996
F:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	L = K
	N = aC
	goto D
E:
	K = 17036955
	goto F
B:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		R = 0
		r = R
		s = R
		goto f
	}
	S = 1
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		r = l
		s = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	r = l
	s = S
	goto f
v:
	j = b + 88
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11406(m, i+4)
	a = m.M
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
	goto y
}
func Fn10122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, i, y, t, ag, d, u, ah, ai, aj, z, A, e, ak, B int32
	var C, al, D, am, E, F, an, G, H, I, ao, j, J, K, L, k int32
	var l, n, f, N, ap, o, aq, ar, O, p, as, at, au, av, g, P int32
	var Q, aw, ax, ay, az, q, R, aA, S, c, aB, h, r, T, s, aC int32
	var aD, v, U, V, W, X, w, aE, aF, x, Y, Z, aG, aa, ab, ac int32
	var ad int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, ae, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY int64
	_ = an
	af = m.G0
	b = af - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	y = 16
	t = b + y
	ag = m.G0
	d = ag - y
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20193232 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if ah&536870912 != 0 {
		goto c
	}
	ai = Fn2627(m, u, 20193232)
	a = m.M
	if ai != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	n = -1
f:
	m.G0 = d + 16
	if n < 0 {
		goto k
	}
	if n == 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	N = 0
	Fn10153(m, b+16, b+12, N, N, 2)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ap == -1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+8)
	Fn8591(m, b+56, 16936234, b+80)
	a = m.M
	o = Fn12723(m, 12)
	a = m.M
	if o != 0 {
		goto n
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 176
	return
g:
	Fn2144(m, f)
	a = m.M
	goto a
b:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto a
	}
	goto g
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aG
	aY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(o))) = aY
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	Fn9637(m, b+16)
	a = m.M
	goto b
m:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aP = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	ae = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	if base.I32_wrap_i64(ae) != 2 {
		goto p
	}
	Fn8848(m, b+88, b+56|4)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD != 1 {
		goto q
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X == 0 {
		goto g
	}
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	goto a
k:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ar + 88
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	if p == 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+4))
	at = *(*int32)(unsafe.Add(a, _consts[161]))
	if at == 2 {
		goto s
	}
	au = 0
	av = m.G0
	g = av - 16
	m.G0 = g
	P = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = au
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 175
	aw = *(*int32)(unsafe.Add(a, _consts[161]))
	if aw != 2 {
		goto t
	}
	Fn4273(m, Q)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = P
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if ay == ax {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = g + 16
s:
	az = *(*int32)(unsafe.Add(a, _consts[162]))
	if as == az {
		goto o
	}
	q = b + 136
	R = 0
	aA = m.G0
	S = 48
	c = aA - S
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(R)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aB)
	Fn11411(m, c+36, c+47)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aK
	m.G0 = c + S
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 136
	aL = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	goto a
c:
	aj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aj != 20225472 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if z != -1 {
		I = z
		goto j
	}
v:
	A = Fn2165(m, i)
	a = m.M
	if A != -1 {
		I = A
		goto j
	}
	e = Fn4125(m)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	if ak == B {
		goto w
	}
	Fn4105(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	n = -1
	goto f
j:
	ao = Fn1781(m, l1, i, I, d+12)
	a = m.M
	if ao != -3 {
		goto x
	}
	k = 0
	l = -1
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	n = l
	goto f
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 20193232 {
		goto y
	}
	E = 17036955
	F = B
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	an = Fn4103(m, F, E, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
y:
	al = Fn2627(m, C, 20193232)
	a = m.M
	if al != 0 {
		goto A
	}
	D = 17036996
B:
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	E = D
	F = am
	goto z
A:
	D = 17036955
	goto B
x:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		J = 0
		k = J
		l = J
		goto e
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		k = j
		l = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	k = j
	l = K
	goto e
r:
	h = b + 136
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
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
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	goto u
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF
	aW = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	w = b + 16 | 4
	aE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE
	aU = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aV
	goto b
}
func Fn10308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, B, C, ac, r, e, d, i, D, ad, E, F, ae, af int32
	var G, n, ag, ah, ai, aj, j, H, I, ak, al, am, an, o, J, ao int32
	var K, c, ap, k, p, L, q, aq, s, ar, t, as, u, v, N, O int32
	var at, au, av, aw, ax, h, P, ay, Q, l, w, g, x, y, R, S int32
	var T, U, V, W, f, z, A, X, Y, Z int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	aa = m.G0
	b = aa - 96
	m.G0 = b
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if B == 2 {
		goto k
	}
	C = B
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	Fn9636(m, b+8, l2, C&3, ac)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == -1 {
		goto m
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
a:
	m.G0 = b + 96
	return
k:
	C = ab
	goto l
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch ad {
	default:
	case 1:
		goto n
	case 2:
		E = r
		goto e
	}
f:
	if i != -2 {
		s = e
		goto g
	}
	F = Fn501(m, d)
	a = m.M
	if -1 < F {
		s = F
		goto g
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	G = af + 88
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	if n == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, _consts[161]))
	if ah == 2 {
		goto p
	}
	ai = 0
	aj = m.G0
	j = aj - 16
	m.G0 = j
	H = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = ai
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 95
	ak = *(*int32)(unsafe.Add(a, _consts[161]))
	if ak != 2 {
		goto q
	}
	Fn4273(m, I)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = H
	am = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if am == al {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = j + 16
p:
	an = *(*int32)(unsafe.Add(a, _consts[162]))
	if ag == an {
		goto r
	}
	o = b + 56
	J = 0
	ao = m.G0
	K = 48
	c = ao - K
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(J)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ap)
	Fn11411(m, c+36, c+47)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aF
	m.G0 = c + K
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 56
	aG = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aN
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq
t:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
e:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(E)
	goto f
n:
	if r&255 != 0 {
		goto f
	}
	E = 0
	goto e
c:
	X = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if i == -2 {
		goto t
	}
	if i < 1 {
		goto a
	}
	Fn12726(m, d)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = W + 1
	f = T
	z = U
	A = V
	goto c
u:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ar != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(s) < uint32(t) {
		goto y
	}
x:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as == 0 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(u) < uint32(s) {
		goto A
	}
z:
	if i != -2 {
		goto B
	}
	x = d
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto a
o:
	k = b + 56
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
q:
	Fn11406(m, j+4)
	a = m.M
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(L)
	goto s
A:
	y = Fn12723(m, 72)
	a = m.M
	if y == 0 {
		goto u
	}
	R = -2147483592
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S < 1073741824 {
		T = y
		U = R
		V = u
		W = S
		goto i
	}
	f = y
	z = R
	A = u
	goto c
B:
	if -1 < e {
		goto D
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4116(m, au, 16907759)
	a = m.M
	g = at
b:
	if g == 0 {
		goto v
	}
	if i < 1 {
		x = g
		goto j
	}
	Fn12726(m, d)
	a = m.M
	x = g
	goto j
y:
	v = Fn12723(m, 72)
	a = m.M
	if v == 0 {
		goto w
	}
	N = -2147483593
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		f = v
		z = N
		A = t
		goto c
	}
	T = v
	U = N
	V = t
	W = O
	goto i
D:
	if d == 0 {
		goto E
	}
	if e == 1 {
		av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		g = av*24 + 20268852
		goto b
	}
E:
	if e == 0 {
		g = 20268832
		goto b
	}
	if !(uint32(e) < 2147483631) {
		aw = 0
		ax = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ax, 16928966)
		a = m.M
		g = aw
		goto b
	}
	h = Fn2372(m, e+17)
	a = m.M
	if h == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	P = *(*int32)(unsafe.Add(a, _consts[175]))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = P + 1
G:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = e
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e+16))) = uint8(ay)
	l = h
H:
	if d == 0 {
		w = l
		goto d
	}
	if e == 0 {
		w = l
		goto d
	}
	base.MemoryCopy(m, l+16, d, e)
	g = l
	goto b
d:
	g = w
	goto b
F:
	Q = Fn4137(m)
	a = m.M
	if Q != 0 {
		l = Q
		goto H
	}
	w = 0
	goto d
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, J, K, j, an, k, L, N, l, ao, n, O, P, o, ap, p int64
	var Q, c, q int64
	var aq, b, ar, R, S, T, U, V, r, W, X, Y, Z, s, aa, ab int32
	var ac, as, ad, t, ae, af, at, d, au, e, av, f, g, u, aw, h int32
	var i, v, ag, ah, w, x, y, z, ai, A, B, aj, ak, al, am, C int32
	var D, E, F, G, H int32
	I = 0
	aq = m.G0
	b = aq - 32
	m.G0 = b
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	switch ar {
	default:
	case 1:
		q = I
		goto b
	case 2:
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		Q = 0
		goto h
	}
	ac = ab << 2
	if uint32(ac+-9) < 4294967291 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = 3
	O = 0
	P = O
	t = as
	ae = (int32(uint32(ac+-4)>>2) + 1) & ad << (uint(ad) % 32)
	o = O
i:
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	p = ap<<(uint(o)%64) + P
	af = ae + -8
	if af != 0 {
		P = p
		t = t + 4
		ae = af
		o = o + 32
		goto i
	}
	if p < 0 {
		goto a
	}
	Q = p
h:
	c = 0 - Q
j:
	if 4294967296 <= uint64(c+2147483648) {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto k
	}
	v = 4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(at)
	ag = base.I32_wrap_i64(c)
	if c < 0 {
		goto l
	}
	ah = ag
m:
	Fn10740(m, l0, b+8, ah)
	a = m.M
c:
	m.G0 = b + 32
	return
a:
	Fn10741(m, b+8, l1, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if ai != 1 {
		goto n
	}
	if uint32(z) < 4 {
		A = y
		B = z
		goto o
	}
	Fn12726(m, y)
	a = m.M
	A = 4
	B = 0
o:
	aj = 1
	if uint32(x) < 4 {
		C = 0
		D = A
		E = B
		F = aj
		G = x
		H = w
		goto e
	}
	Fn12726(m, w)
	a = m.M
	ak = 0
	C = ak
	D = A
	E = B
	F = aj
	G = ak
	H = 4
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	if E == 0 {
		goto c
	}
	Fn12726(m, D)
	a = m.M
	goto c
p:
	Fn8571(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8571(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = d << 2
	i = Fn12723(m, h)
	a = m.M
	if i == 0 {
		goto p
	}
	if h == 0 {
		v = i
		goto d
	}
	base.MemoryCopy(m, i, aw, h)
	v = i
	goto d
b:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto r
	}
	u = 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(au)
	Fn10740(m, l0, b+8, base.I32_wrap_i64(q))
	a = m.M
	goto c
g:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		q = I
		goto b
	}
	S = R << 2
	if uint32(S+-9) < 4294967291 {
		goto a
	}
	T = int32(uint32(S+-4)>>2) + 1
	U = 3
	J = 0
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = J
	r = V
	W = T & U << (uint(U) % 32)
	j = J
s:
	an = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	k = an<<(uint(j)%64) + K
	X = W + -8
	if X != 0 {
		K = k
		r = r + 4
		W = X
		j = j + 32
		goto s
	}
	if uint64(k) < 4294967296 {
		q = k
		goto b
	}
	Y = 3
	L = 0
	N = L
	Z = T & Y << (uint(Y) % 32)
	l = L
	s = V
t:
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	n = ao<<(uint(l)%64) + N
	aa = Z + -8
	if aa != 0 {
		N = n
		Z = aa
		l = l + 32
		s = s + 4
		goto t
	}
	if -1 < n {
		c = n
		goto j
	}
	goto a
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = e << 2
	g = Fn12723(m, f)
	a = m.M
	if g == 0 {
		goto q
	}
	if f == 0 {
		u = g
		goto f
	}
	base.MemoryCopy(m, g, av, f)
	u = g
	goto f
l:
	ah = 0 - ag
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al != 0 {
		goto u
	}
	am = 1
v:
	C = al
	D = y
	E = z
	F = am
	G = x
	H = w
	goto e
u:
	am = ai
	goto v
}
func Fn10764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, ag, p, ah, j, ai, aj, ak, e, q, al, am, f, r, F int32
	var an, G, s, H, ao, ap, aq, ar, as, I, at, t, au, av, J, i int32
	var d, aw, k, ax, g, u, K, v, L, ay, N, w, x, az, aA, aB int32
	var aC, aD, y, O, aE, l, z, A, P, Q, R, B, aF, h, C, S int32
	var aG, T, D, aH, aI, aJ, aK, aL, U, n, V, o, W, E, aM, aN int32
	var aO, X, Y, Z, aa, ab, ac, aP, c int32
	var aQ, ad, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, ae int64
	af = m.G0
	b = af - 192
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag == 1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+68))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10267(m, b, ah+8, b+44, ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aj + 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = aX + 1
a:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
b:
	m.G0 = b + 192
	return
k:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	aP = m.G0
	c = aP - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 120
	ae = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ae)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ae)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19581424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(i) <= uint32(aw-k) {
		goto l
	}
	ax = m.G0
	g = ax - 16
	m.G0 = g
	u = i + k
	if uint32(i) <= uint32(u) {
		goto m
	}
	K = 0
	Fn8633(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != al {
		goto c
	}
	am = m.G0
	f = am - 16
	m.G0 = f
	r = 4
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = F << 1
	if uint32(r) < uint32(G) {
		goto n
	}
	s = r
o:
	H = 4
	Fn11412(m, f+r, F, an, s, H, H)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ao != 1 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, ap, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(as+q<<2))) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = aQ + 1
	goto a
n:
	s = G
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	m.G0 = f + 16
	goto c
d:
	if av != 0 {
		Fn12726(m, J)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aR = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = aR + 1
	goto a
e:
	O = 72
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = b + 176
	z = J
	A = aE + y*O
	P = y
	Q = i * O
q:
	base.MemoryCopy(m, b+120, z, int32(72))
	ad = *(*int64)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if R == -1 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if B != R {
		goto f
	}
	aF = m.G0
	h = aF - 16
	m.G0 = h
	C = 4
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = S << 1
	if uint32(C) < uint32(T) {
		goto s
	}
	D = C
t:
	Fn8635(m, h+C, S, aG, D, 8, 16)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aH != 1 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if i == 0 {
		Z = k
		goto d
	}
	y = k
	goto e
v:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = aD
	goto e
m:
	v = 4
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = L << 1
	if uint32(u) < uint32(N) {
		goto w
	}
	w = u
x:
	if uint32(w) < uint32(v) {
		goto y
	}
	x = w
z:
	Fn8635(m, g+v, L, ay, x, 8, 72)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if az != 1 {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	w = N
	goto x
y:
	x = v
	goto z
A:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	m.G0 = g + 16
	goto v
B:
	Z = X
	goto d
g:
	o = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	W = b + 48
	E = b + 120
	base.MemoryCopy(m, W, E, o)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+64))
	Fn10339(m, E, au, W, aM, aN, aO)
	a = m.M
	base.MemoryCopy(m, A, E, o)
	X = P + 1
	Y = Q + -72
	if Y != 0 {
		z = z + o
		A = A + o
		P = X
		Q = Y
		goto q
	}
	goto B
r:
	n = Fn12723(m, 48)
	a = m.M
	if n == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	V = 1
	goto g
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	U = aL + B<<4
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(U))) = 2
	V = B + 1
	goto g
s:
	D = T
	goto t
u:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aK
	m.G0 = h + 16
	goto f
}
func Fn10873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, r, e, d, i, B, aa, C, D, ab, ac, E, n, ad int32
	var ae, af, ag, j, F, G, ah, ai, aj, ak, o, H, al, I, c, am int32
	var k, p, J, q, an, s, ao, t, ap, u, v, K, L, aq, ar, as int32
	var at, au, h, N, av, O, l, w, g, x, y, P, Q, R, S, T int32
	var U, f, z, A, V, W, X int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	Fn10910(m, b+8, l2, l3, Z)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == -1 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
a:
	m.G0 = b + 96
	return
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch aa {
	default:
	case 1:
		goto l
	case 2:
		C = r
		goto e
	}
f:
	if i != -2 {
		s = e
		goto g
	}
	D = Fn501(m, d)
	a = m.M
	if -1 < D {
		s = D
		goto g
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ac + 88
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	if n == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[161]))
	if ae == 2 {
		goto n
	}
	af = 0
	ag = m.G0
	j = ag - 16
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = af
	G = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 95
	ah = *(*int32)(unsafe.Add(a, _consts[161]))
	if ah != 2 {
		goto o
	}
	Fn4273(m, G)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = F
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if aj == ai {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = j + 16
n:
	ak = *(*int32)(unsafe.Add(a, _consts[162]))
	if ad == ak {
		goto p
	}
	o = b + 56
	H = 0
	al = m.G0
	I = 48
	c = al - I
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(H)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(am)
	Fn11411(m, c+36, c+47)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aC
	m.G0 = c + I
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 56
	aD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aK
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
e:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(C)
	goto f
l:
	if r&255 != 0 {
		goto f
	}
	C = 0
	goto e
c:
	V = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if i == -2 {
		goto r
	}
	if i < 1 {
		goto a
	}
	Fn12726(m, d)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = S + 1
	f = R
	z = T
	A = U
	goto c
s:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(s) < uint32(t) {
		goto w
	}
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(u) < uint32(s) {
		goto y
	}
x:
	if i != -2 {
		goto z
	}
	x = d
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto a
m:
	k = b + 56
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11406(m, j+4)
	a = m.M
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(J)
	goto q
y:
	y = Fn12723(m, 72)
	a = m.M
	if y == 0 {
		goto s
	}
	P = -2147483592
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q < 1073741824 {
		R = y
		S = Q
		T = P
		U = u
		goto i
	}
	f = y
	z = P
	A = u
	goto c
z:
	if -1 < e {
		goto B
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4116(m, ar, 16907759)
	a = m.M
	g = aq
b:
	if g == 0 {
		goto t
	}
	if i < 1 {
		x = g
		goto j
	}
	Fn12726(m, d)
	a = m.M
	x = g
	goto j
w:
	v = Fn12723(m, 72)
	a = m.M
	if v == 0 {
		goto u
	}
	K = -2147483593
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < L {
		f = v
		z = K
		A = t
		goto c
	}
	R = v
	S = L
	T = K
	U = t
	goto i
B:
	if d == 0 {
		goto C
	}
	if e == 1 {
		as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		g = as*24 + 20268852
		goto b
	}
C:
	if e == 0 {
		g = 20268832
		goto b
	}
	if !(uint32(e) < 2147483631) {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, au, 16928966)
		a = m.M
		g = at
		goto b
	}
	h = Fn2372(m, e+17)
	a = m.M
	if h == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	N = *(*int32)(unsafe.Add(a, _consts[175]))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = N + 1
E:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = e
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e+16))) = uint8(av)
	l = h
F:
	if d == 0 {
		w = l
		goto d
	}
	if e == 0 {
		w = l
		goto d
	}
	base.MemoryCopy(m, l+16, d, e)
	g = l
	goto b
d:
	g = w
	goto b
D:
	O = Fn4137(m)
	a = m.M
	if O != 0 {
		l = O
		goto F
	}
	w = 0
	goto d
}
func Fn11081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, h, q, i, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, e, G, H, I, J, K, j, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, f, ab, ac, ad, ae, c int32
	var k, af, l, n, o, d, ag, ah, ai, aj, ak, al, am, an, ao, g int32
	var ap, aq int64
	p = m.G0
	b = p - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19776179, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if r != 0 {
		c = 1
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if s&128 != 0 {
		goto d
	}
	t = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630303, 3)
	a = m.M
	if t != 0 {
		c = 1
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19761492, 4)
	a = m.M
	if x != 0 {
		c = 1
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19776222, 2)
	a = m.M
	if B != 0 {
		c = 1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = Fn9162(m, 19761500, 19, C, D)
	a = m.M
	if E == 0 {
		goto c
	}
	c = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	af = Fn8678(m, b+8, 19777908, 9, l0+40, 4933)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	o = l | n
	if l != k {
		g = o
		goto b
	}
	if n&1 != 0 {
		g = o
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ag&128 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19630533, 2)
	a = m.M
	g = ak
b:
	m.G0 = b + 32
	return g & 1
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if K&128 != 0 {
		goto f
	}
	j = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19774836, 2)
	a = m.M
	if P != 0 {
		c = j
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 20090085, 4)
	a = m.M
	if T != 0 {
		c = j
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19776222, 2)
	a = m.M
	if X != 0 {
		c = j
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = Fn9162(m, 19761519, 21, Y, Z)
	a = m.M
	c = aa
	goto a
d:
	F = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630306, 3)
	a = m.M
	if F != 0 {
		c = 1
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	G = Fn9216(m, b+16, 19761492, 4)
	a = m.M
	if G != 0 {
		c = e
		goto a
	}
	H = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if H != 0 {
		c = e
		goto a
	}
	I = Fn9162(m, 19761500, 19, b+16, 19630584)
	a = m.M
	if I != 0 {
		c = e
		goto a
	}
	J = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	if J != 0 {
		c = 1
		goto a
	}
	goto c
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ab = Fn9216(m, b+16, 20090085, 4)
	a = m.M
	if ab != 0 {
		c = f
		goto a
	}
	ac = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if ac != 0 {
		c = f
		goto a
	}
	ad = Fn9162(m, 19761519, 21, b+16, 19630584)
	a = m.M
	if ad != 0 {
		c = f
		goto a
	}
	ae = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	c = ae
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 19774971, 1)
	a = m.M
	g = ao
	goto b
}
func Fn11215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, an, B, C, D, a2, ao, b, c, ap, E, d, e, a3, aq, f int32
	var g, a4, h, F, ar, i, G, as, a5, at, au, av, aw, j, ax, ay int32
	var H, I, J, a6, az, k, l, aA, K, n, o, a7, aB, p, q, a8 int32
	var r, L, aC, s, N, aD, aE, a9, aF, aG, aH, aI, O, P, ba, t int32
	var u, bb, aJ, Q, R, S, T, bc, aK, aL, U, aM, V, v, w, bd int32
	var aN, aO, W, X, Y, Z, be, aP, aQ, aa, aR, ab, x, y, bf, aS int32
	var aT, ac, ad, ae, af, bg, aU, aV, ag, aW, ah, z, A, bh, aX, aY int32
	var aZ int32
	var ai, bi, bj, aj, ak, bk, bl, al, a0, a1, bm, bn, bo, bp, bq, br int64
	_, _, _, _, _, _, _, _, _, _, _, _ = a2, a3, a4, a5, a6, a7, a8, a9, bb, bd, bf, bh
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = l0 + base.B2i32(uint32(am) < uint32(an))<<3
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = base.B2i32(uint32(C) < uint32(D))
	if uint32(C) < uint32(D) {
		goto a
	}
	ao = 16
b:
	b = l0 + ao
	c = l0 + base.B2i32(uint32(an) <= uint32(am))<<3
	if uint32(C) < uint32(D) {
		goto c
	}
	ap = 24
d:
	E = l0 + ap
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto e
	}
	aq = c
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	a4 = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto g
	}
	h = aq
h:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(f) < uint32(g) {
		goto i
	}
	ar = b
j:
	if uint32(d) < uint32(e) {
		goto k
	}
	i = ar
l:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(f) < uint32(g) {
		goto m
	}
	as = B
n:
	ai = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ai
	a5 = base.B2i32(uint32(G) < uint32(F))
	if uint32(G) < uint32(F) {
		goto o
	}
	at = h
p:
	bi = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bi
	if uint32(G) < uint32(F) {
		goto q
	}
	au = i
r:
	bj = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bj
	av = l2 + 24
	if uint32(d) < uint32(e) {
		goto s
	}
	aw = E
t:
	aj = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(av))) = aj
	j = l0 + 32
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = j + base.B2i32(uint32(ax) < uint32(ay))<<3
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a6 = base.B2i32(uint32(I) < uint32(J))
	if uint32(I) < uint32(J) {
		goto u
	}
	az = 16
v:
	k = j + az
	l = j + base.B2i32(uint32(ay) <= uint32(ax))<<3
	if uint32(I) < uint32(J) {
		goto w
	}
	aA = 24
x:
	K = j + aA
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = base.B2i32(uint32(n) < uint32(o))
	if uint32(n) < uint32(o) {
		goto y
	}
	aB = l
z:
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = base.B2i32(uint32(p) < uint32(q))
	if uint32(p) < uint32(q) {
		goto A
	}
	r = aB
B:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(p) < uint32(q) {
		goto C
	}
	aC = k
D:
	if uint32(n) < uint32(o) {
		goto E
	}
	s = aC
F:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = l2 + 32
	if uint32(p) < uint32(q) {
		goto G
	}
	aE = H
H:
	ak = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = ak
	a9 = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto I
	}
	aF = r
J:
	bk = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = bk
	if uint32(N) < uint32(L) {
		goto K
	}
	aG = s
L:
	bl = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = bl
	aH = l2 + 56
	if uint32(n) < uint32(o) {
		goto M
	}
	aI = K
N:
	al = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = al
	O = base.I32_wrap_i64(ak)
	P = base.I32_wrap_i64(ai)
	ba = base.B2i32(uint32(O) < uint32(P))
	if uint32(O) < uint32(P) {
		goto O
	}
	a0 = ai
P:
	*(*int64)(unsafe.Add(a, uint32(l1))) = a0
	t = base.I32_wrap_i64(al)
	u = base.I32_wrap_i64(aj)
	bb = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto Q
	}
	a1 = al
R:
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = a1
	aJ = 3
	Q = aD + ba<<(uint(aJ)%32)
	R = l2 + base.B2i32(uint32(P) <= uint32(O))<<(uint(aJ)%32)
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	bc = base.B2i32(uint32(S) < uint32(T))
	if uint32(S) < uint32(T) {
		goto S
	}
	aK = R
T:
	bm = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bm
	if uint32(t) < uint32(u) {
		goto U
	}
	aL = 0
V:
	U = av + aL
	if uint32(u) <= uint32(t) {
		goto W
	}
	aM = 0
X:
	V = aH + aM
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	bd = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto Y
	}
	aN = V
Z:
	bn = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = bn
	aO = 3
	W = Q + bc<<(uint(aO)%32)
	X = R + base.B2i32(uint32(T) <= uint32(S))<<(uint(aO)%32)
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	be = base.B2i32(uint32(Y) < uint32(Z))
	if uint32(Y) < uint32(Z) {
		goto aa
	}
	aP = X
ab:
	bo = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bo
	if uint32(v) < uint32(w) {
		goto ac
	}
	aQ = 0
ad:
	aa = U + aQ
	if uint32(w) <= uint32(v) {
		goto ae
	}
	aR = 0
af:
	ab = V + aR
	x = *(*int32)(unsafe.Add(a, uint32(ab)))
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	bf = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto ag
	}
	aS = ab
ah:
	bp = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = bp
	aT = 3
	ac = W + be<<(uint(aT)%32)
	ad = X + base.B2i32(uint32(Z) <= uint32(Y))<<(uint(aT)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	bg = base.B2i32(uint32(ae) < uint32(af))
	if uint32(ae) < uint32(af) {
		goto ai
	}
	aU = ad
aj:
	bq = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bq
	if uint32(x) < uint32(y) {
		goto ak
	}
	aV = 0
al:
	ag = aa + aV
	if uint32(y) <= uint32(x) {
		goto am
	}
	aW = 0
an:
	ah = ab + aW
	z = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = *(*int32)(unsafe.Add(a, uint32(ag)))
	bh = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto ao
	}
	aX = ah
ap:
	br = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = br
	if uint32(z) < uint32(A) {
		goto aq
	}
	aY = 0
ar:
	if ad+base.B2i32(uint32(af) <= uint32(ae))<<3 != ag+aY+8 {
		goto as
	}
	if uint32(A) <= uint32(z) {
		goto at
	}
	aZ = 0
au:
	if ac+bg<<3 == ah+aZ+8 {
		goto av
	}
as:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ao = 24
	goto b
c:
	ap = 16
	goto d
e:
	aq = b
	goto f
g:
	h = B
	goto h
i:
	ar = c
	goto j
k:
	i = E
	goto l
m:
	as = b
	goto n
o:
	at = i
	goto p
q:
	au = h
	goto r
s:
	aw = c
	goto t
u:
	az = 24
	goto v
w:
	aA = 16
	goto x
y:
	aB = k
	goto z
A:
	r = H
	goto B
C:
	aC = l
	goto D
E:
	s = K
	goto F
G:
	aE = k
	goto H
I:
	aF = s
	goto J
K:
	aG = r
	goto L
M:
	aI = l
	goto N
O:
	a0 = ak
	goto P
Q:
	a1 = aj
	goto R
S:
	aK = Q
	goto T
U:
	aL = -8
	goto V
W:
	aM = -8
	goto X
Y:
	aN = U
	goto Z
aa:
	aP = W
	goto ab
ac:
	aQ = -8
	goto ad
ae:
	aR = -8
	goto af
ag:
	aS = aa
	goto ah
ai:
	aU = ac
	goto aj
ak:
	aV = -8
	goto al
am:
	aW = -8
	goto an
ao:
	aX = ag
	goto ap
av:
	return
aq:
	aY = -8
	goto ar
at:
	aZ = -8
	goto au
}
func Fn11375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, f, d, g, h, c, I, x, e, l, n, y, J, K, L int32
	var z, A, N, O, B, P, Q, C, R, S, D, o, T, U, p, q int32
	var r, E, F, G, s, t, u, v, i, V, j, k, w, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	_ = N
	H = m.G0
	b = H - 48
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if f != 1 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
a:
	m.G0 = b + 48
	return
i:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	switch d {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	if f == 0 {
		goto c
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn11378(m, b+24, b+8, K, L)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	if z != 0 {
		goto m
	}
	A = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(A)
	goto a
o:
	Fn8571(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn12726(m, Y)
	a = m.M
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto p
	}
	w = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	W = 2 - f
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	goto d
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn11379(m, b+8, g, c)
	a = m.M
	p = 1
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == p {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		goto s
	}
	F = 1
t:
	s = F
	t = r
	u = q
	v = E
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(s)
	goto a
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(o)
	ah = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	goto a
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn11380(m, b+36, g, c, b+8)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S != 0 {
		goto u
	}
	D = 1
v:
	o = D
	goto b
w:
	C = 0
	goto g
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn11380(m, b+36, g, c, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	B = 1
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(P) < 4 {
		o = B
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12726(m, Q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 17179869184
	o = B
	goto b
h:
	N = 0
	ad = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto d
y:
	switch d {
	default:
		C = 2
		goto g
	case 1:
		goto x
	case 2:
		goto w
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == c {
		goto z
	}
	y = base.B2i32(uint32(c) < uint32(h)) - base.B2i32(uint32(h) < uint32(c))
A:
	switch y & 255 {
	case 0:
		goto h
	case 1:
		goto q
	default:
		goto y
	}
k:
	if f == 0 {
		goto l
	}
	goto c
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = -4
	e = h << 2
B:
	if e == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(I+x+e)))
	n = *(*int32)(unsafe.Add(a, uint32(g+x+e)))
	if l == n {
		e = e + -4
		goto B
	}
	y = base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
	goto A
m:
	A = d
	goto n
u:
	D = C
	goto v
r:
	if uint32(r) < 4 {
		s = p
		t = r
		u = q
		v = 0
		goto f
	}
	Fn12726(m, q)
	a = m.M
	G = 0
	s = p
	t = G
	u = 4
	v = G
	goto f
s:
	F = d
	goto t
p:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = i << 2
	k = Fn12723(m, j)
	a = m.M
	if k == 0 {
		goto o
	}
	if j == 0 {
		w = k
		goto e
	}
	base.MemoryCopy(m, k, V, j)
	w = k
	goto e
}
func Fn11519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bF, q, s, aQ, K, af, aR, v, bG, r, x, l, y, aS, ag, aT int32
	var h, A, aU, ah, i, L, N, O, aV, bH, bI, ai, bJ, aj, aW, aX int32
	var bK, P, ak, aY, bL, al, bM, am, bN, an, B, Q, bO, aZ, C, bP int32
	var bQ, R, D, bR, a0, ao, bS, a1, bT, S, bU, b, T, U, bV, c int32
	var bW, t, d, V, ap, a2, bX, aq, a3, bY, ar, a4, bZ, as, a5, b0 int32
	var at, a6, b1, au, a7, b2, av, a8, a9, b3, aw, ba, b4, ax, bb, b5 int32
	var bc, bd, b6, b7, E, u, n, z, be, ay, bf, j, F, bg, az, k int32
	var W, X, Y, bh, b8, b9, aA, ca, aB, bi, bj, cb, Z, aC, bk, cc int32
	var aD, cd, aE, ce, aF, G, aa, cf, bl, H, cg, ch, ab, I, ci, bm int32
	var aG, cj, bn, ck, e, ac, aH, bo, cl, aI, bp, cm, aJ, bq, cn, aK int32
	var br, co, aL, bs, cp, aM, bt, cq, aN, bu, bv, cr, aO, bw, cs, aP int32
	var bx, ct, by, bz, cu, cv, J, w int32
	var o, f, ad, bA, bB, ae, bC, bD, bE, p, g int64
	bF = m.G0
	q = bF - 16
	m.G0 = q
	if uint32(l1) < uint32(l2) {
		goto u
	}
	s = 0
	if l2 == s {
		u = s
		goto c
	}
	aQ = l2 + -4
	if uint32(l2) < uint32(aQ) {
		goto v
	}
	K = aQ
w:
	af = l2 + -1
	if uint32(K) < uint32(af) {
		goto x
	}
	aR = af
y:
	v = af
z:
	if uint32(v) <= uint32(K) {
		r = aR
		goto A
	}
	if uint32(l2) <= uint32(v) {
		goto B
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(l0+v))))
	if bG < -64 {
		v = v + -1
		goto z
	}
	r = v + 0
A:
	if uint32(l2) < uint32(r) {
		goto C
	}
	x = 0
	if l2 == r {
		u = x
		goto c
	}
	l = l0 + r
	y = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if y <= -1 {
		goto D
	}
	d = y & 255
e:
	if 255 < uint32(d) {
		goto E
	}
	V = 1
	if uint32((d+-97)&255) < 26 {
		E = V
		goto f
	}
	if d == 95 {
		E = V
		goto f
	}
	if uint32((d+-48)&255) < 10 {
		E = V
		goto f
	}
	if uint32(d+-65) < 26 {
		E = V
		goto f
	}
E:
	if uint32(d) < 63744 {
		goto F
	}
	ap = 398
G:
	a2 = ap + 199
	bX = *(*int32)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bX) {
		goto H
	}
	aq = a2
I:
	a3 = aq + 99
	bY = *(*int32)(unsafe.Add(a, uint32(a3<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bY) {
		goto J
	}
	ar = a3
K:
	a4 = ar + 50
	bZ = *(*int32)(unsafe.Add(a, uint32(a4<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bZ) {
		goto L
	}
	as = a4
M:
	a5 = as + 25
	b0 = *(*int32)(unsafe.Add(a, uint32(a5<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b0) {
		goto N
	}
	at = a5
O:
	a6 = at + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(a6<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b1) {
		goto P
	}
	au = a6
Q:
	a7 = au + 6
	b2 = *(*int32)(unsafe.Add(a, uint32(a7<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b2) {
		goto R
	}
	av = a7
S:
	a8 = 3
	a9 = av + a8
	b3 = *(*int32)(unsafe.Add(a, uint32(a9<<(uint(a8)%32))+uint32(_consts[178])))
	if uint32(d) < uint32(b3) {
		goto T
	}
	aw = a9
U:
	ba = aw + 2
	b4 = *(*int32)(unsafe.Add(a, uint32(ba<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b4) {
		goto V
	}
	ax = ba
W:
	bb = ax + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(bb<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b5) {
		goto X
	}
	bc = bb
Y:
	bd = bc << 3
	b6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[178])))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[179])))
	E = base.B2i32(uint32(b6) <= uint32(d)) & base.B2i32(uint32(d) <= uint32(b7))
f:
	u = E & 255
c:
	if l1 == l2 {
		w = s
		goto d
	}
	n = l0 + l2
	z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if z <= -1 {
		goto Z
	}
	e = z & 255
g:
	if 255 < uint32(e) {
		goto aa
	}
	ac = 1
	if uint32((e+-97)&255) < 26 {
		J = ac
		goto h
	}
	if e == 95 {
		J = ac
		goto h
	}
	if uint32((e+-48)&255) < 10 {
		J = ac
		goto h
	}
	if uint32(e+-65) < 26 {
		J = ac
		goto h
	}
aa:
	if uint32(e) < 63744 {
		goto ab
	}
	aH = 398
ac:
	bo = aH + 199
	cl = *(*int32)(unsafe.Add(a, uint32(bo<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cl) {
		goto ad
	}
	aI = bo
ae:
	bp = aI + 99
	cm = *(*int32)(unsafe.Add(a, uint32(bp<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cm) {
		goto af
	}
	aJ = bp
ag:
	bq = aJ + 50
	cn = *(*int32)(unsafe.Add(a, uint32(bq<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cn) {
		goto ah
	}
	aK = bq
ai:
	br = aK + 25
	co = *(*int32)(unsafe.Add(a, uint32(br<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(co) {
		goto aj
	}
	aL = br
ak:
	bs = aL + 12
	cp = *(*int32)(unsafe.Add(a, uint32(bs<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cp) {
		goto al
	}
	aM = bs
am:
	bt = aM + 6
	cq = *(*int32)(unsafe.Add(a, uint32(bt<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cq) {
		goto an
	}
	aN = bt
ao:
	bu = 3
	bv = aN + bu
	cr = *(*int32)(unsafe.Add(a, uint32(bv<<(uint(bu)%32))+uint32(_consts[178])))
	if uint32(e) < uint32(cr) {
		goto ap
	}
	aO = bv
aq:
	bw = aO + 2
	cs = *(*int32)(unsafe.Add(a, uint32(bw<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cs) {
		goto ar
	}
	aP = bw
as:
	bx = aP + 1
	ct = *(*int32)(unsafe.Add(a, uint32(bx<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(ct) {
		goto at
	}
	by = bx
au:
	bz = by << 3
	cu = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[178])))
	cv = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[179])))
	J = base.B2i32(uint32(cu) <= uint32(e)) & base.B2i32(uint32(e) <= uint32(cv))
h:
	w = J & 255
d:
	m.G0 = q + 16
	return base.B2i32(u != w)
B:
	bW = m.G0
	t = bW - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	bE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bE | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bE | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19774428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	T = 0
	U = 19774816
	bV = m.G0
	c = bV - 32
	m.G0 = c
	if uint32(l1) < uint32(T) {
		goto av
	}
	if uint32(l1) < uint32(l2) {
		goto aw
	}
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(T) <= uint32(l2) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	K = 0
	goto w
x:
	aR = K
	goto y
C:
	S = 19774444
	bU = m.G0
	b = bU - 32
	m.G0 = b
	if uint32(l2) < uint32(r) {
		goto ay
	}
	if uint32(l2) < uint32(l2) {
		goto az
	}
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(r) <= uint32(l2) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if uint32(y) < 4294967232 {
		u = x
		goto c
	}
	aS = l2 - r
	if 4294967264 <= uint32(y) {
		goto aB
	}
	ag = 2
aC:
	if uint32(aS) < uint32(ag) {
		u = x
		goto c
	}
	h = ag
aD:
	A = q + 4
	if h == 0 {
		goto q
	}
	aU = h + -7
	if uint32(h) < uint32(aU) {
		goto aE
	}
	ah = aU
aF:
	i = 0
aG:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	N = base.I32_extend8_s(L)
	if N < 0 {
		goto aH
	}
	if ((l+3)&-4-l-i)&3 != 0 {
		goto aI
	}
	if uint32(ah) <= uint32(i) {
		B = i
		goto r
	}
	O = i
aJ:
	aV = l + O
	bH = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if (bH|bI)&-2139062144 != 0 {
		B = O
		goto r
	}
	ai = O + 8
	if uint32(ai) < uint32(ah) {
		O = ai
		goto aJ
	}
	B = ai
r:
	if uint32(h) <= uint32(B) {
		C = B
		goto i
	}
	Q = B
aK:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(l+Q))))
	if bO < 0 {
		C = Q
		goto i
	}
	aZ = Q + 1
	if h != aZ {
		Q = aZ
		goto aK
	}
q:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
aL:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bP == 1 {
		u = x
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bQ == 0 {
		goto aM
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	D = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if D <= -1 {
		goto aN
	}
	d = D & 255
	goto e
aO:
	aT = 4
	if uint32(aS) < uint32(aT) {
		u = x
		goto c
	}
	if 4294967287 < uint32(y) {
		u = x
		goto c
	}
	h = aT
	goto aD
aB:
	if 4294967280 <= uint32(y) {
		goto aO
	}
	ag = 3
	goto aC
aE:
	ah = 0
	goto aF
i:
	if uint32(C) < uint32(h) {
		i = C
		goto aG
	}
	goto q
aI:
	C = i + 1
	goto i
aH:
	o = 1103806595072
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[180]))))
	switch bJ + -2 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	default:
		f = o
	}
a:
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = f | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto aL
m:
	C = an + 1
	goto i
j:
	am = i + 2
	if uint32(h) <= uint32(am) {
		f = 0
		goto a
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(l+am))))
	if bN <= -65 {
		an = am
		goto m
	}
	f = 2203318222848
	goto a
aS:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l+aX))))
	switch L + -240 {
	case 0:
		goto aT
	default:
	case 4:
		goto aU
	}
	if 2 < uint32((N+15)&255) {
		f = o
		goto a
	}
	if ak < -64 {
		goto n
	}
	f = o
	goto a
aV:
	P = int32(*(*int8)(unsafe.Add(a, uint32(l+aW))))
	switch L + -224 {
	case 0:
		goto aW
	default:
	case 13:
		goto aX
	}
	if uint32((N+31)&255) < 12 {
		goto aY
	}
	if N&-2 != -18 {
		f = o
		goto a
	}
	if P < -64 {
		goto j
	}
	f = o
	goto a
aZ:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(l+aj))))
	if -65 < bK {
		f = o
		goto a
	}
	an = aj
	goto m
aR:
	aX = i + 1
	if uint32(aX) < uint32(h) {
		goto aS
	}
	f = 0
	goto a
aQ:
	aW = i + 1
	if uint32(aW) < uint32(h) {
		goto aV
	}
	f = 0
	goto a
aP:
	aj = i + 1
	if uint32(aj) < uint32(h) {
		goto aZ
	}
	f = 0
	goto a
aX:
	if -97 < P {
		f = o
		goto a
	}
	goto j
aW:
	if P&-32 == -96 {
		goto j
	}
	f = o
	goto a
aY:
	if P < -64 {
		goto j
	}
	f = o
	goto a
n:
	aY = i + 2
	if uint32(aY) < uint32(h) {
		goto a0
	}
	f = 0
	goto a
aU:
	if -113 < ak {
		f = o
		goto a
	}
	goto n
aT:
	if uint32((ak+112)&255) < 48 {
		goto n
	}
	f = o
	goto a
a0:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(l+aY))))
	if !(bL <= -65) {
		f = 2203318222848
		goto a
	}
	al = i + 3
	if uint32(h) <= uint32(al) {
		f = 0
		goto a
	}
	bM = int32(*(*int8)(unsafe.Add(a, uint32(l+al))))
	if bM < -64 {
		an = al
		goto m
	}
	f = 3302829850624
	goto a
a1:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	d = a1<<6 | bT&63 | ao<<18&1835008
	goto e
aM:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	a0 = bR & 63
	ao = D & 31
	if !(4294967263 < uint32(D)) {
		d = ao<<6 | a0
		goto e
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	a1 = a0<<6 | bS&63
	if 4294967280 <= uint32(D) {
		goto a1
	}
	d = a1 | ao<<12
	goto e
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	bD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bD | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	bC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bC | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = 0
	goto G
H:
	aq = ap
	goto I
J:
	ar = aq
	goto K
L:
	as = ar
	goto M
N:
	at = as
	goto O
P:
	au = at
	goto Q
R:
	av = au
	goto S
T:
	aw = av
	goto U
V:
	ax = aw
	goto W
X:
	bc = ax
	goto Y
Z:
	if uint32(z) < 4294967232 {
		w = s
		goto d
	}
	be = l1 - l2
	if 4294967264 <= uint32(z) {
		goto a2
	}
	ay = 2
a3:
	if uint32(be) < uint32(ay) {
		w = s
		goto d
	}
	j = ay
a4:
	F = q + 4
	if j == 0 {
		goto s
	}
	bg = j + -7
	if uint32(j) < uint32(bg) {
		goto a5
	}
	az = bg
a6:
	k = 0
a7:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n+k))))
	X = base.I32_extend8_s(W)
	if X < 0 {
		goto a8
	}
	if ((n+3)&-4-n-k)&3 != 0 {
		goto a9
	}
	if uint32(az) <= uint32(k) {
		G = k
		goto t
	}
	Y = k
ba:
	bh = n + Y
	b8 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if (b8|b9)&-2139062144 != 0 {
		G = Y
		goto t
	}
	aA = Y + 8
	if uint32(aA) < uint32(az) {
		Y = aA
		goto ba
	}
	G = aA
t:
	if uint32(j) <= uint32(G) {
		H = G
		goto k
	}
	aa = G
bb:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(n+aa))))
	if cf < 0 {
		H = aa
		goto k
	}
	bl = aa + 1
	if j != bl {
		aa = bl
		goto bb
	}
s:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cg != 0 {
		w = s
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ch == 0 {
		goto bd
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	I = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if I <= -1 {
		goto be
	}
	e = I & 255
	goto g
bf:
	bf = 4
	if uint32(be) < uint32(bf) {
		w = s
		goto d
	}
	if 4294967287 < uint32(z) {
		w = s
		goto d
	}
	j = bf
	goto a4
a2:
	if 4294967280 <= uint32(z) {
		goto bf
	}
	ay = 3
	goto a3
a5:
	az = 0
	goto a6
k:
	if uint32(H) < uint32(j) {
		k = H
		goto a7
	}
	goto s
a9:
	H = k + 1
	goto k
a8:
	p = 1103806595072
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[180]))))
	switch ca + -2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	default:
		g = p
	}
b:
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = g | base.I64_extend_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto bc
o:
	H = aF + 1
	goto k
l:
	aE = k + 2
	if uint32(j) <= uint32(aE) {
		g = 0
		goto b
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(n+aE))))
	if ce <= -65 {
		aF = aE
		goto o
	}
	g = 2203318222848
	goto b
bj:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(n+bj))))
	switch W + -240 {
	case 0:
		goto bk
	default:
	case 4:
		goto bl
	}
	if 2 < uint32((X+15)&255) {
		g = p
		goto b
	}
	if aC < -64 {
		goto p
	}
	g = p
	goto b
bm:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(n+bi))))
	switch W + -224 {
	case 0:
		goto bn
	default:
	case 13:
		goto bo
	}
	if uint32((X+31)&255) < 12 {
		goto bp
	}
	if X&-2 != -18 {
		g = p
		goto b
	}
	if Z < -64 {
		goto l
	}
	g = p
	goto b
bq:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(n+aB))))
	if -65 < cb {
		g = p
		goto b
	}
	aF = aB
	goto o
bi:
	bj = k + 1
	if uint32(bj) < uint32(j) {
		goto bj
	}
	g = 0
	goto b
bh:
	bi = k + 1
	if uint32(bi) < uint32(j) {
		goto bm
	}
	g = 0
	goto b
bg:
	aB = k + 1
	if uint32(aB) < uint32(j) {
		goto bq
	}
	g = 0
	goto b
bo:
	if -97 < Z {
		g = p
		goto b
	}
	goto l
bn:
	if Z&-32 == -96 {
		goto l
	}
	g = p
	goto b
bp:
	if Z < -64 {
		goto l
	}
	g = p
	goto b
p:
	bk = k + 2
	if uint32(bk) < uint32(j) {
		goto br
	}
	g = 0
	goto b
bl:
	if -113 < aC {
		g = p
		goto b
	}
	goto p
bk:
	if uint32((aC+112)&255) < 48 {
		goto p
	}
	g = p
	goto b
br:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(n+bk))))
	if !(cc <= -65) {
		g = 2203318222848
		goto b
	}
	aD = k + 3
	if uint32(j) <= uint32(aD) {
		g = 0
		goto b
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(n+aD))))
	if cd < -64 {
		aF = aD
		goto o
	}
	g = 3302829850624
	goto b
bd:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	bm = ci & 63
	aG = I & 31
	if !(4294967263 < uint32(I)) {
		e = aG<<6 | bm
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	bn = bm<<6 | cj&63
	if !(4294967280 <= uint32(I)) {
		e = bn | aG<<12
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	e = bn<<6 | ck&63 | aG<<18&1835008
	goto g
ab:
	aH = 0
	goto ac
ad:
	aI = aH
	goto ae
af:
	aJ = aI
	goto ag
ah:
	aK = aJ
	goto ai
aj:
	aL = aK
	goto ak
al:
	aM = aL
	goto am
an:
	aN = aM
	goto ao
ap:
	aO = aN
	goto aq
ar:
	aP = aO
	goto as
at:
	by = aP
	goto au
}
func Fn11521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, q, s, aQ, K, af, aR, v, bH, r, x, l, y, aS, ag, aT int32
	var h, A, aU, ah, i, L, N, O, aV, bI, bJ, ai, bK, aj, aW, aX int32
	var bL, P, ak, aY, bM, al, bN, am, bO, an, B, Q, bP, aZ, C, bQ int32
	var bR, R, D, bS, a0, ao, bT, a1, bU, S, bV, b, T, U, bW, c int32
	var bX, t, d, V, ap, a2, bY, aq, a3, bZ, ar, a4, b0, as, a5, b1 int32
	var at, a6, b2, au, a7, b3, av, a8, a9, b4, aw, ba, b5, ax, bb, b6 int32
	var bc, bd, b7, b8, E, u, n, z, be, ay, bf, j, F, bg, az, k int32
	var W, X, Y, bh, b9, ca, aA, cb, aB, bi, bj, cc, Z, aC, bk, cd int32
	var aD, ce, aE, cf, aF, G, aa, cg, bl, H, ch, ci, ab, I, cj, bm int32
	var aG, ck, bn, cl, e, ac, aH, bo, cm, aI, bp, cn, aJ, bq, co, aK int32
	var br, cp, aL, bs, cq, aM, bt, cr, aN, bu, bv, cs, aO, bw, ct, aP int32
	var bx, cu, by, bz, cv, cw, J, w, bA int32
	var o, f, ad, bB, bC, ae, bD, bE, bF, p, g int64
	bG = m.G0
	q = bG - 16
	m.G0 = q
	if uint32(l1) < uint32(l2) {
		goto u
	}
	s = 0
	if l2 == s {
		u = s
		goto c
	}
	aQ = l2 + -4
	if uint32(l2) < uint32(aQ) {
		goto v
	}
	K = aQ
w:
	af = l2 + -1
	if uint32(K) < uint32(af) {
		goto x
	}
	aR = af
y:
	v = af
z:
	if uint32(v) <= uint32(K) {
		r = aR
		goto A
	}
	if uint32(l2) <= uint32(v) {
		goto B
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(l0+v))))
	if bH < -64 {
		v = v + -1
		goto z
	}
	r = v + 0
A:
	if uint32(l2) < uint32(r) {
		goto C
	}
	x = 0
	if l2 == r {
		u = x
		goto c
	}
	l = l0 + r
	y = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if y <= -1 {
		goto D
	}
	d = y & 255
e:
	if 255 < uint32(d) {
		goto E
	}
	V = 1
	if uint32((d+-97)&255) < 26 {
		E = V
		goto f
	}
	if d == 95 {
		E = V
		goto f
	}
	if uint32((d+-48)&255) < 10 {
		E = V
		goto f
	}
	if uint32(d+-65) < 26 {
		E = V
		goto f
	}
E:
	if uint32(d) < 63744 {
		goto F
	}
	ap = 398
G:
	a2 = ap + 199
	bY = *(*int32)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bY) {
		goto H
	}
	aq = a2
I:
	a3 = aq + 99
	bZ = *(*int32)(unsafe.Add(a, uint32(a3<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bZ) {
		goto J
	}
	ar = a3
K:
	a4 = ar + 50
	b0 = *(*int32)(unsafe.Add(a, uint32(a4<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b0) {
		goto L
	}
	as = a4
M:
	a5 = as + 25
	b1 = *(*int32)(unsafe.Add(a, uint32(a5<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b1) {
		goto N
	}
	at = a5
O:
	a6 = at + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(a6<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b2) {
		goto P
	}
	au = a6
Q:
	a7 = au + 6
	b3 = *(*int32)(unsafe.Add(a, uint32(a7<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b3) {
		goto R
	}
	av = a7
S:
	a8 = 3
	a9 = av + a8
	b4 = *(*int32)(unsafe.Add(a, uint32(a9<<(uint(a8)%32))+uint32(_consts[178])))
	if uint32(d) < uint32(b4) {
		goto T
	}
	aw = a9
U:
	ba = aw + 2
	b5 = *(*int32)(unsafe.Add(a, uint32(ba<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b5) {
		goto V
	}
	ax = ba
W:
	bb = ax + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(bb<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b6) {
		goto X
	}
	bc = bb
Y:
	bd = bc << 3
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[178])))
	b8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[179])))
	E = base.B2i32(uint32(b7) <= uint32(d)) & base.B2i32(uint32(d) <= uint32(b8))
f:
	u = E & 255
c:
	if l1 == l2 {
		w = s
		goto d
	}
	n = l0 + l2
	z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if z <= -1 {
		goto Z
	}
	e = z & 255
g:
	if 255 < uint32(e) {
		goto aa
	}
	ac = 1
	if uint32((e+-97)&255) < 26 {
		J = ac
		goto h
	}
	if e == 95 {
		J = ac
		goto h
	}
	if uint32((e+-48)&255) < 10 {
		J = ac
		goto h
	}
	if uint32(e+-65) < 26 {
		J = ac
		goto h
	}
aa:
	if uint32(e) < 63744 {
		goto ab
	}
	aH = 398
ac:
	bo = aH + 199
	cm = *(*int32)(unsafe.Add(a, uint32(bo<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cm) {
		goto ad
	}
	aI = bo
ae:
	bp = aI + 99
	cn = *(*int32)(unsafe.Add(a, uint32(bp<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cn) {
		goto af
	}
	aJ = bp
ag:
	bq = aJ + 50
	co = *(*int32)(unsafe.Add(a, uint32(bq<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(co) {
		goto ah
	}
	aK = bq
ai:
	br = aK + 25
	cp = *(*int32)(unsafe.Add(a, uint32(br<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cp) {
		goto aj
	}
	aL = br
ak:
	bs = aL + 12
	cq = *(*int32)(unsafe.Add(a, uint32(bs<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cq) {
		goto al
	}
	aM = bs
am:
	bt = aM + 6
	cr = *(*int32)(unsafe.Add(a, uint32(bt<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cr) {
		goto an
	}
	aN = bt
ao:
	bu = 3
	bv = aN + bu
	cs = *(*int32)(unsafe.Add(a, uint32(bv<<(uint(bu)%32))+uint32(_consts[178])))
	if uint32(e) < uint32(cs) {
		goto ap
	}
	aO = bv
aq:
	bw = aO + 2
	ct = *(*int32)(unsafe.Add(a, uint32(bw<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(ct) {
		goto ar
	}
	aP = bw
as:
	bx = aP + 1
	cu = *(*int32)(unsafe.Add(a, uint32(bx<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cu) {
		goto at
	}
	by = bx
au:
	bz = by << 3
	cv = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[178])))
	cw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[179])))
	J = base.B2i32(uint32(cv) <= uint32(e)) & base.B2i32(uint32(e) <= uint32(cw))
h:
	w = J & 255
d:
	m.G0 = q + 16
	if u != 0 {
		goto av
	}
	bA = w
aw:
	return bA
B:
	bX = m.G0
	t = bX - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	bF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bF | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bF | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19774428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	T = 0
	U = 19774816
	bW = m.G0
	c = bW - 32
	m.G0 = c
	if uint32(l1) < uint32(T) {
		goto ax
	}
	if uint32(l1) < uint32(l2) {
		goto ay
	}
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(T) <= uint32(l2) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	K = 0
	goto w
x:
	aR = K
	goto y
C:
	S = 19774444
	bV = m.G0
	b = bV - 32
	m.G0 = b
	if uint32(l2) < uint32(r) {
		goto aA
	}
	if uint32(l2) < uint32(l2) {
		goto aB
	}
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(r) <= uint32(l2) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if uint32(y) < 4294967232 {
		u = x
		goto c
	}
	aS = l2 - r
	if 4294967264 <= uint32(y) {
		goto aD
	}
	ag = 2
aE:
	if uint32(aS) < uint32(ag) {
		u = x
		goto c
	}
	h = ag
aF:
	A = q + 4
	if h == 0 {
		goto q
	}
	aU = h + -7
	if uint32(h) < uint32(aU) {
		goto aG
	}
	ah = aU
aH:
	i = 0
aI:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	N = base.I32_extend8_s(L)
	if N < 0 {
		goto aJ
	}
	if ((l+3)&-4-l-i)&3 != 0 {
		goto aK
	}
	if uint32(ah) <= uint32(i) {
		B = i
		goto r
	}
	O = i
aL:
	aV = l + O
	bI = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if (bI|bJ)&-2139062144 != 0 {
		B = O
		goto r
	}
	ai = O + 8
	if uint32(ai) < uint32(ah) {
		O = ai
		goto aL
	}
	B = ai
r:
	if uint32(h) <= uint32(B) {
		C = B
		goto i
	}
	Q = B
aM:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(l+Q))))
	if bP < 0 {
		C = Q
		goto i
	}
	aZ = Q + 1
	if h != aZ {
		Q = aZ
		goto aM
	}
q:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bQ == 1 {
		u = x
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bR == 0 {
		goto aO
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	D = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if D <= -1 {
		goto aP
	}
	d = D & 255
	goto e
aQ:
	aT = 4
	if uint32(aS) < uint32(aT) {
		u = x
		goto c
	}
	if 4294967287 < uint32(y) {
		u = x
		goto c
	}
	h = aT
	goto aF
aD:
	if 4294967280 <= uint32(y) {
		goto aQ
	}
	ag = 3
	goto aE
aG:
	ah = 0
	goto aH
i:
	if uint32(C) < uint32(h) {
		i = C
		goto aI
	}
	goto q
aK:
	C = i + 1
	goto i
aJ:
	o = 1103806595072
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[180]))))
	switch bK + -2 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
		f = o
	}
a:
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = f | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto aN
m:
	C = an + 1
	goto i
j:
	am = i + 2
	if uint32(h) <= uint32(am) {
		f = 0
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(l+am))))
	if bO <= -65 {
		an = am
		goto m
	}
	f = 2203318222848
	goto a
aU:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l+aX))))
	switch L + -240 {
	case 0:
		goto aV
	default:
	case 4:
		goto aW
	}
	if 2 < uint32((N+15)&255) {
		f = o
		goto a
	}
	if ak < -64 {
		goto n
	}
	f = o
	goto a
aX:
	P = int32(*(*int8)(unsafe.Add(a, uint32(l+aW))))
	switch L + -224 {
	case 0:
		goto aY
	default:
	case 13:
		goto aZ
	}
	if uint32((N+31)&255) < 12 {
		goto a0
	}
	if N&-2 != -18 {
		f = o
		goto a
	}
	if P < -64 {
		goto j
	}
	f = o
	goto a
a1:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(l+aj))))
	if -65 < bL {
		f = o
		goto a
	}
	an = aj
	goto m
aT:
	aX = i + 1
	if uint32(aX) < uint32(h) {
		goto aU
	}
	f = 0
	goto a
aS:
	aW = i + 1
	if uint32(aW) < uint32(h) {
		goto aX
	}
	f = 0
	goto a
aR:
	aj = i + 1
	if uint32(aj) < uint32(h) {
		goto a1
	}
	f = 0
	goto a
aZ:
	if -97 < P {
		f = o
		goto a
	}
	goto j
aY:
	if P&-32 == -96 {
		goto j
	}
	f = o
	goto a
a0:
	if P < -64 {
		goto j
	}
	f = o
	goto a
n:
	aY = i + 2
	if uint32(aY) < uint32(h) {
		goto a2
	}
	f = 0
	goto a
aW:
	if -113 < ak {
		f = o
		goto a
	}
	goto n
aV:
	if uint32((ak+112)&255) < 48 {
		goto n
	}
	f = o
	goto a
a2:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(l+aY))))
	if !(bM <= -65) {
		f = 2203318222848
		goto a
	}
	al = i + 3
	if uint32(h) <= uint32(al) {
		f = 0
		goto a
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(l+al))))
	if bN < -64 {
		an = al
		goto m
	}
	f = 3302829850624
	goto a
a3:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	d = a1<<6 | bU&63 | ao<<18&1835008
	goto e
aO:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	a0 = bS & 63
	ao = D & 31
	if !(4294967263 < uint32(D)) {
		d = ao<<6 | a0
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	a1 = a0<<6 | bT&63
	if 4294967280 <= uint32(D) {
		goto a3
	}
	d = a1 | ao<<12
	goto e
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	bE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	bD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bD | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = 0
	goto G
H:
	aq = ap
	goto I
J:
	ar = aq
	goto K
L:
	as = ar
	goto M
N:
	at = as
	goto O
P:
	au = at
	goto Q
R:
	av = au
	goto S
T:
	aw = av
	goto U
V:
	ax = aw
	goto W
X:
	bc = ax
	goto Y
Z:
	if uint32(z) < 4294967232 {
		w = s
		goto d
	}
	be = l1 - l2
	if 4294967264 <= uint32(z) {
		goto a4
	}
	ay = 2
a5:
	if uint32(be) < uint32(ay) {
		w = s
		goto d
	}
	j = ay
a6:
	F = q + 4
	if j == 0 {
		goto s
	}
	bg = j + -7
	if uint32(j) < uint32(bg) {
		goto a7
	}
	az = bg
a8:
	k = 0
a9:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n+k))))
	X = base.I32_extend8_s(W)
	if X < 0 {
		goto ba
	}
	if ((n+3)&-4-n-k)&3 != 0 {
		goto bb
	}
	if uint32(az) <= uint32(k) {
		G = k
		goto t
	}
	Y = k
bc:
	bh = n + Y
	b9 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(bh)))
	if (b9|ca)&-2139062144 != 0 {
		G = Y
		goto t
	}
	aA = Y + 8
	if uint32(aA) < uint32(az) {
		Y = aA
		goto bc
	}
	G = aA
t:
	if uint32(j) <= uint32(G) {
		H = G
		goto k
	}
	aa = G
bd:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(n+aa))))
	if cg < 0 {
		H = aa
		goto k
	}
	bl = aa + 1
	if j != bl {
		aa = bl
		goto bd
	}
s:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
be:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ch != 0 {
		w = s
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ci == 0 {
		goto bf
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	I = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if I <= -1 {
		goto bg
	}
	e = I & 255
	goto g
bh:
	bf = 4
	if uint32(be) < uint32(bf) {
		w = s
		goto d
	}
	if 4294967287 < uint32(z) {
		w = s
		goto d
	}
	j = bf
	goto a6
a4:
	if 4294967280 <= uint32(z) {
		goto bh
	}
	ay = 3
	goto a5
a7:
	az = 0
	goto a8
k:
	if uint32(H) < uint32(j) {
		k = H
		goto a9
	}
	goto s
bb:
	H = k + 1
	goto k
ba:
	p = 1103806595072
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[180]))))
	switch cb + -2 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	default:
		g = p
	}
b:
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = g | base.I64_extend_i32_u(k)
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto be
o:
	H = aF + 1
	goto k
l:
	aE = k + 2
	if uint32(j) <= uint32(aE) {
		g = 0
		goto b
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(n+aE))))
	if cf <= -65 {
		aF = aE
		goto o
	}
	g = 2203318222848
	goto b
bl:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(n+bj))))
	switch W + -240 {
	case 0:
		goto bm
	default:
	case 4:
		goto bn
	}
	if 2 < uint32((X+15)&255) {
		g = p
		goto b
	}
	if aC < -64 {
		goto p
	}
	g = p
	goto b
bo:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(n+bi))))
	switch W + -224 {
	case 0:
		goto bp
	default:
	case 13:
		goto bq
	}
	if uint32((X+31)&255) < 12 {
		goto br
	}
	if X&-2 != -18 {
		g = p
		goto b
	}
	if Z < -64 {
		goto l
	}
	g = p
	goto b
bs:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(n+aB))))
	if -65 < cc {
		g = p
		goto b
	}
	aF = aB
	goto o
bk:
	bj = k + 1
	if uint32(bj) < uint32(j) {
		goto bl
	}
	g = 0
	goto b
bj:
	bi = k + 1
	if uint32(bi) < uint32(j) {
		goto bo
	}
	g = 0
	goto b
bi:
	aB = k + 1
	if uint32(aB) < uint32(j) {
		goto bs
	}
	g = 0
	goto b
bq:
	if -97 < Z {
		g = p
		goto b
	}
	goto l
bp:
	if Z&-32 == -96 {
		goto l
	}
	g = p
	goto b
br:
	if Z < -64 {
		goto l
	}
	g = p
	goto b
p:
	bk = k + 2
	if uint32(bk) < uint32(j) {
		goto bt
	}
	g = 0
	goto b
bn:
	if -113 < aC {
		g = p
		goto b
	}
	goto p
bm:
	if uint32((aC+112)&255) < 48 {
		goto p
	}
	g = p
	goto b
bt:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(n+bk))))
	if !(cd <= -65) {
		g = 2203318222848
		goto b
	}
	aD = k + 3
	if uint32(j) <= uint32(aD) {
		g = 0
		goto b
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(n+aD))))
	if ce < -64 {
		aF = aD
		goto o
	}
	g = 3302829850624
	goto b
bf:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	bm = cj & 63
	aG = I & 31
	if !(4294967263 < uint32(I)) {
		e = aG<<6 | bm
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	bn = bm<<6 | ck&63
	if !(4294967280 <= uint32(I)) {
		e = bn | aG<<12
		goto g
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	e = bn<<6 | cl&63 | aG<<18&1835008
	goto g
ab:
	aH = 0
	goto ac
ad:
	aI = aH
	goto ae
af:
	aJ = aI
	goto ag
ah:
	aK = aJ
	goto ai
aj:
	aL = aK
	goto ak
al:
	aM = aL
	goto am
an:
	aN = aM
	goto ao
ap:
	aO = aN
	goto aq
ar:
	aP = aO
	goto as
at:
	by = aP
	goto au
av:
	bA = 0
	goto aw
}
func Fn11522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bE, r, aP, J, ae, aQ, u, bF, s, w, n, x, aR, af, aS, h int32
	var z, aT, ag, i, K, L, N, aU, bG, bH, ah, bI, ai, aV, aW, bJ int32
	var O, aj, aX, bK, ak, bL, al, bM, am, A, P, bN, aY, B, bO, bP int32
	var Q, C, bQ, aZ, an, bR, a0, bS, R, bT, b, S, T, bU, c, bV int32
	var t, d, U, ao, a1, bW, ap, a2, bX, aq, a3, bY, ar, a4, bZ, as int32
	var a5, b0, at, a6, b1, au, a7, a8, b2, av, a9, b3, aw, ba, b4, bb int32
	var bc, b5, b6, D, j, o, y, bd, ax, be, k, E, bf, ay, l, V int32
	var W, X, bg, b7, b8, az, b9, aA, bh, bi, ca, Y, aB, bj, cb, aC int32
	var cc, aD, cd, aE, F, Z, ce, bk, G, cf, cg, aa, H, ch, bl, aF int32
	var ci, bm, cj, e, ab, aG, bn, ck, aH, bo, cl, aI, bp, cm, aJ, bq int32
	var cn, aK, br, co, aL, bs, cp, aM, bt, bu, cq, aN, bv, cr, aO, bw int32
	var cs, bx, by, ct, cu, I, v int32
	var p, f, ac, bz, bA, ad, bB, bC, bD, q, g int64
	bE = m.G0
	r = bE - 16
	m.G0 = r
	if uint32(l1) < uint32(l2) {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	j = 0
c:
	if l1 == l2 {
		v = j
		goto d
	}
	o = l0 + l2
	y = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if y <= -1 {
		goto w
	}
	e = y & 255
f:
	if 255 < uint32(e) {
		goto x
	}
	ab = 1
	if uint32((e+-97)&255) < 26 {
		I = ab
		goto g
	}
	if e == 95 {
		I = ab
		goto g
	}
	if uint32((e+-48)&255) < 10 {
		I = ab
		goto g
	}
	if uint32(e+-65) < 26 {
		I = ab
		goto g
	}
x:
	if uint32(e) < 63744 {
		goto y
	}
	aG = 398
z:
	bn = aG + 199
	ck = *(*int32)(unsafe.Add(a, uint32(bn<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(ck) {
		goto A
	}
	aH = bn
B:
	bo = aH + 99
	cl = *(*int32)(unsafe.Add(a, uint32(bo<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cl) {
		goto C
	}
	aI = bo
D:
	bp = aI + 50
	cm = *(*int32)(unsafe.Add(a, uint32(bp<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cm) {
		goto E
	}
	aJ = bp
F:
	bq = aJ + 25
	cn = *(*int32)(unsafe.Add(a, uint32(bq<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cn) {
		goto G
	}
	aK = bq
H:
	br = aK + 12
	co = *(*int32)(unsafe.Add(a, uint32(br<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(co) {
		goto I
	}
	aL = br
J:
	bs = aL + 6
	cp = *(*int32)(unsafe.Add(a, uint32(bs<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cp) {
		goto K
	}
	aM = bs
L:
	bt = 3
	bu = aM + bt
	cq = *(*int32)(unsafe.Add(a, uint32(bu<<(uint(bt)%32))+uint32(_consts[178])))
	if uint32(e) < uint32(cq) {
		goto M
	}
	aN = bu
N:
	bv = aN + 2
	cr = *(*int32)(unsafe.Add(a, uint32(bv<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cr) {
		goto O
	}
	aO = bv
P:
	bw = aO + 1
	cs = *(*int32)(unsafe.Add(a, uint32(bw<<3)+uint32(_consts[178])))
	if uint32(e) < uint32(cs) {
		goto Q
	}
	bx = bw
R:
	by = bx << 3
	ct = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[178])))
	cu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[179])))
	I = base.B2i32(uint32(ct) <= uint32(e)) & base.B2i32(uint32(e) <= uint32(cu))
g:
	v = j & (I&255 ^ -1)
d:
	m.G0 = r + 16
	return v
e:
	if 255 < uint32(d) {
		goto S
	}
	U = 1
	if uint32((d+-97)&255) < 26 {
		D = U
		goto h
	}
	if d == 95 {
		D = U
		goto h
	}
	if uint32((d+-48)&255) < 10 {
		D = U
		goto h
	}
	if uint32(d+-65) < 26 {
		D = U
		goto h
	}
S:
	if uint32(d) < 63744 {
		goto T
	}
	ao = 398
U:
	a1 = ao + 199
	bW = *(*int32)(unsafe.Add(a, uint32(a1<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bW) {
		goto V
	}
	ap = a1
W:
	a2 = ap + 99
	bX = *(*int32)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bX) {
		goto X
	}
	aq = a2
Y:
	a3 = aq + 50
	bY = *(*int32)(unsafe.Add(a, uint32(a3<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bY) {
		goto Z
	}
	ar = a3
aa:
	a4 = ar + 25
	bZ = *(*int32)(unsafe.Add(a, uint32(a4<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(bZ) {
		goto ab
	}
	as = a4
ac:
	a5 = as + 12
	b0 = *(*int32)(unsafe.Add(a, uint32(a5<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b0) {
		goto ad
	}
	at = a5
ae:
	a6 = at + 6
	b1 = *(*int32)(unsafe.Add(a, uint32(a6<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b1) {
		goto af
	}
	au = a6
ag:
	a7 = 3
	a8 = au + a7
	b2 = *(*int32)(unsafe.Add(a, uint32(a8<<(uint(a7)%32))+uint32(_consts[178])))
	if uint32(d) < uint32(b2) {
		goto ah
	}
	av = a8
ai:
	a9 = av + 2
	b3 = *(*int32)(unsafe.Add(a, uint32(a9<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b3) {
		goto aj
	}
	aw = a9
ak:
	ba = aw + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(ba<<3)+uint32(_consts[178])))
	if uint32(d) < uint32(b4) {
		goto al
	}
	bb = ba
am:
	bc = bb << 3
	b5 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[178])))
	b6 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[179])))
	D = base.B2i32(uint32(b5) <= uint32(d)) & base.B2i32(uint32(d) <= uint32(b6))
h:
	j = D & 255
	goto c
an:
	bV = m.G0
	t = bV - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	bD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bD | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bD | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19774428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	S = 0
	T = 19774816
	bU = m.G0
	c = bU - 32
	m.G0 = c
	if uint32(l1) < uint32(S) {
		goto ao
	}
	if uint32(l1) < uint32(l2) {
		goto ap
	}
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(S) <= uint32(l2) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aP = l2 + -4
	if uint32(l2) < uint32(aP) {
		goto ar
	}
	J = aP
as:
	ae = l2 + -1
	if uint32(J) < uint32(ae) {
		goto at
	}
	aQ = ae
au:
	u = ae
av:
	if uint32(u) <= uint32(J) {
		s = aQ
		goto aw
	}
	if uint32(l2) <= uint32(u) {
		goto an
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(l0+u))))
	if bF < -64 {
		u = u + -1
		goto av
	}
	s = u + 0
aw:
	if uint32(l2) < uint32(s) {
		goto ax
	}
	w = 0
	if l2 == s {
		j = w
		goto c
	}
	n = l0 + s
	x = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if x <= -1 {
		goto ay
	}
	d = x & 255
	goto e
ar:
	J = 0
	goto as
at:
	aQ = J
	goto au
ax:
	R = 19774444
	bT = m.G0
	b = bT - 32
	m.G0 = b
	if uint32(l2) < uint32(s) {
		goto az
	}
	if uint32(l2) < uint32(l2) {
		goto aA
	}
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(s) <= uint32(l2) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if uint32(x) < 4294967232 {
		j = w
		goto c
	}
	aR = l2 - s
	if 4294967264 <= uint32(x) {
		goto aC
	}
	af = 2
aD:
	if uint32(aR) < uint32(af) {
		j = w
		goto c
	}
	h = af
aE:
	z = r + 4
	if h == 0 {
		goto q
	}
	aT = h + -7
	if uint32(h) < uint32(aT) {
		goto aF
	}
	ag = aT
aG:
	i = 0
aH:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n+i))))
	L = base.I32_extend8_s(K)
	if L < 0 {
		goto aI
	}
	if ((n+3)&-4-n-i)&3 != 0 {
		goto aJ
	}
	if uint32(ag) <= uint32(i) {
		A = i
		goto r
	}
	N = i
aK:
	aU = n + N
	bG = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if (bG|bH)&-2139062144 != 0 {
		A = N
		goto r
	}
	ah = N + 8
	if uint32(ah) < uint32(ag) {
		N = ah
		goto aK
	}
	A = ah
r:
	if uint32(h) <= uint32(A) {
		B = A
		goto i
	}
	P = A
aL:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(n+P))))
	if bN < 0 {
		B = P
		goto i
	}
	aY = P + 1
	if h != aY {
		P = aY
		goto aL
	}
q:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
aM:
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bO == 1 {
		j = w
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bP == 0 {
		goto aN
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	C = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if C <= -1 {
		goto aO
	}
	d = C & 255
	goto e
aP:
	aS = 4
	if uint32(aR) < uint32(aS) {
		j = w
		goto c
	}
	if 4294967287 < uint32(x) {
		j = w
		goto c
	}
	h = aS
	goto aE
aC:
	if 4294967280 <= uint32(x) {
		goto aP
	}
	af = 3
	goto aD
aF:
	ag = 0
	goto aG
i:
	if uint32(B) < uint32(h) {
		i = B
		goto aH
	}
	goto q
aJ:
	B = i + 1
	goto i
aI:
	p = 1103806595072
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[180]))))
	switch bI + -2 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
		f = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = f | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto aM
m:
	B = am + 1
	goto i
j:
	al = i + 2
	if uint32(h) <= uint32(al) {
		f = 0
		goto a
	}
	bM = int32(*(*int8)(unsafe.Add(a, uint32(n+al))))
	if bM <= -65 {
		am = al
		goto m
	}
	f = 2203318222848
	goto a
aT:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(n+aW))))
	switch K + -240 {
	case 0:
		goto aU
	default:
	case 4:
		goto aV
	}
	if 2 < uint32((L+15)&255) {
		f = p
		goto a
	}
	if aj < -64 {
		goto n
	}
	f = p
	goto a
aW:
	O = int32(*(*int8)(unsafe.Add(a, uint32(n+aV))))
	switch K + -224 {
	case 0:
		goto aX
	default:
	case 13:
		goto aY
	}
	if uint32((L+31)&255) < 12 {
		goto aZ
	}
	if L&-2 != -18 {
		f = p
		goto a
	}
	if O < -64 {
		goto j
	}
	f = p
	goto a
a0:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(n+ai))))
	if -65 < bJ {
		f = p
		goto a
	}
	am = ai
	goto m
aS:
	aW = i + 1
	if uint32(aW) < uint32(h) {
		goto aT
	}
	f = 0
	goto a
aR:
	aV = i + 1
	if uint32(aV) < uint32(h) {
		goto aW
	}
	f = 0
	goto a
aQ:
	ai = i + 1
	if uint32(ai) < uint32(h) {
		goto a0
	}
	f = 0
	goto a
aY:
	if -97 < O {
		f = p
		goto a
	}
	goto j
aX:
	if O&-32 == -96 {
		goto j
	}
	f = p
	goto a
aZ:
	if O < -64 {
		goto j
	}
	f = p
	goto a
n:
	aX = i + 2
	if uint32(aX) < uint32(h) {
		goto a1
	}
	f = 0
	goto a
aV:
	if -113 < aj {
		f = p
		goto a
	}
	goto n
aU:
	if uint32((aj+112)&255) < 48 {
		goto n
	}
	f = p
	goto a
a1:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(n+aX))))
	if !(bK <= -65) {
		f = 2203318222848
		goto a
	}
	ak = i + 3
	if uint32(h) <= uint32(ak) {
		f = 0
		goto a
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(n+ak))))
	if bL < -64 {
		am = ak
		goto m
	}
	f = 3302829850624
	goto a
a2:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	d = a0<<6 | bS&63 | an<<18&1835008
	goto e
aN:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	aZ = bQ & 63
	an = C & 31
	if !(4294967263 < uint32(C)) {
		d = an<<6 | aZ
		goto e
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	a0 = aZ<<6 | bR&63
	if 4294967280 <= uint32(C) {
		goto a2
	}
	d = a0 | an<<12
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	bC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bC | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	bB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ao = 0
	goto U
V:
	ap = ao
	goto W
X:
	aq = ap
	goto Y
Z:
	ar = aq
	goto aa
ab:
	as = ar
	goto ac
ad:
	at = as
	goto ae
af:
	au = at
	goto ag
ah:
	av = au
	goto ai
aj:
	aw = av
	goto ak
al:
	bb = aw
	goto am
w:
	if uint32(y) < 4294967232 {
		v = j
		goto d
	}
	bd = l1 - l2
	if 4294967264 <= uint32(y) {
		goto a3
	}
	ax = 2
a4:
	if uint32(bd) < uint32(ax) {
		v = j
		goto d
	}
	k = ax
a5:
	E = r + 4
	if k == 0 {
		goto s
	}
	bf = k + -7
	if uint32(k) < uint32(bf) {
		goto a6
	}
	ay = bf
a7:
	l = 0
a8:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o+l))))
	W = base.I32_extend8_s(V)
	if W < 0 {
		goto a9
	}
	if ((o+3)&-4-o-l)&3 != 0 {
		goto ba
	}
	if uint32(ay) <= uint32(l) {
		F = l
		goto t
	}
	X = l
bb:
	bg = o + X
	b7 = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if (b7|b8)&-2139062144 != 0 {
		F = X
		goto t
	}
	az = X + 8
	if uint32(az) < uint32(ay) {
		X = az
		goto bb
	}
	F = az
t:
	if uint32(k) <= uint32(F) {
		G = F
		goto k
	}
	Z = F
bc:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(o+Z))))
	if ce < 0 {
		G = Z
		goto k
	}
	bk = Z + 1
	if k != bk {
		Z = bk
		goto bc
	}
s:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cf != 0 {
		v = j
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cg == 0 {
		goto be
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	H = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if H <= -1 {
		goto bf
	}
	e = H & 255
	goto f
bg:
	be = 4
	if uint32(bd) < uint32(be) {
		v = j
		goto d
	}
	if 4294967287 < uint32(y) {
		v = j
		goto d
	}
	k = be
	goto a5
a3:
	if 4294967280 <= uint32(y) {
		goto bg
	}
	ax = 3
	goto a4
a6:
	ay = 0
	goto a7
k:
	if uint32(G) < uint32(k) {
		l = G
		goto a8
	}
	goto s
ba:
	G = l + 1
	goto k
a9:
	q = 1103806595072
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[180]))))
	switch b9 + -2 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
		g = q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = g | base.I64_extend_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	goto bd
o:
	G = aE + 1
	goto k
l:
	aD = l + 2
	if uint32(k) <= uint32(aD) {
		g = 0
		goto b
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(o+aD))))
	if cd <= -65 {
		aE = aD
		goto o
	}
	g = 2203318222848
	goto b
bk:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(o+bi))))
	switch V + -240 {
	case 0:
		goto bl
	default:
	case 4:
		goto bm
	}
	if 2 < uint32((W+15)&255) {
		g = q
		goto b
	}
	if aB < -64 {
		goto p
	}
	g = q
	goto b
bn:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(o+bh))))
	switch V + -224 {
	case 0:
		goto bo
	default:
	case 13:
		goto bp
	}
	if uint32((W+31)&255) < 12 {
		goto bq
	}
	if W&-2 != -18 {
		g = q
		goto b
	}
	if Y < -64 {
		goto l
	}
	g = q
	goto b
br:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(o+aA))))
	if -65 < ca {
		g = q
		goto b
	}
	aE = aA
	goto o
bj:
	bi = l + 1
	if uint32(bi) < uint32(k) {
		goto bk
	}
	g = 0
	goto b
bi:
	bh = l + 1
	if uint32(bh) < uint32(k) {
		goto bn
	}
	g = 0
	goto b
bh:
	aA = l + 1
	if uint32(aA) < uint32(k) {
		goto br
	}
	g = 0
	goto b
bp:
	if -97 < Y {
		g = q
		goto b
	}
	goto l
bo:
	if Y&-32 == -96 {
		goto l
	}
	g = q
	goto b
bq:
	if Y < -64 {
		goto l
	}
	g = q
	goto b
p:
	bj = l + 2
	if uint32(bj) < uint32(k) {
		goto bs
	}
	g = 0
	goto b
bm:
	if -113 < aB {
		g = q
		goto b
	}
	goto p
bl:
	if uint32((aB+112)&255) < 48 {
		goto p
	}
	g = q
	goto b
bs:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(o+bj))))
	if !(cb <= -65) {
		g = 2203318222848
		goto b
	}
	aC = l + 3
	if uint32(k) <= uint32(aC) {
		g = 0
		goto b
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(o+aC))))
	if cc < -64 {
		aE = aC
		goto o
	}
	g = 3302829850624
	goto b
be:
	Fn8672(m, 19631636, 43, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	bl = ch & 63
	aF = H & 31
	if !(4294967263 < uint32(H)) {
		e = aF<<6 | bl
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	bm = bl<<6 | ci&63
	if !(4294967280 <= uint32(H)) {
		e = bm | aF<<12
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	e = bm<<6 | cj&63 | aF<<18&1835008
	goto f
y:
	aG = 0
	goto z
A:
	aH = aG
	goto B
C:
	aI = aH
	goto D
E:
	aJ = aI
	goto F
G:
	aK = aJ
	goto H
I:
	aL = aK
	goto J
K:
	aM = aL
	goto L
M:
	aN = aM
	goto N
O:
	aO = aN
	goto P
Q:
	bx = aO
	goto R
}
func Fn11693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, v, w, x, h, y, Z, aa, d, f, z, g, A, i, B int32
	var C, ab, ac, D, j, k, E, ad, l, F, G, c, H, ae, e, n int32
	var I, o, J, af, K, p, q, ag, ah, ai, aj, L, r, N, O, P int32
	var Q, R, S, ak, s, t, u, T, U, al, V, am, W, an, X, ao int32
	var ap int32
	var aq, ar, as, at, au, av, aw int64
	Y = m.G0
	b = Y - 592
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	w = *(*int32)(unsafe.Add(a, uint32(v)+324))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x <= -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+324))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y != 0 {
		goto d
	}
	d = 0
e:
	if 1073741823 < uint32(d) {
		goto a
	}
	f = d << 2
	if 2147483645 <= uint32(f) {
		goto a
	}
	if f != 0 {
		goto f
	}
	g = 4
	A = 0
g:
	if uint32(d) < 2 {
		goto h
	}
	i = f + -4
	if i == 0 {
		goto i
	}
	base.MemoryFill(m, g, int32(0), i)
i:
	B = i + g
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
k:
	C = -1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if ab == C {
		T = C
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+324))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if j != 0 {
		goto m
	}
	k = 0
	s = k
	t = k
	u = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	T = s
l:
	U = 2
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq^2|ar == 0 {
		V = U
		goto n
	}
	Fn11694(m, b+16, l1)
	a = m.M
	Fn11694(m, b+208, l1+656)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+384))
	V = al
n:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+1712))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+1720))
	if as^2|at == 0 {
		W = U
		goto o
	}
	Fn11694(m, b+400, l1+1712)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+576))
	W = am
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	base.MemoryCopy(m, l0+24, b+400, int32(176))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = W
	au = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = au
	an = *(*int32)(unsafe.Add(a, uint32(b)+588))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = an
	base.MemoryCopy(m, l0+216, b+16, int32(368))
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = T
	X = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = X
	av = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = av
	ao = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = ao
	aw = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = aw
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = ap
	m.G0 = b + 592
	return
p:
	Fn8571(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+y<<3+-4)))
	d = aa
	goto e
f:
	z = Fn12723(m, f)
	a = m.M
	if z == 0 {
		goto p
	}
	g = z
	A = d
	goto g
h:
	if d == 0 {
		goto k
	}
	B = g
	goto j
m:
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ad+j<<3+-4)))
	F = j << 1
	G = l - F
	if uint32(l) < uint32(G) {
		goto q
	}
	c = G
r:
	if uint32(F) < uint32(l) {
		goto s
	}
	s = E
	t = 0
	u = c
	goto b
q:
	c = E
	goto r
s:
	H = 4
	ae = m.G0
	e = ae - 16
	m.G0 = e
	n = c + 0
	if uint32(c) <= uint32(n) {
		goto t
	}
	I = 0
	Fn8633(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 2
	O = L + r<<(uint(N)%32)
	if uint32(c) < uint32(N) {
		R = r
		S = O
		goto v
	}
	P = c<<2 + -4
	if P == 0 {
		goto w
	}
	base.MemoryFill(m, O, int32(0), P)
w:
	Q = r + c
	R = Q + -1
	S = L + Q<<2 + -4
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ak
	t = R + 1
	u = c
	goto b
t:
	o = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	if uint32(n) < uint32(K) {
		goto x
	}
	p = n
y:
	if uint32(p) < uint32(o) {
		goto z
	}
	q = p
A:
	Fn11529(m, e+o, J, af, q, H, H)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag != 1 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, ah, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	p = K
	goto y
z:
	q = o
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	m.G0 = e + 16
	goto u
}
func Fn11919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, A, i, t, c, B, C, D, n, U, o, p, V, W, X int32
	var Y, E, j, k, F, Z, aa, G, ab, ac, ad, ae, H, I, q, u int32
	var af, l, ag, J, r, ah, e, v, K, ai, L, w, aj, ak, al, am int32
	var N, O, an, s, ao, ap, P, aq, ar, Q, as, at, g, au, av, aw int32
	var ax, d int32
	var R, ay, h, az, aA, aB, aC, aD, x, S, aE, y, aF, aG, z, aH int64
	var aI, T int64
	b = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = b << 3
	A = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b != 0 {
		goto i
	}
	z = -3750763034362895579
b:
	if A == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = base.I64_rem_u_s(z, base.I64_extend_i32_u(A))
	o = base.I32_wrap_i64(aH)
	p = U + o*20
	V = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if V != W {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if X != b {
		goto a
	}
	if b == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = b
	j = Y
	k = i
k:
	F = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k+F))))
	if Z != aa {
		goto a
	}
	G = 5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j+G))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k+G))))
	if ab != ac {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad != ae {
		goto a
	}
	H = 8
	I = E + -1
	if I == 0 {
		goto c
	}
	E = I
	j = j + H
	k = k + H
	goto k
i:
	t = f + -8
	if t != 0 {
		goto l
	}
	S = -3750763034362895579
	n = i
m:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	y = 1099511628211
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	z = (((S^aE)*y^aF)*y ^ aG) * y
	goto b
l:
	R = -3750763034362895579
	c = i
	B = (int32(uint32(t)>>3) + 1) & 1073741822
n:
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	h = 1099511628211
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
	x = ((((((R^ay)*h^az)*h^aA)*h^aB)*h^aC)*h ^ aD) * h
	C = c + 16
	D = B + -2
	if D != 0 {
		R = x
		c = C
		B = D
		goto n
	}
	if t&8 != 0 {
		z = x
		goto b
	}
	S = x
	n = C
	goto m
o:
	ax = m.G0
	d = ax - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	T = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19768420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8571(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19631972, 115, 19768436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if uint32(Q) <= uint32(o) {
		goto o
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = at + o*20
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if au != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(g+4)))
		Fn12726(m, av)
		a = m.M
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aI
	goto d
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar == 0 {
		goto d
	}
	Fn12726(m, i)
	a = m.M
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	goto f
a:
	if b != 0 {
		goto q
	}
	u = 4
g:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = af + f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != ag {
		goto h
	}
	J = 16
	r = l1 + J
	ah = m.G0
	e = ah - J
	m.G0 = e
	v = 4
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	L = K << 1
	if uint32(v) < uint32(L) {
		goto r
	}
	w = v
s:
	Fn11529(m, e+v, K, ai, w, 4, 16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj != 1 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, ak, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	q = Fn12723(m, f)
	a = m.M
	if q == 0 {
		goto p
	}
	if f == 0 {
		u = q
		goto g
	}
	base.MemoryCopy(m, q, i, f)
	u = q
	goto g
h:
	N = 1
	O = l + N
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = O
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = an + l<<4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao != N {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(ap+O<<4) <= uint32(P) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto f
r:
	w = L
	goto s
t:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	m.G0 = e + 16
	goto h
}
func Fn12156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, h, j, r, X, f, Y, o, k, Z, z, s, aa, A int32
	var ab, l, B, C, D, E, d, F, G, H, I, t, J, K, ac, u int32
	var L, ad, ae, af, N, O, ag, v, P, ah, e, ai, n, w, aj, p int32
	var ak, g, x, Q, al, R, y, am, an, ao, ap, aq, c, ar, S, as int32
	var at, T, au, i, U, av, q int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	V = m.G0
	b = V - 368
	m.G0 = b
	W = m.G0
	h = W - 16
	m.G0 = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(X)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	if f == 0 {
		goto b
	}
	if uint32(f) < uint32(j) {
		goto g
	}
	if f == j {
		goto b
	}
h:
	Fn8634(m, r, j, f, j, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	if l != 91 {
		goto j
	}
	Fn12173(m, b+64, l1)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B != -2 {
		goto k
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	E = D
	d = C
m:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1114111 < uint32(F) {
		goto n
	}
	G = 2
o:
	switch G {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto p
	case 6:
		goto q
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == 0 {
		goto r
	}
	t = H
	J = I
s:
	Fn12139(m, t)
	a = m.M
	K = J + -1
	if K != 0 {
		t = t + 88
		J = K
		goto s
	}
r:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac == 0 {
		goto a
	}
	v = H
d:
	Fn12725(m, v)
	a = m.M
a:
	P = E + -1
	if P != 0 {
		E = P
		d = d + 88
		goto m
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah != 0 {
		Fn12726(m, C)
		a = m.M
	}
t:
	m.G0 = b + 368
	return
b:
	if f == j {
		goto u
	}
	o = r + f
	k = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if k <= -1 {
		goto v
	}
	l = k & 255
c:
	m.G0 = h + 16
	goto i
g:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(r+f))))
	if Y < -64 {
		goto h
	}
	goto b
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	l = A<<6 | ab&63 | s<<18&1835008
	goto c
u:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(h+4)
	Fn8594(m, 16778016, h+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	z = Z & 63
	s = k & 31
	if !(4294967263 < uint32(k)) {
		l = s<<6 | z
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	A = z<<6 | aa&63
	if 4294967280 <= uint32(k) {
		goto w
	}
	l = A | s<<12
	goto c
x:
	av = m.G0
	q = av - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(q+15)
	Fn8594(m, 16780778, q, 19779688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = 0
	au = m.G0
	i = au - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19779684
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 64
	U = 19778732
	Fn9160(m, T, i+8, U, i+12, U, T, i, 19779704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.MemoryCopy(m, b+284, b+132, int32(84))
	aM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ai != 0 {
		goto x
	}
	n = b + 332
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	w = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if w != aj {
		goto e
	}
	p = e + 36
	ak = m.G0
	g = ak - 16
	m.G0 = g
	x = 4
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = Q << 1
	if uint32(x) < uint32(R) {
		goto y
	}
	y = x
z:
	Fn12063(m, g+x, Q, al, y, 4, 152)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am != 1 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, an, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(d+4+O)))
	v = ag
	goto d
q:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12140(m, N)
	a = m.M
	v = N
	goto d
p:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u < 0 {
		goto B
	}
	L = 2
C:
	switch L {
	case 0:
		goto a
	case 1:
		goto D
	default:
	}
	if u == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, ad)
	a = m.M
E:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae == 0 {
		goto a
	}
	O = 16
	goto f
n:
	G = F + -1114112
	goto o
D:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af == 0 {
		goto a
	}
	O = 8
	goto f
B:
	L = u ^ -2147483648
	goto C
e:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = aq + w*152
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	aU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = a1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ar
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = bb
	S = 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = w + S
	as = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as + S
	at = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = at
	bc = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto t
y:
	y = R
	goto z
A:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ap
	m.G0 = g + 16
	goto e
}
func Fn12468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, aR, c, aS, aa, aT, aU, ab, aV, aW, ac, aX, aY, ad, aZ int32
	var a0, ae, af, a1, a2, ag, ah, a3, a4, a5, ai, aj, a6, ak, z, a7 int32
	var a8, a9, ba, A, al, bb, B, bc, bd, k, be, bf, d, C, bg, D int32
	var E, am, bh, an, ao, ap, F, G, bi, H, aq, I, p, bj, q, J int32
	var ar, as, l, e, f, at, n, bk, bl, g, K, bm, L, N, au, bn int32
	var av, aw, ax, O, P, bo, Q, ay, R, r, bp, h, bq, az, aA, S int32
	var T, aB, aC, s, U, aD, V, br, aE, i, bs, t, bt, u, bu, v int32
	var bv, W, j, aF, aG, aH, aI, X, aJ, aK, aL, Y, aM, aN, bw, o int32
	var aO, bx, by, bz, bA, bB, bC, bD, aP, Z, bE, bF, w int32
	var bG, bH, x, y int64
	_, _, _, _, _, _ = a7, bc, be, bk, bq, bx
	aQ = m.G0
	b = aQ - 208
	m.G0 = b
	switch l0 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	by = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = 5
	w = by
c:
	m.G0 = b + 208
	return w
e:
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = 51
	w = bF
	goto c
j:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bD = m.G0
	aP = 16
	Z = bD - aP
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = b
	bE = Fn12661(m, l2, l3, 16956717, b)
	a = m.M
	m.G0 = Z + aP
	if uint32(bE) < uint32(l3) {
		w = l2
		goto c
	}
	goto e
k:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	c = 8
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aa = aR<<(uint(c)%32) | aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	ab = aT<<(uint(c)%32) | aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	ac = aV<<(uint(c)%32) | aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ad = aX<<(uint(c)%32) | aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	ae = aZ<<(uint(c)%32) | a0
	af = l1 + c
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ag = a1<<(uint(c)%32) | a2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	if bG|(bH^4294901760) == 0 {
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ag
	ai = 8
	*(*int32)(unsafe.Add(a, uint32(b+88))) = a5 | ah<<(uint(ai)%32)
	*(*int32)(unsafe.Add(a, uint32(b+92))) = a3 | a4<<(uint(ai)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aj = b + 64
	a6 = m.G0
	ak = 16
	z = a6 - ak
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj
	a7 = Fn12661(m, b+96, 100, 16785875, aj)
	a = m.M
	m.G0 = z + ak
m:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bd == 0 {
		goto d
	}
	k = b + 96
	be = 17002656
	bf = m.G0
	d = bf - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	C = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if C != 0 {
		goto n
	}
	q = 0
f:
	if 3 < q {
		goto o
	}
	J = 2
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if ar != 0 {
		goto q
	}
	s = J
	U = 0
	aD = 2
r:
	if s < 4 {
		goto d
	}
	V = b + 96 + U
	br = 14906
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(br)
	aE = aD - (s + U)
	if aE == 0 {
		goto d
	}
	base.MemoryCopy(m, V+2, V+s, aE)
d:
	i = b + 96
	if i&3 == 0 {
		j = i
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bs != 0 {
		goto s
	}
	aO = i - i
t:
	if uint32(l3) <= uint32(aO) {
		goto e
	}
	bx = Fn12680(m, l2, b+96)
	a = m.M
	w = l2
	goto c
l:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = ba
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b+44))) = a8
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	A = 16
	al = b + A
	bb = m.G0
	B = bb - A
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = al
	bc = Fn12661(m, b+96, 100, 16956699, al)
	a = m.M
	m.G0 = B + A
	goto m
n:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if bg == 0 {
		goto u
	}
	D = 17002657
	E = C
v:
	am = d + int32(uint32(E)>>3)&28
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(bh) | int64(an<<(uint(E)%32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ao != 0 {
		D = D + an
		E = ao
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ap == 0 {
		I = k
		goto g
	}
	F = k
	G = ap
w:
	bi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(G)>>3)&28)))
	if int32(uint32(bi)>>(uint(G)%32))&1 == 0 {
		I = F
		goto g
	}
	H = F + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aq != 0 {
		F = H
		G = aq
		goto w
	}
	I = H
g:
	q = I - k
	goto f
u:
	p = 0
x:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k+p))))
	if bj == C {
		p = p + 1
		goto x
	}
	q = p + 0
	goto f
o:
	J = q
	goto p
q:
	as = ar
	l = 2
	e = J
	f = 0
y:
	if as&255 != 58 {
		S = e
		T = f
		goto z
	}
	at = -1
	n = b + 96 + l + at
	bk = 17002656
	bl = m.G0
	g = bl - 32
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = y
	K = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if K != 0 {
		goto A
	}
	h = 0
h:
	bq = base.B2i32(e+base.B2i32(f == 0) < h)
	if e+base.B2i32(f == 0) < h {
		goto B
	}
	az = f
C:
	if e+base.B2i32(f == 0) < h {
		goto D
	}
	aA = e
E:
	S = aA
	T = az
z:
	aB = l + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+96+l))))
	if aC != 0 {
		as = aC
		l = aB
		e = S
		f = T
		goto y
	}
	s = S
	U = T
	aD = aB
	goto r
A:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if bm == 0 {
		goto F
	}
	L = 17002657
	N = K
G:
	au = g + int32(uint32(N)>>3)&28
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(au))) = int32(int64(bn) | int64(av<<(uint(N)%32)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aw != 0 {
		L = L + av
		N = aw
		goto G
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ax == 0 {
		R = n
		goto i
	}
	O = n
	P = ax
H:
	bo = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(P)>>3)&28)))
	if int32(uint32(bo)>>(uint(P)%32))&1 == 0 {
		R = O
		goto i
	}
	Q = O + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ay != 0 {
		O = Q
		P = ay
		goto H
	}
	R = Q
i:
	h = R - n
	goto h
F:
	r = 0
I:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(n+r))))
	if bp == K {
		r = r + 1
		goto I
	}
	h = r + 0
	goto h
B:
	az = l + at
	goto C
D:
	aA = h
	goto E
b:
	aO = o - i
	goto t
a:
	aF = j + -5
	aG = j + -4
J:
	aH = 4
	aI = aF + aH
	X = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = X
		goto J
	}
	aL = aI
	Y = X
K:
	aM = 1
	aN = aL + aM
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bw != 0 {
		aL = aN
		Y = Y + aM
		goto K
	}
	o = aN
	goto b
s:
	t = b + 97
	if t&3 == 0 {
		j = t
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bt == 0 {
		o = t
		goto b
	}
	u = b + 98
	if u&3 == 0 {
		j = u
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bu == 0 {
		o = u
		goto b
	}
	v = b + 99
	if v&3 == 0 {
		j = v
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bv == 0 {
		o = v
		goto b
	}
	W = b + 100
	if W&3 != 0 {
		o = W
		goto b
	}
	j = W
	goto a
}
