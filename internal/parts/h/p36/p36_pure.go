//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p35"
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
	d = Fn3308(m, l1, W, 1, X, X)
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
	A = 16896318
	B = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aA&64 == B {
		C = B
		goto h
	}
	a9 = Fn9540(m, A)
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
	bb = Fn9530(m, aC, A, aB)
	a = m.M
	C = base.B2i32(bb == 0)
h:
	if C != 0 {
		J = A
		goto e
	}
	D = 16885565
	E = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aD&64 == E {
		F = E
		goto i
	}
	bc = Fn9540(m, D)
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
	be = Fn9530(m, aF, D, aE)
	a = m.M
	F = base.B2i32(be == 0)
i:
	if F != 0 {
		J = D
		goto e
	}
	G = 16891682
	H = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aG&64 == H {
		I = H
		goto j
	}
	bf = Fn9540(m, G)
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
	bh = Fn9530(m, aI, G, aH)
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
	bk = Fn3312(m, bi, bj, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	aK = Fn1701(m, bm, s)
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
	Fn2323(m, s)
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
	e = Fn3310(m, 16938910)
	a = m.M
	if e == x {
		f = x
		goto d
	}
	l = Fn3310(m, 16883931)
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
	Fn2323(m, d)
	a = m.M
	goto a
k:
	ak = 16974030
	al = Fn9540(m, ak)
	a = m.M
	if -1 < al {
		goto E
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, a1, 16876201)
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
	Fn2323(m, d)
	a = m.M
	goto a
l:
	Fn2323(m, e)
	a = m.M
	f = ah
	goto d
D:
	n = Fn4799(m, e)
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
	Fn2323(m, l)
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
	z = Fn2349(m, n, l)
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
	Fn2323(m, n)
	a = m.M
	i = z
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	g = Fn899(m, a5, c+20, 2, 0)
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
	Fn2323(m, d)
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
	Fn2323(m, j)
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
	aw = Fn9547(m, av, 46)
	a = m.M
	if aw != 0 {
		goto J
	}
	ax = av
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	a8 = Fn4454(m, a7, 16825621, c)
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
	Fn2323(m, g)
	a = m.M
	goto a
E:
	r = 0
	am = Fn3308(m, ak, al, 1, r, r)
	a = m.M
	if am == r {
		an = r
		goto L
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = Fn3312(m, a3, am, a2)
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
	Fn2323(m, t)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	bo = Fn4454(m, bn, 16791590, c+16)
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
	Fn2323(m, b)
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
	Fn3245(m, Q)
	a = m.M
	a5 = Fn3325(m, Q, l6, l7)
	a = m.M
	if -1 < a5 {
		goto s
	}
	Fn3249(m, q+12)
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
	a9 = Fn2414(m, 7)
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
	bk = Fn3308(m, ag, af-ag, 0, 16913575, 0)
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
	Fn2323(m, b)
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
	Fn2323(m, aV)
	a = m.M
a:
	m.G0 = d + 32
	return 0
s:
	a6 = Fn3264(m, q+12)
	a = m.M
	b = a6
	goto t
i:
	aw = -1
	E = Fn3381(m, h)
	a = m.M
	if E == 0 {
		n = aw
		goto c
	}
	br = Fn9540(m, E)
	a = m.M
	ax = br + 1
	if l3 < ax {
		goto B
	}
	ay = ax
C:
	s = Fn3391(m, E, ay, 16913575)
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
	Fn2323(m, s)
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
	G = Fn3381(m, h)
	a = m.M
	if G == 0 {
		o = aB
		goto d
	}
	bs = Fn9540(m, G)
	a = m.M
	aC = bs + 1
	if p < aC {
		goto E
	}
	aD = aC
F:
	t = Fn3391(m, G, aD, 16913575)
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
	Fn2323(m, t)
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
	aI = 17009970
	I = 0
	bv = m.G0
	c = bv - aH
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	y = Fn5126(m, aI, I)
	a = m.M
	if y < I {
		e = I
		goto e
	}
	if y != 0 {
		goto G
	}
	e = 19619644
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
	u = Fn2800(m, b, e)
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
	Fn2323(m, e)
	a = m.M
m:
	if u == 0 {
		i = h
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, bz, l1, u)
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
	Fn2323(m, b)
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
	bg = Fn4520(m, be, l2, bf)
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
	ba = Fn9540(m, j)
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
	aa = Fn9532(m, v, 10)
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
	ac = Fn9532(m, f, 10)
	a = m.M
	if ac != 0 {
		ad = ac
		goto P
	}
	bb = Fn9540(m, f)
	a = m.M
	ad = f + bb
P:
	bc = Fn3391(m, f, ad-f, 16913575)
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
	bm = Fn2414(m, 7)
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
	bn = Fn9540(m, l)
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
	ar = Fn9532(m, w, 10)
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
	at = Fn9532(m, g, 10)
	a = m.M
	if at != 0 {
		au = at
		goto ac
	}
	bo = Fn9540(m, g)
	a = m.M
	au = g + bo
ac:
	bp = Fn3391(m, g, au-g, 16913575)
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
		bx = Fn5127(m, c+8, c+4)
		a = m.M
		e = bx
		goto e
	}
	by = Fn5128(m, c+8, c+4, 0, y)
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
	Fn5245(m, 16794901, 17018182)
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
	N = Fn2579(m, 4)
	a = m.M
	if N != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = Fn1228(m, aA)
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
	Fn4467(m, ax, 16891482)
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
	Fn4007(m, i)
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
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = Fn1228(m, bl)
	a = m.M
	h = d
	goto b
j:
	h = 0
	goto b
u:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = Fn1228(m, bj)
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
	Fn2582(m, c)
	a = m.M
	goto j
k:
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if aF != 0 {
		goto e
	}
	X = 0
	aG = Fn66(m, X, 18, l0)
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
	aI = Fn5331(m)
	a = m.M
	aJ = Fn4006(m, aI, 1)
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
	aj = Fn2581(m, c, j<<3)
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
	Fn4467(m, aE, 16891482)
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
	Fn4007(m, k)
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
	z = Fn3775(m, ad, ac, ae, aQ, aP, aT, aU, aV)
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
	aX = Fn4469(m)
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
	a6 = Fn4493(m)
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
	Fn2582(m, c)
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
		a7 = Fn4493(m)
		a = m.M
		d = 0
		goto f
	}
	C = B + 12
	g = Fn5197(m, a5, C)
	a = m.M
	if g != 0 {
		goto L
	}
	a8 = Fn4493(m)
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
	Fn5245(m, 16794901, 17018182)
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
	K = Fn2579(m, 4)
	a = m.M
	if K != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = Fn1228(m, at)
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
	Fn4467(m, aq, 16891482)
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
	Fn4007(m, h)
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
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = Fn1228(m, a0)
	a = m.M
	g = 0
	goto a
q:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = Fn1228(m, aY)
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
	aJ = Fn4493(m)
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
	Fn2582(m, c)
	a = m.M
	g = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ax, 16891482)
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
	Fn4007(m, j)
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
	al = Fn2581(m, c, i<<3)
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
		aK = Fn4493(m)
		a = m.M
		d = 0
		goto c
	}
	z = y + 12
	f = Fn5197(m, aI, z)
	a = m.M
	if f != 0 {
		goto F
	}
	aL = Fn4493(m)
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
func Fn287(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, e, k, N, O, bA, P, Q, R, S, bB, bC, T, l, bD int32
	var bE, bF, r, bG, U, bH, V, W, X, Y, f, n, Z, aa, bI, ab int32
	var ac, ad, ae, bJ, bK, af, bL, ag, ah, bM, bN, g, bO, o, bP, bQ int32
	var bR, bS, ai, aj, ak, bT, bU, al, s, am, bV, bW, bX, t, bY, bZ int32
	var b0, b1, b2, b3, u, an, b4, b5, b6, v, b7, b8, c, ao, b9, ca int32
	var ap, w, aq, cb, ar, as, cc, cd, ce, x, cf, at, cg, au, av, ch int32
	var aw, ci, ax, cj, ay, az, ck, aA, cl, aB, y, cm, h, p, aC, aD int32
	var cn, aE, aF, aG, aH, co, cp, aI, z, cq, cr, cs, A, ct, aJ, cu int32
	var aK, aL, aM, aN, cv, cw, cx, i, cy, aO, cz, cA, B, cB, aP, cC int32
	var cD, cE, cF, aQ, q, cG, aR, C, aS, cH, cI, cJ, D, cK, cL, cM int32
	var cN, aT, b, aU, cO, aV, aW, cP, cQ, cR, E, cS, aX, cT, aY, aZ int32
	var a0, cU, cV, a1, cW, a2, cX, F, a3, a4, a5, a6, cY, a7, cZ, a8 int32
	var c0, a9, c1, ba, c2, c3, c4, G, c5, bb, c6, bc, bd, be, c7, c8 int32
	var c9, H, da, bf, db, bg, d, dc, bh, bi, dd, de, df, I, dg, bj int32
	var dh, bk, bl, bm, di, dj, bn, bo, dk, bp, dl, J, bq, br, bs, bt int32
	var dm, bu, dn, bv, do, bw, bx, dp, j, dq, by, bz int32
	_, _ = cY, dm
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto w
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		j = 0
		goto d
	}
	T = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != bD {
		r = l
		goto x
	}
	bE = Fn64(m, l0)
	a = m.M
	if bE < 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bF
x:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(bG+r<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if bH != 7 {
		V = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	V = U
z:
	W = V
A:
	if W == 0 {
		goto e
	}
	X = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	if Y == 4000 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto B
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bB, 16891482)
	a = m.M
	goto l
w:
	k = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(e+788)))
	O = 8192
	if uint32(N+O) < uint32(k) {
		S = 0
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if bA != 0 {
		Q = 1
		R = N
		goto D
	}
	Fn4007(m, e)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e+788)))
	Q = base.B2i32(uint32(k) <= uint32(P+O))
	R = P
D:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(k))
C:
	m.G0 = k
	if S == 0 {
		goto l
	}
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bz + -1
	return by
d:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	by = j
	bz = dq
	goto n
o:
	j = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(T))) = l
	aA = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cl == aA {
		j = aA
		goto d
	}
	aB = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(aB)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm != 0 {
		by = 0
		bz = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = y + 1
	if y == 4000 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != 0 {
		goto E
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = 0
	goto A
q:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK != 0 {
		goto f
	}
	af = l0 + 8
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto F
	}
	bM = Fn5331(m)
	a = m.M
	bN = Fn4006(m, bM, 1)
	a = m.M
	if bN == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	g = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bO != 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != bP {
		goto r
	}
	bQ = Fn64(m, l0)
	a = m.M
	if -1 < bQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	c = 0
a:
	ao = l0 + 88
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = b9 + -1
	if c != 0 {
		w = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca != 0 {
		goto f
	}
	ap = Fn171(m, l0)
	a = m.M
	if ap == 0 {
		goto f
	}
	w = ap
I:
	aq = l0 + 88
	cb = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cb + -1
	ar = 8
	as = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != cc {
		x = as
		goto J
	}
	cd = Fn64(m, l0)
	a = m.M
	if cd < 0 {
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = ce
J:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(cf+x<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(at)))
	if cg != ar {
		au = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	au = at
L:
	av = au
M:
	if av == 0 {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ch == 0 {
		j = w
		goto d
	}
	aw = 0
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = *(*int32)(unsafe.Add(a, uint32(ci+88)))
	if ax == aw {
		ay = aw
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = cj
N:
	if ay == 0 {
		j = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bJ, 16891482)
	a = m.M
	goto q
B:
	n = m.G0
	Z = *(*int32)(unsafe.Add(a, uint32(f+788)))
	aa = 8192
	if uint32(Z+aa) < uint32(n) {
		ae = 0
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if bI != 0 {
		ac = 1
		ad = Z
		goto P
	}
	Fn4007(m, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f+788)))
	ac = base.B2i32(uint32(n) <= uint32(ab+aa))
	ad = ab
P:
	ae = ac & base.B2i32(uint32(ad+-16384) <= uint32(n))
O:
	m.G0 = n
	if ae == 0 {
		goto q
	}
	goto m
f:
	az = l0 + 88
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ck + -1
	goto e
r:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bS+o<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	bT = Fn70(m, l0, 588)
	a = m.M
	if bT == 0 {
		goto h
	}
	bU = Fn70(m, l0, 650)
	a = m.M
	if bU == 0 {
		goto h
	}
	al = Fn165(m, l0)
	a = m.M
	if al == 0 {
		goto h
	}
	s = Fn76(m, l0)
	a = m.M
	if s == 0 {
		c = g
		goto a
	}
	am = 20
	bV = *(*int32)(unsafe.Add(a, uint32(s+am)))
	bW = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+am)))
	t = Fn3784(m, al, ak, aj, bV, bW, bX)
	a = m.M
	if t == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bY == 0 {
		c = t
		goto a
	}
Q:
	bZ = Fn4469(m)
	a = m.M
	if bZ == 0 {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
H:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR != 0 {
		c = g
		goto a
	}
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		c = g
		goto a
	}
	b1 = Fn70(m, l0, 588)
	a = m.M
	if b1 == 0 {
		goto s
	}
	b2 = Fn192(m, l0)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto s
	}
	u = Fn76(m, l0)
	a = m.M
	if u == 0 {
		c = g
		goto a
	}
	an = 20
	b4 = *(*int32)(unsafe.Add(a, uint32(u+an)))
	b5 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	v = Fn3783(m, b2, ak, aj, b4, b5, b6)
	a = m.M
	if v == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		c = v
		goto a
	}
R:
	b8 = Fn4469(m)
	a = m.M
	if b8 == 0 {
		c = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = 0
	goto M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cp != 0 {
		goto b
	}
	aI = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != cq {
		A = z
		goto S
	}
	cr = Fn64(m, l0)
	a = m.M
	if cr < 0 {
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = cs
S:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ct+A<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cu != 7 {
		aK = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aK = aJ
U:
	aL = aK
V:
	if aL == 0 {
		goto i
	}
	aM = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + 1
	if aN == 4000 {
		goto W
	}
	cv = Fn5331(m)
	a = m.M
	cw = Fn4006(m, cv, 1)
	a = m.M
	if cw == 0 {
		goto X
	}
W:
	Fn95(m, l0)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cx != 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != cy {
		B = 0
		goto Y
	}
	aO = 0
	cz = Fn64(m, l0)
	a = m.M
	if cz < aO {
		goto Z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	B = cA
Y:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(cB+i<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cE == 0 {
		aQ = B
		goto aa
	}
	if B != 0 {
		goto j
	}
	Fn257(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aQ = cF
aa:
	q = 0
	if aQ != 0 {
		b = q
		goto c
	}
	cG = Fn70(m, l0, 16)
	a = m.M
	if cG == 0 {
		goto u
	}
	aR = Fn165(m, l0)
	a = m.M
	if aR == 0 {
		goto u
	}
	C = Fn76(m, l0)
	a = m.M
	if C == 0 {
		b = q
		goto c
	}
	aS = 20
	cH = *(*int32)(unsafe.Add(a, uint32(C+aS)))
	cI = *(*int32)(unsafe.Add(a, uint32(C+24)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	D = Fn3794(m, aR, 1, cD, cC, cH, cI, cJ)
	a = m.M
	if D == 0 {
		goto ab
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cK == 0 {
		b = D
		goto c
	}
ab:
	cL = Fn4469(m)
	a = m.M
	if cL == 0 {
		b = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	b = 0
c:
	aU = l0 + 88
	cO = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cO + -1
	if b == 0 {
		goto i
	}
	aV = 8
	aW = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aW != cP {
		E = aW
		goto ac
	}
	cQ = Fn64(m, l0)
	a = m.M
	if cQ < 0 {
		goto ad
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = cR
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(cS+E<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cT != aV {
		aY = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	aY = aX
ae:
	aZ = aY
af:
	if aZ == 0 {
		goto i
	}
	a0 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[8]))
	cV = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	cX = m.G0
	F = cX - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a0
	a3 = -5
	if a1 == a3 {
		goto ag
	}
	a4 = a1 + 1
ah:
	a5 = -5
	if a2 == a5 {
		goto ai
	}
	a6 = a2 + 1
aj:
	cY = Fn89(m, l0, cU, cV, a4, cW, a6, 16892690, a0)
	a = m.M
	m.G0 = F + 16
	a7 = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if a8 == a7 {
		a9 = a7
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	a9 = c0
ak:
	if a9 != 0 {
		goto v
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bx = l0 + 88
	dp = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dp + -1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, co, 16891482)
	a = m.M
	goto t
E:
	p = m.G0
	aC = *(*int32)(unsafe.Add(a, uint32(h+788)))
	aD = 8192
	if uint32(aC+aD) < uint32(p) {
		aH = 0
		goto al
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if cn != 0 {
		aF = 1
		aG = aC
		goto am
	}
	Fn4007(m, h)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h+788)))
	aF = base.B2i32(uint32(p) <= uint32(aE+aD))
	aG = aE
am:
	aH = aF & base.B2i32(uint32(aG+-16384) <= uint32(p))
al:
	m.G0 = p
	if aH == 0 {
		goto t
	}
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(aI))) = z
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c1 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != c2 {
		G = ba
		goto an
	}
	c3 = Fn64(m, l0)
	a = m.M
	if c3 < 0 {
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = c4
an:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(c5+G<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c6 != 7 {
		bc = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	bc = bb
ap:
	bd = bc
aq:
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if be != c7 {
		H = be
		goto ar
	}
	c8 = Fn64(m, l0)
	a = m.M
	if c8 < 0 {
		goto as
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = c9
ar:
	da = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(da+H<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bf)))
	if db != 35 {
		bg = 0
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	bg = bf
at:
	d = bg
au:
	if d == 0 {
		goto b
	}
	dc = Fn165(m, l0)
	a = m.M
	if dc == 0 {
		goto b
	}
	bh = 8
	bi = *(*int32)(unsafe.Add(a, uint32(l0+bh)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bi != dd {
		I = bi
		goto av
	}
	de = Fn64(m, l0)
	a = m.M
	if de < 0 {
		goto aw
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = df
av:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(dg+I<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dh != bh {
		bk = 0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	bk = bj
ax:
	bl = bk
ay:
	if bl == 0 {
		goto b
	}
	bm = 0
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	dj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bn = 16
	bo = *(*int32)(unsafe.Add(a, uint32(d+bn)))
	dk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bp = *(*int32)(unsafe.Add(a, uint32(d+24)))
	dl = m.G0
	J = dl - bn
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bm
	bq = -5
	if bo == bq {
		goto az
	}
	br = bo + 1
aA:
	bs = -5
	if bp == bs {
		goto aB
	}
	bt = bp + 1
aC:
	dm = Fn89(m, l0, di, dj, br, dk, bt, 16892759, bm)
	a = m.M
	m.G0 = J + 16
	bu = 0
	dn = *(*int32)(unsafe.Add(a, _consts[4]))
	bv = *(*int32)(unsafe.Add(a, uint32(dn+88)))
	if bv == bu {
		bw = bu
		goto aD
	}
	do = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = do
aD:
	if bw == 0 {
		goto b
	}
	goto v
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto V
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = aO
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cM = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cM == 0 {
		b = q
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cN != 0 {
		b = q
		goto c
	}
	aT = Fn258(m, l0)
	a = m.M
	if aT != 0 {
		b = aT
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = 0
	goto af
ag:
	a4 = a3
	goto ah
ai:
	a6 = a5
	goto aj
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = 0
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = 0
	goto ay
az:
	br = bq
	goto aA
aB:
	bt = bs
	goto aC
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
	Fn5245(m, 16794901, 17018182)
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
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b6, 16891482)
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
	Fn4007(m, i)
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
	ej = Fn5331(m)
	a = m.M
	ek = Fn4006(m, ej, 1)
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
	eo = Fn4469(m)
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
	ch = Fn5331(m)
	a = m.M
	ci = Fn4006(m, ch, 1)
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
	cG = Fn89(m, l0, cC, cD, aH, cE, aJ, 16887715, aC)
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
	Fn4467(m, ca, 16891482)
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
	Fn4007(m, j)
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
	cP = Fn5331(m)
	a = m.M
	cQ = Fn4006(m, cP, 1)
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
	da = Fn5331(m)
	a = m.M
	db = Fn4006(m, da, 1)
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
	du = Fn89(m, l0, dq, dr, bd, ds, bf, 16842172, a8)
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
	y = Fn3802(m, cq, x, x, cp, co, cr, cs, ct)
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
	cv = Fn4469(m)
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
	dD = Fn5331(m)
	a = m.M
	dE = Fn4006(m, dD, 1)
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
	dY = Fn5331(m)
	a = m.M
	dZ = Fn4006(m, dY, 1)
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
	d8 = Fn89(m, l0, d4, d5, bK, d6, bM, 16842172, bF)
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
	F = Fn3802(m, cY, E, E, cX, cW, cZ, c0, c1)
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
	c3 = Fn4469(m)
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
	K = Fn3802(m, dj, J, J, di, dh, dk, dl, dm)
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
	do = Fn4469(m)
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
	R = Fn3802(m, dM, Q, Q, dL, dK, dN, dO, dP)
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
	dR = Fn4469(m)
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
	eq = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if eq == 0 {
		goto A
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if er == 0 {
		g = X
		goto h
	}
	es = Fn4469(m)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bo, 16891482)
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
	Fn4007(m, e)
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
	cC = Fn5331(m)
	a = m.M
	cD = Fn4006(m, cC, 1)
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
	bJ = Fn89(m, l0, bF, bG, af, bH, ah, 16887715, aa)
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
	Fn4467(m, bs, 16891482)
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
	Fn4007(m, f)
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
	b2 = Fn89(m, l0, bY, bZ, az, b0, aB, 16842172, au)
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
	ch = Fn5331(m)
	a = m.M
	ci = Fn4006(m, ch, 1)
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
	cr = Fn89(m, l0, cn, co, a0, cp, a2, 16842172, aV)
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
	cN = Fn68(m, 1, 5, l0, 8)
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
	cP = Fn4469(m)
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
	cJ = Fn4469(m)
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
	b4 = Fn9480(m, b3)
	a = m.M
	Fn5228(m, b4, 1, 16849211, 16846863, -1)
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
	Fn485(m, l0, 16816814, bc, bc, ba)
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
	Fn485(m, l0, 16816814, bC, bC, bA)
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
	cj = Fn9480(m, ci)
	a = m.M
	Fn5228(m, cj, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn525(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, k, x, bm, l, bn, ae, y, bo, af, bp, z, A, B, ag, ah int32
	var bq, ai, aj, br, f, ak, al, am, an, ao, g, ap, aq, bs, n, ar int32
	var bt, bu, bv, C, D, as, at, E, au, av, bw, aw, ax, ay, bx, by int32
	var F, G, H, az, aA, bz, aB, aC, o, bA, I, i, aD, aE, aF, J int32
	var K, L, aG, aH, bB, aI, aJ, N, O, aK, P, Q, aL, bC, aM, aN int32
	var b, d, bD, aO, bE, c, aP, aQ, R, bF, aR, aS, aT, S, aU, j int32
	var e, p, T, aV, q, r, aW, s, bG, bH, aX, aY, bI, aZ, U, bJ int32
	var bK, a0, a1, bL, t, V, W, a2, a3, X, bM, bN, a4, a5, bO, a6 int32
	var a7, a8, u, a9, v, bP, w, bQ, Y, bR, bS, ba, bT, bU, bb, bV int32
	var bW, Z, aa, bc, bd, be, bf, ab, ac, bg, bX, bY, bh, bi, bj, h int32
	var bk, bZ, b0, b1, bl, b2, b3 int32
	_ = b3
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < ad {
		goto g
	}
	k = ad
h:
	x = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bm != 0 {
		b = x
		goto a
	}
	switch l3 + -65 {
	case 0:
		goto i
	default:
		b = x
	case 2:
		goto j
	case 5:
		goto k
	}
a:
	d = b
b:
	if d == 0 {
		goto l
	}
	if k == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, bD, l1, k)
	return 0
g:
	k = l2
	goto h
m:
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	b3 = Fn1228(m, b2)
	a = m.M
	return -1
d:
	return 0
l:
	aO = l0 + 20
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	c = Fn2579(m, bE<<2)
	a = m.M
	if c == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP < 1 {
		goto e
	}
	aQ = aP << 2
	if aQ == 0 {
		goto e
	}
	base.MemoryFill(m, c, int32(0), aQ)
e:
	R = l0 + 12
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	aR = base.I32_div_s(k, bF)
	if aR == 0 {
		goto n
	}
	if l3 == 70 {
		goto o
	}
	aS = 49
p:
	aT = l0 + 20
	S = l1
	aU = aR
q:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	if e < 1 {
		h = j
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if T == 0 {
		goto r
	}
	if e == 1 {
		a2 = j
		a3 = 0
		goto s
	}
	aV = j
	q = T
	r = c
	aW = 0
	s = p
t:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = aV + bG*bH
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if aY < 0 {
		aZ = aX
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = bI + aY
u:
	U = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(r+U)))
	bK = *(*int32)(unsafe.Add(a, uint32(s+U)))
	a0 = aZ + bJ*bK
	a1 = *(*int32)(unsafe.Add(a, uint32(q+U)))
	if a1 < 0 {
		t = a0
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(a0)))
	t = bL + a1
v:
	V = 8
	W = aW + 2
	if e&2147483646 != W {
		aV = t
		q = q + V
		r = r + V
		aW = W
		s = s + V
		goto t
	}
	if e&1 == 0 {
		h = t
		goto c
	}
	a2 = t
	a3 = W
s:
	X = a3 << 2
	bM = *(*int32)(unsafe.Add(a, uint32(c+X)))
	bN = *(*int32)(unsafe.Add(a, uint32(p+X)))
	a4 = a2 + bM*bN
	a5 = *(*int32)(unsafe.Add(a, uint32(T+X)))
	if a5 < 0 {
		h = a4
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	h = bO + a5
c:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if bk == 0 {
		goto w
	}
	base.MemoryCopy(m, h, S, bk)
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	m.T0[aS].(func(*base.Module, int32, int32, int32))(m, b0, c, b1)
	a = m.M
	bl = aU + -1
	if bl != 0 {
		S = S + bZ
		aU = bl
		goto q
	}
n:
	Fn2582(m, c)
	a = m.M
	goto d
i:
	o = 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bA == 0 {
		b = o
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if I == 0 {
		b = o
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i+-1 < 0 {
		b = o
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aE = i<<2 + -4
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = aF
	K = aD + aE
	L = I + aE
	aG = i
x:
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if aH < 2 {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if bB != J {
		goto z
	}
y:
	aI = -4
	aJ = aG + -1
	if 0 < aJ {
		J = aH * J
		K = K + aI
		L = L + aI
		aG = aJ
		goto x
	}
	b = o
	goto a
k:
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if br != 0 {
		goto A
	}
	d = 1
	goto b
j:
	l = 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bn == 0 {
		b = l
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ae == 0 {
		b = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if y+-1 < 0 {
		b = l
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	af = y<<2 + -4
	bp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = bp
	A = bo + af
	B = ae + af
	ag = y
B:
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if ah < 2 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if bq != z {
		d = 0
		goto b
	}
C:
	ai = -4
	aj = ag + -1
	if 0 < aj {
		z = ah * z
		A = A + ai
		B = B + ai
		ag = aj
		goto B
	}
	b = l
	goto a
A:
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ak != 0 {
		goto D
	}
	if f < 2 {
		b = 1
		goto a
	}
	al = f & 3
	am = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	an = 0
	if uint32(f) < 4 {
		as = an
		at = an
		goto E
	}
	ao = 0
	g = am
	ap = ao
	aq = ao
F:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	n = 1
	ar = 4
	bt = *(*int32)(unsafe.Add(a, uint32(g+ar)))
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(g+12)))
	C = ap + base.B2i32(n < bs) + base.B2i32(n < bt) + base.B2i32(n < bu) + base.B2i32(n < bv)
	D = aq + ar
	if f&2147483644 != D {
		g = g + 16
		ap = C
		aq = D
		goto F
	}
	if al == 0 {
		ay = C
		goto G
	}
	as = C
	at = D
E:
	E = am + at<<2
	au = al
	av = as
H:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	aw = av + base.B2i32(1 < bw)
	ax = au + -1
	if ax != 0 {
		E = E + 4
		au = ax
		av = aw
		goto H
	}
	ay = aw
G:
	d = base.B2i32(ay < 2)
	goto b
D:
	if !(1 <= f) {
		d = 1
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = by
	G = bx
	H = ak
	az = f
I:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if aA < 2 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if bz != F {
		b = x
		goto a
	}
J:
	aB = 4
	aC = az + -1
	if aC != 0 {
		F = aA * F
		G = G + aB
		H = H + aB
		az = aC
		goto I
	}
	d = 1
	goto b
z:
	N = 1
	if i < N {
		b = N
		goto a
	}
	O = I
	aK = i
	P = aD
	Q = aF
K:
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if aL < 2 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if bC == Q {
		goto f
	}
	d = 0
	goto b
L:
	b = N
	goto a
f:
	aM = 4
	aN = aK + -1
	if aN != 0 {
		O = O + aM
		aK = aN
		P = P + aM
		Q = aL * Q
		goto K
	}
	goto L
o:
	aS = 48
	goto p
r:
	a6 = e & 3
	if uint32(e) < 4 {
		bc = j
		bd = 0
		goto M
	}
	a7 = 0
	a8 = j
	u = a7
	a9 = a7
N:
	v = c + u
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	w = p + u
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = 4
	bR = *(*int32)(unsafe.Add(a, uint32(v+Y)))
	bS = *(*int32)(unsafe.Add(a, uint32(w+Y)))
	ba = 8
	bT = *(*int32)(unsafe.Add(a, uint32(v+ba)))
	bU = *(*int32)(unsafe.Add(a, uint32(w+ba)))
	bb = 12
	bV = *(*int32)(unsafe.Add(a, uint32(v+bb)))
	bW = *(*int32)(unsafe.Add(a, uint32(w+bb)))
	Z = a8 + bP*bQ + bR*bS + bT*bU + bV*bW
	aa = a9 + Y
	if e&2147483644 != aa {
		a8 = Z
		u = u + 16
		a9 = aa
		goto N
	}
	if a6 == 0 {
		h = Z
		goto c
	}
	bc = Z
	bd = aa
M:
	be = bd << 2
	bf = bc
	ab = p + be
	ac = c + be
	bg = a6
O:
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	bh = bf + bX*bY
	bi = 4
	bj = bg + -1
	if bj != 0 {
		bf = bh
		ab = ab + bi
		ac = ac + bi
		bg = bj
		goto O
	}
	h = bh
	goto c
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aX = Fn4454(m, aW, 17023699, e)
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
	Fn519(m, e+16)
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
	l = Fn509(m, l2)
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
	Fn4467(m, a6, 17018645)
	a = m.M
	r = -2
	goto c
F:
	if uint32(n) < 256 {
		goto H
	}
	goto l
E:
	W = Fn1792(m, l)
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
	a2 = Fn4470(m, Z, a1)
	a = m.M
	if a2 == a0 {
		goto h
	}
	Fn4460(m, X)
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
	Fn2323(m, l)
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
	a7 = Fn524(m, l2, e+16, J)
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
	ay = Fn653(m, l0+i, b, t, j, -1, 2)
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
	av = Fn653(m, l0+i, b, t, j, -1, 1)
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
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	am = Fn4626(m, 16841078, l2, 1, 2)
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
	e = Fn509(m, an)
	a = m.M
	if e == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, e)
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
	aA = Fn4454(m, az, 16916948, i+16)
	a = m.M
	b = ay
	goto a
m:
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aq, 16928100)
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
	Fn4467(m, au, 16800745)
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
	Fn4467(m, aO, 16883941)
	a = m.M
	b = aN
	goto a
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	A = aM
	goto b
q:
	if p == 19573120 {
		z = o
		goto w
	}
	T = 19573120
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
	aE = Fn4454(m, aD, 16916354, i)
	a = m.M
	b = aC
	goto a
A:
	aH = m.G0
	f = aH - 16
	m.G0 = f
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if y != 19619644 {
		goto C
	}
	aa = 16896318
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16983446
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16841078
	aL = Fn4454(m, aI, 16823403, f)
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
	aW = Fn709(m, l0, ak, C-ak, base.I32_extend8_s(A))
	a = m.M
	b = aW
	goto a
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2328(m, 19573120)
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
	Fn4467(m, aQ, 16883995)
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
	Fn2323(m, c)
	a = m.M
	b = q
	goto a
H:
	if d == 0 {
		h = 19690960
		goto e
	}
	if !(uint32(d) < 2147483631) {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, aS, 16905618)
		a = m.M
		h = aR
		goto e
	}
	g = Fn2589(m, d+17)
	a = m.M
	if g == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ac + 1
K:
	Fn2386(m, g)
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
	ad = Fn4493(m)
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
func Fn806(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn505(m, l1, 64)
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
	Fn4467(m, aL, 16984571)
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
	Fn4467(m, aN, 16984571)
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
	W = Fn592(m, l0)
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
	f = Fn509(m, i)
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
	Fn2323(m, i)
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
	Fn2323(m, u)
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
	S = Fn770(m, 0, e)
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
	R = Fn2579(m, 272)
	a = m.M
	if R != 0 {
		c = R
		goto C
	}
	aR = Fn4493(m)
	a = m.M
	goto n
E:
	Fn2582(m, c)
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
	bl = Fn776(m, b, aC-L)
	a = m.M
	return bl
H:
	aC = aA
	goto j
x:
	Z = Fn1792(m, f)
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
	a0 = Fn4470(m, ac, aZ)
	a = m.M
	if a0 == aY {
		goto g
	}
	Fn4460(m, aa)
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
	Fn2323(m, f)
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
	Fn4467(m, a7, 16984571)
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
	aB = Fn592(m, l0)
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
	Fn4467(m, a4, 17018614)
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
	bb = Fn673(m, s, k)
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
	G = Fn670(m, 0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	if G != 0 {
		goto Z
	}
	h = -1
	goto a
X:
	bc = Fn816(m, r, k)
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
	H = Fn770(m, 0, k)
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
	Fn2582(m, b)
	a = m.M
	N = bm
	goto e
}
func Fn837(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn509(m, l1)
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
	Fn4467(m, bv, 16906358)
	a = m.M
	d = bu
a:
	m.G0 = c + 16
	return d
w:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O+16))))
	d = bw<<4 + 19674560
	goto a
i:
	if y != 19636064 {
		goto x
	}
	aa = c + 12
	ab = c + 8
	s = c + 4
	ac = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ac != 19619644 {
		goto y
	}
	B = 1
z:
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	ad = B
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ae != 19619644 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ad >> 31 & 2147483647
C:
	af = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if af != 19619644 {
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
	R = Fn1792(m, j)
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
	aN = Fn4470(m, T, aM)
	a = m.M
	if aN == aL {
		goto c
	}
	Fn4460(m, z)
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
	Fn2323(m, j)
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
	aR = Fn4459(m, z, Q, 16846570, r)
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
	bt = Fn4454(m, bs, 16825151, c)
	a = m.M
	d = br
	goto a
n:
	C = ag
	goto j
y:
	aV = Fn4095(m, ac, s)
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
	Fn4467(m, aW, 16851345)
	a = m.M
	C = -1
	goto j
o:
	ag = -1
	goto n
B:
	aX = Fn4095(m, ae, aa)
	a = m.M
	if aX == 0 {
		goto o
	}
	goto C
D:
	aZ = Fn4095(m, af, ab)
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
	if a4 != 19575216 {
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
	Fn4467(m, bc, 16883995)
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
	Fn4467(m, a6, 16883995)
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
		n = a7*24 + 19690980
		goto b
	}
Y:
	if b == 0 {
		n = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		a8 = 0
		a9 = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, a9, 16905618)
		a = m.M
		n = a8
		goto b
	}
	g = Fn2589(m, b+17)
	a = m.M
	if g == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = an + 1
aa:
	Fn2386(m, g)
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
	ao = Fn4493(m)
	a = m.M
	if ao != 0 {
		p = ao
		goto ab
	}
	H = 0
	goto h
S:
	if b == 0 {
		i = 19690960
		goto g
	}
	if !(uint32(b) < 2147483631) {
		bd = 0
		be = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, be, 16905618)
		a = m.M
		i = bd
		goto g
	}
	h = Fn2589(m, b+17)
	a = m.M
	if h == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ap + 1
ad:
	Fn2386(m, h)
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
	aq = Fn4493(m)
	a = m.M
	if aq != 0 {
		ar = aq
		goto ae
	}
	as = 0
	goto af
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 19731580
	I = f + 8
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = aS
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = aU + -1
	Fn2386(m, f)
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
	Fn4451(m, l0, w)
	a = m.M
	j = 0
a:
	m.G0 = b + 16
	return j
k:
	g = Fn2579(m, (l2+d)<<2+4)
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
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 19731580
	S = i + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = a3 + -1
	Fn2386(m, i)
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
	Fn4451(m, l0, y)
	a = m.M
	j = 0
	goto a
l:
	Fn5245(m, 16779107, 16793574)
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
	c = 19731580
b:
	if c != 0 {
		goto r
	}
	Fn2582(m, g)
	a = m.M
	j = 0
	goto a
o:
	Fn5245(m, 16779107, 16793574)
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
	bh = Fn1938(m, l3, b+12, b+8, b+av, ax)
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
	bk = Fn1938(m, l3, b+12, b+8, b+aD, 0)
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
	l = Fn3310(m, 16814689)
	a = m.M
	if l == u {
		goto c
	}
	Fn4458(m, l0, bl, l)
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
	Fn2323(m, l)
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
	Fn2323(m, H)
	a = m.M
h:
	aK = aH + -1
	if aK != 0 {
		G = G + 4
		aH = aK
		goto z
	}
y:
	Fn2582(m, g)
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
	Fn2323(m, c)
	a = m.M
	j = u
	goto a
q:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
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
	Fn2386(m, o)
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
	ac = Fn4493(m)
	a = m.M
	if ac != 0 {
		k = ac
		goto C
	}
	goto j
i:
	ab = Fn4590(m, 19637168, d)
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
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aK, b, ab, ac, d, j, k, l, n, o, p, q, r, e, f int32
	var g, h, i, H, U, V, ad, R, J, I, W, ae, af, K, L, N int32
	var O, P, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, ar, as, at, X int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, Y, aL, Z, aa, aM int32
	var aN, aO, aP, aF, aQ, aG, aR, aS, S, aT, aU, Q, aH, aI, T int32
	var aJ int64
	c = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if ac < 1 {
		as = c
		at = c
		X = c
		au = c
		av = c
		aw = c
		ax = c
		ay = c
		az = c
		aA = c
		aB = c
		aC = c
		aD = c
		aE = c
		Y = c
		goto f
	}
	d = 0
	j = d
	k = d
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	e = d
	f = d
	g = d
	h = d
	i = d
	H = d
	U = d
	V = ab + 16
	ad = ac
g:
	R = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if -1 < R {
		goto h
	}
	s = j
	t = k
	u = l + 1
	v = n
	w = o
	x = p
	y = q
	z = r
	A = e
	B = f
	C = g
	D = h
	E = i
	F = H
	G = U
a:
	ar = ad + -1
	if ar != 0 {
		j = s
		k = t
		l = u
		n = v
		o = w
		p = x
		q = y
		r = z
		e = A
		f = B
		g = C
		h = D
		i = E
		H = F
		U = G
		V = V + 1
		ad = ar
		goto g
	}
	as = s
	at = t
	X = u
	au = v
	av = w
	aw = x
	ax = y
	ay = z
	az = A
	aA = B
	aB = C
	aC = D
	aD = E
	aE = F
	Y = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	aL = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + (Y + X)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	aM = Fn1010(m, l0, l1, b+4, l2, aa, l3, l4)
	a = m.M
	if aM < aa {
		T = -1
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+124)))
	if aN == 0 {
		goto i
	}
	S = 16925294
c:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = Fn3310(m, S)
	a = m.M
	if Q == aT {
		goto d
	}
	Fn4458(m, l0, aU, Q)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	if aI != 0 {
		goto d
	}
	Fn2323(m, Q)
	a = m.M
d:
	T = -1
b:
	m.G0 = b + 96
	return T
h:
	J = U + 1
	I = R & 255
	if I&14 == 0 {
		goto j
	}
	W = I & 2
	if I&8 == 0 {
		goto k
	}
	if W != 0 {
		goto l
	}
	ae = f
m:
	if W != 0 {
		goto n
	}
	af = 1
o:
	K = af
	L = ae
	N = g
	O = h
	P = i
e:
	ag = H + 1
	if uint32(R) < 64 {
		s = j
		t = k
		u = l
		v = n
		w = o
		x = p
		y = q
		z = r
		A = K
		B = L
		C = N
		D = O
		E = P
		F = ag
		G = J
		goto a
	}
	ah = 1
	s = j
	t = k
	u = l
	v = n
	w = o
	x = p + ah
	y = q + ah
	z = r
	A = K
	B = L
	C = N
	D = O
	E = P
	F = ag
	G = J
	goto a
j:
	if uint32(R) < 64 {
		goto p
	}
	ai = 1
	aj = o + ai
	ak = q + ai
	if I&16 == 0 {
		s = j
		t = k
		u = l
		v = n
		w = aj
		x = p
		y = ak
		z = r
		A = e
		B = f
		C = g
		D = h
		E = i
		F = H
		G = J
		goto a
	}
	am = j
	an = k + 1
	ao = aj
	ap = ak
	aq = r
q:
	s = am
	t = an
	u = l
	v = n + 1
	w = ao
	x = p
	y = ap
	z = aq
	A = e
	B = f
	C = g
	D = h
	E = i
	F = H
	G = J
	goto a
k:
	if W == 0 {
		goto r
	}
	if I&4 == 0 {
		goto s
	}
	K = e
	L = f
	N = g
	O = h + 1
	P = i
	goto e
l:
	ae = 1
	goto m
n:
	af = e
	goto o
r:
	K = e
	L = f
	N = g + 1
	O = h
	P = i
	goto e
s:
	K = e
	L = f
	N = g
	O = h
	P = i + 1
	goto e
p:
	al = r + 1
	if I&16 == 0 {
		s = j
		t = k
		u = l
		v = n
		w = o
		x = p
		y = q
		z = al
		A = e
		B = f
		C = g
		D = h
		E = i
		F = H
		G = J
		goto a
	}
	am = j + 1
	an = k
	ao = o
	ap = q
	aq = al
	goto q
i:
	if l4 == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO + 1
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if !(aP <= 0) {
		S = 16925058
		goto c
	}
	aF = 16924788
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < aQ {
		S = aF
		goto c
	}
	aG = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR < 1 {
		T = aG
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS < 1 {
		T = aG
		goto b
	}
	S = aF
	goto c
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2323(m, d)
	a = m.M
b:
	x = 19731580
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
	ac = Fn4610(m, 19731596, ab, l2, 0, 16838668, 19586656, e+12)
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
	Fn4503(m, 16938006, 1435)
	a = m.M
	y = 0
	goto o
g:
	Fn2323(m, U)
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
	Fn2323(m, x)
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
	Fn2323(m, g)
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
	Fn2323(m, i)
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
	Fn2323(m, k)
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
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn4625(m, r, q, l2, l, 19607216, 1, 4, l, l, c+16)
	a = m.M
	if w == l {
		g = l
		goto a
	}
	n = w
i:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	x = 19619644
	y = v + q
	z = y + -1
	if z != 0 {
		goto j
	}
	A = 19697544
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
	b = Fn4589(m, L, (int32(uint32(u)>>14)&1+base.B2i32(u&24 != H))<<3)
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
	Fn2386(m, b)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aA&4 == 0 {
		goto d
	}
	Fn2054(m, b, l0)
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
	t = 19697544
o:
	e = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if e != 0 {
		goto p
	}
	F = 19619644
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
	if o != 19619644 {
		goto r
	}
	G = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17028783
	*(*int32)(unsafe.Add(a, uint32(f))) = 16861830
	ax = Fn4454(m, au, 16823403, f)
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
	if h != 19619644 {
		goto u
	}
	B = 16896318
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17027812
	*(*int32)(unsafe.Add(a, uint32(d))) = 16861830
	ag = Fn4454(m, ad, 16823403, d)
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
	j = 19697544
	k = h
	goto b
u:
	ae = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	B = af
	goto v
p:
	if e == 19619644 {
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
	al = Fn4454(m, ak, 16951383, c)
	a = m.M
	g = aj
	goto a
e:
	if 2 <= uint32(D) {
		F = e
		goto q
	}
	i = e
	j = 19697544
	k = t
	goto b
w:
	am = Fn3380(m, e, c+44)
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
	Fn4467(m, aq, 17027706)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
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
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2323(m, f)
	a = m.M
b:
	x = u + -1
	if 0 < x {
		n = n + -4
		u = x
		goto h
	}
g:
	Fn2582(m, l)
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
	aa = Fn1228(m, Z)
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
	ad = Fn1228(m, ac)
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
	D = Fn2581(m, ab, h<<2)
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
func Fn1944(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if h == a8 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = ba + -1
	Fn2386(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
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
	b = Fn2579(m, int32(int64(O)+int64(w))+20)
	a = m.M
	if b != 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = Fn1228(m, bj)
	a = m.M
	return 0
s:
	U = 19611248
	V = 0
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	W = *(*int32)(unsafe.Add(a, _consts[27]))
	if I&4 == V {
		Z = W
		goto z
	}
	X = *(*int32)(unsafe.Add(a, _consts[28]))
	bb = *(*int32)(unsafe.Add(a, uint32(X+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(X+12)))
	Y = bb + bc
	Z = W + Y<<2 + (Y+3)&-4 + 4
z:
	e = Fn4589(m, Z, (int32(uint32(I)>>14)&1+base.B2i32(I&24 != V))<<3)
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = U
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = aa + 1
A:
	Fn2386(m, e)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bd&4 == 0 {
		goto p
	}
	Fn2054(m, e, U)
	a = m.M
p:
	if e != 0 {
		d = e
		goto t
	}
	ab = 19614452
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	if J < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = J + -1
	if J != 1 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	ac = int32(1) << (uint(be) % 32)
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if bf == 0 {
		goto B
	}
	if i < 1 {
		goto b
	}
	j = int32(int64(ac) + int64(int32(19614476)))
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
	Fn2323(m, k)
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
	Fn2323(m, l)
	a = m.M
d:
	ai = ad + -1
	if ai != 0 {
		j = j + 8
		ad = ai
		goto C
	}
b:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if bg != 3 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if bh != 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	if 79 < uint32(ap) {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, _consts[30])) = bi
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))) = ab
D:
	return 0
a:
	goto D
B:
	if i < 1 {
		goto b
	}
	n = int32(int64(ac) + int64(int32(19614480)))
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
	Fn2323(m, o)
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
	Fn2323(m, p)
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
	Fn2582(m, ab)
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
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if y == bl {
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25]))) = bn + -1
	Fn2386(m, y)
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
	az = 19611248
	aA = 0
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	if Q&4 == aA {
		aE = aB
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, _consts[28]))
	bo = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = bo + bp
	aE = aB + aD<<2 + (aD+3)&-4 + 4
L:
	f = Fn4589(m, aE, (int32(uint32(Q)>>14)&1+base.B2i32(Q&24 != aA))<<3)
	a = m.M
	if f == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = az
	aF = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < aF {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = aF + 1
M:
	Fn2386(m, f)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bq&4 == 0 {
		goto q
	}
	Fn2054(m, f, az)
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
	Fn2323(m, B)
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
	Fn2323(m, C)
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
	aT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	if 79 < uint32(aT) {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35]))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36]))) = b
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
	Fn2323(m, E)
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
	Fn2323(m, F)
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
	Fn2582(m, b)
	a = m.M
	goto h
}
func Fn2151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, E, aB, aC, aD, k, F, aE, aF, G, w, aG, o, l, aH, d int32
	var q, aI, x, H, aJ, aK, aL, I, J, y, K, aM, aN, h, c, r int32
	var L, aO, s, b, N, O, t, aP, i, z, aQ, aR, aS, P, Q, u int32
	var n, aT, R, S, aU, T, aV, U, V, aW, W, X, Y, aX, aY, j int32
	var Z, aZ, aa, a0, ab, a1, a2, a3, ac, ad, ae, af, A, a4, a5, ag int32
	var ah, a6, a7, ai, aj, ak, g, al, am, a8, a9, ba, B, an, bb, bc int32
	var v, C, ao, ap, bd, aq, D, e, ar, p, as, at, be, au, av, aw int32
	var ax, bf, ay, bg, az, aA int32
	_, _, _, _, _, _, _, _, _ = aJ, aK, aM, aN, aW, aX, a1, a8, ba
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 19614920 {
		goto r
	}
	E = 0
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, 19614920, E, E)
	a = m.M
	c = aC
h:
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aO != 19614920 {
		goto s
	}
	if r != 0 {
		goto t
	}
	return c
r:
	aD = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(F+85))))
	if aE&8 == aD {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(F+28)))
	G = *(*int32)(unsafe.Add(a, uint32(f+aF)))
	if G != 0 {
		goto v
	}
u:
	w = 0
	aG = Fn889(m, k, f, w, w, w)
	a = m.M
	c = aG
	goto h
v:
	o = 0
	l = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, o, o, o)
	a = m.M
	aH = m.G0
	d = aH - 64
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l != 0 {
		goto w
	}
	if q == 0 {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aI != 0 {
		h = 0
		goto b
	}
x:
	x = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	if f == x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	aJ = Fn4459(m, k, H, 16854222, d+16)
	a = m.M
	h = x
b:
	m.G0 = d + 64
	c = h
	goto h
w:
	if q == 0 {
		h = l
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aL == 0 {
		h = l
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	y = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	if f == y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f
	aM = Fn4489(m, k, K, 16794399, d+48)
	a = m.M
	h = y
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	aK = Fn4459(m, k, H, 16854176, d)
	a = m.M
	h = x
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	aN = Fn4489(m, k, K, 16794356, d+32)
	a = m.M
	h = y
	goto b
d:
	return 0
a:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
	goto d
j:
	bg = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4467(m, bg, 16860955)
	a = m.M
	goto a
s:
	if r != 0 {
		goto A
	}
	return c
t:
	s = r
B:
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
C:
	O = 4
	t = *(*int32)(unsafe.Add(a, uint32(s+O)))
	aP = m.G0
	i = aP - 16
	m.G0 = i
	z = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if z == 19614240 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if aQ&536870912 != 0 {
		goto f
	}
	aR = Fn2866(m, z, 19614240)
	a = m.M
	if aR != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	j = 0
c:
	m.G0 = i + 16
	if j != 0 {
		goto D
	}
	Z = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if aa == Z {
		ab = Z
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = a0
E:
	if ab == 0 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[39]))
		a3 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, a3, a2, b)
		a = m.M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
F:
	return c
D:
	ae = Fn1965(m, c, b, j, t)
	a = m.M
	if ae != 0 {
		v = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 1
G:
	A = Fn2125(m, c, b, t)
	a = m.M
	if -1 < A {
		goto H
	}
	a4 = Fn4469(m)
	a = m.M
	if a4 != 0 {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4462(m, a5, b)
	a = m.M
I:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	a9 = Fn4477(m)
	a = m.M
	ba = Fn1971(m, c, b, t)
	a = m.M
	Fn4487(m, a9)
	a = m.M
	C = -1
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	if C != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bd != L {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if aq != 0 {
		s = aq
		goto B
	}
	goto F
f:
	aS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aS != 19646544 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if P != -1 {
		Y = P
		goto m
	}
J:
	Q = Fn2347(m, b)
	a = m.M
	if Q != -1 {
		Y = Q
		goto m
	}
	u = 0
	n = Fn4477(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(n+4)))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if aT == R {
		goto K
	}
	Fn4456(m, n)
	a = m.M
	j = u
	goto c
m:
	aX = Fn1934(m, l0, b, Y, i+12)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aY
	goto c
K:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S != 19614240 {
		goto L
	}
	U = 17017318
	V = R
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	aW = Fn4454(m, V, U, i)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		j = u
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		j = u
		goto c
	}
	Fn2323(m, n)
	a = m.M
	j = u
	goto c
L:
	aU = Fn2866(m, S, 19614240)
	a = m.M
	if aU != 0 {
		goto N
	}
	T = 17017359
O:
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	U = T
	V = aV
	goto M
N:
	T = 17017318
	goto O
e:
	C = v
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g+4))) = t
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = B
	if B != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c+32))) = g
R:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = g
	an = c + 52
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(bc+A<<2))) = g
	v = 0
	goto e
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+A<<2)))
	if a7 == 0 {
		goto S
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		v = ai
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		v = ai
		goto e
	}
	Fn2323(m, b)
	a = m.M
	C = 0
	goto k
S:
	g = Fn2579(m, 16)
	a = m.M
	if g != 0 {
		goto P
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto n
	}
	Fn2323(m, b)
	a = m.M
n:
	a8 = Fn4493(m)
	a = m.M
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = g
	goto R
A:
	D = r
T:
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
U:
	p = Fn506(m, l0, e)
	a = m.M
	if p != 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
o:
	return c
V:
	be = Fn512(m, c, e, p)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto p
	}
	Fn2323(m, p)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	Fn2323(m, e)
	a = m.M
q:
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bf != L {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ay != 0 {
		D = ay
		goto T
	}
	goto o
	goto o
}
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn4625(m, l1, l2, e, l3, 19616480, 1, 2, e, e, s+8)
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
	F = Fn2345(m, ai)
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
	h = 19619644
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if f == ao {
		c = h
		goto a
	}
	L = Fn2347(m, f)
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
	i = Fn2579(m, int32(4)<<(uint(w)%32))
	a = m.M
	if i != 0 {
		goto r
	}
q:
	as = Fn4493(m)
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
	Fn4458(m, aE, aD, f)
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
	Fn4458(m, am, al, f)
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
	z = Fn1934(m, l0, f, L, d+12)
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
	x = Fn1934(m, l0, au, at, d+8)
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
	Fn2582(m, i)
	a = m.M
	k = -1
	goto b
A:
	R = n
	goto B
i:
	V = l0 + 40
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn2582(m, ax)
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
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = Fn4625(m, l1, l2, i, l3, 19617868, 1, 2, i, i, p+8)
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
	if k != 19619644 {
		goto i
	}
	y = 16896318
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17022679
	*(*int32)(unsafe.Add(a, uint32(e))) = 16785811
	ac = Fn4454(m, Z, 16823403, e)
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
	Fn4467(m, ag, 16795957)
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
		Fn4467(m, ai, 16782719)
		a = m.M
		c = ah
		goto a
	}
	if s&10 == 0 {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ak, 16801558)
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
	b = Fn4590(m, 19617476, j*3)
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
	P = 16974846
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
	Fn4467(m, as, 16900755)
	a = m.M
	c = ar
	goto a
p:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ao, 16821091)
	a = m.M
	c = an
	goto a
z:
	n = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(n < 65) {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, au, 16981787)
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
	Fn4467(m, aw, 16973698)
	a = m.M
	c = av
	goto a
y:
	o = 0
	aH = Fn2215(m, b, k)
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
	Fn2323(m, b)
	a = m.M
	c = o
	goto a
A:
	aI = Fn2216(m, b, f, h)
	a = m.M
	if aI <= -1 {
		goto e
	}
	c = b
	goto a
}
func Fn2323(m *base.Module, l0 int32) {
	a := m.M
	var e, f, G, j, H, d, I, k, l, J, g, n, K, o, h, L int32
	var p, N, q, O, r, P, i, s, Q, t, R, S, u, v, b, c int32
	var w, x, T, U, y, z, A, B, C, V, D, W, E, X, Y, F int32
	_, _ = S, Y
	e = m.G0
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(f+84)))
	j = G & 16384
	H = *(*int32)(unsafe.Add(a, uint32(f+24)))
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(d+788)))
	k = (e - I) >> 13
	if 1 < k {
		goto b
	}
	if j == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+164)))
	if l == 0 {
		goto c
	}
	J = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if J != 0 {
		goto c
	}
	i = 0
d:
	s = d + 116
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0+-8))) = i | Q
	m.G0 = e
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if t == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[41]))
	S = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, R)
	a = m.M
e:
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	if k < 4 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+116)))
	if u == 0 {
		goto a
	}
	if j == 0 {
		goto a
	}
	v = d + 116
	b = u
f:
	c = b + -8
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(v))) = w & -2
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+24)))
	if w&1 == x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	C = b + -4
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | V&3
	D = y + 3824
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = c
g:
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	if E == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[41]))
	Y = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, X)
	a = m.M
h:
	m.T0[U].(func(*base.Module, int32))(m, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if F != 0 {
		b = F
		goto f
	}
a:
	m.G0 = e
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+-8)))
	if g == 0 {
		i = 0
		goto d
	}
	n = g + 4
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = -4
	h = l0 + o
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	p = L & o
	*(*int32)(unsafe.Add(a, uint32(n))) = K&3 | p
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	q = N + 3824
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O + -1
	r = 1
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P & r
	i = r
	goto d
}
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = 16853354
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
	av = *(*int32)(unsafe.Add(a, _consts[42]))
	aw = Fn4459(m, d, av, 16832682, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16937903
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1107
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = Fn4459(m, an, ao, 16855515, g)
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
	aD = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[43])))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, aD)
	a = m.M
	if L != 19620436 {
		e = L
		goto a
	}
	aE = 0
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < N {
		f = aE
		goto b
	}
	O = 0
	P = N + -1
	*(*int32)(unsafe.Add(a, _consts[44])) = P
	if P != 0 {
		f = O
		goto b
	}
	Fn2323(m, 19620436)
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
	if R != 19620436 {
		e = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[44])) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, 19620436)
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
	aH = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[43])))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, aH)
	a = m.M
	if V != 19620436 {
		e = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, _consts[44])) = X
	if X != 0 {
		goto c
	}
	Fn2323(m, 19620436)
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
	aM = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[45])))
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
	Fn2323(m, l)
	a = m.M
f:
	h = Fn3324(m, 17025697, c)
	a = m.M
	if h == 0 {
		goto g
	}
	Fn4458(m, d, aN, h)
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
	Fn2323(m, h)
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
	aA = Fn9512(m, C, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, C)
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
	s = base.B2i32(k == 19638760)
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
	ag = 19571624
y:
	i = ag
	goto k
t:
	if l0 == l1 {
		goto z
	}
	Y = 19571608
A:
	i = Y
	goto k
z:
	Y = 19571624
	goto A
x:
	ag = 19571608
	goto y
}
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aW, i, A, B, S, aX, c, T, C, aY, aZ, a0, j, a1, U, V int32
	var W, X, a2, D, Y, Z, aa, k, a3, a4, f, E, ab, F, a5, ac int32
	var a6, a7, w, ad, g, d, a8, x, ae, af, l, ag, ah, ai, n, a9 int32
	var ba, bb, o, bc, aj, ak, al, am, bd, G, an, ao, ap, H, I, aq int32
	var y, be, p, q, ar, bf, b, e, bg, bh, as, bi, at, bj, au, av int32
	var aw, ax, bk, ay, bl, bm, r, J, az, aA, aB, aC, aD, s, K, L int32
	var bn, bo, bp, aE, bq, br, aF, bs, N, z, aG, bt, aH, bu, aI, bv int32
	var bw, O, bx, t, aJ, by, bz, u, bA, bB, aK, aL, aM, aN, bC, P int32
	var Q, aO, bD, aP, bE, aQ, bF, bG, v, bH, aR, aS, aT, aU, bI, R int32
	var h, aV int32
	_ = bx
	aW = m.G0
	i = aW - 16
	m.G0 = i
	if l1 != 0 {
		goto o
	}
	A = 0
	if l4 == A {
		f = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = A
d:
	if 512 < uint32(l2) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+(l2+3)&-4+196)))
	ab = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(ab)))
	if F == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5
	ac = E + 24
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	a7 = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(a7)
	g = F
p:
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l5 == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a8
	if uint32(l2) < uint32(f) {
		goto r
	}
	x = f
s:
	ae = x + -4
	if uint32(x) < uint32(ae) {
		goto t
	}
	af = ae
u:
	ai = af
	n = x
v:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	if a9&2 != 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+32)))
	H = ba
x:
	if l3 == 0 {
		y = n
		goto e
	}
	I = ai & -4
	if uint32(H) <= uint32(I) {
		y = n
		goto e
	}
	aq = H - I
	if aq == 0 {
		p = n
		goto f
	}
	base.MemoryFill(m, g+I, int32(0), aq)
	p = n
f:
	if l1 == 0 {
		goto a
	}
	if p == 0 {
		goto y
	}
	base.MemoryCopy(m, g, l1, p)
y:
	q = (l1 + -4) & -4194304
	if q == 0 {
		goto a
	}
	ar = q + int32(uint32(l1-q)>>15)*60
	bf = *(*int32)(unsafe.Add(a, uint32(ar+128)))
	b = ar - bf
	e = b + 124
	bg = *(*int32)(unsafe.Add(a, uint32(q+120)))
	if bg != 19624704 {
		goto z
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if bh != 0 {
		goto A
	}
	as = b + 144
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	*(*int32)(unsafe.Add(a, uint32(as))) = l1
	at = b + 148
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	au = bj + -1
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(au)
	if au&65535 != 0 {
		goto a
	}
	av = b + 138
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ax = aw & 253
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ax)
	bk = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if aw&1 != 0 {
		s = 74
		goto c
	}
	ay = 73
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if bl&4 != 0 {
		s = ay
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+156)))
	r = bm + 3
	J = int32(uint32(r) >> 2)
	if 19 < uint32(r) {
		goto B
	}
	az = 1
	if 7 < uint32(r) {
		goto C
	}
	aA = az
D:
	s = aA
c:
	K = bk + s*12
	L = K + 712
	bn = *(*int32)(unsafe.Add(a, uint32(K+720)))
	if 32768 < uint32(bn) {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K+716)))
	if bo != e {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if bp != e {
		goto g
	}
	aE = b + 139
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	br = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(br) < 4097 {
		goto E
	}
	aF = 8
F:
	bs = bq&1 | aF
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bs)
	aV = 168
	N = *(*int32)(unsafe.Add(a, uint32(b+aV)))
	z = base.I32_div_s(L-N+-712, int32(12))
	aG = N + aV
	bt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(bt) <= uint32(z) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = z
G:
	aH = N + 172
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(z) <= uint32(bu) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = z
a:
	h = g
b:
	m.G0 = i + 16
	return h
o:
	B = (l1 + -1) & -4194304
	if B == 0 {
		goto H
	}
	S = B + int32(uint32(l1-B)>>15)*60
	aX = *(*int32)(unsafe.Add(a, uint32(S+128)))
	c = S - aX
	T = c + 124
	if T != 0 {
		goto I
	}
H:
	if l4 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
J:
	C = 0
	if l5 == C {
		h = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	h = C
	goto b
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+138))))
	if aY&2 != 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+156)))
	k = aZ
L:
	if l4 == 0 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a3
M:
	if uint32(k) <= uint32(l2+-1) {
		f = k
		goto d
	}
	if uint32(l2) < uint32(int32(uint32(k)>>1)) {
		f = k
		goto d
	}
	if l5 != 0 {
		goto N
	}
	h = l1
	goto b
K:
	a0 = m.G0
	j = a0 - 16
	m.G0 = j
	a1 = *(*int32)(unsafe.Add(a, uint32(c+160)))
	U = l1 - a1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+150))))
	if V == 0 {
		goto O
	}
	W = -1
	D = U & int32(int64(W<<(uint(V)%32))^int64(W))
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c+156)))
	m.G0 = j + 16
	Z = Y - D
	if uint32(Y) < uint32(Z) {
		goto P
	}
	aa = Z
Q:
	k = aa
	goto L
O:
	X = *(*int32)(unsafe.Add(a, uint32(c+156)))
	if X != 0 {
		a2 = base.I32_rem_u_s(U, X)
		D = a2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	Fn2427(m, 21, 17037643, j)
	a = m.M
	D = 0
	goto j
P:
	aa = 0
	goto Q
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a4
	h = l1
	goto b
h:
	w = 0
	ad = Fn2438(m, l0, l2, w, w, i+12)
	a = m.M
	if ad == w {
		h = w
		goto b
	}
	g = ad
	goto p
e:
	if l2 != 0 {
		p = y
		goto f
	}
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(be)
	p = y
	goto f
q:
	if uint32(l2) < uint32(f) {
		goto R
	}
	l = f
S:
	if d == 0 {
		y = l
		goto e
	}
	ag = l + -4
	if uint32(l) < uint32(ag) {
		goto T
	}
	ah = ag
U:
	ai = ah
	n = l
	goto v
r:
	x = l2
	goto s
t:
	af = 0
	goto u
R:
	l = l2
	goto S
T:
	ah = 0
	goto U
w:
	bb = m.G0
	o = bb - 16
	m.G0 = o
	bc = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aj = g - bc
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+26))))
	if ak == 0 {
		goto V
	}
	al = -1
	G = aj & int32(int64(al<<(uint(ak)%32))^int64(al))
k:
	an = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.G0 = o + 16
	ao = an - G
	if uint32(an) < uint32(ao) {
		goto W
	}
	ap = ao
X:
	H = ap
	goto x
V:
	am = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if am != 0 {
		bd = base.I32_rem_u_s(aj, am)
		G = bd
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	Fn2427(m, 21, 17037643, o)
	a = m.M
	G = 0
	goto k
W:
	ap = 0
	goto X
z:
	bG = m.G0
	v = bG - 16
	m.G0 = v
	bH = *(*int32)(unsafe.Add(a, uint32(b+160)))
	aR = l1 - bH
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if aS == 0 {
		goto Y
	}
	aT = -1
	R = aR & int32(int64(aT<<(uint(aS)%32))^int64(aT))
l:
	Fn2434(m, e, q, l1-R, l1)
	a = m.M
	m.G0 = v + 16
	goto a
A:
	bz = m.G0
	u = bz - 16
	m.G0 = u
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if bA&2 == 0 {
		Q = l1
		goto Z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+160)))
	aK = l1 - bB
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if aL == 0 {
		goto aa
	}
	aM = -1
	P = aK & int32(int64(aM<<(uint(aL)%32))^int64(aM))
m:
	Q = l1 - P
Z:
	aO = b + 144
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	*(*int32)(unsafe.Add(a, uint32(aO))) = Q
	aP = b + 148
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	aQ = bE + -1
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aQ)
	if aQ&65535 != 0 {
		goto ab
	}
	Fn2432(m, e)
	a = m.M
n:
	m.G0 = u + 16
	goto a
B:
	if 32771 < uint32(r) {
		s = ay
		goto c
	}
	if uint32(r) < 68 {
		goto ac
	}
	aB = J
ad:
	aC = aB + -1
	aD = base.I32_clz(aC)
	s = int32(uint32(aC)>>(uint(29-aD)%32))&3 - aD<<2 + 121
	goto c
C:
	aA = (J + az) & 14
	goto D
ac:
	aB = (J + 3) & 60
	goto ad
i:
	goto a
g:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(ax)
	aI = b + 168
	bv = *(*int32)(unsafe.Add(a, uint32(aI)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn2485(m, L, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	O = bw + 20
	bx = Fn2486(m, e, O)
	a = m.M
	t = (b + 123) & -4194304
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if aJ != 0 {
		goto ae
	}
	Fn2487(m, t, O)
	a = m.M
	goto a
E:
	aF = 32
	goto F
ae:
	by = *(*int32)(unsafe.Add(a, uint32(t+80)))
	if aJ == by {
		Fn2488(m, t, O)
		a = m.M
		goto a
	}
	Fn2489(m, t, 0)
	a = m.M
	goto i
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if aN != 0 {
		bC = base.I32_rem_u_s(aK, aN)
		P = bC
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	Fn2427(m, 21, 17037643, u)
	a = m.M
	P = 0
	goto m
ab:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if bF&1 == 0 {
		goto n
	}
	Fn2433(m, e)
	a = m.M
	goto n
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if aU != 0 {
		bI = base.I32_rem_u_s(aR, aU)
		R = bI
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	Fn2427(m, 21, 17037643, v)
	a = m.M
	R = 0
	goto l
}
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ah, ai, g, aj, ak, j, al, am, an, C, r, ao, ap, D, k, E int32
	var F, s, G, H, I, J, t, K, L, l, u, aq, ar, v, as, N int32
	var w, O, n, at, P, x, Q, h, au, R, av, aw, ax, ay, az, aA int32
	var aB, S, o, T, y, aC, b, c, U, z, aD, V, aE, aF, W, p int32
	var X, i, Y, e, aG, aH, aI, aJ, aK, f, aL, Z, aM, q, aa, A int32
	var aN, ab, B, ac, ad, aO, d int32
	var ae, af, aP, aQ, aR, aS, ag int64
	_ = an
	ah = 0
	ae = 0
	ai = m.G0
	g = ai - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l6)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l6))) = ae
	aj = *(*int32)(unsafe.Add(a, _consts[46]))
	if aj == 1 {
		goto i
	}
	ak = m.G0
	j = ak - 16
	m.G0 = j
	al = *(*int32)(unsafe.Add(a, _consts[46]))
	if al != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[47]))
	if am != 0 {
		goto k
	}
	Fn2428(m, 19626720)
	a = m.M
k:
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(C+-1) < 2147483646 {
		goto l
	}
	r = 1
m:
	*(*int32)(unsafe.Add(a, _consts[46])) = r
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	Fn2464(m, 17033184, j)
	a = m.M
j:
	m.G0 = j + 16
i:
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	if ao != 0 {
		goto n
	}
	Fn2428(m, 19626940)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, _consts[50]))
	if ap != 0 {
		goto a
	}
	if uint32(l0) < 2097152 {
		goto a
	}
	if 4194304 < uint32(l1) {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	if k == D {
		l = D
		goto c
	}
	if l5 != 0 {
		goto o
	}
	E = 0
p:
	F = 1
	s = E + F
	G = Fn2461(m, s, F, l0, l3, l4, 0, l6)
	a = m.M
	if G != 0 {
		l = G
		goto c
	}
	if k != s {
		E = s
		goto p
	}
	J = 0
q:
	t = J + 1
	K = 0
	L = Fn2461(m, t, K, l0, l3, l4, K, l6)
	a = m.M
	if L != 0 {
		l = L
		goto c
	}
	if k == t {
		goto e
	}
	J = t
	goto q
l:
	r = C
	goto m
b:
	m.G0 = g + 16
	return d
a:
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
	if aL != 0 {
		goto r
	}
	Fn2428(m, 19626740)
	a = m.M
r:
	Z = 0
	aM = *(*int32)(unsafe.Add(a, _consts[53]))
	if aM|l5 == Z {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 48
	d = Z
	goto b
g:
	if u != 0 {
		d = u
		goto b
	}
	if l5 != 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if (ar^-1)&1 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[51]))
	if 128 < uint32(v) {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	if as != 0 {
		goto t
	}
	Fn2428(m, 19626860)
	a = m.M
t:
	N = 0
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	if N < w {
		goto u
	}
	O = N
v:
	if 4194303 < w {
		goto w
	}
	n = O << 10
x:
	if n == 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if at != 0 {
		goto y
	}
	P = n
z:
	x = (P + 4194303) & -4194304
	if uint32(v) < 8 {
		h = x
		goto A
	}
	af = base.I64_extend_i32_u(int32(1)<<(uint(int32(uint32(v)>>3))%32)) * base.I64_extend_i32_u(x)
	if base.I32_wrap_i64(int64(uint64(af)>>32)) != 0 {
		goto B
	}
	Q = base.I32_wrap_i64(af)
C:
	h = Q
A:
	if uint32(h) < uint32(l0) {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	if au != 0 {
		goto D
	}
	Fn2428(m, 19626480)
	a = m.M
D:
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	if R != 2 {
		goto E
	}
	av = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if aw == av {
		o = 1
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[62]))
	if ax != 0 {
		goto F
	}
	Fn2428(m, 19626520)
	a = m.M
F:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[63]))
	o = base.B2i32(az != ay)
h:
	T = 0
	y = g + 12
	aC = m.G0
	b = aC - 112
	m.G0 = b
	if y == T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
G:
	if uint32(h) < 2147483647 {
		goto H
	}
	c = h
I:
	if -1 < c {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn2427(m, 61, 17037106, b)
	a = m.M
	p = 48
f:
	m.G0 = b + 112
	if p != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = 0
	if X < 1 {
		goto K
	}
	Y = X + -1
L:
	e = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[64])))
	if e == 0 {
		f = i
		goto d
	}
	if l4 != 0 {
		goto M
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+65))))
	if aG != 0 {
		f = i
		goto d
	}
M:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH == i {
		goto N
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e+64))))
	if 1&(aI^1) == 0 {
		f = i
		goto d
	}
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if aJ < 1 {
		goto O
	}
	f = i
d:
	if f != 0 {
		d = f
		goto b
	}
	goto a
e:
	u = 0
	goto g
c:
	u = l
	goto g
o:
	if l5 < 1 {
		goto P
	}
	H = l5 + -1
Q:
	if uint32(k) <= uint32(H) {
		goto e
	}
	I = Fn2461(m, l5, 1, l0, l3, l4, l5, l6)
	a = m.M
	if I != 0 {
		l = I
		goto c
	}
	goto e
P:
	H = 132
	goto Q
u:
	O = w
	goto v
w:
	n = 2147483647
	goto x
y:
	P = int32(uint32(n) >> 2)
	goto z
B:
	Q = x
	goto C
E:
	aA = *(*int32)(unsafe.Add(a, _consts[59]))
	if aA != 0 {
		S = R
		goto R
	}
	Fn2428(m, 19626480)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[60]))
	S = aB
R:
	o = base.B2i32(S == 1)
	goto h
J:
	U = 48
	z = Fn2462(m, c, 4194304, o, l4, b+92)
	a = m.M
	if z == 0 {
		p = U
		goto f
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	aE = Fn2474(m, z, c, V, -1, T, b+72, y)
	a = m.M
	if aE != 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aR = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn2455(m, z, c, o, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = int32(uint32(c+1023) >> 10)
	Fn2464(m, 17032617, b+32)
	a = m.M
	p = U
	goto f
H:
	c = (h + 4194303) & -4194304
	goto I
S:
	if V != 0 {
		goto T
	}
	W = 17038680
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(c+1023) >> 10)
	Fn2464(m, 17033447, b+16)
	a = m.M
	p = 0
	goto f
T:
	W = 17007319
	goto U
K:
	Y = 132
	goto L
O:
	aK = Fn2463(m, e, int32(uint32(l0+4194303)>>22), l3, l6)
	a = m.M
	f = aK
	goto d
s:
	if l2 == 0 {
		goto V
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+16)) = q
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l6))) = ag
	if 4194304 < uint32(l2) {
		d = q
		goto b
	}
	if uint32(l0) < uint32(l2) {
		d = q
		goto b
	}
	aa = l1 + -1
	A = aa + l2
	if l1&aa != 0 {
		goto W
	}
	ab = A & (0 - l1)
X:
	B = ab - l2
	if uint32(B^-1) <= uint32(l0) {
		d = q
		goto b
	}
	ac = Fn2462(m, B+l0, l1, l3, l4, l6)
	a = m.M
	if ac != 0 {
		goto Y
	}
	ad = 0
Z:
	d = ad
	goto b
V:
	aO = Fn2462(m, l0, l1, l3, l4, l6)
	a = m.M
	d = aO
	goto b
W:
	aN = base.I32_rem_u_s(A, l1)
	ab = A - aN
	goto X
Y:
	ad = ac + B
	goto Z
}
func Fn2485(m *base.Module, l0 int32, l1 int32) {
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
	b = 17089152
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
func Fn2496(m *base.Module, l0 int32) {
	a := m.M
	var ay, v, b, az, e, aA, w, x, y, aB, aC, aD, aE, z, d, aF int32
	var aG, aH, A, B, g, h, i, f, j, C, D, E, F, c, G, H int32
	var I, J, k, K, L, N, O, l, P, Q, R, S, T, n, U, V int32
	var W, X, Y, o, Z, aa, ab, ac, ad, p, ae, af, ag, ah, ai, q int32
	var aj, ak, al, am, an, r, ao, ap, aq, ar, as, s, t, at, u int32
	var au, av, aw, aI, aJ, aK, aL, aM, ax int64
	_, _ = aD, aF
	ay = m.G0
	v = 16
	b = ay - v
	m.G0 = b
	az = m.G0
	e = az - v
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, _consts[65]))
	w = Fn9195(m, aA, 1, e+8)
	a = m.M
	if w == 0 {
		x = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
		au = *(*int64)(unsafe.Add(a, uint32(e)+8))
		av = 1000000000
		aw = base.I64_div_u_s(au, av)
		*(*int64)(unsafe.Add(a, uint32(b))) = aw
		aI = au - aw*av
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aI)
		y = x
	} else {
		*(*int32)(unsafe.Add(a, _consts[54])) = w
		y = -1
	}
	m.G0 = e + 16
	if y != 0 {
		aD = 0
		aE = m.G0
		z = 16
		d = aE - z
		m.G0 = d
		aF = Fn9177(m, 19551284, d)
		a = m.M
		aK = *(*int64)(unsafe.Add(a, _consts[66]))
		aL = *(*int64)(unsafe.Add(a, uint32(d)))
		aG = *(*int32)(unsafe.Add(a, _consts[67]))
		aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
		m.G0 = d + z
		aM = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(aL-aK), float64(1e+09)), base.F64_convert_i32_s(aG)), base.F64_convert_i32_s(aH))), int64(1000000))
		ax = aM
	} else {
		aJ = *(*int64)(unsafe.Add(a, uint32(b)))
		aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
		aC = base.I32_div_s(aB, int32(1000000))
		ax = aJ*1000 + base.I64_extend_i32_u(aC)
	}
	A = base.I32_wrap_i64(ax)
	B = 991
	g = A ^ B
	h = base.B2i32(A == B)
	i = g
	f = 1
	for {
		if h&1 != 0 {
			j = 17
		} else {
			j = i
		}
		C = 16
		D = (int32(uint32(j)>>(uint(C)%32)) ^ j) * 2146121005
		E = (int32(uint32(D)>>15) ^ D) * -2073254261
		F = 1
		c = int32(uint32(E)>>(uint(C)%32)) ^ E + F
		G = base.B2i32(c == 0)
		H = f + F
		if uint32(f) <= uint32((int32(uint32(g)>>17)^g)&15) {
			h = G
			i = c
			f = H
			continue
		}
		if c == 0 {
			h = G
			i = c
			f = H
			continue
		}
		break
		break
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+132))) = uint8(I)
	J = 0
	base.MemoryFill(m, l0+64, J, int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = J
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = l0
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 7719281312240119090
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3684054920433006693
	k = 16
	K = (int32(uint32(c)>>(uint(k)%32)) ^ c) * 2146121005
	L = (int32(uint32(K)>>15) ^ K) * -2073254261
	N = int32(uint32(L)>>(uint(k)%32)) ^ L
	*(*int32)(unsafe.Add(a, uint32(l0+k))) = N
	O = N + I
	if O != 0 {
		l = O
	} else {
		l = 17
	}
	P = 16
	Q = (int32(uint32(l)>>(uint(P)%32)) ^ l) * 2146121005
	R = (int32(uint32(Q)>>15) ^ Q) * -2073254261
	S = int32(uint32(R)>>(uint(P)%32)) ^ R
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = S
	T = S + 1
	if T != 0 {
		n = T
	} else {
		n = 17
	}
	U = 16
	V = (int32(uint32(n)>>(uint(U)%32)) ^ n) * 2146121005
	W = (int32(uint32(V)>>15) ^ V) * -2073254261
	X = int32(uint32(W)>>(uint(U)%32)) ^ W
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = X
	Y = X + 1
	if Y != 0 {
		o = Y
	} else {
		o = 17
	}
	Z = 16
	aa = (int32(uint32(o)>>(uint(Z)%32)) ^ o) * 2146121005
	ab = (int32(uint32(aa)>>15) ^ aa) * -2073254261
	ac = int32(uint32(ab)>>(uint(Z)%32)) ^ ab
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = ac
	ad = ac + 1
	if ad != 0 {
		p = ad
	} else {
		p = 17
	}
	ae = 16
	af = (int32(uint32(p)>>(uint(ae)%32)) ^ p) * 2146121005
	ag = (int32(uint32(af)>>15) ^ af) * -2073254261
	ah = int32(uint32(ag)>>(uint(ae)%32)) ^ ag
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = ah
	ai = ah + 1
	if ai != 0 {
		q = ai
	} else {
		q = 17
	}
	aj = 16
	ak = (int32(uint32(q)>>(uint(aj)%32)) ^ q) * 2146121005
	al = (int32(uint32(ak)>>15) ^ ak) * -2073254261
	am = int32(uint32(al)>>(uint(aj)%32)) ^ al
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = am
	an = am + 1
	if an != 0 {
		r = an
	} else {
		r = 17
	}
	ao = 16
	ap = (int32(uint32(r)>>(uint(ao)%32)) ^ r) * 2146121005
	aq = (int32(uint32(ap)>>15) ^ ap) * -2073254261
	ar = int32(uint32(aq)>>(uint(ao)%32)) ^ aq
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = ar
	as = ar + 1
	if as != 0 {
		s = as
	} else {
		s = 17
	}
	t = 16
	at = (int32(uint32(s)>>(uint(t)%32)) ^ s) * 2146121005
	u = (int32(uint32(at)>>15) ^ at) * -2073254261
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = int32(uint32(u)>>(uint(t)%32)) ^ u&65535 | u&-65536
	m.G0 = b + t
	return
}
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, au, D, e, E, F, j, h, k, G, H, I, l, n, o, d int32
	var J, c, p, av, b, aw, ax, K, ay, L, N, q, O, P, r, Q int32
	var R, az, S, T, aA, U, V, s, t, u, W, X, Y, Z, aa, v int32
	var ab, ac, ad, ae, f, aB, aC, af, w, i, x, y, ag, ah, ai, aD int32
	var aj, aE, ak, aF, al, am, an, aG, z, ao, aH, A, ap, aq, B, ar int32
	var as, at, g int32
	C = l0 + 20
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	D = l0 + 16
	e = au
c:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = e
	j = E
	h = E & l2
	k = e
	G = l2
	H = 0
h:
	if uint32(j) < uint32(h+9) {
		goto i
	}
	I = 10
j:
	l = F
	n = j
	o = k
	d = H
	J = I
	c = k + h<<3
k:
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av == 0 {
		goto m
	}
l:
	if p != l2 {
		goto n
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == l1 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aw != 19646544 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ax != 19646544 {
		goto b
	}
	K = 8
	ay = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = *(*int32)(unsafe.Add(a, uint32(b+K)))
	if ay != L {
		goto b
	}
	N = 16
	q = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	O = 2
	P = 7
	r = *(*int32)(unsafe.Add(a, uint32(b+N)))
	Q = int32(uint32(r)>>(uint(O)%32)) & P
	if int32(uint32(q)>>(uint(O)%32))&P != Q {
		goto b
	}
	if r&32 == 0 {
		goto o
	}
	if r&64 != 0 {
		goto p
	}
	R = 28
q:
	S = b + R
r:
	if q&32 == 0 {
		goto s
	}
	if q&64 != 0 {
		goto t
	}
	T = 28
u:
	U = l1 + T
v:
	V = Q * L
	s = 0
	if V == s {
		v = s
		goto e
	}
	t = S
	u = U
	W = V
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X != Y {
		goto x
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		t = t + Z
		u = u + Z
		W = aa
		goto w
	}
	v = s
e:
	if v == 0 {
		goto d
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
y:
	ac = Fn2344(m, b, l1, 2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if 0 < ac {
		goto d
	}
	if ac < 0 {
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	if o != f {
		e = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB != b {
		e = f
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	w = f
	i = aC
	x = f
	y = d
A:
	ag = J + -1
	if ag != 0 {
		l = w
		n = i
		o = x
		d = y
		J = ag
		c = c + 8
		goto k
	}
	ah = 5
	ai = int32(uint32(G) >> (uint(ah) % 32))
	F = w
	j = i
	h = i & (ai + h*ah + 1)
	k = x
	G = ai
	H = y
	goto h
a:
	return g
g:
	Fn2323(m, l1)
	a = m.M
	g = at
	goto a
z:
	B = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ar {
		g = B
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	if as != 0 {
		g = B
		goto a
	}
	at = B
	goto g
d:
	A = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ap {
		g = A
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if aq == 0 {
		at = A
		goto g
	}
	g = A
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l2
	ak = l0 + 8
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = 1
	am = aF + al
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	an = l0 + 12
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	z = aG + al
	*(*int32)(unsafe.Add(a, uint32(an))) = z
	if uint32(n*3) <= uint32(am*5) {
		goto C
	}
	return 0
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l2
	aj = l0 + 12
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
	return 0
m:
	if d == 0 {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aD != -1 {
		e = l
		goto c
	}
	goto D
i:
	I = 1
	goto j
n:
	if p == -1 {
		goto E
	}
	af = d
F:
	w = l
	i = n
	x = o
	y = af
	goto A
o:
	az = *(*int32)(unsafe.Add(a, uint32(b+28)))
	S = az
	goto r
p:
	R = 20
	goto q
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	U = aA
	goto v
t:
	T = 20
	goto u
x:
	v = X - Y
	goto e
E:
	af = c
	goto F
C:
	if 50000 < z {
		goto G
	}
	ao = 2
H:
	aH = Fn2658(m, l0, z<<(uint(ao)%32))
	a = m.M
	return aH
G:
	ao = 1
	goto H
}
func Fn2807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, g, k, y, z, ae, af, ag, ah, ai, A, aj, B, b, ak, al int32
	var C, d, am, an, ao, ap, aq, h, i, ar, as, at, l, au, av, D int32
	var E, e, F, G, n, aw, H, o, f, I, J, p, q, r, K, L int32
	var s, N, ax, j, O, P, Q, R, t, u, S, T, v, U, ay, w int32
	var V, W, X, Y, Z, aa, x, ab, az, ac, aA, c int32
	_, _, _ = ai, ak, ao
	ad = m.G0
	g = ad - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != 0 {
		goto b
	}
	if k != 19637168 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
h:
	c = l1
a:
	m.G0 = g + 16
	return c
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if ae&4 == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(k+12)))
		*(*int32)(unsafe.Add(a, uint32(g))) = af
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[2]))
		ai = Fn4454(m, ah, 16900428, g)
		a = m.M
		c = ag
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if A != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aj != 19637168 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B <= 1073741823 {
		goto i
	}
	c = l0
	goto a
c:
	b = A + y
	if b != 0 {
		goto j
	}
	c = 19731580
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + 1
	c = l0
	goto a
j:
	if -1 < b {
		goto k
	}
	ak = 0
	al = m.G0
	C = 16
	d = al - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937735
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = Fn4459(m, am, an, 16855515, d)
	a = m.M
	m.G0 = d + C
d:
	c = 0
	goto a
e:
	I = f + 16
	J = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	if p < 1 {
		Q = p
		goto l
	}
	q = I
	r = l0 + 16
	K = p
	L = 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		j = K
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	j = ax
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	O = 4
	P = L + 1
	if P < j {
		q = q + O
		r = r + O
		K = j
		L = P
		goto m
	}
	Q = j
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if R < 1 {
		goto o
	}
	t = I + Q<<2
	u = l1 + 16
	S = 0
	T = R
p:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		w = T
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = ay
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	V = 4
	W = S + 1
	if W < w {
		t = t + V
		u = u + V
		S = W
		T = w
		goto p
	}
o:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = f + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	ab = f + -4
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | az&3
	ac = X + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	c = f
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	f = o
	goto e
k:
	if 20 < uint32(b) {
		goto r
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aq + b<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if i == ap {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = as + -1
	Fn2386(m, i)
	a = m.M
	o = i
	goto f
s:
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	H = Fn1228(m, aw)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	goto d
g:
	at = 19637168
	if -1 < b {
		goto t
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	n = 0
u:
	if n != 0 {
		o = n
		goto f
	}
	goto d
r:
	if 536870907 < uint32(b) {
		goto s
	}
	goto g
t:
	l = 0
	au = *(*int32)(unsafe.Add(a, _consts[68]))
	av = *(*int32)(unsafe.Add(a, _consts[69]))
	D = 3
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	e = Fn4589(m, (au+av*b+D)&-4, (int32(uint32(E)>>14)&1+base.B2i32(E&24 != l))<<(uint(D)%32))
	a = m.M
	if e == l {
		G = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = at
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = F + 1
w:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	G = e
v:
	n = G
	goto u
}
func Fn2975(m *base.Module, l0 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, _consts[72]))
	if l0 != aK {
		i = 0
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	if r == N {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25]))) = aM + -1
	Fn2386(m, r)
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
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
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
	W = *(*int32)(unsafe.Add(a, _consts[73]))
	if W == aP {
		goto r
	}
	j = W
	s = 19639252
	z = 0
s:
	A = b + 12
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if B == 19614240 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if aR&536870912 != 0 {
		goto d
	}
	aS = Fn2866(m, B, 19614240)
	a = m.M
	if aS != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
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
	d = Fn2328(m, 19573120)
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
	if F == 19614240 {
		goto w
	}
	a3 = Fn2866(m, F, 19614240)
	a = m.M
	if a3 == 0 {
		goto x
	}
w:
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a4, 16789825)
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
	Fn2323(m, w)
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
	base.MemoryFill(m, int32(19946480), int32(255), int32(1045))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	a8 = Fn1938(m, c, b+8, b+4, b, o)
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
	base.MemoryCopy(m, bb*11+19946480, l, h)
C:
	if h == 0 {
		goto D
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aA+2))))
	base.MemoryCopy(m, bc*11+19946480, l, h)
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
	base.MemoryCopy(m, bd*11+19946480, l, h)
f:
	be = Fn1938(m, c, b+8, b+4, b, 0)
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
	O = Fn4588(m, 19611248)
	a = m.M
	if O != 0 {
		e = O
		goto o
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto p
l:
	Fn2323(m, c)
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
	Fn2323(m, x)
	a = m.M
	goto b
d:
	aT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aT != 19646544 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if X != -1 {
		ag = X
		goto m
	}
E:
	Y = Fn2347(m, j)
	a = m.M
	if Y != -1 {
		ag = Y
		goto m
	}
	k = Fn4477(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU == Z {
		goto F
	}
	Fn4456(m, k)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = -1
	goto i
m:
	aY = Fn1934(m, c, j, ag, f+12)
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
	if aa != 19614240 {
		goto H
	}
	ac = 17017318
	ad = Z
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	aX = Fn4454(m, ad, ac, f)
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
	Fn2323(m, k)
	a = m.M
	goto g
H:
	aV = Fn2866(m, aa, 19614240)
	a = m.M
	if aV != 0 {
		goto J
	}
	ab = 17017359
K:
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = ab
	ad = aW
	goto I
J:
	ab = 17017318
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
	v = Fn770(m, am, al)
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
	Fn2323(m, d)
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
	a5 = Fn1946(m, c, D, E)
	a = m.M
	G = a5
	goto k
x:
	Fn4503(m, 16937485, 2799)
	a = m.M
	G = -1
	goto k
}
func Fn3244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
	Z = Fn3298(m, Y, z, l6, A, l7, A)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an - l4
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = ao - l4
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = Fn3298(m, ap, aq, l2, L, l4, 0)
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
	ah = Fn3298(m, af, D, l2, ag, l4, 0)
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
	ad = Fn3298(m, ab, ac, l6, B, l7, B)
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
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, i, r, j, s, T, l, U, k, V, W, t, X, Y, b, Z int32
	var aa, ab, ac, u, v, n, w, o, ad, x, y, z, A, B, c, d int32
	var ae, C, af, D, ag, E, ah, F, ai, aj, ak, al, G, am, H, I int32
	var p, J, q, an, K, L, N, O, P, e, f, ao, Q, ap, R, aq int32
	var ar, as, at, au, av, S, h int32
	if l2 == 0 {
		goto b
	}
	g = l1 + l2
	i = l1
e:
	r = 127
	if uint32(g) <= uint32(i) {
		k = r
		goto c
	}
	if i&3 == 0 {
		goto f
	}
	l = i
g:
	U = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -1 < U {
		i = l + 1
		goto e
	}
h:
	k = 255
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(V) < uint32(k) {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l2 <= W-t {
		b = t
		goto d
	}
i:
	X = Fn3247(m, l0, l2, k)
	a = m.M
	if 0 <= X {
		goto j
	}
	return -1
k:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	j = i
l:
	s = j + 4
	if uint32(g) < uint32(s) {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T&-2139062144 == 0 {
		j = s
		goto l
	}
	goto h
m:
	if j == g {
		k = r
		goto c
	}
	l = j
	goto g
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch Z + -1 {
	default:
	case 1:
		goto n
	case 2:
		goto k
	case 3:
		goto o
	}
	if l2 == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	base.MemoryCopy(m, aa+b, l1, l2)
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = ab
a:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = h + l2
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Y
	goto d
o:
	if uint32(g) <= uint32(l1) {
		h = b
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = am + b<<2
	I = l2 & 7
	if I == 0 {
		O = l1
		P = H
		goto q
	}
	p = l1
	J = I
	q = H
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	K = p + 1
	L = q + 4
	N = J + -1
	if N != 0 {
		p = K
		J = N
		q = L
		goto r
	}
	O = K
	P = L
q:
	if uint32(l2) < 8 {
		h = b
		goto a
	}
	e = O
	f = P
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	Q = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*int32)(unsafe.Add(a, uint32(f+Q))) = ap
	R = 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	*(*int32)(unsafe.Add(a, uint32(f+R))) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q))))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	*(*int32)(unsafe.Add(a, uint32(f+24))) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = av
	S = e + R
	if S != g {
		e = S
		f = f + 32
		goto s
	}
	h = b
	goto a
n:
	if uint32(g) <= uint32(l1) {
		h = b
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = ac + b<<1
	v = l2 & 7
	if v == 0 {
		A = l1
		B = u
		goto t
	}
	n = l1
	w = v
	o = u
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ad)
	x = n + 1
	y = o + 2
	z = w + -1
	if z != 0 {
		n = x
		w = z
		o = y
		goto u
	}
	A = x
	B = y
t:
	if uint32(l2) < 8 {
		h = b
		goto a
	}
	c = A
	d = B
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ae)
	C = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+C))) = uint16(af)
	D = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+C))))
	*(*uint16)(unsafe.Add(a, uint32(d+D))) = uint16(ag)
	E = 6
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(ah)
	F = 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+D))))
	*(*uint16)(unsafe.Add(a, uint32(d+F))) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(al)
	G = c + F
	if G != g {
		c = G
		d = d + 16
		goto v
	}
	h = b
	goto a
}
func Fn3333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(g))) = 16937790
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3305
		ae = *(*int32)(unsafe.Add(a, _consts[4]))
		af = *(*int32)(unsafe.Add(a, _consts[10]))
		ag = Fn4459(m, ae, af, 16855515, g)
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
	h = Fn3310(m, 16861263)
	a = m.M
	if h == aj {
		goto b
	}
	Fn4458(m, al, ak, h)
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
	Fn2323(m, h)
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
func Fn3390(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = Fn1228(m, ac)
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
	d = Fn774(m, i<<3, 0)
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))))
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f<<(uint(6-e)%32)&63)+uint32(_consts[75]))))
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
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k<<(uint(6-h)%32)&63)+uint32(_consts[75]))))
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
	av = Fn776(m, d, F-H)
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
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(q)%32))&63)+uint32(_consts[75]))))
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
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&63)+uint32(_consts[75]))))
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))))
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
func Fn3451(m *base.Module, l0 int32, l1 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(aJ))) = 16937790
		*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 11416
		h0 = *(*int32)(unsafe.Add(a, _consts[4]))
		h1 = *(*int32)(unsafe.Add(a, _consts[10]))
		h2 = Fn4459(m, h0, h1, 16855515, aJ)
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
		*(*int32)(unsafe.Add(a, uint32(aK))) = 16937790
		*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 11423
		h9 = *(*int32)(unsafe.Add(a, _consts[4]))
		ia = *(*int32)(unsafe.Add(a, _consts[10]))
		ib = Fn4459(m, h9, ia, 16855515, aK)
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
	Fn2323(m, a8)
	a = m.M
	return
F:
	cE = 19697544
	if e != cE {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < cF {
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, _consts[76])) = cG
	if cG != 0 {
		goto j
	}
	Fn2323(m, 19697544)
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
		Fn4467(m, ic, 16800623)
		a = m.M
		goto h
	}
	h = c + d
	if cy != 19646544 {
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
	if cz != 19646544 {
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
	ig = Fn3304(m, l0, h)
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
	b = 19697544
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
	Fn2323(m, e)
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
	Fn4467(m, jh, 16782917)
	a = m.M
	b = jg
	goto d
bK:
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, jp, 16782867)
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
		ji = Fn4493(m)
		a = m.M
		b = ji
		goto d
	}
	g = Fn2589(m, aR+ad*(h+1))
	a = m.M
	if g == 0 {
		jj = Fn4493(m)
		a = m.M
		b = jj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19646544
	eA = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < eA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = eA + 1
bL:
	Fn2386(m, g)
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
func Fn3513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ch, eG, b, ci, F, v, cj, ck, W, cl, aQ, X, aR, cm, cn, co int32
	var cp, cq, Y, cr, aS, cs, ct, cu, cv, cw, cx, cy, cz, cA, aT, G int32
	var f, u, cB, aU, eH, eI, cC, Z, aa, eJ, eK, cD, eL, cE, cF, cG int32
	var ab, ac, H, cH, cI, cJ, aV, q, cK, g, I, c, cL, aW, J, cM int32
	var j, w, ad, K, eM, aX, cN, L, cO, aY, cP, aZ, x, eN, cQ, a0 int32
	var a1, cR, ae, af, a2, r, eO, ag, cS, a3, a4, a5, a6, eP, eQ, a7 int32
	var cT, cU, cV, cW, ah, eR, eS, cX, a8, eT, ai, cY, cZ, c0, a9, c1 int32
	var ba, bb, c2, c3, c4, aj, eU, c5, y, c6, c7, bc, bd, ak, be, eV int32
	var eW, c8, c9, da, bf, bg, db, eX, eY, dc, dd, bh, bi, eZ, de, bj int32
	var bk, df, al, e0, dg, am, dh, di, bl, bm, dj, e1, e2, dk, dl, dm int32
	var k, an, ao, dn, do, h, N, d, dp, bn, O, dq, l, z, ap, P int32
	var e3, bo, dr, Q, ds, bp, dt, bq, A, e4, du, br, bs, dv, aq, ar int32
	var bt, s, e5, as, dw, bu, bv, bw, bx, e6, e7, by, dx, dy, dz, dA int32
	var at, e8, e9, dB, bz, fa, au, dC, dD, dE, bA, dF, bB, bC, dG, dH int32
	var dI, av, fb, dJ, B, dK, dL, bD, bE, aw, bF, fc, fd, dM, dN, dO int32
	var bG, bH, dP, fe, ff, dQ, dR, bI, bJ, fg, dS, bK, bL, dT, ax, fh int32
	var dU, ay, dV, dW, bM, bN, dX, fi, fj, dY, dZ, d0, n, az, aA, aB int32
	var bO, d1, d2, bP, aC, i, R, e, d3, bQ, S, d4, o, C, aD, T int32
	var fk, bR, d5, U, d6, bS, d7, bT, D, fl, d8, bU, bV, d9, aE, aF int32
	var bW, t, fm, aG, ea, bX, bY, bZ, b0, fn, fo, b1, eb, ec, ed, ee int32
	var aH, fp, fq, ef, b2, fr, aI, eg, eh, ei, b3, ej, b4, b5, ek, el int32
	var em, aJ, fs, en, E, eo, ep, b6, b7, aK, b8, ft, fu, eq, er, es int32
	var b9, ca, et, fv, fw, eu, ev, cb, cc, fx, ew, cd, ce, ex, aL, fy int32
	var ey, aM, ez, eA, cf, cg, eB, fz, fA, eC, eD, eE, p, aN, aO, eF int32
	var aP, V int32
	_, _, _ = eO, e5, fm
	ch = 0
	eG = m.G0
	b = eG - 96
	m.G0 = b
	ci = -2
	F = l1 - l3
	v = l3 + -1
	cj = 1
	ck = v << (uint(cj) % 32)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l2+ck))))
	cl = W & 65535
	aQ = l3 + ci
	X = l2
	aR = ch
	cm = ch
	cn = v
G:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if co == cl {
		goto H
	}
	cp = cn
I:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(X+2))))
	if cq == cl {
		goto J
	}
	Y = cp
K:
	cr = 1
	aS = int32(int64(cr<<(uint(cq)%32)) | int64(int32(int64(cr<<(uint(co)%32))|int64(cm))))
	cs = aQ + -2
	ct = X + 4
	cu = aR + 2
	if v&ci != cu {
		aQ = cs
		X = ct
		aR = cu
		cm = aS
		cn = Y
		goto G
	}
	if v&cj == 0 {
		cx = aS
		cy = Y
		goto L
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if cv == W&65535 {
		goto M
	}
	cw = Y
N:
	cx = int32(int64(int32(1)<<(uint(cv)%32)) | int64(aS))
	cy = cw
L:
	cz = 0
	if F < cz {
		cI = cz
		goto O
	}
	cA = int32(int64(cx) | int64(int32(1)<<(uint(W)%32)))
	aT = 0
	G = aT
	f = aT
	u = aT
P:
	cB = f << 1
	aU = l0 + ck + cB
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if eH == W&65535 {
		goto Q
	}
	if F <= f {
		ab = G
		ac = f
		H = u
		goto h
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aU+2))))
	if int32(uint32(cA)>>(uint(eI)%32))&1 != 0 {
		goto R
	}
	cC = l3
S:
	ab = G
	ac = cC + f
	H = u
h:
	cH = ac + 1
	if cH <= F {
		G = ab
		f = cH
		u = H
		goto P
	}
	cI = H
O:
	if l5 != 0 {
		goto T
	}
	cJ = cI
U:
	V = cJ
d:
	m.G0 = b + 96
	return V
H:
	cp = aQ
	goto I
J:
	Y = v + (aR ^ -2)
	goto K
M:
	cw = cs
	goto N
V:
	aV = l1 - f
	q = l0 + f<<1
	if l5 == 0 {
		goto W
	}
	cK = b + 8
	Fn3514(m, l2, l3, cK)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cL = I + c
	if g < cL {
		goto X
	}
	aW = cL
Y:
	J = b + 32
	cM = 1
	j = q + aV<<(uint(cM)%32)
	w = q + g<<(uint(cM)%32) + -2
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	K = *(*int32)(unsafe.Add(a, uint32(cK)))
	eM = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if eM == 0 {
		goto Z
	}
	if uint32(j) <= uint32(w) {
		k = -1
		goto a
	}
	aX = g - ad
	if aX < c {
		goto aa
	}
	cN = aX
ab:
	L = 1
	cO = cN - c + L
	aY = ad << (uint(L) % 32)
	cP = 2
	aZ = -1
	x = w
j:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+eN&63))))
	a0 = cQ << 1
	a1 = x + a0
	if cQ != 0 {
		goto ac
	}
	cR = 5
ad:
	switch cR {
	case 0:
		x = a1
		goto j
	default:
		k = aZ
	case 5:
		goto ae
	}
a:
	ao = k
k:
	if ao == -1 {
		goto af
	}
	dn = ao + f
ag:
	V = dn
	goto d
Q:
	Z = -1
	aa = 0
ah:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+cB+aa))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(l2+aa))))
	if eJ == eK {
		goto ai
	}
	if l3+Z == 0 {
		goto l
	}
	cD = G - Z
	if cD <= int32(uint32(l3)>>2) {
		goto aj
	}
	if 2000 < F-f {
		goto V
	}
aj:
	if F <= f {
		goto ak
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(aU+2))))
	if int32(uint32(cA)>>(uint(eL)%32))&1 == 0 {
		cE = l3
		goto al
	}
ak:
	cE = cy
al:
	ab = cD
	ac = cE + f
	H = u
	goto h
R:
	cC = 0
	goto S
l:
	if l5 != 0 {
		V = f
		goto d
	}
	cG = u + 1
	if cG != l4 {
		goto am
	}
	V = l4
	goto d
ai:
	cF = Z + -1
	if l3+cF != 0 {
		Z = cF
		aa = aa + 2
		goto ah
	}
	goto l
am:
	ab = G
	ac = f + v
	H = cG
	goto h
T:
	cJ = -1
	goto U
W:
	do = b + 8
	Fn3514(m, l2, l3, do)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dp = N + d
	if h < dp {
		goto an
	}
	bn = dp
ao:
	O = b + 32
	dq = 1
	l = q + aV<<(uint(dq)%32)
	z = q + h<<(uint(dq)%32) + -2
	ap = *(*int32)(unsafe.Add(a, uint32(b+20)))
	P = *(*int32)(unsafe.Add(a, uint32(do)))
	e3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e3 == 0 {
		goto ap
	}
	if uint32(l) <= uint32(z) {
		n = -1
		goto b
	}
	bo = h - ap
	if bo < d {
		goto aq
	}
	dr = bo
ar:
	Q = 1
	ds = dr - d + Q
	bp = ap << (uint(Q) % 32)
	dt = 2
	bq = -1
	A = z
m:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(O+e4&63))))
	br = du << 1
	bs = A + br
	if du != 0 {
		goto as
	}
	dv = 5
at:
	switch dv {
	case 0:
		A = bs
		goto m
	default:
		n = bq
	case 5:
		goto au
	}
b:
	aA = n
n:
	if aA != -1 {
		goto av
	}
	aP = 0
i:
	V = aP + u
	goto d
X:
	aW = g
	goto Y
e:
	ao = (an - q) >> 1
	goto k
Z:
	c1 = -1
	if uint32(j) <= uint32(w) {
		k = c1
		goto a
	}
	if ad < I {
		goto aw
	}
	ba = ad
ax:
	bb = 0 - g
	if g <= c {
		goto ay
	}
	c2 = 1
	c3 = c << (uint(c2) % 32)
	c4 = -1
	aj = w
o:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(J+eU&63))))
	y = aj + c5<<1
	if c5 != 0 {
		goto az
	}
	c6 = 17
aA:
	switch c6 {
	case 0:
		aj = y
		goto o
	default:
		k = c4
		goto a
	case 17:
		goto aB
	}
aa:
	cN = c
	goto ab
ae:
	ae = a1
	af = x + (cP - g<<(uint(L)%32)) + a0
	a2 = x + (cP - c<<(uint(L)%32)) + a0
	r = 0
aC:
	eO = base.B2i32(r < c)
	if r < c {
		goto aD
	}
	ag = r
aE:
	if g <= ag {
		goto p
	}
	cS = ag << 1
	a3 = af
	a4 = K
	a5 = ag
	a6 = a2
aF:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(a4+cS))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(a3+cS))))
	if eP != eQ {
		goto aG
	}
	a7 = 2
	cT = a5 + 1
	if g == cT {
		goto p
	}
	a3 = a3 + a7
	a4 = a4 + a7
	a5 = cT
	a6 = a6 + a7
	goto aF
ac:
	cR = base.B2i32(uint32(j) <= uint32(a1))
	goto ad
q:
	if uint32(a9) < uint32(j) {
		x = a9
		goto j
	}
	k = aZ
	goto a
aH:
	ao = (ae + (0-g)<<(uint(L)%32) + 2 - q) >> 1
	goto k
p:
	if c <= r {
		goto r
	}
	cW = c - r
	ah = r << 1
aI:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(K+ah))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(af+ah))))
	if eR != eS {
		goto aJ
	}
	cX = cW + -1
	if cX == 0 {
		goto r
	}
	cW = cX
	ah = ah + 2
	goto aI
aD:
	ag = c
	goto aE
aG:
	if r < c {
		goto aK
	}
	cU = r
aL:
	if a5 < aW {
		goto aM
	}
	cV = a6 + cU<<1
aN:
	a9 = cV
	goto q
aK:
	cU = c
	goto aL
aM:
	cV = ae + I<<1
	goto aN
r:
	goto aH
aJ:
	a8 = ae + aY
	if uint32(j) <= uint32(a8) {
		k = aZ
		goto a
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J+eT&63))))
	if ai < cO {
		goto aO
	}
	cY = ai
aP:
	if ai != 0 {
		goto aQ
	}
	cZ = 0
aR:
	c0 = a8 + cZ<<1
	if ai == 0 {
		ae = c0
		af = af + aY
		a2 = a2 + aY
		r = aX
		goto aC
	}
	a9 = c0
	goto q
aO:
	cY = cO
	goto aP
aQ:
	cZ = cY
	goto aR
aw:
	ba = I
	goto ax
ay:
	if 0 < c {
		goto aS
	}
	bi = w
aT:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(J+eZ&63))))
	bj = bi + de<<1
	if de != 0 {
		goto aU
	}
	bk = 17
aV:
	if bk == 0 {
		bi = bj
		goto aT
	}
	if bk != 17 {
		k = c1
		goto a
	}
	an = bj + bb<<1 + 2
	goto e
