//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90"
	"math"
	"unsafe"
)

func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, d, j, ac, s, k, ad, t, ae, u, v, af, ag, w, ah, ai int32
	var x, y, aj, l, z, A, B, C, ak, b, e, n, D, al, am, an int32
	var E, ao, ap, aq, F, ar, G, as, f, at, H, I, au, J, av, aw int32
	var K, ax, ay, az, o, L, N, O, P, aA, aB, p, Q, R, g, S int32
	var T, aC, aD, c, U, q, r, V, W, X, Y, Z, aE, aF, aa, h int32
	var i int32
	_, _ = ak, aA
	ab = m.G0
	d = ab - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if j != ac {
		goto d
	}
	s = 24
	k = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	if k == ad {
		goto e
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	ag = *(*int32)(unsafe.Add(a, uint32(v+af<<6+2816)))
	if ag == 1 {
		goto f
	}
	w = 102
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	x = 16
	y = d + x
	aj = m.G0
	l = aj - x
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	z = -5
	if u == z {
		goto h
	}
	A = u + 1
i:
	B = -5
	if t == B {
		goto j
	}
	C = t + 1
k:
	ak = Fn89(m, l0, ai, j, A, ae, C, 16895493, y)
	a = m.M
	m.G0 = l + 16
	i = ah
b:
	m.G0 = d + 32
	return i
e:
	b = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	n = e & 32
	switch int32(uint32(e)>>2)&7 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if n == 0 {
		goto n
	}
	if e&64 != 0 {
		goto o
	}
	F = 28
p:
	G = b + F
q:
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	f = as
a:
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 1 < at {
		goto c
	}
	H = f + -97
	if 18 < uint32(H) {
		goto c
	}
	if int32(1)<<(uint(H)%32)&393217 != 0 {
		goto r
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	au = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	aw = *(*int32)(unsafe.Add(a, uint32(J+av<<6+2816)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	if aw == 1 {
		goto s
	}
	K = 102
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = m.G0
	o = az - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	L = -5
	if k == L {
		goto u
	}
	N = k + 1
v:
	O = -5
	if I == O {
		goto w
	}
	P = I + 1
x:
	aA = Fn89(m, l0, ay, j, N, au, P, 17049121, d)
	a = m.M
	m.G0 = o + 16
	i = ax
	goto b
f:
	w = 116
	goto g
h:
	A = z
	goto i
j:
	C = B
	goto k
m:
	if n == 0 {
		goto y
	}
	if e&64 != 0 {
		goto z
	}
	E = 28
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b+E))))
	f = ao
	goto a
l:
	if n == 0 {
		goto B
	}
	if e&64 != 0 {
		goto C
	}
	D = 28
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
	f = al
	goto a
B:
	am = *(*int32)(unsafe.Add(a, uint32(b+28)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	f = an
	goto a
C:
	D = 20
	goto D
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	f = aq
	goto a
z:
	E = 20
	goto A
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b+28)))
	G = ar
	goto q
o:
	F = 20
	goto p
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Q = 8
	R = 4
	g = *(*int32)(unsafe.Add(a, uint32(p+R)))
	S = *(*int32)(unsafe.Add(a, uint32(g+R)))
	T = S + Q
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aC) < uint32(T) {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	V = g
	W = S
	X = T
	Y = aD
F:
	*(*int32)(unsafe.Add(a, uint32(V+4))) = X
	Z = Y + W
	if Z != 0 {
		goto G
	}
H:
	aE = Fn4137(m)
	a = m.M
	h = aE
I:
	if h != 0 {
		goto J
	}
	i = 0
	goto b
s:
	K = 116
	goto t
u:
	N = L
	goto v
w:
	P = O
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aB
	i = h
	goto b
G:
	aF = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if aa == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aa
K:
	h = Z
	goto I
E:
	c = Fn2362(m, 8208)
	a = m.M
	if c == 0 {
		goto H
	}
	U = 8
	*(*int32)(unsafe.Add(a, uint32(c+U))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	*(*int32)(unsafe.Add(a, uint32(g+U))) = c
	r = (c+23)&-8 - q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	V = c
	W = r
	X = r + Q
	Y = q
	goto F
}
func Fn345(m *base.Module, l0 int32) int32 {
	a := m.M
	var a1, c, J, K, n, u, L, N, a2, O, P, Q, R, a3, S, T int32
	var a4, a5, a6, U, a7, a8, V, o, a9, W, ba, bb, X, C, Y, bc int32
	var f, g, Z, aa, bd, be, ab, p, bf, ac, bg, h, ad, bh, ae, bi int32
	var af, bj, ag, bk, bl, ah, bm, D, i, v, E, ai, q, w, aj, ak int32
	var bn, al, am, an, ao, bo, bp, ap, x, aq, bq, br, bs, F, bt, ar int32
	var bu, as, at, au, bv, bw, bx, G, by, j, bz, bA, av, aw, bB, bC int32
	var ax, bD, bE, bF, bG, ay, d, r, bH, b, az, bI, bJ, aA, bK, aB int32
	var bL, bM, bN, y, aC, aD, bO, bP, bQ, bR, bS, bT, e, bU, bV, aE int32
	var aF, bW, aG, bX, aH, bY, aI, bZ, b0, b1, H, b2, k, b3, b4, aJ int32
	var aK, b5, b6, aL, b7, b8, b9, ca, aM, s, z, cb, A, cc, B, aN int32
	var aO, aP, cd, ce, aQ, t, cf, aR, cg, l, aS, ch, aT, ci, aU, cj int32
	var aV, ck, cl, aW, cm, I, aX, cn, aY, co, cp, aZ, a0 int32
	a1 = m.G0
	c = a1 - 16
	m.G0 = c
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	S = 12
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	if T != a4 {
		U = T
		goto w
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = a6
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+U<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	if V == 0 {
		goto i
	}
	o = V
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a9 != 1032 {
		goto z
	}
	W = 8
	ba = *(*int32)(unsafe.Add(a, uint32(o+W)))
	*(*int32)(unsafe.Add(a, uint32(l0+W))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(c+S))) = bb
	C = 1
j:
	if C == 0 {
		goto A
	}
	Y = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + -1
k:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = co
B:
	m.G0 = c + 16
	return a0
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a3, 16915269)
	a = m.M
	goto h
v:
	u = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(n+788)))
	N = 8192
	if uint32(L+N) < uint32(u) {
		R = 0
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if a2 != 0 {
		P = 1
		Q = L
		goto D
	}
	Fn3722(m, n)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(n+788)))
	P = base.B2i32(uint32(u) <= uint32(O+N))
	Q = O
D:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(u))
C:
	m.G0 = u
	if R == 0 {
		goto h
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aZ + -1
	a0 = 0
	goto B
b:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aZ = cp + -1
	goto l
A:
	f = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = 1032
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if ab == 0 {
		goto E
	}
	p = ab
F:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if bf == Z {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ac != 0 {
		p = ac
		goto F
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn4698(m, bg, 16)
	a = m.M
	if h != 0 {
		goto H
	}
	D = -1
m:
	if D != 0 {
		goto n
	}
	i = l0 + 88
	v = l0 + 60
	E = g
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	if ai == 4000 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != 0 {
		goto J
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = -1
	goto j
i:
	C = 0
	goto j
z:
	X = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if X != 0 {
		o = X
		goto y
	}
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto k
n:
	aX = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cn + -1
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aa
	ah = 8
	bm = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	*(*int32)(unsafe.Add(a, uint32(p+ah))) = bm
	D = 0
	goto m
H:
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(h+ad))) = aa
	bh = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	ae = bh + g<<2
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 28
	bj = *(*int32)(unsafe.Add(a, uint32(bi+af)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bj
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	ag = 8
	bk = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	*(*int32)(unsafe.Add(a, uint32(h+ag))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(bl+af))) = h
	D = 0
	goto m
q:
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if bp != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	x = Fn345(m, l0)
	a = m.M
	if x == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aq != bq {
		F = aq
		goto K
	}
	br = Fn64(m, l0)
	a = m.M
	if br < 0 {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = bs
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(bt+F<<2)))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bu != 23 {
		as = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	as = ar
M:
	at = as
N:
	if at == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != bv {
		G = au
		goto O
	}
	bw = Fn64(m, l0)
	a = m.M
	if bw < 0 {
		goto P
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bx
O:
	by = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(by+G<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if bz != 1 {
		ay = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	bA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	av = Fn759(m, bA)
	a = m.M
	if av != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
d:
	if d == 0 {
		goto c
	}
	r = 0
	bH = m.G0
	b = bH - 16
	m.G0 = b
	az = 4
	bI = *(*int32)(unsafe.Add(a, uint32(x+az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d+az)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	aA = Fn3070(m, 16970236, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	if aA == r {
		e = r
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn3054(m, bK, b+12)
	a = m.M
	aB = l0 + 20
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = Fn4699(m, bL, bM)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < bN {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		e = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		e = r
		goto a
	}
	Fn2144(m, y)
	a = m.M
	e = r
a:
	m.G0 = b + 16
	if e == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if bU != 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = bV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	B = e
	aN = aE
S:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO <= E {
		aY = aN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	aP = 1032
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+g<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if aQ == 0 {
		goto T
	}
	t = aQ
U:
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if cf == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if aR != 0 {
		t = aR
		goto U
	}
T:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, cg, 16)
	a = m.M
	if l != 0 {
		goto W
	}
	I = -1
t:
	if I == 0 {
		E = aO
		goto I
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bo, 16915269)
	a = m.M
	goto q
J:
	w = m.G0
	aj = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ak = 8192
	if uint32(aj+ak) < uint32(w) {
		ao = 0
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bn != 0 {
		am = 1
		an = aj
		goto Y
	}
	Fn3722(m, q)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q+788)))
	am = base.B2i32(uint32(w) <= uint32(al+ak))
	an = al
Y:
	ao = am & base.B2i32(uint32(an+-16384) <= uint32(w))
X:
	m.G0 = w
	if ao == 0 {
		goto q
	}
	goto o
e:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	A = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if cc != 0 {
		aZ = A
		goto l
	}
	if z == 0 {
		aY = A
		goto p
	}
	B = z
	aN = A
	goto S
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if bY != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI != bZ {
		H = aI
		goto Z
	}
	b0 = Fn64(m, l0)
	a = m.M
	if b0 < 0 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = b1
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(b2+H<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 != 1 {
		aM = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aJ = Fn759(m, b4)
	a = m.M
	if aJ != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
f:
	if s != 0 {
		z = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	z = 0
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = 0
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto d
r:
	d = ay
	goto d
Q:
	aw = Fn75(m, l0, av)
	a = m.M
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bC = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ax = 20
	bD = *(*int32)(unsafe.Add(a, uint32(j+ax)))
	bE = *(*int32)(unsafe.Add(a, uint32(j+24)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	bG = Fn3510(m, aw, 1, bB, bC, bD, bE, bF)
	a = m.M
	ay = bG
	goto r
s:
	aF = 0
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = *(*int32)(unsafe.Add(a, uint32(bW+88)))
	if aG == aF {
		aH = aF
		goto ac
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	aH = bX
ac:
	if aH == 0 {
		z = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
R:
	bO = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bP = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bT = Fn3510(m, y, 1, bO, bP, bQ, bR, bS)
	a = m.M
	e = bT
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
	goto f
u:
	s = aM
	goto f
ab:
	aK = Fn75(m, l0, aJ)
	a = m.M
	if aK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		s = 0
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aL = 20
	b7 = *(*int32)(unsafe.Add(a, uint32(k+aL)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	ca = Fn3510(m, aK, 1, b5, b6, b7, b8, b9)
	a = m.M
	aM = ca
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(t+4))) = B
	aW = 8
	cm = *(*int32)(unsafe.Add(a, uint32(l0+aW)))
	*(*int32)(unsafe.Add(a, uint32(t+aW))) = cm
	I = 0
	goto t
W:
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(l+aS))) = B
	ch = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	aT = ch + g<<2
	ci = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = 28
	cj = *(*int32)(unsafe.Add(a, uint32(ci+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cj
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	aV = 8
	ck = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	*(*int32)(unsafe.Add(a, uint32(l+aV))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(cl+aU))) = l
	I = 0
	goto t
}
func Fn521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, p, H, I, J, K, L, N, q, r, O, s, j, e, f int32
	var t, k, u, P, Q, R, l, S, T, n, v, i, w, x, g, y int32
	var z, c, A, B, U, V, o, W, X, C, D, d, E, F, h int32
	_, _ = L, X
	G = m.G0
	b = G - 48
	m.G0 = b
	if l1 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if H&16 != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn4103(m, K, 16850188, b+32)
	a = m.M
	h = J
b:
	m.G0 = b + 48
	return h
c:
	f = Fn2628(m, l0, 20278320)
	a = m.M
	if f != 0 {
		goto j
	}
	t = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if u == t {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if P != 0 {
		d = t
		goto a
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	l = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = m.G0
	n = T - 16
	m.G0 = n
	v = k + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	if i == l {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	g = Fn3064(m, 16964512, b)
	a = m.M
	if g == 0 {
		goto e
	}
	Fn4107(m, k, S, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	m.G0 = n + 16
	d = l
a:
	if e == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	h = d
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q != 20225472 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		h = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	h = l0
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if N == 0 {
		goto g
	}
	j = l1
	e = 0
	goto c
l:
	if q == 20189268 {
		O = Fn2152(m, l0)
		a = m.M
		h = O
		goto b
	}
	if l1 != 0 {
		j = l1
		e = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	j = s
	e = s
	goto c
j:
	c = Fn862(m, f, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	if c == 0 {
		d = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&16 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	X = Fn4103(m, W, 16974142, b+16)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		d = o
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		d = o
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = o
	goto a
}
func Fn591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, e, s, h, V, t, f, u, W, X, v, w, b, x, y, n int32
	var Y, z, Z, A, B, j, C, o, D, E, p, F, G, g, H, I int32
	var aa, c, ab, k, ac, ad, ae, af, ag, J, ah, K, ai, aj, L, ak int32
	var q, N, O, r, P, al, Q, R, i, S, T, l, d int32
	_, _, _ = V, ag, ak
	U = m.G0
	e = U - 16
	m.G0 = e
	if l0 != l1 {
		goto g
	}
	d = 1
a:
	m.G0 = e + 16
	return d
g:
	s = l0
	h = 0
h:
	V = Fn2158(m, s, 20277132, e+12)
	a = m.M
	t = 0
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == t {
		b = t
		goto b
	}
	u = 4
	W = *(*int32)(unsafe.Add(a, uint32(f+u)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&u == 0 {
		goto i
	}
	b = f
b:
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	if b != 0 {
		goto j
	}
	n = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if z == n {
		A = n
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = Z
k:
	if A != 0 {
		goto l
	}
	B = n
m:
	d = B
	goto a
c:
	Fn2144(m, b)
	a = m.M
	d = l
	goto a
n:
	if j != 0 {
		goto o
	}
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		d = p
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G == 0 {
		l = p
		goto c
	}
	d = p
	goto a
p:
	o = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		d = o
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		l = o
		goto c
	}
	d = o
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		b = 0
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		b = 0
		goto b
	}
	Fn2144(m, f)
	a = m.M
	b = 0
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if j != 1 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if C != l1 {
		s = C
		h = b
		goto h
	}
	goto p
l:
	B = -1
	goto m
o:
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	if uint32(H) <= uint32(e) {
		goto e
	}
	if uint32(e) < uint32(H+-16384) {
		goto e
	}
	I = 16964621
	aa = m.G0
	c = aa - 112
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if uint32(c) < uint32(ab) {
		goto q
	}
	k = g + 44
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if ac != 0 {
		K = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	ae = base.I32_div_s(ad-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = Fn4108(m, g, af, 16857192, c+16)
	a = m.M
	J = -1
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + J
	K = J
r:
	m.G0 = c + 112
	if K == 0 {
		goto e
	}
	q = -1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		d = q
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O == 0 {
		l = q
		goto c
	}
	d = q
	goto a
e:
	if 1 <= j {
		goto s
	}
	i = 0
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		d = i
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		d = i
		goto a
	}
	l = i
	goto c
q:
	ai = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	aj = base.I32_div_s(ai-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	L = c + 32
	ak = Fn12657(m, L, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = b + 16
	P = j
t:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = Fn591(m, al, l1)
	a = m.M
	if Q != 0 {
		i = Q
		goto f
	}
	R = P + -1
	if R != 0 {
		r = r + 4
		P = R
		goto t
	}
	i = 0
	goto f
}
func Fn778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, c, p, q, Q, R, r, S, T, s, U, t, V, W, X int32
	var Y, Z, aa, f, u, v, ab, i, w, ac, ad, ae, g, x, y, h int32
	var z, A, B, af, C, ag, b, D, ah, E, ai, F, aj, G, ak, al int32
	var am, an, ao, j, ap, H, k, aq, I, ar, l, n, J, K, as, L int32
	var at, au, e, av, aw, o, N, O int32
	_, _, _, _ = aa, ad, ao, ar
	P = m.G0
	d = P - 64
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	m.G0 = d + 64
	return
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 1 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if R != 20154224 {
		goto d
	}
	r = 0
	S = Fn516(m, l1, d+20, r)
	a = m.M
	if S == r {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 4
	U = *(*int32)(unsafe.Add(a, uint32(T+s)))
	t = 12
	V = *(*int32)(unsafe.Add(a, uint32(U+t)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	X = *(*int32)(unsafe.Add(a, uint32(W+t)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = Fn4103(m, Z, 16856033, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == Y {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
d:
	C = 0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	D = -1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	ah = Fn516(m, c, b+52, C)
	a = m.M
	if ah != 0 {
		goto i
	}
	E = 0
	ai = Fn516(m, l1, b+8, E)
	a = m.M
	if ai == E {
		goto j
	}
i:
	F = 4
	aj = *(*int32)(unsafe.Add(a, uint32(c+F)))
	G = 12
	ak = *(*int32)(unsafe.Add(a, uint32(aj+G)))
	al = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	am = *(*int32)(unsafe.Add(a, uint32(al+G)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn4103(m, an, 16856033, b)
	a = m.M
	e = C
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == -1 {
		goto k
	}
	Fn515(m, b+52)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw == -1 {
		goto l
	}
	Fn515(m, b+8)
	a = m.M
l:
	m.G0 = b + 96
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i <= w^2147483647 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = Fn1132(m, ac)
	a = m.M
c:
	Fn515(m, d+20)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryCopy(m, g+i+16, af, B)
o:
	Fn515(m, d+20)
	a = m.M
	goto a
m:
	ae = Fn779(m, l0, w+i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if -1 < ae {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ap != 20154224 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H <= 1073741823 {
		goto p
	}
	e = l1
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aq != 20154224 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I <= 1073741823 {
		goto q
	}
	e = c
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
	e = l1
	goto b
f:
	if j <= k^2147483647 {
		goto r
	}
	ar = Fn4137(m)
	a = m.M
	e = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	e = c
	goto b
r:
	l = 0
	n = Fn740(m, l, k+j)
	a = m.M
	if n == l {
		e = l
		goto b
	}
	J = n + 16
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryCopy(m, J, as, K)
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, J+at, au, L)
t:
	e = n
	goto b
}
func Fn968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.M
	var h, f, q, i, g, r, o, s, t, p, u, v, w, x, a, d float64
	var b, c, y, z, A, B, C, D, E, F, j, k, l, n, G float64
	var H int32
	h = *(*float64)(unsafe.Add(e, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(e, uint32(l2)))
	q = base.F64_mul(h, f)
	i = *(*float64)(unsafe.Add(e, uint32(l1)))
	g = *(*float64)(unsafe.Add(e, uint32(l2)+8))
	r = base.F64_mul(i, g)
	o = base.F64_add(q, r)
	*(*float64)(unsafe.Add(e, uint32(l0)+8)) = o
	s = base.F64_mul(i, f)
	t = base.F64_mul(h, g)
	p = base.F64_sub(s, t)
	*(*float64)(unsafe.Add(e, uint32(l0))) = p
	if base.F64_eq(p, p) != 0 {
		goto a
	}
	if base.F64_eq(o, o) != 0 {
		goto a
	}
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		u = float64(1)
		goto d
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		H = 1
		a = h
		d = f
		b = i
		c = g
		goto e
	}
	u = float64(0)
d:
	if base.F64_ne(g, g) != 0 {
		goto f
	}
	v = g
g:
	if base.F64_ne(f, f) != 0 {
		goto h
	}
	w = f
i:
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	x = float64(0)
k:
	H = 0
	a = base.F64_copysign(x, h)
	d = w
	b = base.F64_copysign(u, i)
	c = v
e:
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		y = float64(1)
		goto l
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto m
	}
	y = float64(0)
l:
	if base.F64_ne(a, a) != 0 {
		goto n
	}
	z = a
o:
	if base.F64_ne(b, b) != 0 {
		goto p
	}
	A = b
q:
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	B = float64(0)
s:
	j = z
	k = base.F64_copysign(y, d)
	l = A
	n = base.F64_copysign(B, c)
c:
	G = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(e, uint32(l0)+8)) = base.F64_mul(base.F64_add(base.F64_mul(l, n), base.F64_mul(k, j)), G)
	*(*float64)(unsafe.Add(e, uint32(l0))) = base.F64_mul(base.F64_sub(base.F64_mul(l, k), base.F64_mul(j, n)), G)
a:
	return
f:
	v = base.F64_copysign(float64(0), g)
	goto g
h:
	w = base.F64_copysign(float64(0), f)
	goto i
j:
	x = float64(1)
	goto k
m:
	if H == 0 {
		j = a
		k = d
		l = b
		n = c
		goto c
	}
	if base.F64_eq(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_eq(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a
	}
b:
	if base.F64_ne(c, c) != 0 {
		goto t
	}
	C = c
u:
	if base.F64_ne(d, d) != 0 {
		goto v
	}
	D = d
w:
	if base.F64_ne(a, a) != 0 {
		goto x
	}
	E = a
y:
	if base.F64_ne(b, b) != 0 {
		goto z
	}
	F = b
A:
	j = E
	k = D
	l = F
	n = C
	goto c
n:
	z = base.F64_copysign(float64(0), a)
	goto o
p:
	A = base.F64_copysign(float64(0), b)
	goto q
r:
	B = float64(1)
	goto s
t:
	C = base.F64_copysign(float64(0), c)
	goto u
v:
	D = base.F64_copysign(float64(0), d)
	goto w
x:
	E = base.F64_copysign(float64(0), a)
	goto y
z:
	F = base.F64_copysign(float64(0), b)
	goto A
}
func Fn1012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, F, b, i, G, H, j, I, J, t, K, L, N, g, u, h int32
	var e, k, O, P, Q, R, S, T, U, V, W, l, v, n, X, o int32
	var Y, Z, w, aa, x, ab, ac, ad, ae, p, y, af, ag, z, q, A int32
	var ah, c, B, r, C, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, f, D, E, d int32
	_, _, _ = N, ae, ar
	s = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s < i {
		goto f
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == G {
		t = s
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+84)))
	t = J << 3 >> 31 & j
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	N = Fn4103(m, H, 16791774, b)
	a = m.M
	d = 0
a:
	m.G0 = b + 48
	return d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	u = 4
	h = *(*int32)(unsafe.Add(a, uint32(g+u)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = -1
	O = *(*int32)(unsafe.Add(a, uint32(e+u)))
	P = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if k < P {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if -1 < R {
		goto b
	}
	S = Fn2627(m, h, e)
	a = m.M
	v = S
h:
	if v != 0 {
		goto i
	}
	n = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == n {
		w = n
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	w = Z << 3 >> 31 & o
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa+x)))
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	ae = Fn4103(m, X, 17045930, b+16)
	a = m.M
	d = n
	goto a
i:
	p = 1
	if l1 == 0 {
		goto k
	}
	y = 4
	af = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&y != 0 {
		goto l
	}
k:
	Fn4147(m, 16960884, 557)
	a = m.M
	c = 0
m:
	if c != 0 {
		goto n
	}
	d = 0
	goto a
b:
	T = Fn590(m, h, 16809518)
	a = m.M
	if T == 0 {
		l = k
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if U == 20227892 {
		goto o
	}
	V = Fn590(m, e, 16888066)
	a = m.M
	if V == 0 {
		l = k
		goto c
	}
o:
	W = Fn591(m, h, e)
	a = m.M
	l = W
c:
	v = l
	goto h
n:
	B = 20
	r = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	C = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r+B))))
	if ai&1 == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ak = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, c, aj, l2)
	a = m.M
	f = ak
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = f
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = f
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = f
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i < z {
		goto q
	}
	q = z
r:
	if p < q {
		goto s
	}
	A = p
t:
	ah = Fn2575(m, l1+20, A-p)
	a = m.M
	c = ah
	goto m
q:
	q = i
	goto r
s:
	A = q
	goto t
p:
	if l2 == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&32 == 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if an == 0 {
		goto e
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = Fn4103(m, aq, 16806965, b+32)
	a = m.M
	f = ap
	goto d
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	at = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, c, as)
	a = m.M
	f = at
	goto d
}
func Fn1259(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, e, s, t, h, i, j, b, k, u, v, f, w, x, l int32
	var n, y, o, g, z, A, p, q, B, C, D, E, c int32
	_, _, _ = x, A, E
	r = m.G0
	d = r - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20180164 {
		goto e
	}
	if e != 20179604 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s&-2+25))))
	if t&1 == 0 {
		goto b
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	c = l0
a:
	m.G0 = d + 48
	return c
b:
	i = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto c
	}
	b = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	c = 0
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = Fn4103(m, D, 16949143, d)
	a = m.M
	c = C
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k == 20180164 {
		goto g
	}
	if k != 20179604 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+36)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u&-2+25))))
	if v&1 == 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	f = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn4103(m, w, 16920166, d+16)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = f
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(y+112)))
	if base.B2i32(o != 0)&base.B2i32(o != 50) != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = Fn4103(m, z, 16974263, d+32)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		c = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
}
func Fn1322(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, c, A, ac, B, k, u, ad, C, D, n, E, F, o, G, H int32
	var I, ae, p, af, ag, ah, J, q, ai, f, aj, i, K, ak, al, L int32
	var v, am, l, j, an, d, r, ao, w, N, ap, aq, ar, O, P, x int32
	var Q, as, at, g, b, y, R, S, au, av, aw, s, ax, ay, az, t int32
	var T, U, aA, aB, V, z, W, aC, h, X, Y, aD, Z, aE, aa, aF int32
	var aG, e int32
	_, _, _, _, _, _ = ap, aq, as, at, aB, aG
	ab = m.G0
	c = ab - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if ac&1 == 0 {
		goto h
	}
	if A != 20150792 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	k = Fn3052(m, 16860708)
	a = m.M
	if k != 0 {
		goto j
	}
	I = -1
k:
	if I != 0 {
		e = -1
		goto a
	}
i:
	ae = m.G0
	p = ae - 16
	m.G0 = p
	af = Fn1653(m, l0, p+12)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == 0 {
		J = af
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ah, 16791302)
	a = m.M
	J = -1
l:
	m.G0 = p + 16
	h = J
c:
	X = -1
	if h != X {
		goto m
	}
	Y = 0
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if Z == Y {
		aa = Y
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aE
n:
	if aa != 0 {
		e = X
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = Fn4103(m, aF, 17030324, c+16)
	a = m.M
	e = -1
a:
	m.G0 = c + 32
	return e
h:
	q = -1
	ai = Fn2158(m, l0, 20289856, c+28)
	a = m.M
	if ai < 0 {
		e = q
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f == 0 {
		goto p
	}
	aj = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K+85))))
	if ak&8 == aj {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(K+28)))
	L = *(*int32)(unsafe.Add(a, uint32(f+al)))
	if L != 0 {
		goto r
	}
q:
	v = 0
	am = Fn850(m, i, f, v, v, v)
	a = m.M
	b = am
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	if b == 0 {
		e = q
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if av&1 == 0 {
		goto t
	}
	aw = m.G0
	s = aw - 16
	m.G0 = s
	ax = Fn1653(m, b, s+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ay == 0 {
		t = ax
		goto u
	}
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, az, 16791302)
	a = m.M
	t = -1
u:
	m.G0 = s + 16
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		h = t
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		h = t
		goto c
	}
	Fn2144(m, b)
	a = m.M
	h = t
	goto c
j:
	u = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	if B != 0 {
		goto v
	}
	C = ad
w:
	D = 0
	n = Fn3416(m, k, C, 1, D, D)
	a = m.M
	if n != 0 {
		goto x
	}
	o = -1
d:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	I = o
	goto k
x:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		o = u
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		o = u
		goto d
	}
	Fn2144(m, n)
	a = m.M
	o = u
	goto d
v:
	C = B
	goto w
p:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aC, 17016295)
	a = m.M
	e = q
	goto a
r:
	l = 0
	j = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l, l, l)
	a = m.M
	an = m.G0
	d = an - 64
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if j != 0 {
		goto y
	}
	if r == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ao != 0 {
		g = 0
		goto b
	}
z:
	w = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	ap = Fn4108(m, i, N, 16878702, d+16)
	a = m.M
	g = w
b:
	m.G0 = d + 64
	b = g
	goto s
y:
	if r == 0 {
		g = j
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ar == 0 {
		g = j
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	x = 0
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f
	as = Fn4133(m, i, Q, 16797469, d+48)
	a = m.M
	g = x
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	aq = Fn4108(m, i, N, 16878656, d)
	a = m.M
	g = w
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	at = Fn4133(m, i, Q, 16797426, d+32)
	a = m.M
	g = x
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = Fn4103(m, aA, 16973031, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		e = q
		goto a
	}
	z = -1
	W = V + z
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		e = z
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = z
	goto a
m:
	if h <= -1 {
		goto o
	}
	e = h
	goto a
}
func Fn1341(m *base.Module, l0 int32) float64 {
	a := m.M
	var ao, d, ap, aq, ar, i, F, G, o, H, p, q, I, J, K, r int32
	var L, as, N, s, t, O, u, P, at, e, au, k, av, aw, ax, Q int32
	var ay, az, R, S, aA, aB, aC, c, v, T, w, x, U, V, W, y int32
	var X, aD, Y, z, A, aE, aF, Z, aa, ab, ac, aG, B, j, C, aH int32
	var ad, ae, l, af, ag, h, ah, ai, n, aj, ak, al, am int32
	var aI, aJ, aK, f, g, D, E, b float64
	var an int64
	_, _ = aC, aF
	ao = m.G0
	d = ao - 48
	m.G0 = d
	if l0 != 0 {
		goto m
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	i = Fn3052(m, 16885718)
	a = m.M
	if i == ap {
		goto c
	}
	Fn4107(m, ar, aq, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	b = float64(-1)
a:
	m.G0 = d + 48
	return b
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 20182860 {
		goto n
	}
	H = 20182860
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto o
	}
	q = o
p:
	if q != H {
		goto q
	}
	t = 1
i:
	if t == 0 {
		goto r
	}
n:
	aI = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = aI
	goto a
r:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if u == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+72)))
	if P != 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(u+132)))
	if at == 0 {
		goto j
	}
	e = Fn507(m, l0)
	a = m.M
	if e != 0 {
		goto t
	}
	b = float64(-1)
	goto a
d:
	t = s
	goto i
o:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if K < 1 {
		s = J
		goto d
	}
	r = p + 16
	L = K
u:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if as == H {
		goto v
	}
	N = L + -1
	if N == 0 {
		s = J
		goto d
	}
	r = r + 4
	L = N
	goto u
w:
	s = 0
	goto d
q:
	I = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if I != 0 {
		q = I
		goto p
	}
	goto w
v:
	t = 1
	goto i
s:
	g = float64(-1)
	c = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c == 0 {
		b = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if v == 20182860 {
		goto k
	}
	T = 20182860
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto x
	}
	x = v
y:
	if x != T {
		goto z
	}
	A = 1
l:
	if A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = Fn4103(m, aE, 16973653, d+16)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		b = g
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa == 0 {
		E = g
		goto e
	}
	b = g
	goto a
j:
	aA = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn4103(m, aB, 16848022, d)
	a = m.M
	b = float64(-1)
	goto a
t:
	au = m.G0
	k = au - 16
	m.G0 = k
	if e != 0 {
		goto B
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	f = float64(-1)
b:
	m.G0 = k + 16
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		b = f
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		b = f
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = f
	goto a
B:
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&1 == 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ax, 16951298)
		a = m.M
		f = float64(-1)
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(Q)) {
		ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
		f = base.F64_convert_i32_s(ay * (1 - Q&3))
		goto b
	}
	aJ = Fn1695(m, e, k+8)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if !(an < 1025) {
		az = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, az, 16802109)
		a = m.M
		f = float64(-1)
		goto b
	}
	aK = Fn12583(m, aJ, base.I32_wrap_i64(an))
	a = m.M
	f = aK
	goto b
e:
	Fn2144(m, c)
	a = m.M
	b = E
	goto a
k:
	D = *(*float64)(unsafe.Add(a, uint32(c+8)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		b = D
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		b = D
		goto a
	}
	E = D
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = d + 32
	aG = m.G0
	B = aG - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ac
	j = Fn3064(m, 17010658, ac)
	a = m.M
	if j != 0 {
		goto C
	}
	n = -1
f:
	m.G0 = B + 16
	if n == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		b = g
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		E = g
		goto e
	}
	b = g
	goto a
g:
	A = z
	goto l
x:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if W < 1 {
		z = V
		goto g
	}
	y = w + 16
	X = W
D:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD == T {
		goto E
	}
	Y = X + -1
	if Y == 0 {
		z = V
		goto g
	}
	y = y + 4
	X = Y
	goto D
F:
	z = 0
	goto g
z:
	U = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if U != 0 {
		x = U
		goto y
	}
	goto F
E:
	A = 1
	goto l
C:
	C = 0
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	if ab != 0 {
		goto G
	}
	ad = aH
H:
	ae = 0
	l = Fn3416(m, j, ad, 1, ae, ae)
	a = m.M
	if l != 0 {
		goto I
	}
	h = -1
h:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		n = h
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		n = h
		goto f
	}
	Fn2144(m, j)
	a = m.M
	n = h
	goto f
I:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		h = C
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		h = C
		goto h
	}
	Fn2144(m, l)
	a = m.M
	h = C
	goto h
G:
	ad = ab
	goto H
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bI, H, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aN int32
	var n, bW, I, J, bX, bY, o, bZ, aO, K, aP, f, b0, aQ, ao, ap int32
	var aR, p, b1, L, N, b2, b3, q, b4, aS, O, aq, aT, aU, ar, P int32
	var as, r, b5, Q, R, b6, b7, s, b8, aV, S, aW, aX, at, au, t int32
	var c, b9, T, U, ca, cb, u, cc, aY, V, aZ, a0, g, cd, a1, a2 int32
	var av, aw, a3, v, w, ce, W, X, cf, cg, x, ch, a4, Y, a5, h int32
	var ci, a6, ax, ay, a7, y, cj, Z, az, ck, cl, aa, cm, a8, z, a9 int32
	var aA, cn, aB, aC, ba, ab, bb, co, ac, aD, cp, cq, ad, cr, bc, A int32
	var bd, cs, ct, ae, aE, cu, cv, af, cw, be, i, bf, cx, cy, cz, cA int32
	var B, cB, ag, ah, cC, cD, C, cE, bg, ai, bh, j, cF, bi, aF, aG int32
	var bj, D, cG, aj, aH, cH, cI, ak, cJ, bk, E, bl, cK, al, aI, cL int32
	var cM, am, cN, bm, k, bn, bo, cO, d, bp, cP, bq, an, br, aJ, cQ int32
	var cR, cS, b int32
	var e, bs, bt, aK, bu, l, aL, bv, bw int64
	var cT, bx, by, bz, bA, bB, aM, cU, cV, bC, bD, bE, bF, bG, bH float64
	var cW, F, G float32
	_, _, _, _, _, _, _, _, _, _, _ = bZ, b0, b4, b8, cc, cd, ch, ci, cE, cF, cS
	bI = m.G0
	H = bI - 16
	m.G0 = H
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if bJ&1 != 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+8))))
	if bL&1 == 0 {
		goto q
	}
p:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bN, 16798968)
	a = m.M
	b = bM
a:
	m.G0 = H + 16
	return b
q:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch bO + -63 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	case 9:
		goto t
	case 10, 13:
		goto u
	case 15:
		goto v
	case 17:
		goto w
	case 18:
		goto x
	case 27:
		goto y
	case 35:
		goto z
	case 36:
		goto A
	case 37:
		goto B
	case 38:
		goto C
	case 39:
		goto D
	case 41:
		goto E
	case 42, 45:
		goto F
	case 47:
		goto G
	case 50:
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(H))) = l2
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[13]))
	cS = Fn4103(m, cR, 16948304, H)
	a = m.M
	b = cQ
	goto a
A:
	bo = 1
	if l1 == 0 {
		goto J
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aJ = cO*24 + 20268852
h:
	b = aJ
	goto a
K:
	F = *(*float32)(unsafe.Add(a, uint32(l1)))
	if base.F32_ne(F, F) != 0 {
		goto L
	}
	bE = base.F64_promote_f32(F)
M:
	G = *(*float32)(unsafe.Add(a, uint32(l1+4)))
	if base.F32_ne(G, G) != 0 {
		goto N
	}
	bH = base.F64_promote_f32(G)
O:
	cK = 0
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[17])))
	if aI == cK {
		goto P
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[17]))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[18]))) = cM + -1
	k = aI
i:
	Fn2197(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+16))) = bH
	*(*float64)(unsafe.Add(a, uint32(k+8))) = bE
	bn = k
Q:
	b = bn
	goto a
D:
	cW = *(*float32)(unsafe.Add(a, uint32(l1)))
	cG = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[19])))
	if aH == cG {
		goto R
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[19]))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20]))) = cI + -1
	E = aH
j:
	Fn2197(m, E)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(E+8))) = base.F64_promote_f32(cW)
	bl = E
S:
	b = bl
	goto a
t:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 1024 < uint32(B) {
		goto T
	}
	D = B<<4 + 20252432
b:
	b = D
	goto a
z:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	cA = Fn1648(m, cz)
	a = m.M
	b = cA
	goto a
w:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = Fn1649(m, cx)
	a = m.M
	b = cy
	goto a
y:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	switch cs + -100 {
	case 0:
		goto U
	default:
		goto I
	case 2:
		goto K
	}
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+0))))
	aB = aA<<8&768 | cn
	aC = base.I32_extend8_s(aA)
	ba = 31
	ab = int32(uint32(aA)>>2) & ba
	if ab != ba {
		goto V
	}
	if aB != 0 {
		goto W
	}
	if -1 < aC {
		goto X
	}
	bx = math.Float64frombits(uint64(0xfff0000000000000))
Y:
	aM = bx
k:
	co = 0
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	if aD == co {
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19]))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20]))) = cq + -1
	A = aD
l:
	Fn2197(m, A)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A+8))) = aM
	bd = A
aa:
	b = bd
	goto a
B:
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	cj = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	az = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[19])))
	if az == cj {
		goto ab
	}
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[19]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20]))) = cl + -1
	z = az
m:
	Fn2197(m, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z+8))) = cT
	a9 = z
ac:
	b = a9
	goto a
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1024 < uint32(w) {
		goto ad
	}
	y = w<<4 + 20252432
c:
	b = y
	goto a
G:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1029 < uint32(c+5) {
		goto ae
	}
	v = c<<4 + 20252432
d:
	b = v
	goto a
x:
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 1024 < uint64(l) {
		goto af
	}
	t = base.I32_wrap_i64(l)<<4 + 20252432
e:
	b = t
	goto a
H:
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 1029 < uint64(e+5) {
		goto ag
	}
	r = base.I32_wrap_i64(e)<<4 + 20252432
f:
	b = r
	goto a
u:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1024 < uint32(n) {
		goto ah
	}
	p = n<<4 + 20252432
g:
	b = p
	goto a
r:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bV != 0 {
		goto ai
	}
	aN = 20150632
aj:
	b = aN
	goto a
F:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = Fn1648(m, bT)
	a = m.M
	b = bU
	goto a
E:
	bR = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	bS = Fn1648(m, bR)
	a = m.M
	b = bS
	goto a
s:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bQ = Fn1648(m, bP)
	a = m.M
	b = bQ
	goto a
ai:
	aN = 20150616
	goto aj
ah:
	if 1073741823 < uint32(n) {
		goto ak
	}
	bW = 0
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	if J == bW {
		goto al
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16]))) = bY + -1
	Fn2197(m, J)
	a = m.M
	K = J
am:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = n
	aP = 8
	*(*int32)(unsafe.Add(a, uint32(K+aP))) = aP
	p = K
	goto g
ak:
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto an
	}
	b0 = Fn4137(m)
	a = m.M
	p = 0
	goto g
al:
	o = Fn2372(m, 16)
	a = m.M
	if o == 0 {
		bZ = Fn4137(m)
		a = m.M
		p = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	aO = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aO + 1
ao:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	K = o
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aQ + 1
ap:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	ao = n
	ap = f + 12
aq:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao & 1073741823
	aR = int32(uint32(ao) >> 30)
	if aR != 0 {
		ao = aR
		ap = ap + 4
		goto aq
	}
	p = f
	goto g
ag:
	if 2147483646 < uint64(e+1073741823) {
		goto ar
	}
	b1 = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	if N == b1 {
		goto as
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16]))) = b3 + -1
	Fn2197(m, N)
	a = m.M
	O = N
at:
	aq = base.I32_wrap_i64(e)
	aT = aq >> 31
	*(*int32)(unsafe.Add(a, uint32(O+12))) = aq ^ aT - aT
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(O+aU))) = int32(uint32(aq)>>30)&2 | aU
	r = O
	goto f
ar:
	bs = e >> 63
	bt = e ^ bs - bs
	if uint64(bt) < 1152921504606846976 {
		goto au
	}
	ar = 3
av:
	P = Fn1646(m, ar)
	a = m.M
	if P != 0 {
		goto aw
	}
	r = 0
	goto f
as:
	q = Fn2372(m, 16)
	a = m.M
	if q == 0 {
		b4 = Fn4137(m)
		a = m.M
		r = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	aS = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aS + 1
ax:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 1
	O = q
	goto at
aw:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = ar<<3 | base.I32_wrap_i64(int64(uint64(e)>>62))&2
	as = P + 12
	aK = bt
ay:
	*(*int32)(unsafe.Add(a, uint32(as))) = base.I32_wrap_i64(aK) & 1073741823
	bu = int64(uint64(aK) >> 30)
	if bu != 0 {
		as = as + 4
		aK = bu
		goto ay
	}
	r = P
	goto f
au:
	ar = 2
	goto av
af:
	if 1073741823 < uint64(l) {
		goto az
	}
	b5 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	if R == b5 {
		goto aA
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16]))) = b7 + -1
	Fn2197(m, R)
	a = m.M
	S = R
aB:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = base.I32_wrap_i64(l)
	aW = 8
	*(*int32)(unsafe.Add(a, uint32(S+aW))) = aW
	t = S
	goto e
az:
	if uint64(l) < 1152921504606846976 {
		goto aC
	}
	aX = 3
aD:
	at = Fn1646(m, aX)
	a = m.M
	if at != 0 {
		goto aE
	}
	t = 0
	goto e
aA:
	s = Fn2372(m, 16)
	a = m.M
	if s == 0 {
		b8 = Fn4137(m)
		a = m.M
		t = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20189268
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aV + 1
aF:
	Fn2197(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 1
	S = s
	goto aB
aE:
	aL = l
	au = at + 12
aG:
	*(*int32)(unsafe.Add(a, uint32(au))) = base.I32_wrap_i64(aL) & 1073741823
	bv = int64(uint64(aL) >> 30)
	if bv != 0 {
		aL = bv
		au = au + 4
		goto aG
	}
	t = at
	goto e
aC:
	aX = 2
	goto aD
ae:
	if 2147483646 < uint32(c+1073741823) {
		goto aH
	}
	b9 = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	if U == b9 {
		goto aI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15]))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16]))) = cb + -1
	Fn2197(m, U)
	a = m.M
	V = U
aJ:
	aZ = c >> 31
	*(*int32)(unsafe.Add(a, uint32(V+12))) = c ^ aZ - aZ
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(V+a0))) = int32(uint32(c)>>30)&2 | a0
	v = V
	goto d
aH:
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto aK
	}
	cd = Fn4137(m)
	a = m.M
	v = 0
	goto d
aI:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		cc = Fn4137(m)
		a = m.M
		v = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < aY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = aY + 1
aL:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	V = u
	goto aJ
aK:
	a1 = c >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = a2 + 1
aM:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(c)>>30)&2 | 16
	av = g + 12
	aw = c ^ a1 - a1
aN:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw & 1073741823
	a3 = int32(uint32(aw) >> 30)
	if a3 != 0 {
		av = av + 4
		aw = a3
		goto aN
	}
	v = g
	goto d
ad:
	if 1073741823 < uint32(w) {
		goto aO
	}
	ce = 0
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	if X == ce {
		goto aP
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15]))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16]))) = cg + -1
	Fn2197(m, X)
	a = m.M
	Y = X
aQ:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = w
	a5 = 8
	*(*int32)(unsafe.Add(a, uint32(Y+a5))) = a5
	y = Y
	goto c
aO:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto aR
	}
	ci = Fn4137(m)
	a = m.M
	y = 0
	goto c
aP:
	x = Fn2372(m, 16)
	a = m.M
	if x == 0 {
		ch = Fn4137(m)
		a = m.M
		y = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20189268
	a4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = a4 + 1
aS:
	Fn2197(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	Y = x
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	a6 = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < a6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = a6 + 1
aT:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	ax = w
	ay = h + 12
aU:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax & 1073741823
	a7 = int32(uint32(ax) >> 30)
	if a7 != 0 {
		ax = a7
		ay = ay + 4
		goto aU
	}
	y = h
	goto c
ab:
	aa = Fn2372(m, 16)
	a = m.M
	if aa == 0 {
		cm = Fn4137(m)
		a = m.M
		a9 = cm
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 20182860
	a8 = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < a8 {
		z = aa
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = a8 + 1
	z = aa
	goto m
V:
	by = base.F64_mul(base.F64_convert_i32_u(aB), float64(0.0009765625))
	if ab != 0 {
		goto aV
	}
	bz = by
aW:
	if ab != 0 {
		goto aX
	}
	bb = -14
aY:
	bA = Fn12583(m, bz, bb)
	a = m.M
	if aC < 0 {
		goto aZ
	}
	bB = bA
a0:
	aM = bB
	goto k
W:
	if -1 < aC {
		goto a1
	}
	bw = -4503599627370496
a2:
	aM = base.F64_reinterpret_i64(base.I64_extend_i32_u(aB)<<42 | bw)
	goto k
X:
	bx = math.Float64frombits(uint64(0x7ff0000000000000))
	goto Y
a1:
	bw = 9218868437227405312
	goto a2
aV:
	bz = base.F64_add(by, float64(1))
	goto aW
aX:
	bb = ab + -15
	goto aY
aZ:
	bB = base.F64_neg(bA)
	goto a0
Z:
	ad = Fn2372(m, 16)
	a = m.M
	if ad == 0 {
		cr = Fn4137(m)
		a = m.M
		bd = cr
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = 20182860
	bc = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < bc {
		A = ad
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = bc + 1
	A = ad
	goto l
U:
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	cV = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	ct = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[17])))
	if aE == ct {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[17]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[18]))) = cv + -1
	i = aE
n:
	Fn2197(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i+16))) = cV
	*(*float64)(unsafe.Add(a, uint32(i+8))) = cU
	bf = i
a4:
	b = bf
	goto a
a3:
	af = Fn2372(m, 24)
	a = m.M
	if af == 0 {
		cw = Fn4137(m)
		a = m.M
		bf = cw
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 20158236
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < be {
		i = af
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = be + 1
	i = af
	goto n
T:
	if 1073741823 < uint32(B) {
		goto a5
	}
	cB = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	if ah == cB {
		goto a6
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15]))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16]))) = cD + -1
	Fn2197(m, ah)
	a = m.M
	ai = ah
a7:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = B
	bh = 8
	*(*int32)(unsafe.Add(a, uint32(ai+bh))) = bh
	D = ai
	goto b
a5:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto a8
	}
	cF = Fn4137(m)
	a = m.M
	D = 0
	goto b
a6:
	C = Fn2372(m, 16)
	a = m.M
	if C == 0 {
		cE = Fn4137(m)
		a = m.M
		D = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 20189268
	bg = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bg + 1
a9:
	Fn2197(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = 1
	ai = C
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	bi = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bi {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bi + 1
ba:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 16
	aF = B
	aG = j + 12
bb:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF & 1073741823
	bj = int32(uint32(aF) >> 30)
	if bj != 0 {
		aF = bj
		aG = aG + 4
		goto bb
	}
	D = j
	goto b
R:
	ak = Fn2372(m, 16)
	a = m.M
	if ak == 0 {
		cJ = Fn4137(m)
		a = m.M
		bl = cJ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = 20182860
	bk = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < bk {
		E = ak
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = bk + 1
	E = ak
	goto j
L:
	bC = base.F64_promote_f32(F)
	if base.I32_reinterpret_f32(F)&4194304 != 0 {
		goto bc
	}
	bD = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bC) & -2251799813685249)
bd:
	bE = bD
	goto M
bc:
	bD = bC
	goto bd
N:
	bF = base.F64_promote_f32(G)
	if base.I32_reinterpret_f32(G)&4194304 != 0 {
		goto be
	}
	bG = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bF) & -2251799813685249)
bf:
	bH = bG
	goto O
be:
	bG = bF
	goto bf
P:
	am = Fn2372(m, 24)
	a = m.M
	if am == 0 {
		cN = Fn4137(m)
		a = m.M
		bn = cN
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(am+4))) = 20158236
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < bm {
		k = am
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = bm + 1
	k = am
	goto i
J:
	d = Fn2372(m, 18)
	a = m.M
	if d == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	bp = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < bp {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = bp + 1
bh:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bo
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(d+17))) = uint8(cP)
	an = d
bi:
	if l1 == 0 {
		br = an
		goto o
	}
	base.MemoryCopy(m, an+16, l1, bo)
	aJ = an
	goto h
o:
	aJ = br
	goto h
bg:
	bq = Fn4137(m)
	a = m.M
	if bq != 0 {
		an = bq
		goto bi
	}
	br = 0
	goto o
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var D, aC, r, s, d, t, e, f, g, h, u, v, i, E, F, aD int32
	var G, H, aE, aF, I, J, aG, w, x, K, L, aH, aI, N, O, aJ int32
	var j, k, P, Q, aK, R, S, aL, T, U, aM, aN, V, W, aO, l int32
	var y, X, Y, aP, Z, aa, aQ, aR, ab, ac, aS, ad, aT, z, n, ae int32
	var af, aU, ag, ah, aV, aW, ai, aj, aX, A, B, ak, al, aY, aZ, am int32
	var an, a0, o, p, ao, ap, a1, aq, ar, a2, as, at, a3, a4, au, av int32
	var a5, q, C, aw, ax, a6, ay, az, a7, a8, aA, aB, a9, c, b int32
	D = 1
	if l2 == D {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aC < 1 {
		b = D
		goto a
	}
	r = l7 + 4
	if l7 != 0 {
		goto d
	}
	s = 0
e:
	d = 4
	t = l5 + d
	e = l6 + d
	f = l4 + d
	g = l3 + d
	h = l2 + -1
	if l5 != 0 {
		goto f
	}
	if l5 != 0 {
		goto g
	}
	u = 0
h:
	if l7 == 0 {
		goto i
	}
	v = l0
	i = l1
	E = 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l7)))
	if F < 0 {
		G = i
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	G = aD + F
k:
	H = Fn2021(m, v, G, h, g, f, u, e, r, l8, l9, l10)
	a = m.M
	if H < 1 {
		b = H
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l6)))
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = 1
	J = E + I
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J < aG {
		v = v + aF
		i = i + aE
		E = J
		goto j
	}
	b = I
a:
	return b
c:
	ad = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aT < ad {
		c = ad
		goto b
	}
	if l5 != 0 {
		goto l
	}
	if l7 == 0 {
		goto m
	}
	z = l0
	n = l1
	ae = 0
n:
	af = *(*int32)(unsafe.Add(a, uint32(l7)))
	if af < 0 {
		ag = n
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = aU + af
o:
	ah = Fn2019(m, z, ag, l8, l9, l10)
	a = m.M
	if ah < 1 {
		c = ah
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l6)))
	aW = *(*int32)(unsafe.Add(a, uint32(l4)))
	ai = 1
	aj = ae + ai
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aj < aX {
		z = z + aW
		n = n + aV
		ae = aj
		goto n
	}
	c = ai
b:
	b = c
	goto a
d:
	s = r
	goto e
f:
	if l7 == 0 {
		goto p
	}
	j = l0
	k = l1
	P = 0
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Q < 0 {
		R = j
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aK + Q
r:
	S = *(*int32)(unsafe.Add(a, uint32(l7)))
	if S < 0 {
		T = k
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aL + S
s:
	U = Fn2021(m, R, T, h, g, f, t, e, r, l8, l9, l10)
	a = m.M
	if U < 1 {
		b = U
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l6)))
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = 1
	W = P + V
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if W < aO {
		j = j + aN
		k = k + aM
		P = W
		goto q
	}
	b = V
	goto a
g:
	u = t
	goto h
i:
	w = l0
	x = l1
	K = 0
t:
	L = Fn2021(m, w, x, h, g, f, u, e, s, l8, l9, l10)
	a = m.M
	if L < 1 {
		b = L
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l6)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	N = 1
	O = K + N
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if O < aJ {
		w = w + aI
		x = x + aH
		K = O
		goto t
	}
	b = N
	goto a
p:
	l = l0
	y = l1
	X = 0
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Y < 0 {
		Z = l
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = aP + Y
v:
	aa = Fn2021(m, Z, y, h, g, f, t, e, s, l8, l9, l10)
	a = m.M
	if aa < 1 {
		b = aa
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	aR = *(*int32)(unsafe.Add(a, uint32(l4)))
	ab = 1
	ac = X + ab
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac < aS {
		l = l + aR
		y = y + aQ
		X = ac
		goto u
	}
	b = ab
	goto a
l:
	if l7 == 0 {
		goto w
	}
	o = l0
	p = l1
	ao = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ap < 0 {
		aq = o
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = a1 + ap
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ar < 0 {
		as = p
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	as = a2 + ar
z:
	at = Fn2019(m, aq, as, l8, l9, l10)
	a = m.M
	if at < 1 {
		c = at
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	au = 1
	av = ao + au
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if av < a5 {
		o = o + a4
		p = p + a3
		ao = av
		goto x
	}
	c = au
	goto b
m:
	A = l0
	B = l1
	ak = 0
A:
	al = Fn2019(m, A, B, l8, l9, l10)
	a = m.M
	if al < 1 {
		c = al
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l6)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	am = 1
	an = ak + am
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if an < a0 {
		A = A + aZ
		B = B + aY
		ak = an
		goto A
	}
	c = am
	goto b
w:
	q = l0
	C = l1
	aw = 0
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ax < 0 {
		ay = q
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = a6 + ax
C:
	az = Fn2019(m, ay, C, l8, l9, l10)
	a = m.M
	if az < 1 {
		c = az
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aA = 1
	aB = aw + aA
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aB < a9 {
		q = q + a8
		C = C + a7
		aw = aB
		goto B
	}
	c = aA
	goto b
}
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, r, s, t, af, u, h, v, w, x, y, c, ag, ah, z, n int32
	var A, B, ai, C, aj, D, E, F, ak, al, G, H, am, I, an, J int32
	var i, K, L, N, b, O, e, P, Q, o, j, ao, ap, aq, R, p int32
	var S, T, ar, U, V, as, at, k, au, f, W, q, X, av, Y, l int32
	var Z, aa, ab, aw, ac, d, ax, ad, g int32
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 20225472 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if r != -1 {
		x = r
		goto g
	}
j:
	s = Fn2165(m, l1)
	a = m.M
	if s != -1 {
		x = s
		goto g
	}
	t = 0
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	u = af + 88
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if h == t {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	return -1
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if y != 0 {
		b = y
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if c&2 == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	z = ah + -1
	n = ag + z*28
	A = n + 91548
	if 10 < uint32(z) {
		goto l
	}
	B = n + 97240
m:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	if ai == l0 {
		goto n
	}
	C = B
o:
	aj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	D = aj
p:
	E = -1
	if D != 0 {
		g = E
		goto a
	}
	if c&4096 != 0 {
		goto c
	}
	if c&512 != 0 {
		G = c
		goto q
	}
	F = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(F))) = c | 256
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ak {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
r:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	G = al
q:
	if G&4096 != 0 {
		goto c
	}
	H = 1
	am = Fn2667(m, l0, H, H)
	a = m.M
	if -1 < am {
		goto c
	}
	I = 0
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	J = an + 88
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if i == I {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	return -1
a:
	return g
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O < 1073741824 {
		goto s
	}
	e = b | 1
t:
	P = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 1 <= P {
		goto u
	}
	d = 0
e:
	if e&1 != 0 {
		g = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		g = d
		goto a
	}
	Fn2144(m, e)
	a = m.M
	g = d
	goto a
k:
	D = int32(uint32(c)>>13) & 1
	goto p
l:
	B = A
	goto m
n:
	C = A
	goto o
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if N == 0 {
		g = E
		goto a
	}
	b = N
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
	e = b
	goto t
u:
	Q = P
	o = b + 16
v:
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if ao&2 == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = *(*int32)(unsafe.Add(a, uint32(j+180)))
	R = aq + -1
	p = ap + R*28
	S = p + 91548
	if 10 < uint32(R) {
		goto x
	}
	T = p + 97240
y:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	if ar == j {
		goto z
	}
	U = T
A:
	V = U + 16
B:
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	at = m.G0
	k = at - 16
	m.G0 = k
	au = Fn1781(m, as, l1, x, k+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto C
	}
	q = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	m.G0 = k + 16
	if au != -3 {
		goto D
	}
	X = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = av + 88
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if l == X {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	d = -1
	goto e
E:
	d = 0
	goto e
w:
	V = j + 132
	goto B
x:
	T = S
	goto y
z:
	U = S
	goto A
D:
	ab = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aw != ab {
		d = ab
		goto e
	}
	ac = Q + -1
	if ac != 0 {
		Q = ac
		o = o + 4
		goto v
	}
	goto E
C:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(W < 1073741824) {
		q = f | 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	q = f
	goto i
}
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, g, af, w, x, c, d, h, e, ag, ah, j, k, ai, aj, y int32
	var z, p, i, A, B, C, D, E, q, F, ak, G, al, b, H, I int32
	var J, l, n, K, r, L, s, N, O, t, P, Q, u, R, am, v int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, f int32
	o = 0
	g = Fn3052(m, 16903456)
	a = m.M
	if g != 0 {
		goto l
	}
	c = 0
m:
	if c == 0 {
		f = o
		goto a
	}
	d = Fn2166(m, c, l0)
	a = m.M
	if d == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	e = h + 1
	if e != 0 {
		goto n
	}
	b = 20309452
b:
	if b == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
o:
	I = b + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = l1
	if h < 1 {
		goto e
	}
	if h == 1 {
		P = 0
		goto p
	}
	J = 20
	l = b + J
	n = l2 + J
	K = 0
q:
	r = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = s
	O = 8
	t = K + 2
	if h&2147483646 != t {
		l = l + O
		n = n + O
		K = t
		goto q
	}
	if h&1 == 0 {
		goto e
	}
	P = t
p:
	Q = P << 2
	u = *(*int32)(unsafe.Add(a, uint32(l2+16+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
t:
	*(*int32)(unsafe.Add(a, uint32(I+Q+4))) = u
e:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	v = Fn860(m, am, d, b, l3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		f = v
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X == 0 {
		ad = v
		ae = b
		goto h
	}
	f = v
a:
	return f
l:
	af = Fn4396(m, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto i
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	c = af
	goto m
h:
	Fn2144(m, ae)
	a = m.M
	f = ad
	goto a
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if d == 0 {
		f = o
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		f = o
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = 0
	if ab != 0 {
		f = ac
		goto a
	}
	ad = ac
	ae = d
	goto h
n:
	if !(-1 < e) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(e) {
		goto u
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	j = ah + e<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if k == ag {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = aj + -1
	Fn2197(m, k)
	a = m.M
	p = k
v:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	i = p
w:
	A = e << 2
	if A == 0 {
		goto x
	}
	base.MemoryFill(m, i+16, int32(0), A)
x:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	q = i + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	F = i + -4
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ak&3
	G = B + 3824
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	b = i
	goto b
k:
	b = 0
	goto b
y:
	z = Fn4137(m)
	a = m.M
	if z != 0 {
		i = z
		goto w
	}
	goto k
c:
	y = Fn4222(m, 20216096, e)
	a = m.M
	if y != 0 {
		p = y
		goto v
	}
	goto k
u:
	if 536870907 < uint32(e) {
		goto y
	}
	goto c
	goto c
}
func Fn2921(m *base.Module, l0 int32) {
	a := m.M
	var k, l, i, J, n, o, p, q, r, K, L, s, N, O, j, b int32
	var t, u, c, v, w, d, x, y, e, z, A, f, B, C, g, D int32
	var E, h, F, G, P, Q, H, I int32
	k = 0
	l = -4
	i = l0 + l
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	n = J & l
	o = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	q = 4
	r = p + q
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K&3 | n
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	s = L + 3824
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + -1
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O & 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == k {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = u
			if u != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = y
			if y != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = A
			if A != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = C
			if C != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if g == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = E
			if E != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if h == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = G
			if G != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	Fn1907(m, l0)
	a = m.M
	Fn3367(m, l0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+160)))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
	} else {
		I = H + -1
		*(*int32)(unsafe.Add(a, uint32(j))) = I
		if I != 0 {
		} else {
			Fn2144(m, j)
			a = m.M
		}
	}
	return
}
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, t, C, b, i, f, D, E, u, j, k, F, G, v, l, n int32
	var H, I, w, d, J, K, L, o, x, y, c, g, N, O, z, p int32
	var q, P, Q, A, r, s, R, S, B, e int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h&32 == 0 {
		goto h
	}
	if h&64 != 0 {
		goto i
	}
	t = 28
j:
	b = l0 + t
k:
	i = int32(uint32(h)>>2) & 7
	if l2 <= l1 {
		y = l1
		goto e
	}
	switch i + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	l = b + l1<<2
	n = l1
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[25]))))
	if I&4 == 0 {
		d = n
		goto b
	}
	w = n + 1
	if l2 == w {
		goto c
	}
	l = l + 4
	n = w
	goto n
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = C
	goto k
i:
	t = 20
	goto j
f:
	if l2 <= c {
		e = c
		goto a
	}
	switch i + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	r = c
	s = b + c<<2
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[25]))))
	if S&4 == 0 {
		e = r
		goto a
	}
	B = r + 1
	if l2 != B {
		r = B
		s = s + 4
		goto q
	}
d:
	e = l2
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - c
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2 - e
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	c = y
	goto f
c:
	y = l2
	goto e
b:
	switch i + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+d<<2)))
	o = L
g:
	x = base.B2i32(o == 46)
	*(*int32)(unsafe.Add(a, uint32(l5))) = x
	c = d + x
	goto f
m:
	j = b + l1<<1
	k = l1
t:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[25]))))
	if G&4 == 0 {
		d = k
		goto b
	}
	v = k + 1
	if l2 != v {
		j = j + 2
		k = v
		goto t
	}
	goto c
l:
	f = l1
u:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[25]))))
	if E&4 == 0 {
		d = f
		goto b
	}
	u = f + 1
	if l2 != u {
		f = u
		goto u
	}
	goto c
s:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b+d<<1))))
	o = K
	goto g
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	o = J
	goto g
p:
	p = c
	q = b + c<<1
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[25]))))
	if Q&4 == 0 {
		e = p
		goto a
	}
	A = p + 1
	if l2 != A {
		p = A
		q = q + 2
		goto v
	}
	goto d
o:
	g = c
w:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[25]))))
	if O&4 == 0 {
		e = g
		goto a
	}
	z = g + 1
	if l2 != z {
		g = z
		goto w
	}
	goto d
	goto d
}
func Fn3569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, ap, b, i, B, aq, n, C, ar, as, at, au, av, t, aw int32
	var ax, D, ay, az, u, e, aA, j, aB, aC, E, F, aD, k, aE, aF int32
	var G, H, v, f, I, o, p, aG, aH, J, c, K, L, N, aI, O int32
	var P, Q, R, S, w, T, aJ, U, aK, d, q, V, aL, aM, W, X int32
	var Y, aN, Z, aa, ab, r, s, aO, aP, ac, g, ad, ae, af, ag, x int32
	var ah, aQ, ai, aR, y, h, aS, aT, aj, ak, l, al, am, an, ao int32
	_, _ = au, ay
	if l1 == 0 {
		return 20198636
	}
	z = 16879720
	A = 0
	ap = m.G0
	b = ap - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(B) <= uint32(b) {
		t = A
		goto e
	}
	if uint32(b) < uint32(B+-16384) {
		t = A
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(b) < uint32(aq) {
		goto l
	}
	n = i + 44
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	as = base.I32_div_s(ar-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = Fn4108(m, i, at, 16857192, b+16)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = av + -1
m:
	t = base.B2i32(C == 0)
e:
	m.G0 = b + 112
	if t != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+836)))
	u = 0
	e = Fn2626(m, az, u, u)
	a = m.M
	if e == u {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3577(m, l0, aA)
	a = m.M
	if j == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+884)))
	aC = Fn2171(m, e, aB, j)
	a = m.M
	if aC == -1 {
		l = j
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = Fn3540(m, l0, aD)
	a = m.M
	if k == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+748)))
	aF = Fn2171(m, e, aE, k)
	a = m.M
	if aF == -1 {
		l = k
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < f {
		goto o
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
h:
	if d == 0 {
		goto a
	}
	if f < 1 {
		h = d
		goto d
	}
	q = 0
	V = f
p:
	aL = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+q)))
	W = Fn3537(m, l0, aM)
	a = m.M
	if W != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	return 0
l:
	aw = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	ax = base.I32_div_s(aw-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	D = b + 32
	ay = Fn12657(m, D, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	aT = Fn2171(m, e, aS, h)
	a = m.M
	if aT == -1 {
		l = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	return e
n:
	aa = 0
	ab = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	if s == ab {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = aP + -1
	Fn2197(m, s)
	a = m.M
	g = s
s:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	x = g + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	ah = g + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aQ&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aa
	ai = ad + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	y = g
t:
	if y == 0 {
		goto a
	}
	h = y
	goto d
o:
	I = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	if p == I {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = aH + -1
	Fn2197(m, p)
	a = m.M
	c = p
v:
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
x:
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	w = c + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	T = c + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aJ&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	U = P + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	d = c
	goto h
j:
	d = O
	goto h
u:
	J = Fn4220(m, 20187664)
	a = m.M
	if J == 0 {
		O = I
		goto j
	}
	c = J
	goto v
w:
	K = Fn2363(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	if K != 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	aI = Fn4137(m)
	a = m.M
	O = aI
	goto j
q:
	aN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(aN+q))) = W
	Z = V + -1
	if Z != 0 {
		q = q + 4
		V = Z
		goto p
	}
	h = d
	goto d
y:
	y = ab
	goto t
r:
	ac = Fn4220(m, 20187664)
	a = m.M
	if ac == 0 {
		goto y
	}
	g = ac
	goto s
}
func Fn3799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, au, g, e, av, aw, n, o, ax, ay, z, A, r, j, B, C int32
	var D, E, F, s, G, az, H, aA, b, I, J, aB, aC, K, aD, t int32
	var L, N, O, aE, aF, c, P, aG, u, aH, Q, h, k, aI, R, S int32
	var aJ, aK, T, p, U, V, v, W, f, aL, w, X, q, Y, Z, aa int32
	var ab, ac, aM, aN, aO, aP, ad, ae, l, af, ag, ah, ai, aj, ak, al int32
	var am, d, an, ao, x, ap, aq, ar, as, at, i int32
	y = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	if l3 != 0 {
		goto m
	}
	e = 1
n:
	if e != 0 {
		goto o
	}
	b = 20309452
d:
	if b == 0 {
		d = y
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < I {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	if l3 == 0 {
		goto e
	}
	J = Fn12685(m, l3)
	a = m.M
	if -1 < J {
		goto q
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aC, 16900328)
	a = m.M
	t = aB
r:
	if t != 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = y
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = 0
	if N != 0 {
		d = O
		goto b
	}
	am = O
t:
	Fn2144(m, b)
	a = m.M
	d = am
b:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	if ao != 0 {
		goto f
	}
	Fn2144(m, l1)
	a = m.M
f:
	x = 0
	if d == x {
		i = x
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		i = x
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	ar = 0
	if aq != 0 {
		i = ar
		goto c
	}
	as = ar
	at = d
u:
	Fn2144(m, at)
	a = m.M
	i = as
c:
	m.G0 = g + 16
	return i
m:
	e = 2
	goto n
o:
	if !(-1 < e) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto d
	}
	if 20 < uint32(e) {
		goto v
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	n = aw + e<<3
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if o == av {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = ay + -1
	Fn2197(m, o)
	a = m.M
	r = o
w:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	j = r
x:
	B = e << 2
	if B == 0 {
		goto y
	}
	base.MemoryFill(m, j+16, int32(0), B)
y:
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	s = j + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	G = j + -4
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | az&3
	H = C + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	b = j
	goto d
h:
	b = 0
	goto d
z:
	A = Fn4137(m)
	a = m.M
	if A != 0 {
		j = A
		goto x
	}
	goto h
g:
	z = Fn4222(m, 20216096, e)
	a = m.M
	if z != 0 {
		r = z
		goto w
	}
	goto h
v:
	if 536870907 < uint32(e) {
		goto z
	}
	goto g
e:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	c = Fn860(m, aF, l1, b, aE)
	a = m.M
	if c != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 16905018
	P = 0
	aG = m.G0
	u = aG - 16
	m.G0 = u
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = aH + 88
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if h == P {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	k = Fn3064(m, 16952902, g)
	a = m.M
	if k == 0 {
		goto i
	}
	aI = Fn1145(m, h, k)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	if aI < 0 {
		goto i
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	T = aK + 88
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	if p == aJ {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
a:
	m.G0 = u + 16
B:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		d = c
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae == 0 {
		am = c
		goto t
	}
	d = c
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	goto e
q:
	K = 0
	aD = Fn3050(m, l3, J, 1, K, K)
	a = m.M
	t = aD
	goto r
C:
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
D:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	if aj != 0 {
		goto l
	}
	Fn2144(m, l1)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		i = l
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		i = l
		goto c
	}
	as = l
	at = c
	goto u
A:
	ac = 4
	aM = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+87))))
	if aN&ac == 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aO == 2 {
		goto C
	}
E:
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aP, 17027728)
	a = m.M
	goto B
i:
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	W = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(W))) = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aL == 0 {
		goto F
	}
	w = v + 88
	X = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	Fn1104(m, f, h)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	if q == X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(v+88))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
}
func Fn3860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, A, f, bi, c, bj, bk, bl, bm, bn, aj, bo, bp, ak, bq int32
	var br, B, bs, C, o, bt, D, al, bu, am, g, an, E, F, bv, bw int32
	var ao, bx, ap, aq, r, G, by, p, bz, bA, bB, ar, as, H, bC, I int32
	var at, bD, au, h, av, J, K, bE, bF, aw, bG, ax, ay, s, L, az int32
	var aA, aB, bH, N, aC, bI, aD, i, aE, O, P, bJ, bK, aF, bL, aG int32
	var aH, t, Q, bM, bN, aI, bO, q, bP, R, aJ, bQ, aK, j, aL, S int32
	var T, bR, bS, aM, bT, aN, aO, u, U, bU, V, aP, W, aQ, bV, k int32
	var aR, X, Y, bW, bX, aS, bY, aT, aU, v, Z, bZ, aa, aV, b0, aW int32
	var l, aX, ab, ac, b1, b2, aY, b3, aZ, a0, w, ad, b4, x, b5, d int32
	var a1, y, a2, b6, a3, b7, ae, a4, a5, af, a6, b8, b9, a7, ca, cb int32
	var cc, z, a8, e, ag, cd, a9, ba, ce, ah, cf, cg, ch, ci, cj, ck int32
	var cl, cm, bb, bc, bd, ai int32
	var n, be, cn, bf, co, bg, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT int64
	bh = m.G0
	b = bh - 144
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 1
	A = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = m.G0
	c = bi - 80
	m.G0 = c
	bj = Fn3917(m, l0, l3, 6, l2, f, 0, b+96)
	a = m.M
	if bj == A {
		C = A
		goto e
	}
	bk = Fn3913(m, l0)
	a = m.M
	if bk < 0 {
		goto b
	}
	bl = Fn3946(m, l0)
	a = m.M
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+52))))
	if bm&3 == 0 {
		goto p
	}
	bn = Fn3941(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	be = -1
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = be
	cn = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cn
	aj = 0
	bo = Fn4542(m, bn, 32, aj, c+48)
	a = m.M
	if bo < aj {
		goto b
	}
	bp = Fn3941(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	bf = -1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bf
	co = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = co
	ak = 0
	bq = Fn4542(m, bp, 29, ak, c+32)
	a = m.M
	if bq < ak {
		goto b
	}
p:
	br = Fn3941(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bg
	cp = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cp
	B = 0
	bs = Fn4542(m, br, 128, B, c+16)
	a = m.M
	if bs < B {
		goto b
	}
	C = B
e:
	m.G0 = c + 80
	if C == -1 {
		ai = A
		goto f
	}
	o = Fn1648(m, 2)
	a = m.M
	if o == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	D = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	al = b + 80
	bu = m.G0
	am = 16
	g = bu - am
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	an = D + 8
	cs = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cs
	E = -1
	F = D + am
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = Fn3828(m, g, bv+1)
	a = m.M
	if bw == E {
		G = E
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = bx
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	if aq == 0 {
		G = E
		goto g
	}
	r = ao + ap*44
	*(*int32)(unsafe.Add(a, uint32(r))) = 83
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 0
	ct = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(r+8))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(r+16))) = cu
	G = 0
g:
	m.G0 = g + 16
	if G == -1 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	p = Fn3916(m, by, o, 1)
	a = m.M
	if p != 0 {
		goto q
	}
	H = -1
r:
	if 0 <= H {
		goto s
	}
	az = 1
t:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	if az != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	N = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	aC = b + 48
	bI = m.G0
	aD = 16
	i = bI - aD
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	aE = N + 8
	cC = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cC
	O = -1
	P = N + aD
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	bK = Fn3828(m, i, bJ+1)
	a = m.M
	if bK == O {
		Q = O
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(N+12))) = bL
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH == 0 {
		Q = O
		goto i
	}
	t = aF + aG*44
	*(*int32)(unsafe.Add(a, uint32(t))) = 54
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 132
	cD = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(t+8))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = cE
	Q = 0
i:
	m.G0 = i + 16
	if Q == -1 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	aI = bN + 20
	bO = *(*int32)(unsafe.Add(a, uint32(aI)))
	q = bO + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = q
	if q == -1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	R = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
	aJ = b + 32
	bQ = m.G0
	aK = 16
	j = bQ - aK
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	aL = R + 8
	cH = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cH
	S = -1
	T = R + aK
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	bS = Fn3828(m, j, bR+1)
	a = m.M
	if bS == S {
		U = S
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(R+12))) = bT
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO == 0 {
		U = S
		goto j
	}
	u = aM + aN*44
	*(*int32)(unsafe.Add(a, uint32(u))) = 99
	*(*int32)(unsafe.Add(a, uint32(u+4))) = q
	cI = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(u+8))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(u+16))) = cJ
	U = 0
j:
	m.G0 = j + 16
	if U == -1 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	aP = 1
	W = 16
	aQ = b + W
	bV = m.G0
	k = bV - W
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	aR = V + 8
	cM = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cM
	X = -1
	Y = V + W
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	bX = Fn3828(m, k, bW+aP)
	a = m.M
	if bX == X {
		Z = X
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = bY
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	if aU == 0 {
		Z = X
		goto k
	}
	v = aS + aT*44
	*(*int32)(unsafe.Add(a, uint32(v))) = 80
	*(*int32)(unsafe.Add(a, uint32(v+4))) = aP
	cN = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = cO
	Z = 0
k:
	m.G0 = k + 16
	if Z == -1 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cQ
	aV = 1
	b0 = m.G0
	aW = 16
	l = b0 - aW
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	aX = aa + 8
	cR = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cR
	ab = -1
	ac = aa + aW
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b2 = Fn3828(m, l, b1+aV)
	a = m.M
	if b2 == ab {
		ad = ab
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = b3
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0
	if a0 == 0 {
		ad = ab
		goto l
	}
	w = aY + aZ*44
	*(*int32)(unsafe.Add(a, uint32(w))) = 103
	*(*int32)(unsafe.Add(a, uint32(w+4))) = aV
	cS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = cT
	ad = 0
l:
	m.G0 = l + 16
	if ad == -1 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	x = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	b5 = m.G0
	d = b5 - 16
	m.G0 = d
	a1 = x + 28
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	a2 = x + 24
	b6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	a3 = -1
	b7 = Fn3828(m, d, q)
	a = m.M
	if b7 == a3 {
		a7 = a3
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ae
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a4
	if a4 <= y {
		goto v
	}
	a5 = y
	af = ae + y<<2
w:
	*(*int32)(unsafe.Add(a, uint32(af))) = -111
	a6 = a5 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if a6 < b8 {
		a5 = a6
		af = af + 4
		goto w
	}
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(ae+q<<2))) = b9
	a7 = 0
u:
	m.G0 = d + 16
	if a7 != -1 {
		ai = 0
		goto f
	}
a:
	ca = Fn4125(m)
	a = m.M
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if cb != 1 {
		e = 0
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	z = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		e = z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a8 + 1
	e = z
m:
	ag = l0 + 48
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn3919(m, cd)
	a = m.M
	a9 = l0 + 52
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ce = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	ah = ce + -1
	if ah < 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+ah<<2)))
	ch = Fn880(m, cg, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	cj = Fn513(m, ci, ah)
	a = m.M
	if -1 < cj {
		goto y
	}
	Fn4119(m, 16891908, 0)
	a = m.M
y:
	if e == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	cm = Fn4546(m, cl, e)
	a = m.M
	if -1 < cm {
		goto d
	}
	Fn4119(m, 16935205, 0)
	a = m.M
d:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	Fn4105(m, ca)
	a = m.M
	ai = -1
f:
	m.G0 = b + 144
	return ai
b:
	Fn3921(m, l0)
	a = m.M
	C = -1
	goto e
s:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	I = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	at = b + 64
	bD = m.G0
	au = 16
	h = bD - au
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	av = I + 8
	cx = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cx
	J = -1
	K = I + au
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = Fn3828(m, h, bE+1)
	a = m.M
	if bF == J {
		L = J
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(I+12))) = bG
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	if ay == 0 {
		L = J
		goto n
	}
	s = aw + ax*44
	*(*int32)(unsafe.Add(a, uint32(s))) = 81
	*(*int32)(unsafe.Add(a, uint32(s+4))) = H
	cy = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(s+8))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(s+16))) = cz
	L = 0
n:
	m.G0 = h + 16
	az = base.B2i32(L == -1)
	goto t
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+728)))
	bB = Fn3914(m, bA, p)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto o
	}
	Fn2144(m, p)
	a = m.M
o:
	H = bB
	goto r
x:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb
	if e == bb {
		goto c
	}
	goto d
	goto d
}
func Fn4037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aR, w, J, K, A, g, p, L, N, B, q, C, O, P, k, Q int32
	var R, S, T, U, e, V, h, W, i, X, Y, aS, aT, Z, aU, l int32
	var x, aa, r, aV, aW, y, ab, ac, ad, ae, D, af, ag, aX, aY, aZ int32
	var a0, a1, ah, a2, a3, n, ai, aj, ak, E, a4, a5, o, al, a6, s int32
	var a7, am, an, ao, a8, a9, ap, b, ba, bb, bc, aq, t, bd, ar, F int32
	var as, u, G, at, au, av, be, d, aw, bf, bg, ax, ay, c, bh, bi int32
	var az, aA, aB, aC, aD, aE, aF, H, aG, bj, bk, bl, aH, aI, aJ, bm int32
	var f, aK, aL, aM, v, aN, bn, aO, z, aP, aQ, I, j int32
	_, _, _, _, _, _ = a1, a7, bb, bd, bg, bl
	aR = m.G0
	w = aR - 16
	m.G0 = w
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	if K != 0 {
		V = K
		goto v
	}
	A = 0
	g = Fn3052(m, 16925335)
	a = m.M
	if g == A {
		e = A
		goto b
	}
	p = Fn3052(m, 16834513)
	a = m.M
	if p != 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		e = A
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	B = 0
	if N == B {
		U = B
		goto m
	}
	e = B
b:
	if e == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28]))) = e
	V = e
v:
	h = Fn862(m, V, l1)
	a = m.M
	if h != 0 {
		goto y
	}
x:
	W = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = 16952533
	Y = Fn12685(m, X)
	a = m.M
	if -1 < Y {
		goto z
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aT, 16900328)
	a = m.M
	l = aS
A:
	if l == 0 {
		goto g
	}
	x = Fn4110(m, l0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aa != -5524 {
		goto B
	}
	Fn4127(m)
	a = m.M
C:
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	y = aW
h:
	Fn4107(m, l0, y, l)
	a = m.M
	Fn4130(m, l0, x)
	a = m.M
	if i == 0 {
		goto D
	}
	ab = Fn4110(m, l0)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
E:
	Fn1102(m, ab, i)
	a = m.M
	Fn4100(m, l0, ab)
	a = m.M
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto g
	}
	Fn2144(m, l)
	a = m.M
g:
	D = -1
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = D
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		j = D
		goto a
	}
	Fn2144(m, i)
	a = m.M
	j = D
a:
	m.G0 = w + 16
	return j
y:
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&8 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = Fn4103(m, a0, 16980960, w)
	a = m.M
	n = aZ
n:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto o
	}
	Fn2144(m, h)
	a = m.M
o:
	if n != 0 {
		goto G
	}
	j = -1
	goto a
m:
	Fn2144(m, g)
	a = m.M
	e = U
	goto b
w:
	q = Fn4396(m, g)
	a = m.M
	if q != 0 {
		goto H
	}
	k = 0
i:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto p
	}
	Fn2144(m, p)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		e = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		e = k
		goto b
	}
	U = k
	goto m
H:
	C = Fn2167(m, q, p)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		k = C
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		k = C
		goto i
	}
	Fn2144(m, q)
	a = m.M
	k = C
	goto i
z:
	Z = 0
	aU = Fn3050(m, X, Y, 1, Z, Z)
	a = m.M
	l = aU
	goto A
B:
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29])))
	if r == 0 {
		goto C
	}
	if x == 0 {
		y = r
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if aV != r {
		y = r
		goto h
	}
	Fn4100(m, l0, x)
	a = m.M
	y = r
	goto h
F:
	ah = 0
	a2 = Fn4021(m, l0, h, 4116, 1759, l2)
	a = m.M
	if a2 < ah {
		n = ah
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = a3
	goto n
G:
	ak = 16
	E = n + ak
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = m.G0
	o = a5 - ak
	m.G0 = o
	al = 20198636
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	s = Fn4346(m, a6)
	a = m.M
	if s == al {
		b = al
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	a7 = Fn508(m, s, 20279776, o+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto r
	}
	Fn2144(m, s)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ao != 0 {
		b = ao
		goto q
	}
	a8 = Fn4117(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a8 != 0 {
		goto I
	}
	ap = 20198636
J:
	b = ap
q:
	m.G0 = o + 16
	if b == 0 {
		goto K
	}
	if b != 20198636 {
		goto L
	}
K:
	ba = Fn4117(m)
	a = m.M
	if ba != 0 {
		u = -1
		goto c
	}
	bb = Fn4146(m, 20279776)
	a = m.M
	G = -1
s:
	if -1 < G {
		goto M
	}
	if b == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto j
	}
	au = -1
	av = at + au
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av == 0 {
		aM = au
		goto t
	}
j:
	aN = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = bn + 88
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	if z == aN {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto k
	}
	Fn2144(m, z)
	a = m.M
k:
	j = 0
	goto a
N:
	I = 0
	if v == I {
		j = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = v
	*(*int32)(unsafe.Add(a, uint32(n+8))) = E
	j = I
	goto a
l:
	if -1 < v {
		goto N
	}
	goto j
t:
	Fn2144(m, b)
	a = m.M
	v = aM
	goto l
M:
	be = m.G0
	d = be - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aw == 20198044 {
		goto u
	}
	bf = Fn2627(m, aw, 20198044)
	a = m.M
	if bf != 0 {
		goto u
	}
	bg = Fn4136(m)
	a = m.M
	f = -1
d:
	m.G0 = d + 16
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		v = f
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		v = f
		goto l
	}
	aM = f
	goto t
I:
	ap = a9
	goto J
c:
	G = u
	goto s
L:
	bc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bc == 20198044 {
		G = 0
		goto s
	}
	aq = -1
	t = Fn3052(m, 16923571)
	a = m.M
	if t == 0 {
		u = aq
		goto c
	}
	bd = Fn4145(m, t, 20279776, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		u = aq
		goto c
	}
	F = -1
	as = ar + F
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		u = F
		goto c
	}
	Fn2144(m, t)
	a = m.M
	u = F
	goto c
u:
	ax = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ax == 0 {
		goto e
	}
	ay = Fn1799(m, ax, 20278152, d+12)
	a = m.M
	if ay < 0 {
		goto O
	}
	if ay == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&16 != 0 {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, _consts[30])) = aD
	if aD != 0 {
		goto f
	}
	aJ = 20198636
Q:
	Fn2144(m, aJ)
	a = m.M
f:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = bm
	goto d
O:
	f = -1
	goto d
R:
	aE = Fn3114(m, c, d+8)
	a = m.M
	if aE != 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		f = -1
		goto d
	}
	H = -1
	aG = aF + H
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		f = H
		goto d
	}
	Fn2144(m, c)
	a = m.M
	f = H
	goto d
P:
	if c != 20198636 {
		goto R
	}
	goto e
S:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj <= 4096 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, bk, 16900691)
	a = m.M
U:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto f
	}
	aJ = c
	goto Q
T:
	bl = Fn12681(m, E, aE)
	a = m.M
	goto U
}
func Fn4159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aM, d, U, G, aN, e, aO, aP, aQ, aR, p, aS, V, W, X int32
	var aT, aU, aV, Y, Z, H, aa, ab, aW, aX, aY, I, ac, J, ad, aZ int32
	var a0, a1, a2, b, h, a3, ae, t, af, ag, ah, a4, a5, a6, ai, u int32
	var K, v, a7, i, q, c, r, a8, a9, aj, ak, ba, L, al, bb, bc int32
	var N, bd, be, bf, am, bg, an, bh, bi, w, j, ao, bj, ap, x, y int32
	var aq, ar, s, O, bk, z, P, as, bl, at, au, Q, av, A, aw, f int32
	var R, ax, bm, bn, ay, az, k, aA, aB, B, bo, aC, l, aD, S, T int32
	var bp, bq, aE, C, D, aF, n, br, aG, E, aH, aI, o, bs, aJ, aK int32
	var g int32
	var bt, bu, bv, aL int64
	_, _, _, _, _, _, _, _, _, _, _ = aY, a1, a2, a8, a9, ba, bd, bf, bl, bm, bs
	F = 0
	aM = m.G0
	d = aM - 1024
	m.G0 = d
	if l0 == F {
		g = F
		goto a
	}
	if l1 < 1 {
		g = F
		goto a
	}
	U = 16961597
	G = 0
	aN = m.G0
	e = aN - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	aO = Fn5019(m, 16889973, 16897744, e+16)
	a = m.M
	if aO < G {
		b = G
		goto b
	}
	aP = Fn3110(m, l0, e+28)
	a = m.M
	if aP != 0 {
		goto n
	}
	b = 0
b:
	m.G0 = e + 32
	if b != 0 {
		goto o
	}
	h = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = a3 + 88
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = h
	if t == h {
		g = h
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		g = h
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		g = h
		goto a
	}
	Fn2144(m, t)
	a = m.M
	g = h
a:
	m.G0 = d + 1024
	return g
o:
	ah = 0
	if l2 != 0 {
		at = l2
		au = ah
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < a4 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = a5
i:
	if -1 < u {
		K = u
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 8
	K = -1
q:
	v = 0
	a7 = m.G0
	i = a7 - 48
	m.G0 = i
	bt = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bu
	q = Fn12629(m, K, 16873088, i)
	a = m.M
	if q == v {
		j = v
		goto j
	}
	c = Fn460(m)
	a = m.M
	if c == 0 {
		goto r
	}
	r = Fn2362(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto s
	}
	Fn461(m, c)
	a = m.M
	a8 = Fn4137(m)
	a = m.M
r:
	a9 = Fn12617(m, q)
	a = m.M
	j = v
j:
	m.G0 = i + 48
	if j != 0 {
		s = j
		goto d
	}
	ao = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = bj + 88
	x = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	y = 16999566
	if x == ao {
		s = y
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		s = y
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		s = y
		goto d
	}
	Fn2144(m, x)
	a = m.M
	s = y
d:
	O = 0
	bk = m.G0
	z = bk - 16
	m.G0 = z
	P = Fn12357(m, K, 0, O, z+8)
	a = m.M
	if P == O {
		goto t
	}
	if P == 76 {
		goto u
	}
	as = P
v:
	*(*int32)(unsafe.Add(a, _consts[31])) = as
	aL = -1
w:
	m.G0 = z + 16
	if aL != -1 {
		at = s
		au = j
		goto h
	}
	bl = Fn12617(m, b)
	a = m.M
	aJ = O
	aK = j
x:
	Fn2365(m, aK)
	a = m.M
	g = aJ
	goto a
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
y:
	aR = Fn4272(m)
	a = m.M
	p = Fn12628(m, aQ+16, U)
	a = m.M
	Fn4273(m, aR)
	a = m.M
	aS = 0
	V = base.B2i32(p != aS)
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	X = V | base.B2i32(W != 27)
	if X != 0 {
		Y = V
		Z = W
		goto z
	}
	aT = Fn6923(m)
	a = m.M
	if aT == 0 {
		goto y
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	Y = aU
	Z = aV
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	if ab != 0 {
		goto k
	}
	Fn2144(m, H)
	a = m.M
k:
	if X == 0 {
		b = 0
		goto b
	}
	if Y == 0 {
		aW = 0
		*(*int32)(unsafe.Add(a, _consts[31])) = Z
		aX = *(*int32)(unsafe.Add(a, _consts[34]))
		aY = Fn4138(m, aX, l0)
		a = m.M
		b = aW
		goto b
	}
	I = 0
	ac = Fn12625(m, p)
	a = m.M
	J = Fn12311(m, ac, 1, I)
	a = m.M
	if J < I {
		goto l
	}
	ad = J | 1
	if ad != J {
		goto A
	}
	b = p
	goto b
l:
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
	a1 = Fn4141(m, a0)
	a = m.M
	a2 = Fn12617(m, p)
	a = m.M
	b = I
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	aZ = Fn12311(m, ac, 2, e)
	a = m.M
	if aZ <= -1 {
		goto l
	}
	b = p
	goto b
h:
	Q = ah
B:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	A = d + 16
	Fn12626(m, b)
	a = m.M
	aw = 1000
	f = A
C:
	R = Fn12648(m, b)
	a = m.M
	switch R + 1 {
	case 0:
		k = f
		goto e
	default:
	case 14:
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(R)
	if R == 10 {
		goto E
	}
	ay = f + 1
	az = aw + -1
	if az < 2 {
		k = ay
		goto e
	}
	aw = az
	f = ay
	goto C
p:
	a6 = Fn12614(m, b)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a6 == 0 {
		u = ai
		goto i
	}
	Fn12615(m, b)
	a = m.M
	u = ai
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(c+2748))) = 37
	*(*int64)(unsafe.Add(a, uint32(c+456))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+36))) = q
	*(*int32)(unsafe.Add(a, uint32(c+24))) = r + 1024
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	if l0 == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c+2284))) = l0
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c+2752))) = L
	al = c + 464
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1 < bb {
		goto m
	}
I:
	bc = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if bc != 10 {
		goto m
	}
	N = i + 16
	Fn463(m, N)
	a = m.M
	bd = Fn451(m, c, N)
	a = m.M
	Fn462(m, N)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	if be < 2 {
		goto I
	}
m:
	bf = Fn12617(m, q)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c+2700)))
	if am == 0 {
		w = L
		goto f
	}
	bg = Fn12685(m, am)
	a = m.M
	an = Fn2362(m, bg+1)
	a = m.M
	if an == 0 {
		w = L
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+2700)))
	bi = Fn12681(m, an, bh)
	a = m.M
	w = bi
f:
	Fn461(m, c)
	a = m.M
	j = w
	goto j
F:
	ak = Fn3052(m, 16998288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+2284))) = ak
	if ak != 0 {
		goto H
	}
	ba = Fn12617(m, q)
	a = m.M
	w = v
	goto f
t:
	bv = *(*int64)(unsafe.Add(a, uint32(z)+8))
	aL = bv
	goto w
u:
	as = 70
	goto v
c:
	bs = Fn12617(m, b)
	a = m.M
	aJ = o
	aK = au
	goto x
J:
	T = d + 16
	if l1 != 1 {
		C = l
		D = T
		goto g
	}
	if uint32(l) < 3 {
		C = l
		D = T
		goto g
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if (bp^48111|(bq^191))&65535 != 0 {
		C = l
		D = T
		goto g
	}
	aE = l + -3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE
	C = aE
	D = d + 16 | 3
g:
	aF = Fn3079(m, D, C, at, 16936858)
	a = m.M
	if aF != 0 {
		o = aF
		goto c
	}
	n = 0
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = br + 88
	E = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = n
	if E == n {
		o = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		o = n
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		o = n
		goto c
	}
	Fn2144(m, E)
	a = m.M
	o = n
	goto c
K:
	if aB == 0 {
		o = av
		goto c
	}
	B = Q + 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1014)))
	if bo != 10 {
		goto L
	}
	aC = B
M:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 999 {
		goto N
	}
	aD = B
O:
	if B < l1 {
		goto P
	}
	S = B
Q:
	if S < l1 {
		Q = S
		goto B
	}
	goto J
e:
	Fn12644(m, b)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aA)
	if k == A {
		aB = aA
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = k - A
	aB = A
R:
	goto K
E:
	k = f + 1
	goto e
D:
	ax = Fn12648(m, b)
	a = m.M
	if ax == 10 {
		goto S
	}
	bm = Fn12660(m, ax, b)
	a = m.M
S:
	bn = 10
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bn)
	k = f + 1
	goto e
L:
	aC = Q
	goto M
N:
	aD = aC
	goto O
P:
	S = aD
	goto Q
}
func Fn4386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, a6, e, E, a7, a8, a9, ba, b, ap, bb, aq, f, ar, as int32
	var bc, at, au, F, G, H, g, av, I, J, K, h, aw, i, j, ax int32
	var ay, bd, L, az, N, O, P, k, aA, Q, R, S, l, aB, n, o int32
	var aC, aD, be, aE, aF, aG, bf, bg, aH, aI, T, U, V, p, aJ, W int32
	var X, Y, q, aK, r, s, aL, aM, aN, bh, aO, aP, Z, aa, ab, t int32
	var aQ, ac, ad, ae, u, aR, v, w, aS, aT, c, aU, af, aV, aW, x int32
	var ag, aX, aY, bi, bj, bk, aZ, a0, ah, y, ai, z, a1, aj, ak, al int32
	var A, a2, B, C, bl, bm, a3, D, am, bn, a4, d int32
	var a5 int64
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = an
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(l1))) = a5
	ao = 1
	if l0 == an {
		d = ao
		goto a
	}
	if l0 == 20198636 {
		d = ao
		goto a
	}
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	E = Fn3114(m, l0, e+12)
	a = m.M
	if E != 0 {
		goto l
	}
	b = 0
i:
	m.G0 = e + 16
	if b != 0 {
		goto m
	}
	ap = 0
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = bb + 88
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if f == ap {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	return 1
a:
	return d
m:
	bc = 0
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == bc {
		goto n
	}
	F = au
	G = at
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g == 0 {
		i = H
		j = g
		goto d
	}
	if g != H&255 {
		i = H
		j = g
		goto d
	}
	av = 1
	I = b + av
	J = F + av
p:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if h == 0 {
		i = K
		j = h
		goto d
	}
	aw = 1
	if h == K&255 {
		I = I + aw
		J = J + aw
		goto p
	}
	i = K
	j = h
d:
	if j-i&255 == 0 {
		c = G
		goto b
	}
	ax = G + 16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		F = ay
		G = ax
		goto o
	}
n:
	bd = 0
	L = *(*int32)(unsafe.Add(a, _consts[36]))
	if L == bd {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az == 0 {
		goto j
	}
	N = az
	O = L
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k == 0 {
		n = P
		o = k
		goto e
	}
	if k != P&255 {
		n = P
		o = k
		goto e
	}
	aA = 1
	Q = b + aA
	R = N + aA
r:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if l == 0 {
		n = S
		o = l
		goto e
	}
	aB = 1
	if l == S&255 {
		Q = Q + aB
		R = R + aB
		goto r
	}
	n = S
	o = l
e:
	if o-n&255 == 0 {
		c = O
		goto b
	}
	aC = O + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		N = aD
		O = aC
		goto q
	}
j:
	be = 0
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3860)))
	if be < aF {
		goto s
	}
	aG = 2
	if aF < 0 {
		d = aG
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[37])))
	if bf == 0 {
		d = aG
		goto a
	}
s:
	bg = 0
	aH = *(*int32)(unsafe.Add(a, _consts[38]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == bg {
		goto t
	}
	T = aI
	U = aH
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p == 0 {
		r = V
		s = p
		goto f
	}
	if p != V&255 {
		r = V
		s = p
		goto f
	}
	aJ = 1
	W = b + aJ
	X = T + aJ
v:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if q == 0 {
		r = Y
		s = q
		goto f
	}
	aK = 1
	if q == Y&255 {
		W = W + aK
		X = X + aK
		goto v
	}
	r = Y
	s = q
f:
	if s-r&255 == 0 {
		c = U
		goto b
	}
	aL = U + 16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 0 {
		T = aM
		U = aL
		goto u
	}
t:
	aN = 2
	bh = 0
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == bh {
		d = aN
		goto a
	}
	Z = aO
	aa = aP
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 0 {
		v = ab
		w = t
		goto g
	}
	if t != ab&255 {
		v = ab
		w = t
		goto g
	}
	aQ = 1
	ac = b + aQ
	ad = aa + aQ
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if u == 0 {
		v = ae
		w = u
		goto g
	}
	aR = 1
	if u == ae&255 {
		ac = ac + aR
		ad = ad + aR
		goto x
	}
	v = ae
	w = u
g:
	if w-v&255 == 0 {
		c = Z
		goto b
	}
	aS = Z + 16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		Z = aS
		aa = aT
		goto w
	}
	d = aN
	goto a
l:
	a7 = Fn12685(m, E)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a7 == a8 {
		b = E
		goto i
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ba, 16867040)
	a = m.M
	b = a9
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	aU = 4
	af = *(*int32)(unsafe.Add(a, uint32(c+aU)))
	*(*int32)(unsafe.Add(a, uint32(l1+aU))) = af
	aV = 8
	aW = l1 + aV
	x = *(*int32)(unsafe.Add(a, uint32(c+aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = x
	ag = 0
	aX = 12
	aY = l1 + aX
	bi = *(*int32)(unsafe.Add(a, uint32(c+aX)))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(base.B2i32(bi != ag))
	if -1 < x {
		goto y
	}
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0 - x
y:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = b
	bk = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[40]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == bk {
		D = af
		am = ag
		goto k
	}
	ah = a0
	y = aZ + 4
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z == 0 {
		B = ai
		C = z
		goto h
	}
	if z != ai&255 {
		B = ai
		C = z
		goto h
	}
	a1 = 1
	aj = b + a1
	ak = ah + a1
A:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if A == 0 {
		B = al
		C = A
		goto h
	}
	a2 = 1
	if A == al&255 {
		aj = aj + a2
		ak = ak + a2
		goto A
	}
	B = al
	C = A
h:
	if C-B&255 != 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	D = bm
	am = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(l1+13))) = uint8(am)
	if D != 0 {
		goto C
	}
	return 4
D:
	D = af
	am = ag
	goto k
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if a3 != 0 {
		ah = a3
		y = y + 8
		goto z
	}
	goto D
C:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bn == 0 {
		return 5
	}
	if x != 0 {
		goto E
	}
	a4 = 5
F:
	d = a4
	goto a
E:
	a4 = 0
	goto F
}
func Fn4514(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, b, k, q, f, r, s, t, u, J, K, g, L, N, O, v int32
	var w, P, x, Q, R, l, n, y, S, z, A, o, B, h, T, U int32
	var V, C, W, X, D, E, i, Y, c, j, Z, F, G, e, d, aa int32
	var H, p int32
	_, _, _, _ = O, S, Z, aa
	I = 0
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	k = I
g:
	q = 0
	f = Fn4515(m, l0, k, q)
	a = m.M
	if f == q {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	t = k + 1
	if t != 19 {
		k = t
		goto g
	}
	u = 0
	J = Fn4511(m, l0, u)
	a = m.M
	if J < u {
		p = -1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	g = K + 256
	if g != 0 {
		goto h
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = Fn4103(m, N, 16844176, L)
	a = m.M
	return -1
b:
	return p
h:
	*(*int32)(unsafe.Add(a, uint32(b+l0<<2)+uint32(_consts[41]))) = g
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P&255 | g
	x = v + 12
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q&255 | g
	R = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	l = R + 920
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n != 0 {
		goto i
	}
	y = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(y)
	if n == 0 {
		goto k
	}
	S = Fn4595(m, l, -1, 0)
	a = m.M
k:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b+3696)))
	if A == z {
		i = z
		goto d
	}
	o = A
l:
	B = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if B == 0 {
		goto e
	}
	h = B
m:
	T = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < T {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	C = V & -2
	W = *(*int32)(unsafe.Add(a, uint32(C+108)))
	if U == W {
		goto c
	}
	X = Fn4510(m, C, b)
	a = m.M
	if X == 0 {
		goto c
	}
	i = -1
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	c = Y + 920
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(j == 1)
	if j == 1 {
		goto n
	}
	F = j
o:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	if j == 1 {
		p = i
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G&1 == 0 {
		goto f
	}
	e = G
p:
	if e&2 == 0 {
		goto q
	}
	Fn4674(m, c, 1904, c)
	a = m.M
r:
	p = i
	goto b
i:
	y = n
	goto j
s:
	i = 0
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if E != 0 {
		o = E
		goto l
	}
	goto s
c:
	D = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if D != 0 {
		h = D
		goto m
	}
	goto e
n:
	F = 0
	goto o
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto f
q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = base.B2i32(d == e&255)
	if d == e&255 {
		goto u
	}
	H = d
v:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(H)
	if d == e&255 {
		goto r
	}
	if d&1 != 0 {
		e = d
		goto p
	}
	goto t
u:
	H = 0
	goto v
}
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, c, n, C, d, o, D, p, q, E, g, h, i, r, s int32
	var t, u, l, F, v, G, w, b, H, f, x, y, z, A, B, e int32
	if l1 != 18 {
		goto e
	}
	j = 0
	if l2 == j {
		p = j
		q = j
		goto f
	}
	k = 0
	c = Fn2147(m, 20237216)
	a = m.M
	if c == k {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1845
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l0
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l2
	d = Fn2147(m, 20237216)
	a = m.M
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1845
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l0
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d+12))) = l2
	p = c
	q = d
f:
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	g = E + l0*76
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = p
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = q
	if h == 0 {
		b = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		b = i
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		b = i
		goto b
	}
	Fn2144(m, h)
	a = m.M
	b = i
b:
	if b != 0 {
		goto j
	}
	return 0
a:
	return e
c:
	Fn2144(m, A)
	a = m.M
	e = B
	goto a
e:
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	v = F + l0*76 + l1<<2
	G = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	if l2 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
d:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42]))) = l2
	b = G
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		e = k
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	l = 0
	if u == l {
		A = c
		B = l
		goto c
	}
	e = l
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H != 20237216 {
		return b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		e = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		e = f
		goto a
	}
	A = b
	B = f
	goto c
}
func Fn4580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, v, k, l, w, x, y, n, z, Z, A, o, p, q, aa int32
	var r, ab, B, d, C, ac, ad, D, ae, E, F, G, b, af, ag, H int32
	var ah, ai, aj, ak, I, J, K, L, al, s, am, an, f, t, ao, u int32
	var ap, N, e, O, aq, ar, P, as, Q, R, S, c, at, au, T, av int32
	var aw, ax, ay, U, V, W, g, X, Y, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if j == 20197256 {
		goto k
	}
	v = 20197256
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto l
	}
	l = j
m:
	if l != v {
		goto n
	}
	p = 1
e:
	if p == 0 {
		goto o
	}
k:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = *(*int32)(unsafe.Add(a, uint32(q+72)))
	if aa != 0 {
		goto p
	}
	return 20198636
o:
	L = 20198636
	al = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if al != 20158720 {
		h = L
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s == 20236960 {
		h = L
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(s+4)))
	an = *(*int32)(unsafe.Add(a, _consts[45]))
	f = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, i, s, am)
	a = m.M
	if f != 0 {
		goto q
	}
	return 0
d:
	p = o
	goto e
l:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if y < 1 {
		o = x
		goto d
	}
	n = k + 16
	z = y
r:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z == v {
		goto s
	}
	A = z + -1
	if A == 0 {
		o = x
		goto d
	}
	n = n + 4
	z = A
	goto r
t:
	o = 0
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if w != 0 {
		l = w
		goto m
	}
	goto t
s:
	p = 1
	goto e
p:
	r = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(ab+56)))
	if B == r {
		b = r
		goto b
	}
	d = B
u:
	C = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < C {
		goto v
	}
	if C == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ad & -2
	ae = *(*int32)(unsafe.Add(a, uint32(D+120)))
	if uint32(D+ae<<1+128) <= uint32(ac) {
		goto f
	}
v:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E != 0 {
		d = E
		goto u
	}
	b = r
b:
	if b == 0 {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, ag, 17009383)
		a = m.M
		return af
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
w:
	ah = *(*int32)(unsafe.Add(a, uint32(q+80)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(q+72)))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, ah, b, ai, i)
	a = m.M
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
	if ak != 0 {
		goto x
	}
	K = 20198636
y:
	return K
f:
	F = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if F != 0 {
		b = F
		goto b
	}
	G = Fn4187(m, d)
	a = m.M
	if G != 0 {
		b = G
		goto b
	}
	Fn4127(m)
	a = m.M
	b = 0
	goto b
x:
	K = 0
	goto y
a:
	return h
q:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(t+72)))
	if ao != 0 {
		goto z
	}
	g = 20198636
h:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		h = g
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		h = g
		goto a
	}
	Fn2144(m, f)
	a = m.M
	h = g
	goto a
z:
	u = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	if N == u {
		c = u
		goto c
	}
	e = N
A:
	O = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < O {
		goto B
	}
	if O == 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	P = ar & -2
	as = *(*int32)(unsafe.Add(a, uint32(P+120)))
	if uint32(P+as<<1+128) <= uint32(aq) {
		goto i
	}
B:
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if Q != 0 {
		e = Q
		goto A
	}
	c = u
c:
	if c == 0 {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, au, 17009383)
		a = m.M
		g = at
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(t+80)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(t+72)))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, c, aw, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if ay != 0 {
		goto D
	}
	W = 20198636
E:
	g = W
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if R != 0 {
		c = R
		goto c
	}
	S = Fn4187(m, e)
	a = m.M
	if S != 0 {
		c = S
		goto c
	}
	Fn4127(m)
	a = m.M
	c = 0
	goto c
D:
	W = 0
	goto E
}
func Fn4583(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, l, z, c, n, A, B, o, C, D, E, F, G, e, H, p int32
	var I, J, K, L, f, q, N, O, P, Q, g, R, r, S, T, U int32
	var V, W, d, s, X, Y, t, Z, aa, ab, ac, ad, h, u, ae, af int32
	var ag, ah, ai, i, v, aj, ak, al, am, an, ao, j, w, ap, aq, ar int32
	var as, at, au, k, x, av, aw, ax, ay, az, aA, b int32
	y = 0
	l = -1
	z = 7
	c = Fn2147(m, 20238208)
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = y
		*(*int32)(unsafe.Add(a, uint32(c+8))) = 1895
		n = Fn4515(m, z, y, c)
		a = m.M
		if n == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(n)))
			if 1073741823 < A {
			} else {
				B = A + -1
				*(*int32)(unsafe.Add(a, uint32(n))) = B
				if B != 0 {
				} else {
					Fn2144(m, n)
					a = m.M
				}
			}
		}
		o = Fn4515(m, z, 1, c)
		a = m.M
		if o == 0 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(o)))
			if 1073741823 < C {
			} else {
				D = C + -1
				*(*int32)(unsafe.Add(a, uint32(o))) = D
				if D != 0 {
				} else {
					Fn2144(m, o)
					a = m.M
				}
			}
		}
		E = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = F
			if F != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
		G = 0
	} else {
		G = -1
	}
	if G != 0 {
		b = l
	} else {
		e = Fn2147(m, 20238208)
		a = m.M
		if e == 0 {
			b = l
		} else {
			H = 0
			*(*int32)(unsafe.Add(a, uint32(e+12))) = H
			*(*int32)(unsafe.Add(a, uint32(e+8))) = 1896
			p = Fn4515(m, 7, 14, e)
			a = m.M
			if p == H {
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(p)))
				if 1073741823 < I {
				} else {
					J = I + -1
					*(*int32)(unsafe.Add(a, uint32(p))) = J
					if J != 0 {
					} else {
						Fn2144(m, p)
						a = m.M
					}
				}
			}
			K = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < K {
			} else {
				L = K + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = L
				if L != 0 {
				} else {
					Fn2144(m, e)
					a = m.M
				}
			}
			f = Fn2147(m, 20238208)
			a = m.M
			if f == 0 {
				b = l
			} else {
				*(*int32)(unsafe.Add(a, uint32(f+12))) = 3
				*(*int32)(unsafe.Add(a, uint32(f+8))) = 1897
				q = Fn4515(m, 7, 2, f)
				a = m.M
				if q == 0 {
				} else {
					N = *(*int32)(unsafe.Add(a, uint32(q)))
					if 1073741823 < N {
					} else {
						O = N + -1
						*(*int32)(unsafe.Add(a, uint32(q))) = O
						if O != 0 {
						} else {
							Fn2144(m, q)
							a = m.M
						}
					}
				}
				P = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < P {
				} else {
					Q = P + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = Q
					if Q != 0 {
					} else {
						Fn2144(m, f)
						a = m.M
					}
				}
				g = Fn2147(m, 20238208)
				a = m.M
				if g == 0 {
					b = l
				} else {
					R = 3
					*(*int32)(unsafe.Add(a, uint32(g+12))) = R
					*(*int32)(unsafe.Add(a, uint32(g+8))) = 1898
					r = Fn4515(m, 7, R, g)
					a = m.M
					if r == 0 {
					} else {
						S = *(*int32)(unsafe.Add(a, uint32(r)))
						if 1073741823 < S {
						} else {
							T = S + -1
							*(*int32)(unsafe.Add(a, uint32(r))) = T
							if T != 0 {
							} else {
								Fn2144(m, r)
								a = m.M
							}
						}
					}
					U = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < U {
					} else {
						V = U + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = V
						if V != 0 {
						} else {
							Fn2144(m, g)
							a = m.M
						}
					}
					W = 7
					d = Fn2147(m, 20238208)
					a = m.M
					if d != 0 {
						*(*int32)(unsafe.Add(a, uint32(d+12))) = 1
						*(*int32)(unsafe.Add(a, uint32(d+8))) = 1899
						s = Fn4515(m, W, 11, d)
						a = m.M
						if s == 0 {
						} else {
							X = *(*int32)(unsafe.Add(a, uint32(s)))
							if 1073741823 < X {
							} else {
								Y = X + -1
								*(*int32)(unsafe.Add(a, uint32(s))) = Y
								if Y != 0 {
								} else {
									Fn2144(m, s)
									a = m.M
								}
							}
						}
						t = Fn4515(m, W, 10, d)
						a = m.M
						if t == 0 {
						} else {
							Z = *(*int32)(unsafe.Add(a, uint32(t)))
							if 1073741823 < Z {
							} else {
								aa = Z + -1
								*(*int32)(unsafe.Add(a, uint32(t))) = aa
								if aa != 0 {
								} else {
									Fn2144(m, t)
									a = m.M
								}
							}
						}
						ab = *(*int32)(unsafe.Add(a, uint32(d)))
						if 1073741823 < ab {
						} else {
							ac = ab + -1
							*(*int32)(unsafe.Add(a, uint32(d))) = ac
							if ac != 0 {
							} else {
								Fn2144(m, d)
								a = m.M
							}
						}
						ad = 0
					} else {
						ad = -1
					}
					if ad != 0 {
						b = l
					} else {
						h = Fn2147(m, 20238208)
						a = m.M
						if h != 0 {
							*(*int32)(unsafe.Add(a, uint32(h+12))) = 2
							*(*int32)(unsafe.Add(a, uint32(h+8))) = 1900
							u = Fn4515(m, 7, 5, h)
							a = m.M
							if u == 0 {
							} else {
								ae = *(*int32)(unsafe.Add(a, uint32(u)))
								if 1073741823 < ae {
								} else {
									af = ae + -1
									*(*int32)(unsafe.Add(a, uint32(u))) = af
									if af != 0 {
									} else {
										Fn2144(m, u)
										a = m.M
									}
								}
							}
							ag = *(*int32)(unsafe.Add(a, uint32(h)))
							if 1073741823 < ag {
							} else {
								ah = ag + -1
								*(*int32)(unsafe.Add(a, uint32(h))) = ah
								if ah != 0 {
								} else {
									Fn2144(m, h)
									a = m.M
								}
							}
							ai = 0
						} else {
							ai = -1
						}
						if ai != 0 {
							b = -1
						} else {
							i = Fn2147(m, 20238208)
							a = m.M
							if i != 0 {
								*(*int32)(unsafe.Add(a, uint32(i+12))) = 3
								*(*int32)(unsafe.Add(a, uint32(i+8))) = 1901
								v = Fn4515(m, 7, 13, i)
								a = m.M
								if v == 0 {
								} else {
									aj = *(*int32)(unsafe.Add(a, uint32(v)))
									if 1073741823 < aj {
									} else {
										ak = aj + -1
										*(*int32)(unsafe.Add(a, uint32(v))) = ak
										if ak != 0 {
										} else {
											Fn2144(m, v)
											a = m.M
										}
									}
								}
								al = *(*int32)(unsafe.Add(a, uint32(i)))
								if 1073741823 < al {
								} else {
									am = al + -1
									*(*int32)(unsafe.Add(a, uint32(i))) = am
									if am != 0 {
									} else {
										Fn2144(m, i)
										a = m.M
									}
								}
								an = 0
							} else {
								an = -1
							}
							if an != 0 {
								b = -1
							} else {
								ao = 7
								j = Fn2147(m, 20238208)
								a = m.M
								if j != 0 {
									*(*int32)(unsafe.Add(a, uint32(j+12))) = 2
									*(*int32)(unsafe.Add(a, uint32(j+8))) = 1902
									w = Fn4515(m, ao, ao, j)
									a = m.M
									if w == 0 {
									} else {
										ap = *(*int32)(unsafe.Add(a, uint32(w)))
										if 1073741823 < ap {
										} else {
											aq = ap + -1
											*(*int32)(unsafe.Add(a, uint32(w))) = aq
											if aq != 0 {
											} else {
												Fn2144(m, w)
												a = m.M
											}
										}
									}
									ar = *(*int32)(unsafe.Add(a, uint32(j)))
									if 1073741823 < ar {
									} else {
										as = ar + -1
										*(*int32)(unsafe.Add(a, uint32(j))) = as
										if as != 0 {
										} else {
											Fn2144(m, j)
											a = m.M
										}
									}
									at = 0
								} else {
									at = -1
								}
								if at != 0 {
									b = -1
								} else {
									au = 7
									k = Fn2147(m, 20238208)
									a = m.M
									if k != 0 {
										*(*int32)(unsafe.Add(a, uint32(k+12))) = au
										*(*int32)(unsafe.Add(a, uint32(k+8))) = 1903
										x = Fn4515(m, au, 6, k)
										a = m.M
										if x == 0 {
										} else {
											av = *(*int32)(unsafe.Add(a, uint32(x)))
											if 1073741823 < av {
											} else {
												aw = av + -1
												*(*int32)(unsafe.Add(a, uint32(x))) = aw
												if aw != 0 {
												} else {
													Fn2144(m, x)
													a = m.M
												}
											}
										}
										ax = *(*int32)(unsafe.Add(a, uint32(k)))
										if 1073741823 < ax {
										} else {
											ay = ax + -1
											*(*int32)(unsafe.Add(a, uint32(k))) = ay
											if ay != 0 {
											} else {
												Fn2144(m, k)
												a = m.M
											}
										}
										az = 0
									} else {
										az = -1
									}
									if az != 0 {
										aA = -1
									} else {
										aA = 0
									}
									b = aA
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn4628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, k, b, x, V, y, z, A, B, e, W, c, l, C, n, D int32
	var E, o, F, G, X, p, H, Y, f, I, g, Z, aa, h, q, J int32
	var K, L, N, O, i, ab, d, r, P, s, Q, R, t, S, T, ac int32
	var u, U, ad, v, ae, j, af int32
	_, _ = Y, ad
	w = l0
	k = l1 + 16
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	x = l1 + 20
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if b == V {
		goto f
	}
	g = b
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	h = Z
	q = aa
g:
	if q != h {
		j = q
		goto b
	}
	if h == 0 {
		goto a
	}
	J = h
h:
	K = l1 + 24
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = J - L
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != 0 {
		goto i
	}
	i = l1 + 12
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if 16777216 < d {
		goto j
	}
	r = d + 1024
k:
	P = 1
	if P < r {
		goto l
	}
	s = P
m:
	if s <= d^2147483647 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	return
o:
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = j + 1
	af = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(af)
	goto a
f:
	if b == 0 {
		goto a
	}
	y = l1 + 24
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = b - z
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != 0 {
		goto p
	}
	e = l1 + 12
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if 16777216 < c {
		goto q
	}
	l = c + 1024
r:
	C = 1
	if C < l {
		goto s
	}
	n = C
t:
	if n <= c^2147483647 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	J = b
	goto h
p:
	H = 1
	Y = Fn12646(m, z, H, A, B)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = f
	I = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if I-f < H {
		h = I
		q = f
		goto g
	}
	g = f
	goto e
u:
	D = n + c
	E = Fn779(m, e, D)
	a = m.M
	if -1 < E {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	if E != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	p = X + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = p
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = p + D
	g = p + A
	goto e
q:
	l = int32(uint32(c) >> 3)
	goto r
s:
	n = l
	goto t
i:
	U = 1
	ad = Fn12646(m, L, U, N, O)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = v
	ae = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ae-v < U {
		goto a
	}
	j = v
	goto b
n:
	Q = s + d
	R = Fn779(m, i, Q)
	a = m.M
	if -1 < R {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto d
	}
	Fn2144(m, t)
	a = m.M
d:
	if R == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	return
j:
	r = int32(uint32(d) >> 3)
	goto k
l:
	s = r
	goto m
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	u = ac + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = u
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = u + Q
	j = u + N
	goto b
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, g, b, D, E, F, r, s, G, aw, t, H, ax, I, u, ay int32
	var J, az, K, h, L, aA, aB, N, aC, i, j, aD, aE, O, c, P int32
	var Q, R, S, T, v, U, aF, V, aG, W, k, X, Y, l, n, aH int32
	var aI, Z, d, aa, ab, ac, ad, w, ae, aJ, af, aK, ag, ah, ai, o int32
	var p, aL, aM, aj, e, ak, al, am, an, x, ao, aN, ap, aO, y, aP int32
	var aQ, aq, z, A, aR, aS, aT, ar, as, aU, B, at, au, av, f int32
	var aV, aW, C int64
	q = 0
	g = Fn1649(m, l3)
	a = m.M
	if g == 0 {
		f = q
		goto a
	}
	b = Fn2147(m, 20426516)
	a = m.M
	if b != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		f = q
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E == 0 {
		av = g
		goto d
	}
	f = q
a:
	return f
d:
	Fn2144(m, av)
	a = m.M
	f = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	*(*int32)(unsafe.Add(a, uint32(b+88))) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = aW
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+20))) = C
	*(*int64)(unsafe.Add(a, uint32(b+28))) = C
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = r
	*(*int64)(unsafe.Add(a, uint32(b+44))) = C
	s = b + 60
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	aw = G & 65532
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aw)
	t = b + 52
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ax = H & 251
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l2
	I = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	if u == r {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if ay != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+40)))
	if uint32(J+-3) < 4 {
		goto f
	}
	if J != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 1
e:
	az = H & 248
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(az)
	K = G & 49152
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(K)
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b+84))) = h
	*(*int32)(unsafe.Add(a, uint32(b+64))) = h
	*(*int32)(unsafe.Add(a, uint32(b+56))) = h
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if L == h {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(L+40)))
	if aA != 1 {
		goto c
	}
	aB = K | 512
	*(*uint16)(unsafe.Add(a, uint32(b+60))) = uint16(aB)
c:
	N = b + 12
	aC = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if j == aC {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47]))) = aE + -1
	Fn2197(m, j)
	a = m.M
	c = j
k:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = c + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = v
	U = c + -4
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aF&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = P
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = P
	V = Q + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	W = c
l:
	*(*int32)(unsafe.Add(a, uint32(N))) = W
	k = 0
	X = b + 24
	Y = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	if n == Y {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = aI + -1
	Fn2197(m, n)
	a = m.M
	d = n
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	w = d + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	ae = d + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aJ&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = k
	*(*int32)(unsafe.Add(a, uint32(d+8))) = k
	af = aa + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = w
	ag = d
o:
	*(*int32)(unsafe.Add(a, uint32(X))) = ag
	ah = 0
	ai = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	if p == ai {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = aM + -1
	Fn2197(m, p)
	a = m.M
	e = p
q:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+3836)))
	am = al + 4
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	x = e + -8
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	ao = e + -4
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an | aN&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ah
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ah
	ap = ak + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	*(*int32)(unsafe.Add(a, uint32(am))) = x
	y = e
r:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = y
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if aP == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == 0 {
		goto b
	}
	if y == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if aR&32 != 0 {
		goto s
	}
	if A == 20193232 {
		goto t
	}
	aS = Fn2627(m, A, 20193232)
	a = m.M
	if aS == 0 {
		goto u
	}
t:
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aT, 16792923)
	a = m.M
	B = -1
g:
	if B <= -1 {
		goto b
	}
	return b
j:
	O = Fn4220(m, 20190240)
	a = m.M
	if O != 0 {
		c = O
		goto k
	}
	Fn1777(m, 20193444)
	a = m.M
	W = 0
	goto l
v:
	ag = Y
	goto o
m:
	Z = Fn4220(m, 20187664)
	a = m.M
	if Z == 0 {
		goto v
	}
	d = Z
	goto n
w:
	y = ai
	goto r
p:
	aj = Fn4220(m, 20187664)
	a = m.M
	if aj == 0 {
		goto w
	}
	e = aj
	goto q
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		f = k
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		f = k
		goto a
	}
	av = b
	goto d
s:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
x:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
y:
	aU = Fn1792(m, aq, z, b)
	a = m.M
	B = aU
	goto g
u:
	Fn4147(m, 16960634, 2799)
	a = m.M
	B = -1
	goto g
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, A, aM, p, B, g, I, J, K, L, N, aN, O, P, Q, R int32
	var q, r, aO, aP, S, h, T, U, V, W, C, X, aQ, Y, aR, b int32
	var D, o, aS, aT, c, aU, i, aV, s, t, aW, aX, Z, aa, ab, E int32
	var ac, ad, d, aY, aZ, a0, a1, ae, af, ag, ah, F, ai, a2, aj, a3 int32
	var u, j, a4, a5, a6, ak, al, am, an, v, a7, e, a8, k, a9, w int32
	var x, ba, bb, ao, ap, aq, G, ar, as, f, bc, bd, be, bf, at, au int32
	var av, aw, H, ax, bg, ay, bh, y, l, bi, bj, bk, az, aA, aB, aC int32
	var aD, aE, z, aF, aG, aH, aI, n int32
	var aJ, aK int64
	aL = m.G0
	A = aL - 16
	m.G0 = A
	if l3 == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	B = aM
f:
	g = 0
	I = Fn4244(m, l1, l2, g, l3, 20432780, g, g, g, g, A+12)
	a = m.M
	if I == g {
		n = g
		goto c
	}
	J = I
	K = B
o:
	L = 0
	if l2 == L-K {
		P = L
		goto p
	}
	N = 0
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	O = Fn2163(m, aN)
	a = m.M
	if O < N {
		n = N
		goto c
	}
	P = O
p:
	Q = 0
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	if r == R {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = aP + -1
	Fn2197(m, r)
	a = m.M
	h = r
r:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	C = h + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	X = h + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aQ&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Q
	Y = T + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	b = h
s:
	if b == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[48]))
	if D == 0 {
		n = b
		goto c
	}
	if P == 0 {
		goto t
	}
	o = D
u:
	aS = *(*int32)(unsafe.Add(a, uint32(o+3672)))
	if aS == 0 {
		goto v
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(o+3648)))
	if 0 <= aJ {
		goto w
	}
	c = 0
x:
	if c == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o+3664)))
	i = Fn1648(m, aU)
	a = m.M
	if i == 0 {
		z = c
		goto g
	}
	aV = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	if t == aV {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50]))) = aX + -1
	Fn2197(m, t)
	a = m.M
	d = t
z:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = i
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85))))
	if aZ&64 != 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+85))))
	if a1&64 == 0 {
		u = d
		goto d
	}
A:
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	F = d + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	ai = d + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | a2&3
	aj = ae + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = F
	j = d
B:
	if j == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if a5&2 != 0 {
		goto C
	}
	Fn4147(m, 16960581, 534)
	a = m.M
	ak = -1
D:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	if ak <= -1 {
		goto i
	}
v:
	an = *(*int32)(unsafe.Add(a, uint32(o+3644)))
	if an != 0 {
		o = an
		goto u
	}
	n = b
c:
	m.G0 = A + 16
	return n
n:
	p = 0
	if l1 == p {
		B = p
		goto f
	}
	if l2 == 0 {
		J = l1
		K = p
		goto o
	}
	B = p
	goto f
b:
	n = 0
	goto c
E:
	b = R
	goto s
q:
	S = Fn4220(m, 20187664)
	a = m.M
	if S == 0 {
		goto E
	}
	h = S
	goto r
j:
	Fn2144(m, b)
	a = m.M
	goto b
a:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		goto b
	}
	goto j
g:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto a
	}
	Fn2144(m, z)
	a = m.M
	goto a
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto b
	}
	goto j
t:
	v = D
F:
	aK = *(*int64)(unsafe.Add(a, uint32(v+3648)))
	if 0 <= aK {
		goto G
	}
	e = 0
H:
	if e == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v+3664)))
	k = Fn1648(m, a8)
	a = m.M
	if k == 0 {
		z = e
		goto g
	}
	a9 = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	if x == a9 {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50]))) = bb + -1
	Fn2197(m, x)
	a = m.M
	f = x
J:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = k
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	bc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+85))))
	if bd&64 != 0 {
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+85))))
	if bf&64 == 0 {
		y = f
		goto e
	}
K:
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	H = f + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = H
	ax = f + -4
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | bg&3
	ay = at + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = H
	l = f
L:
	if l == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&2 != 0 {
		goto M
	}
	Fn4147(m, 16960581, 534)
	a = m.M
	az = -1
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	if az < 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v+3644)))
	if aC != 0 {
		v = aC
		goto F
	}
	n = b
	goto c
w:
	aT = Fn1669(m, aJ)
	a = m.M
	c = aT
	goto x
d:
	j = u
	goto B
y:
	Z = Fn4222(m, 20216096, 2)
	a = m.M
	if Z != 0 {
		d = Z
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	E = 0
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		u = E
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		u = E
		goto d
	}
	Fn2144(m, i)
	a = m.M
	u = E
	goto d
C:
	a6 = Fn1565(m, b, 0, j)
	a = m.M
	ak = a6
	goto D
G:
	a7 = Fn1669(m, aK)
	a = m.M
	e = a7
	goto H
e:
	l = y
	goto L
I:
	ao = Fn4222(m, 20216096, 2)
	a = m.M
	if ao != 0 {
		f = ao
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	G = 0
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		y = G
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		y = G
		goto e
	}
	Fn2144(m, k)
	a = m.M
	y = G
	goto e
M:
	bk = Fn1565(m, b, 0, l)
	a = m.M
	az = bk
	goto N
}
func Fn5467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, h, j, E, F, v, G, an, f, ao, ap, aq, n, ar, H, I int32
	var J, K, as, w, x, L, at, o, N, O, au, P, i, Q, R, y int32
	var av, S, aw, T, ax, ay, az, U, aA, aB, aC, aD, p, aE, V, W int32
	var aF, aG, aH, aI, X, Y, aJ, Z, aa, z, aK, k, q, ab, aL, aM int32
	var aN, g, aO, aP, aQ, aR, aS, aT, aU, r, ac, ad, c, aV, aW, A int32
	var aX, ae, af, aY, s, aZ, b, a0, a1, a2, a3, ag, a4, t, u, B int32
	var a5, a6, C, ah, a7, a8, a9, ba, bb, e, bc, ai, aj, D, bd, ak int32
	var al, d int32
	var l int64
	_, _, _ = aC, aI, aT
	am = m.G0
	h = am - 16
	m.G0 = h
	if l2 == 0 {
		goto f
	}
	if l3 != 2 {
		goto f
	}
	if l4 == 0 {
		v = l2
		goto m
	}
f:
	j = 0
	E = 2
	F = Fn4244(m, l2, l3, j, l4, 20435912, E, E, j, j, h+8)
	a = m.M
	if F == j {
		d = j
		goto a
	}
	v = F
m:
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	an = *(*int32)(unsafe.Add(a, uint32(v+4)))
	f = Fn507(m, an)
	a = m.M
	if f == 0 {
		goto n
	}
	if f != 0 {
		goto o
	}
	Fn4147(m, 16960771, 714)
	a = m.M
g:
	P = -1
p:
	i = P
h:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	if i != -1 {
		goto q
	}
n:
	y = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if S == y {
		T = y
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aw
r:
	if T == 0 {
		goto j
	}
	d = y
a:
	m.G0 = h + 16
	return d
s:
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = base.I32_div_s(int32(2147483647), U)
	if i <= aA {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = Fn1132(m, aB)
	a = m.M
	d = 0
	goto a
j:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ay, 16908678)
	a = m.M
	d = ax
	goto a
q:
	if -1 < i {
		goto s
	}
	goto j
o:
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aq, 16951298)
		a = m.M
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(n)) {
		ar = *(*int32)(unsafe.Add(a, uint32(f+12)))
		i = ar * (1 - n&3)
		goto h
	}
	H = 3
	I = int32(uint32(n) >> (uint(H) % 32))
	J = n & H
	K = I<<2 + f
	as = *(*int32)(unsafe.Add(a, uint32(K+8)))
	w = as
	x = K + 4
	L = I + -1
u:
	if 3 < uint32(w) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	o = at | w<<30
	N = L + -1
	if 0 < N {
		w = o
		x = x + -4
		L = N
		goto u
	}
	if o < 0 {
		goto v
	}
	i = o * (1 - J)
	goto h
d:
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, au, 16803312)
	a = m.M
	goto g
v:
	if uint32(J) < 2 {
		goto d
	}
	O = -2147483648
	if o == O {
		P = O
		goto p
	}
	goto d
t:
	aD = m.G0
	p = aD - 16
	m.G0 = p
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aE&2 != 0 {
		goto w
	}
	W = 16917258
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = Fn4103(m, aH, W, p)
	a = m.M
	X = aG
y:
	m.G0 = p + 16
	Y = 12
	aJ = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ+Y)))
	aa = U * i
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	z = 0
	aK = m.G0
	k = aK - 16
	m.G0 = k
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if G == z {
		goto z
	}
	if Z != 0 {
		goto A
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if ab == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if aL == 0 {
		goto k
	}
	c = 0
b:
	m.G0 = k + 16
	if c == 0 {
		d = z
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&8 != 0 {
		goto B
	}
	A = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aX, 16841111)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = A
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		d = A
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = A
	goto a
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if V != 0 {
		X = V
		goto y
	}
	W = 16923433
	goto x
A:
	g = Fn2167(m, G, Z)
	a = m.M
	if g != 0 {
		goto C
	}
	c = 0
	goto b
k:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, q, aN, 16920368)
	a = m.M
	c = aM
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	aO = Fn2184(m, g)
	a = m.M
	if aO != 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = Fn4108(m, q, aS, 16927714, k)
	a = m.M
	r = aR
E:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		c = r
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		c = r
		goto b
	}
	Fn2144(m, g)
	a = m.M
	c = r
	goto b
D:
	aU = Fn868(m, q, g, 16890720, h)
	a = m.M
	r = aU
	goto E
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	s = 0
	aZ = m.G0
	b = aZ - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	a0 = Fn516(m, c, b, s)
	a = m.M
	if a0 != 0 {
		e = s
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == 1 {
		goto F
	}
	Fn515(m, b)
	a = m.M
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a3, 16951266)
	a = m.M
	e = a2
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bc == 0 {
		goto G
	}
	Fn515(m, b)
	a = m.M
G:
	m.G0 = b + 48
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	if e == 0 {
		d = z
		goto a
	}
	if aY != aa {
		goto H
	}
	d = e
	goto a
F:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	u = base.I32_div_s(ag, t)
	B = u * t
	if ag-B != 0 {
		Fn515(m, b)
		a = m.M
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, a6, 16907447)
		a = m.M
		e = a5
		goto c
	}
	if u < 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C^2147483647 < u {
		goto I
	}
	ah = C + u
	a7 = base.I32_div_s(int32(2147483647), t)
	if ah <= a7 {
		goto J
	}
I:
	Fn515(m, b)
	a = m.M
	a8 = Fn4137(m)
	a = m.M
	e = a8
	goto c
e:
	Fn515(m, b)
	a = m.M
	e = 20198636
	goto c
J:
	a9 = Fn5440(m, l0, ah)
	a = m.M
	if a9 == -1 {
		Fn515(m, b)
		a = m.M
		e = s
		goto c
	}
	if B == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, ba+C*t, bb, B)
	goto e
H:
	D = 0
	bd = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, bd, 16841419)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = D
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = D
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = D
	goto a
}
func Fn5617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, p, x, V, y, W, X, z, q, Y, i, Z, A, B, C, f int32
	var c, aa, D, d, j, E, F, G, ab, r, b, ac, s, H, ad, I int32
	var ae, af, J, t, ag, k, l, ah, K, L, N, g, e, ai, O, P int32
	var aj, Q, n, R, ak, S, o, T, al, u, v, h, am, w int32
	_, _, _, _, _, _, _, _, _, _ = U, V, W, Z, aa, ac, ad, ae, ah, ai
	U = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if p != 0 {
		goto h
	}
	x = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(x)
	if p != 0 {
		V = Fn4595(m, 20538752, -1, 1)
		a = m.M
	}
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	if 7 < uint32(y) {
		q = y
		goto j
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[54]))
	z = X * 1082527
	*(*int32)(unsafe.Add(a, _consts[54])) = z
	q = z
j:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = int32(uint32(q) >> 3)
	i = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	Z = base.B2i32(i == 1)
	if i == 1 {
		goto k
	}
	A = i
l:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(A)
	if i == 1 {
		goto c
	}
	B = 20538752
	C = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if C&1 == 0 {
		goto d
	}
	f = C
m:
	if f&2 == 0 {
		goto n
	}
	Fn4674(m, B, 1904, B)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&7 == 4 {
		goto o
	}
	if d != 0 {
		goto p
	}
	return 0
h:
	x = p
	goto i
k:
	A = Y
	goto l
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto d
n:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	aa = base.B2i32(c == f&255)
	if c == f&255 {
		goto r
	}
	D = c
s:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(D)
	if c == f&255 {
		goto c
	}
	if c&1 != 0 {
		f = c
		goto m
	}
	goto q
r:
	D = 0
	goto s
a:
	return w
o:
	if d != 0 {
		goto t
	}
	return 0
p:
	j = d
u:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E == l1 {
		w = j
		goto a
	}
	if uint32(l1) < uint32(E) {
		goto v
	}
	F = 8
w:
	G = *(*int32)(unsafe.Add(a, uint32(j+F)))
	if G != 0 {
		j = G
		goto u
	}
	return 0
v:
	F = 4
	goto w
t:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == l1 {
		w = d
		goto a
	}
	r = l0
	b = d
x:
	ac = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if s != 0 {
		goto y
	}
	H = 1
z:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(H)
	if s != 0 {
		ad = Fn4595(m, 20538752, -1, 1)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1 < uint32(I) {
		t = I
		goto A
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	J = af * 1082527
	*(*int32)(unsafe.Add(a, _consts[54])) = J
	t = J
A:
	ag = 0
	k = 1
	*(*int32)(unsafe.Add(a, _consts[53])) = int32(uint32(t) >> (uint(k) % 32))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	ah = base.B2i32(l == k)
	if l == k {
		goto B
	}
	K = l
C:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(K)
	if l == k {
		goto e
	}
	L = 20538752
	N = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if N&1 == 0 {
		goto f
	}
	g = N
D:
	if g&2 == 0 {
		goto E
	}
	Fn4674(m, L, 1904, L)
	a = m.M
e:
	P = t & 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aj) <= uint32(l1) {
		goto F
	}
	Q = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	if n != 0 {
		goto G
	}
	return 0
H:
	w = h
	goto a
y:
	H = s
	goto z
B:
	K = ag
	goto C
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto f
E:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	ai = base.B2i32(e == g&255)
	if e == g&255 {
		goto J
	}
	O = e
K:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(O)
	if e == g&255 {
		goto e
	}
	if e&1 != 0 {
		g = e
		goto D
	}
	goto I
J:
	O = 0
	goto K
b:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am != l1 {
		r = v
		b = h
		goto x
	}
	goto H
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	v = r
	h = u
	goto b
F:
	S = b + 8
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	if o != 0 {
		goto L
	}
	return 0
G:
	if P != 0 {
		v = Q
		h = n
		goto b
	}
	R = n + 8
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ak
	*(*int32)(unsafe.Add(a, uint32(R))) = b
	u = n
	goto g
L:
	if P != 0 {
		v = S
		h = o
		goto b
	}
	T = o + 4
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = al
	*(*int32)(unsafe.Add(a, uint32(T))) = b
	u = o
	goto g
}
func Fn5677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, z, A, B, k, g, l, C, D, n, h, c, i, E, F int32
	var G, W, d, X, H, I, b, o, p, q, r, Y, Z, J, j, s int32
	var e, K, L, N, O, P, t, Q, u, R, S, v, T, f, U, aa int32
	var w, V, ab, ac int32
	_, _ = Z, ac
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 3
	A = l1 >> (uint(z) % 32)
	B = y & A
	k = x + B<<(uint(z)%32)
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		c = k
		i = g
		goto a
	}
	if g == l1 {
		c = k
		i = g
		goto a
	}
	l = A
	C = B
c:
	D = l + C*5 + 1
	n = x + D&y<<3
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == 0 {
		c = n
		i = h
		goto a
	}
	if h != l1 {
		l = int32(uint32(l) >> 5)
		C = D
		goto c
	}
	c = n
	i = h
a:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l2
e:
	V = 0
f:
	return V
g:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = Fn1132(m, ab)
	a = m.M
	return -1
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	F = 4
	*(*int32)(unsafe.Add(a, uint32(c+F))) = l2
	G = l0 + F
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	d = W + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	if 1431655765 < uint32(d) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(d*3) < uint32(X<<1) {
		V = 0
		goto f
	}
i:
	if 50000 < uint32(d) {
		goto j
	}
	H = 2
k:
	I = d << (uint(H) % 32)
	if I < 0 {
		goto g
	}
	b = 8
l:
	if uint32(b) < uint32(I) {
		b = b << 1
		goto l
	}
	o = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 268435455 < uint32(b) {
		goto m
	}
	q = b << 3
	r = Fn2362(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if r != 0 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = Fn1132(m, Y)
	a = m.M
	return -1
j:
	H = 1
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	if q == 0 {
		goto o
	}
	base.MemoryFill(m, r, int32(0), q)
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if J == 0 {
		goto p
	}
	j = p
	s = J
q:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		w = s
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 3
	O = e >> (uint(N) % 32)
	P = L & O
	t = K + P<<(uint(N)%32)
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q == 0 {
		f = t
		goto b
	}
	if Q == e {
		f = t
		goto b
	}
	u = O
	R = P
s:
	S = u + R*5 + 1
	v = K + S&L<<3
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T == 0 {
		f = v
		goto b
	}
	if T != e {
		u = int32(uint32(u) >> 5)
		R = S
		goto s
	}
	f = v
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	U = 4
	aa = *(*int32)(unsafe.Add(a, uint32(j+U)))
	*(*int32)(unsafe.Add(a, uint32(f+U))) = aa
	w = s + -1
r:
	if w != 0 {
		j = j + 8
		s = w
		goto q
	}
p:
	Fn2365(m, p)
	a = m.M
	goto e
}
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, af, I, u, ag, v, j, ah, J, ai, K, aj, ak, al, L int32
	var am, an, d, ao, k, N, ap, O, aq, P, ar, b, Q, as, at, R int32
	var w, au, x, l, av, S, aw, T, ax, ay, az, U, aA, aB, e, n int32
	var y, z, q, A, B, C, r, V, s, t, aC, aD, aE, aF, aG, f int32
	var W, aH, X, o, D, g, aI, aJ, E, Y, Z, h, aa, ab, p, aK int32
	var ac, F, G, aL, ad, H, aM, aN, i int32
	_ = aN
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	I = l1 + 92
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	if af-u < l2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = u + l2
	ag = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	k = ag + u
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l2 == 1 {
		b = N
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	O = ap<<8 | N
	if l2 == 2 {
		b = O
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	P = aq<<16 | O
	if l2 == 3 {
		b = P
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	b = ar<<24 | P
e:
	Q = -1
	if Q < b {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, as, 16790916)
	a = m.M
	i = Q
c:
	m.G0 = c + 16
	return i
k:
	v = c + 12
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if j <= l2^2147483647 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, ah, 17032977)
	a = m.M
	d = -1
a:
	if !(0 <= d) {
		i = -1
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = ao
	goto l
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if J < 0 {
		goto i
	}
	if J <= j {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, ai, 16921336)
	a = m.M
	d = -1
	goto a
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ak != 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, al, 16950429)
	a = m.M
	d = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = K
	if K-j < l2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = j + l2
	aj = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + j
	d = l2
	goto a
p:
	L = Fn5693(m, l0, l1, l2)
	a = m.M
	if !(0 <= L) {
		d = -1
		goto a
	}
	if !(uint32(l2) <= uint32(L)) {
		am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, am, 16950429)
		a = m.M
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	an = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	d = l2
	goto a
m:
	at = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	R = l1 + 92
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if at-w < b {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = w + b
	au = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au + w
r:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1+128)))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if q == 0 {
		s = z
		t = q
		goto f
	}
	if q != z&255 {
		s = z
		t = q
		goto f
	}
	A = y + 1
	B = 16841825
s:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if r == 0 {
		s = C
		t = r
		goto f
	}
	V = 1
	if r == C&255 {
		A = A + V
		B = B + V
		goto s
	}
	s = C
	t = r
f:
	if t-s&255 != 0 {
		goto t
	}
	if -1 < b {
		goto u
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aD, 16907759)
	a = m.M
	g = aC
d:
	E = g
v:
	Y = -1
	if E == 0 {
		i = Y
		goto c
	}
	Z = 8
	h = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ab = h + Z
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	aK = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if p != aK {
		ad = aa
		H = p
		goto w
	}
	ac = int32(uint32(p)>>3) + 6
	if uint32(p^2147483647) < uint32(ac) {
		goto g
	}
	F = ac + p
	if 536870911 < uint32(F) {
		goto g
	}
	G = Fn2364(m, aa, F<<2)
	a = m.M
	if G == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = F
	*(*int32)(unsafe.Add(a, uint32(h+12))) = G
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ad = G
	H = aL
w:
	*(*int32)(unsafe.Add(a, uint32(ab))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(ad+H<<2))) = E
	i = 0
	goto c
q:
	x = c + 12
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if l <= b^2147483647 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, av, 17032977)
	a = m.M
	e = -1
b:
	if 0 <= e {
		goto r
	}
	i = -1
	goto c
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if S < 0 {
		goto j
	}
	if S <= l {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, aw, 16921336)
	a = m.M
	e = -1
	goto b
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ay != 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, az, 16950429)
	a = m.M
	e = -1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	T = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = T
	if T-l < b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l + b
	ax = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + l
	e = b
	goto b
z:
	U = Fn5693(m, l0, l1, b)
	a = m.M
	if !(0 <= U) {
		e = -1
		goto b
	}
	if !(uint32(b) <= uint32(U)) {
		aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4116(m, aA, 16950429)
		a = m.M
		e = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b
	aB = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	e = b
	goto b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	aJ = Fn3079(m, n, b, y, aI)
	a = m.M
	E = aJ
	goto v
u:
	if n == 0 {
		goto A
	}
	if b == 1 {
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		g = aE*24 + 20268852
		goto d
	}
A:
	if b == 0 {
		g = 20268832
		goto d
	}
	if !(uint32(b) < 2147483631) {
		aF = 0
		aG = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, aG, 16928966)
		a = m.M
		g = aF
		goto d
	}
	f = Fn2372(m, b+17)
	a = m.M
	if f == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = W + 1
C:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b+16))) = uint8(aH)
	o = f
D:
	if n == 0 {
		D = o
		goto h
	}
	if b == 0 {
		D = o
		goto h
	}
	base.MemoryCopy(m, o+16, n, b)
	g = o
	goto d
h:
	g = D
	goto d
B:
	X = Fn4137(m)
	a = m.M
	if X != 0 {
		o = X
		goto D
	}
	D = 0
	goto h
g:
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = Fn1132(m, aM)
	a = m.M
	i = Y
	goto c
}
func Fn6040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, ag, b, ah, ai, aj, ak, t, u, al, d, v, am, an, ao, D int32
	var E, g, ap, F, G, aq, H, ar, I, J, as, K, L, N, at, j int32
	var O, P, Q, k, l, w, n, R, e, S, o, p, au, av, aw, ax int32
	var ay, az, aA, q, r, T, aB, aC, U, x, V, f, W, aD, X, s int32
	var Y, h, Z, y, aE, aF, aG, aa, ab, aH, z, A, ac, ad, aI, aJ int32
	var aK, aL, B, aM, C, ae, af, c int32
	_, _ = ak, as
	i = l2
	ag = m.G0
	b = ag - 288
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ah == i {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = Fn4103(m, aj, 16957117, b)
	a = m.M
	c = ai
a:
	m.G0 = b + 288
	return c
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&8 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aL == 256 {
		c = n
		goto a
	}
l:
	B = 0
	aM = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4116(m, aM, 16928849)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		c = B
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	if af != 0 {
		c = B
		goto a
	}
	Fn2144(m, C)
	a = m.M
	c = B
	goto a
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	c = aI
	goto a
b:
	c = 0
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = b + 284
	al = m.G0
	d = al - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if v == 20193232 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if am&536870912 != 0 {
		goto c
	}
	an = Fn2627(m, v, 20193232)
	a = m.M
	if an != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
f:
	m.G0 = d + 16
	if w < 0 {
		c = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if n != 0 {
		goto k
	}
	base.MemoryFill(m, b+16, int32(255), int32(256))
	R = i & 3
	e = 0
n:
	S = 16
	o = b + S
	p = l1 + e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p+S))))
	*(*uint8)(unsafe.Add(a, uint32(o+au))) = uint8(e)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p+17))))
	aw = e + 1
	*(*uint8)(unsafe.Add(a, uint32(o+av))) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p+18))))
	ay = e + 2
	*(*uint8)(unsafe.Add(a, uint32(o+ax))) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p+19))))
	aA = e + 3
	*(*uint8)(unsafe.Add(a, uint32(o+az))) = uint8(aA)
	q = e + 4
	if i&124 != q {
		e = q
		goto n
	}
	if R == 0 {
		goto o
	}
	r = 0
p:
	T = 16
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q+r+T))))
	aC = q + r
	*(*uint8)(unsafe.Add(a, uint32(b+T+aB))) = uint8(aC)
	U = r + 1
	if R != U {
		r = U
		goto p
	}
o:
	if l3 <= -1 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b+16+l3))) = uint8(i)
q:
	x = b + 16
	V = 256
	if x != 0 {
	}
	f = Fn2372(m, 273)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = W + 1
s:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = V
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(f+272))) = uint8(aD)
	s = f
t:
	if x == 0 {
		Y = s
		goto g
	}
	base.MemoryCopy(m, s+16, x, V)
	h = s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h
	if h == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aE&32 != 0 {
		goto v
	}
	if y == 20193232 {
		goto w
	}
	aF = Fn2627(m, y, 20193232)
	a = m.M
	if aF == 0 {
		goto x
	}
w:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aG, 16792923)
	a = m.M
	z = -1
h:
	if -1 < z {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	if ad != 0 {
		goto b
	}
	Fn2144(m, A)
	a = m.M
	goto b
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ao != 20225472 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if D != -1 {
		N = D
		goto i
	}
y:
	E = Fn2165(m, l1)
	a = m.M
	if E != -1 {
		N = E
		goto i
	}
	g = Fn4125(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g+4)))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if ap == F {
		goto z
	}
	Fn4105(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto f
i:
	at = Fn1781(m, t, l1, N, d+12)
	a = m.M
	if at != -3 {
		goto A
	}
	k = 0
	l = -1
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	w = l
	goto f
z:
	G = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if G != 20193232 {
		goto B
	}
	I = 17036955
	J = F
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	as = Fn4103(m, J, I, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
B:
	aq = Fn2627(m, G, 20193232)
	a = m.M
	if aq != 0 {
		goto D
	}
	H = 17036996
E:
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	I = H
	J = ar
	goto C
D:
	H = 17036955
	goto E
A:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		O = 0
		k = O
		l = O
		goto e
	}
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		k = j
		l = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	k = j
	l = P
	goto e
g:
	h = Y
	goto u
r:
	X = Fn4137(m)
	a = m.M
	if X != 0 {
		s = X
		goto t
	}
	Y = 0
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
F:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
G:
	aH = Fn1792(m, Z, l1, h)
	a = m.M
	z = aH
	goto h
x:
	Fn4147(m, 16960634, 2799)
	a = m.M
	z = -1
	goto h
}
func Fn6259(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, t, B, aV, e, f, N, O, aW, P, Q, R, S, T, U, V int32
	var aX, W, n, k, aY, u, v, aZ, a0, X, g, Y, Z, aa, ab, ac int32
	var C, ad, a1, ae, a2, d, a3, w, x, a4, a5, af, h, ag, ah, ai int32
	var aj, ak, D, al, a6, am, a7, b, y, z, a8, an, a9, E, ba, p int32
	var q, bb, ao, ap, c, bc, o, aq, bd, F, be, bf, bg, G, ar, as int32
	var bh, r, H, at, au, A, av, aw, ax, bi, bj, ay, bk, i, az, aA int32
	var I, bl, bm, bn, aB, aC, bo, J, aD, aE, aF, aG, aH, s, bp, aI int32
	var aJ, bq, aK, aL, aM, K, aN, br, aO, aP, aQ, aR, aS, L, aT, aU int32
	var j int32
	l = 0
	t = -1
	B = 16810022
	aV = Fn12692(m, B, 46)
	a = m.M
	e = Fn2094(m, B)
	a = m.M
	if e == l {
		n = l
		goto c
	}
	f = Fn3052(m, B)
	a = m.M
	if f != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		n = l
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		n = l
		goto c
	}
	Fn2144(m, e)
	a = m.M
	k = 0
i:
	if k == 0 {
		j = t
		goto b
	}
	aY = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	if v == aY {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47]))) = a0 + -1
	Fn2197(m, v)
	a = m.M
	g = v
t:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = g + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = C
	ad = g + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | a1&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = Y
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = Y
	ae = Z + 3824
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	d = g
u:
	if d == 0 {
		j = t
		goto b
	}
	a3 = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	if x == a3 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47]))) = a5 + -1
	Fn2197(m, x)
	a = m.M
	h = x
w:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3836)))
	aj = ai + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	D = h + -8
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	al = h + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | a6&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = ag
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ag
	am = ah + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	b = h
x:
	if b == 0 {
		goto a
	}
	y = 17603660
	z = 1
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	an = z + -1
	if 43 < uint32(an) {
		E = 0
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[57])))
	E = a9
z:
	if E != 0 {
		p = E
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	p = ba
A:
	q = Fn3052(m, p)
	a = m.M
	bb = Fn4654(m, k, a8, q)
	a = m.M
	if q == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	if bb < 0 {
		goto a
	}
	c = Fn1648(m, z)
	a = m.M
	if c == 0 {
		goto a
	}
	bc = m.G0
	o = bc - 16
	m.G0 = o
	aq = Fn3052(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aq
	if aq != 0 {
		goto B
	}
	A = -1
e:
	m.G0 = o + 16
	if -1 < A {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		goto j
	}
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	if b == 0 {
		j = t
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		j = t
		goto b
	}
	L = -1
	aT = aS + L
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		j = L
		goto b
	}
	aU = L
D:
	Fn2144(m, b)
	a = m.M
	return aU
b:
	return j
c:
	k = n
	goto i
r:
	aW = Fn4348(m, f, e)
	a = m.M
	if -1 < aW {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		n = l
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		n = l
		goto c
	}
	Fn2144(m, f)
	a = m.M
	k = 0
	goto i
E:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	V = 0
	aX = Fn4655(m, l0, aV+1, e)
	a = m.M
	if aX < V {
		goto F
	}
	W = e
G:
	n = W
	goto c
F:
	W = V
	goto G
s:
	X = Fn4220(m, 20190240)
	a = m.M
	if X != 0 {
		g = X
		goto t
	}
	Fn1777(m, 20193444)
	a = m.M
	d = 0
	goto u
v:
	af = Fn4220(m, 20190240)
	a = m.M
	if af != 0 {
		h = af
		goto w
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto x
H:
	s = Fn3052(m, 17006032)
	a = m.M
	bp = Fn4654(m, k, 16966913, s)
	a = m.M
	if s == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	if bp < 0 {
		goto a
	}
	bq = Fn4654(m, k, 16845481, d)
	a = m.M
	if d == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	if -1 < bq {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		j = -1
		goto b
	}
	K = -1
	aN = aM + K
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN == 0 {
		aU = K
		goto D
	}
	j = K
	goto b
J:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if bl&32 != 0 {
		goto K
	}
	if I == 20193232 {
		goto L
	}
	bm = Fn2627(m, I, 20193232)
	a = m.M
	if bm == 0 {
		goto M
	}
L:
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bn, 16792923)
	a = m.M
	J = -1
n:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto o
	}
	Fn2144(m, i)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	if J < 0 {
		goto a
	}
	aH = z + 1
	if aH != 45 {
		y = y + 8
		z = aH
		goto y
	}
	goto H
j:
	Fn2144(m, c)
	a = m.M
	goto a
C:
	ax = Fn12685(m, p)
	a = m.M
	if -1 < ax {
		goto N
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bj, 16900328)
	a = m.M
	i = bi
O:
	if i != 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto a
	}
	goto j
B:
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn3054(m, bd, o+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if be&32 != 0 {
		goto P
	}
	if F == 20193232 {
		goto Q
	}
	bf = Fn2627(m, F, 20193232)
	a = m.M
	if bf == 0 {
		goto R
	}
Q:
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bg, 16792923)
	a = m.M
	r = -1
q:
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		A = r
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	if au != 0 {
		A = r
		goto e
	}
	Fn2144(m, H)
	a = m.M
	A = r
	goto e
P:
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
S:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
T:
	bh = Fn1792(m, d, G, c)
	a = m.M
	r = bh
	goto q
R:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto q
N:
	ay = 0
	bk = Fn3050(m, p, ax, 1, ay, ay)
	a = m.M
	i = bk
	goto O
K:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
U:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
V:
	bo = Fn1792(m, b, c, i)
	a = m.M
	J = bo
	goto n
M:
	Fn4147(m, 16960634, 2799)
	a = m.M
	J = -1
	goto n
I:
	br = Fn4654(m, k, 16845356, b)
	a = m.M
	if b == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	j = br >> 31
	goto b
}
func Fn6305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, b, X, a3, a4, a5, n, a6, Y, a7, o, Z, a8, a9, ba, bb int32
	var bc, bd, aa, p, be, bf, B, q, ab, ac, ad, ae, C, af, bg, ag int32
	var bh, ah, h, D, bi, bj, bk, bl, E, r, ai, aj, k, bm, d, bn int32
	var s, F, bo, bp, ak, al, bq, br, G, am, an, j, ao, ap, aq, bs int32
	var ar, t, bt, u, as, at, au, f, g, bu, H, c, av, aw, ax, ay int32
	var bv, bw, I, az, bx, l, by, aA, aB, J, e, v, aC, aD, w, K int32
	var x, L, N, aE, aF, aG, O, aH, bz, aI, P, Q, bA, bB, bC, bD int32
	var aJ, y, bE, bF, i, bG, aK, aL, R, aM, z, aN, aO, S, aP, T int32
	var aQ, aR, aS, A, aT, bH, aU, bI, U, aV, bJ, V, aW, aX, aY, aZ int32
	var bK, a0, a1, W int32
	_, _, _, _, _, _ = a4, br, by, bD, bG, bJ
	a2 = m.G0
	b = a2 - 48
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if X == 20198044 {
		goto k
	}
	a3 = Fn2627(m, X, 20198044)
	a = m.M
	if a3 != 0 {
		goto k
	}
	a4 = Fn4136(m)
	a = m.M
	n = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(n+52)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 40
	Y = 16
	a7 = m.G0
	o = a7 - Y
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + Y
	Z = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if a9&Z != 0 {
		goto v
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bb, 16924329)
	a = m.M
	aa = ba
w:
	m.G0 = o + 16
	if aa == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto x
	}
	if p == 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if bf&32 != 0 {
		goto z
	}
y:
	Fn4147(m, 16960634, 4552)
	a = m.M
	h = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto a
	}
	if l2 == 0 {
		g = h
		goto c
	}
	if h == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if l2 == 0 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if bi&536870912 != 0 {
		goto C
	}
B:
	if D == 20193232 {
		goto D
	}
	bj = Fn2627(m, D, 20193232)
	a = m.M
	if bj == 0 {
		goto l
	}
D:
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bk, 16792923)
	a = m.M
	E = -1
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if -1 < E {
		g = r
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	W = 0
n:
	m.G0 = b + 48
	return W
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = a5
	goto u
a:
	W = 0
	goto n
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bd = Fn4230(m, l1, l1+16, bc, 16794308, o+12, 0)
	a = m.M
	aa = bd
	goto w
c:
	bu = *(*int32)(unsafe.Add(a, uint32(n+52)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = Fn4220(m, bu)
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H
	aw = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 20198636
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ax + 1
G:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 20198636
	Fn4215(m, c)
	a = m.M
	if g == ay {
		J = c
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bv != 20190240 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bw == 0 {
		J = c
		goto e
	}
H:
	I = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+20))) = I
	if I == 0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		l = I
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c+20)))
	l = bx
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l+12))) = l + 16
	*(*int64)(unsafe.Add(a, uint32(l+4))) = 17179869184
	e = c
K:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
f:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if K == x {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if L != 0 {
		goto L
	}
	N = K
M:
	if N != x {
		goto N
	}
	Q = 1
p:
	if Q != 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	bD = Fn4103(m, bC, 17051574, b)
	a = m.M
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
x:
	if l2 != 0 {
		goto P
	}
	g = 0
	goto c
z:
	B = 0
	q = Fn1844(m, p, B)
	a = m.M
	if q == B {
		ah = B
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = q + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	af = q + -4
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | bg&3
	ag = ab + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	ah = q
Q:
	h = ah
	goto A
C:
	bl = Fn1825(m, h, l2, 1, 0)
	a = m.M
	E = bl
	goto m
l:
	Fn4147(m, 16960634, 4369)
	a = m.M
	E = -1
	goto m
P:
	k = 0
	bm = m.G0
	d = bm - 16
	m.G0 = d
	bn = Fn1823(m, l2, 16961615, d+12)
	a = m.M
	if bn < k {
		f = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 0 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if F == 20193232 {
		j = s
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if bo&536870912 != 0 {
		j = s
		goto g
	}
	bp = Fn2627(m, F, 20193232)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bp != 0 {
		j = ak
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	al = 0
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = Fn4103(m, bq, 16973229, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		f = al
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	if an == 0 {
		au = G
		goto q
	}
	f = al
b:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto a
	}
	g = f
	goto c
q:
	Fn2144(m, au)
	a = m.M
	f = 0
	goto b
h:
	if t == 0 {
		f = k
		goto b
	}
	bt = Fn1840(m, t, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bt <= -1 {
		goto S
	}
	f = u
	goto b
R:
	ar = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	t = ar
	goto h
g:
	ao = Fn1847(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		t = ao
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto T
	}
	Fn2144(m, j)
	a = m.M
T:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = bs
	goto h
S:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		f = k
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		f = k
		goto b
	}
	au = u
	goto q
e:
	e = J
	goto K
d:
	J = 0
	goto e
I:
	by = Fn4137(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
o:
	aJ = w + 20
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if y == 0 {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aL = bE
	R = y
	aM = bF
V:
	z = aM + 1
	if z <= aL {
		goto r
	}
	aN = 3
	if z < 9 {
		goto W
	}
	aO = 6
X:
	S = z>>(uint(aN)%32) + z + aO
	if 536870911 < uint32(S) {
		goto s
	}
	aP = 1
	if uint32(aP) < uint32(S) {
		goto Y
	}
	T = aP
Z:
	aQ = T << 2
	aR = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if aR == R+16 {
		goto aa
	}
	aS = Fn2364(m, aR, aQ)
	a = m.M
	if aS != 0 {
		U = aS
		goto i
	}
s:
	bJ = Fn4137(m)
	a = m.M
	V = -1
t:
	if V < 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + 1
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(w+20)))
	aY = aX + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ + 1
	bK = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(bK+aZ<<2))) = e
	W = e
	goto n
j:
	Q = P
	goto p
L:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aG < 1 {
		P = aF
		goto j
	}
	O = L + 16
	aH = aG
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if bz == x {
		goto ad
	}
	aI = aH + -1
	if aI == 0 {
		P = aF
		goto j
	}
	O = O + 4
	aH = aI
	goto ac
ae:
	P = base.B2i32(x == 20217688)
	goto j
N:
	aE = *(*int32)(unsafe.Add(a, uint32(N+128)))
	if aE != 0 {
		N = aE
		goto M
	}
	goto ae
ad:
	Q = 1
	goto p
U:
	i = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	if i == 0 {
		bG = Fn4137(m)
		a = m.M
		V = -1
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+12))) = i + 16
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aK
	aL = aK
	R = i
	aM = 0
	goto V
r:
	V = 0
	goto t
W:
	aO = aN
	goto X
Y:
	T = S
	goto Z
i:
	aV = *(*int32)(unsafe.Add(a, uint32(w+20)))
	*(*int32)(unsafe.Add(a, uint32(aV+12))) = U
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = T
	goto r
aa:
	A = Fn2362(m, aQ)
	a = m.M
	if A == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bH = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = bH << 2
	if aU == 0 {
		U = A
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	base.MemoryCopy(m, A, bI, aU)
	U = A
	goto i
}
func Fn6393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, a4, h, a5, U, a6, V, i, a7, W, a8, a9, ba, bb, bc, bd int32
	var q, be, r, bf, X, s, bg, F, b, Y, Z, aa, ab, G, ac, ad int32
	var ae, H, af, ag, bh, j, ah, c, bi, t, bj, u, bk, ai, v, bl int32
	var I, d, aj, ak, al, am, J, an, ao, ap, K, aq, ar, bm, k, as int32
	var l, w, at, au, av, aw, ax, ay, bn, bo, x, bp, y, bq, az, z int32
	var br, L, e, aA, aB, aC, aD, N, aE, aF, aG, O, aH, aI, bs, n int32
	var aJ, f, bt, A, bu, B, bv, aK, C, bw, P, g, aL, aM, aN, aO int32
	var Q, aP, aQ, aR, R, aS, aT, bx, o, aU, p, by, aV, D, aW, aX int32
	var aY, aZ, a0, a1, E, a2, a3, S int32
	T = 0
	a4 = m.G0
	h = a4 - 16
	m.G0 = h
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if U == T {
		V = T
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = a6
p:
	if V != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	W = 60
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+W)))
	if a7 != a9 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if ba == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+72)))
	if bb != 0 {
		goto s
	}
r:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i+77))))
	if bc == 0 {
		goto a
	}
s:
	if l1&3 == 0 {
		b = l1
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bd != 0 {
		goto t
	}
	ah = l1 - l1
u:
	c = Fn3050(m, l1, ah, 0, 16798100, 0)
	a = m.M
	if c == 0 {
		goto a
	}
	if l2&3 == 0 {
		d = l2
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bi != 0 {
		goto v
	}
	as = l2 - l2
w:
	l = Fn3050(m, l2, as, 0, 16798100, 0)
	a = m.M
	if l == 0 {
		E = c
		goto m
	}
	w = Fn6331(m, i, c, l)
	a = m.M
	if w == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto j
	}
	Fn2144(m, w)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto n
	}
	Fn2144(m, l)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		S = c
		goto k
	}
a:
	m.G0 = h + 16
	return
k:
	Fn2144(m, S)
	a = m.M
	goto a
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto a
	}
	S = E
	goto k
q:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bn == 0 {
		goto a
	}
	if l1&3 == 0 {
		e = l1
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bo != 0 {
		goto x
	}
	aJ = l1 - l1
y:
	f = Fn3050(m, l1, aJ, 0, 16798100, 0)
	a = m.M
	if f == 0 {
		goto a
	}
	if l2&3 == 0 {
		g = l2
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bt != 0 {
		goto z
	}
	aU = l2 - l2
A:
	p = Fn3050(m, l2, aU, 0, 16798100, 0)
	a = m.M
	if p == 0 {
		E = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	by = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aV = 0
	D = Fn859(m, by, h+8, 2, aV)
	a = m.M
	if D == aV {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto l
	}
	Fn2144(m, D)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto o
	}
	Fn2144(m, p)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 == 0 {
		S = f
		goto k
	}
	goto a
f:
	ah = j - l1
	goto u
b:
	Y = b + -5
	Z = b + -4
B:
	aa = 4
	ab = Y + aa
	G = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = G
		goto B
	}
	ae = ab
	H = G
C:
	af = 1
	ag = ae + af
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bh != 0 {
		ae = ag
		H = H + af
		goto C
	}
	j = ag
	goto f
t:
	q = l1 + 1
	if q&3 == 0 {
		b = q
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if be == 0 {
		j = q
		goto f
	}
	r = l1 + 2
	if r&3 == 0 {
		b = r
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bf == 0 {
		j = r
		goto f
	}
	X = 3
	s = l1 + X
	if s&X == 0 {
		b = s
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bg == 0 {
		j = s
		goto f
	}
	F = l1 + 4
	if F&3 != 0 {
		j = F
		goto f
	}
	b = F
	goto b
g:
	as = k - l2
	goto w
c:
	aj = d + -5
	ak = d + -4
D:
	al = 4
	am = aj + al
	J = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = J
		goto D
	}
	ap = am
	K = J
E:
	aq = 1
	ar = ap + aq
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bm != 0 {
		ap = ar
		K = K + aq
		goto E
	}
	k = ar
	goto g
v:
	t = l2 + 1
	if t&3 == 0 {
		d = t
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bj == 0 {
		k = t
		goto g
	}
	u = l2 + 2
	if u&3 == 0 {
		d = u
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bk == 0 {
		k = u
		goto g
	}
	ai = 3
	v = l2 + ai
	if v&ai == 0 {
		d = v
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bl == 0 {
		k = v
		goto g
	}
	I = l2 + 4
	if I&3 != 0 {
		k = I
		goto g
	}
	d = I
	goto c
h:
	aJ = n - l1
	goto y
d:
	aA = e + -5
	aB = e + -4
F:
	aC = 4
	aD = aA + aC
	N = aB + aC
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = N
		goto F
	}
	aG = aD
	O = N
G:
	aH = 1
	aI = aG + aH
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bs != 0 {
		aG = aI
		O = O + aH
		goto G
	}
	n = aI
	goto h
x:
	x = l1 + 1
	if x&3 == 0 {
		e = x
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bp == 0 {
		n = x
		goto h
	}
	y = l1 + 2
	if y&3 == 0 {
		e = y
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq == 0 {
		n = y
		goto h
	}
	az = 3
	z = l1 + az
	if z&az == 0 {
		e = z
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if br == 0 {
		n = z
		goto h
	}
	L = l1 + 4
	if L&3 != 0 {
		n = L
		goto h
	}
	e = L
	goto d
i:
	aU = o - l2
	goto A
e:
	aL = g + -5
	aM = g + -4
H:
	aN = 4
	aO = aL + aN
	Q = aM + aN
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	aQ = -2139062144
	if (16843008-aP|aP)&aQ == aQ {
		aL = aO
		aM = Q
		goto H
	}
	aR = aO
	R = Q
I:
	aS = 1
	aT = aR + aS
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bx != 0 {
		aR = aT
		R = R + aS
		goto I
	}
	o = aT
	goto i
z:
	A = l2 + 1
	if A&3 == 0 {
		g = A
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bu == 0 {
		o = A
		goto i
	}
	B = l2 + 2
	if B&3 == 0 {
		g = B
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bv == 0 {
		o = B
		goto i
	}
	aK = 3
	C = l2 + aK
	if C&aK == 0 {
		g = C
		goto e
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bw == 0 {
		o = C
		goto i
	}
	P = l2 + 4
	if P&3 != 0 {
		o = P
		goto i
	}
	g = P
	goto e
}
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, X, d, Y, o, Z, p, b, q, r, s, t, u, c, v, w int32
	var x, y, z, A, B, e, C, D, aa, E, k, ab, g, F, G, ac int32
	var ad, ae, h, af, i, H, I, J, f, ag, K, L, j, N, O, P int32
	var Q, R, S, T, U, V, W, l int32
	n = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if o == n {
		p = n
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = Z
l:
	if p != 0 {
		goto a
	}
	b = Fn6404(m, l0, l1)
	a = m.M
	if b == 0 {
		goto a
	}
	if l2 == 0 {
		goto m
	}
	q = Fn6404(m, l0, l2)
	a = m.M
	if q != 0 {
		c = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		l = b
		goto d
	}
a:
	m.G0 = d + 16
	return
d:
	Fn2144(m, l)
	a = m.M
	goto a
c:
	if l3 == 0 {
		goto n
	}
	v = Fn6404(m, l0, l3)
	a = m.M
	if v != 0 {
		e = v
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		l = c
		goto d
	}
	goto a
m:
	t = 20198636
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < u {
		c = t
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = u + 1
	c = t
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if C == 0 {
		goto o
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	aa = m.G0
	E = 16
	k = aa - E
	m.G0 = k
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	g = Fn875(m, ab, D, C, d)
	a = m.M
	m.G0 = k + E
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	l = c
	goto d
n:
	A = 20198636
	B = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < B {
		e = A
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = B + 1
	e = A
	goto e
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+48)))
	ae = m.G0
	h = ae - 16
	m.G0 = h
	af = Fn2158(m, l0, ad, h+12)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	m.G0 = h + 16
	if af < 1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	f = Fn3052(m, 17004873)
	a = m.M
	if f != 0 {
		goto p
	}
q:
	goto b
p:
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	if J != 0 {
		goto r
	}
	K = ag
s:
	L = 0
	j = Fn3416(m, f, K, 1, L, L)
	a = m.M
	if j != 0 {
		goto t
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	goto q
t:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
	goto g
r:
	K = J
	goto s
}
func Fn6421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, b, g, x, y, z, c, A, B, C, D, E, F, G, e, o int32
	var H, I, p, J, q, K, L, h, i, r, j, s, N, t, f, O int32
	var P, Q, R, k, S, T, U, V, W, X, Y, Z, aa, u, ab, ac int32
	var v, l, w, d int32
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= n {
		goto c
	}
	b = l7
	g = n
g:
	switch l2 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3+g<<2)))
	c = z
d:
	if 127 < uint32(c) {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 0 {
		e = b
		goto e
	}
	if 2 <= b {
		goto k
	}
	return -1
a:
	return d
c:
	d = 0
	goto a
i:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l3+g<<1))))
	c = y
	goto d
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	c = x
	goto d
b:
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w < l5 {
		b = l
		g = w
		goto g
	}
	goto c
f:
	l = v + -2
	goto b
j:
	h = 1
	if 65535 < uint32(c) {
		d = h
		goto a
	}
	i = int32(uint32(c)>>5) & 134217720
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	if r == 0 {
		d = h
		goto a
	}
	j = c & 255
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[59]))))
	if uint32(j) < uint32(s) {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))))
	if uint32(N) < uint32(j) {
		d = h
		goto a
	}
	t = 1
	f = int32(*(*int16)(unsafe.Add(a, uint32(r+(j-s)<<(uint(t)%32)))))
	if f < 0 {
		d = t
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O != 0 {
		goto l
	}
	if 4 <= b {
		goto m
	}
	return -1
e:
	o = -1
	if e < 1 {
		d = o
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(c)
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = I + p
	J = *(*int32)(unsafe.Add(a, uint32(l6)))
	q = J + p
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	if c == 126 {
		goto n
	}
	l = e + -1
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l6)))
	C = 126
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	E = 125
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = F + 2
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	e = b + -2
	goto e
n:
	if e == 1 {
		d = o
		goto a
	}
	K = 126
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = L + 1
	v = e
	goto f
l:
	if 2 <= b {
		goto o
	}
	return -1
m:
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Q = 126
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l6)))
	k = 1
	S = 123
	*(*uint8)(unsafe.Add(a, uint32(R+k))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	U = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(V+3))) = uint8(f)
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = W + k
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = X + 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	l = b + -4
	goto b
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l6)))
	Z = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+u))) = uint8(f)
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab + u
	ac = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ac + 2
	v = b
	goto f
}
func Fn6466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, H, I, J, o, p, d, K, q, e, r, f, s, L int32
	var t, N, g, u, h, v, O, w, P, x, i, y, j, z, Q, A int32
	var k, R, S, l, B, n, C, T, D, E, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch c + -33 {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto a
	case 13:
		goto g
	case 14:
		goto h
	default:
	}
	switch c + -116 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto a
	case 10:
		goto j
	default:
	}
	if c != 79 {
		goto a
	}
	o = 65535
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if p == 84 {
		b = o
		goto b
	}
	if p == 126 {
		b = o
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	K = *(*int32)(unsafe.Add(a, uint32(d+28)))
	q = c << 3
	e = K + q
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if uint32(f) < uint32(s) {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if uint32(L) < uint32(f) {
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r+(f-s)<<1))))
	if t != 65534 {
		b = t
		goto b
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(d+40)))
	g = N + q
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if uint32(h) < uint32(v) {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if uint32(O) < uint32(h) {
		goto e
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(u+(h-v)<<1))))
	if w != 65534 {
		b = w
		goto b
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(d+52)))
	x = c << 3
	i = P + x
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if uint32(j) < uint32(z) {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if uint32(Q) < uint32(j) {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y+(j-z)<<1))))
	if A == 65534 {
		goto c
	}
	return A | 131072
b:
	return b
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if J != 64 {
		goto a
	}
	return 65340
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 5 <= uint32((I+-122)&255) {
		goto a
	}
	return 65535
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if H != 39 {
		goto a
	}
	return 65535
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if G != 126 {
		goto a
	}
	return 65535
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if F != 33 {
		goto a
	}
	return 65535
c:
	k = 65535
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	l = S + x
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B == R {
		b = k
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if uint32(n) < uint32(C) {
		b = k
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if uint32(T) < uint32(n) {
		b = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(B+(n-C)<<2)))
	if D == 65534 {
		goto k
	}
	E = D
l:
	b = E
	goto b
k:
	E = 65535
	goto l
}
func Fn6483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var l, c, e, u, v, w, b, x, n, f, o, g, p, y, d, z int32
	var A, B, C, D, E, F, G, q, H, I, J, K, L, r, s, N int32
	var t, O, P, Q, h, i, R, j, S, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= l {
		goto e
	}
	c = l7
	e = l
i:
	switch l2 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3+e<<2)))
	b = w
f:
	if 127 < uint32(b) {
		goto l
	}
	if 1 <= c {
		goto m
	}
	return -1
a:
	return k
e:
	k = 0
	goto a
k:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))))
	b = v
	goto f
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	b = u
	goto f
b:
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = R + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = S + i
	if j < l5 {
		c = c + h
		e = j
		goto i
	}
	goto e
c:
	h = -1
	i = 1
	goto b
l:
	n = 1
	if 65535 < uint32(b) {
		k = n
		goto a
	}
	f = int32(uint32(b)>>5) & 134217720
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	if o == 0 {
		goto d
	}
	g = b & 255
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))))
	if uint32(g) < uint32(p) {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))))
	if uint32(y) < uint32(g) {
		goto d
	}
	d = int32(*(*int16)(unsafe.Add(a, uint32(o+(g-p)<<1))))
	if d != -1 {
		goto n
	}
d:
	if 62 < uint32(b+-65377) {
		goto o
	}
	if 2 <= c {
		goto p
	}
	return -1
m:
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(b)
	goto c
g:
	h = -2
	i = 2
	goto b
h:
	if 2 <= c {
		goto q
	}
	return -1
n:
	q = int32(uint32(d&65280) >> 8)
	if -1 < d {
		r = d
		s = q
		goto h
	}
	if 3 <= c {
		goto r
	}
	return -1
o:
	if b != 65340 {
		goto s
	}
	r = 64
	s = 33
	goto h
p:
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = 142
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l6)))
	C = b + 64
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(C)
	goto g
s:
	if b == 8254 {
		goto t
	}
	if b != 165 {
		k = n
		goto a
	}
	if 1 <= c {
		goto u
	}
	return -1
t:
	if 1 <= c {
		goto v
	}
	return -1
u:
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	E = 92
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	goto c
v:
	F = *(*int32)(unsafe.Add(a, uint32(l6)))
	G = 126
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	goto c
r:
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	I = 143
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(q)
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	L = d | 128
	*(*uint8)(unsafe.Add(a, uint32(K+2))) = uint8(L)
	h = -3
	i = 3
	goto b
q:
	N = *(*int32)(unsafe.Add(a, uint32(l6)))
	t = 128
	O = s | t
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Q = r | t
	*(*uint8)(unsafe.Add(a, uint32(P+1))) = uint8(Q)
	goto g
}
func Fn6555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, au, Q, c, av, g, R, aw, ax, ay, az, aA, aB, S, aC, b int32
	var d, T, aD, h, aE, y, aF, U, V, z, W, X, aG, A, aH, Y int32
	var aI, aJ, aK, aL, i, Z, aM, aN, aO, aa, aP, aQ, aR, ab, aS, B int32
	var ac, ad, ae, e, C, j, D, E, F, k, af, l, n, G, o, H int32
	var I, J, p, ag, q, r, K, s, L, N, O, t, ah, u, v, w int32
	var ai, aT, aU, aj, aV, P, ak, al, aW, am, an, ao, ap, aq, ar, as int32
	var at, f int32
	_, _ = aL, aN
	x = 0
	au = m.G0
	Q = 16
	c = au - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	av = m.G0
	g = av - Q
	m.G0 = g
	if l1 == x {
		goto b
	}
	R = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&R == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if az&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4235(m, l1+16, aA, l2, 0, 16865532, 20461304, g+12)
	a = m.M
	S = aB
o:
	m.G0 = g + 16
	if S == 0 {
		f = x
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto p
	}
	f = 0
a:
	m.G0 = c + 16
	return f
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	S = 0
	goto o
p:
	d = Fn2166(m, l0, 16960379)
	a = m.M
	if d == 0 {
		goto c
	}
	T = 20460100
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aE&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if y == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aF == T {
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if aG&2 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(X+448)))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if aH == T {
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
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = Fn4103(m, aK, 16923199, h)
	a = m.M
	i = aJ
i:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 20198044 {
		goto k
	}
	aM = Fn2627(m, Z, 20198044)
	a = m.M
	if aM != 0 {
		goto k
	}
	aN = Fn4136(m)
	a = m.M
	aa = 0
s:
	aP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if aP == aQ {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aR, 16917665)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	if d != 0 {
		goto u
	}
	f = 0
	goto a
m:
	Fn2144(m, d)
	a = m.M
	f = at
	goto a
k:
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aa = aO
	goto s
t:
	ab = 8
	aS = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = aS
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
v:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+28))) = B
	ae = 1
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == ad {
		w = ae
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j == 0 {
		l = C
		n = j
		goto e
	}
	if j != C&255 {
		l = C
		n = j
		goto e
	}
	D = e + 1
	E = 16798101
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if k == 0 {
		l = F
		n = k
		goto e
	}
	af = 1
	if k == F&255 {
		D = D + af
		E = E + af
		goto w
	}
	l = F
	n = k
e:
	if n-l&255 == 0 {
		w = ae
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == 0 {
		q = G
		r = o
		goto f
	}
	if o != G&255 {
		q = G
		r = o
		goto f
	}
	H = e + 1
	I = 16916141
x:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p == 0 {
		q = J
		r = p
		goto f
	}
	ag = 1
	if p == J&255 {
		H = H + ag
		I = I + ag
		goto x
	}
	q = J
	r = p
f:
	if r-q&255 != 0 {
		goto y
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if al == 0 {
		goto A
	}
	aW = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b+12, ak)
	a = m.M
	if aW != 0 {
		goto c
	}
A:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		f = b
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an == 0 {
		at = b
		goto m
	}
	f = b
	goto a
B:
	ai = Fn12685(m, e)
	a = m.M
	if -1 < ai {
		goto C
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aU, 16900328)
	a = m.M
	P = aT
D:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = P
	if P == 0 {
		goto c
	}
	goto z
y:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 0 {
		u = K
		v = s
		goto g
	}
	if s != K&255 {
		u = K
		v = s
		goto g
	}
	L = e + 1
	N = 16936859
E:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if t == 0 {
		u = O
		v = t
		goto g
	}
	ah = 1
	if t == O&255 {
		L = L + ah
		N = N + ah
		goto E
	}
	u = O
	v = t
g:
	if v-u&255 != 0 {
		goto B
	}
	w = 3
	goto d
C:
	aj = 0
	aV = Fn3050(m, e, ai, 1, aj, aj)
	a = m.M
	P = aV
	goto D
u:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		f = 0
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 0
	if ar != 0 {
		f = as
		goto a
	}
	at = as
	goto m
}
func Fn6572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, i, O, b, P, Q, R, c, S, T, U, v, V, w, W, X int32
	var Y, g, l, x, Z, aa, ab, y, ac, ad, ae, z, af, A, ag, e int32
	var ah, f, n, B, o, p, C, D, E, q, F, ai, G, r, s, aj int32
	var H, ak, al, am, I, an, j, t, ao, ap, k, aq, J, h, K, d int32
	var L, ar, u float64
	_, _ = V, Y
	N = m.G0
	i = N - 16
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto e
	}
	O = Fn4245(m, 16959656, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto e
	}
	d = 0
a:
	m.G0 = i + 16
	return d
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto h
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if b != 20198636 {
		goto i
	}
	v = 16920033
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(c))) = 16959656
	V = Fn4103(m, S, 16847981, c)
	a = m.M
	m.G0 = c + 16
	d = 0
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if w == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = Fn4103(m, X, 16941924, i)
	a = m.M
	d = W
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	v = U
	goto j
k:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	l = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if l == 0 {
		goto n
	}
	if g&64 != 0 {
		goto o
	}
	z = 28
p:
	A = b + z
q:
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	e = ag
b:
	if l2 < 2 {
		f = 0
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = ah
r:
	if l0 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20198044 {
		goto c
	}
	B = 20198044
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto s
	}
	p = n
t:
	if p != B {
		goto u
	}
	s = 1
f:
	if s != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = m.T0[aj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	if ak == 0 {
		goto v
	}
	L = *(*float64)(unsafe.Add(a, uint32(H+8)))
	if base.F64_ne(L, float64(0)) != 0 {
		u = L
		goto w
	}
c:
	ar = Fn3013(m, e)
	a = m.M
	u = ar
w:
	if base.F64_ne(u, float64(-1)) != 0 {
		goto x
	}
v:
	if f != 0 {
		goto y
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, am, 16867185)
	a = m.M
	d = al
	goto a
m:
	if l == 0 {
		goto z
	}
	if g&64 != 0 {
		goto A
	}
	y = 28
B:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	e = ac
	goto b
l:
	if l == 0 {
		goto C
	}
	if g&64 != 0 {
		goto D
	}
	x = 28
E:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	e = Z
	goto b
C:
	aa = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	e = ab
	goto b
D:
	x = 20
	goto E
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	e = ae
	goto b
A:
	y = 20
	goto B
n:
	af = *(*int32)(unsafe.Add(a, uint32(b+28)))
	A = af
	goto q
o:
	z = 20
	goto p
x:
	an = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if t == an {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = ap + -1
	h = t
g:
	Fn2197(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = u
	K = h
G:
	d = K
	goto a
d:
	s = r
	goto f
s:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if E < 1 {
		r = D
		goto d
	}
	q = o + 16
	F = E
H:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == B {
		goto I
	}
	G = F + -1
	if G == 0 {
		r = D
		goto d
	}
	q = q + 4
	F = G
	goto H
J:
	r = 0
	goto d
u:
	C = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if C != 0 {
		p = C
		goto t
	}
	goto J
I:
	s = 1
	goto f
y:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
	d = f
	goto a
F:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		aq = Fn4137(m)
		a = m.M
		K = aq
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20182860
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < J {
		h = k
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = J + 1
	h = k
	goto g
}
func Fn6809(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, l, n, o, d, p, q, r, e, s, t, u, f, v, w int32
	var x, g, y, z, A, h, B, C, D, i, E, F, G, j, H, I int32
	var J, k, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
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
	o = b + 4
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
	r = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	u = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = w
			if w != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	x = b + 20
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	A = b + 24
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = C
			if C != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	D = b + 28
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = F
			if F != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	G = b + 32
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = I
			if I != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	J = b + 36
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = L
			if L != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, t, S, T, h, u, v, l, r, U, V, w, e int32
	var W, x, X, y, Y, Z, aa, z, A, B, ab, C, ac, n, ad, ae int32
	var af, ag, i, ah, D, E, F, ai, aj, ak, al, j, G, H, am, I int32
	var f, d, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax, J, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, K, aJ, aK, o, aL, aM int32
	var aN, aO, aP, k, g, aQ, p, L, N, q, O, P int32
	var aR, aS, aT, aU, aV, aW, aX int64
	_, _, _, _, _, _ = ab, ao, at, ax, aB, aG
	s = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	if l3 == s {
		t = s
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = R
k:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aR = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -2
	if l1 == S {
		goto h
	}
	if l2 != 1 {
		goto h
	}
	if l3 == 0 {
		l = l1
		goto l
	}
h:
	h = 0
	u = 1
	v = Fn4244(m, l1, l2, h, l3, 20469324, u, u, h, h, b+68)
	a = m.M
	if v == h {
		g = h
		goto a
	}
	l = v
l:
	r = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = Fn6812(m, U, b+8)
	a = m.M
	if V == r {
		g = r
		goto a
	}
	w = l2 + t + -1
	if w != 0 {
		goto m
	}
	f = 1
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = m.G0
	c = an - 192
	m.G0 = c
	ao = base.B2i32(d == -2)
	if d == -2 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ap != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if aq != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16802013
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	at = Fn4103(m, as, 16899296, c)
	a = m.M
	k = ar
b:
	m.G0 = c + 192
	g = k
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2365(m, aQ)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	m.G0 = b + 80
	return g
m:
	e = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if e == 0 {
		goto n
	}
	if e != 20198636 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -2
p:
	G = 1
	if w == G {
		f = G
		goto i
	}
n:
	H = 0
	am = *(*int32)(unsafe.Add(a, uint32(l+8)))
	I = Fn2163(m, am)
	a = m.M
	if I < H {
		g = H
		goto a
	}
	f = I
	goto i
o:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, uint32(W+48)))
	if x != 0 {
		goto q
	}
	y = 0
r:
	if y != 0 {
		goto s
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	A = Fn12692(m, z, 46)
	a = m.M
	if A != 0 {
		goto t
	}
	B = z
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	ab = Fn4103(m, Z, 16850624, b)
	a = m.M
	g = Y
	goto a
s:
	C = 4
	ac = m.G0
	n = ac - 16
	m.G0 = n
	ad = *(*int32)(unsafe.Add(a, uint32(e+C)))
	if ad != 20150792 {
		goto v
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = Fn3418(m, af, 16860708, 1)
	a = m.M
	if ag != 0 {
		j = ae
		goto c
	}
v:
	i = Fn507(m, e)
	a = m.M
	if i != 0 {
		goto w
	}
	j = 0
c:
	m.G0 = n + 16
	if j == 0 {
		g = r
		goto a
	}
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(x+132)))
	y = base.B2i32(X != 0)
	goto r
t:
	B = A + 1
	goto u
w:
	ah = Fn1653(m, i, n+12)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto j
	}
	Fn2144(m, i)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if !(F < 1) {
		ai = 0
		aj = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, aj, 16890969)
		a = m.M
		j = ai
		goto c
	}
	if !(-1 < F) {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, al, 16891150)
		a = m.M
		j = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+C))) = ah
	j = 1
	goto c
d:
	if d == -2 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if au != -1 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16802013
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[11]))
		ax = Fn4103(m, aw, 16946683, c+16)
		a = m.M
		k = av
		goto b
	}
x:
	J = b + 48
	if f != 0 {
		goto y
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ay&255 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16802013
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[11]))
		aB = Fn4103(m, aA, 16869800, c+32)
		a = m.M
		k = az
		goto b
	}
y:
	aC = Fn4272(m)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aD != 1 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aF = Fn12319(m, aE, c+48)
	a = m.M
	o = aF
g:
	Fn4273(m, aC)
	a = m.M
	if o == 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	aM = *(*int32)(unsafe.Add(a, uint32(b+60)))
	aN = Fn4138(m, aL, aM)
	a = m.M
	k = aN
	goto b
z:
	aG = base.B2i32(d != -2)
	if d != -2 {
		goto B
	}
	if f == 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(b+40)))
		aI = Fn12425(m, aH, c+48)
		a = m.M
		o = aI
		goto g
	}
B:
	K = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if d != -2 {
		goto C
	}
	if f != 0 {
		goto D
	}
C:
	aJ = Fn12399(m, d, K, c+48, base.B2i32(f == 0))
	a = m.M
	o = aJ
	goto g
D:
	aK = Fn12424(m, K, c+48)
	a = m.M
	o = aK
	goto g
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aP = Fn6856(m, aO, c+48)
	a = m.M
	k = aP
	goto b
}
func Fn6957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, h, e, i, A, b, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, j, q, k, l, r, s, t, n, u, R int32
	var v, o, p, S, T, U, V, W, X, c, w, Y, x, Z, y, z int32
	var d int32
	_, _, _, _, _, _ = D, G, J, N, Q, W
	f = l0
	g = l1
	h = l2
	e = l3
	i = l5
	A = m.G0
	b = A - 96
	m.G0 = b
	if uint32(f) < 24 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = Fn4103(m, C, 16898287, b)
	a = m.M
	d = B
a:
	m.G0 = b + 96
	return d
e:
	if !(uint32(g) < 60) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[11]))
		G = Fn4103(m, F, 16898223, b+16)
		a = m.M
		d = E
		goto a
	}
	if !(uint32(h) < 60) {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[11]))
		J = Fn4103(m, I, 16898255, b+32)
		a = m.M
		d = H
		goto a
	}
	if !(uint32(e) < 1000000) {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[11]))
		N = Fn4103(m, L, 16898182, b+48)
		a = m.M
		d = K
		goto a
	}
	if !(uint32(i) < 2) {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[11]))
		Q = Fn4103(m, P, 16898317, b+64)
		a = m.M
		d = O
		goto a
	}
	if l4 == 20198636 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if j == 20474464 {
		goto c
	}
	q = 20474464
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto f
	}
	l = j
g:
	if l != q {
		goto h
	}
	p = 1
d:
	if p == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(l4+4)))
		T = *(*int32)(unsafe.Add(a, uint32(S+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[6]))
		W = Fn4103(m, V, 17046881, b+80)
		a = m.M
		d = U
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l6+152)))
	c = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l6, base.B2i32(l4 != 20198636))
	a = m.M
	if c != 0 {
		goto i
	}
	d = 0
	goto a
b:
	p = o
	goto d
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if t < 1 {
		o = s
		goto b
	}
	n = k + 16
	u = t
j:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if R == q {
		goto k
	}
	v = u + -1
	if v == 0 {
		o = s
		goto b
	}
	n = n + 4
	u = v
	goto j
l:
	o = 0
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if r != 0 {
		l = r
		goto g
	}
	goto l
k:
	p = 1
	goto d
i:
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(e)
	w = 8
	Y = int32(uint32(e) >> (uint(w) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(Y)
	x = 16
	Z = int32(uint32(e) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c+w))) = -1
	y = 20198636
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(base.B2i32(l4 != y))
	if l4 == y {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l4
m:
	*(*uint8)(unsafe.Add(a, uint32(c+19))) = uint8(i)
	d = c
	goto a
}
func Fn7021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, j, at, A, B, c, e, au, av, aw, o, C, D, E, ax, F int32
	var f, ay, az, g, k, G, H, I, J, l, n, aA, aB, aC, K, L int32
	var N, O, P, Q, R, S, T, U, aD, aE, p, V, q, r, aF, W int32
	var s, t, u, X, Y, Z, aa, aG, b, ab, ac, aH, v, aI, w, ad int32
	var ae, aJ, aK, af, ag, x, ah, ai, aj, ak, al, h, aL, am, an, y int32
	var i, ao, aM, ap, z, aq, ar, d int32
	as = m.G0
	j = as - 16
	m.G0 = j
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	A = 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	c = at<<(uint(A)%32) | B
	e = c + -1
	au = base.I32_div_s(e, int32(4))
	av = base.I32_div_s(e, int32(-100))
	aw = base.I32_div_s(e, int32(400))
	o = e*365 + au + av + aw
	C = 7
	D = base.I32_rem_s(o+C, C)
	if 3 < D {
		goto h
	}
	E = 1
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	f = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[76])))
	if uint32(F) < 3 {
		g = f
		goto c
	}
	if B&3 != 0 {
		g = f
		goto c
	}
	ay = base.I32_rem_u_s(c, int32(100))
	if ay == 0 {
		goto j
	}
	g = f + 1
c:
	k = o + ax + g
	G = k - (o - D + E)
	H = base.I32_div_s(G, int32(7))
	I = H*-7 + G
	J = I >> 31
	l = J + H
	if -1 < l {
		goto k
	}
	n = c + -2
	aA = base.I32_div_s(n, int32(4))
	aB = base.I32_div_s(n, int32(-100))
	aC = base.I32_div_s(n, int32(400))
	K = n*365 + aA + aB + aC
	L = 7
	N = base.I32_rem_s(K+L, L)
	if 3 < N {
		goto l
	}
	O = 1
m:
	P = k - (K - N + O)
	Q = 7
	R = base.I32_div_s(P, Q)
	S = R*-7 + P
	T = S >> 31
	s = T + R
	t = e
	u = T&Q + S
f:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	if Y != 0 {
		goto n
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	E = A
	goto i
j:
	az = base.I32_rem_u_s(c, int32(400))
	if az != 0 {
		g = f
		goto c
	}
	g = f + 1
	goto c
k:
	U = J&7 + I
	if 52 <= uint32(l) {
		goto o
	}
	s = l
	t = c
	u = U
	goto f
l:
	O = 8
	goto m
o:
	aD = base.I32_div_u_s(c, int32(100))
	aE = base.I32_div_u_s(c, int32(400))
	p = c*365 + int32(uint32(c)>>2) - aD + aE
	V = 7
	q = base.I32_rem_s(p+V, V)
	if 3 < q {
		goto p
	}
	r = 1
q:
	aF = base.B2i32(p-q+r <= k)
	if p-q+r <= k {
		goto r
	}
	W = l
s:
	s = W
	t = c + aF
	u = U
	goto f
p:
	r = 8
	goto q
r:
	W = 0
	goto s
a:
	m.G0 = j + 16
	return d
n:
	Z = j + 12
	aa = 0
	aG = m.G0
	b = aG - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = Fn4775(m, Y)
	a = m.M
	if ab == aa {
		goto d
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aH = Fn1799(m, ab, 20285524, b+8)
	a = m.M
	if aH < ac {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		goto b
	}
	if v == 20198636 {
		goto b
	}
	aI = Fn3366(m, v, b+12)
	a = m.M
	if -1 < aI {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	if ae != 0 {
		goto d
	}
	Fn2144(m, w)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	ak = -1
u:
	m.G0 = b + 16
	if ak < 0 {
		d = X
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if al != 0 {
		i = al
		goto v
	}
	h = Fn3052(m, 16920845)
	a = m.M
	if h != 0 {
		goto w
	}
	y = 0
x:
	if y == 0 {
		d = X
		goto a
	}
	i = y
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if ao != 0 {
		goto y
	}
	d = 0
	goto a
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aj
	ak = base.B2i32(aj != 0)
	goto u
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aJ != 20198636 {
		goto e
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, _consts[30])) = ag
	if ag != 0 {
		goto e
	}
	Fn2144(m, 20198636)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if ai != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
	goto b
w:
	aL = Fn4396(m, h)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	y = aL
	goto x
y:
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = 1
	z = Fn7022(m, aM, t, s+ap, u+ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = z
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		d = z
		goto a
	}
	Fn2144(m, i)
	a = m.M
	d = z
	goto a
}
func Fn7123(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, n, c, o, p, q, d, r, s, t, e, u, v, w int32
	var f, x, y, z, g, A, B, C, h, D, E, F, i, G, H, I int32
	var j, J, K int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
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
	}
	n = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	q = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	t = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	w = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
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
	z = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = B
			if B != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	C = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = E
			if E != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	F = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = H
			if H != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	I = l0 + 32
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = K
			if K != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ar, b, n, y, as, z, A, B, C, g, at, au, av, c, o int32
	var D, E, F, G, p, H, aw, I, J, ax, ay, az, K, L, e, N int32
	var aA, O, P, q, aB, r, aC, aD, j, Q, aE, R, S, s, aF, T int32
	var U, h, V, W, t, X, Y, Z, u, aa, ab, aG, l, i, ac, aH int32
	var v, ad, ae, aI, aJ, aK, aL, af, aM, aN, aO, k, ag, ah, f, ai int32
	var aj, ak, aP, al, aQ, am, an, aR, aS, ao, w, aT, aU, aV, ap, d int32
	var aW, aX, aY, aZ, a0, aq int64
	_, _ = aO, aV
	x = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	n = -1
	y = b + 12
	if y != 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4116(m, as, 16913812)
	a = m.M
	C = -1
n:
	if C == -1 {
		d = n
		goto a
	}
	g = b + 12
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at != 0 {
		goto o
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, av, 16986526)
	a = m.M
	e = au
e:
	if e == 0 {
		d = n
		goto a
	}
	N = l0 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	O = 20297508
	P = Fn873(m, O, b+56, -2147483646, 0)
	a = m.M
	if P != 0 {
		h = P
		goto p
	}
q:
	q = 0
	aB = m.G0
	r = aB - 16
	m.G0 = r
	aC = *(*int32)(unsafe.Add(a, _consts[34]))
	aD = Fn4122(m, aC)
	a = m.M
	if aD == q {
		s = q
		goto f
	}
	j = Fn4125(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if Q == 0 {
		goto g
	}
	aE = Fn1653(m, Q, r+12)
	a = m.M
	Fn4127(m)
	a = m.M
	if aE != 27 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	s = 1
f:
	m.G0 = r + 16
	if s == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	T = 0
	U = Fn873(m, O, b+56, -2147483646, T)
	a = m.M
	if U == T {
		goto q
	}
	h = U
p:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if h != 20198636 {
		goto s
	}
	t = -2
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < X {
		d = t
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, _consts[30])) = Y
	if Y != 0 {
		d = t
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	d = t
a:
	m.G0 = b + 64
	return d
m:
	*(*int32)(unsafe.Add(a, uint32(y))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = x
	z = b + 20
	*(*int32)(unsafe.Add(a, uint32(z))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = A
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = A
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = B
	*(*int32)(unsafe.Add(a, uint32(b+44))) = B
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1 & z
	C = 0
	goto n
o:
	c = Fn4220(m, 20195516)
	a = m.M
	if c == 0 {
		e = 0
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	H = c + -4
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | aw&3
	I = c + 20
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	J = D + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	aW = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = a0
	ay = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ay
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	az = Fn1996(m, c, o)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	e = az
	goto e
s:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = m.G0
	l = aG - 16
	m.G0 = l
	i = Fn507(m, h)
	a = m.M
	if i != 0 {
		goto t
	}
	f = -1
c:
	m.G0 = l + 16
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	if f != -1 {
		goto u
	}
	ak = 0
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if al == ak {
		am = ak
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = aQ
v:
	if am == 0 {
		goto d
	}
	an = 0
	aR = *(*int32)(unsafe.Add(a, _consts[34]))
	aS = m.G0
	ao = 16
	w = aS - ao
	m.G0 = w
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = an
	Fn4134(m, aT, aR, 16953488, an)
	a = m.M
	m.G0 = w + ao
	d = -1
	goto a
r:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		d = n
		goto a
	}
	u = -1
	aa = Z + u
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		d = u
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = u
	goto a
g:
	Fn4105(m, j)
	a = m.M
	s = q
	goto f
t:
	ac = Fn1656(m, i)
	a = m.M
	if ac != -1 {
		k = ac
		goto l
	}
	aH = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if ad == aH {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if ae == 0 {
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = Fn4118(m, ae, aJ)
	a = m.M
	if aK == aI {
		goto b
	}
	Fn4109(m, v)
	a = m.M
	if ab != 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL&3 == 2 {
		goto x
	}
	af = 2147483647
y:
	k = af
l:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		f = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		f = k
		goto c
	}
	Fn2144(m, i)
	a = m.M
	f = k
	goto c
b:
	k = -1
	goto l
w:
	aM = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	aO = Fn4108(m, v, ab, 16871016, l)
	a = m.M
	goto b
x:
	af = -2147483648
	goto y
z:
	if f != 0 {
		goto A
	}
	d = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	aU = *(*int32)(unsafe.Add(a, _consts[34]))
	aV = Fn4103(m, aU, 17034192, b)
	a = m.M
	d = -1
	goto a
u:
	if f < 0 {
		goto d
	}
	if f <= l2 {
		goto z
	}
	goto d
A:
	ap = l0 + 40
	aq = *(*int64)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ap))) = aq + base.I64_extend_i32_u(f)
	d = f
	goto a
}
func Fn7389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b, l, w, al, x, y, z, A, g, am, an, ao, c, o, B int32
	var C, D, E, p, F, ap, G, H, aq, ar, as, I, J, d, K, L int32
	var at, N, O, q, au, r, av, aw, j, P, ax, Q, R, s, t, ay int32
	var S, h, az, T, U, V, W, X, u, Y, Z, aA, n, i, aa, aB int32
	var v, ab, ac, aC, aD, aE, aF, ad, aG, aH, aI, k, ae, af, e, ag int32
	var ah, aJ, aK, ai, f int32
	var aL, aM, aN, aO, aP, aj int64
	_, _ = aI, aK
	ak = m.G0
	b = ak - 64
	m.G0 = b
	l = -1
	w = b + 12
	if w != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4116(m, al, 16913812)
	a = m.M
	A = -1
n:
	if A == -1 {
		f = l
		goto a
	}
	g = b + 12
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am != 0 {
		goto o
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ao, 16986526)
	a = m.M
	d = an
d:
	if d == 0 {
		f = l
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = K
	L = l0 + 8
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	N = 20302124
	O = Fn873(m, N, b+56, -2147483646, K)
	a = m.M
	if O != 0 {
		h = O
		goto p
	}
q:
	q = 0
	au = m.G0
	r = au - 16
	m.G0 = r
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	aw = Fn4122(m, av)
	a = m.M
	if aw == q {
		s = q
		goto e
	}
	j = Fn4125(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if P == 0 {
		goto f
	}
	ax = Fn1653(m, P, r+12)
	a = m.M
	Fn4127(m)
	a = m.M
	if ax != 27 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	s = 1
e:
	m.G0 = r + 16
	if s == 0 {
		goto r
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = t
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	S = Fn873(m, N, b+56, -2147483646, t)
	a = m.M
	if S == t {
		goto q
	}
	h = S
p:
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	if h != 20198636 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[30])) = W
	if W != 0 {
		goto i
	}
	Fn2144(m, 20198636)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, _consts[31])) = az
	f = -2
a:
	m.G0 = b + 64
	return f
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 1
	x = b + 20
	*(*int32)(unsafe.Add(a, uint32(x))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = z
	*(*int32)(unsafe.Add(a, uint32(b+44))) = z
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1 & x
	A = 0
	goto n
o:
	c = Fn4220(m, 20195516)
	a = m.M
	if c == 0 {
		d = 0
		goto d
	}
	o = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	F = c + -4
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ap&3
	G = c + 20
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	H = B + 3824
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	aL = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = aP
	ar = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ar
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	as = Fn1996(m, c, o)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	d = as
	goto d
s:
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = m.G0
	n = aA - 16
	m.G0 = n
	i = Fn507(m, h)
	a = m.M
	if i != 0 {
		goto t
	}
	e = -1
c:
	m.G0 = n + 16
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto k
	}
	Fn2144(m, h)
	a = m.M
k:
	if e < 0 {
		goto u
	}
	if e <= l2 {
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	aJ = *(*int32)(unsafe.Add(a, _consts[34]))
	aK = Fn4103(m, aJ, 17034272, b)
	a = m.M
	f = l
	goto a
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		f = l
		goto a
	}
	u = -1
	Y = X + u
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		f = u
		goto a
	}
	Fn2144(m, d)
	a = m.M
	f = u
	goto a
f:
	Fn4105(m, j)
	a = m.M
	s = q
	goto e
t:
	aa = Fn1656(m, i)
	a = m.M
	if aa != -1 {
		k = aa
		goto l
	}
	aB = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if ab == aB {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if ac == 0 {
		goto b
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = Fn4118(m, ac, aD)
	a = m.M
	if aE == aC {
		goto b
	}
	Fn4109(m, v)
	a = m.M
	if Z != 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aF&3 == 2 {
		goto x
	}
	ad = 2147483647
y:
	k = ad
l:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		e = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		e = k
		goto c
	}
	Fn2144(m, i)
	a = m.M
	e = k
	goto c
b:
	k = -1
	goto l
w:
	aG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = Fn4108(m, v, Z, 16871016, n)
	a = m.M
	goto b
x:
	ad = -2147483648
	goto y
v:
	if e == 0 {
		f = 0
		goto a
	}
	ai = l0 + 40
	aj = *(*int64)(unsafe.Add(a, uint32(ai)))
	if aj == -1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(ai))) = aj + base.I64_extend_i32_u(e)
z:
	f = e
	goto a
}
func Fn7668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aZ, b, a0, k, y, h, S, l, z, i, T, U, c, a1, a2, a3 int32
	var n, a4, V, W, X, Y, a5, A, B, Z, a6, o, aa, ab, a7, ac int32
	var p, ad, ae, af, a8, ag, a9, ah, C, D, ba, d, bb, bc, bd, q int32
	var be, ai, aj, ak, al, bf, E, F, am, bg, r, an, ao, bh, ap, s int32
	var aq, ar, as, bi, at, bj, au, f, g, bk, t, bl, av, aw, bm, bn int32
	var bo, bp, ax, G, bq, br, e, ay, az, bs, aA, aB, u, aC, aD, bt int32
	var bu, H, bv, v, aE, I, aF, J, aG, aH, bw, w, aI, bx, K, by int32
	var bz, L, bA, bB, bC, N, O, bD, aJ, bE, aK, bF, aL, aM, bG, x int32
	var aN, aO, aP, aQ, aR, bH, P, aS, aT, Q, aU, aV, aW, aX, R, aY int32
	var j int32
	_, _ = bp, bs
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	if l4 == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	y = l3 + a0 + -1
g:
	h = 0
	S = Fn4244(m, l2, l3, h, l4, 20494108, 1, 3, h, h, b)
	a = m.M
	if S == h {
		j = h
		goto a
	}
	l = S
	z = y
r:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	T = 2147483647
	if z != 0 {
		goto s
	}
	f = 0
	g = T
b:
	bk = m.G0
	t = bk - 16
	m.G0 = t
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bl&2 != 0 {
		goto t
	}
	aw = 16917258
u:
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	bp = Fn4103(m, bo, aw, t)
	a = m.M
	ax = bn
v:
	m.G0 = t + 16
	G = 12
	bq = *(*int32)(unsafe.Add(a, uint32(ax+G)))
	br = m.G0
	e = br - 16
	m.G0 = e
	base.MemoryFill(m, b+G, int32(0), int32(132))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if ay&1879048192 != 0 {
		goto w
	}
	az = Fn2362(m, ay<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = az
	if az != 0 {
		goto x
	}
w:
	bs = Fn4137(m)
	a = m.M
c:
	aH = b + 112
	bw = *(*int32)(unsafe.Add(a, uint32(aH)))
	Fn2365(m, bw)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	aI = b + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bx == w {
		K = w
		goto h
	}
	Fn515(m, aI)
	a = m.M
	K = w
h:
	m.G0 = e + 16
	if K == 0 {
		j = 0
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1
	L = l0 + 44
	switch bz + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	bC = Fn7665(m, b+12, L, 1)
	a = m.M
	N = bC
i:
	O = 0
	bD = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if aJ == O {
		aK = O
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bE
A:
	if aK != 0 {
		aL = O
		goto B
	}
	bF = Fn7666(m, bq, l0, b+12, N)
	a = m.M
	aL = bF
B:
	aM = b + 32
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bG == 0 {
		goto C
	}
	Fn515(m, aM)
	a = m.M
C:
	x = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
d:
	aP = b + 116
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto D
	}
	Fn2365(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
D:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	aR = b + 112
	bH = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn2365(m, bH)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = b + 132
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	if aT == P {
		goto E
	}
	Q = aT
F:
	aU = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	Fn2365(m, Q)
	a = m.M
	if aU != 0 {
		Q = aU
		goto F
	}
E:
	aV = b + 136
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX
	if aW == aX {
		goto G
	}
	R = aW
H:
	aY = *(*int32)(unsafe.Add(a, uint32(R+20)))
	Fn2365(m, R)
	a = m.M
	if aY != 0 {
		R = aY
		goto H
	}
G:
	j = aL
a:
	m.G0 = b + 144
	return j
q:
	k = l3 + -1
	if l2 == 0 {
		y = k
		goto g
	}
	if uint32(k) < 3 {
		l = l2
		z = k
		goto r
	}
	y = k
	goto g
s:
	U = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if U != 0 {
		goto I
	}
	D = 0
J:
	ba = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = Fn507(m, ba)
	a = m.M
	if d == 0 {
		goto K
	}
	if d != 0 {
		goto L
	}
	Fn4147(m, 16960771, 714)
	a = m.M
j:
	ap = -1
M:
	s = ap
k:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if s != -1 {
		f = D
		g = s
		goto b
	}
K:
	as = 0
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if at == as {
		au = as
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bj
N:
	if au == 0 {
		goto O
	}
	j = 0
	goto a
I:
	c = Fn507(m, U)
	a = m.M
	if c == 0 {
		goto P
	}
	if c != 0 {
		goto Q
	}
	Fn4147(m, 16960771, 714)
	a = m.M
m:
	ac = -1
R:
	p = ac
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	if p != -1 {
		C = p
		goto p
	}
P:
	af = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ag == af {
		ah = af
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = a9
S:
	if ah == 0 {
		goto T
	}
	j = 0
	goto a
p:
	if z == 1 {
		f = C
		g = T
		goto b
	}
	D = C
	goto J
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&1 == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, a3, 16951298)
		a = m.M
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(n)) {
		a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
		p = a4 * (1 - n&3)
		goto n
	}
	V = 3
	W = int32(uint32(n) >> (uint(V) % 32))
	X = n & V
	Y = W<<2 + c
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	A = a5
	B = Y + 4
	Z = W + -1
U:
	if 3 < uint32(A) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	o = a6 | A<<30
	aa = Z + -1
	if 0 < aa {
		A = o
		B = B + -4
		Z = aa
		goto U
	}
	if o < 0 {
		goto V
	}
	p = o * (1 - X)
	goto n
e:
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, a7, 16803312)
	a = m.M
	goto m
V:
	if uint32(X) < 2 {
		goto e
	}
	ab = -2147483648
	if o == ab {
		ac = ab
		goto R
	}
	goto e
T:
	C = -1
	goto p
L:
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bd, 16951298)
		a = m.M
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		be = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = be * (1 - q&3)
		goto k
	}
	ai = 3
	aj = int32(uint32(q) >> (uint(ai) % 32))
	ak = q & ai
	al = aj<<2 + d
	bf = *(*int32)(unsafe.Add(a, uint32(al+8)))
	E = bf
	F = al + 4
	am = aj + -1
W:
	if 3 < uint32(E) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	r = bg | E<<30
	an = am + -1
	if 0 < an {
		E = r
		F = F + -4
		am = an
		goto W
	}
	if r < 0 {
		goto X
	}
	s = r * (1 - ak)
	goto k
f:
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, bh, 16803312)
	a = m.M
	goto j
X:
	if uint32(ak) < 2 {
		goto f
	}
	ao = -2147483648
	if r == ao {
		ap = ao
		goto M
	}
	goto f
O:
	f = D
	g = -1
	goto b
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if av != 0 {
		ax = av
		goto v
	}
	aw = 16923433
	goto u
x:
	aA = b + 32
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	u = Fn7645(m, i, e+12, e+8, e+4, aA)
	a = m.M
	if u == aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto Y
	}
	if aC == 0 {
		bt = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bt, 16800646)
		a = m.M
		goto c
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aD
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = H
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	bv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bv)>>7) & 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g < v {
		goto aa
	}
	aE = v
ab:
	if g < 0 {
		goto ac
	}
	I = aE
ad:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = u + H*I
	if f < v {
		goto ae
	}
	aF = v
af:
	if f < 0 {
		goto ag
	}
	J = aF
ah:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u + H*J
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = I
	*(*int32)(unsafe.Add(a, uint32(b+76))) = J
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	K = i
	goto h
Y:
	if aC < 1 {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bu, 16800697)
	a = m.M
	goto c
aa:
	aE = g
	goto ab
ac:
	I = 0
	goto ad
ae:
	aF = f
	goto af
ag:
	J = 0
	goto ah
z:
	bB = Fn7664(m, b+12, L, 1)
	a = m.M
	N = bB
	goto i
y:
	bA = Fn7663(m, b+12, L, 1)
	a = m.M
	N = bA
	goto i
}
func Fn7682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, G, n, H, I, J, K, L, o, N, O, p, q, P, Q int32
	var r, R, d, s, b, S, e, t, c, k, T, U, u, V, v, W int32
	var X, w, Y, Z, x, aa, ab, ac, y, ad, h, i, ae, af, z, ag int32
	var A, ah, ai, B, aj, ak, C, al, am, an, D, ao, j, E, F, f int32
	g = 0
	switch l0 {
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
	case 15:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		f = g
	}
c:
	return f
D:
	if 30 < uint32(l1) {
		goto E
	}
	if int32(1)<<(uint(l1)%32)&1879063552 != 0 {
		goto d
	}
E:
	if uint32(l1+-8232) < 2 {
		goto d
	}
	if l1 == 133 {
		goto d
	}
	F = 0
F:
	f = base.B2i32(F == 0)
	goto c
C:
	if 30 < uint32(l1) {
		goto G
	}
	if int32(1)<<(uint(l1)%32)&1879063552 != 0 {
		goto e
	}
G:
	if uint32(l1+-8232) < 2 {
		goto e
	}
	if l1 == 133 {
		goto e
	}
	E = 0
H:
	return E
B:
	i = 0
	if 1114111 < uint32(l1) {
		z = i
		goto I
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8|l1&127<<1)+uint32(_consts[79]))))
	z = af
I:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(z<<4)+uint32(_consts[80]))))
	if ag&1 != 0 {
		j = i
		goto f
	}
	if 1114111 < uint32(l1) {
		goto J
	}
	A = 1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<8|l1&127<<(uint(A)%32))+uint32(_consts[79]))))
	if 65525 < uint32((ai+-16)&65535) {
		B = A
		goto K
	}
J:
	B = 0
K:
	if B != 0 {
		j = i
		goto f
	}
	if 1114111 < uint32(l1) {
		C = 0
		goto L
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8|l1&127<<1)+uint32(_consts[79]))))
	C = ak
L:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[80]))))
	if int32(uint32(al)>>2)&1 != 0 {
		j = i
		goto f
	}
	if 1114111 < uint32(l1) {
		D = 0
		goto M
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<8|l1&127<<1)+uint32(_consts[79]))))
	D = an
M:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[80]))))
	j = base.B2i32(int32(uint32(ao)>>11)&1 == 0)
f:
	return base.B2i32(l1 != 95) & j
A:
	k = 1
	if 1114111 < uint32(l1) {
		u = 0
		goto N
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<8|l1&127<<1)+uint32(_consts[79]))))
	u = U
N:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[80]))))
	if V&1 != 0 {
		h = k
		goto g
	}
	if 1114111 < uint32(l1) {
		goto O
	}
	v = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<8|l1&127<<(uint(v)%32))+uint32(_consts[79]))))
	if 65525 < uint32((X+-16)&65535) {
		w = v
		goto P
	}
O:
	w = 0
P:
	if w != 0 {
		h = k
		goto g
	}
	if 1114111 < uint32(l1) {
		x = 0
		goto Q
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<8|l1&127<<1)+uint32(_consts[79]))))
	x = Z
Q:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[80]))))
	if int32(uint32(aa)>>2)&1 != 0 {
		h = k
		goto g
	}
	if 1114111 < uint32(l1) {
		y = 0
		goto R
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<8|l1&127<<1)+uint32(_consts[79]))))
	y = ac
R:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[80]))))
	h = base.B2i32(int32(uint32(ad)>>11)&1 != 0)
g:
	return base.B2i32(l1 == 95) | h
z:
	if 127 < uint32(l1) {
		goto S
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[81]))))
	return base.B2i32(S == 0)
y:
	if 127 < uint32(l1) {
		goto T
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[81]))))
	return R
x:
	if 1114111 < uint32(l1) {
		goto U
	}
	q = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<8|l1&127<<(uint(q)%32))+uint32(_consts[79]))))
	if 65525 < uint32((Q+-16)&65535) {
		r = q
		goto V
	}
U:
	r = 0
V:
	return base.B2i32(r == 0)
w:
	if 1114111 < uint32(l1) {
		goto W
	}
	o = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[78]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|l1&127<<(uint(o)%32))+uint32(_consts[79]))))
	if 65525 < uint32((O+-16)&65535) {
		p = o
		goto X
	}
W:
	p = 0
X:
	return p
v:
	if 255 < uint32(l1) {
		goto Y
	}
	if base.B2i32(uint32(l1+-48) < 10)|base.B2i32(uint32(l1|32+-97) < 26) != 0 {
		f = g
		goto c
	}
Y:
	return base.B2i32(l1 != 95)
u:
	if 255 < uint32(l1) {
		goto j
	}
	if base.B2i32(uint32(l1+-48) < 10)|base.B2i32(uint32(l1|32+-97) < 26) == 0 {
		goto j
	}
	return 1
t:
	return base.B2i32(l1 != 10)
s:
	return base.B2i32(l1 == 10)
r:
	if uint32(l1) <= 122 {
		goto Z
	}
	return 1
q:
	if 122 < uint32(l1) {
		f = g
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[25]))))
	return base.B2i32(l1 == 95) | base.B2i32(K&7 != 0)
p:
	if uint32(l1) <= 32 {
		goto aa
	}
	return 1
o:
	if 32 < uint32(l1) {
		f = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[25])))
	return int32(uint32(I)>>3) & 1
n:
	if uint32(l1) <= 57 {
		goto ab
	}
	return 1
m:
	if 57 < uint32(l1) {
		f = g
		goto c
	}
	l = 2
	G = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(l)%32))+uint32(_consts[25])))
	return int32(uint32(G)>>(uint(l)%32)) & 1
ab:
	n = 2
	H = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(n)%32))+uint32(_consts[25])))
	return int32(uint32(H^-1)>>(uint(n)%32)) & 1
aa:
	J = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[25])))
	return int32(uint32(J^-1)>>3) & 1
Z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[25]))))
	return base.B2i32(l1 != 95) & base.B2i32(L&7 == 0)
j:
	return base.B2i32(l1 == 95)
T:
	d = 1
	if 5759 < l1 {
		goto ac
	}
	s = l1 + -9
	if 23 < uint32(s) {
		goto k
	}
	if int32(1)<<(uint(s)%32)&16252959 == 0 {
		goto k
	}
	b = d
a:
	return b
h:
	b = 0
	goto a
k:
	if l1 == 133 {
		b = d
		goto a
	}
	if l1 == 160 {
		b = d
		goto a
	}
	goto h
ac:
	switch l1 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		b = d
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto h
	default:
	}
	if l1 == 5760 {
		b = d
		goto a
	}
	if l1 == 12288 {
		b = d
		goto a
	}
	goto h
S:
	e = 1
	if 5759 < l1 {
		goto ad
	}
	t = l1 + -9
	if 23 < uint32(t) {
		goto l
	}
	if int32(1)<<(uint(t)%32)&16252959 == 0 {
		goto l
	}
	c = e
b:
	return base.B2i32(c == 0)
i:
	c = 0
	goto b
l:
	if l1 == 133 {
		c = e
		goto b
	}
	if l1 == 160 {
		c = e
		goto b
	}
	goto i
ad:
	switch l1 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		c = e
		goto b
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto i
	default:
	}
	if l1 == 5760 {
		c = e
		goto b
	}
	if l1 == 12288 {
		c = e
		goto b
	}
	goto i
e:
	E = 1
	goto H
d:
	F = 1
	goto F
}
func Fn7706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, a4, u, F, l, aa, ab, ac, j, a5, n, ad, v, w, a6 int32
	var a7, ae, h, af, ag, ah, ai, aj, G, ak, a8, al, a9, c, am, ba int32
	var bb, bc, an, o, ao, ap, aq, ar, H, bd, be, e, I, J, bf, as int32
	var bg, at, bh, au, av, aw, bi, p, x, K, bj, ax, bk, y, L, ay int32
	var az, aA, q, N, aB, aC, bl, O, P, Q, R, bm, aD, i, aE, S int32
	var aF, bn, r, bo, bp, bq, aG, T, br, bs, bt, z, bu, aH, bv, bw int32
	var U, V, bx, f, aI, aJ, aK, by, aL, aM, aN, A, B, aO, s, k int32
	var bz, bA, bB, aP, bC, bD, C, bE, d, W, aQ, aR, aS, aT, t, aU int32
	var X, bF, bG, bH, D, bI, aV, bJ, aW, bK, E, Y, aX, aY, Z, aZ int32
	var a0, a1, a2, g int32
	a3 = m.G0
	b = a3 - 32
	m.G0 = b
	if l3 == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = a4
h:
	l = 0
	aa = Fn4244(m, l1, l2, l, l3, 20495268, l, 1, l, l, b+12)
	a = m.M
	if aa == l {
		g = l
		goto a
	}
	ab = aa
	ac = F
r:
	j = 0
	if l2 == j-ac {
		n = 20198636
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = a5
s:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	if w == ad {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47]))) = a7 + -1
	Fn2197(m, w)
	a = m.M
	h = w
u:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	G = h + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	ak = h + -4
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | a8&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = af
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = af
	al = ag + 3824
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = G
	c = h
v:
	if c == 0 {
		g = j
		goto a
	}
	am = l0 + 20
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	if bb != 0 {
		goto i
	}
	g = c
a:
	m.G0 = b + 32
	return g
q:
	u = 0
	if l1 == u {
		F = u
		goto h
	}
	if uint32(l2) < 2 {
		ab = l1
		ac = u
		goto r
	}
	F = u
	goto h
t:
	ae = Fn4220(m, 20190240)
	a = m.M
	if ae != 0 {
		h = ae
		goto u
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto v
i:
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 16
	o = *(*int32)(unsafe.Add(a, uint32(bc+an)))
	ao = b + 20
	ap = b + 28
	aq = b + 24
	ar = b + an
	H = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if H == 20193232 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if bd&536870912 != 0 {
		goto e
	}
	be = Fn2627(m, H, 20193232)
	a = m.M
	if be != 0 {
		goto e
	}
	aE = 0
w:
	if aE != 0 {
		goto x
	}
	g = c
	goto a
j:
	Fn2144(m, c)
	a = m.M
	g = j
	goto a
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		g = j
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		g = j
		goto a
	}
	goto j
x:
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		r = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = bn
z:
	if r != 0 {
		goto A
	}
	V = 0
B:
	if -1 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
D:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aR
	if aR != 0 {
		goto k
	}
	Fn2144(m, W)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		g = j
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT == 0 {
		goto j
	}
	g = j
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	I = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if I == 0 {
		goto E
	}
	J = 0
	if e < J {
		i = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bf <= e {
		i = J
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(as+5))))
	at = I + 4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	au = 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+bh<<(uint(au)%32)+e))))
	aw = *(*int32)(unsafe.Add(a, uint32(int32(int64(as)+int64(int32(1)<<(uint(bg)%32)))+av<<3+20)))
	bi = *(*int32)(unsafe.Add(a, uint32(at+av<<(uint(au)%32))))
	O = aw + 12
	P = e
	Q = bi
	R = aw
l:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = P + 1
	if ap == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = R
F:
	if aq == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = Q
G:
	aD = 1
	if ar == 0 {
		i = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm
	i = aD
b:
	aE = i
	goto w
E:
	p = 0
	if e < p {
		i = p
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(o+24)))
	K = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if K <= e {
		i = p
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	ax = int32(int64(x)+int64(int32(1)<<(uint(bj)%32))) + 20
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x+6))))
	if bk == 0 {
		goto H
	}
	y = ax + e<<3
	L = e
I:
	ay = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ay != 0 {
		goto J
	}
	az = L + 1
	if K != az {
		y = y + 8
		L = az
		goto I
	}
	i = p
	goto b
H:
	q = ax + e*12
	N = e
K:
	aB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aB != 0 {
		goto L
	}
	aC = N + 1
	if K != aC {
		q = q + 12
		N = aC
		goto K
	}
	i = p
	goto b
J:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	O = aA + 12
	P = L
	Q = ay
	R = aA
	goto l
L:
	bl = *(*int32)(unsafe.Add(a, uint32(q+4)))
	O = q
	P = N
	Q = aB
	R = bl
	goto l
M:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if bF&32 != 0 {
		goto N
	}
	if X == 20193232 {
		goto O
	}
	bG = Fn2627(m, X, 20193232)
	a = m.M
	if bG == 0 {
		goto P
	}
O:
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bH, 16792923)
	a = m.M
	E = -1
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY
	if aY != 0 {
		goto m
	}
	Fn2144(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0
	if a0 != 0 {
		goto n
	}
	Fn2144(m, Z)
	a = m.M
n:
	if -1 < E {
		goto i
	}
	goto y
C:
	bx = m.G0
	f = bx - 64
	m.G0 = f
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI == 20198636 {
		goto Q
	}
	aJ = l0 + V<<3
	aK = aJ + 40
	by = *(*int32)(unsafe.Add(a, uint32(aK)))
	if -1 < by {
		goto R
	}
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		d = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
	d = n
c:
	m.G0 = f + 64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto M
	}
	goto D
A:
	bo = Fn559(m, r)
	a = m.M
	if bo == 0 {
		goto S
	}
	bp = Fn505(m, r, 0)
	a = m.M
	z = bp
T:
	if z < 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if z < bu {
		U = z
		goto o
	}
d:
	aH = -1
	bv = Fn4117(m)
	a = m.M
	if bv != 0 {
		U = aH
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4116(m, bw, 16873519)
	a = m.M
	U = aH
o:
	V = U
	goto B
S:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	if aG == 0 {
		goto d
	}
	T = Fn1801(m, aG, r)
	a = m.M
	if T == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&1 == 0 {
		goto d
	}
	bt = Fn1656(m, T)
	a = m.M
	z = bt
	goto T
R:
	aM = Fn7645(m, aI, f+60, f+56, f+52, f+8)
	a = m.M
	if aM == 0 {
		d = 0
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if aN < A {
		goto U
	}
	B = A
V:
	aO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aO < A {
		goto W
	}
	s = A
X:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if bz == 0 {
		goto Y
	}
	if s != 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bA != 20154224 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if B != bB {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		C = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
	C = k
p:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bE == 0 {
		d = C
		goto c
	}
	Fn515(m, f+8)
	a = m.M
	d = C
	goto c
U:
	B = aN
	goto V
W:
	s = aO
	goto X
g:
	bD = Fn740(m, aM+s, B-s)
	a = m.M
	C = bD
	goto p
Y:
	bC = Fn3181(m, k, s, B)
	a = m.M
	d = bC
	goto c
N:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	bI = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bI != 20193444 {
		goto Z
	}
	if 1073741823 < D {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
ab:
	bJ = Fn1805(m, c, t, aU, d)
	a = m.M
	E = bJ
	goto f
P:
	Fn4147(m, 16960634, 2852)
	a = m.M
	E = -1
	goto f
Z:
	if 1073741823 < D {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + 1
ad:
	bK = Fn1806(m, c, t, aU, d)
	a = m.M
	E = bK
	goto f
}
func Fn7725(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, q, r, s, f, t, u, v, g, w, x, y, h, z, A int32
	var B, i, C, D, E, j, F, G, S, o, H, T, p, I, k, l int32
	var J, K, L, N, U, n, V, O, P, Q, d, c, W, R int32
	_, _, _, _, _ = S, T, U, V, W
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	s = b + 4
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	v = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	y = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	B = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
e:
	E = b + 20
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	S = 920
	o = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if o != 0 {
		goto i
	}
	H = 1
j:
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(H)
	if o == 0 {
		goto k
	}
	T = Fn4595(m, 20243960, -1, 0)
	a = m.M
k:
	p = b + 24
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if I == p {
		goto l
	}
	k = I
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	J = 4
	K = k + J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l+J))) = L
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	N = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if l != p {
		k = l
		goto m
	}
l:
	U = 920
	n = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	V = base.B2i32(n == 1)
	if n == 1 {
		goto n
	}
	O = n
o:
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(O)
	if n == 1 {
		goto g
	}
	P = 20243960
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if Q&1 == 0 {
		goto h
	}
	d = Q
p:
	if d&2 == 0 {
		goto q
	}
	Fn4674(m, P, 1904, P)
	a = m.M
g:
	return 0
i:
	H = o
	goto j
n:
	O = 0
	goto o
h:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto h
q:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	W = base.B2i32(c == d&255)
	if c == d&255 {
		goto s
	}
	R = c
t:
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(R)
	if c == d&255 {
		goto g
	}
	if c&1 != 0 {
		d = c
		goto p
	}
	goto r
s:
	R = 0
	goto t
}
func Fn8149(m *base.Module, l0 int32, l1 int32) {
	h := m.M
	var i, j, k, l, n, o, a, b, c, d, e, f, g int64
	i = *(*int64)(unsafe.Add(h, uint32(l0+8)))
	j = *(*int64)(unsafe.Add(h, uint32(l0+16)))
	k = *(*int64)(unsafe.Add(h, uint32(l0+24)))
	l = *(*int64)(unsafe.Add(h, uint32(l0+32)))
	n = *(*int64)(unsafe.Add(h, uint32(l0+40)))
	o = *(*int64)(unsafe.Add(h, uint32(l0)))
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	*(*int64)(unsafe.Add(h, uint32(l1))) = o<<(uint(a)%64) | o&b<<(uint(c)%64) | (o&d<<(uint(e)%64) | o&f<<(uint(g)%64)) | (int64(uint64(o)>>(uint(g)%64))&f | int64(uint64(o)>>(uint(e)%64))&d | (int64(uint64(o)>>(uint(c)%64))&b | int64(uint64(o)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+40)) = n<<(uint(a)%64) | n&b<<(uint(c)%64) | (n&d<<(uint(e)%64) | n&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+32)) = l<<(uint(a)%64) | l&b<<(uint(c)%64) | (l&d<<(uint(e)%64) | l&f<<(uint(g)%64)) | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))&d | (int64(uint64(l)>>(uint(c)%64))&b | int64(uint64(l)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+24)) = k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+16)) = j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+8)) = i<<(uint(a)%64) | i&b<<(uint(c)%64) | (i&d<<(uint(e)%64) | i&f<<(uint(g)%64)) | (int64(uint64(i)>>(uint(g)%64))&f | int64(uint64(i)>>(uint(e)%64))&d | (int64(uint64(i)>>(uint(c)%64))&b | int64(uint64(i)>>(uint(a)%64))))
	return
}
func Fn8154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, g, u, v, d, k, w, x, y, H, z, h, A, B int32
	var i, C, D, l, e, f, c, n, o, p, q, r, s, t int32
	var j, I, J, K, L, E int64
	F = m.G0
	b = F - 160
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	base.MemoryFill(m, b+32, int32(0), int32(128))
	E = j & 63
	u = base.I32_wrap_i64(E)
	if E == 0 {
		v = 64
	} else {
		v = u
	}
	if j != 0 {
		d = v
	} else {
		d = u
	}
	if d == 0 {
	} else {
		k = d & 63
		if k != 0 {
			w = k
		} else {
			w = 64
		}
		if d != 0 {
			x = w
		} else {
			x = k
		}
		base.MemoryCopy(m, b+32, G+d-x, d)
	}
	y = b + 32
	H = 128
	*(*uint8)(unsafe.Add(a, uint32(y+d))) = uint8(H)
	if 55 < uint32(d) {
		z = 120
	} else {
		z = 56
	}
	h = base.I32_wrap_i64(j)
	A = 65280
	B = 16711680
	i = base.I32_wrap_i64(int64(uint64(j) >> 29))
	C = 24
	D = 8
	*(*int64)(unsafe.Add(a, uint32(y+z))) = base.I64_extend_i32_u(h<<27|int32(uint32(h)>>21)&255|int32(uint32(h)>>5)&A|h<<11&B)<<32 | base.I64_extend_i32_u(i<<(uint(C)%32)|int32(uint32(i)>>(uint(C)%32))|int32(uint32(i)>>(uint(D)%32))&A|i<<(uint(D)%32)&B)
	Fn8134(m, b+32, b)
	a = m.M
	if uint32(d) < 56 {
	} else {
		Fn8134(m, b+96, b)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = 16
	f = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = int32(uint32((l^base.I32_rotr(l, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(l, c)
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = int32(uint32((n^base.I32_rotr(n, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(n, c)
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32((o^base.I32_rotr(o, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(o, c)
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = int32(uint32((p^base.I32_rotr(p, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(p, c)
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(uint32((q^base.I32_rotr(q, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(q, c)
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = int32(uint32((r^base.I32_rotr(r, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(r, c)
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32((s^base.I32_rotr(s, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(s, c)
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((t^base.I32_rotr(t, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(t, c)
	m.G0 = b + 160
	return
}
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var aT, b, J, aU, K, k, r, L, aV, N, o, p, O, P, s, Q int32
	var R, S, aW, T, i, aX, U, V, t, W, X, u, Y, Z, aa, aY int32
	var ab, j, aZ, ac, ad, v, ae, af, w, ag, ah, ai, aj, a0, ak, e int32
	var a1, x, a2, al, am, an, ao, a3, ap, f, a4, y, a5, aq, ar, as int32
	var a6, d, at, z, F, au, a7, l, a8, a9, av, G, ba, aw, bb, ax int32
	var n, A, ay, bc, az, q int32
	var aA, aB, aC, H, aD, B, g, aE, C, aF, aG, aH, aI, I, aJ, D int64
	var h, aK, E, aL, aM, aN, aO, c, aP, aQ, aR, bd, aS int64
	_, _, _ = a2, a5, ba
	aT = m.G0
	b = aT - 240
	m.G0 = b
	switch l0 & 255 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11, 13:
		goto a
	case 12:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 934
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
	a8 = *(*int32)(unsafe.Add(a, _consts[84]))
	a9 = m.G0
	av = 16
	G = a9 - av
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b
	ba = Fn12717(m, a8, 17054609, b)
	a = m.M
	m.G0 = G + av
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
	m.G0 = b + 240
	return
d:
	aw = 0
	bb = m.G0
	ax = 128
	n = bb - ax
	m.G0 = n
	Fn8114(m, l1, l3, int32(uint32(l4)>>6))
	a = m.M
	base.MemoryFill(m, n, aw, ax)
	A = l4 & 63
	if A == aw {
		goto p
	}
	base.MemoryCopy(m, n, l3+l4&-64, A)
p:
	ay = n + A
	bc = 128
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bc)
	az = ay + 1
	aS = l2 + base.I64_extend_i32_u(l4)
	q = (55 - base.I32_wrap_i64(aS)) & 63
	if q == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	base.MemoryFill(m, az, int32(0), q)
b:
	*(*int64)(unsafe.Add(a, uint32(az+q))) = aS << 3
	Fn8114(m, l1, n, int32(uint32(A+q+9)>>6))
	a = m.M
	m.G0 = n + 128
	goto a
o:
	at = b + 80
	z = 0
	F = 128
	base.MemoryFill(m, at, z, F)
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	au = b + 48
	a7 = m.G0
	l = a7 - F
	m.G0 = l
	base.MemoryFill(m, l, z, F)
	if l4 == z {
		goto q
	}
	base.MemoryCopy(m, l, l3+l4-l4, l4)
q:
	aQ = *(*int64)(unsafe.Add(a, uint32(au)))
	aR = aQ + base.I64_extend_i32_u(l4)
	bd = *(*int64)(unsafe.Add(a, uint32(au)+8))
	Fn8203(m, at, l1, 1, z, aR, int64(uint64(aQ&(aR^-1))>>63)+bd, l)
	a = m.M
	Fn8214(m, l, 128)
	a = m.M
	m.G0 = l + 128
	goto a
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	as = 0
	a6 = m.G0
	d = a6 - 64
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(d))) = c
	if l4 == as {
		goto r
	}
	base.MemoryCopy(m, d, l3+l4-l4, l4)
r:
	Fn8190(m, b+80, l1, 1, as, l2+base.I64_extend_i32_u(l4), d)
	a = m.M
	Fn8214(m, d, 64)
	a = m.M
	m.G0 = d + 64
	goto a
m:
	Fn8171(m, 11, l1, l3, l4)
	a = m.M
	goto a
l:
	Fn8171(m, 10, l1, l3, l4)
	a = m.M
	goto a
k:
	Fn8171(m, 8, l1, l3, l4)
	a = m.M
	goto a
j:
	Fn8171(m, 9, l1, l3, l4)
	a = m.M
	goto a
i:
	I = l2 + base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	aJ = int64(uint64(l2&(I^-1)) >> 63)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	an = b + 32
	ao = 0
	a3 = m.G0
	ap = 256
	f = a3 - ap
	m.G0 = f
	base.MemoryFill(m, f, ao, ap)
	D = *(*int64)(unsafe.Add(a, uint32(an)+8))
	h = *(*int64)(unsafe.Add(a, uint32(an)))
	if l4 == ao {
		goto s
	}
	base.MemoryCopy(m, f, l3, l4)
s:
	a4 = 128
	*(*uint8)(unsafe.Add(a, uint32(f+l4))) = uint8(a4)
	y = l4 + -112
	a5 = base.B2i32(uint32(y) < 4294967167)
	if uint32(y) < 4294967167 {
		goto t
	}
	aq = 112
u:
	aK = D << 3
	E = aK | int64(uint64(h)>>61)
	aL = 56
	aM = 65280
	aN = 16711680
	aO = 4278190080
	*(*int64)(unsafe.Add(a, uint32(f+aq))) = E<<(uint(aL)%64) | E&aM<<40 | (E&aN<<24 | E&aO<<8) | (int64(uint64(D)>>5)&aO | int64(uint64(D)>>21)&aN | (int64(uint64(D)>>37)&aM | int64(uint64(aK)>>(uint(aL)%64))))
	if uint32(y) < 4294967167 {
		goto v
	}
	ar = 120
w:
	*(*int64)(unsafe.Add(a, uint32(f+ar))) = h<<59 | h<<43&71776119061217280 | (h<<27&280375465082880 | h<<11&1095216660480) | (int64(uint64(h)>>5)&4278190080 | int64(uint64(h)>>21)&16711680 | (int64(uint64(h)>>37)&65280 | int64(uint64(h<<3)>>56)))
	Fn8143(m, f, l1)
	a = m.M
	if 4294967166 < uint32(y) {
		goto x
	}
	Fn8143(m, f+128, l1)
	a = m.M
x:
	m.G0 = f + 256
	goto a
h:
	H = l2 + base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	aD = int64(uint64(l2&(H^-1)) >> 63)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	ai = b + 16
	aj = 0
	a0 = m.G0
	ak = 256
	e = a0 - ak
	m.G0 = e
	B = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	g = *(*int64)(unsafe.Add(a, uint32(ai)))
	base.MemoryFill(m, e, aj, ak)
	if l4 == aj {
		goto y
	}
	base.MemoryCopy(m, e, l3, l4)
y:
	a1 = 128
	*(*uint8)(unsafe.Add(a, uint32(e+l4))) = uint8(a1)
	x = l4 + -112
	a2 = base.B2i32(uint32(x) < 4294967167)
	if uint32(x) < 4294967167 {
		goto z
	}
	al = 112
A:
	aE = B << 3
	C = aE | int64(uint64(g)>>61)
	aF = 56
	aG = 65280
	aH = 16711680
	aI = 4278190080
	*(*int64)(unsafe.Add(a, uint32(e+al))) = C<<(uint(aF)%64) | C&aG<<40 | (C&aH<<24 | C&aI<<8) | (int64(uint64(B)>>5)&aI | int64(uint64(B)>>21)&aH | (int64(uint64(B)>>37)&aG | int64(uint64(aE)>>(uint(aF)%64))))
	if uint32(x) < 4294967167 {
		goto B
	}
	am = 120
C:
	*(*int64)(unsafe.Add(a, uint32(e+am))) = g<<59 | g<<43&71776119061217280 | (g<<27&280375465082880 | g<<11&1095216660480) | (int64(uint64(g)>>5)&4278190080 | int64(uint64(g)>>21)&16711680 | (int64(uint64(g)>>37)&65280 | int64(uint64(g<<3)>>56)))
	Fn8143(m, e, l1)
	a = m.M
	if 4294967166 < uint32(x) {
		goto D
	}
	Fn8143(m, e+128, l1)
	a = m.M
D:
	m.G0 = e + 256
	goto a
g:
	aC = l2 + base.I64_extend_i32_u(l4)
	aa = 0
	aY = m.G0
	ab = 128
	j = aY - ab
	m.G0 = j
	base.MemoryFill(m, j, aa, ab)
	if l4 == aa {
		goto E
	}
	base.MemoryCopy(m, j, l3, l4)
E:
	aZ = 128
	*(*uint8)(unsafe.Add(a, uint32(j+l4))) = uint8(aZ)
	ac = l4 + -56
	if uint32(ac) < 4294967231 {
		goto F
	}
	ad = 56
G:
	v = base.I32_wrap_i64(aC)
	ae = 65280
	af = 16711680
	w = base.I32_wrap_i64(int64(uint64(aC) >> 29))
	ag = 24
	ah = 8
	*(*int64)(unsafe.Add(a, uint32(j+ad))) = base.I64_extend_i32_u(v<<27|int32(uint32(v)>>21)&255|int32(uint32(v)>>5)&ae|v<<11&af)<<32 | base.I64_extend_i32_u(w<<(uint(ag)%32)|int32(uint32(w)>>(uint(ag)%32))|int32(uint32(w)>>(uint(ah)%32))&ae|w<<(uint(ah)%32)&af)
	Fn8134(m, j, l1)
	a = m.M
	if 4294967230 < uint32(ac) {
		goto H
	}
	Fn8134(m, j+64, l1)
	a = m.M
H:
	m.G0 = j + 128
	goto a
f:
	aB = l2 + base.I64_extend_i32_u(l4)
	S = 0
	aW = m.G0
	T = 128
	i = aW - T
	m.G0 = i
	base.MemoryFill(m, i, S, T)
	if l4 == S {
		goto I
	}
	base.MemoryCopy(m, i, l3, l4)
I:
	aX = 128
	*(*uint8)(unsafe.Add(a, uint32(i+l4))) = uint8(aX)
	U = l4 + -56
	if uint32(U) < 4294967231 {
		goto J
	}
	V = 56
K:
	t = base.I32_wrap_i64(aB)
	W = 65280
	X = 16711680
	u = base.I32_wrap_i64(int64(uint64(aB) >> 29))
	Y = 24
	Z = 8
	*(*int64)(unsafe.Add(a, uint32(i+V))) = base.I64_extend_i32_u(t<<27|int32(uint32(t)>>21)&255|int32(uint32(t)>>5)&W|t<<11&X)<<32 | base.I64_extend_i32_u(u<<(uint(Y)%32)|int32(uint32(u)>>(uint(Y)%32))|int32(uint32(u)>>(uint(Z)%32))&W|u<<(uint(Z)%32)&X)
	Fn8134(m, i, l1)
	a = m.M
	if 4294967230 < uint32(U) {
		goto L
	}
	Fn8134(m, i+64, l1)
	a = m.M
L:
	m.G0 = i + 128
	goto a
e:
	J = 0
	aU = m.G0
	K = 128
	k = aU - K
	m.G0 = k
	Fn8124(m, l1, l3, int32(uint32(l4)>>6))
	a = m.M
	base.MemoryFill(m, k, J, K)
	r = l4 & 63
	if r == J {
		goto M
	}
	base.MemoryCopy(m, k, l3+l4&-64, r)
M:
	L = k + r
	aV = 128
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aV)
	N = L + 1
	aA = l2 + base.I64_extend_i32_u(l4)
	o = base.I32_wrap_i64(aA)
	p = (55 - o) & 63
	if p == 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	base.MemoryFill(m, N, int32(0), p)
c:
	O = 65280
	P = 16711680
	s = base.I32_wrap_i64(int64(uint64(aA) >> 29))
	Q = 24
	R = 8
	*(*int64)(unsafe.Add(a, uint32(N+p))) = base.I64_extend_i32_u(o<<27|int32(uint32(o)>>21)&255|int32(uint32(o)>>5)&O|o<<11&P)<<32 | base.I64_extend_i32_u(s<<(uint(Q)%32)|int32(uint32(s)>>(uint(Q)%32))|int32(uint32(s)>>(uint(R)%32))&O|s<<(uint(R)%32)&P)
	Fn8124(m, l1, k, int32(uint32(r+p+9)>>6))
	a = m.M
	m.G0 = k + 128
	goto a
J:
	V = 120
	goto K
F:
	ad = 120
	goto G
z:
	al = 240
	goto A
B:
	am = 248
	goto C
t:
	aq = 240
	goto u
v:
	ar = 248
	goto w
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, H, b, e, n, f, I, o, c, p, J, d, q, r, K, s int32
	var t, u, g, h, v, i, w, x, y, L, N, O, z, A, B, C int32
	var D, P, Q, E, j, R, S, k, F, T, U, l int32
	_ = R
	G = l2
	H = m.G0
	b = H - 48
	m.G0 = b
	switch l3 {
	default:
	case 1:
		e = 324
		goto a
	case 2:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4472
	e = 320
a:
	n = l0 + 332
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if f == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	c = f
e:
	p = l0 + e
	J = 257
	*(*uint16)(unsafe.Add(a, uint32(l1+32))) = uint16(J)
	d = l0
f:
	q = *(*int32)(unsafe.Add(a, uint32(d+516)))
	if q != 0 {
		d = q
		goto f
	}
	r = d + 616
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 1
	t = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = d + 620
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	h = g + s
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = d + 624
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(h) <= uint32(i) {
		x = i
		goto g
	}
	w = i + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	x = w
g:
	y = *(*int32)(unsafe.Add(a, uint32(d+628)))
	if y == 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+34))))
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 6726
	*(*int32)(unsafe.Add(a, uint32(b+40))) = N
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 17052481
	*(*int32)(unsafe.Add(a, uint32(b+32))) = O
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 17063712
	if L != 0 {
		goto i
	}
	z = 17051450
j:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = z
	A = base.B2i32(10 < g) & base.B2i32(y == 1)
	if A != 0 {
		goto k
	}
	B = 17063712
l:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = B
	C = 16
	if A != 0 {
		goto m
	}
	D = g << 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+C))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	Q = m.G0
	E = 16
	j = Q - E
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	R = Fn12717(m, P, 17058760, b)
	a = m.M
	m.G0 = j + E
h:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = 0
	F = 12
	*(*int32)(unsafe.Add(a, uint32(l1+F))) = k
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+F))) = l1
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = T
	if l3 != 0 {
		l = k
		goto b
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+632))) = uint8(U)
	l = k
b:
	m.G0 = b + 48
	return l
c:
	e = 328
	goto a
d:
	o = Fn8243(m, l0, 28, 6719)
	a = m.M
	if o != 0 {
		c = o
		goto e
	}
	l = 1
	goto b
i:
	z = 17051453
	goto j
k:
	B = 17052474
	goto l
m:
	D = C
	goto n
}
func Fn8512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, s, t, u, v, j, k, w, l, n, o, b, f, e, i int32
	var x, y, z, A, p, q, B, r, c, d int32
	g = l2 - l1
	if !(2 <= g) {
		return -1
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto i
	default:
	}
	if h == 0 {
		goto j
	}
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))))
	j = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	w = *(*int32)(unsafe.Add(a, uint32(v<<5|int32(uint32(k)>>3)&28)+uint32(_consts[86])))
	if int32(uint32(w)>>(uint(k)%32))&j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
k:
	b = n
	f = o
l:
	e = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch i + -216 {
	case 0, 1, 2, 3:
		goto g
	case 4, 5, 6, 7:
		c = b
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto b
	case 39:
		goto m
	default:
	}
	if i != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+y))))
	switch z + -6 {
	case 0:
		goto n
	case 1:
		goto g
	default:
		c = b
		d = e
		goto a
	case 12:
		goto o
	case 16, 18, 19, 20, 21:
		goto h
	case 23:
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
e:
	if uint32(g) < 4 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
q:
	if g != 2 {
		goto r
	}
	return -2
f:
	l = 2
	n = l1 + l
	o = l2 - n
	if l <= o {
		goto k
	}
	return -1
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t+72))))
	switch u + -6 {
	case 0:
		goto q
	case 1:
		goto e
	default:
		goto c
	case 3, 4, 15, 24:
		c = l1
		d = 22
		goto a
	case 16, 18:
		goto f
	case 23:
		goto d
	}
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32(s) <= 253 {
		goto d
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
p:
	return -2
o:
	c = b + 2
	d = 28
	goto a
g:
	if 4 <= uint32(f) {
		c = b
		d = e
		goto a
	}
	return -2
n:
	if f != 2 {
		c = b
		d = e
		goto a
	}
	return -2
s:
	return -1
h:
	r = f + -2
	if 1 < r {
		b = b + 2
		f = r
		goto l
	}
	goto s
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))))
	p = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	B = *(*int32)(unsafe.Add(a, uint32(A<<5|int32(uint32(q)>>3)&28)+uint32(_consts[86])))
	if int32(uint32(B)>>(uint(q)%32))&p == 0 {
		c = b
		d = e
		goto a
	}
	goto h
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(x) <= 253 {
		goto b
	}
	c = b
	d = e
	goto a
}
func Fn8824(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, b, S, T, U, f, V, s, W, X, d, t, u, Y, v, Z int32
	var w, aa, x, ab, y, ac, ad, z, g, A, ae, B, af, ag, C, k int32
	var ah, ai, aj, ak, h, D, E, al, am, an, ao, l, F, ap, G, c int32
	var aq, i, n, H, ar, r, I, as, at, J, o, K, L, au, j, av int32
	var aw, p, N, O, q, P, ax, e int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, Q int64
	R = m.G0
	b = R - 144
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&32 != 0 {
		q = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19759534
	U = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 143
	if U != 2 {
		goto e
	}
	z = 20539704
f:
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
g:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	B = Fn586(m, ae, l0, g)
	a = m.M
	if -1 < B {
		goto h
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	C = ag + 88
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	if k == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, _consts[92]))
	if ai == 2 {
		goto j
	}
	aj = 0
	ak = m.G0
	h = ak - 16
	m.G0 = h
	D = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aj
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 143
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	if al != 2 {
		goto k
	}
	Fn4273(m, E)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = D
	an = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if an == am {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = h + 16
j:
	ao = *(*int32)(unsafe.Add(a, _consts[93]))
	if ah == ao {
		goto l
	}
	l = b + 104
	F = 0
	ap = m.G0
	G = 48
	c = ap - G
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(F)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aq)
	Fn11411(m, c+36, c+47)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aH
	m.G0 = c + G
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar != 1 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	I = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if I != 0 {
		goto o
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	J = at + 88
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	if o == as {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
a:
	Fn4156(m, l0, l0, 0)
	a = m.M
	p = 0
p:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		q = p
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		q = p
		goto b
	}
	Fn2144(m, g)
	a = m.M
	q = p
b:
	m.G0 = b + 144
	return q
l:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	P = 8
	ax = m.G0
	e = ax - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + P
	Q = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Q)%64) | base.I64_extend_i32_u(e+P)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Q)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = b + 56
	V = 20539700
	s = b + 8
	W = 0
	X = m.G0
	d = X - 64
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = W
	u = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	ay = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	v = 20539704
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	if Z != 2 {
		goto r
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	Fn4273(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[89])) = t
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aa == w {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 64
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = ad
	goto f
r:
	Fn9145(m, d+24, V, d)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if az == 1 {
		aA = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = aD
		*(*int32)(unsafe.Add(a, uint32(f))) = 1
		goto c
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	ab = *(*int32)(unsafe.Add(a, _consts[90]))
	if ab != 0 {
		goto s
	}
	y = x
t:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	goto c
s:
	y = v
	goto t
h:
	p = base.B2i32(B == 1)
	goto p
i:
	i = b + 104
	n = Fn12722(m, 8)
	a = m.M
	if n != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11406(m, h+4)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765396
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(H)
	goto m
o:
	av = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Fn8567(m, I, av, aw)
	a = m.M
	goto a
n:
	au = m.G0
	j = au - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(j))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16780778, j+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, K, L, o, d, p, N, g, q, r, s, t, O, u, h int32
	var P, Q, v, i, R, S, T, U, e, w, x, V, W, X, Y, j int32
	var y, Z, z, c, aa, f, k, A, l, n, B, C, D, ab, ac, E int32
	var F, G, ad, ae, af, ag, ah, ai, aj, ak, H int32
	var al, am, an, ao, ap, aq, ar, as, I int64
	J = m.G0
	b = J - 112
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	if o == 20198636 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if N&2 == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+440)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		u = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	h = g
h:
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	n = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	if n != 0 {
		goto c
	}
	Fn8802(m, b+64, h)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == -2 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = D
	F = ab
	G = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	I = 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4671))<<(uint(I)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4645))<<(uint(I)%64) | base.I64_extend_i32_u(b+52)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = Fn8682(m, ad, ae, 17051340, b+64)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if !(ag < 1) {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
		Fn12726(m, ah)
		a = m.M
	}
	Fn8816(m, b+8)
	a = m.M
	H = af
l:
	m.G0 = b + 112
	return H
m:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4671))<<32 | base.I64_extend_i32_u(b+4)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = Fn8682(m, ai, aj, 17051380, b+64)
	a = m.M
	H = ak
	goto l
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	v = Q + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if i == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, _consts[92]))
	if S == 2 {
		goto o
	}
	T = 0
	U = m.G0
	e = U - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = T
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 111
	V = *(*int32)(unsafe.Add(a, _consts[92]))
	if V != 2 {
		goto p
	}
	Fn4273(m, x)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = w
	X = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if X == W {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = e + 16
o:
	Y = *(*int32)(unsafe.Add(a, _consts[93]))
	if R == Y {
		goto m
	}
	j = b + 72
	y = 0
	Z = m.G0
	z = 48
	c = Z - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aa)
	Fn11411(m, c+36, c+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ao
	m.G0 = c + z
q:
	l = b + 72
	ap = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	n = 1
	goto j
a:
	h = u
	goto h
g:
	r = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = Fn12692(m, r, 46)
	a = m.M
	if s != 0 {
		goto r
	}
	t = r
s:
	O = Fn3052(m, t)
	a = m.M
	u = O
	goto a
r:
	t = s + 1
	goto s
n:
	f = b + 72
	k = Fn12722(m, 8)
	a = m.M
	if k != 0 {
		goto t
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11406(m, e+4)
	a = m.M
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
	goto q
c:
	E = -1
	F = 29
	G = 19766168
	goto k
}
func Fn9250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, c, o, p, q, r, s, t, h, b, u, e, v, i, j int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, l, N, O, P, Q, f, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, d int32
	var ag int64
	g = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 19611989, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	s = Fn8678(m, c+8, 19612002, 15, l0+12, 4681)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if t == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if u&128 != 0 {
		goto c
	}
	e = 1
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h & e
	if i != 0 {
		goto d
	}
	j = 19630303
e:
	if i != 0 {
		goto f
	}
	k = 3
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, j, k)
	a = m.M
	if y != 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 20110390, 4)
	a = m.M
	if C != 0 {
		d = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19776222, 2)
	a = m.M
	if G != 0 {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = Fn9162(m, H, I, J, K)
	a = m.M
	if L != 0 {
		d = e
		goto a
	}
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if X&128 != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19630533, 2)
	a = m.M
	d = ab
	goto a
c:
	l = 1
	if h&l != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 19630306, 3)
	a = m.M
	if Q != 0 {
		d = l
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	R = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if R != 0 {
		d = f
		goto a
	}
	S = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if S != 0 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = Fn9162(m, T, U, c+16, 19630584)
	a = m.M
	if V != 0 {
		d = f
		goto a
	}
	W = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if W == 0 {
		goto h
	}
	d = 1
	goto a
d:
	j = 19774836
	goto e
f:
	k = 2
	goto g
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19774971, 1)
	a = m.M
	d = af
	goto a
}
func Fn9251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, c, o, p, q, r, s, t, h, b, u, e, v, i, j int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, l, N, O, P, Q, f, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, d int32
	var ag int64
	g = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 19614718, 19)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	s = Fn8678(m, c+8, 19612002, 15, l0+12, 4681)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if t == g {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if u&128 != 0 {
		goto c
	}
	e = 1
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h & e
	if i != 0 {
		goto d
	}
	j = 19630303
e:
	if i != 0 {
		goto f
	}
	k = 3
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, j, k)
	a = m.M
	if y != 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 20110390, 4)
	a = m.M
	if C != 0 {
		d = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19776222, 2)
	a = m.M
	if G != 0 {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = Fn9162(m, H, I, J, K)
	a = m.M
	if L != 0 {
		d = e
		goto a
	}
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if X&128 != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19630533, 2)
	a = m.M
	d = ab
	goto a
c:
	l = 1
	if h&l != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 19630306, 3)
	a = m.M
	if Q != 0 {
		d = l
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(f)
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	R = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if R != 0 {
		d = f
		goto a
	}
	S = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if S != 0 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = Fn9162(m, T, U, c+16, 19630584)
	a = m.M
	if V != 0 {
		d = f
		goto a
	}
	W = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if W == 0 {
		goto h
	}
	d = 1
	goto a
d:
	j = 19774836
	goto e
f:
	k = 2
	goto g
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19774971, 1)
	a = m.M
	d = af
	goto a
}
func Fn9273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, f, g, i, s, t, u, j, v, k, w, x, y, z, l int32
	var A, B, C, D, E, F, c, e, n, o, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, p, h, T, U, V, W, q int32
	var X, Y, Z, aa int64
	r = m.G0
	b = r - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if v&128 == 0 {
				F = Fn9234(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					X = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b))) = X
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn9234(m, g, b+16)
					a = m.M
					if A != 0 {
						c = l
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			n = f<<2 + -4
			o = c
			for {
				if o&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn9234(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn9234(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				p = n + -4
				if p != 0 {
					e = e + 4
					n = p
					o = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		q = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		q = W
	}
	m.G0 = b + 32
	return q
}
func Fn9279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, G, H, i, I, ah, ai, aj, J, j, K, L, k, l, N int32
	var n, O, P, o, Q, f, ak, al, am, an, ao, R, S, T, ap, aq int32
	var ar, U, g, as, d, p, V, at, au, q, r, av, s, W, aw, ax int32
	var t, u, ay, v, X, az, w, aA, aB, aC, aD, aE, e, x, Y, aF int32
	var aG, y, z, aH, A, Z, aI, aJ, B, C, aK, D, aa, aL, E, c int32
	var ab, ac, aM, aN, aO, aP, ad int32
	var aQ, F, aR, ae, af, h, aS int64
	ag = m.G0
	b = ag - 48
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	I = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	J = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19631682, I)
	a = m.M
	if H == 0 {
		ac = J
		goto e
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(i)))
	j = i
	K = H
	L = J
	k = i + 8
	F = (aQ ^ -1) & -9187201950435737472
	l = 0
f:
	if F != 0 {
		o = j
		Q = k
		h = F
		goto g
	}
	N = j
	n = k
h:
	O = n + 8
	P = N + -32
	aR = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = -9187201950435737472
	af = aR & ae
	if af == ae {
		N = P
		n = O
		goto h
	}
	o = P
	Q = O
	h = af ^ -9187201950435737472
g:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o - int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>(uint(f)%32))&60 + -4
	if L&f != 0 {
		c = f
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ak&128 != 0 {
		goto i
	}
	if l&1 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 19774836, 2)
	a = m.M
	if ao == 0 {
		goto b
	}
	c = 1
a:
	ab = K + -1
	if ab != 0 {
		j = o
		K = ab
		L = c
		k = Q
		F = (h + -1) & h
		l = f
		goto f
	}
	ac = c
e:
	if ac != 0 {
		ad = I
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, 19774971, 1)
	a = m.M
	ad = aP
j:
	m.G0 = b + 48
	return ad
b:
	aE = m.G0
	e = aE - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y&33554432 != 0 {
		goto k
	}
	if Y&67108864 != 0 {
		goto l
	}
	aF = Fn8900(m, x, l1)
	a = m.M
	E = aF
c:
	m.G0 = e + 16
	c = E
	goto a
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l&1 != 0 {
		goto m
	}
	T = 1
	ap = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, S, 19775650, T)
	a = m.M
	if aq != 0 {
		c = T
		goto a
	}
m:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	U = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + U
	g = b + 32
	as = m.G0
	d = as - U
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(b+12)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V&33554432 != 0 {
		goto n
	}
	if V&67108864 != 0 {
		goto o
	}
	at = Fn8900(m, p, g)
	a = m.M
	w = at
d:
	m.G0 = d + 16
	if w != 0 {
		c = 1
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19630309, 2)
	a = m.M
	c = aD
	goto a
o:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	t = 9
	u = ax
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+t+-2))) = uint8(ay)
	v = t + -1
	X = int32(uint32(u) >> 4)
	if X != 0 {
		t = v
		u = X
		goto p
	}
	az = Fn9165(m, g, 1, 20106596, 2, d+8+v+-1, 9-v)
	a = m.M
	w = az
	goto d
n:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 9
	r = au
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+q+-2))) = uint8(av)
	s = q + -1
	W = int32(uint32(r) >> 4)
	if W != 0 {
		q = s
		r = W
		goto q
	}
	aw = Fn9165(m, g, 1, 20106596, 2, d+8+s+-1, 9-s)
	a = m.M
	w = aw
	goto d
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	B = 9
	C = aJ
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+B+-2))) = uint8(aK)
	D = B + -1
	aa = int32(uint32(C) >> 4)
	if aa != 0 {
		B = D
		C = aa
		goto r
	}
	aL = Fn9165(m, l1, 1, 20106596, 2, e+8+D+-1, 9-D)
	a = m.M
	E = aL
	goto c
k:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 9
	z = aG
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(aH)
	A = y + -1
	Z = int32(uint32(z) >> 4)
	if Z != 0 {
		y = A
		z = Z
		goto s
	}
	aI = Fn9165(m, l1, 1, 20106596, 2, e+8+A+-1, 9-A)
	a = m.M
	E = aI
	goto c
}
func Fn9285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, b, E, F, h, G, aj, ak, al, H, i, I, J, j, k, K int32
	var l, L, N, n, O, o, am, an, ao, ap, aq, P, Q, R, ar, as int32
	var at, S, f, au, d, T, U, av, p, aw, q, ax, r, ay, s, az int32
	var t, aA, aB, aC, aD, aE, e, V, W, aF, u, aG, v, aH, w, aI int32
	var x, aJ, y, c, X, Y, aK, aL, aM, aN, Z int32
	var aO, z, aP, aa, ab, g, aQ, ac, aR, A, ad, B, ae, af, aS, C int64
	var ag, D, ah int64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	G = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	H = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 19631682, G)
	a = m.M
	if F == 0 {
		Y = H
		goto e
	}
	aO = *(*int64)(unsafe.Add(a, uint32(h)))
	i = h
	I = F
	J = H
	j = h + 8
	z = (aO ^ -1) & -9187201950435737472
	k = 0
f:
	if z != 0 {
		n = i
		O = j
		g = z
		goto g
	}
	K = i
	l = j
h:
	L = l + 8
	N = K + -64
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	aa = -9187201950435737472
	ab = aP & aa
	if ab == aa {
		K = N
		l = L
		goto h
	}
	n = N
	O = L
	g = ab ^ -9187201950435737472
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n - base.I32_wrap_i64(base.I64_ctz(g))&120 + -8
	o = 1
	if J&o != 0 {
		c = o
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if am&128 != 0 {
		goto i
	}
	if k&1 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 19774836, 2)
	a = m.M
	if aq == 0 {
		goto b
	}
	c = 1
a:
	X = I + -1
	if X != 0 {
		i = n
		I = X
		J = c
		j = O
		z = (g + -1) & g
		k = o
		goto f
	}
	Y = c
e:
	if Y != 0 {
		Z = G
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, 19774971, 1)
	a = m.M
	Z = aN
j:
	m.G0 = b + 48
	return Z
b:
	aE = m.G0
	e = aE - 16
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W&33554432 != 0 {
		goto k
	}
	af = *(*int64)(unsafe.Add(a, uint32(V)))
	if W&67108864 != 0 {
		goto l
	}
	aF = Fn9289(m, af, l1)
	a = m.M
	y = aF
c:
	m.G0 = e + 16
	c = y
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&1 != 0 {
		goto m
	}
	R = 1
	ar = *(*int32)(unsafe.Add(a, uint32(P)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19775650, R)
	a = m.M
	if as != 0 {
		c = R
		goto a
	}
m:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	S = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + S
	f = b + 32
	au = m.G0
	d = au - S
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U&33554432 != 0 {
		goto n
	}
	ac = *(*int64)(unsafe.Add(a, uint32(T)))
	if U&67108864 != 0 {
		goto o
	}
	av = Fn9289(m, ac, f)
	a = m.M
	t = av
d:
	m.G0 = d + 16
	if t != 0 {
		c = 1
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19630309, 2)
	a = m.M
	c = aD
	goto a
o:
	r = 17
	B = ac
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(B)&15)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(d+r+-2))) = uint8(ay)
	s = r + -1
	ae = int64(uint64(B) >> 4)
	if ae != 0 {
		r = s
		B = ae
		goto p
	}
	az = Fn9165(m, f, 1, 20106596, 2, d+s+-1, 17-s)
	a = m.M
	t = az
	goto d
n:
	aR = *(*int64)(unsafe.Add(a, uint32(T)))
	p = 17
	A = aR
q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&15)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d+p+-2))) = uint8(aw)
	q = p + -1
	ad = int64(uint64(A) >> 4)
	if ad != 0 {
		p = q
		A = ad
		goto q
	}
	ax = Fn9165(m, f, 1, 20106596, 2, d+q+-1, 17-q)
	a = m.M
	t = ax
	goto d
l:
	w = 17
	D = af
r:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)&15)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(e+w+-2))) = uint8(aI)
	x = w + -1
	ah = int64(uint64(D) >> 4)
	if ah != 0 {
		w = x
		D = ah
		goto r
	}
	aJ = Fn9165(m, l1, 1, 20106596, 2, e+x+-1, 17-x)
	a = m.M
	y = aJ
	goto c
k:
	aS = *(*int64)(unsafe.Add(a, uint32(V)))
	u = 17
	C = aS
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&15)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+-2))) = uint8(aG)
	v = u + -1
	ag = int64(uint64(C) >> 4)
	if ag != 0 {
		u = v
		C = ag
		goto s
	}
	aH = Fn9165(m, l1, 1, 20106596, 2, e+v+-1, 17-v)
	a = m.M
	y = aH
	goto c
}
func Fn9294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, i, f, g, j, t, u, v, k, w, l, x, y, z, A int32
	var n, B, C, D, E, F, G, c, e, o, p, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, d, q, h, U, V, W, X, r int32
	var Y, Z, aa, ab int64
	s = m.G0
	b = s - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 20106744, j)
	a = m.M
	if f != 0 {
		if k != 0 {
			c = j
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				G = Fn9234(m, g, l1)
				a = m.M
				c = G
			} else {
				l = 1
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19775650, l)
				a = m.M
				if A != 0 {
					c = l
				} else {
					Y = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					B = Fn9234(m, g, b+16)
					a = m.M
					if B != 0 {
						c = n
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+16))
						D = *(*int32)(unsafe.Add(a, uint32(b)+20))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						c = F
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			o = f<<2 + -4
			p = c
			for {
				if p&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							d = 1
						} else {
							P = Fn9234(m, e, l1)
							a = m.M
							d = P
						}
					} else {
						aa = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b))) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						J = Fn9234(m, e, b+16)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
							R = *(*int32)(unsafe.Add(a, uint32(b)+20))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							d = T
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				q = o + -4
				if q != 0 {
					e = e + 4
					o = q
					p = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = k
	}
	if h != 0 {
		r = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		r = X
	}
	m.G0 = b + 32
	return r
}
func Fn9295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, n, I, J, K, o, p, e, f, q, r, g, h, s, i int32
	var t, u, j, v, k, w, L, x, y, z, N, O, P, Q, A, B int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, c, C, D, ac, ad int32
	var ae, af, E int32
	var ag, l, ah, F, G, d, ai int64
	H = m.G0
	b = H - 32
	m.G0 = b
	n = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19631682, n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		D = o
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	f = e
	q = o
	r = p
	g = e + 8
	l = (ag ^ -1) & -9187201950435737472
	h = 0
c:
	if l != 0 {
		j = f
		v = g
		d = l
		goto d
	}
	s = f
	i = g
e:
	t = i + 8
	u = s + -128
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	F = -9187201950435737472
	G = ah & F
	if G == F {
		s = u
		i = t
		goto e
	}
	j = u
	v = t
	d = G ^ -9187201950435737472
d:
	k = 1
	if q&k != 0 {
		c = k
		goto a
	}
	w = j - base.I32_wrap_i64(base.I64_ctz(d))<<1&240 + -16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if L&128 != 0 {
		goto f
	}
	if h&1 != 0 {
		goto g
	}
h:
	ab = Fn9296(m, w, l1)
	a = m.M
	c = ab
a:
	C = r + -1
	if C != 0 {
		f = j
		q = c
		r = C
		g = v
		l = (d + -1) & d
		h = k
		goto c
	}
	D = c
b:
	if D != 0 {
		E = n
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19774971, 1)
	a = m.M
	E = af
i:
	m.G0 = b + 32
	return E
g:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19774836, 2)
	a = m.M
	if aa != 0 {
		c = 1
		goto a
	}
	goto h
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h&1 != 0 {
		A = x
		B = y
		goto j
	}
	z = 1
	N = *(*int32)(unsafe.Add(a, uint32(x)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, y, 19775650, z)
	a = m.M
	if O != 0 {
		c = z
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = P
	B = Q
j:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	S = Fn9296(m, w, b+16)
	a = m.M
	if S != 0 {
		c = 1
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630309, 2)
	a = m.M
	c = W
	goto a
}
func Fn9304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, i, f, g, j, v, w, x, k, y, l, n, o, z, A int32
	var p, B, C, D, E, F, G, c, e, q, r, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, d, s, h, U, V, W, X, t int32
	var Y, Z, aa int64
	u = m.G0
	b = u - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i+8)))
	g = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20106744, j)
	a = m.M
	if f != 0 {
		if k != 0 {
			c = j
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				G = Fn9305(m, g, l1)
				a = m.M
				c = G
			} else {
				l = 1
				n = *(*int32)(unsafe.Add(a, uint32(l1)))
				o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(o)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, n, 19775650, l)
				a = m.M
				if A != 0 {
					c = l
				} else {
					p = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
					*(*int32)(unsafe.Add(a, uint32(b))) = n
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					B = Fn9305(m, g, b+16)
					a = m.M
					if B != 0 {
						c = p
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+16))
						D = *(*int32)(unsafe.Add(a, uint32(b)+20))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						c = F
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 16
			q = f<<4 + -16
			r = c
			for {
				if r&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							d = 1
						} else {
							P = Fn9305(m, e, l1)
							a = m.M
							d = P
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b))) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						J = Fn9305(m, e, b+16)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
							R = *(*int32)(unsafe.Add(a, uint32(b)+20))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							d = T
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -16
				if s != 0 {
					e = e + 16
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = k
	}
	if h != 0 {
		t = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		t = X
	}
	m.G0 = b + 32
	return t
}
func Fn9311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, i, u, v, w, j, x, k, l, n, y, z, o int32
	var A, B, C, D, E, F, c, e, p, q, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, r, h, T, U, V, W, s int32
	var X, Y, Z int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				F = Fn9313(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(n)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn9313(m, g, b+16)
					a = m.M
					if A != 0 {
						c = o
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			p = f<<2 + -4
			q = c
			for {
				if q&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn9313(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn9313(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -4
				if r != 0 {
					e = e + 4
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		s = W
	}
	m.G0 = b + 32
	return s
}
func Fn9318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, F, G, i, H, ai, aj, ak, I, j, J, K, k, l, L int32
	var n, N, O, o, P, p, f, al, am, an, ao, ap, Q, R, S, aq int32
	var ar, as, T, g, at, d, U, V, au, av, q, r, aw, s, W, ax int32
	var t, u, ay, v, X, az, w, aA, aB, aC, aD, aE, e, Y, Z, aF int32
	var aG, x, y, aH, z, aa, aI, A, B, aJ, C, ab, aK, D, c, ac int32
	var ad, aL, aM, aN, aO, ae int32
	var aP, E, aQ, af, ag, h, aR int64
	ah = m.G0
	b = ah - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	H = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	I = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19631682, H)
	a = m.M
	if G == 0 {
		ad = I
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(i)))
	j = i
	J = G
	K = I
	k = i + 8
	E = (aP ^ -1) & -9187201950435737472
	l = 0
f:
	if E != 0 {
		o = j
		P = k
		h = E
		goto g
	}
	L = j
	n = k
h:
	N = n + 8
	O = L + -32
	aQ = *(*int64)(unsafe.Add(a, uint32(n)))
	af = -9187201950435737472
	ag = aQ & af
	if ag == af {
		L = O
		n = N
		goto h
	}
	o = O
	P = N
	h = ag ^ -9187201950435737472
g:
	p = 1
	if K&p != 0 {
		c = p
		goto a
	}
	f = o - int32(uint32(base.I32_wrap_i64(base.I64_ctz(h)))>>1)&60 + -4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if al&128 != 0 {
		goto i
	}
	if l&1 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 19774836, 2)
	a = m.M
	if ap == 0 {
		goto b
	}
	c = 1
a:
	ac = J + -1
	if ac != 0 {
		j = o
		J = ac
		K = c
		k = P
		E = (h + -1) & h
		l = p
		goto f
	}
	ad = c
e:
	if ad != 0 {
		ae = H
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, 19774971, 1)
	a = m.M
	ae = aO
j:
	m.G0 = b + 32
	return ae
b:
	aE = m.G0
	e = aE - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y&33554432 != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y&67108864 != 0 {
		goto l
	}
	aF = Fn9320(m, Z, l1)
	a = m.M
	D = aF
c:
	m.G0 = e + 16
	c = D
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l&1 != 0 {
		goto m
	}
	S = 1
	aq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, R, 19775650, S)
	a = m.M
	if ar != 0 {
		c = S
		goto a
	}
m:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	T = 16
	g = b + T
	at = m.G0
	d = at - T
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U&33554432 != 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if U&67108864 != 0 {
		goto o
	}
	au = Fn9320(m, V, g)
	a = m.M
	w = au
d:
	m.G0 = d + 16
	if w != 0 {
		c = 1
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19630309, 2)
	a = m.M
	c = aD
	goto a
o:
	t = V
	u = 9
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+u+-2))) = uint8(ay)
	v = u + -1
	X = int32(uint32(t) >> 4)
	if X != 0 {
		t = X
		u = v
		goto p
	}
	az = Fn9165(m, g, 1, 20106596, 2, d+8+v+-1, 9-v)
	a = m.M
	w = az
	goto d
n:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 9
	r = av
q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+q+-2))) = uint8(aw)
	s = q + -1
	W = int32(uint32(r) >> 4)
	if W != 0 {
		q = s
		r = W
		goto q
	}
	ax = Fn9165(m, g, 1, 20106596, 2, d+8+s+-1, 9-s)
	a = m.M
	w = ax
	goto d
l:
	A = Z
	B = 9
r:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+B+-2))) = uint8(aJ)
	C = B + -1
	ab = int32(uint32(A) >> 4)
	if ab != 0 {
		A = ab
		B = C
		goto r
	}
	aK = Fn9165(m, l1, 1, 20106596, 2, e+8+C+-1, 9-C)
	a = m.M
	D = aK
	goto c
k:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	x = 9
	y = aG
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+x+-2))) = uint8(aH)
	z = x + -1
	aa = int32(uint32(y) >> 4)
	if aa != 0 {
		x = z
		y = aa
		goto s
	}
	aI = Fn9165(m, l1, 1, 20106596, 2, e+8+z+-1, 9-z)
	a = m.M
	D = aI
	goto c
}
func Fn9334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, o, p, i, c, q, f, r, s, t, u, j, v, w, x int32
	var y, h, z, A, B, C, D, E, e, F, G, H, I, J, K, k int32
	var L, g, N, O, P, Q, R, S, T, l, d, U int32
	var V, W, X, Y int64
	n = m.G0
	b = n - 32
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o != 0 {
		d = 1
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if p != 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if q&128 != 0 {
		goto e
	}
	f = 1
	if i&f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19774836, 2)
	a = m.M
	if u == 0 {
		goto b
	}
	d = f
a:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	m.G0 = b + 32
	return l0
c:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(k)
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if N&128 != 0 {
		goto f
	}
	O = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, g)
	a = m.M
	if O != 0 {
		d = k
		goto a
	}
g:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(l)
	d = l
	goto a
b:
	G = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	if G != 0 {
		d = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19776222, 2)
	a = m.M
	if K != 0 {
		d = f
		goto a
	}
	goto c
d:
	E = m.G0
	e = E - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 141
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19630361
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19630432
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = 1
	if i&j != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19775650, 1)
	a = m.M
	if y != 0 {
		d = j
		goto a
	}
h:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4
	z = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l1, b+16)
	a = m.M
	if z != 0 {
		d = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19776222, 2)
	a = m.M
	if D != 0 {
		d = h
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4
	P = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
	a = m.M
	if T == 0 {
		goto g
	}
i:
	d = 1
	goto a
}
func Fn9362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, b, r, Z, aa, ab, ac, l, s, A, ad, B, C, D, E, F int32
	var G, ae, t, u, H, I, J, af, ag, ah, ai, g, c, aj, d, ak int32
	var al, K, L, n, N, O, P, v, f, o, w, x, am, an, ao, ap int32
	var Q, aq, ar, R, S, T, as, at, p, j, h, au, av, U, q, V int32
	var W, aw, ax, ay, i, k, az, y, aA, aB, aC, z, aD, e, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, X, aO, aP int64
	_, _ = ad, aA
	Y = m.G0
	b = Y - 128
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	if r <= -1 {
		goto h
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = r + 1
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aa == Z {
		goto i
	}
	ab = 0
	ac = m.G0
	l = ac - 16
	m.G0 = l
	s = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if s == 1 {
		goto j
	}
	A = s
k:
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(A)
	if s != 1 {
		goto a
	}
	ad = 0
	B = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(B)
	if B == C {
		goto l
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[98]))
	if E == D {
		goto m
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[99]))
	ae = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, _consts[100])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[98])) = F
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(F)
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
	if ae == 0 {
		goto a
	}
	Fn12725(m, G)
	a = m.M
a:
	m.G0 = l + 16
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn8609(m, b+88, 19594148, l1, l2, b+12, 1)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if aF != 1 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	p = ai
	j = ah
	h = ag
b:
	if p != 1 {
		goto p
	}
	if j != 0 {
		goto q
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	U = av + 88
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = h
	if q == au {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
c:
	y = 0
e:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aB + -1
	m.G0 = b + 128
	return y
r:
	aD = m.G0
	e = aD - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19759420
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = m.G0
	z = aC - 16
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
	A = ab
	goto k
m:
	af = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(af)
	goto a
l:
	Fn10203(m, l+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = az
	aO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(k)+44)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 0
	y = k
	goto e
o:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto r
	}
	c = b + 88
	aj = m.G0
	d = aj - 48
	m.G0 = d
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if al&16 != 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, _consts[101]))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = K + 1
v:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
w:
	n = Fn12722(m, 8)
	a = m.M
	if n == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	x = O
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.G0 = d + 48
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto y
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Fn8641(m, b+24, 20110394, 7, b+56)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = ap
	j = ao
	h = an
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
		aG = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aG
		v = d + 16
		aH = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = aI
		aJ = *(*int64)(unsafe.Add(a, uint32(v)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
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
	o = Fn12722(m, f)
	a = m.M
	if o == 0 {
		goto z
	}
	if f == 0 {
		w = o
		goto g
	}
	base.MemoryCopy(m, o, P, f)
	w = o
	goto g
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	X = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	aq = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn8599(m, b+88, aq, l0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar != 1 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+120))
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		p = T
		j = S
		h = R
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn12726(m, at)
	a = m.M
	p = T
	j = S
	h = R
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
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, c, aj, ak, G, al, am, an, d, H, I, ao, n, o, ap, aq int32
	var j, ar, J, p, x, K, L, y, q, z, g, as, r, A, at, au int32
	var s, av, N, k, B, O, C, aw, ax, P, ay, az, aA, l, aB, aC int32
	var e, D, aD, aE, aF, Q, R, aG, E, aH, aI, S, t, aJ, aK, aL int32
	var aM, h, T, U, aN, aO, aP, aQ, u, V, aR, W, b, aS, X, Y int32
	var i, v, Z, w, aa, ab, ac, ad int32
	var f, ae, af, F, ag, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, ah int64
	var a5 float64
	_ = ar
	ai = m.G0
	c = ai - 96
	m.G0 = c
	if -1 < l3 {
		goto m
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ak, 16907809)
	a = m.M
	d = aj
d:
	if d == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if H < 0 {
		goto o
	}
	I = 1
p:
	switch I {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1029 < uint64(f+5) {
		goto t
	}
	g = base.I32_wrap_i64(f)<<4 + 20252432
b:
	if g != 0 {
		e = g
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if l2 != 0 {
		G = 0
		al = Fn3050(m, l2, l3, 1, G, G)
		a = m.M
		d = al
		goto d
	}
	if l3 == 0 {
		d = 20275416
		goto d
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, an, 16907861)
	a = m.M
	d = am
	goto d
a:
	m.G0 = c + 96
	return
f:
	Fn2144(m, d)
	a = m.M
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto a
	}
	goto f
i:
	w = c + 56
	a1 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	ah = 1
	goto g
v:
	i = c + 56
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aX = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y == 0 {
		goto f
	}
	goto a
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if aD&32 != 0 {
		goto y
	}
	if D == 20193232 {
		goto z
	}
	aE = Fn2627(m, D, 20193232)
	a = m.M
	if aE == 0 {
		goto A
	}
z:
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aF, 16792923)
	a = m.M
	E = -1
j:
	if -1 < E {
		ah = 0
		goto g
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	S = aI + 88
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aH
	if t == 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[92]))
	if aK == 2 {
		goto B
	}
	aL = 0
	aM = m.G0
	h = aM - 16
	m.G0 = h
	T = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aL
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 95
	aN = *(*int32)(unsafe.Add(a, _consts[92]))
	if aN != 2 {
		goto C
	}
	Fn4273(m, U)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = T
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aP == aO {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = h + 16
B:
	aQ = *(*int32)(unsafe.Add(a, _consts[93]))
	if aJ == aQ {
		goto u
	}
	u = c + 56
	V = 0
	aR = m.G0
	W = 48
	b = aR - W
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(V)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aS)
	Fn11411(m, b+36, b+47)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = aW
	m.G0 = b + W
	goto i
q:
	Fn8835(m, c+8, l4)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB != 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = aC
	goto c
s:
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if -1 < C {
		goto D
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ax, 16907809)
	a = m.M
	l = aw
e:
	if l != 0 {
		e = l
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	as = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	if A == as {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20]))) = au + -1
	k = A
l:
	Fn2197(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = a5
	B = k
F:
	if B != 0 {
		e = B
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = H ^ -2147483648
	goto p
t:
	if 2147483646 < uint64(f+1073741823) {
		goto G
	}
	ao = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if o == ao {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = aq + -1
	Fn2197(m, o)
	a = m.M
	p = o
I:
	x = base.I32_wrap_i64(f)
	K = x >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = x ^ K - K
	L = 8
	*(*int32)(unsafe.Add(a, uint32(p+L))) = int32(uint32(x)>>30)&2 | L
	g = p
	goto b
G:
	ae = f >> 63
	af = f ^ ae - ae
	if uint64(af) < 1152921504606846976 {
		goto J
	}
	y = 3
K:
	q = Fn1646(m, y)
	a = m.M
	if q != 0 {
		goto L
	}
	g = 0
	goto b
H:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		ar = Fn4137(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = J + 1
M:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = y<<3 | base.I32_wrap_i64(int64(uint64(f)>>62))&2
	z = q + 12
	F = af
N:
	*(*int32)(unsafe.Add(a, uint32(z))) = base.I32_wrap_i64(F) & 1073741823
	ag = int64(uint64(F) >> 30)
	if ag != 0 {
		z = z + 4
		F = ag
		goto N
	}
	g = q
	goto b
J:
	y = 2
	goto K
E:
	s = Fn2372(m, 16)
	a = m.M
	if s == 0 {
		av = Fn4137(m)
		a = m.M
		B = av
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20182860
	N = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < N {
		k = s
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = N + 1
	k = s
	goto l
D:
	if O != 0 {
		P = 0
		ay = Fn3050(m, O, C, 1, P, P)
		a = m.M
		l = ay
		goto e
	}
	if C == 0 {
		l = 20275416
		goto e
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aA, 16907861)
	a = m.M
	l = az
	goto e
y:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
O:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
P:
	aG = Fn1792(m, l1, d, e)
	a = m.M
	E = aG
	goto j
A:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto j
C:
	Fn11406(m, h+4)
	a = m.M
	goto k
w:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Z)
	goto i
}
func Fn9427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, ap, b, aq, ar, as, at, i, J, K, au, av, aw, ax, L, N int32
	var ay, e, az, aA, O, q, aB, aC, aD, aE, l, P, Q, aF, aG, aH int32
	var aI, C, r, R, aJ, c, aK, aL, n, s, S, T, t, f, aM, aN int32
	var U, u, aO, aP, aQ, aR, o, V, W, aS, aT, aU, aV, v, X, aW int32
	var Y, d, aX, aY, g, aZ, a0, Z, aa, w, ab, ac, ad, D, j, x int32
	var E, F, ae, af, a1, h, a2, a3, ag, ah, y, ai, aj, ak, G, k int32
	var z, H, I, al, am, p, A, an, B int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	_ = ao
	ao = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	a4 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a4
	aq = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 127
	if aq == 2 {
		L = 20506964
		goto j
	}
	ar = 20506960
	as = 0
	at = m.G0
	i = at - 32
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = as
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = J
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = au
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a5
	av = *(*int32)(unsafe.Add(a, _consts[103]))
	if av != 2 {
		goto k
	}
	Fn4273(m, K)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = J
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ax == aw {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = i + 32
	L = 20506964
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	e = Fn2167(m, N, ay)
	a = m.M
	if e != 0 {
		goto l
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	O = aA + 88
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	if q == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = *(*int32)(unsafe.Add(a, _consts[92]))
	if aC == 2 {
		goto n
	}
	aD = 0
	aE = m.G0
	l = aE - 16
	m.G0 = l
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aD
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 127
	aF = *(*int32)(unsafe.Add(a, _consts[92]))
	if aF != 2 {
		goto o
	}
	Fn4273(m, Q)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = P
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aH == aG {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = l + 16
n:
	aI = *(*int32)(unsafe.Add(a, _consts[93]))
	if aB == aI {
		goto p
	}
	C = 48
	r = b + C
	R = 0
	aJ = m.G0
	c = aJ - C
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(R)
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aK)
	Fn11411(m, c+36, c+47)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = a9
	m.G0 = c + C
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = aL
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	t = b + 48
	ba = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	f = Fn2153(m, T)
	a = m.M
	if f != 0 {
		goto r
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	U = aN + 88
	u = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aM
	if u == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aP = *(*int32)(unsafe.Add(a, _consts[92]))
	if aP == 2 {
		goto t
	}
	aQ = 0
	aR = m.G0
	o = aR - 16
	m.G0 = o
	V = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aQ
	W = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 127
	aS = *(*int32)(unsafe.Add(a, _consts[92]))
	if aS != 2 {
		goto u
	}
	Fn4273(m, W)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = V
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aU == aT {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = o + 16
t:
	aV = *(*int32)(unsafe.Add(a, _consts[93]))
	if aO == aV {
		goto v
	}
	v = b + 88
	X = 0
	aW = m.G0
	Y = 48
	d = aW - Y
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(X)
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aX)
	Fn11411(m, d+36, d+47)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bh
	m.G0 = d + Y
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = b + 88
	bq = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
a:
	Fn8816(m, b)
	a = m.M
b:
	m.G0 = b + 128
	return
k:
	Fn8670(m, ar, i+8)
	a = m.M
	goto c
v:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = b + 88
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a1 = m.G0
	h = a1 - 48
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+87)))
	if a3&16 != 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = ag + 1
z:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
A:
	y = Fn12722(m, 8)
	a = m.M
	if y == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ai)
	I = aj
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = h + 48
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
l:
	aY = m.G0
	g = aY - 48
	m.G0 = g
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+87)))
	if a0&16 != 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, _consts[101]))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = Z + 1
D:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
E:
	w = Fn12722(m, 8)
	a = m.M
	if w == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ab)
	F = ac
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = g + 48
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
m:
	n = b + 48
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11406(m, l+4)
	a = m.M
	goto d
H:
	T = N
	goto q
G:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(S)
	goto H
u:
	Fn11406(m, o+4)
	a = m.M
	goto e
I:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	ad = Fn3114(m, e, g+44)
	a = m.M
	if ad == 0 {
		Fn8616(m, g+8)
		a = m.M
		bi = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
		D = g + 16
		bj = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
		bk = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
		bl = *(*int64)(unsafe.Add(a, uint32(D)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bl
		F = 1
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if j != 0 {
		goto J
	}
	E = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	F = 0
	goto g
J:
	x = Fn12722(m, j)
	a = m.M
	if x == 0 {
		goto I
	}
	if j == 0 {
		E = x
		goto h
	}
	base.MemoryCopy(m, x, ad, j)
	E = x
	goto h
K:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	ak = Fn3114(m, f, h+44)
	a = m.M
	if ak == 0 {
		Fn8616(m, h+8)
		a = m.M
		bm = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
		G = h + 16
		bn = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bn
		bo = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo
		bp = *(*int64)(unsafe.Add(a, uint32(G)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bp
		I = 1
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if k != 0 {
		goto L
	}
	H = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	I = 0
	goto f
L:
	z = Fn12722(m, k)
	a = m.M
	if z == 0 {
		goto K
	}
	if k == 0 {
		H = z
		goto i
	}
	base.MemoryCopy(m, z, ak, k)
	H = z
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(an)
	goto w
}
func Fn9646(m *base.Module, l0 int32) {
	a := m.M
	var b, f, p, c, g, q, r, d, e, h, i, j, s, t, u, k int32
	var l, n, v, w, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = p
	g = f
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(q < 1) {
		r = *(*int32)(unsafe.Add(a, uint32(c+4)))
		Fn12726(m, r)
		a = m.M
	}
	d = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e < 0 {
		goto d
	}
	h = 3
e:
	switch h {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto a
	}
	Fn9646(m, c+20)
	a = m.M
a:
	n = g + -1
	if n != 0 {
		c = c + 32
		g = n
		goto c
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn12726(m, w)
		a = m.M
	}
	if b == -1 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + -1
	if o == 1 {
		Fn12726(m, b)
		a = m.M
	}
i:
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + -1
	if l != 1 {
		goto a
	}
	Fn9647(m, c+20)
	a = m.M
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t < 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, u)
	a = m.M
	goto a
f:
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12725(m, s)
	a = m.M
	goto a
d:
	h = e ^ -2147483648
	goto e
}
func Fn9647(m *base.Module, l0 int32) {
	a := m.M
	var d, j, G, b, k, h, l, n, o, e, p, H, g, q, I, J int32
	var r, K, L, s, N, O, P, t, u, f, v, Q, c, w, i, x int32
	var y, z, R, S, T, A, B, C, U, V, D, E, W, X, F int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(d)+12))
		b = G + 4
		k = j
		for {
			h = *(*int32)(unsafe.Add(a, uint32(b+-4)))
			if h < 0 {
				l = h ^ -2147483648
			} else {
				l = 3
			}
			switch l {
			case 0, 1, 2, 4:
			case 3:
				if h == 0 {
				} else {
					N = *(*int32)(unsafe.Add(a, uint32(b)))
					Fn12726(m, N)
					a = m.M
				}
			case 5:
				O = *(*int32)(unsafe.Add(a, uint32(b)))
				if O < 1 {
				} else {
					P = *(*int32)(unsafe.Add(a, uint32(b+4)))
					Fn12726(m, P)
					a = m.M
				}
			case 6:
				t = *(*int32)(unsafe.Add(a, uint32(b)))
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
				if u != 1 {
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(b)))
					v = *(*int32)(unsafe.Add(a, uint32(f)+16))
					if v == 0 {
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
						c = Q + 4
						w = v
						for {
							i = *(*int32)(unsafe.Add(a, uint32(c+-4)))
							if i < 0 {
								x = i ^ -2147483648
							} else {
								x = 3
							}
							switch x {
							case 0, 1, 2, 4:
							case 3:
								if i == 0 {
								} else {
									R = *(*int32)(unsafe.Add(a, uint32(c)))
									Fn12725(m, R)
									a = m.M
								}
							case 5:
								S = *(*int32)(unsafe.Add(a, uint32(c)))
								if S < 1 {
								} else {
									T = *(*int32)(unsafe.Add(a, uint32(c+4)))
									Fn12725(m, T)
									a = m.M
								}
							case 6:
								A = *(*int32)(unsafe.Add(a, uint32(c)))
								B = *(*int32)(unsafe.Add(a, uint32(A)))
								*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
								if B != 1 {
								} else {
									Fn9647(m, c)
									a = m.M
								}
							default:
								y = *(*int32)(unsafe.Add(a, uint32(c)))
								z = *(*int32)(unsafe.Add(a, uint32(y)))
								*(*int32)(unsafe.Add(a, uint32(y))) = z + -1
								if z != 1 {
								} else {
									Fn9646(m, c)
									a = m.M
								}
							}
							C = w + -1
							if C != 0 {
								c = c + 16
								w = C
								continue
							}
							break
							break
						}
					}
					U = *(*int32)(unsafe.Add(a, uint32(f)+8))
					if U == 0 {
					} else {
						V = *(*int32)(unsafe.Add(a, uint32(f)+12))
						Fn12725(m, V)
						a = m.M
					}
					if f == -1 {
					} else {
						D = *(*int32)(unsafe.Add(a, uint32(f)+4))
						*(*int32)(unsafe.Add(a, uint32(f)+4)) = D + -1
						if D != 1 {
						} else {
							Fn12725(m, f)
							a = m.M
						}
					}
				}
			default:
				n = *(*int32)(unsafe.Add(a, uint32(b)))
				o = *(*int32)(unsafe.Add(a, uint32(n)))
				*(*int32)(unsafe.Add(a, uint32(n))) = o + -1
				if o != 1 {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(b)))
					p = *(*int32)(unsafe.Add(a, uint32(e)+16))
					if p == 0 {
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(e)+12))
						g = H
						q = p
						for {
							I = *(*int32)(unsafe.Add(a, uint32(g)))
							if I < 1 {
							} else {
								J = *(*int32)(unsafe.Add(a, uint32(g+4)))
								Fn12725(m, J)
								a = m.M
							}
							Fn11349(m, g+16)
							a = m.M
							r = q + -1
							if r != 0 {
								g = g + 32
								q = r
								continue
							}
							break
							break
						}
					}
					K = *(*int32)(unsafe.Add(a, uint32(e)+8))
					if K == 0 {
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(e)+12))
						Fn12725(m, L)
						a = m.M
					}
					if e == -1 {
					} else {
						s = *(*int32)(unsafe.Add(a, uint32(e)+4))
						*(*int32)(unsafe.Add(a, uint32(e)+4)) = s + -1
						if s != 1 {
						} else {
							Fn12725(m, e)
							a = m.M
						}
					}
				}
			}
			E = k + -1
			if E != 0 {
				b = b + 16
				k = E
				continue
			}
			break
			break
		}
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(d)+12))
		Fn12726(m, X)
		a = m.M
	}
	if d == -1 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = F + -1
		if F != 1 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
	}
	return
}
func Fn9659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, p, C, e, D, q, k, f, r, s, c, t, d, u, E int32
	var l, F, G, n, v, H, I, J, K, g, h, i, j, w, x, L int32
	var N, o, y int32
	var z, A, O, P, Q, R, S int64
	B = m.G0
	b = B - 48
	m.G0 = b
	Fn9666(m, b+8, l1)
	a = m.M
	p = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if C != p {
		goto b
	}
	x = p
	A = 0
c:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[89]))
	if N <= L {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	m.G0 = b + 48
	return
d:
	Fn8594(m, 19765812, 145, 19619792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8571(m, 8, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if e != 0 {
		goto i
	}
	z = 8
j:
	x = e
	A = base.I64_extend_i32_u(e)<<32 | z
	goto c
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	q = e << 4
	k = Fn12723(m, q)
	a = m.M
	if k == 0 {
		goto h
	}
	f = 0
	r = e
	s = 0
k:
	if e<<4 == f {
		goto l
	}
	c = D + f
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if d != 0 {
		goto o
	}
	u = 0
	g = u
	h = 1
	i = u
a:
	j = k + f
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j+12))) = i
	*(*int32)(unsafe.Add(a, uint32(j+8))) = h
	*(*int32)(unsafe.Add(a, uint32(j+4))) = g
	w = r + -1
	if w != 0 {
		f = f + 16
		r = w
		s = g
		goto k
	}
l:
	z = base.I64_extend_i32_u(k)
	goto j
n:
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	K = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = s
	h = K
	i = J
	goto a
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	if G <= F {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
p:
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = n
	h = H
	i = I
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = Fn12723(m, d)
	a = m.M
	if l == 0 {
		goto g
	}
	if d == 0 {
		goto q
	}
	base.MemoryCopy(m, l, E, d)
q:
	g = d
	h = l
	i = d
	goto a
}
func Fn9706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, b, ah, ai, j, aj, g, e, ak, al, z, A, n, B, C, D int32
	var E, o, am, an, ao, p, y, ap, aq, q, ar, as, at, F, G, au int32
	var H, I, J, av, aw, ax, K, r, ay, az, aA, aB, h, L, N, aC int32
	var aD, aE, aF, s, O, aG, P, c, aH, t, f, aI, u, aJ, aK, aL int32
	var Q, R, aM, S, T, U, aN, aO, aP, V, v, aQ, aR, aS, aT, i int32
	var W, X, aU, aV, aW, aX, w, Y, aY, Z, d, aZ, x, aa, ab int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, ac, k, a9, ba, bb, bc, bd int64
	var be, bf, bg, ad, bh, ae, l, bi, bj, bk, bl, bm, bn, bo, bp, af int64
	ag = m.G0
	b = ag - 48
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if ai&1 != 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < j {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = j + 1
	if j == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, 20189268)
	a = m.M
b:
	aj = m.G0
	g = aj - 48
	m.G0 = g
	e = Fn560(m, l1)
	a = m.M
	if e == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if al&1 != 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = z + 1
q:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
r:
	n = Fn12722(m, 8)
	a = m.M
	if n == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 20189268
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	E = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(D)
	y = E
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	m.G0 = g + 48
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap == 0 {
		goto t
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 48
	return
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = m.G0
	u = aI - 16
	m.G0 = u
	if f != 0 {
		goto u
	}
	Fn4147(m, 16960771, 1635)
	a = m.M
	l = -1
c:
	m.G0 = u + 16
	if l != -1 {
		goto g
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	V = aP + 88
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aO
	if v == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[92]))
	if aR == 2 {
		goto v
	}
	aS = 0
	aT = m.G0
	i = aT - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aS
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 47
	aU = *(*int32)(unsafe.Add(a, _consts[92]))
	if aU != 2 {
		goto w
	}
	Fn4273(m, X)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = W
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aW == aV {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 16
v:
	aX = *(*int32)(unsafe.Add(a, _consts[93]))
	if aQ != aX {
		goto x
	}
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aq = m.G0
	q = aq - 16
	m.G0 = q
	if l1 != 0 {
		goto y
	}
	Fn4147(m, 16960771, 1635)
	a = m.M
	k = -1
d:
	m.G0 = q + 16
	if k != -1 {
		goto i
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	K = ax + 88
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	if r == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, _consts[92]))
	if az == 2 {
		goto z
	}
	aA = 0
	aB = m.G0
	h = aB - 16
	m.G0 = h
	L = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aA
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 47
	aC = *(*int32)(unsafe.Add(a, _consts[92]))
	if aC != 2 {
		goto A
	}
	Fn4273(m, N)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = L
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aE == aD {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = h + 16
z:
	aF = *(*int32)(unsafe.Add(a, _consts[93]))
	if ay != aF {
		goto B
	}
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = g + 8
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	y = 1
	goto f
C:
	Fn8566(m, g+8)
	a = m.M
	goto k
D:
	Fn8565(m, g+8, o)
	a = m.M
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	y = 0
	goto f
o:
	o = Fn4125(m)
	a = m.M
	if o == 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, _consts[92]))
	if an == 2 {
		goto E
	}
	Fn8564(m, g+47)
	a = m.M
E:
	ao = *(*int32)(unsafe.Add(a, _consts[93]))
	if am != ao {
		goto D
	}
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto a
B:
	s = b + 8
	O = 0
	aG = m.G0
	P = 48
	c = aG - P
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(O)
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aH)
	Fn11411(m, c+36, c+47)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bc
	m.G0 = c + P
	t = b + 8
	bd = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	ad = 1
	goto l
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	ad = 0
	goto l
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&1 == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, at, 16951298)
		a = m.M
		k = -1
		goto d
	}
	F = 8
	G = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	if !(uint32(F) < uint32(G&-5)) {
		au = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		k = base.I64_extend_i32_u(au * (1 - G&3))
		goto d
	}
	H = 8
	I = 1
	J = 0
	av = Fn1664(m, l1, q+H, H, I, J, I)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if av < J {
		goto F
	}
	ac = a8
G:
	k = ac
	goto d
F:
	ac = -1
	goto G
A:
	Fn11406(m, h+4)
	a = m.M
	goto j
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
x:
	w = b + 8
	Y = 0
	aY = m.G0
	Z = 48
	d = aY - Z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Y)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aZ)
	Fn11411(m, d+36, d+47)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bl
	m.G0 = d + Z
	x = b + 8
	bm = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	af = 1
	goto m
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	af = 0
	goto m
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&1 == 0 {
		aL = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aL, 16951298)
		a = m.M
		l = -1
		goto c
	}
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(f+Q)))
	if !(uint32(Q) < uint32(R&-5)) {
		aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
		l = base.I64_extend_i32_u(aM * (1 - R&3))
		goto c
	}
	S = 8
	T = 1
	U = 0
	aN = Fn1664(m, f, u+S, S, T, U, T)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aN < U {
		goto H
	}
	ae = bh
I:
	l = ae
	goto c
H:
	ae = -1
	goto I
w:
	Fn11406(m, i+4)
	a = m.M
	goto h
}
func Fn9812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, c, e, p, q, r, s, t, u, i, b, v, f, w, j int32
	var k, l, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, n, O, P, Q, R, g, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, d int32
	var ah int64
	h = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 19611545, 17)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	t = Fn8678(m, c+8, 19610604, 9, e+12, 4766)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if v&128 != 0 {
		goto c
	}
	f = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i & f
	if j != 0 {
		goto d
	}
	k = 19630303
e:
	if j != 0 {
		goto f
	}
	l = 3
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, k, l)
	a = m.M
	if z != 0 {
		d = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 20110390, 4)
	a = m.M
	if D != 0 {
		d = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19776222, 2)
	a = m.M
	if H != 0 {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = Fn9162(m, I, J, K, L)
	a = m.M
	if N != 0 {
		d = f
		goto a
	}
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Y&128 != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19630533, 2)
	a = m.M
	d = ac
	goto a
c:
	n = 1
	if i&n != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 19630306, 3)
	a = m.M
	if R != 0 {
		d = n
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	S = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if S != 0 {
		d = g
		goto a
	}
	T = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = Fn9162(m, U, V, c+16, 19630584)
	a = m.M
	if W != 0 {
		d = g
		goto a
	}
	X = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if X == 0 {
		goto h
	}
	d = 1
	goto a
d:
	k = 19774836
	goto e
f:
	l = 2
	goto g
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 19774971, 1)
	a = m.M
	d = ag
	goto a
}
func Fn9862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, c, e, p, q, r, s, t, u, i, b, v, f, w, j int32
	var k, l, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, n, O, P, Q, R, g, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, d int32
	var ah int64
	h = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, 19611072, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	t = Fn8678(m, c+8, 19600499, 5, e, 4849)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u == h {
		goto b
	}
	d = 1
a:
	m.G0 = c + 32
	return d
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if v&128 != 0 {
		goto c
	}
	f = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i & f
	if j != 0 {
		goto d
	}
	k = 19630303
e:
	if j != 0 {
		goto f
	}
	l = 3
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, k, l)
	a = m.M
	if z != 0 {
		d = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 20110390, 4)
	a = m.M
	if D != 0 {
		d = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19776222, 2)
	a = m.M
	if H != 0 {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = Fn9162(m, I, J, K, L)
	a = m.M
	if N != 0 {
		d = f
		goto a
	}
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Y&128 != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19630533, 2)
	a = m.M
	d = ac
	goto a
c:
	n = 1
	if i&n != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 19630306, 3)
	a = m.M
	if R != 0 {
		d = n
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(g)
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
	S = Fn9216(m, c+16, 20110390, 4)
	a = m.M
	if S != 0 {
		d = g
		goto a
	}
	T = Fn9216(m, c+16, 19776222, 2)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = Fn9162(m, U, V, c+16, 19630584)
	a = m.M
	if W != 0 {
		d = g
		goto a
	}
	X = Fn9216(m, c+16, 19630309, 2)
	a = m.M
	if X == 0 {
		goto h
	}
	d = 1
	goto a
d:
	k = 19774836
	goto e
f:
	l = 2
	goto g
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 19774971, 1)
	a = m.M
	d = ag
	goto a
}
func Fn9900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, f, g, i, s, t, u, j, v, k, w, x, y, z, l int32
	var A, B, C, D, E, F, c, e, n, o, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, p, h, T, U, V, W, q int32
	var X, Y, Z, aa int64
	r = m.G0
	b = r - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if v&128 == 0 {
				F = Fn9808(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					X = *(*int64)(unsafe.Add(a, uint32(l1)))
					l = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
					*(*int64)(unsafe.Add(a, uint32(b))) = X
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn9808(m, g, b+16)
					a = m.M
					if A != 0 {
						c = l
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			n = f<<2 + -4
			o = c
			for {
				if o&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn9808(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn9808(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				p = n + -4
				if p != 0 {
					e = e + 4
					n = p
					o = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		q = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		q = W
	}
	m.G0 = b + 32
	return q
}
func Fn9913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, l, d, n, e, s, t, j, u, f, g, v, w, x int32
	var y, z, k, h, i, A, B, C, D, E, o, p, F, G, H, I int32
	var J, c int32
	var K int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if r == 255 {
		goto b
	}
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if s != 0 {
		c = l
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto c
	}
	j = 1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, j)
	a = m.M
	if u != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 64
	f = 4863
	g = 2
	v = Fn9314(m, l1, 19613182, 20, 19581032, 11, l0, f, 19949790, g, l0+16, f, 19938421, g, l0+32, f, 19581043, g, l0+48, f, 19581045, g, b+28, 4864)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	o = w
	p = y
d:
	F = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, 19775928, 1)
	a = m.M
	c = F
a:
	m.G0 = b + 48
	return c
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 20102543, 4)
	a = m.M
	c = J
	goto a
c:
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if z != 0 {
		c = l
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 64
	h = 4863
	i = 2
	A = Fn9314(m, b+28, 19613182, 20, 19581032, 11, l0, h, 19949790, i, l0+16, h, 19938421, i, l0+32, h, 19581043, i, l0+48, h, 19581045, i, b+44, 4864)
	a = m.M
	if A != 0 {
		c = k
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
	a = m.M
	if E != 0 {
		c = k
		goto a
	}
	o = d
	p = e
	goto d
}
func Fn9923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, g, v, h, w, x, i, y, z, A, B, C, D, E, F int32
	var G, H, j, k, l, I, J, K, L, e, N, O, n, o, p, P int32
	var Q, c, q, R, r, s, t, d, S, T, U, V, W, X, Y, Z int32
	var aa, f int32
	var ab int64
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19618565, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if w != 0 {
		c = 1
	} else {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if x&128 != 0 {
			L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630306, 3)
			a = m.M
			if L != 0 {
				c = 1
			} else {
				ab = *(*int64)(unsafe.Add(a, uint32(l1)))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(e)
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
				N = Fn9216(m, b+16, 19618578, 2)
				a = m.M
				if N != 0 {
					c = e
				} else {
					O = Fn9216(m, b+16, 19776222, 2)
					a = m.M
					if O != 0 {
						c = e
					} else {
						n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
						if n != 0 {
							o = 19617016
						} else {
							o = 19617012
						}
						if n != 0 {
							p = 6
						} else {
							p = 4
						}
						P = Fn9216(m, b+16, o, p)
						a = m.M
						if P != 0 {
							c = e
						} else {
							Q = Fn9216(m, b+16, 19630309, 2)
							a = m.M
							c = Q
						}
					}
				}
			}
		} else {
			i = 1
			y = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630303, 3)
			a = m.M
			if y != 0 {
				c = i
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(l1)))
				A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19618578, 2)
				a = m.M
				if C != 0 {
					c = i
				} else {
					D = *(*int32)(unsafe.Add(a, uint32(l1)))
					E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					F = *(*int32)(unsafe.Add(a, uint32(E)+12))
					G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19776222, 2)
					a = m.M
					if G != 0 {
						c = i
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(l1)))
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
						if j != 0 {
							k = 19617016
						} else {
							k = 19617012
						}
						if j != 0 {
							l = 6
						} else {
							l = 4
						}
						I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						J = *(*int32)(unsafe.Add(a, uint32(I)+12))
						K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, k, l)
						a = m.M
						c = K
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(q)
	R = Fn8678(m, b+8, 19618580, 10, b+4, 4865)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	t = r | s
	if r != q {
		f = t
	} else {
		if s&1 != 0 {
			f = t
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(R)))
			S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if S&128 != 0 {
				X = *(*int32)(unsafe.Add(a, uint32(d)))
				Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
				Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
				aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19774971, 1)
				a = m.M
				f = aa
			} else {
				T = *(*int32)(unsafe.Add(a, uint32(d)))
				U = *(*int32)(unsafe.Add(a, uint32(d)+4))
				V = *(*int32)(unsafe.Add(a, uint32(U)+12))
				W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630533, 2)
				a = m.M
				f = W
			}
		}
	}
	m.G0 = b + 32
	return f & 1
}
func Fn9930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, l, d, n, g, s, t, j, u, e, h, v, w, x int32
	var y, z, k, f, i, A, B, C, D, E, o, p, F, G, H, I int32
	var J, c int32
	var K int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == -1 {
		goto b
	}
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if s != 0 {
		c = l
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto c
	}
	j = 1
	u = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, j)
	a = m.M
	if u != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 64
	e = 2
	h = 4871
	v = Fn9314(m, l1, 19614088, 15, 19949790, e, l0, h, 19938421, e, l0+16, h, 19581043, e, l0+32, h, 19581045, e, l0+48, h, 19614103, e, b+28, 4872)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	o = w
	p = y
d:
	F = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, 19775928, 1)
	a = m.M
	c = F
a:
	m.G0 = b + 48
	return c
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, 20102543, 4)
	a = m.M
	c = J
	goto a
c:
	z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if z != 0 {
		c = l
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 64
	f = 2
	i = 4871
	A = Fn9314(m, b+28, 19614088, 15, 19949790, f, l0, i, 19938421, f, l0+16, i, 19581043, f, l0+32, i, 19581045, f, l0+48, i, 19614103, f, b+44, 4872)
	a = m.M
	if A != 0 {
		c = k
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
	a = m.M
	if E != 0 {
		c = k
		goto a
	}
	o = d
	p = g
	goto d
}
func Fn9931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, j, d, k, e, v, w, f, x, l, g, n, y, z int32
	var A, B, C, h, o, p, i, q, D, E, F, G, H, r, s, I int32
	var J, K, L, N, c int32
	var O int64
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 2 {
		goto b
	}
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto c
	}
	f = 1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if x != 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = 4
	g = 4869
	n = 6
	y = Fn9314(m, l1, 19613804, l, 19600883, l, l0+12, g, 19600860, n, l0+13, g, 19600866, n, l0+14, g, 19600872, 11, l0+8, 4637, 19613808, 9, b+28, 4865)
	a = m.M
	if y != 0 {
		c = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = z
	s = B
d:
	I = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, r, 19775928, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 48
	return c
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 20102543, 4)
	a = m.M
	c = N
	goto a
c:
	C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if C != 0 {
		c = j
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	o = 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	p = 4
	i = 4869
	q = 6
	D = Fn9314(m, b+28, 19613804, p, 19600883, p, l0+o, i, 19600860, q, l0+13, i, 19600866, q, l0+14, i, 19600872, 11, l0+8, 4637, 19613808, 9, b+44, 4865)
	a = m.M
	if D != 0 {
		c = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19630309, 2)
	a = m.M
	if H != 0 {
		c = h
		goto a
	}
	r = d
	s = e
	goto d
}
func Fn9932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, l, d, n, e, t, u, j, v, f, g, w, x, y int32
	var z, A, k, o, h, i, B, C, D, E, F, p, q, G, H, I int32
	var J, K, c int32
	var L int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == -1 {
		goto b
	}
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if t != 0 {
		c = l
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u&128 != 0 {
		goto c
	}
	j = 1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, j)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = 2
	g = 4873
	w = Fn9314(m, l1, 19614052, 15, 19949790, f, l0+12, g, 19938421, f, l0+18, g, 19581043, f, l0+24, g, 19581045, f, l0+30, g, 19614067, 5, b+28, 4874)
	a = m.M
	if w != 0 {
		c = j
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
		c = l
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	o = 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	h = 2
	i = 4873
	B = Fn9314(m, b+28, 19614052, 15, 19949790, h, l0+o, i, 19938421, h, l0+18, i, 19581043, h, l0+24, i, 19581045, h, l0+30, i, 19614067, 5, b+44, 4874)
	a = m.M
	if B != 0 {
		c = k
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
	a = m.M
	if F != 0 {
		c = k
		goto a
	}
	p = d
	q = e
	goto d
}
func Fn9942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, i, u, v, w, j, x, k, l, n, y, z, o int32
	var A, B, C, D, E, F, c, e, p, q, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, r, h, T, U, V, W, s int32
	var X, Y, Z int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				F = Fn9943(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(n)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn9943(m, g, b+16)
					a = m.M
					if A != 0 {
						c = o
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 8
			p = f<<3 + -8
			q = c
			for {
				if q&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn9943(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn9943(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -8
				if r != 0 {
					e = e + 8
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		s = W
	}
	m.G0 = b + 32
	return s
}
func Fn9991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, i, f, g, j, t, u, v, k, w, l, x, y, z, A int32
	var n, B, C, D, E, F, G, c, e, o, p, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, d, q, h, U, V, W, X, r int32
	var Y, Z, aa, ab int64
	s = m.G0
	b = s - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 20106744, j)
	a = m.M
	if f != 0 {
		if k != 0 {
			c = j
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if w&128 == 0 {
				G = Fn9808(m, g, l1)
				a = m.M
				c = G
			} else {
				l = 1
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19775650, l)
				a = m.M
				if A != 0 {
					c = l
				} else {
					Y = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					B = Fn9808(m, g, b+16)
					a = m.M
					if B != 0 {
						c = n
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+16))
						D = *(*int32)(unsafe.Add(a, uint32(b)+20))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						c = F
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			o = f<<2 + -4
			p = c
			for {
				if p&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							d = 1
						} else {
							P = Fn9808(m, e, l1)
							a = m.M
							d = P
						}
					} else {
						aa = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b))) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						J = Fn9808(m, e, b+16)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
							R = *(*int32)(unsafe.Add(a, uint32(b)+20))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							d = T
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				q = o + -4
				if q != 0 {
					e = e + 4
					o = q
					p = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = k
	}
	if h != 0 {
		r = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		r = X
	}
	m.G0 = b + 32
	return r
}
func Fn10170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var i, e, I, j, J, k, l, n, K, o, L, p, q, r, s, t int32
	var N, u, v, w, x, y, z, A, f, B, g, C, D, O, P, E int32
	var F, h, G, H, a, b, c int32
	if 10 <= uint32(l2) {
		goto c
	}
	i = 1
	a = i
	b = 0
	c = i
a:
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(c)
	*(*uint8)(unsafe.Add(d, uint32(l0+a))) = uint8(b)
	return
c:
	e = 5
	I = int32(*(*uint8)(unsafe.Add(d, uint32(l1))))
	j = (I + -48) & 255
	if !(uint32(j) <= 9) {
		a = 1
		b = e
		c = 1
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+1)))
	k = J + -48
	if !(uint32(k&255) <= 9) {
		a = 1
		b = e
		c = 1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+2)))
	if !(uint32((l+-48)&255) <= 9) {
		a = 1
		b = e
		c = 1
		goto a
	}
	n = 1
	K = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+3)))
	o = K + -48
	if 9 < uint32(o&255) {
		a = n
		b = e
		c = n
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+4)))
	if L != 45 {
		a = 1
		b = 3
		c = 1
		goto a
	}
	p = 6
	q = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+5)))
	if !(uint32((q+-48)&255) <= 9) {
		a = 1
		b = p
		c = 1
		goto a
	}
	r = 1
	s = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+6)))
	if 9 < uint32((s+-48)&255) {
		a = r
		b = p
		c = r
		goto a
	}
	t = 1
	N = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+7)))
	if N != 45 {
		a = t
		b = 3
		c = t
		goto a
	}
	u = 7
	v = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+8)))
	if !(uint32((v+-48)&255) <= 9) {
		a = 1
		b = u
		c = 1
		goto a
	}
	w = 1
	x = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+9)))
	if 9 < uint32((x+-48)&255) {
		a = w
		b = u
		c = w
		goto a
	}
	y = 1
	z = 20
	A = q*10 + s + -16
	f = A & 255
	if !(uint32(f) <= 12) {
		a = y
		b = z
		c = 1
		goto a
	}
	B = 255
	g = k&B*100 + j*1000 + (l*10+32)&254 + o&B
	C = int32(1) << (uint(f) % 32)
	if C&5546 != 0 {
		h = 31
		goto b
	}
	if C&2640 != 0 {
		goto d
	}
	if f != 2 {
		a = y
		b = z
		c = 1
		goto a
	}
	D = g & 65535
	O = base.I32_rem_u_s(D, int32(100))
	if O == 0 {
		goto e
	}
	E = g & 3
f:
	if E != 0 {
		goto g
	}
	F = 29
h:
	h = F
b:
	G = x + v*10
	if uint32((G+-17)&255) < uint32(h) {
		goto i
	}
	H = 1
	a = H
	b = 21
	c = H
	goto a
e:
	P = base.I32_rem_u_s(D, int32(400))
	E = P
	goto f
d:
	h = 30
	goto b
g:
	F = 28
	goto h
i:
	*(*uint8)(unsafe.Add(d, uint32(l0)+4)) = uint8(A)
	*(*uint16)(unsafe.Add(d, uint32(l0)+2)) = uint16(g)
	a = 5
	b = G + -16
	c = 0
	goto a
}
func Fn10342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, f, C, D, p, E, S, F, c, q, G, r, s, T, U int32
	var V, t, H, W, X, Y, g, u, v, w, Z, h, i, aa, d, I int32
	var ab, J, x, ac, ad, ae, af, ag, y, j, z, K, k, ah, A, L int32
	var ai, aj, ak, l, n, al, e, N, am, O, B, an, ao, ap, aq, P int32
	var ar, o int32
	var as, Q, at int64
	R = m.G0
	b = R - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 134217727 {
		goto d
	}
	C = f + 1
	D = C << 4
	p = Fn12723(m, D)
	a = m.M
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if f != 0 {
		goto f
	}
	k = 0
g:
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	if ah <= 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != ak {
		goto a
	}
	l = 4
	n = b + l
	al = m.G0
	e = al - 16
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = N << 1
	if uint32(l) < uint32(O) {
		goto j
	}
	B = l
k:
	Fn8635(m, e+l, N, am, B, 8, 16)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an != 1 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 8, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = f << 4
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = 0
	c = E + S + -16
	q = F
	G = p
	r = F
	s = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	switch T {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[89]))
	if V <= U {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
q:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = t
	u = W
	v = X
	w = 1
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != Z {
		y = G
		goto c
	}
	h = 4
	i = b + h
	aa = m.G0
	d = aa - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = I << 1
	if uint32(h) < uint32(J) {
		goto r
	}
	x = h
s:
	Fn8635(m, d+h, I, ab, x, 8, 16)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac != 1 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = z
	goto g
p:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c+4))))
	Q = 0 - as
	g = s
	u = base.I32_wrap_i64(Q)
	v = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	w = 2
	goto b
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	g = s
	u = Y
	v = 0
	w = 2
	goto b
c:
	j = y + r
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j+12))) = v
	*(*int32)(unsafe.Add(a, uint32(j+8))) = u
	*(*int32)(unsafe.Add(a, uint32(j+4))) = g
	z = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	K = r + 16
	if E != K {
		c = c + -16
		q = z
		G = y
		r = K
		s = g
		goto n
	}
	goto u
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = ag
	goto c
r:
	x = J
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	m.G0 = d + 16
	goto v
a:
	at = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + P
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = ar + k<<4
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	m.G0 = b + 16
	return
j:
	B = O
	goto k
l:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aq
	m.G0 = e + 16
	goto a
}
func Fn10389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, n, H, I, J, K, o, L, N, e, p, q, O, P, Q int32
	var R, r, f, s, d, S, T, t, i, U, V, W, X, g, u, v int32
	var Y, Z, aa, ab, j, w, ac, x, c, ad, h, k, y, z, A, ae int32
	var l, af, ag, B, C, D, ah, E, F int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	_ = I
	G = m.G0
	b = G - 112
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n == 2 {
		goto g
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
a:
	m.G0 = b + 112
	return
g:
	I = 0
	ai = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if J == 2 {
		r = 20504076
		goto h
	}
	K = 20504072
	o = b + 52
	L = 0
	N = m.G0
	e = N - 32
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = L
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	aj = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	P = *(*int32)(unsafe.Add(a, _consts[105]))
	if P != 2 {
		goto i
	}
	Fn4273(m, q)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = p
	R = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if R == Q {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = e + 32
	r = 20504076
h:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	d = Fn873(m, f, b+52, -2147483647, 0)
	a = m.M
	if d != 0 {
		goto c
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	t = T + 88
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if i == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, _consts[92]))
	if V == 2 {
		goto l
	}
	W = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = W
	v = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 111
	Y = *(*int32)(unsafe.Add(a, _consts[92]))
	if Y != 2 {
		goto m
	}
	Fn4273(m, v)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = u
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aa == Z {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = g + 16
l:
	ab = *(*int32)(unsafe.Add(a, _consts[93]))
	if U == ab {
		goto n
	}
	j = b + 72
	w = 0
	ac = m.G0
	x = 48
	c = ac - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(w)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ad)
	Fn11411(m, c+36, c+47)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = an
	m.G0 = c + x
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	if d != 0 {
		goto o
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	l = b + 72
	ao = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	goto a
i:
	Fn8670(m, K, e+8)
	a = m.M
	goto b
n:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = b + 72
	k = Fn12722(m, 8)
	a = m.M
	if k != 0 {
		goto p
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11406(m, g+4)
	a = m.M
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
	goto c
o:
	Fn8690(m, b+8, d)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if af != 1 {
		goto q
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
f:
	Fn2144(m, d)
	a = m.M
	goto a
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(D)
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ah)
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, j, k, c, d, e, r, s, f, l, g, n, h, t, o int32
	var u, v, w, i, x, y, z, A, B int32
	var p, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W int64
	q = m.G0
	b = q - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = 32
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	d = b + 136
	e = b + 32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = b + 56
	l = b + 8 | 4
	g = j
b:
	n = 8
	h = g + n
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4732))<<(uint(p)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4606))<<(uint(p)%64) | C
	Fn8591(m, b+84, 16777341, b+96)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Fn10463(m, b+n, o, u, v, w)
	a = m.M
	if t != 0 {
		Fn12726(m, o)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == -1 {
		goto d
	}
	Fn9637(m, c)
	a = m.M
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
e:
	m.G0 = b + 176
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto e
c:
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	L = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	if i != -1 {
		goto f
	}
	if h != k {
		g = h
		goto b
	}
	goto a
	goto a
}
func Fn10611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, j, k, c, d, e, r, s, f, l, g, n, h, t, o int32
	var u, v, i, w, x, y, z, A int32
	var p, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V int64
	q = m.G0
	b = q - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = 32
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	d = b + 136
	e = b + 32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = b + 56
	l = b + 8 | 4
	g = j
b:
	n = 8
	h = g + n
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4732))<<(uint(p)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4606))<<(uint(p)%64) | B
	Fn8591(m, b+84, 16777341, b+96)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Fn10609(m, b+n, o, u, s, v)
	a = m.M
	if t != 0 {
		Fn12726(m, o)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == -1 {
		goto d
	}
	Fn9637(m, c)
	a = m.M
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
e:
	m.G0 = b + 176
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto e
c:
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	K = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	if i != -1 {
		goto f
	}
	if h != k {
		g = h
		goto b
	}
	goto a
	goto a
}
func Fn10736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, f, p, q, G, d, e, i, H, I, g, r, J, c int32
	var j, s, k, t, K, u, l, n, L, N, O, P, Q, o, v, w int32
	var x, R, y, h, S, T, z, U, A, B, C, D int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	E = m.G0
	b = E - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	V = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	Fn10737(m, b+80, b+40)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 2 {
		goto d
	}
	f = Fn12723(m, 288)
	a = m.M
	if f == 0 {
		goto e
	}
	p = 72
	base.MemoryCopy(m, f, b+80, p)
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = G
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	d = q
	e = f
	i = p
f:
	Fn10737(m, b+184, b+152)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H == 2 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d != I {
		o = e
		goto b
	}
	g = b + 68
	r = 1
	J = m.G0
	c = J - 16
	m.G0 = c
	j = r + d
	if uint32(r) <= uint32(j) {
		goto h
	}
	s = 0
	Fn8633(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 4, 288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 256
	return
i:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != -1 {
		goto i
	}
	A = 0
	B = A
	C = 4
	D = A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == -1 {
		B = d
		C = e
		D = x
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	y = d
	h = e + 20
j:
	S = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(h)))
		Fn12726(m, T)
		a = m.M
	}
	z = y + -1
	if z != 0 {
		y = z
		h = h + 72
		goto j
	}
	if x == 0 {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	goto a
b:
	v = 72
	base.MemoryCopy(m, o+i, b+184, v)
	w = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	d = w
	e = o
	i = i + v
	goto f
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = Q
	goto b
h:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto l
	}
	l = j
m:
	if uint32(l) < uint32(k) {
		goto n
	}
	n = l
o:
	Fn8635(m, c+k, t, K, n, 4, 72)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = u
	goto m
n:
	n = k
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	m.G0 = c + 16
	goto k
}
func Fn10917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, j, k, c, d, e, s, f, l, n, t, g, o, h, u int32
	var p, v, w, x, i, y, z, A, B, C int32
	var q, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X int64
	r = m.G0
	b = r - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = 32
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	d = b + 136
	e = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = b + 56
	l = 4
	n = b + 8 | l
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = j
b:
	o = 8
	h = g + o
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(int32(4732))<<(uint(q)%64) | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4606))<<(uint(q)%64) | D
	Fn8591(m, b+84, 16777341, b+96)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w = *(*int32)(unsafe.Add(a, uint32(t+l)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Fn10915(m, b+o, p, v, w, x)
	a = m.M
	if u != 0 {
		Fn12726(m, p)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == -1 {
		goto d
	}
	Fn9637(m, c)
	a = m.M
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
e:
	m.G0 = b + 176
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto e
c:
	J = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	N = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	if i != -1 {
		goto f
	}
	if h != k {
		g = h
		goto b
	}
	goto a
	goto a
}
func Fn11069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, g, i, v, w, x, j, y, k, l, n, z, A, o int32
	var B, C, D, E, F, G, c, p, e, q, r, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, d, s, h, U, V, W, X, t int32
	var Y, Z, aa int64
	u = m.G0
	b = u - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				G = Fn11070(m, g, l1)
				a = m.M
				c = G
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(n)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if A != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					B = Fn11070(m, g, b+16)
					a = m.M
					if B != 0 {
						c = o
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+16))
						D = *(*int32)(unsafe.Add(a, uint32(b)+20))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						c = F
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			p = 12
			e = g + p
			q = f*p + -12
			r = c
			for {
				if r&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							d = 1
						} else {
							P = Fn11070(m, e, l1)
							a = m.M
							d = P
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b))) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						J = Fn11070(m, e, b+16)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
							R = *(*int32)(unsafe.Add(a, uint32(b)+20))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							d = T
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -12
				if s != 0 {
					e = e + 12
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		t = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		t = X
	}
	m.G0 = b + 32
	return t
}
func Fn11070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, i, u, v, w, j, x, k, l, n, y, z, o int32
	var A, B, C, D, E, F, c, e, p, q, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, r, h, T, U, V, W, s int32
	var X, Y, Z int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				F = Fn11071(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(n)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn11071(m, g, b+16)
					a = m.M
					if A != 0 {
						c = o
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 8
			p = f<<3 + -8
			q = c
			for {
				if q&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn11071(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn11071(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -8
				if r != 0 {
					e = e + 8
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		s = W
	}
	m.G0 = b + 32
	return s
}
func Fn11074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, g, i, v, w, x, j, y, k, l, n, z, A, o int32
	var B, C, D, E, F, G, c, p, e, q, r, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, d, s, h, U, V, W, X, t int32
	var Y, Z, aa int64
	u = m.G0
	b = u - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				G = Fn11856(m, g, l1)
				a = m.M
				c = G
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(n)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if A != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					B = Fn11856(m, g, b+16)
					a = m.M
					if B != 0 {
						c = o
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+16))
						D = *(*int32)(unsafe.Add(a, uint32(b)+20))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						c = F
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			p = 12
			e = g + p
			q = f*p + -12
			r = c
			for {
				if r&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							d = 1
						} else {
							P = Fn11856(m, e, l1)
							a = m.M
							d = P
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b))) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						J = Fn11856(m, e, b+16)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
							R = *(*int32)(unsafe.Add(a, uint32(b)+20))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							d = T
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -12
				if s != 0 {
					e = e + 12
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		t = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		t = X
	}
	m.G0 = b + 32
	return t
}
func Fn11075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, i, u, v, w, j, x, k, l, n, y, z, o int32
	var A, B, C, D, E, F, c, e, p, q, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, r, h, T, U, V, W, s int32
	var X, Y, Z int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				F = Fn11072(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(n)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn11072(m, g, b+16)
					a = m.M
					if A != 0 {
						c = o
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			p = f<<2 + -4
			q = c
			for {
				if q&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn11072(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn11072(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -4
				if r != 0 {
					e = e + 4
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		s = W
	}
	m.G0 = b + 32
	return s
}
func Fn11108(m *base.Module, l0 int32) {
	a := m.M
	var ax, e, c, w, o, f, b, x, y, z, A, B, C, D, E, F int32
	var G, H, p, I, J, ay, az, aA, aB, aC, aD, aE, K, L, q, h int32
	var r, s, aF, g, N, i, O, P, aG, j, t, d, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aH, aI, aJ, aK int32
	var aL, aM, aN, ag, ah, k, u, ai, aj, ak, al, am, an, ao, ap, aq int32
	var v, ar, as, at, aO, aP, aQ, aR, aS, aT, aU, au, av, l, n, aw int32
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto e
	}
	o = 0
	f = e
	b = c
	x = w
f:
	if o == 0 {
		goto g
	}
	h = o
	r = b
	s = f
h:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+50)))
	if uint32(aF) <= uint32(r) {
		goto i
	}
	j = h
	t = r
	d = s
j:
	if d != 0 {
		goto k
	}
	k = j
	u = t + 1
c:
	ai = x + -1
	if ai != 0 {
		o = k
		f = 0
		b = u
		x = ai
		goto f
	}
	l = k
b:
	n = l
l:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if aw == 0 {
		goto m
	}
	Fn12726(m, n)
	a = m.M
	n = aw
	goto l
a:
	return
e:
	if c != 0 {
		goto n
	}
	l = e
	goto b
g:
	y = 0
	if b == y {
		q = f
		goto d
	}
	z = b & 7
	if z == 0 {
		H = b
		p = f
		goto o
	}
	A = b
	B = f
	C = z
p:
	D = -1
	E = A + D
	F = *(*int32)(unsafe.Add(a, uint32(B)+52))
	G = C + D
	if G != 0 {
		A = E
		B = F
		C = G
		goto p
	}
	H = E
	p = F
o:
	if uint32(b) < 8 {
		q = p
		goto d
	}
	I = H
	J = p
q:
	ay = *(*int32)(unsafe.Add(a, uint32(J)+52))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	K = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	L = I + -8
	if L != 0 {
		I = L
		J = K
		goto q
	}
	q = K
d:
	h = q
	r = 0
	s = y
	goto h
i:
	g = h
	N = s
r:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto s
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+48)))
	Fn12726(m, g)
	a = m.M
	P = N + 1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+50)))
	if uint32(O) < uint32(aG) {
		j = i
		t = O
		d = P
		goto j
	}
	g = i
	N = P
	goto r
s:
	Fn12725(m, g)
	a = m.M
	Fn8672(m, 19631636, 43, 19620608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = j + t<<2 + 56
	R = d & 7
	if R != 0 {
		goto t
	}
	aa = j
	ab = Q
	ac = d
u:
	ad = 0
	if uint32(d) < 8 {
		k = aa
		u = ad
		goto c
	}
	ae = ab
	af = ac
v:
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+52))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	ah = af + -8
	if ah != 0 {
		ae = ag + 52
		af = ah
		goto v
	}
	k = ag
	u = ad
	goto c
t:
	S = Q
	T = R
	U = d
w:
	V = -1
	W = U + V
	X = *(*int32)(unsafe.Add(a, uint32(S)))
	Y = X + 52
	Z = T + V
	if Z != 0 {
		S = Y
		T = Z
		U = W
		goto w
	}
	aa = X
	ab = Y
	ac = W
	goto u
n:
	aj = c & 7
	if aj != 0 {
		goto x
	}
	v = e
	ar = c
y:
	if uint32(c) < 8 {
		l = v
		goto b
	}
	as = v
	at = ar
z:
	aO = *(*int32)(unsafe.Add(a, uint32(as)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	au = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	av = at + -8
	if av != 0 {
		as = au
		at = av
		goto z
	}
	l = au
	goto b
x:
	ak = e
	al = c
	am = aj
A:
	an = -1
	ao = al + an
	ap = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	aq = am + an
	if aq != 0 {
		ak = ap
		al = ao
		am = aq
		goto A
	}
	v = ap
	ar = ao
	goto y
m:
	Fn12726(m, n)
	a = m.M
	goto a
	goto a
}
func Fn11349(m *base.Module, l0 int32) {
	a := m.M
	var f, h, i, j, c, k, A, e, l, B, C, n, D, E, o, F int32
	var G, H, p, q, d, r, I, b, s, g, t, u, v, J, K, L int32
	var w, x, y, N, O, z int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f < 0 {
		goto d
	}
	h = 3
e:
	switch h {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = A
	l = k
j:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B < 1 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn12725(m, C)
	a = m.M
k:
	Fn11349(m, e+16)
	a = m.M
	n = l + -1
	if n != 0 {
		e = e + 32
		l = n
		goto j
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12725(m, E)
	a = m.M
l:
	if c == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + -1
	if o != 1 {
		goto b
	}
	Fn12725(m, c)
	a = m.M
b:
	return
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + -1
	if q != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = I + 4
	s = r
n:
	g = *(*int32)(unsafe.Add(a, uint32(b+-4)))
	if g < 0 {
		goto o
	}
	t = 3
p:
	switch t {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	if v != 1 {
		goto a
	}
	Fn9646(m, b)
	a = m.M
a:
	y = s + -1
	if y != 0 {
		b = b + 16
		s = y
		goto n
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn12725(m, O)
	a = m.M
t:
	if d == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z + -1
	if z != 1 {
		goto c
	}
	Fn12725(m, d)
	a = m.M
c:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G < 1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12726(m, H)
	a = m.M
	return
f:
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12726(m, F)
	a = m.M
	return
d:
	h = f ^ -2147483648
	goto e
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	if x != 1 {
		goto a
	}
	Fn9647(m, b)
	a = m.M
	goto a
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K < 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn12725(m, L)
	a = m.M
	goto a
q:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12725(m, J)
	a = m.M
	goto a
o:
	t = g ^ -2147483648
	goto p
}
func Fn11516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, b, w, q, x, y, d, j, z, A, e, f, B, C, D, E int32
	var r, s, k, l, n, g, o, F, p, G, t, H, I, h, i, J int32
	var c, K int32
	var u int64
	v = m.G0
	b = v - 64
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) <= uint32(l4) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int8)(unsafe.Add(a, uint32(x+l4))))
	if y <= -65 {
		goto d
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 64
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	u = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<(uint(u)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4956))<<(uint(u)%64) | base.I64_extend_i32_u(b+36)
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16778523
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8672(m, 19631636, 43, 19767404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
j:
	if uint32(l4) < uint32(d) {
		goto k
	}
	if l4 != d {
		goto c
	}
	h = l2
	i = l3
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	if l4 == q {
		goto i
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(f) {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = f + 1
	if uint32(r) < uint32(e) {
		goto l
	}
	s = r
m:
	k = e + 1
	l = l2
	n = l3
	g = l4
	o = e
n:
	if uint32(d) <= uint32(g) {
		goto o
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(j+g))))
	if -65 < F {
		h = l
		i = n
		goto a
	}
p:
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if o == s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn11517(m, b+48, E, D, b+8, C, B)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H != 0 {
		k = k + 1
		l = G
		n = t
		g = t
		o = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
l:
	s = e
	goto m
o:
	if g == d {
		h = l
		i = n
		goto a
	}
	goto p
c:
	if e == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 1
	goto e
k:
	I = int32(*(*int8)(unsafe.Add(a, uint32(j+l4))))
	if -65 < I {
		h = l2
		i = l3
		goto a
	}
	goto c
	goto c
}
func Fn11550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, o, p, aI, B, aJ, aK, aL, aM, C, D, g, E, F, h, G int64
	var d, H, I, i, J, K, L, N, j, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, q, ai, aj int64
	var k, ak, r, aN int64
	var aO, al, b, am, an, aP, aQ, e, c, ao, f, ap, aq, s, t, ar int32
	var u, v, w, x, as, at, au, av, aw, y, l, ax, ay, aR, az, n int32
	var aA, aB, aS, aC, aT, z, aD, aE, aF, aG, aH int32
	_ = aQ
	A = 0
	o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aO = m.G0
	al = 80
	b = aO - al
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	am = 8
	an = b + am
	Fn9718(m, an, b+76, 4)
	a = m.M
	Fn9718(m, an, l1+am, l2)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + al
	C = aK | aJ<<56
	D = aL ^ C
	g = 16
	E = D + aM
	F = base.I64_rotl(D, g) ^ E
	h = 21
	G = B + aI
	d = 32
	H = F + base.I64_rotl(G, d)
	I = base.I64_rotl(F, h) ^ H
	i = 13
	J = base.I64_rotl(B, i) ^ G
	K = E + J
	L = I + (base.I64_rotl(K, d) ^ 255)
	N = base.I64_rotl(I, g) ^ L
	j = 17
	O = K ^ base.I64_rotl(J, j)
	P = H ^ C + O
	Q = N + base.I64_rotl(P, d)
	R = base.I64_rotl(N, h) ^ Q
	S = P ^ base.I64_rotl(O, i)
	T = S + L
	U = R + base.I64_rotl(T, d)
	V = base.I64_rotl(R, g) ^ U
	W = T ^ base.I64_rotl(S, j)
	X = W + Q
	Y = V + base.I64_rotl(X, d)
	Z = base.I64_rotl(V, h) ^ Y
	aa = base.I64_rotl(W, i) ^ X
	ab = aa + U
	ac = Z + base.I64_rotl(ab, d)
	ad = base.I64_rotl(aa, j) ^ ab
	ae = base.I64_rotl(ad, i) ^ (ad + Y)
	af = ae + ac
	ag = base.I64_rotl(base.I64_rotl(Z, g)^ac, h) ^ base.I64_rotl(ae, j) ^ base.I64_rotl(af, d) ^ af
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aP != 0 {
		goto g
	}
	aQ = Fn11509(m, l0, l0+16)
	a = m.M
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = int64(uint64(ag) >> 25)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = 0
	f = e & base.I32_wrap_i64(ag)
	ap = ao
	aq = ao
	s = 0
h:
	q = *(*int64)(unsafe.Add(a, uint32(c+f)))
	ai = q ^ ah&127*72340172838076673
	aj = (ai ^ -1) & (ai + -72340172838076673) & -9187201950435737472
	if aj == 0 {
		goto c
	}
	k = aj
i:
	t = c + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(k)))>>3)+f)&e)*12
	ar = *(*int32)(unsafe.Add(a, uint32(t+-8)))
	u = *(*int32)(unsafe.Add(a, uint32(t+-12)))
	if l1 == u {
		goto d
	}
	if l2 != ar {
		goto d
	}
	v = 0
	if l2 == v {
		y = v
		goto e
	}
	w = l1 + 8
	x = u + 8
	as = l2
j:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if at != au {
		goto k
	}
	av = 1
	aw = as + -1
	if aw != 0 {
		w = w + av
		x = x + av
		as = aw
		goto j
	}
	y = v
e:
	if y != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(t+-4))) = l3
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG + -1
	if aG != 1 {
		goto f
	}
	if l1 == -1 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH + -1
	if aH != 1 {
		goto b
	}
	if uint32(l2+11) < 4 {
		goto b
	}
	Fn12725(m, l1)
	a = m.M
b:
	return
f:
	return
c:
	r = q & -9187201950435737472
	if ap == 1 {
		l = s
		goto m
	}
	if r == 0 {
		goto n
	}
	l = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(r)))>>3) + f) & e
m:
	if r&(q<<1) != 0 {
		goto o
	}
	aD = 1
	aE = l
p:
	aF = aq + 8
	f = (aF + f) & e
	ap = aD
	aq = aF
	s = aE
	goto h
a:
	ak = (k + -1) & k
	if ak != 0 {
		k = ak
		goto i
	}
	goto c
d:
	if l1 != u {
		goto a
	}
	if l2 == ar {
		goto l
	}
	goto a
k:
	y = at - au
	goto e
n:
	aD = 0
	aE = s
	goto p
o:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c+l))))
	if ax < 0 {
		az = ax
		n = l
		goto q
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	ay = int32(uint32(base.I32_wrap_i64(base.I64_ctz(aN&-9187201950435737472))) >> 3)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+ay))))
	az = aR
	n = ay
q:
	aA = base.I32_wrap_i64(ah) & 127
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(aA)
	aB = -8
	*(*uint8)(unsafe.Add(a, uint32(c+(n+aB)&e+8))) = uint8(aA)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS - az&aC
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT + aC
	z = c + (0-n)*12
	*(*int32)(unsafe.Add(a, uint32(z+-12))) = l1
	*(*int32)(unsafe.Add(a, uint32(z+aB))) = l2
	*(*int32)(unsafe.Add(a, uint32(z+-4))) = l3
	goto f
}
func Fn11624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, o, g, p, q, d, e, r, s, h, n, i, j, f, t int32
	var b, c, u, v, w int32
	var x int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < 0 {
		goto b
	}
	l = 4
c:
	switch l {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	b = 19767956
	c = g
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c+(u+-1)&-8+8)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
k:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11121(m, 264, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 408, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11121(m, 80, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = Fn12723(m, 20)
	a = m.M
	if f == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	x = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	b = 19768172
	c = f
	goto a
h:
	j = Fn12723(m, 264)
	a = m.M
	if j == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	base.MemoryCopy(m, j+8, l1+4, int32(256))
	b = 19768136
	c = j
	goto a
g:
	i = Fn12723(m, 408)
	a = m.M
	if i == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	base.MemoryCopy(m, i+8, l1, int32(400))
	b = 19768100
	c = i
	goto a
f:
	h = Fn12723(m, 80)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	n = 8
	base.MemoryCopy(m, h+n, l1+n, int32(72))
	b = 19768064
	c = h
	goto a
e:
	e = Fn12723(m, 12)
	a = m.M
	if e == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(s)
	b = 19768028
	c = e
	goto a
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	d = Fn12723(m, 12)
	a = m.M
	if d == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	b = 19767992
	c = d
	goto a
b:
	l = k ^ -2147483648
	goto c
}
func Fn11851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, g, i, v, w, x, j, y, k, l, n, z, A, o int32
	var B, C, D, E, F, G, c, p, e, q, r, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, d, s, h, U, V, W, X, t int32
	var Y, Z, aa int64
	u = m.G0
	b = u - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				G = Fn11852(m, g, l1)
				a = m.M
				c = G
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(n)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if A != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					B = Fn11852(m, g, b+16)
					a = m.M
					if B != 0 {
						c = o
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+16))
						D = *(*int32)(unsafe.Add(a, uint32(b)+20))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						c = F
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			p = 12
			e = g + p
			q = f*p + -12
			r = c
			for {
				if r&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							d = 1
						} else {
							P = Fn11852(m, e, l1)
							a = m.M
							d = P
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b))) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						J = Fn11852(m, e, b+16)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
							R = *(*int32)(unsafe.Add(a, uint32(b)+20))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							d = T
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -12
				if s != 0 {
					e = e + 12
					q = s
					r = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		t = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		t = X
	}
	m.G0 = b + 32
	return t
}
func Fn11852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, i, u, v, w, j, x, k, l, n, y, z, o int32
	var A, B, C, D, E, F, c, e, p, q, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, r, h, T, U, V, W, s int32
	var X, Y, Z int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				F = Fn11853(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(n)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn11853(m, g, b+16)
					a = m.M
					if A != 0 {
						c = o
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 8
			p = f<<3 + -8
			q = c
			for {
				if q&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn11853(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn11853(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -8
				if r != 0 {
					e = e + 8
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		s = W
	}
	m.G0 = b + 32
	return s
}
func Fn11855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, i, u, v, w, j, x, k, l, n, y, z, o int32
	var A, B, C, D, E, F, c, e, p, q, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, r, h, T, U, V, W, s int32
	var X, Y, Z int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				F = Fn11854(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(n)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn11854(m, g, b+16)
					a = m.M
					if A != 0 {
						c = o
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 4
			p = f<<2 + -4
			q = c
			for {
				if q&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn11854(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn11854(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -4
				if r != 0 {
					e = e + 4
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		s = W
	}
	m.G0 = b + 32
	return s
}
func Fn11867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, d, r, e, z, s, A, t, B, C, D, E, F int32
	var G, H, I, J, u, K, L, f, v, N, O, P, Q, R, S, w int32
	var p, aa, b, g, h, x, T, i, U, y, V, c, W, X, j int32
	var q, Y, Z int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	k = 0
	if uint32(l5) <= uint32(l4) {
		j = k
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = l2 + l4
	r = l5 - l4
	if 3 < uint32(r) {
		goto g
	}
	e = d
	z = r
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == s {
		c = e
		goto a
	}
	if o == s {
		c = e
		goto a
	}
	if n == s {
		c = e
		goto a
	}
	A = z + -1
	if A != 0 {
		e = e + 1
		z = A
		goto h
	}
	j = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return
a:
	W = c - d + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + X
	j = X
	goto b
e:
	i = d
	U = r
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l == y {
		c = i
		goto a
	}
	if o == y {
		c = i
		goto a
	}
	if n == y {
		c = i
		goto a
	}
	V = U + -1
	if V != 0 {
		i = i + 1
		U = V
		goto i
	}
	j = k
	goto b
f:
	goto e
c:
	if uint32(u) <= uint32(g) {
		j = k
		goto b
	}
	h = g
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l == x {
		c = h
		goto a
	}
	if o == x {
		c = h
		goto a
	}
	if n == x {
		c = h
		goto a
	}
	T = h + 1
	if T != u {
		h = T
		goto j
	}
	j = k
	goto b
d:
	p = 19776080
	aa = m.G0
	b = aa - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto k
	}
	if uint32(l3) < uint32(l5) {
		goto l
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	B = o * 16843009
	C = t ^ B
	D = -2139062144
	if (16843008-C|C)&D != D {
		goto f
	}
	E = n * 16843009
	F = t ^ E
	G = -2139062144
	if (16843008-F|F)&G != G {
		goto f
	}
	H = l * 16843009
	I = t ^ H
	J = -2139062144
	if (16843008-I|I)&J != J {
		goto e
	}
	u = l2 + l5
	K = 4 - d&3
	L = d + K
	if l5+-4 < K+l4 {
		g = L
		goto c
	}
	f = L
n:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	N = v ^ B
	O = -2139062144
	if (16843008-N|N)&O != O {
		g = f
		goto c
	}
	P = v ^ E
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		g = f
		goto c
	}
	R = v ^ H
	S = -2139062144
	if (16843008-R|R)&S != S {
		g = f
		goto c
	}
	w = f + 4
	if uint32(w) <= uint32(u+-4) {
		f = w
		goto n
	}
	g = w
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, f, g, i, u, v, w, j, x, k, l, n, y, z, o int32
	var A, B, C, D, E, F, c, e, p, q, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, d, r, h, T, U, V, W, s int32
	var X, Y, Z int64
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20106744, i)
	a = m.M
	if f != 0 {
		if j != 0 {
			c = i
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				F = Fn11985(m, g, l1)
				a = m.M
				c = F
			} else {
				k = 1
				l = *(*int32)(unsafe.Add(a, uint32(l1)))
				n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				y = *(*int32)(unsafe.Add(a, uint32(n)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l, 19775650, k)
				a = m.M
				if z != 0 {
					c = k
				} else {
					o = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					A = Fn11985(m, g, b+16)
					a = m.M
					if A != 0 {
						c = o
					} else {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						C = *(*int32)(unsafe.Add(a, uint32(b)+20))
						D = *(*int32)(unsafe.Add(a, uint32(C)+12))
						E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19630309, 2)
						a = m.M
						c = E
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			e = g + 8
			p = f<<3 + -8
			q = c
			for {
				if q&1 == 0 {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if G&128 == 0 {
						J = *(*int32)(unsafe.Add(a, uint32(l1)))
						K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						L = *(*int32)(unsafe.Add(a, uint32(K)+12))
						N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19774836, 2)
						a = m.M
						if N != 0 {
							d = 1
						} else {
							O = Fn11985(m, e, l1)
							a = m.M
							d = O
						}
					} else {
						Y = *(*int64)(unsafe.Add(a, uint32(l1)))
						H = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
						*(*int64)(unsafe.Add(a, uint32(b))) = Y
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						I = Fn11985(m, e, b+16)
						a = m.M
						if I == 0 {
							P = *(*int32)(unsafe.Add(a, uint32(b)+16))
							Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
							R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
							S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
							a = m.M
							d = S
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -8
				if r != 0 {
					e = e + 8
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = j
	}
	if h != 0 {
		s = 1
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l1)))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		V = *(*int32)(unsafe.Add(a, uint32(U)+12))
		W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 20106745, 1)
		a = m.M
		s = W
	}
	m.G0 = b + 32
	return s
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, i, s, t, af, D, E, u, v, ag, F, h, w, G, H, I int32
	var J, x, y, ah, j, k, ai, b, K, z, A, aj, l, L, f, d int32
	var N, O, g, P, Q, ak, n, al, am, an, B, R, S, T, U, C int32
	var V, W, ao, X, Y, Z, aa, o, p, ap, c int32
	var q, ab, ac, r, ad, ae int64
	if uint32(l2) < uint32(l3) {
		goto e
	}
	e = 0
	if l3 == e {
		d = e
		goto a
	}
	i = l1 + l3
	if 3 < uint32(l3) {
		goto f
	}
	s = i
g:
	if uint32(s) <= uint32(l1) {
		d = e
		goto a
	}
	t = s + -1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if af != 10 {
		s = t
		goto g
	}
	l = t
b:
	L = l - l1
	f = L + 1
	if uint32(l2) <= uint32(L) {
		goto h
	}
	d = f
a:
	if uint32(l1+d) <= uint32(l1) {
		aa = 1
		goto i
	}
	N = 3
	O = d & N
	if uint32(d+-1) < uint32(N) {
		T = l1
		U = 0
		goto j
	}
	g = l1
	P = d & -4
	Q = 0
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = 10
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	B = Q + base.B2i32(ak == n) + base.B2i32(al == n) + base.B2i32(am == n) + base.B2i32(an == n)
	R = g + 4
	S = P + -4
	if S != 0 {
		g = R
		P = S
		Q = B
		goto k
	}
	if O == 0 {
		Z = B
		goto l
	}
	T = R
	U = B
j:
	C = T
	V = U
	W = O
m:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	X = V + base.B2i32(ao == 10)
	Y = W + -1
	if Y != 0 {
		C = C + 1
		V = X
		W = Y
		goto m
	}
	Z = X
l:
	aa = Z + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3 - d
	return
h:
	o = 0
	p = 20090648
	ap = m.G0
	c = ap - 32
	m.G0 = c
	if uint32(l2) < uint32(o) {
		goto n
	}
	if uint32(l2) < uint32(f) {
		goto o
	}
	r = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(o) <= uint32(f) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = K
q:
	if uint32(z) <= uint32(l1) {
		d = e
		goto a
	}
	A = z + -1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aj != 10 {
		z = A
		goto q
	}
	l = A
	goto b
e:
	j = 0
	k = 20090664
	ai = m.G0
	b = ai - 32
	m.G0 = b
	if uint32(l2) < uint32(j) {
		goto r
	}
	if uint32(l2) < uint32(l3) {
		goto s
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(j) <= uint32(l3) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	E = -2139062144
	if (16843008-(D^168430090)|D)&E == E {
		goto u
	}
	u = i
v:
	if uint32(u) <= uint32(l1) {
		d = e
		goto a
	}
	v = u + -1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ag != 10 {
		u = v
		goto v
	}
	l = v
	goto b
u:
	F = l3 - i&3
	if uint32(l3) < 9 {
		goto w
	}
	h = F
x:
	if h < 8 {
		goto d
	}
	w = l1 + h
	G = *(*int32)(unsafe.Add(a, uint32(w+-8)))
	H = -2139062144
	if (16843008-(G^168430090)|G)&H != H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	J = -2139062144
	if (16843008-(I^168430090)|I)&J == J {
		h = h + -8
		goto x
	}
	K = w
	goto c
d:
	K = l1 + h
	goto c
w:
	x = l1 + F
y:
	if uint32(x) <= uint32(l1) {
		d = e
		goto a
	}
	y = x + -1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ah != 10 {
		x = y
		goto y
	}
	l = y
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	ab = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12555(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var b, h, a, i, c, j, k, e, l, g, n, o float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if uint32(d) < 1072693248 {
		goto b
	}
	if d+-1072693248|base.I32_wrap_i64(f) != 0 {
		goto c
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if 1071644671 < uint32(d) {
		goto d
	}
	if uint32(d+-1048576) < 1044381696 {
		o = l0
		goto a
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), l0)
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
a:
	return o
d:
	h = float64(1)
	a = base.F64_mul(base.F64_sub(h, base.F64_abs(l0)), float64(0.5))
	i = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), h))
	c = base.F64_sqrt(a)
	if uint32(d) < 1072640819 {
		goto e
	}
	j = base.F64_add(base.F64_mul(c, i), c)
	g = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(j, j), float64(-6.123233995736766e-17)))
f:
	if f < 0 {
		goto g
	}
	n = g
h:
	o = n
	goto a
e:
	k = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	l = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	g = base.F64_add(base.F64_sub(base.F64_sub(k, base.F64_add(e, e)), base.F64_sub(base.F64_mul(base.F64_add(c, c), i), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(l, l)))), k)
	goto f
g:
	n = base.F64_neg(g)
	goto h
}
func Fn12586(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var T, v, w, U, h int32
	_, _ = T, U
	d = base.I64_reinterpret_f64(l0)
	if !(854320534781951 < uint64(d+-4606619468846596096)) {
		b = base.F64_add(l0, float64(-1))
		l = base.F64_mul(b, float64(1.34217728e+08))
		e = base.F64_sub(base.F64_add(b, l), l)
		T = 0
		n = *(*float64)(unsafe.Add(a, _consts[117]))
		o = base.F64_mul(base.F64_mul(e, e), n)
		p = base.F64_add(b, o)
		f = base.F64_mul(b, b)
		g = base.F64_mul(b, f)
		x = *(*float64)(unsafe.Add(a, _consts[118]))
		y = *(*float64)(unsafe.Add(a, _consts[119]))
		z = *(*float64)(unsafe.Add(a, _consts[120]))
		A = *(*float64)(unsafe.Add(a, _consts[121]))
		B = *(*float64)(unsafe.Add(a, _consts[122]))
		C = *(*float64)(unsafe.Add(a, _consts[123]))
		D = *(*float64)(unsafe.Add(a, _consts[124]))
		E = *(*float64)(unsafe.Add(a, _consts[125]))
		F = *(*float64)(unsafe.Add(a, _consts[126]))
		G = *(*float64)(unsafe.Add(a, _consts[127]))
		return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if 4294934559 < uint32(v+-32752) {
		i = d
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto c
	}
	return math.Float64frombits(uint64(0xfff0000000000000))
b:
	return u
a:
	j = i + -4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	U = 0
	H = *(*float64)(unsafe.Add(a, _consts[106]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[111]))
	O = *(*float64)(unsafe.Add(a, _consts[112]))
	P = *(*float64)(unsafe.Add(a, _consts[113]))
	Q = *(*float64)(unsafe.Add(a, _consts[114]))
	R = *(*float64)(unsafe.Add(a, _consts[115]))
	S = *(*float64)(unsafe.Add(a, _consts[116]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
	goto b
c:
	if d == 9218868437227405312 {
		u = l0
		goto b
	}
	if d < 0 {
		goto d
	}
	w = 32752
	if v&w != w {
		goto e
	}
d:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
e:
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto a
}
