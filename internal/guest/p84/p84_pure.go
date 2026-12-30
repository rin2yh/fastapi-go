//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83"
	"math"
	"unsafe"
)

func Fn75(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, aS, c, aT, o, aU, p, aV, L, q, aW, u, h, N, O, P int32
	var Q, v, R, S, T, w, U, V, aX, k, W, X, d, aY, Y, aZ int32
	var x, e, l, Z, aa, y, n, z, ab, ac, i, ad, ae, af, ag, ah int32
	var f, ai, aj, ak, al, a0, a1, r, am, a2, a3, a4, an, j, ao, ap int32
	var a5, g, aq, ar, as, at, au, a6, a7, av, aw, ax, a8, ay, az, b int32
	var A, B, aA, a9, aB, ba, aC, bb, C, D, E, aD, bc, aE, bd, aF int32
	var be, F, G, H, aG, bf, aH, bg, aI, bh, I, bi, aJ, bj, bk, bl int32
	var s, bm, aK, aL, aM, t, J, bn, bo, aN, aO, aP, aQ, aR int32
	_, _ = a8, bo
	K = 0
	aS = m.G0
	c = aS - 32
	m.G0 = c
	if l1&3 == K {
		h = l1
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT != 0 {
		goto p
	}
	W = l1 - l1
q:
	X = 0
	d = Fn3050(m, l1, W, 1, X, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if d == 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if aY&64 == 0 {
		goto r
	}
	b = d
s:
	A = 16920033
	B = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aA&64 == B {
		C = B
		goto h
	}
	a9 = Fn12685(m, A)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a9 != aB {
		C = B
		goto h
	}
	if aA&32 == 0 {
		goto t
	}
	aC = b + 20
u:
	bb = Fn12675(m, aC, A, aB)
	a = m.M
	C = base.B2i32(bb == 0)
h:
	if C != 0 {
		J = A
		goto e
	}
	D = 16909273
	E = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aD&64 == E {
		F = E
		goto i
	}
	bc = Fn12685(m, D)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bc != aE {
		F = E
		goto i
	}
	if aD&32 == 0 {
		goto v
	}
	aF = b + 20
w:
	be = Fn12675(m, aF, D, aE)
	a = m.M
	F = base.B2i32(be == 0)
i:
	if F != 0 {
		J = D
		goto e
	}
	G = 16915469
	H = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aG&64 == H {
		I = H
		goto j
	}
	bf = Fn12685(m, G)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bf != aH {
		I = H
		goto j
	}
	if aG&32 == 0 {
		goto x
	}
	aI = b + 20
y:
	bh = Fn12675(m, aI, G, aH)
	a = m.M
	I = base.B2i32(bh == 0)
j:
	if I != 0 {
		J = G
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = c + 28
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bk = Fn3053(m, bi, bj, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	aK = Fn1567(m, bm, s)
	a = m.M
	if aK < 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aK < 0 {
		goto z
	}
	aR = t
A:
	m.G0 = c + 32
	return aR
c:
	W = k - l1
	goto q
b:
	N = h + -5
	O = h + -4
B:
	P = 4
	Q = N + P
	v = O + P
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = v
		goto B
	}
	T = Q
	w = v
C:
	U = 1
	V = T + U
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aX != 0 {
		T = V
		w = w + U
		goto C
	}
	k = V
	goto c
p:
	o = l1 + 1
	if o&3 == 0 {
		h = o
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aU == 0 {
		k = o
		goto c
	}
	p = l1 + 2
	if p&3 == 0 {
		h = p
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aV == 0 {
		k = p
		goto c
	}
	L = 3
	q = l1 + L
	if q&L == 0 {
		h = q
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aW == 0 {
		k = q
		goto c
	}
	u = l1 + 4
	if u&3 != 0 {
		k = u
		goto c
	}
	h = u
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aR = K
	goto A
r:
	Y = l0 + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aZ != 0 {
		goto k
	}
	x = 0
	e = Fn3052(m, 16962010)
	a = m.M
	if e == x {
		f = x
		goto d
	}
	l = Fn3052(m, 16907695)
	a = m.M
	if l != 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		f = x
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	y = 0
	if aa == y {
		ah = y
		goto l
	}
	f = y
d:
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	if f != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
k:
	ak = 16993187
	al = Fn12685(m, ak)
	a = m.M
	if -1 < al {
		goto E
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, a1, 16900328)
	a = m.M
	j = a0
F:
	if j != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
l:
	Fn2144(m, e)
	a = m.M
	f = ah
	goto d
D:
	n = Fn4396(m, e)
	a = m.M
	if n != 0 {
		goto H
	}
	i = 0
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto m
	}
	Fn2144(m, l)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		f = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		f = i
		goto d
	}
	ah = i
	goto l
H:
	z = Fn2167(m, n, l)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		i = z
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		i = z
		goto g
	}
	Fn2144(m, n)
	a = m.M
	i = z
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	g = Fn859(m, a5, c+20, 2, 0)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto o
	}
	Fn2144(m, j)
	a = m.M
o:
	if g == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if a6&16 != 0 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	aw = Fn12692(m, av, 46)
	a = m.M
	if aw != 0 {
		goto J
	}
	ax = av
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	a8 = Fn4103(m, a7, 16850131, c)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
E:
	r = 0
	am = Fn3050(m, ak, al, 1, r, r)
	a = m.M
	if am == r {
		an = r
		goto L
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = Fn3053(m, a3, am, a2)
	a = m.M
	an = a4
L:
	j = an
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	b = g
	goto s
J:
	ax = aw + 1
	goto K
z:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	bo = Fn4103(m, bn, 16794648, c+16)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
t:
	ba = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aC = ba
	goto u
v:
	bd = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aF = bd
	goto w
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aI = bg
	goto y
}
func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aW, d, J, aX, K, aY, L, aZ, N, a0, a1, O, P, a2, a3, p int32
	var a4, q, Q, a5, a6, b, r, a7, a8, z, R, S, j, a9, T, U int32
	var V, W, X, ba, Y, Z, v, aa, A, ab, f, ac, bb, ad, bc, ae int32
	var bd, be, bf, bg, B, bh, k, bi, af, bj, ag, bk, ah, bl, C, ai int32
	var aj, l, bm, ak, al, am, an, ao, bn, ap, aq, w, ar, D, as, g int32
	var at, bo, au, bp, av, bq, x, h, aw, E, br, ax, ay, s, F, az int32
	var aA, n, aB, G, bs, aC, aD, t, H, aE, aF, o, aG, bt, bu, aH int32
	var aI, I, bv, c, y, bw, bx, by, e, aJ, aK, u, aL, aM, bz, aN int32
	var aO, aP, aQ, i, aR, aS, aT, aU, aV int32
	aW = m.G0
	d = aW - 32
	m.G0 = d
	J = l0 + 60
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if aX == 0 {
		goto o
	}
	K = 0
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	L = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if L == K {
		N = K
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = aZ
p:
	if N != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	if l4 != -5 {
		O = l4
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+464)))
	O = a1
q:
	if l5 != -5 {
		p = l5
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(P+2708)))
	p = a2 - a3
r:
	a4 = m.G0
	q = a4 - 48
	m.G0 = q
	Q = q + 12
	Fn2994(m, Q)
	a = m.M
	a5 = Fn3065(m, Q, l6, l7)
	a = m.M
	if -1 < a5 {
		goto s
	}
	Fn2998(m, q+12)
	a = m.M
	b = 0
t:
	m.G0 = q + 48
	if b == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if a7 == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if a8 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if R != 0 {
		goto u
	}
	S = 2732
v:
	j = *(*int32)(unsafe.Add(a, uint32(z+S)))
	if j != 0 {
		goto w
	}
	a9 = Fn2208(m, 7)
	a = m.M
	ae = a9
x:
	B = ae
y:
	if B != 0 {
		h = B
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = bh
z:
	bi = *(*int32)(unsafe.Add(a, uint32(k+464)))
	if l2 < bi {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(k+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(af) <= uint32(bj) {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k+2708)))
	bk = Fn3050(m, ag, af-ag, 0, 16936858, 0)
	a = m.M
	x = bk
k:
	if x != 0 {
		h = x
		goto i
	}
	i = 0
b:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	if i == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto a
	}
	aV = i
A:
	Fn2144(m, aV)
	a = m.M
a:
	m.G0 = d + 32
	return 0
s:
	a6 = Fn3011(m, q+12)
	a = m.M
	b = a6
	goto t
i:
	aw = -1
	E = Fn3115(m, h)
	a = m.M
	if E == 0 {
		n = aw
		goto c
	}
	br = Fn12685(m, E)
	a = m.M
	ax = br + 1
	if l3 < ax {
		goto B
	}
	ay = ax
C:
	s = Fn3123(m, E, ay, 16936858)
	a = m.M
	if s == 0 {
		n = aw
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+8)))
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		n = F
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		n = F
		goto c
	}
	Fn2144(m, s)
	a = m.M
	n = F
c:
	if n < 0 {
		i = h
		goto b
	}
	if p < 1 {
		aG = p
		goto D
	}
	aB = -1
	G = Fn3115(m, h)
	a = m.M
	if G == 0 {
		o = aB
		goto d
	}
	bs = Fn12685(m, G)
	a = m.M
	aC = bs + 1
	if p < aC {
		goto E
	}
	aD = aC
F:
	t = Fn3123(m, G, aD, 16936858)
	a = m.M
	if t == 0 {
		o = aB
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(t+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		o = H
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		o = H
		goto d
	}
	Fn2144(m, t)
	a = m.M
	o = H
d:
	if o < 0 {
		i = h
		goto b
	}
	aG = o
D:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+2284)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aG
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(d+aH))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	aI = 17029445
	I = 0
	bv = m.G0
	c = bv - aH
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	y = Fn4648(m, aI, I)
	a = m.M
	if y < I {
		e = I
		goto e
	}
	if y != 0 {
		goto G
	}
	e = 20198636
e:
	m.G0 = c + 16
	if e == 0 {
		i = h
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 1
H:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
I:
	u = Fn2574(m, b, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	if u == 0 {
		i = h
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, bz, l1, u)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto a
	}
	aV = u
	goto A
h:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bd != 257 {
		k = r
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(r+2284)))
	bf = *(*int32)(unsafe.Add(a, uint32(r+2700)))
	bg = Fn4159(m, be, l2, bf)
	a = m.M
	B = bg
	goto y
w:
	T = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if T != 0 {
		goto J
	}
	U = -1
K:
	V = U + l2
	if R != 0 {
		goto L
	}
	W = 8
M:
	X = *(*int32)(unsafe.Add(a, uint32(z+W)))
	if uint32(j) <= uint32(X) {
		Y = X
		goto N
	}
	ba = Fn12685(m, j)
	a = m.M
	Y = j + ba
N:
	if V < 1 {
		f = j
		goto f
	}
	Z = V
	v = j
O:
	aa = Fn12677(m, v, 10)
	a = m.M
	if aa == 0 {
		f = v
		goto f
	}
	A = aa + 1
	if uint32(Y) < uint32(A) {
		f = v
		goto f
	}
	ab = Z + -1
	if ab != 0 {
		Z = ab
		v = A
		goto O
	}
	f = A
f:
	ac = Fn12677(m, f, 10)
	a = m.M
	if ac != 0 {
		ad = ac
		goto P
	}
	bb = Fn12685(m, f)
	a = m.M
	ad = f + bb
P:
	bc = Fn3123(m, f, ad-f, 16936858)
	a = m.M
	ae = bc
	goto x
u:
	S = 16
	goto v
J:
	U = 0 - T
	goto K
L:
	W = 20
	goto M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(k+36)))
	if ah == 0 {
		goto Q
	}
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah != bl {
		goto R
	}
Q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if ai != 0 {
		goto S
	}
	aj = 2732
T:
	l = *(*int32)(unsafe.Add(a, uint32(C+aj)))
	if l != 0 {
		goto U
	}
	bm = Fn2208(m, 7)
	a = m.M
	av = bm
V:
	x = av
	goto k
R:
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	x = bq
	goto k
U:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if ak != 0 {
		goto W
	}
	al = -1
X:
	am = al + l2
	if ai != 0 {
		goto Y
	}
	an = 8
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(C+an)))
	if uint32(l) <= uint32(ao) {
		ap = ao
		goto aa
	}
	bn = Fn12685(m, l)
	a = m.M
	ap = l + bn
aa:
	if am < 1 {
		g = l
		goto g
	}
	aq = am
	w = l
ab:
	ar = Fn12677(m, w, 10)
	a = m.M
	if ar == 0 {
		g = w
		goto g
	}
	D = ar + 1
	if uint32(ap) < uint32(D) {
		g = w
		goto g
	}
	as = aq + -1
	if as != 0 {
		aq = as
		w = D
		goto ab
	}
	g = D
g:
	at = Fn12677(m, g, 10)
	a = m.M
	if at != 0 {
		au = at
		goto ac
	}
	bo = Fn12685(m, g)
	a = m.M
	au = g + bo
ac:
	bp = Fn3123(m, g, au-g, 16936858)
	a = m.M
	av = bp
	goto V
S:
	aj = 16
	goto T
W:
	al = 0 - ak
	goto X
Y:
	an = 20
	goto Z
B:
	ay = l3
	goto C
E:
	aD = p
	goto F
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	if y == 1 {
		bx = Fn4649(m, c+8, c+4)
		a = m.M
		e = bx
		goto e
	}
	by = Fn4650(m, c+8, c+4, 0, y)
	a = m.M
	e = by
	goto e
}
func Fn214(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, i, n, G, H, aw, I, J, K, L, ax, u, ay, az, N int32
	var aA, aB, O, aC, o, v, P, c, w, x, j, b, Q, k, p, R int32
	var S, aD, T, U, V, W, aE, aF, X, aG, Y, aH, Z, aa, aI, aJ int32
	var aK, l, aL, aM, aN, aO, ab, aP, aQ, ac, aR, ad, aS, ae, y, af int32
	var aT, aU, aV, z, aW, aX, aY, ag, aZ, ah, f, ai, a0, a1, aj, A int32
	var ak, al, a2, am, a3, a4, a5, a6, B, a7, C, g, a8, d, an, e int32
	var ao, q, r, a9, s, ba, bb, bc, bd, ap, be, bf, aq, bg, D, ar int32
	var as, t, at, bh, bi, au, bj, bk, bl, bm, h, av, bn int32
	_, _, _, _, _, _ = aB, a6, a7, a8, bk, bm
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ay != 0 {
		h = u
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = Fn2362(m, 4)
	a = m.M
	if N != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = Fn1132(m, aA)
	a = m.M
	h = u
b:
	av = l0 + 88
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bn + -1
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ax, 16915269)
	a = m.M
	goto h
n:
	n = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(i+788)))
	H = 8192
	if uint32(G+H) < uint32(n) {
		L = 0
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aw != 0 {
		J = 1
		K = G
		goto q
	}
	Fn3722(m, i)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i+788)))
	J = base.B2i32(uint32(n) <= uint32(I+H))
	K = I
q:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(n))
p:
	m.G0 = n
	if L == 0 {
		goto h
	}
	goto g
o:
	O = l0 + 60
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if aC != 0 {
		h = u
		goto b
	}
	o = l0 + 88
	v = 0
	P = az
	c = N
	w = v
	x = v
	j = 1
	b = v
r:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q + 1
	if Q == 4000 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = Fn1132(m, bl)
	a = m.M
	h = d
	goto b
j:
	h = 0
	goto b
u:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = Fn1132(m, bj)
	a = m.M
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P
	am = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + -1
	if b == 0 {
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 == 0 {
		goto x
	}
w:
	Fn2365(m, c)
	a = m.M
	goto j
k:
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if aF != 0 {
		goto e
	}
	X = 0
	aG = Fn66(m, X, 19, l0)
	a = m.M
	if aG == X {
		goto e
	}
	Y = l0 + 92
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	if aa == 4000 {
		goto y
	}
	aI = Fn4805(m)
	a = m.M
	aJ = Fn3721(m, aI, 1)
	a = m.M
	if aJ == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != aL {
		goto l
	}
	aM = Fn64(m, l0)
	a = m.M
	if -1 < aM {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = aH
	ai = l0 + 88
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0 + -1
	if f == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + -1
	if b != j {
		A = c
		ak = j
		goto B
	}
	aj = Fn2364(m, c, j<<3)
	a = m.M
	if aj == 0 {
		goto u
	}
	A = aj
	ak = j << 1
B:
	*(*int32)(unsafe.Add(a, uint32(A+w))) = f
	al = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = a2
	c = A
	w = w + 4
	x = x + al
	j = ak
	b = b + al
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aE, 16915269)
	a = m.M
	goto k
s:
	p = m.G0
	R = *(*int32)(unsafe.Add(a, uint32(k+788)))
	S = 8192
	if uint32(R+S) < uint32(p) {
		W = 0
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if aD != 0 {
		U = 1
		V = R
		goto D
	}
	Fn3722(m, k)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k+788)))
	U = base.B2i32(uint32(p) <= uint32(T+S))
	V = T
D:
	W = U & base.B2i32(uint32(V+-16384) <= uint32(p))
C:
	m.G0 = p
	if W == 0 {
		goto k
	}
	goto i
e:
	goto v
l:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aO+l<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ac = Fn213(m, l0)
	a = m.M
	if ac == 0 {
		goto c
	}
	aR = Fn70(m, l0, 700)
	a = m.M
	if aR == 0 {
		goto c
	}
	ad = Fn213(m, l0)
	a = m.M
	if ad == 0 {
		goto c
	}
	aS = Fn70(m, l0, 704)
	a = m.M
	if aS == 0 {
		goto c
	}
	ae = Fn165(m, l0)
	a = m.M
	if ae == 0 {
		goto c
	}
	y = Fn76(m, l0)
	a = m.M
	if y == 0 {
		goto a
	}
	af = 20
	aT = *(*int32)(unsafe.Add(a, uint32(y+af)))
	aU = *(*int32)(unsafe.Add(a, uint32(y+24)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	z = Fn3490(m, ad, ac, ae, aQ, aP, aT, aU, aV)
	a = m.M
	if z == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aW == 0 {
		f = z
		goto d
	}
E:
	aX = Fn4117(m)
	a = m.M
	if aX == 0 {
		f = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto a
	}
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	ag = Fn213(m, l0)
	a = m.M
	if ag != 0 {
		f = ag
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto a
	}
	ah = Fn222(m, l0)
	a = m.M
	if ah != 0 {
		f = ah
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto a
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto F
	}
	a6 = Fn4137(m)
	a = m.M
	d = 0
f:
	if d == 0 {
		goto t
	}
	if b < 1 {
		goto m
	}
	if uint32(b) < 4 {
		ar = 0
		goto G
	}
	an = 0
	e = an
	ao = an
H:
	q = 4
	r = d + q
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	s = c + e
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(a9+e))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bb+e+q))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = 8
	be = *(*int32)(unsafe.Add(a, uint32(s+ap)))
	*(*int32)(unsafe.Add(a, uint32(bd+e+ap))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = 12
	bg = *(*int32)(unsafe.Add(a, uint32(s+aq)))
	*(*int32)(unsafe.Add(a, uint32(bf+e+aq))) = bg
	D = ao + q
	if b&2147483644 != D {
		e = e + 16
		ao = D
		goto H
	}
	if b&3 == 0 {
		goto m
	}
	ar = D
G:
	as = x & 3
	t = ar << 2
I:
	at = 4
	bh = *(*int32)(unsafe.Add(a, uint32(d+at)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+t)))
	*(*int32)(unsafe.Add(a, uint32(bh+t))) = bi
	au = as + -1
	if au != 0 {
		as = au
		t = t + at
		goto I
	}
m:
	Fn2365(m, c)
	a = m.M
	h = d
	goto b
F:
	if b != 0 {
		goto J
	}
	B = 0
K:
	if !(uint32(B) < 4294967284) {
		a7 = Fn4137(m)
		a = m.M
		d = 0
		goto f
	}
	C = B + 12
	g = Fn4698(m, a5, C)
	a = m.M
	if g != 0 {
		goto L
	}
	a8 = Fn4137(m)
	a = m.M
	d = 0
	goto f
J:
	B = b<<2 + -4
	goto K
L:
	if C == 0 {
		goto M
	}
	base.MemoryFill(m, g, int32(0), C)
M:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	d = g
	goto f
}
func Fn253(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, h, k, E, F, ap, G, H, I, J, aq, s, ar, as, K int32
	var at, au, t, av, u, l, v, L, c, b, w, i, N, j, n, O int32
	var P, aw, Q, R, S, T, ax, ay, U, az, aA, aB, x, aC, V, aD int32
	var W, X, Y, aE, Z, aF, aa, aG, ab, ac, aH, aI, aJ, y, aK, z int32
	var f, aL, d, ad, e, ae, o, p, aM, q, aN, aO, aP, aQ, af, aR int32
	var aS, ag, aT, A, ah, r, ai, aj, aU, aV, ak, aW, al, B, am, an int32
	var aX, aY, aZ, a0, a1, g, ao, a2 int32
	_, _, _, _, _, _ = au, aJ, aK, aL, aZ, a1
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != 0 {
		goto j
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		g = s
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = Fn2362(m, 4)
	a = m.M
	if K != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = Fn1132(m, at)
	a = m.M
	g = s
a:
	ao = l0 + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2 + -1
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aq, 16915269)
	a = m.M
	goto e
j:
	k = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(h+788)))
	F = 8192
	if uint32(E+F) < uint32(k) {
		J = 0
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if ap != 0 {
		H = 1
		I = E
		goto m
	}
	Fn3722(m, h)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = base.B2i32(uint32(k) <= uint32(G+F))
	I = G
m:
	J = H & base.B2i32(uint32(I+-16384) <= uint32(k))
l:
	m.G0 = k
	if J == 0 {
		goto e
	}
	goto d
k:
	t = l0 + 60
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if av != 0 {
		g = s
		goto a
	}
	u = 0
	l = l0 + 88
	v = u
	L = as
	c = K
	b = u
	w = u
	i = 1
n:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	if N == 4000 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = Fn1132(m, a0)
	a = m.M
	g = 0
	goto a
q:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = Fn1132(m, aY)
	a = m.M
	g = d
	goto a
g:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if ay != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U != az {
		x = U
		goto r
	}
	aA = Fn64(m, l0)
	a = m.M
	if aA < 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = aB
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aC+x<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if aD != 700 {
		W = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	W = V
t:
	X = W
u:
	if X == 0 {
		goto b
	}
	Y = Fn213(m, l0)
	a = m.M
	if Y == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if aE == 0 {
		goto h
	}
	Z = 0
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if aa == Z {
		ab = Z
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aG
v:
	if ab == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L
	ac = l0 + 88
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH + -1
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto w
	}
	aJ = Fn4137(m)
	a = m.M
	d = 0
c:
	if d == 0 {
		goto q
	}
	if b < 1 {
		goto i
	}
	if uint32(b) < 4 {
		ah = 0
		goto x
	}
	ad = 0
	e = ad
	ae = ad
y:
	o = 4
	p = d + o
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	q = c + e
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(aM+e))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(q+o)))
	*(*int32)(unsafe.Add(a, uint32(aO+e+o))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	af = 8
	aR = *(*int32)(unsafe.Add(a, uint32(q+af)))
	*(*int32)(unsafe.Add(a, uint32(aQ+e+af))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = 12
	aT = *(*int32)(unsafe.Add(a, uint32(q+ag)))
	*(*int32)(unsafe.Add(a, uint32(aS+e+ag))) = aT
	A = ae + o
	if b&2147483644 != A {
		e = e + 16
		ae = A
		goto y
	}
	if b&3 == 0 {
		goto i
	}
	ah = A
x:
	r = ah << 2
	ai = w & 3
z:
	aj = 4
	aU = *(*int32)(unsafe.Add(a, uint32(d+aj)))
	aV = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(aU+r))) = aV
	ak = ai + -1
	if ak != 0 {
		r = r + aj
		ai = ak
		goto z
	}
i:
	Fn2365(m, c)
	a = m.M
	g = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ax, 16915269)
	a = m.M
	goto g
o:
	n = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(j+788)))
	P = 8192
	if uint32(O+P) < uint32(n) {
		T = 0
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aw != 0 {
		R = 1
		S = O
		goto B
	}
	Fn3722(m, j)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j+788)))
	R = base.B2i32(uint32(n) <= uint32(Q+P))
	S = Q
B:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(n))
A:
	m.G0 = n
	if T == 0 {
		goto g
	}
	goto f
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aW + -1
	if b != i {
		B = c
		am = i
		goto C
	}
	al = Fn2364(m, c, i<<3)
	a = m.M
	if al == 0 {
		goto p
	}
	B = al
	am = i << 1
C:
	*(*int32)(unsafe.Add(a, uint32(B+v))) = Y
	an = 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = v + 4
	L = aX
	c = B
	b = b + an
	w = w + an
	i = am
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	X = 0
	goto u
w:
	if b != 0 {
		goto D
	}
	y = 0
E:
	if !(uint32(y) < 4294967284) {
		aK = Fn4137(m)
		a = m.M
		d = 0
		goto c
	}
	z = y + 12
	f = Fn4698(m, aI, z)
	a = m.M
	if f != 0 {
		goto F
	}
	aL = Fn4137(m)
	a = m.M
	d = 0
	goto c
D:
	y = b<<2 + -4
	goto E
F:
	if z == 0 {
		goto G
	}
	base.MemoryFill(m, f, int32(0), z)
G:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	d = f
	goto c
}
func Fn377(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, Z, i, q, aa, ab, b5, ac, ad, ae, af, b6, ag, b7, t, b8 int32
	var ah, ai, j, r, aj, ak, b9, al, am, an, ao, ca, cb, ap, s, cc int32
	var cd, ce, u, cf, aq, cg, ar, as, at, au, ch, ci, k, cj, v, ck int32
	var cl, cm, cn, av, co, cp, aw, w, cq, x, ax, cr, cs, ct, y, cu int32
	var cv, c, ay, cw, az, cx, cy, cz, z, cA, aA, cB, aB, h, aC, cC int32
	var cD, aD, aE, cE, aF, cF, A, aG, aH, aI, aJ, cG, aK, cH, aL, cI int32
	var aM, cJ, aN, cK, cL, cM, B, cN, aO, cO, aP, aQ, aR, aS, cP, cQ int32
	var l, cR, C, cS, cT, cU, cV, aT, cW, cX, aU, D, cY, E, aV, cZ int32
	var c0, c1, F, c2, c3, d, aW, c4, aX, aY, c5, c6, c7, G, c8, aZ int32
	var c9, a0, a1, a2, a3, da, db, n, dc, H, dd, de, df, dg, a4, dh int32
	var di, a5, I, dj, J, a6, dk, dl, dm, K, dn, do, b, a7, dp, a8 int32
	var dq, dr, a9, ba, ds, bb, dt, L, bc, bd, be, bf, du, bg, dv, bh int32
	var dw, bi, dx, bj, dy, dz, dA, N, dB, bk, dC, bl, bm, bn, bo, dD int32
	var dE, o, dF, O, dG, dH, dI, dJ, bp, dK, dL, bq, P, dM, Q, br int32
	var dN, dO, dP, R, dQ, dR, e, bs, dS, bt, bu, dT, dU, dV, S, dW int32
	var bv, dX, bw, bx, by, bz, dY, dZ, d0, bA, T, bB, d1, bC, d2, bD int32
	var f, bE, d3, bF, d4, d5, bG, bH, d6, bI, d7, U, bJ, bK, bL, bM int32
	var d8, bN, d9, bO, ea, bP, bQ, eb, bR, ec, ed, bS, ee, ef, eg, V int32
	var eh, bT, ei, bU, bV, bW, bX, ej, ek, el, bY, bZ, W, em, en, eo int32
	var ep, X, eq, er, es, g, b0, et, eu, b1, ev, b2, ew, b3, p, b4 int32
	var ex int32
	_, _, _ = cG, du, d8
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	if Z == 4000 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto B
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ag = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 != 0 {
		p = ag
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if b8 == 0 {
		goto r
	}
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	if ai == 4000 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto C
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, b6, 16915269)
	a = m.M
	goto q
B:
	q = m.G0
	aa = *(*int32)(unsafe.Add(a, uint32(i+788)))
	ab = 8192
	if uint32(aa+ab) < uint32(q) {
		af = 0
		goto D
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if b5 != 0 {
		ad = 1
		ae = aa
		goto E
	}
	Fn3722(m, i)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i+788)))
	ad = base.B2i32(uint32(q) <= uint32(ac+ab))
	ae = ac
E:
	af = ad & base.B2i32(uint32(ae+-16384) <= uint32(q))
D:
	m.G0 = q
	if af == 0 {
		goto q
	}
	goto p
f:
	b4 = l0 + 88
	ex = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ex + -1
	return p
k:
	p = 0
	goto f
r:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bS != ee {
		V = bS
		goto F
	}
	ef = Fn64(m, l0)
	a = m.M
	if ef < 0 {
		goto G
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = eg
F:
	eh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(eh+V<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ei != 35 {
		bU = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
	bU = bT
H:
	bV = bU
I:
	if bV == 0 {
		goto t
	}
	bW = l0 + 88
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX + 1
	if bX == 4000 {
		goto J
	}
	ej = Fn4805(m)
	a = m.M
	ek = Fn3721(m, ej, 1)
	a = m.M
	if ek == 0 {
		goto K
	}
J:
	Fn95(m, l0)
	a = m.M
K:
	el = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if el != 0 {
		goto g
	}
	bY = l0 + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	W = Fn372(m, l0)
	a = m.M
	if W == 0 {
		goto u
	}
	em = Fn70(m, l0, 12)
	a = m.M
	if em == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if en == 0 {
		g = W
		goto h
	}
	eo = Fn4117(m)
	a = m.M
	if eo == 0 {
		g = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	g = 0
h:
	b0 = l0 + 88
	et = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = et + -1
	if g == 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eu == 0 {
		p = g
		goto f
	}
	b1 = 0
	ev = *(*int32)(unsafe.Add(a, _consts[4]))
	b2 = *(*int32)(unsafe.Add(a, uint32(ev+88)))
	if b2 == b1 {
		b3 = b1
		goto L
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	b3 = ew
L:
	if b3 == 0 {
		p = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto k
v:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb != 0 {
		goto i
	}
	ap = l0 + 8
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if s != cc {
		u = s
		goto M
	}
	cd = Fn64(m, l0)
	a = m.M
	if cd < 0 {
		goto N
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = ce
M:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(cf+u<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cg != 35 {
		ar = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ar = aq
O:
	as = ar
P:
	if as == 0 {
		goto l
	}
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	if au == 4000 {
		goto Q
	}
	ch = Fn4805(m)
	a = m.M
	ci = Fn3721(m, ch, 1)
	a = m.M
	if ci == 0 {
		goto R
	}
Q:
	Fn95(m, l0)
	a = m.M
R:
	k = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		c = k
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != ck {
		goto w
	}
	cl = Fn64(m, l0)
	a = m.M
	if -1 < cl {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = k
a:
	ay = l0 + 88
	cw = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cw + -1
	if c == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if az != cx {
		z = az
		goto T
	}
	cy = Fn64(m, l0)
	a = m.M
	if cy < 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = cz
T:
	cA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(cA+z<<2)))
	cB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cB != 22 {
		aB = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aB = aA
V:
	h = aB
W:
	if h == 0 {
		goto l
	}
	aC = 0
	cC = *(*int32)(unsafe.Add(a, _consts[8]))
	cD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aD = 16
	aE = *(*int32)(unsafe.Add(a, uint32(h+aD)))
	cE = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aF = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cF = m.G0
	A = cF - aD
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aC
	aG = -5
	if aE == aG {
		goto X
	}
	aH = aE + 1
Y:
	aI = -5
	if aF == aI {
		goto Z
	}
	aJ = aF + 1
aa:
	cG = Fn89(m, l0, cC, cD, aH, cE, aJ, 16911427, aC)
	a = m.M
	m.G0 = A + 16
	aK = 0
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = *(*int32)(unsafe.Add(a, uint32(cH+88)))
	if aL == aK {
		aM = aK
		goto ab
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = cI
ab:
	if aM != 0 {
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	bR = l0 + 88
	ec = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ec + -1
	ed = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ed != 0 {
		p = ag
		goto f
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ca, 16915269)
	a = m.M
	goto v
C:
	r = m.G0
	aj = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ak = 8192
	if uint32(aj+ak) < uint32(r) {
		ao = 0
		goto ac
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if b9 != 0 {
		am = 1
		an = aj
		goto ad
	}
	Fn3722(m, j)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j+788)))
	am = base.B2i32(uint32(r) <= uint32(al+ak))
	an = al
ad:
	ao = am & base.B2i32(uint32(an+-16384) <= uint32(r))
ac:
	m.G0 = r
	if ao == 0 {
		goto v
	}
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	bQ = l0 + 88
	eb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eb + -1
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(ap))) = s
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ != 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aN != cK {
		B = aN
		goto ae
	}
	cL = Fn64(m, l0)
	a = m.M
	if cL < 0 {
		goto af
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cM
ae:
	cN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(cN+B<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cO != 35 {
		aP = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aP = aO
ag:
	aQ = aP
ah:
	if aQ == 0 {
		goto j
	}
	aR = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS + 1
	if aS == 4000 {
		goto ai
	}
	cP = Fn4805(m)
	a = m.M
	cQ = Fn3721(m, cP, 1)
	a = m.M
	if cQ == 0 {
		goto aj
	}
ai:
	Fn95(m, l0)
	a = m.M
aj:
	l = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cR != 0 {
		d = l
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != cS {
		goto x
	}
	cT = Fn64(m, l0)
	a = m.M
	if -1 < cT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = l
b:
	aW = l0 + 88
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4 + -1
	if d == 0 {
		goto j
	}
	aX = 12
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	if aY != c5 {
		G = aY
		goto al
	}
	c6 = Fn64(m, l0)
	a = m.M
	if c6 < 0 {
		goto am
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = c7
al:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c8+G<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if c9 != aX {
		a0 = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	a0 = aZ
an:
	a1 = a0
ao:
	if a1 == 0 {
		goto j
	}
	a2 = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 + 1
	if a3 == 4000 {
		goto ap
	}
	da = Fn4805(m)
	a = m.M
	db = Fn3721(m, da, 1)
	a = m.M
	if db == 0 {
		goto aq
	}
ap:
	Fn95(m, l0)
	a = m.M
aq:
	n = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dc != 0 {
		b = n
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != dd {
		goto y
	}
	de = Fn64(m, l0)
	a = m.M
	if -1 < de {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = n
c:
	a7 = l0 + 88
	dp = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dp + -1
	if b == 0 {
		goto j
	}
	a8 = 0
	dq = *(*int32)(unsafe.Add(a, _consts[8]))
	dr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a9 = 16
	ba = *(*int32)(unsafe.Add(a, uint32(b+a9)))
	ds = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dt = m.G0
	L = dt - a9
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a8
	bc = -5
	if ba == bc {
		goto as
	}
	bd = ba + 1
at:
	be = -5
	if bb == be {
		goto au
	}
	bf = bb + 1
av:
	du = Fn89(m, l0, dq, dr, bd, ds, bf, 16866550, a8)
	a = m.M
	m.G0 = L + 16
	bg = 0
	dv = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if bh == bg {
		bi = bg
		goto aw
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = dw
aw:
	if bi == 0 {
		goto e
	}
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	as = 0
	goto P
w:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(cn+v<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(av+16)))
	cp = *(*int32)(unsafe.Add(a, uint32(av+12)))
	aw = Fn74(m, l0)
	a = m.M
	if aw == 0 {
		goto ax
	}
	w = Fn76(m, l0)
	a = m.M
	if w == 0 {
		c = k
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	x = 0
	ax = 20
	cr = *(*int32)(unsafe.Add(a, uint32(w+ax)))
	cs = *(*int32)(unsafe.Add(a, uint32(w+24)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	y = Fn3517(m, cq, x, x, cp, co, cr, cs, ct)
	a = m.M
	if y == x {
		goto ay
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cu == 0 {
		c = y
		goto a
	}
ay:
	cv = Fn4117(m)
	a = m.M
	if cv == 0 {
		c = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
S:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm != 0 {
		c = k
		goto a
	}
	goto w
ax:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	c = k
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto W
X:
	aH = aG
	goto Y
Z:
	aJ = aI
	goto aa
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	dx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dx != 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bj != dy {
		N = bj
		goto az
	}
	dz = Fn64(m, l0)
	a = m.M
	if dz < 0 {
		goto aA
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = dA
az:
	dB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(dB+N<<2)))
	dC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dC != 35 {
		bl = 0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N + 1
	bl = bk
aB:
	bm = bl
aC:
	if bm == 0 {
		goto e
	}
	bn = l0 + 88
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo + 1
	if bo == 4000 {
		goto aD
	}
	dD = Fn4805(m)
	a = m.M
	dE = Fn3721(m, dD, 1)
	a = m.M
	if dE == 0 {
		goto aE
	}
aD:
	Fn95(m, l0)
	a = m.M
aE:
	o = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dF != 0 {
		e = o
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != dG {
		goto z
	}
	dH = Fn64(m, l0)
	a = m.M
	if -1 < dH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = o
d:
	bs = l0 + 88
	dS = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dS + -1
	if e == 0 {
		goto e
	}
	bt = 12
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0+bt)))
	if bu != dT {
		S = bu
		goto aG
	}
	dU = Fn64(m, l0)
	a = m.M
	if dU < 0 {
		goto aH
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = dV
aG:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(dW+S<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dX != bt {
		bw = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S + 1
	bw = bv
aI:
	bx = bw
aJ:
	if bx == 0 {
		goto e
	}
	by = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz + 1
	if bz == 4000 {
		goto aK
	}
	dY = Fn4805(m)
	a = m.M
	dZ = Fn3721(m, dY, 1)
	a = m.M
	if dZ == 0 {
		goto aL
	}
aK:
	Fn95(m, l0)
	a = m.M
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d0 != 0 {
		goto n
	}
	bA = l0 + 8
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = Fn70(m, l0, 16)
	a = m.M
	if bB != 0 {
		f = bB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = T
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d1 != 0 {
		goto n
	}
	bC = Fn70(m, l0, 35)
	a = m.M
	if bC != 0 {
		f = bC
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d2 != 0 {
		goto n
	}
	bD = Fn70(m, l0, 17)
	a = m.M
	if bD != 0 {
		f = bD
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
n:
	f = 0
o:
	bE = l0 + 88
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d3 + -1
	if f == 0 {
		goto e
	}
	bF = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[8]))
	d5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bG = 16
	bH = *(*int32)(unsafe.Add(a, uint32(f+bG)))
	d6 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bI = *(*int32)(unsafe.Add(a, uint32(f+24)))
	d7 = m.G0
	U = d7 - bG
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bF
	bJ = -5
	if bH == bJ {
		goto aM
	}
	bK = bH + 1
aN:
	bL = -5
	if bI == bL {
		goto aO
	}
	bM = bI + 1
aP:
	d8 = Fn89(m, l0, d4, d5, bK, d6, bM, 16866550, bF)
	a = m.M
	m.G0 = U + 16
	bN = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[4]))
	bO = *(*int32)(unsafe.Add(a, uint32(d9+88)))
	if bO == bN {
		bP = bN
		goto aQ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	bP = ea
aQ:
	if bP == 0 {
		goto e
	}
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = 0
	goto ah
x:
	cV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(cV+C<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	cX = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	aU = Fn74(m, l0)
	a = m.M
	if aU == 0 {
		goto aR
	}
	D = Fn76(m, l0)
	a = m.M
	if D == 0 {
		d = l
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	E = 0
	aV = 20
	cZ = *(*int32)(unsafe.Add(a, uint32(D+aV)))
	c0 = *(*int32)(unsafe.Add(a, uint32(D+24)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	F = Fn3517(m, cY, E, E, cX, cW, cZ, c0, c1)
	a = m.M
	if F == E {
		goto aS
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c2 == 0 {
		d = F
		goto b
	}
aS:
	c3 = Fn4117(m)
	a = m.M
	if c3 == 0 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto b
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU != 0 {
		d = l
		goto b
	}
	goto x
aR:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C
	d = l
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = 0
	goto ao
y:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(dg+H<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	di = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	a5 = Fn74(m, l0)
	a = m.M
	if a5 == 0 {
		goto aT
	}
	I = Fn76(m, l0)
	a = m.M
	if I == 0 {
		b = n
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	J = 0
	a6 = 20
	dk = *(*int32)(unsafe.Add(a, uint32(I+a6)))
	dl = *(*int32)(unsafe.Add(a, uint32(I+24)))
	dm = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	K = Fn3517(m, dj, J, J, di, dh, dk, dl, dm)
	a = m.M
	if K == J {
		goto aU
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dn == 0 {
		b = K
		goto c
	}
aU:
	do = Fn4117(m)
	a = m.M
	if do == 0 {
		b = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto c
ar:
	df = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if df != 0 {
		b = n
		goto c
	}
	goto y
aT:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H
	b = n
	goto c
as:
	bd = bc
	goto at
au:
	bf = be
	goto av
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bm = 0
	goto aC
z:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(dJ+O<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bp+16)))
	dL = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = Fn74(m, l0)
	a = m.M
	if bq == 0 {
		goto aV
	}
	P = Fn76(m, l0)
	a = m.M
	if P == 0 {
		e = o
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	Q = 0
	br = 20
	dN = *(*int32)(unsafe.Add(a, uint32(P+br)))
	dO = *(*int32)(unsafe.Add(a, uint32(P+24)))
	dP = *(*int32)(unsafe.Add(a, uint32(l0+br)))
	R = Fn3517(m, dM, Q, Q, dL, dK, dN, dO, dP)
	a = m.M
	if R == Q {
		goto aW
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dQ == 0 {
		e = R
		goto d
	}
aW:
	dR = Fn4117(m)
	a = m.M
	if dR == 0 {
		e = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto d
aF:
	dI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dI != 0 {
		e = o
		goto d
	}
	goto z
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O
	e = o
	goto d
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bx = 0
	goto aJ
aM:
	bK = bJ
	goto aN
aO:
	bM = bL
	goto aP
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bV = 0
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	ep = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ep != 0 {
		goto g
	}
	X = Fn372(m, l0)
	a = m.M
	if X == 0 {
		goto A
	}
	eq = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if eq == 0 {
		goto A
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if er == 0 {
		g = X
		goto h
	}
	es = Fn4117(m)
	a = m.M
	if es == 0 {
		g = X
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bZ
	goto g
}
func Fn398(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, e, i, D, E, bn, F, G, H, I, bo, J, bp, l, bq int32
	var K, L, f, j, N, O, br, P, Q, R, S, bs, bt, T, k, bu int32
	var bv, bw, n, bx, U, by, V, W, bz, X, bA, bB, bC, o, bD, Y int32
	var bE, Z, d, aa, bF, bG, ab, ac, bH, ad, bI, p, ae, af, ag, ah int32
	var bJ, ai, bK, aj, bL, ak, bM, al, bN, bO, bP, q, bQ, am, bR, an int32
	var ao, bS, ap, aq, bT, bU, bV, r, bW, ar, bX, as, at, g, au, bY int32
	var bZ, av, aw, b0, ax, b1, s, ay, az, aA, aB, b2, aC, b3, aD, b4 int32
	var aE, b5, aF, b6, b7, b8, t, b9, aG, ca, aH, aI, cb, aJ, aK, cc int32
	var cd, ce, u, cf, aL, cg, aM, aN, aO, aP, ch, ci, cj, aQ, v, aR int32
	var ck, aS, cl, aT, c, aU, cm, aV, cn, co, aW, aX, cp, aY, cq, w int32
	var aZ, a0, a1, a2, cr, a3, cs, a4, ct, a5, a6, cu, a7, cv, cw, a8 int32
	var cx, cy, cz, x, cA, a9, cB, ba, bb, bc, bd, cC, cD, be, cE, bf int32
	var y, bg, cF, cG, cH, z, cI, cJ, cK, bh, cL, cM, cN, A, cO, cP int32
	var b, bi, cQ, cR, bj, cS, bk, cT, bl, h, bm, cU int32
	_, _, _ = bJ, b2, cr
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	if C == 4000 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp != 0 {
		h = J
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bq == 0 {
		goto o
	}
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bo, 16915269)
	a = m.M
	goto n
t:
	i = m.G0
	D = *(*int32)(unsafe.Add(a, uint32(e+788)))
	E = 8192
	if uint32(D+E) < uint32(i) {
		I = 0
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if bn != 0 {
		G = 1
		H = D
		goto w
	}
	Fn3722(m, e)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e+788)))
	G = base.B2i32(uint32(i) <= uint32(F+E))
	H = F
w:
	I = G & base.B2i32(uint32(H+-16384) <= uint32(i))
v:
	m.G0 = i
	if I == 0 {
		goto n
	}
	goto m
c:
	bm = l0 + 88
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cU + -1
	return h
f:
	h = 0
	goto c
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a8 != cx {
		x = a8
		goto x
	}
	cy = Fn64(m, l0)
	a = m.M
	if cy < 0 {
		goto y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = cz
x:
	cA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cA+x<<2)))
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cB != 35 {
		ba = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	ba = a9
z:
	bb = ba
A:
	if bb == 0 {
		goto q
	}
	bc = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd + 1
	if bd == 4000 {
		goto B
	}
	cC = Fn4805(m)
	a = m.M
	cD = Fn3721(m, cC, 1)
	a = m.M
	if cD == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	be = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cE != 0 {
		b = be
		goto a
	}
	bf = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = Fn395(m, l0)
	a = m.M
	if bg == 0 {
		goto r
	}
	cF = Fn70(m, l0, 12)
	a = m.M
	if cF == 0 {
		goto r
	}
	cG = Fn70(m, l0, 57)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cH == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
g:
	b = 0
a:
	bi = l0 + 88
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cQ + -1
	if b == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cR == 0 {
		h = b
		goto c
	}
	bj = 0
	cS = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = *(*int32)(unsafe.Add(a, uint32(cS+88)))
	if bk == bj {
		bl = bj
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	bl = cT
E:
	if bl == 0 {
		h = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
s:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto d
	}
	T = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != bu {
		n = k
		goto F
	}
	bv = Fn64(m, l0)
	a = m.M
	if bv < 0 {
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = bw
F:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(bx+n<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if by != 35 {
		V = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	V = U
H:
	W = V
I:
	if W == 0 {
		goto h
	}
	bz = Fn395(m, l0)
	a = m.M
	if bz == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != bA {
		o = X
		goto J
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto K
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = bC
J:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(bD+o<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bE != 22 {
		Z = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	Z = Y
L:
	d = Z
M:
	if d == 0 {
		goto h
	}
	aa = 0
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	bG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ab = 16
	ac = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	bH = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bI = m.G0
	p = bI - ab
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	ae = -5
	if ac == ae {
		goto N
	}
	af = ac + 1
O:
	ag = -5
	if ad == ag {
		goto P
	}
	ah = ad + 1
Q:
	bJ = Fn89(m, l0, bF, bG, af, bH, ah, 16911427, aa)
	a = m.M
	m.G0 = p + 16
	ai = 0
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(bK+88)))
	if aj == ai {
		ak = ai
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = bL
R:
	if ak != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	a7 = l0 + 88
	cv = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cv + -1
	cw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cw != 0 {
		h = J
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bs, 16915269)
	a = m.M
	goto s
u:
	j = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(f+788)))
	O = 8192
	if uint32(N+O) < uint32(j) {
		S = 0
		goto S
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if br != 0 {
		Q = 1
		R = N
		goto T
	}
	Fn3722(m, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f+788)))
	Q = base.B2i32(uint32(j) <= uint32(P+O))
	R = P
T:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(j))
S:
	m.G0 = j
	if S == 0 {
		goto s
	}
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	a6 = l0 + 88
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cu + -1
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != bN {
		q = al
		goto U
	}
	bO = Fn64(m, l0)
	a = m.M
	if bO < 0 {
		goto V
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bP
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bQ+q<<2)))
	bR = *(*int32)(unsafe.Add(a, uint32(am)))
	if bR != 35 {
		an = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	an = am
W:
	ao = an
X:
	if ao == 0 {
		goto e
	}
	bS = Fn395(m, l0)
	a = m.M
	if bS == 0 {
		goto e
	}
	ap = 12
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	if aq != bT {
		r = aq
		goto Y
	}
	bU = Fn64(m, l0)
	a = m.M
	if bU < 0 {
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bV
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(bW+r<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bX != ap {
		as = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	as = ar
aa:
	at = as
ab:
	if at == 0 {
		goto e
	}
	g = Fn395(m, l0)
	a = m.M
	if g == 0 {
		goto e
	}
	au = 0
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	bZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(g+av)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ax = *(*int32)(unsafe.Add(a, uint32(g+24)))
	b1 = m.G0
	s = b1 - av
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = au
	ay = -5
	if aw == ay {
		goto ac
	}
	az = aw + 1
ad:
	aA = -5
	if ax == aA {
		goto ae
	}
	aB = ax + 1
af:
	b2 = Fn89(m, l0, bY, bZ, az, b0, aB, 16866550, au)
	a = m.M
	m.G0 = s + 16
	aC = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = *(*int32)(unsafe.Add(a, uint32(b3+88)))
	if aD == aC {
		aE = aC
		goto ag
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = b4
ag:
	if aE == 0 {
		goto b
	}
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = 0
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto M
N:
	af = ae
	goto O
P:
	ah = ag
	goto Q
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b5 != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aF != b6 {
		t = aF
		goto ah
	}
	b7 = Fn64(m, l0)
	a = m.M
	if b7 < 0 {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(b9+t<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ca != 35 {
		aH = 0
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	aH = aG
aj:
	aI = aH
ak:
	if aI == 0 {
		goto b
	}
	cb = Fn395(m, l0)
	a = m.M
	if cb == 0 {
		goto b
	}
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if aK != cc {
		u = aK
		goto al
	}
	cd = Fn64(m, l0)
	a = m.M
	if cd < 0 {
		goto am
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = ce
al:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(cf+u<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cg != aJ {
		aM = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	aM = aL
an:
	aN = aM
ao:
	if aN == 0 {
		goto b
	}
	aO = l0 + 88
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP + 1
	if aP == 4000 {
		goto ap
	}
	ch = Fn4805(m)
	a = m.M
	ci = Fn3721(m, ch, 1)
	a = m.M
	if ci == 0 {
		goto aq
	}
ap:
	Fn95(m, l0)
	a = m.M
aq:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		goto j
	}
	aQ = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = Fn70(m, l0, 16)
	a = m.M
	if aR != 0 {
		c = aR
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v
	ck = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ck != 0 {
		goto j
	}
	aS = Fn70(m, l0, 35)
	a = m.M
	if aS != 0 {
		c = aS
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	cl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cl != 0 {
		goto j
	}
	aT = Fn70(m, l0, 17)
	a = m.M
	if aT != 0 {
		c = aT
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
j:
	c = 0
k:
	aU = l0 + 88
	cm = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cm + -1
	if c == 0 {
		goto b
	}
	aV = 0
	cn = *(*int32)(unsafe.Add(a, _consts[8]))
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aW = 16
	aX = *(*int32)(unsafe.Add(a, uint32(c+aW)))
	cp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+24)))
	cq = m.G0
	w = cq - aW
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aV
	aZ = -5
	if aX == aZ {
		goto ar
	}
	a0 = aX + 1
as:
	a1 = -5
	if aY == a1 {
		goto at
	}
	a2 = aY + 1
au:
	cr = Fn89(m, l0, cn, co, a0, cp, a2, 16866550, aV)
	a = m.M
	m.G0 = w + 16
	a3 = 0
	cs = *(*int32)(unsafe.Add(a, _consts[4]))
	a4 = *(*int32)(unsafe.Add(a, uint32(cs+88)))
	if a4 == a3 {
		a5 = a3
		goto av
	}
	ct = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = ct
av:
	if a5 == 0 {
		goto b
	}
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = 0
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = 0
	goto ab
ac:
	az = ay
	goto ad
ae:
	aB = aA
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = 0
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto ao
ar:
	a0 = aZ
	goto as
at:
	a2 = a1
	goto au
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = 0
	goto A
r:
	*(*int32)(unsafe.Add(a, uint32(bf))) = y
	cK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cK != 0 {
		b = be
		goto a
	}
	bh = Fn395(m, l0)
	a = m.M
	if bh == 0 {
		goto l
	}
	cL = Fn70(m, l0, 57)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cM != 0 {
		goto l
	}
	cN = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if cN == 0 {
		goto l
	}
	A = Fn118(m, l0, bh, cL)
	a = m.M
	if A == 0 {
		goto aw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cO == 0 {
		b = A
		goto a
	}
aw:
	cP = Fn4117(m)
	a = m.M
	if cP == 0 {
		b = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
D:
	z = Fn118(m, l0, bg, cG)
	a = m.M
	if z == 0 {
		goto ax
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI == 0 {
		b = z
		goto a
	}
ax:
	cJ = Fn4117(m)
	a = m.M
	if cJ == 0 {
		b = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto g
}
func Fn455(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, bD, au, bE, R, S, av, aw, ax, ay, ae, az, bF, bG, bH, b int32
	var aA, aB, k, bI, y, aC, aD, z, bJ, A, aE, aF, B, bK, C, aG int32
	var aH, aI, D, bL, aJ, l, c, d, bM, T, af, bN, aK, aL, aM, ag int32
	var ah, U, s, t, V, aN, bO, aO, aP, ai, W, aQ, aR, aS, aT, bP int32
	var bQ, bR, bS, e, aU, aV, n, bT, E, aW, aX, F, bU, G, aY, aZ int32
	var H, bV, I, a0, a1, a2, J, bW, a3, o, f, g, bX, X, aj, bY int32
	var a4, a5, a6, ak, al, Y, u, v, Z, a7, bZ, a8, a9, ba, b0, bb int32
	var am, bc, b1, bd, be, bf, aa, r, bg, an, bh, bi, bj, b2, b3, b4 int32
	var b5, b6, b7, h, bk, bl, p, b8, K, bm, bn, L, b9, N, bo, bp int32
	var O, ca, P, bq, br, bs, Q, cb, bt, q, i, j, cc, ab, ao, cd int32
	var bu, bv, bw, ap, aq, ac, w, x, ad, bx, ce, by, bz, bA, cf, bB int32
	var ar, bC, cg, as, ch, ci, cj int32
	at = l0 + 8
	bD = *(*int32)(unsafe.Add(a, uint32(at)))
	au = l0 + 4
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	R = bD
	S = bE
u:
	if S == R {
		goto v
	}
	av = l0 + 476
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 2147483646 < uint32(aw) {
		goto d
	}
	ax = l0 + 4
	ay = 1
	ae = S + ay
	*(*int32)(unsafe.Add(a, uint32(ax))) = ae
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if az == 13 {
		goto w
	}
	bd = az
	be = R
	bf = ae
x:
	if bd&255 != 10 {
		goto d
	}
	aa = be
	r = bf
y:
	if r == aa {
		goto z
	}
	bg = l0 + 476
	an = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 2147483646 < uint32(an) {
		as = aa
		goto h
	}
	bh = l0 + 4
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = r + bi
	*(*int32)(unsafe.Add(a, uint32(bg))) = an + bi
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(bh))) = r
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b2) <= uint32(r) {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	b4 = Fn12625(m, b3)
	a = m.M
	Fn4723(m, b4, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 25
	return -1
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b1
	goto d
m:
	ba = 0
	b0 = m.G0
	bb = 16
	am = b0 - bb
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ba
	bc = -1
	Fn485(m, l0, 16841349, bc, bc, ba)
	a = m.M
	m.G0 = am + bb
	goto i
w:
	ai = R
	W = ae
B:
	if W == ai {
		goto C
	}
	aQ = l0 + 476
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 2147483646 < uint32(aR) {
		goto d
	}
	aS = 1
	aT = W + aS
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aT
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + aS
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bd = bP
	be = ai
	bf = aT
	goto x
v:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bF != 10 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if bH == 0 {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = b
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(at)))
	k = aB - b
	if b&3 == aA {
		goto n
	}
	if k == 0 {
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bI != 0 {
		goto D
	}
	s = b
	t = k
e:
	V = s
	aN = t
E:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bO != 0 {
		goto F
	}
	aP = V
G:
	if aP == 0 {
		R = aB
		S = b
		goto u
	}
	goto m
j:
	aP = 0
	goto G
a:
	if l == 0 {
		goto j
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bM == 0 {
		ah = c
		U = d
		goto o
	}
	if uint32(d) < 4 {
		ah = c
		U = d
		goto o
	}
	T = c
	af = d
H:
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	aK = bN ^ 0
	aL = -2139062144
	if (16843008-aK|aK)&aL != aL {
		s = T
		t = af
		goto e
	}
	aM = T + 4
	ag = af + -4
	if 3 < uint32(ag) {
		T = aM
		af = ag
		goto H
	}
	ah = aM
	U = ag
o:
	if U == 0 {
		goto j
	}
	s = ah
	t = U
	goto e
n:
	l = base.B2i32(k != aA)
	c = b
	d = k
	goto a
D:
	y = k + -1
	aC = 0
	aD = base.B2i32(y != aC)
	z = b + 1
	if z&3 == aC {
		l = aD
		c = z
		d = y
		goto a
	}
	if y == 0 {
		l = aD
		c = z
		d = y
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bJ == 0 {
		s = z
		t = y
		goto e
	}
	A = k + -2
	aE = 0
	aF = base.B2i32(A != aE)
	B = b + 2
	if B&3 == aE {
		l = aF
		c = B
		d = A
		goto a
	}
	if A == 0 {
		l = aF
		c = B
		d = A
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bK == 0 {
		s = B
		t = A
		goto e
	}
	C = k + -3
	aG = 0
	aH = base.B2i32(C != aG)
	aI = 3
	D = b + aI
	if D&aI == aG {
		l = aH
		c = D
		d = C
		goto a
	}
	if C == 0 {
		l = aH
		c = D
		d = C
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bL == 0 {
		s = D
		t = C
		goto e
	}
	aJ = k + -4
	l = base.B2i32(aJ != 0)
	c = b + 4
	d = aJ
	goto a
F:
	aO = aN + -1
	if aO != 0 {
		V = V + 1
		aN = aO
		goto E
	}
	goto j
C:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bQ != 10 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	bS = m.T0[bR].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if bS == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = e
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aV - e
	if e&3 == aU {
		goto p
	}
	if n == 0 {
		goto p
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bT != 0 {
		goto I
	}
	u = e
	v = n
f:
	Z = u
	a7 = v
J:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bZ != 0 {
		goto K
	}
	a9 = Z
L:
	if a9 == 0 {
		ai = aV
		W = e
		goto B
	}
	goto m
k:
	a9 = 0
	goto L
b:
	if o == 0 {
		goto k
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bX == 0 {
		al = f
		Y = g
		goto q
	}
	if uint32(g) < 4 {
		al = f
		Y = g
		goto q
	}
	X = f
	aj = g
M:
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = bY ^ 0
	a5 = -2139062144
	if (16843008-a4|a4)&a5 != a5 {
		u = X
		v = aj
		goto f
	}
	a6 = X + 4
	ak = aj + -4
	if 3 < uint32(ak) {
		X = a6
		aj = ak
		goto M
	}
	al = a6
	Y = ak
q:
	if Y == 0 {
		goto k
	}
	u = al
	v = Y
	goto f
p:
	o = base.B2i32(n != aU)
	f = e
	g = n
	goto b
I:
	E = n + -1
	aW = 0
	aX = base.B2i32(E != aW)
	F = e + 1
	if F&3 == aW {
		o = aX
		f = F
		g = E
		goto b
	}
	if E == 0 {
		o = aX
		f = F
		g = E
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bU == 0 {
		u = F
		v = E
		goto f
	}
	G = n + -2
	aY = 0
	aZ = base.B2i32(G != aY)
	H = e + 2
	if H&3 == aY {
		o = aZ
		f = H
		g = G
		goto b
	}
	if G == 0 {
		o = aZ
		f = H
		g = G
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bV == 0 {
		u = H
		v = G
		goto f
	}
	I = n + -3
	a0 = 0
	a1 = base.B2i32(I != a0)
	a2 = 3
	J = e + a2
	if J&a2 == a0 {
		o = a1
		f = J
		g = I
		goto b
	}
	if I == 0 {
		o = a1
		f = J
		g = I
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bW == 0 {
		u = J
		v = I
		goto f
	}
	a3 = n + -4
	o = base.B2i32(a3 != 0)
	f = e + 4
	g = a3
	goto b
K:
	a8 = a7 + -1
	if a8 != 0 {
		Z = Z + 1
		a7 = a8
		goto J
	}
	goto k
A:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ch != bj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = an
	return bj
h:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = as
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
	return -1
r:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = cg
	goto h
O:
	bA = 0
	cf = m.G0
	bB = 16
	ar = cf - bB
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bA
	bC = -1
	Fn485(m, l0, 16841349, bC, bC, bA)
	a = m.M
	m.G0 = ar + bB
	goto r
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if b5 != 10 {
		as = aa
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if b7 == 0 {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = h
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = bl - h
	if h&3 == bk {
		goto s
	}
	if p == 0 {
		goto s
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b8 != 0 {
		goto P
	}
	w = h
	x = p
g:
	ad = w
	bx = x
Q:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ce != 0 {
		goto R
	}
	bz = ad
S:
	if bz == 0 {
		aa = bl
		r = h
		goto y
	}
	goto O
l:
	bz = 0
	goto S
c:
	if q == 0 {
		goto l
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cc == 0 {
		aq = i
		ac = j
		goto t
	}
	if uint32(j) < 4 {
		aq = i
		ac = j
		goto t
	}
	ab = i
	ao = j
T:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	bu = cd ^ 0
	bv = -2139062144
	if (16843008-bu|bu)&bv != bv {
		w = ab
		x = ao
		goto g
	}
	bw = ab + 4
	ap = ao + -4
	if 3 < uint32(ap) {
		ab = bw
		ao = ap
		goto T
	}
	aq = bw
	ac = ap
t:
	if ac == 0 {
		goto l
	}
	w = aq
	x = ac
	goto g
s:
	q = base.B2i32(p != bk)
	i = h
	j = p
	goto c
P:
	K = p + -1
	bm = 0
	bn = base.B2i32(K != bm)
	L = h + 1
	if L&3 == bm {
		q = bn
		i = L
		j = K
		goto c
	}
	if K == 0 {
		q = bn
		i = L
		j = K
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b9 == 0 {
		w = L
		x = K
		goto g
	}
	N = p + -2
	bo = 0
	bp = base.B2i32(N != bo)
	O = h + 2
	if O&3 == bo {
		q = bp
		i = O
		j = N
		goto c
	}
	if N == 0 {
		q = bp
		i = O
		j = N
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ca == 0 {
		w = O
		x = N
		goto g
	}
	P = p + -3
	bq = 0
	br = base.B2i32(P != bq)
	bs = 3
	Q = h + bs
	if Q&bs == bq {
		q = br
		i = Q
		j = P
		goto c
	}
	if P == 0 {
		q = br
		i = Q
		j = P
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cb == 0 {
		w = Q
		x = P
		goto g
	}
	bt = p + -4
	q = base.B2i32(bt != 0)
	i = h + 4
	j = bt
	goto c
R:
	by = bx + -1
	if by != 0 {
		ad = ad + 1
		bx = by
		goto Q
	}
	goto l
N:
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	cj = Fn12625(m, ci)
	a = m.M
	Fn4723(m, cj, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, an, f, ao, C, j, ap, D, aq, k, l, n, E, F, ar, G int32
	var H, as, c, I, J, K, L, N, d, O, P, at, g, Q, au, av int32
	var aw, o, p, R, S, q, T, U, ax, V, W, X, ay, az, r, s int32
	var t, Y, Z, aA, aa, ab, h, aB, u, e, ac, ad, ae, v, w, x int32
	var af, ag, aC, ah, ai, y, z, aj, A, B, ak, aD, al, am, b int32
	i = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if an != 0 {
		b = i
		goto a
	}
	switch l1 + -65 {
	case 0:
		goto d
	default:
		b = i
	case 2:
		goto e
	case 5:
		goto f
	}
a:
	return b
d:
	h = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aB == 0 {
		b = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if u == 0 {
		b = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e+-1 < 0 {
		b = h
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = e<<2 + -4
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = ae
	w = ac + ad
	x = u + ad
	af = e
g:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag < 2 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC != v {
		goto i
	}
h:
	ah = -4
	ai = af + -1
	if 0 < ai {
		v = ag * v
		w = w + ah
		x = x + ah
		af = ai
		goto g
	}
	b = h
	goto a
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if as != 0 {
		goto j
	}
	return 1
e:
	f = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao == 0 {
		b = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if C == 0 {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j+-1 < 0 {
		b = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	D = j<<2 + -4
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = aq
	l = ap + D
	n = C + D
	E = j
k:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F < 2 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if ar != k {
		return 0
	}
l:
	G = -4
	H = E + -1
	if 0 < H {
		k = F * k
		l = l + G
		n = n + G
		E = H
		goto k
	}
	b = f
	goto a
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if I != 0 {
		goto m
	}
	if c < 2 {
		b = 1
		goto a
	}
	J = c & 3
	K = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	L = 0
	if uint32(c) < 4 {
		R = L
		S = L
		goto n
	}
	N = 0
	d = K
	O = N
	P = N
o:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	Q = 4
	au = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	av = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = O + base.B2i32(g < at) + base.B2i32(g < au) + base.B2i32(g < av) + base.B2i32(g < aw)
	p = P + Q
	if c&2147483644 != p {
		d = d + 16
		O = o
		P = p
		goto o
	}
	if J == 0 {
		X = o
		goto p
	}
	R = o
	S = p
n:
	q = K + S<<2
	T = J
	U = R
q:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	V = U + base.B2i32(1 < ax)
	W = T + -1
	if W != 0 {
		q = q + 4
		T = W
		U = V
		goto q
	}
	X = V
p:
	return base.B2i32(X < 2)
m:
	if !(1 <= c) {
		return 1
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = az
	s = ay
	t = I
	Y = c
r:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z < 2 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if aA != r {
		b = i
		goto a
	}
s:
	aa = 4
	ab = Y + -1
	if ab != 0 {
		r = Z * r
		s = s + aa
		t = t + aa
		Y = ab
		goto r
	}
	return 1
i:
	y = 1
	if e < y {
		b = y
		goto a
	}
	z = u
	aj = e
	A = ac
	B = ae
t:
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	if ak < 2 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == B {
		goto b
	}
	return 0
c:
	b = y
	goto a
b:
	al = 4
	am = aj + -1
	if am != 0 {
		z = z + al
		aj = am
		A = A + al
		B = ak * B
		goto t
	}
	goto c
	goto c
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aR, e, aS, R, aT, S, T, U, aU, aV, aW, aX, aY, V, l, W int32
	var aZ, X, Y, Z, a0, a1, a2, a3, aa, s, ab, ac, n, ad, a4, ae int32
	var a5, af, a6, ag, ah, J, a7, a8, a9, j, K, t, ai, aj, ak, o int32
	var u, al, am, an, i, b, c, h, C, ao, ba, ap, aq, L, D, bb int32
	var ar, E, as, v, bc, at, au, av, aw, ax, ay, az, aA, bd, w, aB int32
	var aC, x, be, y, aD, aE, z, bf, A, aF, aG, aH, B, bg, aI, k int32
	var f, g, bh, F, N, bi, aJ, aK, aL, O, P, G, p, q, H, aM int32
	var bj, aN, Q, I, aO, aP, aQ, d, r int32
	_ = aX
	aR = m.G0
	e = aR - 64
	m.G0 = e
	aS = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aS+80)))
	if R != 0 {
		goto p
	}
	S = 0
q:
	if S != 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+48)))
	if U == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(U+132)))
	if aU != 0 {
		goto t
	}
s:
	aV = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = Fn4103(m, aW, 17043704, e)
	a = m.M
	r = -2
c:
	m.G0 = e + 64
	return r
f:
	if l1 < l4 {
		o = l1
		goto k
	}
	if l4 <= -1 {
		goto u
	}
	o = l4
k:
	u = -1
	al = l3 + l1
	am = 0
	if am < al {
		goto v
	}
	an = am
w:
	if l3 < 0 {
		goto x
	}
	i = l3
y:
	b = o - i
	if b < j {
		d = u
		goto a
	}
	if j != 1 {
		goto z
	}
	c = l0 + i
	h = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if l5 < 1 {
		goto A
	}
	if 15 < b {
		goto B
	}
	if uint32(l0+o) <= uint32(c) {
		d = u
		goto a
	}
	C = c
	ao = b
C:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ba == h&255 {
		I = C
		goto e
	}
	ap = -1
	aq = ao + ap
	if aq != 0 {
		C = C + 1
		ao = aq
		goto C
	}
	d = ap
a:
	if K != 0 {
		r = d
		goto c
	}
	Fn515(m, e+16)
	a = m.M
	r = d
	goto c
r:
	if l2 != 0 {
		goto D
	}
	ah = 1
	j = ah
	K = ah
	t = e + 63
	goto f
p:
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	S = base.B2i32(aT != 0)
	goto q
t:
	aY = m.G0
	V = aY - 16
	m.G0 = V
	l = Fn507(m, l2)
	a = m.M
	if l != 0 {
		goto E
	}
	n = -1
g:
	m.G0 = V + 16
	if n != -1 {
		goto F
	}
	ad = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ae == ad {
		af = ad
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a5
G:
	if af == 0 {
		goto l
	}
	r = -2
	goto c
H:
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(n)
	ag = 1
	j = ag
	K = ag
	t = e + 63
	goto f
l:
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a6, 17038282)
	a = m.M
	r = -2
	goto c
F:
	if uint32(n) < 256 {
		goto H
	}
	goto l
E:
	W = Fn1656(m, l)
	a = m.M
	if W != -1 {
		s = W
		goto m
	}
	aZ = 0
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if Y == aZ {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if Z == 0 {
		goto h
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = Fn4118(m, Z, a1)
	a = m.M
	if a2 == a0 {
		goto h
	}
	Fn4109(m, X)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a3&3 == 2 {
		goto I
	}
	aa = 2147483647
J:
	s = aa
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		n = s
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		n = s
		goto g
	}
	Fn2144(m, l)
	a = m.M
	n = s
	goto g
h:
	s = -1
	goto m
I:
	aa = -2147483648
	goto J
D:
	J = 0
	a7 = Fn516(m, l2, e+16, J)
	a = m.M
	if a7 != J {
		r = -2
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = a8
	K = J
	t = a9
	goto f
u:
	ai = l4 + l1
	aj = 0
	if aj < ai {
		goto K
	}
	ak = aj
L:
	o = ak
	goto k
K:
	ak = ai
	goto L
v:
	an = al
	goto w
x:
	i = an
	goto y
e:
	aO = 0
	aP = I - c
	if aP < aO {
		goto M
	}
	aQ = i
N:
	d = aQ + aP
	goto a
B:
	aA = 0
	if c&3 == aA {
		goto n
	}
	if b == 0 {
		goto n
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bd != h&255 {
		goto O
	}
	p = c
	q = b
d:
	H = p
	aM = q
P:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bj != h&255 {
		goto Q
	}
	Q = H
R:
	if Q == 0 {
		d = u
		goto a
	}
	I = Q
	goto e
z:
	if l5 < 1 {
		goto S
	}
	if j != 0 {
		goto T
	}
	d = i
	goto a
A:
	if b < 16 {
		goto U
	}
	L = 0
	if b == L {
		E = L
		goto i
	}
	D = b
V:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+-1+D))))
	if bb == h&255 {
		goto W
	}
	ar = D + -1
	if ar == 0 {
		E = L
		goto i
	}
	D = ar
	goto V
U:
	as = l0 + o
	if uint32(as) <= uint32(c) {
		d = u
		goto a
	}
	v = as + -1
X:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bc == h&255 {
		I = v
		goto e
	}
	at = -1
	if uint32(v) <= uint32(c) {
		d = at
		goto a
	}
	v = v + at
	goto X
Y:
	if E != 0 {
		I = E
		goto e
	}
	d = u
	goto a
i:
	goto Y
W:
	E = c + D + -1
	goto i
S:
	if j == 0 {
		d = o
		goto a
	}
	ax = 0
	ay = Fn624(m, l0+i, b, t, j, -1, 2)
	a = m.M
	if ay < ax {
		goto Z
	}
	az = i
aa:
	d = az + ay
	goto a
T:
	au = 0
	av = Fn624(m, l0+i, b, t, j, -1, 1)
	a = m.M
	if av < au {
		goto ab
	}
	aw = i
ac:
	d = aw + av
	goto a
ab:
	aw = au
	goto ac
Z:
	az = ax
	goto aa
j:
	Q = 0
	goto R
b:
	if k == 0 {
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bh == h&255 {
		P = f
		G = g
		goto o
	}
	if uint32(g) < 4 {
		P = f
		G = g
		goto o
	}
	F = f
	N = g
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	aJ = bi ^ h&255*16843009
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		p = F
		q = N
		goto d
	}
	aL = F + 4
	O = N + -4
	if 3 < uint32(O) {
		F = aL
		N = O
		goto ad
	}
	P = aL
	G = O
o:
	if G == 0 {
		goto j
	}
	p = P
	q = G
	goto d
n:
	k = base.B2i32(b != aA)
	f = c
	g = b
	goto b
O:
	w = b + -1
	aB = 0
	aC = base.B2i32(w != aB)
	x = c + 1
	if x&3 == aB {
		k = aC
		f = x
		g = w
		goto b
	}
	if w == 0 {
		k = aC
		f = x
		g = w
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if be == h&255 {
		p = x
		q = w
		goto d
	}
	y = b + -2
	aD = 0
	aE = base.B2i32(y != aD)
	z = c + 2
	if z&3 == aD {
		k = aE
		f = z
		g = y
		goto b
	}
	if y == 0 {
		k = aE
		f = z
		g = y
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bf == h&255 {
		p = z
		q = y
		goto d
	}
	A = b + -3
	aF = 0
	aG = base.B2i32(A != aF)
	aH = 3
	B = c + aH
	if B&aH == aF {
		k = aG
		f = B
		g = A
		goto b
	}
	if A == 0 {
		k = aG
		f = B
		g = A
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bg == h&255 {
		p = B
		q = A
		goto d
	}
	aI = b + -4
	k = base.B2i32(aI != 0)
	f = c + 4
	g = aI
	goto b
Q:
	aN = aM + -1
	if aN != 0 {
		H = H + 1
		aM = aN
		goto P
	}
	goto j
M:
	aQ = aO
	goto N
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, i, am, an, e, ao, ap, aq, j, ar, D, E, F, G, as, r int32
	var s, H, at, k, I, J, au, K, l, L, N, O, av, P, aw, Q int32
	var n, R, o, p, ax, S, ay, az, aA, T, t, u, U, V, W, v int32
	var X, aB, Y, w, x, y, z, Z, aC, aD, aE, aF, aG, aH, f, aI int32
	var aJ, aK, aa, aL, aM, A, d, aN, aO, ab, c, q, aP, aQ, aR, aS int32
	var g, ac, aT, ad, ae, af, h, ag, ah, ai, B, aj, aU, C, aV, ak int32
	var aW, b int32
	_, _, _ = aA, aE, aL
	al = m.G0
	i = al - 32
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto f
	}
	am = Fn4245(m, 16865381, l2, 1, 2)
	a = m.M
	if am != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = i + 32
	return b
f:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn507(m, an)
	a = m.M
	if e == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
	a = m.M
g:
	K = -1
n:
	l = K
h:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if l != -1 {
		n = l
		goto j
	}
l:
	O = 0
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if P == O {
		Q = O
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aw
o:
	if Q == 0 {
		goto p
	}
	b = 0
	goto a
j:
	if l2 < 2 {
		A = 32
		goto b
	}
	R = 4
	o = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	p = *(*int32)(unsafe.Add(a, uint32(o+R)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if ax&8 == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if S == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn4103(m, az, 16940231, i+16)
	a = m.M
	b = ay
	goto a
m:
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, aq, 16951298)
		a = m.M
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(j)) {
		ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
		l = ar * (1 - j&3)
		goto h
	}
	D = 3
	E = int32(uint32(j) >> (uint(D) % 32))
	F = j & D
	G = E<<2 + e
	as = *(*int32)(unsafe.Add(a, uint32(G+8)))
	r = as
	s = G + 4
	H = E + -1
s:
	if 3 < uint32(r) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	k = at | r<<30
	I = H + -1
	if 0 < I {
		r = k
		s = s + -4
		H = I
		goto s
	}
	if k < 0 {
		goto t
	}
	l = k * (1 - F)
	goto h
c:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, au, 16803312)
	a = m.M
	goto g
t:
	if uint32(F) < 2 {
		goto c
	}
	J = -2147483648
	if k == J {
		K = J
		goto n
	}
	goto c
p:
	n = -1
	goto j
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < n {
		goto u
	}
	if -1 < d {
		goto v
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aO, 16907705)
	a = m.M
	b = aN
	goto a
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	A = aM
	goto b
q:
	if p == 20152128 {
		z = o
		goto w
	}
	T = 20152128
	t = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if t != 0 {
		goto x
	}
	u = p
y:
	if u != T {
		goto z
	}
	x = 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 0 {
		goto A
	}
	z = y
w:
	Z = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if Z == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = Fn4103(m, aD, 16939637, i)
	a = m.M
	b = aC
	goto a
A:
	aH = m.G0
	f = aH - 16
	m.G0 = f
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if y != 20198636 {
		goto C
	}
	aa = 16920033
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 17002421
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16865381
	aL = Fn4103(m, aI, 16847981, f)
	a = m.M
	m.G0 = f + 16
	b = 0
	goto a
d:
	x = w
	goto k
x:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if W < 1 {
		w = V
		goto d
	}
	v = t + 16
	X = W
E:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB == T {
		goto F
	}
	Y = X + -1
	if Y == 0 {
		w = V
		goto d
	}
	v = v + 4
	X = Y
	goto E
G:
	w = 0
	goto d
z:
	U = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if U != 0 {
		u = U
		goto y
	}
	goto G
F:
	x = 1
	goto k
B:
	aF = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	A = aG
	goto b
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	aa = aK
	goto D
u:
	C = n - d
	aV = base.I32_div_s(C, int32(2))
	ak = aV + n&C&1
	aW = Fn679(m, l0, ak, C-ak, base.I32_extend8_s(A))
	a = m.M
	b = aW
	goto a
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		b = 0
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	if -1 < d {
		goto H
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aQ, 16907759)
	a = m.M
	h = aP
e:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = h
	if h != 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		b = q
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		b = q
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = q
	goto a
H:
	if d == 0 {
		h = 20268832
		goto e
	}
	if !(uint32(d) < 2147483631) {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, aS, 16928966)
		a = m.M
		h = aR
		goto e
	}
	g = Fn2372(m, d+17)
	a = m.M
	if g == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ac + 1
K:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d+16))) = uint8(aT)
	ae = g
L:
	af = ae
M:
	h = af
	goto e
J:
	ad = Fn4137(m)
	a = m.M
	if ad != 0 {
		ae = ad
		goto L
	}
	af = 0
	goto M
I:
	ai = 16
	B = h + ai
	*(*int32)(unsafe.Add(a, uint32(c+20))) = B
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = B
	aj = 8
	aU = *(*int32)(unsafe.Add(a, uint32(h+aj)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aU
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = d
	if d == 0 {
		b = c
		goto a
	}
	if ab == 0 {
		b = c
		goto a
	}
	if d == 0 {
		b = c
		goto a
	}
	base.MemoryCopy(m, B, ab, d)
	b = c
	goto a
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, i, ak, al, e, am, an, ao, j, ap, C, D, E, F, aq, q int32
	var r, G, ar, k, H, I, as, J, l, K, L, N, at, O, au, P int32
	var s, Q, n, o, av, R, aw, ax, ay, S, t, u, T, U, V, v int32
	var W, az, X, w, x, y, z, Y, aA, aB, aC, aD, aE, aF, f, aG int32
	var aH, aI, Z, aJ, aK, A, d, aL, aM, aa, c, p, aN, aO, aP, aQ int32
	var g, ab, aR, ac, ad, ae, h, af, ag, ah, B, ai, aS, aT, b int32
	_, _, _ = ay, aC, aJ
	aj = m.G0
	i = aj - 32
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto f
	}
	ak = Fn4245(m, 16787869, l2, 1, 2)
	a = m.M
	if ak != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = i + 32
	return b
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn507(m, al)
	a = m.M
	if e == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
	a = m.M
g:
	J = -1
n:
	l = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if l != -1 {
		s = l
		goto j
	}
l:
	N = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if O == N {
		P = N
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = au
o:
	if P == 0 {
		goto p
	}
	b = 0
	goto a
j:
	if l2 < 2 {
		A = 32
		goto b
	}
	Q = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	o = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if av&8 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if R == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = Fn4103(m, ax, 16940143, i+16)
	a = m.M
	b = aw
	goto a
m:
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&1 == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ao, 16951298)
		a = m.M
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(j)) {
		ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
		l = ap * (1 - j&3)
		goto h
	}
	C = 3
	D = int32(uint32(j) >> (uint(C) % 32))
	E = j & C
	F = D<<2 + e
	aq = *(*int32)(unsafe.Add(a, uint32(F+8)))
	q = aq
	r = F + 4
	G = D + -1
s:
	if 3 < uint32(q) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	k = ar | q<<30
	H = G + -1
	if 0 < H {
		q = k
		r = r + -4
		G = H
		goto s
	}
	if k < 0 {
		goto t
	}
	l = k * (1 - E)
	goto h
c:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, as, 16803312)
	a = m.M
	goto g
t:
	if uint32(E) < 2 {
		goto c
	}
	I = -2147483648
	if k == I {
		J = I
		goto n
	}
	goto c
p:
	s = -1
	goto j
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < s {
		goto u
	}
	if -1 < d {
		goto v
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aM, 16907705)
	a = m.M
	b = aL
	goto a
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	A = aK
	goto b
q:
	if o == 20152128 {
		z = n
		goto w
	}
	S = 20152128
	t = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if t != 0 {
		goto x
	}
	u = o
y:
	if u != S {
		goto z
	}
	x = 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 0 {
		goto A
	}
	z = y
w:
	Y = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if Y == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = Fn4103(m, aB, 16939545, i)
	a = m.M
	b = aA
	goto a
A:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if y != 20198636 {
		goto C
	}
	Z = 16920033
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 17002421
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16787869
	aJ = Fn4103(m, aG, 16847981, f)
	a = m.M
	m.G0 = f + 16
	b = 0
	goto a
d:
	x = w
	goto k
x:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if V < 1 {
		w = U
		goto d
	}
	v = t + 16
	W = V
E:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == S {
		goto F
	}
	X = W + -1
	if X == 0 {
		w = U
		goto d
	}
	v = v + 4
	W = X
	goto E
G:
	w = 0
	goto d
z:
	T = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if T != 0 {
		u = T
		goto y
	}
	goto G
F:
	x = 1
	goto k
B:
	aD = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	A = aE
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	Z = aI
	goto D
u:
	aT = Fn679(m, l0, 0, s-d, base.I32_extend8_s(A))
	a = m.M
	b = aT
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		b = 0
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	if -1 < d {
		goto H
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aO, 16907759)
	a = m.M
	h = aN
e:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = h
	if h != 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		b = p
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		b = p
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = p
	goto a
H:
	if d == 0 {
		h = 20268832
		goto e
	}
	if !(uint32(d) < 2147483631) {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, aQ, 16928966)
		a = m.M
		h = aP
		goto e
	}
	g = Fn2372(m, d+17)
	a = m.M
	if g == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ab + 1
K:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d+16))) = uint8(aR)
	ad = g
L:
	ae = ad
M:
	h = ae
	goto e
J:
	ac = Fn4137(m)
	a = m.M
	if ac != 0 {
		ad = ac
		goto L
	}
	ae = 0
	goto M
I:
	ah = 16
	B = h + ah
	*(*int32)(unsafe.Add(a, uint32(c+20))) = B
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = B
	ai = 8
	aS = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aS
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = d
	if d == 0 {
		b = c
		goto a
	}
	if aa == 0 {
		b = c
		goto a
	}
	if d == 0 {
		b = c
		goto a
	}
	base.MemoryCopy(m, B, aa, d)
	b = c
	goto a
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, i, ak, al, e, am, an, ao, j, ap, C, D, E, F, aq, q int32
	var r, G, ar, k, H, I, as, J, l, K, L, N, at, O, au, P int32
	var s, Q, n, o, av, R, aw, ax, ay, S, t, u, T, U, V, v int32
	var W, az, X, w, x, y, z, Y, aA, aB, aC, aD, aE, aF, f, aG int32
	var aH, aI, Z, aJ, aK, A, d, aL, aM, aa, c, p, aN, aO, aP, aQ int32
	var g, ab, aR, ac, ad, ae, h, af, ag, ah, B, ai, aS, aT, b int32
	_, _, _ = ay, aC, aJ
	aj = m.G0
	i = aj - 32
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto f
	}
	ak = Fn4245(m, 16787863, l2, 1, 2)
	a = m.M
	if ak != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = i + 32
	return b
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn507(m, al)
	a = m.M
	if e == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
	a = m.M
g:
	J = -1
n:
	l = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if l != -1 {
		s = l
		goto j
	}
l:
	N = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if O == N {
		P = N
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = au
o:
	if P == 0 {
		goto p
	}
	b = 0
	goto a
j:
	if l2 < 2 {
		A = 32
		goto b
	}
	Q = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	o = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if av&8 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if R == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = Fn4103(m, ax, 16940055, i+16)
	a = m.M
	b = aw
	goto a
m:
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&1 == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ao, 16951298)
		a = m.M
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(j)) {
		ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
		l = ap * (1 - j&3)
		goto h
	}
	C = 3
	D = int32(uint32(j) >> (uint(C) % 32))
	E = j & C
	F = D<<2 + e
	aq = *(*int32)(unsafe.Add(a, uint32(F+8)))
	q = aq
	r = F + 4
	G = D + -1
s:
	if 3 < uint32(q) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	k = ar | q<<30
	H = G + -1
	if 0 < H {
		q = k
		r = r + -4
		G = H
		goto s
	}
	if k < 0 {
		goto t
	}
	l = k * (1 - E)
	goto h
c:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, as, 16803312)
	a = m.M
	goto g
t:
	if uint32(E) < 2 {
		goto c
	}
	I = -2147483648
	if k == I {
		J = I
		goto n
	}
	goto c
p:
	s = -1
	goto j
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < s {
		goto u
	}
	if -1 < d {
		goto v
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aM, 16907705)
	a = m.M
	b = aL
	goto a
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	A = aK
	goto b
q:
	if o == 20152128 {
		z = n
		goto w
	}
	S = 20152128
	t = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if t != 0 {
		goto x
	}
	u = o
y:
	if u != S {
		goto z
	}
	x = 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 0 {
		goto A
	}
	z = y
w:
	Y = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if Y == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = Fn4103(m, aB, 16939453, i)
	a = m.M
	b = aA
	goto a
A:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if y != 20198636 {
		goto C
	}
	Z = 16920033
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 17002421
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16787863
	aJ = Fn4103(m, aG, 16847981, f)
	a = m.M
	m.G0 = f + 16
	b = 0
	goto a
d:
	x = w
	goto k
x:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if V < 1 {
		w = U
		goto d
	}
	v = t + 16
	W = V
E:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == S {
		goto F
	}
	X = W + -1
	if X == 0 {
		w = U
		goto d
	}
	v = v + 4
	W = X
	goto E
G:
	w = 0
	goto d
z:
	T = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if T != 0 {
		u = T
		goto y
	}
	goto G
F:
	x = 1
	goto k
B:
	aD = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	A = aE
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	Z = aI
	goto D
u:
	aT = Fn679(m, l0, s-d, 0, base.I32_extend8_s(A))
	a = m.M
	b = aT
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		b = 0
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	if -1 < d {
		goto H
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aO, 16907759)
	a = m.M
	h = aN
e:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = h
	if h != 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		b = p
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		b = p
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = p
	goto a
H:
	if d == 0 {
		h = 20268832
		goto e
	}
	if !(uint32(d) < 2147483631) {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, aQ, 16928966)
		a = m.M
		h = aP
		goto e
	}
	g = Fn2372(m, d+17)
	a = m.M
	if g == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ab + 1
K:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d+16))) = uint8(aR)
	ad = g
L:
	ae = ad
M:
	h = ae
	goto e
J:
	ac = Fn4137(m)
	a = m.M
	if ac != 0 {
		ad = ac
		goto L
	}
	ae = 0
	goto M
I:
	ah = 16
	B = h + ah
	*(*int32)(unsafe.Add(a, uint32(c+20))) = B
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = B
	ai = 8
	aS = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aS
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = d
	if d == 0 {
		b = c
		goto a
	}
	if aa == 0 {
		b = c
		goto a
	}
	if d == 0 {
		b = c
		goto a
	}
	base.MemoryCopy(m, B, aa, d)
	b = c
	goto a
}
func Fn769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, w, aI, O, aJ, P, aK, aL, Q, aM, aN, aO, l, x, aP, aQ int32
	var R, aR, c, S, n, aS, aT, T, b, U, o, V, y, z, aU, aV int32
	var p, A, B, W, X, C, q, i, D, aW, Y, f, Z, aX, aa, ab int32
	var ac, aY, aZ, a0, a1, ad, j, ae, af, g, ag, ah, ai, a2, aj, a3 int32
	var ak, a4, al, E, a5, a6, F, d, a7, am, a8, an, r, s, a9, ao int32
	var ba, ap, aq, k, ar, bb, bc, G, bd, H, as, h, at, t, be, bf int32
	var au, av, bg, aw, ax, I, J, ay, az, aA, aB, aC, aD, bh, aE, bi int32
	var aF, K, bj, bk, L, bl, u, aG, aH, bm, v, bn, bo, N int32
	_ = aR
	e = Fn503(m, l1, 64)
	a = m.M
	if e != -1 {
		goto s
	}
	w = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if O == w {
		P = w
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aJ
t:
	if P != 0 {
		N = w
		goto e
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aL, 17003519)
	a = m.M
	return aK
e:
	return N
s:
	Q = 0
	if -1 < e {
		goto u
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aN, 17003519)
	a = m.M
	b = aM
h:
	if b == 0 {
		N = Q
		goto e
	}
	U = 256
	o = *(*int32)(unsafe.Add(a, uint32(b+U)))
	if o != 0 {
		goto v
	}
	V = b + 260
	*(*int32)(unsafe.Add(a, uint32(V))) = 256
	p = b
	A = U
	B = V
i:
	W = Fn572(m, l0)
	a = m.M
	if W == 0 {
		aC = p
		goto j
	}
	X = b + 264
	C = p
	q = A
	i = W
	D = 0
w:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	f = Fn507(m, i)
	a = m.M
	if f != 0 {
		goto x
	}
	g = -1
f:
	m.G0 = Y + 16
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	if g != -1 {
		goto y
	}
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if aj == ai {
		ak = ai
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a3
z:
	if ak == 0 {
		goto l
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if u == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto c
	}
	Fn2144(m, u)
	a = m.M
c:
	bm = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	if bn != 0 {
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13]))) = b
	return 0
u:
	aO = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	if x == aO {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))) = aQ + -1
	c = x
C:
	*(*int32)(unsafe.Add(a, uint32(c+268))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+264))) = Q
	*(*int64)(unsafe.Add(a, uint32(c+256))) = 0
	if e == 0 {
		T = c
		goto D
	}
	if uint32(e) < 257 {
		goto m
	}
	S = Fn740(m, 0, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+256))) = S
	if S != 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	if aS != 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = c
n:
	T = 0
D:
	b = T
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = e
	b = c
	goto h
B:
	R = Fn2362(m, 272)
	a = m.M
	if R != 0 {
		c = R
		goto C
	}
	aR = Fn4137(m)
	a = m.M
	goto n
E:
	Fn2365(m, c)
	a = m.M
	goto n
v:
	y = b + 260
	z = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	aU = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(o+20)))
		p = aV
		A = z
		B = y
		goto i
	}
	p = o + 16
	A = z
	B = y
	goto i
j:
	aD = 0
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = *(*int32)(unsafe.Add(a, uint32(bh+88)))
	if aE == aD {
		aF = aD
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = bi
F:
	if aF != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if K == 0 {
		L = b
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bj == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K+20)))
	L = bk
o:
	bl = Fn744(m, b, aC-L)
	a = m.M
	return bl
H:
	aC = aA
	goto j
x:
	Z = Fn1656(m, f)
	a = m.M
	if Z != -1 {
		j = Z
		goto p
	}
	aX = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if ab == aX {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if ac == 0 {
		goto g
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = Fn4118(m, ac, aZ)
	a = m.M
	if a0 == aY {
		goto g
	}
	Fn4109(m, aa)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a1&3 == 2 {
		goto I
	}
	ad = 2147483647
J:
	j = ad
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		g = j
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		g = j
		goto f
	}
	Fn2144(m, f)
	a = m.M
	g = j
	goto f
g:
	j = -1
	goto p
I:
	ad = -2147483648
	goto J
K:
	if D < q {
		J = C
		ay = q
		goto L
	}
	al = b + 256
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	if E == 0 {
		F = b
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if a5 == 0 {
		goto M
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E+20)))
	F = a6
q:
	d = q + 1
	if -1 < d {
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a7, 17003519)
	a = m.M
	h = -1
a:
	if h < 0 {
		goto b
	}
	at = C - F
	t = *(*int32)(unsafe.Add(a, uint32(al)))
	if t == 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if be == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t+20)))
	au = bf
Q:
	av = au + at
	if av == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ax = av
	I = bg
R:
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	J = ax
	ay = I
L:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(g)
	az = 1
	aA = J + az
	aB = Fn572(m, l0)
	a = m.M
	if aB != 0 {
		C = aA
		q = ay
		i = aB
		D = D + az
		goto w
	}
	goto H
l:
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a4, 17038251)
	a = m.M
	goto b
y:
	if uint32(g) < 256 {
		goto K
	}
	goto l
M:
	F = E + 16
	goto q
N:
	am = b + 260
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if d <= a8 {
		goto d
	}
	an = 256
	r = b + an
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		ao = an
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	ao = a9
S:
	if d <= ao {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+268)))
	if ba == 0 {
		k = d
		goto T
	}
	ap = int32(uint32(d) >> 2)
	if uint32(ap^2147483647) < uint32(d) {
		goto U
	}
	aq = ap
V:
	k = aq + d
T:
	ar = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if s == 0 {
		goto W
	}
	if ar == 0 {
		goto X
	}
	bb = Fn643(m, s, k)
	a = m.M
	if bb != 0 {
		h = -1
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(am))) = d
	h = 0
	goto a
U:
	aq = 0
	goto V
W:
	if ar == 0 {
		goto Y
	}
	G = Fn640(m, 0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	if G != 0 {
		goto Z
	}
	h = -1
	goto a
X:
	bc = Fn779(m, r, k)
	a = m.M
	if bc == 0 {
		goto d
	}
	h = -1
	goto a
r:
	base.MemoryCopy(m, as, b, int32(256))
	goto d
Y:
	H = Fn740(m, 0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	if H != 0 {
		goto aa
	}
	h = -1
	goto a
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(G+20)))
	as = bd
	goto r
aa:
	as = H + 16
	goto r
O:
	aw = b + at
	if aw == 0 {
		goto c
	}
	ax = aw
	I = 256
	goto R
P:
	au = t + 16
	goto Q
G:
	L = K + 16
	goto o
A:
	Fn2365(m, b)
	a = m.M
	N = bm
	goto e
}
func Fn798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, c, y, P, aH, aI, Q, aJ, r, j, R, aK, z, S, T, aL int32
	var aM, aN, aO, U, aP, aQ, aR, o, V, W, e, X, aS, Y, aT, Z int32
	var aU, aa, ab, s, ac, aV, A, aW, B, ad, ae, aX, af, aY, aZ, ag int32
	var C, ah, k, t, D, f, E, ai, aj, u, F, G, l, v, a0, a1 int32
	var b, a2, ak, al, a3, a4, am, w, a5, a6, a7, a8, a9, g, an, ba int32
	var ao, p, H, n, bb, bc, bd, be, h, ap, bf, aq, ar, as, i, q int32
	var at, au, I, J, x, bg, bh, av, bi, bj, aw, bk, bl, ax, bm, bn int32
	var ay, K, az, aA, L, N, aB, bo, bp, aC, bq, br, bs, bt, aD, aE int32
	var O, aF, bu, bv, bw, d int32
	_, _ = aR, bt
	aG = m.G0
	c = aG - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if P == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if aH == 0 {
		goto i
	}
	aI = 0
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	aJ = m.G0
	r = aJ - 16
	m.G0 = r
	j = Fn507(m, l1)
	a = m.M
	if j != 0 {
		goto q
	}
	e = -1
d:
	m.G0 = r + 16
	if e != -1 {
		goto r
	}
	X = 0
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if Y == X {
		Z = X
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aT
s:
	if Z != 0 {
		d = aI
		goto a
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = aD + e
	if aE < 0 {
		goto u
	}
	O = aE
	aF = aD
v:
	if O < aF {
		goto w
	}
u:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, bv, 16929531)
	a = m.M
	d = bu
a:
	m.G0 = c + 16
	return d
w:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O+16))))
	d = bw<<4 + 20252432
	goto a
i:
	if y != 20214992 {
		goto x
	}
	aa = c + 12
	ab = c + 8
	s = c + 4
	ac = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ac != 20198636 {
		goto y
	}
	B = 1
z:
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	ad = B
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ae != 20198636 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ad >> 31 & 2147483647
C:
	af = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if af != 20198636 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY>>31 ^ 2147483647
E:
	C = 0
j:
	if C < 0 {
		d = 0
		goto a
	}
	ah = 8
	k = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	t = c + 12
	D = c + ah
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if -1 < E {
		goto F
	}
	ai = E + k
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if -1 < ai {
		goto k
	}
	aj = f >> 31
G:
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
k:
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	if -1 < u {
		goto H
	}
	F = u + k
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	if -1 < F {
		l = F
		goto l
	}
	G = f >> 31
I:
	*(*int32)(unsafe.Add(a, uint32(D))) = G
	l = G
l:
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if -1 < f {
		goto J
	}
	if l < v {
		goto K
	}
	b = 0
e:
	if 0 < b {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[15]))
	d = a2
	goto a
r:
	if e < 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = e
	aF = aU
	goto v
q:
	R = Fn1656(m, j)
	a = m.M
	if R != -1 {
		o = R
		goto m
	}
	aK = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	S = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if S == aK {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if T == 0 {
		goto c
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = Fn4118(m, T, aM)
	a = m.M
	if aN == aL {
		goto c
	}
	Fn4109(m, z)
	a = m.M
	if Q != 0 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aO&3 == 2 {
		goto N
	}
	U = 2147483647
O:
	o = U
m:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		e = o
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		e = o
		goto d
	}
	Fn2144(m, j)
	a = m.M
	e = o
	goto d
c:
	o = -1
	goto m
M:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	aR = Fn4108(m, z, Q, 16871016, r)
	a = m.M
	goto c
N:
	U = -2147483648
	goto O
x:
	bq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = Fn4103(m, bs, 16849729, c)
	a = m.M
	d = br
	goto a
n:
	C = ag
	goto j
y:
	aV = Fn3784(m, ac, s)
	a = m.M
	if aV == 0 {
		ag = -1
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A == -2147483648 {
		B = -2147483647
		goto z
	}
	if A != 0 {
		ad = A
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aW, 16875844)
	a = m.M
	C = -1
	goto j
o:
	ag = -1
	goto n
B:
	aX = Fn3784(m, ae, aa)
	a = m.M
	if aX == 0 {
		goto o
	}
	goto C
D:
	aZ = Fn3784(m, af, ab)
	a = m.M
	if aZ != 0 {
		goto E
	}
	goto o
L:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al != 0 {
		goto p
	}
	if ak != 1 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != a3 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a4 != 20154224 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am <= 1073741823 {
		goto P
	}
	d = l0
	goto a
F:
	if E < k {
		goto k
	}
	aj = f>>31 + k
	goto G
H:
	if u < k {
		l = u
		goto l
	}
	G = f>>31 + k
	goto I
J:
	if v < l {
		goto Q
	}
	b = 0
	goto e
K:
	a0 = base.I32_div_s(v+(l^-1), 0-f)
	b = a0 + 1
	goto e
Q:
	a1 = base.I32_div_s(l+(v^-1), f)
	b = a1 + 1
	goto e
R:
	if -1 < b {
		goto S
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bc, 16907759)
	a = m.M
	i = bb
g:
	if i == 0 {
		d = 0
		goto a
	}
	q = l0 + 16
	at = b & 3
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(b) < 4 {
		az = au
		aA = 0
		goto T
	}
	I = au
	J = 0
U:
	x = i + J
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q+I))))
	*(*uint8)(unsafe.Add(a, uint32(x+16))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = bh + I
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q+av))))
	*(*uint8)(unsafe.Add(a, uint32(x+17))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = bj + av
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(q+aw))))
	*(*uint8)(unsafe.Add(a, uint32(x+18))) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = bl + aw
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q+ax))))
	*(*uint8)(unsafe.Add(a, uint32(x+19))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = bn + ax
	K = J + 4
	if b&2147483644 != K {
		I = ay
		J = K
		goto U
	}
	if at == 0 {
		goto V
	}
	az = ay
	aA = K
T:
	L = aA + i + 16
	N = az
	aB = at
W:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q+N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = aB + -1
	if aC != 0 {
		L = L + 1
		N = bp + N
		aB = aC
		goto W
	}
V:
	d = i
	goto a
f:
	w = l0 + al + 16
	if -1 < b {
		goto X
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, a6, 16907759)
	a = m.M
	n = a5
b:
	d = n
	goto a
p:
	if ak != 1 {
		goto R
	}
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = am + 1
	d = l0
	goto a
X:
	if w == 0 {
		goto Y
	}
	if b == 1 {
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		n = a7*24 + 20268852
		goto b
	}
Y:
	if b == 0 {
		n = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		a8 = 0
		a9 = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, a9, 16928966)
		a = m.M
		n = a8
		goto b
	}
	g = Fn2372(m, b+17)
	a = m.M
	if g == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = an + 1
aa:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b+16))) = uint8(ba)
	p = g
ab:
	if w == 0 {
		H = p
		goto h
	}
	if b == 0 {
		H = p
		goto h
	}
	base.MemoryCopy(m, p+16, w, b)
	n = p
	goto b
h:
	n = H
	goto b
Z:
	ao = Fn4137(m)
	a = m.M
	if ao != 0 {
		p = ao
		goto ab
	}
	H = 0
	goto h
S:
	if b == 0 {
		i = 20268832
		goto g
	}
	if !(uint32(b) < 2147483631) {
		bd = 0
		be = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, be, 16928966)
		a = m.M
		i = bd
		goto g
	}
	h = Fn2372(m, b+17)
	a = m.M
	if h == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ap + 1
ad:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b+16))) = uint8(bf)
	ar = h
ae:
	as = ar
af:
	i = as
	goto g
ac:
	aq = Fn4137(m)
	a = m.M
	if aq != 0 {
		ar = aq
		goto ae
	}
	as = 0
	goto af
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aN, b, d, aO, aP, aQ, aR, e, f, I, aS, aT, aU, J, K, L int32
	var N, v, O, aV, P, aW, Q, R, w, g, aX, aY, aZ, a0, h, i int32
	var S, a1, a2, a3, T, U, V, W, x, X, a4, Y, a5, Z, aa, y int32
	var a6, a7, n, o, a8, a9, ab, ac, z, k, ad, ae, af, ag, ah, A int32
	var ai, ba, aj, bb, c, ak, al, p, am, q, B, r, bc, an, bd, ao int32
	var be, ap, bf, C, aq, ar, D, as, E, bg, at, au, av, aw, ax, bh int32
	var ay, s, az, t, bi, bj, aA, F, aB, aC, aD, bk, u, bl, l, aE int32
	var aF, aG, G, aH, H, aI, aJ, aK, aL, aM, j int32
	aN = m.G0
	b = aN - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if l2 <= 536870910-d {
		goto k
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if aQ == aO {
		goto l
	}
	aR = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if f == aR {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 20309452
	I = f + 8
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = aS
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = aU + -1
	Fn2197(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	v = f + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	O = f + -4
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aV&3
	P = J + 3824
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	w = f
d:
	Fn4100(m, l0, w)
	a = m.M
	j = 0
a:
	m.G0 = b + 16
	return j
k:
	g = Fn2362(m, (l2+d)<<2+4)
	a = m.M
	if g != 0 {
		goto n
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if aZ == aX {
		goto o
	}
	a0 = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if i == a0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 20309452
	S = i + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = a3 + -1
	Fn2197(m, i)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	x = i + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	X = i + -4
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | a4&3
	Y = T + 3824
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = x
	y = i
e:
	Fn4100(m, l0, y)
	a = m.M
	j = 0
	goto a
l:
	Fn4734(m, 16782654, 16796668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Q = e + 114812
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if 1073741823 < R {
		w = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = R + 1
	w = Q
	goto d
n:
	if d != 0 {
		goto q
	}
	c = 20309452
b:
	if c != 0 {
		goto r
	}
	Fn2365(m, g)
	a = m.M
	j = 0
	goto a
o:
	Fn4734(m, 16782654, 16796668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = h + 114812
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if 1073741823 < aa {
		y = Z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))) = aa + 1
	y = Z
	goto e
r:
	if l2 < 1 {
		goto f
	}
	ak = l2 & 3
	if uint32(l2) < 4 {
		aq = 0
		goto s
	}
	al = 0
	p = al
	am = al
t:
	q = g + p
	B = 4
	r = l1 + p
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q+B))) = bc
	an = 8
	bd = *(*int32)(unsafe.Add(a, uint32(r+B)))
	*(*int32)(unsafe.Add(a, uint32(q+an))) = bd
	ao = 12
	be = *(*int32)(unsafe.Add(a, uint32(r+an)))
	*(*int32)(unsafe.Add(a, uint32(q+ao))) = be
	ap = 16
	bf = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	*(*int32)(unsafe.Add(a, uint32(q+ap))) = bf
	C = am + B
	if l2&2147483644 != C {
		p = p + ap
		am = C
		goto t
	}
	if ak == 0 {
		goto f
	}
	aq = C
s:
	ar = aq << 2
	D = l1 + ar
	as = ak
	E = ar + g + 4
u:
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	at = 4
	au = as + -1
	if au != 0 {
		D = D + at
		as = au
		E = E + at
		goto u
	}
f:
	av = 4
	aw = g + av
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bh = Fn1785(m, l3, b+12, b+8, b+av, ax)
	a = m.M
	if bh == 0 {
		goto g
	}
	ay = l2 << 2
	s = 16
	az = 268435456
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+84)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c+s))) = t
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aB {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aB + 1
x:
	aC = bj & az
	*(*int32)(unsafe.Add(a, uint32(g+ay+s+-12))) = F
	aD = 4
	bk = Fn1785(m, l3, b+12, b+8, b+aD, 0)
	a = m.M
	if bk != 0 {
		s = s + aD
		az = aC
		goto v
	}
	if aC != 0 {
		goto g
	}
	u = 0
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn3052(m, 16839262)
	a = m.M
	if l == u {
		goto c
	}
	Fn4107(m, l0, bl, l)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aG < 1 {
		goto y
	}
	G = aw + ay
	aH = aG
z:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		goto h
	}
	Fn2144(m, H)
	a = m.M
h:
	aK = aH + -1
	if aK != 0 {
		G = G + 4
		aH = aK
		goto z
	}
y:
	Fn2365(m, g)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		j = u
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		j = u
		goto a
	}
	Fn2144(m, c)
	a = m.M
	j = u
	goto a
q:
	if !(-1 < d) {
		Fn4147(m, 16960884, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(d) {
		goto A
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	n = a7 + d<<3
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	if o == a6 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))) = a9 + -1
	Fn2197(m, o)
	a = m.M
	z = o
B:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = -1
	k = z
C:
	ad = d << 2
	if ad == 0 {
		goto D
	}
	base.MemoryFill(m, k+16, int32(0), ad)
D:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	A = k + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = A
	ai = k + -4
	ba = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | ba&3
	aj = ae + 3824
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	c = k
	goto b
j:
	c = 0
	goto b
E:
	ac = Fn4137(m)
	a = m.M
	if ac != 0 {
		k = ac
		goto C
	}
	goto j
i:
	ab = Fn4222(m, 20216096, d)
	a = m.M
	if ab != 0 {
		z = ab
		goto B
	}
	goto j
A:
	if 536870907 < uint32(d) {
		goto E
	}
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	j = aw
	goto a
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, V, b, t, d, u, v, w, x, W, e, X, Y, Z, aa, ab int32
	var ac, y, f, q, z, A, B, g, h, C, D, E, F, i, j, G int32
	var H, I, J, k, l, K, L, N, r, ad, n, O, s, P, o, Q int32
	var R, S, T, U, c int32
	p = 0
	V = m.G0
	b = V - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	t = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
m:
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	x = 20309452
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	W = m.G0
	e = W - 16
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, _consts[21]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&4 == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if aa&536870912 == 0 {
		goto f
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = Fn4235(m, 20309468, ab, l2, 0, 16863009, 20165648, e+12)
	a = m.M
	y = ac
o:
	m.G0 = e + 16
	f = *(*int32)(unsafe.Add(a, _consts[23]))
	if y != 0 {
		goto p
	}
	if 1073741823 < f {
		c = -1
		goto a
	}
	q = -1
	z = f + q
	*(*int32)(unsafe.Add(a, _consts[23])) = z
	if z == 0 {
		T = q
		U = x
		goto g
	}
	c = q
a:
	m.G0 = b + 32
	return c
f:
	Fn4147(m, 16961155, 1435)
	a = m.M
	y = 0
	goto o
g:
	Fn2144(m, U)
	a = m.M
	c = T
	goto a
p:
	if 1073741823 < f {
		goto h
	}
	A = f + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = A
	if A != 0 {
		goto h
	}
	Fn2144(m, x)
	a = m.M
h:
	B = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
i:
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	if g == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	F = l0 + 44
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
j:
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	if i == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	J = l0 + 48
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
k:
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	if k == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	r = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ad != 1 {
		s = r
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		s = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	s = n
l:
	P = l0 + 36
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	if o == 0 {
		c = r
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		c = r
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	S = 0
	if R != 0 {
		c = S
		goto a
	}
	T = S
	U = o
	goto g
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, aq, b, E, ar, as, at, au, r, F, av, aw, ax, ay, az, s int32
	var aA, G, aB, z, H, aC, aD, aE, aF, o, aG, t, I, J, i, j int32
	var aH, aI, K, aJ, aK, aL, aM, aN, aO, L, N, A, O, P, Q, B int32
	var C, aP, aQ, R, S, p, d, aR, aS, aT, aU, u, aV, aW, e, D int32
	var aX, aY, aZ, T, U, v, k, a0, V, W, a1, X, a2, Y, Z, a3 int32
	var aa, ab, ac, a4, a5, f, ad, a6, ae, a7, af, l, a8, c, ag, a9 int32
	var ba, bb, bc, bd, be, bf, w, x, ah, ai, n, g, aj, ak, y, al int32
	var am, an, ao, ap, h int32
	_, _, _ = az, a3, a4
	q = 0
	aq = m.G0
	b = aq - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if ar == 380 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if as == 381 {
		goto a
	}
p:
	if l2 == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	au = m.G0
	r = au - 16
	m.G0 = r
	F = 1
	if l2 == 0 {
		s = F
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if av == 20190240 {
		goto q
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	s = 0
f:
	m.G0 = r + 16
	if s != 0 {
		goto i
	}
	n = 0
	g = l1
d:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto j
	}
	Fn2144(m, g)
	a = m.M
j:
	if n != 0 {
		y = n
		goto k
	}
	h = 0
b:
	m.G0 = b + 48
	return h
l:
	Fn2144(m, ap)
	a = m.M
	h = ao
	goto b
k:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al <= 1073741823 {
		goto r
	}
	h = 0
	goto b
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+152)))
	c = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if c != 0 {
		goto s
	}
	n = 0
	g = l1
	goto d
a:
	l = l0
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 4 <= uint32(aA+-2) {
		goto a
	}
	G = 16
	*(*int32)(unsafe.Add(a, uint32(b+G))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	aB = m.G0
	z = aB - G
	m.G0 = z
	H = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if aD&H != 0 {
		goto t
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aF, 16924280)
	a = m.M
	p = aE
e:
	m.G0 = z + 16
	if p != 0 {
		goto u
	}
	n = 0
	g = l1
	goto d
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aw == 0 {
		s = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = Fn4103(m, ay, 16806929, r)
	a = m.M
	s = ax
	goto f
u:
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if aS&1 == 0 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[24])))
	if u == aT {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[25]))
	if l0 != aV {
		goto a
	}
	aW = m.G0
	e = aW - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if D == 20193232 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if aX&536870912 != 0 {
		goto h
	}
	aY = Fn2627(m, D, 20193232)
	a = m.M
	if aY != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	f = 0
c:
	m.G0 = e + 16
	if f != 0 {
		l = f
		goto g
	}
	ad = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if ae == ad {
		af = ad
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a7
v:
	if af == 0 {
		l = l0
		goto g
	}
	n = 0
	g = l1
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aG = Fn4245(m, 16864094, o, 2, 5)
	a = m.M
	if aG == 0 {
		p = 0
		goto e
	}
	t = 1
	if o < t {
		p = t
		goto e
	}
	I = o & 3
	if uint32(o) < 4 {
		O = 0
		P = b
		goto w
	}
	J = 0
	i = l1 + 28
	j = b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(i+-12)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	K = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(j+K)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+-8)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	L = 16
	N = j + L
	A = J + K
	if o&2147483644 != A {
		J = A
		i = i + L
		j = N
		goto x
	}
	if I == 0 {
		p = t
		goto e
	}
	O = A
	P = N
w:
	Q = I
	B = O<<2 + l1 + 16
	C = P
y:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	R = 4
	S = Q + -1
	if S != 0 {
		Q = S
		B = B + R
		C = C + R
		goto y
	}
	p = t
	goto e
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aZ != 20225472 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if T != -1 {
		ac = T
		goto m
	}
z:
	U = Fn2165(m, d)
	a = m.M
	if U != -1 {
		ac = U
		goto m
	}
	v = 0
	k = Fn4125(m)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if a0 == V {
		goto A
	}
	Fn4105(m, k)
	a = m.M
	f = v
	goto c
m:
	a4 = Fn1781(m, u, d, ac, e+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = a5
	goto c
A:
	W = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if W != 20193232 {
		goto B
	}
	Y = 17036955
	Z = V
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	a3 = Fn4103(m, Z, Y, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		f = v
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		f = v
		goto c
	}
	Fn2144(m, k)
	a = m.M
	f = v
	goto c
B:
	a1 = Fn2627(m, W, 20193232)
	a = m.M
	if a1 != 0 {
		goto D
	}
	X = 17036996
E:
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = X
	Z = a2
	goto C
D:
	X = 17036955
	goto E
s:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+52))) = -1
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l+148)))
	if a9 == 380 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l+156)))
	if ba == 381 {
		goto G
	}
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = Fn1193(m, c, b+40, bb, bc, bd, be)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bf != 0 {
		goto H
	}
	if w != 0 {
		x = w
		goto n
	}
	h = c
	goto b
H:
	if w == 0 {
		y = c
		goto k
	}
	n = c
	g = w
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		h = c
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if ai == 0 {
		ao = c
		ap = x
		goto l
	}
	h = c
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 20309452
	x = l1
	goto n
r:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	an = 0
	if am != 0 {
		h = an
		goto b
	}
	ao = an
	ap = y
	goto l
}
func Fn1514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, c, Z, v, q, r, l, w, n, s, x, y, z, A, h, aa int32
	var ab, ac, d, ad, ae, af, B, ag, C, D, t, e, ah, ai, aj, ak int32
	var al, am, an, ao, E, ap, aq, F, o, ar, as, at, f, au, av, aw int32
	var G, ax, i, j, k, H, u, I, J, ay, az, K, L, b, N, aA int32
	var O, P, Q, R, p, aB, S, T, U, V, W, aC, X, aD, g int32
	_, _, _ = ag, al, ax
	Y = m.G0
	c = Y - 48
	m.G0 = c
	if l2 != 0 {
		goto g
	}
	v = 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = l1 + 16
	if r == 0 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	if uint32(q+-1) < 4 {
		n = r
		goto i
	}
c:
	l = 0
	w = Fn4244(m, r, q, l2, l, 20186208, 1, 4, l, l, c+16)
	a = m.M
	if w == l {
		g = l
		goto a
	}
	n = w
i:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	x = 20198636
	y = v + q
	z = y + -1
	if z != 0 {
		goto j
	}
	A = 20275416
	i = x
	j = A
	k = A
b:
	H = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&4 == H {
		L = I
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	ay = *(*int32)(unsafe.Add(a, uint32(J+16)))
	az = *(*int32)(unsafe.Add(a, uint32(J+12)))
	K = ay + az
	L = I + K<<2 + (K+3)&-4 + 4
k:
	b = Fn4221(m, L, (int32(uint32(u)>>14)&1+base.B2i32(u&24 != H))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < N {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
l:
	Fn2197(m, b)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aA&4 == 0 {
		goto d
	}
	Fn1893(m, b, l0)
	a = m.M
d:
	if b != 0 {
		goto m
	}
	g = 0
a:
	m.G0 = c + 48
	return g
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	v = Z
	goto h
j:
	h = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if h != 0 {
		goto n
	}
	D = z
	t = 20275416
o:
	e = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if e != 0 {
		goto p
	}
	F = 20198636
q:
	o = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(o+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&16 != 0 {
		i = F
		j = o
		k = t
		goto b
	}
	at = m.G0
	f = at - 16
	m.G0 = f
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	if o != 20198636 {
		goto r
	}
	G = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17048747
	*(*int32)(unsafe.Add(a, uint32(f))) = 16886285
	ax = Fn4103(m, au, 16847981, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto a
n:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 != 0 {
		goto t
	}
	ac = m.G0
	d = ac - 16
	m.G0 = d
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if h != 20198636 {
		goto u
	}
	B = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17047776
	*(*int32)(unsafe.Add(a, uint32(d))) = 16886285
	ag = Fn4103(m, ad, 16847981, d)
	a = m.M
	m.G0 = d + 16
	g = 0
	goto a
t:
	C = y + -2
	if C != 0 {
		D = C
		t = h
		goto o
	}
	i = x
	j = 20275416
	k = h
	goto b
u:
	ae = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	B = af
	goto v
p:
	if e == 20198636 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&16 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = Fn4103(m, ak, 16974044, c)
	a = m.M
	g = aj
	goto a
e:
	if 2 <= uint32(D) {
		F = e
		goto q
	}
	i = e
	j = 20275416
	k = t
	goto b
w:
	am = Fn3114(m, e, c+44)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if an != 1 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	E = ao + -97
	if 18 < uint32(E) {
		goto f
	}
	if int32(1)<<(uint(E)%32)&393217 != 0 {
		goto e
	}
f:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aq, 17047670)
	a = m.M
	g = ap
	goto a
r:
	av = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+12)))
	G = aw
	goto s
m:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	p = b + -8
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB == 0 {
		goto B
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	g = b
	goto a
B:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	W = b + -4
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aC&3
	X = S + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	goto C
}
func Fn1579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, l, t, n, u, f, v, w, x, Y, Z, aa, g, b int32
	var y, z, A, B, h, C, ab, D, i, o, E, j, F, G, H, I int32
	var J, K, L, N, p, O, P, Q, R, S, T, U, V, q, d, W int32
	var k, X, ac, ad, e int32
	_, _ = aa, ad
	r = 0
	if l1 == 1 {
		e = r
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		e = r
		goto a
	}
	s = 0
	if s < l1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == 0 {
		e = s
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = t
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
	if c+-1 < t {
		goto g
	}
	n = c<<2 + l + -4
	u = c
h:
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	x = u + -1
	if 0 < x {
		n = n + -4
		u = x
		goto h
	}
g:
	Fn2365(m, l)
	a = m.M
	return 0
a:
	return e
f:
	Y = base.I32_div_u_s(int32(2147483647), l1)
	if c <= Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = Fn1132(m, Z)
	a = m.M
j:
	e = -1
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b = c * l1
	if g < b {
		goto d
	}
	if g < 33 {
		goto k
	}
	if b < g>>1 {
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c < 1 {
		goto c
	}
	o = l1 + -1
	if c == 1 {
		O = 0
		goto l
	}
	E = 0
	j = i
m:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto n
	}
	H = o + G
	if 1073741823 < H {
		goto o
	}
	I = H
p:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
n:
	J = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		goto q
	}
	L = o + K
	if 1073741823 < L {
		goto r
	}
	N = L
s:
	*(*int32)(unsafe.Add(a, uint32(J))) = N
q:
	p = E + 2
	if c&2147483646 != p {
		E = p
		j = j + 8
		goto m
	}
	if c&1 == 0 {
		goto c
	}
	O = p
l:
	P = *(*int32)(unsafe.Add(a, uint32(i+O<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto c
	}
	R = o + Q
	if 1073741823 < R {
		goto t
	}
	S = R
u:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
c:
	T = 0
	U = 2
	V = c << (uint(U) % 32)
	q = b << (uint(U) % 32)
	if q <= V {
		e = T
		goto a
	}
	d = V
v:
	W = q - d
	if d < W {
		goto w
	}
	k = W
x:
	if k == 0 {
		goto y
	}
	base.MemoryCopy(m, i+d, i, k)
y:
	X = k + d
	if X < q {
		d = X
		goto v
	}
	e = T
	goto a
z:
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = Fn1132(m, ac)
	a = m.M
	goto j
d:
	y = 3
	z = -4
	A = (b + b>>(uint(y)%32) + 6) & z
	if A-b < b-c {
		goto A
	}
	B = A
B:
	if b != 0 {
		goto C
	}
	h = 0
D:
	if 536870911 < uint32(h) {
		goto E
	}
	C = l0 + 12
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	D = Fn2364(m, ab, h<<2)
	a = m.M
	if D != 0 {
		goto F
	}
E:
	if g <= b {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	goto e
A:
	B = (b + y) & z
	goto B
C:
	h = B
	goto D
o:
	I = 1342177280
	goto p
r:
	N = 1342177280
	goto s
t:
	S = 1342177280
	goto u
w:
	k = d
	goto x
}
func Fn1790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, a8, g, h, a9, ba, U, V, I, W, X, bb, bc, Y, Z, e int32
	var aa, bd, ab, J, be, ac, i, bf, j, ad, k, ae, af, l, ag, ah int32
	var ai, n, aj, o, ak, al, p, am, an, ao, bg, bh, q, ap, bi, aq int32
	var ar, r, as, at, s, t, K, au, av, aw, ax, u, L, v, N, O int32
	var w, b, bj, bk, P, ay, bl, x, y, bm, bn, az, aA, Q, aB, aC int32
	var bo, bp, aD, aE, f, aF, bq, R, br, aG, z, bs, A, aH, B, aI int32
	var aJ, C, aK, aL, aM, D, aN, E, aO, aP, F, aQ, aR, aS, bt, bu int32
	var G, aT, bv, c, aU, aV, aW, aX, aY, S, aZ, bw, a0, bx, d, a1 int32
	var a2, a3, a4, a5, T, a6, by, a7, bz int32
	_ = bk
	H = l1
	if 5 < l0 {
		goto r
	}
	a8 = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if h == a8 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = ba + -1
	Fn2197(m, h)
	a = m.M
	d = h
t:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+3836)))
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = d + -8
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	a6 = d + -4
	by = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 | by&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = a1
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a1
	a7 = a2 + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	return d
r:
	if uint32(l0) < 87382 {
		goto u
	}
	if H != 0 {
		goto v
	}
	aq = 12
w:
	ar = 17
	au = ar
	av = aq
	aw = 87381
	ax = ar
x:
	u = au + 2
	L = av
	v = aw
	N = ax
o:
	O = L * v
	w = int32(1) << (uint(u) % 32)
	b = Fn2362(m, int32(int64(O)+int64(w))+20)
	a = m.M
	if b != 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = Fn1132(m, bj)
	a = m.M
	return 0
s:
	U = 20190240
	V = 0
	I = *(*int32)(unsafe.Add(a, _consts[28]))
	W = *(*int32)(unsafe.Add(a, _consts[29]))
	if I&4 == V {
		Z = W
		goto z
	}
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	bb = *(*int32)(unsafe.Add(a, uint32(X+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(X+12)))
	Y = bb + bc
	Z = W + Y<<2 + (Y+3)&-4 + 4
z:
	e = Fn4221(m, Z, (int32(uint32(I)>>14)&1+base.B2i32(I&24 != V))<<3)
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = U
	aa = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = aa + 1
A:
	Fn2197(m, e)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if bd&4 == 0 {
		goto p
	}
	Fn1893(m, e, U)
	a = m.M
p:
	if e != 0 {
		d = e
		goto t
	}
	ab = 20193444
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	if J < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = J + -1
	if J != 1 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	ac = int32(1) << (uint(be) % 32)
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bf == 0 {
		goto B
	}
	if i < 1 {
		goto b
	}
	j = int32(int64(ac) + int64(int32(20193468)))
	ad = i
C:
	k = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if k == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	ai = ad + -1
	if ai != 0 {
		j = j + 8
		ad = ai
		goto C
	}
b:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bg != 3 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bh != 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	if 79 < uint32(ap) {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, _consts[32])) = bi
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37]))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38]))) = ab
D:
	return 0
a:
	goto D
B:
	if i < 1 {
		goto b
	}
	n = int32(int64(ac) + int64(int32(20193472)))
	aj = i
E:
	o = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	if o == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	ao = aj + -1
	if ao != 0 {
		n = n + 12
		aj = ao
		goto E
	}
	goto b
e:
	Fn2365(m, ab)
	a = m.M
	goto a
u:
	if H != 0 {
		goto F
	}
	r = 12
G:
	as = 3
	at = 1
	s = 32 - base.I32_clz(int32(uint32(l0*as+at)>>(uint(at)%32))+-1)
	t = s & 255
	K = base.I32_div_u_s(int32(2)<<(uint(t)%32), as)
	if uint32(l0) < 86 {
		u = t
		L = r
		v = K
		N = s
		goto o
	}
	if 21845 < uint32(l0) {
		au = t
		av = r
		aw = K
		ax = s
		goto x
	}
	u = t + 1
	L = r
	v = K
	N = s
	goto o
v:
	aq = 8
	goto w
F:
	r = 8
	goto G
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = P
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+8))) = P
	ay = b + 20
	if w == P {
		goto H
	}
	base.MemoryFill(m, ay, int32(255), w)
H:
	if O == 0 {
		goto I
	}
	base.MemoryFill(m, int32(int64(ay)+int64(w)), int32(0), O)
I:
	bl = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	if y == bl {
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27]))) = bn + -1
	Fn2197(m, y)
	a = m.M
	c = y
K:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+3836)))
	aX = aW + 4
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	S = c + -8
	*(*int32)(unsafe.Add(a, uint32(aY))) = S
	aZ = c + -4
	bw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY | bw&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aU
	*(*int32)(unsafe.Add(a, uint32(c+24))) = b
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aU
	a0 = aV + 3824
	bx = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bx + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = S
	return c
J:
	az = 20190240
	aA = 0
	Q = *(*int32)(unsafe.Add(a, _consts[28]))
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	if Q&4 == aA {
		aE = aB
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, _consts[30]))
	bo = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = bo + bp
	aE = aB + aD<<2 + (aD+3)&-4 + 4
L:
	f = Fn4221(m, aE, (int32(uint32(Q)>>14)&1+base.B2i32(Q&24 != aA))<<3)
	a = m.M
	if f == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = az
	aF = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < aF {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = aF + 1
M:
	Fn2197(m, f)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if bq&4 == 0 {
		goto q
	}
	Fn1893(m, f, az)
	a = m.M
q:
	if f != 0 {
		c = f
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R + -1
	if R != 1 {
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aG = int32(1) << (uint(br) % 32)
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if bs == 0 {
		goto N
	}
	if z < 1 {
		goto i
	}
	A = int32(int64(aG)+int64(b)) + 24
	aH = z
O:
	B = *(*int32)(unsafe.Add(a, uint32(A+-4)))
	if B == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto j
	}
	Fn2144(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	if C == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto k
	}
	Fn2144(m, C)
	a = m.M
k:
	aM = aH + -1
	if aM != 0 {
		A = A + 8
		aH = aM
		goto O
	}
i:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if bt != 3 {
		goto l
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if bu != 1 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37])))
	if 79 < uint32(aT) {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37]))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38]))) = b
P:
	return 0
h:
	goto P
N:
	if z < 1 {
		goto i
	}
	D = int32(int64(aG)+int64(b)) + 28
	aN = z
Q:
	E = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	if E == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto m
	}
	Fn2144(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto n
	}
	Fn2144(m, F)
	a = m.M
n:
	aS = aN + -1
	if aS != 0 {
		D = D + 12
		aN = aS
		goto Q
	}
	goto i
l:
	Fn2365(m, b)
	a = m.M
	goto h
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, s, ah, t, e, C, u, D, f, E, ai, F, v, G, H, aj int32
	var ak, al, am, I, an, J, g, K, h, ao, L, ap, d, aq, l, N int32
	var ar, O, P, w, n, i, as, Q, R, S, T, j, at, au, av, x int32
	var aw, y, U, V, ax, W, X, z, ay, k, az, b, A, aA, Y, aB int32
	var Z, aC, aD, aE, o, aF, aa, B, ab, p, ac, aG, aH, q, r, ad int32
	var aI, ae, aJ, af, aK, c int32
	_ = as
	ag = m.G0
	s = ag - 16
	m.G0 = s
	if l3 == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = ah + l2
c:
	e = 0
	C = Fn4244(m, l1, l2, e, l3, 20195472, 1, 2, e, e, s+8)
	a = m.M
	if C == e {
		c = e
		goto a
	}
	u = C
	D = t
l:
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if D == 1 {
		goto m
	}
	E = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u+4)))
	F = Fn2163(m, ai)
	a = m.M
	if F < E {
		c = E
		goto a
	}
	v = l0 + 32
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G == 0 {
		goto d
	}
	if F != 0 {
		I = v
		goto e
	}
	J = G
	g = v
	K = 1
n:
	h = 20198636
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if f == ao {
		c = h
		goto a
	}
	L = Fn2165(m, f)
	a = m.M
	if L == -1 {
		goto f
	}
	ap = m.G0
	d = ap - 16
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aq == l {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	w = N
	n = int32(1) << (uint(N) % 32)
p:
	if 28 < uint32(w) {
		goto q
	}
	i = Fn2362(m, int32(4)<<(uint(w)%32))
	a = m.M
	if i != 0 {
		goto r
	}
q:
	as = Fn4137(m)
	a = m.M
	k = -1
b:
	m.G0 = d + 16
	if k < 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	b = *(*int32)(unsafe.Add(a, uint32(az+k<<2)))
	if b != 0 {
		goto s
	}
f:
	A = 0
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if Y == A {
		Z = A
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aB
t:
	if Z != 0 {
		c = A
		goto a
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[39]))
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, aE, aD, f)
	a = m.M
	c = aC
a:
	m.G0 = s + 16
	return c
k:
	if l1 == 0 {
		t = l2
		goto c
	}
	if 2 <= uint32(l2+-1) {
		t = l2
		goto c
	}
	u = l1
	D = l2
	goto l
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	J = an
	g = I
	K = 0
	goto n
d:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[39]))
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, am, al, f)
	a = m.M
	c = ak
	goto a
m:
	H = l0 + 32
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if aj != 0 {
		I = H
		goto e
	}
	goto d
s:
	if K != 0 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if b == o {
		c = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF != b {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	p = aa
g:
	if p == 0 {
		goto w
	}
	ac = 12
	aG = *(*int32)(unsafe.Add(a, uint32(b+ac)))
	*(*int32)(unsafe.Add(a, uint32(p+ac))) = aG
w:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if o != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
y:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = aH + 2
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = b
	c = h
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	z = Fn1781(m, l0, f, L, d+12)
	a = m.M
	if z != -1 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X+16)))
	k = ay
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	P = int32(1) << (uint(O) % 32)
	if ar == P {
		X = l
		goto h
	}
	w = O
	n = P
	goto p
r:
	Q = 1
	if Q < n {
		goto A
	}
	R = Q
B:
	S = R << 2
	if S == 0 {
		goto C
	}
	base.MemoryFill(m, i, int32(0), S)
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if T == 0 {
		goto i
	}
	j = T
D:
	at = *(*int32)(unsafe.Add(a, uint32(j+4)))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	x = Fn1781(m, l0, au, at, d+8)
	a = m.M
	if x != -1 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av+16)))
	y = aw
F:
	if -1 < y {
		goto G
	}
	Fn2365(m, i)
	a = m.M
	k = -1
	goto b
A:
	R = n
	goto B
i:
	V = l0 + 40
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn2365(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = n
	*(*int32)(unsafe.Add(a, uint32(V))) = i
	W = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = W
	X = W
	goto h
E:
	y = x | x>>31
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(i+y<<2))) = j
	U = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if U != 0 {
		j = U
		goto D
	}
	goto i
z:
	k = z | z>>31
	goto b
u:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == q {
		c = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if r == 0 {
		goto H
	}
	ad = 8
	aI = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	*(*int32)(unsafe.Add(a, uint32(r+ad))) = aI
H:
	ae = l0 + 36
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aJ != b {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
j:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	aK = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if q != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = b
K:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = aK + 2
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = b
	c = h
	goto a
v:
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ab == 0 {
		p = B
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = B
	p = B
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = b
	goto y
I:
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if af == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(af+12))) = r
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = b
	goto K
}
func Fn2047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, p, V, q, i, w, r, x, k, W, X, Y, e, Z, aa, ab int32
	var y, ac, ad, f, s, g, ae, af, ag, ah, ai, aj, ak, l, z, A int32
	var al, t, B, am, C, an, ao, ap, aq, ar, as, n, at, au, av, aw int32
	var h, D, E, j, b, F, ax, G, H, I, J, u, K, ay, L, v int32
	var N, az, d, aA, aB, aC, aD, aE, O, P, aF, Q, R, aG, o, aH int32
	var aI, S, T, c int32
	_ = ac
	U = m.G0
	p = U - 16
	m.G0 = p
	if l3 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = V + l2
c:
	i = 0
	w = Fn4244(m, l1, l2, i, l3, 20196860, 1, 2, i, i, p+8)
	a = m.M
	if w == i {
		c = i
		goto a
	}
	r = w
	x = q
g:
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	W = *(*int32)(unsafe.Add(a, uint32(k+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 != 0 {
		goto h
	}
	Y = m.G0
	e = Y - 16
	m.G0 = e
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	if k != 20198636 {
		goto i
	}
	y = 16920033
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17042684
	*(*int32)(unsafe.Add(a, uint32(e))) = 16788975
	ac = Fn4103(m, Z, 16847981, e)
	a = m.M
	m.G0 = e + 16
	c = 0
a:
	m.G0 = p + 16
	return c
f:
	if l1 == 0 {
		q = l2
		goto c
	}
	if 2 <= uint32(l2+-1) {
		q = l2
		goto c
	}
	r = l1
	x = l2
	goto g
h:
	if x == 1 {
		f = 0
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r+4)))
	f = ad
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if s&1 != 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if ae&1 == 0 {
		goto m
	}
l:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ag, 16798968)
	a = m.M
	c = af
	goto a
i:
	aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	y = ab
	goto j
m:
	if s&32 != 0 {
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ai, 16786173)
		a = m.M
		c = ah
		goto a
	}
	if s&10 == 0 {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ak, 16803953)
		a = m.M
		c = aj
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if f != 0 {
		goto n
	}
	z = 1
	if l == z {
		h = z
		goto b
	}
n:
	A = 1
	if l < A {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	t = al
	B = l
o:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == 0 {
		goto p
	}
	C = B + -1
	if C == 0 {
		goto d
	}
	t = t + 4
	B = C
	goto o
b:
	D = l0 + 28
	E = 1
	if uint32(E) < uint32(h) {
		goto q
	}
	j = E
r:
	b = Fn4222(m, 20196468, j*3)
	a = m.M
	if b == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	F = b + 12
	*(*int64)(unsafe.Add(a, uint32(F))) = -4294967296
	ax = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	u = b + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = u
	K = b + -4
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	L = 3
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ay&L
	*(*int32)(unsafe.Add(a, uint32(b+72))) = ax
	v = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+56))) = v
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b+64))) = v + j<<(uint(L)%32)
	*(*int32)(unsafe.Add(a, uint32(b+60))) = v + j<<2
	N = G + 3824
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	if D != 0 {
		goto t
	}
	d = g + 16
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aE
	O = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if O != 0 {
		goto v
	}
	P = 16993976
w:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = P
	aF = *(*int32)(unsafe.Add(a, uint32(d+40)))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = aF
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	R = g + 12
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
s:
	if b != 0 {
		goto y
	}
	c = 0
	goto a
d:
	if f == 0 {
		h = A
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&6 != 0 {
		goto z
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, as, 16924382)
	a = m.M
	c = ar
	goto a
p:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ao, 16845487)
	a = m.M
	c = an
	goto a
z:
	n = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(n < 65) {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, au, 17000867)
		a = m.M
		c = at
		goto a
	}
	if l == 1 {
		h = n
		goto b
	}
	if n == 1 {
		h = n
		goto b
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aw, 16992851)
	a = m.M
	c = av
	goto a
y:
	o = 0
	aH = Fn2048(m, b, k)
	a = m.M
	if aH < o {
		goto e
	}
	if f != 0 {
		goto A
	}
	c = b
	goto a
q:
	j = h
	goto r
t:
	d = D
	goto u
v:
	P = O
	goto w
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		c = o
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		c = o
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = o
	goto a
A:
	aI = Fn2049(m, b, f, h)
	a = m.M
	if aI <= -1 {
		goto e
	}
	c = b
	goto a
}
func Fn2159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, aj, c, d, w, ak, al, am, x, g, an, ao, ap, y, z, aq int32
	var b, ar, j, as, at, au, av, aw, A, ax, B, ay, az, C, aA, n int32
	var D, E, k, o, p, q, F, G, H, r, I, aB, J, s, t, aC int32
	var K, aD, L, aE, N, O, P, f, aF, Q, R, S, T, aG, U, aH int32
	var V, W, X, Y, Z, aI, aa, aJ, aK, aL, aM, u, aN, aO, v, ab int32
	var l, ac, ad, h, ae, af, ag, i, ah, e int32
	_, _, _, _ = al, ap, aw, aA
	ai = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if l0 == ai {
		goto l
	}
	if l1 != 0 {
		goto m
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if w == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ak == 0 {
		goto i
	}
	e = 0
a:
	m.G0 = c + 16
	return e
m:
	y = *(*int32)(unsafe.Add(a, uint32(d+788)))
	if uint32(y) <= uint32(c) {
		goto d
	}
	if uint32(c) < uint32(y+-16384) {
		goto d
	}
	z = 16877871
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if uint32(b) < uint32(ar) {
		goto n
	}
	j = d + 44
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if as != 0 {
		B = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	at = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	au = base.I32_div_s(at-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = Fn4108(m, d, av, 16857192, b+16)
	a = m.M
	A = -1
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + A
	B = A
o:
	m.G0 = b + 112
	if B == 0 {
		goto d
	}
	e = 0
	goto a
i:
	al = 0
	am = m.G0
	x = 16
	g = am - x
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16961052
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1107
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = Fn4108(m, an, ao, 16879944, g)
	a = m.M
	m.G0 = g + x
	e = 0
	goto a
d:
	n = 1
	D = 4
	E = l0 + D
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	o = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	if k == o {
		f = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto p
	}
	q = o
q:
	if q != k {
		goto r
	}
	t = 1
j:
	if t == 0 {
		f = n
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aC+100)))
	if K == 0 {
		f = n
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[41])))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, aD)
	a = m.M
	if L != 20199428 {
		e = L
		goto a
	}
	aE = 0
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < N {
		f = aE
		goto b
	}
	O = 0
	P = N + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = P
	if P != 0 {
		f = O
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	f = O
b:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	Q = *(*int32)(unsafe.Add(a, uint32(aF+100)))
	if Q == 0 {
		goto e
	}
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if R != 20199428 {
		e = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = T
	if T != 0 {
		goto e
	}
	Fn2144(m, 20199428)
	a = m.M
e:
	if f == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aG+100)))
	if U == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[41])))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, aH)
	a = m.M
	if V != 20199428 {
		e = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = X
	if X != 0 {
		goto c
	}
	Fn2144(m, 20199428)
	a = m.M
c:
	switch l2 + -2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	Z = 4
	aI = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	aa = 12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+aa)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+aa)))
	aM = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	u = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = m.G0
	v = aO - 16
	m.G0 = v
	ab = d + 88
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	if l == u {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	h = Fn3064(m, 17045661, c)
	a = m.M
	if h == 0 {
		goto g
	}
	Fn4107(m, d, aN, h)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	m.G0 = v + 16
	e = u
	goto a
n:
	ay = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	az = base.I32_div_s(ay-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	C = b + 32
	aA = Fn12657(m, C, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = s
	goto j
p:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if H < 1 {
		s = G
		goto h
	}
	r = p + 16
	I = H
u:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if aB == k {
		goto v
	}
	J = I + -1
	if J == 0 {
		s = G
		goto h
	}
	r = r + 4
	I = J
	goto u
w:
	s = base.B2i32(k == 20217688)
	goto h
r:
	F = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if F != 0 {
		q = F
		goto q
	}
	goto w
v:
	t = 1
	goto j
k:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
	e = i
	goto a
s:
	if l0 == l1 {
		goto x
	}
	ag = 20150632
y:
	i = ag
	goto k
t:
	if l0 == l1 {
		goto z
	}
	Y = 20150616
A:
	i = Y
	goto k
z:
	Y = 20150632
	goto A
x:
	ag = 20150616
	goto y
}
func Fn2185(m *base.Module, l0 int32) int32 {
	a := m.M
	var aD, t, aE, aF, F, h, G, aG, aH, H, aI, I, z, J, p, K int32
	var aJ, L, N, d, O, aK, P, aL, Q, aM, aN, aO, k, R, aP, aQ int32
	var S, A, aR, q, l, aS, e, u, aT, B, T, aU, aV, aW, U, V int32
	var C, W, aX, aY, i, j, X, Y, n, Z, aa, ab, aZ, a0, a1, r int32
	var o, v, ac, ad, ae, af, s, f, ag, ah, a2, a3, ai, w, aj, ak int32
	var D, al, am, g, an, ao, ap, a4, a5, a6, aq, a7, a8, ar, c, as int32
	var at, x, au, a9, ba, av, bb, bc, aw, ax, bd, be, ay, y, az, aA int32
	var E, aB, aC, b int32
	_, _, _, _, _ = aU, aV, aX, aY, bc
	aD = m.G0
	t = aD - 16
	m.G0 = t
	if l0 != 0 {
		goto v
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	if F == aE {
		goto f
	}
	h = F
w:
	G = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < G {
		goto g
	}
	if G != 1 {
		goto x
	}
	z = h
h:
	if z != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	p = Fn3780(m, J)
	a = m.M
	if p != 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if K == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if aJ == 0 {
		goto d
	}
	b = 0
a:
	m.G0 = t + 16
	return b
e:
	if g != 0 {
		goto z
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if ap == an {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if a4 != 0 {
		ar = an
		goto i
	}
A:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, ao, a6, 16920368)
	a = m.M
	c = a5
j:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, g)
	a = m.M
k:
	x = 0
	if c == x {
		b = x
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if a9&2 != 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(au+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	av = 0
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = Fn4103(m, bb, 17043083, t)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		b = av
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		goto l
	}
	b = av
	goto a
v:
	d = Fn2628(m, l0, 20277972)
	a = m.M
	if d != 0 {
		goto C
	}
	O = 0
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if P == O {
		Q = O
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aL
D:
	if Q == 0 {
		goto E
	}
	b = 0
	goto a
d:
	N = Fn3778(m)
	a = m.M
	if N != 0 {
		g = N
		goto e
	}
	b = 0
	goto a
f:
	z = 0
	goto h
g:
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if I != 0 {
		h = I
		goto w
	}
	goto f
x:
	aG = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aH & -2
	aI = *(*int32)(unsafe.Add(a, uint32(H+120)))
	if uint32(aG) < uint32(H+aI<<1+128) {
		goto g
	}
	z = h
	goto h
y:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
	g = p
	goto e
C:
	aO = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(R+85))))
	if aP&8 == aO {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R+28)))
	S = *(*int32)(unsafe.Add(a, uint32(d+aQ)))
	if S != 0 {
		goto G
	}
F:
	A = 0
	aR = Fn850(m, k, d, A, A, A)
	a = m.M
	j = aR
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	n = 0
	if j == n {
		b = n
		goto a
	}
	if j != 0 {
		goto I
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if ab == Z {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if aZ != 0 {
		s = Z
		goto c
	}
J:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, aa, a1, 16920368)
	a = m.M
	f = a0
n:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto o
	}
	Fn2144(m, j)
	a = m.M
o:
	if f == 0 {
		b = n
		goto a
	}
	if f == 0 {
		goto K
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if a3&2 != 0 {
		goto L
	}
K:
	Fn4147(m, 16960581, 3235)
	a = m.M
	D = -1
p:
	if D != 0 {
		goto M
	}
	b = f
	goto a
E:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aN, 16965387)
	a = m.M
	b = aM
	goto a
G:
	q = 0
	l = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, q, q, q)
	a = m.M
	aS = m.G0
	e = aS - 64
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l != 0 {
		goto N
	}
	if u == 0 {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if aT != 0 {
		i = 0
		goto b
	}
O:
	B = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	if d == B {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aU = Fn4108(m, k, T, 16878702, e+16)
	a = m.M
	i = B
b:
	m.G0 = e + 64
	j = i
	goto H
N:
	if u == 0 {
		i = l
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if aW == 0 {
		i = l
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto q
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto q
	}
	Fn2144(m, l)
	a = m.M
q:
	C = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	if d == C {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = d
	aX = Fn4133(m, k, W, 16797469, e+48)
	a = m.M
	i = C
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	aV = Fn4108(m, k, T, 16878656, e)
	a = m.M
	i = B
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	aY = Fn4133(m, k, W, 16797426, e+32)
	a = m.M
	i = C
	goto b
c:
	f = s
	goto n
I:
	r = 0
	o = Fn1558(m, r)
	a = m.M
	if o == r {
		s = r
		goto c
	}
	v = Fn1575(m, o, j)
	a = m.M
	if v != 0 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		s = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		s = r
		goto c
	}
	Fn2144(m, o)
	a = m.M
	f = 0
	goto n
R:
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		goto r
	}
	Fn2144(m, v)
	a = m.M
r:
	s = o
	goto c
M:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		b = n
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		b = n
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = n
	goto a
L:
	ai = 0
	w = Fn1586(m, f, ai, ai)
	a = m.M
	if w == 0 {
		D = -1
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto s
	}
	Fn2144(m, w)
	a = m.M
s:
	D = 0
	goto p
i:
	c = ar
	goto j
z:
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq == 20190240 {
		goto S
	}
	if aq != 20193232 {
		goto T
	}
S:
	a7 = Fn1835(m, g)
	a = m.M
	c = a7
	goto j
T:
	a8 = Fn583(m, g, 20292876)
	a = m.M
	ar = a8
	goto i
l:
	Fn2144(m, c)
	a = m.M
	b = 0
	goto a
B:
	if c == 0 {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if be&2 != 0 {
		goto V
	}
U:
	Fn4147(m, 16960581, 3235)
	a = m.M
	E = -1
t:
	if E == 0 {
		b = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		b = x
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		b = x
		goto a
	}
	goto l
V:
	ay = 0
	y = Fn1586(m, c, ay, ay)
	a = m.M
	if y == 0 {
		E = -1
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto u
	}
	Fn2144(m, y)
	a = m.M
u:
	E = 0
	goto t
}
func Fn2273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, l, t, O, P, Q, g, u, R, b, d, v, w, x, y int32
	var k, S, h, i, z, A, B, C, D, n, o, j, E, p, F, q int32
	var G, r, H, c, I, J, T, s, K, U, L, V, W, X, Y, N int32
	var Z int32
	e = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+48))) = e
c:
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e+52))) = l
d:
	t = l0 + 4
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if l1 != O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != Q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 512 < uint32(g) {
		goto a
	}
	u = g + 3
	R = *(*int32)(unsafe.Add(a, uint32(f+u&-4+196)))
	if e != 0 {
		goto f
	}
	b = 17113920
g:
	if R == b {
		goto a
	}
	d = int32(uint32(u) >> 2)
	if uint32(g) < 5 {
		j = 0
		goto h
	}
	if 16 < uint32(g) {
		goto i
	}
	y = (d + 1) & 14
j:
	k = l0 + -12
k:
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	h = S + 3
	i = int32(uint32(h) >> 2)
	if 19 < uint32(h) {
		goto l
	}
	z = 1
	if 7 < uint32(h) {
		goto m
	}
	A = z
n:
	n = A
b:
	if uint32(k) <= uint32(f+712) {
		goto o
	}
	if y == n {
		k = k + -12
		goto k
	}
o:
	if uint32(i) < uint32(d) {
		goto p
	}
	o = d
q:
	if uint32(d) < uint32(o) {
		goto a
	}
	j = o
h:
	E = d - j
	p = (E + 1) & 7
	if p == 0 {
		r = j
		goto r
	}
	F = p
	q = j<<2 + f + 196
s:
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	G = F + -1
	if G != 0 {
		F = G
		q = q + 4
		goto s
	}
	r = j + p
r:
	if uint32(E) < 7 {
		goto a
	}
	H = d - r + 1
	c = f + r<<2
t:
	*(*int32)(unsafe.Add(a, uint32(c+224))) = b
	*(*int32)(unsafe.Add(a, uint32(c+220))) = b
	*(*int32)(unsafe.Add(a, uint32(c+216))) = b
	*(*int32)(unsafe.Add(a, uint32(c+212))) = b
	*(*int32)(unsafe.Add(a, uint32(c+208))) = b
	*(*int32)(unsafe.Add(a, uint32(c+204))) = b
	*(*int32)(unsafe.Add(a, uint32(c+200))) = b
	*(*int32)(unsafe.Add(a, uint32(c+196))) = b
	I = H + -8
	if I != 0 {
		H = I
		c = c + 32
		goto t
	}
a:
	J = f + 164
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = T + -1
	*(*int64)(unsafe.Add(a, uint32(l1+48))) = 0
	s = l1 + 14
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if K&1 == 0 {
		N = K
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	L = U + 176
	V = *(*int32)(unsafe.Add(a, uint32(L)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1+12))))
	*(*int32)(unsafe.Add(a, uint32(L))) = V - W*X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = Y
u:
	Z = N & 254
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Z)
	return
f:
	b = e
	goto g
i:
	if uint32(g) < 65 {
		goto v
	}
	v = d
w:
	w = v + -1
	x = base.I32_clz(w)
	y = int32(uint32(w)>>(uint(29-x)%32))&3 - x<<2 + 121
	goto j
v:
	v = (d + 3) & 60
	goto w
l:
	if uint32(h) <= 32771 {
		goto x
	}
	n = 73
	goto b
m:
	A = (i + z) & 14
	goto n
x:
	if uint32(h) < 68 {
		goto y
	}
	B = i
z:
	C = B + -1
	D = base.I32_clz(C)
	n = int32(uint32(C)>>(uint(29-D)%32))&3 - D<<2 + 121
	goto b
y:
	B = (i + 3) & 60
	goto z
p:
	o = i + 1
	goto q
}
func Fn2725(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, b, aK, N, q, r, aL, aM, O, e, P, Q, R, S, T, y int32
	var U, aN, V, aO, c, aP, W, j, s, z, A, aQ, f, B, aR, aS int32
	var aT, X, Y, k, aU, Z, aa, aV, ab, aW, ac, ad, aX, ae, af, ag int32
	var aY, n, ah, ai, aj, t, u, C, ak, al, d, am, v, an, ao, ap int32
	var aq, ar, aZ, g, a0, a1, D, E, F, a2, a3, a4, as, at, a5, G int32
	var a6, au, H, a7, av, w, aw, ax, ay, o, a8, a9, l, p, az, h int32
	var I, aA, ba, bb, bc, J, aB, bd, be, aC, aD, K, x, aE, aF, L int32
	var aG, aH, aI, i int32
	_, _ = aX, ba
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 != aK {
		i = 0
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	if r == N {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = aM + -1
	Fn2197(m, r)
	a = m.M
	e = r
o:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	y = e + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	U = e + -4
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aN&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = P
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = P
	V = Q + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	c = e
p:
	if c != 0 {
		goto q
	}
	i = -1
a:
	m.G0 = b + 16
	return i
q:
	aP = 0
	W = *(*int32)(unsafe.Add(a, _consts[45]))
	if W == aP {
		goto r
	}
	j = W
	s = 20218180
	z = 0
s:
	A = b + 12
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if B == 20193232 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if aR&536870912 != 0 {
		goto d
	}
	aS = Fn2627(m, B, 20193232)
	a = m.M
	if aS != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = -1
i:
	m.G0 = f + 16
	if C < 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak != 0 {
		au = ak
		goto t
	}
	al = 11
	d = Fn2147(m, 20152128)
	a = m.M
	if d != 0 {
		goto u
	}
	g = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(a1)
	D = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if a2&32 != 0 {
		goto v
	}
	if F == 20193232 {
		goto w
	}
	a3 = Fn2627(m, F, 20193232)
	a = m.M
	if a3 == 0 {
		goto x
	}
w:
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a4, 16792923)
	a = m.M
	G = -1
k:
	if G < 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = a6
t:
	H = *(*int32)(unsafe.Add(a, uint32(au+20)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	av = a7 + 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(H+av&255))) = uint8(z)
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if ay != 0 {
		j = ay
		s = s + 28
		z = z + 1
		goto s
	}
r:
	base.MemoryFill(m, int32(20535728), int32(255), int32(1045))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	a8 = Fn1785(m, c, b+8, b+4, b, o)
	a = m.M
	if a8 == 0 {
		goto y
	}
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if p == 0 {
		goto f
	}
	az = 1
	h = p + az
	if p == az {
		aB = 0
		goto A
	}
	I = 0
B:
	aA = l + I
	ba = base.B2i32(h == 0)
	if h == 0 {
		goto C
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1))))
	base.MemoryCopy(m, bb*11+20535728, l, h)
C:
	if h == 0 {
		goto D
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aA+2))))
	base.MemoryCopy(m, bc*11+20535728, l, h)
D:
	J = I + 2
	if p&254 != J {
		I = J
		goto B
	}
	if p&1 == 0 {
		goto f
	}
	aB = J
A:
	if h == 0 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l+aB+1))))
	base.MemoryCopy(m, bd*11+20535728, l, h)
f:
	be = Fn1785(m, c, b+8, b+4, b, 0)
	a = m.M
	if be != 0 {
		goto z
	}
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		i = o
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	K = 0
	if aD == K {
		aI = K
		goto l
	}
	i = K
	goto a
n:
	O = Fn4220(m, 20190240)
	a = m.M
	if O != 0 {
		e = O
		goto o
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto p
l:
	Fn2144(m, c)
	a = m.M
	i = aI
	goto a
b:
	L = -1
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		i = L
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		i = L
		goto a
	}
	aI = L
	goto l
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
	goto b
d:
	aT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aT != 20225472 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if X != -1 {
		ag = X
		goto m
	}
E:
	Y = Fn2165(m, j)
	a = m.M
	if Y != -1 {
		ag = Y
		goto m
	}
	k = Fn4125(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU == Z {
		goto F
	}
	Fn4105(m, k)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = -1
	goto i
m:
	aY = Fn1781(m, c, j, ag, f+12)
	a = m.M
	if aY != -3 {
		goto G
	}
	t = 0
	u = -1
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	C = u
	goto i
F:
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aa != 20193232 {
		goto H
	}
	ac = 17036955
	ad = Z
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	aX = Fn4103(m, ad, ac, f)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
	goto g
H:
	aV = Fn2627(m, aa, 20193232)
	a = m.M
	if aV != 0 {
		goto J
	}
	ab = 17036996
K:
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = ab
	ad = aW
	goto I
J:
	ab = 17036955
	goto K
G:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		ah = 0
		t = ah
		u = ah
		goto h
	}
	ai = 1
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		t = n
		u = ai
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	t = n
	u = ai
	goto h
u:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = am
	v = Fn740(m, am, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+28))) = v
	if v != 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an <= 1073741823 {
		goto M
	}
	g = 0
	goto c
L:
	ap = 16
	aq = v + ap
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aq
	*(*int32)(unsafe.Add(a, uint32(d+ap))) = aq
	ar = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(v+ar)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(d+ar))) = al
	g = d
	goto c
M:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		g = 0
		goto c
	}
	Fn2144(m, d)
	a = m.M
	g = 0
	goto c
v:
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
N:
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
O:
	a5 = Fn1792(m, c, D, E)
	a = m.M
	G = a5
	goto k
x:
	Fn4147(m, 16960634, 2799)
	a = m.M
	G = -1
	goto k
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var s, W, t, u, v, w, x, y, X, z, Y, A, Z, aa, ab, ac int32
	var B, ad, ae, C, D, af, ag, ah, ai, aj, g, h, E, ak, e, b int32
	var al, F, i, G, j, am, H, I, k, J, l, K, d, an, ao, L int32
	var ap, aq, ar, n, f, o, p, N, as, c, O, P, Q, q, at, R int32
	var S, T, U, r, V int32
	_, _, _, _ = Z, ad, ah, ar
	if l0 != 0 {
		goto e
	}
	if l6 == 0 {
		goto a
	}
	s = 127
	W = *(*int32)(unsafe.Add(a, uint32(l8)))
	if W != s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l6+16)))
	if t&64 != 0 {
		y = s
		goto f
	}
	u = 2
	v = int32(uint32(t)>>(uint(u)%32)) & 7
	if v == u {
		goto g
	}
	w = 1114111
h:
	if v == 1 {
		goto i
	}
	x = w
j:
	y = x
f:
	*(*int32)(unsafe.Add(a, uint32(l8))) = y
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	if l6 == 0 {
		goto k
	}
	if l9 != 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = X - l7
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 0
	Z = Fn3043(m, Y, z, l6, A, l7, A)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an - l4
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = ao - l4
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = Fn3043(m, ap, aq, l2, L, l4, 0)
	a = m.M
	if l5 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = n - l5
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if p&32 == 0 {
		goto n
	}
	if p&64 != 0 {
		goto o
	}
	N = 28
p:
	c = o + N
q:
	switch int32(uint32(p)>>2)&7 + -1 {
	default:
	case 1:
		goto r
	case 2:
		goto c
	case 3:
		goto s
	}
	if l5 == 0 {
		goto a
	}
	base.MemoryFill(m, c+f, int32(48), l5)
	return
g:
	w = 65535
	goto h
i:
	x = 255
	goto j
d:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = Fn3043(m, af, D, l2, ag, l4, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai + l4
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj + l4
	if l5 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if h&32 == 0 {
		goto t
	}
	if h&64 != 0 {
		goto u
	}
	E = 28
v:
	e = g + E
w:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(h)>>2)&7 + -1 {
	default:
	case 1:
		goto x
	case 2:
		goto c
	case 3:
		goto y
	}
	if l5 == 0 {
		goto z
	}
	base.MemoryFill(m, e+b, int32(48), l5)
z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = al
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + l5
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = 0
	ad = Fn3043(m, ab, ac, l6, B, l7, B)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ae + l7
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	D = C
	goto d
k:
	if l9 == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = aa
	goto d
t:
	ak = *(*int32)(unsafe.Add(a, uint32(g+28)))
	e = ak
	goto w
u:
	E = 20
	goto v
y:
	I = 2
	k = e + b<<(uint(I)%32)
	J = k + l5<<(uint(I)%32)
	if uint32(J) <= uint32(k) {
		d = b
		goto b
	}
	l = k
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = 48
	K = l + 4
	if uint32(K) < uint32(J) {
		l = K
		goto A
	}
	d = b
	goto b
x:
	F = 1
	i = e + b<<(uint(F)%32)
	G = i + l5<<(uint(F)%32)
	if uint32(G) <= uint32(i) {
		d = b
		goto b
	}
	j = i
B:
	am = 48
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(am)
	H = j + 2
	if uint32(H) < uint32(G) {
		j = H
		goto B
	}
	d = b
	goto b
n:
	as = *(*int32)(unsafe.Add(a, uint32(o+28)))
	c = as
	goto q
o:
	N = 20
	goto p
s:
	S = 2
	T = c + f<<(uint(S)%32)
	U = c + n<<(uint(S)%32)
	if uint32(U) <= uint32(T) {
		goto a
	}
	r = T
C:
	*(*int32)(unsafe.Add(a, uint32(r))) = 48
	V = r + 4
	if uint32(V) < uint32(U) {
		r = V
		goto C
	}
	goto a
r:
	O = 1
	P = c + f<<(uint(O)%32)
	Q = c + n<<(uint(O)%32)
	if uint32(Q) <= uint32(P) {
		goto a
	}
	q = P
D:
	at = 48
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(at)
	R = q + 2
	if uint32(R) < uint32(Q) {
		q = R
		goto D
	}
	goto a
	goto a
}
func Fn3073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, ad, t, g, ae, af, ag, ah, ai, aj, ak, al, h, u, v, i int32
	var b, k, j, l, w, am, x, y, z, an, n, A, o, p, B, ao int32
	var C, D, E, F, G, H, c, d, I, ap, J, aq, K, ar, as, at int32
	var au, av, aw, L, N, ax, q, O, r, s, P, ay, Q, R, S, T int32
	var U, V, e, f, W, az, X, aA, Y, aB, Z, aC, aa, aD, aE, aF int32
	var aG, ab int32
	_, _ = ac, ag
	if l0 == 0 {
		ac = 0
		ad = m.G0
		t = 16
		g = ad - t
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g))) = 16960939
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3305
		ae = *(*int32)(unsafe.Add(a, _consts[4]))
		af = *(*int32)(unsafe.Add(a, _consts[10]))
		ag = Fn4108(m, ae, af, 16879944, g)
		a = m.M
		m.G0 = g + t
		return -1
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&16 != 0 {
		goto c
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	h = Fn3052(m, 16885718)
	a = m.M
	if h == aj {
		goto b
	}
	Fn4107(m, al, ak, h)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	return -1
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 == 0 {
		return i + 1
	}
	if i < l2 {
		goto d
	}
	b = l2
e:
	if l2 < i {
		goto f
	}
	k = i
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = j & 32
	switch int32(uint32(j)>>2)&7 + -1 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	if l == 0 {
		goto j
	}
	if j&64 != 0 {
		goto k
	}
	N = 28
l:
	q = l0 + N
m:
	if b == 0 {
		goto a
	}
	O = b & 7
	if O != 0 {
		goto n
	}
	T = q
	U = l1
	V = b
o:
	if uint32(b) < 8 {
		goto a
	}
	e = T
	f = U
	W = V
p:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	X = 4
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	*(*int32)(unsafe.Add(a, uint32(f+X))) = aA
	Y = 8
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(e+X))))
	*(*int32)(unsafe.Add(a, uint32(f+Y))) = aB
	Z = 12
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	*(*int32)(unsafe.Add(a, uint32(f+Z))) = aC
	aa = 16
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e+Y))))
	*(*int32)(unsafe.Add(a, uint32(f+aa))) = aD
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e+10))))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aE
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(e+Z))))
	*(*int32)(unsafe.Add(a, uint32(f+24))) = aF
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e+14))))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aG
	ab = W + -8
	if ab != 0 {
		e = e + aa
		f = f + 32
		W = ab
		goto p
	}
a:
	return k
d:
	b = i + 1
	goto e
f:
	k = l2
	goto g
h:
	if l == 0 {
		goto q
	}
	if j&64 != 0 {
		goto r
	}
	z = 28
s:
	n = l0 + z
t:
	if b == 0 {
		goto a
	}
	A = b & 7
	if A != 0 {
		goto u
	}
	F = n
	G = l1
	H = b
v:
	if uint32(b) < 8 {
		goto a
	}
	c = F
	d = G
	I = H
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	J = 4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*int32)(unsafe.Add(a, uint32(d+J))) = aq
	K = 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	*(*int32)(unsafe.Add(a, uint32(d+K))) = ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = aw
	L = I + -8
	if L != 0 {
		c = c + K
		d = d + 32
		I = L
		goto w
	}
	goto a
i:
	if l == 0 {
		goto x
	}
	if j&64 != 0 {
		goto y
	}
	w = 28
z:
	x = l0 + w
A:
	y = b << 2
	if y == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, x, y)
	return k
x:
	am = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = am
	goto A
y:
	w = 20
	goto z
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	n = an
	goto t
r:
	z = 20
	goto s
u:
	o = n
	p = l1
	B = A
B:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	C = p + 4
	D = o + 1
	E = B + -1
	if E != 0 {
		o = D
		p = C
		B = E
		goto B
	}
	F = D
	G = C
	H = b & -8
	goto v
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	q = ax
	goto m
k:
	N = 20
	goto l
n:
	r = q
	s = l1
	P = O
C:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	Q = s + 4
	R = r + 2
	S = P + -1
	if S != 0 {
		r = R
		s = Q
		P = S
		goto C
	}
	T = R
	U = Q
	V = b & -8
	goto o
}
func Fn3122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, aa, u, I, ab, l, ac, ad, d, v, ae, af, J, w, n, c int32
	var e, j, f, K, ag, ah, ai, b, aj, ak, o, L, al, x, N, O int32
	var am, an, P, ao, y, Q, R, z, S, p, ap, T, A, B, C, D int32
	var U, V, E, W, q, aq, X, Y, g, h, k, r, s, Z, ar, t int32
	var as, F, G, at, au, H, av int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[15]))
		return aa
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&32 == 0 {
		goto i
	}
	if u&64 != 0 {
		goto j
	}
	I = 28
k:
	l = l0 + I
l:
	if i < 268435456 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = Fn1132(m, ac)
	a = m.M
	return ad
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = ab
	goto l
j:
	I = 20
	goto k
m:
	d = Fn743(m, i<<3, 0)
	a = m.M
	if d == 0 {
		return 0
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if v == 0 {
		J = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(v+20)))
	w = af
o:
	if i < 1 {
		F = w
		goto e
	}
	n = 0
	c = w
	e = n
	j = n
	f = n
	K = n
p:
	switch int32(uint32(u)>>2)&7 + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+j<<2)))
	b = ai
f:
	if K == 0 {
		goto s
	}
	if 126 < uint32(b+-1) {
		y = c
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))))
	if aj == 3 {
		A = c
		B = e
		C = f
		D = b
		goto a
	}
	if e == 0 {
		o = c
		L = f
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f<<(uint(6-e)%32)&63)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ak)
	o = c + 1
	L = 0
t:
	if uint32(b+-47) < 11 {
		goto b
	}
	if uint32(b&95+-65) < 26 {
		goto b
	}
	switch b + -43 {
	case 0, 2:
		goto b
	default:
		x = o
	}
u:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(b)
	N = 1
	O = 0
	g = x + N
	h = O
	k = L
	r = O
	s = N
c:
	Z = j + 1
	if Z != i {
		c = g
		e = h
		j = Z
		f = k
		K = r
		goto p
	}
	if h == 0 {
		t = g
		goto v
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k<<(uint(6-h)%32)&63)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ar)
	t = g + 1
v:
	if s != 0 {
		F = t
		goto e
	}
	as = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(as)
	F = t + 1
e:
	G = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if G == 0 {
		H = d
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if at == 0 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(G+20)))
	H = au
h:
	av = Fn744(m, d, F-H)
	a = m.M
	return av
d:
	w = J
	goto o
n:
	J = v + 16
	goto d
r:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l+j<<1))))
	b = ah
	goto f
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+j))))
	b = ag
	goto f
a:
	U = 16
	V = D + C<<(uint(U)%32)
	E = A
	W = B + U
x:
	q = W + -6
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(q)%32))&63)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aq)
	X = 1
	Y = E + X
	if 5 < uint32(q) {
		E = Y
		W = q
		goto x
	}
	g = Y
	h = q
	k = V
	r = X
	s = 0
	goto c
g:
	if uint32(b) < 65536 {
		A = y
		B = e
		C = f
		D = b
		goto a
	}
	Q = 16
	R = int32(uint32(b)>>10) + 55232 | f<<(uint(Q)%32)
	z = y
	S = e + Q
y:
	p = S + -6
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&63)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ap)
	T = z + 1
	if 5 < uint32(p) {
		z = T
		S = p
		goto y
	}
	A = T
	B = p
	C = R
	D = b&1023 | 56320
	goto a
s:
	if b != 43 {
		goto z
	}
	am = 11563
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(am)
	g = c + 2
	h = e
	k = f
	r = 0
	s = 1
	goto c
b:
	al = 45
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(al)
	x = o + 1
	goto u
z:
	if 126 < uint32(b+-1) {
		goto A
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))))
	if an != 3 {
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
		P = 1
		g = c + P
		h = e
		k = f
		r = 0
		s = P
		goto c
	}
A:
	ao = 43
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ao)
	y = c + 1
	goto g
w:
	H = G + 16
	goto h
}
func Fn3139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, I, b, j, J, ai, c, K, k, l, L, N, O, n, P, Q int32
	var o, p, R, g, S, f, T, U, q, V, r, e, W, d, X, Y int32
	var s, t, aj, ak, u, Z, al, v, am, an, w, h, x, aa, y, z int32
	var A, ao, ap, aq, B, ar, ab, C, D, ac, ad, ae, E, as, at, F int32
	var af, au, G, av, aw, H, ag, ax, ay, i int32
	ah = m.G0
	I = 16
	b = ah - I
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2+I)))
	if j&32 == 0 {
		goto k
	}
	if j&64 != 0 {
		goto l
	}
	J = 28
m:
	c = l2 + J
n:
	if l4 <= l3 {
		goto o
	}
	K = int32(uint32(j)>>2) & 7
	switch K + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	q = 0
	V = l4 - l3
	r = c + l3<<2
r:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(e) < 10 {
		d = 4
		goto a
	}
	if 100 <= uint32(e) {
		goto s
	}
	d = 5
a:
	if d^2147483647 < q {
		goto b
	}
	X = d + q
	Y = V + -1
	if Y != 0 {
		q = X
		V = Y
		r = r + 4
		goto r
	}
	s = X
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if t == 0 {
		u = l0
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aj == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t+20)))
	u = ak
f:
	Z = 0
	al = Fn746(m, l0, s)
	a = m.M
	if al < Z {
		h = Z
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if v == 0 {
		w = l0
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if am == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(v+20)))
	w = an
g:
	h = w + (l1 - u)
u:
	if h == 0 {
		i = h
		goto c
	}
	x = h
	aa = l4 - l3
	y = c + l3<<1
	z = c + l3
	A = c + l3<<2
w:
	switch K + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aq
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	ar = m.G0
	ab = 16
	C = ar - ab
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	D = Fn12661(m, b+5, 11, 16999293, b)
	a = m.M
	m.G0 = C + ab
	if D == 0 {
		goto z
	}
	base.MemoryCopy(m, x, b+5, D)
z:
	ac = x + D
	ad = aa + -1
	if ad != 0 {
		x = ac
		aa = ad
		y = y + 2
		z = z + 1
		A = A + 4
		goto w
	}
	i = ac
c:
	m.G0 = b + 16
	return i
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	c = ai
	goto n
l:
	J = 20
	goto m
b:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ay, 16902128)
	a = m.M
	i = ax
	goto c
o:
	ae = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if E == ae {
		F = l0
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if as == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(E+20)))
	F = at
i:
	af = 0
	au = Fn746(m, l0, ae)
	a = m.M
	if au < af {
		ag = af
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if G == 0 {
		H = l0
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if av == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G+20)))
	H = aw
j:
	ag = H + (l1 - F)
B:
	i = ag
	goto c
q:
	o = 0
	p = c + l3<<1
	R = l4 - l3
D:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 10 <= uint32(g) {
		goto E
	}
	f = 4
d:
	if f^2147483647 < o {
		goto b
	}
	T = f + o
	U = R + -1
	if U != 0 {
		o = T
		p = p + 2
		R = U
		goto D
	}
	s = T
	goto e
p:
	k = 0
	l = c + l3
	L = l4 - l3
F:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(N) < 100 {
		goto G
	}
	O = 6
H:
	if uint32(N) < 10 {
		goto I
	}
	n = O
J:
	if n^2147483647 < k {
		goto b
	}
	P = n + k
	Q = L + -1
	if Q != 0 {
		k = P
		l = l + 1
		L = Q
		goto F
	}
	s = P
	goto e
G:
	O = 5
	goto H
I:
	n = 4
	goto J
E:
	if !(100 <= uint32(g)) {
		f = 5
		goto d
	}
	if !(1000 <= uint32(g)) {
		f = 6
		goto d
	}
	if uint32(g) < 10000 {
		goto K
	}
	S = 8
L:
	f = S
	goto d
K:
	S = 7
	goto L
s:
	if !(1000 <= uint32(e)) {
		d = 6
		goto a
	}
	if !(10000 <= uint32(e)) {
		d = 7
		goto a
	}
	if !(100000 <= uint32(e)) {
		d = 8
		goto a
	}
	if uint32(e) < 1000000 {
		goto M
	}
	W = 10
N:
	d = W
	goto a
M:
	W = 9
	goto N
t:
	u = t + 16
	goto f
v:
	w = v + 16
	goto g
y:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	B = ap
	goto h
x:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	B = ao
	goto h
A:
	F = E + 16
	goto i
C:
	H = G + 16
	goto j
}
func Fn3176(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cu, hW, cv, hX, cw, hY, hZ, cx, aJ, h0, h1, h2, e, cy, h3, cz int32
	var h4, cA, h5, cB, h6, cC, h7, h8, cD, aK, h9, ia, ib, cE, cF, cG int32
	var cH, cI, d, c, ic, h, id, ie, a9, cJ, cK, cL, ig, f, L, x int32
	var F, cM, ih, cN, cO, i, y, N, G, cP, ii, cQ, cR, ij, cS, ik int32
	var cT, cU, il, ba, cV, aL, cW, cX, O, P, im, cY, in, cZ, io, ip int32
	var c0, bb, bc, Q, c1, c2, bd, be, c3, iq, c4, c5, c6, c7, c8, j int32
	var k, ir, c9, is, da, it, db, iu, dc, iv, iw, ix, iy, dd, de, iz int32
	var df, dg, iA, bf, dh, aM, di, dj, R, S, iB, dk, iC, iD, iE, dl int32
	var bg, bh, T, dm, dn, bi, bj, do, iF, dp, dq, dr, ds, dt, l, n int32
	var iG, du, iH, dv, iI, iJ, iK, iL, iM, iN, dw, dx, iO, dy, dz, iP int32
	var dA, dB, dC, aN, dD, dE, U, V, iQ, dF, iR, dG, iS, iT, dH, bk int32
	var dI, bl, bm, bn, iU, dJ, dK, iV, dL, dM, iW, dN, dO, dP, aO, dQ int32
	var dR, W, X, iX, dS, iY, dT, iZ, i0, dU, bo, dV, bp, bq, br, i1 int32
	var dW, dX, i2, dY, dZ, i3, d0, d1, d2, aP, d3, d4, Y, Z, i4, d5 int32
	var i5, i6, i7, d6, bs, d7, bt, bu, bv, i8, d8, d9, i9, ea, eb, ja int32
	var ec, ed, ee, aQ, ef, eg, aa, ab, jb, eh, jc, ei, jd, je, ej, bw int32
	var ek, bx, by, bz, jf, el, em, en, eo, ep, eq, a4, er, es, et, eu int32
	var bA, ev, ac, ew, bB, ex, ey, ez, bC, aR, a5, a6, a7, ad, jg, jh int32
	var ji, g, jj, eA, eB, jk, jl, bD, jm, jn, jo, jp, b, E, z, H int32
	var eC, jq, eD, eE, A, B, ae, I, eF, jr, eG, eH, eI, js, eJ, jt int32
	var eK, eL, eM, ju, bE, eN, aS, eO, eP, af, ag, jv, eQ, jw, eR, jx int32
	var jy, eS, bF, bG, ah, eT, eU, bH, bI, eV, jz, eW, eX, eY, eZ, e0 int32
	var o, p, jA, e1, jB, e2, jC, e3, jD, e4, jE, jF, jG, jH, e5, e6 int32
	var jI, e7, e8, e9, jJ, bJ, fa, aT, fb, fc, ai, aj, jK, fd, jL, jM int32
	var jN, fe, bK, bL, ak, ff, fg, bM, bN, fh, jO, fi, fj, fk, fl, fm int32
	var q, r, jP, fn, jQ, fo, jR, jS, jT, jU, jV, jW, fp, fq, jX, fr int32
	var fs, ft, jY, fu, fv, fw, aU, fx, fy, al, am, jZ, fz, j0, fA, j1 int32
	var j2, fB, bO, fC, bP, bQ, bR, j3, fD, fE, j4, fF, fG, j5, fH, fI int32
	var fJ, aV, fK, fL, an, ao, j6, fM, j7, fN, j8, j9, fO, bS, fP, bT int32
	var bU, bV, ka, fQ, fR, kb, fS, fT, kc, fU, fV, fW, aW, fX, fY, ap int32
	var aq, kd, fZ, ke, kf, kg, f0, bW, f1, bX, bY, bZ, kh, f2, f3, ki int32
	var f4, f5, f6, kj, f7, f8, f9, aX, ga, gb, ar, as, kk, gc, kl, gd int32
	var km, kn, ge, b0, gf, b1, b2, b3, ko, gg, at, C, J, gh, kp, gi int32
	var gj, s, D, au, K, gk, kq, gl, gm, kr, gn, ks, gp, gq, kt, b4 int32
	var gr, aY, gs, gt, av, aw, ku, gu, kv, gv, kw, kx, gw, b5, b6, ax int32
	var gx, gy, b7, b8, gz, ky, gA, gB, gC, gD, gE, t, u, kz, gF, kA int32
	var gG, kB, gH, kC, gI, kD, kE, kF, kG, gJ, gK, kH, gL, gM, kI, b9 int32
	var gN, aZ, gO, gP, ay, az, kJ, gQ, kK, kL, kM, gR, ca, cb, aA, gS int32
	var gT, cc, cd, gU, kN, gV, gW, gX, gY, gZ, v, w, kO, g0, kP, g1 int32
	var kQ, kR, kS, kT, kU, kV, g2, g3, kW, g4, g5, kX, g6, g7, g8, a0 int32
	var g9, ha, aB, aC, kY, hb, kZ, hc, k0, k1, hd, ce, he, cf, cg, ch int32
	var k2, hf, hg, k3, hh, hi, k4, hj, hk, hl, a1, hm, hn, aD, aE, k5 int32
	var ho, k6, hp, k7, k8, hq, ci, hr, cj, ck, cl, k9, hs, ht, la, hu int32
	var hv, lb, hw, hx, hy, a2, hz, hA, aF, aG, lc, hB, ld, le, lf, hC int32
	var cm, hD, cn, co, cp, lg, hE, hF, lh, hG, hH, li, hI, hJ, hK, a3 int32
	var hL, hM, aH, aI, lj, hN, lk, hO, ll, lm, hP, cq, hQ, cr, cs, ct int32
	var ln, hR, hS, hT, a8, hU, hV int32
	_, _, _, _, _, _, _ = hY, h2, h7, ib, ij, js, kr
	if l0 != 0 {
		goto D
	}
	cu = 0
	hW = *(*int32)(unsafe.Add(a, _consts[4]))
	cv = *(*int32)(unsafe.Add(a, uint32(hW+88)))
	if cv == cu {
		cw = cu
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = hX
E:
	if cw == 0 {
		hY = 0
		hZ = m.G0
		cx = 16
		aJ = hZ - cx
		m.G0 = aJ
		*(*int32)(unsafe.Add(a, uint32(aJ))) = 16960939
		*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 11416
		h0 = *(*int32)(unsafe.Add(a, _consts[4]))
		h1 = *(*int32)(unsafe.Add(a, _consts[10]))
		h2 = Fn4108(m, h0, h1, 16879944, aJ)
		a = m.M
		m.G0 = aJ + cx
		return
	}
f:
	return
D:
	if l1 == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+87))))
	if h3&16 == 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(cz+87))))
	if h4&16 != 0 {
		goto F
	}
g:
	cA = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[4]))
	cB = *(*int32)(unsafe.Add(a, uint32(h5+88)))
	if cB == cA {
		cC = cA
		goto G
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	cC = h6
G:
	if cC == 0 {
		h7 = 0
		h8 = m.G0
		cD = 16
		aK = h8 - cD
		m.G0 = aK
		*(*int32)(unsafe.Add(a, uint32(aK))) = 16960939
		*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 11423
		h9 = *(*int32)(unsafe.Add(a, _consts[4]))
		ia = *(*int32)(unsafe.Add(a, _consts[10]))
		ib = Fn4108(m, h9, ia, 16879944, aK)
		a = m.M
		m.G0 = aK + cD
	}
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a8 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hU {
		goto f
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hV
	if hV != 0 {
		goto f
	}
	Fn2144(m, a8)
	a = m.M
	return
F:
	cE = 20275416
	if e != cE {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < cF {
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, _consts[48])) = cG
	if cG != 0 {
		goto j
	}
	Fn2144(m, 20275416)
	a = m.M
j:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cH {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cH + 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
H:
	if l1 == cE {
		goto f
	}
	cI = 8
	d = *(*int32)(unsafe.Add(a, uint32(e+cI)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+cI)))
	if !(d <= c^2147483647) {
		ic = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, ic, 16803190)
		a = m.M
		goto h
	}
	h = c + d
	if cy != 20225472 {
		goto e
	}
	id = *(*int32)(unsafe.Add(a, uint32(e)))
	if id != 1 {
		goto e
	}
	ie = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ie != -1 {
		goto e
	}
	if cz != 20225472 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if a9&3 != 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	cK = 2
	cL = 7
	if uint32(int32(uint32(a9)>>(uint(cK)%32))&cL) < uint32(int32(uint32(cJ)>>(uint(cK)%32))&cL) {
		goto e
	}
	if cJ&64 != 0 {
		goto J
	}
	if a9&64 != 0 {
		goto e
	}
J:
	ig = Fn3046(m, l0, h)
	a = m.M
	if ig != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 0
	if c == L {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	F = x & 32
	if F == 0 {
		goto K
	}
	if x&64 != 0 {
		goto L
	}
	cM = 28
M:
	cN = l1 + cM
N:
	cO = 7
	i = int32(uint32(x)>>2) & cO
	y = *(*int32)(unsafe.Add(a, uint32(f+16)))
	N = int32(uint32(y)>>2) & cO
	G = y & 32
	if G == 0 {
		goto O
	}
	if y&64 != 0 {
		goto P
	}
	cP = 28
Q:
	cQ = f + cP
R:
	if i != N {
		goto S
	}
	cR = i * c
	if cR == 0 {
		goto k
	}
	base.MemoryCopy(m, cQ+i*d, cN+i*L, cR)
k:
	return
e:
	em = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if em&64 != 0 {
		a4 = 127
		goto T
	}
	en = 2
	eo = int32(uint32(em)>>(uint(en)%32)) & 7
	if eo == en {
		goto U
	}
	ep = 1114111
V:
	if eo == 1 {
		goto W
	}
	eq = ep
X:
	a4 = eq
T:
	er = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if er&64 != 0 {
		ac = a4
		goto Y
	}
	es = 2
	et = int32(uint32(er)>>(uint(es)%32)) & 7
	if et == es {
		goto Z
	}
	eu = 1114111
aa:
	if et == 1 {
		goto ab
	}
	bA = eu
ac:
	if uint32(bA) < uint32(a4) {
		goto ad
	}
	ev = bA
ae:
	ac = ev
Y:
	if h != 0 {
		goto af
	}
	b = 20275416
d:
	if b == 0 {
		goto h
	}
	E = 0
	if d == E {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	H = z & 32
	if H == 0 {
		goto ag
	}
	if z&64 != 0 {
		goto ah
	}
	eC = 28
ai:
	eD = e + eC
aj:
	eE = 7
	A = int32(uint32(z)>>2) & eE
	B = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ae = int32(uint32(B)>>2) & eE
	I = B & 32
	if I == 0 {
		goto ak
	}
	if B&64 != 0 {
		goto al
	}
	eF = 28
am:
	eG = b + eF
an:
	if A != ae {
		goto ao
	}
	eH = A * d
	if eH == 0 {
		goto l
	}
	eI = A * E
	base.MemoryCopy(m, eG+eI, eD+eI, eH)
l:
	at = 0
	if c == at {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	J = C & 32
	if J == 0 {
		goto ap
	}
	if C&64 != 0 {
		goto aq
	}
	gh = 28
ar:
	gi = l1 + gh
as:
	gj = 7
	s = int32(uint32(C)>>2) & gj
	D = *(*int32)(unsafe.Add(a, uint32(b+16)))
	au = int32(uint32(D)>>2) & gj
	K = D & 32
	if K == 0 {
		goto at
	}
	if D&64 != 0 {
		goto au
	}
	gk = 28
av:
	gl = b + gk
aw:
	if s != au {
		goto ax
	}
	gm = s * c
	if gm == 0 {
		goto m
	}
	base.MemoryCopy(m, gl+s*d, gi+s*at, gm)
m:
	hS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hS {
		goto n
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hT
	if hT != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto f
a:
	goto k
K:
	ih = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cN = ih
	goto N
L:
	cM = 20
	goto M
O:
	ii = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cQ = ii
	goto R
P:
	cP = 20
	goto Q
S:
	ij = base.B2i32(i != 1)
	if i != 1 {
		goto o
	}
	if N != 2 {
		goto o
	}
	if G == 0 {
		goto ay
	}
	if y&64 != 0 {
		goto az
	}
	cS = 28
aA:
	cT = f + cS
aB:
	if F == 0 {
		goto aC
	}
	if x&64 != 0 {
		goto aD
	}
	cU = 28
aE:
	ba = l1 + cU
aF:
	cV = cT + d<<1
	aL = ba + L
	cW = aL + c
	cX = aL + c&-4
	if uint32(cX) <= uint32(aL) {
		bc = cV
		Q = aL
		goto aG
	}
	O = cV
	P = aL
aH:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(im)
	cY = 2
	in = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	*(*uint16)(unsafe.Add(a, uint32(O+cY))) = uint16(in)
	cZ = 4
	io = int32(*(*uint8)(unsafe.Add(a, uint32(P+cY))))
	*(*uint16)(unsafe.Add(a, uint32(O+cZ))) = uint16(io)
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	*(*uint16)(unsafe.Add(a, uint32(O+6))) = uint16(ip)
	c0 = O + 8
	bb = P + cZ
	if uint32(bb) < uint32(cX) {
		O = c0
		P = bb
		goto aH
	}
	bc = c0
	Q = bb
aG:
	if uint32(cW) <= uint32(Q) {
		goto a
	}
	c1 = c + L + ba
	c2 = (c1 - Q) & 7
	if c2 != 0 {
		goto aI
	}
	c7 = Q
	c8 = bc
aJ:
	if 4294967288 < uint32(Q-c1) {
		goto a
	}
	j = c7
	k = c8
aK:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ir)
	c9 = 2
	is = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	*(*uint16)(unsafe.Add(a, uint32(k+c9))) = uint16(is)
	da = 4
	it = int32(*(*uint8)(unsafe.Add(a, uint32(j+c9))))
	*(*uint16)(unsafe.Add(a, uint32(k+da))) = uint16(it)
	db = 6
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	*(*uint16)(unsafe.Add(a, uint32(k+db))) = uint16(iu)
	dc = 8
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(j+da))))
	*(*uint16)(unsafe.Add(a, uint32(k+dc))) = uint16(iv)
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*uint16)(unsafe.Add(a, uint32(k+10))) = uint16(iw)
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(j+db))))
	*(*uint16)(unsafe.Add(a, uint32(k+12))) = uint16(ix)
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*uint16)(unsafe.Add(a, uint32(k+14))) = uint16(iy)
	dd = j + dc
	if uint32(dd) < uint32(cW) {
		j = dd
		k = k + 16
		goto aK
	}
	goto a
o:
	if i != 1 {
		goto p
	}
	if N != 4 {
		goto p
	}
	if G == 0 {
		goto aL
	}
	if y&64 != 0 {
		goto aM
	}
	de = 28
aN:
	df = f + de
aO:
	if F == 0 {
		goto aP
	}
	if x&64 != 0 {
		goto aQ
	}
	dg = 28
aR:
	bf = l1 + dg
aS:
	dh = df + d<<2
	aM = bf + L
	di = aM + c
	dj = aM + c&-4
	if uint32(dj) <= uint32(aM) {
		bh = dh
		T = aM
		goto aT
	}
	R = dh
	S = aM
aU:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*int32)(unsafe.Add(a, uint32(R))) = iB
	dk = 4
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	*(*int32)(unsafe.Add(a, uint32(R+dk))) = iC
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = iD
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	*(*int32)(unsafe.Add(a, uint32(R+12))) = iE
	dl = R + 16
	bg = S + dk
	if uint32(bg) < uint32(dj) {
		R = dl
		S = bg
		goto aU
	}
	bh = dl
	T = bg
aT:
	if uint32(di) <= uint32(T) {
		goto a
	}
	dm = c + L + bf
	dn = (dm - T) & 7
	if dn != 0 {
		goto aV
	}
	ds = T
	dt = bh
aW:
	if 4294967288 < uint32(T-dm) {
		goto a
	}
	l = ds
	n = dt
aX:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(n))) = iG
	du = 4
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	*(*int32)(unsafe.Add(a, uint32(n+du))) = iH
	dv = 8
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	*(*int32)(unsafe.Add(a, uint32(n+dv))) = iI
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l+du))))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = iK
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	*(*int32)(unsafe.Add(a, uint32(n+24))) = iM
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*int32)(unsafe.Add(a, uint32(n+28))) = iN
	dw = l + dv
	if uint32(dw) < uint32(di) {
		l = dw
		n = n + 32
		goto aX
	}
	goto a
ay:
	ik = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cT = ik
	goto aB
az:
	cS = 20
	goto aA
aC:
	il = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ba = il
	goto aF
aD:
	cU = 20
	goto aE
aI:
	bd = Q
	be = bc
	c3 = c2
aY:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(iq)
	c4 = be + 2
	c5 = bd + 1
	c6 = c3 + -1
	if c6 != 0 {
		bd = c5
		be = c4
		c3 = c6
		goto aY
	}
	c7 = c5
	c8 = c4
	goto aJ
p:
	if i != 2 {
		goto q
	}
	if N != 4 {
		goto q
	}
	if G == 0 {
		goto aZ
	}
	if y&64 != 0 {
		goto a0
	}
	dx = 28
a1:
	dy = f + dx
a2:
	if F == 0 {
		goto a3
	}
	if x&64 != 0 {
		goto a4
	}
	dz = 28
a5:
	dA = l1 + dz
a6:
	dB = dy + d<<2
	dC = 1
	aN = dA + 0
	dD = aN + c<<(uint(dC)%32)
	dE = aN + c&2147483644<<(uint(dC)%32)
	if uint32(dE) <= uint32(aN) {
		dI = dB
		bl = aN
		goto a7
	}
	U = dB
	V = aN
a8:
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*int32)(unsafe.Add(a, uint32(U))) = iQ
	dF = 4
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(V+2))))
	*(*int32)(unsafe.Add(a, uint32(U+dF))) = iR
	dG = 8
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(V+dF))))
	*(*int32)(unsafe.Add(a, uint32(U+dG))) = iS
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(V+6))))
	*(*int32)(unsafe.Add(a, uint32(U+12))) = iT
	dH = U + 16
	bk = V + dG
	if uint32(bk) < uint32(dE) {
		U = dH
		V = bk
		goto a8
	}
	dI = dH
	bl = bk
a7:
	if uint32(dD) <= uint32(bl) {
		goto a
	}
	bm = dI
	bn = bl
a9:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	*(*int32)(unsafe.Add(a, uint32(bm))) = iU
	dJ = bn + 2
	if uint32(dJ) < uint32(dD) {
		bm = bm + 4
		bn = dJ
		goto a9
	}
	goto a
aL:
	iz = *(*int32)(unsafe.Add(a, uint32(f+28)))
	df = iz
	goto aO
aM:
	de = 20
	goto aN
aP:
	iA = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bf = iA
	goto aS
aQ:
	dg = 20
	goto aR
aV:
	bi = T
	bj = bh
	do = dn
ba:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*int32)(unsafe.Add(a, uint32(bj))) = iF
	dp = bj + 4
	dq = bi + 1
	dr = do + -1
	if dr != 0 {
		bi = dq
		bj = dp
		do = dr
		goto ba
	}
	ds = dq
	dt = dp
	goto aW
q:
	if i != 2 {
		goto r
	}
	if N != 1 {
		goto r
	}
	if G == 0 {
		goto bb
	}
	if y&64 != 0 {
		goto bc
	}
	dK = 28
bd:
	dL = f + dK
be:
	if F == 0 {
		goto bf
	}
	if x&64 != 0 {
		goto bg
	}
	dM = 28
bh:
	dN = l1 + dM
bi:
	dO = dL + d
	dP = 1
	aO = dN + 0
	dQ = aO + c<<(uint(dP)%32)
	dR = aO + c&2147483644<<(uint(dP)%32)
	if uint32(dR) <= uint32(aO) {
		dV = dO
		bp = aO
		goto bj
	}
	W = dO
	X = aO
bk:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(iX)
	dS = 2
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(X+dS))))
	*(*uint8)(unsafe.Add(a, uint32(W+1))) = uint8(iY)
	dT = 4
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(X+dT))))
	*(*uint8)(unsafe.Add(a, uint32(W+dS))) = uint8(iZ)
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(X+6))))
	*(*uint8)(unsafe.Add(a, uint32(W+3))) = uint8(i0)
	dU = W + dT
	bo = X + 8
	if uint32(bo) < uint32(dR) {
		W = dU
		X = bo
		goto bk
	}
	dV = dU
	bp = bo
bj:
	if uint32(dQ) <= uint32(bp) {
		goto a
	}
	bq = dV
	br = bp
bl:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(i1)
	dW = br + 2
	if uint32(dW) < uint32(dQ) {
		bq = bq + 1
		br = dW
		goto bl
	}
	goto a
aZ:
	iO = *(*int32)(unsafe.Add(a, uint32(f+28)))
	dy = iO
	goto a2
a0:
	dx = 20
	goto a1
a3:
	iP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	dA = iP
	goto a6
a4:
	dz = 20
	goto a5
r:
	if i != 4 {
		goto s
	}
	if N != 1 {
		goto s
	}
	if G == 0 {
		goto bm
	}
	if y&64 != 0 {
		goto bn
	}
	dX = 28
bo:
	dY = f + dX
bp:
	if F == 0 {
		goto bq
	}
	if x&64 != 0 {
		goto br
	}
	dZ = 28
bs:
	d0 = l1 + dZ
bt:
	d1 = dY + d
	d2 = 2
	aP = d0 + 0
	d3 = aP + c<<(uint(d2)%32)
	d4 = aP + c&1073741820<<(uint(d2)%32)
	if uint32(d4) <= uint32(aP) {
		d7 = d1
		bt = aP
		goto bu
	}
	Y = d1
	Z = aP
bv:
	i4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(i4)
	d5 = 4
	i5 = *(*int32)(unsafe.Add(a, uint32(Z+d5)))
	*(*uint8)(unsafe.Add(a, uint32(Y+1))) = uint8(i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	*(*uint8)(unsafe.Add(a, uint32(Y+2))) = uint8(i6)
	i7 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*uint8)(unsafe.Add(a, uint32(Y+3))) = uint8(i7)
	d6 = Y + d5
	bs = Z + 16
	if uint32(bs) < uint32(d4) {
		Y = d6
		Z = bs
		goto bv
	}
	d7 = d6
	bt = bs
bu:
	if uint32(d3) <= uint32(bt) {
		goto a
	}
	bu = d7
	bv = bt
bw:
	i8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(i8)
	d8 = bv + 4
	if uint32(d8) < uint32(d3) {
		bu = bu + 1
		bv = d8
		goto bw
	}
	goto a
bb:
	iV = *(*int32)(unsafe.Add(a, uint32(f+28)))
	dL = iV
	goto be
bc:
	dK = 20
	goto bd
bf:
	iW = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	dN = iW
	goto bi
bg:
	dM = 20
	goto bh
s:
	if G == 0 {
		goto bx
	}
	if y&64 != 0 {
		goto by
	}
	d9 = 28
bz:
	ea = f + d9
bA:
	if F == 0 {
		goto bB
	}
	if x&64 != 0 {
		goto bC
	}
	eb = 28
bD:
	ec = l1 + eb
bE:
	ed = ea + d<<1
	ee = 2
	aQ = ec + 0
	ef = aQ + c<<(uint(ee)%32)
	eg = aQ + c&1073741820<<(uint(ee)%32)
	if uint32(eg) <= uint32(aQ) {
		ek = ed
		bx = aQ
		goto bF
	}
	aa = ed
	ab = aQ
bG:
	jb = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(jb)
	eh = 4
	jc = *(*int32)(unsafe.Add(a, uint32(ab+eh)))
	*(*uint16)(unsafe.Add(a, uint32(aa+2))) = uint16(jc)
	ei = 8
	jd = *(*int32)(unsafe.Add(a, uint32(ab+ei)))
	*(*uint16)(unsafe.Add(a, uint32(aa+eh))) = uint16(jd)
	je = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*uint16)(unsafe.Add(a, uint32(aa+6))) = uint16(je)
	ej = aa + ei
	bw = ab + 16
	if uint32(bw) < uint32(eg) {
		aa = ej
		ab = bw
		goto bG
	}
	ek = ej
	bx = bw
bF:
	if uint32(ef) <= uint32(bx) {
		goto a
	}
	by = ek
	bz = bx
bH:
	jf = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(jf)
	el = bz + 4
	if uint32(el) < uint32(ef) {
		by = by + 2
		bz = el
		goto bH
	}
	goto a
bm:
	i2 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	dY = i2
	goto bp
bn:
	dX = 20
	goto bo
bq:
	i3 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	d0 = i3
	goto bt
br:
	dZ = 20
	goto bs
bx:
	i9 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ea = i9
	goto bA
by:
	d9 = 20
	goto bz
bB:
	ja = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ec = ja
	goto bE
bC:
	eb = 20
	goto bD
U:
	ep = 65535
	goto V
W:
	eq = 255
	goto X
Z:
	eu = 65535
	goto aa
ab:
	bA = 255
	goto ac
ad:
	ev = a4
	goto ae
af:
	if 128 <= uint32(ac) {
		goto bI
	}
	ew = 1
	aR = 20
	a5 = ew
	a6 = 0
	a7 = 64
	ad = ew
i:
	if -1 < h {
		goto bJ
	}
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, jh, 16786371)
	a = m.M
	b = jg
	goto d
bK:
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, jp, 16786321)
	a = m.M
	b = jo
	goto d
bI:
	bB = 28
	if !(256 <= uint32(ac)) {
		ex = 1
		ey = 0
		aR = bB
		a5 = ex
		a6 = ey
		a7 = ey
		ad = ex
		goto i
	}
	if !(65536 <= uint32(ac)) {
		ez = 0
		aR = bB
		a5 = ez
		a6 = 1
		a7 = ez
		ad = 2
		goto i
	}
	if 1114112 <= uint32(ac) {
		goto bK
	}
	bC = 0
	aR = bB
	a5 = bC
	a6 = bC
	a7 = bC
	ad = 4
	goto i
bJ:
	if !(uint32(h) < uint32(int32(uint32(aR^2147483647)>>(uint(base.I32_ctz(ad))%32)))) {
		ji = Fn4137(m)
		a = m.M
		b = ji
		goto d
	}
	g = Fn2372(m, aR+ad*(h+1))
	a = m.M
	if g == 0 {
		jj = Fn4137(m)
		a = m.M
		b = jj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20225472
	eA = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < eA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = eA + 1
bL:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = h
	eB = g + 16
	jk = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = jk&-256 | ad<<2 | a7 | 32
	if !(127 < uint32(ac)) {
		jl = 0
		*(*uint8)(unsafe.Add(a, uint32(g+20+h))) = uint8(jl)
		b = g
		goto d
	}
	bD = g + 28
	if a5 != 0 {
		jm = 0
		*(*uint8)(unsafe.Add(a, uint32(bD+h))) = uint8(jm)
		*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
		b = g
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
	if a6 != 0 {
		jn = 0
		*(*uint16)(unsafe.Add(a, uint32(bD+h<<1))) = uint16(jn)
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bD+h<<2))) = 0
	b = g
	goto d
b:
	goto l
ag:
	jq = *(*int32)(unsafe.Add(a, uint32(e+28)))
	eD = jq
	goto aj
ah:
	eC = 20
	goto ai
ak:
	jr = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eG = jr
	goto an
al:
	eF = 20
	goto am
ao:
	js = base.B2i32(A != 1)
	if A != 1 {
		goto t
	}
	if ae != 2 {
		goto t
	}
	if I == 0 {
		goto bM
	}
	if B&64 != 0 {
		goto bN
	}
	eJ = 28
bO:
	eK = b + eJ
bP:
	eL = 0
	if H == eL {
		goto bQ
	}
	if z&64 != 0 {
		goto bR
	}
	eM = 28
bS:
	bE = e + eM
bT:
	eN = eK + eL
	aS = bE + E
	eO = aS + d
	eP = aS + d&-4
	if uint32(eP) <= uint32(aS) {
		bG = eN
		ah = aS
		goto bU
	}
	af = eN
	ag = aS
bV:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(jv)
	eQ = 2
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	*(*uint16)(unsafe.Add(a, uint32(af+eQ))) = uint16(jw)
	eR = 4
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(ag+eQ))))
	*(*uint16)(unsafe.Add(a, uint32(af+eR))) = uint16(jx)
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	*(*uint16)(unsafe.Add(a, uint32(af+6))) = uint16(jy)
	eS = af + 8
	bF = ag + eR
	if uint32(bF) < uint32(eP) {
		af = eS
		ag = bF
		goto bV
	}
	bG = eS
	ah = bF
bU:
	if uint32(eO) <= uint32(ah) {
		goto b
	}
	eT = d + E + bE
	eU = (eT - ah) & 7
	if eU != 0 {
		goto bW
	}
	eZ = ah
	e0 = bG
bX:
	if 4294967288 < uint32(ah-eT) {
		goto b
	}
	o = eZ
	p = e0
bY:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(jA)
	e1 = 2
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*uint16)(unsafe.Add(a, uint32(p+e1))) = uint16(jB)
	e2 = 4
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(o+e1))))
	*(*uint16)(unsafe.Add(a, uint32(p+e2))) = uint16(jC)
	e3 = 6
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*uint16)(unsafe.Add(a, uint32(p+e3))) = uint16(jD)
	e4 = 8
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(o+e2))))
	*(*uint16)(unsafe.Add(a, uint32(p+e4))) = uint16(jE)
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(p+10))) = uint16(jF)
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(o+e3))))
	*(*uint16)(unsafe.Add(a, uint32(p+12))) = uint16(jG)
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(p+14))) = uint16(jH)
	e5 = o + e4
	if uint32(e5) < uint32(eO) {
		o = e5
		p = p + 16
		goto bY
	}
	goto b
t:
	if A != 1 {
		goto u
	}
	if ae != 4 {
		goto u
	}
	if I == 0 {
		goto bZ
	}
	if B&64 != 0 {
		goto b0
	}
	e6 = 28
b1:
	e7 = b + e6
b2:
	e8 = 0
	if H == e8 {
		goto b3
	}
	if z&64 != 0 {
		goto b4
	}
	e9 = 28
b5:
	bJ = e + e9
b6:
	fa = e7 + e8
	aT = bJ + E
	fb = aT + d
	fc = aT + d&-4
	if uint32(fc) <= uint32(aT) {
		bL = fa
		ak = aT
		goto b7
	}
	ai = fa
	aj = aT
b8:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*int32)(unsafe.Add(a, uint32(ai))) = jK
	fd = 4
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	*(*int32)(unsafe.Add(a, uint32(ai+fd))) = jL
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = jM
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aj+3))))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = jN
	fe = ai + 16
	bK = aj + fd
	if uint32(bK) < uint32(fc) {
		ai = fe
		aj = bK
		goto b8
	}
	bL = fe
	ak = bK
b7:
	if uint32(fb) <= uint32(ak) {
		goto b
	}
	ff = d + E + bJ
	fg = (ff - ak) & 7
	if fg != 0 {
		goto b9
	}
	fl = ak
	fm = bL
ca:
	if 4294967288 < uint32(ak-ff) {
		goto b
	}
	q = fl
	r = fm
cb:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*int32)(unsafe.Add(a, uint32(r))) = jP
	fn = 4
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	*(*int32)(unsafe.Add(a, uint32(r+fn))) = jQ
	fo = 8
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	*(*int32)(unsafe.Add(a, uint32(r+fo))) = jR
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = jS
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(q+fn))))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = jT
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*int32)(unsafe.Add(a, uint32(r+20))) = jU
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	*(*int32)(unsafe.Add(a, uint32(r+24))) = jV
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*int32)(unsafe.Add(a, uint32(r+28))) = jW
	fp = q + fo
	if uint32(fp) < uint32(fb) {
		q = fp
		r = r + 32
		goto cb
	}
	goto b
bM:
	jt = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eK = jt
	goto bP
bN:
	eJ = 20
	goto bO
bQ:
	ju = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bE = ju
	goto bT
bR:
	eM = 20
	goto bS
bW:
	bH = ah
	bI = bG
	eV = eU
cc:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(jz)
	eW = bI + 2
	eX = bH + 1
	eY = eV + -1
	if eY != 0 {
		bH = eX
		bI = eW
		eV = eY
		goto cc
	}
	eZ = eX
	e0 = eW
	goto bX
u:
	if A != 2 {
		goto v
	}
	if ae != 4 {
		goto v
	}
	if I == 0 {
		goto cd
	}
	if B&64 != 0 {
		goto ce
	}
	fq = 28
cf:
	fr = b + fq
cg:
	fs = 0
	if H == fs {
		goto ch
	}
	if z&64 != 0 {
		goto ci
	}
	ft = 28
cj:
	fu = e + ft
ck:
	fv = fr + fs
	fw = 1
	aU = fu + 0
	fx = aU + d<<(uint(fw)%32)
	fy = aU + d&2147483644<<(uint(fw)%32)
	if uint32(fy) <= uint32(aU) {
		fC = fv
		bP = aU
		goto cl
	}
	al = fv
	am = aU
cm:
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	*(*int32)(unsafe.Add(a, uint32(al))) = jZ
	fz = 4
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(am+2))))
	*(*int32)(unsafe.Add(a, uint32(al+fz))) = j0
	fA = 8
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(am+fz))))
	*(*int32)(unsafe.Add(a, uint32(al+fA))) = j1
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(am+6))))
	*(*int32)(unsafe.Add(a, uint32(al+12))) = j2
	fB = al + 16
	bO = am + fA
	if uint32(bO) < uint32(fy) {
		al = fB
		am = bO
		goto cm
	}
	fC = fB
	bP = bO
cl:
	if uint32(fx) <= uint32(bP) {
		goto b
	}
	bQ = fC
	bR = bP
cn:
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j3
	fD = bR + 2
	if uint32(fD) < uint32(fx) {
		bQ = bQ + 4
		bR = fD
		goto cn
	}
	goto b
bZ:
	jI = *(*int32)(unsafe.Add(a, uint32(b+28)))
	e7 = jI
	goto b2
b0:
	e6 = 20
	goto b1
b3:
	jJ = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bJ = jJ
	goto b6
b4:
	e9 = 20
	goto b5
b9:
	bM = ak
	bN = bL
	fh = fg
co:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*int32)(unsafe.Add(a, uint32(bN))) = jO
	fi = bN + 4
	fj = bM + 1
	fk = fh + -1
	if fk != 0 {
		bM = fj
		bN = fi
		fh = fk
		goto co
	}
	fl = fj
	fm = fi
	goto ca
v:
	if A != 2 {
		goto w
	}
	if ae != 1 {
		goto w
	}
	if I == 0 {
		goto cp
	}
	if B&64 != 0 {
		goto cq
	}
	fE = 28
cr:
	fF = b + fE
cs:
	if H == 0 {
		goto ct
	}
	if z&64 != 0 {
		goto cu
	}
	fG = 28
cv:
	fH = e + fG
cw:
	fI = fF + E
	fJ = 1
	aV = fH + 0
	fK = aV + d<<(uint(fJ)%32)
	fL = aV + d&2147483644<<(uint(fJ)%32)
	if uint32(fL) <= uint32(aV) {
		fP = fI
		bT = aV
		goto cx
	}
	an = fI
	ao = aV
cy:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(j6)
	fM = 2
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+fM))))
	*(*uint8)(unsafe.Add(a, uint32(an+1))) = uint8(j7)
	fN = 4
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+fN))))
	*(*uint8)(unsafe.Add(a, uint32(an+fM))) = uint8(j8)
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	*(*uint8)(unsafe.Add(a, uint32(an+3))) = uint8(j9)
	fO = an + fN
	bS = ao + 8
	if uint32(bS) < uint32(fL) {
		an = fO
		ao = bS
		goto cy
	}
	fP = fO
	bT = bS
cx:
	if uint32(fK) <= uint32(bT) {
		goto b
	}
	bU = fP
	bV = bT
cz:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(ka)
	fQ = bV + 2
	if uint32(fQ) < uint32(fK) {
		bU = bU + 1
		bV = fQ
		goto cz
	}
	goto b
cd:
	jX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fr = jX
	goto cg
ce:
	fq = 20
	goto cf
ch:
	jY = *(*int32)(unsafe.Add(a, uint32(e+28)))
	fu = jY
	goto ck
ci:
	ft = 20
	goto cj
w:
	if A != 4 {
		goto x
	}
	if ae != 1 {
		goto x
	}
	if I == 0 {
		goto cA
	}
	if B&64 != 0 {
		goto cB
	}
	fR = 28
cC:
	fS = b + fR
cD:
	if H == 0 {
		goto cE
	}
	if z&64 != 0 {
		goto cF
	}
	fT = 28
cG:
	fU = e + fT
cH:
	fV = fS + E
	fW = 2
	aW = fU + 0
	fX = aW + d<<(uint(fW)%32)
	fY = aW + d&1073741820<<(uint(fW)%32)
	if uint32(fY) <= uint32(aW) {
		f1 = fV
		bX = aW
		goto cI
	}
	ap = fV
	aq = aW
cJ:
	kd = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(kd)
	fZ = 4
	ke = *(*int32)(unsafe.Add(a, uint32(aq+fZ)))
	*(*uint8)(unsafe.Add(a, uint32(ap+1))) = uint8(ke)
	kf = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	*(*uint8)(unsafe.Add(a, uint32(ap+2))) = uint8(kf)
	kg = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*uint8)(unsafe.Add(a, uint32(ap+3))) = uint8(kg)
	f0 = ap + fZ
	bW = aq + 16
	if uint32(bW) < uint32(fY) {
		ap = f0
		aq = bW
		goto cJ
	}
	f1 = f0
	bX = bW
cI:
	if uint32(fX) <= uint32(bX) {
		goto b
	}
	bY = f1
	bZ = bX
cK:
	kh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(kh)
	f2 = bZ + 4
	if uint32(f2) < uint32(fX) {
		bY = bY + 1
		bZ = f2
		goto cK
	}
	goto b
cp:
	j4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fF = j4
	goto cs
cq:
	fE = 20
	goto cr
ct:
	j5 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	fH = j5
	goto cw
cu:
	fG = 20
	goto cv
x:
	if I == 0 {
		goto cL
	}
	if B&64 != 0 {
		goto cM
	}
	f3 = 28
cN:
	f4 = b + f3
cO:
	f5 = 0
	if H == f5 {
		goto cP
	}
	if z&64 != 0 {
		goto cQ
	}
	f6 = 28
cR:
	f7 = e + f6
cS:
	f8 = f4 + f5
	f9 = 2
	aX = f7 + 0
	ga = aX + d<<(uint(f9)%32)
	gb = aX + d&1073741820<<(uint(f9)%32)
	if uint32(gb) <= uint32(aX) {
		gf = f8
		b1 = aX
		goto cT
	}
	ar = f8
	as = aX
cU:
	kk = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(kk)
	gc = 4
	kl = *(*int32)(unsafe.Add(a, uint32(as+gc)))
	*(*uint16)(unsafe.Add(a, uint32(ar+2))) = uint16(kl)
	gd = 8
	km = *(*int32)(unsafe.Add(a, uint32(as+gd)))
	*(*uint16)(unsafe.Add(a, uint32(ar+gc))) = uint16(km)
	kn = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*uint16)(unsafe.Add(a, uint32(ar+6))) = uint16(kn)
	ge = ar + gd
	b0 = as + 16
	if uint32(b0) < uint32(gb) {
		ar = ge
		as = b0
		goto cU
	}
	gf = ge
	b1 = b0
cT:
	if uint32(ga) <= uint32(b1) {
		goto b
	}
	b2 = gf
	b3 = b1
cV:
	ko = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(ko)
	gg = b3 + 4
	if uint32(gg) < uint32(ga) {
		b2 = b2 + 2
		b3 = gg
		goto cV
	}
	goto b
cA:
	kb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fS = kb
	goto cD
cB:
	fR = 20
	goto cC
cE:
	kc = *(*int32)(unsafe.Add(a, uint32(e+28)))
	fU = kc
	goto cH
cF:
	fT = 20
	goto cG
cL:
	ki = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f4 = ki
	goto cO
cM:
	f3 = 20
	goto cN
cP:
	kj = *(*int32)(unsafe.Add(a, uint32(e+28)))
	f7 = kj
	goto cS
cQ:
	f6 = 20
	goto cR
c:
	goto m
ap:
	kp = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	gi = kp
	goto as
aq:
	gh = 20
	goto ar
at:
	kq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gl = kq
	goto aw
au:
	gk = 20
	goto av
ax:
	kr = base.B2i32(s != 1)
	if s != 1 {
		goto y
	}
	if au != 2 {
		goto y
	}
	if K == 0 {
		goto cW
	}
	if D&64 != 0 {
		goto cX
	}
	gn = 28
cY:
	gp = b + gn
cZ:
	if J == 0 {
		goto c0
	}
	if C&64 != 0 {
		goto c1
	}
	gq = 28
c2:
	b4 = l1 + gq
c3:
	gr = gp + d<<1
	aY = b4 + at
	gs = aY + c
	gt = aY + c&-4
	if uint32(gt) <= uint32(aY) {
		b6 = gr
		ax = aY
		goto c4
	}
	av = gr
	aw = aY
c5:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(ku)
	gu = 2
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	*(*uint16)(unsafe.Add(a, uint32(av+gu))) = uint16(kv)
	gv = 4
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(aw+gu))))
	*(*uint16)(unsafe.Add(a, uint32(av+gv))) = uint16(kw)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	*(*uint16)(unsafe.Add(a, uint32(av+6))) = uint16(kx)
	gw = av + 8
	b5 = aw + gv
	if uint32(b5) < uint32(gt) {
		av = gw
		aw = b5
		goto c5
	}
	b6 = gw
	ax = b5
c4:
	if uint32(gs) <= uint32(ax) {
		goto c
	}
	gx = c + at + b4
	gy = (gx - ax) & 7
	if gy != 0 {
		goto c6
	}
	gD = ax
	gE = b6
c7:
	if 4294967288 < uint32(ax-gx) {
		goto c
	}
	t = gD
	u = gE
c8:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(kz)
	gF = 2
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*uint16)(unsafe.Add(a, uint32(u+gF))) = uint16(kA)
	gG = 4
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(t+gF))))
	*(*uint16)(unsafe.Add(a, uint32(u+gG))) = uint16(kB)
	gH = 6
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*uint16)(unsafe.Add(a, uint32(u+gH))) = uint16(kC)
	gI = 8
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(t+gG))))
	*(*uint16)(unsafe.Add(a, uint32(u+gI))) = uint16(kD)
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	*(*uint16)(unsafe.Add(a, uint32(u+10))) = uint16(kE)
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(t+gH))))
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(kF)
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	*(*uint16)(unsafe.Add(a, uint32(u+14))) = uint16(kG)
	gJ = t + gI
	if uint32(gJ) < uint32(gs) {
		t = gJ
		u = u + 16
		goto c8
	}
	goto c
y:
	if s != 1 {
		goto z
	}
	if au != 4 {
		goto z
	}
	if K == 0 {
		goto c9
	}
	if D&64 != 0 {
		goto da
	}
	gK = 28
db:
	gL = b + gK
dc:
	if J == 0 {
		goto dd
	}
	if C&64 != 0 {
		goto de
	}
	gM = 28
df:
	b9 = l1 + gM
dg:
	gN = gL + d<<2
	aZ = b9 + at
	gO = aZ + c
	gP = aZ + c&-4
	if uint32(gP) <= uint32(aZ) {
		cb = gN
		aA = aZ
		goto dh
	}
	ay = gN
	az = aZ
di:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*int32)(unsafe.Add(a, uint32(ay))) = kJ
	gQ = 4
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(az+1))))
	*(*int32)(unsafe.Add(a, uint32(ay+gQ))) = kK
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(az+2))))
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = kL
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(az+3))))
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = kM
	gR = ay + 16
	ca = az + gQ
	if uint32(ca) < uint32(gP) {
		ay = gR
		az = ca
		goto di
	}
	cb = gR
	aA = ca
dh:
	if uint32(gO) <= uint32(aA) {
		goto c
	}
	gS = c + at + b9
	gT = (gS - aA) & 7
	if gT != 0 {
		goto dj
	}
	gY = aA
	gZ = cb
dk:
	if 4294967288 < uint32(aA-gS) {
		goto c
	}
	v = gY
	w = gZ
dl:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*int32)(unsafe.Add(a, uint32(w))) = kO
	g0 = 4
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	*(*int32)(unsafe.Add(a, uint32(w+g0))) = kP
	g1 = 8
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	*(*int32)(unsafe.Add(a, uint32(w+g1))) = kQ
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = kR
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(v+g0))))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = kS
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = kT
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	*(*int32)(unsafe.Add(a, uint32(w+24))) = kU
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(v+7))))
	*(*int32)(unsafe.Add(a, uint32(w+28))) = kV
	g2 = v + g1
	if uint32(g2) < uint32(gO) {
		v = g2
		w = w + 32
		goto dl
	}
	goto c
cW:
	ks = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gp = ks
	goto cZ
cX:
	gn = 20
	goto cY
c0:
	kt = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b4 = kt
	goto c3
c1:
	gq = 20
	goto c2
c6:
	b7 = ax
	b8 = b6
	gz = gy
dm:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(ky)
	gA = b8 + 2
	gB = b7 + 1
	gC = gz + -1
	if gC != 0 {
		b7 = gB
		b8 = gA
		gz = gC
		goto dm
	}
	gD = gB
	gE = gA
	goto c7
z:
	if s != 2 {
		goto A
	}
	if au != 4 {
		goto A
	}
	if K == 0 {
		goto dn
	}
	if D&64 != 0 {
		goto do
	}
	g3 = 28
dp:
	g4 = b + g3
dq:
	if J == 0 {
		goto dr
	}
	if C&64 != 0 {
		goto ds
	}
	g5 = 28
dt:
	g6 = l1 + g5
du:
	g7 = g4 + d<<2
	g8 = 1
	a0 = g6 + 0
	g9 = a0 + c<<(uint(g8)%32)
	ha = a0 + c&2147483644<<(uint(g8)%32)
	if uint32(ha) <= uint32(a0) {
		he = g7
		cf = a0
		goto dv
	}
	aB = g7
	aC = a0
dw:
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	*(*int32)(unsafe.Add(a, uint32(aB))) = kY
	hb = 4
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(aC+2))))
	*(*int32)(unsafe.Add(a, uint32(aB+hb))) = kZ
	hc = 8
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(aC+hb))))
	*(*int32)(unsafe.Add(a, uint32(aB+hc))) = k0
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(aC+6))))
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = k1
	hd = aB + 16
	ce = aC + hc
	if uint32(ce) < uint32(ha) {
		aB = hd
		aC = ce
		goto dw
	}
	he = hd
	cf = ce
dv:
	if uint32(g9) <= uint32(cf) {
		goto c
	}
	cg = he
	ch = cf
dx:
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	*(*int32)(unsafe.Add(a, uint32(cg))) = k2
	hf = ch + 2
	if uint32(hf) < uint32(g9) {
		cg = cg + 4
		ch = hf
		goto dx
	}
	goto c
c9:
	kH = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gL = kH
	goto dc
da:
	gK = 20
	goto db
dd:
	kI = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b9 = kI
	goto dg
de:
	gM = 20
	goto df
dj:
	cc = aA
	cd = cb
	gU = gT
dy:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	*(*int32)(unsafe.Add(a, uint32(cd))) = kN
	gV = cd + 4
	gW = cc + 1
	gX = gU + -1
	if gX != 0 {
		cc = gW
		cd = gV
		gU = gX
		goto dy
	}
	gY = gW
	gZ = gV
	goto dk
A:
	if s != 2 {
		goto B
	}
	if au != 1 {
		goto B
	}
	if K == 0 {
		goto dz
	}
	if D&64 != 0 {
		goto dA
	}
	hg = 28
dB:
	hh = b + hg
dC:
	if J == 0 {
		goto dD
	}
	if C&64 != 0 {
		goto dE
	}
	hi = 28
dF:
	hj = l1 + hi
dG:
	hk = hh + d
	hl = 1
	a1 = hj + 0
	hm = a1 + c<<(uint(hl)%32)
	hn = a1 + c&2147483644<<(uint(hl)%32)
	if uint32(hn) <= uint32(a1) {
		hr = hk
		cj = a1
		goto dH
	}
	aD = hk
	aE = a1
dI:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(k5)
	ho = 2
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+ho))))
	*(*uint8)(unsafe.Add(a, uint32(aD+1))) = uint8(k6)
	hp = 4
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+hp))))
	*(*uint8)(unsafe.Add(a, uint32(aD+ho))) = uint8(k7)
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+6))))
	*(*uint8)(unsafe.Add(a, uint32(aD+3))) = uint8(k8)
	hq = aD + hp
	ci = aE + 8
	if uint32(ci) < uint32(hn) {
		aD = hq
		aE = ci
		goto dI
	}
	hr = hq
	cj = ci
dH:
	if uint32(hm) <= uint32(cj) {
		goto c
	}
	ck = hr
	cl = cj
dJ:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(k9)
	hs = cl + 2
	if uint32(hs) < uint32(hm) {
		ck = ck + 1
		cl = hs
		goto dJ
	}
	goto c
dn:
	kW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	g4 = kW
	goto dq
do:
	g3 = 20
	goto dp
dr:
	kX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	g6 = kX
	goto du
ds:
	g5 = 20
	goto dt
B:
	if s != 4 {
		goto C
	}
	if au != 1 {
		goto C
	}
	if K == 0 {
		goto dK
	}
	if D&64 != 0 {
		goto dL
	}
	ht = 28
dM:
	hu = b + ht
dN:
	if J == 0 {
		goto dO
	}
	if C&64 != 0 {
		goto dP
	}
	hv = 28
dQ:
	hw = l1 + hv
dR:
	hx = hu + d
	hy = 2
	a2 = hw + 0
	hz = a2 + c<<(uint(hy)%32)
	hA = a2 + c&1073741820<<(uint(hy)%32)
	if uint32(hA) <= uint32(a2) {
		hD = hx
		cn = a2
		goto dS
	}
	aF = hx
	aG = a2
dT:
	lc = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(lc)
	hB = 4
	ld = *(*int32)(unsafe.Add(a, uint32(aG+hB)))
	*(*uint8)(unsafe.Add(a, uint32(aF+1))) = uint8(ld)
	le = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	*(*uint8)(unsafe.Add(a, uint32(aF+2))) = uint8(le)
	lf = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*uint8)(unsafe.Add(a, uint32(aF+3))) = uint8(lf)
	hC = aF + hB
	cm = aG + 16
	if uint32(cm) < uint32(hA) {
		aF = hC
		aG = cm
		goto dT
	}
	hD = hC
	cn = cm
dS:
	if uint32(hz) <= uint32(cn) {
		goto c
	}
	co = hD
	cp = cn
dU:
	lg = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(lg)
	hE = cp + 4
	if uint32(hE) < uint32(hz) {
		co = co + 1
		cp = hE
		goto dU
	}
	goto c
dz:
	k3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hh = k3
	goto dC
dA:
	hg = 20
	goto dB
dD:
	k4 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	hj = k4
	goto dG
dE:
	hi = 20
	goto dF
C:
	if K == 0 {
		goto dV
	}
	if D&64 != 0 {
		goto dW
	}
	hF = 28
dX:
	hG = b + hF
dY:
	if J == 0 {
		goto dZ
	}
	if C&64 != 0 {
		goto d0
	}
	hH = 28
d1:
	hI = l1 + hH
d2:
	hJ = hG + d<<1
	hK = 2
	a3 = hI + 0
	hL = a3 + c<<(uint(hK)%32)
	hM = a3 + c&1073741820<<(uint(hK)%32)
	if uint32(hM) <= uint32(a3) {
		hQ = hJ
		cr = a3
		goto d3
	}
	aH = hJ
	aI = a3
d4:
	lj = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(lj)
	hN = 4
	lk = *(*int32)(unsafe.Add(a, uint32(aI+hN)))
	*(*uint16)(unsafe.Add(a, uint32(aH+2))) = uint16(lk)
	hO = 8
	ll = *(*int32)(unsafe.Add(a, uint32(aI+hO)))
	*(*uint16)(unsafe.Add(a, uint32(aH+hN))) = uint16(ll)
	lm = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	*(*uint16)(unsafe.Add(a, uint32(aH+6))) = uint16(lm)
	hP = aH + hO
	cq = aI + 16
	if uint32(cq) < uint32(hM) {
		aH = hP
		aI = cq
		goto d4
	}
	hQ = hP
	cr = cq
d3:
	if uint32(hL) <= uint32(cr) {
		goto c
	}
	cs = hQ
	ct = cr
d5:
	ln = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*uint16)(unsafe.Add(a, uint32(cs))) = uint16(ln)
	hR = ct + 4
	if uint32(hR) < uint32(hL) {
		cs = cs + 2
		ct = hR
		goto d5
	}
	goto c
dK:
	la = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hu = la
	goto dN
dL:
	ht = 20
	goto dM
dO:
	lb = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	hw = lb
	goto dR
dP:
	hv = 20
	goto dQ
dV:
	lh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hG = lh
	goto dY
dW:
	hF = 20
	goto dX
dZ:
	li = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	hI = li
	goto d2
d0:
	hH = 20
	goto d1
}
func Fn3212(m *base.Module, l0 int32) {
	a := m.M
	var B, b, f, C, D, c, E, F, l, n, o, G, g, H, p, I int32
	var h, q, r, J, s, K, L, t, u, i, v, j, N, k, w, O int32
	var e, x, d, P, Q, y, z, R, A int32
	B = m.G0
	b = B - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 == C {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	if D&32 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
	if c == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 == E {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	if F&32 != 0 {
		goto h
	}
g:
	Fn1819(m, c)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = 0
a:
	m.G0 = b + 16
	return
b:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	G = Fn1785(m, f, b+12, b+8, b+4, o)
	a = m.M
	if G == 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g+16)))
	p = H & 3
	switch p + -1 {
	default:
	case 1:
		r = p
		goto k
	case 2:
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto d
	}
	if 1073741821 < h {
		goto m
	}
	q = h + 2
n:
	r = q
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = r
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = J + 16
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K & -4
o:
	L = Fn1785(m, f, b+12, b+8, b+4, 0)
	a = m.M
	if L != 0 {
		goto j
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if t < 1 {
		goto p
	}
	u = 0
	i = u
	v = u
	j = t
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	k = *(*int32)(unsafe.Add(a, uint32(N+i)))
	if k == 0 {
		e = j
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	e = O
e:
	x = v + 1
	if x < e {
		i = i + 4
		v = x
		j = e
		goto q
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
	if d == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 == P {
		goto s
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	if Q&32 != 0 {
		goto t
	}
s:
	Fn1819(m, d)
	a = m.M
t:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = 0
r:
	R = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 != R {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	if A == 0 {
		goto a
	}
	Fn4343(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	goto a
l:
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 == I {
		goto d
	}
	goto o
m:
	q = 1342177280
	goto n
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ch, eE, b, ci, F, v, cj, G, aQ, U, aR, ck, cl, cm, cn, co int32
	var V, cp, aS, cq, cr, cs, ct, cu, cv, cw, cx, cy, aT, H, f, u int32
	var cz, aU, eF, eG, cA, W, X, eH, eI, cB, eJ, cC, cD, cE, Y, Z int32
	var I, cF, cG, cH, aV, q, cI, g, J, c, cJ, aW, K, cK, j, w int32
	var aa, L, eK, aX, cL, cM, ab, aY, cN, aZ, x, eL, cO, a0, a1, cP int32
	var ac, ad, a2, r, eM, ae, cQ, a3, a4, a5, a6, eN, eO, a7, cR, cS int32
	var cT, cU, af, eP, eQ, cV, a8, eR, ag, cW, cX, cY, a9, cZ, ba, bb int32
	var c0, c1, c2, ah, eS, c3, y, c4, c5, bc, bd, ai, be, eT, eU, c6 int32
	var c7, c8, bf, bg, c9, eV, eW, da, db, bh, bi, eX, dc, bj, bk, dd int32
	var aj, eY, de, ak, df, dg, bl, bm, dh, eZ, e0, di, dj, dk, k, al int32
	var am, dl, dm, h, N, d, dn, bn, O, do, l, z, an, P, e1, bo int32
	var dp, dq, ao, bp, dr, bq, A, e2, ds, br, bs, dt, ap, aq, bt, s int32
	var e3, ar, du, bu, bv, bw, bx, e4, e5, by, dv, dw, dx, dy, as, e6 int32
	var e7, dz, bz, e8, at, dA, dB, dC, bA, dD, bB, bC, dE, dF, dG, au int32
	var e9, dH, B, dI, dJ, bD, bE, av, bF, fa, fb, dK, dL, dM, bG, bH int32
	var dN, fc, fd, dO, dP, bI, bJ, fe, dQ, bK, bL, dR, aw, ff, dS, ax int32
	var dT, dU, bM, bN, dV, fg, fh, dW, dX, dY, n, ay, az, aA, bO, dZ int32
	var d0, bP, aB, i, Q, e, d1, bQ, R, d2, o, C, aC, S, fi, bR int32
	var d3, d4, aD, bS, d5, bT, D, fj, d6, bU, bV, d7, aE, aF, bW, t int32
	var fk, aG, d8, bX, bY, bZ, b0, fl, fm, b1, d9, ea, eb, ec, aH, fn int32
	var fo, ed, b2, fp, aI, ee, ef, eg, b3, eh, b4, b5, ei, ej, ek, aJ int32
	var fq, el, E, em, en, b6, b7, aK, b8, fr, fs, eo, ep, eq, b9, ca int32
	var er, ft, fu, es, et, cb, cc, fv, eu, cd, ce, ev, aL, fw, ew, aM int32
	var ex, ey, cf, cg, ez, fx, fy, eA, eB, eC, p, aN, aO, eD, aP, T int32
	_, _, _ = eM, e3, fk
	ch = 0
	eE = m.G0
	b = eE - 96
	m.G0 = b
	ci = -2
	F = l1 - l3
	v = l3 + -1
	cj = v << 2
	G = *(*int32)(unsafe.Add(a, uint32(l2+cj)))
	aQ = l3 + ci
	U = l2
	aR = ch
	ck = ch
	cl = v
G:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if cm == G {
		goto H
	}
	cn = cl
I:
	co = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if co == G {
		goto J
	}
	V = cn
K:
	cp = 1
	aS = int32(int64(cp<<(uint(co)%32)) | int64(int32(int64(cp<<(uint(cm)%32))|int64(ck))))
	cq = aQ + -2
	cr = U + 8
	cs = aR + 2
	if v&ci != cs {
		aQ = cq
		U = cr
		aR = cs
		ck = aS
		cl = V
		goto G
	}
	if v&1 == 0 {
		cv = aS
		cw = V
		goto L
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ct == G {
		goto M
	}
	cu = V
N:
	cv = int32(int64(int32(1)<<(uint(ct)%32)) | int64(aS))
	cw = cu
L:
	cx = 0
	if F < cx {
		cG = cx
		goto O
	}
	cy = int32(int64(cv) | int64(int32(1)<<(uint(G)%32)))
	aT = 0
	H = aT
	f = aT
	u = aT
P:
	cz = f << 2
	aU = l0 + cj + cz
	eF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eF == G {
		goto Q
	}
	if F <= f {
		Y = H
		Z = f
		I = u
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if int32(uint32(cy)>>(uint(eG)%32))&1 != 0 {
		goto R
	}
	cA = l3
S:
	Y = H
	Z = cA + f
	I = u
h:
	cF = Z + 1
	if cF <= F {
		H = Y
		f = cF
		u = I
		goto P
	}
	cG = I
O:
	if l5 != 0 {
		goto T
	}
	cH = cG
U:
	T = cH
d:
	m.G0 = b + 96
	return T
H:
	cn = aQ
	goto I
J:
	V = v + (aR ^ -2)
	goto K
M:
	cu = cq
	goto N
V:
	aV = l1 - f
	q = l0 + f<<2
	if l5 == 0 {
		goto W
	}
	cI = b + 8
	Fn3239(m, l2, l3, cI)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cJ = J + c
	if g < cJ {
		goto X
	}
	aW = cJ
Y:
	K = b + 32
	cK = 2
	j = q + aV<<(uint(cK)%32)
	w = q + g<<(uint(cK)%32) + -4
	aa = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = *(*int32)(unsafe.Add(a, uint32(cI)))
	eK = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if eK == 0 {
		goto Z
	}
	if uint32(j) <= uint32(w) {
		k = -1
		goto a
	}
	aX = g - aa
	if aX < c {
		goto aa
	}
	cL = aX
ab:
	cM = cL - c + 1
	ab = 2
	aY = aa << (uint(ab) % 32)
	cN = 4
	aZ = -1
	x = w
j:
	eL = *(*int32)(unsafe.Add(a, uint32(x)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(K+eL&63))))
	a0 = cO << 2
	a1 = x + a0
	if cO != 0 {
		goto ac
	}
	cP = 5
ad:
	switch cP {
	case 0:
		x = a1
		goto j
	default:
		k = aZ
	case 5:
		goto ae
	}
a:
	am = k
k:
	if am == -1 {
		goto af
	}
	dl = am + f
ag:
	T = dl
	goto d
Q:
	W = -1
	X = 0
ah:
	eH = *(*int32)(unsafe.Add(a, uint32(l0+cz+X)))
	eI = *(*int32)(unsafe.Add(a, uint32(l2+X)))
	if eH == eI {
		goto ai
	}
	if l3+W == 0 {
		goto l
	}
	cB = H - W
	if cB <= int32(uint32(l3)>>2) {
		goto aj
	}
	if 2000 < F-f {
		goto V
	}
aj:
	if F <= f {
		goto ak
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if int32(uint32(cy)>>(uint(eJ)%32))&1 == 0 {
		cC = l3
		goto al
	}
ak:
	cC = cw
al:
	Y = cB
	Z = cC + f
	I = u
	goto h
R:
	cA = 0
	goto S
l:
	if l5 != 0 {
		T = f
		goto d
	}
	cE = u + 1
	if cE != l4 {
		goto am
	}
	T = l4
	goto d
ai:
	cD = W + -1
	if l3+cD != 0 {
		W = cD
		X = X + 4
		goto ah
	}
	goto l
am:
	Y = H
	Z = f + v
	I = cE
	goto h
T:
	cH = -1
	goto U
W:
	dm = b + 8
	Fn3239(m, l2, l3, dm)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dn = N + d
	if h < dn {
		goto an
	}
	bn = dn
ao:
	O = b + 32
	do = 2
	l = q + aV<<(uint(do)%32)
	z = q + h<<(uint(do)%32) + -4
	an = *(*int32)(unsafe.Add(a, uint32(b+20)))
	P = *(*int32)(unsafe.Add(a, uint32(dm)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e1 == 0 {
		goto ap
	}
	if uint32(l) <= uint32(z) {
		n = -1
		goto b
	}
	bo = h - an
	if bo < d {
		goto aq
	}
	dp = bo
ar:
	dq = dp - d + 1
	ao = 2
	bp = an << (uint(ao) % 32)
	dr = 4
	bq = -1
	A = z
m:
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(O+e2&63))))
	br = ds << 2
	bs = A + br
	if ds != 0 {
		goto as
	}
	dt = 5
at:
	switch dt {
	case 0:
		A = bs
		goto m
	default:
		n = bq
	case 5:
		goto au
	}
b:
	az = n
n:
	if az != -1 {
		goto av
	}
	aP = 0
i:
	T = aP + u
	goto d
X:
	aW = g
	goto Y
e:
	am = (al - q) >> 2
	goto k
Z:
	cZ = -1
	if uint32(j) <= uint32(w) {
		k = cZ
		goto a
	}
	if aa < J {
		goto aw
	}
	ba = aa
ax:
	bb = 0 - g
	if g <= c {
		goto ay
	}
	c0 = 2
	c1 = c << (uint(c0) % 32)
	c2 = -1
	ah = w
o:
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(K+eS&63))))
	y = ah + c3<<2
	if c3 != 0 {
		goto az
	}
	c4 = 17
aA:
	switch c4 {
	case 0:
		ah = y
		goto o
	default:
		k = c2
		goto a
	case 17:
		goto aB
	}
aa:
	cL = c
	goto ab
ae:
	ac = a1
	ad = x + (cN - g<<(uint(ab)%32)) + a0
	a2 = x + (cN - c<<(uint(ab)%32)) + a0
	r = 0
aC:
	eM = base.B2i32(r < c)
	if r < c {
		goto aD
	}
	ae = r
aE:
	if g <= ae {
		goto p
	}
	cQ = ae << 2
	a3 = ad
	a4 = L
	a5 = ae
	a6 = a2
aF:
	eN = *(*int32)(unsafe.Add(a, uint32(a4+cQ)))
	eO = *(*int32)(unsafe.Add(a, uint32(a3+cQ)))
	if eN != eO {
		goto aG
	}
	a7 = 4
	cR = a5 + 1
	if g == cR {
		goto p
	}
	a3 = a3 + a7
	a4 = a4 + a7
	a5 = cR
	a6 = a6 + a7
	goto aF
ac:
	cP = base.B2i32(uint32(j) <= uint32(a1))
	goto ad
q:
	if uint32(a9) < uint32(j) {
		x = a9
		goto j
	}
	k = aZ
	goto a
aH:
	am = (ac + (0-g)<<(uint(ab)%32) + 4 - q) >> 2
	goto k
p:
	if c <= r {
		goto r
	}
	cU = c - r
	af = r << 2
aI:
	eP = *(*int32)(unsafe.Add(a, uint32(L+af)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ad+af)))
	if eP != eQ {
		goto aJ
	}
	cV = cU + -1
	if cV == 0 {
		goto r
	}
	cU = cV
	af = af + 4
	goto aI
aD:
	ae = c
	goto aE
aG:
	if r < c {
		goto aK
	}
	cS = r
aL:
	if a5 < aW {
		goto aM
	}
	cT = a6 + cS<<2
aN:
	a9 = cT
	goto q
aK:
	cS = c
	goto aL
aM:
	cT = ac + J<<2
	goto aN
r:
	goto aH
aJ:
	a8 = ac + aY
	if uint32(j) <= uint32(a8) {
		k = aZ
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a8)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K+eR&63))))
	if ag < cM {
		goto aO
	}
	cW = ag
aP:
	if ag != 0 {
		goto aQ
	}
	cX = 0
aR:
	cY = a8 + cX<<2
	if ag == 0 {
		ac = cY
		ad = ad + aY
		a2 = a2 + aY
		r = aX
		goto aC
	}
	a9 = cY
	goto q
aO:
	cW = cM
	goto aP
aQ:
	cX = cW
	goto aR
aw:
	ba = J
	goto ax
ay:
	if 0 < c {
		goto aS
	}
	bi = w
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(bi)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(K+eX&63))))
	bj = bi + dc<<2
	if dc != 0 {
		goto aU
	}
	bk = 17
aV:
	if bk == 0 {
		bi = bj
		goto aT
	}
	if bk != 17 {
		k = cZ
		goto a
	}
	al = bj + bb<<2 + 4
	goto e
aB:
	c5 = 4
	bc = y + bb<<2 + c5
	bd = L + c1
	ai = y + c5
	be = c
aW:
	eT = *(*int32)(unsafe.Add(a, uint32(bd)))
	eU = *(*int32)(unsafe.Add(a, uint32(ai+(c1-g<<(uint(c0)%32)))))
	if eT == eU {
		goto aX
	}
	if be < aW {
		goto aY
	}
	c6 = ai
aZ:
	bh = c6
a0:
	if uint32(bh) < uint32(j) {
		ah = bh
		goto o
	}
	k = c2
	goto a
az:
	c4 = base.B2i32(uint32(j) <= uint32(y))
	goto aA
a1:
	if c < 1 {
		al = bc
		goto e
	}
	bf = bc
	bg = L
	c9 = c
a2:
	eV = *(*int32)(unsafe.Add(a, uint32(bg)))
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if eV != eW {
		goto a3
	}
	da = 4
	db = c9 + -1
	if db == 0 {
		al = bc
		goto e
	}
	bf = bf + da
	bg = bg + da
	c9 = db
	goto a2
aX:
	c7 = 4
	c8 = be + 1
	if g != c8 {
		bd = bd + c7
		ai = ai + c7
		be = c8
		goto aW
	}
	goto a1
aY:
	c6 = y + J<<2
	goto aZ
a3:
	bh = y + ba<<2
	goto a0
aS:
	dd = -1
	aj = w
s:
	eY = *(*int32)(unsafe.Add(a, uint32(aj)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(K+eY&63))))
	ak = aj + de<<2
	if de != 0 {
		goto a4
	}
	df = 17
a5:
	switch df {
	case 0:
		aj = ak
		goto s
	default:
		k = dd
		goto a
	case 17:
		goto a6
	}
aU:
	bk = base.B2i32(uint32(j) <= uint32(bj))
	goto aV
a7:
	k = dd
	goto a
a6:
	dg = ak + bb<<2 + 4
	bl = dg
	bm = L
	dh = c
a8:
	eZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if eZ != e0 {
		goto a9
	}
	di = 4
	dj = dh + -1
	if dj == 0 {
		al = dg
		goto e
	}
	bl = bl + di
	bm = bm + di
	dh = dj
	goto a8
a4:
	df = base.B2i32(uint32(j) <= uint32(ak))
	goto a5
a9:
	dk = ak + ba<<2
	if uint32(dk) < uint32(j) {
		aj = dk
		goto s
	}
	goto a7
af:
	dl = -1
	goto ag
av:
	aA = l4 - u
	if aA == 1 {
		aP = aA
		goto i
	}
	bO = 1
	dZ = az
	d0 = 0
ba:
	bP = dZ + l3 + d0
	aB = q + bP<<2
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d1 = Q + e
	if i < d1 {
		goto bb
	}
	bQ = d1
bc:
	R = b + 32
	d2 = 2
	o = aB + (aV-bP)<<(uint(d2)%32)
	C = aB + i<<(uint(d2)%32) + -4
	aC = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fi = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if fi == 0 {
		goto bd
	}
	if uint32(o) <= uint32(C) {
		p = -1
		goto c
	}
	bR = i - aC
	if bR < e {
		goto be
	}
	d3 = bR
bf:
	d4 = d3 - e + 1
	aD = 2
	bS = aC << (uint(aD) % 32)
	d5 = 4
	bT = -1
	D = C
t:
	fj = *(*int32)(unsafe.Add(a, uint32(D)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(R+fj&63))))
	bU = d6 << 2
	bV = D + bU
	if d6 != 0 {
		goto bg
	}
	d7 = 5
bh:
	switch d7 {
	case 0:
		D = bV
		goto t
	default:
		p = bT
	case 5:
		goto bi
	}
c:
	aO = p
u:
	if aO == -1 {
		goto bj
	}
	eD = bO + 1
	if aA == eD {
		aP = aA
		goto i
	}
	bO = eD
	dZ = aO
	d0 = bP
	goto ba
an:
	bn = h
	goto ao
f:
	az = (ay - q) >> 2
	goto n
ap:
	dD = -1
	if uint32(l) <= uint32(z) {
		n = dD
		goto b
	}
	if an < N {
		goto bk
	}
	bB = an
bl:
	bC = 0 - h
	if h <= d {
		goto bm
	}
	dE = 2
	dF = d << (uint(dE) % 32)
	dG = -1
	au = z
v:
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(O+e9&63))))
	B = au + dH<<2
	if dH != 0 {
		goto bn
	}
	dI = 17
bo:
	switch dI {
	case 0:
		au = B
		goto v
	default:
		n = dG
		goto b
	case 17:
		goto bp
	}
aq:
	dp = d
	goto ar
au:
	ap = bs
	aq = A + (dr - h<<(uint(ao)%32)) + br
	bt = A + (dr - d<<(uint(ao)%32)) + br
	s = 0
bq:
	e3 = base.B2i32(s < d)
	if s < d {
		goto br
	}
	ar = s
bs:
	if h <= ar {
		goto w
	}
	du = ar << 2
	bu = aq
	bv = P
	bw = ar
	bx = bt
bt:
	e4 = *(*int32)(unsafe.Add(a, uint32(bv+du)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bu+du)))
	if e4 != e5 {
		goto bu
	}
	by = 4
	dv = bw + 1
	if h == dv {
		goto w
	}
	bu = bu + by
	bv = bv + by
	bw = dv
	bx = bx + by
	goto bt
as:
	dt = base.B2i32(uint32(l) <= uint32(bs))
	goto at
x:
	if uint32(bA) < uint32(l) {
		A = bA
		goto m
	}
	n = bq
	goto b
bv:
	az = (ap + (0-h)<<(uint(ao)%32) + 4 - q) >> 2
	goto n
w:
	if d <= s {
		goto y
	}
	dy = d - s
	as = s << 2
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(P+as)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aq+as)))
	if e6 != e7 {
		goto bx
	}
	dz = dy + -1
	if dz == 0 {
		goto y
	}
	dy = dz
	as = as + 4
	goto bw
br:
	ar = d
	goto bs
bu:
	if s < d {
		goto by
	}
	dw = s
bz:
	if bw < bn {
		goto bA
	}
	dx = bx + dw<<2
bB:
	bA = dx
	goto x
by:
	dw = d
	goto bz
bA:
	dx = ap + N<<2
	goto bB
y:
	goto bv
bx:
	bz = ap + bp
	if uint32(l) <= uint32(bz) {
		n = bq
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O+e8&63))))
	if at < dq {
		goto bC
	}
	dA = at
bD:
	if at != 0 {
		goto bE
	}
	dB = 0
bF:
	dC = bz + dB<<2
	if at == 0 {
		ap = dC
		aq = aq + bp
		bt = bt + bp
		s = bo
		goto bq
	}
	bA = dC
	goto x
bC:
	dA = dq
	goto bD
bE:
	dB = dA
	goto bF
bk:
	bB = N
	goto bl
bm:
	if 0 < d {
		goto bG
	}
	bJ = z
bH:
	fe = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+fe&63))))
	bK = bJ + dQ<<2
	if dQ != 0 {
		goto bI
	}
	bL = 17
bJ:
	if bL == 0 {
		bJ = bK
		goto bH
	}
	if bL != 17 {
		n = dD
		goto b
	}
	ay = bK + bC<<2 + 4
	goto f
bp:
	dJ = 4
	bD = B + bC<<2 + dJ
	bE = P + dF
	av = B + dJ
	bF = d
bK:
	fa = *(*int32)(unsafe.Add(a, uint32(bE)))
	fb = *(*int32)(unsafe.Add(a, uint32(av+(dF-h<<(uint(dE)%32)))))
	if fa == fb {
		goto bL
	}
	if bF < bn {
		goto bM
	}
	dK = av
bN:
	bI = dK
bO:
	if uint32(bI) < uint32(l) {
		au = bI
		goto v
	}
	n = dG
	goto b
bn:
	dI = base.B2i32(uint32(l) <= uint32(B))
	goto bo
bP:
	if d < 1 {
		ay = bD
		goto f
	}
	bG = bD
	bH = P
	dN = d
bQ:
	fc = *(*int32)(unsafe.Add(a, uint32(bH)))
	fd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if fc != fd {
		goto bR
	}
	dO = 4
	dP = dN + -1
	if dP == 0 {
		ay = bD
		goto f
	}
	bG = bG + dO
	bH = bH + dO
	dN = dP
	goto bQ
bL:
	dL = 4
	dM = bF + 1
	if h != dM {
		bE = bE + dL
		av = av + dL
		bF = dM
		goto bK
	}
	goto bP
bM:
	dK = B + N<<2
	goto bN
bR:
	bI = B + bB<<2
	goto bO
bG:
	dR = -1
	aw = z
z:
	ff = *(*int32)(unsafe.Add(a, uint32(aw)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(O+ff&63))))
	ax = aw + dS<<2
	if dS != 0 {
		goto bS
	}
	dT = 17
bT:
	switch dT {
	case 0:
		aw = ax
		goto z
	default:
		n = dR
		goto b
	case 17:
		goto bU
	}
bI:
	bL = base.B2i32(uint32(l) <= uint32(bK))
	goto bJ
bV:
	n = dR
	goto b
bU:
	dU = ax + bC<<2 + 4
	bM = dU
	bN = P
	dV = d
bW:
	fg = *(*int32)(unsafe.Add(a, uint32(bN)))
	fh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fg != fh {
		goto bX
	}
	dW = 4
	dX = dV + -1
	if dX == 0 {
		ay = dU
		goto f
	}
	bM = bM + dW
	bN = bN + dW
	dV = dX
	goto bW
bS:
	dT = base.B2i32(uint32(l) <= uint32(ax))
	goto bT
bX:
	dY = ax + bB<<2
	if uint32(dY) < uint32(l) {
		aw = dY
		goto z
	}
	goto bV
bj:
	aP = bO
	goto i
bb:
	bQ = i
	goto bc
g:
	aO = (aN - aB) >> 2
	goto u
bd:
	eh = -1
	if uint32(o) <= uint32(C) {
		p = eh
		goto c
	}
	if aC < Q {
		goto bY
	}
	b4 = aC
bZ:
	b5 = 0 - i
	if i <= e {
		goto b0
	}
	ei = 2
	ej = e << (uint(ei) % 32)
	ek = -1
	aJ = C
A:
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(R+fq&63))))
	E = aJ + el<<2
	if el != 0 {
		goto b1
	}
	em = 17
b2:
	switch em {
	case 0:
		aJ = E
		goto A
	default:
		p = ek
		goto c
	case 17:
		goto b3
	}
be:
	d3 = e
	goto bf
bi:
	aE = bV
	aF = D + (d5 - i<<(uint(aD)%32)) + bU
	bW = D + (d5 - e<<(uint(aD)%32)) + bU
	t = 0
b4:
	fk = base.B2i32(t < e)
	if t < e {
		goto b5
	}
	aG = t
b6:
	if i <= aG {
		goto B
	}
	d8 = aG << 2
	bX = aF
	bY = S
	bZ = aG
	b0 = bW
b7:
	fl = *(*int32)(unsafe.Add(a, uint32(bY+d8)))
	fm = *(*int32)(unsafe.Add(a, uint32(bX+d8)))
	if fl != fm {
		goto b8
	}
	b1 = 4
	d9 = bZ + 1
	if i == d9 {
		goto B
	}
	bX = bX + b1
	bY = bY + b1
	bZ = d9
	b0 = b0 + b1
	goto b7
bg:
	d7 = base.B2i32(uint32(o) <= uint32(bV))
	goto bh
C:
	if uint32(b3) < uint32(o) {
		D = b3
		goto t
	}
	p = bT
	goto c
b9:
	aO = (aE + (0-i)<<(uint(aD)%32) + 4 - aB) >> 2
	goto u
B:
	if e <= t {
		goto D
	}
	ec = e - t
	aH = t << 2
ca:
	fn = *(*int32)(unsafe.Add(a, uint32(S+aH)))
	fo = *(*int32)(unsafe.Add(a, uint32(aF+aH)))
	if fn != fo {
		goto cb
	}
	ed = ec + -1
	if ed == 0 {
		goto D
	}
	ec = ed
	aH = aH + 4
	goto ca
b5:
	aG = e
	goto b6
b8:
	if t < e {
		goto cc
	}
	ea = t
cd:
	if bZ < bQ {
		goto ce
	}
	eb = b0 + ea<<2
cf:
	b3 = eb
	goto C
cc:
	ea = e
	goto cd
ce:
	eb = aE + Q<<2
	goto cf
D:
	goto b9
cb:
	b2 = aE + bS
	if uint32(o) <= uint32(b2) {
		p = bT
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b2)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(R+fp&63))))
	if aI < d4 {
		goto cg
	}
	ee = aI
ch:
	if aI != 0 {
		goto ci
	}
	ef = 0
cj:
	eg = b2 + ef<<2
	if aI == 0 {
		aE = eg
		aF = aF + bS
		bW = bW + bS
		t = bR
		goto b4
	}
	b3 = eg
	goto C
cg:
	ee = d4
	goto ch
ci:
	ef = ee
	goto cj
bY:
	b4 = Q
	goto bZ
b0:
	if 0 < e {
		goto ck
	}
	cc = C
cl:
	fv = *(*int32)(unsafe.Add(a, uint32(cc)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(R+fv&63))))
	cd = cc + eu<<2
	if eu != 0 {
		goto cm
	}
	ce = 17
cn:
	if ce == 0 {
		cc = cd
		goto cl
	}
	if ce != 17 {
		p = eh
		goto c
	}
	aN = cd + b5<<2 + 4
	goto g
b3:
	en = 4
	b6 = E + b5<<2 + en
	b7 = S + ej
	aK = E + en
	b8 = e
co:
	fr = *(*int32)(unsafe.Add(a, uint32(b7)))
	fs = *(*int32)(unsafe.Add(a, uint32(aK+(ej-i<<(uint(ei)%32)))))
	if fr == fs {
		goto cp
	}
	if b8 < bQ {
		goto cq
	}
	eo = aK
cr:
	cb = eo
cs:
	if uint32(cb) < uint32(o) {
		aJ = cb
		goto A
	}
	p = ek
	goto c
b1:
	em = base.B2i32(uint32(o) <= uint32(E))
	goto b2
ct:
	if e < 1 {
		aN = b6
		goto g
	}
	b9 = b6
	ca = S
	er = e
cu:
	ft = *(*int32)(unsafe.Add(a, uint32(ca)))
	fu = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ft != fu {
		goto cv
	}
	es = 4
	et = er + -1
	if et == 0 {
		aN = b6
		goto g
	}
	b9 = b9 + es
	ca = ca + es
	er = et
	goto cu
cp:
	ep = 4
	eq = b8 + 1
	if i != eq {
		b7 = b7 + ep
		aK = aK + ep
		b8 = eq
		goto co
	}
	goto ct
cq:
	eo = E + Q<<2
	goto cr
cv:
	cb = E + b4<<2
	goto cs
ck:
	ev = -1
	aL = C
E:
	fw = *(*int32)(unsafe.Add(a, uint32(aL)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(R+fw&63))))
	aM = aL + ew<<2
	if ew != 0 {
		goto cw
	}
	ex = 17
cx:
	switch ex {
	case 0:
		aL = aM
		goto E
	default:
		p = ev
		goto c
	case 17:
		goto cy
	}
cm:
	ce = base.B2i32(uint32(o) <= uint32(cd))
	goto cn
F:
	p = ev
	goto c
cy:
	ey = aM + b5<<2 + 4
	cf = ey
	cg = S
	ez = e
cz:
	fx = *(*int32)(unsafe.Add(a, uint32(cg)))
	fy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fx != fy {
		goto cA
	}
	eA = 4
	eB = ez + -1
	if eB == 0 {
		aN = ey
		goto g
	}
	cf = cf + eA
	cg = cg + eA
	ez = eB
	goto cz
cw:
	ex = base.B2i32(uint32(o) <= uint32(aM))
	goto cx
cA:
	eC = aM + b4<<2
	if uint32(eC) < uint32(o) {
		aL = eC
		goto E
	}
	goto F
	goto F
}
func Fn3270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, q, al, am, an, ao, ap, aq, ar, b, r, as, D, E, s, t int32
	var at, au, O, u, v, o, P, av, aw, Q, ax, g, R, F, w, x int32
	var G, H, ay, az, aA, c, aB, j, S, h, T, U, y, I, z, J int32
	var K, V, aC, aD, aE, d, aF, k, W, i, X, f, e, A, aG, L int32
	var aH, aI, Y, p, B, aJ, Z, aa, ab, ac, ad, l, ae, af, aK, ag int32
	var ah, ai, aL, aj, aM, C, n, N int32
	_ = ar
	ak = m.G0
	q = ak - 16
	m.G0 = q
	if l2 == 20198636 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&16 == 0 {
		goto s
	}
	an = Fn3180(m, l0, l1, l2)
	a = m.M
	N = an
j:
	m.G0 = q + 16
	return N
r:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r&64 == 0 {
		goto t
	}
	if r&32 == 0 {
		goto u
	}
	D = l0 + 20
v:
	if l1 == 1 {
		v = 0
		goto k
	}
	E = 0
	if E < b {
		goto w
	}
	s = E
x:
	if b < 1 {
		u = s
		goto f
	}
	t = E
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(D+t))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[55]))))
	if au == 0 {
		goto z
	}
	O = t + 1
	if s == O {
		u = s
		goto f
	}
	t = O
	goto y
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = Fn4103(m, aq, 16859533, q)
	a = m.M
	N = ap
	goto j
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		goto l
	}
	if f < A {
		goto l
	}
	aG = Fn3182(m, l0)
	a = m.M
	n = aG
d:
	N = n
	goto j
t:
	Q = l0 + 28
	if r&32 != 0 {
		g = Q
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	g = ax
A:
	R = int32(uint32(r)>>2) & 7
	if l1 == 1 {
		I = 0
		goto m
	}
	F = 0
	if F < b {
		goto B
	}
	w = F
C:
	if b < 1 {
		y = w
		goto g
	}
	x = F
	G = 0
	H = g
D:
	switch R + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+G)))
	c = aA
n:
	if 127 < uint32(c) {
		goto G
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	T = aB
H:
	if T == 0 {
		goto I
	}
	U = x + 1
	if w == U {
		y = w
		goto g
	}
	x = U
	G = G + 4
	H = H + 2
	goto D
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	D = as
	goto v
k:
	o = b
J:
	P = o + -1
	if v <= P {
		goto K
	}
	f = o
	e = v
	goto c
w:
	s = b
	goto x
f:
	if l1 == 0 {
		f = b
		e = u
		goto c
	}
	v = u
	goto k
z:
	u = t
	goto f
L:
	f = o
	e = v
	goto c
K:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(D+-1+o))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[55]))))
	if aw != 0 {
		o = P
		goto J
	}
	goto L
m:
	z = b
	J = b<<1 + g + -2
	K = b<<2 + g + -4
M:
	V = z + -1
	if V < I {
		goto N
	}
	switch R + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	d = aE
o:
	if 127 < uint32(d) {
		goto Q
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	X = aF
R:
	if X != 0 {
		z = V
		J = J + -2
		K = K + -4
		goto M
	}
N:
	f = z
	e = I
	goto c
B:
	w = b
	goto C
g:
	if l1 == 0 {
		f = b
		e = y
		goto c
	}
	I = y
	goto m
I:
	y = x
	goto g
F:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	c = az
	goto n
E:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g+x))))
	c = ay
	goto n
G:
	j = 1
	if 5759 < c {
		goto S
	}
	S = c + -9
	if 23 < uint32(S) {
		goto p
	}
	if int32(1)<<(uint(S)%32)&16252959 == 0 {
		goto p
	}
	h = j
a:
	T = h
	goto H
h:
	h = 0
	goto a
p:
	if c == 133 {
		h = j
		goto a
	}
	if c == 160 {
		h = j
		goto a
	}
	goto h
S:
	switch c + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		h = j
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto h
	default:
	}
	if c == 5760 {
		h = j
		goto a
	}
	if c == 12288 {
		h = j
		goto a
	}
	goto h
P:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	d = aD
	goto o
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1+z))))
	d = aC
	goto o
Q:
	k = 1
	if 5759 < d {
		goto T
	}
	W = d + -9
	if 23 < uint32(W) {
		goto q
	}
	if int32(1)<<(uint(W)%32)&16252959 == 0 {
		goto q
	}
	i = k
b:
	X = i
	goto R
i:
	i = 0
	goto b
q:
	if d == 133 {
		i = k
		goto b
	}
	if d == 160 {
		i = k
		goto b
	}
	goto i
T:
	switch d + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		i = k
		goto b
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto i
	default:
	}
	if d == 5760 {
		i = k
		goto b
	}
	if d == 12288 {
		i = k
		goto b
	}
	goto i
l:
	if e < 0 {
		goto U
	}
	if f < A {
		goto V
	}
	L = A
W:
	if -1 < L {
		goto X
	}
U:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, aI, 16929449)
	a = m.M
	n = aH
	goto d
X:
	Y = 20275416
	if f < e {
		C = Y
		goto e
	}
	if A <= e {
		C = Y
		goto e
	}
	p = L - e
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if B&64 == 0 {
		goto Y
	}
	if B&32 == 0 {
		goto Z
	}
	Z = l0 + 20
aa:
	aa = Z + e
	if p != 1 {
		goto ab
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ac = ab & 255
	if ab < 0 {
		goto ac
	}
	ad = ac*24 + 20302276
ad:
	n = ad
	goto d
V:
	L = f
	goto W
e:
	n = C
	goto d
Y:
	ah = l0 + 28
	ai = int32(uint32(B)>>2) & 7
	if B&32 != 0 {
		aj = ah
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = aL
ae:
	aM = Fn3056(m, ai, aj+ai*e, p)
	a = m.M
	C = aM
	goto e
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Z = aJ
	goto aa
ab:
	l = Fn3042(m, p, 127)
	a = m.M
	if l != 0 {
		goto af
	}
	n = 0
	goto d
ac:
	ad = ac<<5 + 20301252
	goto ad
af:
	ae = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if ae&32 == 0 {
		goto ag
	}
	if ae&64 != 0 {
		goto ah
	}
	af = 28
ai:
	ag = l + af
aj:
	if p == 0 {
		C = l
		goto e
	}
	base.MemoryCopy(m, ag, aa, p)
	n = l
	goto d
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ag = aK
	goto aj
ah:
	af = 20
	goto ai
}
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aC, j, G, H, aD, I, t, u, aE, b, J, aF, aG, aH, aI, aJ int32
	var aK, K, L, N, O, aL, aM, v, aN, aO, P, Q, R, k, l, aP int32
	var n, aQ, f, aR, S, T, aS, aT, o, w, U, V, h, x, W, X int32
	var d, y, Y, Z, aU, g, aV, aa, ab, aW, aX, p, z, ac, ad, i int32
	var A, ae, af, e, B, ag, ah, aY, ai, C, aj, ak, aZ, a0, a1, r int32
	var a2, al, am, an, ao, a3, D, E, ap, a4, s, aq, ar, a5, as, q int32
	var at, a6, au, a7, av, F, aw, ax, ay, az, aA, aB, a8, c int32
	_, _ = aK, aO
	aC = m.G0
	j = aC - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	G = 1
	H = l6 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if aD < G {
		c = G
		goto a
	}
	I = 0
	t = I
	u = I
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l6+12)))
	b = *(*int32)(unsafe.Add(a, uint32(aE+t)))
	J = 4
	aF = *(*int32)(unsafe.Add(a, uint32(b+J)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if aG&J == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aH == 5 {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = l5
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = Fn4103(m, aJ, 16923643, j)
	a = m.M
	c = aI
a:
	m.G0 = j + 32
	return c
h:
	c = aA
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
p:
	L = 16
	N = *(*int32)(unsafe.Add(a, uint32(b+L)))
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if aL&L != 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aM
	v = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = Fn4103(m, aN, 17044184, j+16)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = v
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = v
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = v
	goto a
q:
	R = 32
	k = *(*int32)(unsafe.Add(a, uint32(b+R)))
	l = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+24)))
	n = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aQ = m.G0
	f = aQ - R
	m.G0 = f
	if n != 20198636 {
		goto r
	}
	d = 1
b:
	m.G0 = f + 32
	if d != -1 {
		goto s
	}
	y = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = y
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		c = y
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = y
	goto a
s:
	aU = m.G0
	g = aU - 32
	m.G0 = g
	if l != 20198636 {
		goto t
	}
	e = 1
c:
	m.G0 = g + 32
	if e != -1 {
		goto u
	}
	B = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		c = B
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		c = B
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = B
	goto a
r:
	aR = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aR != 20225472 {
		goto v
	}
	if l1 != 0 {
		goto w
	}
	d = 0
	goto b
v:
	if l1 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	aT = Fn873(m, 20293832, f+24, -2147483646, 0)
	a = m.M
	h = aT
e:
	if h != 0 {
		goto y
	}
	d = -1
	goto b
w:
	S = -1
	T = Fn3167(m, n, l1)
	a = m.M
	if T != S {
		goto z
	}
	aS = Fn4117(m)
	a = m.M
	if aS != 0 {
		d = S
		goto b
	}
z:
	d = base.B2i32(T == 0)
	goto b
x:
	o = Fn4415(m, 16839391, 16921707)
	a = m.M
	if o == 0 {
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	w = Fn876(m, o, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		h = w
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		h = w
		goto e
	}
	Fn2144(m, o)
	a = m.M
	h = w
	goto e
y:
	x = Fn2163(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		d = x
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		d = x
		goto b
	}
	Fn2144(m, h)
	a = m.M
	d = x
	goto b
u:
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = Fn589(m, aY, l0, aP)
	a = m.M
	if ai != -1 {
		goto A
	}
	C = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		c = C
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		c = C
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = C
	goto a
t:
	aV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aV != 20225472 {
		goto B
	}
	if l3 != 0 {
		goto C
	}
	e = 0
	goto c
B:
	if l3 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l
	aX = Fn873(m, 20293832, g+24, -2147483646, 0)
	a = m.M
	i = aX
f:
	if i != 0 {
		goto E
	}
	e = -1
	goto c
C:
	aa = -1
	ab = Fn3167(m, l, l3)
	a = m.M
	if ab != aa {
		goto F
	}
	aW = Fn4117(m)
	a = m.M
	if aW != 0 {
		e = aa
		goto c
	}
F:
	e = base.B2i32(ab == 0)
	goto c
D:
	p = Fn4415(m, 16839391, 16921707)
	a = m.M
	if p == 0 {
		e = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	z = Fn876(m, p, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		i = z
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		i = z
		goto f
	}
	Fn2144(m, p)
	a = m.M
	i = z
	goto f
E:
	A = Fn2163(m, i)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		e = A
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		e = A
		goto c
	}
	Fn2144(m, i)
	a = m.M
	e = A
	goto c
A:
	if k != 0 {
		goto G
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	as = -1
H:
	q = as
j:
	if q != -1 {
		goto k
	}
	at = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	au = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if au == at {
		av = at
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = a7
I:
	if av == 0 {
		goto k
	}
	F = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		c = F
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		c = F
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = F
	goto a
k:
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	if ai == 0 {
		goto d
	}
	if q == 0 {
		goto J
	}
	if l2 != q {
		goto d
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l7))) = b
	*(*int32)(unsafe.Add(a, uint32(l8))) = N
	c = 1
	goto a
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&1 == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, a1, 16951298)
		a = m.M
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if !(15 < uint32(r)) {
		a2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
		q = a2 * (1 - r&3)
		goto j
	}
	al = 3
	am = int32(uint32(r) >> (uint(al) % 32))
	an = r & al
	ao = am<<2 + k
	a3 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	D = a3
	E = ao + 4
	ap = am + -1
K:
	if 3 < uint32(D) {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	s = a4 | D<<30
	aq = ap + -1
	if 0 < aq {
		D = s
		E = E + -4
		ap = aq
		goto K
	}
	if s < 0 {
		goto L
	}
	q = s * (1 - an)
	goto j
g:
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, a5, 16803312)
	a = m.M
	goto i
L:
	if uint32(an) < 2 {
		goto g
	}
	ar = -2147483648
	if s == ar {
		as = ar
		goto H
	}
	goto g
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	aA = 1
	aB = u + aA
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB < a8 {
		t = t + 4
		u = aB
		goto m
	}
	goto h
	goto h
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, d, aN, R, h, S, g, t, T, U, V, W, u, X, v, j int32
	var Y, b, aO, aP, aQ, k, aR, Z, aa, ab, ac, aS, w, x, ad, aT int32
	var l, ae, af, aU, ag, n, ah, ai, aj, aV, ak, aW, al, y, am, an int32
	var z, A, ao, o, ap, aX, aY, aZ, e, a0, a1, a2, aq, a3, ar, as int32
	var B, C, D, p, i, c, at, q, r, E, F, au, av, aw, G, ax int32
	var a4, ay, H, I, a5, a6, az, a7, a8, a9, ba, J, K, L, aA, aB int32
	var aC, N, aD, bb, aE, O, P, bc, bd, be, s, aF, aG, aH, Q, bf int32
	var aI, aJ, aK, aL, bg, f int32
	_, _, _, _ = a3, ba, be, bf
	aM = m.G0
	d = aM - 64
	m.G0 = d
	if l3 != 0 {
		goto p
	}
	R = 0
q:
	if l3 != 0 {
		goto e
	}
	if l1 == 0 {
		goto e
	}
	if uint32(l2+-1) < 4 {
		g = l1
		goto r
	}
e:
	h = 0
	S = Fn4244(m, l1, l2, h, l3, 20229444, 1, 4, h, h, d+32)
	a = m.M
	if S == h {
		f = h
		goto a
	}
	g = S
r:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	T = 1
	U = R + l2
	V = U + -1
	if V != 0 {
		goto s
	}
	W = 20198636
	B = T
	C = W
	D = W
f:
	p = 0
	i = B
	c = C
	at = D
t:
	q = *(*int32)(unsafe.Add(a, uint32(t+4)))
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if q == r {
		s = q
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if E != 0 {
		goto u
	}
	F = q
v:
	if F != r {
		goto w
	}
	I = 1
h:
	if I == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	s = a5
g:
	if s != 0 {
		aF = s
		goto i
	}
	f = 0
a:
	m.G0 = d + 64
	return f
p:
	aN = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	R = aN
	goto q
s:
	u = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if u != 0 {
		goto y
	}
	v = V
	j = 20198636
z:
	Y = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if Y != 0 {
		goto A
	}
	an = v
	z = 1
B:
	A = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if A != 0 {
		goto C
	}
	ao = 20198636
D:
	o = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ap = 4
	aX = *(*int32)(unsafe.Add(a, uint32(o+ap)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&ap != 0 {
		p = o
		i = z
		c = j
		at = ao
		goto t
	}
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if o != 20198636 {
		goto E
	}
	aq = 16920033
F:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16924954
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17042840
	*(*int32)(unsafe.Add(a, uint32(e))) = 16877613
	a3 = Fn4103(m, a0, 16847981, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
j:
	B = ar
	C = as
	D = 20198636
	goto f
y:
	X = U + -2
	if X == 0 {
		ar = T
		as = u
		goto j
	}
	v = X
	j = u
	goto z
A:
	b = Fn507(m, Y)
	a = m.M
	if b == 0 {
		goto G
	}
	if b != 0 {
		goto H
	}
	Fn4147(m, 16960771, 714)
	a = m.M
k:
	ag = -1
I:
	n = ag
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	if n != -1 {
		y = n
		goto n
	}
G:
	aj = 0
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if ak == aj {
		al = aj
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = aW
J:
	if al == 0 {
		goto K
	}
	f = 0
	goto a
n:
	am = v + -1
	if am == 0 {
		ar = y
		as = j
		goto j
	}
	an = am
	z = y
	goto B
H:
	aO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&1 == 0 {
		aQ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, aQ, 16951298)
		a = m.M
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(k)) {
		aR = *(*int32)(unsafe.Add(a, uint32(b+12)))
		n = aR * (1 - k&3)
		goto l
	}
	Z = 3
	aa = int32(uint32(k) >> (uint(Z) % 32))
	ab = k & Z
	ac = aa<<2 + b
	aS = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	w = aS
	x = ac + 4
	ad = aa + -1
L:
	if 3 < uint32(w) {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	l = aT | w<<30
	ae = ad + -1
	if 0 < ae {
		w = l
		x = x + -4
		ad = ae
		goto L
	}
	if l < 0 {
		goto M
	}
	n = l * (1 - ab)
	goto l
b:
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aU, 16803312)
	a = m.M
	goto k
M:
	if uint32(ab) < 2 {
		goto b
	}
	af = -2147483648
	if l == af {
		ag = af
		goto I
	}
	goto b
K:
	y = -1
	goto n
C:
	if an == 1 {
		B = z
		C = j
		D = A
		goto f
	}
	ao = A
	goto D
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	aq = a2
	goto F
i:
	if p != 0 {
		goto N
	}
	aK = 0
	aL = i
O:
	bg = Fn3416(m, t, aF, aL, at, aK)
	a = m.M
	f = bg
	goto a
x:
	if c != 20198636 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[58]))
	s = a6
	goto g
c:
	I = H
	goto h
u:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if aw < 1 {
		H = av
		goto c
	}
	G = E + 16
	ax = aw
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 == r {
		goto R
	}
	ay = ax + -1
	if ay == 0 {
		H = av
		goto c
	}
	G = G + 4
	ax = ay
	goto Q
S:
	H = base.B2i32(r == 20217688)
	goto c
w:
	au = *(*int32)(unsafe.Add(a, uint32(F+128)))
	if au != 0 {
		F = au
		goto v
	}
	goto S
R:
	I = 1
	goto h
P:
	az = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+84)))
	if !(a8 < az) {
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		a9 = *(*int32)(unsafe.Add(a, _consts[2]))
		ba = Fn4103(m, a9, 17049998, d)
		a = m.M
		f = az
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[57]))
	K = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if K != 0 {
		goto T
	}
	L = c
U:
	if L != J {
		goto V
	}
	P = 1
o:
	if P != 0 {
		aF = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = Fn4103(m, bd, 17050331, d+16)
	a = m.M
	f = bc
	goto a
d:
	P = O
	goto o
T:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aC < 1 {
		O = aB
		goto d
	}
	N = K + 16
	aD = aC
W:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if bb == J {
		goto X
	}
	aE = aD + -1
	if aE == 0 {
		O = aB
		goto d
	}
	N = N + 4
	aD = aE
	goto W
Y:
	O = base.B2i32(J == 20217688)
	goto d
V:
	aA = *(*int32)(unsafe.Add(a, uint32(L+128)))
	if aA != 0 {
		L = aA
		goto U
	}
	goto Y
X:
	P = 1
	goto o
N:
	aG = 2
	if aG < i {
		goto Z
	}
	aH = aG
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bf = base.B2i32(0 < Q)
	if 0 < Q {
		goto ab
	}
	aI = i
ac:
	if 0 < Q {
		goto ad
	}
	aJ = 0
ae:
	aK = aJ
	aL = aI
	goto O
Z:
	aH = i
	goto aa
ab:
	aI = aH
	goto ac
ad:
	aJ = p
	goto ae
}
func Fn3571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, P, b, g, r, Q, l, s, R, S, T, U, V, n, W int32
	var X, t, Y, Z, o, c, u, d, v, aa, ab, w, x, y, e, z int32
	var ac, ad, A, B, ae, h, af, ag, C, D, ah, i, ai, aj, E, F int32
	var ak, j, al, am, G, H, an, k, ao, ap, I, J, f, K, L, N int32
	var O int32
	_, _ = U, Y
	if l1 == 0 {
		return 20198636
	}
	p = 16879720
	q = 0
	P = m.G0
	b = P - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(g+788)))
	if uint32(r) <= uint32(b) {
		n = q
		goto e
	}
	if uint32(b) < uint32(r+-16384) {
		n = q
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if uint32(b) < uint32(Q) {
		goto l
	}
	l = g + 44
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	R = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	S = base.I32_div_s(R-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int32)(unsafe.Add(a, _consts[40]))
	U = Fn4108(m, g, T, 16857192, b+16)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = V + -1
m:
	n = base.B2i32(s == 0)
e:
	m.G0 = b + 112
	if n != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+592)))
	o = 0
	c = Fn2626(m, Z, o, o)
	a = m.M
	if c == o {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		goto n
	}
	d = 20198636
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	ab = Fn2171(m, c, aa, d)
	a = m.M
	if ab == -1 {
		f = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y != 0 {
		goto q
	}
	e = 20198636
r:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
s:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+620)))
	ad = Fn2171(m, c, ac, e)
	a = m.M
	if ad == -1 {
		f = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = Fn1648(m, ae)
	a = m.M
	if h == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	ag = Fn2171(m, c, af, h)
	a = m.M
	if ag < 0 {
		f = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = Fn1648(m, ah)
	a = m.M
	if i == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	aj = Fn2171(m, c, ai, i)
	a = m.M
	if aj < 0 {
		f = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = Fn1648(m, ak)
	a = m.M
	if j == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	am = Fn2171(m, c, al, j)
	a = m.M
	if am < 0 {
		f = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = Fn1648(m, an)
	a = m.M
	if k == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	ap = Fn2171(m, c, ao, k)
	a = m.M
	if ap < 0 {
		f = k
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
k:
	return c
b:
	return 0
l:
	W = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	X = base.I32_div_s(W-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	t = b + 32
	Y = Fn12657(m, t, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = u
	goto o
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
q:
	e = y
	goto r
d:
	goto c
	goto c
}
func Fn3635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, P, a1, b, j, Q, a2, l, R, a3, a4, a5, a6, a7, v, a8 int32
	var a9, S, ba, bb, f, bc, T, bd, w, U, V, be, W, X, bf, bg int32
	var g, bh, bi, bj, bk, Y, Z, aa, x, ab, bl, bm, y, ac, bn, bo int32
	var ad, bp, ae, af, bq, ag, br, bs, ah, bt, c, n, o, ai, aj, z int32
	var ak, al, bu, bv, A, am, p, an, B, ao, ap, d, bw, aq, bx, C int32
	var ar, as, by, at, au, bz, bA, h, bB, bC, bD, bE, av, aw, ax, D int32
	var ay, bF, bG, E, az, bH, bI, aA, bJ, aB, aC, bK, aD, bL, bM, aE int32
	var bN, e, q, bO, F, aF, r, aG, aH, G, aI, aJ, bP, bQ, H, aK int32
	var bR, bS, s, aL, I, aM, aN, aO, bT, bU, J, aP, t, aQ, aR, K int32
	var aS, aT, bV, bW, L, aU, aV, bX, u, aW, aX, N, aY, aZ, bY, bZ int32
	var O, a0, k int32
	_, _ = a6, ba
	i = 0
	P = 16886299
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(j+788)))
	if uint32(Q) <= uint32(b) {
		v = i
		goto i
	}
	if uint32(b) < uint32(Q+-16384) {
		v = i
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if uint32(b) < uint32(a2) {
		goto p
	}
	l = j + 44
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	a4 = base.I32_div_s(a3-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[40]))
	a6 = Fn4108(m, j, a5, 16857192, b+16)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a7 + -1
q:
	v = base.B2i32(R == 0)
i:
	m.G0 = b + 112
	if v != 0 {
		k = i
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bb + -1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	}
a:
	k = 1
d:
	return k
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	a9 = base.I32_div_s(a8-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	S = b + 32
	ba = Fn12657(m, S, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if aW < 1 {
		goto a
	}
	aX = 0
	N = u + 8
	aY = aW
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aZ == 0 {
		O = aY
		goto j
	}
	bY = Fn3635(m, aZ, l1, l2)
	a = m.M
	if bY != 0 {
		goto y
	}
	return 0
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aV == 0 {
		goto a
	}
	bX = Fn3635(m, aV, l1, l2)
	a = m.M
	if bX != 0 {
		goto a
	}
	k = i
	goto d
u:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = Fn3630(m, bR, l1, l2)
	a = m.M
	if bS == 0 {
		k = i
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL < 1 {
		goto e
	}
	I = s + 8
	aM = 0
	aN = aL
z:
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if aO == 0 {
		J = aN
		goto k
	}
	bT = Fn3635(m, aO, l1, l2)
	a = m.M
	if bT != 0 {
		goto A
	}
	return 0
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if an < 1 {
		goto f
	}
	B = p + 8
	ao = 0
	ap = an
B:
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	if d == 0 {
		F = ap
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aq = 1
	if bw != 0 {
		e = aq
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bx + -3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		e = aq
	}
b:
	q = e
g:
	if q != 0 {
		goto E
	}
	return 0
s:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if ai < 1 {
		goto a
	}
	aj = 0
	z = o + 8
	ak = ai
F:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		A = ak
		goto m
	}
	bu = Fn3635(m, al, l1, l2)
	a = m.M
	if bu != 0 {
		goto G
	}
	return 0
r:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	T = 1
	if bc != 0 {
		c = T
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bd + -3 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		c = T
	}
c:
	n = c
h:
	if n != 0 {
		goto a
	}
	k = i
	goto d
H:
	x = 1
	ab = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32(x) < uint32(ab+-1) {
		c = x
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != 22 {
		c = x
		goto c
	}
	y = 0
	ac = f + 4
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	bo = Fn3639(m, bn, l1, y)
	a = m.M
	if bo == y {
		c = y
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bp != 22 {
		c = 1
		goto c
	}
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	bq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(bq+ae)))
	if ab != 1 {
		goto J
	}
	br = Fn531(m, af, ag)
	a = m.M
	ah = br
K:
	bt = Fn3638(m, f, ah, l1)
	a = m.M
	c = bt
	goto c
I:
	w = 1
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(w) < uint32(U+-3) {
		c = w
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+8)))
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if be != 22 {
		c = w
		goto c
	}
	W = 4
	X = *(*int32)(unsafe.Add(a, uint32(V+W)))
	if U != W {
		goto L
	}
	bf = Fn555(m, X)
	a = m.M
	g = bf
M:
	if g != 0 {
		goto N
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[59]))
	bj = Fn4122(m, bi)
	a = m.M
	if bj != 0 {
		c = bh
		goto c
	}
	Fn4127(m)
	a = m.M
	n = 1
	goto h
L:
	bg = Fn556(m, X)
	a = m.M
	g = bg
	goto M
N:
	bk = Fn4699(m, l1, g)
	a = m.M
	if -1 < bk {
		goto O
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		c = Y
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		c = Y
		goto c
	}
	Fn2144(m, g)
	a = m.M
	n = 0
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	n = 1
	goto h
J:
	bs = Fn529(m, af, ag)
	a = m.M
	ah = bs
	goto K
m:
	am = aj + 1
	if am < A {
		aj = am
		z = z + 4
		ak = A
		goto F
	}
	goto a
G:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	A = bv
	goto m
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG < 1 {
		goto a
	}
	aH = 0
	G = r + 8
	aI = aG
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aJ == 0 {
		H = aI
		goto n
	}
	bP = Fn3635(m, aJ, l1, l2)
	a = m.M
	if bP != 0 {
		goto Q
	}
	return 0
l:
	aF = ao + 1
	if aF < F {
		B = B + 4
		ao = aF
		ap = F
		goto B
	}
	goto f
E:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	F = bO
	goto l
C:
	D = 1
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if uint32(D) < uint32(ay+-1) {
		e = D
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG != 22 {
		e = D
		goto b
	}
	E = 0
	az = d + 4
	bH = *(*int32)(unsafe.Add(a, uint32(az)))
	bI = Fn3639(m, bH, l1, E)
	a = m.M
	if bI == E {
		e = E
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bJ != 22 {
		e = 1
		goto b
	}
	aB = 4
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB)))
	bK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(bK+aB)))
	if ay != 1 {
		goto R
	}
	bL = Fn531(m, aC, aD)
	a = m.M
	aE = bL
S:
	bN = Fn3638(m, d, aE, l1)
	a = m.M
	e = bN
	goto b
D:
	C = 1
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(C) < uint32(ar+-3) {
		e = C
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if by != 22 {
		e = C
		goto b
	}
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(as+at)))
	if ar != at {
		goto T
	}
	bz = Fn555(m, au)
	a = m.M
	h = bz
U:
	if h != 0 {
		goto V
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[59]))
	bD = Fn4122(m, bC)
	a = m.M
	if bD != 0 {
		e = bB
		goto b
	}
	Fn4127(m)
	a = m.M
	q = 1
	goto g
T:
	bA = Fn556(m, au)
	a = m.M
	h = bA
	goto U
V:
	bE = Fn4699(m, l1, h)
	a = m.M
	if -1 < bE {
		goto W
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		e = av
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		e = av
		goto b
	}
	Fn2144(m, h)
	a = m.M
	q = 0
	goto g
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = h
	q = 1
	goto g
R:
	bM = Fn529(m, aC, aD)
	a = m.M
	aE = bM
	goto S
n:
	aK = aH + 1
	if aK < H {
		aH = aK
		G = G + 4
		aI = H
		goto P
	}
	goto a
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	H = bQ
	goto n
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aQ < 1 {
		goto a
	}
	aR = 0
	K = t + 8
	aS = aQ
X:
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if aT == 0 {
		L = aS
		goto o
	}
	bV = Fn3635(m, aT, l1, l2)
	a = m.M
	if bV != 0 {
		goto Y
	}
	return 0
k:
	aP = aM + 1
	if aP < J {
		I = I + 4
		aM = aP
		aN = J
		goto z
	}
	goto e
A:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	J = bU
	goto k
o:
	aU = aR + 1
	if aU < L {
		aR = aU
		K = K + 4
		aS = L
		goto X
	}
	goto a
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	L = bW
	goto o
j:
	a0 = aX + 1
	if a0 < O {
		aX = a0
		N = N + 4
		aY = O
		goto x
	}
	goto a
y:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	O = bZ
	goto j
}
func Fn3665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aA, g, aB, aC, o, aD, aE, aF, aG, aH, aI, F, G, H, b int32
	var aJ, aK, p, q, aL, aM, I, J, x, j, K, L, N, O, P, y int32
	var Q, aN, R, aO, c, r, S, aP, T, U, V, W, aQ, aR, s, t int32
	var aS, aT, X, Y, z, k, Z, aa, ab, ac, ad, A, ae, aU, af, aV int32
	var f, u, ag, ah, ai, B, aj, ak, aW, aX, v, w, aY, aZ, al, am int32
	var C, l, an, ao, ap, aq, ar, D, as, a0, at, a1, n, au, av, h int32
	var a2, i, aw, ax, E, ay, az, a3, d int32
	e = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	if l2 == e {
		goto p
	}
	aB = 20309452
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	aC = m.G0
	o = aC - 16
	m.G0 = o
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if aE&4 == 0 {
		goto f
	}
	if l2 == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+84)))
	if aG&536870912 == 0 {
		goto f
	}
q:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	aI = Fn4235(m, 20309468, aH, l2, 0, 16874641, 20231136, o+12)
	a = m.M
	F = aI
r:
	m.G0 = o + 16
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, aB)
	a = m.M
g:
	if F == 0 {
		d = e
		goto a
	}
p:
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b != 0 {
		goto s
	}
	c = 20309452
b:
	if c == 0 {
		d = e
		goto a
	}
	if b < 1 {
		goto t
	}
	r = 16
	S = b
u:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	T = Fn571(m, aP)
	a = m.M
	if T != 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		d = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		d = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = e
a:
	m.G0 = g + 16
	return d
f:
	Fn4147(m, 16961155, 1435)
	a = m.M
	F = 0
	goto r
s:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(b) {
		goto w
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aK + b<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	if q == aJ {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))) = aM + -1
	Fn2197(m, q)
	a = m.M
	x = q
x:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	j = x
y:
	K = b << 2
	if K == 0 {
		goto z
	}
	base.MemoryFill(m, j+16, int32(0), K)
z:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	y = j + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = y
	Q = j + -4
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aN&3
	R = L + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = y
	c = j
	goto b
i:
	c = 0
	goto b
A:
	J = Fn4137(m)
	a = m.M
	if J != 0 {
		j = J
		goto y
	}
	goto i
h:
	I = Fn4222(m, 20216096, b)
	a = m.M
	if I != 0 {
		x = I
		goto x
	}
	goto i
w:
	if 536870907 < uint32(b) {
		goto A
	}
	goto h
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	i = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if i != 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	E = 0
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		d = E
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		d = E
		goto a
	}
	Fn2144(m, h)
	a = m.M
	d = E
	goto a
k:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = e
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		d = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = e
	goto a
t:
	if b != 0 {
		goto C
	}
	n = 20309452
d:
	if n != 0 {
		h = n
		goto c
	}
	goto k
D:
	if b != 0 {
		goto E
	}
	f = 20309452
e:
	if f == 0 {
		goto k
	}
	if b == 1 {
		aj = 0
		goto F
	}
	u = f + 20
	ag = 0
G:
	ah = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(u+-4))) = 20198636
	ai = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = 20198636
	B = ag + 2
	if b&2147483646 != B {
		u = u + 8
		ag = B
		goto G
	}
	if b&1 == 0 {
		h = f
		goto c
	}
	aj = B
F:
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < ak {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ak + 1
J:
	*(*int32)(unsafe.Add(a, uint32(f+16+aj<<2))) = 20198636
	h = f
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c+r))) = T
	W = S + -1
	if W != 0 {
		r = r + 4
		S = W
		goto u
	}
	goto D
E:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		f = 0
		goto e
	}
	if 20 < uint32(b) {
		goto K
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	s = aR + b<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	if t == aQ {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20]))) = aT + -1
	Fn2197(m, t)
	a = m.M
	z = t
L:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = -1
	k = z
M:
	Z = b << 2
	if Z == 0 {
		goto N
	}
	base.MemoryFill(m, k+16, int32(0), Z)
N:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	A = k + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	ae = k + -4
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aU&3
	af = aa + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	f = k
	goto e
m:
	f = 0
	goto e
O:
	Y = Fn4137(m)
	a = m.M
	if Y != 0 {
		k = Y
		goto M
	}
	goto m
l:
	X = Fn4222(m, 20216096, b)
	a = m.M
	if X != 0 {
		z = X
		goto L
	}
	goto m
K:
	if 536870907 < uint32(b) {
		goto O
	}
	goto l
C:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		n = 0
		goto d
	}
	if 20 < uint32(b) {
		goto P
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aX + b<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	if w == aW {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))) = aZ + -1
	Fn2197(m, w)
	a = m.M
	C = w
Q:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = -1
	l = C
R:
	an = b << 2
	if an == 0 {
		goto S
	}
	base.MemoryFill(m, l+16, int32(0), an)
S:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+3836)))
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	D = l + -8
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	as = l + -4
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | a0&3
	at = ao + 3824
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = D
	n = l
	goto d
o:
	n = 0
	goto d
T:
	am = Fn4137(m)
	a = m.M
	if am != 0 {
		l = am
		goto R
	}
	goto o
n:
	al = Fn4222(m, 20216096, b)
	a = m.M
	if al != 0 {
		C = al
		goto Q
	}
	goto o
P:
	if 536870907 < uint32(b) {
		goto T
	}
	goto n
B:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = h
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = a3
	d = i
	goto a
}
func Fn3876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, b, ar, h, J, as, at, u, au, av, aw, ax, k, K, ay, L int32
	var d, N, v, az, aA, O, aB, P, Q, l, w, i, R, aC, aD, x int32
	var aE, S, aF, aG, aH, n, T, aI, U, e, V, y, aJ, aK, W, aL int32
	var X, Y, o, z, j, Z, aM, aN, A, aO, aP, aQ, aR, p, B, aa int32
	var aS, f, ab, C, aT, aU, ac, aV, ad, ae, q, D, r, E, af, F int32
	var ag, aW, aX, ah, ai, aY, aZ, G, a0, a1, a2, a3, s, aj, a4, ak int32
	var g, al, H, a5, a6, am, a7, an, ao, t, I, ap, c int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br int64
	aq = m.G0
	b = aq - 80
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ar + -28 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	ai = -1
	aY = Fn3830(m, l0, l1)
	a = m.M
	if aY == ai {
		c = ai
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	G = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	s = -1
	aj = 0
	a4 = m.G0
	ak = 16
	g = a4 - ak
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	al = G + 8
	bp = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bp
	H = G + ak
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = Fn3828(m, g, a5+1)
	a = m.M
	if a6 == s {
		I = s
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = a7
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ao
	if ao == 0 {
		I = s
		goto b
	}
	t = am + an*44
	*(*int32)(unsafe.Add(a, uint32(t))) = 29
	*(*int32)(unsafe.Add(a, uint32(t+4))) = aj
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(t+8))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = br
	I = 0
b:
	m.G0 = g + 16
	if I == -1 {
		goto h
	}
	ap = aj
i:
	c = ap
a:
	m.G0 = b + 80
	return c
f:
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if E == r {
		c = r
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af < 1 {
		c = r
		goto a
	}
	F = E + 8
	ag = af
j:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	aX = Fn3876(m, l0, aW)
	a = m.M
	if aX == -1 {
		goto k
	}
	ah = ag + -1
	if ah == 0 {
		c = r
		goto a
	}
	F = F + 4
	ag = ah
	goto j
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 0 {
		goto l
	}
	J = -1
	as = Fn3830(m, l0, h)
	a = m.M
	if as == J {
		c = J
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	u = *(*int32)(unsafe.Add(a, uint32(at+28)))
	au = *(*int32)(unsafe.Add(a, uint32(h+24)))
	av = *(*int32)(unsafe.Add(a, uint32(h+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	k = -1
	K = b + 48
	ay = m.G0
	L = 16
	d = ay - L
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	N = u + 8
	ba = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ba
	v = u + L
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = Fn3828(m, d, az+1)
	a = m.M
	if aA == k {
		w = k
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = aB
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	if Q == 0 {
		w = k
		goto c
	}
	l = O + P*44
	*(*int32)(unsafe.Add(a, uint32(l))) = 29
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = bc
	w = 0
c:
	m.G0 = d + 16
	if w == -1 {
		c = k
		goto a
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i == 0 {
		goto m
	}
	R = -1
	aC = Fn3830(m, l0, i)
	a = m.M
	if aC == R {
		c = R
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	x = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	aE = *(*int32)(unsafe.Add(a, uint32(i+24)))
	S = 32
	aF = *(*int32)(unsafe.Add(a, uint32(i+S)))
	aG = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aH = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	n = -1
	T = b + S
	aI = m.G0
	U = 16
	e = aI - U
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	V = x + 8
	bf = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bf
	y = x + U
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = Fn3828(m, e, aJ+1)
	a = m.M
	if aK == n {
		z = n
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = aL
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y == 0 {
		z = n
		goto d
	}
	o = W + X*44
	*(*int32)(unsafe.Add(a, uint32(o))) = 29
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	bg = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(o+8))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = bh
	z = 0
d:
	m.G0 = e + 16
	if z == -1 {
		c = n
		goto a
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if j == 0 {
		goto n
	}
	Z = -1
	aM = Fn3830(m, l0, j)
	a = m.M
	if aM == Z {
		c = Z
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	A = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(j+32)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	p = -1
	B = 16
	aa = b + B
	aS = m.G0
	f = aS - B
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	ab = A + 8
	bk = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bk
	C = A + B
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	aU = Fn3828(m, f, aT+1)
	a = m.M
	if aU == p {
		D = p
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = aV
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	if ae == 0 {
		D = p
		goto e
	}
	q = ac + ad*44
	*(*int32)(unsafe.Add(a, uint32(q))) = 29
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
	bl = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(q+8))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(q+16))) = bm
	D = 0
e:
	m.G0 = f + 16
	if D == -1 {
		c = p
		goto a
	}
n:
	c = 0
	goto a
k:
	c = -1
	goto a
h:
	ap = s
	goto i
}
func Fn3913(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, a0, c, e, a1, Z, t, a2, u, aa, G, a3, H, I, a4, v int32
	var a5, a6, w, a7, J, ab, a8, a9, x, ac, K, ba, L, N, bb, y int32
	var bc, bd, O, n, ad, be, bf, bg, o, bh, ae, bi, p, af, bj, bk int32
	var ag, ah, P, ai, aj, bl, bm, ak, Q, al, am, d, bn, an, bo, j int32
	var bp, bq, br, bs, bt, ao, bu, bv, bw, bx, by, bz, z, R, bA, bB int32
	var ap, aq, ar, as, at, A, au, av, aw, ax, S, ay, az, B, q, bC int32
	var bD, h, aA, f, bE, aB, bF, k, aC, bG, bH, T, aD, aE, bI, r int32
	var aF, b, aG, bJ, l, bK, bL, bM, bN, bO, aH, bP, bQ, bR, bS, bT int32
	var bU, C, U, bV, bW, aI, aJ, aK, aL, aM, D, aN, aO, aP, aQ, V int32
	var aR, aS, E, s, bX, bY, i, aT, aU, bZ, aV, aW, b0, aX, W, aY int32
	var X, aZ, F, g int32
	_, _, _, _, _, _, _, _ = bt, by, bC, bD, bO, bT, bX, bY
	Y = 0
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a1 == Y {
		g = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	t = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if t < 2 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	u = *(*int32)(unsafe.Add(a, uint32(a2+t<<2+-4)))
	aa = 16795467
	G = 16800297
	if u == 0 {
		v = G
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a3 != 20155396 {
		v = G
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if H == 0 {
		v = G
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if I == 0 {
		goto v
	}
	a4 = Fn12679(m, aa, I)
	a = m.M
	if a4 != 0 {
		goto i
	}
	w = H
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if a7 != 6 {
		n = w
		goto k
	}
	if t != 2 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+720)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if ab < 1073741824 {
		X = J
		aZ = ab
		goto l
	}
	F = J
h:
	*(*int32)(unsafe.Add(a, uint32(e+724))) = F
	g = 0
a:
	m.G0 = c + 16
	return g
l:
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ + 1
	F = X
	goto h
m:
	W = *(*int32)(unsafe.Add(a, uint32(e+720)))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aY {
		F = W
		goto h
	}
	X = W
	aZ = aY
	goto l
e:
	aG = 20303380
	bJ = m.G0
	l = bJ - 32
	m.G0 = l
	bK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+87))))
	if bL&16 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	bO = Fn4103(m, bN, 16974082, l)
	a = m.M
	i = bM
b:
	m.G0 = l + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		aV = i
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto z
	}
	Fn2144(m, b)
	a = m.M
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = bZ
y:
	aW = -1
	if aV == 0 {
		g = aW
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e+720)))
	Fn3176(m, c+12, b0)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX != 0 {
		F = aX
		goto h
	}
	g = aW
	goto a
A:
	if f == 0 {
		goto m
	}
	b = f
	goto e
u:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(bI+20)))
	if r == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		b = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
	b = r
	goto e
k:
	ad = -1
	be = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if 2 < uint32(be+ad) {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(e+720)))
	o = Fn4998(m, bf, bg)
	a = m.M
	if o == 0 {
		g = ad
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = 0
	bi = m.G0
	p = bi - 16
	m.G0 = p
	af = 12
	bj = *(*int32)(unsafe.Add(a, uint32(bh+af)))
	bk = Fn1799(m, bj, o, p+af)
	a = m.M
	if bk < ae {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == 0 {
		ak = ae
		goto o
	}
	ah = Fn1654(m, ag)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aj
	if aj != 0 {
		goto p
	}
	Fn2144(m, P)
	a = m.M
p:
	if -1 < ah {
		ak = ah
		goto o
	}
	bl = Fn4117(m)
	a = m.M
	if bl != 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bm, 16892806)
	a = m.M
n:
	Q = -1
C:
	m.G0 = p + 16
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto q
	}
	Fn2144(m, o)
	a = m.M
q:
	switch Q + 1 {
	case 0:
		g = Q
		goto a
	default:
	case 3:
		f = 0
		goto f
	}
B:
	d = *(*int32)(unsafe.Add(a, uint32(n+724)))
	bn = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if 2 < uint32(bn+-2) {
		goto D
	}
	an = 20275384
	bo = m.G0
	j = bo - 32
	m.G0 = j
	bp = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+87))))
	if bq&16 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = Fn4103(m, bs, 16974082, j)
	a = m.M
	h = br
c:
	m.G0 = j + 32
	if h != 0 {
		f = h
		goto f
	}
	g = -1
	goto a
d:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a6, v)
	a = m.M
	w = a5
	goto j
i:
	v = 16921896
	goto d
v:
	if aa == I {
		w = H
		goto j
	}
	goto i
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	x = *(*int32)(unsafe.Add(a, uint32(a9+t<<2+-8)))
	ac = 16795467
	K = 16800297
	if x == 0 {
		y = K
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ba != 20155396 {
		y = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if L == 0 {
		y = K
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if N == 0 {
		goto F
	}
	bb = Fn12679(m, ac, N)
	a = m.M
	if bb != 0 {
		goto r
	}
	O = L
s:
	n = O
	goto k
g:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bd, y)
	a = m.M
	O = bc
	goto s
r:
	y = 16921896
	goto g
F:
	if ac == N {
		O = L
		goto s
	}
	goto r
f:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	if aB == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	bF = m.G0
	k = bF - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	aC = k + 12
	Fn2994(m, aC)
	a = m.M
	bG = Fn3065(m, aC, 16970236, c)
	a = m.M
	if -1 < bG {
		goto G
	}
	Fn2998(m, k+12)
	a = m.M
	T = 0
H:
	m.G0 = k + 48
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto t
	}
	Fn2144(m, f)
	a = m.M
t:
	if T != 0 {
		b = T
		goto e
	}
	g = -1
	goto a
o:
	Q = int32(uint32(ak)>>12) & 15
	goto C
D:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
	f = d
	goto f
E:
	ao = *(*int32)(unsafe.Add(a, _consts[64]))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if bu&16 == 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(ao+12)))
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = bv
		bw = 0
		bx = *(*int32)(unsafe.Add(a, _consts[2]))
		by = Fn4103(m, bx, 16859611, j+16)
		a = m.M
		h = bw
		goto c
	}
	if d == 20275416 {
		bz = Fn3076(m, an)
		a = m.M
		h = bz
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	R = *(*int32)(unsafe.Add(a, _consts[65]))
	if !(z <= R^2147483647) {
		bA = 0
		bB = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, bB, 16803190)
		a = m.M
		h = bA
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ap&64 != 0 {
		A = 127
		goto I
	}
	aq = 2
	ar = int32(uint32(ap)>>(uint(aq)%32)) & 7
	if ar == aq {
		goto J
	}
	as = 1114111
K:
	if ar == 1 {
		goto L
	}
	at = as
M:
	A = at
I:
	au = *(*int32)(unsafe.Add(a, _consts[66]))
	if au&64 != 0 {
		az = A
		goto N
	}
	av = 2
	aw = int32(uint32(au)>>(uint(av)%32)) & 7
	if aw == av {
		goto O
	}
	ax = 1114111
P:
	if aw == 1 {
		goto Q
	}
	S = ax
R:
	if uint32(S) < uint32(A) {
		goto S
	}
	ay = S
T:
	az = ay
N:
	B = Fn3042(m, R+z, az)
	a = m.M
	if B != 0 {
		goto U
	}
	h = 0
	goto c
J:
	as = 65535
	goto K
L:
	at = 255
	goto M
O:
	ax = 65535
	goto P
Q:
	S = 255
	goto R
S:
	ay = A
	goto T
U:
	q = 0
	bC = Fn3043(m, B, q, d, q, z, q)
	a = m.M
	bD = Fn3043(m, B, z, an, q, R, q)
	a = m.M
	h = B
	goto c
G:
	bH = Fn3011(m, k+12)
	a = m.M
	T = bH
	goto H
x:
	aH = *(*int32)(unsafe.Add(a, _consts[61]))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if bP&16 == 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = bQ
		bR = 0
		bS = *(*int32)(unsafe.Add(a, _consts[2]))
		bT = Fn4103(m, bS, 16859611, l+16)
		a = m.M
		i = bR
		goto b
	}
	if b == 20275416 {
		bU = Fn3076(m, aG)
		a = m.M
		i = bU
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	U = *(*int32)(unsafe.Add(a, _consts[62]))
	if !(C <= U^2147483647) {
		bV = 0
		bW = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, bW, 16803190)
		a = m.M
		i = bV
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aI&64 != 0 {
		D = 127
		goto V
	}
	aJ = 2
	aK = int32(uint32(aI)>>(uint(aJ)%32)) & 7
	if aK == aJ {
		goto W
	}
	aL = 1114111
X:
	if aK == 1 {
		goto Y
	}
	aM = aL
Z:
	D = aM
V:
	aN = *(*int32)(unsafe.Add(a, _consts[63]))
	if aN&64 != 0 {
		aS = D
		goto aa
	}
	aO = 2
	aP = int32(uint32(aN)>>(uint(aO)%32)) & 7
	if aP == aO {
		goto ab
	}
	aQ = 1114111
ac:
	if aP == 1 {
		goto ad
	}
	V = aQ
ae:
	if uint32(V) < uint32(D) {
		goto af
	}
	aR = V
ag:
	aS = aR
aa:
	E = Fn3042(m, U+C, aS)
	a = m.M
	if E != 0 {
		goto ah
	}
	i = 0
	goto b
W:
	aL = 65535
	goto X
Y:
	aM = 255
	goto Z
ab:
	aQ = 65535
	goto ac
ad:
	V = 255
	goto ae
af:
	aR = D
	goto ag
ah:
	s = 0
	bX = Fn3043(m, E, s, b, s, C, s)
	a = m.M
	bY = Fn3043(m, E, C, aG, s, U, s)
	a = m.M
	i = E
	goto b
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, k, e, by, f, ag, g, bz, a3, bA, a4, bB, a5, a6, bC, a7 int32
	var h, a8, ah, bD, d, bE, bF, i, a9, ai, ba, bG, bb, bH, bc, bI int32
	var aj, l, bJ, bd, ak, be, j, bK, b, al, n, am, an, ao, o, bf int32
	var p, q, ap, r, aq, ar, as, s, bg, t, u, at, v, au, av, aw int32
	var w, bh, x, y, ax, z, ay, az, aA, A, bi, B, C, aB, D, aC int32
	var aD, aE, E, bj, F, G, aF, H, aG, aH, aI, I, bk, J, K, aJ int32
	var L, aK, aL, aM, N, bl, O, P, aN, Q, aO, aP, aQ, R, bm, S int32
	var T, aR, U, aS, aT, aU, V, bn, W, X, aV, Y, aW, aX, aY, Z int32
	var bo, aa, ab, bL, bp, aZ, ac, a0, a1, a2, ad, bq, ae, af, bM, bN int32
	var bO, br, bP, bQ, bs, bR, bt, bS, bT, bU, bV, bW, bu, bv, c int32
	var bw int64
	_ = bM
	bx = m.G0
	k = bx - 16
	m.G0 = k
	bw = -1
	*(*int64)(unsafe.Add(a, uint32(l2+4))) = bw
	*(*int64)(unsafe.Add(a, uint32(l2+12))) = bw
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	e = 1
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < uint32(by+-1) {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 0 {
		c = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag == 0 {
		c = e
		goto a
	}
	g = 0
	if f == g {
		h = g
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz == 0 {
		h = g
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if bA != 25 {
		h = g
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if bB != 22 {
		h = g
		goto c
	}
	a5 = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+a5)))
	bC = *(*int32)(unsafe.Add(a, uint32(a6+a5)))
	if bC == 20225472 {
		goto q
	}
	a7 = 0
r:
	h = a7
c:
	a8 = base.B2i32(h != 0)
	if ag <= a8 {
		c = e
		goto a
	}
	ah = a8
s:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(bD+ah<<2+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE == 22 {
		goto t
	}
	c = 1
a:
	m.G0 = k + 16
	return c
q:
	a7 = a6
	goto r
u:
	c = bu
	goto a
t:
	bF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bF != 0 {
		c = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if i == 0 {
		c = 1
		goto a
	}
	a9 = 16966529
	ai = 0
	ba = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ba&64 == ai {
		aj = ai
		goto o
	}
	bG = Fn12685(m, a9)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bG != bb {
		aj = ai
		goto o
	}
	if ba&32 == 0 {
		goto v
	}
	bc = i + 20
w:
	bI = Fn12675(m, bc, a9, bb)
	a = m.M
	aj = base.B2i32(bI == 0)
o:
	if aj == 0 {
		c = 1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bJ < 1 {
		goto p
	}
	bd = 0
	ak = l + 8
	be = bd
x:
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	b = Fn3114(m, bK, 0)
	a = m.M
	if b == 0 {
		c = bd
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n == 0 {
		p = al
		q = n
		goto d
	}
	if n != al&255 {
		p = al
		q = n
		goto d
	}
	am = b + 1
	an = 16843874
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if o == 0 {
		p = ao
		q = o
		goto d
	}
	bf = 1
	if o == ao&255 {
		am = am + bf
		an = an + bf
		goto y
	}
	p = ao
	q = o
d:
	if q-p&255 == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r == 0 {
		t = ap
		u = r
		goto e
	}
	if r != ap&255 {
		t = ap
		u = r
		goto e
	}
	aq = b + 1
	ar = 16809792
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if s == 0 {
		t = as
		u = s
		goto e
	}
	bg = 1
	if s == as&255 {
		aq = aq + bg
		ar = ar + bg
		goto z
	}
	t = as
	u = s
e:
	if u-t&255 == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if v == 0 {
		x = at
		y = v
		goto f
	}
	if v != at&255 {
		x = at
		y = v
		goto f
	}
	au = b + 1
	av = 16888023
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if w == 0 {
		x = aw
		y = w
		goto f
	}
	bh = 1
	if w == aw&255 {
		au = au + bh
		av = av + bh
		goto A
	}
	x = aw
	y = w
f:
	if y-x&255 == 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z == 0 {
		B = ax
		C = z
		goto g
	}
	if z != ax&255 {
		B = ax
		C = z
		goto g
	}
	ay = b + 1
	az = 16789138
B:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if A == 0 {
		B = aA
		C = A
		goto g
	}
	bi = 1
	if A == aA&255 {
		ay = ay + bi
		az = az + bi
		goto B
	}
	B = aA
	C = A
g:
	if C-B&255 == 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D == 0 {
		F = aB
		G = D
		goto h
	}
	if D != aB&255 {
		F = aB
		G = D
		goto h
	}
	aC = b + 1
	aD = 16793310
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if E == 0 {
		F = aE
		G = E
		goto h
	}
	bj = 1
	if E == aE&255 {
		aC = aC + bj
		aD = aD + bj
		goto C
	}
	F = aE
	G = E
h:
	if G-F&255 == 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if H == 0 {
		J = aF
		K = H
		goto i
	}
	if H != aF&255 {
		J = aF
		K = H
		goto i
	}
	aG = b + 1
	aH = 16879800
D:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if I == 0 {
		J = aI
		K = I
		goto i
	}
	bk = 1
	if I == aI&255 {
		aG = aG + bk
		aH = aH + bk
		goto D
	}
	J = aI
	K = I
i:
	if K-J&255 == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if L == 0 {
		O = aJ
		P = L
		goto j
	}
	if L != aJ&255 {
		O = aJ
		P = L
		goto j
	}
	aK = b + 1
	aL = 16837198
E:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if N == 0 {
		O = aM
		P = N
		goto j
	}
	bl = 1
	if N == aM&255 {
		aK = aK + bl
		aL = aL + bl
		goto E
	}
	O = aM
	P = N
j:
	if P-O&255 == 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q == 0 {
		S = aN
		T = Q
		goto k
	}
	if Q != aN&255 {
		S = aN
		T = Q
		goto k
	}
	aO = b + 1
	aP = 16986832
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if R == 0 {
		S = aQ
		T = R
		goto k
	}
	bm = 1
	if R == aQ&255 {
		aO = aO + bm
		aP = aP + bm
		goto F
	}
	S = aQ
	T = R
k:
	if T-S&255 != 0 {
		goto G
	}
	bs = 4194304
H:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR | bs
b:
	bt = be + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if bt < bS {
		ak = ak + 4
		be = bt
		goto x
	}
p:
	bT = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bU = *(*int32)(unsafe.Add(a, uint32(d+40)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+36)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+44)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = bW
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = bV
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = bU
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = bT
	bu = 1
	bv = ah + bu
	if bv != ag {
		ah = bv
		goto s
	}
	goto u
v:
	bH = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bc = bH
	goto w
G:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U == 0 {
		W = aR
		X = U
		goto l
	}
	if U != aR&255 {
		W = aR
		X = U
		goto l
	}
	aS = b + 1
	aT = 16873798
I:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if V == 0 {
		W = aU
		X = V
		goto l
	}
	bn = 1
	if V == aU&255 {
		aS = aS + bn
		aT = aT + bn
		goto I
	}
	W = aU
	X = V
l:
	if X-W&255 == 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y == 0 {
		aa = aV
		ab = Y
		goto m
	}
	if Y != aV&255 {
		aa = aV
		ab = Y
		goto m
	}
	aW = b + 1
	aX = 16835252
J:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if Z == 0 {
		aa = aY
		ab = Z
		goto m
	}
	bo = 1
	if Z == aY&255 {
		aW = aW + bo
		aX = aX + bo
		goto J
	}
	aa = aY
	ab = Z
m:
	if ab-aa&255 == 0 {
		bs = 16777216
		goto H
	}
	bL = 0
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac == bL {
		ae = aZ
		af = ac
		goto n
	}
	if ac != aZ&255 {
		ae = aZ
		af = ac
		goto n
	}
	a0 = b + 1
	a1 = 16845736
K:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ad == 0 {
		ae = a2
		af = ad
		goto n
	}
	bq = 1
	if ad == a2&255 {
		a0 = a0 + bq
		a1 = a1 + bq
		goto K
	}
	ae = a2
	af = ad
n:
	if af-ae&255 != 0 {
		goto L
	}
	Fn4116(m, bp, 16936421)
	a = m.M
M:
	bN = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(j+12)))
	br = 1
	bP = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bQ = *(*int32)(unsafe.Add(a, uint32(j+20)))
	Fn4157(m, l1, bN, bO+br, bP, bQ+br)
	a = m.M
	c = 0
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	bM = Fn4103(m, bp, 16951958, k)
	a = m.M
	goto M
}
func Fn4678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, au, av, D, E, F, n, o, c, G, aw, ax, H, I, J, p int32
	var q, d, K, ay, az, L, N, O, r, s, e, P, aA, aB, Q, R int32
	var S, t, u, f, T, aC, aD, U, V, W, v, w, g, X, aE, aF int32
	var Y, Z, aa, x, y, h, ab, aG, aH, aI, aJ, ac, aK, z, ad, ae int32
	var aL, i, aM, af, ag, A, ah, ai, b, aj, aN, ak, j, al, B, aO int32
	var aP, k, am, aQ, an, ao, ap, aq, aR, ar, l, as, aS int32
	var at int64
	C = l1 + 256
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if au == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn12725(m, av)
	a = m.M
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = Fn12700(m, E)
	a = m.M
	if 536870910 < uint32(F) {
		c = D
		goto b
	}
	n = F<<2 + 4
	o = Fn12722(m, n)
	a = m.M
	if o == 0 {
		c = D
		goto b
	}
	if n == 0 {
		goto i
	}
	base.MemoryCopy(m, o, E, n)
i:
	c = o
b:
	*(*int32)(unsafe.Add(a, _consts[78])) = c
	if c == 0 {
		goto a
	}
h:
	G = l1 + 264
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if aw == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn12725(m, ax)
	a = m.M
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	J = Fn12700(m, I)
	a = m.M
	if 536870910 < uint32(J) {
		d = H
		goto c
	}
	p = J<<2 + 4
	q = Fn12722(m, p)
	a = m.M
	if q == 0 {
		d = H
		goto c
	}
	if p == 0 {
		goto k
	}
	base.MemoryCopy(m, q, I, p)
k:
	d = q
c:
	*(*int32)(unsafe.Add(a, _consts[79])) = d
	if d == 0 {
		goto a
	}
j:
	K = l1 + 244
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn12725(m, az)
	a = m.M
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = Fn12700(m, N)
	a = m.M
	if 536870910 < uint32(O) {
		e = L
		goto d
	}
	r = O<<2 + 4
	s = Fn12722(m, r)
	a = m.M
	if s == 0 {
		e = L
		goto d
	}
	if r == 0 {
		goto m
	}
	base.MemoryCopy(m, s, N, r)
m:
	e = s
d:
	*(*int32)(unsafe.Add(a, _consts[80])) = e
	if e == 0 {
		goto a
	}
l:
	P = l1 + 216
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if aA == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn12725(m, aB)
	a = m.M
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	S = Fn12700(m, R)
	a = m.M
	if 536870910 < uint32(S) {
		f = Q
		goto e
	}
	t = S<<2 + 4
	u = Fn12722(m, t)
	a = m.M
	if u == 0 {
		f = Q
		goto e
	}
	if t == 0 {
		goto o
	}
	base.MemoryCopy(m, u, R, t)
o:
	f = u
e:
	*(*int32)(unsafe.Add(a, _consts[81])) = f
	if f == 0 {
		goto a
	}
n:
	T = l1 + 224
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if aC == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn12725(m, aD)
	a = m.M
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	W = Fn12700(m, V)
	a = m.M
	if 536870910 < uint32(W) {
		g = U
		goto f
	}
	v = W<<2 + 4
	w = Fn12722(m, v)
	a = m.M
	if w == 0 {
		g = U
		goto f
	}
	if v == 0 {
		goto q
	}
	base.MemoryCopy(m, w, V, v)
q:
	g = w
f:
	*(*int32)(unsafe.Add(a, _consts[82])) = g
	if g == 0 {
		goto a
	}
p:
	X = l1 + 248
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn12725(m, aF)
	a = m.M
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = Fn12700(m, Z)
	a = m.M
	if 536870910 < uint32(aa) {
		h = Y
		goto g
	}
	x = aa<<2 + 4
	y = Fn12722(m, x)
	a = m.M
	if y == 0 {
		h = Y
		goto g
	}
	if x == 0 {
		goto s
	}
	base.MemoryCopy(m, y, Z, x)
s:
	h = y
g:
	*(*int32)(unsafe.Add(a, _consts[83])) = h
	if h == 0 {
		goto a
	}
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+300)))
	if ab < 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = ab
t:
	aG = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn12725(m, aG)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn12725(m, aI)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = aJ
	ac = *(*int32)(unsafe.Add(a, uint32(l1+236)))
	if 1 <= ac {
		goto u
	}
	A = 4
v:
	ah = 1
	if uint32(ah) < uint32(A) {
		goto w
	}
	ai = ah
x:
	b = Fn12722(m, ai)
	a = m.M
	if b == 0 {
		goto a
	}
	aj = l1 + 236
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aN < 1 {
		ar = b
		goto y
	}
	ak = 0
	j = b
	al = ak
	B = ak
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+240)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+B)))
	k = 0
A:
	am = *(*int32)(unsafe.Add(a, uint32(aP+k)))
	*(*int32)(unsafe.Add(a, uint32(j+k))) = am
	if am != 0 {
		k = k + 4
		goto A
	}
	aQ = Fn12700(m, j)
	a = m.M
	an = j + aQ<<2
	*(*int64)(unsafe.Add(a, uint32(an))) = 58
	ao = 4
	ap = an + ao
	aq = al + 1
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aq < aR {
		j = ap
		al = aq
		B = B + ao
		goto z
	}
	ar = ap
y:
	l = ar
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if l == b {
		goto C
	}
	as = l + -4
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if aS == 58 {
		l = as
		goto B
	}
C:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16895299
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+240)))
	z = aK
	ad = ac
	ae = 1
D:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	i = 0
E:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+i)))
	if aM != 0 {
		i = i + 4
		goto E
	}
	af = ae + (i+0)>>2 + 1
	ag = ad + -1
	if ag != 0 {
		z = z + 4
		ad = ag
		ae = af
		goto D
	}
	A = af << 2
	goto v
w:
	ai = A
	goto x
}
func Fn4956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bw, e, aE, bx, by, bz, aF, bA, bB, bC, c, bD, bE, aG, bF, bG int32
	var n, bH, J, K, bI, bJ, o, bK, aH, L, aI, g, bL, aJ, ak, al int32
	var aK, p, bM, bN, q, bO, N, O, bP, bQ, r, bR, aL, P, aM, h int32
	var bS, aN, am, an, aO, s, bT, bU, t, bV, Q, R, bW, bX, u, bY int32
	var aP, S, aQ, i, bZ, aR, ao, ap, aS, v, b0, b1, w, b2, T, U int32
	var b3, b4, x, b5, aT, V, aU, j, b6, aV, aq, ar, aW, y, d, b7 int32
	var W, X, b8, b9, z, ca, aX, Y, aY, aZ, k, cb, a0, a1, as, at int32
	var a2, A, cc, Z, au, cd, ce, aa, cf, a3, B, a4, cg, ab, av, ch int32
	var ci, ac, cj, a5, C, a6, aw, a7, a8, a9, ck, cl, ba, cm, bb, bc int32
	var cn, co, bd, cp, be, cq, bf, bg, cr, cs, ct, bh, D, bi, E, cu int32
	var cv, cw, cx, bj, cy, ad, ae, cz, cA, F, cB, bk, af, ax, bl, bm int32
	var ay, ag, az, G, cC, ah, ai, cD, cE, H, cF, bn, aj, bo, bp, aA int32
	var aB, I, bq, br, cG, cH, b int32
	var cI float32
	var cJ float64
	var f, bs, bt, aC, bu, l, aD, bv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bL, bR, bS, bY, bZ, b5, b6, ca, cb, cx, cB, cF
	bw = m.G0
	e = bw - 16
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aE&8 == 0 {
		goto k
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, by, 16972234)
	a = m.M
	b = bx
a:
	m.G0 = e + 16
	return b
k:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aF = l0 + bz
	if aE&16 == 0 {
		c = aF
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = aF + (bB*bC+3)&-4
l:
	bD = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	switch bD {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	default:
	case 16:
		goto B
	case 17:
		goto C
	case 18:
		goto D
	case 19:
		goto E
	case 20:
		goto F
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cH, 16917237)
	a = m.M
	b = cG
	goto a
F:
	bq = 20198636
	br = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < br {
		b = bq
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = br + 1
	b = bq
	goto a
D:
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	if 1024 < uint64(l) {
		goto G
	}
	I = base.I32_wrap_i64(l)<<4 + 20252432
b:
	b = I
	goto a
C:
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	if 1029 < uint64(f+5) {
		goto H
	}
	G = base.I32_wrap_i64(f)<<4 + 20252432
c:
	b = G
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto I
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cu
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[90]))
	cx = Fn4103(m, cw, 17046847, e)
	a = m.M
	b = cv
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != 0 {
		goto J
	}
	b = 20198636
	goto a
t:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cq)
	bf = e + 15
	if bf == 0 {
		goto K
	}
	bg = 0
	cr = Fn3050(m, bf, 1, 1, bg, bg)
	a = m.M
	bh = cr
L:
	b = bh
	goto a
z:
	bc = Fn12685(m, c)
	a = m.M
	if -1 < bc {
		goto M
	}
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, co, 16900328)
	a = m.M
	be = cn
N:
	b = be
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw != 0 {
		goto O
	}
	a7 = 20198636
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < a8 {
		b = a7
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = a8 + 1
	b = a7
	goto a
q:
	cJ = *(*float64)(unsafe.Add(a, uint32(c)))
	cg = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[87])))
	if av == cg {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[87]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[89]))) = ci + -1
	C = av
i:
	Fn2197(m, C)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(C+8))) = cJ
	a6 = C
Q:
	b = a6
	goto a
p:
	cI = *(*float32)(unsafe.Add(a, uint32(c)))
	cc = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[87])))
	if au == cc {
		goto R
	}
	cd = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[87]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[89]))) = ce + -1
	B = au
j:
	Fn2197(m, B)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(B+8))) = base.F64_promote_f32(cI)
	a4 = B
S:
	b = a4
	goto a
E:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1029 < uint32(d+5) {
		goto T
	}
	A = d<<4 + 20252432
d:
	b = A
	goto a
y:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1024 < uint32(w) {
		goto U
	}
	y = w<<4 + 20252432
e:
	b = y
	goto a
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = Fn1648(m, b0)
	a = m.M
	b = b1
	goto a
x:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1024 < uint32(t) {
		goto V
	}
	v = t<<4 + 20252432
f:
	b = v
	goto a
n:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = Fn1648(m, bT)
	a = m.M
	b = bU
	goto a
w:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 1024 < uint32(q) {
		goto W
	}
	s = q<<4 + 20252432
g:
	b = s
	goto a
m:
	bM = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	bN = Fn1648(m, bM)
	a = m.M
	b = bN
	goto a
v:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1024 < uint32(n) {
		goto X
	}
	p = n<<4 + 20252432
h:
	b = p
	goto a
u:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bG = Fn1648(m, bF)
	a = m.M
	b = bG
	goto a
A:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if bE != 0 {
		goto Y
	}
	aG = 20150632
Z:
	b = aG
	goto a
Y:
	aG = 20150616
	goto Z
X:
	if 1073741823 < uint32(n) {
		goto aa
	}
	bH = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	if K == bH {
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19]))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20]))) = bJ + -1
	Fn2197(m, K)
	a = m.M
	L = K
ac:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = n
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(L+aI))) = aI
	p = L
	goto h
aa:
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto ad
	}
	bL = Fn4137(m)
	a = m.M
	p = 0
	goto h
ab:
	o = Fn2372(m, 16)
	a = m.M
	if o == 0 {
		bK = Fn4137(m)
		a = m.M
		p = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aH + 1
ae:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	L = o
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	aJ = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aJ + 1
af:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 16
	ak = n
	al = g + 12
ag:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak & 1073741823
	aK = int32(uint32(ak) >> 30)
	if aK != 0 {
		ak = aK
		al = al + 4
		goto ag
	}
	p = g
	goto h
W:
	if 1073741823 < uint32(q) {
		goto ah
	}
	bO = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	if O == bO {
		goto ai
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20]))) = bQ + -1
	Fn2197(m, O)
	a = m.M
	P = O
aj:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = q
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(P+aM))) = aM
	s = P
	goto g
ah:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto ak
	}
	bS = Fn4137(m)
	a = m.M
	s = 0
	goto g
ai:
	r = Fn2372(m, 16)
	a = m.M
	if r == 0 {
		bR = Fn4137(m)
		a = m.M
		s = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	aL = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aL + 1
al:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	P = r
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	aN = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aN + 1
am:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	am = q
	an = h + 12
an:
	*(*int32)(unsafe.Add(a, uint32(an))) = am & 1073741823
	aO = int32(uint32(am) >> 30)
	if aO != 0 {
		am = aO
		an = an + 4
		goto an
	}
	s = h
	goto g
V:
	if 1073741823 < uint32(t) {
		goto ao
	}
	bV = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	if R == bV {
		goto ap
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20]))) = bX + -1
	Fn2197(m, R)
	a = m.M
	S = R
aq:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = t
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(S+aQ))) = aQ
	v = S
	goto f
ao:
	i = Fn2372(m, 20)
	a = m.M
	if i != 0 {
		goto ar
	}
	bZ = Fn4137(m)
	a = m.M
	v = 0
	goto f
ap:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		bY = Fn4137(m)
		a = m.M
		v = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	aP = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aP + 1
as:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	S = u
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	aR = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aR + 1
at:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 16
	ao = t
	ap = i + 12
au:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao & 1073741823
	aS = int32(uint32(ao) >> 30)
	if aS != 0 {
		ao = aS
		ap = ap + 4
		goto au
	}
	v = i
	goto f
U:
	if 1073741823 < uint32(w) {
		goto av
	}
	b2 = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	if U == b2 {
		goto aw
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19]))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20]))) = b4 + -1
	Fn2197(m, U)
	a = m.M
	V = U
ax:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = w
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(V+aU))) = aU
	y = V
	goto e
av:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto ay
	}
	b6 = Fn4137(m)
	a = m.M
	y = 0
	goto e
aw:
	x = Fn2372(m, 16)
	a = m.M
	if x == 0 {
		b5 = Fn4137(m)
		a = m.M
		y = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20189268
	aT = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aT + 1
az:
	Fn2197(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	V = x
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	aV = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aV {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aV + 1
aA:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 16
	aq = w
	ar = j + 12
aB:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq & 1073741823
	aW = int32(uint32(aq) >> 30)
	if aW != 0 {
		aq = aW
		ar = ar + 4
		goto aB
	}
	y = j
	goto e
T:
	if 2147483646 < uint32(d+1073741823) {
		goto aC
	}
	b7 = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19])))
	if X == b7 {
		goto aD
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19]))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20]))) = b9 + -1
	Fn2197(m, X)
	a = m.M
	Y = X
aE:
	aY = d >> 31
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = d ^ aY - aY
	aZ = 8
	*(*int32)(unsafe.Add(a, uint32(Y+aZ))) = int32(uint32(d)>>30)&2 | aZ
	A = Y
	goto d
aC:
	k = Fn2372(m, 20)
	a = m.M
	if k != 0 {
		goto aF
	}
	cb = Fn4137(m)
	a = m.M
	A = 0
	goto d
aD:
	z = Fn2372(m, 16)
	a = m.M
	if z == 0 {
		ca = Fn4137(m)
		a = m.M
		A = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20189268
	aX = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aX + 1
aG:
	Fn2197(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1
	Y = z
	goto aE
aF:
	a0 = d >> 31
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	a1 = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < a1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = a1 + 1
aH:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = int32(uint32(d)>>30)&2 | 16
	as = k + 12
	at = d ^ a0 - a0
aI:
	*(*int32)(unsafe.Add(a, uint32(as))) = at & 1073741823
	a2 = int32(uint32(at) >> 30)
	if a2 != 0 {
		as = as + 4
		at = a2
		goto aI
	}
	A = k
	goto d
R:
	aa = Fn2372(m, 16)
	a = m.M
	if aa == 0 {
		cf = Fn4137(m)
		a = m.M
		a4 = cf
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 20182860
	a3 = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < a3 {
		B = aa
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = a3 + 1
	B = aa
	goto j
P:
	ac = Fn2372(m, 16)
	a = m.M
	if ac == 0 {
		cj = Fn4137(m)
		a = m.M
		a6 = cj
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 20182860
	a5 = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < a5 {
		C = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = a5 + 1
	C = ac
	goto i
O:
	a9 = Fn12685(m, aw)
	a = m.M
	if -1 < a9 {
		goto aJ
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cl, 16900328)
	a = m.M
	bb = ck
aK:
	b = bb
	goto a
aJ:
	ba = 0
	cm = Fn3050(m, aw, a9, 1, ba, ba)
	a = m.M
	bb = cm
	goto aK
M:
	bd = 0
	cp = Fn3050(m, c, bc, 1, bd, bd)
	a = m.M
	be = cp
	goto N
K:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ct, 16907861)
	a = m.M
	bh = cs
	goto L
J:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		b = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bi + 1
	b = D
	goto a
I:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		b = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
	b = E
	goto a
H:
	if 2147483646 < uint64(f+1073741823) {
		goto aL
	}
	cy = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	if ae == cy {
		goto aM
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19]))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[20]))) = cA + -1
	Fn2197(m, ae)
	a = m.M
	af = ae
aN:
	ax = base.I32_wrap_i64(f)
	bl = ax >> 31
	*(*int32)(unsafe.Add(a, uint32(af+12))) = ax ^ bl - bl
	bm = 8
	*(*int32)(unsafe.Add(a, uint32(af+bm))) = int32(uint32(ax)>>30)&2 | bm
	G = af
	goto c
aL:
	bs = f >> 63
	bt = f ^ bs - bs
	if uint64(bt) < 1152921504606846976 {
		goto aO
	}
	ay = 3
aP:
	ag = Fn1646(m, ay)
	a = m.M
	if ag != 0 {
		goto aQ
	}
	G = 0
	goto c
aM:
	F = Fn2372(m, 16)
	a = m.M
	if F == 0 {
		cB = Fn4137(m)
		a = m.M
		G = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20189268
	bk = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < bk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = bk + 1
aR:
	Fn2197(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+8))) = 1
	af = F
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = ay<<3 | base.I32_wrap_i64(int64(uint64(f)>>62))&2
	az = ag + 12
	aC = bt
aS:
	*(*int32)(unsafe.Add(a, uint32(az))) = base.I32_wrap_i64(aC) & 1073741823
	bu = int64(uint64(aC) >> 30)
	if bu != 0 {
		az = az + 4
		aC = bu
		goto aS
	}
	G = ag
	goto c
aO:
	ay = 2
	goto aP
G:
	if 1073741823 < uint64(l) {
		goto aT
	}
	cC = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	if ai == cC {
		goto aU
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19]))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20]))) = cE + -1
	Fn2197(m, ai)
	a = m.M
	aj = ai
aV:
	*(*int32)(unsafe.Add(a, uint32(aj+12))) = base.I32_wrap_i64(l)
	bo = 8
	*(*int32)(unsafe.Add(a, uint32(aj+bo))) = bo
	I = aj
	goto b
aT:
	if uint64(l) < 1152921504606846976 {
		goto aW
	}
	bp = 3
aX:
	aA = Fn1646(m, bp)
	a = m.M
	if aA != 0 {
		goto aY
	}
	I = 0
	goto b
aU:
	H = Fn2372(m, 16)
	a = m.M
	if H == 0 {
		cF = Fn4137(m)
		a = m.M
		I = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20189268
	bn = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < bn {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = bn + 1
aZ:
	Fn2197(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+8))) = 1
	aj = H
	goto aV
aY:
	aD = l
	aB = aA + 12
a0:
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.I32_wrap_i64(aD) & 1073741823
	bv = int64(uint64(aD) >> 30)
	if bv != 0 {
		aD = bv
		aB = aB + 4
		goto a0
	}
	I = aA
	goto b
aW:
	bp = 2
	goto aX
}
func Fn5016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, ap, b, u, z, aq, A, ar, as, at, au, av, aw, ax, o, ay int32
	var az, v, aA, c, w, aB, aC, aD, B, C, d, aE, D, E, aF, F int32
	var aG, G, H, aH, I, J, K, aI, h, L, N, O, p, q, x, aJ int32
	var aK, i, P, Q, aL, aM, R, aN, e, S, j, T, U, V, W, k int32
	var l, X, Y, r, Z, aa, ab, aO, aP, aQ, s, ac, ad, aR, aS, ae int32
	var aT, f, af, n, ag, ah, ai, aj, aU, g, ak, al, am, t, an, ao int32
	_, _, _, _, _, _ = av, aH, aK, aP, aQ, aU
	y = 0
	ap = m.G0
	b = ap - 1056
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	z = u + 88
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	A = Fn12661(m, b+32, 1001, l2, l3)
	a = m.M
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1032))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&16 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = Fn4103(m, au, 17050044, b)
	a = m.M
	k = 1
	l = y
c:
	X = 0
	Y = u + 88
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if r == X {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	ab = b + 32
	aO = Fn12685(m, ab)
	a = m.M
	aP = Fn12646(m, ab, 1, aO, l1)
	a = m.M
	if uint32(A) <= 1000 {
		goto q
	}
	if k == 0 {
		s = l
		goto k
	}
	aQ = Fn12646(m, 16950455, 13, 1, l1)
	a = m.M
a:
	am = u + 88
	t = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aq
	if t == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	m.G0 = b + 1056
	return
b:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
k:
	ac = 16950455
	ad = Fn12685(m, ac)
	a = m.M
	if -1 < ad {
		goto r
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aS, 16900328)
	a = m.M
	f = aR
s:
	if f == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = s
	af = 0
	n = Fn873(m, 20302124, b+1048, -2147483646, af)
	a = m.M
	if n == af {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if n != 0 {
		g = s
		goto b
	}
t:
	aU = Fn12646(m, 16950455, 13, 1, l1)
	a = m.M
	g = s
	goto b
u:
	if uint32(A) <= 1000 {
		g = i
		goto b
	}
	s = i
	goto k
p:
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	o = *(*int32)(unsafe.Add(a, uint32(ax+3840)))
	if o == 0 {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[92]))
		Fn4116(m, az, 16922840)
		a = m.M
		k = 1
		l = ay
		goto c
	}
	v = b + 1048
	aA = m.G0
	c = aA - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if w == 20193232 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if aB&536870912 != 0 {
		goto g
	}
	aC = Fn2627(m, w, 20193232)
	a = m.M
	if aC != 0 {
		goto g
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	x = -1
m:
	m.G0 = c + 16
	if x != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aJ = *(*int32)(unsafe.Add(a, _consts[92]))
	aK = Fn4103(m, aJ, 16970224, b+16)
	a = m.M
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if i != 0 {
		goto w
	}
	k = 1
	l = 0
	goto c
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aD != 20225472 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B != -1 {
		K = B
		goto n
	}
x:
	C = Fn2165(m, l0)
	a = m.M
	if C != -1 {
		K = C
		goto n
	}
	d = Fn4125(m)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE == D {
		goto y
	}
	Fn4105(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	x = -1
	goto m
n:
	aI = Fn1781(m, o, l0, K, c+12)
	a = m.M
	if aI != -3 {
		goto z
	}
	p = 0
	q = -1
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	x = q
	goto m
y:
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if E != 20193232 {
		goto A
	}
	G = 17036955
	H = D
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aH = Fn4103(m, H, G, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
	goto h
A:
	aF = Fn2627(m, E, 20193232)
	a = m.M
	if aF != 0 {
		goto C
	}
	F = 17036996
D:
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	G = F
	H = aG
	goto B
C:
	F = 17036955
	goto D
z:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		L = 0
		p = L
		q = L
		goto i
	}
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		p = h
		q = N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	p = h
	q = N
	goto i
w:
	P = b + 32
	Q = Fn12685(m, P)
	a = m.M
	if -1 < Q {
		goto E
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aM, 16900328)
	a = m.M
	e = aL
F:
	if e == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = i
	S = 0
	j = Fn873(m, 20302124, b+1048, -2147483646, S)
	a = m.M
	if j == S {
		goto j
	}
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
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	if j != 0 {
		goto u
	}
G:
	k = 0
	l = i
	goto c
E:
	R = 0
	aN = Fn3050(m, P, Q, 1, R, R)
	a = m.M
	e = aN
	goto F
q:
	if k != 0 {
		goto a
	}
	g = l
	goto b
r:
	ae = 0
	aT = Fn3050(m, ac, ad, 1, ae, ae)
	a = m.M
	f = aT
	goto s
}
func Fn5228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ao, b, l, ap, n, C, o, V, d, W, p, D, q, i, X, aq int32
	var Y, r, E, F, ar, Z, s, aa, G, H, ab, I, as, at, J, K int32
	var L, ac, f, ad, e, N, g, t, O, au, ae, u, P, Q, av, af int32
	var v, ag, ah, w, x, ai, R, aw, ax, S, j, h, k, aj, ak, T int32
	var y, al, U, z, am, A, B, an, c int32
	ao = m.G0
	b = ao - 16
	m.G0 = b
	l = 0
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	if ap != 0 {
		l = l + 4
		goto g
	}
	n = (l + 0) >> 2
	switch l5 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		c = -3
	}
a:
	m.G0 = b + 16
	return c
c:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	c = an
	goto a
d:
	if ak != 0 {
		goto j
	}
	T = 1
	y = 0
k:
	if y != 0 {
		A = y
		B = y
		goto c
	}
	al = Fn2358(m, T)
	a = m.M
	if al != 0 {
		T = T + 1
		y = al
		goto k
	}
	c = -1
	goto a
b:
	if j != 0 {
		goto l
	}
	Fn2361(m, h)
	a = m.M
m:
	if l2 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
n:
	aj = -2
	if l3 == 0 {
		c = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16862645
	c = aj
	goto a
i:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = base.B2i32(l4 == K)
	if n == K {
		ak = L
		goto d
	}
	ac = 0
	f = ac
	ad = ac
o:
	e = f
	N = l0
	g = ad
	t = 0
p:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O&-128 == 56448 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	if e == 0 {
		goto r
	}
	au = m.G0
	ae = 16
	u = au - ae
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b + 8
	P = Fn12606(m, e, u+12, g, 0)
	a = m.M
	m.G0 = u + ae
	if P == -1 {
		j = L
		h = f
		k = t
		goto b
	}
	w = e + P
	x = g - P
e:
	ai = t + 1
	if n != ai {
		e = w
		N = N + 4
		g = x
		t = ai
		goto p
	}
	if f != 0 {
		A = w
		B = f
		goto c
	}
	R = x + 1
	if l4 == 0 {
		goto s
	}
	aw = Fn2358(m, R)
	a = m.M
	S = aw
t:
	if S != 0 {
		f = S
		ad = R
		goto o
	}
	c = -1
	goto a
h:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	o = base.B2i32(l4 == C)
	if n == C {
		ak = o
		goto d
	}
	V = 0
	d = V
	W = V
u:
	p = d
	D = l0
	q = W
	i = 0
v:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if X&-128 == 56448 {
		j = o
		h = d
		k = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if p == 0 {
		goto w
	}
	aq = m.G0
	Y = 16
	r = aq - Y
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 8
	E = Fn12606(m, p, r+12, q, 0)
	a = m.M
	m.G0 = r + Y
	if E == -1 {
		j = o
		h = d
		k = i
		goto b
	}
	G = p + E
	H = q - E
x:
	ab = i + 1
	if n != ab {
		p = G
		D = D + 4
		q = H
		i = ab
		goto v
	}
	if d != 0 {
		A = G
		B = d
		goto c
	}
	I = H + 1
	if l4 == 0 {
		goto y
	}
	as = Fn2358(m, I)
	a = m.M
	J = as
z:
	if J != 0 {
		d = J
		W = I
		goto u
	}
	c = -1
	goto a
w:
	F = 0
	ar = m.G0
	Z = 16
	s = ar - Z
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + 8
	aa = Fn12606(m, F, s+12, F, F)
	a = m.M
	m.G0 = s + Z
	if aa == -1 {
		j = o
		h = d
		k = i
		goto b
	}
	G = 0
	H = aa + q
	goto x
y:
	at = Fn2362(m, I)
	a = m.M
	J = at
	goto z
f:
	w = 0
	x = ah
	goto e
q:
	if e == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(O)
	w = e + 1
	x = g + -1
	goto e
r:
	Q = 0
	av = m.G0
	af = 16
	v = av - af
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b + 8
	ag = Fn12606(m, Q, v+12, Q, Q)
	a = m.M
	m.G0 = v + af
	if ag == -1 {
		j = L
		h = f
		k = t
		goto b
	}
	ah = ag + g
	goto f
A:
	ah = g + 1
	goto f
s:
	ax = Fn2362(m, R)
	a = m.M
	S = ax
	goto t
l:
	Fn2365(m, h)
	a = m.M
	goto m
j:
	U = 1
	z = 0
B:
	if z != 0 {
		A = z
		B = z
		goto c
	}
	am = Fn2362(m, U)
	a = m.M
	if am != 0 {
		U = U + 1
		z = am
		goto B
	}
	c = -1
	goto a
}
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aV, b, S, aW, H, p, aX, aY, aZ, a0, T, a1, a2, a3, a4, a5 int32
	var a6, c, U, a7, V, I, a8, a9, J, ba, K, W, X, bb, bc, f int32
	var bd, be, y, L, Y, bf, bg, bh, bi, bj, bk, N, Z, O, aa, ab int32
	var P, ac, ad, bl, bm, bn, i, bo, z, bp, bq, br, o, bs, bt, q int32
	var ae, af, r, ag, ah, bu, ai, aj, ak, Q, al, am, an, bv, ao, bw int32
	var s, ap, A, bx, aq, j, by, bz, bA, bB, t, ar, B, bC, as, g int32
	var at, au, bD, u, av, C, bE, aw, l, ax, bF, bG, bH, R, ay, az int32
	var bI, bJ, e, bK, aA, bL, v, aB, D, bM, aC, k, bN, bO, bP, bQ int32
	var w, aD, E, bR, aE, h, aF, bS, x, aG, F, bT, aH, n, G, aI int32
	var d int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	_ = bG
	aV = m.G0
	b = aV - 80
	m.G0 = b
	if l2 == 0 {
		goto z
	}
	S = -1
	aW = 0
	H = Fn12685(m, l0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	if aX == aW {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	a0 = Fn3050(m, l0, H, aY, aZ, 0)
	a = m.M
	c = a0
r:
	if c == 0 {
		d = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = b + 64
	a7 = m.G0
	V = 16
	I = a7 - V
	m.G0 = I
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = U
	a9 = Fn5018(m, a8, 16889973, 16898117, U)
	a = m.M
	m.G0 = I + V
	if a9 < 0 {
		goto B
	}
C:
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, J)
	a = m.M
	ba = m.G0
	K = ba - 16
	m.G0 = K
	W = Fn12405(m, l0, K+12, 20539868, 20539872, 1)
	a = m.M
	X = -1
	if W != X {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 44
	f = X
E:
	m.G0 = K + 16
	if J != 0 {
		goto F
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return d
j:
	d = -1
	goto a
i:
	Fn12440(m)
	a = m.M
	aI = Fn12344(m, G)
	a = m.M
	if aI != 0 {
		goto G
	}
H:
	goto j
z:
	bH = m.G0
	R = bH - 16
	m.G0 = R
	ay = Fn12405(m, l0, R+12, 20539868, 20539872, 1)
	a = m.M
	az = -1
	if ay != az {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 44
	e = az
J:
	m.G0 = R + 16
	if e < 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, _consts[97]))
	if bK != -1 {
		goto K
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	bL = m.G0
	v = bL - 32
	m.G0 = v
	switch aA {
	case 0:
		k = 1
		goto b
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	default:
	case 6, 7, 8:
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 28
k:
	k = -1
b:
	m.G0 = v + 32
	if k == -1 {
		G = e
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = k & 1
K:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[97]))
	if bO == bN {
		goto P
	}
	d = e
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	if T != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
		a2 = Fn3079(m, l0, H, T, a1)
		a = m.M
		c = a2
		goto r
	}
	a3 = Fn4789(m, p)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+76)))
	a5 = Fn3094(m, a4)
	a = m.M
	a6 = Fn3105(m, l0, H, a5, 0)
	a = m.M
	c = a6
	goto r
s:
	ad = -1
	if ad < f {
		goto Q
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[25]))
	bn = m.G0
	i = bn - 64
	m.G0 = i
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[96]))
	if z == bl {
		goto R
	}
	if z != 27 {
		goto S
	}
	bp = Fn6923(m)
	a = m.M
	if bp != 0 {
		goto h
	}
S:
	bq = Fn5259(m, z)
	a = m.M
	o = bq
T:
	if o == 0 {
		goto h
	}
	if c == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	bs = Fn4647(m, 17037609, i+16)
	a = m.M
	q = bs
V:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto t
	}
	Fn2144(m, o)
	a = m.M
t:
	if q == 0 {
		goto h
	}
	r = Fn861(m, bm, q, 0)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto u
	}
	Fn2144(m, q)
	a = m.M
u:
	if r == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+4)))
	Fn4107(m, bo, bu, r)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	m.G0 = i + 64
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		d = ad
		goto a
	}
	Q = -1
	al = ak + Q
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		d = Q
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = Q
	goto a
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = S
		goto a
	}
	P = -1
	ac = ab + P
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = P
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = P
	goto a
W:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto j
	}
	O = -1
	aa = Z + O
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		d = O
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = O
	goto a
D:
	bb = *(*int32)(unsafe.Add(a, _consts[99]))
	bc = Fn12381(m, W, bb, l1)
	a = m.M
	f = bc
	goto E
X:
	if -1 < f {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, _consts[96]))
	if bd != 27 {
		goto s
	}
	be = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	L = y + 12
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if Y&16 == be {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bf & -17
	Fn4219(m, y)
	a = m.M
Y:
	if Y&8 == 0 {
		goto v
	}
	bg = Fn4282(m, y)
	a = m.M
	if 0 <= bg {
		goto v
	}
	N = -1
w:
	if N == 0 {
		goto C
	}
	goto W
F:
	Fn4781(m, J)
	a = m.M
	goto X
v:
	bh = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bi = Fn4829(m)
	a = m.M
	if bi == 0 {
		goto x
	}
	bj = Fn4809(m)
	a = m.M
	if bh != bj {
		goto x
	}
	bk = Fn6924(m, y)
	a = m.M
	if !(0 <= bk) {
		N = -1
		goto w
	}
x:
	N = 0
	goto w
Q:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto y
	}
	Fn2144(m, c)
	a = m.M
y:
	bv = *(*int32)(unsafe.Add(a, _consts[97]))
	if bv != -1 {
		goto Z
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	bw = m.G0
	s = bw - 32
	m.G0 = s
	switch ao {
	case 0:
		j = 1
		goto c
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	default:
	case 6, 7, 8:
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 28
l:
	j = -1
c:
	m.G0 = s + 32
	if j == -1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = j & 1
Z:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[97]))
	if bz == by {
		goto ae
	}
	d = f
	goto a
R:
	br = Fn3052(m, 16864160)
	a = m.M
	o = br
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	bt = Fn4647(m, 17037604, i)
	a = m.M
	q = bt
	goto V
m:
	ax = 0
	bF = *(*int32)(unsafe.Add(a, _consts[25]))
	bG = Fn4139(m, bF, ax, ax)
	a = m.M
	G = f
	goto i
ad:
	*(*int32)(unsafe.Add(a, _consts[96])) = 58
	goto l
ac:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 52
	bx = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aq = Fn12347(m, f, bx&4095)
	a = m.M
	if aq != 0 {
		goto af
	}
	j = 0
	goto c
ab:
	ap = Fn12346(m, f, s+8)
	a = m.M
	if ap == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = ap
	goto l
aa:
	j = 0
	goto c
ag:
	aJ = *(*int64)(unsafe.Add(a, uint32(s)+16))
	aK = aJ & 64
	A = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	if aJ&16386 == 0 {
		goto ah
	}
	if aK == 0 {
		goto ai
	}
	j = A | 335544320
	goto c
ah:
	if aK == 0 {
		goto aj
	}
	j = A | 268435456
	goto c
ai:
	j = A | 67108864
	goto c
aj:
	j = A | 134217728
	goto c
af:
	*(*int32)(unsafe.Add(a, _consts[96])) = aq
	goto l
ae:
	bA = 0
	bB = m.G0
	t = bB - 32
	m.G0 = t
	switch bA {
	case 0:
		g = 1
		goto d
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	default:
	case 6, 7, 8:
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 28
n:
	g = -1
d:
	m.G0 = t + 32
	if g < 0 {
		goto m
	}
	at = g | 1
	if at != g {
		goto ao
	}
	d = f
	goto a
an:
	*(*int32)(unsafe.Add(a, _consts[96])) = 58
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	bC = *(*int32)(unsafe.Add(a, 0))
	as = Fn12347(m, f, bC&4095)
	a = m.M
	if as != 0 {
		goto ap
	}
	g = 0
	goto d
al:
	ar = Fn12346(m, f, t+8)
	a = m.M
	if ar == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = ar
	goto n
ak:
	g = 0
	goto d
aq:
	aL = *(*int64)(unsafe.Add(a, uint32(t)+16))
	aM = aL & 64
	B = int32(*(*uint16)(unsafe.Add(a, uint32(t)+10)))
	if aL&16386 == 0 {
		goto ar
	}
	if aM == 0 {
		goto as
	}
	g = B | 335544320
	goto d
ar:
	if aM == 0 {
		goto at
	}
	g = B | 268435456
	goto d
as:
	g = B | 67108864
	goto d
at:
	g = B | 134217728
	goto d
ap:
	*(*int32)(unsafe.Add(a, _consts[96])) = as
	goto n
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	au = 32
	bD = m.G0
	u = bD - au
	m.G0 = u
	switch int32(1) {
	case 0:
		l = 2
		goto e
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	default:
	case 6, 7, 8:
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 28
o:
	l = -1
e:
	m.G0 = u + 32
	if l <= -1 {
		goto m
	}
	d = f
	goto a
ax:
	*(*int32)(unsafe.Add(a, _consts[96])) = 58
	goto o
aw:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 36
	bE = *(*int32)(unsafe.Add(a, uint32(b+au)))
	aw = Fn12347(m, f, bE&4095)
	a = m.M
	if aw != 0 {
		goto ay
	}
	l = 0
	goto e
av:
	av = Fn12346(m, f, u+8)
	a = m.M
	if av == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = av
	goto o
au:
	l = 0
	goto e
az:
	aN = *(*int64)(unsafe.Add(a, uint32(u)+16))
	aO = aN & 64
	C = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	if aN&16386 == 0 {
		goto aA
	}
	if aO == 0 {
		goto aB
	}
	l = C | 335544320
	goto e
aA:
	if aO == 0 {
		goto aC
	}
	l = C | 268435456
	goto e
aB:
	l = C | 67108864
	goto e
aC:
	l = C | 134217728
	goto e
ay:
	*(*int32)(unsafe.Add(a, _consts[96])) = aw
	goto o
I:
	bI = *(*int32)(unsafe.Add(a, _consts[99]))
	bJ = Fn12381(m, ay, bI, l1)
	a = m.M
	e = bJ
	goto J
O:
	*(*int32)(unsafe.Add(a, _consts[96])) = 58
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 20
	bM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aC = Fn12347(m, e, bM&4095)
	a = m.M
	if aC != 0 {
		goto aD
	}
	k = 0
	goto b
M:
	aB = Fn12346(m, e, v+8)
	a = m.M
	if aB == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = aB
	goto k
L:
	k = 0
	goto b
aE:
	aP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	aQ = aP & 64
	D = int32(*(*uint16)(unsafe.Add(a, uint32(v)+10)))
	if aP&16386 == 0 {
		goto aF
	}
	if aQ == 0 {
		goto aG
	}
	k = D | 335544320
	goto b
aF:
	if aQ == 0 {
		goto aH
	}
	k = D | 268435456
	goto b
aG:
	k = D | 67108864
	goto b
aH:
	k = D | 134217728
	goto b
aD:
	*(*int32)(unsafe.Add(a, _consts[96])) = aC
	goto k
P:
	bP = 0
	bQ = m.G0
	w = bQ - 32
	m.G0 = w
	switch bP {
	case 0:
		h = 1
		goto f
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	default:
	case 6, 7, 8:
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 28
p:
	h = -1
f:
	m.G0 = w + 32
	if h < 0 {
		G = e
		goto i
	}
	aF = h | 1
	if aF != h {
		goto aM
	}
	d = e
	goto a
aL:
	*(*int32)(unsafe.Add(a, _consts[96])) = 58
	goto p
aK:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	bR = *(*int32)(unsafe.Add(a, 0))
	aE = Fn12347(m, e, bR&4095)
	a = m.M
	if aE != 0 {
		goto aN
	}
	h = 0
	goto f
aJ:
	aD = Fn12346(m, e, w+8)
	a = m.M
	if aD == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = aD
	goto p
aI:
	h = 0
	goto f
aO:
	aR = *(*int64)(unsafe.Add(a, uint32(w)+16))
	aS = aR & 64
	E = int32(*(*uint16)(unsafe.Add(a, uint32(w)+10)))
	if aR&16386 == 0 {
		goto aP
	}
	if aS == 0 {
		goto aQ
	}
	h = E | 335544320
	goto f
aP:
	if aS == 0 {
		goto aR
	}
	h = E | 268435456
	goto f
aQ:
	h = E | 67108864
	goto f
aR:
	h = E | 134217728
	goto f
aN:
	*(*int32)(unsafe.Add(a, _consts[96])) = aE
	goto p
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	bS = m.G0
	x = bS - 32
	m.G0 = x
	switch int32(1) {
	case 0:
		n = 2
		goto g
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	default:
	case 6, 7, 8:
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 28
q:
	n = -1
g:
	m.G0 = x + 32
	if -1 < n {
		d = e
		goto a
	}
	G = e
	goto i
aV:
	*(*int32)(unsafe.Add(a, _consts[96])) = 58
	goto q
aU:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 4
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = Fn12347(m, e, bT&4095)
	a = m.M
	if aH != 0 {
		goto aW
	}
	n = 0
	goto g
aT:
	aG = Fn12346(m, e, x+8)
	a = m.M
	if aG == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = aG
	goto q
aS:
	n = 0
	goto g
aX:
	aT = *(*int64)(unsafe.Add(a, uint32(x)+16))
	aU = aT & 64
	F = int32(*(*uint16)(unsafe.Add(a, uint32(x)+10)))
	if aT&16386 == 0 {
		goto aY
	}
	if aU == 0 {
		goto aZ
	}
	n = F | 335544320
	goto g
aY:
	if aU == 0 {
		goto a0
	}
	n = F | 268435456
	goto g
aZ:
	n = F | 67108864
	goto g
a0:
	n = F | 134217728
	goto g
aW:
	*(*int32)(unsafe.Add(a, _consts[96])) = aH
	goto q
G:
	*(*int32)(unsafe.Add(a, _consts[96])) = aI
	goto H
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, f, v, w, g, x, o, y, p, q, z, A, B, r, C int32
	var Y, D, s, t, u, Z, aa, d, ab, ac, ad, E, ae, h, F, i int32
	var af, ag, ah, ai, aj, j, ak, al, am, an, ao, G, ap, aq, ar, b int32
	var H, I, as, k, J, K, L, N, at, O, P, l, Q, R, S, n int32
	var T, U, V, W, e int32
	var au int64
	_, _, _ = ae, aq, as
	X = m.G0
	c = X - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	if l2 != 3 {
		goto e
	}
	if l3 == 0 {
		g = l1
		goto k
	}
e:
	f = 0
	v = 3
	w = Fn4244(m, l1, l2, f, l3, 20434912, v, v, f, f, c+12)
	a = m.M
	if w == f {
		e = f
		goto a
	}
	g = w
k:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if o == 20217284 {
		h = x
		goto f
	}
	y = 20217284
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto l
	}
	q = o
m:
	if q != y {
		goto n
	}
	t = 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != 0 {
		h = u
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[100]))
	aa = m.G0
	d = aa - 16
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if u != 20198636 {
		goto o
	}
	E = 16920033
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17048166
	*(*int32)(unsafe.Add(a, uint32(d))) = 16843009
	ae = Fn4103(m, ab, 16847981, d)
	a = m.M
	m.G0 = d + 16
	e = 0
a:
	m.G0 = c + 32
	return e
f:
	F = 4
	i = *(*int32)(unsafe.Add(a, uint32(g+F)))
	af = *(*int32)(unsafe.Add(a, uint32(i+F)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+84)))
	if -1 < ag {
		goto q
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if ah&64 != 0 {
		goto r
	}
q:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aj, 17047545)
	a = m.M
	e = ai
	goto a
d:
	t = s
	goto g
l:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if B < 1 {
		s = A
		goto d
	}
	r = p + 16
	C = B
s:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y == y {
		goto t
	}
	D = C + -1
	if D == 0 {
		s = A
		goto d
	}
	r = r + 4
	C = D
	goto s
u:
	s = 0
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if z != 0 {
		q = z
		goto m
	}
	goto u
t:
	t = 1
	goto g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	E = ad
	goto p
r:
	j = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if -1 < al {
		goto v
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if am&64 != 0 {
		goto w
	}
v:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ao, 17047589)
	a = m.M
	e = an
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G == 20198044 {
		goto h
	}
	ap = Fn2627(m, G, 20198044)
	a = m.M
	if ap != 0 {
		goto h
	}
	aq = Fn4136(m)
	a = m.M
	b = 0
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	if I != 0 {
		goto y
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2183
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	if N != 0 {
		goto i
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = ar
	goto x
y:
	as = Fn4018(m, I, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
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
	goto b
i:
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	at = Fn4017(m, N, h, c)
	a = m.M
	if at < 0 {
		e = L
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	P = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	S = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	e = 20198636
	goto a
	goto i
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b, v, Q, d, w, R, S, T, U, V, W, x, y, z, X int32
	var Y, Z, aa, ab, f, ac, c, g, A, h, B, i, C, j, D, k int32
	var E, l, F, ad, ae, af, G, n, H, o, p, I, J, K, q, L int32
	var ag, N, r, s, ah, t, O, ai, aj, ak, u, e int32
	_ = ab
	P = m.G0
	b = P - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 80
	v = 16
	Q = m.G0
	d = Q - v
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	w = 4
	R = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if S&w == 0 {
		goto a
	}
	if l2 == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+84)))
	if U&536870912 == 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + v
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = Fn4235(m, l1+16, V, l2, 0, 16871593, 20438944, d+12)
	a = m.M
	x = W
i:
	m.G0 = d + 16
	if x != 0 {
		goto j
	}
	e = 0
b:
	m.G0 = b + 96
	return e
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 20198636 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if X&32 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = Fn4103(m, aa, 16850479, b)
	a = m.M
	e = Z
	goto b
a:
	Fn4147(m, 16961155, 1435)
	a = m.M
	x = 0
	goto i
e:
	f = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if c == f {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = af
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c+33))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if n == 20197256 {
		t = G
		goto q
	}
	H = 20197256
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto r
	}
	p = n
s:
	if p != H {
		goto t
	}
	s = 1
f:
	if s == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = ah
q:
	O = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if O == 20197256 {
		goto g
	}
	ai = Fn2627(m, O, 20197256)
	a = m.M
	if ai != 0 {
		goto g
	}
	Fn4147(m, 16960996, 128)
	a = m.M
	u = 0
u:
	if u != 2351 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 2352
c:
	e = c
	goto b
d:
	s = r
	goto f
r:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if K < 1 {
		r = J
		goto d
	}
	q = o + 16
	L = K
w:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag == H {
		goto x
	}
	N = L + -1
	if N == 0 {
		r = J
		goto d
	}
	q = q + 4
	L = N
	goto w
y:
	r = 0
	goto d
t:
	I = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if I != 0 {
		p = I
		goto s
	}
	goto y
x:
	s = 1
	goto f
v:
	if u != 2353 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 2354
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	u = ak
	goto u
}
func Fn5623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aW, j, N, aX, aY, O, P, g, w, aZ, Q, R, S, T, U, a0 int32
	var D, E, V, a1, x, W, X, y, Y, Z, b, aa, a2, ab, a3, ac int32
	var ad, a4, a5, a6, ae, a7, o, a8, z, A, a9, ba, p, bb, af, B int32
	var ag, k, bc, ah, F, G, ai, q, r, aj, c, ak, e, f, H, al int32
	var I, l, am, an, ao, ap, aq, J, ar, as, at, bd, K, s, n, be int32
	var au, av, aw, ax, ay, h, C, az, aA, aB, aC, aD, t, aE, aF, aG int32
	var aH, aI, u, v, aJ, aK, aL, aM, aN, aO, aP, i, aQ, L, aR, aS int32
	var aT, bf, aU, aV, d int32
	_, _, _ = a6, bb, bc
	aW = m.G0
	j = aW - 16
	m.G0 = j
	N = j + 12
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	if l1 != 0 {
		goto v
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	b = -1
h:
	if b != -1 {
		goto i
	}
	aa = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if ab == aa {
		ac = aa
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = a3
w:
	if ac == 0 {
		goto i
	}
	d = 0
a:
	m.G0 = j + 16
	return d
i:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad != 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2147483647
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = Fn4103(m, a5, 16945781, j)
	a = m.M
	d = a4
	goto a
v:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+84)))
	O = aY & 16777216
	if O != 0 {
		g = l1
		goto j
	}
	P = Fn507(m, l1)
	a = m.M
	if P != 0 {
		g = P
		goto j
	}
	b = -1
	goto h
j:
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(w) {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	y = aZ * (1 - w&3)
c:
	if O != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	b = y
	goto h
y:
	Q = 3
	R = int32(uint32(w) >> (uint(Q) % 32))
	S = w & Q
	T = 1 - S
	U = R<<2 + g
	a0 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	D = a0
	E = U + 4
	V = R + -1
z:
	if 4 <= uint32(D) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	x = a1 | D<<30
	W = V + -1
	if 0 < W {
		D = x
		E = E + -4
		V = W
		goto z
	}
	if x < 0 {
		goto A
	}
	y = x * T
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(N))) = T
	y = -1
	goto c
A:
	if uint32(S) < 2 {
		goto e
	}
	X = -2147483648
	if x == X {
		y = X
		goto c
	}
	goto e
x:
	ae = 0
	if b < ae {
		goto B
	}
	if ad != -1 {
		goto C
	}
B:
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a7, 16840387)
	a = m.M
	d = ae
	goto a
C:
	if 12 < uint32(b) {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[101])))
	if 1024 < uint32(o) {
		goto E
	}
	q = o<<4 + 20252432
b:
	d = q
	goto a
D:
	r = Fn1648(m, 1)
	a = m.M
	if r != 0 {
		goto F
	}
	d = 0
	goto a
E:
	if 1073741823 < uint32(o) {
		goto G
	}
	a8 = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	if A == a8 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = ba + -1
	Fn2197(m, A)
	a = m.M
	B = A
I:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = o
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(B+ag))) = ag
	q = B
	goto b
G:
	k = Fn2372(m, 20)
	a = m.M
	if k != 0 {
		goto J
	}
	bc = Fn4137(m)
	a = m.M
	q = 0
	goto b
H:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		bb = Fn4137(m)
		a = m.M
		q = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	af = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = af + 1
K:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	B = p
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	ah = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = ah + 1
L:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 16
	F = o
	G = k + 12
M:
	*(*int32)(unsafe.Add(a, uint32(G))) = F & 1073741823
	ai = int32(uint32(F) >> 30)
	if ai != 0 {
		F = ai
		G = G + 4
		goto M
	}
	q = k
	goto b
F:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aj + 1
N:
	c = r
	ak = 31 - base.I32_clz(b)
	e = r
	f = 3
O:
	H = ak + -1
	al = int32(uint32(b) >> (uint(H) % 32))
	if uint32(al) < 3 {
		u = c
		v = e
		aJ = f
		goto k
	}
	I = 1
	l = al + I | I
	am = 32 - base.I32_clz(l+-2)
	an = l - f
	ao = int32(uint32(an) >> (uint(I) % 32))
	if 65 < uint32(an) {
		goto l
	}
	if 32 < uint32(ao*am) {
		goto l
	}
	ap = f + 2
	if uint32(l) <= uint32(ap) {
		at = f
		goto P
	}
	aq = f
	J = ap
Q:
	ar = aq * J
	as = J + 2
	if uint32(as) < uint32(l) {
		aq = ar
		J = as
		goto Q
	}
	at = ar
P:
	bd = Fn1649(m, at)
	a = m.M
	h = bd
m:
	if h == 0 {
		t = e
		goto n
	}
	C = Fn532(m, e, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto o
	}
	Fn2144(m, h)
	a = m.M
o:
	if C == 0 {
		t = e
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	aD = Fn532(m, c, C)
	a = m.M
	if aD != 0 {
		goto R
	}
	t = C
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if aG <= 1073741823 {
		goto S
	}
	d = 0
	goto a
f:
	if i != 0 {
		goto T
	}
	d = 0
	goto a
r:
	Fn2144(m, aP)
	a = m.M
	i = aO
	goto f
S:
	aM = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	aN = 0
	if aM != 0 {
		d = aN
		goto a
	}
	aO = aN
	aP = t
	goto r
U:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		i = u
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL == 0 {
		aO = u
		aP = v
		goto r
	}
	i = u
	goto f
k:
	if 0 < H {
		c = u
		ak = H
		e = v
		f = aJ
		goto O
	}
	goto U
R:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	u = aD
	v = C
	aJ = l
	goto k
l:
	K = ao + f | 1
	s = Fn5624(m, f, K, 32-base.I32_clz(K+-2))
	a = m.M
	if s == 0 {
		h = 0
		goto m
	}
	n = Fn5624(m, K, l, am)
	a = m.M
	if n != 0 {
		goto V
	}
	au = 0
W:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto t
	}
	Fn2144(m, s)
	a = m.M
t:
	if n == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	h = au
	goto m
V:
	be = Fn532(m, s, n)
	a = m.M
	au = be
	goto W
T:
	aQ = b
	L = b
X:
	aR = -1
	aS = aQ + aR
	aT = (L + aR) & L
	if aT != 0 {
		aQ = aS
		L = aT
		goto X
	}
	bf = Fn1703(m, i, base.I64_extend_i32_s(aS))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto u
	}
	Fn2144(m, i)
	a = m.M
u:
	d = bf
	goto a
}
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, l, aA, I, n, J, h, aB, aC, K, L, N, w, O, P, x int32
	var Q, R, y, z, A, S, aD, B, i, T, U, V, e, aE, W, d int32
	var aF, o, aG, c, X, Y, Z, aa, C, b, D, aH, s, t, aI, aJ int32
	var ab, aK, ac, aL, ad, aM, aN, j, E, ae, aO, aP, aQ, af, aR, ag int32
	var F, aS, aT, p, ah, ai, aU, G, u, aj, aV, v, aW, ak, aX, al int32
	var am, aY, aZ, q, a0, r, an, ao, ap, aq, ar, H, as, at, au, a1 int32
	var av, aw, ax, ay, f int32
	var g, k int64
	_, _, _ = aE, aF, aN
	az = m.G0
	l = az - 48
	m.G0 = l
	if l3 != 0 {
		goto n
	}
	I = 0
o:
	if l3 != 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if l2&-2 == 2 {
		h = l1
		goto p
	}
g:
	n = 0
	J = Fn4244(m, l1, l2, n, l3, 20440084, 2, 3, n, n, l+16)
	a = m.M
	if J == n {
		f = n
		goto a
	}
	h = J
p:
	aB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	K = 1
	L = I + l2
	N = L + -2
	if N != 0 {
		goto q
	}
	z = 20198636
	A = K
h:
	B = z
	i = 20198636
	T = A
r:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn2362(m, 16)
	a = m.M
	if e != 0 {
		goto s
	}
	aE = Fn4137(m)
	a = m.M
	b = 0
c:
	if b == 0 {
		f = U
		goto a
	}
	D = 5
	if B == 20198636 {
		j = D
		goto d
	}
	aH = m.G0
	s = aH - 16
	m.G0 = s
	t = Fn1653(m, B, s+12)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aJ, 16900847)
	a = m.M
t:
	m.G0 = s + 16
	if -1 < t {
		goto u
	}
	if t != -1 {
		j = D
		goto d
	}
	ab = 0
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if ac == ab {
		ad = ab
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aL
v:
	if ad != 0 {
		goto b
	}
	j = D
d:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b+48))) = base.B2i32(j != E)
	*(*int32)(unsafe.Add(a, uint32(b+44))) = j
	*(*int32)(unsafe.Add(a, uint32(b+72))) = base.B2i32(T != E) & base.B2i32(uint32(j) < 3)
	ae = b + 28
	aO = Fn2158(m, aB, 20302124, ae)
	a = m.M
	if aO < E {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aP != 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aQ, 16913208)
	a = m.M
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		f = U
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = 0
	if aw != 0 {
		f = ax
		goto a
	}
	ay = ax
x:
	Fn2144(m, b)
	a = m.M
	f = ay
a:
	m.G0 = l + 48
	return f
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	I = aA
	goto o
i:
	aD = *(*int32)(unsafe.Add(a, uint32(h+16)))
	B = x
	i = aD
	T = S
	goto r
q:
	w = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if w != 0 {
		goto y
	}
	P = N
	x = 20198636
z:
	Q = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if Q != 0 {
		goto A
	}
	S = 1
	goto i
y:
	O = L + -3
	if O == 0 {
		z = w
		A = K
		goto h
	}
	P = O
	x = w
	goto z
A:
	R = 0
	y = Fn2163(m, Q)
	a = m.M
	if y < R {
		f = R
		goto a
	}
	if P != 1 {
		S = y
		goto i
	}
	z = x
	A = y
	goto h
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = 7
	W = 8
	*(*int32)(unsafe.Add(a, uint32(e+W))) = W
	d = Fn2362(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
	if d == 0 {
		Fn2365(m, e)
		a = m.M
		aF = Fn4137(m)
		a = m.M
		b = 0
		goto c
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	o = Fn740(m, 0, 4096)
	a = m.M
	if o == 0 {
		Fn2365(m, e)
		a = m.M
		b = 0
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(V+56)))
	c = Fn4220(m, aG)
	a = m.M
	if c != 0 {
		goto B
	}
	Fn2365(m, e)
	a = m.M
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		C = X
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		C = X
		goto e
	}
	Fn2144(m, o)
	a = m.M
	b = 0
	goto c
e:
	b = C
	goto c
B:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	*(*int64)(unsafe.Add(a, uint32(c+20))) = k
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+60))) = k
	*(*int64)(unsafe.Add(a, uint32(c+52))) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c+44))) = k
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 17592186044416
	*(*int32)(unsafe.Add(a, uint32(c+32))) = o
	*(*int64)(unsafe.Add(a, uint32(c+68))) = k
	*(*int64)(unsafe.Add(a, uint32(c+76))) = k
	*(*int32)(unsafe.Add(a, uint32(c+84))) = aa
	Fn4215(m, c)
	a = m.M
	C = c
	goto e
u:
	if uint32(t) < 6 {
		j = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 5
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = Fn4103(m, aM, 16958537, l)
	a = m.M
	goto b
w:
	if i == 20198636 {
		F = 0
		goto j
	}
	af = 0
	if i == af {
		F = af
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if aR < 5 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
D:
	F = i
j:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = F
	aS = Fn5637(m, V, b, aC)
	a = m.M
	if aS < 0 {
		goto b
	}
	aT = m.G0
	p = aT - 16
	m.G0 = p
	ah = b + 32
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ai
	aU = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if aU == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if G == -1 {
		goto k
	}
	u = ai + G
	aj = u + 16
	aV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	v = aV - G + -9
	if uint32(v) < 4 {
		goto E
	}
	aW = 149
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(u+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+17))) = v
F:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = -1
k:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = al
	am = -1
	aY = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aZ = Fn780(m, p+12, aY)
	a = m.M
	if aZ < al {
		H = am
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q == 0 {
		H = am
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = Fn862(m, a0, q)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto m
	}
	Fn2144(m, q)
	a = m.M
m:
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
	Fn2144(m, r)
	a = m.M
f:
	if r != 0 {
		goto G
	}
	ar = -1
H:
	H = ar
l:
	m.G0 = p + 16
	if H < 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		f = 20198636
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = 20198636
	if at == 0 {
		ay = au
		goto x
	}
	f = au
	goto a
C:
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a1, 17000554)
	a = m.M
	goto b
E:
	if v == 0 {
		goto I
	}
	base.MemoryCopy(m, aj, u+25, v)
I:
	ak = b + 36
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + -9
	goto F
G:
	ar = 0
	goto H
}
func Fn5892(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, Z, aa, ab, b, d, q, r, s, e, t, u, v, f, w, x int32
	var y, g, z, A, B, h, C, D, E, i, F, G, H, I, c, J int32
	var j, K, L, k, N, O, P, Q, l, R, S, T, n, U, V, W int32
	var o, X, Y int32
	_ = aa
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20198044 {
		goto l
	}
	Z = Fn2627(m, p, 20198044)
	a = m.M
	if Z != 0 {
		goto l
	}
	aa = Fn4136(m)
	a = m.M
	b = 0
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	s = b + 4
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	v = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	y = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	B = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	E = b + 20
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	H = b + 24
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto n
	}
	c = I
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if k == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto h
	}
	Fn2144(m, k)
	a = m.M
h:
	Fn2365(m, c)
	a = m.M
	if J != 0 {
		c = J
		goto o
	}
n:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = P
	Q = b + 28
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l == P {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	T = b + 32
	n = *(*int32)(unsafe.Add(a, uint32(T)))
	if n == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	W = b + 36
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	return 0
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = ab
	goto m
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) float64 {
	a := m.M
	var Y, g, e, C, q, Z, D, E, F, b, G, H, I, J, r, K int32
	var h, L, N, i, O, P, Q int32
	var aa, ab, j, ac, ad, ae, af, ag, R, k, s, S, T, ah, l, t float64
	var ai, aj, n, u, ak, v, w, f, x, al, o, y, am, U, p, z float64
	var A, V, c, W, B, X, an, d float64
	_ = aa
	Y = m.G0
	g = Y - 16
	m.G0 = g
	if base.F64_ne(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	d = l2
a:
	m.G0 = g + 16
	return d
d:
	if l3 != 0 {
		d = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	if !(2 <= l0) {
		d = l2
		goto a
	}
	if base.F64_ne(l2, float64(0)) == 0 {
		d = l2
		goto a
	}
	e = g + 12
	C = 2047
	q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>52)) & C
	if q == C {
		goto b
	}
	if q != 0 {
		goto e
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1024 < D {
		goto g
	}
	E = 3
	F = l0 & E
	if uint32(l0+-1) < uint32(E) {
		K = 0
		goto h
	}
	b = l1
	G = 0
i:
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	j = float64(4.49423283715579e+307)
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(ab, j)
	H = b + 8
	ac = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_mul(ac, j)
	I = b + 16
	ad = *(*float64)(unsafe.Add(a, uint32(I)))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_mul(ad, j)
	J = b + 24
	ae = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_mul(ae, j)
	r = G + 4
	if l0&2147483644 != r {
		b = b + 32
		G = r
		goto i
	}
	if F == 0 {
		goto j
	}
	K = r
h:
	h = l1 + K<<3
	L = F
k:
	af = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_mul(af, float64(4.49423283715579e+307))
	N = L + -1
	if N != 0 {
		h = h + 8
		L = N
		goto k
	}
j:
	ag = Fn5942(m, l0, l1, base.F64_mul(l2, float64(4.49423283715579e+307)), 0)
	a = m.M
	d = base.F64_mul(ag, float64(2.2250738585072014e-308))
	goto a
b:
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = q + -1022
	goto b
f:
	aa = Fn12581(m, base.F64_mul(l2, float64(1.8446744073709552e+19)), e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + -64
	goto c
g:
	R = float64(1)
	k = Fn12596(m, R, 0-D)
	a = m.M
	i = l1
	O = l0 & 2147483646
	s = R
	S = float64(0)
	T = float64(0)
l:
	ah = *(*float64)(unsafe.Add(a, uint32(i)))
	l = base.F64_mul(k, ah)
	t = base.F64_mul(l, l)
	ai = Fn12579(m, l, l, base.F64_neg(t))
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(i+8)))
	n = base.F64_mul(k, aj)
	u = base.F64_mul(n, n)
	ak = Fn12579(m, n, n, base.F64_neg(u))
	a = m.M
	v = base.F64_add(base.F64_add(T, ai), ak)
	w = base.F64_add(s, t)
	f = base.F64_add(w, u)
	x = base.F64_add(base.F64_add(S, base.F64_add(t, base.F64_sub(s, w))), base.F64_add(u, base.F64_sub(w, f)))
	P = i + 16
	Q = O + -2
	if Q != 0 {
		i = P
		O = Q
		s = f
		S = x
		T = v
		goto l
	}
	if l0&1 != 0 {
		goto m
	}
	p = f
	z = x
	A = v
n:
	V = float64(-1)
	c = base.F64_sqrt(base.F64_add(base.F64_add(p, V), base.F64_add(A, z)))
	W = base.F64_neg(c)
	B = base.F64_mul(c, W)
	X = base.F64_add(p, B)
	an = Fn12579(m, W, c, base.F64_neg(B))
	a = m.M
	d = base.F64_div(base.F64_add(c, base.F64_div(base.F64_add(base.F64_add(X, V), base.F64_add(base.F64_add(A, an), base.F64_add(z, base.F64_add(B, base.F64_sub(p, X))))), base.F64_add(c, c))), k)
	goto a
m:
	al = *(*float64)(unsafe.Add(a, uint32(P)))
	o = base.F64_mul(k, al)
	y = base.F64_mul(o, o)
	am = Fn12579(m, o, o, base.F64_neg(y))
	a = m.M
	U = base.F64_add(f, y)
	p = U
	z = base.F64_add(x, base.F64_add(y, base.F64_sub(f, U)))
	A = base.F64_add(v, am)
	goto n
}
func Fn6311(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, bt, bu, bv, b, am, bw, J, an, ao, bx, K, ap, aq, by, L int32
	var ar, as, bz, N, at, O, g, l, au, av, P, n, Q, aw, ax, j int32
	var ay, az, aA, aB, aC, h, d, o, bA, aD, aE, R, S, i, p, aF int32
	var aG, T, q, U, aH, aI, k, aJ, aK, aL, aM, aN, e, aO, V, bB int32
	var W, X, bC, s, bD, bE, f, aP, Y, t, Z, aa, ab, u, aQ, v int32
	var w, bF, bG, bH, bI, bJ, aR, aS, bK, bL, x, aT, bM, bN, bO, aU int32
	var ac, aV, aW, bP, bQ, y, aX, bR, bS, bT, aY, ad, aZ, a0, bU, bV int32
	var z, a1, bW, bX, bY, a2, ae, a3, a4, bZ, b0, A, a5, b1, b2, b3 int32
	var a6, af, a7, a8, b4, b5, B, a9, b6, b7, b8, ba, ag, bb, bc, b9 int32
	var ca, C, bd, cb, cc, cd, be, ah, bf, bg, ce, cf, D, bh, cg, ch int32
	var ci, bi, ai, bj, bk, cj, ck, E, bl, cl, cm, cn, bm, aj, co, cp int32
	var ak, cq, F, bn, cr, cs, bo, ct, cu, bp, cv, cw, cx, cy, r, G int32
	var H, I, cz, cA, cB, cC, bq, cD, cE, cF, cG, br, cH, cI, cJ, cK int32
	var bs, c int32
	_, _ = bu, cx
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al == 20198044 {
		goto j
	}
	bt = Fn2627(m, al, 20198044)
	a = m.M
	if bt != 0 {
		goto j
	}
	bu = Fn4136(m)
	a = m.M
	b = 0
w:
	am = b + 56
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if bw != 0 {
		goto x
	}
	J = 0
	an = Fn2642(m, J, 20457124, J, l0, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an == 0 {
		return -1
	}
x:
	ao = b + 60
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bx != 0 {
		goto k
	}
	K = 0
	ap = Fn2642(m, K, 20457144, K, l0, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto k
	}
	return -1
j:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = bv
	goto w
k:
	aq = b + 52
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	if by != 0 {
		goto y
	}
	L = 0
	ar = Fn2642(m, L, 20457164, L, l0, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar == 0 {
		return -1
	}
y:
	as = b + 64
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if bz != 0 {
		goto z
	}
	N = 0
	at = Fn2642(m, N, 20457184, N, l0, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at == 0 {
		return -1
	}
z:
	O = 0
	g = Fn3052(m, 16783062)
	a = m.M
	if g == O {
		h = O
		goto b
	}
	l = Fn3052(m, 16783058)
	a = m.M
	if l != 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		h = O
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	P = 0
	if av == P {
		aC = P
		goto l
	}
	h = P
b:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	d = -1
	if h == 0 {
		c = d
		goto a
	}
	o = Fn3052(m, 16899361)
	a = m.M
	if o != 0 {
		goto B
	}
	R = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = R
	if R == 0 {
		c = d
		goto a
	}
	S = 0
	i = Fn3052(m, 16802018)
	a = m.M
	if i == S {
		e = S
		goto c
	}
	p = Fn3052(m, 16987642)
	a = m.M
	if p != 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		e = S
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	T = 0
	if aG == T {
		aN = T
		goto m
	}
	e = T
c:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = e
	if e == 0 {
		c = d
		goto a
	}
	aO = 16987634
	V = 16800297
	if e == 0 {
		s = V
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bB != 20155396 {
		s = V
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if W == 0 {
		s = V
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if X == 0 {
		goto E
	}
	bC = Fn12679(m, aO, X)
	a = m.M
	if bC != 0 {
		goto n
	}
	f = W
o:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = f
	if f == 0 {
		c = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if t == 0 {
		v = Y
		w = t
		goto g
	}
	if t != Y&255 {
		v = Y
		w = t
		goto g
	}
	Z = aP + 1
	aa = 17002213
F:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if u == 0 {
		v = ab
		w = u
		goto g
	}
	aQ = 1
	if u == ab&255 {
		Z = Z + aQ
		aa = aa + aQ
		goto F
	}
	v = ab
	w = u
g:
	if w-v&255 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(bF) < 120 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bG != 2 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bH != 9 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bI == 0 {
		goto G
	}
e:
	bJ = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn4116(m, bJ, 16926203)
	a = m.M
	return -1
l:
	Fn2144(m, g)
	a = m.M
	h = aC
	goto b
A:
	n = Fn4396(m, g)
	a = m.M
	if n != 0 {
		goto H
	}
	j = 0
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto p
	}
	Fn2144(m, l)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		h = j
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		h = j
		goto b
	}
	aC = j
	goto l
H:
	Q = Fn2167(m, n, l)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		j = Q
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		j = Q
		goto h
	}
	Fn2144(m, n)
	a = m.M
	j = Q
	goto h
a:
	return c
B:
	bA = Fn4396(m, o)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto q
	}
	Fn2144(m, o)
	a = m.M
q:
	R = bA
	goto C
m:
	Fn2144(m, i)
	a = m.M
	e = aN
	goto c
D:
	q = Fn4396(m, i)
	a = m.M
	if q != 0 {
		goto I
	}
	k = 0
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto r
	}
	Fn2144(m, p)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		e = k
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		e = k
		goto c
	}
	aN = k
	goto m
I:
	U = Fn2167(m, q, p)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		k = U
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		k = U
		goto i
	}
	Fn2144(m, q)
	a = m.M
	k = U
	goto i
d:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bE, s)
	a = m.M
	f = bD
	goto o
n:
	s = 16921896
	goto d
E:
	if aO == X {
		f = W
		goto o
	}
	goto n
G:
	aR = 16944856
	aS = Fn12685(m, aR)
	a = m.M
	if -1 < aS {
		goto J
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bL, 16900328)
	a = m.M
	ac = bK
K:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ac
	if ac == 0 {
		c = d
		goto a
	}
	aV = 16944799
	aW = Fn12685(m, aV)
	a = m.M
	if -1 < aW {
		goto L
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bQ, 16900328)
	a = m.M
	ad = bP
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ad
	if ad == 0 {
		c = d
		goto a
	}
	aZ = 16893054
	a0 = Fn12685(m, aZ)
	a = m.M
	if -1 < a0 {
		goto N
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bV, 16900328)
	a = m.M
	ae = bU
O:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ae
	if ae == 0 {
		c = d
		goto a
	}
	a3 = 16787434
	a4 = Fn12685(m, a3)
	a = m.M
	if -1 < a4 {
		goto P
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, b0, 16900328)
	a = m.M
	af = bZ
Q:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = af
	if af == 0 {
		c = d
		goto a
	}
	a7 = 16944795
	a8 = Fn12685(m, a7)
	a = m.M
	if -1 < a8 {
		goto R
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, b5, 16900328)
	a = m.M
	ag = b4
S:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ag
	if ag == 0 {
		c = d
		goto a
	}
	bb = 16893572
	bc = Fn12685(m, bb)
	a = m.M
	if -1 < bc {
		goto T
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ca, 16900328)
	a = m.M
	ah = b9
U:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ah
	if ah == 0 {
		c = d
		goto a
	}
	bf = 16787465
	bg = Fn12685(m, bf)
	a = m.M
	if -1 < bg {
		goto V
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cf, 16900328)
	a = m.M
	ai = ce
W:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	if ai == 0 {
		c = d
		goto a
	}
	bj = 16917053
	bk = Fn12685(m, bj)
	a = m.M
	if -1 < bk {
		goto X
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ck, 16900328)
	a = m.M
	aj = cj
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	if aj == 0 {
		c = d
		goto a
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = Fn4149(m, 16863610, cp, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	cq = m.G0
	F = cq - 16
	m.G0 = F
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bn == 20198044 {
		goto s
	}
	cr = Fn2627(m, bn, 20198044)
	a = m.M
	if cr != 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cs, 16923486)
	a = m.M
	r = -1
f:
	m.G0 = F + 16
	if r < 0 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+64)))
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	I = *(*int32)(unsafe.Add(a, uint32(b+52)))
	cz = Fn2608(m, I)
	a = m.M
	if cz != 0 {
		goto t
	}
	cA = Fn2678(m, I)
	a = m.M
	if 0 <= cA {
		goto t
	}
	bq = -1
Z:
	if bq < 0 {
		c = d
		goto a
	}
	cD = Fn2608(m, H)
	a = m.M
	if cD != 0 {
		goto u
	}
	cE = Fn2678(m, H)
	a = m.M
	if 0 <= cE {
		goto u
	}
	br = -1
aa:
	if br < 0 {
		c = d
		goto a
	}
	cH = Fn2608(m, G)
	a = m.M
	if cH != 0 {
		goto v
	}
	cI = Fn2678(m, G)
	a = m.M
	if 0 <= cI {
		goto v
	}
	bs = -1
ab:
	c = bs >> 31
	goto a
J:
	x = 0
	aT = Fn3050(m, aR, aS, 1, x, x)
	a = m.M
	if aT == x {
		aU = x
		goto ac
	}
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn3053(m, bN, aT, bM)
	a = m.M
	aU = bO
ac:
	ac = aU
	goto K
L:
	y = 0
	aX = Fn3050(m, aV, aW, 1, y, y)
	a = m.M
	if aX == y {
		aY = y
		goto ad
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = Fn3053(m, bS, aX, bR)
	a = m.M
	aY = bT
ad:
	ad = aY
	goto M
N:
	z = 0
	a1 = Fn3050(m, aZ, a0, 1, z, z)
	a = m.M
	if a1 == z {
		a2 = z
		goto ae
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = Fn3053(m, bX, a1, bW)
	a = m.M
	a2 = bY
ae:
	ae = a2
	goto O
P:
	A = 0
	a5 = Fn3050(m, a3, a4, 1, A, A)
	a = m.M
	if a5 == A {
		a6 = A
		goto af
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = Fn3053(m, b2, a5, b1)
	a = m.M
	a6 = b3
af:
	af = a6
	goto Q
R:
	B = 0
	a9 = Fn3050(m, a7, a8, 1, B, B)
	a = m.M
	if a9 == B {
		ba = B
		goto ag
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = Fn3053(m, b7, a9, b6)
	a = m.M
	ba = b8
ag:
	ag = ba
	goto S
T:
	C = 0
	bd = Fn3050(m, bb, bc, 1, C, C)
	a = m.M
	if bd == C {
		be = C
		goto ah
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = Fn3053(m, cc, bd, cb)
	a = m.M
	be = cd
ah:
	ah = be
	goto U
V:
	D = 0
	bh = Fn3050(m, bf, bg, 1, D, D)
	a = m.M
	if bh == D {
		bi = D
		goto ai
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = Fn3053(m, ch, bh, cg)
	a = m.M
	bi = ci
ai:
	ai = bi
	goto W
X:
	E = 0
	bl = Fn3050(m, bj, bk, 1, E, E)
	a = m.M
	if bl == E {
		bm = E
		goto aj
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = Fn3053(m, cm, bl, cl)
	a = m.M
	bm = cn
aj:
	aj = bm
	goto Y
s:
	if ak != 0 {
		goto ak
	}
	bo = -1
	ct = Fn4117(m)
	a = m.M
	if ct != 0 {
		r = bo
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, cu, 16986391)
	a = m.M
	r = bo
	goto f
ak:
	bp = Fn2105(m, l0)
	a = m.M
	if bp == 0 {
		cv = *(*int32)(unsafe.Add(a, _consts[10]))
		cw = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(F))) = cw
		cx = Fn4103(m, cv, 16964383, F)
		a = m.M
		r = -1
		goto f
	}
	cy = Fn1870(m, bp, 16863632, ak)
	a = m.M
	r = cy
	goto f
t:
	cB = Fn2619(m, I)
	a = m.M
	cC = Fn4654(m, l0, cB, I)
	a = m.M
	bq = cC
	goto Z
u:
	cF = Fn2619(m, H)
	a = m.M
	cG = Fn4654(m, l0, cF, H)
	a = m.M
	br = cG
	goto aa
v:
	cJ = Fn2619(m, G)
	a = m.M
	cK = Fn4654(m, l0, cJ, G)
	a = m.M
	bs = cK
	goto ab
}
func Fn6353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bn, g, bo, y, H, p, ai, z, I, e, aj, J, ak, bp, A, i int32
	var bq, B, br, al, am, bs, bt, bu, bv, bw, K, bx, an, q, L, ao int32
	var by, b, l, bz, bA, bB, N, bC, bD, bE, O, ap, bF, bG, bH, P int32
	var bI, bJ, bK, Q, R, aq, S, bL, ar, bM, T, as, at, au, av, aw int32
	var U, r, ax, V, ay, az, aA, aB, aC, W, s, aD, X, aE, aF, aG int32
	var aH, aI, Y, t, aJ, Z, aK, aL, aM, aN, aO, aa, u, aP, c, ab int32
	var aQ, aR, aS, aT, aU, aV, bN, d, C, aW, bO, bP, bQ, aX, bR, v int32
	var bS, aY, ac, D, bT, aZ, bU, a0, ad, E, bV, a1, F, bW, a2, h int32
	var a3, ae, af, a4, bX, bY, f, a5, n, a6, a7, a8, a9, ag, o, bZ int32
	var ah, w, x, ba, bb, bc, bd, j, be, G, bf, bg, bh, bi, b0, bj int32
	var bk, bl, bm, k int32
	_ = bv
	bn = m.G0
	g = bn - 32
	m.G0 = g
	if l4 == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	H = l3 + bo + -1
l:
	p = 0
	ai = Fn4244(m, l2, l3, p, l4, 20458384, 1, 3, p, p, g+20)
	a = m.M
	if ai == p {
		k = p
		goto c
	}
	z = ai
	I = H
D:
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	aj = 20198636
	if I == 0 {
		A = aj
		i = aj
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if J != 0 {
		goto E
	}
	ak = 20198636
F:
	bp = *(*int32)(unsafe.Add(a, uint32(z+8)))
	A = bp
	i = ak
m:
	bq = m.G0
	B = bq - 16
	m.G0 = B
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if br&2 != 0 {
		goto G
	}
	am = 16917258
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = Fn4103(m, bu, am, B)
	a = m.M
	K = bt
I:
	m.G0 = B + 16
	bx = *(*int32)(unsafe.Add(a, uint32(e+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bx+84)))
	if an&268435456 == 0 {
		goto J
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	L = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if L&32 == 0 {
		goto K
	}
	if L&64 != 0 {
		goto L
	}
	ao = 28
M:
	b = e + ao
N:
	l = int32(uint32(L)>>2) & 7
	if q < 3 {
		goto O
	}
	switch l + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	N = bB
n:
	if N != 123 {
		goto i
	}
	switch l + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = bE
o:
	ap = 1
	if O == 125 {
		c = ap
		goto a
	}
	switch l + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = bH
p:
	if P != 42 {
		goto i
	}
	switch l + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Q = bK
q:
	if Q == 125 {
		c = ap
		goto a
	}
i:
	switch l + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	X = b
	aE = q
	aF = 1
Z:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	switch aH + -123 {
	case 0:
		t = aG
		goto d
	default:
	case 2:
		goto aa
	}
	if aF == 0 {
		t = aG
		goto d
	}
	aI = aH + -42
	if 50 <= uint32(aI) {
		t = 1
		goto d
	}
	Y = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aI))%64)))&Y != 0 {
		c = Y
		goto a
	}
	t = Y
d:
	aJ = aE + -1
	if aJ != 0 {
		X = X + 4
		aE = aJ
		aF = t
		goto Z
	}
	c = 0
a:
	ab = c
r:
	if A != 20198636 {
		goto s
	}
	if ab != 0 {
		goto s
	}
	aQ = l0 + 20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		goto j
	}
	a3 = -1
	ae = aR
	af = 0
ab:
	a4 = a3 + 1
	bX = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bX <= a4 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	f = *(*int32)(unsafe.Add(a, uint32(bY+af)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 1
ac:
	n = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
ad:
	a7 = Fn2162(m, n, e, 2)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto t
	}
	Fn2144(m, n)
	a = m.M
t:
	if a7 < 1 {
		goto ae
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ag&1 == 0 {
		j = ag
		goto e
	}
	o = ag & -2
	bZ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bZ == 20187664 {
		goto af
	}
	j = o
e:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = be + 1
ag:
	G = j
u:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto v
	}
	Fn2144(m, f)
	a = m.M
v:
	if G != 20198636 {
		k = G
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = bi
	if bi != 0 {
		goto w
	}
	Fn2144(m, 20198636)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	k = b0
c:
	m.G0 = g + 32
	return k
C:
	y = l3 + -1
	if l2 == 0 {
		H = y
		goto l
	}
	if uint32(y) < 3 {
		z = l2
		I = y
		goto D
	}
	H = y
	goto l
E:
	if I == 1 {
		A = 20198636
		i = J
		goto m
	}
	ak = J
	goto F
ah:
	bw = *(*int32)(unsafe.Add(a, uint32(al+12)))
	K = bw
	goto I
G:
	al = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if al != 0 {
		goto ah
	}
	am = 16923433
	goto H
J:
	R = 1
	if an&134217728 == 0 {
		c = R
		goto a
	}
	aq = e + 16
	S = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if S < 3 {
		goto ai
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bL != 123 {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if ar == 125 {
		c = R
		goto a
	}
	if ar != 42 {
		goto k
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	if bM == 125 {
		c = R
		goto a
	}
k:
	T = aq
	as = 1
	at = S
aj:
	au = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	switch av + -123 {
	case 0:
		r = au
		goto f
	default:
	case 2:
		goto ak
	}
	if as == 0 {
		r = au
		goto f
	}
	aw = av + -42
	if 50 <= uint32(aw&255) {
		r = 1
		goto f
	}
	U = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aw)&255)%64)))&U != 0 {
		c = U
		goto a
	}
	r = U
f:
	ax = at + -1
	if ax != 0 {
		T = T + 1
		as = r
		at = ax
		goto aj
	}
	c = 0
	goto a
K:
	by = *(*int32)(unsafe.Add(a, uint32(e+28)))
	b = by
	goto N
L:
	ao = 20
	goto M
O:
	if 1 <= q {
		goto i
	}
	ab = 0
	goto r
Q:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	N = bA
	goto n
P:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	N = bz
	goto n
S:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	O = bD
	goto o
R:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	O = bC
	goto o
U:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	P = bG
	goto p
T:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	P = bF
	goto p
W:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	Q = bJ
	goto q
V:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	Q = bI
	goto q
ai:
	if 1 <= S {
		goto k
	}
	ab = 0
	goto r
ak:
	r = 1
	goto f
Y:
	Z = b
	aK = q
	aL = 1
al:
	aM = 0
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	switch aN + -123 {
	case 0:
		u = aM
		goto g
	default:
	case 2:
		goto am
	}
	if aL == 0 {
		u = aM
		goto g
	}
	aO = aN + -42
	if 50 <= uint32(aO&65535) {
		u = 1
		goto g
	}
	aa = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aO)&65535)%64)))&aa != 0 {
		c = aa
		goto a
	}
	u = aa
g:
	aP = aK + -1
	if aP != 0 {
		Z = Z + 2
		aK = aP
		aL = u
		goto al
	}
	c = 0
	goto a
X:
	V = b
	ay = q
	az = l
an:
	aA = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch aB + -123 {
	case 0:
		s = aA
		goto h
	default:
	case 2:
		goto ao
	}
	if az == 0 {
		s = aA
		goto h
	}
	aC = aB + -42
	if 50 <= uint32(aC&255) {
		s = 1
		goto h
	}
	W = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(aC)&255)%64)))&W != 0 {
		c = W
		goto a
	}
	s = W
h:
	aD = ay + -1
	if aD != 0 {
		V = V + 1
		ay = aD
		az = s
		goto an
	}
	c = 0
	goto a
ao:
	s = 1
	goto h
aa:
	t = 1
	goto d
am:
	u = 1
	goto g
j:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		k = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bm + 1
	k = i
	goto c
s:
	aS = *(*int32)(unsafe.Add(a, uint32(K+36)))
	aT = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aU = 16
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(g+aU))) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bN = m.G0
	d = bN - aU
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if aT == aV {
		goto ap
	}
	if aS != 0 {
		goto aq
	}
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if aW == 0 {
		goto ar
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if bO != 0 {
		h = 0
		goto b
	}
ar:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, C, bQ, 16920368)
	a = m.M
	h = bP
b:
	m.G0 = d + 16
	k = h
	goto c
aq:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aT | aX
	bR = Fn2179(m, C, d+12, aS, d+8)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < bR {
		goto as
	}
	if v&1 != 0 {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	aY = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto x
	}
	Fn2144(m, v)
	a = m.M
x:
	ac = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D&1 != 0 {
		h = ac
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	aZ = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		h = ac
		goto b
	}
	Fn2144(m, D)
	a = m.M
	h = ac
	goto b
as:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	a0 = -2
	ad = Fn875(m, C, bU&a0, v&a0, g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E&1 != 0 {
		goto y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		goto y
	}
	Fn2144(m, E)
	a = m.M
y:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F&1 != 0 {
		h = ad
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	a2 = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		h = ad
		goto b
	}
	Fn2144(m, F)
	a = m.M
	h = ad
	goto b
z:
	k = 0
	goto c
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto A
	}
	Fn2144(m, f)
	a = m.M
A:
	if a7 != 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bl == 0 {
		goto j
	}
	a3 = a4
	ae = bl
	af = af + 4
	goto ab
af:
	ah = 0
	w = Fn2208(m, 7)
	a = m.M
	if w == ah {
		G = ah
		goto u
	}
	x = Fn3162(m, w, o)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto B
	}
	Fn2144(m, w)
	a = m.M
B:
	if x == 0 {
		G = ah
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = x
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		j = x
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		j = x
		goto e
	}
	Fn2144(m, o)
	a = m.M
	j = x
	goto e
	goto z
}
func Fn6358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, T, g, j, U, aH, k, aI, s, aJ, V, W, t, X, Y, aK int32
	var u, aL, Z, aM, aN, aO, aP, l, aa, aQ, aR, aS, ab, v, n, w int32
	var x, ac, ad, ae, y, af, aT, ag, z, A, o, ah, aU, p, aV, B int32
	var aW, ai, aj, C, ak, al, aX, D, aY, am, aZ, a0, a1, a2, q, an int32
	var a3, a4, a5, ao, a6, a7, a8, d, a9, ba, bb, ap, bc, E, bd, aq int32
	var F, G, h, be, e, ar, H, as, at, au, I, J, av, K, bf, L int32
	var bg, bh, bi, aw, N, b, r, ax, i, ay, O, P, Q, R, az, aA int32
	var bj, aB, S, f, aC, aD, aE, aF, c int32
	var bk, bl int64
	_, _, _, _, _, _ = aP, aR, a2, a4, bc, bi
	aG = m.G0
	T = 16
	g = aG - T
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = 20456968
	aH = m.G0
	k = aH - T
	m.G0 = k
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if aI&2 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if s == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if aJ == U {
		l = s
		goto f
	}
s:
	V = *(*int32)(unsafe.Add(a, uint32(j+172)))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if W < 2 {
		goto e
	}
	t = V + 20
	X = W + -1
t:
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y+85))))
	if aK&2 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(Y+448)))
	if u == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if aL == U {
		l = u
		goto f
	}
g:
	Z = X + -1
	if Z != 0 {
		t = t + 4
		X = Z
		goto t
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = Fn4103(m, aO, 16923199, k)
	a = m.M
	l = aN
f:
	m.G0 = k + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aa == 20198044 {
		goto h
	}
	aQ = Fn2627(m, aa, 20198044)
	a = m.M
	if aQ != 0 {
		goto h
	}
	aR = Fn4136(m)
	a = m.M
	ab = 0
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if v == n {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto v
	}
	x = v
w:
	if x != n {
		goto x
	}
	A = 1
j:
	if A != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = 20456968
	aU = m.G0
	p = aU - 16
	m.G0 = p
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o+85))))
	if aV&2 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+448)))
	if B == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if aW == ah {
		q = B
		goto l
	}
y:
	ai = *(*int32)(unsafe.Add(a, uint32(o+172)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if aj < 2 {
		goto k
	}
	C = ai + 20
	ak = aj + -1
z:
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(al+85))))
	if aX&2 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(al+448)))
	if D == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if aY == ah {
		q = D
		goto l
	}
m:
	am = ak + -1
	if am != 0 {
		C = C + 4
		ak = am
		goto z
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = Fn4103(m, a1, 16923199, p)
	a = m.M
	q = a0
l:
	m.G0 = p + 16
	an = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if an == 20198044 {
		goto n
	}
	a3 = Fn2627(m, an, 20198044)
	a = m.M
	if a3 != 0 {
		goto n
	}
	a4 = Fn4136(m)
	a = m.M
	ao = 0
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	a8 = m.G0
	d = a8 - 16
	m.G0 = d
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if l1 != 20198636 {
		goto B
	}
	ap = 16920033
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(d))) = 16907966
	bc = Fn4103(m, a9, 16847981, d)
	a = m.M
	m.G0 = d + 16
	c = 0
a:
	m.G0 = g + 16
	return c
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ab = aS
	goto u
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if E == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if bd < 1 {
		goto b
	}
	aq = 0
	F = E
	G = aq
	h = aq
D:
	be = *(*int32)(unsafe.Add(a, uint32(F+12)))
	e = *(*int32)(unsafe.Add(a, uint32(be+G)))
	if e == l1 {
		N = F
		b = h
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
E:
	H = Fn2162(m, e, l1, 2)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	if H != 0 {
		goto F
	}
	au = 0
G:
	if H < 0 {
		goto H
	}
	I = au
I:
	if I == 0 {
		goto J
	}
	if I == 2 {
		L = h
		goto c
	}
	c = 0
	goto a
d:
	A = z
	goto j
v:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ae < 1 {
		z = ad
		goto d
	}
	y = w + 16
	af = ae
K:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if aT == n {
		goto L
	}
	ag = af + -1
	if ag == 0 {
		z = ad
		goto d
	}
	y = y + 4
	af = ag
	goto K
M:
	z = base.B2i32(n == 20217688)
	goto d
x:
	ac = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if ac != 0 {
		x = ac
		goto w
	}
	goto M
L:
	A = 1
	goto j
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ao = a5
	goto A
B:
	ba = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	ap = bb
	goto C
o:
	r = 20198636
	ax = N + 4
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	if i <= b {
		c = r
		goto a
	}
	ay = i + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	P = *(*int32)(unsafe.Add(a, uint32(O+b<<2)))
	if ay <= b {
		goto q
	}
	Q = (i + (b ^ -1)) & 3
	if Q == 0 {
		S = b
		goto N
	}
	R = O + b<<2
	az = Q
O:
	aA = R + 4
	bj = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	aB = az + -1
	if aB != 0 {
		R = aA
		az = aB
		goto O
	}
	S = b + Q
N:
	if uint32(i-b+-2) < 3 {
		goto q
	}
	f = O + S<<2
	aC = S ^ -1 + i
P:
	bk = *(*int64)(unsafe.Add(a, uint32(f+4)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(f+12)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = bl
	aD = aC + -4
	if aD != 0 {
		f = f + 16
		aC = aD
		goto P
	}
q:
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		c = r
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	if aF != 0 {
		c = r
		goto a
	}
	Fn2144(m, P)
	a = m.M
	c = r
	goto a
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aw != 0 {
		N = aw
		b = L
		goto o
	}
	c = 20198636
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	bi = Fn4103(m, bh, 16982104, g)
	a = m.M
	c = bg
	goto a
c:
	if H != 0 {
		goto Q
	}
	goto b
r:
	L = h + 1
	goto c
J:
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if J == 0 {
		goto r
	}
	av = 4
	K = h + 1
	bf = *(*int32)(unsafe.Add(a, uint32(J+av)))
	if bf <= K {
		L = K
		goto c
	}
	F = J
	G = G + av
	h = K
	goto D
F:
	au = 2
	goto G
H:
	I = 1
	goto I
	goto r
}
func Fn6815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, z, al, am, f, A, B, d, r, an, ao, ap, aq int32
	var k, ar, as, at, g, C, au, D, av, E, s, t, F, G, e, aw int32
	var H, ax, I, ay, az, aA, J, K, L, aB, aC, l, aD, aE, aF, aG int32
	var h, aH, N, O, P, aI, aJ, aK, aL, i, Q, R, S, T, U, u int32
	var V, W, aM, X, j, n, o, v, w, Y, aN, aO, aP, Z, aQ, x int32
	var aa, ab, aR, aS, aT, ac, ad, ae, c, aU, p, af, ag, q, ah, ai int32
	var aV, aW, aX, aY, aZ, a0, a1 int64
	_ = aB
	y = 0
	aj = m.G0
	b = aj - 112
	m.G0 = b
	if l3 == y {
		z = y
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = ak
i:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aV = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -2
	if l1 == al {
		goto f
	}
	if l2 != 2 {
		goto f
	}
	if l3 == 0 {
		d = l1
		goto j
	}
f:
	f = 0
	A = 2
	B = Fn4244(m, l1, l2, f, l3, 20469412, A, A, f, f, b+80)
	a = m.M
	if B == f {
		c = f
		goto a
	}
	d = B
j:
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = Fn6812(m, an, b+16)
	a = m.M
	if ao == r {
		c = r
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aq = m.G0
	k = aq - 16
	m.G0 = k
	ar = Fn1653(m, ap, k+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		g = ar
		goto k
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, at, 16791302)
	a = m.M
	g = -1
k:
	m.G0 = k + 16
	if g != -1 {
		goto l
	}
	C = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if D == C {
		E = C
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = av
m:
	if E != 0 {
		c = r
		goto a
	}
l:
	s = 1
	t = 0
	F = z + l2
	G = F + -2
	if G == t {
		j = s
		n = t
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if e == 0 {
		R = G
		goto n
	}
	if e != 20198636 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -2
p:
	Q = F + -3
	if Q == 0 {
		j = s
		n = t
		goto c
	}
	R = Q
n:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if T == S {
		V = S
		goto q
	}
	U = 0
	u = Fn2163(m, T)
	a = m.M
	if u < U {
		c = U
		goto a
	}
	if uint32(R) < 2 {
		j = s
		n = u
		goto c
	}
	V = u
q:
	W = 0
	aM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	X = Fn2163(m, aM)
	a = m.M
	if X < W {
		c = W
		goto a
	}
	j = X
	n = V
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, w)
	a = m.M
	if j == 0 {
		goto g
	}
	if n != 0 {
		goto g
	}
	if v == -2 {
		goto r
	}
g:
	Y = base.B2i32(j == 0)
	if v == -2 {
		goto s
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aN != 47 {
		goto t
	}
s:
	aO = Fn12433(m, o, g, Y)
	a = m.M
	Z = aO
u:
	ad = Z
v:
	if w != 0 {
		goto w
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2365(m, aU)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	m.G0 = b + 112
	return c
o:
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = *(*int32)(unsafe.Add(a, uint32(aw+48)))
	if H != 0 {
		goto x
	}
	I = 0
y:
	if I != 0 {
		goto z
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	K = Fn12692(m, J, 46)
	a = m.M
	if K != 0 {
		goto A
	}
	L = J
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	aB = Fn4103(m, az, 16850624, b)
	a = m.M
	c = ay
	goto a
z:
	aC = m.G0
	l = aC - 16
	m.G0 = l
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aD != 20150792 {
		goto C
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[112]))
	aG = Fn3418(m, aF, 16860708, 1)
	a = m.M
	if aG != 0 {
		i = aE
		goto b
	}
C:
	h = Fn507(m, e)
	a = m.M
	if h != 0 {
		goto D
	}
	i = 0
b:
	m.G0 = l + 16
	if i != 0 {
		goto p
	}
	c = 0
	goto a
x:
	ax = *(*int32)(unsafe.Add(a, uint32(H+132)))
	I = base.B2i32(ax != 0)
	goto y
A:
	L = K + 1
	goto B
D:
	aH = Fn1653(m, h, l+12)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if !(P < 1) {
		aI = 0
		aJ = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, aJ, 16890969)
		a = m.M
		i = aI
		goto b
	}
	if !(-1 < P) {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, aL, 16891150)
		a = m.M
		i = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aH
	i = 1
	goto b
r:
	aQ = m.G0
	x = aQ - 16
	m.G0 = x
	aa = Fn12405(m, o, x+12, 20539868, 20539872, 1)
	a = m.M
	ab = -1
	if aa != ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 44
	ac = ab
F:
	m.G0 = x + 16
	ad = ac
	goto v
t:
	aP = Fn12387(m, v, o, g, Y)
	a = m.M
	Z = aP
	goto u
E:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[99]))
	aT = Fn12387(m, aa, aS, g, aR)
	a = m.M
	ac = aT
	goto F
G:
	if ad == 0 {
		goto H
	}
	ae = 20150632
I:
	c = ae
	goto a
w:
	Fn4781(m, w)
	a = m.M
	goto G
H:
	ae = 20150616
	goto I
}
func Fn6824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aa, b, ab, x, ac, ad, e, y, j, k, ae, af, z, A, ag int32
	var l, ah, ai, aj, n, B, ak, C, al, D, s, f, am, E, an, F int32
	var ao, ap, aq, G, H, I, ar, as, o, at, au, av, aw, g, ax, J int32
	var K, L, ay, az, aA, aB, h, aC, c, i, N, O, p, aD, aE, P int32
	var t, aF, aG, u, aH, aI, aJ, Q, aK, v, R, S, aL, aM, T, U int32
	var V, aN, aO, d, aP, q, W, X, r, Y, Z int32
	var aQ, aR, aS, aT, aU, aV, aW int64
	_, _, _ = ac, ar, aO
	w = 0
	aa = m.G0
	b = aa - 96
	m.G0 = b
	if l3 == w {
		x = w
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	x = ab
h:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	aQ = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -2
	if l3 != 0 {
		goto f
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l2+-1) < 2 {
		j = l1
		goto i
	}
f:
	e = 0
	y = Fn4244(m, l1, l2, e, l3, 20469884, 1, 2, e, e, b+84)
	a = m.M
	if y == e {
		d = e
		goto a
	}
	j = y
i:
	k = 0
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = Fn6812(m, ae, b+24)
	a = m.M
	if af == k {
		d = k
		goto a
	}
	z = x + l2
	if z == 1 {
		c = -2
		i = 511
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if A != 0 {
		goto j
	}
	s = 511
k:
	f = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if f != 20198636 {
		goto l
	}
	c = -2
	i = s
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if c == -2 {
		goto m
	}
	O = c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aD = 0
	aE = m.G0
	P = 16
	t = aE - P
	m.G0 = t
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	aG = Fn5018(m, aF, 16864658, 16897997, b)
	a = m.M
	m.G0 = t + P
	if aG < 0 {
		d = aD
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, u)
	a = m.M
	if c == -2 {
		goto o
	}
	if c == -2 {
		goto p
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aH != 47 {
		goto q
	}
p:
	aI = Fn12428(m, p, i)
	a = m.M
	Q = aI
r:
	U = Q
s:
	if u != 0 {
		goto t
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2365(m, aP)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto e
	}
	Fn2144(m, r)
	a = m.M
e:
	m.G0 = b + 96
	return d
j:
	ag = m.G0
	l = ag - 16
	m.G0 = l
	ah = Fn1653(m, A, l+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ai == 0 {
		n = ah
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aj, 16791302)
	a = m.M
	n = -1
u:
	m.G0 = l + 16
	if n != -1 {
		goto v
	}
	B = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if C == B {
		D = B
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = al
w:
	if D != 0 {
		d = k
		goto a
	}
v:
	if z == 2 {
		c = -2
		i = n
		goto c
	}
	s = n
	goto k
l:
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, uint32(am+48)))
	if E != 0 {
		goto x
	}
	F = 0
y:
	if F != 0 {
		goto z
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	H = Fn12692(m, G, 46)
	a = m.M
	if H != 0 {
		goto A
	}
	I = G
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ar = Fn4103(m, ap, 16850624, b+16)
	a = m.M
	d = ao
	goto a
z:
	as = m.G0
	o = as - 16
	m.G0 = o
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at != 20150792 {
		goto C
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[112]))
	aw = Fn3418(m, av, 16860708, 1)
	a = m.M
	if aw != 0 {
		h = au
		goto b
	}
C:
	g = Fn507(m, f)
	a = m.M
	if g != 0 {
		goto D
	}
	h = 0
b:
	m.G0 = o + 16
	if h == 0 {
		d = k
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = aC
	i = s
	goto c
x:
	an = *(*int32)(unsafe.Add(a, uint32(E+132)))
	F = base.B2i32(an != 0)
	goto y
A:
	I = H + 1
	goto B
D:
	ax = Fn1653(m, g, o+12)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if !(L < 1) {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, az, 16890969)
		a = m.M
		h = ay
		goto b
	}
	if !(-1 < L) {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, aB, 16891150)
		a = m.M
		h = aA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ax
	h = 1
	goto b
m:
	O = -1
	goto n
o:
	aK = m.G0
	v = aK - 16
	m.G0 = v
	R = Fn12405(m, p, v+12, 20539868, 20539872, 1)
	a = m.M
	S = -1
	if R != S {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 44
	T = S
F:
	m.G0 = v + 16
	U = T
	goto s
q:
	aJ = Fn12384(m, c, p)
	a = m.M
	Q = aJ
	goto r
E:
	aL = *(*int32)(unsafe.Add(a, _consts[99]))
	aM = Fn12384(m, R, aL)
	a = m.M
	T = aM
	goto F
G:
	if -1 < U {
		d = 20198636
		goto a
	}
	V = 0
	aN = *(*int32)(unsafe.Add(a, _consts[25]))
	aO = Fn4139(m, aN, N, V)
	a = m.M
	d = V
	goto a
t:
	Fn4781(m, u)
	a = m.M
	goto G
}
func Fn7048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, a6, r, V, i, ax, ay, az, aA, s, a7, a8, a9, g, ba int32
	var bb, bc, aB, bd, d, be, t, bf, u, bg, aC, v, bh, W, j, aD int32
	var aE, aF, aG, X, aH, aI, aJ, Y, aK, aL, bi, p, aM, bj, bk, bl int32
	var c, bm, aN, bn, bo, h, Z, w, aa, ab, ac, x, aO, y, z, ad int32
	var A, ae, af, ag, B, aP, C, D, ah, E, ai, aj, ak, F, aQ, G int32
	var H, al, I, am, an, ao, J, aR, K, L, ap, N, aq, ar, as, O int32
	var aS, P, Q, at, R, au, av, aw, S, aT, T, U, aU, bp, bq, aV int32
	var br, k, l, bs, bt, bu, bv, bw, n, aW, bx, by, f, q, bz, aX int32
	var bA, aY, aZ, a0, a1, bB, bC, a2, bD, o, a3, a4, bE, e int32
	_, _ = bd, bq
	a5 = m.G0
	b = a5 - 144
	m.G0 = b
	if l3 == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	V = a6
l:
	i = 0
	ax = Fn4244(m, l1, l2, i, l3, 20476940, i, 1, i, i, b+24)
	a = m.M
	if ax == i {
		e = i
		goto a
	}
	ay = ax
	az = V
p:
	aA = 0
	if l2 == aA-az {
		c = aA
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&16 != 0 {
		goto q
	}
	a9 = m.G0
	g = a9 - 16
	m.G0 = g
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	if s != 20198636 {
		goto r
	}
	aB = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17048727
	*(*int32)(unsafe.Add(a, uint32(g))) = 16802760
	bd = Fn4103(m, ba, 16847981, g)
	a = m.M
	m.G0 = g + 16
	e = 0
a:
	m.G0 = b + 144
	return e
o:
	r = 0
	if l1 == r {
		V = r
		goto l
	}
	if uint32(l2) < 2 {
		ay = l1
		az = r
		goto p
	}
	V = r
	goto l
m:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	aN = 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aN))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	h = bm<<8 | bn<<(uint(aN)%32) | bo
	if c == 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w == 0 {
		y = Z
		z = w
		goto e
	}
	if w != Z&255 {
		y = Z
		z = w
		goto e
	}
	aa = c + 1
	ab = 16875490
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if x == 0 {
		y = ac
		z = x
		goto e
	}
	aO = 1
	if x == ac&255 {
		aa = aa + aO
		ab = ab + aO
		goto t
	}
	y = ac
	z = x
e:
	if z-y&255 == 0 {
		goto n
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == 0 {
		C = ad
		D = A
		goto f
	}
	if A != ad&255 {
		C = ad
		D = A
		goto f
	}
	ae = c + 1
	af = 16809669
u:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if B == 0 {
		C = ag
		D = B
		goto f
	}
	aP = 1
	if B == ag&255 {
		ae = ae + aP
		af = af + aP
		goto u
	}
	C = ag
	D = B
f:
	if D-C&255 != 0 {
		goto v
	}
	k = h
	l = 0
b:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bv = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[123])))
	bw = m.G0
	n = bw - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	aW = n + 12
	Fn2994(m, aW)
	a = m.M
	bx = Fn3065(m, aW, bv, b)
	a = m.M
	if -1 < bx {
		goto w
	}
	Fn2998(m, n+12)
	a = m.M
	f = 0
x:
	m.G0 = n + 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = 0
	if f == q {
		e = q
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if bz != 0 {
		goto y
	}
	e = f
	goto a
q:
	d = Fn3114(m, s, b+20)
	a = m.M
	if d != 0 {
		goto z
	}
	e = 0
	goto a
r:
	bb = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	aB = bc
	goto s
z:
	if d&3 == 0 {
		j = d
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if be != 0 {
		goto A
	}
	aM = d - d
B:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aM == bj {
		c = d
		goto m
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bl, 16867040)
	a = m.M
	e = bk
	goto a
d:
	aM = p - d
	goto B
c:
	aD = j + -5
	aE = j + -4
C:
	aF = 4
	aG = aD + aF
	X = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = X
		goto C
	}
	aJ = aG
	Y = X
D:
	aK = 1
	aL = aJ + aK
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bi != 0 {
		aJ = aL
		Y = Y + aK
		goto D
	}
	p = aL
	goto d
A:
	t = d + 1
	if t&3 == 0 {
		j = t
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bf == 0 {
		p = t
		goto d
	}
	u = d + 2
	if u&3 == 0 {
		j = u
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bg == 0 {
		p = u
		goto d
	}
	aC = 3
	v = d + aC
	if v&aC == 0 {
		j = v
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bh == 0 {
		p = v
		goto d
	}
	W = d + 4
	if W&3 != 0 {
		p = W
		goto d
	}
	j = W
	goto c
E:
	br = base.I32_div_u_s(h, int32(1000))
	k = br
	l = 3
	goto b
n:
	if h != 0 {
		goto F
	}
	aV = 2
G:
	k = h
	l = aV
	goto b
v:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E == 0 {
		G = ah
		H = E
		goto g
	}
	if E != ah&255 {
		G = ah
		H = E
		goto g
	}
	ai = c + 1
	aj = 16841831
H:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if F == 0 {
		G = ak
		H = F
		goto g
	}
	aQ = 1
	if F == ak&255 {
		ai = ai + aQ
		aj = aj + aQ
		goto H
	}
	G = ak
	H = F
g:
	if H-G&255 == 0 {
		k = h
		l = 1
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		K = al
		L = I
		goto h
	}
	if I != al&255 {
		K = al
		L = I
		goto h
	}
	am = c + 1
	an = 16846167
I:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if J == 0 {
		K = ao
		L = J
		goto h
	}
	aR = 1
	if J == ao&255 {
		am = am + aR
		an = an + aR
		goto I
	}
	K = ao
	L = J
h:
	if L-K&255 == 0 {
		k = h
		l = 2
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N == 0 {
		P = ap
		Q = N
		goto i
	}
	if N != ap&255 {
		P = ap
		Q = N
		goto i
	}
	aq = c + 1
	ar = 16846121
J:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if O == 0 {
		P = as
		Q = O
		goto i
	}
	aS = 1
	if O == as&255 {
		aq = aq + aS
		ar = ar + aS
		goto J
	}
	P = as
	Q = O
i:
	if Q-P&255 == 0 {
		goto E
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R == 0 {
		T = at
		U = R
		goto j
	}
	if R != at&255 {
		T = at
		U = R
		goto j
	}
	au = c + 1
	av = 16845997
K:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if S == 0 {
		T = aw
		U = S
		goto j
	}
	aT = 1
	if S == aw&255 {
		au = au + aT
		av = av + aT
		goto K
	}
	T = aw
	U = S
j:
	if U-T&255 == 0 {
		k = h
		l = 4
		goto b
	}
	aU = 0
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = Fn4103(m, bp, 16911990, aU)
	a = m.M
	e = aU
	goto a
F:
	aV = 4
	goto G
w:
	by = Fn3011(m, n+12)
	a = m.M
	f = by
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aX == 20198636 {
		e = f
		goto a
	}
	bA = Fn7031(m, b+32, 16999354, aX, 20198636)
	a = m.M
	if -1 < bA {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		e = q
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		e = q
		goto a
	}
	Fn2144(m, f)
	a = m.M
	e = q
	goto a
L:
	a0 = b + 32
	a1 = Fn12685(m, a0)
	a = m.M
	if -1 < a1 {
		goto M
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bC, 16900328)
	a = m.M
	o = bB
N:
	Fn3176(m, b+28, o)
	a = m.M
	if o == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = bE
	goto a
M:
	a2 = 0
	bD = Fn3050(m, a0, a1, 1, a2, a2)
	a = m.M
	o = bD
	goto N
}
func Fn7610(m *base.Module, l0 int32) int32 {
	a := m.M
	var aF, H, t, b, c, aG, aH, k, l, aI, aJ, I, J, u, j, K int32
	var L, N, O, P, v, Q, aK, R, aL, d, n, S, T, aM, w, U int32
	var V, aN, aO, aP, aQ, o, p, aR, aS, W, X, x, h, Y, Z, q int32
	var aa, ab, r, aT, aU, y, ac, ad, ae, af, ag, ah, z, ai, aV, aj int32
	var aW, ak, f, al, am, s, aX, an, ao, ap, aq, ar, aY, as, aZ, e int32
	var i, at, A, a0, B, C, a1, D, au, av, E, aw, ax, ay, F, az int32
	var aA, G, aB, aC, g, aD, aE int32
	aF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aF != 0 {
		aE = 0
		goto m
	}
	H = 8
	t = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	b = *(*int32)(unsafe.Add(a, uint32(t+H)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c != 0 {
		goto n
	}
	if b != 0 {
		goto o
	}
	d = 20309452
c:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = d
	if b < 1 {
		g = d
		goto b
	}
	n = 16
	S = b
p:
	T = *(*int32)(unsafe.Add(a, uint32(t+n)))
	aM = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aM == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(T+16)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
q:
	*(*int32)(unsafe.Add(a, uint32(d+n))) = w
	V = S + -1
	if V != 0 {
		n = n + 4
		S = V
		goto p
	}
	g = d
b:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
r:
	aE = g
m:
	return aE
s:
	F = *(*int32)(unsafe.Add(a, uint32(C+B<<2+16)))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
t:
	aA = e + i + 12
	G = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = F
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		g = e
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	if aC != 0 {
		g = e
		goto b
	}
	Fn2144(m, G)
	a = m.M
	g = e
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	return 0
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO == 1 {
		goto u
	}
	if b != 0 {
		goto v
	}
	f = 20309452
f:
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		e = f
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		e = f
		goto d
	}
	Fn2144(m, c)
	a = m.M
	e = f
d:
	if b+-1 < 0 {
		goto a
	}
	i = b << 2
	at = b
w:
	A = aN + -4 + i
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = *(*int32)(unsafe.Add(a, uint32(t+12+i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if B != a1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(C+16)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
x:
	av = e + i + 12
	E = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = D
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	if ax != 0 {
		goto g
	}
	Fn2144(m, E)
	a = m.M
g:
	ay = at + -1
	if 0 < ay {
		i = i + -4
		at = ay
		goto w
	}
	goto a
o:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto c
	}
	if 20 < uint32(b) {
		goto y
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aH + b<<3
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	if l == aG {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))) = aJ + -1
	Fn2197(m, l)
	a = m.M
	u = l
z:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	j = u
A:
	K = b << 2
	if K == 0 {
		goto B
	}
	base.MemoryFill(m, j+16, int32(0), K)
B:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	v = j + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	Q = j + -4
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aK&3
	R = L + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	d = j
	goto c
i:
	d = 0
	goto c
C:
	J = Fn4137(m)
	a = m.M
	if J != 0 {
		j = J
		goto A
	}
	goto i
h:
	I = Fn4222(m, 20216096, b)
	a = m.M
	if I != 0 {
		u = I
		goto z
	}
	goto i
y:
	if 536870907 < uint32(b) {
		goto C
	}
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	s = c + -8
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if aX != 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = s
	ar = c + -4
	aY = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | aY&3
	as = an + 3824
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = s
D:
	e = c
	goto d
v:
	if -1 < b {
		goto E
	}
	Fn4147(m, 16960884, 40)
	a = m.M
j:
	ak = 0
F:
	f = ak
	goto f
k:
	Y = 0
	Z = b
	q = Y
	aa = Y
G:
	ab = 1
	r = *(*int32)(unsafe.Add(a, uint32(c+16+q)))
	if aa&ab != 0 {
		y = ab
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+85))))
	y = int32(uint32(aU&64) >> 6)
H:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
I:
	*(*int32)(unsafe.Add(a, uint32(h+q+16))) = r
	ad = Z + -1
	if ad != 0 {
		Z = ad
		q = q + 4
		aa = y
		goto G
	}
	if y == 0 {
		ak = h
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	z = h + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	ai = h + -4
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aV&3
	aj = ae + 3824
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	f = h
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	h = x
	goto k
E:
	if 20 < uint32(b) {
		goto J
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aQ + b<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if p == aP {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = aS + -1
	Fn2197(m, p)
	a = m.M
	x = p
	goto l
K:
	X = Fn4137(m)
	a = m.M
	if X != 0 {
		h = X
		goto k
	}
	goto j
e:
	W = Fn4222(m, 20216096, b)
	a = m.M
	if W != 0 {
		x = W
		goto l
	}
	goto j
J:
	if 536870907 < uint32(b) {
		goto K
	}
	goto e
	goto e
}
func Fn7908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, P, l, aJ, aK, aL, g, aM, aN, aO, Q, aP, f, v, aQ, aR int32
	var R, aS, aT, S, aU, w, aV, T, aW, aX, U, A, aY, aZ, x, b int32
	var a0, a1, V, a2, c, a3, W, a4, a5, X, Y, Z, n, aa, ab, a6 int32
	var y, ac, a7, a8, a9, B, C, ad, ae, D, af, ag, ba, ah, ai, E int32
	var d, e, q, F, aj, z, ak, al, am, an, bb, bc, ao, ap, aq, G int32
	var r, ar, s, as, bd, H, be, I, o, at, au, bf, av, bg, bh, bi int32
	var bj, J, h, bk, bl, aw, ax, ay, K, t, az, u, aA, bm, L, bn int32
	var N, p, aB, aC, bo, aD, bp, bq, br, bs, O, i, aE, bt, bu, bv int32
	var bw, aF, j, k, aG, aH int32
	_, _, _, _, _, _, _, _, _ = aP, aV, aW, aZ, a1, a3, a4, bu, bw
	aI = m.G0
	P = 16
	l = aI - P
	m.G0 = l
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&P != 0 {
		goto l
	}
	aL = m.G0
	g = aL - 16
	m.G0 = g
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if l1 != 20198636 {
		goto m
	}
	Q = 16920033
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(g))) = 16891319
	aP = Fn4103(m, aM, 16847981, g)
	a = m.M
	m.G0 = g + 16
	aG = 0
o:
	m.G0 = l + 16
	return aG
l:
	f = Fn3074(m, l1, l+12)
	a = m.M
	if f == 0 {
		goto d
	}
	v = 0
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+v)))
	if aQ != 0 {
		v = v + 4
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if (v+0)>>2 == aR {
		goto q
	}
	R = 0
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aS, 16867040)
	a = m.M
	j = R
	k = R
a:
	Fn2365(m, k)
	a = m.M
	Fn2365(m, f)
	a = m.M
	aG = j
	goto o
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	Q = aO
	goto n
d:
	aF = 0
	j = aF
	k = aF
	goto a
q:
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = aT
	S = l + 8
	aU = *(*int32)(unsafe.Add(a, _consts[128]))
	if aU != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 20540192
r:
	w = Fn12700(m, f)
	a = m.M
	if 1 <= uint32(w) {
		goto s
	}
	aV = Fn12709(m, S, f, w+1)
	a = m.M
t:
	aX = 0
	U = *(*int32)(unsafe.Add(a, _consts[96]))
	if U == aX {
		goto e
	}
	if U == 68 {
		goto e
	}
	A = 0
	aY = *(*int32)(unsafe.Add(a, _consts[25]))
	aZ = Fn4139(m, aY, A, A)
	a = m.M
	j = 0
	k = A
	goto a
s:
	T = 0
	aW = Fn12709(m, S, f, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = T
	goto t
e:
	x = w + 1
	if 536870911 < uint32(x) {
		goto u
	}
	b = Fn2362(m, x<<2)
	a = m.M
	if b != 0 {
		goto v
	}
u:
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = Fn1132(m, a0)
	a = m.M
	goto d
v:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = V
	a2 = *(*int32)(unsafe.Add(a, _consts[128]))
	if a2 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 20540192
w:
	c = Fn12700(m, f)
	a = m.M
	if uint32(x) <= uint32(c) {
		goto x
	}
	a3 = Fn12709(m, b, f, c+1)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, _consts[96]))
	if a5 != 0 {
		goto z
	}
	if c == 0 {
		goto f
	}
	X = c & 3
	Y = 0
	if uint32(c) < 4 {
		ad = Y
		ae = Y
		goto A
	}
	Z = 0
	n = b
	aa = Z
	ab = Z
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	y = 65536
	ac = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(n+ac)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	B = aa + base.B2i32(uint32(y) < uint32(a6)) + base.B2i32(uint32(y) < uint32(a7)) + base.B2i32(uint32(y) < uint32(a8)) + base.B2i32(uint32(y) < uint32(a9))
	C = ab + ac
	if c&-4 != C {
		n = n + 16
		aa = B
		ab = C
		goto B
	}
	if X == 0 {
		E = B
		goto C
	}
	ad = B
	ae = C
A:
	D = b + ae<<2
	af = ad
	ag = X
D:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = af + base.B2i32(65536 < uint32(ba))
	ai = ag + -1
	if ai != 0 {
		D = D + 4
		af = ah
		ag = ai
		goto D
	}
	E = ah
C:
	if E == 0 {
		goto f
	}
	d = E + c
	if 536870911 < uint32(d) {
		goto g
	}
	e = Fn2362(m, d<<2)
	a = m.M
	if e == 0 {
		goto g
	}
	q = 0
	F = b
	aj = c
E:
	z = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(z) < 65537 {
		goto F
	}
	ak = 2
	al = e + q<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(uint32(z)>>16) | 65536
	*(*int32)(unsafe.Add(a, uint32(al+4))) = z & 65535
	am = q + ak
G:
	an = aj + -1
	if an != 0 {
		q = am
		F = F + 4
		aj = an
		goto E
	}
	if -1 < d {
		goto H
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bc, 16908232)
	a = m.M
	h = bb
b:
	Fn2365(m, e)
	a = m.M
	j = h
	k = b
	goto a
x:
	if x == 0 {
		goto I
	}
	aH = 0
	W = w + aH
	a4 = Fn12709(m, b, f, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+W<<2))) = aH
I:
	goto y
g:
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	bw = Fn1132(m, bv)
	a = m.M
	j = 0
	k = b
	goto a
z:
	aE = 0
	bt = *(*int32)(unsafe.Add(a, _consts[25]))
	bu = Fn4139(m, bt, aE, aE)
	a = m.M
	j = V
	k = b
	goto a
f:
	if -1 < c {
		goto J
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bl, 16908232)
	a = m.M
	i = bk
c:
	j = i
	k = b
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(e+q<<2))) = z
	am = q + 1
	goto G
H:
	switch int32(3) {
	case 0:
		goto K
	case 1:
		goto L
	default:
	case 3:
		goto M
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bj, 16944782)
	a = m.M
	J = bi
h:
	h = J
	goto b
M:
	bh = Fn3058(m, e, d)
	a = m.M
	h = bh
	goto b
L:
	bg = Fn3057(m, e, d)
	a = m.M
	h = bg
	goto b
K:
	switch d {
	case 0:
		J = 20275416
		goto h
	case 1:
		goto N
	default:
	}
	G = e + d
	r = e
O:
	ar = 127
	if uint32(G) <= uint32(r) {
		I = ar
		goto i
	}
	if r&3 == 0 {
		goto P
	}
	H = r
Q:
	be = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if -1 < be {
		r = H + 1
		goto O
	}
R:
	I = 255
i:
	o = Fn3042(m, d, I)
	a = m.M
	if o != 0 {
		goto S
	}
	h = 0
	goto b
N:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ap = ao & 255
	if ao < 0 {
		goto T
	}
	aq = ap*24 + 20302276
U:
	h = aq
	goto b
T:
	aq = ap<<5 + 20301252
	goto U
P:
	s = r
V:
	as = s + 4
	if uint32(G) < uint32(as) {
		goto W
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if bd&-2139062144 == 0 {
		s = as
		goto V
	}
	goto R
W:
	if s == G {
		I = ar
		goto i
	}
	H = s
	goto Q
S:
	at = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if at&32 == 0 {
		goto X
	}
	if at&64 != 0 {
		goto Y
	}
	au = 28
Z:
	av = o + au
aa:
	if d == 0 {
		J = o
		goto h
	}
	base.MemoryCopy(m, av, e, d)
	h = o
	goto b
X:
	bf = *(*int32)(unsafe.Add(a, uint32(o+28)))
	av = bf
	goto aa
Y:
	au = 20
	goto Z
J:
	switch int32(3) {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	case 3:
		goto ad
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bs, 16944782)
	a = m.M
	O = br
j:
	i = O
	goto c
ad:
	bq = Fn3058(m, b, c)
	a = m.M
	i = bq
	goto c
ac:
	bp = Fn3057(m, b, c)
	a = m.M
	i = bp
	goto c
ab:
	switch c {
	case 0:
		O = 20275416
		goto j
	case 1:
		goto ae
	default:
	}
	K = b + c
	t = b
af:
	az = 127
	if uint32(K) <= uint32(t) {
		N = az
		goto k
	}
	if t&3 == 0 {
		goto ag
	}
	L = t
ah:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if -1 < bn {
		t = L + 1
		goto af
	}
ai:
	N = 255
k:
	p = Fn3042(m, c, N)
	a = m.M
	if p != 0 {
		goto aj
	}
	i = 0
	goto c
ae:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	ax = aw & 255
	if aw < 0 {
		goto ak
	}
	ay = ax*24 + 20302276
al:
	i = ay
	goto c
ak:
	ay = ax<<5 + 20301252
	goto al
ag:
	u = t
am:
	aA = u + 4
	if uint32(K) < uint32(aA) {
		goto an
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if bm&-2139062144 == 0 {
		u = aA
		goto am
	}
	goto ai
an:
	if u == K {
		N = az
		goto k
	}
	L = u
	goto ah
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aB&32 == 0 {
		goto ao
	}
	if aB&64 != 0 {
		goto ap
	}
	aC = 28
aq:
	aD = p + aC
ar:
	if c == 0 {
		O = p
		goto j
	}
	base.MemoryCopy(m, aD, b, c)
	i = p
	goto c
ao:
	bo = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aD = bo
	goto ar
ap:
	aC = 20
	goto aq
}
func Fn8194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, s, t, u, f, d, ac, v, ad, w, x, y, z, A, B int32
	var C, ae, D, j, E, af, g, h, k, F, G, l, H, I, n, J int32
	var K, L, N, O, o, P, Q int32
	var i, c, R, ag, ah, S, p, T, U, ai, V, e, W, X, Y, q int64
	var Z, aa, r int64
	ab = m.G0
	b = ab - 32
	m.G0 = b
	i = base.I64_extend_i32_u(l2)
	c = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(c^-1) < uint64(i) {
		Q = 3
	} else {
		s = 64
		R = c & 63
		t = base.I32_wrap_i64(R)
		if R == 0 {
			u = s
		} else {
			u = t
		}
		if c != 0 {
			f = u
		} else {
			f = t
		}
		d = s - f
		if uint32(d) < uint32(l2) {
			if f != 0 {
				af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
				ai = *(*int64)(unsafe.Add(a, uint32(l0)))
				*(*int64)(unsafe.Add(a, uint32(b))) = ai
				g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				if d == 0 {
				} else {
					base.MemoryCopy(m, g+f, l1, d)
				}
				V = *(*int64)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(l0))) = V
				e = c + base.I64_extend_i32_u(d)
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
				h = *(*int32)(unsafe.Add(a, uint32(b)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
				k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				W = e & 63
				F = base.I32_wrap_i64(W)
				if W == 0 {
					G = 64
				} else {
					G = F
				}
				if e != 0 {
					l = G
				} else {
					l = F
				}
				if l == 0 {
				} else {
					H = 0
					Fn8190(m, k, h, H, H, e-base.I64_extend_i32_u(l)+64, g)
					a = m.M
				}
				I = l1 + d
				n = l2 - d
				X = base.I64_extend_i32_u(n)
				Y = X & 63
				if Y == 0 {
					J = 64
				} else {
					J = base.I32_wrap_i64(Y)
				}
				K = n - J
				L = K & -64
				N = n - L
				O = int32(uint32(K) >> 6)
				if O == 0 {
				} else {
					o = I
					q = e + 64
					Z = base.I64_extend_i32_u(O)
					for {
						P = 0
						Fn8190(m, k, h, P, P, q, o)
						a = m.M
						aa = Z + -1
						if aa != 0 {
							o = o + 64
							q = q + 64
							Z = aa
							continue
						}
						break
						break
					}
				}
				if N == 0 {
				} else {
					base.MemoryCopy(m, g, I+L, N)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
				*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_wrap_i64(V)
				r = e + X
			} else {
				S = i & 63
				if S == 0 {
					w = 64
				} else {
					w = base.I32_wrap_i64(S)
				}
				x = l2 - w
				y = x & -64
				z = l2 - y
				A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				ae = *(*int32)(unsafe.Add(a, uint32(l0)))
				D = int32(uint32(x) >> 6)
				if D == 0 {
				} else {
					j = l1
					p = c + 64
					T = base.I64_extend_i32_u(D)
					for {
						E = 0
						Fn8190(m, C, B, E, E, p, j)
						a = m.M
						U = T + -1
						if U != 0 {
							j = j + 64
							p = p + 64
							T = U
							continue
						}
						break
						break
					}
				}
				if z == 0 {
				} else {
					base.MemoryCopy(m, A, l1+y, z)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
				*(*int32)(unsafe.Add(a, uint32(l0))) = ae
				r = c + i
			}
		} else {
			ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
			ag = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
			v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, v+f, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
			ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
			ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0))) = ah
			r = c + i
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
		Q = 0
	}
	m.G0 = b + 32
	return Q
}
func Fn8489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, f, k, u, G, H, I, v, w, i, J, K, x, L, N int32
	var y, l, z, O, P, Q, A, o, B, C, R, e, D, g, d, p int32
	var j, E, S, n, T, U, h, q, F, b, c, r int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	s = l2 - l1
	if s&1 == 0 {
		f = l2
		goto i
	}
	t = s & -2
	if t == 0 {
		goto j
	}
	f = l1 + t
i:
	k = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch u + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		b = l1
		c = k
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto k
	default:
	}
	if u == 0 {
		goto l
	}
d:
	e = l1 + 2
b:
	D = f - e
	if 2 <= D {
		goto m
	}
	b = e
	c = 6
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	r = c
f:
	return r
e:
	if 4 <= f-l1 {
		goto n
	}
	return -2
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+H+72))))
	switch I {
	case 0, 1, 8:
		b = l1
		c = k
		goto a
	default:
		goto d
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto e
	case 9:
		goto r
	case 10:
		goto s
	}
j:
	return -1
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(G) <= 253 {
		goto d
	}
	b = l1
	c = k
	goto a
q:
	if 3 <= f-l1 {
		goto t
	}
	return -2
p:
	if 2 <= f-l1 {
		goto u
	}
	return -2
s:
	b = l1 + 2
	c = 7
	goto a
r:
	y = 2
	l = l1 + y
	if y <= f-l {
		goto v
	}
	return -1
o:
	v = -1
	w = 2
	i = l1 + w
	if f-i < w {
		r = v
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if J != 0 {
		e = i
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K != 93 {
		e = i
		goto b
	}
	x = l1 + 4
	if f-x < 2 {
		r = v
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if L != 0 {
		e = i
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if N != 62 {
		e = i
		goto b
	}
	b = l1 + 6
	c = 40
	goto a
v:
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if z != 0 {
		goto w
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O+72))))
	B = P
x:
	if B == 10 {
		goto y
	}
	C = l
z:
	b = C
	c = 7
	goto a
w:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	switch z + 40 {
	case 0, 1, 2, 3:
		A = 7
		goto A
	case 4, 5, 6, 7:
		goto B
	default:
	case 39:
		goto C
	}
D:
	A = 29
A:
	o = A
g:
	B = o
	goto x
C:
	if uint32(Q) <= 4294967293 {
		goto D
	}
	o = 0
	goto g
B:
	o = 8
	goto g
y:
	C = l1 + 4
	goto z
u:
	e = l1 + 2
	goto b
t:
	e = l1 + 3
	goto b
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if R&252 != 220 {
		b = l1
		c = k
		goto a
	}
	e = l1 + 4
	goto b
m:
	g = 6
	d = e
	p = D
E:
	j = 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch E + -216 {
	case 0, 1, 2, 3:
		goto h
	case 4, 5, 6, 7:
		b = d
		c = g
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		h = j
		goto c
	case 39:
		goto F
	default:
	}
	if E != 0 {
		h = j
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+S))))
	if 10 < uint32(n) {
		h = j
		goto c
	}
	if n == 6 {
		goto G
	}
	if n == 7 {
		goto h
	}
	if int32(1)<<(uint(n)%32)&1811 == 0 {
		h = j
		goto c
	}
	b = d
	c = g
	goto a
H:
	b = q
	c = g
	goto a
c:
	q = d + h
	F = f - q
	if 1 < F {
		d = q
		p = F
		goto E
	}
	goto H
h:
	if uint32(p) < 4 {
		b = d
		c = g
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if U&252 != 220 {
		b = d
		c = g
		goto a
	}
	h = 4
	goto c
G:
	if p == 2 {
		b = d
		c = g
		goto a
	}
	h = 3
	goto c
F:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(T) <= 253 {
		h = j
		goto c
	}
	b = d
	c = g
	goto a
}
func Fn8517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, f, k, u, G, H, I, v, w, i, J, K, x, L, N int32
	var y, n, z, O, P, Q, A, o, B, C, R, e, D, g, d, p int32
	var j, E, S, l, T, U, h, q, F, b, c, r int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	s = l2 - l1
	if s&1 == 0 {
		f = l2
		goto i
	}
	t = s & -2
	if t == 0 {
		goto j
	}
	f = l1 + t
i:
	k = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch u + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		b = l1
		c = k
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto k
	default:
	}
	if u == 0 {
		goto l
	}
d:
	e = l1 + 2
b:
	D = f - e
	if 2 <= D {
		goto m
	}
	b = e
	c = 6
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	r = c
f:
	return r
e:
	if 4 <= f-l1 {
		goto n
	}
	return -2
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+H+72))))
	switch I {
	case 0, 1, 8:
		b = l1
		c = k
		goto a
	default:
		goto d
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto e
	case 9:
		goto r
	case 10:
		goto s
	}
j:
	return -1
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32(G) <= 253 {
		goto d
	}
	b = l1
	c = k
	goto a
q:
	if 3 <= f-l1 {
		goto t
	}
	return -2
p:
	if 2 <= f-l1 {
		goto u
	}
	return -2
s:
	b = l1 + 2
	c = 7
	goto a
r:
	y = 2
	n = l1 + y
	if y <= f-n {
		goto v
	}
	return -1
o:
	v = -1
	w = 2
	i = l1 + w
	if f-i < w {
		r = v
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J != 0 {
		e = i
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if K != 93 {
		e = i
		goto b
	}
	x = l1 + 4
	if f-x < 2 {
		r = v
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if L != 0 {
		e = i
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if N != 62 {
		e = i
		goto b
	}
	b = l1 + 6
	c = 40
	goto a
v:
	z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if z != 0 {
		goto w
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O+72))))
	B = P
x:
	if B == 10 {
		goto y
	}
	C = n
z:
	b = C
	c = 7
	goto a
w:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	switch z + 40 {
	case 0, 1, 2, 3:
		A = 7
		goto A
	case 4, 5, 6, 7:
		goto B
	default:
	case 39:
		goto C
	}
D:
	A = 29
A:
	o = A
g:
	B = o
	goto x
C:
	if uint32(Q) <= 4294967293 {
		goto D
	}
	o = 0
	goto g
B:
	o = 8
	goto g
y:
	C = l1 + 4
	goto z
u:
	e = l1 + 2
	goto b
t:
	e = l1 + 3
	goto b
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if R&252 != 220 {
		b = l1
		c = k
		goto a
	}
	e = l1 + 4
	goto b
m:
	g = 6
	d = e
	p = D
E:
	j = 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch E + -216 {
	case 0, 1, 2, 3:
		goto h
	case 4, 5, 6, 7:
		b = d
		c = g
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		h = j
		goto c
	case 39:
		goto F
	default:
	}
	if E != 0 {
		h = j
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+S))))
	if 10 < uint32(l) {
		h = j
		goto c
	}
	if l == 6 {
		goto G
	}
	if l == 7 {
		goto h
	}
	if int32(1)<<(uint(l)%32)&1811 == 0 {
		h = j
		goto c
	}
	b = d
	c = g
	goto a
H:
	b = q
	c = g
	goto a
c:
	q = d + h
	F = f - q
	if 1 < F {
		d = q
		p = F
		goto E
	}
	goto H
h:
	if uint32(p) < 4 {
		b = d
		c = g
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if U&252 != 220 {
		b = d
		c = g
		goto a
	}
	h = 4
	goto c
G:
	if p == 2 {
		b = d
		c = g
		goto a
	}
	h = 3
	goto c
F:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if uint32(T) <= 253 {
		h = j
		goto c
	}
	b = d
	c = g
	goto a
}
func Fn8744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, E, i, e, F, o, p, ap, aq, G, f, H, I, J, ar int32
	var K, L, N, O, P, x, Q, as, R, at, d, S, T, l, q, au int32
	var av, y, r, z, g, s, A, h, aw, ax, U, ay, V, B, az, aA int32
	var t, aB, aC, W, u, aD, aE, aF, aG, j, X, Y, aH, aI, aJ, aK int32
	var Z, aL, aa, c, aM, k, v, ab, ac, ad, C, ae, af, D, ag, w int32
	var aN, aO, ah, ai, aj, ak, al, aP, n, am, an int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	ao = m.G0
	b = ao - 96
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if -1 < e {
		goto m
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
b:
	if d == 0 {
		goto n
	}
	if e == 0 {
		r = i
		goto o
	}
	S = e << 2
	T = 0
	l = T
	q = T
p:
	if S == l {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(au+l))) = av
	y = l + 4
	if S != y {
		l = y
		q = q + 1
		goto p
	}
	r = i + y
o:
	z = i + e<<2
	if r == z {
		goto c
	}
	g = b + 56
	s = r
	A = i + e<<2 - r + -4
r:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if h == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+84)))
	if ax&33554432 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
s:
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	V = d + 8
	B = *(*int32)(unsafe.Add(a, uint32(V)))
	if ay <= B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = B + 1
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(az+B<<2))) = h
	t = 0
e:
	if -1 < t {
		goto f
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	W = aC + 88
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aB
	if u == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aE = *(*int32)(unsafe.Add(a, _consts[129]))
	if aE == 2 {
		goto v
	}
	aF = 0
	aG = m.G0
	j = aG - 16
	m.G0 = j
	X = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aF
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 95
	aH = *(*int32)(unsafe.Add(a, _consts[129]))
	if aH != 2 {
		goto w
	}
	Fn4273(m, Y)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = X
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aJ == aI {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = j + 16
v:
	aK = *(*int32)(unsafe.Add(a, _consts[132]))
	if aD == aK {
		goto x
	}
	Z = 0
	aL = m.G0
	aa = 48
	c = aL - aa
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Z)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aM)
	Fn11411(m, c+36, c+47)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = aT
	m.G0 = c + aa
	aU = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
f:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	C = s + 4
	if t < 0 {
		goto y
	}
	if C != z {
		s = C
		A = A + -4
		goto r
	}
c:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if E == an {
		goto i
	}
z:
	Fn12726(m, i)
	a = m.M
i:
	m.G0 = b + 96
	return
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	F = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if p == F {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134]))) = aq + -1
	Fn2197(m, p)
	a = m.M
	f = p
B:
	if e != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
D:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	x = f + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	Q = f + -4
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | as&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	R = L + 3824
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	d = f
	goto b
j:
	d = K
	goto b
A:
	G = Fn4220(m, 20187664)
	a = m.M
	if G == 0 {
		K = F
		goto j
	}
	f = G
	goto B
C:
	H = Fn2363(m, e, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = H
	if H != 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	ar = Fn4137(m)
	a = m.M
	K = ar
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if e == q {
		goto c
	}
	ak = 8
	al = 12
	aP = m.G0
	n = aP - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + al
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + ak
	am = 20102848
	Fn9160(m, 0, n+ak, am, n+al, am, 19759108, 205, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if z == C {
		goto E
	}
	D = s + 4
	ag = int32(uint32(A) >> 2)
F:
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[130]))
	if aN < aO {
		goto G
	}
	Fn8601(m, w)
	a = m.M
a:
	aj = ag + -1
	if aj != 0 {
		D = D + 4
		ag = aj
		goto F
	}
E:
	if E != 0 {
		goto z
	}
	goto i
d:
	Fn4147(m, 16960581, 569)
	a = m.M
	t = -1
	goto e
t:
	aA = Fn1566(m, d, h)
	a = m.M
	t = aA
	goto e
u:
	k = b + 16
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11406(m, j+4)
	a = m.M
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ab)
	goto f
G:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto a
	}
	Fn2144(m, w)
	a = m.M
	goto a
}
func Fn8758(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, aA, b, F, aB, T, l, aC, o, U, aD, V, aE, W, X, aF int32
	var Y, w, aG, aH, aI, x, G, aJ, aK, aL, Z, n, aa, aM, p, ab int32
	var aN, ac, aO, ad, ae, aP, af, y, aQ, aR, aS, z, H, aT, aU, A int32
	var q, ag, aV, aW, ah, ai, aX, I, aY, aZ, J, K, a0, a1, aj, a2 int32
	var a3, a4, r, L, s, a5, a6, ak, c, g, a7, d, al, a8, a9, ba int32
	var B, N, bb, bc, C, bd, am, t, O, P, u, be, bf, an, e, h int32
	var bg, f, ao, bh, bi, bj, D, Q, bk, bl, E, bm, ap, v, R, aq int32
	var bn, i, bo, j, bp, k int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ar, as, at, au int64
	var av, aw, bC, bD, bE, bF, ax, bG, bH, bI, bJ, ay, az int64
	_, _ = aE, aO
	S = 0
	aA = m.G0
	b = aA - 128
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	T = 48
	l = b + T
	aC = m.G0
	o = aC - T
	m.G0 = o
	U = *(*int32)(unsafe.Add(a, _consts[135]))
	if U == S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	G = S
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	m.G0 = o + 48
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aJ == 1 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aB == aL {
		goto o
	}
	Z = 48
	n = b + Z
	aa = 0
	aM = m.G0
	p = aM - Z
	m.G0 = p
	ab = *(*int32)(unsafe.Add(a, _consts[135]))
	if ab == aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ab
	H = aa
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	m.G0 = p + 48
	aT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aT == 1 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = q + 1
	if q == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, A)
	a = m.M
c:
	Fn8852(m, b+8, l2)
	a = m.M
	ag = 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aV != ag {
		goto g
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	aq = ag
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 128
	return
m:
	aD = *(*int32)(unsafe.Add(a, _consts[135]))
	if aD != 0 {
		goto h
	}
	V = Fn882(m, 16987679, 1)
	a = m.M
	if V == 0 {
		goto h
	}
	aE = 0
	W = *(*int32)(unsafe.Add(a, _consts[135]))
	if W != 0 {
		goto s
	}
	X = V
t:
	*(*int32)(unsafe.Add(a, _consts[135])) = X
h:
	aF = 0
	Y = *(*int32)(unsafe.Add(a, _consts[135]))
	if Y == aF {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y
	G = 0
	goto e
s:
	X = W
	goto t
u:
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aH = *(*int32)(unsafe.Add(a, _consts[129]))
	if aH == 2 {
		goto w
	}
	Fn8564(m, o+47)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, _consts[132]))
	if aG == aI {
		goto x
	}
	Fn8565(m, o+8, w)
	a = m.M
y:
	x = o + 8
	bq = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bt
	G = 1
	goto e
x:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8566(m, o+8)
	a = m.M
	goto y
z:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G0
	k = bp - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 127
	az = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(az)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(az)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bo = m.G0
	j = bo - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 88
	ay = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ay)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ay)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bn = m.G0
	i = bn - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 88
	ax = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ax)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ax)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+10))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	switch l1 & 255 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	aY = Fn8849(m, b+4, b+48)
	a = m.M
	if aY != 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if -1 < K {
		goto F
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, a1, 16907809)
	a = m.M
	r = a0
d:
	if r == 0 {
		goto B
	}
	if aZ != 0 {
		Fn12726(m, J)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
i:
	aq = 0
	goto r
o:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(F)+15)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aW)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(F)+13)))
	ai = 8
	aX = ah<<(uint(ai)%32) | int32(uint32(ah)>>(uint(ai)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aX)
	goto g
p:
	aN = *(*int32)(unsafe.Add(a, _consts[135]))
	if aN != 0 {
		goto j
	}
	ac = Fn882(m, 16987679, 1)
	a = m.M
	if ac == 0 {
		goto j
	}
	aO = 0
	ad = *(*int32)(unsafe.Add(a, _consts[135]))
	if ad != 0 {
		goto G
	}
	ae = ac
H:
	*(*int32)(unsafe.Add(a, _consts[135])) = ae
j:
	aP = 0
	af = *(*int32)(unsafe.Add(a, _consts[135]))
	if af == aP {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af
	H = 0
	goto f
G:
	ae = ad
	goto H
I:
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[129]))
	if aR == 2 {
		goto K
	}
	Fn8564(m, p+47)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, _consts[132]))
	if aQ == aS {
		goto L
	}
	Fn8565(m, p+8, y)
	a = m.M
M:
	z = p + 8
	bu = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bx
	H = 1
	goto f
L:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8566(m, p+8)
	a = m.M
	goto M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	P = b + 48
	u = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	be = base.I32_rem_u_s(u, int32(100))
	if be == 0 {
		goto N
	}
	an = u & 3
O:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	h = base.B2i32(an == 0)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	switch bg + -1 {
	case 0:
		f = e
		goto a
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	case 7:
		goto V
	case 8:
		goto W
	case 9:
		goto X
	case 10:
		goto Y
	default:
	}
	f = h + e + 334
a:
	au = base.I64_extend_i32_u(u)
	if u != 0 {
		goto Z
	}
	aw = 0
aa:
	bj = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	if Q == bj {
		goto ab
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89]))) = bl + -1
	v = Q
k:
	Fn2197(m, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v+8))) = base.F64_convert_i64_s(((au*365+base.I64_extend_i32_u(f+-1)&65535+aw)*86400 + -62167219200) * 1000)
	R = v
ac:
	if R == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	L = b + 48
	s = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	a5 = base.I32_rem_u_s(s, int32(100))
	if a5 == 0 {
		goto ad
	}
	ak = s & 3
ae:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	g = base.B2i32(ak == 0)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	switch a7 + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	case 7:
		goto al
	case 8:
		goto am
	case 9:
		goto an
	case 10:
		goto ao
	default:
	}
	d = g + c + 334
b:
	ar = base.I64_extend_i32_u(s)
	if s != 0 {
		goto ap
	}
	at = 0
aq:
	ba = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	if N == ba {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89]))) = bc + -1
	t = N
l:
	Fn2197(m, t)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t+8))) = base.F64_convert_i64_s((ar*365+base.I64_extend_i32_u(d+-1)&65535+at)*86400 + -62167219200)
	O = t
as:
	if O == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	goto i
F:
	if J != 0 {
		aj = 0
		a2 = Fn3050(m, J, K, 1, aj, aj)
		a = m.M
		r = a2
		goto d
	}
	if K == 0 {
		r = 20275416
		goto d
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, a4, 16907861)
	a = m.M
	r = a3
	goto d
ad:
	a6 = base.I32_rem_u_s(s, int32(400))
	ak = a6
	goto ae
ao:
	d = g + c + 304
	goto b
an:
	d = g + c + 273
	goto b
am:
	d = g + c + 243
	goto b
al:
	d = g + c + 212
	goto b
ak:
	d = g + c + 181
	goto b
aj:
	d = g + c + 151
	goto b
ai:
	d = g + c + 120
	goto b
ah:
	d = g + c + 90
	goto b
ag:
	d = g + c + 59
	goto b
af:
	d = c + 31
	goto b
ap:
	as = ar + -1
	al = base.I32_wrap_i64(as) & 65535
	a8 = base.I32_div_u_s(al, int32(100))
	a9 = base.I32_div_u_s(al, int32(400))
	at = int64(uint64(as)>>2) - base.I64_extend_i32_u(a8) + base.I64_extend_i32_u(a9) + 1
	goto aq
ar:
	C = Fn2372(m, 16)
	a = m.M
	if C == 0 {
		bd = Fn4137(m)
		a = m.M
		O = bd
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20182860
	am = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < am {
		t = C
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = am + 1
	t = C
	goto l
N:
	bf = base.I32_rem_u_s(u, int32(400))
	an = bf
	goto O
Y:
	f = h + e + 304
	goto a
X:
	f = h + e + 273
	goto a
W:
	f = h + e + 243
	goto a
V:
	f = h + e + 212
	goto a
U:
	f = h + e + 181
	goto a
T:
	f = h + e + 151
	goto a
S:
	f = h + e + 120
	goto a
R:
	f = h + e + 90
	goto a
Q:
	f = h + e + 59
	goto a
P:
	f = e + 31
	goto a
Z:
	av = au + -1
	ao = base.I32_wrap_i64(av) & 65535
	bh = base.I32_div_u_s(ao, int32(100))
	bi = base.I32_div_u_s(ao, int32(400))
	aw = int64(uint64(av)>>2) - base.I64_extend_i32_u(bh) + base.I64_extend_i32_u(bi) + 1
	goto aa
ab:
	E = Fn2372(m, 16)
	a = m.M
	if E == 0 {
		bm = Fn4137(m)
		a = m.M
		R = bm
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20182860
	ap = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < ap {
		v = E
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = ap + 1
	v = E
	goto k
}
func Fn8853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, V, b, e, W, g, X, i, y, Y, z, Z, A, B, aa, C int32
	var n, ab, ac, ad, o, t, ae, af, ag, h, D, ah, j, E, ai, F int32
	var aj, G, H, ak, I, p, al, am, an, q, u, ao, ap, r, k, J int32
	var aq, f, s, K, ar, as, at, au, av, L, N, v, O, P, Q, R int32
	var aw, ax, c, ay, d, w, x, az, aA, aB, aC, aD, S int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, T, aW, aX, aY, aZ, U int64
	_, _ = Z, aj
	l = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = b + 8
	X = m.G0
	i = X - 48
	m.G0 = i
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	if y == l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	t = l
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	m.G0 = i + 48
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == 1 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if W == ag {
		goto l
	}
	h = b + 8
	D = 0
	ah = m.G0
	j = ah - 48
	m.G0 = j
	E = *(*int32)(unsafe.Add(a, _consts[135]))
	if E == D {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	u = D
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	m.G0 = j + 48
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == 1 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = k + 1
	if k == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	if k != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
a:
	Fn9189(m, l0, l1, 0)
	a = m.M
o:
	m.G0 = b + 80
	return
j:
	Y = *(*int32)(unsafe.Add(a, _consts[135]))
	if Y != 0 {
		goto e
	}
	z = Fn882(m, 16987679, 1)
	a = m.M
	if z == 0 {
		goto e
	}
	Z = 0
	A = *(*int32)(unsafe.Add(a, _consts[135]))
	if A != 0 {
		goto p
	}
	B = z
q:
	*(*int32)(unsafe.Add(a, _consts[135])) = B
e:
	aa = 0
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	if C == aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	t = 0
	goto c
p:
	B = A
	goto q
r:
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[129]))
	if ac == 2 {
		goto t
	}
	Fn8564(m, i+47)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, _consts[132]))
	if ab == ad {
		goto u
	}
	Fn8565(m, i+8, n)
	a = m.M
v:
	o = i + 8
	aE = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aH
	t = 1
	goto c
u:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8566(m, i+8)
	a = m.M
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB<<8 | aC<<16 | aD
	S = J
	goto f
g:
	w = 0
	x = l
	goto b
w:
	Fn8544(m, 19764928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	ay = m.G0
	d = ay - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	U = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(U)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(U)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	ax = m.G0
	c = ax - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	T = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(T)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(T)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aq == J {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f == 20198636 {
		goto g
	}
	if f == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn9190(m, b+8, b+4, 0)
	a = m.M
	K = 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar != K {
		goto y
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = s
	O = K
	P = at
z:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	switch O {
	case 0:
		goto A
	default:
	case 2:
		w = 0
		x = v
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw
	aP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	S = 1
	goto f
m:
	ai = *(*int32)(unsafe.Add(a, _consts[135]))
	if ai != 0 {
		goto i
	}
	F = Fn882(m, 16987679, 1)
	a = m.M
	if F == 0 {
		goto i
	}
	aj = 0
	G = *(*int32)(unsafe.Add(a, _consts[135]))
	if G != 0 {
		goto B
	}
	H = F
C:
	*(*int32)(unsafe.Add(a, _consts[135])) = H
i:
	ak = 0
	I = *(*int32)(unsafe.Add(a, _consts[135]))
	if I == ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	u = 0
	goto d
B:
	H = G
	goto C
D:
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, _consts[129]))
	if am == 2 {
		goto F
	}
	Fn8564(m, j+47)
	a = m.M
F:
	an = *(*int32)(unsafe.Add(a, _consts[132]))
	if al == an {
		goto G
	}
	Fn8565(m, j+8, p)
	a = m.M
H:
	q = j + 8
	aI = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aL
	u = 1
	goto d
G:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8566(m, j+8)
	a = m.M
	goto H
y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au == 1 {
		goto I
	}
	L = s
	N = 2
J:
	v = L
	O = N
	P = l
	goto z
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = av
	N = 0
	goto J
A:
	w = 1
	x = v
	goto b
}
func Fn8931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, B, x, af, ag, C, l, ah, ai, aj, ak, e, D, E, al int32
	var am, an, ao, n, F, ap, G, c, aq, f, o, H, y, p, q, I int32
	var J, ar, k, as, at, K, r, au, av, aw, ax, g, L, N, ay, az int32
	var aA, aB, s, O, aC, P, d, aD, h, t, Q, i, aE, j, R, u int32
	var aF, aG, aH, v, S, T, U, V, aI, aJ, W, X, Y, z int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, A, Z, aa, w, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, ab, ac, ad, a4, a5 int64
	ae = m.G0
	b = ae - 144
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = Fn2165(m, B)
	a = m.M
	if x != -1 {
		goto h
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	C = ag + 88
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	if l == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, _consts[129]))
	if ai == 2 {
		goto j
	}
	aj = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aj
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 143
	al = *(*int32)(unsafe.Add(a, _consts[129]))
	if al != 2 {
		goto k
	}
	Fn4273(m, E)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = D
	an = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if an == am {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = e + 16
j:
	ao = *(*int32)(unsafe.Add(a, _consts[132]))
	if ah == ao {
		goto l
	}
	n = b + 24
	F = 0
	ap = m.G0
	G = 48
	c = ap - G
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aq)
	Fn11411(m, c+36, c+47)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aN
	m.G0 = c + G
m:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	y = b + 32
	aP = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aR
	z = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 144
	return
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a4
	z = 1
	goto b
n:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p = b + 104
	q = l2 & x
	I = 0
o:
	A = *(*int64)(unsafe.Add(a, uint32(l1+q)))
	Z = A ^ base.I64_extend_i32_u(int32(uint32(x)>>25))*72340172838076673
	aa = (Z ^ -1) & (Z + -72340172838076673) & -9187201950435737472
	if aa == 0 {
		goto d
	}
	w = aa
p:
	J = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(w)))>>3) + q) & l2
	ar = *(*int32)(unsafe.Add(a, uint32(l1-J<<4+-4)))
	k = Fn2159(m, B, ar, 2)
	a = m.M
	if k != 0 {
		goto q
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	K = at + 88
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = as
	if r == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	av = *(*int32)(unsafe.Add(a, _consts[129]))
	if av == 2 {
		goto s
	}
	aw = 0
	ax = m.G0
	g = ax - 16
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aw
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 143
	ay = *(*int32)(unsafe.Add(a, _consts[129]))
	if ay != 2 {
		goto t
	}
	Fn4273(m, N)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = L
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aA == az {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = g + 16
s:
	aB = *(*int32)(unsafe.Add(a, _consts[132]))
	if au == aB {
		goto n
	}
	s = b + 104
	O = 0
	aC = m.G0
	P = 48
	d = aC - P
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(O)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aD)
	Fn11411(m, d+36, d+47)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aV
	m.G0 = d + P
u:
	aW = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	goto c
i:
	f = b + 24
	o = Fn12722(m, 8)
	a = m.M
	if o != 0 {
		goto v
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11406(m, e+4)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765396
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(H)
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	z = 0
	goto b
w:
	Y = l1 - J<<4 + -8
	goto f
d:
	W = 0
	if base.B2i32(A&(A<<1)&-9187201950435737472 == 0) == W {
		Y = W
		goto f
	}
	X = I + 8
	q = (q + X) & l2
	I = X
	goto o
q:
	i = b + 56
	aE = m.G0
	j = aE - 48
	m.G0 = j
	R = Fn2163(m, k)
	a = m.M
	if -1 < R {
		goto x
	}
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aG = *(*int32)(unsafe.Add(a, _consts[129]))
	if aG == 2 {
		goto z
	}
	Fn8564(m, j+47)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, _consts[132]))
	if aF == aH {
		goto A
	}
	Fn8565(m, j+8, u)
	a = m.M
B:
	v = j + 8
	a0 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a3
	T = 1
C:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	m.G0 = j + 48
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aI != 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if aJ != 0 {
		goto w
	}
	ab = (w + -1) & w
	if base.B2i32(ab == 0) == 0 {
		w = ab
		goto p
	}
	goto d
r:
	h = b + 104
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto D
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11406(m, g+4)
	a = m.M
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	goto u
A:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(base.B2i32(R != S))
	T = S
	goto C
y:
	Fn8566(m, j+8)
	a = m.M
	goto B
}
func Fn9153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, C, y, D, f, ag, ah, E, ai, aj, F, n, ak, al int32
	var am, an, g, G, H, ao, ap, aq, ar, o, I, as, J, c, at, K int32
	var h, p, L, N, au, O, av, aw, P, q, ax, ay, az, aA, i, Q int32
	var R, aB, aC, aD, aE, z, r, S, aF, d, aG, T, j, s, U, V int32
	var A, aH, aI, W, t, aJ, aK, aL, aM, k, X, Y, aN, aO, aP, aQ int32
	var u, Z, aR, aa, e, aS, l, v, ab, ac, ad, w, B, x int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg int64
	ae = m.G0
	b = ae - 128
	m.G0 = b
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch af {
	default:
	case 1:
		goto i
	case 2:
		goto j
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	x = C
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 128
	return
j:
	f = b + 8
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ag != 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = Fn849(m, ah)
	a = m.M
	if E != 0 {
		B = E
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	F = aj + 88
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	if n == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	al = *(*int32)(unsafe.Add(a, _consts[129]))
	if al == 2 {
		goto m
	}
	am = 0
	an = m.G0
	g = an - 16
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = am
	H = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 127
	ao = *(*int32)(unsafe.Add(a, _consts[129]))
	if ao != 2 {
		goto n
	}
	Fn4273(m, H)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = G
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aq == ap {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = g + 16
m:
	ar = *(*int32)(unsafe.Add(a, _consts[132]))
	if ak == ar {
		goto o
	}
	o = b + 8
	I = 0
	as = m.G0
	J = 48
	c = as - J
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(I)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(at)
	Fn11411(m, c+36, c+47)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aW
	m.G0 = c + J
a:
	bd = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	x = 1
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	x = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	x = 0
	goto b
d:
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = ad
	if ad != 0 {
		goto f
	}
	Fn2144(m, V)
	a = m.M
f:
	if A != 0 {
		B = A
		goto c
	}
	w = b + 88
	a9 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bc
	goto a
q:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = b + 88
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto s
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = Fn862(m, N, au)
	a = m.M
	if O != 0 {
		B = O
		goto c
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	P = aw + 88
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = av
	if q == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ay = *(*int32)(unsafe.Add(a, _consts[129]))
	if ay == 2 {
		goto w
	}
	az = 0
	aA = m.G0
	i = aA - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = az
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 127
	aB = *(*int32)(unsafe.Add(a, _consts[129]))
	if aB != 2 {
		goto x
	}
	Fn4273(m, R)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = Q
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aD == aC {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = i + 16
w:
	aE = *(*int32)(unsafe.Add(a, _consts[132]))
	if ax == aE {
		goto t
	}
	z = 48
	r = b + z
	S = 0
	aF = m.G0
	d = aF - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(S)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aG)
	Fn11411(m, d+36, d+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = a0
	m.G0 = d + z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f))) = a4
	goto a
l:
	K = 8
	h = b + K
	p = Fn12722(m, K)
	a = m.M
	if p != 0 {
		goto y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11406(m, g+4)
	a = m.M
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(L)
	goto a
u:
	V = 20309452
	A = Fn862(m, N, V)
	a = m.M
	if A != 0 {
		goto d
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	W = aI + 88
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aH
	if t == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[129]))
	if aK == 2 {
		goto z
	}
	aL = 0
	aM = m.G0
	k = aM - 16
	m.G0 = k
	X = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aL
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 127
	aN = *(*int32)(unsafe.Add(a, _consts[129]))
	if aN != 2 {
		goto A
	}
	Fn4273(m, Y)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = X
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aP == aO {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = k + 16
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[132]))
	if aJ == aQ {
		goto q
	}
	u = b + 88
	Z = 0
	aR = m.G0
	aa = 48
	e = aR - aa
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(Z)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aS)
	Fn11411(m, e+36, e+47)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = a8
	m.G0 = e + aa
	goto d
v:
	T = 8
	j = b + T
	s = Fn12722(m, T)
	a = m.M
	if s != 0 {
		goto B
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11406(m, i+4)
	a = m.M
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(U)
	goto a
A:
	Fn11406(m, k+4)
	a = m.M
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ab)
	goto d
}
func Fn9409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, aG, c, u, v, aH, aI, G, h, H, I, J, K, L, C, N int32
	var aJ, O, aK, b, aL, P, aM, Q, f, aN, s, aO, R, S, i, aP int32
	var T, U, aQ, V, aR, W, X, aS, Y, D, Z, aa, aT, j, aU, aV int32
	var ab, w, aW, aX, aY, aZ, k, ac, ad, a0, a1, a2, a3, E, x, ae int32
	var a4, d, a5, l, y, af, ag, ah, ai, g, a6, t, a7, aj, ak, n int32
	var a8, al, am, a9, an, ba, ao, ap, bb, aq, F, ar, as, bc, o, bd int32
	var be, at, z, bf, bg, bh, bi, p, au, av, bj, bk, bl, bm, A, aw int32
	var bn, ax, e, bo, q, B, ay, az, aA, r, aB, aC, bp, aD, aE int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	_, _ = aS, bb
	aF = 0
	aG = m.G0
	c = aG - 128
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	if v == aF {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27]))) = aI + -1
	Fn2197(m, v)
	a = m.M
	h = v
p:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	C = h + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = C
	N = h + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | aJ&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = H
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = H
	O = I + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = C
	b = h
q:
	if b == 0 {
		goto r
	}
	Fn9411(m, c, l1, b)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL != 1 {
		goto s
	}
	r = c + 8
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	by = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	m.G0 = c + 128
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
u:
	Fn8570(m, z)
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
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8544(m, 19763332)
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
o:
	G = Fn4220(m, 20190240)
	a = m.M
	if G != 0 {
		h = G
		goto p
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto q
y:
	if P&1 != 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp == 0 {
		goto e
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aM != -2147483588 {
		goto y
	}
	if P&1 == 0 {
		goto e
	}
	Q = 0
	f = Fn3050(m, 19589395, 10, 1, Q, Q)
	a = m.M
	if f == 0 {
		goto x
	}
	aN = m.G0
	s = aN - 16
	m.G0 = s
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 20225472 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if R != -1 {
		aa = R
		goto g
	}
A:
	S = Fn2165(m, f)
	a = m.M
	if S != -1 {
		aa = S
		goto g
	}
	i = Fn4125(m)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if aP == T {
		goto B
	}
	Fn4105(m, i)
	a = m.M
	j = -1
b:
	m.G0 = s + 16
	if -1 < j {
		goto h
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = aV + 88
	w = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU
	if w == 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aX = *(*int32)(unsafe.Add(a, _consts[129]))
	if aX == 2 {
		goto D
	}
	aY = 0
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	ac = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aY
	ad = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c + 127
	a0 = *(*int32)(unsafe.Add(a, _consts[129]))
	if a0 != 2 {
		goto E
	}
	Fn4273(m, ad)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = ac
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if a2 == a1 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = k + 16
D:
	a3 = *(*int32)(unsafe.Add(a, _consts[132]))
	if aW == a3 {
		goto w
	}
	E = 48
	x = c + E
	ae = 0
	a4 = m.G0
	d = a4 - E
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ae)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a5)
	Fn11411(m, d+36, d+47)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bt
	m.G0 = d + E
h:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	if 0 <= j {
		goto F
	}
	r = c + 48
	goto d
g:
	aT = Fn1813(m, b, f, aa)
	a = m.M
	j = aT
	goto b
B:
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if U != 20193232 {
		goto G
	}
	W = 17036955
	X = T
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	aS = Fn4103(m, X, W, s)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		j = -1
		goto b
	}
	D = -1
	Z = Y + D
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		j = D
		goto b
	}
	Fn2144(m, i)
	a = m.M
	j = D
	goto b
G:
	aQ = Fn2627(m, U, 20193232)
	a = m.M
	if aQ != 0 {
		goto I
	}
	V = 17036996
J:
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	W = V
	X = aR
	goto H
I:
	V = 17036955
	goto J
C:
	l = c + 48
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11406(m, k+4)
	a = m.M
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(y))) = 19765396
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(af)
	goto h
F:
	ai = 0
	g = Fn3050(m, 19589405, 16, 1, ai, ai)
	a = m.M
	if g == 0 {
		goto v
	}
	a6 = m.G0
	t = a6 - 16
	m.G0 = t
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a7 != 20225472 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aj != -1 {
		as = aj
		goto k
	}
L:
	ak = Fn2165(m, g)
	a = m.M
	if ak != -1 {
		as = ak
		goto k
	}
	n = Fn4125(m)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if a8 == al {
		goto M
	}
	Fn4105(m, n)
	a = m.M
	o = -1
c:
	m.G0 = t + 16
	if -1 < o {
		goto l
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	at = be + 88
	z = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bd
	if z == 0 {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bg = *(*int32)(unsafe.Add(a, _consts[129]))
	if bg == 2 {
		goto O
	}
	bh = 0
	bi = m.G0
	p = bi - 16
	m.G0 = p
	au = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = bh
	av = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c + 127
	bj = *(*int32)(unsafe.Add(a, _consts[129]))
	if bj != 2 {
		goto P
	}
	Fn4273(m, av)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = au
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if bl == bk {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = p + 16
O:
	bm = *(*int32)(unsafe.Add(a, _consts[132]))
	if bf == bm {
		goto u
	}
	A = c + 88
	aw = 0
	bn = m.G0
	ax = 48
	e = bn - ax
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aw)
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bo)
	Fn11411(m, e+36, e+47)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = bx
	m.G0 = e + ax
l:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	if 0 <= o {
		goto t
	}
	r = c + 88
	goto d
k:
	bc = Fn1813(m, b, g, as)
	a = m.M
	o = bc
	goto c
M:
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am != 20193232 {
		goto Q
	}
	ao = 17036955
	ap = al
R:
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	bb = Fn4103(m, ap, ao, t)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		o = -1
		goto c
	}
	F = -1
	ar = aq + F
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		o = F
		goto c
	}
	Fn2144(m, n)
	a = m.M
	o = F
	goto c
Q:
	a9 = Fn2627(m, am, 20193232)
	a = m.M
	if a9 != 0 {
		goto S
	}
	an = 17036996
T:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = an
	ap = ba
	goto R
S:
	an = 17036955
	goto T
N:
	q = c + 88
	B = Fn12722(m, 8)
	a = m.M
	if B != 0 {
		goto U
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11406(m, p+4)
	a = m.M
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(B))) = 19765396
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ay)
	goto l
}
func Fn9505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, an, b, t, ao, e, u, ap, aq, ar, y, z, f, as, A, B int32
	var at, C, au, D, E, av, F, G, H, aw, i, I, J, K, j, k int32
	var l, ax, ay, L, n, az, aA, aB, aC, g, N, O, aD, aE, aF, aG int32
	var o, P, aH, Q, c, aI, h, p, R, q, d, aJ, aK, S, T, r int32
	var v, U, V, W, X, aL, w, s, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aU, aV, aW, aj, ak int32
	var al int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, am int64
	_ = av
	x = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	t = b + 88
	ao = m.G0
	e = ao - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20193232 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if ap&536870912 != 0 {
		goto b
	}
	aq = Fn2627(m, u, 20193232)
	a = m.M
	if aq != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	l = -1
e:
	m.G0 = e + 16
	if l < 0 {
		goto i
	}
	if l != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 96
	return
k:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if aK&16 != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < S {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = S + 1
n:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
o:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	v = 0
	ab = r
	am = 0
	ac = 1
	ad = 19765972
	ae = v
	af = v
	ag = v
	ah = x
p:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	ai = b + 85
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af | ag&255
	aj = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
i:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	L = ay + 88
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	if n == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = *(*int32)(unsafe.Add(a, _consts[129]))
	if aA == 2 {
		goto s
	}
	aB = 0
	aC = m.G0
	g = aC - 16
	m.G0 = g
	N = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aB
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 95
	aD = *(*int32)(unsafe.Add(a, _consts[129]))
	if aD != 2 {
		goto t
	}
	Fn4273(m, O)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = N
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aF == aE {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 16
s:
	aG = *(*int32)(unsafe.Add(a, _consts[132]))
	if az == aG {
		goto l
	}
	o = b + 16
	P = 0
	aH = m.G0
	Q = 48
	c = aH - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aI)
	Fn11411(m, c+36, c+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = a0
	m.G0 = c + Q
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 16
	a1 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	goto a
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ar != 20225472 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if y != -1 {
		H = y
		goto g
	}
v:
	z = Fn2165(m, l2)
	a = m.M
	if z != -1 {
		H = z
		goto g
	}
	f = Fn4125(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if as == A {
		goto w
	}
	Fn4105(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	l = -1
	goto e
g:
	aw = Fn1781(m, l1, l2, H, e+12)
	a = m.M
	if aw != -3 {
		goto x
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	l = k
	goto e
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 20193232 {
		goto y
	}
	D = 17036955
	E = A
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	av = Fn4103(m, E, D, e)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
y:
	at = Fn2627(m, B, 20193232)
	a = m.M
	if at != 0 {
		goto A
	}
	C = 17036996
B:
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	D = C
	E = au
	goto z
A:
	C = 17036955
	goto B
x:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		I = 0
		j = I
		k = I
		goto d
	}
	J = 1
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		j = i
		k = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	j = i
	k = J
	goto d
r:
	h = b + 16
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
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(R)
	goto u
D:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	aj = V
	goto q
m:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	W = Fn3114(m, d, b+88)
	a = m.M
	if W != 0 {
		goto D
	}
	X = b + 56
	aL = m.G0
	w = aL - 16
	m.G0 = w
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, _consts[129]))
	if aN == 2 {
		goto G
	}
	Fn8564(m, w+15)
	a = m.M
G:
	aO = *(*int32)(unsafe.Add(a, _consts[132]))
	if aM == aO {
		goto H
	}
	Fn8565(m, X, s)
	a = m.M
I:
	m.G0 = w + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	ab = aR
	am = a5
	ac = aS
	ad = aQ
	ae = aP
	af = Y & -256
	ag = Y
	ah = aT
	goto p
H:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8566(m, X)
	a = m.M
	goto I
}
func Fn9712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, b, u, ai, aj, ak, al, k, v, F, am, G, H, I, J, K int32
	var L, an, w, x, N, O, P, ao, ap, aq, ar, l, d, as, n, at int32
	var h, o, au, av, aw, i, ax, Q, j, R, p, ay, e, S, az, f int32
	var T, aA, U, aB, V, W, aC, X, q, aD, aE, aF, r, y, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, z, A, B, s, C, aQ, aR, Y int32
	var t, Z, aa, aS, aT, aU, g, ab, D, aV, aW, aX, E, aY, c int32
	var aZ, a0, a1, a2, a3, ac, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, ad int64
	var ae, bg, af float64
	var ag float32
	_, _, _ = am, aB, aV
	ah = m.G0
	b = ah - 160
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[130]))
	if u <= -1 {
		goto i
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = u + 1
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aj == ai {
		goto j
	}
	ak = 0
	al = m.G0
	k = al - 16
	m.G0 = k
	v = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if v == 1 {
		goto k
	}
	F = v
l:
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(F)
	if v != 1 {
		goto a
	}
	am = 0
	G = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	H = 1
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(G)
	if G == H {
		goto m
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[137]))
	if J == I {
		goto n
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[138]))
	an = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, _consts[139])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[137])) = K
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(K)
	w = I
o:
	x = *(*int32)(unsafe.Add(a, uint32(L+w)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
d:
	P = w + 4
	if J<<2 != P {
		w = P
		goto o
	}
	if an == 0 {
		goto a
	}
	Fn12725(m, L)
	a = m.M
a:
	m.G0 = k + 16
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8609(m, b+88, 19595556, l1, l2, b+4, 1)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if aZ != 1 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	z = ar
	A = ap
	B = aq
e:
	if z != 1 {
		goto q
	}
	s = A
	C = B
r:
	if C != 0 {
		goto s
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = aR + 88
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	if t == aQ {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
b:
	D = 0
f:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aW + -1
	m.G0 = b + 160
	return D
t:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	aY = m.G0
	c = aY - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 128
	ad = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ad)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ad)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = m.G0
	E = aX - 16
	m.G0 = E
	if u != -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, E+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = ak
	goto l
n:
	ao = 0
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(ao)
	goto a
m:
	Fn10203(m, k+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = j
	D = ab
	goto f
q:
	aU = m.G0
	g = aU - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto x
	}
	d = b + 88
	as = m.G0
	n = as - 48
	m.G0 = n
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if at == 20182860 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = h + 1
	if h == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = h
	if h != 0 {
		goto c
	}
	Fn2144(m, 20182860)
	a = m.M
c:
	ae = Fn1341(m, l)
	a = m.M
	if base.F64_eq(ae, float64(-1)) != 0 {
		goto z
	}
A:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ae
B:
	ac = 0
C:
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	m.G0 = n + 48
	af = *(*float64)(unsafe.Add(a, uint32(b)+96))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax != 0 {
		goto D
	}
	ag = base.F32_demote_f64(af)
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = ag
	j = base.I32_trunc_sat_f32_s(base.F32_trunc(ag))
E:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	R = j >> 31
	if j^R-R < 86400 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4664))<<32 | base.I64_extend_i32_u(b+128)
	Fn8591(m, b+88, 16777763, b+48)
	a = m.M
	p = Fn12723(m, 12)
	a = m.M
	if p == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ay
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(p))) = a4
	s = 19578104
	C = p
	goto r
D:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn8641(m, b+16, 19595540, 7, b+48)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = aP
	A = aN
	B = aO
	goto e
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	j = Q
	goto E
z:
	o = Fn4125(m)
	a = m.M
	if o == 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+4))
	av = *(*int32)(unsafe.Add(a, _consts[129]))
	if av == 2 {
		goto G
	}
	Fn8564(m, n+47)
	a = m.M
G:
	aw = *(*int32)(unsafe.Add(a, _consts[132]))
	if au != aw {
		goto H
	}
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bg = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bg
	goto B
H:
	i = n + 8
	Fn8565(m, i, o)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a3
	ac = 1
	goto C
F:
	e = b + 88
	S = 0
	az = m.G0
	f = az - 48
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, _consts[135]))
	if T == S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	y = S
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	m.G0 = f + 48
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 1 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	Fn8599(m, b+48, aI, l0)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aJ != 1 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = aM
	A = aK
	B = aL
	goto e
I:
	aA = *(*int32)(unsafe.Add(a, _consts[135]))
	if aA != 0 {
		goto h
	}
	U = Fn882(m, 16987679, 1)
	a = m.M
	if U == 0 {
		goto h
	}
	aB = 0
	V = *(*int32)(unsafe.Add(a, _consts[135]))
	if V != 0 {
		goto J
	}
	W = U
K:
	*(*int32)(unsafe.Add(a, _consts[135])) = W
h:
	aC = 0
	X = *(*int32)(unsafe.Add(a, _consts[135]))
	if X == aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	y = 0
	goto g
J:
	W = V
	goto K
L:
	q = Fn4125(m)
	a = m.M
	if q == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aE = *(*int32)(unsafe.Add(a, _consts[129]))
	if aE == 2 {
		goto N
	}
	Fn8564(m, f+47)
	a = m.M
N:
	aF = *(*int32)(unsafe.Add(a, _consts[132]))
	if aD == aF {
		goto O
	}
	Fn8565(m, f+8, q)
	a = m.M
P:
	r = f + 8
	a5 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a8
	y = 1
	goto g
O:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8566(m, f+8)
	a = m.M
	goto P
s:
	aS = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(s+12)))
	Fn8567(m, C, aS, aT)
	a = m.M
	D = 0
	goto f
v:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, l, y, al, e, z, am, an, ao, D, E, f, ap, F, G int32
	var aq, H, ar, I, J, as, K, L, N, at, n, O, P, Q, p, q int32
	var r, g, au, s, av, aw, R, t, ax, ay, az, aA, h, S, T, aB int32
	var aC, aD, aE, u, U, aF, V, d, aG, i, v, W, aH, w, j, A int32
	var aI, c, aJ, B, aK, aL, aM, aN, aO, aP, x, o, aQ, aR, X, Y int32
	var aS, aT, aU, k, Z, aV, aW, aa, ab, ac, ad, aX, ae, af, aY, ag int32
	var ah, ai, aj int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, C, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj int64
	_ = as
	ak = m.G0
	b = ak - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	y = b + 8
	al = m.G0
	e = al - 16
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 20193232 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if am&536870912 != 0 {
		goto c
	}
	an = Fn2627(m, z, 20193232)
	a = m.M
	if an != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	r = -1
h:
	m.G0 = e + 16
	if r < 0 {
		goto m
	}
	if r == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10168(m, b+8, g, 0, 2)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if au == -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+4)
	Fn8591(m, b+96, 16936043, b+48)
	a = m.M
	s = Fn12723(m, 12)
	a = m.M
	if s != 0 {
		goto p
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 160
	return
i:
	Fn2144(m, g)
	a = m.M
	goto a
b:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto a
	}
	goto i
p:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aY
	bj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(s))) = bj
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ag)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ah)
	Fn9637(m, b+8)
	a = m.M
	goto b
o:
	C = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	j = b + 56
	A = b + 96
	aI = m.G0
	c = aI - 80
	m.G0 = c
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aJ != 1 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn8826(m, c+8)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL == 1 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aK == aN {
		goto t
	}
	Fn8826(m, c+8)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO == 1 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o + 1
	if o == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	if o != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
d:
	Fn8852(m, j, b+100)
	a = m.M
j:
	m.G0 = c + 80
	k = base.I32_wrap_i64(int64(uint64(C) >> 32))
	Z = base.I32_wrap_i64(C)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if aV != 1 {
		goto v
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aW)
	if Z&65535 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad == 0 {
		goto i
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	R = aw + 88
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = av
	if t == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ay = *(*int32)(unsafe.Add(a, _consts[129]))
	if ay == 2 {
		goto x
	}
	az = 0
	aA = m.G0
	h = aA - 16
	m.G0 = h
	S = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = az
	T = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 159
	aB = *(*int32)(unsafe.Add(a, _consts[129]))
	if aB != 2 {
		goto y
	}
	Fn4273(m, T)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = S
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aD == aC {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = h + 16
x:
	aE = *(*int32)(unsafe.Add(a, _consts[132]))
	if ax == aE {
		goto q
	}
	u = b + 120
	U = 0
	aF = m.G0
	V = 48
	d = aF - V
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(U)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aG)
	Fn11411(m, d+36, d+47)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = a2
	m.G0 = d + V
z:
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aH)
	w = b + 120
	a3 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	goto a
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ao != 20225472 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if D != -1 {
		N = D
		goto l
	}
A:
	E = Fn2165(m, l)
	a = m.M
	if E != -1 {
		N = E
		goto l
	}
	f = Fn4125(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if ap == F {
		goto B
	}
	Fn4105(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	r = -1
	goto h
l:
	at = Fn1781(m, l1, l, N, e+12)
	a = m.M
	if at != -3 {
		goto C
	}
	p = 0
	q = -1
g:
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	r = q
	goto h
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if G != 20193232 {
		goto D
	}
	I = 17036955
	J = F
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	as = Fn4103(m, J, I, e)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
	goto f
D:
	aq = Fn2627(m, G, 20193232)
	a = m.M
	if aq != 0 {
		goto F
	}
	H = 17036996
G:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	I = H
	J = ar
	goto E
F:
	H = 17036955
	goto G
C:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		O = 0
		p = O
		q = O
		goto g
	}
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		p = n
		q = P
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	p = n
	q = P
	goto g
w:
	i = b + 120
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11406(m, h+4)
	a = m.M
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(W)
	goto z
u:
	bb = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = be
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ba
	Fn8600(m, 19765580, 33, c+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aT = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(A)+2))
	*(*int32)(unsafe.Add(a, uint32(j)+2)) = aU
	goto j
t:
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(B)+15)))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aR)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B)+13)))
	Y = 8
	aS = X<<(uint(Y)%32) | int32(uint32(X)>>(uint(Y)%32))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aS)
	goto j
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+58))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 65536
	if Z&65535 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
	goto b
}
func Fn10220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a6, b, e, c, aF, aG, aj, aH, aI, aJ, aw, aK, ak, aL, ax, a7 int32
	var a8, ay, az, aA, aM, aN, aO, aP, aQ, aB, aR, aS, al, a9, aT, aU int32
	var ba, bb, bc int32
	var bd, aV, be, bf, aC, aW, aX, bg, bh, bi, bj, am, an, ae, af, u int64
	var v, w, x, y, z, A, ag, ah, n, bk, bl, bm, f, B, C, D int64
	var E, F, G, H, bn, bo, g, o, bp, aY, bq, h, I, J, K, L int64
	var N, O, P, aZ, br, i, p, a0, a1, bs, j, Q, R, S, T, U int64
	var V, W, bt, k, q, a2, t, ai, ao, ap, aq, ar, as, at, au, r int64
	var l, X, Y, Z, aa, ab, ac, ad, d, s, aD, aE, a3, a4, av, a5 int64
	var bu int64
	_ = bb
	a6 = m.G0
	b = a6 - 32
	m.G0 = b
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	be = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aC = (aV + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto e
	}
	if 1 < uint32(c) {
		goto f
	}
	aW = 0
	if c != 1 {
		am = aW
		an = aW
		goto b
	}
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = aX
	an = aX
b:
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	af = ae ^ am
	u = 56
	v = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ah = ag ^ an
	n = (af<<(uint(u)%64) | af&v<<(uint(w)%64) | (af&x<<(uint(y)%64) | af&z<<(uint(A)%64)) | (int64(uint64(ae)>>(uint(A)%64))&z | int64(uint64(ae)>>(uint(y)%64))&x | (int64(uint64(ae)>>(uint(w)%64))&v | int64(uint64(ae)>>(uint(u)%64))))) * (ah ^ -1)
	bk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(n<<(uint(u)%64)|n&v<<(uint(w)%64)|(n&x<<(uint(y)%64)|n&z<<(uint(A)%64))|(int64(uint64(n)>>(uint(A)%64))&z|int64(uint64(n)>>(uint(y)%64))&x|(int64(uint64(n)>>(uint(w)%64))&v|int64(uint64(n)>>(uint(u)%64))))^(bk+aC)^(ah<<(uint(u)%64)|ah&v<<(uint(w)%64)|(ah&x<<(uint(y)%64)|ah&z<<(uint(A)%64))|(int64(uint64(ag)>>(uint(A)%64))&z|int64(uint64(ag)>>(uint(y)%64))&x|(int64(uint64(ag)>>(uint(w)%64))&v|int64(uint64(ag)>>(uint(u)%64)))))*af, int64(23))
c:
	ai = t ^ 255
	ao = 56
	ap = 65280
	aq = 40
	ar = 16711680
	as = 24
	at = 4278190080
	au = 8
	r = (ai<<(uint(ao)%64) | ai&ap<<(uint(aq)%64) | (ai&ar<<(uint(as)%64) | ai&at<<(uint(au)%64)) | (int64(uint64(t)>>(uint(au)%64))&at | int64(uint64(t)>>(uint(as)%64))&ar | (int64(uint64(t)>>(uint(aq)%64))&ap | int64(uint64(t)>>(uint(ao)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(ao)%64) | r&ap<<(uint(aq)%64) | (r&ar<<(uint(as)%64) | r&at<<(uint(au)%64)) | (int64(uint64(r)>>(uint(au)%64))&at | int64(uint64(r)>>(uint(as)%64))&ar | (int64(uint64(r)>>(uint(aq)%64))&ap | int64(uint64(r)>>(uint(ao)%64)))) ^ ai*3278503208170049880
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = (d<<(uint(X)%64) | d&Y<<(uint(Z)%64) | (d&aa<<(uint(ab)%64) | d&ac<<(uint(ad)%64)) | (int64(uint64(d)>>(uint(ad)%64))&ac | int64(uint64(d)>>(uint(ab)%64))&aa | (int64(uint64(d)>>(uint(Z)%64))&Y | int64(uint64(d)>>(uint(X)%64))))) * (l ^ -1)
	aD = base.I64_rotl((l<<(uint(X)%64)|l&Y<<(uint(Z)%64)|(l&aa<<(uint(ab)%64)|l&ac<<(uint(ad)%64))|(int64(uint64(l)>>(uint(ad)%64))&ac|int64(uint64(l)>>(uint(ab)%64))&aa|(int64(uint64(l)>>(uint(Z)%64))&Y|int64(uint64(l)>>(uint(X)%64)))))*d^(s<<(uint(X)%64)|s&Y<<(uint(Z)%64)|(s&aa<<(uint(ab)%64)|s&ac<<(uint(ad)%64))|(int64(uint64(s)>>(uint(ad)%64))&ac|int64(uint64(s)>>(uint(ab)%64))&aa|(int64(uint64(s)>>(uint(Z)%64))&Y|int64(uint64(s)>>(uint(X)%64))))), d)
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = aw & base.I32_wrap_i64(aD)
	aL = 0
g:
	aE = *(*int64)(unsafe.Add(a, uint32(aK+ak)))
	a3 = aE ^ int64(uint64(aD)>>25)&127*72340172838076673
	a4 = (a3 ^ -1) & (a3 + -72340172838076673) & -9187201950435737472
	if a4 == 0 {
		goto h
	}
	av = a4
i:
	ax = aK + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(av)))>>3)+ak)&aw)*136
	a7 = *(*int32)(unsafe.Add(a, uint32(ax+-128)))
	if a7 != c {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ax+-132)))
	ay = 0
	if c == ay {
		aB = ay
		goto d
	}
	az = a8
	aA = e
	aM = c
k:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aN != aO {
		goto l
	}
	aP = 1
	aQ = aM + -1
	if aQ != 0 {
		az = az + aP
		aA = aA + aP
		aM = aQ
		goto k
	}
	aB = ay
d:
	if aB == 0 {
		goto m
	}
j:
	a5 = (av + -1) & av
	if a5 != 0 {
		av = a5
		goto i
	}
h:
	if aE&(aE<<1)&-9187201950435737472 != 0 {
		goto n
	}
	aR = aL + 8
	ak = (ak + aR) & aw
	aL = aR
	goto g
e:
	if 16 < uint32(c) {
		goto o
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	bm = *(*int64)(unsafe.Add(a, uint32(e)))
	f = bl ^ bm
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(e+c+-8)))
	g = bn ^ bo
	o = (f<<(uint(B)%64) | f&C<<(uint(D)%64) | (f&E<<(uint(F)%64) | f&G<<(uint(H)%64)) | (int64(uint64(f)>>(uint(H)%64))&G | int64(uint64(f)>>(uint(F)%64))&E | (int64(uint64(f)>>(uint(D)%64))&C | int64(uint64(f)>>(uint(B)%64))))) * (g ^ -1)
	bp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(o<<(uint(B)%64)|o&C<<(uint(D)%64)|(o&E<<(uint(F)%64)|o&G<<(uint(H)%64))|(int64(uint64(o)>>(uint(H)%64))&G|int64(uint64(o)>>(uint(F)%64))&E|(int64(uint64(o)>>(uint(D)%64))&C|int64(uint64(o)>>(uint(B)%64))))^(bp+aC)^(g<<(uint(B)%64)|g&C<<(uint(D)%64)|(g&E<<(uint(F)%64)|g&G<<(uint(H)%64))|(int64(uint64(g)>>(uint(H)%64))&G|int64(uint64(g)>>(uint(F)%64))&E|(int64(uint64(g)>>(uint(D)%64))&C|int64(uint64(g)>>(uint(B)%64)))))*f, int64(23))
	goto c
f:
	aF = e + c
	if !(3 < uint32(c)) {
		bg = int64(*(*uint8)(unsafe.Add(a, uint32(aF+-1))))
		bh = int64(*(*uint16)(unsafe.Add(a, uint32(e))))
		am = bh
		an = bg
		goto b
	}
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(aF+-4))))
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	am = bj
	an = bi
	goto b
o:
	aY = *(*int64)(unsafe.Add(a, uint32(b)))
	aG = e + c + -16
	bq = *(*int64)(unsafe.Add(a, uint32(aG)))
	h = aY ^ bq
	I = 56
	J = 65280
	K = 40
	L = 16711680
	N = 24
	O = 4278190080
	P = 8
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	br = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	i = aZ ^ br
	p = (h<<(uint(I)%64) | h&J<<(uint(K)%64) | (h&L<<(uint(N)%64) | h&O<<(uint(P)%64)) | (int64(uint64(h)>>(uint(P)%64))&O | int64(uint64(h)>>(uint(N)%64))&L | (int64(uint64(h)>>(uint(K)%64))&J | int64(uint64(h)>>(uint(I)%64))))) * (i ^ -1)
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aj = e
	aH = c
	a1 = base.I64_rotl(p<<(uint(I)%64)|p&J<<(uint(K)%64)|(p&L<<(uint(N)%64)|p&O<<(uint(P)%64))|(int64(uint64(p)>>(uint(P)%64))&O|int64(uint64(p)>>(uint(N)%64))&L|(int64(uint64(p)>>(uint(K)%64))&J|int64(uint64(p)>>(uint(I)%64))))^(a0+aC)^(i<<(uint(I)%64)|i&J<<(uint(K)%64)|(i&L<<(uint(N)%64)|i&O<<(uint(P)%64))|(int64(uint64(i)>>(uint(P)%64))&O|int64(uint64(i)>>(uint(N)%64))&L|(int64(uint64(i)>>(uint(K)%64))&J|int64(uint64(i)>>(uint(I)%64)))))*h, int64(23))
p:
	bs = *(*int64)(unsafe.Add(a, uint32(aj)))
	j = aY ^ bs
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	U = 24
	V = 4278190080
	W = 8
	bt = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	k = aZ ^ bt
	q = (j<<(uint(Q)%64) | j&R<<(uint(S)%64) | (j&T<<(uint(U)%64) | j&V<<(uint(W)%64)) | (int64(uint64(j)>>(uint(W)%64))&V | int64(uint64(j)>>(uint(U)%64))&T | (int64(uint64(j)>>(uint(S)%64))&R | int64(uint64(j)>>(uint(Q)%64))))) * (k ^ -1)
	a2 = base.I64_rotl(q<<(uint(Q)%64)|q&R<<(uint(S)%64)|(q&T<<(uint(U)%64)|q&V<<(uint(W)%64))|(int64(uint64(q)>>(uint(W)%64))&V|int64(uint64(q)>>(uint(U)%64))&T|(int64(uint64(q)>>(uint(S)%64))&R|int64(uint64(q)>>(uint(Q)%64))))^(a1+a0)^(k<<(uint(Q)%64)|k&R<<(uint(S)%64)|(k&T<<(uint(U)%64)|k&V<<(uint(W)%64))|(int64(uint64(k)>>(uint(W)%64))&V|int64(uint64(k)>>(uint(U)%64))&T|(int64(uint64(k)>>(uint(S)%64))&R|int64(uint64(k)>>(uint(Q)%64)))))*j, int64(23))
	aI = 16
	aJ = aH + -16
	if uint32(aI) < uint32(aJ) {
		aj = aj + aI
		aH = aJ
		a1 = a2
		goto p
	}
	t = a2
	goto c
a:
	m.G0 = b + 32
	return
n:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ba != 0 {
		goto q
	}
	bb = Fn10238(m, l1, l1+16)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bc
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	goto a
m:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int32)(unsafe.Add(a, _consts[130]))
	if aS < a9 {
		goto r
	}
	Fn8601(m, al)
	a = m.M
	goto a
l:
	aB = aN - aO
	goto d
r:
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = aU
	if aU != 0 {
		goto a
	}
	Fn2144(m, al)
	a = m.M
	goto a
}
func Fn10222(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var q, t, p, u, v, w, y, z int32
	var A, j, b, c, d, e, f, g, h, l, i, k, n, r, s, x int64
	var o, B int64
	_ = z
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	j = A ^ l2
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	l = (j<<(uint(b)%64) | j&c<<(uint(d)%64) | (j&e<<(uint(f)%64) | j&g<<(uint(h)%64)) | (int64(uint64(j)>>(uint(h)%64))&g | int64(uint64(j)>>(uint(f)%64))&e | (int64(uint64(j)>>(uint(d)%64))&c | int64(uint64(j)>>(uint(b)%64))))) * -6364136223846793006
	i = l<<(uint(b)%64) | l&c<<(uint(d)%64) | (l&e<<(uint(f)%64) | l&g<<(uint(h)%64)) | (int64(uint64(l)>>(uint(h)%64))&g | int64(uint64(l)>>(uint(f)%64))&e | (int64(uint64(l)>>(uint(d)%64))&c | int64(uint64(l)>>(uint(b)%64)))) ^ j*3278503208170049880
	k = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	n = (i<<(uint(b)%64) | i&c<<(uint(d)%64) | (i&e<<(uint(f)%64) | i&g<<(uint(h)%64)) | (int64(uint64(i)>>(uint(h)%64))&g | int64(uint64(i)>>(uint(f)%64))&e | (int64(uint64(i)>>(uint(d)%64))&c | int64(uint64(i)>>(uint(b)%64))))) * (k ^ -1)
	r = base.I64_rotl(n<<(uint(b)%64)|n&c<<(uint(d)%64)|(n&e<<(uint(f)%64)|n&g<<(uint(h)%64))|(int64(uint64(n)>>(uint(h)%64))&g|int64(uint64(n)>>(uint(f)%64))&e|(int64(uint64(n)>>(uint(d)%64))&c|int64(uint64(n)>>(uint(b)%64))))^i*(k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))), i)
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = q & base.I32_wrap_i64(r)
	u = 0
b:
	s = *(*int64)(unsafe.Add(a, uint32(t+p)))
	x = s ^ int64(uint64(r)>>25)&127*72340172838076673
	o = (x ^ -1) & (x + -72340172838076673) & -9187201950435737472
c:
	if o == 0 {
		goto d
	}
	v = t - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(o)))>>3)+p)&q<<7
	B = *(*int64)(unsafe.Add(a, uint32(v+-128)))
	if B != l2 {
		o = (o + -1) & o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	return
a:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 0 {
		goto e
	}
	z = Fn10239(m, l1, l1+16)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	return
d:
	if s&(s<<1)&-9187201950435737472 != 0 {
		goto a
	}
	w = u + 8
	p = (p + w) & q
	u = w
	goto b
	goto a
}
func Fn10356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, o, z, A, B, C, D, E, e, F, g, j, p int32
	var q, r, s, G, k, h, H, I, J, t, K, L, f, N, i, l int32
	var n, c, u, O, P, d int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, v int64
	w = m.G0
	b = w - 128
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn10425(m, b+24, x, l2)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == -1 {
		goto d
	}
	Fn9637(m, b+24)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == -2 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn10460(m, l0, l1, E)
	a = m.M
a:
	m.G0 = b + 128
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn10267(m, l0, A+8, l3, l4)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10717(m, b+80, l0, C)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if e != 0 {
		goto g
	}
	j = 1
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn2152(m, q)
	a = m.M
	if r != 0 {
		goto h
	}
	s = b + 88
	G = m.G0
	k = G - 16
	m.G0 = k
	h = Fn4125(m)
	a = m.M
	if h == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, _consts[129]))
	if I == 2 {
		goto j
	}
	Fn8564(m, k+15)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, _consts[132]))
	if H == J {
		goto k
	}
	Fn8565(m, s, h)
	a = m.M
l:
	m.G0 = k + 16
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	t = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	K = Fn8801(m, q, b+24, b+12, 19618064)
	a = m.M
	if K != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	Z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if f != 0 {
		goto o
	}
	l = 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aa
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
p:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 127
	v = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(v)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(v)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	g = Fn12723(m, e)
	a = m.M
	if g == 0 {
		goto s
	}
	if e == 0 {
		j = g
		goto b
	}
	base.MemoryCopy(m, g, F, e)
	j = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	t = p
	goto m
k:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8566(m, s)
	a = m.M
	goto l
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	i = Fn12723(m, f)
	a = m.M
	if i == 0 {
		goto r
	}
	if f == 0 {
		l = i
		goto c
	}
	base.MemoryCopy(m, i, N, f)
	l = i
	goto c
}
func Fn10376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, j, q, x, y, z, A, V, c, r, B, C, W, X, Y, D int32
	var Z, s, n, E, t, F, u, G, k, aa, d, H, o, ab, I, ac int32
	var ad, ae, p, J, h, v, b, K, L, w, i, N, af, l, ag, O int32
	var P, e, f, g, Q, R, S int32
	var T, ah int64
	U = m.G0
	j = U - 48
	m.G0 = j
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(x) < uint32(z) {
		goto c
	}
	A = z
d:
	if uint32(A) <= uint32(q) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c = *(*int32)(unsafe.Add(a, uint32(V+q<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		C = r
		goto f
	}
	B = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = B
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if Y&4 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[140]))
	if 1073741823 < D {
		s = C
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = D + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	s = Z
h:
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
i:
	n = Fn12723(m, 8)
	a = m.M
	if n == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	p = n
	J = 0
	h = 19765972
k:
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
m:
	L = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 50
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19582120
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2147483608
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	w = 0
	i = 1
	if J != 0 {
		e = b
		f = i
		g = w
		goto a
	}
	if p == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == 0 {
		goto o
	}
	m.T0[N].(func(*base.Module, int32))(m, p)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if af == 0 {
		e = b
		f = i
		g = w
		goto a
	}
	Fn12726(m, p)
	a = m.M
	e = b
	f = i
	g = w
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
p:
	m.G0 = j + 48
	return
l:
	Fn11121(m, 72, 8)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto p
c:
	A = x
	goto d
g:
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if E != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
s:
	e = u
	f = t
	g = -1
	goto a
q:
	S = 16
	k = j + S
	aa = m.G0
	d = aa - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	T = base.I64_extend_i32_u(int32(4630)) << 32
	H = 12
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T | base.I64_extend_i32_u(d+H)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T | base.I64_extend_i32_u(d+8)
	Fn8591(m, d+36, 16778685, d+S)
	a = m.M
	o = Fn12722(m, H)
	a = m.M
	if o != 0 {
		goto t
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+36))
	p = ae
	J = base.B2i32(ac == 0)
	h = ad
	goto k
t:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	ah = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(o))) = ah
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(I)
	m.G0 = d + 48
	goto u
n:
	l = 0
	ag = *(*int32)(unsafe.Add(a, _consts[130]))
	if !(l < ag) {
		Fn8601(m, h)
		a = m.M
		e = b
		f = i
		g = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		e = b
		f = i
		g = l
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		e = b
		f = i
		g = l
		goto a
	}
	Fn2144(m, h)
	a = m.M
	e = b
	f = i
	g = l
	goto a
}
func Fn10683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, h, w, P, Q, x, R, S, T, d, U, q, V, W int32
	var y, i, X, Y, Z, aa, e, z, A, ab, ac, ad, ae, j, B, af int32
	var C, c, ag, k, ah, ai, D, r, E, l, s, F, t, u, G, f int32
	var n, H, aj, v, o, I, ak, al, am, J, an, ao, ap, g, aq, ar int32
	var K, L, p, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	N = m.G0
	b = N - 128
	m.G0 = b
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if O != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if h == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w < 1073741824 {
		r = h
		E = w
		goto e
	}
	l = h
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
m:
	t = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if t != 0 {
		goto n
	}
	v = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if o == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if -1 < l3 {
		goto o
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, am, 16907809)
	a = m.M
	g = al
b:
	if g == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10416(m, b+8, aq, b+48)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar == 0 {
		goto h
	}
q:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn10727(m, l0, b+48, l2, l3)
	a = m.M
r:
	m.G0 = b + 128
	return
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	goto h
c:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if q != 0 {
		goto s
	}
	p = b + 88
	ax = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	goto q
t:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	v = aj
	goto f
v:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	f = b + 88
	n = Fn12722(m, 8)
	a = m.M
	if n != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
	l = r
	goto a
l:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if k != 0 {
		goto z
	}
	l = 0
	goto a
k:
	if -1 < l3 {
		goto A
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, Q, 16907809)
	a = m.M
	d = P
d:
	if d == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Fn862(m, U, d)
	a = m.M
	if q != 0 {
		goto c
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	y = W + 88
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	if i == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, _consts[129]))
	if Y == 2 {
		goto B
	}
	Z = 0
	aa = m.G0
	e = aa - 16
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = Z
	A = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 127
	ab = *(*int32)(unsafe.Add(a, _consts[129]))
	if ab != 2 {
		goto C
	}
	Fn4273(m, A)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = z
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if ad == ac {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = e + 16
B:
	ae = *(*int32)(unsafe.Add(a, _consts[132]))
	if X == ae {
		goto t
	}
	j = b + 88
	B = 0
	af = m.G0
	C = 48
	c = af - C
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(B)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ag)
	Fn11411(m, c+36, c+47)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aw
	m.G0 = c + C
	goto c
A:
	if l2 != 0 {
		x = 0
		R = Fn3050(m, l2, l3, 1, x, x)
		a = m.M
		d = R
		goto d
	}
	if l3 == 0 {
		d = 20275416
		goto d
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, T, 16907861)
	a = m.M
	d = S
	goto d
C:
	Fn11406(m, e+4)
	a = m.M
	goto j
z:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[130]))
	if ai <= ah {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		l = k
		goto a
	}
	r = k
	E = D
	goto e
n:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if G < 1073741824 {
		goto u
	}
	v = u
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765396
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(H)
	goto c
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if l2 != 0 {
		J = 0
		an = Fn3050(m, l2, l3, 1, J, J)
		a = m.M
		g = an
		goto b
	}
	if l3 == 0 {
		g = 20275416
		goto b
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ap, 16907861)
	a = m.M
	g = ao
	goto b
}
func Fn10775(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, X, b, g, F, h, Y, Z, c, G, n, aa, ab, ac, ad, o int32
	var ae, H, I, f, p, i, af, ag, J, K, j, ah, q, x, ai, y int32
	var L, aj, ak, d, N, r, k, z, A, B, O, P, al, am, C, e int32
	var Q, s, D, t, u, v, w, an, l, R int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var S, T, U, V, W, aE, aF, aG int64
	E = 0
	X = m.G0
	b = X - 192
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 8
	h = b + F
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = m.G0
	c = Z - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	G = Fn597(m, Y, c+F)
	a = m.M
	if G < E {
		goto f
	}
	if G != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
c:
	m.G0 = c + 96
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 2 {
		R = 0
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H&1 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = b + 144
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af != 1 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+28))
	J = ag + 1
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(K) < uint32(J) {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if r != -1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		l = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	if k == 1073741823 {
		l = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		l = f
		goto a
	}
	Fn2144(m, f)
	a = m.M
	l = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I + 1
	R = l
h:
	m.G0 = b + 192
	return R
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	o = c + 56
	ao = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = at
	au = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = av
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ae
	goto c
n:
	Fn8566(m, c+56)
	a = m.M
	goto d
o:
	Fn8565(m, c+56, n)
	a = m.M
	goto d
g:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto c
f:
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, _consts[129]))
	if ab == 2 {
		goto p
	}
	Fn8564(m, c+95)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, _consts[132]))
	if aa != ac {
		goto o
	}
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if an == -1 {
		goto s
	}
	Fn9637(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	aE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aG
	l = 0
	goto a
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn10400(m, b+80|4, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	C = *(*int32)(unsafe.Add(a, uint32(am)))
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
t:
	s = Fn12723(m, 48)
	a = m.M
	if s == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	aD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aD
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 3
	t = e
	u = 0
	v = D
	w = D
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if j != 0 {
		goto u
	}
	x = 1
e:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	y = *(*int32)(unsafe.Add(a, uint32(ai)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
v:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = Fn12722(m, 72)
	a = m.M
	if d != 0 {
		N = -1
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = N
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = K
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = j
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
		*(*int32)(unsafe.Add(a, uint32(d))) = N
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(p))) = 4294967296
		goto l
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q = Fn12722(m, j)
	a = m.M
	if q == 0 {
		goto w
	}
	if j == 0 {
		x = q
		goto e
	}
	base.MemoryCopy(m, q, ah, j)
	x = q
	goto e
m:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		t = A
		u = r
		v = z
		w = B
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		t = A
		u = r
		v = z
		w = B
		goto b
	}
	Fn2144(m, f)
	a = m.M
	t = A
	u = r
	v = z
	w = B
	goto b
}
func Fn10900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, o, z, A, B, C, D, E, e, F, g, j, p int32
	var q, r, s, G, k, h, H, I, J, t, K, L, f, N, i, l int32
	var n, c, u, O, P, d int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, v int64
	w = m.G0
	b = w - 128
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn10425(m, b+24, x, l2)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == -1 {
		goto d
	}
	Fn9637(m, b+24)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == -2 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn10460(m, l0, l1, E)
	a = m.M
a:
	m.G0 = b + 128
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn10252(m, l0, A+8, l3, l4)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10717(m, b+80, l0, C)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if e != 0 {
		goto g
	}
	j = 1
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn2152(m, q)
	a = m.M
	if r != 0 {
		goto h
	}
	s = b + 88
	G = m.G0
	k = G - 16
	m.G0 = k
	h = Fn4125(m)
	a = m.M
	if h == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, _consts[129]))
	if I == 2 {
		goto j
	}
	Fn8564(m, k+15)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, _consts[132]))
	if H == J {
		goto k
	}
	Fn8565(m, s, h)
	a = m.M
l:
	m.G0 = k + 16
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	t = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	K = Fn8801(m, q, b+24, b+12, 19618064)
	a = m.M
	if K != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	Z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if f != 0 {
		goto o
	}
	l = 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aa
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
p:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 127
	v = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(v)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(v)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	g = Fn12723(m, e)
	a = m.M
	if g == 0 {
		goto s
	}
	if e == 0 {
		j = g
		goto b
	}
	base.MemoryCopy(m, g, F, e)
	j = g
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	t = p
	goto m
k:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8566(m, s)
	a = m.M
	goto l
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	i = Fn12723(m, f)
	a = m.M
	if i == 0 {
		goto r
	}
	if f == 0 {
		l = i
		goto c
	}
	base.MemoryCopy(m, i, N, f)
	l = i
	goto c
}
func Fn11099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, i, d, j, g, u, v, k, w, x, y, h, z, l, n int32
	var A, o, p, B, C, D, q, r, e, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, f, S, T, U, V, W, s, X, Y, Z int32
	var aa, ab, ac, ad, ae, c int32
	var af int64
	t = m.G0
	b = t - 48
	m.G0 = b
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19623492, 12)
	a = m.M
	if u != 0 {
		c = i
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto f
	}
	k = 1
	w = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, k)
	a = m.M
	if w != 0 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	x = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776599, 15)
	a = m.M
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = 1
	z = Fn8678(m, b+20, 19776614, 9, b+4, 4857)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if n != h {
		goto g
	}
	if l&1 == 0 {
		goto h
	}
g:
	if n != 0 {
		c = h
		goto a
	}
	if l&1 == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19775928, 1)
	a = m.M
	c = ae
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if S&128 != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630533, 2)
	a = m.M
	if W == 0 {
		goto b
	}
	c = 1
	goto a
f:
	A = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if A != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	p = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	B = Fn9216(m, p, 19776599, 15)
	a = m.M
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	D = Fn8678(m, b+40, 19776614, 9, b+36, 4857)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if r != o {
		goto d
	}
	if q&1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if E&128 != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19630533, 2)
	a = m.M
	if I != 0 {
		goto c
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 19630309, 2)
	a = m.M
	if R == 0 {
		goto b
	}
	c = 1
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774971, 1)
	a = m.M
	if N != 0 {
		goto c
	}
	goto e
d:
	if r != 0 {
		goto c
	}
	if q&1 == 0 {
		goto e
	}
	goto c
i:
	s = 1
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19774971, s)
	a = m.M
	if aa != 0 {
		c = s
		goto a
	}
	goto b
	goto b
}
func Fn11451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, s, t, bn, c, L, ax, ay, bo, az, aA, N, O, bp, bq, br int32
	var bs, bt, u, q, P, bu, bv, d, aB, bw, e, Q, aC, aD, bx, aE int32
	var aF, R, S, by, bz, bA, bB, bC, bD, bE, T, v, w, x, U, V int32
	var y, z, bF, f, W, aG, aH, bG, aI, aJ, X, Y, bH, bI, bJ, bK int32
	var bL, aK, aL, aM, bM, A, Z, o, bN, B, bO, g, aa, aN, aO, bP int32
	var aP, aQ, ab, ac, bQ, bR, bS, bT, aR, bU, bV, b, bW, C, bX, h int32
	var ad, aS, aT, bY, aU, aV, ae, af, bZ, b0, b1, b2, aW, b3, b4, aX int32
	var aY, b5, i, ag, aZ, a0, b6, a1, a2, ah, ai, b7, b8, b9, ca, cb int32
	var aj, a3, a4, cc, cd, ce, p, a5, a6, D, cf, j, ak, a7, a8, cg int32
	var a9, ba, al, am, ch, ci, cj, ck, cl, cm, E, F, cn, r, co, k int32
	var bb, cp, l, an, bc, bd, cq, be, bf, ao, ap, cr, cs, ct, cu, cv int32
	var cw, cx, G, H, aq, ar, as, I, J, K, cy, n, at, bg, bh, cz int32
	var bi, bj, au, av, cA, cB, cC, cD, cE, bk, bl, cF, bm int32
	_ = cc
	if l2 == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw != s {
		u = aw
		goto c
	}
	t = 1
	bn = m.G0
	c = bn - 16
	m.G0 = c
	L = t + s
	if uint32(t) <= uint32(L) {
		goto n
	}
	ax = 0
	Fn8633(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	q = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = 39
	*(*uint8)(unsafe.Add(a, uint32(P+s))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(u-q) < uint32(d) {
		goto o
	}
	if d != 0 {
		T = u
		v = q
		w = P
		goto d
	}
	x = u
	U = q
	V = P
e:
	y = U + d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	if x != y {
		aK = V
		goto f
	}
	z = 1
	bF = m.G0
	f = bF - 16
	m.G0 = f
	W = z + x
	if uint32(z) <= uint32(W) {
		goto p
	}
	aG = 0
	Fn8633(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = bt
	goto c
n:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = 8
	aA = ay << 1
	if uint32(L) < uint32(aA) {
		goto r
	}
	N = L
s:
	if uint32(N) < uint32(az) {
		goto t
	}
	O = N
u:
	Fn11412(m, c+4, ay, bo, O, t, t)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bp != 1 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, bq, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = aA
	goto s
t:
	O = az
	goto u
v:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs
	m.G0 = c + 16
	goto q
d:
	if d == 0 {
		x = T
		U = v
		V = w
		goto e
	}
	base.MemoryCopy(m, w+v, bv, d)
	x = T
	U = v
	V = w
	goto e
o:
	aB = 1
	bw = m.G0
	e = bw - 16
	m.G0 = e
	Q = d + q
	if uint32(d) <= uint32(Q) {
		goto w
	}
	aC = 0
	Fn8633(m, aC, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = bC
	v = bE
	w = bD
	goto d
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 8
	aF = aD << 1
	if uint32(Q) < uint32(aF) {
		goto y
	}
	R = Q
z:
	if uint32(R) < uint32(aE) {
		goto A
	}
	S = R
B:
	Fn11412(m, e+4, aD, bx, S, aB, aB)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if by != 1 {
		goto C
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, bz, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	R = aF
	goto z
A:
	S = aE
	goto B
C:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB
	m.G0 = e + 16
	goto x
f:
	aL = 1
	aM = y + aL
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	bM = 39
	*(*uint8)(unsafe.Add(a, uint32(aK+y))) = uint8(bM)
	if l2 == aL {
		goto a
	}
	A = l1 + 8
	Z = l2 + -2
	o = aM
D:
	if 2 < uint32(l2) {
		goto E
	}
	b = o
F:
	if Z == 0 {
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bW != b {
		goto g
	}
	C = 1
	bX = m.G0
	h = bX - 16
	m.G0 = h
	ad = C + b
	if uint32(C) <= uint32(ad) {
		goto H
	}
	aS = 0
	Fn8633(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = bL
	goto f
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = 8
	aJ = aH << 1
	if uint32(W) < uint32(aJ) {
		goto J
	}
	X = W
K:
	if uint32(X) < uint32(aI) {
		goto L
	}
	Y = X
M:
	Fn11412(m, f+4, aH, bG, Y, z, z)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bH != 1 {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, bI, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	X = aJ
	goto K
L:
	Y = aI
	goto M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bK
	m.G0 = f + 16
	goto I
E:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bN != o {
		goto h
	}
	B = 1
	bO = m.G0
	g = bO - 16
	m.G0 = g
	aa = B + o
	if uint32(B) <= uint32(aa) {
		goto O
	}
	aN = 0
	Fn8633(m, aN, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = 44
	*(*uint8)(unsafe.Add(a, uint32(bU+o))) = uint8(bV)
	b = aR
	goto F
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = 8
	aQ = aO << 1
	if uint32(aa) < uint32(aQ) {
		goto P
	}
	ab = aa
Q:
	if uint32(ab) < uint32(aP) {
		goto R
	}
	ac = ab
S:
	Fn11412(m, g+4, aO, bP, ac, B, B)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bQ != 1 {
		goto T
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bR, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ab = aQ
	goto Q
R:
	ac = aP
	goto S
T:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT
	m.G0 = g + 16
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a6 != p {
		E = a5
		F = a6
		goto j
	}
	D = 1
	cf = m.G0
	j = cf - 16
	m.G0 = j
	ak = D + p
	if uint32(D) <= uint32(ak) {
		goto U
	}
	a7 = 0
	Fn8633(m, a7, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4 < uint32(b4-b) {
		aj = b
		goto k
	}
	aX = 5
	aY = 1
	b5 = m.G0
	i = b5 - 16
	m.G0 = i
	ag = aX + b
	if uint32(aX) <= uint32(ag) {
		goto V
	}
	aZ = 0
	Fn8633(m, aZ, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = 32
	*(*uint8)(unsafe.Add(a, uint32(aW+b))) = uint8(b3)
	p = b + 1
	a5 = aW
	goto i
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = 8
	aV = aT << 1
	if uint32(ad) < uint32(aV) {
		goto W
	}
	ae = ad
X:
	if uint32(ae) < uint32(aU) {
		goto Y
	}
	af = ae
Z:
	Fn11412(m, h+4, aT, bY, af, C, C)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bZ != 1 {
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, b0, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ae = aV
	goto X
Y:
	af = aU
	goto Z
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b2
	m.G0 = h + 16
	goto g
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = a3 + aj
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cd
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	*(*uint8)(unsafe.Add(a, uint32(a4)+4)) = uint8(ce)
	p = aj + 5
	a5 = a3
	goto i
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = cb
	goto k
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = 8
	a2 = a0 << 1
	if uint32(ag) < uint32(a2) {
		goto ac
	}
	ah = ag
ad:
	if uint32(ah) < uint32(a1) {
		goto ae
	}
	ai = ah
af:
	Fn11412(m, i+4, a0, b6, ai, aY, aY)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b7 != 1 {
		goto ag
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, b8, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ah = a2
	goto ad
ae:
	ai = a1
	goto af
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ca
	m.G0 = i + 16
	goto ab
j:
	cn = 39
	*(*uint8)(unsafe.Add(a, uint32(E+p))) = uint8(cn)
	r = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	k = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if uint32(k) <= uint32(F-r) {
		goto ah
	}
	bb = 1
	cp = m.G0
	l = cp - 16
	m.G0 = l
	an = k + r
	if uint32(k) <= uint32(an) {
		goto ai
	}
	bc = 0
	Fn8633(m, bc, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = cl
	F = cm
	goto j
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = 8
	ba = a8 << 1
	if uint32(ak) < uint32(ba) {
		goto ak
	}
	al = ak
al:
	if uint32(al) < uint32(a9) {
		goto am
	}
	am = al
an:
	Fn11412(m, j+4, a8, cg, am, D, D)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ch != 1 {
		goto ao
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, ci, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	al = ba
	goto al
am:
	am = a9
	goto an
ao:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck
	m.G0 = j + 16
	goto aj
b:
	J = as + k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	if I != J {
		bk = ar
		goto l
	}
	K = 1
	cy = m.G0
	n = cy - 16
	m.G0 = n
	at = K + I
	if uint32(K) <= uint32(at) {
		goto ap
	}
	bg = 0
	Fn8633(m, bg, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if k == 0 {
		ar = G
		as = H
		I = aq
		goto b
	}
	base.MemoryCopy(m, G+H, co, k)
	ar = G
	as = H
	I = aq
	goto b
ah:
	if k == 0 {
		ar = E
		as = r
		I = F
		goto b
	}
	G = E
	H = r
	aq = F
	goto m
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = cw
	H = cx
	aq = cv
	goto m
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = 8
	bf = bd << 1
	if uint32(an) < uint32(bf) {
		goto ar
	}
	ao = an
as:
	if uint32(ao) < uint32(be) {
		goto at
	}
	ap = ao
au:
	Fn11412(m, l+4, bd, cq, ap, bb, bb)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cr != 1 {
		goto av
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, cs, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ao = bf
	goto as
at:
	ap = be
	goto au
av:
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cu
	m.G0 = l + 16
	goto aq
l:
	bl = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	cF = 39
	*(*uint8)(unsafe.Add(a, uint32(bk+J))) = uint8(cF)
	bm = A + 8
	if bm != l1+l2<<3 {
		A = bm
		Z = Z + -1
		o = bl
		goto D
	}
	goto a
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = cE
	goto l
ap:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = 8
	bj = bh << 1
	if uint32(at) < uint32(bj) {
		goto ax
	}
	au = at
ay:
	if uint32(au) < uint32(bi) {
		goto az
	}
	av = au
aA:
	Fn11412(m, n+4, bh, cz, av, K, K)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cA != 1 {
		goto aB
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, cB, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	au = bj
	goto ay
az:
	av = bi
	goto aA
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cD
	m.G0 = n + 16
	goto aw
}
func Fn11645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, Q, b, e, f, R, S, T, U, V, W, X, s, j, o, Y int32
	var t, u, v, Z, aa, w, x, ab, ac, g, k, y, z, ad, ae, af int32
	var ag, A, p, B, ah, ai, aj, C, l, h, D, E, ak, F, al, G int32
	var H, I, n, J, K, am, L, an, N, O, q, i, r, ao, P, c int32
	d = l0
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	switch Q {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 4:
		goto l
	case 5:
		v = 4
		goto e
	case 6, 7:
		goto m
	}
c:
	c = 0
a:
	return c
b:
	return 1
d:
	if e == i {
		goto c
	}
	r = 0
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+i+r))))
	if ao == l1&255 {
		goto b
	}
	P = r + 1
	if e-i != P {
		r = P
		goto n
	}
	c = 0
	goto a
f:
	I = l1 & 255 * 16843009
	n = G
o:
	J = 16843008
	K = b + n
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	L = am ^ I
	an = *(*int32)(unsafe.Add(a, uint32(K+4)))
	N = an ^ I
	O = -2139062144
	if (J-L|L)&(J-N|N)&O != O {
		i = n
		goto d
	}
	q = n + 8
	if uint32(q) <= uint32(H) {
		n = q
		goto o
	}
	i = q
	goto d
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = l1 & 255
	l = ai << 1
	h = aj
g:
	if l == 0 {
		goto c
	}
	D = l + -2
	E = h + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(C) < uint32(ak) {
		l = D
		h = E
		goto g
	}
	F = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+F))))
	if uint32(C) <= uint32(al&255) {
		c = F
		goto a
	}
	l = D
	h = E
	goto g
q:
	G = 0
	H = e + -8
	goto f
m:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = ag + -28
	p = af * 28
r:
	if p == 0 {
		goto c
	}
	B = A + 28
	ah = Fn11645(m, B, l1)
	a = m.M
	if ah == 0 {
		A = B
		p = p + -28
		goto r
	}
	return 1
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa != 0 {
		goto p
	}
	w = 1
	if base.I32_extend8_s(l1) < 0 {
		c = w
		goto a
	}
	x = l1 & 255
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = ac
	k = ab << 3
h:
	if k == 0 {
		goto c
	}
	y = k + -8
	z = g + 8
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(x) < uint32(ad) {
		g = z
		k = y
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if uint32(x) <= uint32(ae) {
		c = w
		goto a
	}
	g = z
	k = y
	goto h
e:
	Z = *(*int32)(unsafe.Add(a, uint32(d+v)))
	d = Z
	goto i
l:
	v = 12
	goto e
j:
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 7 < uint32(e) {
		goto s
	}
	f = 0
	if e == f {
		c = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R == l1&255 {
		goto b
	}
	if e == 1 {
		c = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S == l1&255 {
		goto b
	}
	if e == 2 {
		c = f
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T == l1&255 {
		goto b
	}
	if e == 3 {
		c = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U == l1&255 {
		goto b
	}
	if e == 4 {
		c = f
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V == l1&255 {
		goto b
	}
	if e == 5 {
		c = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if W == l1&255 {
		goto b
	}
	if e == 6 {
		c = f
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if X != l1&255 {
		c = f
		goto a
	}
	goto b
s:
	s = (b + 3) & -4
	if s == b {
		goto q
	}
	j = s - b
	o = 0
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	if Y == l1&255 {
		goto b
	}
	t = o + 1
	if j != t {
		o = t
		goto t
	}
	u = e + -8
	if uint32(u) < uint32(j) {
		i = j
		goto d
	}
	G = j
	H = u
	goto f
}
func Fn11926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, i, j, d, k, g, v, w, l, x, y, z, h, A, n int32
	var o, B, p, q, C, D, E, r, s, e, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, f, T, U, V, W, X, t, Y, Z int32
	var aa, ab, ac, ad, ae, af, c int32
	var ag int64
	u = m.G0
	b = u - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775831, 14)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto f
	}
	l = 1
	x = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, l)
	a = m.M
	if x != 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	y = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776599, 15)
	a = m.M
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = 1
	A = Fn8678(m, b+20, 19776614, 9, b+4, 4857)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if o != h {
		goto g
	}
	if n&1 == 0 {
		goto h
	}
g:
	if o != 0 {
		c = h
		goto a
	}
	if n&1 == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19775928, 1)
	a = m.M
	c = af
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if T&128 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19630533, 2)
	a = m.M
	if X == 0 {
		goto b
	}
	c = 1
	goto a
f:
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if B != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19630584
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	q = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	C = Fn9216(m, q, 19776599, 15)
	a = m.M
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	E = Fn8678(m, b+40, 19776614, 9, b+36, 4857)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if s != p {
		goto d
	}
	if r&1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if F&128 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 19630533, 2)
	a = m.M
	if J != 0 {
		goto c
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
	a = m.M
	if S == 0 {
		goto b
	}
	c = 1
	goto a
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774971, 1)
	a = m.M
	if O != 0 {
		goto c
	}
	goto e
d:
	if s != 0 {
		goto c
	}
	if r&1 == 0 {
		goto e
	}
	goto c
i:
	t = 1
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19774971, t)
	a = m.M
	if ab != 0 {
		c = t
		goto a
	}
	goto b
	goto b
}
func Fn12084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, c, j, ai, n, aj, ak, w, al, N, O, x, P, y, Q, R int32
	var am, z, o, an, b, h, ao, A, S, ap, T, U, aq, ar, as, p int32
	var at, au, av, q, aw, r, ax, i, V, W, ay, B, az, d, k, aA int32
	var aB, g, X, C, Y, s, D, Z, l, E, aa, F, ab, aC, ac, t int32
	var u, v, e, G, ad, aD, H, ae, aE, aF, f, af, aG, aH int32
	var aI, I, J, ag, K, aJ, aK, L int64
	ah = m.G0
	c = ah - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if aj != ak {
		goto c
	}
	w = Fn12723(m, 1)
	a = m.M
	if w == 0 {
		goto i
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
j:
	q = c + 4
	aw = m.G0
	r = aw - 16
	m.G0 = r
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ax) <= uint32(i) {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if i != 0 {
		goto l
	}
	Fn12725(m, V)
	a = m.M
m:
	g = Fn12722(m, 52)
	a = m.M
	if g == 0 {
		goto n
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = J
	X = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = J
	C = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = C
	*(*uint8)(unsafe.Add(a, uint32(g)+50)) = uint8(C)
	*(*uint16)(unsafe.Add(a, uint32(g)+48)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	Y = g
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	m.G0 = r + 16
p:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aG != 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		Fn12726(m, aH)
		a = m.M
	}
q:
	m.G0 = c + 32
	return
d:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = Fn12723(m, 52)
	a = m.M
	if f != 0 {
		goto r
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = Fn12723(m, 52)
	a = m.M
	if e != 0 {
		goto s
	}
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = 1
	Fn11121(m, ac, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = 1
	ab = -1
	aC = int32(*(*int8)(unsafe.Add(a, uint32(n+j<<(uint(F)%32)+ab))))
	t = F
	u = F
	v = base.B2i32(ab < aC)
	goto a
t:
	s = 1
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(D) < 128 {
		l = s
		goto e
	}
	if uint32(D) < 2048 {
		l = 2
		goto e
	}
	if uint32(D) < 65536 {
		goto u
	}
	Z = 4
v:
	l = Z
e:
	E = *(*int32)(unsafe.Add(a, uint32(o+j<<3+-4)))
	if 128 <= uint32(E) {
		goto w
	}
	t = l
	u = 1
	v = s
	goto a
h:
	z = c + 4
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = m.G0
	b = an - 48
	m.G0 = b
	if j != 1 {
		goto x
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if h == ao {
		goto y
	}
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
z:
	m.G0 = b + 48
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av == -1 {
		goto t
	}
	goto j
g:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(O)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	Fn11584(m, c+16)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y == x {
		H = x
		ae = O
		goto d
	}
	Q = 1
	R = -1
	am = int32(*(*int8)(unsafe.Add(a, uint32(P+y<<(uint(Q)%32)+R))))
	H = Q
	ae = base.B2i32(R < am)
	goto d
A:
	Fn8600(m, 20089860, 55, b+47, 20089844, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(h) < 128 {
		goto B
	}
	A = h&63 | -128
	S = int32(uint32(h) >> 6)
	if 2048 <= uint32(h) {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(A)
	ap = S | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ap)
	p = 2
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 20089820
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	at = Fn8815(m, b+28, b+12, p)
	a = m.M
	if at != 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = au
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = aI
	goto z
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(h)
	p = 1
	goto b
C:
	T = int32(uint32(h) >> 12)
	U = S&63 | -128
	if !(65535 < uint32(h)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(A)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(U)
		aq = T | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aq)
		p = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(U)
	ar = T&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ar)
	as = int32(uint32(h)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(as)
	p = 4
	goto b
n:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8838(m, r+4, B, i)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = Fn12722(m, 52)
	a = m.M
	if d == 0 {
		goto D
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = I
	k = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	aA = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+49)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aB = az ^ k
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aB)
	Y = d
	goto o
k:
	if i == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = ay
	goto f
l:
	W = Fn12728(m, V, i)
	a = m.M
	if W != 0 {
		B = W
		goto f
	}
	Fn8633(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Z = 3
	goto v
w:
	if uint32(E) < 2048 {
		t = l
		u = 2
		v = s
		goto a
	}
	if uint32(E) < 65536 {
		goto E
	}
	aa = 4
F:
	t = l
	u = aa
	v = s
	goto a
E:
	aa = 3
	goto F
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = K
	G = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = K
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ad
	*(*uint16)(unsafe.Add(a, uint32(e)+49)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aK
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	goto q
r:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = L
	af = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = af
	*(*uint16)(unsafe.Add(a, uint32(f)+49)) = uint16(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto p
}
func Fn12117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, o, p, q, r, aw, ax, ay, az, aA, c, aB, s, aC, aD, bR int32
	var t, u, v, w, x, aE, aF, aG, aH, aI, d, aJ, y, aK, aL, bS int32
	var z, A, B, C, D, aM, aN, aO, aP, aQ, e, aR, E, aS, aT, bT int32
	var F, G, H, I, J, aU, aV, aW, aX, aY, f, aZ, K, a0, a1, bU int32
	var L, N, O, P, Q, a2, a3, a4, a5, a6, g, a7, R, a8, a9, ba int32
	var bV, S, T, U, V, W, bb, bc, bd, be, bf, h, bg, X, bh, bi int32
	var bW, Y, Z, aa, ab, ac, bj, bk, bl, bm, bn, i, bo, j, bp, bq int32
	var bX, ad, ae, af, ag, ah, br, bs, bt, bu, bv, k, bw, ai, bx, by int32
	var bY, aj, ak, al, am, an, bz, bA, bB, bC, bD, l, bE, ao, bF, bZ int32
	var ap, aq, ar, as, at, bG, bH, bI, bJ, bK, n, au, bL, bM, b0, b1 int32
	var bN, bO, b2, bP, b3, b int32
	var bQ int64
	av = 3
	if uint32(l2) < uint32(av) {
		goto k
	}
	o = av
l:
	p = 0
	if o == p {
		c = p
		goto a
	}
	q = 19930756
	r = l1
	aw = o
m:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ax != ay {
		goto n
	}
	az = 1
	aA = aw + -1
	if aA != 0 {
		q = q + az
		r = r + az
		aw = aA
		goto m
	}
	c = p
a:
	if c != 0 {
		goto o
	}
	aB = 3 - l2
p:
	if 0 < aB {
		goto q
	}
	s = 135
r:
	aC = s + 68
	aD = aC << 4
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[143])))
	t = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[144])))
	if uint32(t) < uint32(l2) {
		goto s
	}
	u = l2
t:
	v = 0
	if u == v {
		d = v
		goto b
	}
	w = bR
	x = l1
	aE = u
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aF != aG {
		goto v
	}
	aH = 1
	aI = aE + -1
	if aI != 0 {
		w = w + aH
		x = x + aH
		aE = aI
		goto u
	}
	d = v
b:
	if d != 0 {
		goto w
	}
	aJ = t - l2
x:
	if 0 < aJ {
		goto y
	}
	y = aC
z:
	aK = y + 34
	aL = aK << 4
	bS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[143])))
	z = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[144])))
	if uint32(z) < uint32(l2) {
		goto A
	}
	A = l2
B:
	B = 0
	if A == B {
		e = B
		goto c
	}
	C = bS
	D = l1
	aM = A
C:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aN != aO {
		goto D
	}
	aP = 1
	aQ = aM + -1
	if aQ != 0 {
		C = C + aP
		D = D + aP
		aM = aQ
		goto C
	}
	e = B
c:
	if e != 0 {
		goto E
	}
	aR = z - l2
F:
	if 0 < aR {
		goto G
	}
	E = aK
H:
	aS = E + 17
	aT = aS << 4
	bT = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[143])))
	F = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[144])))
	if uint32(F) < uint32(l2) {
		goto I
	}
	G = l2
J:
	H = 0
	if G == H {
		f = H
		goto d
	}
	I = bT
	J = l1
	aU = G
K:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aV != aW {
		goto L
	}
	aX = 1
	aY = aU + -1
	if aY != 0 {
		I = I + aX
		J = J + aX
		aU = aY
		goto K
	}
	f = H
d:
	if f != 0 {
		goto M
	}
	aZ = F - l2
N:
	if 0 < aZ {
		goto O
	}
	K = aS
P:
	a0 = K + 8
	a1 = a0 << 4
	bU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[143])))
	L = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[144])))
	if uint32(L) < uint32(l2) {
		goto Q
	}
	N = l2
R:
	O = 0
	if N == O {
		g = O
		goto e
	}
	P = bU
	Q = l1
	a2 = N
S:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a3 != a4 {
		goto T
	}
	a5 = 1
	a6 = a2 + -1
	if a6 != 0 {
		P = P + a5
		Q = Q + a5
		a2 = a6
		goto S
	}
	g = O
e:
	if g != 0 {
		goto U
	}
	a7 = L - l2
V:
	if 0 < a7 {
		goto W
	}
	R = a0
X:
	a8 = 4
	a9 = R + a8
	ba = a9 << (uint(a8) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[143])))
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[144])))
	if uint32(S) < uint32(l2) {
		goto Y
	}
	T = l2
Z:
	U = 0
	if T == U {
		h = U
		goto f
	}
	V = bV
	W = l1
	bb = T
aa:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bc != bd {
		goto ab
	}
	be = 1
	bf = bb + -1
	if bf != 0 {
		V = V + be
		W = W + be
		bb = bf
		goto aa
	}
	h = U
f:
	if h != 0 {
		goto ac
	}
	bg = S - l2
ad:
	if 0 < bg {
		goto ae
	}
	X = a9
af:
	bh = X + 2
	bi = bh << 4
	bW = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[143])))
	Y = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[144])))
	if uint32(Y) < uint32(l2) {
		goto ag
	}
	Z = l2
ah:
	aa = 0
	if Z == aa {
		i = aa
		goto g
	}
	ab = bW
	ac = l1
	bj = Z
ai:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bk != bl {
		goto aj
	}
	bm = 1
	bn = bj + -1
	if bn != 0 {
		ab = ab + bm
		ac = ac + bm
		bj = bn
		goto ai
	}
	i = aa
g:
	if i != 0 {
		goto ak
	}
	bo = Y - l2
al:
	if 0 < bo {
		goto am
	}
	j = bh
an:
	bp = j + 1
	bq = bp << 4
	bX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[143])))
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[144])))
	if uint32(ad) < uint32(l2) {
		goto ao
	}
	ae = l2
ap:
	af = 0
	if ae == af {
		k = af
		goto h
	}
	ag = bX
	ah = l1
	br = ae
aq:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bs != bt {
		goto ar
	}
	bu = 1
	bv = br + -1
	if bv != 0 {
		ag = ag + bu
		ah = ah + bu
		br = bv
		goto aq
	}
	k = af
h:
	if k != 0 {
		goto as
	}
	bw = ad - l2
at:
	if 0 < bw {
		goto au
	}
	ai = bp
av:
	bx = ai + 1
	by = bx << 4
	bY = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[143])))
	aj = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[144])))
	if uint32(aj) < uint32(l2) {
		goto aw
	}
	ak = l2
ax:
	al = 0
	if ak == al {
		l = al
		goto i
	}
	am = bY
	an = l1
	bz = ak
ay:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bA != bB {
		goto az
	}
	bC = 1
	bD = bz + -1
	if bD != 0 {
		am = am + bC
		an = an + bC
		bz = bD
		goto ay
	}
	l = al
i:
	if l != 0 {
		goto aA
	}
	bE = aj - l2
aB:
	if 0 < bE {
		goto aC
	}
	ao = bx
aD:
	bF = ao << 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[143])))
	ap = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[144])))
	if uint32(ap) < uint32(l2) {
		goto aE
	}
	aq = l2
aF:
	ar = 0
	if aq == ar {
		n = ar
		goto j
	}
	as = bZ
	at = l1
	bG = aq
aG:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bH != bI {
		goto aH
	}
	bJ = 1
	bK = bG + -1
	if bK != 0 {
		as = as + bJ
		at = at + bJ
		bG = bK
		goto aG
	}
	n = ar
j:
	if n != 0 {
		goto aI
	}
	au = ap - l2
aJ:
	if au != 0 {
		bN = j
		bO = 0
		goto aK
	}
	bL = int32(uint32(au)>>31) + ao
	if 270 < uint32(bL) {
		goto aL
	}
	bM = bL << 4
	b0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[145])))
	b1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	bN = b0
	bO = b1
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b2)
	return
k:
	o = l2
	goto l
n:
	c = ax - ay
	goto a
o:
	aB = c
	goto p
q:
	s = 0
	goto r
s:
	u = t
	goto t
v:
	d = aF - aG
	goto b
w:
	aJ = d
	goto x
y:
	y = s
	goto z
A:
	A = z
	goto B
D:
	e = aN - aO
	goto c
E:
	aR = e
	goto F
G:
	E = y
	goto H
I:
	G = F
	goto J
L:
	f = aV - aW
	goto d
M:
	aZ = f
	goto N
O:
	K = E
	goto P
Q:
	N = L
	goto R
T:
	g = a3 - a4
	goto e
U:
	a7 = g
	goto V
W:
	R = K
	goto X
Y:
	T = S
	goto Z
ab:
	h = bc - bd
	goto f
ac:
	bg = h
	goto ad
ae:
	X = R
	goto af
ag:
	Z = Y
	goto ah
aj:
	i = bk - bl
	goto g
ak:
	bo = i
	goto al
am:
	j = X
	goto an
ao:
	ae = ad
	goto ap
ar:
	k = bs - bt
	goto h
as:
	bw = k
	goto at
au:
	ai = j
	goto av
aL:
	bP = 271
	b3 = m.G0
	b = b3 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	bQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19936716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ak = aj
	goto ax
az:
	l = bA - bB
	goto i
aA:
	bE = l
	goto aB
aC:
	ao = ai
	goto aD
aE:
	aq = ap
	goto aF
aH:
	n = bH - bI
	goto j
aI:
	au = n
	goto aJ
}
func Fn12295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, H, y, v, I, z, J, e, i, A, o, u, c, p, K int32
	var B, w, L, C, N, f, j, q, g, d, r, O, D, x, P, E int32
	var Q, s, k, t, l, F, G, h int32
	if l0 == l1 {
		A = l0
		goto h
	}
	b = l0
i:
	n = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if n <= -1 {
		goto j
	}
	e = b + 1
	i = n & 255
b:
	if 13 < uint32(i) {
		o = e
		u = i
		goto g
	}
	if int32(1)<<(uint(i)%32)&9728 == 0 {
		o = e
		u = i
		goto g
	}
	if e != l1 {
		b = e
		goto i
	}
	A = e
h:
	o = A
	u = -1
g:
	if o == l1 {
		q = o
		g = -1
		goto c
	}
	c = o
k:
	p = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if p <= -1 {
		goto l
	}
	f = c + 1
	j = p & 255
d:
	if 13 < uint32(j) {
		q = f
		g = j
		goto c
	}
	if int32(1)<<(uint(j)%32)&9728 == 0 {
		q = f
		g = j
		goto c
	}
	if f != l1 {
		c = f
		goto k
	}
	q = f
	g = -1
c:
	if q == l1 {
		t = -1
		goto e
	}
	d = q
m:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if r <= -1 {
		goto n
	}
	s = d + 1
	k = r & 255
f:
	if 13 < uint32(k) {
		t = k
		goto e
	}
	if int32(1)<<(uint(k)%32)&9728 == 0 {
		t = k
		goto e
	}
	if s != l1 {
		d = s
		goto m
	}
	t = -1
e:
	l = 0
	if u == -1 {
		h = l
		goto a
	}
	if g == -1 {
		h = l
		goto a
	}
	F = u&-33 + -65
	if t == -1 {
		goto o
	}
	if 26 <= uint32(F) {
		h = l
		goto a
	}
	if g == 124 {
		goto p
	}
	if g != 58 {
		h = l
		goto a
	}
p:
	G = t + -35
	if 58 <= uint32(G) {
		h = l
		goto a
	}
	h = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(G)) % 64)))
a:
	return h & 1
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	y = H & 63
	v = n & 31
	if !(4294967263 < uint32(n)) {
		e = b + 2
		i = v<<6 | y
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	z = y<<6 | I&63
	if !(4294967280 <= uint32(n)) {
		e = b + 3
		i = z | v<<12
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	e = b + 4
	i = z<<6 | J&63 | v<<18&1835008
	goto b
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	B = K & 63
	w = p & 31
	if !(4294967263 < uint32(p)) {
		f = c + 2
		j = w<<6 | B
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	C = B<<6 | L&63
	if !(4294967280 <= uint32(p)) {
		f = c + 3
		j = C | w<<12
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	f = c + 4
	j = C<<6 | N&63 | w<<18&1835008
	goto d
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	D = O & 63
	x = r & 31
	if !(4294967263 < uint32(r)) {
		s = d + 2
		k = x<<6 | D
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	E = D<<6 | P&63
	if !(4294967280 <= uint32(r)) {
		s = d + 3
		k = E | x<<12
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	s = d + 4
	k = E<<6 | Q&63 | x<<18&1835008
	goto f
o:
	if 25 < uint32(F) {
		h = l
		goto a
	}
	h = base.B2i32(g == 58) | base.B2i32(g == 124)
	goto a
}