aB:
	c7 = 2
	bc = y + bb<<1 + c7
	bd = K + c3
	ak = y + c7
	be = c
aW:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(ak+(c3-g<<(uint(c2)%32))))))
	if eV == eW {
		goto aX
	}
	if be < aW {
		goto aY
	}
	c8 = ak
aZ:
	bh = c8
a0:
	if uint32(bh) < uint32(j) {
		aj = bh
		goto o
	}
	k = c4
	goto a
az:
	c6 = base.B2i32(uint32(j) <= uint32(y))
	goto aA
a1:
	if c < 1 {
		an = bc
		goto e
	}
	bf = bc
	bg = K
	db = c
a2:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if eX != eY {
		goto a3
	}
	dc = 2
	dd = db + -1
	if dd == 0 {
		an = bc
		goto e
	}
	bf = bf + dc
	bg = bg + dc
	db = dd
	goto a2
aX:
	c9 = 2
	da = be + 1
	if g != da {
		bd = bd + c9
		ak = ak + c9
		be = da
		goto aW
	}
	goto a1
aY:
	c8 = y + I<<1
	goto aZ
a3:
	bh = y + ba<<1
	goto a0
aS:
	df = -1
	al = w
s:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(J+e0&63))))
	am = al + dg<<1
	if dg != 0 {
		goto a4
	}
	dh = 17
a5:
	switch dh {
	case 0:
		al = am
		goto s
	default:
		k = df
		goto a
	case 17:
		goto a6
	}
aU:
	bk = base.B2i32(uint32(j) <= uint32(bj))
	goto aV
a7:
	k = df
	goto a
a6:
	di = am + bb<<1 + 2
	bl = di
	bm = K
	dj = c
a8:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if e1 != e2 {
		goto a9
	}
	dk = 2
	dl = dj + -1
	if dl == 0 {
		an = di
		goto e
	}
	bl = bl + dk
	bm = bm + dk
	dj = dl
	goto a8
a4:
	dh = base.B2i32(uint32(j) <= uint32(am))
	goto a5
a9:
	dm = am + ba<<1
	if uint32(dm) < uint32(j) {
		al = dm
		goto s
	}
	goto a7
af:
	dn = -1
	goto ag
av:
	aB = l4 - u
	if aB == 1 {
		aP = aB
		goto i
	}
	bO = 1
	d1 = aA
	d2 = 0
ba:
	bP = d1 + l3 + d2
	aC = q + bP<<1
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	R = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d3 = R + e
	if i < d3 {
		goto bb
	}
	bQ = d3
bc:
	S = b + 32
	d4 = 1
	o = aC + (aV-bP)<<(uint(d4)%32)
	C = aC + i<<(uint(d4)%32) + -2
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fk = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if fk == 0 {
		goto bd
	}
	if uint32(o) <= uint32(C) {
		p = -1
		goto c
	}
	bR = i - aD
	if bR < e {
		goto be
	}
	d5 = bR
bf:
	U = 1
	d6 = d5 - e + U
	bS = aD << (uint(U) % 32)
	d7 = 2
	bT = -1
	D = C
t:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(S+fl&63))))
	bU = d8 << 1
	bV = D + bU
	if d8 != 0 {
		goto bg
	}
	d9 = 5
bh:
	switch d9 {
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
	eF = bO + 1
	if aB == eF {
		aP = aB
		goto i
	}
	bO = eF
	d1 = aO
	d2 = bP
	goto ba
an:
	bn = h
	goto ao
f:
	aA = (az - q) >> 1
	goto n
ap:
	dF = -1
	if uint32(l) <= uint32(z) {
		n = dF
		goto b
	}
	if ap < N {
		goto bk
	}
	bB = ap
bl:
	bC = 0 - h
	if h <= d {
		goto bm
	}
	dG = 1
	dH = d << (uint(dG) % 32)
	dI = -1
	av = z
v:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(O+fb&63))))
	B = av + dJ<<1
	if dJ != 0 {
		goto bn
	}
	dK = 17
bo:
	switch dK {
	case 0:
		av = B
		goto v
	default:
		n = dI
		goto b
	case 17:
		goto bp
	}
aq:
	dr = d
	goto ar
au:
	aq = bs
	ar = A + (dt - h<<(uint(Q)%32)) + br
	bt = A + (dt - d<<(uint(Q)%32)) + br
	s = 0
bq:
	e5 = base.B2i32(s < d)
	if s < d {
		goto br
	}
	as = s
bs:
	if h <= as {
		goto w
	}
	dw = as << 1
	bu = ar
	bv = P
	bw = as
	bx = bt
bt:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(bv+dw))))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(bu+dw))))
	if e6 != e7 {
		goto bu
	}
	by = 2
	dx = bw + 1
	if h == dx {
		goto w
	}
	bu = bu + by
	bv = bv + by
	bw = dx
	bx = bx + by
	goto bt
as:
	dv = base.B2i32(uint32(l) <= uint32(bs))
	goto at
x:
	if uint32(bA) < uint32(l) {
		A = bA
		goto m
	}
	n = bq
	goto b
bv:
	aA = (aq + (0-h)<<(uint(Q)%32) + 2 - q) >> 1
	goto n
w:
	if d <= s {
		goto y
	}
	dA = d - s
	at = s << 1
bw:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(P+at))))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+at))))
	if e8 != e9 {
		goto bx
	}
	dB = dA + -1
	if dB == 0 {
		goto y
	}
	dA = dB
	at = at + 2
	goto bw
br:
	as = d
	goto bs
bu:
	if s < d {
		goto by
	}
	dy = s
bz:
	if bw < bn {
		goto bA
	}
	dz = bx + dy<<1
bB:
	bA = dz
	goto x
by:
	dy = d
	goto bz
bA:
	dz = aq + N<<1
	goto bB
y:
	goto bv
bx:
	bz = aq + bp
	if uint32(l) <= uint32(bz) {
		n = bq
		goto b
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O+fa&63))))
	if au < ds {
		goto bC
	}
	dC = au
bD:
	if au != 0 {
		goto bE
	}
	dD = 0
bF:
	dE = bz + dD<<1
	if au == 0 {
		aq = dE
		ar = ar + bp
		bt = bt + bp
		s = bo
		goto bq
	}
	bA = dE
	goto x
bC:
	dC = ds
	goto bD
bE:
	dD = dC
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
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(O+fg&63))))
	bK = bJ + dS<<1
	if dS != 0 {
		goto bI
	}
	bL = 17
bJ:
	if bL == 0 {
		bJ = bK
		goto bH
	}
	if bL != 17 {
		n = dF
		goto b
	}
	az = bK + bC<<1 + 2
	goto f
bp:
	dL = 2
	bD = B + bC<<1 + dL
	bE = P + dH
	aw = B + dL
	bF = d
bK:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(aw+(dH-h<<(uint(dG)%32))))))
	if fc == fd {
		goto bL
	}
	if bF < bn {
		goto bM
	}
	dM = aw
bN:
	bI = dM
bO:
	if uint32(bI) < uint32(l) {
		av = bI
		goto v
	}
	n = dI
	goto b
bn:
	dK = base.B2i32(uint32(l) <= uint32(B))
	goto bo
bP:
	if d < 1 {
		az = bD
		goto f
	}
	bG = bD
	bH = P
	dP = d
bQ:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if fe != ff {
		goto bR
	}
	dQ = 2
	dR = dP + -1
	if dR == 0 {
		az = bD
		goto f
	}
	bG = bG + dQ
	bH = bH + dQ
	dP = dR
	goto bQ
bL:
	dN = 2
	dO = bF + 1
	if h != dO {
		bE = bE + dN
		aw = aw + dN
		bF = dO
		goto bK
	}
	goto bP
bM:
	dM = B + N<<1
	goto bN
bR:
	bI = B + bB<<1
	goto bO
bG:
	dT = -1
	ax = z
z:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(O+fh&63))))
	ay = ax + dU<<1
	if dU != 0 {
		goto bS
	}
	dV = 17
bT:
	switch dV {
	case 0:
		ax = ay
		goto z
	default:
		n = dT
		goto b
	case 17:
		goto bU
	}
bI:
	bL = base.B2i32(uint32(l) <= uint32(bK))
	goto bJ
bV:
	n = dT
	goto b
bU:
	dW = ay + bC<<1 + 2
	bM = dW
	bN = P
	dX = d
bW:
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if fi != fj {
		goto bX
	}
	dY = 2
	dZ = dX + -1
	if dZ == 0 {
		az = dW
		goto f
	}
	bM = bM + dY
	bN = bN + dY
	dX = dZ
	goto bW
bS:
	dV = base.B2i32(uint32(l) <= uint32(ay))
	goto bT
bX:
	d0 = ay + bB<<1
	if uint32(d0) < uint32(l) {
		ax = d0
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
	aO = (aN - aC) >> 1
	goto u
bd:
	ej = -1
	if uint32(o) <= uint32(C) {
		p = ej
		goto c
	}
	if aD < R {
		goto bY
	}
	b4 = aD
bZ:
	b5 = 0 - i
	if i <= e {
		goto b0
	}
	ek = 1
	el = e << (uint(ek) % 32)
	em = -1
	aJ = C
A:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(S+fs&63))))
	E = aJ + en<<1
	if en != 0 {
		goto b1
	}
	eo = 17
b2:
	switch eo {
	case 0:
		aJ = E
		goto A
	default:
		p = em
		goto c
	case 17:
		goto b3
	}
be:
	d5 = e
	goto bf
bi:
	aE = bV
	aF = D + (d7 - i<<(uint(U)%32)) + bU
	bW = D + (d7 - e<<(uint(U)%32)) + bU
	t = 0
b4:
	fm = base.B2i32(t < e)
	if t < e {
		goto b5
	}
	aG = t
b6:
	if i <= aG {
		goto B
	}
	ea = aG << 1
	bX = aF
	bY = T
	bZ = aG
	b0 = bW
b7:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(bY+ea))))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(bX+ea))))
	if fn != fo {
		goto b8
	}
	b1 = 2
	eb = bZ + 1
	if i == eb {
		goto B
	}
	bX = bX + b1
	bY = bY + b1
	bZ = eb
	b0 = b0 + b1
	goto b7
bg:
	d9 = base.B2i32(uint32(o) <= uint32(bV))
	goto bh
C:
	if uint32(b3) < uint32(o) {
		D = b3
		goto t
	}
	p = bT
	goto c
b9:
	aO = (aE + (0-i)<<(uint(U)%32) + 2 - aC) >> 1
	goto u
B:
	if e <= t {
		goto D
	}
	ee = e - t
	aH = t << 1
ca:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(T+aH))))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aH))))
	if fp != fq {
		goto cb
	}
	ef = ee + -1
	if ef == 0 {
		goto D
	}
	ee = ef
	aH = aH + 2
	goto ca
b5:
	aG = e
	goto b6
b8:
	if t < e {
		goto cc
	}
	ec = t
cd:
	if bZ < bQ {
		goto ce
	}
	ed = b0 + ec<<1
cf:
	b3 = ed
	goto C
cc:
	ec = e
	goto cd
ce:
	ed = aE + R<<1
	goto cf
D:
	goto b9
cb:
	b2 = aE + bS
	if uint32(o) <= uint32(b2) {
		p = bT
		goto c
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S+fr&63))))
	if aI < d6 {
		goto cg
	}
	eg = aI
ch:
	if aI != 0 {
		goto ci
	}
	eh = 0
cj:
	ei = b2 + eh<<1
	if aI == 0 {
		aE = ei
		aF = aF + bS
		bW = bW + bS
		t = bR
		goto b4
	}
	b3 = ei
	goto C
cg:
	eg = d6
	goto ch
ci:
	eh = eg
	goto cj
bY:
	b4 = R
	goto bZ
b0:
	if 0 < e {
		goto ck
	}
	cc = C
cl:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(S+fx&63))))
	cd = cc + ew<<1
	if ew != 0 {
		goto cm
	}
	ce = 17
cn:
	if ce == 0 {
		cc = cd
		goto cl
	}
	if ce != 17 {
		p = ej
		goto c
	}
	aN = cd + b5<<1 + 2
	goto g
b3:
	ep = 2
	b6 = E + b5<<1 + ep
	b7 = T + el
	aK = E + ep
	b8 = e
co:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(aK+(el-i<<(uint(ek)%32))))))
	if ft == fu {
		goto cp
	}
	if b8 < bQ {
		goto cq
	}
	eq = aK
cr:
	cb = eq
cs:
	if uint32(cb) < uint32(o) {
		aJ = cb
		goto A
	}
	p = em
	goto c
b1:
	eo = base.B2i32(uint32(o) <= uint32(E))
	goto b2
ct:
	if e < 1 {
		aN = b6
		goto g
	}
	b9 = b6
	ca = T
	et = e
cu:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if fv != fw {
		goto cv
	}
	eu = 2
	ev = et + -1
	if ev == 0 {
		aN = b6
		goto g
	}
	b9 = b9 + eu
	ca = ca + eu
	et = ev
	goto cu
cp:
	er = 2
	es = b8 + 1
	if i != es {
		b7 = b7 + er
		aK = aK + er
		b8 = es
		goto co
	}
	goto ct
cq:
	eq = E + R<<1
	goto cr
cv:
	cb = E + b4<<1
	goto cs
ck:
	ex = -1
	aL = C
E:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(S+fy&63))))
	aM = aL + ey<<1
	if ey != 0 {
		goto cw
	}
	ez = 17
cx:
	switch ez {
	case 0:
		aL = aM
		goto E
	default:
		p = ex
		goto c
	case 17:
		goto cy
	}
cm:
	ce = base.B2i32(uint32(o) <= uint32(cd))
	goto cn
F:
	p = ex
	goto c
cy:
	eA = aM + b5<<1 + 2
	cf = eA
	cg = T
	eB = e
cz:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	if fz != fA {
		goto cA
	}
	eC = 2
	eD = eB + -1
	if eD == 0 {
		aN = eA
		goto g
	}
	cf = cf + eC
	cg = cg + eC
	eB = eD
	goto cz
cw:
	ez = base.B2i32(uint32(o) <= uint32(aM))
	goto cx
cA:
	eE = aM + b4<<1
	if uint32(eE) < uint32(o) {
		aL = eE
		goto E
	}
	goto F
	goto F
}
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l2 == 19619644 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&16 == 0 {
		goto s
	}
	an = Fn3455(m, l0, l1, l2)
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[78]))))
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
	ao = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = Fn4454(m, aq, 16835171, q)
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
	aG = Fn3457(m, l0)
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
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
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[78]))))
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
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))))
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
	Fn4467(m, aI, 16906276)
	a = m.M
	n = aH
	goto d
X:
	Y = 19697544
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
	ad = ac*24 + 19724404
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
	aM = Fn3316(m, ai, aj+ai*e, p)
	a = m.M
	C = aM
	goto e
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Z = aJ
	goto aa
ab:
	l = Fn3297(m, p, 127)
	a = m.M
	if l != 0 {
		goto af
	}
	n = 0
	goto d
ac:
	ad = ac<<5 + 19723380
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
func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	aK = Fn4454(m, aJ, 16900016, j)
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
	aO = Fn4454(m, aN, 17024179, j+16)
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
	Fn2323(m, b)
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
	if n != 19619644 {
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
	Fn2323(m, b)
	a = m.M
	c = y
	goto a
s:
	aU = m.G0
	g = aU - 32
	m.G0 = g
	if l != 19619644 {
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
	Fn2323(m, b)
	a = m.M
	c = B
	goto a
r:
	aR = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aR != 19646544 {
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
	aT = Fn920(m, 19715960, f+24, -2147483646, 0)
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
	T = Fn3442(m, n, l1)
	a = m.M
	if T != S {
		goto z
	}
	aS = Fn4469(m)
	a = m.M
	if aS != 0 {
		d = S
		goto b
	}
z:
	d = base.B2i32(T == 0)
	goto b
x:
	o = Fn4821(m, 16814818, 16897993)
	a = m.M
	if o == 0 {
		d = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	w = Fn923(m, o, f)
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
	Fn2323(m, o)
	a = m.M
	h = w
	goto e
y:
	x = Fn2345(m, h)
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
	Fn2323(m, h)
	a = m.M
	d = x
	goto b
u:
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = Fn617(m, aY, l0, aP)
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
	Fn2323(m, b)
	a = m.M
	c = C
	goto a
t:
	aV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aV != 19646544 {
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
	aX = Fn920(m, 19715960, g+24, -2147483646, 0)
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
	ab = Fn3442(m, l, l3)
	a = m.M
	if ab != aa {
		goto F
	}
	aW = Fn4469(m)
	a = m.M
	if aW != 0 {
		e = aa
		goto c
	}
F:
	e = base.B2i32(ab == 0)
	goto c
D:
	p = Fn4821(m, 16814818, 16897993)
	a = m.M
	if p == 0 {
		e = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	z = Fn923(m, p, g)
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
	Fn2323(m, p)
	a = m.M
	i = z
	goto f
E:
	A = Fn2345(m, i)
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
	Fn2323(m, i)
	a = m.M
	e = A
	goto c
A:
	if k != 0 {
		goto G
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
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
		Fn4467(m, a1, 16928100)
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
	Fn4467(m, a5, 16800745)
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
	Fn2323(m, b)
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
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = Fn4625(m, l1, l2, h, l3, 19650516, 1, 4, h, h, d+32)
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
	W = 19619644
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
	r = *(*int32)(unsafe.Add(a, _consts[80]))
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
	j = 19619644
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
	ao = 19619644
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
	if o != 19619644 {
		goto E
	}
	aq = 16896318
F:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17022835
	*(*int32)(unsafe.Add(a, uint32(e))) = 16853135
	a3 = Fn4454(m, a0, 16823403, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
j:
	B = ar
	C = as
	D = 19619644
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
	b = Fn509(m, Y)
	a = m.M
	if b == 0 {
		goto G
	}
	if b != 0 {
		goto H
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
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
		Fn4467(m, aQ, 16928100)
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
	Fn4467(m, aU, 16800745)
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
	bg = Fn3700(m, t, aF, aL, at, aK)
	a = m.M
	f = bg
	goto a
x:
	if c != 19619644 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[81]))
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
	H = base.B2i32(r == 19638760)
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
		ba = Fn4454(m, a9, 17030034, d)
		a = m.M
		f = az
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[80]))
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
	be = Fn4454(m, bd, 17030367, d+16)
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
	O = base.B2i32(J == 19638760)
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
func Fn3846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, aP, b, q, U, aQ, aR, r, aS, aT, V, aU, l, aV, aW, W int32
	var F, G, X, Y, Z, aa, s, t, aX, aY, ab, j, ac, ad, ae, af int32
	var H, ag, aZ, ah, a0, c, ai, u, I, a1, i, J, K, a2, k, L int32
	var a3, a4, a5, aj, ak, n, a6, al, am, a7, an, a8, ao, ap, a9, aq int32
	var ar, as, ba, p, at, au, av, v, w, N, aw, ax, bb, ay, bc, bd int32
	var az, be, aA, O, bf, bg, P, Q, aB, aC, aD, bh, bi, bj, bk, bl int32
	var R, bm, bn, aE, aF, S, bo, f, x, bp, bq, br, y, bs, bt, aG int32
	var aH, aI, T, bu, g, z, bv, bw, bx, A, B, aJ, by, h, C, bz int32
	var bA, bB, D, d, e, E, aK, aL, aM, aN, o int32
	_ = a9
	aO = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	U = q + 41388
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[82]))))
	if aQ == 4 {
		goto p
	}
	aR = Fn5066(m, U, 1589, U)
	a = m.M
	if aR < 0 {
		o = aO
		goto b
	}
p:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	aT = Fn2340(m, l0, aS, b+60)
	a = m.M
	if aT < r {
		o = r
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		goto q
	}
	l = 0
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	aW = Fn2340(m, V, aV, b+56)
	a = m.M
	if l <= aW {
		goto r
	}
	d = 0
	e = l
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto c
	}
	Fn2323(m, E)
	a = m.M
c:
	if e == 0 {
		o = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		o = d
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		o = d
		goto b
	}
	Fn2323(m, e)
	a = m.M
	o = d
b:
	m.G0 = b + 64
	return o
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	B = 0
	aJ = 17021316
	by = m.G0
	h = by - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	C = Fn5126(m, aJ, B)
	a = m.M
	if C < B {
		D = B
		goto d
	}
	if C != 0 {
		goto s
	}
	D = 19619644
d:
	m.G0 = h + 16
	d = D
	e = B
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto t
	}
	F = Fn581(m, W)
	a = m.M
	if F != -1 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if X <= 1073741823 {
		goto v
	}
	d = 0
	e = l
	goto a
t:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	aG = 16964629
	aH = 16
	aI = b + aH
	T = 0
	bu = m.G0
	g = bu - aH
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	z = Fn5126(m, aG, T)
	a = m.M
	if z < T {
		A = T
		goto e
	}
	if z != 0 {
		goto w
	}
	A = 19619644
e:
	m.G0 = g + 16
	d = A
	e = l
	goto a
u:
	Z = 0
	aa = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	if t == aa {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))) = aY + -1
	Fn2386(m, t)
	a = m.M
	j = t
y:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	H = j + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = H
	ag = j + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | aZ&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(j+8))) = Z
	ah = ac + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = H
	c = j
z:
	if c != 0 {
		goto A
	}
	ai = 0
	d = ai
	e = ai
	goto a
v:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	if Y != 0 {
		d = 0
		e = l
		goto a
	}
	Fn2323(m, G)
	a = m.M
	d = 0
	e = l
	goto a
A:
	if F < 1 {
		goto j
	}
	u = 0
	I = u
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = Fn508(m, a1, I)
	a = m.M
	if i == 0 {
		d = u
		e = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = b + 52
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	L = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if L == 19614240 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if a3&536870912 != 0 {
		goto f
	}
	a4 = Fn2866(m, L, 19614240)
	a = m.M
	if a4 != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	N = -1
k:
	m.G0 = k + 16
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto l
	}
	Fn2323(m, i)
	a = m.M
l:
	if N < 0 {
		d = u
		e = c
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb == 0 {
		goto j
	}
	ay = 19619644
	bc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+84)))
	if bd&33554432 == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < az {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = az + 1
D:
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aA = c + 8
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if be <= O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = O + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bf+O<<2))) = ay
	P = 0
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	if aC != 0 {
		goto n
	}
	Fn2323(m, Q)
	a = m.M
n:
	if P < 0 {
		d = u
		e = c
		goto a
	}
	aD = I + 1
	if F != aD {
		I = aD
		goto B
	}
j:
	if c == 0 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&2 != 0 {
		goto G
	}
F:
	Fn4503(m, 16937432, 3284)
	a = m.M
	R = 0
H:
	if R != 0 {
		goto I
	}
	d = 0
	e = c
	goto a
J:
	c = aa
	goto z
x:
	ab = Fn4588(m, 19608672)
	a = m.M
	if ab == 0 {
		goto J
	}
	j = ab
	goto y
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 19646544 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aj != -1 {
		as = aj
		goto o
	}
K:
	ak = Fn2347(m, i)
	a = m.M
	if ak != -1 {
		as = ak
		goto o
	}
	n = Fn4477(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if a6 == al {
		goto L
	}
	Fn4456(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	N = -1
	goto k
o:
	ba = Fn1934(m, J, i, as, k+12)
	a = m.M
	if ba != -3 {
		goto M
	}
	v = 0
	w = -1
h:
	*(*int32)(unsafe.Add(a, uint32(K))) = v
	N = w
	goto k
L:
	am = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if am != 19614240 {
		goto N
	}
	ao = 17017318
	ap = al
O:
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	a9 = Fn4454(m, ap, ao, k)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
	goto g
N:
	a7 = Fn2866(m, am, 19614240)
	a = m.M
	if a7 != 0 {
		goto P
	}
	an = 17017359
Q:
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = an
	ap = a8
	goto O
P:
	an = 17017318
	goto Q
M:
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p == 0 {
		at = 0
		v = at
		w = at
		goto h
	}
	au = 1
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		v = p
		w = au
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	v = p
	w = au
	goto h
C:
	Fn4503(m, 16937432, 569)
	a = m.M
	P = -1
	goto m
E:
	bg = Fn1700(m, c, ay)
	a = m.M
	P = bg
	goto m
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	aE = 16964245
	aF = b + 32
	S = 0
	bo = m.G0
	f = bo - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	x = Fn5126(m, aE, S)
	a = m.M
	if x < S {
		y = S
		goto i
	}
	if x != 0 {
		goto R
	}
	y = 19619644
i:
	m.G0 = f + 16
	d = y
	e = c
	goto a
G:
	bj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bl = Fn2802(m, bj, bk)
	a = m.M
	R = bl
	goto H
R:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bp
	if x == 1 {
		bq = Fn5127(m, f+8, f+4)
		a = m.M
		y = bq
		goto i
	}
	br = Fn5128(m, f+8, f+4, 0, x)
	a = m.M
	y = br
	goto i
w:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bv
	if z == 1 {
		bw = Fn5127(m, g+8, g+4)
		a = m.M
		A = bw
		goto e
	}
	bx = Fn5128(m, g+8, g+4, 0, z)
	a = m.M
	A = bx
	goto e
s:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bz
	if C == 1 {
		bA = Fn5127(m, h+8, h+4)
		a = m.M
		D = bA
		goto d
	}
	bB = Fn5128(m, h+8, h+4, 0, C)
	a = m.M
	D = bB
	goto d
}
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = 16861844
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
	a5 = *(*int32)(unsafe.Add(a, _consts[42]))
	a6 = Fn4459(m, j, a5, 16832682, b+16)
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
	ba = Fn9512(m, S, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, S)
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
	bY = Fn3920(m, aZ, l1, l2)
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
	bX = Fn3920(m, aV, l1, l2)
	a = m.M
	if bX != 0 {
		goto a
	}
	k = i
	goto d
u:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = Fn3915(m, bR, l1, l2)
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
	bT = Fn3920(m, aO, l1, l2)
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
	bu = Fn3920(m, al, l1, l2)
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
	bo = Fn3924(m, bn, l1, y)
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
	br = Fn547(m, af, ag)
	a = m.M
	ah = br
K:
	bt = Fn3923(m, f, ah, l1)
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
	bf = Fn571(m, X)
	a = m.M
	g = bf
M:
	if g != 0 {
		goto N
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[88]))
	bj = Fn4474(m, bi)
	a = m.M
	if bj != 0 {
		c = bh
		goto c
	}
	Fn4479(m)
	a = m.M
	n = 1
	goto h
L:
	bg = Fn572(m, X)
	a = m.M
	g = bg
	goto M
N:
	bk = Fn5198(m, l1, g)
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
	Fn2323(m, g)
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
	bs = Fn545(m, af, ag)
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
	bP = Fn3920(m, aJ, l1, l2)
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
	bI = Fn3924(m, bH, l1, E)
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
	bL = Fn547(m, aC, aD)
	a = m.M
	aE = bL
S:
	bN = Fn3923(m, d, aE, l1)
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
	bz = Fn571(m, au)
	a = m.M
	h = bz
U:
	if h != 0 {
		goto V
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[88]))
	bD = Fn4474(m, bC)
	a = m.M
	if bD != 0 {
		e = bB
		goto b
	}
	Fn4479(m)
	a = m.M
	q = 1
	goto g
T:
	bA = Fn572(m, au)
	a = m.M
	h = bA
	goto U
V:
	bE = Fn5198(m, l1, h)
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
	Fn2323(m, h)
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
	bM = Fn545(m, aC, aD)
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
	bV = Fn3920(m, aT, l1, l2)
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
func Fn3950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aB = 19731580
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
	aI = Fn4610(m, 19731596, aH, l2, 0, 16850135, 19652208, o+12)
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
	Fn2323(m, aB)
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
	c = 19731580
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
	T = Fn591(m, aP)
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
	Fn2323(m, c)
	a = m.M
	d = e
a:
	m.G0 = g + 16
	return d
f:
	Fn4503(m, 16938006, 1435)
	a = m.M
	F = 0
	goto r
s:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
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
	Fn2386(m, q)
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
	J = Fn4493(m)
	a = m.M
	if J != 0 {
		j = J
		goto y
	}
	goto i
h:
	I = Fn4590(m, 19637168, b)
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
	Fn2323(m, c)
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
	Fn2323(m, h)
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
	Fn2323(m, c)
	a = m.M
	d = e
	goto a
t:
	if b != 0 {
		goto C
	}
	n = 19731580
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
	f = 19731580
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
	ah = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(u+-4))) = 19619644
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = 19619644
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
	ak = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < ak {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = ak + 1
J:
	*(*int32)(unsafe.Add(a, uint32(f+16+aj<<2))) = 19619644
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
		Fn4503(m, 16937735, 40)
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
	Fn2386(m, t)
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
	Y = Fn4493(m)
	a = m.M
	if Y != 0 {
		k = Y
		goto M
	}
	goto m
l:
	X = Fn4590(m, 19637168, b)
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
		Fn4503(m, 16937735, 40)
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
	Fn2386(m, w)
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
	am = Fn4493(m)
	a = m.M
	if am != 0 {
		l = am
		goto R
	}
	goto o
n:
	al = Fn4590(m, 19637168, b)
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
func Fn4022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aa, f, x, y, ab, ac, z, g, A, B, C, i, D, j, k, ad int32
	var l, r, ae, E, af, F, ag, s, G, n, H, ah, I, o, J, t int32
	var u, ai, K, b, L, aj, v, N, ak, c, h, al, O, P, am, Q int32
	var d, an, w, R, S, T, ao, ap, aq, ar, e, as, U, V, p, q int32
	var W, at, X, Y, au, Z int32
	_, _ = ac, ap
	aa = m.G0
	f = aa - 48
	m.G0 = f
	if l2 < 11 {
		goto g
	}
	x = Fn2579(m, l2<<2+4)
	a = m.M
	if x == 0 {
		goto h
	}
	y = x + 4
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	g = y
i:
	A = 3
	B = l2 & A
	if uint32(l2+-1) < uint32(A) {
		G = 0
		goto j
	}
	C = 0
	i = C
	D = C
k:
	j = g + i
	k = l1 + i
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	l = -2
	*(*int32)(unsafe.Add(a, uint32(j))) = ad & l
	r = 4
	ae = *(*int32)(unsafe.Add(a, uint32(k+r)))
	*(*int32)(unsafe.Add(a, uint32(j+r))) = ae & l
	E = 8
	af = *(*int32)(unsafe.Add(a, uint32(k+E)))
	*(*int32)(unsafe.Add(a, uint32(j+E))) = af & l
	F = 12
	ag = *(*int32)(unsafe.Add(a, uint32(k+F)))
	*(*int32)(unsafe.Add(a, uint32(j+F))) = ag & l
	s = D + r
	if l2&-4 != s {
		i = i + 16
		D = s
		goto k
	}
	if B == 0 {
		o = g
		goto c
	}
	G = s
j:
	n = G << 2
	H = B
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	*(*int32)(unsafe.Add(a, uint32(g+n))) = ah & -2
	I = H + -1
	if I != 0 {
		n = n + 4
		H = I
		goto l
	}
	o = g
c:
	J = -2
	t = l0 & J
	u = l3 & J
	if u == 0 {
		K = l2
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+8)))
	K = l2 - ai
m:
	b = Fn899(m, t, o, K|-2147483648, u)
	a = m.M
	L = o + -4
	if L == f {
		goto n
	}
	Fn2582(m, L)
	a = m.M
n:
	if l4 != 0 {
		goto o
	}
	e = b
a:
	if l3&1 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = as + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, l3)
	a = m.M
d:
	if l2+-1 < 0 {
		goto p
	}
	V = l2
	p = l2<<2 + l1 + -4
q:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if q&W != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	X = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto e
	}
	Fn2323(m, q)
	a = m.M
e:
	Y = V + -1
	if 0 < Y {
		V = Y
		p = p + -4
		goto q
	}
p:
	if l0&1 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = au + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	if Z != 0 {
		goto f
	}
	Fn2323(m, l0)
	a = m.M
f:
	m.G0 = f + 48
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	z = f | 4
	if l2 < 1 {
		o = z
		goto c
	}
	g = z
	goto i
h:
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = Fn1228(m, ab)
	a = m.M
	e = 0
	goto a
o:
	if l2 != 0 {
		goto r
	}
	v = 19659088
s:
	if b != 0 {
		goto t
	}
	N = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	h = Fn4461(m, l7)
	a = m.M
	al = Fn4941(m, l6, l7, 17, l5, l6, 4, c)
	a = m.M
	if al == N {
		goto u
	}
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	m.G0 = c + 32
	e = 0
	goto a
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = aj & -2
	goto s
t:
	am = m.G0
	Q = 32
	d = am - Q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	an = Fn4941(m, l6, l7, 16, l5, l6, 4, d)
	a = m.M
	m.G0 = d + Q
	if an <= -1 {
		goto v
	}
	e = b
	goto a
u:
	Fn4451(m, l7, h)
	a = m.M
	goto b
v:
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		e = w
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		e = w
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[40]))
	if T == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, _consts[41]))
	ap = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, ao)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+24)))
	m.T0[ar].(func(*base.Module, int32))(m, b)
	a = m.M
	e = w
	goto a
}
func Fn4087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, f, j, aE, H, o, p, I, J, K, q, L, aF, N, r, s int32
	var t, u, aG, e, v, aH, aI, aJ, O, P, g, aK, Q, R, aL, S int32
	var aM, T, U, aN, V, W, X, aO, i, Y, Z, aa, k, l, w, ab int32
	var ac, ad, aP, ae, aQ, aR, n, af, ag, aS, aT, ah, ai, h, aj, aU int32
	var aV, ak, aW, al, aX, am, an, b, ao, aY, aZ, a0, x, a1, a2, a3 int32
	var ap, aq, a4, y, a5, z, ar, A, B, as, at, au, C, av, a6, aw int32
	var D, E, a7, ax, F, ay, az, a8, a9, ba, bb, d, G, aA, aB, aC int32
	var bc, bd, be, bf, c int32
	_, _, _ = aN, a9, bd
	aD = m.G0
	f = aD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19614240 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if aE&536870912 != 0 {
		goto i
	}
	H = 19614240
	o = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if o != 0 {
		goto s
	}
	p = j
t:
	if p != H {
		goto u
	}
	s = 1
j:
	if s == 0 {
		goto v
	}
i:
	t = 19699392
	u = f + 12
	aG = m.G0
	e = aG - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 19614240 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aH&536870912 != 0 {
		goto b
	}
	aI = Fn2866(m, v, 19614240)
	a = m.M
	if aI != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
k:
	m.G0 = e + 16
	if 0 <= w {
		goto l
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ag == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if aS != 0 {
		c = -1
		goto a
	}
w:
	aT = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+56)))
	if ai == aT {
		goto x
	}
	h = ai
y:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < aj {
		goto z
	}
	if aj == 1 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = aV & -2
	aW = *(*int32)(unsafe.Add(a, uint32(ak+120)))
	if uint32(ak+aW<<1+128) <= uint32(aU) {
		goto n
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if al != 0 {
		h = al
		goto y
	}
x:
	aX = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	am = aX + 3844
A:
	an = -1
	b = *(*int32)(unsafe.Add(a, uint32(am)))
	if b == 0 {
		c = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 1
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&32 == 0 {
		goto C
	}
	a0 = 19699392
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if a1&32 != 0 {
		goto D
	}
	if x == 19614240 {
		goto E
	}
	a2 = Fn2866(m, x, 19614240)
	a = m.M
	if a2 == 0 {
		goto F
	}
E:
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a3, 16789825)
	a = m.M
	y = -1
o:
	if y < 0 {
		goto c
	}
	d = b
p:
	if l2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	c = 0
a:
	m.G0 = f + 16
	return c
l:
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if af != 0 {
		d = af
		goto p
	}
	goto m
v:
	ab = 19699392
	ac = f + 12
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ad == 19611248 {
		goto H
	}
	if ad != 19614240 {
		goto I
	}
H:
	aP = Fn1954(m, l1, ab, ac)
	a = m.M
	n = aP
d:
	if n <= -1 {
		goto m
	}
	goto l
e:
	s = r
	goto j
s:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if K < 1 {
		r = J
		goto e
	}
	q = o + 16
	L = K
J:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if aF == H {
		goto K
	}
	N = L + -1
	if N == 0 {
		r = J
		goto e
	}
	q = q + 4
	L = N
	goto J
L:
	r = 0
	goto e
u:
	I = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if I != 0 {
		p = I
		goto t
	}
	goto L
K:
	s = 1
	goto j
b:
	aJ = *(*int32)(unsafe.Add(a, _consts[89]))
	if aJ != 19646544 {
		goto M
	}
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	if O != -1 {
		X = O
		goto q
	}
M:
	P = Fn2347(m, t)
	a = m.M
	if P != -1 {
		X = P
		goto q
	}
	g = Fn4477(m)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if aK == Q {
		goto N
	}
	Fn4456(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto k
q:
	aO = Fn1934(m, l1, t, X, e+12)
	a = m.M
	if aO != -3 {
		goto O
	}
	k = 0
	l = -1
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	w = l
	goto k
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R != 19614240 {
		goto P
	}
	T = 17017318
	U = Q
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	aN = Fn4454(m, U, T, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
	goto f
P:
	aL = Fn2866(m, R, 19614240)
	a = m.M
	if aL != 0 {
		goto R
	}
	S = 17017359
S:
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	T = S
	U = aM
	goto Q
R:
	S = 17017318
	goto S
O:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		Y = 0
		k = Y
		l = Y
		goto g
	}
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		k = i
		l = Z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	k = i
	l = Z
	goto g
I:
	ae = Fn506(m, l1, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	if ae != 0 {
		n = 1
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[39]))
	aR = Fn4474(m, aQ)
	a = m.M
	if aR == 0 {
		n = -1
		goto d
	}
	Fn4479(m)
	a = m.M
	n = 0
	goto d
n:
	am = h + 16
	goto A
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		c = an
		goto a
	}
	F = -1
	ay = ax + F
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		c = F
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[40]))
	if az == 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[41]))
	a9 = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, a8)
	a = m.M
T:
	ba = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+24)))
	m.T0[bb].(func(*base.Module, int32))(m, b)
	a = m.M
	c = F
	goto a
C:
	a5 = Fn512(m, l1, 19699392, b)
	a = m.M
	if -1 < a5 {
		d = b
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 19614240 {
		goto U
	}
	ar = 19614240
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto V
	}
	B = z
W:
	if B != ar {
		goto X
	}
	E = 1
r:
	if E == 0 {
		goto c
	}
U:
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a7, 16812892)
	a = m.M
	goto c
D:
	ap = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
Z:
	a4 = Fn1946(m, l1, a0, b)
	a = m.M
	y = a4
	goto o
F:
	Fn4503(m, 16937485, 2799)
	a = m.M
	y = -1
	goto o
h:
	E = D
	goto r
V:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if au < 1 {
		D = at
		goto h
	}
	C = A + 16
	av = au
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a6 == ar {
		goto ab
	}
	aw = av + -1
	if aw == 0 {
		D = at
		goto h
	}
	C = C + 4
	av = aw
	goto aa
ac:
	D = 0
	goto h
X:
	as = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if as != 0 {
		B = as
		goto W
	}
	goto ac
ab:
	E = 1
	goto r
G:
	G = 0
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		c = G
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		c = G
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[40]))
	if aC == 0 {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, _consts[41]))
	bd = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, bc)
	a = m.M
ad:
	be = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+24)))
	m.T0[bf].(func(*base.Module, int32))(m, d)
	a = m.M
	c = G
	goto a
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, N, aw, O, ax, ay, P, az, bC, q, bD, c, t, bE, bF int32
	var aA, bG, bH, aB, aC, aD, Q, bI, r, bJ, bK, bL, bM, bN, bO, bP int32
	var aE, bQ, bR, bS, bT, aF, R, aG, e, bU, S, u, aH, bV, aI, f int32
	var aJ, T, bW, bX, aK, bY, aL, aM, v, U, aN, bZ, b0, V, b1, w int32
	var aO, b2, aP, g, aQ, W, b3, b4, aR, b5, aS, aT, x, X, p, b6 int32
	var s, b7, b8, b9, aU, aV, Y, ca, Z, y, aW, cb, aX, h, aY, aa int32
	var cc, cd, aZ, ce, a0, a1, z, ab, cf, ac, A, a2, cg, a3, i, a4 int32
	var ad, ch, ci, a5, cj, a6, a7, B, ae, ck, af, C, a8, a9, cl, ba int32
	var j, bb, ag, cm, cn, bc, co, bd, be, D, ah, cp, ai, E, bf, cq int32
	var bg, k, bh, aj, cr, cs, bi, ct, bj, bk, F, ak, cu, al, G, am int32
	var bl, cv, l, bm, an, cw, cx, bn, cy, bo, bp, H, ao, cz, ap, I int32
	var aq, bq, cA, n, br, ar, cB, cC, bs, cD, bt, bu, J, as, cE, at int32
	var K, bv, cF, bw, o, bx, au, cG, cH, by, cI, bz, bA, L, av, d int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	_, _ = bO, bT
	bB = m.G0
	b = bB - 144
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	if N == 0 {
		p = l3
		goto n
	}
	aw = l2 + 48
	O = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = O - N
	if O <= ax {
		goto o
	}
	ay = 2
	P = O<<(uint(ay)%32) - N<<(uint(ay)%32) + 16
	az = ax
p:
	bC = *(*int32)(unsafe.Add(a, uint32(l2+72)))
	q = *(*int32)(unsafe.Add(a, uint32(bC+P)))
	bD = m.G0
	c = bD - 64
	m.G0 = c
	t = Fn4248(m, l0, q)
	a = m.M
	switch t + 1 {
	case 0:
		e = t
		goto b
	default:
	case 6:
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+744)))
	aB = Fn1956(m, bH, q)
	a = m.M
	if aB == 0 {
		goto c
	}
	aC = aB
r:
	aD = Fn1790(m, aC)
	a = m.M
	if aD != -1 {
		e = aD
		goto b
	}
c:
	Q = -1
	bI = Fn4469(m)
	a = m.M
	if bI != 0 {
		e = Q
		goto b
	}
	r = Fn1007(m, l2)
	a = m.M
	if r != 0 {
		goto s
	}
	Fn4479(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+720)))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bM
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	bN = *(*int32)(unsafe.Add(a, _consts[10]))
	bO = Fn4454(m, bN, 16962221, c)
	a = m.M
	e = Q
b:
	m.G0 = c + 64
	if e == -1 {
		d = -1
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	S = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	u = -1
	aH = b + 128
	bV = m.G0
	aI = 16
	f = bV - aI
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	aJ = S + 8
	cL = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cL
	T = S + aI
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	bX = Fn4148(m, f, bW+1)
	a = m.M
	if bX == u {
		U = u
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(S+12))) = bY
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aM
	if aM == 0 {
		U = u
		goto d
	}
	v = aK + aL*44
	*(*int32)(unsafe.Add(a, uint32(v))) = 261
	*(*int32)(unsafe.Add(a, uint32(v+4))) = e
	cM = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = cN
	U = 0
d:
	m.G0 = f + 16
	if U == -1 {
		d = u
		goto a
	}
	aN = az + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if aN < bZ {
		P = P + 4
		az = aN
		goto p
	}
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	w = -1
	aO = b + 112
	b2 = m.G0
	aP = 16
	g = b2 - aP
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	aQ = V + 8
	cQ = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cQ
	W = V + aP
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	b4 = Fn4148(m, g, b3+1)
	a = m.M
	if b4 == w {
		X = w
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = b5
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aT
	if aT == 0 {
		X = w
		goto e
	}
	x = aR + aS*44
	*(*int32)(unsafe.Add(a, uint32(x))) = 49
	*(*int32)(unsafe.Add(a, uint32(x+4))) = b1
	cR = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = cS
	X = 0
e:
	m.G0 = g + 16
	if X == -1 {
		d = w
		goto a
	}
	p = l3 | 8
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	s = Fn4236(m, b6, l2, 1)
	a = m.M
	if s != 0 {
		goto t
	}
	Y = -1
u:
	if 0 <= Y {
		goto v
	}
	d = -1
a:
	m.G0 = b + 144
	return d
q:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+740)))
	aA = Fn1956(m, bF, q)
	a = m.M
	if aA != 0 {
		aC = aA
		goto r
	}
	goto c
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	aE = 48
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+720)))
	*(*int32)(unsafe.Add(a, uint32(c+aE))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bP
	bS = *(*int32)(unsafe.Add(a, _consts[10]))
	bT = Fn4454(m, bS, 16962221, c+32)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		e = Q
		goto b
	}
	R = -1
	aG = aF + R
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		e = R
		goto b
	}
	Fn2323(m, r)
	a = m.M
	e = R
	goto b
v:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Z = *(*int32)(unsafe.Add(a, uint32(ca+28)))
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	y = -1
	aW = b + 96
	cb = m.G0
	aX = 16
	h = cb - aX
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	aY = Z + 8
	cV = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cV
	aa = Z + aX
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	cd = Fn4148(m, h, cc+1)
	a = m.M
	if cd == y {
		ab = y
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = ce
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	if a1 == 0 {
		ab = y
		goto f
	}
	z = aZ + a0*44
	*(*int32)(unsafe.Add(a, uint32(z))) = 81
	*(*int32)(unsafe.Add(a, uint32(z+4))) = Y
	cW = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(z+16))) = cX
	ab = 0
f:
	m.G0 = h + 16
	if ab == -1 {
		d = y
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	A = -1
	a2 = b + 80
	cg = m.G0
	a3 = 16
	i = cg - a3
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	a4 = ac + 8
	c0 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(i))) = c0
	ad = ac + a3
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	ci = Fn4148(m, i, ch+1)
	a = m.M
	if ci == A {
		ae = A
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = cj
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7
	if a7 == 0 {
		ae = A
		goto g
	}
	B = a5 + a6*44
	*(*int32)(unsafe.Add(a, uint32(B))) = 21
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
	c1 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(B+16))) = c2
	ae = 0
g:
	m.G0 = i + 16
	if ae == -1 {
		d = A
		goto a
	}
	if p&8 == 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	af = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	C = -1
	a8 = 8
	a9 = b + 64
	cl = m.G0
	ba = 16
	j = cl - ba
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	bb = af + a8
	c5 = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(j))) = c5
	ag = af + ba
	cm = *(*int32)(unsafe.Add(a, uint32(ag)))
	cn = Fn4148(m, j, cm+1)
	a = m.M
	if cn == C {
		ah = C
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(af+12))) = co
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = be
	if be == 0 {
		ah = C
		goto h
	}
	D = bc + bd*44
	*(*int32)(unsafe.Add(a, uint32(D))) = 107
	*(*int32)(unsafe.Add(a, uint32(D+4))) = a8
	c6 = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(D+8))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(D+16))) = c7
	ah = 0
h:
	m.G0 = j + 16
	if ah == -1 {
		d = C
		goto a
	}
w:
	if p&4 == 0 {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ai = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	E = -1
	bf = b + 48
	cq = m.G0
	bg = 16
	k = cq - bg
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	bh = ai + 8
	da = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(k))) = da
	aj = ai + bg
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	cs = Fn4148(m, k, cr+1)
	a = m.M
	if cs == E {
		ak = E
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = ct
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	if bk == 0 {
		ak = E
		goto i
	}
	F = bi + bj*44
	*(*int32)(unsafe.Add(a, uint32(F))) = 107
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 4
	db = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(F+8))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(F+16))) = dc
	ak = 0
i:
	m.G0 = k + 16
	if ak == -1 {
		d = E
		goto a
	}
x:
	if p&16 == 0 {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	al = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	G = -1
	am = 16
	bl = b + 32
	cv = m.G0
	l = cv - am
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	bm = al + 8
	df = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l))) = df
	an = al + am
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	cx = Fn4148(m, l, cw+1)
	a = m.M
	if cx == G {
		ao = G
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(al+12))) = cy
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bp
	if bp == 0 {
		ao = G
		goto j
	}
	H = bn + bo*44
	*(*int32)(unsafe.Add(a, uint32(H))) = 107
	*(*int32)(unsafe.Add(a, uint32(H+4))) = am
	dg = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(H+8))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(H+16))) = dh
	ao = 0
j:
	m.G0 = l + 16
	if ao == -1 {
		d = G
		goto a
	}
y:
	if p&2 == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ap = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	I = -1
	aq = 16
	bq = b + aq
	cA = m.G0
	n = cA - aq
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	br = ap + 8
	dk = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dk
	ar = ap + aq
	cB = *(*int32)(unsafe.Add(a, uint32(ar)))
	cC = Fn4148(m, n, cB+1)
	a = m.M
	if cC == I {
		as = I
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	cD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = cD
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu
	if bu == 0 {
		as = I
		goto k
	}
	J = bs + bt*44
	*(*int32)(unsafe.Add(a, uint32(J))) = 107
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 2
	dl = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(J+8))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(J+16))) = dm
	as = 0
k:
	m.G0 = n + 16
	if as == -1 {
		d = I
		goto a
	}
z:
	if p&1 == 0 {
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	at = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = do
	K = -1
	bv = 1
	cF = m.G0
	bw = 16
	o = cF - bw
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	bx = at + 8
	dp = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dp
	au = at + bw
	cG = *(*int32)(unsafe.Add(a, uint32(au)))
	cH = Fn4148(m, o, cG+bv)
	a = m.M
	if cH == K {
		av = K
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = cI
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bA
	if bA == 0 {
		av = K
		goto l
	}
	L = by + bz*44
	*(*int32)(unsafe.Add(a, uint32(L))) = 107
	*(*int32)(unsafe.Add(a, uint32(L+4))) = bv
	dq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(L+8))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(L+16))) = dr
	av = 0
l:
	m.G0 = o + 16
	if av == -1 {
		d = K
		goto a
	}
A:
	d = 0
	goto a
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+728)))
	b9 = Fn4234(m, b8, s)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto m
	}
	Fn2323(m, s)
	a = m.M
m:
	Y = b9
	goto u
}
func Fn4196(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = Fn4150(m, l0, l1)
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
	a6 = Fn4148(m, g, a5+1)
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
	aX = Fn4196(m, l0, aW)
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
	as = Fn4150(m, l0, h)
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
	aA = Fn4148(m, d, az+1)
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
	aC = Fn4150(m, l0, i)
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
	aK = Fn4148(m, e, aJ+1)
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
	aM = Fn4150(m, l0, j)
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
	aU = Fn4148(m, f, aT+1)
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
func Fn4233(m *base.Module, l0 int32) int32 {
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
	aa = 16792353
	G = 16797582
	if u == 0 {
		v = G
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if a3 != 19576388 {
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
	a4 = Fn9534(m, aa, I)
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
	aG = 19725508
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
	bO = Fn4454(m, bN, 16951421, l)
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
	Fn2323(m, b)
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
	Fn3451(m, c+12, b0)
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
	o = Fn5561(m, bf, bg)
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
	bk = Fn1954(m, bj, o, p+af)
	a = m.M
	if bk < ae {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == 0 {
		ak = ae
		goto o
	}
	ah = Fn1790(m, ag)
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
	Fn2323(m, P)
	a = m.M
p:
	if -1 < ah {
		ak = ah
		goto o
	}
	bl = Fn4469(m)
	a = m.M
	if bl != 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bm, 16868393)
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
	Fn2323(m, o)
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
	an = 19697512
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
	bt = Fn4454(m, bs, 16951421, j)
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
	Fn4467(m, a6, v)
	a = m.M
	w = a5
	goto j
i:
	v = 16898171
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
	ac = 16792353
	K = 16797582
	if x == 0 {
		y = K
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ba != 19576388 {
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
	bb = Fn9534(m, ac, N)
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
	Fn4467(m, bd, y)
	a = m.M
	O = bc
	goto s
r:
	y = 16898171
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
	Fn3245(m, aC)
	a = m.M
	bG = Fn3325(m, aC, 16946424, c)
	a = m.M
	if -1 < bG {
		goto G
	}
	Fn3249(m, k+12)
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
	Fn2323(m, f)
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
	ao = *(*int32)(unsafe.Add(a, _consts[95]))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if bu&16 == 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(ao+12)))
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = bv
		bw = 0
		bx = *(*int32)(unsafe.Add(a, _consts[2]))
		by = Fn4454(m, bx, 16835249, j+16)
		a = m.M
		h = bw
		goto c
	}
	if d == 19697544 {
		bz = Fn3336(m, an)
		a = m.M
		h = bz
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	R = *(*int32)(unsafe.Add(a, _consts[96]))
	if !(z <= R^2147483647) {
		bA = 0
		bB = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, bB, 16800623)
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
	au = *(*int32)(unsafe.Add(a, _consts[97]))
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
	B = Fn3297(m, R+z, az)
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
	bC = Fn3298(m, B, q, d, q, z, q)
	a = m.M
	bD = Fn3298(m, B, z, an, q, R, q)
	a = m.M
	h = B
	goto c
G:
	bH = Fn3264(m, k+12)
	a = m.M
	T = bH
	goto H
x:
	aH = *(*int32)(unsafe.Add(a, _consts[92]))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if bP&16 == 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = bQ
		bR = 0
		bS = *(*int32)(unsafe.Add(a, _consts[2]))
		bT = Fn4454(m, bS, 16835249, l+16)
		a = m.M
		i = bR
		goto b
	}
	if b == 19697544 {
		bU = Fn3336(m, aG)
		a = m.M
		i = bU
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	U = *(*int32)(unsafe.Add(a, _consts[93]))
	if !(C <= U^2147483647) {
		bV = 0
		bW = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, bW, 16800623)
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
	aN = *(*int32)(unsafe.Add(a, _consts[94]))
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
	E = Fn3297(m, U+C, aS)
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
	bX = Fn3298(m, E, s, b, s, C, s)
	a = m.M
	bY = Fn3298(m, E, C, aG, s, U, s)
	a = m.M
	i = E
	goto b
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if bC == 19646544 {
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
	a9 = 16942986
	ai = 0
	ba = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ba&64 == ai {
		aj = ai
		goto o
	}
	bG = Fn9540(m, a9)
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
	bI = Fn9530(m, bc, a9, bb)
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
	b = Fn3380(m, bK, 0)
	a = m.M
	if b == 0 {
		c = bd
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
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
	an = 16819441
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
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
	ar = 16807461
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
	at = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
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
	av = 16863577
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
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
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
	az = 16785974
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
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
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
	aD = 16790252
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
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
	aH = 16855371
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
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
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
	aL = 16812584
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
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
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
	aP = 16965834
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
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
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
	aT = 16849292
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
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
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
	aX = 16810651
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
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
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
	a1 = 16821383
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
	Fn4467(m, bp, 16913101)
	a = m.M
M:
	bN = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(j+12)))
	br = 1
	bP = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bQ = *(*int32)(unsafe.Add(a, uint32(j+20)))
	Fn4518(m, l1, bN, bO+br, bP, bQ+br)
	a = m.M
	c = 0
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	bM = Fn4454(m, bp, 16928760, k)
	a = m.M
	goto M
}
func Fn4892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, e, g, h, C, i, j, k, l, n, o, p, q, D, r, E int32
	var s, F, t, G, u, H, I, J, v, K, L, N, f, O, P, b int32
	var w, x, c, Q, R, d, S, T, U, y, z, A int32
	var V, W int64
	B = m.G0
	e = B - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = g
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h == -1 {
		goto e
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = base.B2i32(h == C)
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1+124)))
	if i == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = i
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	if j == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	if k == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = k
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1+140)))
	if l == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = l
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1+144)))
	if n == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = n
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	if o == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = o
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1+156)))
	if p == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = p
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1+212)))
	if q == -1 {
		goto m
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = base.B2i32(q == D)
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	if r == -1 {
		goto n
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = base.B2i32(r == E)
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	if s == -1 {
		goto o
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = base.B2i32(s == F)
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1+148)))
	if t == -1 {
		goto p
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = base.B2i32(t == G)
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1+160)))
	if u == -1 {
		goto q
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = base.B2i32(u == H)
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if I != 0 {
		goto r
	}
	v = 1
s:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = v
	L = *(*int32)(unsafe.Add(a, uint32(l1+164)))
	if L == K {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	if N != 0 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O | 64
	b = 2
	w = 19570188
	x = 19570196
u:
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	if b != 2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R | 64
w:
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = -1
	if b != 2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T | 64
a:
	V = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[124]))) = V
	U = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[125]))) = U
	W = *(*int64)(unsafe.Add(a, uint32(l1+88)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	y = Fn4871(m, 19666900, e+8, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	z = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(y) >> (uint(z) % 32))
	A = y >> (uint(z) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A & 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A & 16889871
	m.G0 = e + 16
	return
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	v = base.B2i32(J != 0)
	goto s
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	if P == 0 {
		goto a
	}
	b = 1
	w = 19570196
	x = 19570192
	goto u
v:
	if 1 < uint32(b) {
		goto w
	}
	if b != 1 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if Q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10
	goto b
x:
	if 1 < uint32(b) {
		goto a
	}
	if b != 1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if S == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 10
	goto c
}
func Fn5163(m *base.Module, l0 int32, l1 int32) {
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
	av = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn9580(m, av)
	a = m.M
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = Fn9555(m, E)
	a = m.M
	if 536870910 < uint32(F) {
		c = D
		goto b
	}
	n = F<<2 + 4
	o = Fn9577(m, n)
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
	*(*int32)(unsafe.Add(a, _consts[126])) = c
	if c == 0 {
		goto a
	}
h:
	G = l1 + 264
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if aw == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn9580(m, ax)
	a = m.M
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	J = Fn9555(m, I)
	a = m.M
	if 536870910 < uint32(J) {
		d = H
		goto c
	}
	p = J<<2 + 4
	q = Fn9577(m, p)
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
	*(*int32)(unsafe.Add(a, _consts[127])) = d
	if d == 0 {
		goto a
	}
j:
	K = l1 + 244
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn9580(m, az)
	a = m.M
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = Fn9555(m, N)
	a = m.M
	if 536870910 < uint32(O) {
		e = L
		goto d
	}
	r = O<<2 + 4
	s = Fn9577(m, r)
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
	*(*int32)(unsafe.Add(a, _consts[128])) = e
	if e == 0 {
		goto a
	}
l:
	P = l1 + 216
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if aA == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn9580(m, aB)
	a = m.M
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	S = Fn9555(m, R)
	a = m.M
	if 536870910 < uint32(S) {
		f = Q
		goto e
	}
	t = S<<2 + 4
	u = Fn9577(m, t)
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
	*(*int32)(unsafe.Add(a, _consts[129])) = f
	if f == 0 {
		goto a
	}
n:
	T = l1 + 224
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if aC == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn9580(m, aD)
	a = m.M
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	W = Fn9555(m, V)
	a = m.M
	if 536870910 < uint32(W) {
		g = U
		goto f
	}
	v = W<<2 + 4
	w = Fn9577(m, v)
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
	*(*int32)(unsafe.Add(a, _consts[130])) = g
	if g == 0 {
		goto a
	}
p:
	X = l1 + 248
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, _consts[131]))
	Fn9580(m, aF)
	a = m.M
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = Fn9555(m, Z)
	a = m.M
	if 536870910 < uint32(aa) {
		h = Y
		goto g
	}
	x = aa<<2 + 4
	y = Fn9577(m, x)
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
	*(*int32)(unsafe.Add(a, _consts[131])) = h
	if h == 0 {
		goto a
	}
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+300)))
	if ab < 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = ab
t:
	aG = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn9580(m, aG)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn9580(m, aI)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = aJ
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
	b = Fn9577(m, ai)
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
	aQ = Fn9555(m, j)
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
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16870884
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
func Fn5298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, i, b, F, j, k, u, G, v, w, H, x, y, l int32
	var f, n, o, p, I, J, z, q, K, d, h, L, A, B, g, e int32
	var N, C, D, O, P int32
	var Q, E, c int64
	_, _, _ = G, L, N
	r = 0
	s = l0 + 3700
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if t != 0 {
		b = t
		goto c
	}
	i = Fn2576(m, 1, 840)
	a = m.M
	if i == 0 {
		D = r
		goto d
	}
	base.MemoryCopy(m, i, int32(17459824), int32(840))
	b = i
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	j = F + 920
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != 0 {
		goto e
	}
	u = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
	if k == 0 {
		goto g
	}
	G = Fn5057(m, j, -1, 0)
	a = m.M
g:
	v = l0 + 3688
	Q = *(*int64)(unsafe.Add(a, uint32(v)))
	E = Q + 1
	*(*int64)(unsafe.Add(a, uint32(v))) = E
	w = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if w&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b+152))) = E
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = H
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	y = b + 776
	l = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int64)(unsafe.Add(a, uint32(b+160))) = c
	*(*int64)(unsafe.Add(a, uint32(b+168))) = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+764))) = f
	*(*int64)(unsafe.Add(a, uint32(b+756))) = c
	n = b + 736
	*(*int32)(unsafe.Add(a, uint32(n))) = 19619645
	*(*int32)(unsafe.Add(a, uint32(b+744))) = l
	*(*int64)(unsafe.Add(a, uint32(b+748))) = c
	*(*int32)(unsafe.Add(a, uint32(b+40))) = x
	*(*int32)(unsafe.Add(a, uint32(b+740))) = f
	*(*int32)(unsafe.Add(a, uint32(b+100))) = l
	*(*int32)(unsafe.Add(a, uint32(b+92))) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b+36))) = x
	*(*int32)(unsafe.Add(a, uint32(b+772))) = 196608
	*(*int32)(unsafe.Add(a, uint32(b+768))) = y
	*(*int32)(unsafe.Add(a, uint32(b+56))) = n
	*(*int32)(unsafe.Add(a, uint32(b+60))) = n
	*(*int32)(unsafe.Add(a, uint32(b+808))) = f
	*(*int64)(unsafe.Add(a, uint32(b+800))) = c
	*(*int64)(unsafe.Add(a, uint32(b+792))) = c
	*(*int64)(unsafe.Add(a, uint32(b+184))) = c
	*(*int64)(unsafe.Add(a, uint32(b+192))) = c
	*(*int64)(unsafe.Add(a, uint32(b+784))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+52))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+836))) = f
	*(*int32)(unsafe.Add(a, uint32(b+116))) = f
	o = b + 828
	*(*int32)(unsafe.Add(a, uint32(b+832))) = o
	p = b + 816
	*(*int32)(unsafe.Add(a, uint32(b+820))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = p
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[135]))))
	if I != 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if J&1 == 0 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 2
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = w | 1
	z = l0 + 3696
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(b+4))) = q
	K = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	d = K + 920
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	L = base.B2i32(h == 1)
	if h == 1 {
		goto l
	}
	A = h
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	if h == 1 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if B&1 == 0 {
		goto b
	}
	g = B
n:
	if g&2 == 0 {
		goto o
	}
	Fn5157(m, d, 1905, d)
	a = m.M
a:
	D = b
d:
	return D
h:
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = Fn9480(m, O)
	a = m.M
	Fn5228(m, P, 1, 16890218, 16923862, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = k
	goto f
l:
	A = 0
	goto m
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto b
o:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = base.B2i32(e == g&255)
	if e == g&255 {
		goto q
	}
	C = e
r:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
	if e == g&255 {
		goto a
	}
	if e&1 != 0 {
		g = e
		goto n
	}
	goto p
q:
	C = 0
	goto r
}
func Fn5519(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4467(m, by, 16949274)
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
	Fn4467(m, cH, 16893507)
	a = m.M
	b = cG
	goto a
F:
	bq = 19619644
	br = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < br {
		b = bq
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = br + 1
	b = bq
	goto a
D:
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	if 1024 < uint64(l) {
		goto G
	}
	I = base.I32_wrap_i64(l)<<4 + 19674560
b:
	b = I
	goto a
C:
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	if 1029 < uint64(f+5) {
		goto H
	}
	G = base.I32_wrap_i64(f)<<4 + 19674560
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
	cw = *(*int32)(unsafe.Add(a, _consts[140]))
	cx = Fn4454(m, cw, 17026883, e)
	a = m.M
	b = cv
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != 0 {
		goto J
	}
	b = 19619644
	goto a
t:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cq)
	bf = e + 15
	if bf == 0 {
		goto K
	}
	bg = 0
	cr = Fn3308(m, bf, 1, 1, bg, bg)
	a = m.M
	bh = cr
L:
	b = bh
	goto a
z:
	bc = Fn9540(m, c)
	a = m.M
	if -1 < bc {
		goto M
	}
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, co, 16876201)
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
	a7 = 19619644
	a8 = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < a8 {
		b = a7
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = a8 + 1
	b = a7
	goto a
q:
	cJ = *(*float64)(unsafe.Add(a, uint32(c)))
	cg = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[137])))
	if av == cg {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[137]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139]))) = ci + -1
	C = av
i:
	Fn2386(m, C)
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
	au = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137])))
	if au == cc {
		goto R
	}
	cd = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[139]))) = ce + -1
	B = au
j:
	Fn2386(m, B)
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
	A = d<<4 + 19674560
d:
	b = A
	goto a
y:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1024 < uint32(w) {
		goto U
	}
	y = w<<4 + 19674560
e:
	b = y
	goto a
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = Fn1784(m, b0)
	a = m.M
	b = b1
	goto a
x:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1024 < uint32(t) {
		goto V
	}
	v = t<<4 + 19674560
f:
	b = v
	goto a
n:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = Fn1784(m, bT)
	a = m.M
	b = bU
	goto a
w:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 1024 < uint32(q) {
		goto W
	}
	s = q<<4 + 19674560
g:
	b = s
	goto a
m:
	bM = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	bN = Fn1784(m, bM)
	a = m.M
	b = bN
	goto a
v:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1024 < uint32(n) {
		goto X
	}
	p = n<<4 + 19674560
h:
	b = p
	goto a
u:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bG = Fn1784(m, bF)
	a = m.M
	b = bG
	goto a
A:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if bE != 0 {
		goto Y
	}
	aG = 19571624
Z:
	b = aG
	goto a
Y:
	aG = 19571608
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
	Fn2386(m, K)
	a = m.M
	L = K
ac:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = n
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(L+aI))) = aI
	p = L
	goto h
aa:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto ad
	}
	bL = Fn4493(m)
	a = m.M
	p = 0
	goto h
ab:
	o = Fn2589(m, 16)
	a = m.M
	if o == 0 {
		bK = Fn4493(m)
		a = m.M
		p = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	aH = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aH + 1
ae:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	L = o
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	aJ = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aJ + 1
af:
	Fn2386(m, g)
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
	Fn2386(m, O)
	a = m.M
	P = O
aj:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = q
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(P+aM))) = aM
	s = P
	goto g
ah:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto ak
	}
	bS = Fn4493(m)
	a = m.M
	s = 0
	goto g
ai:
	r = Fn2589(m, 16)
	a = m.M
	if r == 0 {
		bR = Fn4493(m)
		a = m.M
		s = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19610276
	aL = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aL + 1
al:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	P = r
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	aN = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aN + 1
am:
	Fn2386(m, h)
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
	Fn2386(m, R)
	a = m.M
	S = R
aq:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = t
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(S+aQ))) = aQ
	v = S
	goto f
ao:
	i = Fn2589(m, 20)
	a = m.M
	if i != 0 {
		goto ar
	}
	bZ = Fn4493(m)
	a = m.M
	v = 0
	goto f
ap:
	u = Fn2589(m, 16)
	a = m.M
	if u == 0 {
		bY = Fn4493(m)
		a = m.M
		v = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	aP = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aP + 1
as:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	S = u
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	aR = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aR + 1
at:
	Fn2386(m, i)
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
	Fn2386(m, U)
	a = m.M
	V = U
ax:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = w
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(V+aU))) = aU
	y = V
	goto e
av:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto ay
	}
	b6 = Fn4493(m)
	a = m.M
	y = 0
	goto e
aw:
	x = Fn2589(m, 16)
	a = m.M
	if x == 0 {
		b5 = Fn4493(m)
		a = m.M
		y = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 19610276
	aT = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aT + 1
az:
	Fn2386(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	V = x
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	aV = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aV {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aV + 1
aA:
	Fn2386(m, j)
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
	Fn2386(m, X)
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
	k = Fn2589(m, 20)
	a = m.M
	if k != 0 {
		goto aF
	}
	cb = Fn4493(m)
	a = m.M
	A = 0
	goto d
aD:
	z = Fn2589(m, 16)
	a = m.M
	if z == 0 {
		ca = Fn4493(m)
		a = m.M
		A = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 19610276
	aX = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < aX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = aX + 1
aG:
	Fn2386(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1
	Y = z
	goto aE
aF:
	a0 = d >> 31
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	a1 = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < a1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = a1 + 1
aH:
	Fn2386(m, k)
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
	aa = Fn2589(m, 16)
	a = m.M
	if aa == 0 {
		cf = Fn4493(m)
		a = m.M
		a4 = cf
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 19603868
	a3 = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < a3 {
		B = aa
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = a3 + 1
	B = aa
	goto j
P:
	ac = Fn2589(m, 16)
	a = m.M
	if ac == 0 {
		cj = Fn4493(m)
		a = m.M
		a6 = cj
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 19603868
	a5 = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < a5 {
		C = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = a5 + 1
	C = ac
	goto i
O:
	a9 = Fn9540(m, aw)
	a = m.M
	if -1 < a9 {
		goto aJ
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cl, 16876201)
	a = m.M
	bb = ck
aK:
	b = bb
	goto a
aJ:
	ba = 0
	cm = Fn3308(m, aw, a9, 1, ba, ba)
	a = m.M
	bb = cm
	goto aK
M:
	bd = 0
	cp = Fn3308(m, c, bc, 1, bd, bd)
	a = m.M
	be = cp
	goto N
K:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ct, 16884097)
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
	Fn2386(m, ae)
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
	ag = Fn1781(m, ay)
	a = m.M
	if ag != 0 {
		goto aQ
	}
	G = 0
	goto c
aM:
	F = Fn2589(m, 16)
	a = m.M
	if F == 0 {
		cB = Fn4493(m)
		a = m.M
		G = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19610276
	bk = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < bk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = bk + 1
aR:
	Fn2386(m, F)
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
	Fn2386(m, ai)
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
	aA = Fn1781(m, bp)
	a = m.M
	if aA != 0 {
		goto aY
	}
	I = 0
	goto b
aU:
	H = Fn2589(m, 16)
	a = m.M
	if H == 0 {
		cF = Fn4493(m)
		a = m.M
		I = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 19610276
	bn = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < bn {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = bn + 1
aZ:
	Fn2386(m, H)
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
func Fn5580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	A = Fn9516(m, b+32, 1001, l2, l3)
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
	av = Fn4454(m, au, 17030080, b)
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
	Fn2323(m, r)
	a = m.M
d:
	ab = b + 32
	aO = Fn9540(m, ab)
	a = m.M
	aP = Fn9501(m, ab, 1, aO, l1)
	a = m.M
	if uint32(A) <= 1000 {
		goto q
	}
	if k == 0 {
		s = l
		goto k
	}
	aQ = Fn9501(m, 16927257, 13, 1, l1)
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
	Fn2323(m, t)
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
	Fn2323(m, g)
	a = m.M
	goto a
k:
	ac = 16927257
	ad = Fn9540(m, ac)
	a = m.M
	if -1 < ad {
		goto r
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aS, 16876201)
	a = m.M
	f = aR
s:
	if f == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = s
	af = 0
	n = Fn920(m, 19724252, b+1048, -2147483646, af)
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
	Fn2323(m, n)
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
	Fn2323(m, f)
	a = m.M
l:
	if n != 0 {
		g = s
		goto b
	}
t:
	aU = Fn9501(m, 16927257, 13, 1, l1)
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
		az = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4467(m, az, 16899179)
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
	if w == 19614240 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if aB&536870912 != 0 {
		goto g
	}
	aC = Fn2866(m, w, 19614240)
	a = m.M
	if aC != 0 {
		goto g
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	x = -1
m:
	m.G0 = c + 16
	if x != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aJ = *(*int32)(unsafe.Add(a, _consts[38]))
	aK = Fn4454(m, aJ, 16946412, b+16)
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
	if aD != 19646544 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B != -1 {
		K = B
		goto n
	}
x:
	C = Fn2347(m, l0)
	a = m.M
	if C != -1 {
		K = C
		goto n
	}
	d = Fn4477(m)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE == D {
		goto y
	}
	Fn4456(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	x = -1
	goto m
n:
	aI = Fn1934(m, o, l0, K, c+12)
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
	if E != 19614240 {
		goto A
	}
	G = 17017318
	H = D
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aH = Fn4454(m, H, G, c)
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
	Fn2323(m, d)
	a = m.M
	goto h
A:
	aF = Fn2866(m, E, 19614240)
	a = m.M
	if aF != 0 {
		goto C
	}
	F = 17017359
D:
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	G = F
	H = aG
	goto B
C:
	F = 17017318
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
	Q = Fn9540(m, P)
	a = m.M
	if -1 < Q {
		goto E
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aM, 16876201)
	a = m.M
	e = aL
F:
	if e == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = i
	S = 0
	j = Fn920(m, 19724252, b+1048, -2147483646, S)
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
	Fn2323(m, j)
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
	Fn2323(m, e)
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
	aN = Fn3308(m, P, Q, 1, R, R)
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
	aT = Fn3308(m, ac, ad, 1, ae, ae)
	a = m.M
	f = aT
	goto s
}
func Fn5605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, d, e, j, f, v, U, V, b, w, W, X, o, k, x, y int32
	var z, A, p, B, Y, C, Z, D, q, aa, ab, r, ac, g, ad, ae int32
	var af, E, l, n, F, ag, ah, ai, aj, s, c, ak, t, al, am, an int32
	var G, H, ao, u, ap, I, J, K, aq, ar, as, L, N, at, h, au int32
	var O, P, i, av, Q, R int32
	var S int64
	T = m.G0
	d = T - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	j = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+3848))) = j
	if j == 0 {
		goto a
	}
	f = Fn2267(m, 19848864, 1013)
	a = m.M
	if f != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16797810
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16891127
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = d + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16899193
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16891127
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if v == 19619052 {
		goto d
	}
	U = Fn2866(m, v, 19619052)
	a = m.M
	if U != 0 {
		goto d
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	b = 0
m:
	if b == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e+3840))) = b
	if b == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&32 != 0 {
		goto p
	}
o:
	Fn4503(m, 16937485, 4552)
	a = m.M
	q = 0
q:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))) = q
	if q == 0 {
		goto a
	}
	aa = Fn2031(m, b, 16820496, j)
	a = m.M
	if aa < 0 {
		goto a
	}
	ab = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+3892))) = ab
	r = Fn2681(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+3888))) = r
	if r == 0 {
		goto a
	}
	ac = Fn2031(m, b, 16820240, r)
	a = m.M
	if ac < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if -1 < ad {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+56))
	l = ae
e:
	if -1 < l {
		n = l
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 8
	n = -1
s:
	F = 0
	ag = *(*int32)(unsafe.Add(a, _consts[143]))
	ah = Fn9480(m, ag)
	a = m.M
	if n == ah {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = Fn9480(m, ai)
	a = m.M
	if n != aj {
		c = F
		goto f
	}
t:
	s = Fn2328(m, 19603216)
	a = m.M
	if s == 0 {
		c = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s+8))) = n
	c = s
f:
	if c == 0 {
		goto c
	}
	ak = 19721924
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if al&32 != 0 {
		goto u
	}
	if t == 19614240 {
		goto v
	}
	am = Fn2866(m, t, 19614240)
	a = m.M
	if am == 0 {
		goto w
	}
v:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, an, 16789825)
	a = m.M
	u = -1
g:
	if u < 0 {
		goto h
	}
	ap = Fn2031(m, b, 16941702, c)
	a = m.M
	if ap < 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	Fn5606(m, d, l1, b)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(f+8)))
	b = V
	goto m
p:
	o = 0
	k = Fn2003(m, b, o)
	a = m.M
	if k == o {
		D = o
		goto y
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	p = k + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	B = k + -4
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | Y&3
	C = x + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	D = k
y:
	q = D
	goto q
x:
	at = Fn4764(m, l1, f, 16801327, j)
	a = m.M
	if at < 0 {
		goto a
	}
	h = Fn4958(m)
	a = m.M
	if h == 0 {
		goto a
	}
	au = Fn2031(m, b, 16878852, h)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	Fn2323(m, h)
	a = m.M
j:
	if au < 0 {
		goto a
	}
	i = Fn2267(m, 19848916, 1013)
	a = m.M
	if i == 0 {
		goto a
	}
	av = Fn2031(m, b, 16793049, i)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto k
	}
	Fn2323(m, i)
	a = m.M
k:
	if av != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16835519
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16835548
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
r:
	af = Fn9469(m, g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == 0 {
		l = E
		goto e
	}
	Fn9470(m, g)
	a = m.M
	l = E
	goto e
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
u:
	G = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
A:
	ao = Fn1946(m, b, ak, c)
	a = m.M
	u = ao
	goto g
w:
	Fn4503(m, 16937485, 2799)
	a = m.M
	u = -1
	goto g
}
func Fn5803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, g, ag, ah, e, p, ai, q, C, D, r, aj, f, ak, s int32
	var E, F, G, d, al, c, am, h, H, t, an, I, u, J, K, L int32
	var N, O, P, Q, i, b, j, R, S, T, U, V, v, W, w, k int32
	var x, X, l, Y, y, Z, aa, z, n, ao, A, B, o int32
	var ab, ap, aq, ac, ad int64
	_ = aj
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ae != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if af == 1 {
		goto j
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ag != 0 {
		goto a
	}
	if g != 1 {
		goto a
	}
j:
	ah = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	if p == ah {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))) = ai
	o = p
l:
	*(*int32)(unsafe.Add(a, uint32(o+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+12))) = 4294967296
	return o
b:
	*(*int64)(unsafe.Add(a, uint32(B+4))) = 4294967296
	o = B
	goto l
c:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	j = b + 20
	R = d << 2
	if uint32(j+R) <= uint32(j) {
		goto d
	}
	S = R + b + 20
	T = b + 24
	if uint32(T) < uint32(S) {
		goto m
	}
	U = T
n:
	V = (U-b+-21)&-4 + 4
	if V == 0 {
		goto d
	}
	base.MemoryFill(m, j, int32(0), V)
d:
	v = s + 20
	W = v + F<<2
	if uint32(W) <= uint32(v) {
		goto o
	}
	w = f + 20
	k = j
	x = v
p:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if X == 0 {
		goto q
	}
	l = 0
	ab = 0
r:
	Y = k + l
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(w+l))))
	ac = ab + ap + aq*base.I64_extend_i32_u(X)
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(ac)
	ad = int64(uint64(ac) >> 32)
	y = l + 4
	if uint32(w+y) < uint32(w+G<<2) {
		l = y
		ab = ad
		goto r
	}
	*(*uint32)(unsafe.Add(a, uint32(k+y))) = uint32(ad)
q:
	Z = 4
	aa = x + Z
	if uint32(aa) < uint32(W) {
		k = k + Z
		x = aa
		goto p
	}
o:
	if d < 1 {
		A = d
		goto e
	}
	z = d<<2 + b + 16
	n = d
s:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao != 0 {
		A = n
		goto e
	}
	if 1 < n {
		z = z + -4
		n = n + -1
		goto s
	}
	A = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = A
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(i+4))) = c
	b = i
	goto c
g:
	return 0
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aj = base.B2i32(r < g)
	if r < g {
		goto t
	}
	f = l0
u:
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if r < g {
		goto v
	}
	s = l1
w:
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(s+E)))
	G = *(*int32)(unsafe.Add(a, uint32(f+E)))
	d = F + G
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = ak + base.B2i32(al < d)
	if 7 < c {
		goto x
	}
	am = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	H = h + c<<2
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	if t == am {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145]))) = an
	b = t
	goto c
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	C = 3
	if !(288 < uint32((q-e+-6224)>>(uint(C)%32)+C)) {
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = q + 24
		B = q
		goto b
	}
	D = Fn2579(m, 24)
	a = m.M
	if D != 0 {
		B = D
		goto b
	}
	goto g
h:
	P = Fn2579(m, N&-8)
	a = m.M
	if P != 0 {
		Q = O
		i = P
		goto f
	}
	goto g
x:
	N = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(24)))
	O = int32(1) << (uint(c) % 32)
	goto h
t:
	f = l1
	goto u
v:
	s = l0
	goto w
y:
	I = int32(1) << (uint(c) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	J = 3
	K = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(24)))
	L = int32(uint32(K) >> (uint(J) % 32))
	if 288 < uint32((u-h+-6224)>>(uint(J)%32)+L) {
		N = K
		O = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146]))) = u + L<<3
	Q = I
	i = u
	goto f
m:
	U = S
	goto n
}
func Fn5805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, ak, A, B, C, D, E, n, o, F, G, H, al, e, p, am int32
	var q, I, J, r, i, f, an, c, b, ao, j, K, s, ap, L, t int32
	var N, O, P, Q, R, S, T, k, d, U, u, v, w, V, aq, x int32
	var W, g, h, X, Y, Z, l, aa, ab, ac, y, ad, ae, ar int32
	var af, as, at, ag, ah, ai, au, aj int64
	_ = an
	z = 16
	ak = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	B = ak - A
	if B != 0 {
		f = B
		goto c
	}
	C = l0 + 20
	D = A << 2
	E = C + D
	n = D + l1 + 16
d:
	o = E + -4
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if F == G {
		goto e
	}
	if uint32(F) < uint32(G) {
		goto f
	}
	H = 1
g:
	f = H
c:
	an = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	c = l0
i:
	b = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 7 < b {
		goto j
	}
	ao = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	K = j + b<<2
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	if s == ao {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145]))) = ap
	d = s
l:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = U
	*(*int32)(unsafe.Add(a, uint32(d+12))) = int32(uint32(f) >> 31)
	if f < 0 {
		goto m
	}
	u = l1
n:
	v = 20
	w = u + v
	V = 16
	aq = *(*int32)(unsafe.Add(a, uint32(u+V)))
	x = d + v
	W = *(*int32)(unsafe.Add(a, uint32(c+V)))
	g = U
	af = 0
o:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c+g+20))))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(w+g))))
	ag = as - (af + at)
	*(*uint32)(unsafe.Add(a, uint32(x+g))) = uint32(ag)
	ah = int64(uint64(ag)>>32) & 1
	h = g + 4
	if uint32(w+h) < uint32(w+aq<<2) {
		g = h
		af = ah
		goto o
	}
	X = c + h
	Y = c + v + W<<2
	if uint32(X+20) < uint32(Y) {
		goto p
	}
	ac = x + h
q:
	y = ac + -4
	ad = W + 1
r:
	ae = ad + -1
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if ar == 0 {
		y = y + -4
		ad = ae
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ae
	return d
s:
	al = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	if p == al {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))) = am
	i = p
u:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 4294967296
	return i
e:
	if uint32(C) < uint32(o) {
		E = o
		n = n + -4
		goto d
	}
	goto s
f:
	H = -1
	goto g
t:
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	I = 3
	if 288 < uint32((q-e+-6224)>>(uint(I)%32)+I) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = q + 24
	r = q
w:
	*(*int64)(unsafe.Add(a, uint32(r+4))) = 4294967296
	i = r
	goto u
v:
	J = Fn2579(m, 24)
	a = m.M
	if J != 0 {
		r = J
		goto w
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = T
	*(*int32)(unsafe.Add(a, uint32(k+4))) = b
	d = k
	goto l
b:
	S = Fn2579(m, Q&-8)
	a = m.M
	if S != 0 {
		T = R
		k = S
		goto a
	}
	return 0
j:
	Q = int32(int64(int32(4)<<(uint(b)%32)) + int64(int32(24)))
	R = int32(1) << (uint(b) % 32)
	goto b
h:
	c = l1
	goto i
k:
	L = int32(1) << (uint(b) % 32)
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	N = 3
	O = int32(int64(int32(4)<<(uint(b)%32)) + int64(int32(24)))
	P = int32(uint32(O) >> (uint(N) % 32))
	if 288 < uint32((t-j+-6224)>>(uint(N)%32)+P) {
		Q = O
		R = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146]))) = t + P<<3
	T = L
	k = t
	goto a
m:
	u = l0
	goto n
p:
	Z = x + h
	l = 0
	ai = ah
x:
	aa = X + l
	au = int64(*(*uint32)(unsafe.Add(a, uint32(aa+20))))
	aj = au - ai
	*(*uint32)(unsafe.Add(a, uint32(Z+l))) = uint32(aj)
	ab = l + 4
	if uint32(aa+24) < uint32(Y) {
		l = ab
		ai = int64(uint64(aj)>>32) & 1
		goto x
	}
	ac = Z + ab
	goto q
}
func Fn5827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	al = Fn2575(m, T)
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
	Fn2578(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16838304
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
	P = Fn9460(m, e, u+12, g, 0)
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
	aw = Fn2575(m, R)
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
	E = Fn9460(m, p, r+12, q, 0)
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
	as = Fn2575(m, I)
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
	aa = Fn9460(m, F, s+12, F, F)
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
	at = Fn2579(m, I)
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
	ag = Fn9460(m, Q, v+12, Q, Q)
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
	ax = Fn2579(m, R)
	a = m.M
	S = ax
	goto t
l:
	Fn2582(m, h)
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
	am = Fn2579(m, U)
	a = m.M
	if am != 0 {
		U = U + 1
		z = am
		goto B
	}
	c = -1
	goto a
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn9540(m, l0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	if aX == aW {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	a0 = Fn3308(m, l0, H, aY, aZ, 0)
	a = m.M
	c = a0
r:
	if c == 0 {
		d = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = b + 64
	a7 = m.G0
	V = 16
	I = a7 - V
	m.G0 = I
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = U
	a9 = Fn5582(m, a8, 16865454, 16873796, U)
	a = m.M
	m.G0 = I + V
	if a9 < 0 {
		goto B
	}
C:
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, J)
	a = m.M
	ba = m.G0
	K = ba - 16
	m.G0 = K
	W = Fn9258(m, l0, K+12, 19949976, 19949980, 1)
	a = m.M
	X = -1
	if W != X {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	f = X
E:
	m.G0 = K + 16
	if J != 0 {
		goto F
	}
	Fn5245(m, 16932635, 17018182)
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
	Fn9293(m)
	a = m.M
	aI = Fn9197(m, G)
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
	ay = Fn9258(m, l0, R+12, 19949976, 19949980, 1)
	a = m.M
	az = -1
	if ay != az {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	e = az
J:
	m.G0 = R + 16
	if e < 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, _consts[150]))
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
k:
	k = -1
b:
	m.G0 = v + 32
	if k == -1 {
		G = e
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = k & 1
K:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[150]))
	if bO == bN {
		goto P
	}
	d = e
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	if T != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
		a2 = Fn3339(m, l0, H, T, a1)
		a = m.M
		c = a2
		goto r
	}
	a3 = Fn5310(m, p)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+76)))
	a5 = Fn3358(m, a4)
	a = m.M
	a6 = Fn3371(m, l0, H, a5, 0)
	a = m.M
	c = a6
	goto r
s:
	ad = -1
	if ad < f {
		goto Q
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[152]))
	bn = m.G0
	i = bn - 64
	m.G0 = i
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	if z == bl {
		goto R
	}
	if z != 27 {
		goto S
	}
	bp = Fn7545(m)
	a = m.M
	if bp != 0 {
		goto h
	}
S:
	bq = Fn5862(m, z)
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
	bs = Fn5125(m, 17017972, i+16)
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
	Fn2323(m, o)
	a = m.M
t:
	if q == 0 {
		goto h
	}
	r = Fn901(m, bm, q, 0)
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
	Fn2323(m, q)
	a = m.M
u:
	if r == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+4)))
	Fn4458(m, bo, bu, r)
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
	Fn2323(m, r)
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
	Fn2323(m, c)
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
	Fn2323(m, c)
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
	Fn2323(m, c)
	a = m.M
	d = O
	goto a
D:
	bb = *(*int32)(unsafe.Add(a, _consts[153]))
	bc = Fn9234(m, W, bb, l1)
	a = m.M
	f = bc
	goto E
X:
	if -1 < f {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn4587(m, y)
	a = m.M
Y:
	if Y&8 == 0 {
		goto v
	}
	bg = Fn4669(m, y)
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
	Fn5299(m, J)
	a = m.M
	goto X
v:
	bh = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bi = Fn5362(m)
	a = m.M
	if bi == 0 {
		goto x
	}
	bj = Fn5336(m)
	a = m.M
	if bh != bj {
		goto x
	}
	bk = Fn7546(m, y)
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
	Fn2323(m, c)
	a = m.M
y:
	bv = *(*int32)(unsafe.Add(a, _consts[150]))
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
l:
	j = -1
c:
	m.G0 = s + 32
	if j == -1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = j & 1
Z:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[150]))
	if bz == by {
		goto ae
	}
	d = f
	goto a
R:
	br = Fn3310(m, 16839811)
	a = m.M
	o = br
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	bt = Fn5125(m, 17017967, i)
	a = m.M
	q = bt
	goto V
m:
	ax = 0
	bF = *(*int32)(unsafe.Add(a, _consts[152]))
	bG = Fn4495(m, bF, ax, ax)
	a = m.M
	G = f
	goto i
ad:
	*(*int32)(unsafe.Add(a, _consts[54])) = 58
	goto l
ac:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 52
	bx = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aq = Fn9200(m, f, bx&4095)
	a = m.M
	if aq != 0 {
		goto af
	}
	j = 0
	goto c
ab:
	ap = Fn9199(m, f, s+8)
	a = m.M
	if ap == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = ap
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aq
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 58
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	bC = *(*int32)(unsafe.Add(a, 0))
	as = Fn9200(m, f, bC&4095)
	a = m.M
	if as != 0 {
		goto ap
	}
	g = 0
	goto d
al:
	ar = Fn9199(m, f, t+8)
	a = m.M
	if ar == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = ar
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
	*(*int32)(unsafe.Add(a, _consts[54])) = as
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 58
	goto o
aw:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 36
	bE = *(*int32)(unsafe.Add(a, uint32(b+au)))
	aw = Fn9200(m, f, bE&4095)
	a = m.M
	if aw != 0 {
		goto ay
	}
	l = 0
	goto e
av:
	av = Fn9199(m, f, u+8)
	a = m.M
	if av == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = av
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aw
	goto o
I:
	bI = *(*int32)(unsafe.Add(a, _consts[153]))
	bJ = Fn9234(m, ay, bI, l1)
	a = m.M
	e = bJ
	goto J
O:
	*(*int32)(unsafe.Add(a, _consts[54])) = 58
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 20
	bM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aC = Fn9200(m, e, bM&4095)
	a = m.M
	if aC != 0 {
		goto aD
	}
	k = 0
	goto b
M:
	aB = Fn9199(m, e, v+8)
	a = m.M
	if aB == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aB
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aC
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 58
	goto p
aK:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	bR = *(*int32)(unsafe.Add(a, 0))
	aE = Fn9200(m, e, bR&4095)
	a = m.M
	if aE != 0 {
		goto aN
	}
	h = 0
	goto f
aJ:
	aD = Fn9199(m, e, w+8)
	a = m.M
	if aD == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aD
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aE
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 58
	goto q
aU:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 4
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = Fn9200(m, e, bT&4095)
	a = m.M
	if aH != 0 {
		goto aW
	}
	n = 0
	goto g
aT:
	aG = Fn9199(m, e, x+8)
	a = m.M
	if aG == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aG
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aH
	goto q
G:
	*(*int32)(unsafe.Add(a, _consts[54])) = aI
	goto H
}
func Fn6201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn4610(m, l1+16, V, l2, 0, 16847053, 19861072, d+12)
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
	if y == 19619644 {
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
	ab = Fn4454(m, aa, 16825969, b)
	a = m.M
	e = Z
	goto b
a:
	Fn4503(m, 16938006, 1435)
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
	if n == 19618264 {
		t = G
		goto q
	}
	H = 19618264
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
	if O == 19618264 {
		goto g
	}
	ai = Fn2866(m, O, 19618264)
	a = m.M
	if ai != 0 {
		goto g
	}
	Fn4503(m, 16937847, 128)
	a = m.M
	u = 0
u:
	if u != 2353 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 2354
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
	if u != 2355 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 2356
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	u = ak
	goto u
}
func Fn6241(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4503(m, 16937622, 604)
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
	a6 = Fn4454(m, a5, 16922533, j)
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
	P = Fn509(m, l1)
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
	Fn2323(m, g)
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
	Fn4467(m, a7, 16815814)
	a = m.M
	d = ae
	goto a
C:
	if 12 < uint32(b) {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[154])))
	if 1024 < uint32(o) {
		goto E
	}
	q = o<<4 + 19674560
b:
	d = q
	goto a
D:
	r = Fn1784(m, 1)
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
	Fn2386(m, A)
	a = m.M
	B = A
I:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = o
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(B+ag))) = ag
	q = B
	goto b
G:
	k = Fn2589(m, 20)
	a = m.M
	if k != 0 {
		goto J
	}
	bc = Fn4493(m)
	a = m.M
	q = 0
	goto b
H:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		bb = Fn4493(m)
		a = m.M
		q = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	af = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = af + 1
K:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	B = p
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	ah = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = ah + 1
L:
	Fn2386(m, k)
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
	bd = Fn1785(m, at)
	a = m.M
	h = bd
m:
	if h == 0 {
		t = e
		goto n
	}
	C = Fn548(m, e, h)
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
	Fn2323(m, h)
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
	Fn2323(m, e)
	a = m.M
p:
	aD = Fn548(m, c, C)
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
	Fn2323(m, c)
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
	Fn2323(m, aP)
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
	Fn2323(m, c)
	a = m.M
s:
	u = aD
	v = C
	aJ = l
	goto k
l:
	K = ao + f | 1
	s = Fn6242(m, f, K, 32-base.I32_clz(K+-2))
	a = m.M
	if s == 0 {
		h = 0
		goto m
	}
	n = Fn6242(m, K, l, am)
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
	Fn2323(m, s)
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
	Fn2323(m, n)
	a = m.M
g:
	h = au
	goto m
V:
	be = Fn548(m, s, n)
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
	bf = Fn1848(m, i, base.I64_extend_i32_s(aS))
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
	Fn2323(m, i)
	a = m.M
u:
	d = bf
	goto a
}
func Fn6253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	J = Fn4625(m, l1, l2, n, l3, 19862212, 2, 3, n, n, l+16)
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
	z = 19619644
	A = K
h:
	B = z
	i = 19619644
	T = A
r:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn2579(m, 16)
	a = m.M
	if e != 0 {
		goto s
	}
	aE = Fn4493(m)
	a = m.M
	b = 0
c:
	if b == 0 {
		f = U
		goto a
	}
	D = 5
	if B == 19619644 {
		j = D
		goto d
	}
	aH = m.G0
	s = aH - 16
	m.G0 = s
	t = Fn1789(m, B, s+12)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aJ, 16876685)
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
	aO = Fn2340(m, aB, 19724252, ae)
	a = m.M
	if aO < E {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aP != 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aQ, 16889438)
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
	Fn2323(m, b)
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
	x = 19619644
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
	y = Fn2345(m, Q)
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
	d = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
	if d == 0 {
		Fn2582(m, e)
		a = m.M
		aF = Fn4493(m)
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
	o = Fn770(m, 0, 4096)
	a = m.M
	if o == 0 {
		Fn2582(m, e)
		a = m.M
		b = 0
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(V+56)))
	c = Fn4588(m, aG)
	a = m.M
	if c != 0 {
		goto B
	}
	Fn2582(m, e)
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
	Fn2323(m, o)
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
	Fn4583(m, c)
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
	aN = Fn4454(m, aM, 16935388, l)
	a = m.M
	goto b
w:
	if i == 19619644 {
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
	aS = Fn6255(m, V, b, aC)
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
	aZ = Fn817(m, p+12, aY)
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
	r = Fn903(m, a0, q)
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
	Fn2323(m, q)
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
	Fn2323(m, r)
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
		f = 19619644
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = 19619644
	if at == 0 {
		ay = au
		goto x
	}
	f = au
	goto a
C:
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, a1, 16981462)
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
func Fn6510(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, Z, aa, ab, b, d, q, r, s, e, t, u, v, f, w, x int32
	var y, g, z, A, B, h, C, D, E, i, F, G, H, I, c, J int32
	var j, K, L, k, N, O, P, Q, l, R, S, T, n, U, V, W int32
	var o, X, Y int32
	_ = aa
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19619052 {
		goto l
	}
	Z = Fn2866(m, p, 19619052)
	a = m.M
	if Z != 0 {
		goto l
	}
	aa = Fn4492(m)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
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
	Fn2323(m, g)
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
	Fn2323(m, h)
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
	Fn2323(m, i)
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
	Fn2323(m, j)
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
	Fn2323(m, k)
	a = m.M
h:
	Fn2582(m, c)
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
	Fn2323(m, l)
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
	Fn2323(m, n)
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
	Fn2323(m, o)
	a = m.M
k:
	return 0
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = ab
	goto m
}
func Fn6597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, as, z, at, J, au, K, av, L, N, A, aw, O, ax, P, ay int32
	var Q, az, aA, aB, aC, j, B, aD, aE, k, aF, R, d, S, aG, l int32
	var C, aH, aI, n, aJ, T, e, U, D, aK, o, E, aL, aM, p, aN int32
	var V, f, W, aO, q, F, aP, aQ, r, aR, X, g, Y, aS, s, G int32
	var aT, aU, t, aV, Z, h, aa, aW, aX, aY, u, H, aZ, a0, v, a1 int32
	var ab, i, ac int32
	var a2, ad, c, a3, ae, b, w, af, ag, ah, x, ai, aj, ak, al, am float64
	var an, ao, ap, aq, y float64
	var ar int64
	if l2 == 2 {
		goto l
	}
	I = 2
	as = Fn4626(m, 16782489, l2, I, I)
	a = m.M
	if as == 0 {
		return 0
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if at != 19603868 {
		goto m
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(z+8)))
	c = a2
b:
	N = 4
	A = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	aw = *(*int32)(unsafe.Add(a, uint32(A+N)))
	if aw != 19603868 {
		goto n
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(A+8)))
	b = a3
c:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = az
	ar = base.I64_reinterpret_f64(b)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto d
	}
	if 18437736874454810623 < uint64(ar<<1) {
		goto d
	}
	w = Fn9446(m, c, b)
	a = m.M
	if uint64(base.I64_reinterpret_f64(w)<<1) < 18437736874454810624 {
		y = w
		goto a
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto o
	}
	if base.F64_eq(w, w) != 0 {
		goto p
	}
o:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = 18
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aB, 16838176)
	a = m.M
	return aA
m:
	ad = Fn1450(m, z)
	a = m.M
	if base.F64_ne(ad, float64(-1)) != 0 {
		c = ad
		goto b
	}
	J = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if K == J {
		L = J
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = av
q:
	if L == 0 {
		c = float64(-1)
		goto b
	}
	return 0
n:
	ae = Fn1450(m, A)
	a = m.M
	if base.F64_ne(ae, float64(-1)) != 0 {
		b = ae
		goto c
	}
	O = 0
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if P == O {
		Q = O
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ay
r:
	if Q == 0 {
		b = float64(-1)
		goto c
	}
	return 0
a:
	aY = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	if H == aY {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139]))) = a0 + -1
	i = H
e:
	Fn2386(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i+8))) = y
	ac = i
t:
	return ac
f:
	ao = float64(0)
	if base.F64_lt(b, ao) != 0 {
		goto u
	}
	ap = ao
v:
	if base.F64_lt(x, float64(1)) != 0 {
		goto w
	}
	aq = float64(0)
x:
	y = aq
	goto a
p:
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = 68
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aX, 16838435)
	a = m.M
	return aW
d:
	if base.F64_eq(c, c) != 0 {
		goto y
	}
	if base.F64_eq(b, float64(0)) != 0 {
		goto z
	}
	af = c
A:
	aC = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	if B == aC {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))) = aE + -1
	d = B
g:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = af
	S = d
C:
	return S
y:
	if base.F64_eq(b, b) != 0 {
		goto D
	}
	ag = float64(1)
	if base.F64_eq(c, ag) != 0 {
		goto E
	}
	ah = b
F:
	aG = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	if C == aG {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139]))) = aI + -1
	e = C
h:
	Fn2386(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = ah
	U = e
H:
	return U
z:
	af = float64(1)
	goto A
B:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		aF = Fn4493(m)
		a = m.M
		S = aF
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19603868
	R = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < R {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = R + 1
	d = k
	goto g
D:
	x = base.F64_abs(c)
	if base.F64_ne(x, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto I
	}
	if 18437736874454810623 < uint64(ar<<1) {
		D = 0
		goto J
	}
	ai = base.F64_abs(b)
	aj = base.F64_trunc(base.F64_mul(ai, float64(0.5)))
	D = base.F64_eq(base.F64_sub(ai, base.F64_add(aj, aj)), float64(1))
J:
	if base.F64_gt(b, float64(0)) == 0 {
		goto K
	}
	if D != 0 {
		goto L
	}
	ak = math.Float64frombits(uint64(0x7ff0000000000000))
M:
	aK = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	if E == aK {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139]))) = aM + -1
	f = E
i:
	Fn2386(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = ak
	W = f
O:
	return W
E:
	ah = ag
	goto F
G:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		aJ = Fn4493(m)
		a = m.M
		U = aJ
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19603868
	T = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < T {
		e = n
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = T + 1
	e = n
	goto h
I:
	an = float64(1)
	if base.F64_eq(x, an) != 0 {
		y = an
		goto a
	}
	if base.F64_gt(x, float64(1)) == 0 {
		goto f
	}
	if base.F64_gt(b, float64(0)) == 0 {
		goto f
	}
	aS = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	if G == aS {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139]))) = aU + -1
	h = G
j:
	Fn2386(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = b
	aa = h
Q:
	return aa
K:
	if base.F64_eq(b, float64(0)) != 0 {
		y = float64(1)
		goto a
	}
	al = float64(0)
	if D != 0 {
		goto R
	}
	am = al
S:
	aO = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	if F == aO {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139]))) = aQ + -1
	g = F
k:
	Fn2386(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = am
	Y = g
U:
	return Y
L:
	ak = c
	goto M
N:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		aN = Fn4493(m)
		a = m.M
		W = aN
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19603868
	V = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < V {
		f = p
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = V + 1
	f = p
	goto i
R:
	am = base.F64_copysign(al, c)
	goto S
T:
	r = Fn2589(m, 16)
	a = m.M
	if r == 0 {
		aR = Fn4493(m)
		a = m.M
		Y = aR
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19603868
	X = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < X {
		g = r
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = X + 1
	g = r
	goto k
P:
	t = Fn2589(m, 16)
	a = m.M
	if t == 0 {
		aV = Fn4493(m)
		a = m.M
		aa = aV
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19603868
	Z = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < Z {
		h = t
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = Z + 1
	h = t
	goto j
u:
	ap = base.F64_neg(b)
	goto v
w:
	aq = ap
	goto x
s:
	v = Fn2589(m, 16)
	a = m.M
	if v == 0 {
		a1 = Fn4493(m)
		a = m.M
		ac = a1
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 19603868
	ab = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < ab {
		i = v
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = ab + 1
	i = v
	goto e
}
func Fn6929(m *base.Module, l0 int32) int32 {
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
	if al == 19619052 {
		goto j
	}
	bt = Fn2866(m, al, 19619052)
	a = m.M
	if bt != 0 {
		goto j
	}
	bu = Fn4492(m)
	a = m.M
	b = 0
w:
	am = b + 56
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if bw != 0 {
		goto x
	}
	J = 0
	an = Fn2882(m, J, 19879252, J, l0, J)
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
	ap = Fn2882(m, K, 19879272, K, l0, K)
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
	ar = Fn2882(m, L, 19879292, L, l0, L)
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
	at = Fn2882(m, N, 19879312, N, l0, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at == 0 {
		return -1
	}
z:
	O = 0
	g = Fn3310(m, 16779543)
	a = m.M
	if g == O {
		h = O
		goto b
	}
	l = Fn3310(m, 16779539)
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
	o = Fn3310(m, 16875209)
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
	i = Fn3310(m, 16799451)
	a = m.M
	if i == S {
		e = S
		goto c
	}
	p = Fn3310(m, 16967112)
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
	aO = 16967104
	V = 16797582
	if e == 0 {
		s = V
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bB != 19576388 {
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
	bC = Fn9534(m, aO, X)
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
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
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
	aa = 16983238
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
	bJ = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn4467(m, bJ, 16902652)
	a = m.M
	return -1
l:
	Fn2323(m, g)
	a = m.M
	h = aC
	goto b
A:
	n = Fn4799(m, g)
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
	Fn2323(m, l)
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
	Q = Fn2349(m, n, l)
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
	Fn2323(m, n)
	a = m.M
	j = Q
	goto h
a:
	return c
B:
	bA = Fn4799(m, o)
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
	Fn2323(m, o)
	a = m.M
q:
	R = bA
	goto C
m:
	Fn2323(m, i)
	a = m.M
	e = aN
	goto c
D:
	q = Fn4799(m, i)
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
	Fn2323(m, p)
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
	U = Fn2349(m, q, p)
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
	Fn2323(m, q)
	a = m.M
	k = U
	goto i
d:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bE, s)
	a = m.M
	f = bD
	goto o
n:
	s = 16898171
	goto d
E:
	if aO == X {
		f = W
		goto o
	}
	goto n
G:
	aR = 16921600
	aS = Fn9540(m, aR)
	a = m.M
	if -1 < aS {
		goto J
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bL, 16876201)
	a = m.M
	ac = bK
K:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ac
	if ac == 0 {
		c = d
		goto a
	}
	aV = 16921543
	aW = Fn9540(m, aV)
	a = m.M
	if -1 < aW {
		goto L
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bQ, 16876201)
	a = m.M
	ad = bP
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ad
	if ad == 0 {
		c = d
		goto a
	}
	aZ = 16868641
	a0 = Fn9540(m, aZ)
	a = m.M
	if -1 < a0 {
		goto N
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bV, 16876201)
	a = m.M
	ae = bU
O:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ae
	if ae == 0 {
		c = d
		goto a
	}
	a3 = 16784053
	a4 = Fn9540(m, a3)
	a = m.M
	if -1 < a4 {
		goto P
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, b0, 16876201)
	a = m.M
	af = bZ
Q:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = af
	if af == 0 {
		c = d
		goto a
	}
	a7 = 16921539
	a8 = Fn9540(m, a7)
	a = m.M
	if -1 < a8 {
		goto R
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, b5, 16876201)
	a = m.M
	ag = b4
S:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ag
	if ag == 0 {
		c = d
		goto a
	}
	bb = 16869159
	bc = Fn9540(m, bb)
	a = m.M
	if -1 < bc {
		goto T
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ca, 16876201)
	a = m.M
	ah = b9
U:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ah
	if ah == 0 {
		c = d
		goto a
	}
	bf = 16784084
	bg = Fn9540(m, bf)
	a = m.M
	if -1 < bg {
		goto V
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, cf, 16876201)
	a = m.M
	ai = ce
W:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	if ai == 0 {
		c = d
		goto a
	}
	bj = 16893301
	bk = Fn9540(m, bj)
	a = m.M
	if -1 < bk {
		goto X
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ck, 16876201)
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
	ak = Fn4508(m, 16839261, cp, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	cq = m.G0
	F = cq - 16
	m.G0 = F
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bn == 19619052 {
		goto s
	}
	cr = Fn2866(m, bn, 19619052)
	a = m.M
	if cr != 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cs, 16899825)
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
	cz = Fn2836(m, I)
	a = m.M
	if cz != 0 {
		goto t
	}
	cA = Fn2928(m, I)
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
	cD = Fn2836(m, H)
	a = m.M
	if cD != 0 {
		goto u
	}
	cE = Fn2928(m, H)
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
	cH = Fn2836(m, G)
	a = m.M
	if cH != 0 {
		goto v
	}
	cI = Fn2928(m, G)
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
	aT = Fn3308(m, aR, aS, 1, x, x)
	a = m.M
	if aT == x {
		aU = x
		goto ac
	}
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn3312(m, bN, aT, bM)
	a = m.M
	aU = bO
ac:
	ac = aU
	goto K
L:
	y = 0
	aX = Fn3308(m, aV, aW, 1, y, y)
	a = m.M
	if aX == y {
		aY = y
		goto ad
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = Fn3312(m, bS, aX, bR)
	a = m.M
	aY = bT
ad:
	ad = aY
	goto M
N:
	z = 0
	a1 = Fn3308(m, aZ, a0, 1, z, z)
	a = m.M
	if a1 == z {
		a2 = z
		goto ae
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = Fn3312(m, bX, a1, bW)
	a = m.M
	a2 = bY
ae:
	ae = a2
	goto O
P:
	A = 0
	a5 = Fn3308(m, a3, a4, 1, A, A)
	a = m.M
	if a5 == A {
		a6 = A
		goto af
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = Fn3312(m, b2, a5, b1)
	a = m.M
	a6 = b3
af:
	af = a6
	goto Q
R:
	B = 0
	a9 = Fn3308(m, a7, a8, 1, B, B)
	a = m.M
	if a9 == B {
		ba = B
		goto ag
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = Fn3312(m, b7, a9, b6)
	a = m.M
	ba = b8
ag:
	ag = ba
	goto S
T:
	C = 0
	bd = Fn3308(m, bb, bc, 1, C, C)
	a = m.M
	if bd == C {
		be = C
		goto ah
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = Fn3312(m, cc, bd, cb)
	a = m.M
	be = cd
ah:
	ah = be
	goto U
V:
	D = 0
	bh = Fn3308(m, bf, bg, 1, D, D)
	a = m.M
	if bh == D {
		bi = D
		goto ai
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = Fn3312(m, ch, bh, cg)
	a = m.M
	bi = ci
ai:
	ai = bi
	goto W
X:
	E = 0
	bl = Fn3308(m, bj, bk, 1, E, E)
	a = m.M
	if bl == E {
		bm = E
		goto aj
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = Fn3312(m, cm, bl, cl)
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
	ct = Fn4469(m)
	a = m.M
	if ct != 0 {
		r = bo
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cu, 16965334)
	a = m.M
	r = bo
	goto f
ak:
	bp = Fn2277(m, l0)
	a = m.M
	if bp == 0 {
		cv = *(*int32)(unsafe.Add(a, _consts[10]))
		cw = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(F))) = cw
		cx = Fn4454(m, cv, 16940840, F)
		a = m.M
		r = -1
		goto f
	}
	cy = Fn2031(m, bp, 16839283, ak)
	a = m.M
	r = cy
	goto f
t:
	cB = Fn2857(m, I)
	a = m.M
	cC = Fn5134(m, l0, cB, I)
	a = m.M
	bq = cC
	goto Z
u:
	cF = Fn2857(m, H)
	a = m.M
	cG = Fn5134(m, l0, cF, H)
	a = m.M
	br = cG
	goto aa
v:
	cJ = Fn2857(m, G)
	a = m.M
	cK = Fn5134(m, l0, cJ, G)
	a = m.M
	bs = cK
	goto ab
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ai = Fn4625(m, l2, l3, p, l4, 19880512, 1, 3, p, p, g+20)
	a = m.M
	if ai == p {
		k = p
		goto c
	}
	z = ai
	I = H
D:
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	aj = 19619644
	if I == 0 {
		A = aj
		i = aj
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if J != 0 {
		goto E
	}
	ak = 19619644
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
	am = 16893528
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = Fn4454(m, bu, am, B)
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
	if A != 19619644 {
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
	a7 = Fn2344(m, n, e, 2)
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
	Fn2323(m, n)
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
	if bZ == 19608672 {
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
	Fn2323(m, f)
	a = m.M
v:
	if G != 19619644 {
		k = G
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, _consts[87])) = bi
	if bi != 0 {
		goto w
	}
	Fn2323(m, 19619644)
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
		A = 19619644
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
	am = 16899772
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
	Fn4466(m, C, bQ, 16896653)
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
	bR = Fn2368(m, C, d+12, aS, d+8)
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
	Fn2323(m, v)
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
	Fn2323(m, D)
	a = m.M
	h = ac
	goto b
as:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	a0 = -2
	ad = Fn922(m, C, bU&a0, v&a0, g)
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
	Fn2323(m, E)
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
	Fn2323(m, F)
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
	Fn2323(m, f)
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
	w = Fn2414(m, 7)
	a = m.M
	if w == ah {
		G = ah
		goto u
	}
	x = Fn3436(m, w, o)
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
	Fn2323(m, w)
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
	Fn2323(m, o)
	a = m.M
	j = x
	goto e
	goto z
}
func Fn7046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var z, A, f, d, S, T, U, b, V, B, g, C, j, D, W, k int32
	var E, X, l, Y, Z, aa, e, F, G, H, n, ab, ac, o, I, p int32
	var J, ad, q, K, h, r, L, s, N, ae, t, O, i, u, v, w int32
	var x, af, ag, P, Q, R, ah, y, ai, c int32
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= z {
		goto f
	}
	A = l2 + -1
	f = l7
	d = z
j:
	switch A {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3+d<<2)))
	b = U
g:
	if 127 < uint32(b) {
		goto m
	}
	if 1 <= f {
		goto n
	}
	return -1
a:
	return c
f:
	c = 0
	goto a
l:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))))
	b = T
	goto g
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d))))
	b = S
	goto g
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = ah + Q
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	ai = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ai + P
	if y < l5 {
		f = f + R
		d = y
		goto j
	}
	goto f
m:
	if 2 <= f {
		goto o
	}
	return -1
n:
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(b)
	B = 1
	P = B
	Q = B
	R = -1
	goto h
o:
	if 65535 < uint32(b) {
		goto p
	}
	g = int32(uint32(b)>>8) << 3
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	if C == 0 {
		goto b
	}
	j = b & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
	if uint32(j) < uint32(D) {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))))
	if uint32(W) < uint32(j) {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(C+(j-D)<<1))))
	if k == 65535 {
		goto b
	}
	E = 1
	if k != 65534 {
		i = k
		u = E
		goto d
	}
	X = base.B2i32(l5-d < 2)
	if l5-d < 2 {
		e = 0
		goto e
	}
	l = d + 1
	switch A {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3+l<<2)))
	e = aa
e:
	if b&65503 != 202 {
		goto c
	}
	if l5-d < 2 {
		goto c
	}
	if 65535 < uint32(e) {
		goto c
	}
	if e&65527 != 772 {
		goto c
	}
	F = 3
	G = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32(e)>>(uint(F)%32))|int32(uint32(b)>>4))&F<<1)+uint32(_consts[160]))))
	v = G
	w = 2
	x = int32(uint32(G) >> 8)
i:
	af = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(x)
	ag = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(ag+1))) = uint8(v)
	P = 2
	Q = w
	R = -2
	goto h
d:
	v = i
	w = u
	x = int32(uint32(i) >> 8)
	goto i
p:
	h = 1
	if b&-65536 != 131072 {
		c = h
		goto a
	}
	r = int32(uint32(b)>>5) & 2040
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	if L == 0 {
		c = h
		goto a
	}
	s = b & 255
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[162]))))
	if uint32(s) < uint32(N) {
		c = h
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[163]))))
	if uint32(ae) < uint32(s) {
		c = h
		goto a
	}
	t = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(L+(s-N)<<(uint(t)%32)))))
	if O == 65535 {
		c = t
		goto a
	}
	i = O
	u = t
	goto d
b:
	n = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	o = ac + g
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I == 0 {
		c = n
		goto a
	}
	p = b & 255
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	if uint32(p) < uint32(J) {
		c = n
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	if uint32(ad) < uint32(p) {
		c = n
		goto a
	}
	q = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I+(p-J)<<(uint(q)%32)))))
	if K != 65535 {
		i = K
		u = q
		goto d
	}
	c = q
	goto a
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l3+l<<1))))
	e = Z
	goto e
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l))))
	e = Y
	goto e
c:
	if l8&1 != 0 {
		goto s
	}
	if X != 0 {
		return -2
	}
s:
	if b == 202 {
		goto t
	}
	H = -89
u:
	v = H
	w = E
	x = 136
	goto i
t:
	H = 102
	goto u
}
func Fn7116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ax, w, x, c, o, ay, az, S, aA, aB, e, y, aC, aD, z, T int32
	var d, A, v, p, f, q, aE, aF, U, aG, aH, g, B, aI, aJ, C int32
	var V, aK, r, aL, aM, W, aN, aO, h, D, aP, aQ, E, X, Y, aR int32
	var s, aS, aT, Z, aU, aV, i, F, aW, aX, G, aa, ab, aY, t, aZ int32
	var a0, ac, a1, a2, j, H, a3, a4, I, ad, a5, a6, a7, ae, u, a8 int32
	var a9, af, ba, bb, k, J, bc, bd, K, ag, ah, ai, aj, L, ak, al int32
	var N, be, O, am, an, P, ao, bf, ap, l, bg, bh, aq, bi, bj, n int32
	var Q, bk, bl, R, ar, as, at, bm, au, av, aw, b int32
	if !(1 <= l3) {
		return 0
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = l3
	x = ax
q:
	c = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if c < 0 {
		goto r
	}
	o = c & 255
	ay = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ay) < uint32(o) {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	S = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < az-S {
		e = S
		goto c
	}
s:
	aA = Fn3247(m, l4, 1, o)
	a = m.M
	if 0 <= aA {
		goto t
	}
	T = -1
u:
	if T < 0 {
		goto v
	}
	as = 1
	at = -1
w:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = bm + as
	*(*int32)(unsafe.Add(a, uint32(l2))) = au
	av = 0
	aw = w + at
	if av < aw {
		w = aw
		x = au
		goto q
	}
	b = av
a:
	return b
r:
	if w != 1 {
		goto x
	}
	return -2
v:
	return -4
c:
	y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aC + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y+e<<2))) = o
	z = e
d:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = z + 1
	T = 0
	goto u
t:
	aB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = aB
	goto c
z:
	*(*uint16)(unsafe.Add(a, uint32(y+e<<1))) = uint16(o)
	z = e
	goto d
y:
	*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(o)
	aD = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	z = aD
	goto d
x:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if 4294967255 < uint32(c) {
		goto A
	}
	A = 1
	v = int32(uint32(c)>>2) & 31
	if uint32(v+-21) < 4294967276 {
		b = A
		goto a
	}
	p = int32(uint32(d&224)>>5) | c<<3&24
	if int32(base.Ui32(int32(-1023212797))>>(uint(p)%32))&1 != 0 {
		b = A
		goto a
	}
	if int32(base.Ui32(int32(-1073479679))>>(uint(d)%32))&1 != 0 {
		b = A
		goto a
	}
	f = d & 31
	if v != 1 {
		goto B
	}
	if p != 2 {
		goto C
	}
	if f != 1 {
		goto D
	}
	q = 12288
	aE = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aE) < uint32(q) {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aF-U {
		g = U
		goto e
	}
E:
	aG = Fn3247(m, l4, 1, q)
	a = m.M
	if 0 <= aG {
		goto F
	}
	V = -1
G:
	if !(0 <= V) {
		return -4
	}
b:
	as = 2
	at = -2
	goto w
A:
	ah = d & 255
	if 49 <= uint32(ah) {
		goto H
	}
	return 1
B:
	if p != 2 {
		goto I
	}
	ab = 1
	if f != ab {
		b = ab
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[164]))))
	t = aY | 12544
	aZ = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aZ) < uint32(t) {
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a0-ac {
		j = ac
		goto f
	}
J:
	a1 = Fn3247(m, l4, 1, t)
	a = m.M
	if 0 <= a1 {
		goto K
	}
	ad = -1
L:
	if 0 <= ad {
		goto b
	}
	return -4
C:
	Y = 1
	if f != Y {
		b = Y
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[165]))))
	s = aR | 12544
	aS = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aS) < uint32(s) {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aT-Z {
		i = Z
		goto g
	}
M:
	aU = Fn3247(m, l4, 1, s)
	a = m.M
	if 0 <= aU {
		goto N
	}
	aa = -1
O:
	if 0 <= aa {
		goto b
	}
	return -4
D:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))))
	r = aK | 12544
	aL = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aL) < uint32(r) {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aM-W {
		h = W
		goto h
	}
P:
	aN = Fn3247(m, l4, 1, r)
	a = m.M
	if 0 <= aN {
		goto Q
	}
	X = -1
R:
	if 0 <= X {
		goto b
	}
	return -4
e:
	B = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aI + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(B+g<<2))) = q
	C = g
i:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = C + 1
	V = 0
	goto G
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = aH
	goto e
T:
	*(*uint16)(unsafe.Add(a, uint32(B+g<<1))) = uint16(q)
	C = g
	goto i
S:
	*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(q)
	aJ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	C = aJ
	goto i
h:
	D = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aP + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+h<<2))) = r
	E = h
j:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = E + 1
	X = 0
	goto R
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = aO
	goto h
V:
	*(*uint16)(unsafe.Add(a, uint32(D+h<<1))) = uint16(r)
	E = h
	goto j
U:
	*(*uint8)(unsafe.Add(a, uint32(D+h))) = uint8(r)
	aQ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	E = aQ
	goto j
g:
	F = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aW + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(F+i<<2))) = s
	G = i
k:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = G + 1
	aa = 0
	goto O
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = aV
	goto g
X:
	*(*uint16)(unsafe.Add(a, uint32(F+i<<1))) = uint16(s)
	G = i
	goto k
W:
	*(*uint8)(unsafe.Add(a, uint32(F+i))) = uint8(s)
	aX = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	G = aX
	goto k
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[167]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[168]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))))
	if f == 1 {
		goto Y
	}
	ae = a7
Z:
	u = a5*588 + a6*28 + ae&255 + 44032
	a8 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a8) < uint32(u) {
		goto aa
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	af = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a9-af {
		k = af
		goto l
	}
aa:
	ba = Fn3247(m, l4, 1, u)
	a = m.M
	if 0 <= ba {
		goto ab
	}
	ag = -1
ac:
	if 0 <= ag {
		goto b
	}
	return -4
f:
	H = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch a3 + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(H+j<<2))) = t
	I = j
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = I + 1
	ad = 0
	goto L
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = a2
	goto f
ae:
	*(*uint16)(unsafe.Add(a, uint32(H+j<<1))) = uint16(t)
	I = j
	goto m
ad:
	*(*uint8)(unsafe.Add(a, uint32(H+j))) = uint8(t)
	a4 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	I = a4
	goto m
Y:
	ae = 0
	goto Z
l:
	J = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bc + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(J+k<<2))) = u
	K = k
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = K + 1
	ag = 0
	goto ac
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = bb
	goto l
ag:
	*(*uint16)(unsafe.Add(a, uint32(J+k<<1))) = uint16(u)
	K = k
	goto n
af:
	*(*uint8)(unsafe.Add(a, uint32(J+k))) = uint8(u)
	bd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	K = bd
	goto n
H:
	if uint32(c) <= 4294967262 {
		goto ah
	}
	ai = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(8455716865))>>(uint(base.I64_extend_i32_u(c+33)&255)%64)))&ai != 0 {
		b = ai
		goto a
	}
ah:
	if !(-111 <= base.I32_extend8_s(d)) {
		return 1
	}
	aj = 127
	if d&aj == aj {
		return 1
	}
	if c != -38 {
		goto ai
	}
	if uint32((d+95)&255) < 51 {
		b = 1
		goto a
	}
ai:
	L = 1
	if uint32(c) < 4294967264 {
		goto aj
	}
	ak = 105
ak:
	if uint32(ah) < 145 {
		goto al
	}
	al = -67
am:
	N = al + d
	be = base.B2i32(93 < uint32(N&255))
	O = base.I32_extend8_s(ak+c<<1+be) << 3
	am = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[170])))
	if am == 0 {
		b = L
		goto a
	}
	if 93 < uint32(N&255) {
		goto an
	}
	an = 33
ao:
	P = (an + N) & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[171]))))
	if uint32(P) < uint32(ao) {
		b = L
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[172]))))
	if uint32(bf) < uint32(P) {
		b = L
		goto a
	}
	ap = 1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(am+(P-ao)<<(uint(ap)%32)))))
	if l == 65534 {
		b = ap
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bg) < uint32(l) {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bh-aq {
		n = aq
		goto o
	}
ap:
	bi = Fn3247(m, l4, 1, l)
	a = m.M
	if 0 <= bi {
		goto aq
	}
	ar = -1
ar:
	if 0 <= ar {
		goto b
	}
	return -4
aj:
	ak = 78
	goto ak
al:
	al = -49
	goto am
an:
	an = -61
	goto ao
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bk + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Q+n<<2))) = l
	R = n
p:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = R + 1
	ar = 0
	goto ar
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bj
	goto o
at:
	*(*uint16)(unsafe.Add(a, uint32(Q+n<<1))) = uint16(l)
	R = n
	goto p
as:
	*(*uint8)(unsafe.Add(a, uint32(Q+n))) = uint8(l)
	bl = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	R = bl
	goto p
}
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aV = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, _consts[180]))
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
	B = Fn4625(m, l1, l2, f, l3, 19891540, A, A, f, f, b+80)
	a = m.M
	if B == f {
		c = f
		goto a
	}
	d = B
j:
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = Fn7433(m, an, b+16)
	a = m.M
	if ao == r {
		c = r
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aq = m.G0
	k = aq - 16
	m.G0 = k
	ar = Fn1789(m, ap, k+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		g = ar
		goto k
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, at, 16788227)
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
	if e != 19619644 {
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
	u = Fn2345(m, T)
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
	X = Fn2345(m, aM)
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
	Fn5281(m, w)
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
	aO = Fn9286(m, o, g, Y)
	a = m.M
	Z = aO
u:
	ad = Z
v:
	if w != 0 {
		goto w
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2582(m, aU)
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
	Fn2323(m, p)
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
	Fn2323(m, q)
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
	K = Fn9547(m, J, 46)
	a = m.M
	if K != 0 {
		goto A
	}
	L = J
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	aB = Fn4454(m, az, 16826114, b)
	a = m.M
	c = ay
	goto a
z:
	aC = m.G0
	l = aC - 16
	m.G0 = l
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aD != 19571784 {
		goto C
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[181]))
	aG = Fn3702(m, aF, 16836346, 1)
	a = m.M
	if aG != 0 {
		i = aE
		goto b
	}
C:
	h = Fn509(m, e)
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
	aH = Fn1789(m, h, l+12)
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
	Fn2323(m, h)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if !(P < 1) {
		aI = 0
		aJ = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, aJ, 16866506)
		a = m.M
		i = aI
		goto b
	}
	if !(-1 < P) {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, aL, 16866737)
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
	aa = Fn9258(m, o, x+12, 19949976, 19949980, 1)
	a = m.M
	ab = -1
	if aa != ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	ac = ab
F:
	m.G0 = x + 16
	ad = ac
	goto v
t:
	aP = Fn9240(m, v, o, g, Y)
	a = m.M
	Z = aP
	goto u
E:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[153]))
	aT = Fn9240(m, aa, aS, g, aR)
	a = m.M
	ac = aT
	goto F
G:
	if ad == 0 {
		goto H
	}
	ae = 19571624
I:
	c = ae
	goto a
w:
	Fn5299(m, w)
	a = m.M
	goto G
H:
	ae = 19571608
	goto I
}
func Fn7445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	aQ = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[189]))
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
	y = Fn4625(m, l1, l2, e, l3, 19892012, 1, 2, e, e, b+84)
	a = m.M
	if y == e {
		d = e
		goto a
	}
	j = y
i:
	k = 0
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = Fn7433(m, ae, b+24)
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
	if f != 19619644 {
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
	aG = Fn5582(m, aF, 16840309, 16873676, b)
	a = m.M
	m.G0 = t + P
	if aG < 0 {
		d = aD
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, u)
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
	aI = Fn9281(m, p, i)
	a = m.M
	Q = aI
r:
	U = Q
s:
	if u != 0 {
		goto t
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2582(m, aP)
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
	Fn2323(m, q)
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
	Fn2323(m, r)
	a = m.M
e:
	m.G0 = b + 96
	return d
j:
	ag = m.G0
	l = ag - 16
	m.G0 = l
	ah = Fn1789(m, A, l+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ai == 0 {
		n = ah
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aj, 16788227)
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
	H = Fn9547(m, G, 46)
	a = m.M
	if H != 0 {
		goto A
	}
	I = G
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ar = Fn4454(m, ap, 16826114, b+16)
	a = m.M
	d = ao
	goto a
z:
	as = m.G0
	o = as - 16
	m.G0 = o
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at != 19571784 {
		goto C
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[181]))
	aw = Fn3702(m, av, 16836346, 1)
	a = m.M
	if aw != 0 {
		h = au
		goto b
	}
C:
	g = Fn509(m, f)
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
	ax = Fn1789(m, g, o+12)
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
	Fn2323(m, g)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if !(L < 1) {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, az, 16866506)
		a = m.M
		h = ay
		goto b
	}
	if !(-1 < L) {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, aB, 16866737)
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
	R = Fn9258(m, p, v+12, 19949976, 19949980, 1)
	a = m.M
	S = -1
	if R != S {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	T = S
F:
	m.G0 = v + 16
	U = T
	goto s
q:
	aJ = Fn9237(m, c, p)
	a = m.M
	Q = aJ
	goto r
E:
	aL = *(*int32)(unsafe.Add(a, _consts[153]))
	aM = Fn9237(m, R, aL)
	a = m.M
	T = aM
	goto F
G:
	if -1 < U {
		d = 19619644
		goto a
	}
	V = 0
	aN = *(*int32)(unsafe.Add(a, _consts[152]))
	aO = Fn4495(m, aN, N, V)
	a = m.M
	d = V
	goto a
t:
	Fn5299(m, u)
	a = m.M
	goto G
}
func Fn7674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = Fn4625(m, l1, l2, i, l3, 19899068, i, 1, i, i, b+24)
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
	if s != 19619644 {
		goto r
	}
	aB = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17028763
	*(*int32)(unsafe.Add(a, uint32(g))) = 16800193
	bd = Fn4454(m, ba, 16823403, g)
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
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
	ab = 16850991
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
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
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
	af = 16807338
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
	bv = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[192])))
	bw = m.G0
	n = bw - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	aW = n + 12
	Fn3245(m, aW)
	a = m.M
	bx = Fn3325(m, aW, bv, b)
	a = m.M
	if -1 < bx {
		goto w
	}
	Fn3249(m, n+12)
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
	d = Fn3380(m, s, b+20)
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
	Fn4467(m, bl, 16842662)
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
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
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
	aj = 16817296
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
	al = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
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
	an = 16821814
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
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
	ar = 16821768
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
	at = int32(*(*uint8)(unsafe.Add(a, _consts[196])))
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
	av = 16821644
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
	bq = Fn4454(m, bp, 16888220, aU)
	a = m.M
	e = aU
	goto a
F:
	aV = 4
	goto G
w:
	by = Fn3264(m, n+12)
	a = m.M
	f = by
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aX == 19619644 {
		e = f
		goto a
	}
	bA = Fn7657(m, b+32, 16980213, aX, 19619644)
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
	Fn2323(m, f)
	a = m.M
	e = q
	goto a
L:
	a0 = b + 32
	a1 = Fn9540(m, a0)
	a = m.M
	if -1 < a1 {
		goto M
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bC, 16876201)
	a = m.M
	o = bB
N:
	Fn3451(m, b+28, o)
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
	Fn2323(m, o)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = bE
	goto a
M:
	a2 = 0
	bD = Fn3308(m, a0, a1, 1, a2, a2)
	a = m.M
	o = bD
	goto N
}
func Fn7813(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, B, C, al, am, an, D, E, F, ao, G, f, H, I, l int32
	var J, n, K, L, N, O, o, P, Q, R, ap, g, p, aq, q, S int32
	var T, U, V, h, r, W, X, Y, Z, aa, ar, ab, ac, s, ad, ae int32
	var d, c, e, b, af, ag, ah, t, u, v, i, j, k, w, x, ai int32
	var aj, ak, y int32
	_ = an
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z == 0 {
		goto a
	}
	A = l0 + 36
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		goto f
	}
	C = Fn2579(m, 264)
	a = m.M
	if C == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = al
	r = C
h:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = r
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	W = l0 + 20
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = 133143986208
	Y = l0 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	aa = l0 + 28
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
	ab = Z + X<<2 + 4
	ac = 64 - X
	if ac < h {
		goto i
	}
	s = h
j:
	ad = l0 + 40
	ae = l0 + 36
	d = ab
	c = h - s
	e = ab + s<<2
	b = Z
b:
	if d == e {
		goto k
	}
	v = d
	i = c
	j = e
	k = b
l:
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		d = w
		c = i
		e = j
		b = k
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		d = w
		c = i
		e = j
		b = k
		goto b
	}
	Fn2323(m, x)
	a = m.M
	d = w
	c = i
	e = j
	b = k
	goto b
a:
	return 0
d:
	F = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	G = ao + 88
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if f == F {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	l = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J == 0 {
		goto a
	}
	n = l0 + 24
	K = l0 + 28
	L = l0 + 16
	N = l0 + 36
	O = J
m:
	o = -1
	P = O + o
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = Q + o
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	p = *(*int32)(unsafe.Add(a, uint32(g+Q<<2+4)))
	if o < R {
		goto n
	}
	if P == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	if 15 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0+40+q<<2))) = g
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	S = 63
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = S
n:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V != 0 {
		O = V
		goto m
	}
	goto a
f:
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0+D<<2+40)))
	if E != 0 {
		h = z
		r = E
		goto h
	}
	goto d
g:
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	an = Fn1228(m, am)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 32
	S = 31
	goto r
p:
	Fn2582(m, g)
	a = m.M
	goto q
i:
	s = ac
	goto j
s:
	ak = l0 + 36
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 15 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(ad+y<<2))) = b
	return 0
k:
	if c == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+260)))
	ag = af + 4
	ah = 64
	if c < ah {
		goto u
	}
	t = ah
v:
	u = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 15 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ad+u<<2))) = b
x:
	v = ag
	i = c - t
	j = ag + t<<2
	k = af
	goto l
u:
	t = c
	goto v
w:
	Fn2582(m, b)
	a = m.M
	goto x
t:
	Fn2582(m, b)
	a = m.M
	return 0
}
func Fn8141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, aT, I, d, r, J, aU, f, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, j, K, L, b, N, v, w, bb int32
	var bc, bd, c, g, O, P, Q, R, S, x, be, bf, T, bg, bh, bi int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, bj, ae, af, bk, bl, ag int32
	var ah, ai, bm, aj, bn, bo, ak, al, bp, am, bq, an, y, ao, br, ap int32
	var bs, e, aq, ar, s, h, z, bt, as, at, l, au, bu, A, bv, bw int32
	var av, aw, ax, ay, bx, az, aA, aB, n, aC, by, t, u, B, i, C int32
	var aD, aE, o, aF, bz, aG, bA, bB, bC, bD, p, q, aH, bE, bF, D int32
	var bG, aI, bH, aJ, aK, bI, aL, aM, bJ, E, aN, bK, aO, aP, F, bL int32
	var aQ, G, aR, aS, k int32
	_, _, _, _, _ = aZ, a4, a9, bv, bB
	H = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if H == 0 {
		goto t
	}
	aT = Fn8061(m, H, l1, 1)
	a = m.M
	d = aT
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if r != 0 {
		goto u
	}
	b = d
d:
	N = -1
	if b == 0 {
		k = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if v <= w^2147483647 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bb, 16905750)
	a = m.M
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aQ {
		k = N
		goto a
	}
	G = -1
	aR = aQ + G
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	if aR != 0 {
		k = G
		goto a
	}
	aS = G
w:
	Fn2323(m, b)
	a = m.M
	k = aS
a:
	return k
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		d = l1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	d = l1
	goto g
u:
	J = 19724644
	aU = m.G0
	f = aU - 48
	m.G0 = f
	aV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&16 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = Fn4454(m, aY, 16951421, f)
	a = m.M
	j = aX
e:
	m.G0 = f + 48
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = j
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = j
		goto d
	}
	Fn2323(m, d)
	a = m.M
	b = j
	goto d
x:
	a0 = *(*int32)(unsafe.Add(a, _consts[197]))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
		a2 = 0
		a3 = *(*int32)(unsafe.Add(a, _consts[2]))
		a4 = Fn4454(m, a3, 16951421, f+16)
		a = m.M
		j = a2
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if a6&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[2]))
		a9 = Fn4454(m, a8, 16951421, f+32)
		a = m.M
		j = a7
		goto e
	}
	ba = Fn3460(m, d, J, r, -1)
	a = m.M
	j = ba
	goto e
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bc != 2 {
		t = v
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bd != v {
		goto y
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g != 0 {
		goto z
	}
	y = 0
i:
	if y == 0 {
		goto j
	}
	goto b
k:
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bL, 16905793)
	a = m.M
	goto b
j:
	aM = l0 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	E = bJ + w
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	aN = l0 + 16
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if E <= bK {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = E
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		k = 0
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	F = 0
	if aP == F {
		aS = F
		goto w
	}
	k = F
	goto a
h:
	u = t + w
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u <= B {
		p = t
		q = B
		goto f
	}
	i = u + 1
	if i < 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(C)>>1)) <= uint32(i) {
		goto B
	}
	o = u + 2
l:
	if 1073741823 < uint32(o) {
		goto k
	}
	aF = l0 + 8
	bz = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = Fn2581(m, bz, o<<2)
	a = m.M
	if aG != 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	bB = Fn1228(m, bA)
	a = m.M
	goto b
y:
	ao = l0 + 24
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	if br == 1 {
		n = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	ap = l0 + 28
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = Fn3265(m, bs)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = -1
	if e == aq {
		n = ar
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	h = s + 1
	if h < 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(z)>>1)) <= uint32(h) {
		goto D
	}
	l = s + 2
n:
	if 1073741823 < uint32(l) {
		goto m
	}
	au = l0 + 8
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	A = Fn2581(m, bu, l<<2)
	a = m.M
	if A != 0 {
		goto E
	}
	bv = Fn4493(m)
	a = m.M
F:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		n = ar
		goto c
	}
	aw = -1
	ax = av + aw
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		n = aw
		goto c
	}
	Fn2323(m, e)
	a = m.M
	aC = -1
G:
	if aC != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = by
	goto h
z:
	O = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if O&64 != 0 {
		x = 127
		goto H
	}
	P = 2
	Q = int32(uint32(O)>>(uint(P)%32)) & 7
	if Q == P {
		goto I
	}
	R = 1114111
J:
	if Q == 1 {
		goto K
	}
	S = R
L:
	x = S
H:
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(be) < uint32(x) {
		goto M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if g <= bf-T {
		ak = T
		goto o
	}
M:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg != 0 {
		goto p
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if bh != 0 {
		goto p
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(c+33))) = uint8(bi)
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	V = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W&64 != 0 {
		ab = 127
		goto O
	}
	X = 2
	Y = int32(uint32(W)>>(uint(X)%32)) & 7
	if Y == X {
		goto P
	}
	Z = 1114111
Q:
	if Y == 1 {
		goto R
	}
	aa = Z
S:
	ab = aa
O:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(V)))
	if ac&32 == 0 {
		goto T
	}
	if ac&64 != 0 {
		goto U
	}
	ad = 28
V:
	ae = b + ad
W:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ae
	af = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+33))))
	if bk != 0 {
		ag = af
		ah = af
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ag = int32(uint32(bl)>>2) & 7
	ah = g
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ah
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ag
	ai = c + 20
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bm + g
	y = 0
	goto i
I:
	R = 65535
	goto J
K:
	S = 255
	goto L
q:
	y = an
	goto i
o:
	al = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn3299(m, bp, ak, b, al, g)
	a = m.M
	am = c + 20
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bq + g
	an = al
	goto q
p:
	aj = -1
	bn = Fn3247(m, c, g, x)
	a = m.M
	if bn == aj {
		an = aj
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ak = bo
	goto o
P:
	Z = 65535
	goto Q
R:
	aa = 255
	goto S
T:
	bj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ae = bj
	goto W
U:
	ad = 20
	goto V
c:
	aC = n
	goto G
r:
	bx = Fn3321(m, e, ay, s, 0)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto s
	}
	Fn2323(m, e)
	a = m.M
s:
	if bx != 0 {
		goto Y
	}
	aB = -1
Z:
	n = aB
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l
	ay = A
	goto r
m:
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bw, 16905793)
	a = m.M
	goto F
D:
	if !(uint32(z) <= uint32(h)) {
		bt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		ay = bt
		goto r
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(z), float64(1.125)), base.F64_convert_i32_u(h)) != 0 {
		goto aa
	}
	as = 3
	if uint32(h) < 9 {
		goto ab
	}
	at = 6
ac:
	l = int32(uint32(h)>>(uint(as)%32)) + h + at
	goto n
aa:
	l = s + 2
	goto n
ab:
	at = as
	goto ac
Y:
	aB = 0
	goto Z
f:
	if p <= q {
		D = p
		goto ad
	}
	aH = (p - q) << 2
	if aH == 0 {
		goto ae
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryFill(m, bE+q<<2, int32(0), aH)
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = bF
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = bG + D<<2
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aJ = bH - D
	aK = 0
	if aI == aK {
		goto af
	}
	if -1 < aJ {
		goto ag
	}
af:
	Fn4503(m, 16937790, 2558)
	a = m.M
	aL = 0
ah:
	if aL == 0 {
		goto b
	}
	goto j
B:
	if uint32(i) < uint32(C) {
		p = t
		q = B
		goto f
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(C), float64(1.125)), base.F64_convert_i32_u(i)) != 0 {
		goto ai
	}
	aD = 3
	if uint32(i) < 9 {
		goto aj
	}
	aE = 6
ak:
	o = int32(uint32(i)>>(uint(aD)%32)) + i + aE
	goto l
ai:
	o = u + 2
	goto l
aj:
	aE = aD
	goto ak
C:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = o
	bC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = bD
	q = bC
	goto f
ag:
	bI = Fn3322(m, b, aI, aJ, aK)
	a = m.M
	aL = bI
	goto ah
}
func Fn8236(m *base.Module, l0 int32) int32 {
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
	d = 19731580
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
	Fn2323(m, G)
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
	f = 19731580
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
	Fn2323(m, c)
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
	Fn2323(m, E)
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
		Fn4503(m, 16937735, 40)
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
	Fn2386(m, l)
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
	J = Fn4493(m)
	a = m.M
	if J != 0 {
		j = J
		goto A
	}
	goto i
h:
	I = Fn4590(m, 19637168, b)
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
	Fn4503(m, 16937735, 40)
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
	Fn2386(m, p)
	a = m.M
	x = p
	goto l
K:
	X = Fn4493(m)
	a = m.M
	if X != 0 {
		h = X
		goto k
	}
	goto j
e:
	W = Fn4590(m, 19637168, b)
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
func Fn8261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, an, i, ao, n, ap, y, z, o, A, B, aq, p, ar, C, as int32
	var at, au, av, q, aw, D, E, ax, ay, az, j, F, aA, aB, aC, aD int32
	var aE, k, G, H, aF, f, aG, aH, aI, e, aJ, aK, aL, I, aM, J int32
	var r, K, g, aN, L, c, N, s, O, P, aO, aP, Q, R, b, S int32
	var aQ, T, l, aR, U, V, W, X, Y, aS, Z, aT, d, aa, ab, ac int32
	var h, ad, ae, aU, t, af, aV, u, ag, v, ah, ai, aW, w, aj, aX int32
	var aY, ak, al, am, aZ, a0 int32
	_, _, _ = av, aE, aM
	x = 19911964
	an = m.G0
	i = an - 16
	m.G0 = i
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if ao&2 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if n == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ap == x {
		q = n
		goto e
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 2 {
		goto d
	}
	o = y + 20
	A = z + -1
n:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if aq&2 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(B+448)))
	if p == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ar == x {
		q = p
		goto e
	}
f:
	C = A + -1
	if C != 0 {
		o = o + 4
		A = C
		goto n
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	av = Fn4454(m, au, 16899538, i)
	a = m.M
	q = at
e:
	m.G0 = i + 16
	aw = *(*int32)(unsafe.Add(a, uint32(q+12)))
	D = *(*int32)(unsafe.Add(a, uint32(aw+80)))
	if l0 == D {
		goto o
	}
	if l2 == 0 {
		goto a
	}
	E = 148
	ax = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	ay = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if ax == ay {
		goto g
	}
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if G == 3 {
		goto h
	}
	H = 3
	aF = Fn4626(m, 16795841, G, H, H)
	a = m.M
	if aF != 0 {
		goto h
	}
	return 0
g:
	az = m.G0
	j = az - 16
	m.G0 = j
	F = 1
	if l2 == 0 {
		k = F
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aA == 19611248 {
		goto p
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	k = 0
b:
	m.G0 = j + 16
	if k != 0 {
		goto a
	}
	return 0
o:
	if l2 == 0 {
		goto a
	}
	goto g
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aB == 0 {
		k = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 16795841
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = Fn4454(m, aD, 16804505, j)
	a = m.M
	k = aC
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&2 != 0 {
		goto q
	}
	aI = m.G0
	e = aI - 16
	m.G0 = e
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 19619644 {
		goto r
	}
	I = 16896318
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16795841
	aM = Fn4454(m, aJ, 16823403, e)
	a = m.M
	m.G0 = e + 16
	return 0
q:
	J = 16
	r = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = 24
	g = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	L = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	c = *(*int32)(unsafe.Add(a, uint32(L+80)))
	N = 0
	s = *(*int32)(unsafe.Add(a, uint32(c+84)))
	O = *(*int32)(unsafe.Add(a, uint32(c+J)))
	if s&4 == N {
		R = O
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+444)))
	aO = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(P+12)))
	Q = aO + aP
	R = O + Q<<2 + (Q+3)&-4 + 4
t:
	b = Fn4589(m, R, (int32(uint32(s)>>14)&1+base.B2i32(s&K != N))<<3)
	a = m.M
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
u:
	Fn2386(m, b)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aQ&4 == 0 {
		goto i
	}
	Fn2054(m, b, c)
	a = m.M
i:
	if b != 0 {
		goto v
	}
	return 0
r:
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	I = aL
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = r
	l = b + -8
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if aR == 0 {
		goto x
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	d = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if 57 < d {
		goto j
	}
	aa = 0
	if aa < d {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
A:
	if g == 19619644 {
		goto c
	}
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, a0, 16804624)
	a = m.M
	return aZ
x:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = l
	Y = b + -4
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aS&3
	Z = U + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = l
	goto y
c:
	return b
z:
	if d == 1 {
		ah = aa
		goto B
	}
	ab = 0
	ac = f + 12
	h = ab
	ad = ab
C:
	ae = b + h
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = *(*int32)(unsafe.Add(a, uint32(aU+h)))
	*(*int32)(unsafe.Add(a, uint32(ae+24))) = t
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
D:
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	u = *(*int32)(unsafe.Add(a, uint32(aV+h+4)))
	*(*int32)(unsafe.Add(a, uint32(ae+28))) = u
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
E:
	v = ad + 2
	if d&2147483646 != v {
		h = h + 8
		ad = v
		goto C
	}
	if d&1 == 0 {
		goto l
	}
	ah = v
B:
	ai = ah << 2
	aW = *(*int32)(unsafe.Add(a, uint32(f+12)))
	w = *(*int32)(unsafe.Add(a, uint32(aW+ai)))
	*(*int32)(unsafe.Add(a, uint32(b+24+ai))) = w
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	if d != 57 {
		goto A
	}
	if g == 19619644 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(L+80)))
	if aX != aY {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = g
	goto c
}
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aS, L, B, aT, f, C, aU, aV, aW, N, O, r, i, aX, P int32
	var Q, aY, R, aZ, S, T, a0, U, V, W, a1, a2, g, D, a3, X int32
	var a4, Y, a5, a6, j, l, b, a7, a8, s, t, a9, ba, Z, aa, E int32
	var n, ab, ac, ad, ae, af, F, ag, bb, ah, bc, c, u, ai, bd, aj int32
	var ak, al, am, be, bf, v, w, bg, bh, an, ao, G, o, ap, aq, ar int32
	var as, at, H, au, bi, av, bj, e, x, aw, ax, ay, I, az, aA, bk int32
	var bl, y, z, bm, bn, aB, aC, J, p, aD, aE, aF, aG, aH, K, aI int32
	var bo, aJ, bp, q, aK, aL, k, bq, h, aM, aN, aO, aP, aQ, aR, d int32
	_, _ = a0, a1
	A = 19619644
	if l2 == 0 {
		j = A
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aS != 19611248 {
		j = A
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if L < 1 {
		j = A
		goto c
	}
	if L != 1 {
		goto r
	}
	B = 19712044
	aT = m.G0
	f = aT - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if C == 19614240 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if aU&536870912 != 0 {
		goto d
	}
	aV = Fn2866(m, C, 19614240)
	a = m.M
	if aV != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	g = 0
b:
	m.G0 = f + 16
	if g != 0 {
		j = g
		goto c
	}
r:
	D = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	X = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if X == D {
		Y = D
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a4
s:
	if Y != 0 {
		d = D
		goto a
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a6, 16789420)
	a = m.M
	return a5
a:
	return d
c:
	l = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b != 0 {
		goto t
	}
	c = 19731580
e:
	if c == 0 {
		d = l
		goto a
	}
	if b < 1 {
		goto u
	}
	u = 16
	ai = b
v:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	aj = Fn591(m, bd)
	a = m.M
	if aj != 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		d = l
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		d = l
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
d:
	aW = *(*int32)(unsafe.Add(a, _consts[198]))
	if aW != 19646544 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, _consts[199]))
	if N != -1 {
		W = N
		goto i
	}
x:
	O = Fn2347(m, B)
	a = m.M
	if O != -1 {
		W = O
		goto i
	}
	r = 0
	i = Fn4477(m)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if aX == P {
		goto y
	}
	Fn4456(m, i)
	a = m.M
	g = r
	goto b
i:
	a1 = Fn1934(m, l2, B, W, f+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = a2
	goto b
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Q != 19614240 {
		goto z
	}
	S = 17017318
	T = P
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	a0 = Fn4454(m, T, S, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		g = r
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		g = r
		goto b
	}
	Fn2323(m, i)
	a = m.M
	g = r
	goto b
z:
	aY = Fn2866(m, Q, 19614240)
	a = m.M
	if aY != 0 {
		goto B
	}
	R = 17017359
C:
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	S = R
	T = aZ
	goto A
B:
	R = 17017318
	goto C
t:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto e
	}
	if 20 < uint32(b) {
		goto D
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = a8 + b<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	if t == a7 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20]))) = ba + -1
	Fn2386(m, t)
	a = m.M
	E = t
E:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = -1
	n = E
F:
	ab = b << 2
	if ab == 0 {
		goto G
	}
	base.MemoryFill(m, n+16, int32(0), ab)
G:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	F = n + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	ag = n + -4
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | bb&3
	ah = ac + 3824
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = F
	c = n
	goto e
k:
	c = 0
	goto e
H:
	aa = Fn4493(m)
	a = m.M
	if aa != 0 {
		n = aa
		goto F
	}
	goto k
j:
	Z = Fn4590(m, 19637168, b)
	a = m.M
	if Z != 0 {
		E = Z
		goto E
	}
	goto k
D:
	if 536870907 < uint32(b) {
		goto H
	}
	goto j
f:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if h != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		d = aO
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		d = aO
		goto a
	}
	Fn2323(m, k)
	a = m.M
	return 0
m:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		d = l
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		d = l
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
u:
	if b != 0 {
		goto J
	}
	q = 19731580
g:
	if q != 0 {
		k = q
		goto f
	}
	goto m
K:
	if b != 0 {
		goto L
	}
	e = 19731580
h:
	if e == 0 {
		goto m
	}
	if b == 1 {
		az = 0
		goto M
	}
	x = e + 20
	aw = 0
N:
	ax = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = ax + 1
O:
	*(*int32)(unsafe.Add(a, uint32(x+-4))) = 19619644
	ay = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(x))) = 19619644
	I = aw + 2
	if b&2147483646 != I {
		x = x + 8
		aw = I
		goto N
	}
	if b&1 == 0 {
		k = e
		goto f
	}
	az = I
M:
	aA = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = aA + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(e+16+az<<2))) = 19619644
	k = e
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(c+u))) = aj
	am = ai + -1
	if am != 0 {
		u = u + 4
		ai = am
		goto v
	}
	goto K
L:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto h
	}
	if 20 < uint32(b) {
		goto R
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	v = bf + b<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	if w == be {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))) = bh + -1
	Fn2386(m, w)
	a = m.M
	G = w
S:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	o = G
T:
	ap = b << 2
	if ap == 0 {
		goto U
	}
	base.MemoryFill(m, o+16, int32(0), ap)
U:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+3836)))
	as = ar + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	H = o + -8
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	au = o + -4
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at | bi&3
	av = aq + 3824
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	e = o
	goto h
o:
	e = 0
	goto h
V:
	ao = Fn4493(m)
	a = m.M
	if ao != 0 {
		o = ao
		goto T
	}
	goto o
n:
	an = Fn4590(m, 19637168, b)
	a = m.M
	if an != 0 {
		G = an
		goto S
	}
	goto o
R:
	if 536870907 < uint32(b) {
		goto V
	}
	goto n
J:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		q = 0
		goto g
	}
	if 20 < uint32(b) {
		goto W
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	y = bl + b<<3
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	if z == bk {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))) = bn + -1
	Fn2386(m, z)
	a = m.M
	J = z
X:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	p = J
Y:
	aD = b << 2
	if aD == 0 {
		goto Z
	}
	base.MemoryFill(m, p+16, int32(0), aD)
Z:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	K = p + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = K
	aI = p + -4
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bo&3
	aJ = aE + 3824
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = K
	q = p
	goto g
q:
	q = 0
	goto g
aa:
	aC = Fn4493(m)
	a = m.M
	if aC != 0 {
		p = aC
		goto Y
	}
	goto q
p:
	aB = Fn4590(m, 19637168, b)
	a = m.M
	if aB != 0 {
		J = aB
		goto X
	}
	goto q
W:
	if 536870907 < uint32(b) {
		goto aa
	}
	goto p
I:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = k
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b
	*(*int32)(unsafe.Add(a, uint32(h+16))) = c
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = j
	d = h
	goto a
}
func Fn8534(m *base.Module, l0 int32, l1 int32) int32 {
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
	if l1 != 19619644 {
		goto m
	}
	Q = 16896318
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(g))) = 16866906
	aP = Fn4454(m, aM, 16823403, g)
	a = m.M
	m.G0 = g + 16
	aG = 0
o:
	m.G0 = l + 16
	return aG
l:
	f = Fn3334(m, l1, l+12)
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
	Fn4467(m, aS, 16842662)
	a = m.M
	j = R
	k = R
a:
	Fn2582(m, k)
	a = m.M
	Fn2582(m, f)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aT
	S = l + 8
	aU = *(*int32)(unsafe.Add(a, _consts[200]))
	if aU != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = 19950300
r:
	w = Fn9555(m, f)
	a = m.M
	if 1 <= uint32(w) {
		goto s
	}
	aV = Fn9564(m, S, f, w+1)
	a = m.M
t:
	aX = 0
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	if U == aX {
		goto e
	}
	if U == 68 {
		goto e
	}
	A = 0
	aY = *(*int32)(unsafe.Add(a, _consts[152]))
	aZ = Fn4495(m, aY, A, A)
	a = m.M
	j = 0
	k = A
	goto a
s:
	T = 0
	aW = Fn9564(m, S, f, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = T
	goto t
e:
	x = w + 1
	if 536870911 < uint32(x) {
		goto u
	}
	b = Fn2579(m, x<<2)
	a = m.M
	if b != 0 {
		goto v
	}
u:
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = Fn1228(m, a0)
	a = m.M
	goto d
v:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = V
	a2 = *(*int32)(unsafe.Add(a, _consts[200]))
	if a2 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = 19950300
w:
	c = Fn9555(m, f)
	a = m.M
	if uint32(x) <= uint32(c) {
		goto x
	}
	a3 = Fn9564(m, b, f, c+1)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	e = Fn2579(m, d<<2)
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
	Fn4467(m, bc, 16884468)
	a = m.M
	h = bb
b:
	Fn2582(m, e)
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
	a4 = Fn9564(m, b, f, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+W<<2))) = aH
I:
	goto y
g:
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	bw = Fn1228(m, bv)
	a = m.M
	j = 0
	k = b
	goto a
z:
	aE = 0
	bt = *(*int32)(unsafe.Add(a, _consts[152]))
	bu = Fn4495(m, bt, aE, aE)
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
	Fn4467(m, bl, 16884468)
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
	Fn4467(m, bj, 16921526)
	a = m.M
	J = bi
h:
	h = J
	goto b
M:
	bh = Fn3318(m, e, d)
	a = m.M
	h = bh
	goto b
L:
	bg = Fn3317(m, e, d)
	a = m.M
	h = bg
	goto b
K:
	switch d {
	case 0:
		J = 19697544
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
	o = Fn3297(m, d, I)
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
	aq = ap*24 + 19724404
U:
	h = aq
	goto b
T:
	aq = ap<<5 + 19723380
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
	Fn4467(m, bs, 16921526)
	a = m.M
	O = br
j:
	i = O
	goto c
ad:
	bq = Fn3318(m, b, c)
	a = m.M
	i = bq
	goto c
ac:
	bp = Fn3317(m, b, c)
	a = m.M
	i = bp
	goto c
ab:
	switch c {
	case 0:
		O = 19697544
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
	p = Fn3297(m, c, N)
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
	ay = ax*24 + 19724404
al:
	i = ay
	goto c
ak:
	ay = ax<<5 + 19723380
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
func Fn8640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, ay, i, az, aA, B, k, aB, aC, aD, aE, aF, aG, d, C, p int32
	var D, E, aH, aI, F, G, b, H, aJ, I, J, K, L, aK, N, aL int32
	var aM, O, aN, q, P, Q, R, aO, aP, S, r, T, aQ, s, U, V int32
	var aR, t, aS, aT, aU, W, X, j, c, u, aV, aW, aX, Y, aY, e int32
	var v, aZ, a0, w, x, Z, aa, g, ab, a1, ac, ad, ae, af, l, a2 int32
	var y, z, ag, a3, ah, a4, f, h, ai, aj, a5, ak, al, am, a6, an int32
	var ao, ap, n, a7, aq, ar, as, at, au, a8, av, a9, aw, ax, o int32
	A = 0
	ay = m.G0
	i = ay - 16
	m.G0 = i
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if A < az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aA, 16898728)
	a = m.M
	o = A
b:
	m.G0 = i + 16
	return o
p:
	B = 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	aB = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&B == 0 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aE, 16878704)
		a = m.M
		o = aD
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	d = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	C = 0
	p = *(*int32)(unsafe.Add(a, uint32(d+84)))
	D = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if p&4 == C {
		G = D
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+444)))
	aH = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(E+12)))
	F = aH + aI
	G = D + F<<2 + (F+3)&-4 + 4
q:
	b = Fn4589(m, G, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != C))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
r:
	Fn2386(m, b)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if aJ&4 == 0 {
		goto h
	}
	Fn2054(m, b, d)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = I
	if l2 == I {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
s:
	L = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	N = i + 12
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	aM = Fn3312(m, aK, aL, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = aM
	O = 8
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b+O))) = aN
	q = 1
	P = l1 + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if l1 == 0 {
		goto t
	}
	R = 4
	aO = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&R != 0 {
		goto u
	}
t:
	Fn4503(m, 16937735, 557)
	a = m.M
	s = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	if s != 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto a
	}
x:
	Fn2323(m, b)
	a = m.M
a:
	o = 0
	goto b
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Q < S {
		goto y
	}
	r = S
z:
	if q < r {
		goto A
	}
	T = q
B:
	aQ = Fn2802(m, l1+20, T-q)
	a = m.M
	s = aQ
	goto v
y:
	r = Q
	goto z
A:
	T = r
	goto B
w:
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if l2 == 0 {
		X = L
		goto C
	}
	if l2 == 0 {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if t == 19614240 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aS&536870912 != 0 {
		goto c
	}
	aT = Fn2866(m, t, 19614240)
	a = m.M
	if aT != 0 {
		goto c
	}
D:
	Fn4503(m, 16937485, 4611)
	a = m.M
	W = -1
E:
	X = W
C:
	if 7 < X+aR {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if c == 0 {
		goto k
	}
	if c == 0 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if u == 19614240 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if aV&536870912 != 0 {
		goto d
	}
	aW = Fn2866(m, u, 19614240)
	a = m.M
	if aW != 0 {
		goto d
	}
F:
	Fn4503(m, 16937485, 4611)
	a = m.M
	Y = -1
G:
	if Y == 0 {
		goto k
	}
	aY = m.G0
	e = aY - 16
	m.G0 = e
	if c == 0 {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if v == 19614240 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aZ&536870912 != 0 {
		goto e
	}
	a0 = Fn2866(m, v, 19614240)
	a = m.M
	if a0 != 0 {
		goto e
	}
H:
	Fn4503(m, 16937485, 3866)
	a = m.M
	f = 0
f:
	m.G0 = e + 16
	if f == 0 {
		goto g
	}
	h = Fn590(m, f)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	if h == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto I
	}
	ak = Fn583(m, j, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		an = ak
		goto J
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto K
	}
	Fn2323(m, h)
	a = m.M
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	an = a6
J:
	if an != 0 {
		goto m
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto a
	}
	goto x
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = aU
	goto E
j:
	n = b + -8
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		goto L
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 4334
	goto j
k:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	goto n
d:
	aX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Y = aX
	goto G
e:
	w = 0
	x = c + 8
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = Fn1692(m, Z)
	a = m.M
	if aa == w {
		f = w
		goto f
	}
	g = aa
	ab = Z
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if ab == a1 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto o
	}
	Fn2323(m, g)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	af = Fn1692(m, ae)
	a = m.M
	if af != 0 {
		g = af
		ab = ae
		goto N
	}
	f = w
	goto f
O:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	a2 = Fn1938(m, c, e+12, l, e+8, l)
	a = m.M
	if a2 == l {
		goto P
	}
	y = 0
Q:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(a3+y))) = z
	ah = 0
	a4 = Fn1938(m, c, e+12, ah, e+8, ah)
	a = m.M
	if a4 != 0 {
		y = y + 4
		goto Q
	}
P:
	f = g
	goto f
m:
	ao = Fn590(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ao
	if ao == 0 {
		goto g
	}
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	goto m
S:
	o = b
	goto b
L:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+3836)))
	as = ar + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = n
	au = b + -4
	a8 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at | a8&3
	av = aq + 3824
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = n
	goto S
}
func Fn8772(m *base.Module, l0 int32, l1 int32) {
	h := m.M
	var i, j, k, l, n, o, p, q, a, b, c, d, e, f, g int64
	i = *(*int64)(unsafe.Add(h, uint32(l0+8)))
	j = *(*int64)(unsafe.Add(h, uint32(l0+16)))
	k = *(*int64)(unsafe.Add(h, uint32(l0+24)))
	l = *(*int64)(unsafe.Add(h, uint32(l0+32)))
	n = *(*int64)(unsafe.Add(h, uint32(l0+40)))
	o = *(*int64)(unsafe.Add(h, uint32(l0+48)))
	p = *(*int64)(unsafe.Add(h, uint32(l0+56)))
	q = *(*int64)(unsafe.Add(h, uint32(l0)))
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	*(*int64)(unsafe.Add(h, uint32(l1))) = q<<(uint(a)%64) | q&b<<(uint(c)%64) | (q&d<<(uint(e)%64) | q&f<<(uint(g)%64)) | (int64(uint64(q)>>(uint(g)%64))&f | int64(uint64(q)>>(uint(e)%64))&d | (int64(uint64(q)>>(uint(c)%64))&b | int64(uint64(q)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+56)) = p<<(uint(a)%64) | p&b<<(uint(c)%64) | (p&d<<(uint(e)%64) | p&f<<(uint(g)%64)) | (int64(uint64(p)>>(uint(g)%64))&f | int64(uint64(p)>>(uint(e)%64))&d | (int64(uint64(p)>>(uint(c)%64))&b | int64(uint64(p)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+48)) = o<<(uint(a)%64) | o&b<<(uint(c)%64) | (o&d<<(uint(e)%64) | o&f<<(uint(g)%64)) | (int64(uint64(o)>>(uint(g)%64))&f | int64(uint64(o)>>(uint(e)%64))&d | (int64(uint64(o)>>(uint(c)%64))&b | int64(uint64(o)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+40)) = n<<(uint(a)%64) | n&b<<(uint(c)%64) | (n&d<<(uint(e)%64) | n&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+32)) = l<<(uint(a)%64) | l&b<<(uint(c)%64) | (l&d<<(uint(e)%64) | l&f<<(uint(g)%64)) | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))&d | (int64(uint64(l)>>(uint(c)%64))&b | int64(uint64(l)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+24)) = k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+16)) = j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+8)) = i<<(uint(a)%64) | i&b<<(uint(c)%64) | (i&d<<(uint(e)%64) | i&f<<(uint(g)%64)) | (int64(uint64(i)>>(uint(g)%64))&f | int64(uint64(i)>>(uint(e)%64))&d | (int64(uint64(i)>>(uint(c)%64))&b | int64(uint64(i)>>(uint(a)%64))))
	return
}
func Fn8821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
					Fn8817(m, k, h, H, H, e-base.I64_extend_i32_u(l)+64, g)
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
						Fn8817(m, k, h, P, P, q, o)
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
						Fn8817(m, C, B, E, E, p, j)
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
func Fn8851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, E, s, t, F, G, u, aA, aB, aC, H, I, aD, aE, aF int32
	var J, K, aG, aH, aI, L, N, aJ, aK, aL, O, v, w, P, Q, x int32
	var aM, aN, aO, R, S, aP, aQ, aR, T, U, aS, aT, aU, V, W, aV int32
	var aW, aX, X, Y, k, aY, c, Z, aZ, a0, a1, g, l, y, a2, a3 int32
	var aa, ab, ac, ad, ae, z, af, ag, ah, A, a4, d, ai, a5, a6, a7 int32
	var h, n, B, a8, a9, aj, ak, al, am, an, o, ba, e, ao, bb, bc int32
	var bd, i, p, C, be, bf, ap, aq, ar, as, at, q, bg, f, au, bh int32
	var bi, bj, j, r, D, bk, bl, av, aw, ax, ay int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	_, _, _, _ = a3, a9, bf, bl
	az = m.G0
	b = az - 448
	m.G0 = b
	E = 72
	base.MemoryFill(m, b+368, int32(0), E)
	if uint32(E) < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b+368, l1, l2)
e:
	base.MemoryFill(m, b+288, int32(54), int32(72))
	s = -72
w:
	t = b + 288 + s
	F = 72
	G = t + F
	u = b + 368 + s
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u+F))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aC = aA ^ aB
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aC)
	H = 73
	I = t + H
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u+H))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aF = aD ^ aE
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aF)
	J = 74
	K = t + J
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+J))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aI = aG ^ aH
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aI)
	L = 75
	N = t + L
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+L))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aL = aJ ^ aK
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aL)
	O = s + 4
	if O != 0 {
		s = O
		goto w
	}
	base.MemoryFill(m, b+208, int32(92), int32(72))
	v = -72
x:
	w = b + 208 + v
	P = 72
	Q = w + P
	x = b + 368 + v
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x+P))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aO = aM ^ aN
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aO)
	R = 73
	S = w + R
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x+R))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aR = aP ^ aQ
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aR)
	T = 74
	U = w + T
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x+T))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aU = aS ^ aT
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aU)
	V = 75
	W = w + V
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+V))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aX)
	X = v + 4
	if X != 0 {
		v = X
		goto x
	}
	base.MemoryFill(m, b, int32(0), int32(200))
	if l4 != 0 {
		goto y
	}
	Fn8798(m, 11, b, b+288, 72)
	a = m.M
z:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	base.MemoryFill(m, b, int32(0), int32(200))
	o = b + 208
	ba = m.G0
	e = ba - 288
	m.G0 = e
	ao = 3
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	bd = base.I32_div_u_s(1*bb, bc)
	i = 0
	p = o
	C = o
A:
	if uint32(bd) <= uint32(i) {
		goto B
	}
	base.MemoryFill(m, e+32, int32(0), int32(256))
	switch ao {
	case 0, 5:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(e))) = 16938329
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = Fn9489(m, be, 17035231, e)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8814(m, b+368, l1, l2)
	a = m.M
	goto e
y:
	Y = 288
	k = b + Y
	aY = m.G0
	c = aY - Y
	m.G0 = c
	Z = 3
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	a1 = base.I32_div_u_s(1*aZ, a0)
	g = 0
	l = k
	y = k
H:
	if uint32(a1) <= uint32(g) {
		goto I
	}
	base.MemoryFill(m, c+32, int32(0), int32(256))
	switch Z {
	case 0, 5:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938329
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = Fn9489(m, a2, 17035231, c)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ae = 72
	z = base.I32_div_u_s(l4, ae)
	af = z + -1
	ag = l4 - z*ae
	ah = base.B2i32(71 < uint32(l4)) & base.B2i32(ag == 0)
	if ah != 0 {
		goto P
	}
	A = z
Q:
	a4 = m.G0
	d = a4 - 288
	m.G0 = d
	ai = 3
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	a7 = base.I32_div_u_s(A*a5, a6)
	h = 0
	n = l3
	B = l3
R:
	if uint32(a7) <= uint32(h) {
		goto S
	}
	base.MemoryFill(m, d+32, int32(0), int32(256))
	switch ai {
	case 0, 5:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(d))) = 16938329
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = Fn9489(m, a8, 17035231, d)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 288
	goto O
a:
	Fn8797(m, c+32, b)
	a = m.M
	g = g + 1
	l = l + 136
	y = y + 144
	goto H
Y:
	base.MemoryCopy(m, c+32, l, int32(136))
	goto a
f:
	base.MemoryCopy(m, c+32, ad, int32(168))
	goto a
N:
	ad = k + g*168
	goto f
g:
	base.MemoryCopy(m, c+32, ac, int32(72))
	goto a
M:
	ac = k + g*72
	goto g
h:
	base.MemoryCopy(m, c+32, ab, int32(104))
	goto a
L:
	ab = k + g*104
	goto h
i:
	base.MemoryCopy(m, c+32, aa, int32(144))
	goto a
K:
	aa = y
	goto i
J:
	switch Z {
	default:
		goto Y
	case 1:
		aa = k + g*136
		goto i
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
	}
	ad = l
	goto f
aa:
	ac = l
	goto g
Z:
	ab = l
	goto h
P:
	A = af
	goto Q
ab:
	if ah != 0 {
		goto ac
	}
	an = ag
ad:
	Fn8798(m, 11, b, l3+A*72, an)
	a = m.M
	goto z
S:
	m.G0 = d + 288
	goto ab
b:
	Fn8797(m, d+32, b)
	a = m.M
	h = h + 1
	n = n + 136
	B = B + 144
	goto R
ae:
	base.MemoryCopy(m, d+32, n, int32(136))
	goto b
j:
	base.MemoryCopy(m, d+32, am, int32(168))
	goto b
X:
	am = l3 + h*168
	goto j
k:
	base.MemoryCopy(m, d+32, al, int32(72))
	goto b
W:
	al = l3 + h*72
	goto k
l:
	base.MemoryCopy(m, d+32, ak, int32(104))
	goto b
V:
	ak = l3 + h*104
	goto l
m:
	base.MemoryCopy(m, d+32, aj, int32(144))
	goto b
U:
	aj = B
	goto m
T:
	switch ai {
	default:
		goto ae
	case 1:
		aj = l3 + h*136
		goto m
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
	}
	am = n
	goto j
ag:
	al = n
	goto k
af:
	ak = n
	goto l
ac:
	an = af*-72 + l4
	goto ad
ah:
	at = 288
	q = b + at
	bg = m.G0
	f = bg - at
	m.G0 = f
	au = 3
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	bj = base.I32_div_u_s(0*bh, bi)
	j = 0
	r = q
	D = q
ai:
	if uint32(bj) <= uint32(j) {
		goto aj
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch au {
	case 0, 5:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16938329
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	bl = Fn9489(m, bk, 17035231, f)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 288
	goto ah
c:
	Fn8797(m, e+32, b)
	a = m.M
	i = i + 1
	p = p + 136
	C = C + 144
	goto A
ap:
	base.MemoryCopy(m, e+32, p, int32(136))
	goto c
n:
	base.MemoryCopy(m, e+32, as, int32(168))
	goto c
G:
	as = o + i*168
	goto n
o:
	base.MemoryCopy(m, e+32, ar, int32(72))
	goto c
F:
	ar = o + i*72
	goto o
p:
	base.MemoryCopy(m, e+32, aq, int32(104))
	goto c
E:
	aq = o + i*104
	goto p
q:
	base.MemoryCopy(m, e+32, ap, int32(144))
	goto c
D:
	ap = C
	goto q
C:
	switch ao {
	default:
		goto ap
	case 1:
		ap = o + i*136
		goto q
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
	}
	as = p
	goto n
ar:
	ar = p
	goto o
aq:
	aq = p
	goto p
as:
	Fn8798(m, 11, b, b+288, 64)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	m.G0 = b + 448
	return
aj:
	m.G0 = f + 288
	goto as
d:
	Fn8797(m, f+32, b)
	a = m.M
	j = j + 1
	r = r + 136
	D = D + 144
	goto ai
at:
	base.MemoryCopy(m, f+32, r, int32(136))
	goto d
r:
	base.MemoryCopy(m, f+32, ay, int32(168))
	goto d
ao:
	ay = q + j*168
	goto r
s:
	base.MemoryCopy(m, f+32, ax, int32(72))
	goto d
an:
	ax = q + j*72
	goto s
t:
	base.MemoryCopy(m, f+32, aw, int32(104))
	goto d
am:
	aw = q + j*104
	goto t
u:
	base.MemoryCopy(m, f+32, av, int32(144))
	goto d
al:
	av = D
	goto u
ak:
	switch au {
	default:
		goto at
	case 1:
		av = q + j*136
		goto u
	case 2:
		goto au
	case 3:
		goto av
	case 4:
	}
	ay = r
	goto r
av:
	ax = r
	goto s
au:
	aw = r
	goto t
}
func Fn8878(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, D, n, E, ab, F, G, o, ac, ad, p, ae, af, ag, H, I int32
	var J, q, r, K, L, N, s, ah, O, e, t, f, g, P, Q, u int32
	var R, ai, h, v, S, T, U, w, V, W, X, i, j, Y, x, aj int32
	var d, ak, k, l, Z, y, al, z, A, B, aa, C, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 0 {
		goto c
	}
	D = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if n != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	E = 4
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+E))) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 8
	o = F + G
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = o
	ac = *(*int32)(unsafe.Add(a, uint32(F+E)))
	*(*int32)(unsafe.Add(a, uint32(l0+G))) = o + ac
b:
	b = 1
a:
	return b
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto d
	}
	if e != t+8 {
		goto d
	}
	f = (O - e) << 1
	if 0 <= f {
		goto h
	}
	return 0
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = ad - n
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ae <= p {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	H = l0 + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	if p == 0 {
		goto i
	}
	base.MemoryCopy(m, I+8, n, p)
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = J + 8
	r = 0
	K = l0 + 12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == r {
		s = r
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if N == 0 {
		s = r
		goto e
	}
	s = L - N
e:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = q
	*(*int32)(unsafe.Add(a, uint32(K))) = q + s
	ah = *(*int32)(unsafe.Add(a, uint32(J+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + ah
	goto b
d:
	U = 0
	w = O - e
	if w < U {
		b = U
		goto a
	}
	V = 1024
	if uint32(w) < uint32(V) {
		i = V
		goto j
	}
	W = 0
	X = w << 1
	if X < W {
		b = W
		goto a
	}
	i = X
j:
	j = 0
	Y = i + 8
	if j < Y {
		goto k
	}
	x = j
l:
	if x == 0 {
		b = j
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn8870(m, aj, x, 8648)
	a = m.M
	if d == 0 {
		b = j
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	*(*int32)(unsafe.Add(a, uint32(d+4))) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == l {
		z = k
		goto m
	}
	if l != 0 {
		goto n
	}
	Z = 0
o:
	if k != 0 {
		goto p
	}
	y = 0
q:
	if y == 0 {
		goto r
	}
	base.MemoryCopy(m, d+8, l, y)
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = al
m:
	A = d + 8
	B = 0
	if z == B {
		C = B
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aa == 0 {
		C = B
		goto f
	}
	C = z - aa
f:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = A + C
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + i
	goto b
h:
	g = 0
	if f == g {
		b = g
		goto a
	}
	P = f + 8
	Q = 0
	if Q < P {
		goto s
	}
	u = Q
t:
	if u == 0 {
		b = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn8965(m, ai, t, u, 8608)
	a = m.M
	if h == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	v = h + 8
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = v
	if R != 0 {
		goto u
	}
	S = 0
v:
	if e != 0 {
		goto w
	}
	T = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = v + T
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + f
	goto b
s:
	u = P
	goto t
u:
	S = R - e
	goto v
w:
	T = S
	goto x
k:
	x = Y
	goto l
n:
	Z = k - l
	goto o
p:
	y = Z
	goto q
}
func Fn9054(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, B, C, D, j, E, k, c, l, F, G, H, n, I, o int32
	var d, p, J, K, L, q, N, e, f, r, O, P, Q, s, R, t int32
	var g, u, S, T, U, v, V, w, h, x, W, X, Y, y, Z, z int32
	var aa, A int32
	if l0 == 0 {
		return 6
	}
	b = 0
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if uint32((i+-97)&255) < 26 {
		goto c
	}
	B = i
d:
	C = B & 255
	if C != 0 {
		goto e
	}
	D = 2
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))))
	if uint32((j+-97)&255) < 26 {
		goto g
	}
	E = j
h:
	if C == E&255 {
		goto i
	}
	k = 1
j:
	if k == 0 {
		b = b + 1
		goto b
	}
	switch k + -1 {
	default:
	case 1:
		goto k
	}
	c = 0
l:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((l+-97)&255) < 26 {
		goto m
	}
	F = l
n:
	G = F & 255
	if G != 0 {
		goto o
	}
	H = 2
p:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[203]))))
	if uint32((n+-97)&255) < 26 {
		goto q
	}
	I = n
r:
	if G == I&255 {
		goto s
	}
	o = 1
t:
	if o == 0 {
		c = c + 1
		goto l
	}
	switch o + -1 {
	default:
	case 1:
		goto u
	}
	d = 0
v:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((p+-97)&255) < 26 {
		goto w
	}
	J = p
x:
	K = J & 255
	if K != 0 {
		goto y
	}
	L = 2
z:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[204]))))
	if uint32((q+-97)&255) < 26 {
		goto A
	}
	N = q
B:
	if K == N&255 {
		goto C
	}
	e = 1
D:
	if e == 0 {
		d = d + 1
		goto v
	}
	switch e + -1 {
	default:
	case 1:
		A = e
		goto a
	}
	f = 0
E:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if uint32((r+-97)&255) < 26 {
		goto F
	}
	O = r
G:
	P = O & 255
	if P != 0 {
		goto H
	}
	Q = 2
I:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[205]))))
	if uint32((s+-97)&255) < 26 {
		goto J
	}
	R = s
K:
	if P == R&255 {
		goto L
	}
	t = 1
M:
	if t == 0 {
		f = f + 1
		goto E
	}
	switch t + -1 {
	default:
	case 1:
		goto N
	}
	g = 0
O:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if uint32((u+-97)&255) < 26 {
		goto P
	}
	S = u
Q:
	T = S & 255
	if T != 0 {
		goto R
	}
	U = 2
S:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[206]))))
	if uint32((v+-97)&255) < 26 {
		goto T
	}
	V = v
U:
	if T == V&255 {
		goto V
	}
	w = 1
W:
	if w == 0 {
		g = g + 1
		goto O
	}
	switch w + -1 {
	default:
	case 1:
		goto X
	}
	h = 0
Y:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if uint32((x+-97)&255) < 26 {
		goto Z
	}
	W = x
aa:
	X = W & 255
	if X != 0 {
		goto ab
	}
	Y = 2
ac:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[207]))))
	if uint32((y+-97)&255) < 26 {
		goto ad
	}
	Z = y
ae:
	if X == Z&255 {
		goto af
	}
	z = 1
ag:
	if z == 0 {
		h = h + 1
		goto Y
	}
	aa = -1
	switch z + aa {
	default:
		A = aa
	case 1:
		goto ah
	}
a:
	return A
c:
	B = i + -32
	goto d
e:
	D = 0
	goto f
g:
	E = j + -32
	goto h
i:
	k = D
	goto j
k:
	A = 0
	goto a
m:
	F = l + -32
	goto n
o:
	H = 0
	goto p
q:
	I = n + -32
	goto r
s:
	o = H
	goto t
u:
	return 1
w:
	J = p + -32
	goto x
y:
	L = 0
	goto z
A:
	N = q + -32
	goto B
C:
	e = L
	goto D
F:
	O = r + -32
	goto G
H:
	Q = 0
	goto I
J:
	R = s + -32
	goto K
L:
	t = Q
	goto M
N:
	return 3
P:
	S = u + -32
	goto Q
R:
	U = 0
	goto S
T:
	V = v + -32
	goto U
V:
	w = U
	goto W
X:
	return 4
Z:
	W = x + -32
	goto aa
ab:
	Y = 0
	goto ac
ad:
	Z = y + -32
	goto ae
af:
	z = Y
	goto ag
ah:
	return 5
}
func Fn9116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
