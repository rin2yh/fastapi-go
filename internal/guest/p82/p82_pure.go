//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p81"
	"math"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, c, x, y, f, l, z, A, az, B, C, D, E, aA, aB, F int32
	var aC, G, H, aD, aE, aF, I, aG, aH, J, g, aI, K, aJ, aK, L int32
	var p, N, aL, h, aM, aN, O, aO, aP, P, aQ, aR, Q, R, aS, S int32
	var aT, T, aU, aV, aW, q, aX, U, aY, V, W, X, Y, i, n, Z int32
	var aa, aZ, ab, ac, ad, ae, a0, a1, af, a2, ag, o, a3, ah, ai, r int32
	var a4, s, aj, t, ak, al, j, a5, a6, a7, u, a8, a9, ba, b, k int32
	var bb, am, bc, an, bd, ao, be, ap, bf, aq, bg, bh, ar, bi, as, v int32
	var w, bj, e, at, bk, au, bl, av, bm, aw, bn, bo, ax, bp, bq, d int32
	ay = m.G0
	c = ay - 16
	m.G0 = c
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto n
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB == 0 {
		goto o
	}
	F = l0 + 88
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aC + -1
	d = 0
a:
	m.G0 = c + 16
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aA, 16916446)
	a = m.M
	goto e
n:
	l = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(f+788)))
	A = 8192
	if uint32(z+A) < uint32(l) {
		E = 0
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if az != 0 {
		C = 1
		D = z
		goto q
	}
	Fn3721(m, f)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f+788)))
	C = base.B2i32(uint32(l) <= uint32(B+A))
	D = B
q:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(l))
p:
	m.G0 = l
	if E == 0 {
		goto e
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = 12
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if H != aD {
		I = H
		goto r
	}
	aE = Fn63(m, l0)
	a = m.M
	if aE < 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = aF
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+I<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if J == 0 {
		goto f
	}
	g = J
t:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI != 1196 {
		goto u
	}
	K = 8
	aJ = *(*int32)(unsafe.Add(a, uint32(g+K)))
	*(*int32)(unsafe.Add(a, uint32(l0+K))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c+G))) = aK
	p = 1
g:
	if p == 0 {
		goto v
	}
	N = l0 + 88
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + -1
w:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = bq
	goto a
v:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != aM {
		goto h
	}
	aN = Fn63(m, l0)
	a = m.M
	if -1 < aN {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = l0 + 88
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aO + -1
	d = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = -1
	goto g
f:
	p = 0
	goto g
u:
	L = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if L != 0 {
		g = L
		goto t
	}
	goto f
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		P = l0 + 88
		aQ = *(*int32)(unsafe.Add(a, uint32(P)))
		*(*int32)(unsafe.Add(a, uint32(P))) = aQ + -1
		d = 0
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aR+h<<2)))
	R = 16
	aS = *(*int32)(unsafe.Add(a, uint32(Q+R)))
	S = 12
	aT = *(*int32)(unsafe.Add(a, uint32(Q+S)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	if T != aU {
		q = T
		goto x
	}
	aV = Fn63(m, l0)
	a = m.M
	if aV < 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aW
x:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aX+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	if aY != R {
		V = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	V = U
z:
	W = V
A:
	if W == 0 {
		goto i
	}
	X = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	if Y == 4000 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto B
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4697(m, bj, 16)
	a = m.M
	if e != 0 {
		goto C
	}
D:
	ax = l0 + 88
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp + -1
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	bh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bh == 0 {
		goto E
	}
	ar = l0 + 88
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bi + -1
	d = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = 0
	goto A
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		goto c
	}
	af = 0
	a2 = Fn67(m, af, 6, l0, 16)
	a = m.M
	if a2 == af {
		goto c
	}
	ag = Fn260(m, l0)
	a = m.M
	if ag == 0 {
		goto c
	}
	o = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3 + ah
	ai = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+ah < ai {
		j = ai
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + a4 + -4
	aj = r
F:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ak+-4) < 3 {
		goto G
	}
	if ak != 0 {
		j = t
		goto l
	}
G:
	al = aj + -1
	if 0 < al {
		s = s + -4
		aj = al
		goto F
	}
	j = t
l:
	if j != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + -1
	d = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, a0, 16916446)
	a = m.M
	goto k
B:
	n = m.G0
	Z = *(*int32)(unsafe.Add(a, uint32(i+788)))
	aa = 8192
	if uint32(Z+aa) < uint32(n) {
		ae = 0
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aZ != 0 {
		ac = 1
		ad = Z
		goto J
	}
	Fn3721(m, i)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i+788)))
	ac = base.B2i32(uint32(n) <= uint32(ab+aa))
	ad = ab
J:
	ae = ac & base.B2i32(uint32(ad+-16384) <= uint32(n))
I:
	m.G0 = n
	if ae == 0 {
		goto k
	}
	goto j
c:
	aq = l0 + 88
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg + -1
	goto i
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	u = Fn109(m, l0, ag, 2)
	a = m.M
	if u != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if u != 0 {
		goto L
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ba, 16952185)
	a = m.M
	k = a9
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k == 0 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb == 0 {
		w = k
		goto b
	}
M:
	am = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if an == am {
		ao = am
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = bd
N:
	if ao != 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = be
	goto b
L:
	b = Fn4697(m, a8, 36)
	a = m.M
	if b == 0 {
		k = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	*(*int32)(unsafe.Add(a, uint32(b+32))) = a6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = a7
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aS
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aT
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+4))) = u
	k = b
	goto m
O:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + -1
	d = 0
	goto a
E:
	as = Fn262(m, l0)
	a = m.M
	if as != 0 {
		v = as
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	v = 0
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	w = v
	goto b
C:
	at = 4
	*(*int32)(unsafe.Add(a, uint32(e+at))) = w
	bk = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	au = bk + h<<2
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	av = 28
	bm = *(*int32)(unsafe.Add(a, uint32(bl+av)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bm
	*(*int32)(unsafe.Add(a, uint32(e))) = 1196
	aw = 8
	bn = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	*(*int32)(unsafe.Add(a, uint32(e+aw))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(bo+av))) = e
	goto D
}
func Fn302(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, n, r, K, L, aC, N, O, P, Q, aD, y, aE, aF, R int32
	var aG, aH, s, aI, z, h, A, S, d, b, B, C, o, T, p, t int32
	var U, V, aJ, W, X, Y, Z, aK, aL, aM, aa, aN, aO, aP, D, aQ int32
	var ab, aR, ac, e, aS, i, aT, aU, q, ad, ae, aV, af, aW, aX, j int32
	var ag, aY, aZ, ah, ai, a0, a1, a2, a3, a4, a5, c, a6, aj, a7, ak int32
	var a8, al, a9, am, an, ba, bb, ao, ap, E, aq, ar, bc, bd, be, as int32
	var bf, bg, bh, F, bi, G, k, bj, f, at, g, au, u, v, bk, w int32
	var bl, bm, bn, bo, av, bp, bq, aw, br, H, ax, x, ay, az, bs, bt int32
	var aA, bu, bv, l, aB, bw int32
	_, _, _, _, _, _ = aH, be, bh, bi, bj, bv
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto m
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		l = y
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = Fn2361(m, 4)
	a = m.M
	if R != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = Fn1131(m, aG)
	a = m.M
	l = y
a:
	aB = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bw + -1
	return l
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aD, 16916446)
	a = m.M
	goto f
m:
	r = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(n+788)))
	L = 8192
	if uint32(K+L) < uint32(r) {
		Q = 0
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if aC != 0 {
		O = 1
		P = K
		goto p
	}
	Fn3721(m, n)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(n+788)))
	O = base.B2i32(uint32(r) <= uint32(N+L))
	P = N
p:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(r))
o:
	m.G0 = r
	if Q == 0 {
		goto f
	}
	goto e
n:
	s = l0 + 60
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if aI != 0 {
		l = y
		goto a
	}
	z = 0
	h = l0 + 88
	A = l0 + 8
	S = aF
	d = R
	b = z
	B = z
	C = z
	o = 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	if T == 4000 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p != 0 {
		goto r
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto s
	}
	bh = Fn4136(m)
	a = m.M
	f = 0
d:
	if f == 0 {
		goto t
	}
	if b < 1 {
		goto i
	}
	if uint32(b) < 4 {
		ax = 0
		goto u
	}
	at = 0
	g = at
	au = at
v:
	u = 4
	v = f + u
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	w = d + g
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bk+g))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	bn = *(*int32)(unsafe.Add(a, uint32(w+u)))
	*(*int32)(unsafe.Add(a, uint32(bm+g+u))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	av = 8
	bp = *(*int32)(unsafe.Add(a, uint32(w+av)))
	*(*int32)(unsafe.Add(a, uint32(bo+g+av))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = 12
	br = *(*int32)(unsafe.Add(a, uint32(w+aw)))
	*(*int32)(unsafe.Add(a, uint32(bq+g+aw))) = br
	H = au + u
	if b&2147483644 != H {
		g = g + 16
		au = H
		goto v
	}
	if b&3 == 0 {
		goto i
	}
	ax = H
u:
	x = ax << 2
	ay = C & 3
w:
	az = 4
	bs = *(*int32)(unsafe.Add(a, uint32(f+az)))
	bt = *(*int32)(unsafe.Add(a, uint32(d+x)))
	*(*int32)(unsafe.Add(a, uint32(bs+x))) = bt
	aA = ay + -1
	if aA != 0 {
		x = x + az
		ay = aA
		goto w
	}
i:
	Fn2364(m, d)
	a = m.M
	l = f
	goto a
c:
	as = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bf + -1
	goto h
x:
	Fn2364(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	be = Fn1131(m, bd)
	a = m.M
	l = 0
	goto a
j:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != aN {
		D = aa
		goto y
	}
	aO = Fn63(m, l0)
	a = m.M
	if aO < 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = aP
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aQ+D<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR != 60 {
		ac = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	ac = ab
A:
	e = ac
B:
	if e == 0 {
		goto C
	}
	aS = m.G0
	i = aS - 16
	m.G0 = i
	aT = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aU = Fn759(m, aT, i+8, i+12)
	a = m.M
	if aU != -1 {
		goto D
	}
	c = 0
b:
	m.G0 = i + 16
	if c == 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a6 == 0 {
		an = c
		goto k
	}
E:
	aj = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(a7+88)))
	if ak == aj {
		al = aj
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = a8
F:
	if al == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aK, 16916446)
	a = m.M
	goto j
r:
	t = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(p+788)))
	V = 8192
	if uint32(U+V) < uint32(t) {
		Z = 0
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if aJ != 0 {
		X = 1
		Y = U
		goto I
	}
	Fn3721(m, p)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(p+788)))
	X = base.B2i32(uint32(t) <= uint32(W+V))
	Y = W
I:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(t))
H:
	m.G0 = t
	if Z == 0 {
		goto j
	}
	goto g
l:
	if b != o {
		E = d
		aq = o
		goto J
	}
	ap = Fn2363(m, d, o<<3)
	a = m.M
	if ap == 0 {
		goto x
	}
	E = ap
	aq = o << 1
J:
	*(*int32)(unsafe.Add(a, uint32(E+B))) = ao
	ar = 1
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	S = bc
	d = E
	b = b + ar
	B = B + 4
	C = C + ar
	o = aq
	goto q
G:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bb + -1
	if c == 0 {
		goto h
	}
	ao = c
	goto l
k:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ba + -1
	ao = an
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9 != 0 {
		goto c
	}
	am = Fn295(m, l0)
	a = m.M
	if am == 0 {
		goto c
	}
	an = am
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto B
D:
	q = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	if ae < 1 {
		af = q
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ad+ae<<6+2776)))
	af = aV
K:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = Fn439(m, l0, af, aW, aX, e)
	a = m.M
	if j == 0 {
		c = q
		goto b
	}
	ag = l0 + 20
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	aZ = Fn4698(m, aY, j)
	a = m.M
	if -1 < aZ {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		c = q
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		c = q
		goto b
	}
	Fn2143(m, j)
	a = m.M
	c = q
	goto b
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = Fn3505(m, j, 0, a0, a1, a2, a3, a4)
	a = m.M
	c = a5
	goto b
t:
	Fn2364(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = Fn1131(m, bu)
	a = m.M
	l = f
	goto a
s:
	if b != 0 {
		goto M
	}
	F = 0
N:
	if !(uint32(F) < 4294967284) {
		bi = Fn4136(m)
		a = m.M
		f = 0
		goto d
	}
	G = F + 12
	k = Fn4697(m, bg, G)
	a = m.M
	if k != 0 {
		goto O
	}
	bj = Fn4136(m)
	a = m.M
	f = 0
	goto d
M:
	F = b<<2 + -4
	goto N
O:
	if G == 0 {
		goto P
	}
	base.MemoryFill(m, k, int32(0), G)
P:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = k + 8
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	f = k
	goto d
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, b2, s, b, b3, i, az, b4, aA, g, Z, aa, ab, ac, aB, aC int32
	var aD, b5, D, E, F, aE, aF, aG, ad, u, b6, ae, aH, aI, aJ, aK int32
	var l, G, b7, H, b8, af, aL, aM, v, aN, aO, aP, b9, ca, cb, aQ int32
	var aR, ag, aS, ah, cc, w, ai, aT, aU, n, cd, ce, aV, aW, cf, I int32
	var aX, cg, ch, ci, cj, ck, aY, aj, e, aZ, J, ak, a0, cl, al, a1 int32
	var K, cm, a2, cn, a3, a4, co, a5, a6, a7, am, cp, x, an, a8, a9 int32
	var t, cq, cr, ba, bb, cs, j, bc, L, N, y, d, k, ao, ct, bd int32
	var cu, be, cv, o, z, cw, cx, cy, O, bf, cz, bg, bh, bi, bj, cA int32
	var bk, bl, bm, cB, ap, cC, cD, bn, bo, p, A, cE, bp, h, aq, ar int32
	var as, at, bq, br, bs, cF, P, Q, R, bt, bu, bv, au, B, cG, av int32
	var bw, bx, by, bz, q, S, cH, T, cI, aw, bA, bB, r, bC, bD, cJ int32
	var cK, bE, bF, bG, cL, bH, bI, C, f, bJ, U, bK, bL, V, bM, bN int32
	var W, bO, bP, X, bQ, bR, Y, bS, bT, cM, cN, bU, bV, bW, ax int32
	var c, bX, bY, bZ, b0, b1 int64
	_, _, _, _, _ = b3, b5, ck, cB, cF
	ay = 0
	b2 = m.G0
	s = b2 - 16
	m.G0 = s
	b = Fn2362(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto O
	}
	b3 = Fn4136(m)
	a = m.M
P:
	if b == 0 {
		ax = ay
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	b4 = Fn12684(m, l0)
	a = m.M
	aA = b4 + 2
	g = Fn2361(m, aA)
	a = m.M
	if g == 0 {
		goto Q
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != 0 {
		goto R
	}
	l = g
	G = 0
e:
	if l1 == 0 {
		H = l
		goto t
	}
	switch G & 255 {
	case 0, 10:
		H = l
		goto t
	default:
	}
	b7 = 10
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b7)
	H = l + 1
t:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(b8)
	af = H - g + 1
	if uint32(af) < uint32(aA) {
		goto S
	}
	v = g
u:
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = v
	if v == 0 {
		goto f
	}
	aN = b + 2732
	*(*int32)(unsafe.Add(a, uint32(aN))) = v
	aO = 0
	aP = b + 2728
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	b9 = Fn494(m, 43, 44, 45, b)
	a = m.M
	if b9 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b+2696))) = 1
	ca = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ca != 0 {
		goto U
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if cb == 0 {
		goto v
	}
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ == 0 {
		goto v
	}
	Fn2364(m, aQ)
	a = m.M
v:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aR
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(b+24))) = bX
	f = aR
b:
	if f != 0 {
		goto V
	}
f:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if bJ == 0 {
		goto W
	}
	Fn2364(m, bJ)
	a = m.M
W:
	U = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if U == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bL
	if bL != 0 {
		goto g
	}
	Fn2143(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if V == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bN
	if bN != 0 {
		goto h
	}
	Fn2143(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if W == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		goto i
	}
	Fn2143(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if X == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto j
	}
	Fn2143(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if Y == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bS {
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bT
	if bT != 0 {
		goto k
	}
	Fn2143(m, Y)
	a = m.M
k:
	cM = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if cM != 0 {
		goto X
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if cN == 0 {
		goto w
	}
X:
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if bU == 0 {
		goto w
	}
	Fn2364(m, bU)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if bV == 0 {
		goto Y
	}
	Fn2364(m, bV)
	a = m.M
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bW == 0 {
		goto Z
	}
	Fn2364(m, bW)
	a = m.M
Z:
	Fn2364(m, b)
	a = m.M
	ax = ay
s:
	m.G0 = s + 16
	return ax
O:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = i
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 10
	*(*int64)(unsafe.Add(a, uint32(b+452))) = c
	az = 1
	*(*int32)(unsafe.Add(a, uint32(b+448))) = az
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 8
	*(*int64)(unsafe.Add(a, uint32(b+460))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2292))) = i
	*(*int32)(unsafe.Add(a, uint32(b+480))) = i
	*(*int64)(unsafe.Add(a, uint32(b+472))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = i
	*(*int64)(unsafe.Add(a, uint32(b+2284))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2740))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2700))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2692))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = i
	*(*int64)(unsafe.Add(a, uint32(b+2724))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2716))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int64)(unsafe.Add(a, uint32(b+2812))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2804))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2796))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2788))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2780))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2772))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2764))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2756))) = c
	goto P
x:
	v = aM
	goto u
y:
	aM = 0
	goto x
aa:
	D = l0
	E = g
	F = Z
	aE = 0
ab:
	if aE&1 == 0 {
		ad = D
		u = F
		goto l
	}
	if F&255 != 10 {
		ad = D
		u = F
		goto l
	}
	aF = D + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG != 0 {
		ad = aF
		u = aG
		goto l
	}
	l = E
	G = 0
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	b5 = Fn4136(m)
	a = m.M
	goto y
R:
	if l2 == 0 {
		goto aa
	}
	aa = l0 + 1
	ab = g
	ac = Z
ac:
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
	aB = 1
	aC = ab + aB
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aD != 0 {
		aa = aa + aB
		ab = aC
		ac = aD
		goto ac
	}
	l = aC
	G = ac
	goto e
ad:
	l = aI
	G = ae
	goto e
l:
	b6 = base.B2i32(u&255 == 13)
	if u&255 == 13 {
		goto ae
	}
	ae = u
af:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ae)
	aH = 1
	aI = E + aH
	aJ = ad + aH
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK != 0 {
		D = aJ
		E = aI
		F = aK
		aE = b6
		goto ab
	}
	goto ad
ae:
	ae = 10
	goto af
S:
	if af == 0 {
		v = g
		goto u
	}
	aL = Fn2363(m, g, af)
	a = m.M
	if aL != 0 {
		aM = aL
		goto x
	}
	Fn2364(m, g)
	a = m.M
	goto y
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 46
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	ax = b
	goto s
T:
	ag = *(*int32)(unsafe.Add(a, uint32(aN)))
	aS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aS == 0 {
		aj = aO
		e = ag
		goto z
	}
	ah = 0
	cc = Fn12684(m, ag)
	a = m.M
	w = Fn3078(m, ag, cc, aS, ah)
	a = m.M
	if w == ah {
		n = ah
		goto m
	}
	ai = Fn3128(m, w)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		n = ai
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		n = ai
		goto m
	}
	Fn2143(m, w)
	a = m.M
	n = ai
m:
	if n != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b+2696))) = 1
	cd = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if cd != 0 {
		goto ah
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if ce == 0 {
		goto A
	}
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV == 0 {
		goto A
	}
	Fn2364(m, aV)
	a = m.M
A:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(b+24))) = bY
	f = aW
	goto b
z:
	aZ = 0
	J = e
	ak = aZ
	a0 = aZ
ai:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch cl {
	case 0:
		goto B
	default:
		al = a0
	case 10:
		goto aj
	}
ak:
	J = J + 1
	ak = al
	a0 = al
	goto ai
ag:
	cf = m.G0
	I = cf - 16
	m.G0 = I
	aX = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if cg&8 != 0 {
		goto al
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	ck = Fn4102(m, cj, 16945462, I)
	a = m.M
	aY = ci
am:
	m.G0 = I + 16
	aj = n
	e = aY
	goto z
al:
	aY = n + 16
	goto am
B:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b+2728))) = a1
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if K == a1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+464))) = 1
	cm = Fn495(m, e, K-e, b, 45)
	a = m.M
	if cm == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+2728)))
	if a2 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b+464))) = 0
	a7 = a2
ao:
	am = 0
	cp = Fn12684(m, e)
	a = m.M
	x = Fn3078(m, e, cp, a7, am)
	a = m.M
	if x == am {
		t = am
		goto o
	}
	an = Fn3128(m, x)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		t = an
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		t = an
		goto o
	}
	Fn2143(m, x)
	a = m.M
	t = an
o:
	if t != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b+2696))) = 1
	cq = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if cq != 0 {
		goto aq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if cr == 0 {
		goto C
	}
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba == 0 {
		goto C
	}
	Fn2364(m, ba)
	a = m.M
C:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bb
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(b+24))) = bZ
	f = bb
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(s+8+ak<<2))) = J
	if ak != 0 {
		goto B
	}
	al = 1
	goto ak
c:
	*(*int32)(unsafe.Add(a, uint32(b+2720))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = C
	f = C
	goto b
D:
	cE = Fn12684(m, A)
	a = m.M
	bp = cE + 2
	h = Fn2361(m, bp)
	a = m.M
	if h == 0 {
		goto ar
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aq != 0 {
		goto as
	}
	q = h
	S = 0
p:
	if l1 == 0 {
		T = q
		goto E
	}
	switch S & 255 {
	case 0, 10:
		T = q
		goto E
	default:
	}
	cH = 10
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cH)
	T = q + 1
E:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cI)
	aw = T - h + 1
	if uint32(aw) < uint32(bp) {
		goto at
	}
	r = h
F:
	if r != 0 {
		goto au
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto G
	}
	Fn2143(m, p)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b+2696))) = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if cJ != 0 {
		goto av
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if cK == 0 {
		goto H
	}
av:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if bE == 0 {
		goto H
	}
	Fn2364(m, bE)
	a = m.M
H:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bF
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(b+24))) = b1
	f = bF
	goto b
I:
	cs = m.G0
	j = cs - 32
	m.G0 = j
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bc != 0 {
		goto aw
	}
	ap = 1
J:
	m.G0 = j + 32
	if ap != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b+2696))) = 1
	cC = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if cC != 0 {
		goto ay
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if cD == 0 {
		goto K
	}
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if bn == 0 {
		goto K
	}
	Fn2364(m, bn)
	a = m.M
K:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bo
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(b+24))) = b0
	f = bo
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+464))) = 0
	goto I
an:
	cn = *(*int32)(unsafe.Add(a, uint32(b+2692)))
	if cn == 2 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a3 == 0 {
		goto n
	}
	a4 = b + 464
	*(*int32)(unsafe.Add(a, uint32(a4))) = 2
	co = Fn495(m, K+1, a3-K, b, 45)
	a = m.M
	if co == 0 {
		goto f
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(b+2728)))
	if a6 == a5 {
		goto I
	}
	a7 = a6
	goto ao
ap:
	p = t
	A = t + 16
	goto D
ax:
	if aj == 0 {
		C = e
		goto c
	}
	p = aj
	A = e
	goto D
aw:
	L = e
	N = 1
	y = bc
	d = e
az:
	if -1 < base.I32_extend8_s(y) {
		O = 1
		goto q
	}
	k = y & 255
	if 223 < uint32(k) {
		goto aA
	}
	if uint32(k) < 194 {
		goto a
	}
	o = 2
	z = 0
d:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < cw {
		goto a
	}
	if uint32(k) < 224 {
		O = o
		goto q
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if -65 < cx {
		goto a
	}
	if z != 0 {
		O = o
		goto q
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	if -65 < cy {
		goto a
	}
	O = o
q:
	bf = 1
	cz = base.B2i32(y&255 == 10)
	if y&255 == 10 {
		goto aB
	}
	bg = L
aC:
	bh = d + O
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi != 0 {
		L = bg
		N = N + cz
		y = bi
		d = bh
		goto az
	}
	ap = bf
	goto J
a:
	*(*int32)(unsafe.Add(a, uint32(b+2708))) = L
	*(*int32)(unsafe.Add(a, uint32(b+464))) = N
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	bj = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = N
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	bk = 17064835
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bk
	if bj != 0 {
		goto aD
	}
	bl = bk
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bl
	bm = d - L + 1
	cB = Fn485(m, b, bm, bm, 16838224, j)
	a = m.M
	ap = 0
	goto J
aA:
	if 239 < uint32(k) {
		goto aF
	}
	ao = 3
	switch k + -224 {
	case 0:
		goto aG
	default:
		o = ao
		z = 1
		goto d
	case 13:
		goto aH
	}
L:
	o = 4
	z = 0
	goto d
aG:
	be = 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d+be))))
	if 160 <= uint32(cv) {
		o = ao
		z = be
		goto d
	}
	goto a
aH:
	bd = 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d+bd))))
	if 159 < uint32(cu) {
		goto a
	}
	o = ao
	z = bd
	goto d
aF:
	if 244 < uint32(k) {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if 143 < uint32(ct) {
		goto aI
	}
	if k == 240 {
		goto a
	}
	goto L
aI:
	if k != 244 {
		goto L
	}
	goto a
aB:
	bg = d + bf
	goto aC
aD:
	bl = 17053508
	goto aE
au:
	bG = b + 2736
	cL = *(*int32)(unsafe.Add(a, uint32(bG)))
	Fn2364(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG))) = r
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		C = r
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		C = r
		goto c
	}
	Fn2143(m, p)
	a = m.M
	C = r
	goto c
M:
	r = bB
	goto F
N:
	bB = 0
	goto M
aJ:
	P = A
	Q = h
	R = aq
	bt = 0
aK:
	if bt&1 == 0 {
		au = P
		B = R
		goto r
	}
	if R&255 != 10 {
		au = P
		B = R
		goto r
	}
	bu = P + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if bv != 0 {
		au = bu
		B = bv
		goto r
	}
	q = Q
	S = 0
	goto p
ar:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	cF = Fn4136(m)
	a = m.M
	goto N
as:
	if l2 == 0 {
		goto aJ
	}
	ar = A + 1
	as = h
	at = aq
aL:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	bq = 1
	br = as + bq
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bs != 0 {
		ar = ar + bq
		as = br
		at = bs
		goto aL
	}
	q = br
	S = at
	goto p
aM:
	q = bx
	S = av
	goto p
r:
	cG = base.B2i32(B&255 == 13)
	if B&255 == 13 {
		goto aN
	}
	av = B
aO:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(av)
	bw = 1
	bx = Q + bw
	by = au + bw
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bz != 0 {
		P = by
		Q = bx
		R = bz
		bt = cG
		goto aK
	}
	goto aM
aN:
	av = 10
	goto aO
at:
	if aw == 0 {
		r = h
		goto F
	}
	bA = Fn2363(m, h, aw)
	a = m.M
	if bA != 0 {
		bB = bA
		goto M
	}
	Fn2364(m, h)
	a = m.M
	goto N
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, x, g, y, i, d, z, h, p, j, A, B, ad, q, r int32
	var s, C, D, E, t, F, ae, G, u, v, H, af, I, J, K, e int32
	var L, N, O, c, w, P, Q, R, k, l, n, ag, S, o, T, U int32
	var V, W, ah, X, Y, ai, Z, aa, ab, aj, ak, al, am, f int32
	_, _ = aj, am
	ac = m.G0
	b = ac - 32
	m.G0 = b
	x = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	y = 48
	i = *(*int32)(unsafe.Add(a, uint32(g+y)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	z = *(*int32)(unsafe.Add(a, uint32(d+y)))
	if z == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(z+20)))
	if g == d {
		goto g
	}
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if p == h {
		goto l
	}
	j = p
m:
	if h != 0 {
		goto n
	}
	c = j
	w = 0
h:
	if c != 0 {
		goto o
	}
	k = 0
d:
	l = k
	n = w
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	S = *(*int32)(unsafe.Add(a, uint32(ag+48)))
	if S == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(S+20)))
	if o == 0 {
		goto a
	}
	if o == n {
		goto a
	}
	if o == l {
		goto a
	}
	T = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if T != 20200580 {
		f = T
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = V
	if V != 0 {
		goto a
	}
	Fn2143(m, 20200580)
	a = m.M
a:
	W = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1+W)))
	X = 12
	Y = *(*int32)(unsafe.Add(a, uint32(ah+X)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	Z = *(*int32)(unsafe.Add(a, uint32(ai+X)))
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if l2 != 20199788 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	aj = Fn4102(m, ab, 17046922, b)
	a = m.M
	f = aa
c:
	m.G0 = b + 32
	return f
b:
	L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if L != 20200580 {
		f = L
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = O
	if O != 0 {
		goto i
	}
	Fn2143(m, 20200580)
	a = m.M
i:
	c = e
	w = h
	goto h
n:
	if j != 0 {
		goto q
	}
	e = 0
	goto b
g:
	q = 0
	if h != 0 {
		e = q
		goto b
	}
	l = q
	n = q
	goto e
k:
	A = 0
	if g != d {
		goto r
	}
	l = 0
	n = A
	goto e
l:
	j = 0
	goto m
r:
	B = 0
	if i == B {
		l = B
		n = A
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i+20)))
	c = ad
	w = 0
	goto h
q:
	r = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if r != 0 {
		goto s
	}
	s = g
t:
	if s != d {
		goto u
	}
	v = 1
j:
	if v == 0 {
		e = p
		goto b
	}
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if H != 20200580 {
		f = H
		goto c
	}
	af = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < I {
		e = af
		goto b
	}
	J = 0
	K = I + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = K
	if K != 0 {
		e = J
		goto b
	}
	Fn2143(m, 20200580)
	a = m.M
	e = J
	goto b
f:
	v = u
	goto j
s:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if E < 1 {
		u = D
		goto f
	}
	t = r + 16
	F = E
v:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae == d {
		goto w
	}
	G = F + -1
	if G == 0 {
		u = D
		goto f
	}
	t = t + 4
	F = G
	goto v
x:
	u = base.B2i32(d == 20218840)
	goto f
u:
	C = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if C != 0 {
		s = C
		goto t
	}
	goto x
w:
	v = 1
	goto j
o:
	P = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if P != 20200580 {
		f = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < Q {
		k = c
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = R
	if R != 0 {
		k = c
		goto d
	}
	Fn2143(m, 20200580)
	a = m.M
	k = c
	goto d
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	am = Fn4102(m, ab, 17047120, b+16)
	a = m.M
	f = aa
	goto c
}
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, d, aj, r, s, ak, al, am, f, t, u, b, v, an, ao, l int32
	var w, x, y, i, g, n, z, A, B, C, D, ap, aq, E, o, F int32
	var ar, as, G, at, H, au, av, I, J, aw, ax, j, h, K, L, N int32
	var O, P, Q, ay, az, R, p, aA, q, S, aB, T, U, aC, aD, aE int32
	var V, W, X, k, Y, Z, aa, aF, ab, aG, ac, ad, ae, af, aH, e int32
	var ag, ah, c int32
	_, _ = aw, ax
	ai = m.G0
	d = ai - 32
	m.G0 = d
	if l0 == 0 {
		goto j
	}
	if l1 != 0 {
		goto k
	}
j:
	aj = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if s == aj {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ak != 0 {
		c = -1
		goto a
	}
l:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	f = Fn3051(m, 16921545)
	a = m.M
	if f == al {
		goto c
	}
	Fn4106(m, r, am, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	c = -1
a:
	m.G0 = d + 32
	return c
k:
	b = Fn570(m, l0)
	a = m.M
	if b == 0 {
		goto m
	}
	v = 0
	an = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+112)))
	l = m.T0[ao].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if l == v {
		p = v
		goto d
	}
	w = 2
	x = base.B2i32(l2 == w)
	if l2 != w {
		goto n
	}
	y = 0
	i = y
	g = l
	n = y
o:
	z = Fn2161(m, g, l1, 2)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	Fn2143(m, g)
	a = m.M
g:
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto p
	}
	if n == 0 {
		e = i
		goto f
	}
	ad = 16908479
q:
	ae = 20163760
	af = ad
r:
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn4115(m, aH, af)
	a = m.M
e:
	e = -1
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		c = e
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		c = e
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = e
	goto a
d:
	aA = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if S == aA {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if aB == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if U != 0 {
		goto s
	}
	aC = Fn4117(m, 0, T)
	a = m.M
	V = aC
t:
	if V == 0 {
		goto b
	}
	W = 0
	X = q + 88
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	if k == W {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto b
	}
	Fn2143(m, k)
	a = m.M
b:
	aa = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if ab == aa {
		ac = aa
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aG
u:
	if ac != 0 {
		goto e
	}
	if l2 != 2 {
		e = p
		goto f
	}
	ae = 20163392
	af = 16936444
	goto r
n:
	j = 0
	h = l
v:
	K = Fn2161(m, h, l1, 2)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto h
	}
	Fn2143(m, h)
	a = m.M
h:
	if K < 0 {
		goto e
	}
	if K == 0 {
		P = j
		goto i
	}
	O = 1
	if l2 != O {
		e = O
		goto f
	}
	if j != 2147483647 {
		goto w
	}
	ad = 16908508
	goto q
m:
	o = -1
	F = 0
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if G == F {
		H = F
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = at
x:
	au = Fn4117(m, H, ar)
	a = m.M
	if au == 0 {
		c = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(av+12)))
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if l2 != 3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	aw = Fn4102(m, J, 16928535, d)
	a = m.M
	c = o
	goto a
p:
	if i == 2147483647 {
		goto z
	}
	C = n
A:
	D = i + x
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+112)))
	E = m.T0[aq].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if E != 0 {
		i = D
		g = E
		n = C
		goto o
	}
	p = D
	goto d
z:
	C = 1
	goto A
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	ax = Fn4102(m, J, 16928493, d+16)
	a = m.M
	c = o
	goto a
B:
	p = Q
	goto d
i:
	Q = P + x
	ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+112)))
	R = m.T0[az].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if R != 0 {
		j = Q
		h = R
		goto v
	}
	goto B
w:
	P = j + 1
	goto i
s:
	aD = *(*int32)(unsafe.Add(a, uint32(U+4)))
	aE = Fn4117(m, aD, T)
	a = m.M
	V = aE
	goto t
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, l, v, ag, C, p, D, ah, E, ai, aj, F, ak, q, i, G int32
	var al, w, H, I, am, an, ao, ap, J, aq, ar, as, n, K, L, j int32
	var N, at, O, au, P, Q, k, b, R, av, aw, ax, ay, az, aA, d int32
	var x, r, aB, aC, aD, aE, aF, f, S, aG, T, o, y, g, aH, aI int32
	var aJ, aK, aL, h, U, aM, V, W, X, e, z, Y, aN, s, t, Z int32
	var A, aO, B, aP, aa, ab, u, aQ, aR, ac, ad, aS, ae, aT, aU, aV int32
	var c int32
	_, _ = as, aw
	af = m.G0
	l = af - 16
	m.G0 = l
	if uint32(l2) < 2 {
		goto k
	}
	v = 0
	ag = Fn4244(m, 16842200, l2, v, 1)
	a = m.M
	if ag == v {
		c = v
		goto a
	}
k:
	if 0 < l2 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = C
	b = C
h:
	R = 0
	if b < R {
		goto m
	}
	if b <= k {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = Fn4102(m, av, 16943736, l)
	a = m.M
	c = R
a:
	m.G0 = l + 16
	return c
i:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aV, 16920466)
	a = m.M
	c = aU
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 20199788 {
		D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		k = D
		b = D
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ah+48)))
	if E == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if ai == 0 {
		goto i
	}
	aj = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = m.G0
	q = ak - 16
	m.G0 = q
	i = Fn506(m, p)
	a = m.M
	if i != 0 {
		goto o
	}
	j = -1
d:
	m.G0 = q + 16
	if j != -1 {
		goto p
	}
	N = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if O == N {
		P = N
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = au
q:
	if P != 0 {
		c = aj
		goto a
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = Q
	b = j>>31&Q + j
	goto h
o:
	G = Fn1655(m, i)
	a = m.M
	if G != -1 {
		n = G
		goto j
	}
	al = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if H == al {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if I == 0 {
		goto c
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = Fn4117(m, I, an)
	a = m.M
	if ao == am {
		goto c
	}
	Fn4108(m, w)
	a = m.M
	if F != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ap&3 == 2 {
		goto s
	}
	J = 2147483647
t:
	n = J
j:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		j = n
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		j = n
		goto d
	}
	Fn2143(m, i)
	a = m.M
	j = n
	goto d
c:
	n = -1
	goto j
r:
	aq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	as = Fn4107(m, w, F, 16872193, q)
	a = m.M
	goto c
s:
	J = -2147483648
	goto t
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if !(ax < 1) {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, az, 16948083)
		a = m.M
		c = ay
		goto a
	}
	if b == 0 {
		goto u
	}
	if k != 0 {
		goto v
	}
u:
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	c = aA
	goto a
v:
	d = k - b
	if d <= b {
		goto w
	}
	x = l0 + 20
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	if -1 < b {
		goto x
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, aC, 16908936)
	a = m.M
	g = aB
b:
	if g != 0 {
		goto y
	}
	c = 0
	goto a
w:
	if -1 < d {
		goto z
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, aJ, 16908936)
	a = m.M
	e = aI
e:
	if e == 0 {
		c = 0
		goto a
	}
	z = e + 16
	Y = l0 + 20
	if d == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	base.MemoryCopy(m, z, aN+b, d)
A:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t == Z {
		goto B
	}
	if b < s {
		goto C
	}
	A = s
D:
	if A == 0 {
		goto E
	}
	base.MemoryCopy(m, Z, t, A)
E:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aO
B:
	B = l0 + 28
	aP = Fn778(m, B, b)
	a = m.M
	if -1 < aP {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t == aa {
		goto f
	}
	if s <= b {
		goto f
	}
	ab = s - b
	if ab == 0 {
		goto f
	}
	base.MemoryCopy(m, aa+b, t+b, ab)
f:
	u = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR))) = uint8(u)
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		c = u
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		c = u
		goto a
	}
	Fn2143(m, e)
	a = m.M
	c = u
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + b
	c = g
	goto a
x:
	if r == 0 {
		goto G
	}
	if b == 1 {
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		g = aD*24 + 20270004
		goto b
	}
G:
	if b == 0 {
		g = 20269984
		goto b
	}
	if !(uint32(b) < 2147483631) {
		aE = 0
		aF = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, aF, 16930143)
		a = m.M
		g = aE
		goto b
	}
	f = Fn2371(m, b+17)
	a = m.M
	if f == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20155376
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = S + 1
I:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b+16))) = uint8(aG)
	o = f
J:
	if r == 0 {
		y = o
		goto g
	}
	if b == 0 {
		y = o
		goto g
	}
	base.MemoryCopy(m, o+16, r, b)
	g = o
	goto b
g:
	g = y
	goto b
H:
	T = Fn4136(m)
	a = m.M
	if T != 0 {
		o = T
		goto J
	}
	y = 0
	goto g
z:
	if d == 0 {
		e = 20269984
		goto e
	}
	if !(uint32(d) < 2147483631) {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, aL, 16930143)
		a = m.M
		e = aK
		goto e
	}
	h = Fn2371(m, d+17)
	a = m.M
	if h == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20155376
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = U + 1
L:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = d
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d+16))) = uint8(aM)
	W = h
M:
	X = W
N:
	e = X
	goto e
K:
	V = Fn4136(m)
	a = m.M
	if V != 0 {
		W = V
		goto M
	}
	X = 0
	goto N
C:
	A = b
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = z
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = z
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	ae = 8
	aT = *(*int32)(unsafe.Add(a, uint32(e+ae)))
	*(*int32)(unsafe.Add(a, uint32(l0+ae))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aT
	c = aS
	goto a
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, j, aC, aD, d, aE, aF, aG, s, aH, R, S, T, U, aI, E int32
	var F, V, aJ, t, W, X, aK, Y, u, Z, aa, ab, aL, ac, aM, ad int32
	var v, ae, w, x, aN, af, aO, aP, aQ, ag, G, H, ah, ai, aj, I int32
	var ak, aR, al, J, K, L, N, am, aS, aT, aU, aV, aW, aX, e, aY int32
	var aZ, a0, an, a1, a2, y, b, a3, ao, z, a4, a5, a6, a7, a8, f int32
	var ap, a9, aq, p, O, k, A, P, ba, l, B, bb, bc, ar, C, bd int32
	var be, bf, bg, bh, g, as, bi, at, q, Q, n, r, au, D, o, bj int32
	var bk, bl, bm, h, av, bn, aw, ax, ay, i, az, aA, bo, c int32
	_, _, _, _ = aQ, aU, a1, bb
	aB = m.G0
	j = aB - 32
	m.G0 = j
	if uint32(l2+-1) < 2 {
		goto j
	}
	aC = Fn4244(m, 16866558, l2, 1, 2)
	a = m.M
	if aC != 0 {
		goto j
	}
	c = 0
a:
	m.G0 = j + 32
	return c
j:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn506(m, aD)
	a = m.M
	if d == 0 {
		goto s
	}
	if d != 0 {
		goto t
	}
	Fn4146(m, 16961948, 714)
	a = m.M
k:
	Y = -1
u:
	u = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	Fn2143(m, d)
	a = m.M
m:
	if u != -1 {
		v = u
		goto n
	}
s:
	ab = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if ac == ab {
		ad = ab
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aM
v:
	if ad == 0 {
		goto w
	}
	c = 0
	goto a
n:
	if l2 < 2 {
		y = 32
		goto d
	}
	ae = 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	x = *(*int32)(unsafe.Add(a, uint32(w+ae)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if aN&8 == 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if af == 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = af
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	aQ = Fn4102(m, aP, 16941408, j+16)
	a = m.M
	c = aO
	goto a
t:
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&1 == 0 {
		aG = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, aG, 16952475)
		a = m.M
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(s)) {
		aH = *(*int32)(unsafe.Add(a, uint32(d+12)))
		u = aH * (1 - s&3)
		goto l
	}
	R = 3
	S = int32(uint32(s) >> (uint(R) % 32))
	T = s & R
	U = S<<2 + d
	aI = *(*int32)(unsafe.Add(a, uint32(U+8)))
	E = aI
	F = U + 4
	V = S + -1
z:
	if 3 < uint32(E) {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	t = aJ | E<<30
	W = V + -1
	if 0 < W {
		E = t
		F = F + -4
		V = W
		goto z
	}
	if t < 0 {
		goto A
	}
	u = t * (1 - T)
	goto l
e:
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, aK, 16803312)
	a = m.M
	goto k
A:
	if uint32(T) < 2 {
		goto e
	}
	X = -2147483648
	if t == X {
		Y = X
		goto u
	}
	goto e
w:
	v = -1
	goto n
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b < v {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a3 != 20155376 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao <= 1073741823 {
		goto D
	}
	c = l0
	goto a
y:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	y = a2
	goto d
x:
	if x == 20153280 {
		N = w
		goto E
	}
	ag = 20153280
	G = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if G != 0 {
		goto F
	}
	H = x
G:
	if H != ag {
		goto H
	}
	K = 1
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K == 0 {
		goto I
	}
	N = L
E:
	am = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if am == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = Fn4102(m, aT, 16940814, j)
	a = m.M
	c = aS
	goto a
I:
	aX = m.G0
	e = aX - 16
	m.G0 = e
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	if L != 20199788 {
		goto K
	}
	an = 16921210
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 17003607
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(e))) = 16866558
	a1 = Fn4102(m, aY, 16849158, e)
	a = m.M
	m.G0 = e + 16
	c = 0
	goto a
f:
	K = J
	goto o
F:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aj < 1 {
		J = ai
		goto f
	}
	I = G + 16
	ak = aj
M:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR == ag {
		goto N
	}
	al = ak + -1
	if al == 0 {
		J = ai
		goto f
	}
	I = I + 4
	ak = al
	goto M
O:
	J = 0
	goto f
H:
	ah = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if ah != 0 {
		H = ah
		goto G
	}
	goto O
N:
	K = 1
	goto o
J:
	aV = *(*int32)(unsafe.Add(a, uint32(N+20)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	y = aW
	goto d
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	an = a0
	goto L
B:
	A = 0
	P = v - b
	ba = base.I32_div_s(P, int32(2))
	l = ba + v&P&1
	B = P - l
	bb = base.B2i32(A < l)
	if A < l {
		goto p
	}
	if 0 < B {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bc != 20155376 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar <= 1073741823 {
		goto Q
	}
	c = l0
	goto a
C:
	z = l0 + 16
	if -1 < b {
		goto R
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, a5, 16908936)
	a = m.M
	k = a4
b:
	c = k
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao + 1
	c = l0
	goto a
R:
	if z == 0 {
		goto S
	}
	if b == 1 {
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		k = a6*24 + 20270004
		goto b
	}
S:
	if b == 0 {
		k = 20269984
		goto b
	}
	if !(uint32(b) < 2147483631) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, a8, 16930143)
		a = m.M
		k = a7
		goto b
	}
	f = Fn2371(m, b+17)
	a = m.M
	if f == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20155376
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = ap + 1
U:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b+16))) = uint8(a9)
	p = f
V:
	if z == 0 {
		O = p
		goto g
	}
	if b == 0 {
		O = p
		goto g
	}
	base.MemoryCopy(m, p+16, z, b)
	k = p
	goto b
g:
	k = O
	goto b
T:
	aq = Fn4136(m)
	a = m.M
	if aq != 0 {
		p = aq
		goto V
	}
	O = 0
	goto g
p:
	if A < l {
		goto W
	}
	r = 0
X:
	au = 0
	if au < B {
		goto Y
	}
	D = au
Z:
	o = r + b + D
	if -1 < o {
		goto aa
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, bk, 16908936)
	a = m.M
	i = bj
h:
	if i == 0 {
		c = A
		goto a
	}
	if l < 1 {
		goto q
	}
	if r == 0 {
		goto q
	}
	base.MemoryFill(m, i+16, y, r)
q:
	az = i + r + 16
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aA == 0 {
		goto ab
	}
	base.MemoryCopy(m, az, l0+16, aA)
ab:
	if B < 1 {
		goto r
	}
	if D == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryFill(m, az+bo, y, D)
r:
	c = i
	goto a
P:
	C = l0 + 16
	if -1 < b {
		goto ac
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, be, 16908936)
	a = m.M
	n = bd
c:
	c = n
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar + 1
	c = l0
	goto a
ac:
	if C == 0 {
		goto ad
	}
	if b == 1 {
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
		n = bf*24 + 20270004
		goto c
	}
ad:
	if b == 0 {
		n = 20269984
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bg = 0
		bh = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, bh, 16930143)
		a = m.M
		n = bg
		goto c
	}
	g = Fn2371(m, b+17)
	a = m.M
	if g == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20155376
	as = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = as + 1
af:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b+16))) = uint8(bi)
	q = g
ag:
	if C == 0 {
		Q = q
		goto i
	}
	if b == 0 {
		Q = q
		goto i
	}
	base.MemoryCopy(m, q+16, C, b)
	n = q
	goto c
i:
	n = Q
	goto c
ae:
	at = Fn4136(m)
	a = m.M
	if at != 0 {
		q = at
		goto ag
	}
	Q = 0
	goto i
W:
	r = l
	goto X
Y:
	D = B
	goto Z
aa:
	if o == 0 {
		i = 20269984
		goto h
	}
	if !(uint32(o) < 2147483631) {
		bl = 0
		bm = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, bm, 16930143)
		a = m.M
		i = bl
		goto h
	}
	h = Fn2371(m, o+17)
	a = m.M
	if h == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20155376
	av = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = av + 1
ai:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = o
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(h+o+16))) = uint8(bn)
	ax = h
aj:
	ay = ax
ak:
	i = ay
	goto h
ah:
	aw = Fn4136(m)
	a = m.M
	if aw != 0 {
		ax = aw
		goto aj
	}
	ay = 0
	goto ak
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, x, af, y, ag, j, z, A, B, C, p, D, E, F, G int32
	var H, c, ah, I, ai, aj, d, e, q, r, J, K, L, ak, N, s int32
	var g, O, P, h, al, Q, am, R, an, S, ao, T, U, ap, aq, V int32
	var ar, i, n, as, t, at, au, u, W, o, X, Y, k, Z, aa, av int32
	var ab, ac, aw, ax, v, ad, ay, w, f, l int32
	_ = aj
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	if l2 != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if x == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if af != 0 {
		l = 0
		goto b
	}
j:
	y = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	j = Fn3051(m, 16921545)
	a = m.M
	if j == y {
		goto c
	}
	Fn4106(m, l0, ag, j)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto c
	}
	Fn2143(m, j)
	a = m.M
c:
	l = y
b:
	m.G0 = b + 64
	return l
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = base.B2i32(l1 != 0)
	p = B
	D = C + -1
	E = C<<2 + -4
k:
	F = 4
	G = p + F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	H = E + F
	c = D + 1
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if ah != 0 {
		p = G
		D = c
		E = H
		goto k
	}
	if c < 6 {
		d = b + 32
		goto f
	}
	I = Fn2361(m, H)
	a = m.M
	if I != 0 {
		d = I
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = Fn1131(m, ai)
	a = m.M
	l = 0
	goto b
f:
	if l1 != 0 {
		goto l
	}
	e = 0
m:
	if c <= e {
		goto g
	}
	q = (c - e) & 3
	if q == 0 {
		s = e
		goto n
	}
	r = d + e<<2
	J = q
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + L
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	N = J + -1
	if N != 0 {
		r = r + L
		J = N
		goto o
	}
	s = e + q
n:
	if 4294967292 < uint32(e-c) {
		goto g
	}
	g = d + s<<2
	O = s
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + h
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + h
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g+h))) = am
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + h
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = an
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + h
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ao
	T = O + h
	if T < c {
		g = g + 16
		O = T
		goto p
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(U+85))))
	if ap&8 == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(U+28)))
	V = *(*int32)(unsafe.Add(a, uint32(l2+aq)))
	if V != 0 {
		goto r
	}
q:
	ar = Fn849(m, l0, l2, d, c&2147483647, 0)
	a = m.M
	f = ar
a:
	if d == b+32 {
		l = f
		goto b
	}
	Fn2364(m, d)
	a = m.M
	l = f
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = 1
	goto m
r:
	i = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, d, c, 0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if i != 0 {
		goto s
	}
	if n == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if as != 0 {
		f = 0
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	t = 0
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = m.G0
	u = au - 16
	m.G0 = u
	W = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b
	if o == t {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto d
	}
	Fn2143(m, o)
	a = m.M
d:
	k = Fn3063(m, 16879879, b)
	a = m.M
	if k == 0 {
		goto e
	}
	Fn4106(m, l0, at, k)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto e
	}
	Fn2143(m, k)
	a = m.M
e:
	m.G0 = u + 16
	f = t
	goto a
s:
	if n == 0 {
		f = i
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if av == 0 {
		f = i
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	Fn2143(m, i)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	v = 16
	ad = b + v
	ay = m.G0
	w = ay - v
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ad
	Fn4133(m, l0, ax, 16797469, ad)
	a = m.M
	m.G0 = w + v
	f = aw
	goto a
}
func Fn918(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, l, n, o, I, h, d, J, K, p, q, L, N, r, s int32
	var O, P, i, t, Q, R, e, S, T, u, j, U, v, V, W, w int32
	var X, Y, x, Z, aa, y, ab, ac, z, ad, ae, af, ag, A, b, ah int32
	var ai, aj, ak, al, B, k, f, C, g, D, E, F, am, an, G int32
	_, _ = af, aj
	H = m.G0
	c = H - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if l < n {
		goto a
	}
	if n < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if o < 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if I < 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&8 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if p == 0 {
		goto a
	}
	q = 4
	L = *(*int32)(unsafe.Add(a, uint32(p+q)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if r == 0 {
		goto a
	}
	s = 4
	O = *(*int32)(unsafe.Add(a, uint32(r+s)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&s == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if i == 0 {
		goto a
	}
	t = 4
	Q = *(*int32)(unsafe.Add(a, uint32(i+t)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&t == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if e == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&8 == 0 {
		goto a
	}
	u = 8
	j = *(*int32)(unsafe.Add(a, uint32(i+u)))
	U = *(*int32)(unsafe.Add(a, uint32(e+u)))
	if j != U {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(v+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&16 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&16 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&16 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if y == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&8 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if z == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&8 != 0 {
		goto d
	}
a:
	af = 0
	ag = m.G0
	A = 16
	b = ag - A
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16962146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 465
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = Fn4107(m, ah, ai, 16881121, b)
	a = m.M
	m.G0 = b + A
b:
	G = -1
e:
	m.G0 = c + 16
	return G
d:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if (ak|(d+16))&1 != 0 {
		al = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, al, 16953293)
		a = m.M
		goto b
	}
	if 1 <= j {
		goto f
	}
	E = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = E
	F = 31
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < h<<29>>(uint(F)%32)-(o+l)+h<<28>>(uint(F)%32)+am {
		G = 0
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, an, 16894189)
	a = m.M
	goto b
f:
	B = j
	k = e + 16
	f = 0
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C&32 == 0 {
		goto i
	}
	g = f + 1
c:
	D = B + -1
	if D != 0 {
		B = D
		k = k + 1
		f = g
		goto h
	}
	E = g
	goto g
i:
	if C&64 != 0 {
		g = f
		goto c
	}
	g = f
	goto c
}
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, f, H, am, an, ao, q, ap, k, b, I, J, aq, ar, as, at int32
	var K, r, g, L, N, au, s, t, O, av, l, P, h, u, v, aw int32
	var ax, ay, e, az, Q, w, R, aA, S, d, aB, aC, x, T, U, i int32
	var V, aD, j, W, X, n, aE, Y, aF, Z, y, aa, z, A, ab, ac int32
	var ad, B, ae, aG, af, C, D, E, aH, o, aI, F, aJ, aK, ag, aL int32
	var ah, aM, ai, G, aN, p, aO, aP, aQ, c int32
	var aj int64
	var aR, aS, aT, aU, ak float64
	_ = aQ
	al = m.G0
	f = al - 16
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if H < 2 {
		goto k
	}
	am = Fn982(m, l0, l1, l2)
	a = m.M
	c = am
a:
	m.G0 = f + 16
	return c
k:
	if l2 == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if an != 0 {
		ao = Fn982(m, l0, l1, l2)
		a = m.M
		c = ao
		goto a
	}
l:
	if H != 0 {
		goto m
	}
	q = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	k = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	if k == q {
		c = q
		goto a
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(k+16))) = aj
	*(*int64)(unsafe.Add(a, uint32(k+8))) = aj
	c = k
	goto a
m:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l0 != 20159388 {
		goto d
	}
	if I != 20159388 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto n
	}
	c = b
	goto a
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if aq&16 == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&16 != 0 {
		goto p
	}
	Fn4146(m, 16962116, 9518)
	a = m.M
	d = 0
b:
	if d != 0 {
		goto q
	}
	c = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
	c = b
	goto a
o:
	i = Fn973(m, b)
	a = m.M
	if i == 0 {
		goto r
	}
	aR = *(*float64)(unsafe.Add(a, uint32(i+16)))
	aS = *(*float64)(unsafe.Add(a, uint32(i+8)))
	V = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	j = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, l0, V)
	a = m.M
	if j == V {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(j+16))) = aR
	*(*float64)(unsafe.Add(a, uint32(j+8))) = aS
s:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		c = j
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		c = j
		goto a
	}
	Fn2143(m, i)
	a = m.M
	c = j
	goto a
q:
	aB = Fn3113(m, d, f+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = Fn5195(m, aB, aC, 16785236, b, l0, 266)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		c = x
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		c = x
		goto a
	}
	Fn2143(m, d)
	a = m.M
	c = x
	goto a
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if at&64 == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		S = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
	d = b
	goto b
e:
	d = S
	goto b
t:
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = Fn3041(m, r, 127)
	a = m.M
	if g == 0 {
		d = 0
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if L&32 == 0 {
		goto u
	}
	if L&64 != 0 {
		goto v
	}
	N = 28
w:
	s = g + N
x:
	t = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if t&32 == 0 {
		goto y
	}
	if t&64 != 0 {
		goto z
	}
	O = 28
A:
	l = b + O
B:
	if r < 1 {
		goto f
	}
	P = 0
	h = P
	u = P
	v = l
C:
	switch int32(uint32(t)>>2)&7 + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l+u)))
	e = ay
g:
	if 126 < uint32(e) {
		goto F
	}
	w = e
h:
	*(*uint8)(unsafe.Add(a, uint32(s+h))) = uint8(w)
	R = h + 1
	if r != R {
		h = R
		u = u + 4
		v = v + 2
		goto C
	}
f:
	S = g
	goto e
u:
	au = *(*int32)(unsafe.Add(a, uint32(g+28)))
	s = au
	goto x
v:
	N = 20
	goto w
y:
	av = *(*int32)(unsafe.Add(a, uint32(b+28)))
	l = av
	goto B
z:
	O = 20
	goto A
G:
	aA = 63
	*(*uint16)(unsafe.Add(a, uint32(s+h))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(g+8))) = h + 1
	goto f
E:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	e = ax
	goto g
D:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+h))))
	e = aw
	goto g
F:
	if e == 127 {
		goto H
	}
	az = Fn3013(m, e)
	a = m.M
	if az != 0 {
		w = 32
		goto h
	}
H:
	Q = Fn3018(m, e)
	a = m.M
	if Q < 0 {
		goto G
	}
	w = Q + 48
	goto h
r:
	n = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if Y == n {
		Z = n
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aF
I:
	if Z != 0 {
		c = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if y == 20159388 {
		goto J
	}
	aa = 20159388
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if z != 0 {
		goto K
	}
	A = y
L:
	if A != aa {
		goto M
	}
	D = 1
i:
	if D == 0 {
		goto N
	}
J:
	aT = *(*float64)(unsafe.Add(a, uint32(b+16)))
	aU = *(*float64)(unsafe.Add(a, uint32(b+8)))
	E = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	o = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l0, E)
	a = m.M
	if o == E {
		c = E
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(o+16))) = aT
	*(*float64)(unsafe.Add(a, uint32(o+8))) = aU
	c = o
	goto a
N:
	aI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(aI+48)))
	if F == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F+72)))
	if aJ != 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if aK == 0 {
		goto j
	}
O:
	ak = Fn1340(m, b)
	a = m.M
	if base.F64_ne(ak, float64(-1)) != 0 {
		goto P
	}
	ag = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if ah == ag {
		ai = ag
		goto Q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = aM
Q:
	if ai != 0 {
		c = n
		goto a
	}
P:
	G = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	p = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, l0, G)
	a = m.M
	if p == G {
		c = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p+16))) = 0
	*(*float64)(unsafe.Add(a, uint32(p+8))) = ak
	c = p
	goto a
c:
	D = C
	goto i
K:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ad < 1 {
		C = ac
		goto c
	}
	B = z + 16
	ae = ad
R:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == aa {
		goto S
	}
	af = ae + -1
	if af == 0 {
		C = ac
		goto c
	}
	B = B + 4
	ae = af
	goto R
T:
	C = 0
	goto c
M:
	ab = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if ab != 0 {
		A = ab
		goto L
	}
	goto T
S:
	D = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	aQ = Fn4102(m, aP, 16976515, f)
	a = m.M
	c = aO
	goto a
}
func Fn1279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, h, r, ag, ah, d, ai, s, aj, ak, al, t, u, am, an, v int32
	var ao, ap, aq, ar, w, x, as, i, at, g, au, y, z, av, c, aw int32
	var ax, A, B, C, ay, az, aA, D, aB, aC, k, E, F, G, aD, e int32
	var H, aE, aF, aG, aH, aI, aJ, aK, aL, aM, I, J, aN, aO, l, K int32
	var L, N, O, aP, aQ, f, P, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var Q, R, a0, a1, n, S, T, U, o, a2, p, a3, a4, V, a5, W int32
	var a6, q, a7, a8, X, a9, Y, ba, bb, Z, bc, aa, j, ab, ac, ad int32
	var bd, be, ae, bf, bg, b int32
	af = m.G0
	h = af - 16
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if r != 2 {
		goto k
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, ah, 17040267)
	a = m.M
	b = ag
a:
	m.G0 = h + 16
	return b
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+35))))
	if ai == 5 {
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
		s = 0
		aj = *(*int32)(unsafe.Add(a, _consts[9]))
		ak = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4106(m, ak, aj, s)
		a = m.M
		b = s
		goto a
	}
	if r != 0 {
		goto l
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+34))))
	if al == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != 0 {
		goto n
	}
	Fn4115(m, u, 16905060)
	a = m.M
	b = t
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	ae = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*uint8)(unsafe.Add(a, uint32(bf+34))) = uint8(ae)
	bg = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, bg, 16795364)
	a = m.M
	b = ae
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+34))) = uint8(p)
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if V == p {
		W = p
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = a5
o:
	a6 = Fn4117(m, W, a3)
	a = m.M
	if a6 != 0 {
		goto p
	}
	q = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if X == q {
		Y = q
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a9
q:
	ba = Fn4117(m, Y, a7)
	a = m.M
	if ba == 0 {
		b = q
		goto a
	}
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != 0 {
		b = 0
		goto a
	}
	Z = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = bc + 88
	j = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	if j == Z {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto f
	}
	Fn2143(m, j)
	a = m.M
f:
	ad = 0
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4106(m, be, bd, ad)
	a = m.M
	b = ad
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = Fn1284(m, d, 0, x, aP, aQ)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto s
	}
	aR = Fn4116(m)
	a = m.M
	if aR != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4113(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	aU = Fn4121(m, aT)
	a = m.M
	if aU != 0 {
		goto u
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[16]))
	aX = Fn4121(m, aW)
	a = m.M
	if aX == aV {
		goto d
	}
u:
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(P+33))) = uint8(aY)
d:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(P+34))) = uint8(U)
	o = U
v:
	if o != 0 {
		b = o
		goto a
	}
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		goto w
	}
	aE = Fn4116(m)
	a = m.M
	if aE != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4113(m, aF)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = Fn4121(m, aG)
	a = m.M
	if aH != 0 {
		goto y
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[16]))
	aK = Fn4121(m, aJ)
	a = m.M
	if aK == aI {
		goto e
	}
y:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(H+33))) = uint8(aL)
e:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(H+34))) = uint8(N)
	O = N
z:
	b = O
	goto a
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 20182144 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4113(m, az)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto i
	}
	Fn2143(m, c)
	a = m.M
i:
	G = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aD == G {
		goto c
	}
	e = G
	goto h
j:
	Fn2143(m, C)
	a = m.M
	goto b
l:
	av = Fn1253(m, d, l1, h+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if av == 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aw != 0 {
		e = c
		goto h
	}
	if c == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ax != 20182660 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto b
	}
	C = c
	goto j
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+33))))
	if an == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	v = 0
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4106(m, ap, ao, v)
	a = m.M
	b = v
	goto a
n:
	Fn4115(m, u, 16904957)
	a = m.M
	b = t
	goto a
C:
	if l1 != 20199788 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4115(m, ar, 16921452)
		a = m.M
		b = aq
		goto a
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(d+34))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != 0 {
		goto r
	}
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(d+33))) = uint8(as)
	i = 0
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	g = Fn1284(m, d, i, at, i, i)
	a = m.M
	if g == i {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 20182660 {
		b = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z == 0 {
		C = g
		goto j
	}
	goto b
B:
	if c == 20199788 {
		aA = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4113(m, aA)
		a = m.M
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if c != 0 {
		goto D
	}
	aB = Fn848(m, D)
	a = m.M
	k = aB
E:
	if k == 0 {
		goto g
	}
	Fn4104(m, k)
	a = m.M
	goto g
D:
	aC = Fn861(m, D, c)
	a = m.M
	k = aC
	goto E
w:
	aM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aM != 20182660 {
		O = e
		goto z
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if J != 0 {
		goto F
	}
	aN = Fn848(m, I)
	a = m.M
	l = aN
G:
	if l == 0 {
		goto H
	}
	Fn4104(m, l)
	a = m.M
H:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
	goto e
F:
	aO = Fn861(m, I, J)
	a = m.M
	l = aO
	goto G
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aZ != 20182660 {
		o = f
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if R != 0 {
		goto I
	}
	a0 = Fn848(m, Q)
	a = m.M
	n = a0
J:
	if n == 0 {
		goto K
	}
	Fn4104(m, n)
	a = m.M
K:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
	goto d
I:
	a1 = Fn861(m, Q, R)
	a = m.M
	n = a1
	goto J
}
func Fn1480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b, e, t, Q, R, S, u, T, v, j, U, V, W, f, w int32
	var k, l, X, Y, Z, x, aa, y, n, z, A, B, ab, o, C, ac int32
	var p, ad, ae, af, g, D, q, r, ag, ah, ai, aj, E, s, F, G int32
	var H, ak, h, al, I, J, am, K, i, L, d, N, O, c int32
	P = m.G0
	b = P - 64
	m.G0 = b
	if l1 == 20199788 {
		goto d
	}
	e = l1
e:
	if e == 0 {
		goto f
	}
	t = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&t != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, S, 16800448)
	a = m.M
	c = -1
a:
	m.G0 = b + 64
	return c
b:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(I) < 2 {
		goto h
	}
	J = al + I&4095<<3
	am = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	if am != l0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21]))) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
h:
	K = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	if e == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
c:
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	d = 0
	if i == d {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		c = d
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		c = d
		goto a
	}
	Fn2143(m, i)
	a = m.M
	c = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16965758
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	o = 16
	C = b + o
	ac = m.G0
	p = ac - o
	m.G0 = p
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	ae = Fn5017(m, ad, 16966395, 16848931, C)
	a = m.M
	m.G0 = p + o
	if 0 <= ae {
		goto j
	}
	c = -1
	goto a
d:
	e = 0
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16965758
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	u = b + 48
	T = m.G0
	v = 16
	j = T - v
	m.G0 = j
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	V = Fn5017(m, U, 16966338, 16985775, u)
	a = m.M
	m.G0 = j + v
	if !(0 <= V) {
		c = -1
		goto a
	}
	W = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	if w == W {
		goto k
	}
	k = w
	l = f + 4464
l:
	if k&1 == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, 3, l0, l1)
	a = m.M
	if !(-1 < Y) {
		Z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16978775
		x = b + 32
		aa = m.G0
		y = 16
		n = aa - y
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
		Fn4119(m, 16876599, x, 0)
		a = m.M
		m.G0 = n + y
	}
m:
	z = int32(uint32(k)>>1) & 127
	if z != 0 {
		k = z
		l = l + 4
		goto l
	}
k:
	A = 20538740
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
	if B == 255 {
		h = A
		goto b
	}
	ab = B + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = uint8(ab)
	h = A
	goto b
j:
	af = 0
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
	if D == af {
		goto n
	}
	q = D
	r = g + 4464
o:
	if q&1 == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, 3, l0, 0)
	a = m.M
	if !(-1 < ah) {
		ai = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
		*(*int32)(unsafe.Add(a, uint32(b))) = 16978775
		aj = m.G0
		E = 16
		s = aj - E
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
		Fn4119(m, 16876599, b, 0)
		a = m.M
		m.G0 = s + E
	}
p:
	F = int32(uint32(q)>>1) & 127
	if F != 0 {
		q = F
		r = r + 4
		goto o
	}
n:
	G = 20538740
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))))
	if H == 255 {
		h = G
		goto b
	}
	ak = H + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = uint8(ak)
	h = G
	goto b
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, e, P, Q, R, t, S, u, j, T, U, V, f, v, k int32
	var l, W, X, Y, w, Z, x, n, y, z, A, aa, o, B, ab, p int32
	var ac, ad, ae, g, C, q, r, af, ag, ah, ai, D, s, E, F, G int32
	var aj, h, ak, H, I, al, J, i, K, d, L, N, c int32
	O = m.G0
	b = O - 64
	m.G0 = b
	if l1 == 20199788 {
		goto d
	}
	e = l1
e:
	if e == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&32 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, R, 16799119)
	a = m.M
	c = -1
a:
	m.G0 = b + 64
	return c
b:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(H) < 2 {
		goto h
	}
	I = ak + H&4095<<3
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	if al != l0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21]))) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
h:
	J = l0 + 32
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if e == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
c:
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	d = 0
	if i == d {
		c = d
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		c = d
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		c = d
		goto a
	}
	Fn2143(m, i)
	a = m.M
	c = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16965743
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	o = 16
	B = b + o
	ab = m.G0
	p = ab - o
	m.G0 = p
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	ad = Fn5017(m, ac, 16966395, 16848931, B)
	a = m.M
	m.G0 = p + o
	if 0 <= ad {
		goto j
	}
	c = -1
	goto a
d:
	e = 0
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16965743
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	t = b + 48
	S = m.G0
	u = 16
	j = S - u
	m.G0 = j
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	U = Fn5017(m, T, 16966338, 16985775, t)
	a = m.M
	m.G0 = j + u
	if !(0 <= U) {
		c = -1
		goto a
	}
	V = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	if v == V {
		goto k
	}
	k = v
	l = f + 4464
l:
	if k&1 == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, 4, l0, l1)
	a = m.M
	if !(-1 < X) {
		Y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16978808
		w = b + 32
		Z = m.G0
		x = 16
		n = Z - x
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
		Fn4119(m, 16876599, w, 0)
		a = m.M
		m.G0 = n + x
	}
m:
	y = int32(uint32(k)>>1) & 127
	if y != 0 {
		k = y
		l = l + 4
		goto l
	}
k:
	z = 20538740
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
	if A == 255 {
		h = z
		goto b
	}
	aa = A + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = uint8(aa)
	h = z
	goto b
j:
	ae = 0
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
	if C == ae {
		goto n
	}
	q = C
	r = g + 4464
o:
	if q&1 == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, 4, l0, 0)
	a = m.M
	if !(-1 < ag) {
		ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
		*(*int32)(unsafe.Add(a, uint32(b))) = 16978808
		ai = m.G0
		D = 16
		s = ai - D
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
		Fn4119(m, 16876599, b, 0)
		a = m.M
		m.G0 = s + D
	}
p:
	E = int32(uint32(q)>>1) & 127
	if E != 0 {
		q = E
		r = r + 4
		goto o
	}
n:
	F = 20538740
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))))
	if G == 255 {
		h = F
		goto b
	}
	aj = G + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = uint8(aj)
	h = F
	goto b
}
func Fn1582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ar, y, z, f, A, q, B, r, C, D, E, i, e, F, G int32
	var H, I, j, J, as, at, K, L, g, s, au, av, k, l, c, N int32
	var O, P, n, Q, aw, R, ax, S, T, U, ay, t, V, W, X, az int32
	var Y, aA, Z, aa, aB, aC, ab, aD, ac, aE, ad, aF, ae, o, af, ag int32
	var d, u, ah, ai, aj, ak, p, al, aG, am, an, ao, v, ap, w, aq int32
	var x, h int32
	_, _ = at, ax
	b = Fn570(m, l1)
	a = m.M
	if b == 0 {
		return -1
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	y = *(*int32)(unsafe.Add(a, uint32(ar+112)))
	z = -1
	f = Fn502(m, l1, 8)
	a = m.M
	if z < f {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		h = z
		goto a
	}
	q = -1
	B = A + q
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		x = q
		goto e
	}
	h = q
a:
	return h
e:
	Fn2143(m, b)
	a = m.M
	h = x
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f^2147483647 < r {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != 0 {
		goto m
	}
	if f == 0 {
		goto f
	}
	if 536870910 < uint32(f) {
		goto g
	}
	D = (f + 1) & -2
	E = Fn2361(m, D<<2)
	a = m.M
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = E
f:
	K = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K == 0 {
		goto n
	}
	L = l0 + 8
	g = K
o:
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if au <= s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = s + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(av+s<<2))) = g
q:
	W = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		g = W
		goto o
	}
n:
	X = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if Y == X {
		Z = X
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aA
r:
	if Z == 0 {
		goto b
	}
	aa = 0
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if ab == aa {
		ac = aa
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aD
s:
	aE = Fn4117(m, ac, aB)
	a = m.M
	if aE == 0 {
		goto h
	}
	ad = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aF + 88
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if o == ad {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto b
	}
	Fn2143(m, o)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u <= d {
		goto c
	}
	if u < 33 {
		goto c
	}
	if u>>1 <= d {
		goto c
	}
	ah = 3
	ai = -4
	aj = (d + d>>(uint(ah)%32) + 6) & ai
	if aj-d < 0 {
		goto t
	}
	ak = aj
u:
	if d != 0 {
		goto v
	}
	p = 0
w:
	if 536870911 < uint32(p) {
		goto x
	}
	al = l0 + 12
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	am = Fn2363(m, aG, p<<2)
	a = m.M
	if am != 0 {
		goto y
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an <= 1073741823 {
		goto z
	}
	return 0
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap <= 1073741823 {
		goto A
	}
	return -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = J
	goto d
g:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = Fn1131(m, as)
	a = m.M
	goto h
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	e = r + f
	if i < e {
		goto C
	}
	if i < 33 {
		goto d
	}
	if i>>1 <= e {
		goto d
	}
C:
	F = 3
	G = -4
	H = (e + e>>(uint(F)%32) + 6) & G
	if H-e < f {
		goto D
	}
	I = H
E:
	if e != 0 {
		goto F
	}
	j = 0
G:
	if 536870911 < uint32(j) {
		goto H
	}
	J = Fn2363(m, C, j<<2)
	a = m.M
	if J != 0 {
		goto B
	}
H:
	if e < i {
		goto d
	}
	goto g
D:
	I = (e + F) & G
	goto E
F:
	j = I
	goto G
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = l + 1
	if k < c {
		goto i
	}
	if k < 33 {
		goto I
	}
	if c < k>>1 {
		goto i
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(ay+l<<2))) = g
	t = 0
k:
	V = t
J:
	if V < 0 {
		goto h
	}
	goto q
i:
	N = -4
	O = (l + c>>3 + 7) & N
	if O-c < 1 {
		goto K
	}
	P = O
L:
	if c != 0 {
		goto M
	}
	n = 0
N:
	if 536870911 < uint32(n) {
		goto O
	}
	Q = l0 + 12
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = Fn2363(m, aw, n<<2)
	a = m.M
	if R != 0 {
		goto P
	}
O:
	if k <= c {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	goto j
K:
	P = l&N + 4
	goto L
M:
	n = P
	goto N
Q:
	ax = Fn4136(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		t = -1
		goto k
	}
	T = -1
	U = S + T
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		t = T
		goto k
	}
	Fn2143(m, g)
	a = m.M
	V = -1
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	goto c
t:
	ak = (d + ah) & ai
	goto u
v:
	p = ak
	goto w
z:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	v = 0
	if ao == v {
		x = v
		goto e
	}
	h = v
	goto a
A:
	w = -1
	aq = ap + w
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		h = w
		goto a
	}
	x = w
	goto e
}
func Fn1788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, K, b, c, n, L, N, o, O, p, d, q, P, Q, r, R int32
	var s, e, t, S, T, u, U, v, f, w, V, W, x, X, y, g int32
	var z, Y, Z, A, aa, B, h, C, ab, ac, D, ad, E, i, F, ae int32
	var af, j, G, ag, k, H, ah, ai, aj, I, l int32
	J = 0
	K = m.G0
	b = K - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	if l0&1 == J {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
		if n == 0 {
		} else {
			L = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < L {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
				N = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[23])))
				*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
				o = b + 112
				O = m.G0
				p = 16
				d = O - p
				m.G0 = d
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
				Fn4119(m, 16998766, o, 0)
				a = m.M
				m.G0 = d + p
			}
		}
	}
	if l0&2 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
		if q == 0 {
		} else {
			P = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < P {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
				Q = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[23])))
				*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
				r = b + 96
				R = m.G0
				s = 16
				e = R - s
				m.G0 = e
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
				Fn4119(m, 16998766, r, 0)
				a = m.M
				m.G0 = e + s
			}
		}
	}
	if l0&4 == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
		if t == 0 {
		} else {
			S = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < S {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
				T = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[23])))
				*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
				u = b + 80
				U = m.G0
				v = 16
				f = U - v
				m.G0 = f
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
				Fn4119(m, 16998766, u, 0)
				a = m.M
				m.G0 = f + v
			}
		}
	}
	if l0&8 == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
		if w == 0 {
		} else {
			V = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < V {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
				W = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[23])))
				*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
				x = b + 64
				X = m.G0
				y = 16
				g = X - y
				m.G0 = g
				*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
				Fn4119(m, 16998766, x, 0)
				a = m.M
				m.G0 = g + y
			}
		}
	}
	if l0&16 == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
		if z == 0 {
		} else {
			Y = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < Y {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
				Z = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[23])))
				*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
				A = b + 48
				aa = m.G0
				B = 16
				h = aa - B
				m.G0 = h
				*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
				Fn4119(m, 16998766, A, 0)
				a = m.M
				m.G0 = h + B
			}
		}
	}
	if l0&32 == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
		if C == 0 {
		} else {
			ab = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < ab {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
				ac = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[23])))
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
				D = b + 32
				ad = m.G0
				E = 16
				i = ad - E
				m.G0 = i
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
				Fn4119(m, 16998766, D, 0)
				a = m.M
				m.G0 = i + E
			}
		}
	}
	if l0&64 == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
		if F == 0 {
		} else {
			ae = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < ae {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
				af = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[23])))
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
				j = 16
				G = b + j
				ag = m.G0
				k = ag - j
				m.G0 = k
				*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
				Fn4119(m, 16998766, G, 0)
				a = m.M
				m.G0 = k + j
			}
		}
	}
	if l0&128 == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
		if H == 0 {
		} else {
			ah = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < ah {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
				ai = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[23])))
				*(*int32)(unsafe.Add(a, uint32(b))) = ai
				aj = m.G0
				I = 16
				l = aj - I
				m.G0 = l
				*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
				Fn4119(m, 16998766, b, 0)
				a = m.M
				m.G0 = l + I
			}
		}
	}
	m.G0 = b + 128
	return
}
func Fn1875(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, B, C, aq, ar, as, c, r, D, at, E, au, F, G, av, h int32
	var i, aw, ax, j, s, H, I, ay, k, t, J, K, u, b, v, L int32
	var N, az, w, O, P, f, Q, R, d, aA, S, x, T, y, U, V int32
	var W, X, l, aB, Y, Z, aa, ab, ac, aC, ad, aD, aE, n, o, aF int32
	var aG, ae, af, ag, z, ah, ai, g, aH, aI, aJ, aK, aj, ak, al, am int32
	var A, an, aL, ao, aM, p, ap, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		return 0
	}
	B = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if C != aq {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4115(m, as, 16882609)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(B))) = -1
		return ar
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if r == 0 {
		goto h
	}
	if C <= c {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+24)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	E = r + 4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	F = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E+au<<(uint(F)%32)+c))))
	av = *(*int32)(unsafe.Add(a, uint32(E+G<<(uint(F)%32))))
	u = int32(int64(D)+int64(int32(1)<<(uint(at)%32))) + G<<3 + 20
	b = av
	v = c
d:
	L = l0 + 24
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, az, 16886655)
	a = m.M
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		q = w
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		q = w
		goto b
	}
	Fn2143(m, e)
	a = m.M
	return 0
b:
	return q
i:
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = v + 1
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 1
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	S = d + 16
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	T = d + 20
	y = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	if V != 0 {
		goto e
	}
	Fn2143(m, x)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	if X != 0 {
		goto f
	}
	Fn2143(m, y)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	l = d + -8
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if aB != 0 {
		q = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+3836)))
	aa = Z + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	ac = d + -4
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | aC&3
	ad = Y + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = l
	return d
h:
	h = *(*int32)(unsafe.Add(a, uint32(e+24)))
	i = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	if aw == 0 {
		goto m
	}
	if i <= c {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	j = int32(int64(h)+int64(int32(1)<<(uint(ax)%32))) + c<<3 + 20
	s = c
n:
	H = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if H != 0 {
		u = j
		b = H
		v = s
		goto d
	}
	I = s + 1
	if i != I {
		j = j + 8
		s = I
		goto n
	}
	goto a
m:
	if i <= c {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	k = int32(int64(int32(1)<<(uint(ay)%32))+int64(c*12)) + h + 24
	t = c
o:
	J = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if J != 0 {
		u = k
		b = J
		v = t
		goto d
	}
	K = t + 1
	if i == K {
		goto a
	}
	k = k + 12
	t = K
	goto o
l:
	aE = 0
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	if o == aE {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = aG + -1
	Fn2196(m, o)
	a = m.M
	g = o
q:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = b
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+85))))
	if aI&64 != 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+85))))
	if aK&64 == 0 {
		p = g
		goto c
	}
r:
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	A = g + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	an = g + -4
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | aL&3
	ao = aj + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = A
	ap = g
s:
	q = ap
	goto b
c:
	ap = p
	goto s
p:
	ae = Fn4221(m, 20217248, 2)
	a = m.M
	if ae != 0 {
		g = ae
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto g
	}
	Fn2143(m, f)
	a = m.M
g:
	z = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		p = z
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		p = z
		goto c
	}
	Fn2143(m, b)
	a = m.M
	p = z
	goto c
}
func Fn1968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, e, C, k, t, D, E, l, af, d, ag, h, F, ah, ai, G int32
	var u, aj, n, i, ak, c, r, al, v, H, am, an, ao, I, J, w int32
	var K, ap, aq, f, j, x, L, N, o, O, P, g, p, y, Q, R int32
	var s, S, T, U, V, z, ar, W, as, X, Y, at, Z, q, A, aa int32
	var ab, B, ac, ad, au, b int32
	_, _, _, _ = am, an, ap, aq
	ae = m.G0
	e = ae - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 20191392 {
		goto j
	}
	if C != 20194384 {
		goto k
	}
j:
	k = Fn1836(m, l1)
	a = m.M
	if k != 0 {
		goto l
	}
	b = -1
a:
	m.G0 = e + 16
	return b
k:
	l = -1
	af = Fn2157(m, l1, 20294028, e+12)
	a = m.M
	if af < 0 {
		b = l
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == 0 {
		goto m
	}
	ag = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F+85))))
	if ah&8 == ag {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F+28)))
	G = *(*int32)(unsafe.Add(a, uint32(d+ai)))
	if G != 0 {
		goto o
	}
n:
	u = 0
	aj = Fn849(m, h, d, u, u, u)
	a = m.M
	j = aj
p:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	if N != 0 {
		goto d
	}
	Fn2143(m, x)
	a = m.M
d:
	if j == 0 {
		b = l
		goto a
	}
	o = Fn570(m, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto e
	}
	Fn2143(m, j)
	a = m.M
e:
	if o == 0 {
		b = l
		goto a
	}
q:
	g = Fn571(m, o)
	a = m.M
	if g == 0 {
		goto r
	}
	p = Fn503(m, l1, g)
	a = m.M
	if p != 0 {
		goto s
	}
	s = -1
c:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto f
	}
	Fn2143(m, g)
	a = m.M
f:
	if s == 0 {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto g
	}
	Fn2143(m, o)
	a = m.M
g:
	if g != 0 {
		b = -1
		goto a
	}
	z = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if W == z {
		X = z
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = as
t:
	if X != 0 {
		goto u
	}
	Y = z
v:
	b = Y
	goto a
l:
	t = Fn1970(m, l0, k)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = t
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		b = t
		goto a
	}
	Fn2143(m, k)
	a = m.M
	b = t
	goto a
m:
	at = Fn2157(m, l1, 20293768, e+12)
	a = m.M
	if at < 0 {
		b = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z == 0 {
		goto w
	}
	q = Fn1971(m, Z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if ab != 0 {
		goto h
	}
	Fn2143(m, A)
	a = m.M
h:
	if q == 0 {
		b = l
		goto a
	}
	B = Fn1970(m, l0, q)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		b = B
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		b = B
		goto a
	}
	Fn2143(m, q)
	a = m.M
	b = B
	goto a
o:
	n = 0
	i = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, n, n, n)
	a = m.M
	ak = m.G0
	c = ak - 64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto x
	}
	if r == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if al != 0 {
		f = 0
		goto b
	}
y:
	v = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	am = Fn4107(m, h, H, 16879879, c+16)
	a = m.M
	f = v
b:
	m.G0 = c + 64
	j = f
	goto p
x:
	if r == 0 {
		f = i
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ao == 0 {
		f = i
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto i
	}
	Fn2143(m, i)
	a = m.M
i:
	w = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	ap = Fn4132(m, h, K, 16797469, c+48)
	a = m.M
	f = w
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	an = Fn4107(m, h, H, 16879833, c)
	a = m.M
	f = v
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	aq = Fn4132(m, h, K, 16797426, c+32)
	a = m.M
	f = w
	goto b
s:
	y = Fn509(m, l0, g, p)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		s = y
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		s = y
		goto c
	}
	Fn2143(m, p)
	a = m.M
	s = y
	goto c
u:
	Y = -1
	goto v
w:
	au = Fn1970(m, l0, l1)
	a = m.M
	b = au
	goto a
}
func Fn1996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, y, z, A, B, C, D, d, e, f, al, o, am, E, an, F int32
	var ao, p, G, H, I, q, r, ap, J, K, s, L, N, O, P, g int32
	var h, i, aq, t, ar, Q, as, R, at, u, S, T, U, v, w, au int32
	var V, W, X, av, aw, ax, ay, Y, az, Z, aA, aa, ab, aB, aC, j int32
	var c, aD, k, ac, ad, ae, aE, aF, x, af, l, n, ag, aG, aH, ah int32
	var ai, aj, aI, ak int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	switch b {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if b < 1 {
		goto e
	}
	y = b & 3
	z = 28
	A = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	B = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	if uint32(b) < 4 {
		G = 0
		goto f
	}
	C = 0
	D = C
	d = C
g:
	e = A + d
	f = B + d
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	o = 4
	am = *(*int32)(unsafe.Add(a, uint32(f+o)))
	*(*int32)(unsafe.Add(a, uint32(e+o))) = am
	E = 8
	an = *(*int32)(unsafe.Add(a, uint32(f+E)))
	*(*int32)(unsafe.Add(a, uint32(e+E))) = an
	F = 12
	ao = *(*int32)(unsafe.Add(a, uint32(f+F)))
	*(*int32)(unsafe.Add(a, uint32(e+F))) = ao
	p = D + o
	if b&2147483644 != p {
		D = p
		d = d + 16
		goto g
	}
	if y == 0 {
		goto h
	}
	G = p
f:
	H = G << 2
	I = y
	q = B + H
	r = A + H
i:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	J = 4
	K = I + -1
	if K != 0 {
		I = K
		q = q + J
		r = r + J
		goto i
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if s == 0 {
		goto b
	}
	L = b & 3
	N = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if uint32(b) < 4 {
		S = 0
		goto j
	}
	O = 0
	P = O
	g = O
k:
	h = N + g
	i = s + g
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	t = 4
	ar = *(*int32)(unsafe.Add(a, uint32(i+t)))
	*(*int32)(unsafe.Add(a, uint32(h+t))) = ar
	Q = 8
	as = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	*(*int32)(unsafe.Add(a, uint32(h+Q))) = as
	R = 12
	at = *(*int32)(unsafe.Add(a, uint32(i+R)))
	*(*int32)(unsafe.Add(a, uint32(h+R))) = at
	u = P + t
	if b&2147483644 != u {
		P = u
		g = g + 16
		goto k
	}
	if L == 0 {
		goto a
	}
	S = u
j:
	T = S << 2
	U = L
	v = s + T
	w = N + T
l:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	V = 4
	W = U + -1
	if W != 0 {
		U = W
		v = v + V
		w = w + V
		goto l
	}
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(j+c<<2+-4))) = aD
	k = c + -2
	if k < 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if c&1 != 0 {
		x = k
		goto m
	}
	ad = 2
	ae = c<<(uint(ad)%32) + -4
	aE = *(*int32)(unsafe.Add(a, uint32(ac+ae)))
	aF = *(*int32)(unsafe.Add(a, uint32(j+ae)))
	*(*int32)(unsafe.Add(a, uint32(j+k<<(uint(ad)%32)))) = aE * aF
	x = c + -3
m:
	if k == 0 {
		goto a
	}
	af = x << 2
	l = ac + af
	n = af + j + 4
	ag = x + 1
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = aG * aH
	*(*int32)(unsafe.Add(a, uint32(n+-4))) = ah
	ai = -8
	aj = n + ai
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI * ah
	ak = ag + -2
	if ak != 0 {
		l = l + ai
		n = aj
		ag = ak
		goto n
	}
	goto a
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if aC != 0 {
		goto a
	}
	goto b
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if X == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = av
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(az))) = Y
	Z = 32
	aA = *(*int32)(unsafe.Add(a, uint32(l0+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	if aa != 0 {
		goto q
	}
	ab = l1 + 12
r:
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = 0
	return
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ay = base.I32_div_s(aw, ax)
	Y = ay
	goto p
q:
	ab = aa
	goto r
}
func Fn2095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, d, aF, aG, aH, aI, J, h, aJ, K, L, N, aK, A, n, B int32
	var aL, O, P, s, Q, R, i, S, T, t, aM, aN, aO, aP, aQ, C int32
	var U, aR, aS, o, V, aT, aU, W, aV, j, k, c, D, X, Y, u int32
	var aW, Z, aX, aY, aZ, aa, ab, ac, l, b, ad, ae, af, E, a0, a1 int32
	var ag, ah, ai, F, a2, v, aj, a3, a4, G, a5, a6, a7, p, a8, a9 int32
	var ak, al, ba, bb, bc, e, bd, q, be, bf, am, an, f, bg, bh, w int32
	var ao, ap, aq, ar, bi, x, H, as, at, au, av, I, aw, bj, bk, ax int32
	var bl, g, bm, y, ay, az, aA, aB, bn, aC, aD, bo, bp, z int32
	var r, bq int64
	_, _, _, _, _ = aH, aP, aZ, a1, a4
	aE = m.G0
	d = aE - 32
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aF != 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 20198832
	aH = 1920
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	J = aI + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = J
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = J
w:
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l1 == 3 {
		goto m
	}
	if l1 == 1013 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1013
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	aJ = 0
	K = *(*int32)(unsafe.Add(a, _consts[34]))
	L = 16
	N = d + L
	aK = m.G0
	A = aK - L
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = N
	n = Fn3063(m, 17019663, N)
	a = m.M
	if n != 0 {
		goto y
	}
	t = -1
f:
	m.G0 = A + 16
	if t != 0 {
		z = aJ
		goto g
	}
m:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aM == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = Fn4102(m, aO, 16804619, d)
	a = m.M
	z = aN
g:
	m.G0 = d + 32
	return z
y:
	B = 0
	aL = *(*int32)(unsafe.Add(a, _consts[34]))
	if K != 0 {
		goto A
	}
	O = aL
B:
	P = 0
	s = Fn3415(m, n, O, 1, P, P)
	a = m.M
	if s != 0 {
		goto C
	}
	i = -1
h:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		t = i
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		t = i
		goto f
	}
	Fn2143(m, n)
	a = m.M
	t = i
	goto f
C:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		i = B
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	if R != 0 {
		i = B
		goto h
	}
	Fn2143(m, s)
	a = m.M
	i = B
	goto h
A:
	O = K
	goto B
z:
	aQ = 0
	C = *(*int32)(unsafe.Add(a, _consts[35]))
	if C == aQ {
		o = h
		goto i
	}
	U = Fn12691(m, C, 46)
	a = m.M
	if U == 0 {
		o = h
		goto i
	}
	aR = Fn12678(m, h, U+1)
	a = m.M
	if aR != 0 {
		o = h
		goto i
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = aS
	o = C
i:
	V = Fn12684(m, o)
	a = m.M
	if -1 < V {
		goto D
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, aU, 16901505)
	a = m.M
	j = aT
E:
	if j == 0 {
		goto a
	}
	k = 0
	c = Fn2623(m, 20199196, k)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c+17))) = r
	*(*int64)(unsafe.Add(a, uint32(c+12))) = r
	*(*int64)(unsafe.Add(a, uint32(c+28))) = r
	*(*int64)(unsafe.Add(a, uint32(c+36))) = r
	*(*int64)(unsafe.Add(a, uint32(c+44))) = r
	D = Fn1775(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = D
	if D != 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		l = k
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y == 0 {
		ac = k
		goto n
	}
	l = k
b:
	b = l
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto o
	}
	Fn2143(m, j)
	a = m.M
o:
	if b == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if af < 1 {
		goto j
	}
	E = Fn2361(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = E
	if E != 0 {
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = Fn1131(m, a0)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto a
	}
p:
	Fn2143(m, b)
	a = m.M
a:
	z = 0
	goto g
D:
	W = 0
	aV = Fn3049(m, o, V, 1, W, W)
	a = m.M
	j = aV
	goto E
n:
	Fn2143(m, c)
	a = m.M
	l = ac
	goto b
F:
	u = 0
	aW = Fn2091(m, c, D, j, u)
	a = m.M
	if aW == 0 {
		Z = c + 8
		aX = *(*int32)(unsafe.Add(a, uint32(Z)))
		Fn1786(m, aX)
		a = m.M
		Fn2200(m, c)
		a = m.M
		aY = *(*int32)(unsafe.Add(a, uint32(Z)))
		aZ = Fn1910(m, 2, aY)
		a = m.M
		Fn4214(m, c)
		a = m.M
		b = c
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		l = u
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		l = u
		goto b
	}
	ac = u
	goto n
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if F == 0 {
		goto q
	}
	a2 = m.G0
	v = a2 - 16
	m.G0 = v
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aj == 20199196 {
		goto r
	}
	a3 = Fn2626(m, aj, 20199196)
	a = m.M
	if a3 != 0 {
		goto r
	}
	a4 = Fn4135(m)
	a = m.M
	e = 0
k:
	m.G0 = v + 16
	if e == 0 {
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if bd == 0 {
		goto s
	}
	q = F
J:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if be&48 == 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, bf, 16994395)
	a = m.M
	H = -1
t:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto u
	}
	Fn2143(m, e)
	a = m.M
u:
	if H == 0 {
		goto q
	}
I:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av == 0 {
		goto p
	}
	goto a
H:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ai == 0 {
		goto j
	}
	base.MemoryFill(m, E, int32(0), ai)
	goto j
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I == 0 {
		goto d
	}
	aw = Fn12684(m, I)
	a = m.M
	if -1 < aw {
		goto L
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, bk, 16901505)
	a = m.M
	g = bj
M:
	if g == 0 {
		goto l
	}
	bm = Fn2170(m, b, 20279184, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if bm == 0 {
		goto N
	}
	if 1073741823 < y {
		goto l
	}
	ay = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto l
	}
	Fn2143(m, g)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA == 0 {
		goto p
	}
	goto a
r:
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if G == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if a6&32 == 0 {
		goto c
	}
	a7 = Fn1798(m, G, 20281184, v+12)
	a = m.M
	if a7 < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if a9&16 != 0 {
		e = p
		goto k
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
	Fn2143(m, p)
	a = m.M
c:
	ba = Fn4116(m)
	a = m.M
	if ba != 0 {
		e = 0
		goto k
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, bc, 16924059)
	a = m.M
	e = bb
	goto k
e:
	H = x
	goto t
s:
	x = 0
	goto e
K:
	am = -1
	an = 0
	f = Fn2067(m, q, b, e, an)
	a = m.M
	if f == an {
		x = am
		goto e
	}
	Fn2200(m, f)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = Fn2169(m, b, bg, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh == 0 {
		goto O
	}
	if 1073741823 < w {
		x = am
		goto e
	}
	ao = -1
	ap = w + ao
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		x = ao
		goto e
	}
	Fn2143(m, f)
	a = m.M
	H = -1
	goto t
O:
	if 1073741823 < w {
		goto v
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto v
	}
	Fn2143(m, f)
	a = m.M
v:
	ar = q + 16
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bi != 0 {
		q = ar
		goto J
	}
	goto s
d:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(b+24))) = uint8(bn)
	aC = 44
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = l0
	aD = 28
	bo = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0+aC)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = bq
	z = b
	goto g
N:
	if 1073741823 < y {
		goto d
	}
	aB = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
	goto d
L:
	ax = 0
	bl = Fn3049(m, I, aw, 1, ax, ax)
	a = m.M
	g = bl
	goto M
}
func Fn2299(m *base.Module, l0 int32) {
	a := m.M
	var w, x, f, aw, R, ax, c8, ay, S, az, c9, aA, T, aB, da, aC int32
	var U, aD, db, aE, V, W, bB, X, aF, dc, bC, aG, aH, dd, bD, aI int32
	var aJ, de, bE, aK, aL, df, bF, aM, aN, bG, b, aO, bH, bI, aP, dg int32
	var bJ, y, dh, bK, g, z, aQ, Y, aR, di, aS, Z, aT, dj, aU, aa int32
	var aV, dk, aW, ab, aX, dl, aY, ac, ad, bL, ae, aZ, dm, bM, a0, a1 int32
	var dn, bN, a2, a3, do, bO, a4, a5, dp, bP, a6, a7, bQ, c, a8, bR int32
	var af, j, dq, bS, a9, ag, k, bT, bU, bV, dr, ah, ai, ba, ds, bW int32
	var dt, bX, du, bY, dv, dw, aj, ak, bZ, A, bb, bc, b0, b1, bd, dx int32
	var b2, B, dy, b3, be, b4, al, l, dz, b5, bf, am, n, b6, b7, b8 int32
	var dA, an, ao, bg, dB, b9, dC, ca, dD, cb, dE, dF, ap, aq, cc, C int32
	var bh, dG, cd, ce, dH, dI, D, bi, cf, cg, ch, ci, cj, E, q, ar int32
	var dJ, dK, ck, r, dL, s, bj, cl, dM, dN, dO, F, cm, dP, d, o int32
	var cn, co, cp, cq, as, dQ, G, H, cr, cs, ct, cu, cv, bk, bl, I int32
	var cw, bm, cx, bn, cy, bo, cz, h, cA, cB, dR, bp, cC, dS, cD, dT int32
	var dU, dV, dW, cE, dX, bq, dY, J, cF, dZ, cG, t, cH, u, br, cI int32
	var d0, d1, d2, K, cJ, d3, e, p, cK, cL, cM, cN, at, d4, L, N int32
	var cO, cP, cQ, cR, cS, bs, bt, O, cT, bu, cU, bv, cV, bw, cW, i int32
	var cX, cY, d5, bx, cZ, d6, c0, d7, d8, d9, ea, c1, eb, P, ec, c2 int32
	var Q, v, c3, by, ed, c4, c5, c6, ee int32
	var ef, bz, eg, au, av, c7, eh, ei, bA, ej, ek int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = c8, c9, da, db, dh, di, dj, dk, dl, dq, dy, dz, dY
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	f = 3
	aw = l0 + 40
p:
	R = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = R & 3
	if ax != 1 {
		goto q
	}
	c8 = Fn12313(m)
	a = m.M
	ay = l0 + 40
r:
	S = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = S & 3
	if az != 1 {
		goto s
	}
	c9 = Fn12313(m)
	a = m.M
	aA = l0 + 40
t:
	T = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = T & 3
	if aB != 1 {
		goto u
	}
	da = Fn12313(m)
	a = m.M
	aC = l0 + 40
v:
	U = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = U & 3
	if aD != 1 {
		goto w
	}
	db = Fn12313(m)
	a = m.M
	aE = l0 + 40
x:
	V = *(*int32)(unsafe.Add(a, uint32(aE)))
	W = V & 3
	bB = 1
	X = base.B2i32(W != bB)
	if W == bB {
		b = X
		goto a
	}
	if f == W {
		b = X
		goto a
	}
	if w|base.B2i32(W != 3) == 0 {
		b = X
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	dc = base.B2i32(aF == V)
	if aF == V {
		goto y
	}
	bC = aF
z:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bC
	if dc == 0 {
		goto x
	}
	b = X
a:
	if b != 0 {
		goto A
	}
	aO = 0
B:
	bH = aO + -1
	if uint32(aO) < 2 {
		goto C
	}
	bI = Fn12372(m)
	a = m.M
	if bI != 0 {
		goto D
	}
i:
	if uint32(bH) < 10 {
		goto E
	}
	bK = 10
F:
	g = 3
	z = 0
	aQ = l0 + 40
G:
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = Y & 3
	if aR != 1 {
		goto H
	}
	di = Fn12313(m)
	a = m.M
	aS = l0 + 40
I:
	Z = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = Z & 3
	if aT != 1 {
		goto J
	}
	dj = Fn12313(m)
	a = m.M
	aU = l0 + 40
K:
	aa = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aa & 3
	if aV != 1 {
		goto L
	}
	dk = Fn12313(m)
	a = m.M
	aW = l0 + 40
M:
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = ab & 3
	if aX != 1 {
		goto N
	}
	dl = Fn12313(m)
	a = m.M
	aY = l0 + 40
O:
	ac = *(*int32)(unsafe.Add(a, uint32(aY)))
	ad = ac & 3
	bL = 1
	ae = base.B2i32(ad != bL)
	if ad == bL {
		c = ae
		goto b
	}
	if g == ad {
		c = ae
		goto b
	}
	if z|base.B2i32(ad != 3) == 0 {
		c = ae
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	dm = base.B2i32(aZ == ac)
	if aZ == ac {
		goto P
	}
	bM = aZ
Q:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bM
	if dm == 0 {
		goto O
	}
	c = ae
b:
	if c == 0 {
		aO = bK
		goto B
	}
A:
	a8 = x + 4
	bR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bR == 0 {
		bb = 1
		goto j
	}
	af = bR
R:
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	dq = base.B2i32(j == af)
	if j == af {
		goto S
	}
	bS = j
T:
	*(*int32)(unsafe.Add(a, uint32(a8))) = bS
	if j == af {
		goto U
	}
	if j != 0 {
		af = j
		goto R
	}
U:
	if j == 0 {
		bb = 1
		goto j
	}
	a9 = x + 4
	ag = 1
	k = j
V:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	bU = (k + -1) & -4194304
	bV = bU + int32(uint32(k-bU)>>15)*60
	dr = *(*int32)(unsafe.Add(a, uint32(bV+128)))
	ah = bV - dr
	ai = ah + 124
	ba = 0
	ds = Fn2222(m, ai, ba, ba)
	a = m.M
	if ds == ba {
		goto W
	}
	Fn2223(m, ai, 0)
	a = m.M
	bW = ah + 144
	dt = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	*(*int32)(unsafe.Add(a, uint32(bW))) = k
	bX = ah + 148
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = du + -1
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(bY)
	if bY&65535 != 0 {
		goto X
	}
	Fn2219(m, ai)
	a = m.M
	A = ag
f:
	if bT != 0 {
		ag = A
		k = bT
		goto V
	}
	bb = A
j:
	if bb&1 != 0 {
		goto Y
	}
	bc = 0
Z:
	b0 = bc + -1
	if uint32(bc) < 2 {
		goto aa
	}
	b1 = Fn12372(m)
	a = m.M
	if b1 != 0 {
		goto ab
	}
k:
	if uint32(b0) < 10 {
		goto ac
	}
	b3 = 10
ad:
	be = x + 4
	b4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b4 == 0 {
		bh = 1
		goto l
	}
	al = b4
ae:
	l = *(*int32)(unsafe.Add(a, uint32(be)))
	dz = base.B2i32(l == al)
	if l == al {
		goto af
	}
	b5 = l
ag:
	*(*int32)(unsafe.Add(a, uint32(be))) = b5
	if l == al {
		goto ah
	}
	if l != 0 {
		al = l
		goto ae
	}
ah:
	if l == 0 {
		bh = 1
		goto l
	}
	bf = x + 4
	am = 1
	n = l
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	b7 = (n + -1) & -4194304
	b8 = b7 + int32(uint32(n-b7)>>15)*60
	dA = *(*int32)(unsafe.Add(a, uint32(b8+128)))
	an = b8 - dA
	ao = an + 124
	bg = 0
	dB = Fn2222(m, ao, bg, bg)
	a = m.M
	if dB == bg {
		goto aj
	}
	Fn2223(m, ao, 0)
	a = m.M
	b9 = an + 144
	dC = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	*(*int32)(unsafe.Add(a, uint32(b9))) = n
	ca = an + 148
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	cb = dD + -1
	*(*uint16)(unsafe.Add(a, uint32(ca))) = uint16(cb)
	if cb&65535 != 0 {
		goto ak
	}
	Fn2219(m, ao)
	a = m.M
	C = am
g:
	if b6 != 0 {
		am = C
		n = b6
		goto ai
	}
	bh = C
l:
	if bh&1 == 0 {
		bc = b3
		goto Z
	}
Y:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(l0+10))))
	if dG == 0 {
		goto h
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	if cd&1 != 0 {
		E = 74
		goto e
	}
	ce = 73
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if dH&4 != 0 {
		E = ce
		goto e
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	D = dI + 3
	bi = int32(uint32(D) >> 2)
	if 19 < uint32(D) {
		goto al
	}
	cf = 1
	if 7 < uint32(D) {
		goto am
	}
	cg = cf
an:
	E = cg
e:
	q = x + E*12
	ar = q + 712
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+24))))
	if dJ != 0 {
		goto ao
	}
	dK = cd & 253
	*(*uint8)(unsafe.Add(a, uint32(l0+14))) = uint8(dK)
	ck = l0 + 44
	r = *(*int32)(unsafe.Add(a, uint32(ck)))
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bj == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bj+48))) = s
ap:
	if s == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s+52))) = bj
aq:
	cl = q + 716
	dM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if l0 != dM {
		goto ar
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = dN
ar:
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l0 != dO {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	F = *(*int32)(unsafe.Add(a, uint32(q+720)))
	if 512 < uint32(F) {
		goto c
	}
	cm = F + 3
	dP = *(*int32)(unsafe.Add(a, uint32(r+cm&-4+196)))
	if s != 0 {
		goto as
	}
	d = 17115008
at:
	if dP == d {
		goto c
	}
	o = int32(uint32(cm) >> 2)
	if uint32(F) < 5 {
		I = 0
		goto au
	}
	if 16 < uint32(F) {
		goto av
	}
	cq = (o + 1) & 14
aw:
	as = q + 700
ax:
	dQ = *(*int32)(unsafe.Add(a, uint32(as+8)))
	G = dQ + 3
	H = int32(uint32(G) >> 2)
	if 19 < uint32(G) {
		goto ay
	}
	cr = 1
	if 7 < uint32(G) {
		goto az
	}
	cs = cr
aA:
	bk = cs
m:
	if uint32(as) <= uint32(r+712) {
		goto aB
	}
	if cq == bk {
		as = as + -12
		goto ax
	}
aB:
	if uint32(H) < uint32(o) {
		goto aC
	}
	bl = o
aD:
	if uint32(o) < uint32(bl) {
		goto c
	}
	I = bl
au:
	cw = o - I
	bm = (cw + 1) & 7
	if bm == 0 {
		bo = I
		goto aE
	}
	cx = bm
	bn = I<<2 + r + 196
aF:
	*(*int32)(unsafe.Add(a, uint32(bn))) = d
	cy = cx + -1
	if cy != 0 {
		cx = cy
		bn = bn + 4
		goto aF
	}
	bo = I + bm
aE:
	if uint32(cw) < 7 {
		goto c
	}
	cz = o - bo + 1
	h = r + bo<<2
aG:
	*(*int32)(unsafe.Add(a, uint32(h+224))) = d
	*(*int32)(unsafe.Add(a, uint32(h+220))) = d
	*(*int32)(unsafe.Add(a, uint32(h+216))) = d
	*(*int32)(unsafe.Add(a, uint32(h+212))) = d
	*(*int32)(unsafe.Add(a, uint32(h+208))) = d
	*(*int32)(unsafe.Add(a, uint32(h+204))) = d
	*(*int32)(unsafe.Add(a, uint32(h+200))) = d
	*(*int32)(unsafe.Add(a, uint32(h+196))) = d
	cA = cz + -8
	if cA != 0 {
		cz = cA
		h = h + 32
		goto aG
	}
c:
	cB = r + 164
	dR = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = dR + -1
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 0
	bp = l0 + 14
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cC&1 == 0 {
		cE = cC
		goto aH
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	cD = dS + 176
	dT = *(*int32)(unsafe.Add(a, uint32(cD)))
	dU = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	*(*int32)(unsafe.Add(a, uint32(cD))) = dT - dU*dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	cE = dW
aH:
	dX = cE & 254
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	bq = dL + 20
	dY = Fn2273(m, l0, bq)
	a = m.M
	J = (l0 + -1) & -4194304
	cF = *(*int32)(unsafe.Add(a, uint32(J)+88))
	if cF != 0 {
		goto aI
	}
	Fn2274(m, J, bq)
	a = m.M
	return
aJ:
	b = aM
	goto a
q:
	aM = 1
	if f == ax {
		b = aM
		goto a
	}
	if w|base.B2i32(ax != 3) == 0 {
		b = aM
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if aN == R {
		goto aK
	}
	bG = aN
aL:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG
	if aN != R {
		goto p
	}
	goto aJ
s:
	aK = 1
	if f == az {
		b = aK
		goto a
	}
	if w|base.B2i32(az != 3) == 0 {
		b = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ay)))
	df = base.B2i32(aL == S)
	if aL == S {
		goto aM
	}
	bF = aL
aN:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bF
	if df == 0 {
		goto r
	}
	b = aK
	goto a
u:
	aI = 1
	if f == aB {
		b = aI
		goto a
	}
	if w|base.B2i32(aB != 3) == 0 {
		b = aI
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	de = base.B2i32(aJ == T)
	if aJ == T {
		goto aO
	}
	bE = aJ
aP:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bE
	if de == 0 {
		goto t
	}
	b = aI
	goto a
w:
	aG = 1
	if f == aD {
		b = aG
		goto a
	}
	if w|base.B2i32(aD != 3) == 0 {
		b = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aC)))
	dd = base.B2i32(aH == U)
	if aH == U {
		goto aQ
	}
	bD = aH
aR:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bD
	if dd == 0 {
		goto v
	}
	b = aG
	goto a
y:
	bC = V&-4 | f
	goto z
aQ:
	bD = U&-4 | f
	goto aR
aO:
	bE = T&-4 | f
	goto aP
aM:
	bF = S&-4 | f
	goto aN
aK:
	bG = R&-4 | f
	goto aL
C:
	aP = 0
	dg = m.G0
	bJ = 16
	y = dg - bJ
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(aP)
	dh = Fn12324(m, 20131428, aP, y, aP)
	a = m.M
	m.G0 = y + bJ
	goto i
D:
	*(*int32)(unsafe.Add(a, _consts[36])) = bI
	goto i
E:
	bK = bH
	goto F
aS:
	c = a6
	goto b
H:
	a6 = 1
	if g == aR {
		c = a6
		goto b
	}
	if z|base.B2i32(aR != 3) == 0 {
		c = a6
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if a7 == Y {
		goto aT
	}
	bQ = a7
aU:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bQ
	if a7 != Y {
		goto G
	}
	goto aS
J:
	a4 = 1
	if g == aT {
		c = a4
		goto b
	}
	if z|base.B2i32(aT != 3) == 0 {
		c = a4
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	dp = base.B2i32(a5 == Z)
	if a5 == Z {
		goto aV
	}
	bP = a5
aW:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP
	if dp == 0 {
		goto I
	}
	c = a4
	goto b
L:
	a2 = 1
	if g == aV {
		c = a2
		goto b
	}
	if z|base.B2i32(aV != 3) == 0 {
		c = a2
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	do = base.B2i32(a3 == aa)
	if a3 == aa {
		goto aX
	}
	bO = a3
aY:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO
	if do == 0 {
		goto K
	}
	c = a2
	goto b
N:
	a0 = 1
	if g == aX {
		c = a0
		goto b
	}
	if z|base.B2i32(aX != 3) == 0 {
		c = a0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	dn = base.B2i32(a1 == ab)
	if a1 == ab {
		goto aZ
	}
	bN = a1
a0:
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN
	if dn == 0 {
		goto M
	}
	c = a0
	goto b
P:
	bM = ac&-4 | g
	goto Q
aZ:
	bN = ab&-4 | g
	goto a0
aX:
	bO = aa&-4 | g
	goto aY
aV:
	bP = Z&-4 | g
	goto aW
aT:
	bQ = Y&-4 | g
	goto aU
S:
	bS = 0
	goto T
W:
	dw = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = dw
a1:
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ak == aj {
		goto a2
	}
	bZ = ak
a3:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bZ
	if ak != aj {
		aj = ak
		goto a1
	}
	A = 0
	goto f
X:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+138))))
	if dv&1 == 0 {
		A = ag
		goto f
	}
	Fn2220(m, ai)
	a = m.M
	A = ag
	goto f
a2:
	bZ = k
	goto a3
aa:
	bd = 0
	dx = m.G0
	b2 = 16
	B = dx - b2
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(bd)
	dy = Fn12324(m, 20131428, bd, B, bd)
	a = m.M
	m.G0 = B + b2
	goto k
ab:
	*(*int32)(unsafe.Add(a, _consts[36])) = b1
	goto k
ac:
	b3 = b0
	goto ad
af:
	b5 = 0
	goto ag
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(bf)))
	ap = dF
a4:
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if aq == ap {
		goto a5
	}
	cc = aq
a6:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cc
	if aq != ap {
		ap = aq
		goto a4
	}
	C = 0
	goto g
ak:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(an+138))))
	if dE&1 == 0 {
		C = am
		goto g
	}
	Fn2220(m, ao)
	a = m.M
	C = am
	goto g
a5:
	cc = n
	goto a6
h:
	return
al:
	if 32771 < uint32(D) {
		E = ce
		goto e
	}
	if uint32(D) < 68 {
		goto a7
	}
	ch = bi
a8:
	ci = ch + -1
	cj = base.I32_clz(ci)
	E = int32(uint32(ci)>>(uint(29-cj)%32))&3 - cj<<2 + 121
	goto e
am:
	cg = (bi + cf) & 14
	goto an
a7:
	ch = (bi + 3) & 60
	goto a8
ao:
	cG = l0 + 44
	t = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if br == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br+48))) = u
a9:
	if u == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(u+52))) = br
ba:
	cI = q + 716
	d0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if l0 != d0 {
		goto bb
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = d1
bb:
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l0 != d2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	K = *(*int32)(unsafe.Add(a, uint32(q+720)))
	if 512 < uint32(K) {
		goto d
	}
	cJ = K + 3
	d3 = *(*int32)(unsafe.Add(a, uint32(t+cJ&-4+196)))
	if u != 0 {
		goto bc
	}
	e = 17115008
bd:
	if d3 == e {
		goto d
	}
	p = int32(uint32(cJ) >> 2)
	if uint32(K) < 5 {
		O = 0
		goto be
	}
	if 16 < uint32(K) {
		goto bf
	}
	cN = (p + 1) & 14
bg:
	at = q + 700
bh:
	d4 = *(*int32)(unsafe.Add(a, uint32(at+8)))
	L = d4 + 3
	N = int32(uint32(L) >> 2)
	if 19 < uint32(L) {
		goto bi
	}
	cO = 1
	if 7 < uint32(L) {
		goto bj
	}
	cP = cO
bk:
	bs = cP
n:
	if uint32(at) <= uint32(t+712) {
		goto bl
	}
	if cN == bs {
		at = at + -12
		goto bh
	}
bl:
	if uint32(N) < uint32(p) {
		goto bm
	}
	bt = p
bn:
	if uint32(p) < uint32(bt) {
		goto d
	}
	O = bt
be:
	cT = p - O
	bu = (cT + 1) & 7
	if bu == 0 {
		bw = O
		goto bo
	}
	cU = bu
	bv = O<<2 + t + 196
bp:
	*(*int32)(unsafe.Add(a, uint32(bv))) = e
	cV = cU + -1
	if cV != 0 {
		cU = cV
		bv = bv + 4
		goto bp
	}
	bw = O + bu
bo:
	if uint32(cT) < 7 {
		goto d
	}
	cW = p - bw + 1
	i = t + bw<<2
bq:
	*(*int32)(unsafe.Add(a, uint32(i+224))) = e
	*(*int32)(unsafe.Add(a, uint32(i+220))) = e
	*(*int32)(unsafe.Add(a, uint32(i+216))) = e
	*(*int32)(unsafe.Add(a, uint32(i+212))) = e
	*(*int32)(unsafe.Add(a, uint32(i+208))) = e
	*(*int32)(unsafe.Add(a, uint32(i+204))) = e
	*(*int32)(unsafe.Add(a, uint32(i+200))) = e
	*(*int32)(unsafe.Add(a, uint32(i+196))) = e
	cX = cW + -8
	if cX != 0 {
		cW = cX
		i = i + 32
		goto bq
	}
d:
	cY = t + 164
	d5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = d5 + -1
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 0
	bx = l0 + 14
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cZ&1 == 0 {
		c1 = cZ
		goto br
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	c0 = d6 + 176
	d7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	*(*int32)(unsafe.Add(a, uint32(c0))) = d7 - d8*d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	c1 = ea
br:
	eb = c1 & 254
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(eb)
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	P = (l0 + -1) & -4194304
	ec = *(*int32)(unsafe.Add(a, uint32(P)+80))
	c2 = ec + 1
	*(*int32)(unsafe.Add(a, uint32(P)+80)) = c2
	Q = *(*int32)(unsafe.Add(a, uint32(cH+476)))
	v = Q + 120
	if uint32(v) < 20200640 {
		goto o
	}
	if 20204800 <= uint32(v) {
		goto o
	}
	c3 = Q + 136
	ef = *(*int64)(unsafe.Add(a, uint32(c3)))
	bz = ef + 1
	*(*int64)(unsafe.Add(a, uint32(c3))) = bz
	by = Q + 128
	eg = *(*int64)(unsafe.Add(a, uint32(by)))
	au = eg
bs:
	if bz <= au {
		goto bt
	}
	av = *(*int64)(unsafe.Add(a, uint32(by)))
	if av == au {
		goto bu
	}
	c7 = av
bv:
	*(*int64)(unsafe.Add(a, uint32(by))) = c7
	if av != au {
		au = av
		goto bs
	}
bt:
	eh = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = eh + 1
	ed = *(*int32)(unsafe.Add(a, uint32(P+80)))
	c6 = ed
bw:
	ee = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if ee != c6 {
		goto h
	}
	Fn2275(m, P, cH+20)
	a = m.M
	goto h
as:
	d = s
	goto at
av:
	if uint32(F) < 65 {
		goto bx
	}
	cn = o
by:
	co = cn + -1
	cp = base.I32_clz(co)
	cq = int32(uint32(co)>>(uint(29-cp)%32))&3 - cp<<2 + 121
	goto aw
bx:
	cn = (o + 3) & 60
	goto by
ay:
	if uint32(G) <= 32771 {
		goto bz
	}
	bk = 73
	goto m
az:
	cs = (H + cr) & 14
	goto aA
bz:
	if uint32(G) < 68 {
		goto bA
	}
	ct = H
bB:
	cu = ct + -1
	cv = base.I32_clz(cu)
	bk = int32(uint32(cu)>>(uint(29-cv)%32))&3 - cv<<2 + 121
	goto m
bA:
	ct = (H + 3) & 60
	goto bB
aC:
	bl = H + 1
	goto aD
aI:
	dZ = *(*int32)(unsafe.Add(a, uint32(J+80)))
	if cF == dZ {
		Fn2275(m, J, bq)
		a = m.M
		return
	}
	Fn2276(m, J, 0)
	a = m.M
	return
bc:
	e = u
	goto bd
bf:
	if uint32(K) < 65 {
		goto bC
	}
	cK = p
bD:
	cL = cK + -1
	cM = base.I32_clz(cL)
	cN = int32(uint32(cL)>>(uint(29-cM)%32))&3 - cM<<2 + 121
	goto bg
bC:
	cK = (p + 3) & 60
	goto bD
bi:
	if uint32(L) <= 32771 {
		goto bE
	}
	bs = 73
	goto n
bj:
	cP = (N + cO) & 14
	goto bk
bE:
	if uint32(L) < 68 {
		goto bF
	}
	cQ = N
bG:
	cR = cQ + -1
	cS = base.I32_clz(cR)
	bs = int32(uint32(cR)>>(uint(29-cS)%32))&3 - cS<<2 + 121
	goto n
bF:
	cQ = (N + 3) & 60
	goto bG
bm:
	bt = N + 1
	goto bn
o:
	c4 = Q + 136
	ei = *(*int64)(unsafe.Add(a, uint32(c4)))
	bA = ei + 1
	*(*int64)(unsafe.Add(a, uint32(c4))) = bA
	c5 = Q + 128
	ej = *(*int64)(unsafe.Add(a, uint32(c5)))
	if bA <= ej {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(c5))) = bA
bH:
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = ek + 1
	c6 = c2
	goto bw
bu:
	c7 = bz
	goto bv
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, x, J, K, h, o, L, N, O, p, q, y, P, j, z int32
	var Q, R, S, T, A, U, V, W, l, X, Y, Z, aa, k, r, B int32
	var c, C, D, e, ab, ac, n, i, d, s, ad, ae, af, f, t, E int32
	var u, v, F, G, w, H, g int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	I = m.G0
	b = I - 128
	m.G0 = b
	if l1 != 0 {
		goto g
	}
	x = 0
	if 2147483635 < uint32(l2) {
		g = x
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = m.T0[K].(func(*base.Module, int32, int32) int32)(m, J, l2+12)
	a = m.M
	if h == 0 {
		g = x
		goto a
	}
	o = 8
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32((l2^base.I32_rotr(l2, int32(16)))&-16711936)>>(uint(o)%32)) ^ base.I32_rotr(l2, o)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	N = -515
	*(*uint16)(unsafe.Add(a, uint32(h+5))) = uint16(N)
	*(*uint8)(unsafe.Add(a, uint32(h+4))) = uint8(L)
	O = -3
	*(*uint8)(unsafe.Add(a, uint32(h+7))) = uint8(O)
	p = h + o
	if l2 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryFill(m, p, int32(205), l2)
e:
	*(*int32)(unsafe.Add(a, uint32(p+l2))) = -33686019
	g = p
a:
	m.G0 = b + 128
	return g
g:
	q = 16960043
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	P = m.G0
	j = P - 16
	m.G0 = j
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-4))))
	if z != y&255 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-3))))
	if Q != 253 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-2))))
	if R != 253 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1))))
	if S != 253 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-7))))
	A = 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-8))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-5))))
	l = l1 + (T<<(uint(A)%32)|U<<16|V)<<(uint(A)%32) + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X != 253 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if Y != 253 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if Z != 253 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if aa == 253 {
		goto i
	}
d:
	Fn2379(m, l1)
	a = m.M
	Fn4733(m, q, 16913765)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 2147483635 < uint32(l2) {
		g = 0
		goto a
	}
	k = l1 + -8
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	B = 8
	c = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(B)%32)) ^ base.I32_rotr(r, B)
	if 128 < uint32(c) {
		goto k
	}
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, b, l1, c)
l:
	C = c + 12
	if C == 0 {
		goto f
	}
	base.MemoryFill(m, k, int32(221), C)
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, ab, k, l2+12)
	a = m.M
	if n != 0 {
		goto m
	}
	i = k
n:
	if n != 0 {
		goto o
	}
	d = c
p:
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(d, s)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = -515
	*(*uint16)(unsafe.Add(a, uint32(i+5))) = uint16(ae)
	*(*uint8)(unsafe.Add(a, uint32(i+4))) = uint8(ad)
	af = -3
	*(*uint8)(unsafe.Add(a, uint32(i+7))) = uint8(af)
	f = i + s
	*(*int32)(unsafe.Add(a, uint32(f+d))) = -33686019
	if 128 < uint32(c) {
		goto q
	}
	if uint32(d) < uint32(c) {
		goto r
	}
	t = c
s:
	if t == 0 {
		goto b
	}
	base.MemoryCopy(m, f, b, t)
b:
	if n != 0 {
		goto t
	}
	g = 0
	goto a
i:
	m.G0 = j + 16
	goto j
c:
	Fn2379(m, l1)
	a = m.M
	Fn4733(m, q, 16913787)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2379(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_extend8_s(z)
	Fn4737(m, q, 17050186, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	D = 221
	base.MemoryFill(m, k, D, int32(72))
	e = l1 + c + -64
	ao = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	base.MemoryFill(m, e, D, int32(68))
	goto f
m:
	i = n
	goto n
o:
	d = l2
	goto p
q:
	E = 64
	if uint32(d) < uint32(E) {
		goto u
	}
	u = E
v:
	if u == 0 {
		goto w
	}
	base.MemoryCopy(m, f, b, u)
w:
	v = c + -64
	if uint32(d) <= uint32(v) {
		goto b
	}
	F = d - v
	G = 64
	if uint32(F) < uint32(G) {
		goto x
	}
	w = G
y:
	if w == 0 {
		goto b
	}
	base.MemoryCopy(m, f+v, b+64, w)
	goto b
r:
	t = d
	goto s
u:
	u = d
	goto v
x:
	w = F
	goto y
t:
	if uint32(l2) <= uint32(c) {
		g = f
		goto a
	}
	H = l2 - c
	if H == 0 {
		g = f
		goto a
	}
	base.MemoryFill(m, f+c, int32(205), H)
	g = f
	goto a
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, e, x, am, i, d, y, b, n, z, A, o, B, C, D, E int32
	var F, j, G, H, k, I, p, J, K, f, L, N, an, l, ao, q int32
	var r, ap, aq, O, g, P, t, Q, R, S, s, ar, as, u, T, U int32
	var V, W, X, Y, v, Z, at, aa, au, h, ab, ac, ad, ae, w, af int32
	var ag, ah, ai, aj, ak, av, aw, ax, c int32
	_ = ax
	al = m.G0
	e = al - 32
	m.G0 = e
	if l2 == 2 {
		goto c
	}
	x = 2
	am = Fn4244(m, 16965151, l2, x, x)
	a = m.M
	if am != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = e + 32
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn2165(m, y, 16965927)
	a = m.M
	if b == d {
		c = d
		goto a
	}
	n = Fn574(m, b, l0, 2)
	a = m.M
	if n != -1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		c = d
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		c = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = d
	goto a
j:
	o = Fn564(m, i)
	a = m.M
	if o != -1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		c = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		c = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = d
	goto a
k:
	if o <= n {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F <= 1073741823 {
		goto m
	}
	c = i
	goto a
l:
	if n != o {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if j == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		f = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	f = j
e:
	if f == 20222564 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	L = 1
	N = 16
	an = m.G0
	l = an - N
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e + N
	ao = 0
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	if r == ao {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38]))) = aq + -1
	Fn2196(m, r)
	a = m.M
	g = r
p:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	P = L
	t = g + 16
	Q = 0
q:
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R + 4
	S = 1
	s = *(*int32)(unsafe.Add(a, uint32(R)))
	if Q&S != 0 {
		u = S
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+85))))
	u = int32(uint32(as&64) >> 6)
r:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	U = P + -1
	if U != 0 {
		P = U
		t = t + 4
		Q = u
		goto q
	}
	if u == 0 {
		h = g
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = g + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	Z = g + -4
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | at&3
	aa = V + 3824
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	h = g
f:
	m.G0 = l + 16
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto g
	}
	Fn2143(m, f)
	a = m.M
g:
	if h != 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		c = d
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		c = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = d
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	c = i
	goto a
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto h
	}
	Fn2143(m, b)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n + 1
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = Fn4102(m, aw, 16938320, e)
	a = m.M
	c = av
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if H == 0 {
		goto b
	}
	k = Fn848(m, H)
	a = m.M
	if k == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = k
	f = k
	goto e
u:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = p
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = p
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = p
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = p
	goto a
w:
	h = 0
	goto f
o:
	O = Fn4221(m, 20217248, L)
	a = m.M
	if O != 0 {
		g = O
		goto p
	}
	goto w
t:
	w = Fn565(m, i, h)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto i
	}
	Fn2143(m, b)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		c = w
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		c = w
		goto a
	}
	Fn2143(m, h)
	a = m.M
	c = w
	goto a
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, d, x, aj, f, ak, y, j, z, k, al, A, B, am, an, ao int32
	var C, ap, aq, ar, D, as, l, at, au, n, E, o, F, av, e, G int32
	var H, I, aw, J, K, ax, L, g, N, O, P, Q, R, c, p, ay int32
	var az, S, q, T, r, aA, U, V, aB, aC, aD, W, aE, aF, aG, aH int32
	var aI, s, X, Y, Z, t, aJ, u, aa, h, aK, aL, ab, v, ac, w int32
	var aM, ad, ae, aN, aO, aP, af, aQ, aR, aS, aT, ag, i, ah, b int32
	ai = m.G0
	d = ai - 16
	m.G0 = d
	if l1 != 0 {
		goto l
	}
	b = 0
a:
	m.G0 = d + 16
	return b
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x != 20226624 {
		b = l1
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if aj&268435456 == 0 {
		b = l1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	switch f & 3 {
	case 0:
	case 1:
		goto m
	default:
		b = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f&28 != 4 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if at != 1 {
		goto d
	}
	if f&32 != 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if -1 < n {
		F = n
		goto e
	}
	ag = n
o:
	i = ag&255<<5 + 20302404
p:
	if l <= 1073741823 {
		goto q
	}
	b = i
	goto a
m:
	if l2 == 0 {
		b = l1
		goto a
	}
	ak = Fn4216(m, l1)
	a = m.M
	if ak == 0 {
		goto f
	}
	y = l1 + -8
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if j == 0 {
		goto f
	}
	z = -4
	k = l1 + z
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	A = al & z
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	B = j + 4
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = am&3 | A
	an = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = an
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
	C = ao + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + -1
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aq & 1
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ar {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1342177280
r:
	D = l1 + 16
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = as&-4 | 2
	b = l1
	goto a
d:
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	e = Fn4336(m, av, l1)
	a = m.M
	if e == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		goto g
	}
	Fn2143(m, l1)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I <= 1073741823 {
		goto t
	}
	b = e
	goto a
e:
	i = F*24 + 20303428
	goto p
n:
	if f&64 != 0 {
		goto u
	}
	E = 28
v:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l1+E))))
	if o < 0 {
		ag = o
		goto o
	}
	F = o
	goto e
u:
	E = 20
	goto v
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	J = Fn1838(m, aw, l1, l1, d+12, 1)
	a = m.M
	if -1 < J {
		goto w
	}
	K = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	L = ax + 88
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if g == K {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	Fn2143(m, g)
	a = m.M
b:
	b = l1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	b = e
	goto a
w:
	P = l2 | base.B2i32(1073741823 < l)
	if J != 1 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	if R != 0 {
		goto h
	}
	Fn2143(m, l1)
	a = m.M
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P == 0 {
		b = c
		goto a
	}
	p = c + 16
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if ay&3 != 1 {
		b = c
		goto a
	}
	az = Fn4216(m, c)
	a = m.M
	if az == 0 {
		goto i
	}
	S = c + -8
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto i
	}
	T = -4
	r = c + T
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	U = aA & T
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	V = q + 4
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aB&3 | U
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	W = aD + 3824
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aE + -1
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aF & 1
i:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1342177280
y:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aH&-4 | 2
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = aI
	goto a
x:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		goto j
	}
	Fn2143(m, s)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Z {
		goto c
	}
	t = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if t != 0 {
		u = t
		goto z
	}
	Fn2143(m, l1)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = aJ
z:
	if 1073741823 < u {
		goto c
	}
	aa = u + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	if aa != 0 {
		goto c
	}
	Fn2143(m, l1)
	a = m.M
c:
	h = l1 + 16
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK&-4 | 1
	if P == 0 {
		b = l1
		goto a
	}
	aL = Fn4216(m, l1)
	a = m.M
	if aL == 0 {
		goto k
	}
	ab = l1 + -8
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	if v == 0 {
		goto k
	}
	ac = -4
	w = l1 + ac
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = aM & ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = v
	ae = v + 4
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN&3 | ad
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	af = aP + 3824
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aQ + -1
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aR & 1
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aS {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1342177280
A:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aT&-4 | 2
	b = l1
	goto a
q:
	ah = l + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	if ah != 0 {
		b = i
		goto a
	}
	Fn2143(m, l1)
	a = m.M
	b = i
	goto a
}
func Fn3167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, j, k, K, aK, c, L, aL, d, l, N, f, g, aM, b, n int32
	var o, p, O, P, Q, R, S, i, T, q, r, U, V, W, X, Y int32
	var s, t, Z, aa, ab, ac, e, ad, u, v, ae, af, ag, ah, ai, w int32
	var x, aj, ak, al, am, an, ao, y, z, ap, aq, ar, as, at, au, A int32
	var B, av, aw, ax, ay, az, aA, C, D, aB, aC, aD, aE, E, F, G int32
	var aF, H, I, aG, aH, h, aI, aJ int32
	_ = aM
	J = 16
	j = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if k&32 == 0 {
		goto f
	}
	if k&64 != 0 {
		goto g
	}
	K = 28
h:
	c = l0 + K
i:
	if j&32 == 0 {
		goto j
	}
	if j&64 != 0 {
		goto k
	}
	L = 28
l:
	d = l1 + L
m:
	l = int32(uint32(j)>>2) & 7
	N = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	aM = base.B2i32(f < g)
	if f < g {
		goto n
	}
	b = g
o:
	switch int32(uint32(k)>>2)&7 + -1 {
	default:
	case 1:
		goto p
	case 2:
		goto b
	case 3:
		goto q
	}
	switch l + -1 {
	default:
	case 1:
		goto r
	case 2:
		goto b
	case 3:
		goto s
	}
	n = 0
	if b == n {
		i = n
		goto d
	}
	o = c
	p = d
	O = b
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if P != Q {
		goto u
	}
	R = 1
	S = O + -1
	if S != 0 {
		o = o + R
		p = p + R
		O = S
		goto t
	}
	i = n
d:
	if i == 0 {
		goto a
	}
	return i>>31 | 1
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = aK
	goto i
g:
	K = 20
	goto h
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	d = aL
	goto m
k:
	L = 20
	goto l
n:
	b = f
	goto o
e:
	return aJ
a:
	if f == g {
		aJ = 0
		goto e
	}
	if f < g {
		goto v
	}
	aI = 1
w:
	return aI
b:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	switch l + -1 {
	default:
	case 1:
		goto x
	case 2:
		goto b
	case 3:
		goto y
	}
	at = b << 2
	if at == 0 {
		goto a
	}
	au = at
	A = d
	B = c
z:
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if av != aw {
		goto A
	}
	ax = au + -4
	if ax != 0 {
		au = ax
		A = A + 1
		B = B + 4
		goto z
	}
	goto a
p:
	e = b << 1
	switch l + -1 {
	default:
	case 1:
		goto B
	case 2:
		goto b
	case 3:
		goto C
	}
	if e == 0 {
		goto a
	}
	ad = e
	u = d
	v = c
D:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ae != af {
		goto E
	}
	ag = ad + -2
	if ag != 0 {
		ad = ag
		u = u + 1
		v = v + 2
		goto D
	}
	goto a
s:
	if b == 0 {
		goto a
	}
	Y = b
	s = d
	t = c
F:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z != aa {
		goto G
	}
	ab = Y + -1
	if ab != 0 {
		Y = ab
		s = s + 4
		t = t + 1
		goto F
	}
	goto a
r:
	if b == 0 {
		goto a
	}
	T = b
	q = d
	r = c
H:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if U != V {
		goto I
	}
	W = T + -1
	if W != 0 {
		T = W
		q = q + 2
		r = r + 1
		goto H
	}
	goto a
u:
	i = P - Q
	goto d
I:
	if uint32(U) < uint32(V) {
		goto J
	}
	X = 1
K:
	return X
J:
	X = -1
	goto K
G:
	if uint32(aa) < uint32(Z) {
		goto L
	}
	ac = 1
M:
	return ac
L:
	ac = -1
	goto M
C:
	if e == 0 {
		goto a
	}
	ao = e
	y = d
	z = c
N:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ap != aq {
		goto O
	}
	ar = ao + -2
	if ar != 0 {
		ao = ar
		y = y + 4
		z = z + 2
		goto N
	}
	goto a
B:
	if e == 0 {
		goto a
	}
	ai = e
	w = d
	x = c
P:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aj != ak {
		goto Q
	}
	al = 2
	am = ai + -2
	if am != 0 {
		ai = am
		w = w + al
		x = x + al
		goto P
	}
	goto a
E:
	if uint32(ae) < uint32(af) {
		goto R
	}
	ah = 1
S:
	return ah
R:
	ah = -1
	goto S
Q:
	if uint32(aj) < uint32(ak) {
		goto T
	}
	an = 1
U:
	return an
T:
	an = -1
	goto U
O:
	if uint32(aq) < uint32(ap) {
		goto V
	}
	as = 1
W:
	return as
V:
	as = -1
	goto W
y:
	E = 0
	if b == E {
		h = E
		goto c
	}
	F = c
	G = d
	aF = b
X:
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != I {
		goto Y
	}
	aG = 4
	aH = aF + -1
	if aH != 0 {
		F = F + aG
		G = G + aG
		aF = aH
		goto X
	}
	h = E
c:
	if h == 0 {
		goto a
	}
	return h>>31 | 1
x:
	az = b << 2
	if az == 0 {
		goto a
	}
	aA = az
	C = d
	D = c
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aB != aC {
		goto aa
	}
	aD = aA + -4
	if aD != 0 {
		aA = aD
		C = C + 2
		D = D + 4
		goto Z
	}
	goto a
A:
	if uint32(av) < uint32(aw) {
		goto ab
	}
	ay = 1
ac:
	return ay
ab:
	ay = -1
	goto ac
aa:
	if uint32(aB) < uint32(aC) {
		goto ad
	}
	aE = 1
ae:
	aJ = aE
	goto e
ad:
	aE = -1
	goto ae
Y:
	if H < I {
		h = -1
		goto c
	}
	h = base.B2i32(I < H)
	goto c
v:
	aI = -1
	goto w
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, aV, V, i, W, f, aW, X, Y, aX, Z, aa, o, ab, aY int32
	var ac, ad, v, w, ae, af, ag, p, ah, aZ, a0, q, a1, a2, a3, x int32
	var y, a4, ai, a5, aj, j, k, z, ak, al, am, an, A, a6, ao, g int32
	var ap, a7, a8, aq, a9, ar, ba, r, bb, bc, B, d, C, D, s, bd int32
	var be, bf, bg, bh, E, F, bi, e, G, bj, bk, bl, as, at, h, bm int32
	var au, av, bn, aw, bo, ax, ay, bp, az, aA, aB, bq, l, aC, aD, aE int32
	var t, u, H, I, br, bs, J, aF, K, L, aG, aH, aI, N, aJ, bt int32
	var aK, O, P, bu, Q, aL, bv, bw, n, aM, R, aN, aO, bx, aP, S int32
	var T, aQ, aR, U, aS, aT, by, bz, c int32
	_, _ = bh, bp
	aU = m.G0
	b = aU - 48
	m.G0 = b
	if l3 != 0 {
		goto t
	}
	V = 0
u:
	if l3 != 0 {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	if uint32(l2+-1) < 5 {
		f = l1
		goto v
	}
i:
	i = 0
	W = Fn4243(m, l1, l2, i, l3, 20233172, 1, 5, i, i, b+16)
	a = m.M
	if W == i {
		c = i
		goto a
	}
	f = W
v:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	X = V + l2
	Y = X + -1
	if Y != 0 {
		goto w
	}
	aX = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if Z != 0 {
		goto x
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	V = aV
	goto u
a:
	m.G0 = b + 48
	return c
b:
	bd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if be&32 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = Fn4102(m, bg, 16978153, b)
	a = m.M
	c = bf
	goto a
j:
	A = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(a6+56)))
	if ao == A {
		r = A
		goto k
	}
	g = ao
z:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(g+38))))
	if 2 < ap {
		goto A
	}
	if ap == 1 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = a8 & -2
	a9 = *(*int32)(unsafe.Add(a, uint32(aq+120)))
	if uint32(aq+a9<<1+128) <= uint32(a7) {
		goto l
	}
A:
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ar != 0 {
		g = ar
		goto z
	}
	r = A
k:
	if r != 0 {
		B = ak
		d = r
		C = al
		D = am
		s = an
		goto b
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, bc, 16922648)
	a = m.M
	c = bb
	goto a
w:
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o == 0 {
		v = Y
		goto m
	}
	ab = X + -2
	if ab != 0 {
		v = ab
		goto m
	}
	aY = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if ac != 0 {
		goto B
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aa = 0
	ak = Z
	al = aX
	am = aa
	an = aa
	goto j
m:
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if w == 0 {
		ag = v
		goto n
	}
	ae = v + -1
	if ae != 0 {
		ag = ae
		goto n
	}
	af = 0
	j = af
	k = af
c:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z != 0 {
		goto C
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ad = 0
	B = ac
	d = o
	C = aY
	D = ad
	s = ad
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if p == 0 {
		goto D
	}
	if uint32(ag) < 2 {
		j = 0
		k = p
		goto c
	}
D:
	ah = 16
	aZ = *(*int32)(unsafe.Add(a, uint32(f+ah)))
	a0 = m.G0
	q = a0 - ah
	m.G0 = q
	a1 = Fn1652(m, aZ, q+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a2 == 0 {
		x = a1
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, a3, 16791302)
	a = m.M
	x = -1
E:
	m.G0 = q + 16
	if x != -1 {
		j = x
		k = p
		goto c
	}
	y = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ai == y {
		aj = y
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = a5
F:
	if aj != 0 {
		c = y
		goto a
	}
	j = -1
	k = p
	goto c
C:
	if o != 0 {
		B = z
		d = o
		C = j
		D = k
		s = w
		goto b
	}
	ak = z
	al = j
	am = k
	an = w
	goto j
l:
	ba = *(*int32)(unsafe.Add(a, uint32(g+12)))
	r = ba
	goto k
y:
	E = 20278416
	F = b + 44
	bi = m.G0
	e = bi - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 20194384 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if bj&536870912 != 0 {
		goto d
	}
	bk = Fn2626(m, G, 20194384)
	a = m.M
	if bk != 0 {
		goto d
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	H = -1
o:
	m.G0 = e + 16
	if H < 0 {
		c = 0
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I != 0 {
		goto G
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, bs, 16789165)
	a = m.M
	c = br
	goto a
d:
	bl = *(*int32)(unsafe.Add(a, _consts[41]))
	if bl != 20226624 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, _consts[42]))
	if as != -1 {
		aB = as
		goto p
	}
H:
	at = Fn2164(m, E)
	a = m.M
	if at != -1 {
		aB = at
		goto p
	}
	h = Fn4124(m)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	if bm == au {
		goto I
	}
	Fn4104(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	H = -1
	goto o
p:
	bq = Fn1780(m, d, E, aB, e+12)
	a = m.M
	if bq != -3 {
		goto J
	}
	t = 0
	u = -1
f:
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	H = u
	goto o
I:
	av = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if av != 20194384 {
		goto K
	}
	ax = 17038132
	ay = au
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	bp = Fn4102(m, ay, ax, e)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto e
	}
	Fn2143(m, h)
	a = m.M
	goto e
K:
	bn = Fn2626(m, av, 20194384)
	a = m.M
	if bn != 0 {
		goto M
	}
	aw = 17038173
N:
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = aw
	ay = bo
	goto L
M:
	aw = 17038132
	goto N
J:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		aC = 0
		t = aC
		u = aC
		goto f
	}
	aD = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		t = l
		u = aD
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aE + 1
	t = l
	u = aD
	goto f
G:
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if J == 20199196 {
		Q = I
		goto O
	}
	aF = 20199196
	K = *(*int32)(unsafe.Add(a, uint32(J+172)))
	if K != 0 {
		goto P
	}
	L = J
Q:
	if L != aF {
		goto R
	}
	P = 1
q:
	if P == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = bu
O:
	aL = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aL == 20199196 {
		goto r
	}
	bv = Fn2626(m, aL, 20199196)
	a = m.M
	if bv != 0 {
		goto r
	}
	Fn4146(m, 16962032, 833)
	a = m.M
	n = 0
S:
	if n == 0 {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aM + 1
U:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aO
	if aO != 0 {
		goto g
	}
	Fn2143(m, R)
	a = m.M
g:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s != 0 {
		goto V
	}
	aP = d
W:
	S = Fn4402(m, B, aW, bx, d, aP, D, C)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aQ {
		c = S
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aR
	if aR != 0 {
		c = S
		goto a
	}
	Fn2143(m, T)
	a = m.M
	c = S
	goto a
T:
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	if aT != 0 {
		goto s
	}
	Fn2143(m, U)
	a = m.M
s:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4115(m, bz, 16798411)
	a = m.M
	c = by
	goto a
h:
	P = O
	goto q
P:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aI < 1 {
		O = aH
		goto h
	}
	N = K + 16
	aJ = aI
X:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if bt == aF {
		goto Y
	}
	aK = aJ + -1
	if aK == 0 {
		O = aH
		goto h
	}
	N = N + 4
	aJ = aK
	goto X
Z:
	O = 0
	goto h
R:
	aG = *(*int32)(unsafe.Add(a, uint32(L+128)))
	if aG != 0 {
		L = aG
		goto Q
	}
	goto Z
Y:
	P = 1
	goto q
r:
	bw = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	n = bw
	goto S
V:
	aP = s
	goto W
}
func Fn3807(m *base.Module, l0 int32) int32 {
	a := m.M
	var aF, bY, b, P, A, Q, R, aG, aH, aI, S, aJ, bZ, aK, T, U int32
	var V, W, B, b0, r, n, b1, b2, b3, b4, b5, b6, aL, w, aM, aN int32
	var X, C, Y, aO, aP, Z, aa, aQ, aR, aS, ab, aT, aU, x, u, aV int32
	var b7, b8, b9, o, ca, aW, aX, cb, cc, i, aY, aZ, cd, a0, a1, ce int32
	var a2, ac, cf, c, D, cg, ch, ci, E, a3, ad, F, ae, af, a4, a5 int32
	var a6, ag, a7, cj, a8, ah, ai, a9, ck, f, ba, bb, cl, cm, cn, p int32
	var co, cp, cq, cr, cs, ct, aj, bc, bd, be, bf, ak, bg, bh, cu, al int32
	var am, bi, v, bj, cv, j, cw, bk, bl, bm, cx, cy, s, bn, bo, cz int32
	var bp, cA, cB, bq, br, bs, an, cC, d, G, cD, cE, cF, H, bt, ao int32
	var I, ap, aq, bu, bv, bw, ar, bx, cG, by, as, at, au, av, J, cH int32
	var t, q, cI, cJ, cK, cL, cM, cN, bz, y, bA, bB, aw, K, ax, bC int32
	var bD, ay, az, bE, bF, bG, aA, bH, bI, z, g, bJ, cO, cP, cQ, k int32
	var cR, bK, bL, bM, cS, cT, l, bN, bO, cU, aB, bP, L, bQ, bR, aC int32
	var bS, aD, bT, cV, bU, cW, bV, bW, aE, cX, e, N, cY, cZ, c0, O int32
	var c1, c2, c3, h int32
	var bX int64
	_, _, _, _, _, _, _, _ = b2, b6, cn, cp, ct, cJ, cN, c3
	aF = 0
	bY = m.G0
	b = bY - 64
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	if P == A {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if Q != 0 {
		goto x
	}
	R = P
y:
	if R != A {
		goto z
	}
	U = 1
m:
	if U == 0 {
		goto A
	}
w:
	V = b + 60
	W = b + 56
	B = b + 52
	b0 = m.G0
	r = b0 - 32
	m.G0 = r
	n = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if n != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 16801820
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	b2 = Fn4102(m, b1, 16797031, r)
	a = m.M
	x = -1
c:
	m.G0 = r + 32
	if x < 0 {
		h = aF
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u != 0 {
		goto C
	}
	i = 20276568
d:
	if i == 0 {
		h = aF
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aY&32 == 0 {
		goto D
	}
	if aY&64 != 0 {
		goto E
	}
	aZ = 28
F:
	a0 = i + aZ
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a1 == 0 {
		goto H
	}
	base.MemoryFill(m, a0, int32(63), a1)
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ce = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	a2 = 17031326
	ac = 0
	cf = m.G0
	c = cf - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	D = Fn4647(m, a2, ac)
	a = m.M
	if D < ac {
		E = ac
		goto g
	}
	if D != 0 {
		goto I
	}
	E = 20199788
g:
	m.G0 = c + 16
	h = E
a:
	m.G0 = b + 64
	return h
A:
	a3 = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, _consts[45]))
	if ad == F {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ae != 0 {
		goto K
	}
	af = ad
L:
	if af != F {
		goto M
	}
	ai = 1
n:
	if ai == 0 {
		goto N
	}
J:
	a9 = b + 60
	ck = m.G0
	f = ck - 48
	m.G0 = f
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, _consts[46]))
	if ba == bb {
		goto o
	}
	cl = Fn2626(m, ba, bb)
	a = m.M
	if cl != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 16864984
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l0
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	cn = Fn4102(m, cm, 16978123, f+32)
	a = m.M
	v = -1
b:
	m.G0 = f + 48
	if v < 0 {
		h = a3
		goto a
	}
	bj = 1
	if uint32(bj) < uint32(int32(base.Ui32(int32(2147483619))>>(uint(base.I32_ctz(int32(2)))%32))) {
		goto O
	}
	cv = Fn4136(m)
	a = m.M
	s = cv
p:
	if s == 0 {
		h = a3
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if bn&32 == 0 {
		goto P
	}
	if bn&64 != 0 {
		goto Q
	}
	bo = 28
R:
	bp = s + bo
S:
	cA = 65533
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cB
	bq = 17031326
	br = 16
	bs = b + br
	an = 0
	cC = m.G0
	d = cC - br
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	G = Fn4647(m, bq, an)
	a = m.M
	if G < an {
		H = an
		goto h
	}
	if G != 0 {
		goto T
	}
	H = 20199788
h:
	m.G0 = d + 16
	h = H
	goto a
i:
	U = T
	goto m
x:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if aI < 1 {
		T = aH
		goto i
	}
	S = Q + 16
	aJ = aI
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if bZ == A {
		goto V
	}
	aK = aJ + -1
	if aK == 0 {
		T = aH
		goto i
	}
	S = S + 4
	aJ = aK
	goto U
W:
	T = base.B2i32(A == 20218840)
	goto i
z:
	aG = *(*int32)(unsafe.Add(a, uint32(R+128)))
	if aG != 0 {
		R = aG
		goto y
	}
	goto W
V:
	U = 1
	goto m
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+84)))
	if b4&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(r)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(r)+20)) = 16904077
		b5 = *(*int32)(unsafe.Add(a, _consts[6]))
		b6 = Fn4102(m, b5, 16860277, r+16)
		a = m.M
		x = -1
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
X:
	w = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if V|B == 0 {
		Y = -1
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aN = 0
	if aN < aM {
		goto Y
	}
	X = aN
Z:
	if X < w {
		goto aa
	}
	C = w - base.B2i32(w != 0)
ab:
	if V == 0 {
		Y = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	Y = C
q:
	if W|B == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aP = 1
	if aP < aO {
		goto ac
	}
	Z = aP
ad:
	if Z < w {
		goto ae
	}
	aa = w
af:
	if W == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aa
ag:
	if B == 0 {
		goto r
	}
	aQ = aa - Y
	aR = 0
	if aR < aQ {
		goto ah
	}
	aS = aR
ai:
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
r:
	ab = 0
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		x = ab
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		x = ab
		goto c
	}
	Fn2143(m, n)
	a = m.M
	x = ab
	goto c
Y:
	X = aM
	goto Z
aa:
	C = X
	goto ab
ac:
	Z = aO
	goto ad
ae:
	aa = Z
	goto af
ah:
	aS = aQ
	goto ai
C:
	aV = 1
	if !(-1 < u) {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4115(m, b8, 16786371)
		a = m.M
		i = b7
		goto d
	}
	if !(uint32(u) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(aV))%32)))) {
		b9 = Fn4136(m)
		a = m.M
		i = b9
		goto d
	}
	o = Fn2371(m, 20+aV*(u+1))
	a = m.M
	if o == 0 {
		ca = Fn4136(m)
		a = m.M
		i = ca
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20226624
	aW = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = aW + 1
aj:
	Fn2196(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = u
	aX = o + 16
	cb = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cb&-256 | 4 | 64 | 32
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(o+20+u))) = uint8(cc)
	i = o
	goto d
D:
	cd = *(*int32)(unsafe.Add(a, uint32(i+28)))
	a0 = cd
	goto G
E:
	aZ = 20
	goto F
I:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cg
	if D == 1 {
		ch = Fn4648(m, c+8, c+4)
		a = m.M
		E = ch
		goto g
	}
	ci = Fn4649(m, c+8, c+4, 0, D)
	a = m.M
	E = ci
	goto g
N:
	bt = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	if ao == I {
		goto ak
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao+172)))
	if ap != 0 {
		goto al
	}
	aq = ao
am:
	if aq != I {
		goto an
	}
	at = 1
s:
	if at == 0 {
		goto ao
	}
ak:
	au = b + 60
	av = b + 56
	J = b + 52
	cH = m.G0
	t = cH - 32
	m.G0 = t
	q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if q != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 16801820
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
	cJ = Fn4102(m, cI, 16797031, t)
	a = m.M
	z = -1
e:
	m.G0 = t + 32
	if z < 0 {
		h = bt
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g != 0 {
		goto aq
	}
	l = 20276568
f:
	if l == 0 {
		h = bt
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if bN&32 == 0 {
		goto ar
	}
	if bN&64 != 0 {
		goto as
	}
	bO = 28
at:
	aB = l + bO
au:
	if g < 1 {
		goto t
	}
	bP = g & 7
	if uint32(g) < 8 {
		bS = 0
		goto av
	}
	L = aB
	bQ = 0
aw:
	bX = -562958543486979
	*(*int64)(unsafe.Add(a, uint32(L))) = bX
	bR = 8
	*(*int64)(unsafe.Add(a, uint32(L+bR))) = bX
	aC = bQ + bR
	if g&2147483640 != aC {
		L = L + 16
		bQ = aC
		goto aw
	}
	if bP == 0 {
		goto t
	}
	bS = aC
av:
	aD = aB + bS<<1
	bT = bP
ax:
	cV = 65533
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(cV)
	bU = bT + -1
	if bU != 0 {
		aD = aD + 2
		bT = bU
		goto ax
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	bV = 17031326
	bW = b + 32
	aE = 0
	cX = m.G0
	e = cX - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bV
	N = Fn4647(m, bV, aE)
	a = m.M
	if N < aE {
		O = aE
		goto j
	}
	if N != 0 {
		goto ay
	}
	O = 20199788
j:
	m.G0 = e + 16
	h = O
	goto a
k:
	ai = ah
	goto n
K:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if a6 < 1 {
		ah = a5
		goto k
	}
	ag = ae + 16
	a7 = a6
az:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cj == F {
		goto aA
	}
	a8 = a7 + -1
	if a8 == 0 {
		ah = a5
		goto k
	}
	ag = ag + 4
	a7 = a8
	goto az
aB:
	ah = base.B2i32(F == 20218840)
	goto k
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(af+128)))
	if a4 != 0 {
		af = a4
		goto L
	}
	goto aB
aA:
	ai = 1
	goto n
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 16801820
		co = *(*int32)(unsafe.Add(a, _consts[6]))
		cp = Fn4102(m, co, 16797031, f)
		a = m.M
		v = -1
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+87))))
	if cr&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = 16843001
		cs = *(*int32)(unsafe.Add(a, _consts[6]))
		ct = Fn4102(m, cs, 16860277, f+16)
		a = m.M
		v = -1
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		bd = aj
		goto aC
	}
	bc = aj + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	bd = bc
aC:
	if a9 == 0 {
		al = bd
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bf = 1
	if bf < be {
		goto aE
	}
	ak = bf
aF:
	bg = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ak < bg {
		goto aG
	}
	bh = bg
aH:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bh
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	al = cu
aD:
	am = 0
	if 1073741823 < al {
		v = am
		goto b
	}
	bi = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		v = am
		goto b
	}
	Fn2143(m, p)
	a = m.M
	v = am
	goto b
aE:
	ak = be
	goto aF
aG:
	bh = ak
	goto aH
O:
	j = Fn2371(m, 32)
	a = m.M
	if j == 0 {
		cw = Fn4136(m)
		a = m.M
		s = cw
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20226624
	bk = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < bk {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = bk + 1
aI:
	Fn2196(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	bl = 8
	*(*int32)(unsafe.Add(a, uint32(j+bl))) = bj
	bm = j + 16
	cx = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cx&-256 | bl | 0 | 32
	*(*int64)(unsafe.Add(a, uint32(j+20))) = 0
	cy = 0
	*(*uint16)(unsafe.Add(a, uint32(j+30))) = uint16(cy)
	s = j
	goto p
P:
	cz = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bp = cz
	goto S
Q:
	bo = 20
	goto R
T:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cD
	if G == 1 {
		cE = Fn4648(m, d+8, d+4)
		a = m.M
		H = cE
		goto h
	}
	cF = Fn4649(m, d+8, d+4, 0, G)
	a = m.M
	H = cF
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[6]))
	c3 = Fn4102(m, c2, 16898390, b+48)
	a = m.M
	h = c1
	goto a
l:
	at = as
	goto s
al:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if bw < 1 {
		as = bv
		goto l
	}
	ar = ap + 16
	bx = bw
aJ:
	cG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cG == I {
		goto aK
	}
	by = bx + -1
	if by == 0 {
		as = bv
		goto l
	}
	ar = ar + 4
	bx = by
	goto aJ
aL:
	as = base.B2i32(I == 20218840)
	goto l
an:
	bu = *(*int32)(unsafe.Add(a, uint32(aq+128)))
	if bu != 0 {
		aq = bu
		goto am
	}
	goto aL
aK:
	at = 1
	goto s
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+84)))
	if cL&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(t)+20)) = 16904077
		cM = *(*int32)(unsafe.Add(a, _consts[6]))
		cN = Fn4102(m, cM, 16860277, t+16)
		a = m.M
		z = -1
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bz + 1
aM:
	y = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if au|J == 0 {
		ax = -1
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	bB = 0
	if bB < bA {
		goto aN
	}
	aw = bB
aO:
	if aw < y {
		goto aP
	}
	K = y - base.B2i32(y != 0)
aQ:
	if au == 0 {
		ax = K
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	ax = K
u:
	if av|J == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bD = 1
	if bD < bC {
		goto aR
	}
	ay = bD
aS:
	if ay < y {
		goto aT
	}
	az = y
aU:
	if av == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = az
aV:
	if J == 0 {
		goto v
	}
	bE = az - ax
	bF = 0
	if bF < bE {
		goto aW
	}
	bG = bF
aX:
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
v:
	aA = 0
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		z = aA
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		z = aA
		goto e
	}
	Fn2143(m, q)
	a = m.M
	z = aA
	goto e
aN:
	aw = bA
	goto aO
aP:
	K = aw
	goto aQ
aR:
	ay = bC
	goto aS
aT:
	az = ay
	goto aU
aW:
	bG = bE
	goto aX
aq:
	bJ = 2
	if !(-1 < g) {
		cO = 0
		cP = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4115(m, cP, 16786371)
		a = m.M
		l = cO
		goto f
	}
	if !(uint32(g) < uint32(int32(base.Ui32(int32(2147483619))>>(uint(base.I32_ctz(bJ))%32)))) {
		cQ = Fn4136(m)
		a = m.M
		l = cQ
		goto f
	}
	k = Fn2371(m, 28+bJ*(g+1))
	a = m.M
	if k == 0 {
		cR = Fn4136(m)
		a = m.M
		l = cR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20226624
	bK = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < bK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = bK + 1
aY:
	Fn2196(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	bL = 8
	*(*int32)(unsafe.Add(a, uint32(k+bL))) = g
	bM = k + 16
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = cS&-256 | bL | 0 | 32
	*(*int64)(unsafe.Add(a, uint32(k+20))) = 0
	cT = 0
	*(*uint16)(unsafe.Add(a, uint32(k+28+g<<1))) = uint16(cT)
	l = k
	goto f
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aB = cU
	goto au
as:
	bO = 20
	goto at
ay:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cY
	if N == 1 {
		cZ = Fn4648(m, e+8, e+4)
		a = m.M
		O = cZ
		goto j
	}
	c0 = Fn4649(m, e+8, e+4, 0, N)
	a = m.M
	O = c0
	goto j
}
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, b, i, Y, o, B, p, C, D, q, E, Z, aa, F, j, e int32
	var r, s, G, H, ab, t, I, u, J, K, L, f, ac, v, w, N int32
	var O, x, P, ad, ae, Q, k, d, af, ag, ah, ai, y, aj, R, ak int32
	var al, c, am, l, S, an, z, ao, g, ap, aq, ar, T, as, at, au int32
	var A, U, V, h, W, n int32
	var av, aw int64
	X = m.G0
	b = X - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	switch Y + -22 {
	case 0:
		goto g
	default:
		e = 1
	case 6:
		goto h
	}
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s == r {
		n = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G < 1 {
		n = r
		goto e
	}
	H = 8
	ab = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	t = e
	I = i
	u = 0
i:
	J = u << 2
	K = *(*int32)(unsafe.Add(a, uint32(s+H+J)))
	L = 1
	f = *(*int32)(unsafe.Add(a, uint32(ab+H+J)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	switch ac + -22 {
	case 0:
		goto j
	default:
		d = L
	case 6:
		goto k
	}
c:
	if uint32(K+-9) < 4294967294 {
		goto f
	}
	if d&t != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	if t&1 != 0 {
		goto l
	}
	y = I
m:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	switch aj + -5 {
	default:
	case 1, 8, 9, 10, 11, 12, 18, 19, 20, 21:
		goto n
	case 2, 6:
		goto o
	case 3, 5:
		goto p
	case 4, 22:
		goto q
	case 7:
		goto r
	case 13, 15:
		goto s
	case 14, 16:
		goto t
	case 17:
		goto u
	case 23:
		c = 20217248
		goto a
	}
	c = 20185808
a:
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	l = b + 16
	if K == 7 {
		goto v
	}
	S = 16998137
w:
	an = m.G0
	z = an - 16
	m.G0 = z
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	g = Fn3063(m, S, b)
	a = m.M
	if g != 0 {
		goto x
	}
	h = -1
d:
	m.G0 = z + 16
	n = h
e:
	m.G0 = b + 48
	return n
g:
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e = base.B2i32(j == 20215988) | (base.B2i32(j == 20151768) | (base.B2i32(j == 20199788) | base.B2i32(j == 20151784)))
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if o == 0 {
		e = 0
		goto b
	}
	B = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p < 1 {
		e = B
		goto b
	}
	C = 0
	if C < p {
		goto y
	}
	D = C
z:
	q = o + 8
	E = D
A:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 22 {
		goto B
	}
	F = E + -1
	if F == 0 {
		e = B
		goto b
	}
	q = q + 4
	E = F
	goto A
y:
	D = p
	goto z
B:
	e = 1
	goto b
C:
	n = 0
	goto e
j:
	k = *(*int32)(unsafe.Add(a, uint32(f+4)))
	d = base.B2i32(k == 20215988) | (base.B2i32(k == 20151768) | (base.B2i32(k == 20199788) | base.B2i32(k == 20151784)))
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if v == 0 {
		d = 0
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(1 <= w) {
		d = 0
		goto c
	}
	N = 0
	if N < w {
		goto D
	}
	O = N
E:
	x = v + 8
	P = O
F:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 22 {
		d = L
		goto c
	}
	Q = P + -1
	if Q != 0 {
		x = x + 4
		P = Q
		goto F
	}
	d = 0
	goto c
D:
	O = w
	goto E
f:
	W = u + 1
	if W != G {
		t = d
		I = f
		u = W
		goto i
	}
	goto C
q:
	c = 20188816
	goto a
n:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	R = 4
	ak = *(*int32)(unsafe.Add(a, uint32(y+R)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+R)))
	c = al
	goto a
s:
	c = 20226624
	goto a
t:
	c = 20216904
	goto a
r:
	c = 20180756
	goto a
p:
	c = 20214736
	goto a
o:
	c = 20191392
	goto a
l:
	y = f
	goto m
v:
	S = 16998090
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = 1
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	A = Fn4161(m, g, ap, aq, ar+T, as, at+T, au)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		h = A
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		h = A
		goto d
	}
	Fn2143(m, g)
	a = m.M
	h = A
	goto d
}
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, bm, b, i, ac, ad, ae, af, bn, bo, ag, ah, bp, bq, r, ai int32
	var br, bs, s, l, bt, bu, t, bv, bw, bx, aj, by, n, ak, bz, bA int32
	var al, am, D, an, ao, bB, bC, o, E, ap, F, bD, bE, u, v, bF int32
	var bG, aq, f, ar, as, at, au, av, G, aw, bH, ax, bI, H, bJ, bK int32
	var ay, I, J, K, bL, bM, bN, az, aA, bO, L, g, aB, N, O, bP int32
	var bQ, bR, aC, aD, bS, P, aE, aF, aG, aH, bT, bU, Q, bV, R, p int32
	var bW, h, S, bX, bY, bZ, aI, aJ, j, b0, aK, aL, b1, aM, b2, aN int32
	var aO, b3, aP, aQ, aR, b4, q, aS, aT, aU, w, x, T, aV, b5, b6 int32
	var aW, U, b7, V, b8, b9, ca, aX, aY, cb, W, y, aZ, a0, a1, X int32
	var d, a2, a3, a4, a5, Y, a6, cc, a7, cd, z, A, a8, a9, e, Z int32
	var ba, ce, cf, bb, cg, ch, ci, cj, ck, bc, bd, be, bf, aa, bg, cl int32
	var bh, cm, cn, ab, k, bi, bj, B, bk, bl, co, cp, c int32
	_ = b3
	C = 0
	bm = m.G0
	b = bm - 16
	m.G0 = b
	i = l0 + 48
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = 40
	ae = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	ag = 12
	ah = l2 + ag
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	bq = Fn1784(m, bp, b+4, b+ag, b+8, C)
	a = m.M
	if bq == 0 {
		c = C
		goto a
	}
	r = base.B2i32(bo == 1) & base.B2i32(af == 0)
	ai = l3 + 8
A:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = m.G0
	s = bs - 16
	m.G0 = s
	l = Fn1652(m, br, s+12)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bt == 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, bu, 16902024)
	a = m.M
B:
	m.G0 = s + 16
	if l != -1 {
		goto C
	}
	c = -1
a:
	m.G0 = b + 16
	return c
D:
	c = 0
	goto a
C:
	t = -1
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = 0
	by = m.G0
	n = by - 16
	m.G0 = n
	ak = 12
	bz = *(*int32)(unsafe.Add(a, uint32(bw+ak)))
	bA = Fn1798(m, bz, bx, n+ak)
	a = m.M
	if bA < aj {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if al == 0 {
		o = aj
		goto k
	}
	am = Fn1653(m, al)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		goto l
	}
	Fn2143(m, D)
	a = m.M
l:
	if -1 < am {
		o = am
		goto k
	}
	bB = Fn4116(m)
	a = m.M
	if bB != 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, bC, 16893983)
	a = m.M
j:
	o = -1
k:
	m.G0 = n + 16
	if o == -1 {
		c = t
		goto a
	}
	E = int32(uint32(l)>>12) & 15
	if E == 4 {
		goto m
	}
	ap = int32(uint32(o)>>12) & 15
	if E == ap {
		goto m
	}
	if (base.B2i32(E != 5)|base.B2i32(ap != 4)|r)&1 != 0 {
		goto n
	}
E:
	if l&2 != 0 {
		goto o
	}
	if r != 0 {
		goto p
	}
b:
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	cp = Fn1784(m, co, b+4, b+12, b+8, 0)
	a = m.M
	if cp != 0 {
		goto A
	}
	goto D
p:
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	Q = *(*int32)(unsafe.Add(a, uint32(bU+40)))
	if base.B2i32(uint32(Q) < 7)&int32(base.Ui32(int32(89))>>(uint(Q&255)%32))|base.B2i32(Q == 5) != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(bV+748)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bW = m.G0
	h = bW - 16
	m.G0 = h
	S = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if S == 20194384 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if bX&536870912 != 0 {
		goto d
	}
	bY = Fn2626(m, S, 20194384)
	a = m.M
	if bY != 0 {
		goto d
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	T = -1
q:
	m.G0 = h + 16
	if T < 0 {
		goto c
	}
	aV = 20151768
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b5 == aV {
		B = aV
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(b6+748)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b7 = 20151768
	V = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if b8&32 != 0 {
		goto F
	}
	if V == 20194384 {
		goto G
	}
	b9 = Fn2626(m, V, 20194384)
	a = m.M
	if b9 == 0 {
		goto H
	}
G:
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ca, 16792923)
	a = m.M
	W = -1
s:
	if -1 < W {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto c
	}
	Fn2143(m, y)
	a = m.M
	c = -1
	goto a
o:
	aH = 0
	if (base.B2i32(l&8 == aH)|r)&1 == aH {
		goto b
	}
	goto p
J:
	if l&2 == 0 {
		goto b
	}
	goto o
n:
	F = l3 + 4
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if bD != 0 {
		goto K
	}
	bE = 0
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	if v == bE {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50]))) = bG + -1
	Fn2196(m, v)
	a = m.M
	f = v
M:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	at = *(*int32)(unsafe.Add(a, uint32(as+3836)))
	au = at + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	G = f + -8
	*(*int32)(unsafe.Add(a, uint32(av))) = G
	aw = f + -4
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | bH&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = ar
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ar
	ax = as + 3824
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = G
	H = f
N:
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	if H == 0 {
		c = t
		goto a
	}
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ay = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if bL&32 != 0 {
		goto O
	}
	if K == 20194384 {
		goto P
	}
	bM = Fn2626(m, K, 20194384)
	a = m.M
	if bM == 0 {
		goto Q
	}
P:
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, bN, 16792923)
	a = m.M
	L = -1
t:
	if L < 0 {
		c = t
		goto a
	}
	g = Fn1647(m, o)
	a = m.M
	if g == 0 {
		c = t
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if bP&32 != 0 {
		goto R
	}
	if O == 20194384 {
		goto S
	}
	bQ = Fn2626(m, O, 20194384)
	a = m.M
	if bQ == 0 {
		goto T
	}
S:
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, bR, 16792923)
	a = m.M
	P = -1
u:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto v
	}
	Fn2143(m, g)
	a = m.M
v:
	aG = -1
	if P == aG {
		c = aG
		goto a
	}
	goto E
m:
	if r == 0 {
		goto J
	}
	goto n
L:
	aq = Fn4219(m, 20191392)
	a = m.M
	if aq != 0 {
		f = aq
		goto M
	}
	Fn1776(m, 20194596)
	a = m.M
	H = 0
	goto N
O:
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = az + 1
U:
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
V:
	bO = Fn1791(m, ay, I, J)
	a = m.M
	L = bO
	goto t
Q:
	Fn4146(m, 16961811, 2799)
	a = m.M
	L = -1
	goto t
R:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
W:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
X:
	bS = Fn1791(m, aB, N, g)
	a = m.M
	P = bS
	goto u
T:
	Fn4146(m, 16961811, 2799)
	a = m.M
	P = -1
	goto u
r:
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto b
	}
	Fn2143(m, B)
	a = m.M
	goto b
Y:
	if k == 0 {
		goto b
	}
	B = k
	goto r
c:
	c = -1
	goto a
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bZ != 20226624 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if aI != -1 {
		aR = aI
		goto w
	}
Z:
	aJ = Fn2164(m, p)
	a = m.M
	if aJ != -1 {
		aR = aJ
		goto w
	}
	j = Fn4124(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	if b0 == aK {
		goto aa
	}
	Fn4104(m, j)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	T = -1
	goto q
w:
	b4 = Fn1780(m, R, p, aR, h+12)
	a = m.M
	if b4 != -3 {
		goto ab
	}
	w = 0
	x = -1
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	T = x
	goto q
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aL != 20194384 {
		goto ac
	}
	aN = 17038132
	aO = aK
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	b3 = Fn4102(m, aO, aN, h)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto e
	}
	Fn2143(m, j)
	a = m.M
	goto e
ac:
	b1 = Fn2626(m, aL, 20194384)
	a = m.M
	if b1 != 0 {
		goto ae
	}
	aM = 17038173
af:
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = aM
	aO = b2
	goto ad
ae:
	aM = 17038132
	goto af
ab:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == 0 {
		aS = 0
		w = aS
		x = aS
		goto f
	}
	aT = 1
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		w = q
		x = aT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
	w = q
	x = aT
	goto f
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a1 != 0 {
		e = a1
		goto x
	}
	X = 0
	d = Fn2623(m, 20214736, X)
	a = m.M
	if d == X {
		z = X
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[18]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+3836)))
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	Y = d + -8
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y
	a6 = d + -4
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 | cc&3
	a7 = a2 + 3824
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cd + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = Y
	z = d
ag:
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
	if z != 0 {
		e = z
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto g
	}
	Fn2143(m, A)
	a = m.M
g:
	c = -1
	goto a
F:
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
ah:
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = aY + 1
ai:
	cb = Fn1791(m, aW, U, b7)
	a = m.M
	W = cb
	goto s
H:
	Fn4146(m, 16961811, 2799)
	a = m.M
	W = -1
	goto s
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ba == 20214736 {
		goto aj
	}
	ce = Fn2626(m, ba, 20214736)
	a = m.M
	if ce == 0 {
		goto ak
	}
aj:
	cf = Fn2469(m, e, Z)
	a = m.M
	ab = cf
y:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < ab {
		goto Y
	}
	if k == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto h
	}
	Fn2143(m, k)
	a = m.M
h:
	goto c
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bb == 20215312 {
		goto al
	}
	cg = Fn2626(m, bb, 20215312)
	a = m.M
	if cg == 0 {
		goto z
	}
al:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if ch != 1 {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ci != 20215312 {
		goto i
	}
	cj = Fn4224(m, e)
	a = m.M
	if cj != 0 {
		goto i
	}
	ck = Fn4224(m, Z)
	a = m.M
	if ck == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, _consts[18]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+3836)))
	be = bd + 4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aa = e + -8
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa
	bg = e + -4
	cl = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf | cl&3
	bh = bc + 3824
	cm = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cm + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bd
	*(*int32)(unsafe.Add(a, uint32(be))) = aa
i:
	cn = Fn2469(m, e, Z)
	a = m.M
	ab = cn
	goto y
z:
	Fn4146(m, 16961785, 3121)
	a = m.M
	ab = -1
	goto y
}
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, aj, C, D, g, E, ak, al, F, am, G, H, h, an, ao, I int32
	var ap, aq, i, J, K, ar, as, b, at, au, j, L, N, k, l, c int32
	var O, d, P, n, o, av, p, aw, Q, R, S, q, r, e, T, U int32
	var f, V, s, t, ax, u, ay, az, W, v, w, X, aA, Y, x, Z int32
	var aB, aa, y, aC, ab, ac, z, ad, aD, aE, ae, aF, af, ag, A, aG int32
	var aH, ah, aI, aJ, aK, aL, ai int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj < 1 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	C = 0
	D = C
	g = C
l:
	E = 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+g)))
	Fn2360(m, al)
	a = m.M
	F = D + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F < am {
		D = F
		g = g + E
		goto l
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn2360(m, aq)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
o:
	ai = 0
p:
	return ai
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn12724(m, aL)
	a = m.M
	goto n
i:
	i = B << 2
	if l2 == 0 {
		goto q
	}
	J = 1
	if uint32(J) < uint32(i) {
		goto r
	}
	K = J
s:
	ar = Fn12721(m, K)
	a = m.M
	b = ar
t:
	if b == 0 {
		ai = -1
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 <= at {
		goto u
	}
	y = 0
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC < 1 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	ab = 0
	ac = ab
	z = ab
x:
	ad = 4
	aD = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+z)))
	Fn2360(m, aE)
	a = m.M
	ae = ac + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae < aF {
		ac = ae
		z = z + ad
		goto x
	}
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn2360(m, aJ)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b
	goto o
j:
	if l2 != 0 {
		goto b
	}
	goto m
k:
	G = 0
	H = G
	h = G
A:
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+h)))
	Fn12724(m, ao)
	a = m.M
	I = H + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I < ap {
		H = I
		h = h + 4
		goto A
	}
	goto b
q:
	as = Fn2357(m, i)
	a = m.M
	b = as
	goto t
r:
	K = i
	goto s
u:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	if l2 == 0 {
		goto B
	}
	L = 0
	N = Fn12699(m, j)
	a = m.M
	if 536870910 < uint32(N) {
		c = L
		goto d
	}
	k = N<<2 + 4
	l = Fn12721(m, k)
	a = m.M
	if l == 0 {
		c = L
		goto d
	}
	if k == 0 {
		goto C
	}
	base.MemoryCopy(m, l, j, k)
C:
	c = l
d:
	if c == 0 {
		goto e
	}
	O = 0
	d = O
	P = c
	n = O
D:
	*(*int32)(unsafe.Add(a, uint32(b+d))) = P
	o = n + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av <= o {
		goto E
	}
	p = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	Q = *(*int32)(unsafe.Add(a, uint32(aw+d+p)))
	R = 0
	S = Fn12699(m, Q)
	a = m.M
	if 536870910 < uint32(S) {
		e = R
		goto f
	}
	q = S<<2 + 4
	r = Fn12721(m, q)
	a = m.M
	if r == 0 {
		e = R
		goto f
	}
	if q == 0 {
		goto F
	}
	base.MemoryCopy(m, r, Q, q)
F:
	e = r
f:
	if e == 0 {
		v = o
		goto g
	}
	d = d + p
	P = e
	n = o
	goto D
G:
	y = s + 1
	goto c
e:
	Fn12724(m, b)
	a = m.M
	return -1
H:
	x = b
	Z = v
I:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn12724(m, aB)
	a = m.M
	aa = Z + -1
	if aa != 0 {
		x = x + 4
		Z = aa
		goto I
	}
	goto e
h:
	Fn2360(m, b)
	a = m.M
	return -1
g:
	if l2 != 0 {
		goto H
	}
	w = b
	X = v
J:
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn2360(m, aA)
	a = m.M
	Y = X + -1
	if Y != 0 {
		w = w + 4
		X = Y
		goto J
	}
	goto h
B:
	T = Fn2365(m, j)
	a = m.M
	if T == 0 {
		goto h
	}
	U = 0
	f = U
	V = T
	s = U
K:
	*(*int32)(unsafe.Add(a, uint32(b+f))) = V
	t = s + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax <= t {
		goto G
	}
	u = 4
	ay = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+f+u)))
	W = Fn2365(m, az)
	a = m.M
	if W != 0 {
		f = f + u
		V = W
		s = t
		goto K
	}
	v = t
	goto g
E:
	y = n + 1
	goto c
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn12724(m, aK)
	a = m.M
	goto z
v:
	if l2 != 0 {
		goto a
	}
	goto y
w:
	af = 0
	ag = af
	A = af
L:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+A)))
	Fn12724(m, aH)
	a = m.M
	ah = ag + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah < aI {
		ag = ah
		A = A + 4
		goto L
	}
	goto a
	goto a
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var bv, c, bw, b, W, az, bx, u, X, by, f, v, bz, aA, F, aB int32
	var bA, aC, bB, bC, bD, bE, bF, bG, d, bH, Y, g, bI, n, aD, aE int32
	var bJ, G, H, Z, bK, aF, aG, i, aa, bL, I, aH, w, bM, aI, ab int32
	var ac, J, bN, o, bO, x, bP, aJ, bQ, aK, bR, bS, aL, aM, bT, aN int32
	var ad, K, bU, ae, aO, bV, y, af, bW, h, z, bX, aP, L, aQ, bY int32
	var aR, bZ, N, b0, aS, aT, j, ag, b1, O, aU, A, b2, aV, ah, b3 int32
	var ai, aW, b4, aX, b5, b6, aj, P, ak, b7, aY, b8, b9, aZ, ca, a0 int32
	var a1, a2, al, a3, am, an, ao, p, a4, Q, ap, cb, a5, cc, cd, a6 int32
	var ce, a7, a8, a9, aq, ba, ar, as, at, q, bb, bc, bd, cf, R, cg int32
	var be, bf, bg, k, au, ch, S, bh, B, ci, bi, av, C, cj, ck, D int32
	var r, bj, aw, s, bk, bl, bm, bn, bo, bp, T, cl, bq, br, bs, l int32
	var ax, cm, U, bt, E, cn, bu, ay, V int32
	var co, cp, t, e, cq, cr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bK, bM, bP, bQ, bU, bX, b0, b2, b4, b5, b9, cd, cg, ci, cl
	_ = cn
	bv = m.G0
	c = bv - 96
	m.G0 = c
	base.MemoryFill(m, c+8, int32(0), int32(88))
	bw = base.I32_rem_u_s(l0, int32(257))
	b = bw << 4
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if W != 0 {
		goto A
	}
	az = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	if W == 0 {
		goto j
	}
	bx = m.G0
	u = bx - 80
	m.G0 = u
	X = u + 4
	Fn4668(m, X)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	f = by
k:
	if f&1 != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	bz = base.B2i32(v == f)
	if v == f {
		goto D
	}
	aA = v
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aA
	if v == f {
		goto F
	}
	aC = v
G:
	f = aC
	goto k
A:
	az = W
	goto B
j:
	switch base.I32_ctz(l2) {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bF != bG {
		goto a
	}
c:
	d = c + 8
	bH = m.G0
	Y = bH - 32
	t = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t
	g = c + 32
	bI = m.G0
	n = bI - 48
	e = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = e
	*(*int64)(unsafe.Add(a, uint32(g))) = e
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b + 20240068
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	aE = c + 84
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aE
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bJ + G
	H = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	bK = base.B2i32(H == G)
	if H == G {
		goto K
	}
	aF = H
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aD
	if H == G {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if aG&1 == 0 {
		goto m
	}
	i = aG
M:
	aa = i & -2
	if aa == 0 {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if I == i {
		goto O
	}
	aH = I
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aH
	if I != i {
		ab = I
		goto n
	}
	Fn4671(m, aa+4)
	a = m.M
l:
	if l5 == 0 {
		o = Z
		goto d
	}
	ac = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if J == ac {
		o = ac
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J+32)))
	if bN != 1 {
		o = ac
		goto d
	}
	Fn4763(m, J)
	a = m.M
	o = J
d:
	bO = m.G0
	x = bO - 32
	m.G0 = x
	bP = Fn12503(m, d)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if aJ != 0 {
		aN = -3
		ad = aJ
		goto Q
	}
	if l3 < 0 {
		goto R
	}
	bQ = Fn4884(m, x+8)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cr = Fn4860(m, cq, l3)
	a = m.M
	aK = x + 16
	Fn4881(m, cr, aK)
	a = m.M
	bR = Fn12500(m, c+32, d, aK)
	a = m.M
	aL = bR
S:
	if aL != 0 {
		goto T
	}
	aM = -3
U:
	bT = *(*int32)(unsafe.Add(a, uint32(c+80)))
	aN = aM
	ad = bT
Q:
	if ad < 1 {
		K = aN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ad + -1
	K = 0
V:
	bU = Fn12507(m, d)
	a = m.M
	m.G0 = x + 32
	if K != 0 {
		goto W
	}
	C = 0
e:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if cj == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ck == 0 {
		goto f
	}
	D = c + 44
X:
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if r == r {
		goto Y
	}
	bj = r
Z:
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if r != r {
		goto X
	}
	aw = c + 40
aa:
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	if s == s {
		goto ab
	}
	bk = s
ac:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bk
	if s != s {
		goto aa
	}
	bl = 0
	Fn12490(m, aw, -1, bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if bm&2147483647 == bl {
		goto f
	}
	bn = bm
ad:
	bo = 0
	Fn12489(m, D, bo, bn, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if bp&2147483647 != 0 {
		bn = bp
		goto ad
	}
f:
	if o == 0 {
		V = C
		goto b
	}
	if o != 0 {
		goto ae
	}
	Fn4733(m, 16957216, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	goto j
F:
	Fn4669(m, X)
	a = m.M
	m.G0 = u + 80
	goto af
C:
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if F == f {
		goto ag
	}
	aB = F
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aB
	*(*int32)(unsafe.Add(a, uint32(u))) = f & -2
	if F != f {
		aC = F
		goto G
	}
ai:
	bA = Fn4670(m, X, -1)
	a = m.M
	if bA != 0 {
		goto ai
	}
	goto k
D:
	aA = f | 1
	goto E
ag:
	aB = u | 1
	goto ah
b:
	m.G0 = c + 96
	return V
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	cl = base.B2i32(T == 1)
	if T == 1 {
		goto aj
	}
	bq = T
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bq
	br = -1
	if T == 1 {
		V = br
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if bs&1 == 0 {
		goto o
	}
	l = bs
al:
	ax = l & -2
	if ax == 0 {
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ax)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if U == l {
		goto an
	}
	bt = U
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bt
	if U != l {
		ay = U
		goto p
	}
	Fn4671(m, ax+4)
	a = m.M
ap:
	V = br
	goto b
H:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if bD == bE {
		goto c
	}
	goto a
J:
	co = *(*int64)(unsafe.Add(a, uint32(l0)))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	if co != cp {
		goto a
	}
	goto c
I:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bB != bC {
		goto a
	}
	goto c
K:
	aF = Z
	goto L
m:
	Fn4733(m, 16786022, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	goto m
n:
	if ab&1 != 0 {
		i = ab
		goto M
	}
	goto aq
N:
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	bM = base.B2i32(w == i)
	if w == i {
		goto ar
	}
	aI = w
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aI
	if w == i {
		goto l
	}
	ab = w
	goto n
O:
	aH = bL
	goto P
ar:
	aI = 0
	goto as
W:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if ae != 0 {
		goto at
	}
	aO = 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aO
	if ae == 0 {
		goto q
	}
	bV = m.G0
	y = bV - 80
	m.G0 = y
	af = y + 4
	Fn4668(m, af)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	h = bW
r:
	if h&1 != 0 {
		goto av
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	bX = base.B2i32(z == h)
	if z == h {
		goto aw
	}
	aP = z
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aP
	if z == h {
		goto ay
	}
	aR = z
az:
	h = aR
	goto r
R:
	bS = Fn12502(m, c+32, d)
	a = m.M
	aL = bS
	goto S
T:
	aM = -2
	goto U
at:
	aO = ae
	goto au
q:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bZ != 1 {
		goto aA
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	b0 = base.B2i32(N == 1)
	if N == 1 {
		goto aB
	}
	aS = N
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aS
	if N == 1 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if aT&1 == 0 {
		goto s
	}
	j = aT
aD:
	ag = j & -2
	if ag == 0 {
		goto aE
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if O == j {
		goto aF
	}
	aU = O
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aU
	if O != j {
		ah = O
		goto t
	}
	Fn4671(m, ag+4)
	a = m.M
g:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b3&15 != 0 {
		goto aH
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != 0 {
		goto aI
	}
	aW = 10
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	if ai == 0 {
		goto aK
	}
aH:
	b4 = Fn12504(m, d, 0)
	a = m.M
aK:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aX != 0 {
		aj = aX
		goto aL
	}
	b5 = Fn12500(m, g, d, 0)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aj = b6
aL:
	if aj < 1 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aj + -1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = P & 128
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = P & 15
	if aY != 0 {
		goto aN
	}
	am = 0
	an = 0
u:
	ao = c + 12
aO:
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	if p == p {
		goto aP
	}
	a4 = p
aQ:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4
	if p != p {
		goto aO
	}
	if aY == 0 {
		goto v
	}
	if ak == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an)+80)) = 0
v:
	if b7 != 0 {
		goto aR
	}
	if -1 < p {
		goto h
	}
aR:
	Fn12490(m, ao, 1, ak^128)
	a = m.M
h:
	C = 0
	goto e
ay:
	Fn4669(m, af)
	a = m.M
	m.G0 = y + 80
	goto q
av:
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if L == h {
		goto aS
	}
	aQ = L
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(y))) = h & -2
	if L != h {
		aR = L
		goto az
	}
aU:
	bY = Fn4670(m, af, -1)
	a = m.M
	if bY != 0 {
		goto aU
	}
	goto r
aw:
	aP = h | 1
	goto ax
aS:
	aQ = y | 1
	goto aT
aA:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = bc
	cf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = cf + -1
	R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	cg = base.B2i32(R == 1)
	if R == 1 {
		goto aV
	}
	be = R
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = be
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bf
	if R == 1 {
		C = K
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if bg&1 == 0 {
		goto w
	}
	k = bg
aX:
	au = k & -2
	if au == 0 {
		goto aY
	}
	ch = *(*int32)(unsafe.Add(a, uint32(au)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if S == k {
		goto aZ
	}
	bh = S
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bh
	if S != k {
		av = S
		goto x
	}
	Fn4671(m, au+4)
	a = m.M
a1:
	C = K
	goto e
aB:
	aS = 0
	goto aC
s:
	Fn4733(m, 16786022, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	goto s
t:
	if ah&1 != 0 {
		j = ah
		goto aD
	}
	goto a2
aE:
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	b2 = base.B2i32(A == j)
	if A == j {
		goto a3
	}
	aV = A
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aV
	if A == j {
		goto g
	}
	ah = A
	goto t
aF:
	aU = b1
	goto aG
a3:
	aV = 0
	goto a4
aI:
	aW = ai
	goto aJ
aM:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = Q & 128
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = Q & 15
	if a5 != 0 {
		goto a5
	}
	ar = 0
	as = 0
y:
	at = c + 12
a6:
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	if q == q {
		goto a7
	}
	bb = q
a8:
	*(*int32)(unsafe.Add(a, uint32(at))) = bb
	if q != q {
		goto a6
	}
	if a5 == 0 {
		goto z
	}
	if ap == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as)+80)) = 0
z:
	if cb != 0 {
		goto a9
	}
	if -1 < q {
		goto i
	}
a9:
	Fn12490(m, at, 1, ap^128)
	a = m.M
i:
	goto g
aN:
	b8 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b8 == 20542480 {
		goto ba
	}
	b9 = Fn12479(m, 20542480)
	a = m.M
ba:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, _consts[56]))
	if aZ&1073741823 != ca {
		goto h
	}
	if P&3 != 1 {
		goto bb
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = a0 + -1
		goto h
	}
bb:
	if ak == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = c + 24
bc:
	a1 = aZ << 1 & (P << 29) >> 31 & 2147483647
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a2))) = al
	a3 = 20542480
	if al == 20542552 {
		am = a1
		an = a3
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(al+-4))) = a2
	am = a1
	an = a3
	goto u
aP:
	a4 = am
	goto aQ
a5:
	cc = *(*int32)(unsafe.Add(a, _consts[55]))
	if cc == 20542480 {
		goto bd
	}
	cd = Fn12479(m, 20542480)
	a = m.M
bd:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = *(*int32)(unsafe.Add(a, _consts[56]))
	if a6&1073741823 != ce {
		goto i
	}
	if Q&3 != 1 {
		goto be
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a7 != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = a7 + -1
		goto i
	}
be:
	if ap == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = c + 24
bf:
	a8 = a6 << 1 & (Q << 29) >> 31 & 2147483647
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aq
	ba = 20542480
	if aq == 20542552 {
		ar = a8
		as = ba
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aq+-4))) = a9
	ar = a8
	as = ba
	goto y
a7:
	bb = ar
	goto a8
aV:
	be = 0
	goto aW
w:
	Fn4733(m, 16786022, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	goto w
x:
	if av&1 != 0 {
		k = av
		goto aX
	}
	goto bg
aY:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	ci = base.B2i32(B == k)
	if B == k {
		goto bh
	}
	bi = B
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bi
	if B == k {
		goto a1
	}
	av = B
	goto x
aZ:
	bh = ch
	goto a0
bh:
	bi = 0
	goto bi
Y:
	bj = r | -2147483648
	goto Z
ab:
	bk = s + 1
	goto ac
bj:
	V = C
	goto b
ae:
	Fn4780(m, o)
	a = m.M
	goto bj
aj:
	bq = 0
	goto ak
o:
	Fn4733(m, 16786022, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	goto o
p:
	if ay&1 != 0 {
		l = ay
		goto al
	}
	goto bk
am:
	E = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	cn = base.B2i32(E == l)
	if E == l {
		goto bl
	}
	bu = E
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bu
	if E == l {
		goto ap
	}
	ay = E
	goto p
an:
	bt = cm
	goto ao
bl:
	bu = 0
	goto bm
}
func Fn4744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, bh, bi, ab, bj, bk, c, ac, N, bl, g, O, bm, bn, bo int32
	var ad, ae, C, q, bp, af, ag, bq, ah, br, ai, aj, bs, ak, al, am int32
	var bt, bu, h, P, bv, i, Q, bw, bx, by, an, ao, D, r, bz, ap int32
	var aq, bA, ar, bB, as, at, bC, au, av, aw, bD, bE, j, R, bF, k int32
	var S, bG, bH, bI, ax, ay, E, s, bJ, az, aA, bK, aB, bL, aC, aD int32
	var bM, aE, aF, aG, bN, bO, l, T, bP, n, U, bQ, bR, bS, aH, aI int32
	var F, t, bT, aJ, aK, bU, aL, bV, aM, aN, bW, aO, aP, aQ, bX, bY int32
	var o, bZ, b0, b1, b2, b3, G, b4, w, H, aR, e, aS, aT, x, b5 int32
	var I, b6, y, J, aU, f, aV, aW, z, b7, u, A, K, b8, b9, ca int32
	var aX, cb, aY, cc, cd, B, aZ, a0, a1, ce, V, cf, cg, ch, ci, cj int32
	var ck, a2, p, W, cl, cm, X, L, a3, a4, a5, a6, Y, a7, cn, a8 int32
	var co, a9, Z, ba, bb, cp, v, bc, bd, cq, cr, cs, ct, cu, cv, aa int32
	var be, bf int32
	var bg int64
	_, _, _, _, _, _, _, _, _, _, _ = bs, bt, bC, bD, bM, bN, bW, bX, bZ, b4, b6
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = Fn3665(m, b)
	a = m.M
	if d == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+3848)))
	bi = Fn4369(m, l1, d, 16836978, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab == 20199196 {
		goto n
	}
	bj = Fn2626(m, ab, 20199196)
	a = m.M
	if bj != 0 {
		goto n
	}
	Fn4146(m, 16962032, 833)
	a = m.M
	c = 0
y:
	if c == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b+3844))) = c
	N = 20293612
	bl = m.G0
	g = bl - 16
	m.G0 = g
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if O == 20194384 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bm&536870912 != 0 {
		goto h
	}
	bn = Fn2626(m, O, 20194384)
	a = m.M
	if bn != 0 {
		goto h
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	h = 0
c:
	m.G0 = g + 16
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = h
	P = 20294524
	bv = m.G0
	i = bv - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Q == 20194384 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if bw&536870912 != 0 {
		goto i
	}
	bx = Fn2626(m, Q, 20194384)
	a = m.M
	if bx != 0 {
		goto i
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	j = 0
d:
	m.G0 = i + 16
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = j
	R = 20285272
	bF = m.G0
	k = bF - 16
	m.G0 = k
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if S == 20194384 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if bG&536870912 != 0 {
		goto j
	}
	bH = Fn2626(m, S, 20194384)
	a = m.M
	if bH != 0 {
		goto j
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	l = 0
e:
	m.G0 = k + 16
	if l == 0 {
		goto a
	}
	T = 20285432
	bP = m.G0
	n = bP - 16
	m.G0 = n
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if U == 20194384 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bQ&536870912 != 0 {
		goto k
	}
	bR = Fn2626(m, U, 20194384)
	a = m.M
	if bR != 0 {
		goto k
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	o = 0
f:
	m.G0 = n + 16
	if o == 0 {
		goto a
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = b0
	b1 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 20199788
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 20214736
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 20188816
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 20217248
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 20253568
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 20151784
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 20151768
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = b2
	b3 = m.G0
	G = b3 - 16
	m.G0 = G
	b4 = Fn2628(m, 20188816, 20285456, G+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if w == 1 {
		goto o
	}
	if w&1 == 0 {
		goto A
	}
	H = w & -2
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		e = H
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
	e = H
p:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		x = e
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		x = e
		goto l
	}
	Fn2143(m, e)
	a = m.M
	x = e
l:
	m.G0 = G + 16
	if x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = x
	b5 = m.G0
	I = b5 - 16
	m.G0 = I
	b6 = Fn2628(m, 20218840, 20279624, I+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if y == 1 {
		goto q
	}
	if y&1 == 0 {
		goto B
	}
	J = y & -2
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		f = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
	f = J
r:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		z = f
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		z = f
		goto m
	}
	Fn2143(m, f)
	a = m.M
	z = f
m:
	m.G0 = I + 16
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = z
	b7 = Fn2724(m, b)
	a = m.M
	if -1 < b7 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16840976
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16836875
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16924096
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16836875
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
a:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto g
	}
	Fn2143(m, d)
	a = m.M
	goto g
n:
	bk = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = bk
	goto y
h:
	bo = *(*int32)(unsafe.Add(a, _consts[77]))
	if bo != 20226624 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, _consts[78]))
	if ad != -1 {
		am = ad
		goto s
	}
D:
	ae = Fn2164(m, N)
	a = m.M
	if ae != -1 {
		am = ae
		goto s
	}
	C = 0
	q = Fn4124(m)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	if bp == af {
		goto E
	}
	Fn4104(m, q)
	a = m.M
	h = C
	goto c
s:
	bt = Fn1780(m, c, N, am, g+12)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = bu
	goto c
E:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ag != 20194384 {
		goto F
	}
	ai = 17038132
	aj = af
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	bs = Fn4102(m, aj, ai, g)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		h = C
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		h = C
		goto c
	}
	Fn2143(m, q)
	a = m.M
	h = C
	goto c
F:
	bq = Fn2626(m, ag, 20194384)
	a = m.M
	if bq != 0 {
		goto H
	}
	ah = 17038173
I:
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = ah
	aj = br
	goto G
H:
	ah = 17038132
	goto I
i:
	by = *(*int32)(unsafe.Add(a, _consts[79]))
	if by != 20226624 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, _consts[80]))
	if an != -1 {
		aw = an
		goto t
	}
J:
	ao = Fn2164(m, P)
	a = m.M
	if ao != -1 {
		aw = ao
		goto t
	}
	D = 0
	r = Fn4124(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(r+4)))
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	if bz == ap {
		goto K
	}
	Fn4104(m, r)
	a = m.M
	j = D
	goto d
t:
	bD = Fn1780(m, c, P, aw, i+12)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = bE
	goto d
K:
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aq != 20194384 {
		goto L
	}
	as = 17038132
	at = ap
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	bC = Fn4102(m, at, as, i)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		j = D
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		j = D
		goto d
	}
	Fn2143(m, r)
	a = m.M
	j = D
	goto d
L:
	bA = Fn2626(m, aq, 20194384)
	a = m.M
	if bA != 0 {
		goto N
	}
	ar = 17038173
O:
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	as = ar
	at = bB
	goto M
N:
	ar = 17038132
	goto O
j:
	bI = *(*int32)(unsafe.Add(a, _consts[81]))
	if bI != 20226624 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, _consts[82]))
	if ax != -1 {
		aG = ax
		goto u
	}
P:
	ay = Fn2164(m, R)
	a = m.M
	if ay != -1 {
		aG = ay
		goto u
	}
	E = 0
	s = Fn4124(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	if bJ == az {
		goto Q
	}
	Fn4104(m, s)
	a = m.M
	l = E
	goto e
u:
	bN = Fn1780(m, c, R, aG, k+12)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = bO
	goto e
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aA != 20194384 {
		goto R
	}
	aC = 17038132
	aD = az
S:
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	bM = Fn4102(m, aD, aC, k)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		l = E
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		l = E
		goto e
	}
	Fn2143(m, s)
	a = m.M
	l = E
	goto e
R:
	bK = Fn2626(m, aA, 20194384)
	a = m.M
	if bK != 0 {
		goto T
	}
	aB = 17038173
U:
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = aB
	aD = bL
	goto S
T:
	aB = 17038132
	goto U
k:
	bS = *(*int32)(unsafe.Add(a, _consts[83]))
	if bS != 20226624 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, _consts[84]))
	if aH != -1 {
		aQ = aH
		goto v
	}
V:
	aI = Fn2164(m, T)
	a = m.M
	if aI != -1 {
		aQ = aI
		goto v
	}
	F = 0
	t = Fn4124(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if bT == aJ {
		goto W
	}
	Fn4104(m, t)
	a = m.M
	o = F
	goto f
v:
	bX = Fn1780(m, c, T, aQ, n+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = bY
	goto f
W:
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aK != 20194384 {
		goto X
	}
	aM = 17038132
	aN = aJ
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	bW = Fn4102(m, aN, aM, n)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		o = F
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		o = F
		goto f
	}
	Fn2143(m, t)
	a = m.M
	o = F
	goto f
X:
	bU = Fn2626(m, aK, 20194384)
	a = m.M
	if bU != 0 {
		goto Z
	}
	aL = 17038173
aa:
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = aL
	aN = bV
	goto Y
Z:
	aL = 17038132
	goto aa
o:
	x = 0
	goto l
A:
	if w != 0 {
		e = w
		goto p
	}
	goto o
q:
	z = 0
	goto m
B:
	if y != 0 {
		f = y
		goto r
	}
	goto q
C:
	u = -1
	A = Fn2104(m, d)
	a = m.M
	if A == 0 {
		p = u
		goto b
	}
	K = -552
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85])))
	b9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86])))
	ca = Fn1869(m, A, b8, b9)
	a = m.M
	if ca != 0 {
		p = u
		goto b
	}
	aX = K + 8
	if aX != 0 {
		K = aX
		goto ab
	}
	cb = 0
	aY = *(*int32)(unsafe.Add(a, _consts[18]))
	cc = *(*int32)(unsafe.Add(a, _consts[87]))
	cd = *(*int32)(unsafe.Add(a, _consts[88]))
	B = Fn2572(m, cc, cd)
	a = m.M
	if B == cb {
		p = u
		goto b
	}
	aZ = Fn4148(m, 16874812, B, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[89]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		V = aZ
		goto ac
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto ad
	}
	Fn2143(m, B)
	a = m.M
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[89])))
	V = ce
ac:
	if V == 0 {
		p = u
		goto b
	}
	cf = Fn1869(m, A, 16874869, V)
	a = m.M
	if cf != 0 {
		p = u
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, _consts[90]))
	ch = Fn1869(m, A, 16864258, cg)
	a = m.M
	if ch != 0 {
		p = u
		goto b
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[90]))
	ck = Fn1869(m, A, 16865287, cj)
	a = m.M
	if ck != 0 {
		goto ae
	}
	a2 = ci
af:
	p = a2
b:
	if !(-1 < p) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16836907
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16836875
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+3844)))
	if W == 0 {
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+87))))
	if cm&32 != 0 {
		goto ah
	}
ag:
	Fn4146(m, 16961811, 4552)
	a = m.M
	Z = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = Z
	if Z == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto w
	}
	Fn2143(m, d)
	a = m.M
w:
	cp = m.G0
	v = cp - 16
	m.G0 = v
	bc = -1
	bd = b + 3844
	cq = *(*int32)(unsafe.Add(a, uint32(bd)))
	cr = Fn1868(m, cq, 16965192, v+12)
	a = m.M
	if cr < 1 {
		aa = bc
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b+3872))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(bd)))
	cu = Fn1868(m, ct, 16965176, v+12)
	a = m.M
	if cu < 1 {
		aa = bc
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b+3876))) = cv
	aa = 0
x:
	m.G0 = v + 16
	if aa < 0 {
		goto a
	}
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	return
ae:
	a2 = -1
	goto af
ah:
	X = 0
	L = Fn1843(m, W, X)
	a = m.M
	if L == X {
		a9 = X
		goto aj
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+3836)))
	a5 = a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Y = L + -8
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y
	a7 = L + -4
	cn = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | cn&3
	a8 = a3 + 3824
	co = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = co + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y
	a9 = L
aj:
	Z = a9
	goto ai
}
func Fn4998(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, L, N, h, b, c, g, o, O, P, Q, p, R, S, T, q int32
	var U, r, V, f, s, W, t, X, u, Y, v, Z, w, aa, x, ab int32
	var i, y, j, z, ac, A, ad, B, ae, C, af, D, ag, E, ah, k int32
	var l, F, ai, G, aj, H, ak, I, al, J, am, K, an, n, e int32
	d = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 == d {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 3 {
		e = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = b & 32
	g = int32(uint32(b)>>2) & 7
	switch g + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if c == 0 {
		goto h
	}
	if b&64 != 0 {
		goto i
	}
	q = 28
j:
	r = l0 + q
k:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	f = V
b:
	if f != 95 {
		e = d
		goto a
	}
	switch g + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if c == 0 {
		goto n
	}
	if b&64 != 0 {
		goto o
	}
	w = 28
p:
	x = l0 + w
q:
	ab = *(*int32)(unsafe.Add(a, uint32(x+4)))
	i = ab
c:
	if i != 95 {
		e = d
		goto a
	}
	y = -1
	j = h + y
	switch g + y {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if c == 0 {
		goto t
	}
	if b&64 != 0 {
		goto u
	}
	D = 28
v:
	E = l0 + D
w:
	ah = *(*int32)(unsafe.Add(a, uint32(E+j<<2)))
	k = ah
d:
	if k != 95 {
		goto x
	}
	l = h + -2
	switch g + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if c == 0 {
		goto A
	}
	if b&64 != 0 {
		goto B
	}
	J = 28
C:
	K = l0 + J
D:
	an = *(*int32)(unsafe.Add(a, uint32(K+l<<2)))
	n = an
e:
	if n == 95 {
		e = d
		goto a
	}
x:
	e = 1
a:
	return e
g:
	if c == 0 {
		goto E
	}
	if b&64 != 0 {
		goto F
	}
	p = 28
G:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0+p))))
	f = R
	goto b
f:
	if c == 0 {
		goto H
	}
	if b&64 != 0 {
		goto I
	}
	o = 28
J:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	f = O
	goto b
H:
	P = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	f = Q
	goto b
I:
	o = 20
	goto J
E:
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	f = T
	goto b
F:
	p = 20
	goto G
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	r = U
	goto k
i:
	q = 20
	goto j
m:
	if c == 0 {
		goto K
	}
	if b&64 != 0 {
		goto L
	}
	u = 28
M:
	v = l0 + u
N:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(v+2))))
	i = Z
	goto c
l:
	if c == 0 {
		goto O
	}
	if b&64 != 0 {
		goto P
	}
	s = 28
Q:
	t = l0 + s
R:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	i = X
	goto c
O:
	W = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	t = W
	goto R
P:
	s = 20
	goto Q
K:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	v = Y
	goto N
L:
	u = 20
	goto M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = aa
	goto q
o:
	w = 20
	goto p
s:
	if c == 0 {
		goto S
	}
	if b&64 != 0 {
		goto T
	}
	B = 28
U:
	C = l0 + B
V:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(C+j<<1))))
	k = af
	goto d
r:
	if c == 0 {
		goto W
	}
	if b&64 != 0 {
		goto X
	}
	z = 28
Y:
	A = l0 + z
Z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A+j))))
	k = ad
	goto d
W:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	A = ac
	goto Z
X:
	z = 20
	goto Y
S:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	C = ae
	goto V
T:
	B = 20
	goto U
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	E = ag
	goto w
u:
	D = 20
	goto v
z:
	if c == 0 {
		goto aa
	}
	if b&64 != 0 {
		goto ab
	}
	H = 28
ac:
	I = l0 + H
ad:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(I+l<<1))))
	n = al
	goto e
y:
	if c == 0 {
		goto ae
	}
	if b&64 != 0 {
		goto af
	}
	F = 28
ag:
	G = l0 + F
ah:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G+l))))
	n = aj
	goto e
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	G = ai
	goto ah
af:
	F = 20
	goto ag
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	I = ak
	goto ad
ab:
	H = 20
	goto ac
A:
	am = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	K = am
	goto D
B:
	J = 20
	goto C
}
func Fn5143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, Q, c, am, an, d, j, R, S, u, T, v, k, w, x, l int32
	var n, y, z, ao, U, A, V, W, X, Y, ap, aq, ar, B, Z, C int32
	var D, e, E, F, f, as, at, au, b, av, aw, ax, ay, az, aA, aa int32
	var aB, o, G, H, p, aC, g, I, ab, ac, aD, aE, aF, aG, aH, aI int32
	var ad, aJ, q, J, K, r, aK, h, L, ae, af, aL, aM, aN, aO, aP int32
	var aQ, ag, aR, s, N, O, t, aS, i, P, ah, ai, aT, aU, aV, aj int32
	var ak, aW, aX, aY int32
	al = m.G0
	Q = 16
	c = al - Q
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&Q == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if j&32 == 0 {
		goto q
	}
	if j&64 == 0 {
		goto r
	}
	R = l1 + 20
	if d < 501 {
		k = d
		w = R
		x = 1
		goto e
	}
	l = 500
	n = R
	y = 0
s:
	z = 0
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n+z))))
	if 95 <= uint32((ao+-32)&255) {
		D = l
		e = n
		E = y
		goto c
	}
	U = z + 1
	if l != U {
		z = U
		goto t
	}
	A = l
	V = n
	W = y
u:
	X = 2147483647
	if uint32(A) < uint32(X) {
		goto v
	}
	Y = X
f:
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = ap
	aq = Fn12335(m, l0, V, Y)
	a = m.M
	if -1 < aq {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, _consts[36]))
	if ar == 27 {
		goto f
	}
w:
	if W == 0 {
		goto d
	}
a:
	m.G0 = c + 16
	return
d:
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aW
	aX = Fn12335(m, l0, 17020534, 3)
	a = m.M
	if -1 < aX {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, _consts[36]))
	if aY == 27 {
		goto d
	}
x:
	goto a
g:
	if ak != 0 {
		goto a
	}
	goto d
c:
	F = c + 15
	f = 0
y:
	switch int32(uint32(j)>>2)&7 + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	b = au
h:
	if 94 < uint32(b+-32) {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(b)
C:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = av
	aw = Fn12335(m, l0, c+7, 1)
	a = m.M
	if -1 < aw {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[36]))
	if ax == 27 {
		goto C
	}
b:
	aj = f + 1
	if aj != D {
		f = aj
		goto y
	}
	ak = E
	goto g
i:
	if B < 1 {
		ak = C
		goto g
	}
	D = B
	e = Z
	E = C
	goto c
e:
	if k < 1 {
		A = k
		V = w
		W = x
		goto u
	}
	l = k
	n = w
	y = x
	goto s
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if u == 0 {
		goto a
	}
	T = base.B2i32(d < 501)
	if d < 501 {
		goto D
	}
	v = 500
E:
	if j&64 == 0 {
		B = v
		Z = u
		C = T
		goto i
	}
	k = v
	w = u
	x = T
	goto e
r:
	S = l1 + 28
	if d < 501 {
		B = d
		Z = S
		C = 1
		goto i
	}
	D = 500
	e = S
	E = 0
	goto c
D:
	v = d
	goto E
v:
	Y = A
	goto f
A:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e+f<<1))))
	b = at
	goto h
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	b = as
	goto h
B:
	if 255 < uint32(b) {
		goto F
	}
G:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = ay
	az = Fn12335(m, l0, 16785500, 2)
	a = m.M
	if -1 < az {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	if aA == 27 {
		goto G
	}
H:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aa)
	aB = *(*int32)(unsafe.Add(a, _consts[92]))
	o = b
	G = aa
	H = F
j:
	p = H + -1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aC)
	g = G + 1
	I = int32(uint32(o) >> 4)
	if I != 0 {
		o = I
		G = g
		H = p
		goto j
	}
	if g < 2 {
		o = I
		G = g
		H = p
		goto j
	}
	ab = 2147483647
	if uint32(g) < uint32(ab) {
		goto I
	}
	ac = ab
k:
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aD
	aE = Fn12335(m, l0, p, ac)
	a = m.M
	if -1 < aE {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	if aF == 27 {
		goto k
	}
J:
	goto b
F:
	if 65535 < uint32(b) {
		goto l
	}
K:
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aG
	aH = Fn12335(m, l0, 16787004, 2)
	a = m.M
	if -1 < aH {
		goto L
	}
	aI = *(*int32)(unsafe.Add(a, _consts[36]))
	if aI == 27 {
		goto K
	}
L:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ad)
	aJ = *(*int32)(unsafe.Add(a, _consts[92]))
	q = b
	J = ad
	K = F
m:
	r = K + -1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aK)
	h = J + 1
	L = int32(uint32(q) >> 4)
	if L != 0 {
		q = L
		J = h
		K = r
		goto m
	}
	if h < 4 {
		q = L
		J = h
		K = r
		goto m
	}
	ae = 2147483647
	if uint32(h) < uint32(ae) {
		goto M
	}
	af = ae
n:
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aL
	aM = Fn12335(m, l0, r, af)
	a = m.M
	if -1 < aM {
		goto N
	}
	aN = *(*int32)(unsafe.Add(a, _consts[36]))
	if aN == 27 {
		goto n
	}
N:
	goto b
I:
	ac = g
	goto k
l:
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aO
	aP = Fn12335(m, l0, 16971328, 2)
	a = m.M
	if -1 < aP {
		goto O
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if aQ == 27 {
		goto l
	}
O:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ag)
	aR = *(*int32)(unsafe.Add(a, _consts[92]))
	s = b
	N = ag
	O = F
o:
	t = O + -1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+s&15))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aS)
	i = N + 1
	P = int32(uint32(s) >> 4)
	if P != 0 {
		s = P
		N = i
		O = t
		goto o
	}
	if i < 8 {
		s = P
		N = i
		O = t
		goto o
	}
	ah = 2147483647
	if uint32(i) < uint32(ah) {
		goto P
	}
	ai = ah
p:
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aT
	aU = Fn12335(m, l0, t, ai)
	a = m.M
	if -1 < aU {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, _consts[36]))
	if aV == 27 {
		goto p
	}
Q:
	goto b
M:
	af = h
	goto n
P:
	ai = i
	goto p
}
func Fn5178(m *base.Module) int32 {
	a := m.M
	var V, b, W, o, r, X, Y, Z, p, s, h, i, aa, ab, t, c int32
	var u, v, w, x, q, y, ac, z, ad, d, ae, A, B, C, D, af int32
	var E, f, ag, ah, F, j, ai, aj, ak, G, H, al, am, an, k, I int32
	var J, K, ao, ap, aq, l, ar, L, N, O, g, e, as, P, Q, R int32
	var S, T, at int32
	var U, n int64
	_, _, _, _, _, _, _, _ = W, X, Z, ak, ap, aq, ar, as
	V = m.G0
	b = V - 32
	m.G0 = b
	W = 5744
	o = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if o != 0 {
		goto f
	}
	r = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(r)
	if o == 0 {
		goto h
	}
	X = Fn4594(m, 20249936, -1, 0)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, _consts[94]))
	Z = Fn12488(m, Y, 20151768)
	a = m.M
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	if i == s {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96]))) = ab + -1
	Fn2196(m, i)
	a = m.M
	c = i
j:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	y = c + -4
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | ac&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	z = u + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	d = c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[97]))
	if ae == 0 {
		goto a
	}
	A = 0
	n = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	B = Fn4338(m, 1776, 1777, A, 2027, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	if B == A {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	C = 0
	D = Fn4338(m, 1776, 1777, C, 2027, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if D == C {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	E = 0
	f = Fn4338(m, 1776, 1777, E, 2017, b+24)
	a = m.M
	if f == E {
		goto l
	}
	ag = Fn4337(m, af, 2028, f)
	a = m.M
	if ag == 0 {
		goto m
	}
	Fn4342(m, f)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
b:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn1131(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		K = d
		goto c
	}
a:
	ao = *(*int32)(unsafe.Add(a, _consts[94]))
	ap = Fn12488(m, ao, 0)
	a = m.M
	aq = 5744
	l = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	ar = base.B2i32(l == 1)
	if l == 1 {
		goto n
	}
	L = l
o:
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(L)
	if l == 1 {
		goto d
	}
	N = 20249936
	O = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if O&1 == 0 {
		goto e
	}
	g = O
p:
	if g&2 == 0 {
		goto q
	}
	Fn4673(m, N, 1904, N)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto r
	}
	Fn4342(m, Q)
	a = m.M
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == 0 {
		goto s
	}
	Fn4342(m, R)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == 0 {
		goto t
	}
	Fn4342(m, S)
	a = m.M
t:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T == 0 {
		goto u
	}
	Fn4342(m, T)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	return at
f:
	r = o
	goto g
v:
	d = s
	goto k
i:
	t = Fn4219(m, 20188816)
	a = m.M
	if t == 0 {
		goto v
	}
	c = t
	goto j
c:
	Fn2143(m, K)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	al = Fn4337(m, f, 2030, b)
	a = m.M
	if al != 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = Fn4337(m, am, 2031, b)
	a = m.M
	if an == 0 {
		goto a
	}
x:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto a
	}
	K = k
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ah = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	F = 0
	j = Fn4338(m, 2020, 1777, F, 2021, b+24)
	a = m.M
	if j == F {
		goto y
	}
	ai = Fn4337(m, ah, 2029, j)
	a = m.M
	if ai == 0 {
		goto w
	}
	Fn4342(m, j)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto b
n:
	L = 0
	goto o
e:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto e
q:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	as = base.B2i32(e == g&255)
	if e == g&255 {
		goto A
	}
	P = e
B:
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(P)
	if e == g&255 {
		goto d
	}
	if e&1 != 0 {
		g = e
		goto p
	}
	goto z
A:
	P = 0
	goto B
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, E, ad, t, F, ae, G, af, H, u, v, w, ag, I, ah int32
	var x, e, d, h, f, J, y, K, z, ai, n, o, c, i, b, aj int32
	var L, N, j, ak, O, p, k, A, P, q, Q, R, S, T, B, C int32
	var al, U, g, V, am, W, an, ao, X, Y, Z, r, s, aa, ab, ac int32
	if -1 < l1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		ac = l
		goto g
	}
	D = 0
	if l != 47 {
		x = l
		e = D
		d = l0
		h = D
		f = l0
		goto h
	}
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ad == 47 {
		G = E
		goto i
	}
	u = 1
	v = E
j:
	w = l0 + u<<2
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	I = w + -4
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	x = ag
	e = v
	d = I
	h = ah
	f = w
h:
	if x == 46 {
		goto o
	}
	n = f
	o = h
b:
	c = n
	i = o
	b = f
a:
	if e == 0 {
		goto p
	}
	if c == e {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aj
q:
	if i != 47 {
		goto r
	}
	switch k + -46 {
	case 0:
		goto s
	case 1:
		r = k
		s = b
		goto c
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	r = k
	s = b + 4
c:
	c = c + 4
	i = r
	b = s
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac
	return l0
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if af == 47 {
		goto t
	}
	H = 2
u:
	u = H
	v = G
	goto j
n:
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		return l0
	}
	t = l0 + l1<<2
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 47 {
		x = F
		e = t
		d = l0
		h = 0
		f = l0
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ae == 47 {
		G = t
		goto i
	}
	u = 1
	v = t
	goto j
t:
	H = 1
	goto u
o:
	J = f + 4
	y = *(*int32)(unsafe.Add(a, uint32(J)))
	if y == 47 {
		goto l
	}
	if e == 0 {
		goto v
	}
	if J != e {
		n = f
		o = h
		goto b
	}
l:
	K = f
w:
	z = K + 4
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai == 47 {
		K = z
		goto w
	}
	n = z
	o = y
	goto b
v:
	if y != 0 {
		n = f
		o = h
		goto b
	}
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if b == d {
		goto x
	}
	N = b + -4
	if N == d {
		p = d
		goto d
	}
	j = N
y:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak == 47 {
		goto z
	}
	p = j
d:
	ac = (p-l0)>>2 + 1
	goto g
p:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != 0 {
		k = L
		goto q
	}
	goto k
x:
	p = d + -4
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	O = j + -4
	if O != d {
		j = O
		goto y
	}
	p = d
	goto d
e:
	aa = 46
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = 4
	c = c + ab
	i = aa
	b = b + ab
	goto a
s:
	A = 47
	P = c + 4
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	if q == A {
		r = A
		s = b
		goto c
	}
	if e != 0 {
		goto A
	}
	Q = base.B2i32(q == 0)
B:
	if Q != 0 {
		r = A
		s = b
		goto c
	}
	R = c + 8
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 47 {
		goto C
	}
	if q != 46 {
		goto e
	}
	if e != 0 {
		goto D
	}
	T = base.B2i32(S == 0)
E:
	if T != 0 {
		goto m
	}
	goto e
A:
	Q = base.B2i32(P == e)
	goto B
m:
	B = b
F:
	if B != d {
		goto G
	}
	U = d
H:
	g = U
I:
	if g == d {
		goto J
	}
	V = g + -4
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if am != 47 {
		g = V
		goto I
	}
J:
	if b == d {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W != 46 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 46 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao != 47 {
		goto f
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b))) = 197568495662
	X = 8
	c = c + X
	i = 46
	b = b + X
	goto a
C:
	if q != 46 {
		goto e
	}
	goto m
D:
	T = base.B2i32(R == e)
	goto E
L:
	U = C
	goto H
G:
	C = B + -4
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if al == 47 {
		B = C
		goto F
	}
	goto L
f:
	Y = 47
	if W == Y {
		goto M
	}
	Z = 0
N:
	c = c + 8
	i = Y
	b = g + Z
	goto a
M:
	Z = 4
	goto N
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, aM, I, j, ag, J, K, g, ah, aN, ai, h, L, aO, aP int32
	var l, aQ, N, o, O, P, Q, p, aj, q, r, e, R, s, S, T int32
	var U, t, ak, u, v, V, w, W, X, Y, x, al, y, z, Z, A int32
	var aa, ab, ac, B, am, C, D, aR, aS, aT, k, aU, aV, aW, an, aX int32
	var aY, aZ, a0, ao, ap, aq, ar, n, E, as, a1, c, at, a2, a3, a4 int32
	var a5, a6, au, a7, av, a8, a9, ba, f, bb, bc, aw, F, bd, be, ad int32
	var ax, i, bf, ae, ay, G, az, aA, aB, aC, bg, H, bh, aD, bi, aE int32
	var bj, aF, aG, bk, d int32
	var aH, aI, aJ, af, bl, bm, bn, bo, aK int64
	_, _, _, _, _ = aT, aW, a3, a9, bk
	aL = m.G0
	b = aL - 64
	m.G0 = b
	if l3 == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	I = aM + l2
h:
	j = 0
	ag = Fn4243(m, l1, l2, j, l3, 20433784, j, 1, j, j, b+20)
	a = m.M
	if ag == j {
		d = j
		goto a
	}
	J = ag
	K = I
m:
	if K != 0 {
		goto n
	}
	L = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aH = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	n = L
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5
	E = 0
	as = b + 28
	a1 = m.G0
	c = a1 - 64
	m.G0 = c
	at = Fn4805(m, E)
	a = m.M
	Fn4728(m, c+44, c+60, b+32)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	a2 = Fn4457(m, c+24)
	a = m.M
	if a2 == E {
		goto o
	}
	a3 = Fn4805(m, at)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
	Fn4458(m, c+8)
	a = m.M
	a4 = Fn4124(m)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4115(m, a5, 16953967)
	a = m.M
	Fn4130(m, a4)
	a = m.M
	f = E
p:
	m.G0 = c + 64
	if f != 0 {
		goto q
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = bc + 88
	F = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4115(m, be, 16953971)
	a = m.M
	if F == bd {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = ad + 88
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	if i != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
j:
	d = E
a:
	m.G0 = b + 64
	return d
l:
	if l1 == 0 {
		I = l2
		goto h
	}
	if 2 <= uint32(l2) {
		I = l2
		goto h
	}
	J = l1
	K = l2
	goto m
s:
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&16 == 0 {
		goto t
	}
	l = Fn3113(m, g, 0)
	a = m.M
	if l != 0 {
		goto u
	}
	d = 0
	goto a
n:
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 1 {
		goto v
	}
	if g != 0 {
		h = 0
		goto w
	}
v:
	ah = 0
	aN = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ai = Fn2162(m, aN)
	a = m.M
	if ai < ah {
		d = ah
		goto a
	}
	h = ai
w:
	if g == 0 {
		L = h
		goto i
	}
	if g != 20199788 {
		goto s
	}
	L = h
	goto i
t:
	k = Fn2165(m, g, 16965602)
	a = m.M
	if k != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = Fn4102(m, aV, 16983899, b)
	a = m.M
	d = aU
	goto a
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aQ == 0 {
		goto y
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if o == 0 {
		q = N
		r = o
		goto d
	}
	if o != N&255 {
		q = N
		r = o
		goto d
	}
	O = l + 1
	P = 16795238
z:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if p == 0 {
		q = Q
		r = p
		goto d
	}
	aj = 1
	if p == Q&255 {
		O = O + aj
		P = P + aj
		goto z
	}
	q = Q
	r = p
d:
	if r-q&255 != 0 {
		e = l
		goto A
	}
y:
	e = 16951441
A:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 0 {
		u = R
		v = s
		goto e
	}
	if s != R&255 {
		u = R
		v = s
		goto e
	}
	S = e + 1
	T = 16951442
B:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if t == 0 {
		u = U
		v = t
		goto e
	}
	ak = 1
	if t == U&255 {
		S = S + ak
		T = T + ak
		goto B
	}
	u = U
	v = t
e:
	if v-u&255 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
		aI = 4294967296
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
		n = h
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if w == 0 {
		y = V
		z = w
		goto f
	}
	if w != V&255 {
		y = V
		z = w
		goto f
	}
	W = e + 1
	X = 16784251
C:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if x == 0 {
		y = Y
		z = x
		goto f
	}
	al = 1
	if x == Y&255 {
		W = W + al
		X = X + al
		goto C
	}
	y = Y
	z = x
f:
	if z-y&255 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
		aJ = 4294967297
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
		n = h
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		C = Z
		D = A
		goto g
	}
	if A != Z&255 {
		C = Z
		D = A
		goto g
	}
	aa = e + 1
	ab = 16781716
D:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if B == 0 {
		C = ac
		D = B
		goto g
	}
	am = 1
	if B == ac&255 {
		aa = aa + am
		ab = ab + am
		goto D
	}
	C = ac
	D = B
g:
	if D-C&255 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		af = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
		n = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = Fn4102(m, aS, 17048361, b+16)
	a = m.M
	d = aR
	goto a
x:
	an = 32
	aX = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&an != 0 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aZ, 16951069)
	a = m.M
	ao = -1
F:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	Fn2143(m, k)
	a = m.M
k:
	ar = 0
	if ao < ar {
		d = ar
		goto a
	}
	n = h
	goto c
E:
	a0 = Fn4489(m, k, b+an, 0)
	a = m.M
	ao = a0
	goto F
q:
	aK = *(*int64)(unsafe.Add(a, uint32(f+3648)))
	if 0 <= aK {
		goto G
	}
	H = 0
H:
	if H != 0 {
		goto I
	}
	bh = Fn4769(m, f)
	a = m.M
	if bh != 0 {
		goto J
	}
	Fn4761(m, f)
	a = m.M
K:
	d = 0
	goto a
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	au = Fn4796(m, a6)
	a = m.M
	if as != 0 {
		goto L
	}
	av = 4
M:
	Fn4771(m, au, av)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn4759(m, a8)
	a = m.M
	a9 = Fn4805(m, at)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn4790(m, ba)
	a = m.M
	f = au
	goto p
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	av = a7
	goto M
b:
	goto j
r:
	bf = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bf == 0 {
		goto N
	}
	ae = ad + 88
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay
	Fn1103(m, i, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	if G == ay {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto b
	}
	Fn2143(m, G)
	a = m.M
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(ad+88))) = F
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto b
	}
	Fn2143(m, i)
	a = m.M
	goto b
I:
	if n == 0 {
		d = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+3660))) = 1
	d = H
	goto a
G:
	bg = Fn1668(m, aK)
	a = m.M
	H = bg
	goto H
J:
	aD = Fn4804(m)
	a = m.M
	bi = Fn4796(m, aD)
	a = m.M
	if bi != f {
		goto O
	}
	aF = 0
	aG = aD
P:
	Fn4732(m, aG)
	a = m.M
	bk = Fn4805(m, aF)
	a = m.M
	goto K
Q:
	bj = Fn4805(m, aE)
	a = m.M
	aF = bj
	aG = aE
	goto P
O:
	aE = Fn4781(m, f, 2)
	a = m.M
	goto Q
}
func Fn5603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, z, k, D, A, B, E, F, C, G, H, I, ay, J int32
	var K, L, N, O, P, Q, az, n, R, aA, l, aB, aC, S, aD, aE int32
	var aF, aG, aH, c, aI, T, aJ, aK, o, s, U, aL, aM, aN, h, aO int32
	var aP, aQ, aR, aS, aT, aU, t, V, W, d, X, Y, u, Z, aV, aW int32
	var p, aX, aa, ab, ac, aY, aZ, q, v, ad, a0, a1, a2, i, a3, a4 int32
	var a5, a6, a7, a8, a9, w, ae, af, e, ag, ah, ai, aj, ak, al, ba int32
	var bb, bc, r, x, am, bd, be, bf, j, bg, bh, bi, bj, bk, bl, bm int32
	var y, an, ao, f, ap, aq, ar, as, at, bn, au, av, g int32
	_, _, _, _ = aG, aT, a8, bl
	aw = m.G0
	b = aw - 48
	m.G0 = b
	if l3 == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = ax + l2
f:
	k = 0
	D = Fn4243(m, l1, l2, k, l3, 20440544, k, 2, k, k, b+40)
	a = m.M
	if D == k {
		g = k
		goto a
	}
	A = D
	B = z
m:
	if B != 0 {
		goto n
	}
	P = 6
o:
	Q = l0 + 20
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = az&-7 | P
	n = 0
	R = 16904152
	aA = m.G0
	l = aA - 16
	m.G0 = l
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	S = *(*int32)(unsafe.Add(a, uint32(aC+3840)))
	if S != 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4115(m, aD, 16924017)
	a = m.M
	c = n
q:
	m.G0 = l + 16
	if c == 0 {
		g = n
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16926731
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	T = b + 32
	aJ = 0
	aK = m.G0
	o = aK - 16
	m.G0 = o
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == aJ {
		goto r
	}
	h = Fn2165(m, c, 16947666)
	a = m.M
	if h != 0 {
		goto s
	}
	d = 0
b:
	m.G0 = o + 16
	if d == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto g
	}
	Fn2143(m, d)
	a = m.M
g:
	u = -72
	Z = 0
t:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	p = Fn2165(m, l0, aW)
	a = m.M
	if p == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aa = int32(1) << (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	ab = 16
	ac = b + ab
	aY = 0
	aZ = m.G0
	q = aZ - ab
	m.G0 = q
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == aY {
		goto u
	}
	i = Fn2165(m, c, 16898264)
	a = m.M
	if i != 0 {
		goto v
	}
	e = 0
c:
	m.G0 = q + 16
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto h
	}
	Fn2143(m, p)
	a = m.M
h:
	if e == 0 {
		goto e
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
	Fn2143(m, e)
	a = m.M
i:
	ak = int32(int64(aa) | int64(Z))
	al = u + 8
	if al != 0 {
		u = al
		Z = ak
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = 0
	bc = m.G0
	r = bc - 16
	m.G0 = r
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == bb {
		goto w
	}
	j = Fn2165(m, c, 16804945)
	a = m.M
	if j != 0 {
		goto x
	}
	f = 0
d:
	m.G0 = r + 16
	if f == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto j
	}
	Fn2143(m, f)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto k
	}
	Fn2143(m, c)
	a = m.M
k:
	at = l0 + 20
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bn | 1
	g = 20199788
a:
	m.G0 = b + 48
	return g
l:
	if l1 == 0 {
		z = l2
		goto f
	}
	if 3 <= uint32(l2) {
		z = l2
		goto f
	}
	A = l1
	B = l2
	goto m
n:
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if E != 0 {
		goto y
	}
	H = 1
z:
	I = 0
	ay = *(*int32)(unsafe.Add(a, uint32(A+4)))
	J = Fn2162(m, ay)
	a = m.M
	if J < I {
		g = I
		goto a
	}
	K = H
	L = J
A:
	if L != 0 {
		goto B
	}
	N = 0
C:
	if K != 0 {
		goto D
	}
	O = 0
E:
	P = N | O
	goto o
y:
	F = 0
	C = Fn2162(m, E)
	a = m.M
	if C < F {
		g = F
		goto a
	}
	G = 1
	if B == G {
		K = C
		L = G
		goto A
	}
	H = C
	goto z
B:
	N = 4
	goto C
D:
	O = 2
	goto E
p:
	aE = Fn1868(m, S, R, l+12)
	a = m.M
	if aE != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
	aG = Fn4102(m, aF, 16858220, l)
	a = m.M
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c = aH
	goto q
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		g = n
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		g = n
		goto a
	}
	Fn2143(m, c)
	a = m.M
	g = n
	goto a
r:
	U = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if U == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if aL != 0 {
		d = 0
		goto b
	}
G:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4114(m, s, aN, 16921545)
	a = m.M
	d = aM
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	aO = Fn2183(m, h)
	a = m.M
	if aO != 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = Fn4107(m, s, aS, 16928891, o)
	a = m.M
	t = aR
I:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		d = t
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		d = t
		goto b
	}
	Fn2143(m, h)
	a = m.M
	d = t
	goto b
H:
	aU = Fn867(m, s, h, 16839524, T)
	a = m.M
	t = aU
	goto I
u:
	ad = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if ad == 0 {
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if a0 != 0 {
		e = 0
		goto c
	}
J:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4114(m, v, a2, 16921545)
	a = m.M
	e = a1
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ac
	a3 = Fn2183(m, i)
	a = m.M
	if a3 != 0 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = Fn4107(m, v, a7, 16928891, q)
	a = m.M
	w = a6
L:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		e = w
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		e = w
		goto c
	}
	Fn2143(m, i)
	a = m.M
	e = w
	goto c
K:
	a9 = Fn867(m, v, i, 16985787, ac)
	a = m.M
	w = a9
	goto L
w:
	am = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if am == 0 {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if bd != 0 {
		f = 0
		goto d
	}
M:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4114(m, x, bf, 16921545)
	a = m.M
	f = be
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	bg = Fn2183(m, j)
	a = m.M
	if bg != 0 {
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = Fn4107(m, x, bk, 16928891, r)
	a = m.M
	y = bj
O:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		f = y
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		f = y
		goto d
	}
	Fn2143(m, j)
	a = m.M
	f = y
	goto d
N:
	bm = Fn867(m, x, j, 16899179, b)
	a = m.M
	y = bm
	goto O
}
func Fn5996(m *base.Module, l0 int32) int32 {
	a := m.M
	var aT, d, w, G, aU, aV, x, aW, L, j, e, aX, N, O, aY, y int32
	var H, aZ, a0, z, a1, P, k, f, a2, Q, R, a3, A, I, a4, a5 int32
	var B, a6, S, l, g, a7, T, U, a8, C, J, a9, ba, D, bb, V int32
	var n, h, bc, W, X, bd, E, K, be, bf, F, bg, Y, o, i, bh int32
	var Z, aa, p, bi, ab, ac, b, ad, q, bj, ae, af, ag, ah, ai, aj int32
	var r, bk, ak, al, am, an, ao, ap, s, bl, aq, ar, as, at, au, av int32
	var t, bm, aw, ax, ay, az, aA, aB, u, bn, aC, aD, aE, aF, aG, aH int32
	var v, bo, aI, aJ, aK, aL, aM, bp, bq, aN, br, aO, aP, aQ, bs, aR int32
	var aS, c int32
	aT = 0
	d = -1
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	G = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	if G == aT {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110]))) = aV + -1
	j = G
n:
	Fn2196(m, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j+8))) = float64(3.141592653589793)
	e = j
u:
	aX = Fn4653(m, l0, 16899025, e)
	a = m.M
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	if aX < 0 {
		c = d
		goto a
	}
	aY = 0
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	H = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	if H == aY {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110]))) = a0 + -1
	k = H
o:
	Fn2196(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = float64(2.718281828459045)
	f = k
w:
	a2 = Fn4653(m, l0, 16938083, f)
	a = m.M
	if f == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	if a2 < 0 {
		c = d
		goto a
	}
	a3 = 0
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	I = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	if I == a3 {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110]))) = a5 + -1
	l = I
p:
	Fn2196(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = float64(6.283185307179586)
	g = l
y:
	a7 = Fn4653(m, l0, 16786988, g)
	a = m.M
	if g == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	if a7 < 0 {
		c = d
		goto a
	}
	a8 = 0
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	J = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
	if J == a8 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110]))) = ba + -1
	n = J
q:
	Fn2196(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = math.Float64frombits(uint64(0x7ff0000000000000))
	h = n
A:
	bc = Fn4653(m, l0, 16907006, h)
	a = m.M
	if h == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto e
	}
	Fn2143(m, h)
	a = m.M
e:
	if bc < 0 {
		c = d
		goto a
	}
	bd = 0
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	K = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108])))
	if K == bd {
		goto B
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108]))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110]))) = bf + -1
	o = K
r:
	Fn2196(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = math.Float64frombits(uint64(0x7ff8000000000000))
	i = o
C:
	bh = Fn4653(m, l0, 16891508, i)
	a = m.M
	if i == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto f
	}
	Fn2143(m, i)
	a = m.M
f:
	if bh < 0 {
		c = d
		goto a
	}
	p = Fn3051(m, 16871147)
	a = m.M
	if p != 0 {
		goto D
	}
	b = 0
E:
	if b == 0 {
		c = d
		goto a
	}
	ad = 16962787
	q = Fn2165(m, b, ad)
	a = m.M
	bj = Fn4653(m, l0, ad, q)
	a = m.M
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	Fn2143(m, q)
	a = m.M
g:
	if -1 < bj {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		c = -1
		goto a
	}
	ah = -1
	ai = ag + ah
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		c = ah
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return -1
a:
	return c
t:
	x = Fn2371(m, 16)
	a = m.M
	if x == 0 {
		aW = Fn4136(m)
		a = m.M
		e = aW
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20184012
	L = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < L {
		j = x
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = L + 1
	j = x
	goto n
v:
	z = Fn2371(m, 16)
	a = m.M
	if z == 0 {
		a1 = Fn4136(m)
		a = m.M
		f = a1
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20184012
	P = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < P {
		k = z
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = P + 1
	k = z
	goto o
x:
	B = Fn2371(m, 16)
	a = m.M
	if B == 0 {
		a6 = Fn4136(m)
		a = m.M
		g = a6
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20184012
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < S {
		l = B
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = S + 1
	l = B
	goto p
z:
	D = Fn2371(m, 16)
	a = m.M
	if D == 0 {
		bb = Fn4136(m)
		a = m.M
		h = bb
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20184012
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < V {
		n = D
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = V + 1
	n = D
	goto q
B:
	F = Fn2371(m, 16)
	a = m.M
	if F == 0 {
		bg = Fn4136(m)
		a = m.M
		i = bg
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20184012
	Y = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < Y {
		o = F
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = Y + 1
	o = F
	goto r
D:
	bi = Fn4395(m, p)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto s
	}
	Fn2143(m, p)
	a = m.M
s:
	b = bi
	goto E
F:
	aj = 16896145
	r = Fn2165(m, b, aj)
	a = m.M
	bk = Fn4653(m, l0, aj, r)
	a = m.M
	if r == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto h
	}
	Fn2143(m, r)
	a = m.M
h:
	if -1 < bk {
		goto G
	}
	am = -1
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		c = am
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		c = am
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return -1
G:
	ap = 16956175
	s = Fn2165(m, b, ap)
	a = m.M
	bl = Fn4653(m, l0, ap, s)
	a = m.M
	if s == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto i
	}
	Fn2143(m, s)
	a = m.M
i:
	if -1 < bl {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		c = -1
		goto a
	}
	at = -1
	au = as + at
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		c = at
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return -1
H:
	av = 16788985
	t = Fn2165(m, b, av)
	a = m.M
	bm = Fn4653(m, l0, av, t)
	a = m.M
	if t == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto j
	}
	Fn2143(m, t)
	a = m.M
j:
	if -1 < bm {
		goto I
	}
	ay = -1
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		c = ay
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		c = ay
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return -1
I:
	aB = 16893286
	u = Fn2165(m, b, aB)
	a = m.M
	bn = Fn4653(m, l0, aB, u)
	a = m.M
	if u == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto k
	}
	Fn2143(m, u)
	a = m.M
k:
	if -1 < bn {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		c = -1
		goto a
	}
	aF = -1
	aG = aE + aF
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		c = aF
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return -1
J:
	aH = 16892504
	v = Fn2165(m, b, aH)
	a = m.M
	bo = Fn4653(m, l0, aH, v)
	a = m.M
	if v == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto l
	}
	Fn2143(m, v)
	a = m.M
l:
	if -1 < bo {
		goto K
	}
	aK = -1
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aL {
		c = aK
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	if aM != 0 {
		c = aK
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return -1
K:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(bq+3848)))
	if aN != 0 {
		goto L
	}
	Fn4733(m, 16798323, 16782772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bs = Fn4653(m, l0, 16872282, b)
	a = m.M
	if b == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto m
	}
	Fn2143(m, b)
	a = m.M
m:
	c = bs >> 31
	goto a
N:
	if -1 < br {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		c = -1
		goto a
	}
	aP = -1
	aQ = aO + aP
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	if aQ != 0 {
		c = aP
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return -1
L:
	br = Fn580(m, aN, 16871161, b)
	a = m.M
	goto N
}
func Fn6008(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var J, af, ag, aD, aE, K, L, N, O int64
	var ah, aF, q, r, aG, aH, aI, aJ, e, aK, s, t, aL, aM, aN, aO float64
	var b, ai, aj, ak, al, u, v, P, c, aP, am, Q, aQ, w, x, aR float64
	var aS, aT, aU, f, y, R, an, ao, ap, aV, aq, S, aW, z, A, aX float64
	var aY, aZ, a0, g, a1, B, C, a2, a3, a4, a5, h, D, T, d, a6 float64
	var ar, U, a7, E, F, a8, a9, ba, bb, i, G, V, as, at, au, bc float64
	var av, W, X, Y float64
	var bd, j, Z, be, bf, k, aa, bg, aw, ax, ay, H, az, aA, aB, I int32
	var aC, bh, bi, l, ab, bj, bk, n, ac, bl, bm, o, ad, bn, bo, p int32
	var ae, bp, bq int32
	J = base.I64_reinterpret_f64(l2)
	ah = base.F64_abs(l1)
	af = base.I64_reinterpret_f64(l1)
	if 18437736874454810623 < uint64(af<<1) {
		goto t
	}
	if uint64(J<<1) <= 18437736874454810623 {
		goto u
	}
t:
	if base.F64_ne(ah, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto i
	}
	ag = J & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(ag+-1))&base.B2i32(9214364837600034815 < uint64(ag+-4503599627370496)) != 0 {
		goto i
	}
	bd = m.G0
	j = bd - 16
	m.G0 = j
	Z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(Z) {
		goto v
	}
	if uint32(Z) < 1044816030 {
		e = float64(1)
		goto a
	}
	aF = Fn12560(m, l2, float64(0))
	a = m.M
	e = aF
a:
	m.G0 = j + 16
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), e)
	bf = m.G0
	k = bf - 16
	m.G0 = k
	aa = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(aa) {
		goto w
	}
	if uint32(aa) < 1045430272 {
		b = l2
		goto b
	}
	aK = Fn12563(m, l2, float64(0), 0)
	a = m.M
	b = aK
b:
	m.G0 = k + 16
	if base.F64_gt(l1, float64(0)) == 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), b)
j:
	if base.F64_ne(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	if base.F64_ne(l1, l1) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 18
	return
u:
	if base.F64_gt(ah, float64(708.3964185322641)) == 0 {
		goto y
	}
	u = base.F64_sub(l1, base.F64_copysign(float64(1), l1))
	v = base.F64_copysign(float64(0.5), u)
	P = base.F64_abs(u)
	K = base.I64_reinterpret_f64(P)
	if 4649454526309335039 < uint64(K) {
		goto z
	}
	c = Fn12577(m, P)
	a = m.M
	if 4607182418800017407 < uint64(K) {
		goto A
	}
	if uint64(K) < 4490088828488384512 {
		am = u
		goto l
	}
	Q = base.F64_mul(v, base.F64_sub(base.F64_add(c, c), base.F64_div(base.F64_mul(c, c), base.F64_add(c, float64(1)))))
m:
	bi = m.G0
	l = bi - 16
	m.G0 = l
	ab = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ab) {
		goto B
	}
	if uint32(ab) < 1045430272 {
		f = l2
		goto c
	}
	aQ = Fn12563(m, l2, float64(0), 0)
	a = m.M
	f = aQ
c:
	m.G0 = l + 16
	y = base.F64_abs(u)
	L = base.I64_reinterpret_f64(y)
	if 4604418530035630079 < uint64(L) {
		goto C
	}
	if uint64(L) < 4490088828488384512 {
		aq = float64(1)
		goto n
	}
	R = Fn12577(m, y)
	a = m.M
	an = float64(1)
	ao = base.F64_add(R, an)
	S = base.F64_add(base.F64_div(base.F64_mul(R, R), base.F64_add(ao, ao)), an)
o:
	bk = m.G0
	n = bk - 16
	m.G0 = n
	ac = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ac) {
		goto D
	}
	if uint32(ac) < 1044816030 {
		g = float64(1)
		goto d
	}
	aW = Fn12560(m, l2, float64(0))
	a = m.M
	g = aW
d:
	m.G0 = n + 16
	X = base.F64_mul(base.F64_mul(S, g), float64(2.718281828459045))
	Y = base.F64_mul(base.F64_mul(Q, f), float64(2.718281828459045))
E:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
	if base.F64_eq(base.F64_abs(X), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto F
	}
	if base.F64_ne(base.F64_abs(Y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto G
	}
F:
	*(*int32)(unsafe.Add(a, _consts[36])) = 68
	return
i:
	if 18437736874454810623 < uint64(af<<1) {
		goto H
	}
	ai = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto I
	}
	if base.F64_eq(ai, float64(1)) != 0 {
		goto J
	}
	aw = 1
K:
	H = aw
g:
	if 18437736874454810623 < uint64(J<<1) {
		goto L
	}
	ak = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto M
	}
	if base.F64_eq(ak, float64(1)) != 0 {
		goto N
	}
	az = 1
O:
	I = az
h:
	aC = H*112 + 17579552 + I<<4
	aD = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto j
v:
	if !(uint32(Z) < 2146435072) {
		e = base.F64_sub(l2, l2)
		goto a
	}
	be = Fn12562(m, l2, j)
	a = m.M
	q = *(*float64)(unsafe.Add(a, uint32(j)+8))
	r = *(*float64)(unsafe.Add(a, uint32(j)))
	switch be & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	aG = Fn12560(m, r, q)
	a = m.M
	e = aG
	goto a
R:
	aJ = Fn12563(m, r, q, 1)
	a = m.M
	e = aJ
	goto a
Q:
	aI = Fn12560(m, r, q)
	a = m.M
	e = base.F64_neg(aI)
	goto a
P:
	aH = Fn12563(m, r, q, 1)
	a = m.M
	e = base.F64_neg(aH)
	goto a
w:
	if !(uint32(aa) < 2146435072) {
		b = base.F64_sub(l2, l2)
		goto b
	}
	bg = Fn12562(m, l2, k)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(k)+8))
	t = *(*float64)(unsafe.Add(a, uint32(k)))
	switch bg & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	aL = Fn12563(m, t, s, 1)
	a = m.M
	b = aL
	goto b
U:
	aO = Fn12560(m, t, s)
	a = m.M
	b = base.F64_neg(aO)
	goto b
T:
	aN = Fn12563(m, t, s, 1)
	a = m.M
	b = base.F64_neg(aN)
	goto b
S:
	aM = Fn12560(m, t, s)
	a = m.M
	b = aM
	goto b
x:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), base.F64_neg(b))
	goto j
H:
	if base.F64_eq(l1, l1) != 0 {
		goto V
	}
	H = 6
	goto g
I:
	if base.F64_eq(ai, float64(1)) != 0 {
		goto W
	}
	ax = 2
X:
	H = ax
	goto g
J:
	aw = 4
	goto K
W:
	ax = 3
	goto X
V:
	aj = float64(1)
	if base.F64_eq(base.F64_copysign(aj, l1), aj) != 0 {
		goto Y
	}
	ay = 0
Z:
	H = ay
	goto g
Y:
	ay = 5
	goto Z
L:
	if base.F64_eq(l2, l2) != 0 {
		goto aa
	}
	I = 6
	goto h
M:
	if base.F64_eq(ak, float64(1)) != 0 {
		goto ab
	}
	aA = 2
ac:
	I = aA
	goto h
N:
	az = 4
	goto O
ab:
	aA = 3
	goto ac
aa:
	al = float64(1)
	if base.F64_eq(base.F64_copysign(al, l2), al) != 0 {
		goto ad
	}
	aB = 0
ae:
	I = aB
	goto h
ad:
	aB = 5
	goto ae
k:
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = bh
	return
y:
	bm = m.G0
	o = bm - 16
	m.G0 = o
	ad = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ad) {
		goto af
	}
	if uint32(ad) < 1045430272 {
		h = l2
		goto e
	}
	a1 = Fn12563(m, l2, float64(0), 0)
	a = m.M
	h = a1
e:
	m.G0 = o + 16
	D = base.F64_copysign(float64(0.5), l1)
	T = base.F64_abs(l1)
	N = base.I64_reinterpret_f64(T)
	if 4649454526309335039 < uint64(N) {
		goto ag
	}
	d = Fn12577(m, T)
	a = m.M
	if 4607182418800017407 < uint64(N) {
		goto ah
	}
	if uint64(N) < 4490088828488384512 {
		ar = l1
		goto p
	}
	U = base.F64_mul(D, base.F64_sub(base.F64_add(d, d), base.F64_div(base.F64_mul(d, d), base.F64_add(d, float64(1)))))
q:
	bo = m.G0
	p = bo - 16
	m.G0 = p
	ae = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>32)) & 2147483647
	if 1072243195 < uint32(ae) {
		goto ai
	}
	if uint32(ae) < 1044816030 {
		i = float64(1)
		goto f
	}
	a7 = Fn12560(m, l2, float64(0))
	a = m.M
	i = a7
f:
	m.G0 = p + 16
	G = base.F64_abs(l1)
	O = base.I64_reinterpret_f64(G)
	if 4604418530035630079 < uint64(O) {
		goto aj
	}
	if uint64(O) < 4490088828488384512 {
		av = float64(1)
		goto r
	}
	V = Fn12577(m, G)
	a = m.M
	as = float64(1)
	at = base.F64_add(V, as)
	W = base.F64_add(base.F64_div(base.F64_mul(V, V), base.F64_add(at, at)), as)
s:
	X = base.F64_mul(i, W)
	Y = base.F64_mul(h, U)
	goto E
l:
	Q = am
	goto m
z:
	aP = Fn12565(m, P)
	a = m.M
	am = base.F64_mul(base.F64_add(v, v), aP)
	goto l
A:
	Q = base.F64_mul(v, base.F64_add(c, base.F64_div(c, base.F64_add(c, float64(1)))))
	goto m
B:
	if !(uint32(ab) < 2146435072) {
		f = base.F64_sub(l2, l2)
		goto c
	}
	bj = Fn12562(m, l2, l)
	a = m.M
	w = *(*float64)(unsafe.Add(a, uint32(l)+8))
	x = *(*float64)(unsafe.Add(a, uint32(l)))
	switch bj & 3 {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	}
	aR = Fn12563(m, x, w, 1)
	a = m.M
	f = aR
	goto c
am:
	aU = Fn12560(m, x, w)
	a = m.M
	f = base.F64_neg(aU)
	goto c
al:
	aT = Fn12563(m, x, w, 1)
	a = m.M
	f = base.F64_neg(aT)
	goto c
ak:
	aS = Fn12560(m, x, w)
	a = m.M
	f = aS
	goto c
n:
	S = aq
	goto o
C:
	if !(4649454526309335039 < uint64(L)) {
		ap = Fn12573(m, y)
		a = m.M
		S = base.F64_mul(base.F64_add(ap, base.F64_div(float64(1), ap)), float64(0.5))
		goto o
	}
	aV = Fn12565(m, y)
	a = m.M
	aq = aV
	goto n
D:
	if !(uint32(ac) < 2146435072) {
		g = base.F64_sub(l2, l2)
		goto d
	}
	bl = Fn12562(m, l2, n)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(n)+8))
	A = *(*float64)(unsafe.Add(a, uint32(n)))
	switch bl & 3 {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	}
	aX = Fn12560(m, A, z)
	a = m.M
	g = aX
	goto d
ap:
	a0 = Fn12563(m, A, z, 1)
	a = m.M
	g = a0
	goto d
ao:
	aZ = Fn12560(m, A, z)
	a = m.M
	g = base.F64_neg(aZ)
	goto d
an:
	aY = Fn12563(m, A, z, 1)
	a = m.M
	g = base.F64_neg(aY)
	goto d
af:
	if !(uint32(ad) < 2146435072) {
		h = base.F64_sub(l2, l2)
		goto e
	}
	bn = Fn12562(m, l2, o)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(o)+8))
	C = *(*float64)(unsafe.Add(a, uint32(o)))
	switch bn & 3 {
	default:
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	}
	a2 = Fn12563(m, C, B, 1)
	a = m.M
	h = a2
	goto e
as:
	a5 = Fn12560(m, C, B)
	a = m.M
	h = base.F64_neg(a5)
	goto e
ar:
	a4 = Fn12563(m, C, B, 1)
	a = m.M
	h = base.F64_neg(a4)
	goto e
aq:
	a3 = Fn12560(m, C, B)
	a = m.M
	h = a3
	goto e
p:
	U = ar
	goto q
ag:
	a6 = Fn12565(m, T)
	a = m.M
	ar = base.F64_mul(base.F64_add(D, D), a6)
	goto p
ah:
	U = base.F64_mul(D, base.F64_add(d, base.F64_div(d, base.F64_add(d, float64(1)))))
	goto q
ai:
	if !(uint32(ae) < 2146435072) {
		i = base.F64_sub(l2, l2)
		goto f
	}
	bp = Fn12562(m, l2, p)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(p)+8))
	F = *(*float64)(unsafe.Add(a, uint32(p)))
	switch bp & 3 {
	default:
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	}
	a8 = Fn12560(m, F, E)
	a = m.M
	i = a8
	goto f
av:
	bb = Fn12563(m, F, E, 1)
	a = m.M
	i = bb
	goto f
au:
	ba = Fn12560(m, F, E)
	a = m.M
	i = base.F64_neg(ba)
	goto f
at:
	a9 = Fn12563(m, F, E, 1)
	a = m.M
	i = base.F64_neg(a9)
	goto f
r:
	W = av
	goto s
aj:
	if !(4649454526309335039 < uint64(O)) {
		au = Fn12573(m, G)
		a = m.M
		W = base.F64_mul(base.F64_add(au, base.F64_div(float64(1), au)), float64(0.5))
		goto s
	}
	bc = Fn12565(m, G)
	a = m.M
	av = bc
	goto r
G:
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = bq
	return
}
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, U, b, V, E, n, F, y, f, z, W, u, X, Y, G, Z int32
	var aa, ab, H, ac, I, ad, ae, af, ag, ah, o, J, ai, K, L, v int32
	var g, d, aj, ak, N, h, c, A, p, q, w, al, O, x, P, B int32
	var am, an, ao, ap, aq, Q, R, ar, i, j, e, as, at, au, av, aw int32
	var k, S, ax, T, r, C, l, s, ay int32
	var t int64
	_, _ = ah, ak
	D = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	if l3 == D {
		E = D
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	E = V
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	if l3 != 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if uint32(l2+-1) < 2 {
		y = l1
		goto m
	}
g:
	n = 0
	F = Fn4243(m, l1, l2, n, l3, 20449912, 1, 2, n, n, b+56)
	a = m.M
	if F == n {
		s = n
		goto c
	}
	y = F
m:
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	z = b + 8
	W = m.G0
	u = W - 16
	m.G0 = u
	if f != 0 {
		goto n
	}
	Fn514(m, z)
	a = m.M
	o = 1
d:
	m.G0 = u + 16
	if o != 0 {
		goto o
	}
	s = 0
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ay == 0 {
		goto p
	}
	Fn514(m, b+8)
	a = m.M
p:
	m.G0 = b + 64
	return s
o:
	if E+l2 == 1 {
		L = 0
		goto q
	}
	J = 0
	ai = *(*int32)(unsafe.Add(a, uint32(y+4)))
	K = Fn2162(m, ai)
	a = m.M
	if K < J {
		s = J
		goto c
	}
	L = K
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn2362(m, 1, g)
	a = m.M
	if d == 0 {
		goto r
	}
	if 1 <= g {
		goto s
	}
	e = 0
h:
	if -1 < e {
		goto t
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, at, 16908936)
	a = m.M
	l = as
a:
	Fn2364(m, d)
	a = m.M
	s = l
	goto c
n:
	X = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&16 == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if G&64 != 0 {
		goto v
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, aa, 16810890)
	a = m.M
	o = Z
	goto d
u:
	I = 0
	ad = Fn515(m, f, z, I)
	a = m.M
	if ad != 0 {
		goto w
	}
	o = 131072
	goto d
v:
	if G&32 == 0 {
		goto x
	}
	H = f + 20
y:
	*(*int32)(unsafe.Add(a, uint32(z))) = H
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ac
	o = 1
	goto d
x:
	ab = *(*int32)(unsafe.Add(a, uint32(f+28)))
	H = ab
	goto y
w:
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = Fn4102(m, ag, 17046521, u)
	a = m.M
	o = I
	goto d
s:
	N = 0
	h = N
	c = N
z:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(v+h))))
	if A != 61 {
		goto A
	}
	p = h + 1
	if g <= p {
		e = c
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
	switch q + -10 {
	case 0:
		x = p
		goto e
	case 1, 2:
		goto B
	case 3:
		goto C
	default:
	}
	if q == 61 {
		goto D
	}
B:
	P = h + 2
	if g <= P {
		goto i
	}
	if uint32((q+-48)&255) < 10 {
		goto j
	}
	switch q + -65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
	}
i:
	ap = 61
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(ap)
	i = p
	j = c + 1
b:
	if i < g {
		h = i
		c = j
		goto z
	}
	e = j
	goto h
r:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn1131(m, aj)
	a = m.M
	s = 0
	goto c
D:
	ar = 61
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(ar)
	i = h + 2
	j = c + 1
	goto b
A:
	if L == 0 {
		goto k
	}
	if A != 95 {
		goto k
	}
	aq = 32
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(aq)
	Q = 1
	i = h + Q
	j = c + Q
	goto b
e:
	i = x + base.B2i32(x < g)
	j = c
	goto b
C:
	w = p
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	if al == 10 {
		x = w
		goto e
	}
	O = w + 1
	if g != O {
		w = O
		goto E
	}
	x = g
	goto e
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(v+P))))
	if uint32((B+-48)&255) < 10 {
		goto F
	}
	switch B&255 + -65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto i
	}
F:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[111]))))
	ao = am<<4 | an
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(ao)
	i = h + 3
	j = c + 1
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(A)
	R = 1
	i = h + R
	j = c + R
	goto b
t:
	if d == 0 {
		goto G
	}
	if e == 1 {
		au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		l = au*24 + 20270004
		goto a
	}
G:
	if e == 0 {
		l = 20269984
		goto a
	}
	if !(uint32(e) < 2147483631) {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, aw, 16930143)
		a = m.M
		l = av
		goto a
	}
	k = Fn2371(m, e+17)
	a = m.M
	if k == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20155376
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = S + 1
I:
	Fn2196(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = e
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(k+e+16))) = uint8(ax)
	r = k
J:
	if d == 0 {
		C = r
		goto f
	}
	if e == 0 {
		C = r
		goto f
	}
	base.MemoryCopy(m, r+16, d, e)
	l = r
	goto a
f:
	l = C
	goto a
H:
	T = Fn4136(m)
	a = m.M
	if T != 0 {
		r = T
		goto J
	}
	C = 0
	goto f
}
func Fn6090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, c, ap, u, g, B, l, n, C, i, D, E, F, G, aq, ar int32
	var h, H, I, J, as, K, j, v, at, L, N, o, O, P, p, Q int32
	var R, S, q, au, av, aw, ax, ay, T, az, U, aA, aB, V, aC, aD int32
	var aE, aF, w, x, r, aG, W, e, X, y, Y, Z, aH, aI, aa, ab int32
	var b, ac, aJ, ad, ae, s, aK, af, ag, ah, ai, aj, aL, ak, aM, z int32
	var f, k, t, al, am, aN, aO, an, A, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, d int32
	_, _ = aS, aU
	ao = m.G0
	c = ao - 64
	m.G0 = c
	if l3 == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	u = ap + l2
c:
	g = 0
	B = Fn4243(m, l1, l2, g, l3, 20451196, g, 1, g, g, c+8)
	a = m.M
	if B == g {
		d = g
		goto a
	}
	l = B
	n = u
p:
	if n != 0 {
		goto q
	}
	C = 1
	w = C
	x = C
d:
	if x == 0 {
		goto e
	}
	if w == 0 {
		goto e
	}
	r = 1
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = 4
	e = *(*int32)(unsafe.Add(a, uint32(aG+W)))
	X = 0
	y = *(*int32)(unsafe.Add(a, uint32(e+84)))
	Y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if y&W == X {
		ab = Y
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aH = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	aa = aH + aI
	ab = Y + aa<<2 + (aa+3)&-4 + 4
s:
	b = Fn4220(m, ab, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != X))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
t:
	Fn2196(m, b)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aJ&4 == 0 {
		goto f
	}
	Fn1892(m, b, e)
	a = m.M
f:
	if b != 0 {
		goto u
	}
	ad = 0
	if r != 0 {
		d = ad
		goto a
	}
	Fn514(m, c+20)
	a = m.M
	d = ad
a:
	m.G0 = c + 64
	return d
o:
	if l1 == 0 {
		u = l2
		goto c
	}
	if 2 <= uint32(l2) {
		u = l2
		goto c
	}
	l = l1
	n = l2
	goto p
e:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aW, 17011010)
	a = m.M
	d = aV
	goto a
q:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		E = n
		goto g
	}
	D = n + -1
	if D != 0 {
		E = D
		goto g
	}
	h = 0
h:
	if i == 0 {
		goto i
	}
	if h != 0 {
		goto i
	}
	q = i
v:
	au = *(*int32)(unsafe.Add(a, uint32(q+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if av&16 == 0 {
		goto w
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ax, 16905600)
	a = m.M
	d = aw
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if F == 0 {
		goto x
	}
	G = 0
	aq = Fn2162(m, F)
	a = m.M
	if aq < G {
		d = G
		goto a
	}
	if E == 1 {
		h = 0
		goto h
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l+8)))
	h = ar
	goto h
i:
	H = 0
	I = base.B2i32(h == H)
	J = base.B2i32(i == H)
	if i != 0 {
		w = I
		x = J
		goto d
	}
	if h == 0 {
		w = I
		x = J
		goto d
	}
	as = 0
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	j = Fn3051(m, 16956217)
	a = m.M
	if j != 0 {
		goto y
	}
	S = -1
z:
	if S < 0 {
		d = as
		goto a
	}
	q = h
	goto v
y:
	v = 0
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	if K != 0 {
		goto A
	}
	L = at
B:
	N = 0
	o = Fn3415(m, j, L, 1, N, N)
	a = m.M
	if o != 0 {
		goto C
	}
	p = -1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	Fn2143(m, j)
	a = m.M
j:
	S = p
	goto z
C:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		p = v
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		p = v
		goto b
	}
	Fn2143(m, o)
	a = m.M
	p = v
	goto b
A:
	L = K
	goto B
w:
	ay = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(ay+80)))
	if T != 0 {
		goto D
	}
	U = 0
E:
	if U == 0 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, aB, 16952691)
		a = m.M
		d = aA
		goto a
	}
	V = 0
	aC = Fn515(m, q, c+20, V)
	a = m.M
	if aC == -1 {
		d = V
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 2 <= aD {
		goto F
	}
	r = 0
	goto r
D:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	U = base.B2i32(az != 0)
	goto E
F:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, aF, 16888752)
	a = m.M
	Fn514(m, c+20)
	a = m.M
	d = aE
	goto a
u:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(ae)
	s = b + -8
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if aK == ae {
		goto G
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	z = Fn12726(m, 64, 1)
	a = m.M
	if z == 0 {
		goto k
	}
	f = Fn12726(m, 8, 4)
	a = m.M
	if f == 0 {
		goto l
	}
	k = Fn12721(m, 16)
	a = m.M
	if k == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int64)(unsafe.Add(a, uint32(f))) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(f+16))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(f+8))) = -6534734903820487822
	t = k
J:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = t
	if t != 0 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto m
	}
	Fn2143(m, b)
	a = m.M
m:
	if r != 0 {
		goto L
	}
	Fn514(m, c+20)
	a = m.M
L:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = Fn1131(m, aN)
	a = m.M
	d = aO
	goto a
G:
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s
	aj = b + -4
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | aL&3
	ak = af + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	goto H
k:
	t = 0
	goto J
l:
	Fn12724(m, z)
	a = m.M
	goto k
I:
	Fn12724(m, f)
	a = m.M
	goto l
K:
	if r != 0 {
		d = b
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an < 2049 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, A)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = Fn8152(m, aP, aQ, aR)
	a = m.M
	if A != 0 {
		goto N
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn514(m, c+20)
	a = m.M
	d = b
	goto a
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = Fn8152(m, t, aT, an)
	a = m.M
	goto n
N:
	Fn4780(m, A)
	a = m.M
	goto n
}
func Fn7530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, c, ap, aq, ar, B, C, as, at, D, au, av, aw, ax, ay, az int32
	var E, F, G, H, aA, r, s, t, u, I, aB, J, d, k, aC, l int32
	var K, L, N, O, v, aD, aE, P, n, Q, h, e, w, R, S, i int32
	var T, aF, U, aG, aH, V, W, X, aI, Y, g, Z, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, o, aR, aa, ab, ac, ad, aS, x, y, ae, aT, p int32
	var af, ag, aU, ah, j, ai, aV, aj, aW, ak, aX, aY, f, al, aZ, a0 int32
	var a1, a2, a3, q, am, z, a4, a5, a6, a7, A, an, b int32
	_, _, _, _ = az, aG, aN, a3
	ao = m.G0
	c = ao - 48
	m.G0 = c
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if ap == 0 {
		goto p
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ar, 16926888)
	a = m.M
	b = aq
a:
	m.G0 = c + 48
	return b
p:
	B = 4
	C = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if as&B == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 3 < at {
		goto r
	}
q:
	D = 12
	au = *(*int32)(unsafe.Add(a, uint32(C+D)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+D)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	az = Fn4102(m, ay, 16852287, c)
	a = m.M
	b = ax
	goto a
r:
	E = 0
	F = 2
	if l1 == E {
		goto s
	}
	G = 4
	H = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if aA&G != 0 {
		goto t
	}
s:
	Fn4146(m, 16962061, 557)
	a = m.M
	d = 0
d:
	if d == 0 {
		b = E
		goto a
	}
	k = 0
	aC = Fn7513(m, l0, d, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < aC {
		goto u
	}
	if 1073741823 < l {
		b = k
		goto a
	}
	K = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		b = k
		goto a
	}
	Fn2143(m, d)
	a = m.M
	b = k
	goto a
t:
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if F < r {
		goto v
	}
	s = r
w:
	t = 0
	if t < s {
		goto x
	}
	u = t
y:
	if H != 20217248 {
		goto e
	}
	if u != r {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		J = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	d = l1
	goto d
v:
	s = F
	goto w
x:
	u = s
	goto y
f:
	d = J
	goto d
e:
	aB = Fn2574(m, l1+16, u-t)
	a = m.M
	J = aB
	goto f
u:
	if 1073741823 < l {
		goto g
	}
	L = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto g
	}
	Fn2143(m, d)
	a = m.M
g:
	N = 0
	O = 16
	v = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	aD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if aE&O == N {
		Y = N
		goto h
	}
	P = 0
	n = Fn3061(m, v, P, P, 1)
	a = m.M
	if n != 0 {
		goto z
	}
	b = 0
	goto a
A:
	Fn2364(m, n)
	a = m.M
	b = Q
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Y
	g = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aJ&1 != 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = Fn4102(m, aM, 16852236, c+16)
	a = m.M
	b = aL
	goto a
z:
	Q = 0
	h = *(*int32)(unsafe.Add(a, uint32(v+8)))
	e = h + 1
	if e < Q {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(w)>>1)) <= uint32(e) {
		goto C
	}
	i = h + 2
j:
	if 1073741823 < uint32(i) {
		goto i
	}
	T = l0 + 8
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	U = Fn2363(m, aF, i<<2)
	a = m.M
	if U != 0 {
		goto D
	}
	aG = Fn4136(m)
	a = m.M
E:
	V = -1
F:
	W = V
G:
	if W < 0 {
		goto A
	}
	X = h << 2
	if X == 0 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryCopy(m, aI, n, X)
H:
	Fn2364(m, n)
	a = m.M
	Y = h
	goto h
i:
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, aH, 16930318)
	a = m.M
	goto E
C:
	if uint32(e) < uint32(w) {
		V = 0
		goto F
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(w), float64(1.125)), base.F64_convert_i32_u(e)) != 0 {
		goto I
	}
	R = 3
	if uint32(e) < 9 {
		goto J
	}
	S = 6
K:
	i = int32(uint32(e)>>(uint(R)%32)) + e + S
	goto j
I:
	i = h + 2
	goto j
J:
	S = R
	goto K
D:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = i
	W = 0
	goto G
B:
	if g != 0 {
		goto L
	}
	Fn4146(m, 16961948, 714)
	a = m.M
k:
	ah = -1
M:
	j = ah
l:
	if j != -1 {
		goto N
	}
	ai = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if aj == ai {
		ak = ai
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = aW
O:
	if ak == 0 {
		goto m
	}
	b = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = j
	f = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if f == 20199788 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if aZ&32 != 0 {
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = Fn4102(m, a2, 16856139, c+32)
	a = m.M
	b = a1
	goto a
m:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, aY, 16909933)
	a = m.M
	b = aX
	goto a
N:
	if -1 < j {
		goto P
	}
	goto m
L:
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&1 == 0 {
		aQ = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, aQ, 16952475)
		a = m.M
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(o)) {
		aR = *(*int32)(unsafe.Add(a, uint32(g+12)))
		j = aR * (1 - o&3)
		goto l
	}
	aa = 3
	ab = int32(uint32(o) >> (uint(aa) % 32))
	ac = o & aa
	ad = ab<<2 + g
	aS = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	x = aS
	y = ad + 4
	ae = ab + -1
R:
	if 3 < uint32(x) {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	p = aT | x<<30
	af = ae + -1
	if 0 < af {
		x = p
		y = y + -4
		ae = af
		goto R
	}
	if p < 0 {
		goto S
	}
	j = p * (1 - ac)
	goto l
c:
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, aU, 16803312)
	a = m.M
	goto k
S:
	if uint32(ac) < 2 {
		goto c
	}
	ag = -2147483648
	if p == ag {
		ah = ag
		goto M
	}
	goto c
b:
	b = 20199788
	goto a
Q:
	q = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if q == 0 {
		goto T
	}
	am = 0
	if q == am {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if f == 0 {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if a4&536870912 != 0 {
		goto V
	}
U:
	if z == 20194384 {
		goto W
	}
	a5 = Fn2626(m, z, 20194384)
	a = m.M
	if a5 == 0 {
		goto n
	}
W:
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, a6, 16792923)
	a = m.M
	A = -1
o:
	if 0 <= A {
		goto b
	}
	b = am
	goto a
T:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = f
	goto b
V:
	a7 = Fn1824(m, q, f, 1, 0)
	a = m.M
	A = a7
	goto o
n:
	Fn4146(m, 16961811, 4369)
	a = m.M
	A = -1
	goto o
}
func Fn7571(m *base.Module, l0 int32) int32 {
	a := m.M
	var aG, b, F, w, G, d, aH, aI, k, l, aJ, aK, H, I, x, j int32
	var J, K, L, N, O, y, P, aL, Q, aM, c, e, R, n, S, T int32
	var z, U, V, W, aN, aO, aP, o, p, aQ, aR, X, Y, A, h, Z int32
	var aa, q, ab, ac, r, aS, aT, B, ad, ae, af, ag, ah, ai, C, aj int32
	var aU, ak, aV, al, g, am, an, s, aW, ao, ap, aq, ar, as, aX, at int32
	var aY, i, au, t, u, av, aw, ax, ay, D, az, v, aA, aB, E, aC int32
	var aD, aE, f, aF int32
	aG = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aG != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = 8
	w = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	G = *(*int32)(unsafe.Add(a, uint32(w+F)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != 0 {
		goto n
	}
	if b != 0 {
		goto o
	}
	c = 20310604
c:
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
	if G < 1 {
		f = c
		goto a
	}
	if b < 1 {
		f = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if b == 1 {
		U = 0
		goto p
	}
	R = 0
	n = c + 20
q:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
r:
	*(*int32)(unsafe.Add(a, uint32(n+-4))) = e
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	z = R + 2
	if b&2147483646 != z {
		R = z
		n = n + 8
		goto q
	}
	if b&1 == 0 {
		f = c
		goto a
	}
	U = z
p:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c+16+U<<2))) = e
	f = c
a:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF <= 1073741823 {
		goto u
	}
	return f
e:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	goto e
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN == 1 {
		goto v
	}
	if b != 0 {
		goto w
	}
	g = 20310604
f:
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = g
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = g
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		i = g
		goto d
	}
	Fn2143(m, d)
	a = m.M
	i = g
d:
	au = 0
	if b+-1 < au {
		goto b
	}
	t = b << 2
	u = au
x:
	av = *(*int32)(unsafe.Add(a, uint32(W+-4+t)))
	if av != G+-1 {
		goto y
	}
	aw = u + -1
	if b+aw < 1 {
		goto b
	}
	t = t + -4
	u = aw
	goto x
o:
	if !(-1 < b) {
		Fn4146(m, 16962061, 40)
		a = m.M
		c = 0
		goto c
	}
	if 20 < uint32(b) {
		goto z
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	k = aI + b<<3
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	if l == aH {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = aK + -1
	Fn2196(m, l)
	a = m.M
	x = l
A:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	j = x
B:
	J = b << 2
	if J == 0 {
		goto C
	}
	base.MemoryFill(m, j+16, int32(0), J)
C:
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	y = j + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = y
	P = j + -4
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | aL&3
	Q = K + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = y
	c = j
	goto c
h:
	c = 0
	goto c
D:
	I = Fn4136(m)
	a = m.M
	if I != 0 {
		j = I
		goto B
	}
	goto h
g:
	H = Fn4221(m, 20217248, b)
	a = m.M
	if H != 0 {
		x = H
		goto A
	}
	goto h
z:
	if 536870907 < uint32(b) {
		goto D
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	s = d + -8
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if aW != 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+3836)))
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	as = d + -4
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | aX&3
	at = ao + 3824
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aY + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = s
E:
	i = d
	goto d
w:
	if -1 < b {
		goto F
	}
	Fn4146(m, 16962061, 40)
	a = m.M
i:
	al = 0
G:
	g = al
	goto f
j:
	Z = 0
	aa = b
	q = Z
	ab = Z
H:
	ac = 1
	r = *(*int32)(unsafe.Add(a, uint32(d+16+q)))
	if ab&ac != 0 {
		B = ac
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+85))))
	B = int32(uint32(aT&64) >> 6)
I:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
J:
	*(*int32)(unsafe.Add(a, uint32(h+q+16))) = r
	ae = aa + -1
	if ae != 0 {
		aa = ae
		q = q + 4
		ab = B
		goto H
	}
	if B == 0 {
		al = h
		goto G
	}
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	C = h + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = C
	aj = h + -4
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | aU&3
	ak = af + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = C
	g = h
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	h = A
	goto j
F:
	if 20 < uint32(b) {
		goto K
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	o = aP + b<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	if p == aO {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114]))) = aR + -1
	Fn2196(m, p)
	a = m.M
	A = p
	goto k
L:
	Y = Fn4136(m)
	a = m.M
	if Y != 0 {
		h = Y
		goto j
	}
	goto i
l:
	X = Fn4221(m, 20217248, b)
	a = m.M
	if X != 0 {
		A = X
		goto k
	}
	goto i
K:
	if 536870907 < uint32(b) {
		goto L
	}
	goto l
y:
	if b <= b+u+-1 {
		f = i
		goto a
	}
	ax = 1
	ay = av + ax
	D = *(*int32)(unsafe.Add(a, uint32(w+ay<<2+16)))
	az = ax - u
	v = t
M:
	*(*int32)(unsafe.Add(a, uint32(W+-4+v))) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1
N:
	aB = i + v + 12
	E = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = D
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto m
	}
	Fn2143(m, E)
	a = m.M
m:
	aE = az + -1
	if aE != 0 {
		az = aE
		v = v + 4
		goto M
	}
	f = i
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
	return f
}
func Fn7588(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, B, d, g, C, D, E, F, G, H, I, J, K, u, aA, j int32
	var L, aB, N, v, k, O, P, w, aC, e, Q, x, R, S, aD, aE int32
	var T, U, b, V, aF, l, aG, c, W, X, Y, Z, aa, ab, ac, n int32
	var aH, ad, ae, af, ag, ah, aI, ai, aJ, h, aj, aK, o, p, aL, aM int32
	var ak, al, am, y, an, ao, f, aN, aO, aP, aQ, ap, aq, ar, as, z int32
	var at, aR, au, aS, q, av, i, A, r, s, aw, ax, ay, az int32
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
	t = l0 + 20
	B = l0 + 24
b:
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g == 0 {
		j = d
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
n:
	E = Fn2161(m, g, d, 2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto h
	}
	Fn2143(m, g)
	a = m.M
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
	Fn2143(m, d)
	a = m.M
i:
	J = 0
	if E != 0 {
		goto o
	}
	K = 2
p:
	if E == -1 {
		goto q
	}
	u = K
r:
	if u == 0 {
		goto g
	}
	if u != 2 {
		i = J
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = aA
l:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		N = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = aB
s:
	v = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if k == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto d
	}
	Fn2143(m, k)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	e = *(*int32)(unsafe.Add(a, uint32(aC+44)))
	Q = 0
	x = *(*int32)(unsafe.Add(a, uint32(e+84)))
	R = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if x&4 == Q {
		U = R
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aD = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(S+12)))
	T = aD + aE
	U = R + T<<2 + (T+3)&-4 + 4
t:
	b = Fn4220(m, U, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != Q))<<3)
	a = m.M
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
u:
	Fn2196(m, b)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aF&4 == 0 {
		goto j
	}
	Fn1892(m, b, e)
	a = m.M
j:
	if b != 0 {
		goto v
	}
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	s = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = A
	if s == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto f
	}
	Fn2143(m, s)
	a = m.M
f:
	if r == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto b
	}
	Fn2143(m, r)
	a = m.M
	goto b
a:
	return i
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+12))) = w
	n = b + -8
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if aH == 0 {
		goto y
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn571(m, aG)
	a = m.M
	if c == l {
		i = l
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != 20199788 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		A = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	A = c
	goto e
o:
	K = J
	goto p
q:
	u = 1
	goto r
z:
	Y = Fn861(m, W, c)
	a = m.M
	if Y != 0 {
		A = Y
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		i = l
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		i = l
		goto a
	}
	Fn2143(m, c)
	a = m.M
	return 0
A:
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
B:
	aK = 0
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	if p == aK {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = aM + -1
	Fn2196(m, p)
	a = m.M
	f = p
D:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = b
	*(*int32)(unsafe.Add(a, uint32(f+16))) = h
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+85))))
	if aO&64 != 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+85))))
	if aQ&64 == 0 {
		q = f
		goto c
	}
E:
	ap = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+3836)))
	ar = aq + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	z = f + -8
	*(*int32)(unsafe.Add(a, uint32(as))) = z
	at = f + -4
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as | aR&3
	au = ap + 3824
	aS = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = z
	av = f
F:
	i = av
	goto a
y:
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = n
	ah = b + -4
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aI&3
	ai = ad + 3824
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = n
	goto A
c:
	av = q
	goto F
C:
	ak = Fn4221(m, 20217248, 2)
	a = m.M
	if ak != 0 {
		f = ak
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto k
	}
	Fn2143(m, h)
	a = m.M
k:
	y = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		q = y
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		q = y
		goto c
	}
	Fn2143(m, b)
	a = m.M
	q = y
	goto c
}
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, bB, b, af, bC, y, bD, Q, bE, ag, ah, R, ai, aj, bF, S int32
	var bG, ak, bH, bI, bJ, bK, T, bL, al, am, bM, bN, bO, z, an, bP int32
	var bQ, bR, bS, bT, A, ao, ap, U, bU, V, bV, bW, bX, bY, n, bZ int32
	var B, aq, ar, e, f, b0, b1, as, b2, b3, b4, b5, b6, b7, at, au int32
	var W, av, aw, ax, X, Y, b8, b9, ay, az, o, aA, ca, cb, cc, aB int32
	var g, aC, aD, cd, C, h, aE, ce, Z, aF, aG, cf, cg, ch, ci, aH int32
	var cj, ck, cl, p, aI, aJ, q, aK, cm, aL, cn, aM, aN, co, aO, D int32
	var aP, aQ, cp, cq, aR, cr, E, i, aS, cs, aa, aT, aU, ct, cu, cv int32
	var cw, aV, cx, cy, cz, r, aW, aX, s, aY, cA, aZ, cB, a0, a1, cC int32
	var a2, F, a3, a4, G, ab, a5, cD, H, j, a6, cE, ac, a7, a8, cF int32
	var cG, cH, cI, a9, cJ, cK, cL, t, ba, bb, u, bc, cM, bd, cN, be int32
	var bf, cO, bg, I, bh, bi, cP, cQ, bj, J, K, cR, cS, bk, L, bl int32
	var cT, N, k, bm, cU, ad, bn, bo, cV, cW, cX, cY, bp, cZ, c0, c1 int32
	var v, bq, br, l, bs, c2, bt, c3, bu, bv, c4, bw, O, bx, by, c5 int32
	var c6, ae, c7, w, P, c8, d, bz, bA, c int32
	_, _, _, _, _, _ = bK, bT, cl, cz, cL, c1
	x = 0
	bB = m.G0
	b = bB - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	af = 20490988
	bC = m.G0
	y = bC - 16
	m.G0 = y
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if bD&2 == x {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if Q == 0 {
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	if bE == af {
		T = Q
		goto t
	}
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if ah < 2 {
		goto s
	}
	R = ag + 20
	ai = ah + -1
D:
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aj+85))))
	if bF&2 == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(aj+448)))
	if S == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S+44)))
	if bG == af {
		T = S
		goto t
	}
u:
	ak = ai + -1
	if ak != 0 {
		R = R + 4
		ai = ak
		goto D
	}
s:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = Fn4102(m, bJ, 16924376, y)
	a = m.M
	T = bI
t:
	m.G0 = y + 16
	bL = *(*int32)(unsafe.Add(a, uint32(T+12)))
	al = *(*int32)(unsafe.Add(a, uint32(bL+48)))
	if l0 == al {
		goto E
	}
	if l2 == 0 {
		goto k
	}
	am = 148
	bM = *(*int32)(unsafe.Add(a, uint32(l0+am)))
	bN = *(*int32)(unsafe.Add(a, uint32(al+am)))
	if bM == bN {
		goto v
	}
k:
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	ap = 0
	U = 4
	bU = m.G0
	V = bU - ao
	m.G0 = V
	bV = *(*int32)(unsafe.Add(a, uint32(l1+U)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if bW&U != 0 {
		goto F
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, bY, 16925457)
	a = m.M
	o = bX
c:
	m.G0 = V + 16
	if o == 0 {
		c = ap
		goto a
	}
	aA = 4
	ca = *(*int32)(unsafe.Add(a, uint32(l1+aA)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+87))))
	if cb&aA != 0 {
		goto G
	}
	Fn4146(m, 16962061, 96)
	a = m.M
	aB = -1
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB != 2 {
		goto I
	}
	aC = 0
	if g == 20199788 {
		bj = aC
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	cd = m.G0
	C = cd - 16
	m.G0 = C
	h = Fn506(m, g)
	a = m.M
	if h != 0 {
		goto J
	}
	q = -1
l:
	m.G0 = C + 16
	if q != -1 {
		J = q
		K = aC
		goto m
	}
	aK = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(cm+88)))
	if aL == aK {
		aM = aK
		goto K
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = cn
K:
	if aM == 0 {
		goto d
	}
	aN = 0
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = co + 88
	D = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	if D == aN {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto d
	}
	Fn2143(m, D)
	a = m.M
d:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, cq, 17013156)
	a = m.M
	c = cp
a:
	m.G0 = b + 32
	return c
v:
	bO = m.G0
	z = bO - 16
	m.G0 = z
	an = 1
	if l2 == 0 {
		A = an
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bP == 20191392 {
		goto L
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	A = 0
n:
	m.G0 = z + 16
	if A != 0 {
		goto k
	}
	c = 0
	goto a
E:
	if l2 == 0 {
		goto k
	}
	goto v
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if bQ == 0 {
		A = an
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 16937669
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = Fn4102(m, bS, 16806929, z)
	a = m.M
	A = bR
	goto n
F:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bZ = Fn4244(m, 16937669, n, 2, U)
	a = m.M
	if bZ == 0 {
		o = 0
		goto c
	}
	B = 1
	if n < B {
		o = B
		goto c
	}
	aq = n & 3
	if uint32(n) < 4 {
		av = 0
		aw = b
		goto M
	}
	ar = 0
	e = l1 + 28
	f = b
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	as = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(f+as)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	at = 16
	au = f + at
	W = ar + as
	if n&2147483644 != W {
		ar = W
		e = e + at
		f = au
		goto N
	}
	if aq == 0 {
		o = B
		goto c
	}
	av = W
	aw = au
M:
	ax = aq
	X = av<<2 + l1 + 16
	Y = aw
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	ay = 4
	az = ax + -1
	if az != 0 {
		ax = az
		X = X + ay
		Y = Y + ay
		goto O
	}
	o = B
	goto c
G:
	cc = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = cc
	goto H
m:
	if J < -1 {
		goto P
	}
	if -1 < K {
		goto Q
	}
P:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, cS, 17013234)
	a = m.M
	c = cR
	goto a
w:
	J = -1
	K = bj
	goto m
I:
	if g != 20199788 {
		goto R
	}
	G = 0
x:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == 20199788 {
		bj = G
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	cD = m.G0
	H = cD - 16
	m.G0 = H
	j = Fn506(m, ab)
	a = m.M
	if j != 0 {
		goto S
	}
	u = -1
o:
	m.G0 = H + 16
	if u != -1 {
		J = u
		K = G
		goto m
	}
	bc = 0
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*int32)(unsafe.Add(a, uint32(cM+88)))
	if bd == bc {
		be = bc
		goto T
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	be = cN
T:
	if be == 0 {
		goto e
	}
	bf = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = cO + 88
	I = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf
	if I == bf {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto e
	}
	Fn2143(m, I)
	a = m.M
e:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, cQ, 17013156)
	a = m.M
	c = cP
	goto a
J:
	aE = Fn1655(m, h)
	a = m.M
	if aE != -1 {
		p = aE
		goto y
	}
	ce = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if aF == ce {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if aG == 0 {
		goto f
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	ch = Fn4117(m, aG, cg)
	a = m.M
	if ch == cf {
		goto f
	}
	Fn4108(m, Z)
	a = m.M
	if aD != 0 {
		goto U
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ci&3 == 2 {
		goto V
	}
	aH = 2147483647
W:
	p = aH
y:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		q = p
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		q = p
		goto l
	}
	Fn2143(m, h)
	a = m.M
	q = p
	goto l
f:
	p = -1
	goto y
U:
	cj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	cl = Fn4107(m, Z, aD, 16872193, C)
	a = m.M
	goto f
V:
	aH = -2147483648
	goto W
R:
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	cr = m.G0
	E = cr - 16
	m.G0 = E
	i = Fn506(m, g)
	a = m.M
	if i != 0 {
		goto X
	}
	s = -1
p:
	m.G0 = E + 16
	if s != -1 {
		G = s
		goto x
	}
	aY = 0
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(cA+88)))
	if aZ == aY {
		a0 = aY
		goto Y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = cB
Y:
	if a0 == 0 {
		goto g
	}
	a1 = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = cC + 88
	F = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	if F == a1 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto g
	}
	Fn2143(m, F)
	a = m.M
g:
	G = -1
	goto x
X:
	aS = Fn1655(m, i)
	a = m.M
	if aS != -1 {
		r = aS
		goto z
	}
	cs = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if aT == cs {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	if aU == 0 {
		goto h
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[11]))
	cv = Fn4117(m, aU, cu)
	a = m.M
	if cv == ct {
		goto h
	}
	Fn4108(m, aa)
	a = m.M
	if aR != 0 {
		goto Z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if cw&3 == 2 {
		goto aa
	}
	aV = 2147483647
ab:
	r = aV
z:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		s = r
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		s = r
		goto p
	}
	Fn2143(m, i)
	a = m.M
	s = r
	goto p
h:
	r = -1
	goto z
Z:
	cx = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	cz = Fn4107(m, aa, aR, 16872193, E)
	a = m.M
	goto h
aa:
	aV = -2147483648
	goto ab
S:
	a6 = Fn1655(m, j)
	a = m.M
	if a6 != -1 {
		t = a6
		goto A
	}
	cE = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if a7 == cE {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if a8 == 0 {
		goto i
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[11]))
	cH = Fn4117(m, a8, cG)
	a = m.M
	if cH == cF {
		goto i
	}
	Fn4108(m, ac)
	a = m.M
	if a5 != 0 {
		goto ac
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cI&3 == 2 {
		goto ad
	}
	a9 = 2147483647
ae:
	t = a9
A:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		u = t
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		u = t
		goto o
	}
	Fn2143(m, j)
	a = m.M
	u = t
	goto o
i:
	t = -1
	goto A
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cK
	cL = Fn4107(m, ac, a5, 16872193, H)
	a = m.M
	goto i
ad:
	a9 = -2147483648
	goto ae
Q:
	bk = 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == 0 {
		ae = bk
		goto q
	}
	if L == 20199788 {
		ae = bk
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, _consts[11]))
	cT = m.G0
	N = cT - 16
	m.G0 = N
	k = Fn506(m, L)
	a = m.M
	if k != 0 {
		goto af
	}
	l = -1
r:
	m.G0 = N + 16
	if l != -1 {
		goto ag
	}
	bs = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*int32)(unsafe.Add(a, uint32(c2+88)))
	if bt == bs {
		bu = bs
		goto ah
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	bu = c3
ah:
	if bu == 0 {
		goto b
	}
	bv = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = c4 + 88
	O = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv
	if O == bv {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto b
	}
	Fn2143(m, O)
	a = m.M
b:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, c6, 17016034)
	a = m.M
	c = c5
	goto a
q:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = Fn570(m, c7)
	a = m.M
	if w == 0 {
		c = ap
		goto a
	}
	P = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	d = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, l0, P)
	a = m.M
	if d != 0 {
		goto ai
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		c = P
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		c = P
		goto a
	}
	Fn2143(m, w)
	a = m.M
	c = P
	goto a
ag:
	if 0 < l {
		ae = l
		goto q
	}
	goto b
af:
	bm = Fn1655(m, k)
	a = m.M
	if bm != -1 {
		v = bm
		goto B
	}
	cU = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if bn == cU {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if bo == 0 {
		goto j
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[11]))
	cX = Fn4117(m, bo, cW)
	a = m.M
	if cX == cV {
		goto j
	}
	Fn4108(m, ad)
	a = m.M
	if bl != 0 {
		goto aj
	}
	cY = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if cY&3 == 2 {
		goto ak
	}
	bp = 2147483647
al:
	v = bp
B:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		l = v
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		l = v
		goto r
	}
	Fn2143(m, k)
	a = m.M
	l = v
	goto r
j:
	v = -1
	goto B
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c0
	c1 = Fn4107(m, ad, bl, 16872193, N)
	a = m.M
	goto j
ak:
	bp = -2147483648
	goto al
ai:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+16))) = J
	*(*int32)(unsafe.Add(a, uint32(d+12))) = K
	*(*int32)(unsafe.Add(a, uint32(d+8))) = w
	c = d
	goto a
}
func Fn7691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, C, aF, p, J, j, K, L, aG, aH, N, q, r, aI, aJ, O int32
	var c, P, Q, R, aK, S, T, U, V, W, D, X, aL, Y, aM, l int32
	var aN, aO, s, g, k, Z, aa, ab, aP, ac, e, t, ad, aQ, aR, aS int32
	var E, aT, d, ae, af, ag, aU, ah, ai, aj, u, v, ak, n, h, aV int32
	var aW, aX, al, aY, aZ, w, a0, b, am, an, ao, F, ap, aq, ar, as int32
	var i, x, at, G, au, a1, y, av, a2, a3, a4, a5, o, z, aw, H int32
	var I, ax, ay, az, aA, a6, A, a7, a8, a9, ba, bb, bc, aB, B, aC int32
	var aD, f int32
	_ = bb
	aE = m.G0
	C = aE - 48
	m.G0 = C
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aF != 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		f = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	f = p
a:
	m.G0 = C + 48
	return f
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 10 < j {
		goto e
	}
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	aG = *(*int32)(unsafe.Add(a, uint32(L+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&K == 0 {
		goto e
	}
	s = L
	g = 0
	k = C
o:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	aa = 1
	ab = l0 + 8
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aP < aa {
		y = aa
		goto f
	}
	ac = 0
	e = 1
	t = l0 + 24
q:
	ad = *(*int32)(unsafe.Add(a, uint32(t+-4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if ad < aQ {
		goto r
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, aS, 16874696)
	a = m.M
	o = aR
	z = e
g:
	if g != 0 {
		B = o
		goto h
	}
	if z < 1 {
		f = o
		goto a
	}
	aw = z
	H = k
s:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	if ay != 0 {
		goto i
	}
	Fn2143(m, I)
	a = m.M
i:
	az = aw + -1
	if az != 0 {
		aw = az
		H = H + 4
		goto s
	}
	f = o
	goto a
e:
	if -1 < j {
		goto t
	}
	Fn4146(m, 16961758, 265)
	a = m.M
	l = 0
j:
	if l == 0 {
		f = 0
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(l+12)))
	s = aN
	g = l
	k = aO
	goto o
t:
	N = 0
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	if r == N {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96]))) = aJ + -1
	Fn2196(m, r)
	a = m.M
	c = r
v:
	if j != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
x:
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	D = c + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = D
	X = c + -4
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aL&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = j
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	Y = T + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = D
	l = c
	goto j
k:
	l = S
	goto j
u:
	O = Fn4219(m, 20188816)
	a = m.M
	if O == 0 {
		S = N
		goto k
	}
	c = O
	goto v
w:
	P = Fn2362(m, j, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = P
	if P != 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	Fn2143(m, c)
	a = m.M
l:
	aK = Fn4136(m)
	a = m.M
	S = aK
	goto k
h:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		f = B
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		f = B
		goto a
	}
	Fn2143(m, g)
	a = m.M
	f = B
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = y
	aA = 20269984
	a6 = m.G0
	A = a6 - 16
	m.G0 = A
	a7 = *(*int32)(unsafe.Add(a, _consts[115]))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&8 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = Fn4102(m, ba, 16978185, A)
	a = m.M
	aB = a9
A:
	m.G0 = A + 16
	B = aB
	goto h
f:
	av = 16
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&av == 0 {
		goto y
	}
	a5 = Fn3162(m, 20276568, k, y)
	a = m.M
	o = a5
	z = y
	goto g
B:
	y = G
	goto f
r:
	E = 20199788
	aT = m.G0
	d = aT - 64
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ae == E {
		goto C
	}
	af = l1 + ad<<3
	ag = af + 40
	aU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if -1 < aU {
		goto D
	}
C:
	ah = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < ah {
		b = E
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = ah + 1
	b = E
b:
	m.G0 = d + 64
	if b == 0 {
		o = 0
		z = e
		goto g
	}
	if b != 20199788 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < am {
		i = e
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, _consts[116])) = an
	if an != 0 {
		i = e
		goto c
	}
	ar = e
	as = 20199788
F:
	Fn2143(m, as)
	a = m.M
	i = ar
c:
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if x == 0 {
		G = i
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
H:
	*(*int32)(unsafe.Add(a, uint32(k+i<<2))) = x
	G = i + 1
G:
	au = ac + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if au < a1 {
		ac = au
		e = G
		t = t + 8
		goto q
	}
	goto B
D:
	ai = Fn7644(m, ae, d+60, d+56, d+52, d+8)
	a = m.M
	if ai == 0 {
		b = 0
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(af+44)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aj < u {
		goto I
	}
	v = u
J:
	ak = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ak < u {
		goto K
	}
	n = u
L:
	h = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aV == 0 {
		goto M
	}
	if n != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aW != 20155376 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if v != aX {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		w = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	w = h
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a0 == 0 {
		b = w
		goto b
	}
	Fn514(m, d+8)
	a = m.M
	b = w
	goto b
I:
	v = aj
	goto J
K:
	n = ak
	goto L
d:
	aZ = Fn739(m, ai+n, v-n)
	a = m.M
	w = aZ
	goto m
M:
	aY = Fn3180(m, h, n, v)
	a = m.M
	b = aY
	goto b
E:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 1
N:
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = b
	F = e + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		i = F
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		i = F
		goto c
	}
	ar = F
	as = b
	goto F
z:
	bc = Fn764(m, aA, g)
	a = m.M
	aB = bc
	goto A
}
func Fn8206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, v, w, x, f, e, ae, y, af, z, A, B, C, D, E int32
	var F, ag, G, j, H, ah, g, h, k, I, J, l, K, L, n, N int32
	var O, P, Q, R, o, S, T int32
	var i, c, U, ai, aj, V, p, W, q, ak, X, d, Y, r, Z, aa int64
	var s, t, ab, ac, u int64
	ad = m.G0
	b = ad - 32
	m.G0 = b
	i = base.I64_extend_i32_u(l2)
	c = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(c^-1) < uint64(i) {
		T = 3
	} else {
		v = 128
		U = c & 127
		w = base.I32_wrap_i64(U)
		if U == 0 {
			x = v
		} else {
			x = w
		}
		if c != 0 {
			f = x
		} else {
			f = w
		}
		e = v - f
		if uint32(e) < uint32(l2) {
			if f != 0 {
				ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
				ak = *(*int64)(unsafe.Add(a, uint32(l0)))
				*(*int64)(unsafe.Add(a, uint32(b))) = ak
				g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				if e == 0 {
				} else {
					base.MemoryCopy(m, g+f, l1, e)
				}
				X = *(*int64)(unsafe.Add(a, uint32(b)))
				*(*int64)(unsafe.Add(a, uint32(l0))) = X
				d = c + base.I64_extend_i32_u(e)
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
				h = *(*int32)(unsafe.Add(a, uint32(b)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
				k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				Y = d & 127
				I = base.I32_wrap_i64(Y)
				if Y == 0 {
					J = 128
				} else {
					J = I
				}
				if d != 0 {
					l = J
				} else {
					l = I
				}
				if l == 0 {
				} else {
					K = 0
					r = d - base.I64_extend_i32_u(l)
					Fn8202(m, k, h, K, K, r+128, int64(uint64(r&(-129-r))>>63), g)
					a = m.M
				}
				L = l1 + e
				n = l2 - e
				Z = base.I64_extend_i32_u(n)
				aa = Z & 127
				if aa == 0 {
					N = 128
				} else {
					N = base.I32_wrap_i64(aa)
				}
				O = n - N
				P = O & -128
				Q = n - P
				R = int32(uint32(O) >> 7)
				if R == 0 {
				} else {
					o = L
					s = -129 - d
					t = d + 128
					ab = base.I64_extend_i32_u(R)
					for {
						S = 0
						Fn8202(m, k, h, S, S, t, int64(uint64(d&s)>>63), o)
						a = m.M
						ac = ab + -1
						if ac != 0 {
							o = o + 128
							s = s + -128
							t = t + 128
							ab = ac
							continue
						}
						break
						break
					}
				}
				if Q == 0 {
				} else {
					base.MemoryCopy(m, g, L+P, Q)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
				*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_wrap_i64(X)
				u = d + Z
			} else {
				V = i & 127
				if V == 0 {
					z = 128
				} else {
					z = base.I32_wrap_i64(V)
				}
				A = l2 - z
				B = A & -128
				C = l2 - B
				D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				ag = *(*int32)(unsafe.Add(a, uint32(l0)))
				G = int32(uint32(A) >> 7)
				if G == 0 {
				} else {
					j = l1
					p = -129 - c
					W = 0
					for {
						H = 0
						q = W + 128
						Fn8202(m, F, E, H, H, q+c, int64(uint64(c&p)>>63), j)
						a = m.M
						if base.I64_extend_i32_u(G)<<7 != q {
							j = j + 128
							p = p + -128
							W = q
							continue
						}
						break
						break
					}
				}
				if C == 0 {
				} else {
					base.MemoryCopy(m, D, l1+B, C)
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
				*(*int32)(unsafe.Add(a, uint32(l0))) = ag
				u = c + i
			}
		} else {
			ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
			ai = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
			y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, y+f, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
			af = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
			aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0))) = aj
			u = c + i
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
		T = 0
	}
	m.G0 = b + 32
	return T
}
func Fn8748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, b, U, aF, V, aG, aH, E, y, z, aI, q, F, W, X, aJ int32
	var Y, Z, G, H, aK, aL, aM, aN, aO, I, aP, aQ, aR, aS, J, K int32
	var aT, aU, aa, aV, aW, aX, r, aY, L, s, aZ, a0, ab, c, k, a1 int32
	var d, ac, a2, a3, N, t, a4, a5, ad, e, l, a6, f, ae, a7, a8 int32
	var a9, ba, A, O, bb, bc, B, bd, af, u, P, be, Q, v, bf, bg int32
	var ag, g, n, bh, h, ah, bi, bj, R, w, bk, bl, ai, i, o, bm int32
	var j, aj, bn, bo, bp, bq, C, S, br, bs, D, bt, ak, x, T, al int32
	var bu, p int32
	var bv, bw, bx, by, am, an, ao, ap, aq, bz, bA, bB, bC, bD, ar, as int64
	var at, bE, bF, au, av, aw, ax, bG, bH, bI, bJ, bK, ay, az, aA, bL int64
	var bM, aB, aC int64
	var aD float64
	aE = m.G0
	b = aE - 128
	m.G0 = b
	Fn8841(m, b+56, l2)
	a = m.M
	U = 1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF != U {
		goto k
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	al = U
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 128
	return
m:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = m.G0
	p = bu - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(p))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 127
	aC = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aC)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aC)%64) | base.I64_extend_i32_u(p)
	Fn8589(m, 16780435, p+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	am = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	switch l1 & 255 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4646))<<32 | base.I64_extend_i32_u(b+24)
	aG = Fn8793(m, b+100, 19619176, 16780778, b+112)
	a = m.M
	if aG != 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH != E {
		I = E
		goto h
	}
	y = b + 100
	z = 1
	aI = m.G0
	q = aI - 16
	m.G0 = q
	F = z + E
	if uint32(z) <= uint32(F) {
		goto r
	}
	W = 0
	Fn8629(m, W, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 0
	goto l
q:
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if be != 1 {
		goto s
	}
	Q = b + 48
	v = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	bf = base.I32_rem_u_s(v, int32(100))
	if bf == 0 {
		goto t
	}
	ag = v & 3
u:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	n = base.B2i32(ag == 0)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	switch bh + -1 {
	case 0:
		h = g
		goto a
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	default:
	}
	h = n + g + 334
a:
	av = base.I64_extend_i32_u(v)
	if v != 0 {
		goto F
	}
	ax = 0
G:
	bG = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	aB = (av*365+base.I64_extend_i32_u(h+-1)&65535+ax)*86400 + -62167219200 - bG + bH*3600 + bI*60 + bJ
H:
	aD = float64(1000)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = 0
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	S = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
	if S == bq {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110]))) = bs + -1
	x = S
i:
	Fn2196(m, x)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x+8))) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(aB), aD), base.F64_div(base.F64_convert_i32_u(bp), aD))
	T = x
J:
	if T == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	goto e
p:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aY != 1 {
		goto K
	}
	L = b + 48
	s = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	aZ = base.I32_rem_u_s(s, int32(100))
	if aZ == 0 {
		goto L
	}
	ab = s & 3
M:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	k = base.B2i32(ab == 0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	switch a1 + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	default:
	}
	d = k + c + 334
b:
	ao = base.I64_extend_i32_u(s)
	if s != 0 {
		goto X
	}
	aq = 0
Y:
	bz = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	au = (ao*365+base.I64_extend_i32_u(d+-1)&65535+aq)*86400 + -62167219200 - bz + bA*3600 + bB*60 + bC
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ba = 0
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	O = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	if O == ba {
		goto aa
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110]))) = bc + -1
	u = O
j:
	Fn2196(m, u)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(u+8))) = base.F64_add(base.F64_div(base.F64_convert_i32_u(a9), float64(1e+06)), base.F64_convert_i64_s(au))
	P = u
ab:
	if P == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	goto e
h:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aQ = 84
	*(*uint8)(unsafe.Add(a, uint32(aP+I))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(b+8)
	aR = Fn8793(m, b+100, 19619176, 16780778, b+112)
	a = m.M
	if aR != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if -1 < K {
		goto ac
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, aU, 16908986)
	a = m.M
	r = aT
f:
	if r == 0 {
		goto o
	}
	if aS != 0 {
		Fn12725(m, J)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto e
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = aO
	goto h
r:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Y = 8
	Z = X << 1
	if uint32(F) < uint32(Z) {
		goto ae
	}
	G = F
af:
	if uint32(G) < uint32(Y) {
		goto ag
	}
	H = G
ah:
	Fn8631(m, q+4, X, aJ, H, z, z)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aK != 1 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8629(m, aL, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	G = Z
	goto af
ag:
	H = Y
	goto ah
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = H
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aN
	m.G0 = q + 16
	goto ad
ac:
	if J != 0 {
		aa = 0
		aV = Fn3049(m, J, K, 1, aa, aa)
		a = m.M
		r = aV
		goto f
	}
	if K == 0 {
		r = 20276568
		goto f
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, aX, 16909038)
	a = m.M
	r = aW
	goto f
K:
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	N = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	a4 = base.I32_rem_u_s(t, int32(100))
	if a4 == 0 {
		goto aj
	}
	ad = t & 3
ak:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	l = base.B2i32(ad == 0)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	switch a6 + -1 {
	case 0:
		f = e
		goto c
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	case 7:
		goto ar
	case 8:
		goto as
	case 9:
		goto at
	case 10:
		goto au
	default:
	}
	f = l + e + 334
c:
	ar = base.I64_extend_i32_u(t)
	if t != 0 {
		goto av
	}
	at = 0
aw:
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	au = bD*3600 + ((ar*365+base.I64_extend_i32_u(f+-1)&65535+at)*86400 + -62167219200) + bE*60 + bF
	goto Z
L:
	a0 = base.I32_rem_u_s(s, int32(400))
	ab = a0
	goto M
W:
	d = k + c + 304
	goto b
V:
	d = k + c + 273
	goto b
U:
	d = k + c + 243
	goto b
T:
	d = k + c + 212
	goto b
S:
	d = k + c + 181
	goto b
R:
	d = k + c + 151
	goto b
Q:
	d = k + c + 120
	goto b
P:
	d = k + c + 90
	goto b
O:
	d = k + c + 59
	goto b
N:
	d = c + 31
	goto b
X:
	ap = ao + -1
	ac = base.I32_wrap_i64(ap) & 65535
	a2 = base.I32_div_u_s(ac, int32(100))
	a3 = base.I32_div_u_s(ac, int32(400))
	aq = int64(uint64(ap)>>2) - base.I64_extend_i32_u(a2) + base.I64_extend_i32_u(a3) + 1
	goto Y
aj:
	a5 = base.I32_rem_u_s(t, int32(400))
	ad = a5
	goto ak
au:
	f = l + e + 304
	goto c
at:
	f = l + e + 273
	goto c
as:
	f = l + e + 243
	goto c
ar:
	f = l + e + 212
	goto c
aq:
	f = l + e + 181
	goto c
ap:
	f = l + e + 151
	goto c
ao:
	f = l + e + 120
	goto c
an:
	f = l + e + 90
	goto c
am:
	f = l + e + 59
	goto c
al:
	f = e + 31
	goto c
av:
	as = ar + -1
	ae = base.I32_wrap_i64(as) & 65535
	a7 = base.I32_div_u_s(ae, int32(100))
	a8 = base.I32_div_u_s(ae, int32(400))
	at = int64(uint64(as)>>2) - base.I64_extend_i32_u(a7) + base.I64_extend_i32_u(a8) + 1
	goto aw
aa:
	B = Fn2371(m, 16)
	a = m.M
	if B == 0 {
		bd = Fn4136(m)
		a = m.M
		P = bd
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20184012
	af = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < af {
		u = B
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = af + 1
	u = B
	goto j
s:
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	R = b + 48
	w = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bk = base.I32_rem_u_s(w, int32(100))
	if bk == 0 {
		goto ax
	}
	ai = w & 3
ay:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	o = base.B2i32(ai == 0)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	switch bm + -1 {
	case 0:
		j = i
		goto d
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto aD
	case 6:
		goto aE
	case 7:
		goto aF
	case 8:
		goto aG
	case 9:
		goto aH
	case 10:
		goto aI
	default:
	}
	j = o + i + 334
d:
	ay = base.I64_extend_i32_u(w)
	if w != 0 {
		goto aJ
	}
	aA = 0
aK:
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	aB = bK*3600 + ((ay*365+base.I64_extend_i32_u(j+-1)&65535+aA)*86400 + -62167219200) + bL*60 + bM
	goto H
t:
	bg = base.I32_rem_u_s(v, int32(400))
	ag = bg
	goto u
E:
	h = n + g + 304
	goto a
D:
	h = n + g + 273
	goto a
C:
	h = n + g + 243
	goto a
B:
	h = n + g + 212
	goto a
A:
	h = n + g + 181
	goto a
z:
	h = n + g + 151
	goto a
y:
	h = n + g + 120
	goto a
x:
	h = n + g + 90
	goto a
w:
	h = n + g + 59
	goto a
v:
	h = g + 31
	goto a
F:
	aw = av + -1
	ah = base.I32_wrap_i64(aw) & 65535
	bi = base.I32_div_u_s(ah, int32(100))
	bj = base.I32_div_u_s(ah, int32(400))
	ax = int64(uint64(aw)>>2) - base.I64_extend_i32_u(bi) + base.I64_extend_i32_u(bj) + 1
	goto G
ax:
	bl = base.I32_rem_u_s(w, int32(400))
	ai = bl
	goto ay
aI:
	j = o + i + 304
	goto d
aH:
	j = o + i + 273
	goto d
aG:
	j = o + i + 243
	goto d
aF:
	j = o + i + 212
	goto d
aE:
	j = o + i + 181
	goto d
aD:
	j = o + i + 151
	goto d
aC:
	j = o + i + 120
	goto d
aB:
	j = o + i + 90
	goto d
aA:
	j = o + i + 59
	goto d
az:
	j = i + 31
	goto d
aJ:
	az = ay + -1
	aj = base.I32_wrap_i64(az) & 65535
	bn = base.I32_div_u_s(aj, int32(100))
	bo = base.I32_div_u_s(aj, int32(400))
	aA = int64(uint64(az)>>2) - base.I64_extend_i32_u(bn) + base.I64_extend_i32_u(bo) + 1
	goto aK
I:
	D = Fn2371(m, 16)
	a = m.M
	if D == 0 {
		bt = Fn4136(m)
		a = m.M
		T = bt
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20184012
	ak = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < ak {
		x = D
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = ak + 1
	x = D
	goto i
}
func Fn8892(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, s, ae, af, ag, ah, j, t, B, ai, C, D, E, F, G int32
	var H, aj, u, v, I, J, K, ak, al, h, k, am, L, an, N, ao int32
	var ap, O, l, aq, ar, as, at, e, P, Q, au, av, aw, ax, n, R int32
	var ay, S, c, az, aA, aB, o, aC, w, T, U, aD, x, y, aE, aF int32
	var V, aG, aH, aI, i, aJ, f, p, W, aK, aL, aM, aN, z, q, aO int32
	var aP, X, r, Y, Z, aQ, g, aR, aS, aa, aT, aU, aV, A, aW, d int32
	var aX, aY, aZ, a0, a1, a2, ab, ac int64
	_, _ = ai, aT
	ad = m.G0
	b = ad - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	if s <= -1 {
		goto g
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = s + 1
	af = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if af == ae {
		goto h
	}
	ag = 0
	ah = m.G0
	j = ah - 16
	m.G0 = j
	t = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if t == 1 {
		goto i
	}
	B = t
j:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(B)
	if t != 1 {
		goto b
	}
	ai = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(C)
	if C == D {
		goto k
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[120]))
	if F == E {
		goto l
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	aj = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = G
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(G)
	u = E
m:
	v = *(*int32)(unsafe.Add(a, uint32(H+u)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J != 0 {
		goto d
	}
	Fn2143(m, v)
	a = m.M
d:
	K = u + 4
	if F<<2 != K {
		u = K
		goto m
	}
	if aj == 0 {
		goto b
	}
	Fn12724(m, H)
	a = m.M
b:
	m.G0 = j + 16
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	h = al
n:
	if h == -1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	am = base.B2i32(k == h)
	if k == h {
		goto p
	}
	L = k
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = L
	if am == 0 {
		h = k
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	N = Fn2152(m, an)
	a = m.M
	if N != 0 {
		goto r
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ap + 88
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ao
	if l == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, _consts[123]))
	if ar == 2 {
		goto t
	}
	as = 0
	at = m.G0
	e = at - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = as
	Q = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 79
	au = *(*int32)(unsafe.Add(a, _consts[123]))
	if au != 2 {
		goto u
	}
	Fn4272(m, Q)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = P
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if aw == av {
		goto e
	}
	Fn8558(m)
	a = m.M
e:
	m.G0 = e + 16
t:
	ax = *(*int32)(unsafe.Add(a, _consts[124]))
	if aq == ax {
		goto v
	}
	n = b + 40
	R = 0
	ay = m.G0
	S = 48
	c = ay - S
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(R)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(az)
	Fn11410(m, c+36, c+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = a0
	m.G0 = c + S
w:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aN + -1
	if aM != 1 {
		goto x
	}
	z = aL
	q = aK
y:
	if z != 0 {
		goto z
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aP + 88
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	if r == aO {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto a
	}
	Fn2143(m, r)
	a = m.M
a:
	aa = 0
A:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aU + -1
	m.G0 = b + 80
	return aa
B:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8565(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aW = m.G0
	d = aW - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ac)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ac)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G0
	A = aV - 16
	m.G0 = A
	if s != -1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, A+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = ag
	goto j
l:
	ak = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(ak)
	goto b
k:
	Fn10196(m, j+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Fn8562(m, z, aR, aS)
	a = m.M
	goto a
x:
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8589(m, 16780778, g+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f = b + 40
	p = Fn12721(m, 8)
	a = m.M
	if p != 0 {
		goto F
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4642))<<(uint(ab)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<(uint(ab)%64) | base.I64_extend_i32_u(l0+240)
	Fn8586(m, b+20, 17042121, b+32)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto f
	}
	Fn2143(m, w)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if -1 < y {
		goto G
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, aF, 16908986)
	a = m.M
	i = aE
c:
	if i == 0 {
		goto B
	}
	if aD != 0 {
		Fn12725(m, x)
		a = m.M
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aJ + -1
	aa = i
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	aA = Fn8808(m, b+32, 19767397, 24)
	a = m.M
	if aA != 0 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	o = Fn12722(m, 12)
	a = m.M
	if o == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aC
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = a2
	z = o
	q = 19766492
	goto y
p:
	L = h + 1
	goto q
u:
	Fn11405(m, e+4)
	a = m.M
	goto e
G:
	if x != 0 {
		V = 0
		aG = Fn3049(m, x, y, 1, V, V)
		a = m.M
		i = aG
		goto c
	}
	if y == 0 {
		i = 20276568
		goto c
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, aI, 16909038)
	a = m.M
	i = aH
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19766508
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	goto w
E:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8894(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, s, ae, af, ag, ah, j, t, B, ai, C, D, E, F, G int32
	var H, aj, u, v, I, J, K, ak, al, h, k, am, L, an, N, ao int32
	var ap, O, l, aq, ar, as, at, e, P, Q, au, av, aw, ax, n, R int32
	var ay, S, c, az, aA, aB, o, aC, w, T, U, aD, x, y, aE, aF int32
	var V, aG, aH, aI, i, aJ, f, p, W, aK, aL, aM, aN, z, q, aO int32
	var aP, X, r, Y, Z, aQ, g, aR, aS, aa, aT, aU, aV, A, aW, d int32
	var aX, aY, aZ, a0, a1, a2, ab, ac int64
	_, _ = ai, aT
	ad = m.G0
	b = ad - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	if s <= -1 {
		goto g
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = s + 1
	af = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if af == ae {
		goto h
	}
	ag = 0
	ah = m.G0
	j = ah - 16
	m.G0 = j
	t = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if t == 1 {
		goto i
	}
	B = t
j:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(B)
	if t != 1 {
		goto b
	}
	ai = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(C)
	if C == D {
		goto k
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[120]))
	if F == E {
		goto l
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	aj = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = G
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(G)
	u = E
m:
	v = *(*int32)(unsafe.Add(a, uint32(H+u)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J != 0 {
		goto d
	}
	Fn2143(m, v)
	a = m.M
d:
	K = u + 4
	if F<<2 != K {
		u = K
		goto m
	}
	if aj == 0 {
		goto b
	}
	Fn12724(m, H)
	a = m.M
b:
	m.G0 = j + 16
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	h = al
n:
	if h == -1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	am = base.B2i32(k == h)
	if k == h {
		goto p
	}
	L = k
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = L
	if am == 0 {
		h = k
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	N = Fn2152(m, an)
	a = m.M
	if N != 0 {
		goto r
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ap + 88
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ao
	if l == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, _consts[123]))
	if ar == 2 {
		goto t
	}
	as = 0
	at = m.G0
	e = at - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = as
	Q = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 79
	au = *(*int32)(unsafe.Add(a, _consts[123]))
	if au != 2 {
		goto u
	}
	Fn4272(m, Q)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = P
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if aw == av {
		goto e
	}
	Fn8558(m)
	a = m.M
e:
	m.G0 = e + 16
t:
	ax = *(*int32)(unsafe.Add(a, _consts[124]))
	if aq == ax {
		goto v
	}
	n = b + 40
	R = 0
	ay = m.G0
	S = 48
	c = ay - S
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(R)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(az)
	Fn11410(m, c+36, c+47)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = a0
	m.G0 = c + S
w:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aN + -1
	if aM != 1 {
		goto x
	}
	z = aL
	q = aK
y:
	if z != 0 {
		goto z
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aP + 88
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	if r == aO {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto a
	}
	Fn2143(m, r)
	a = m.M
a:
	aa = 0
A:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aU + -1
	m.G0 = b + 80
	return aa
B:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8565(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aW = m.G0
	d = aW - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ac)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ac)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G0
	A = aV - 16
	m.G0 = A
	if s != -1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, A+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = ag
	goto j
l:
	ak = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(ak)
	goto b
k:
	Fn10196(m, j+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Fn8562(m, z, aR, aS)
	a = m.M
	goto a
x:
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8589(m, 16780778, g+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f = b + 40
	p = Fn12721(m, 8)
	a = m.M
	if p != 0 {
		goto F
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4642))<<(uint(ab)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<(uint(ab)%64) | base.I64_extend_i32_u(l0+240)
	Fn8586(m, b+20, 17042121, b+32)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto f
	}
	Fn2143(m, w)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if -1 < y {
		goto G
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, aF, 16908986)
	a = m.M
	i = aE
c:
	if i == 0 {
		goto B
	}
	if aD != 0 {
		Fn12725(m, x)
		a = m.M
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aJ + -1
	aa = i
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	aA = Fn8808(m, b+32, 19767397, 24)
	a = m.M
	if aA != 0 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	o = Fn12722(m, 12)
	a = m.M
	if o == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aC
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = a2
	z = o
	q = 19766492
	goto y
p:
	L = h + 1
	goto q
u:
	Fn11405(m, e+4)
	a = m.M
	goto e
G:
	if x != 0 {
		V = 0
		aG = Fn3049(m, x, y, 1, V, V)
		a = m.M
		i = aG
		goto c
	}
	if y == 0 {
		i = 20276568
		goto c
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, aI, 16909038)
	a = m.M
	i = aH
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19766508
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	goto w
E:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, t, o, aS, d, u, ae, af, aT, ag, ah, v, w, aU, aV, aW int32
	var aX, aY, x, ai, aj, aZ, c, p, b, y, z, ak, A, B, q, al int32
	var k, a0, l, a1, am, a2, e, C, an, ao, a3, ap, aq, D, E, a4 int32
	var a5, a6, a7, a8, a9, F, ar, as, r, ba, s, bb, f, G, at, au int32
	var bc, av, aw, H, I, bd, be, bf, bg, bh, J, bi, bj, bk, bl, n int32
	var bm, ax, bn, g, K, ay, az, bo, aA, aB, L, N, bp, bq, br, bs int32
	var bt, bu, O, P, aC, h, Q, R, bv, bw, bx, aD, aE, by, i, S int32
	var aF, aG, bz, aH, aI, T, U, bA, bB, bC, bD, bE, bF, V, W, X int32
	var bG, aJ, aK, bH, j, Y, aL, aM, bI, aN, aO, Z, aa, bJ, bK, bL int32
	var bM, bN, bO, ab, ac, aP, bP, ad, aQ int32
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR != t {
		x = t
		goto b
	}
	o = 1
	aS = m.G0
	d = aS - 16
	m.G0 = d
	u = o + t
	if uint32(o) <= uint32(u) {
		goto n
	}
	ae = 0
	Fn8629(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = 34
	*(*uint8)(unsafe.Add(a, uint32(aj+x))) = uint8(aZ)
	c = ai
	p = aj
	b = 0
	y = l2
o:
	z = 0
p:
	ak = y + z
	if ak == l2+l3 {
		goto q
	}
	A = z + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[125]))))
	if q == 0 {
		z = A
		goto p
	}
	al = b + A
	k = al + -1
	if uint32(k) <= uint32(b) {
		h = c
		Q = p
		goto c
	}
	if uint32(l3) < uint32(k) {
		goto a
	}
	if b != 0 {
		goto r
	}
s:
	if k == l3 {
		goto t
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(l2+k))))
	if bl <= -65 {
		goto a
	}
t:
	n = k - b
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(n) <= uint32(bm-c) {
		O = c
		P = p
		goto d
	}
	ax = 1
	bn = m.G0
	g = bn - 16
	m.G0 = g
	K = n + c
	if uint32(n) <= uint32(K) {
		goto u
	}
	ay = 0
	Fn8629(m, ay, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = aY
	goto b
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = 8
	ah = af << 1
	if uint32(u) < uint32(ah) {
		goto w
	}
	v = u
x:
	if uint32(v) < uint32(ag) {
		goto y
	}
	w = v
z:
	Fn8631(m, d+4, af, aT, w, o, o)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU != 1 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = ah
	goto x
y:
	w = ag
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aX
	m.G0 = d + 16
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	c = ad
	p = aQ
	b = al
	y = y + A
	goto o
f:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(bG-h) {
		ab = h
		ac = Q
		goto g
	}
	aJ = 2
	aK = 1
	bH = m.G0
	j = bH - 16
	m.G0 = j
	Y = aJ + h
	if uint32(aJ) <= uint32(Y) {
		goto B
	}
	aL = 0
	Fn8629(m, aL, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if q == 34 {
		goto f
	}
	Fn8589(m, 19780656, 81, 19580800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if int32(1)<<(uint(R)%32)&21234753 != 0 {
		goto f
	}
	if R != 25 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(B&15)+uint32(_consts[126]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>4))+uint32(_consts[126]))))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 5 < uint32(bx-h) {
		V = h
		W = Q
		goto i
	}
	aD = 6
	aE = 1
	by = m.G0
	i = by - 16
	m.G0 = i
	S = aD + h
	if uint32(aD) <= uint32(S) {
		goto D
	}
	aF = 0
	Fn8629(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn11154(m, l2, l3, b, k, 19580784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = q + -92
	if uint32(R) <= 25 {
		goto C
	}
	goto h
j:
	Fn11154(m, l2, l3, b, l3, 19580816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(l2+b))))
	if -65 < bk {
		goto s
	}
	goto a
q:
	if l3 == b {
		r = c
		goto k
	}
	if b == 0 {
		goto E
	}
	if uint32(l3) <= uint32(b) {
		goto j
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(l2+b))))
	if a0 < -64 {
		goto j
	}
E:
	l = l3 - b
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(a1-c) {
		F = c
		ar = p
		goto l
	}
	am = 1
	a2 = m.G0
	e = a2 - 16
	m.G0 = e
	C = l + c
	if uint32(l) <= uint32(C) {
		goto F
	}
	an = 0
	Fn8629(m, an, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ba != r {
		J = r
		goto m
	}
	s = 1
	bb = m.G0
	f = bb - 16
	m.G0 = f
	G = s + r
	if uint32(s) <= uint32(G) {
		goto G
	}
	at = 0
	Fn8629(m, at, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l == 0 {
		goto H
	}
	base.MemoryCopy(m, ar+F, l2+b, l)
H:
	as = F + l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	r = as
	goto k
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = a9
	ar = a8
	goto l
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = 8
	aq = ao << 1
	if uint32(C) < uint32(aq) {
		goto J
	}
	D = C
K:
	if uint32(D) < uint32(ap) {
		goto L
	}
	E = D
M:
	Fn8631(m, e+4, ao, a3, E, am, am)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a4 != 1 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8629(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	D = aq
	goto K
L:
	E = ap
	goto M
N:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a7
	m.G0 = e + 16
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = 34
	*(*uint8)(unsafe.Add(a, uint32(bi+J))) = uint8(bj)
	return
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = bh
	goto m
G:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = 8
	aw = au << 1
	if uint32(G) < uint32(aw) {
		goto P
	}
	H = G
Q:
	if uint32(H) < uint32(av) {
		goto R
	}
	I = H
S:
	Fn8631(m, f+4, au, bc, I, s, s)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bd != 1 {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8629(m, be, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	H = aw
	goto Q
R:
	I = av
	goto S
T:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bg
	m.G0 = f + 16
	goto O
d:
	if n == 0 {
		goto U
	}
	base.MemoryCopy(m, P+O, l2+b, n)
U:
	aC = O + n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	h = aC
	Q = P
	goto c
V:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bu
	P = bt
	goto d
u:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = 8
	aB = az << 1
	if uint32(K) < uint32(aB) {
		goto W
	}
	L = K
X:
	if uint32(L) < uint32(aA) {
		goto Y
	}
	N = L
Z:
	Fn8631(m, g+4, az, bo, N, ax, ax)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bp != 1 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8629(m, bq, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	L = aB
	goto X
Y:
	N = aA
	goto Z
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bs
	m.G0 = g + 16
	goto V
i:
	X = W + V
	*(*uint8)(unsafe.Add(a, uint32(X)+5)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(X))) = 808482140
	ad = V + 6
	aQ = W
	goto e
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = bF
	W = bE
	goto i
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = 8
	aI = aG << 1
	if uint32(S) < uint32(aI) {
		goto ac
	}
	T = S
ad:
	if uint32(T) < uint32(aH) {
		goto ae
	}
	U = T
af:
	Fn8631(m, i+4, aG, bz, U, aE, aE)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bA != 1 {
		goto ag
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8629(m, bB, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	T = aI
	goto ad
ae:
	U = aH
	goto af
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bD
	m.G0 = i + 16
	goto ab
g:
	aP = ac + ab
	*(*uint8)(unsafe.Add(a, uint32(aP)+1)) = uint8(q)
	bP = 92
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bP)
	ad = ab + 2
	aQ = ac
	goto e
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = bO
	ac = bN
	goto g
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = 8
	aO = aM << 1
	if uint32(Y) < uint32(aO) {
		goto ai
	}
	Z = Y
aj:
	if uint32(Z) < uint32(aN) {
		goto ak
	}
	aa = Z
al:
	Fn8631(m, j+4, aM, bI, aa, aK, aK)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bJ != 1 {
		goto am
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8629(m, bK, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Z = aO
	goto aj
ak:
	aa = aN
	goto al
am:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bM
	m.G0 = j + 16
	goto ah
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, as, at, D, au, E, av, aw, h, ax int32
	var d, ay, t, F, az, u, aA, G, H, I, i, aB, o, J, aC, p int32
	var aD, v, aE, w, K, aF, x, aG, L, aH, aI, aJ, aK, aL, j, aM int32
	var e, aN, y, N, aO, z, aP, O, P, Q, k, aQ, q, R, aR, r int32
	var aS, A, aT, B, S, aU, C, aV, T, aW, aX, aY, aZ, c, a0, a1 int32
	var f, U, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, s int32
	var a2, a3, a4, a5, a6, ag, l, ah, n, ai, aj, a7, a8, a9, ba, bb int64
	var bc, bd, be int64
	var ak, al, bf, bg float64
	_, _, _, _ = ax, aH, aM, aW
	am = m.G0
	b = am - 128
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	Fn8847(m, b+48, l2)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != 0 {
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ap)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	as = Fn8848(m, b, b+48)
	a = m.M
	if as != 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9016(m, l0, l3, D, au)
	a = m.M
	if at != 0 {
		Fn12725(m, D)
		a = m.M
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(aa) {
		goto o
	}
	ab = 0
p:
	switch ab {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad == 0 {
		s = g
		goto b
	}
a:
	m.G0 = b + 128
	return
b:
	Fn2143(m, s)
	a = m.M
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(U) {
		goto r
	}
	V = 0
s:
	switch V {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	s = f
	goto b
u:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	Fn8992(m, b, b+88)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
	goto c
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn8992(m, b, b+88)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto c
n:
	aZ = m.G0
	c = aZ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aj)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aj)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8850(m, b+48, l2)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK != 0 {
		goto v
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aL = m.G0
	j = aL - 32
	m.G0 = j
	n = base.I64_reinterpret_f64(al)
	ai = n & 9218868437227405312
	if n&4503599627370495 != 0 {
		goto w
	}
	if ai != 9218868437227405312 {
		goto e
	}
	aM = base.B2i32(-1 < n)
	if -1 < n {
		goto x
	}
	e = 9
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aN-y) {
		z = y
		goto z
	}
	N = 1
	Fn8627(m, l3, y, e, N, N)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aO
z:
	if e == 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < n {
		goto B
	}
	O = 19581252
C:
	base.MemoryCopy(m, aP+z, O, e)
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = j + 32
	goto d
k:
	Fn8849(m, b+48, l2)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av != 0 {
		goto u
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aw = m.G0
	h = aw - 32
	m.G0 = h
	l = base.I64_reinterpret_f64(ak)
	ah = l & 9218868437227405312
	if l&4503599627370495 != 0 {
		goto D
	}
	if ah != 9218868437227405312 {
		goto g
	}
	ax = base.B2i32(-1 < l)
	if -1 < l {
		goto E
	}
	d = 9
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(ay-t) {
		u = t
		goto G
	}
	F = 1
	Fn8627(m, l3, t, d, F, F)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = az
G:
	if d == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < l {
		goto I
	}
	G = 19581252
J:
	base.MemoryCopy(m, aA+u, G, d)
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u + d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto d
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn8992(m, b+32, b+88)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto c
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aE-w) {
		x = w
		goto L
	}
	K = 1
	Fn8627(m, l3, w, 3, K, K)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aF
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 3
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	L = aG + x
	aH = 0
	aI = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(aJ)
	goto h
g:
	H = h + 8
	I = Fn9191(m, ak, H)
	a = m.M
	i = I - H
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aB-o) {
		goto M
	}
	J = 1
	Fn8627(m, l3, o, i, J, J)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aC
N:
	if i == 0 {
		v = p
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aD+p, h+8, i)
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + i
	goto h
D:
	if ah == 9218868437227405312 {
		goto K
	}
	goto g
E:
	d = 8
	goto F
I:
	G = 19581261
	goto J
M:
	if I == h+8 {
		v = o
		goto i
	}
	p = o
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aT-B) {
		C = B
		goto P
	}
	S = 1
	Fn8627(m, l3, B, 3, S, S)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aU
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + 3
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	T = aV + C
	aW = 0
	aX = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(aY)
	goto f
e:
	P = j + 8
	Q = Fn9191(m, al, P)
	a = m.M
	k = Q - P
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(aQ-q) {
		goto Q
	}
	R = 1
	Fn8627(m, l3, q, k, R, R)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aR
R:
	if k == 0 {
		A = r
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aS+r, j+8, k)
	A = r
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + k
	goto f
w:
	if ai == 9218868437227405312 {
		goto O
	}
	goto e
x:
	e = 8
	goto y
B:
	O = 19581261
	goto C
Q:
	if Q == j+8 {
		A = q
		goto j
	}
	r = q
	goto R
t:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto a
	}
	s = f
	goto b
r:
	V = U + -1
	goto s
q:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto a
	}
	s = g
	goto b
o:
	ab = aa + -1
	goto p
}
func Fn9048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, as, at, D, au, E, av, aw, h, ax int32
	var d, ay, t, F, az, u, aA, G, H, I, i, aB, o, J, aC, p int32
	var aD, v, aE, w, K, aF, x, aG, L, aH, aI, aJ, aK, aL, j, aM int32
	var e, aN, y, N, aO, z, aP, O, P, Q, k, aQ, q, R, aR, r int32
	var aS, A, aT, B, S, aU, C, aV, T, aW, aX, aY, aZ, c, a0, a1 int32
	var f, U, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, s int32
	var a2, a3, a4, a5, a6, ag, l, ah, n, ai, aj, a7, a8, a9, ba, bb int64
	var bc, bd, be int64
	var ak, al, bf, bg float64
	_, _, _, _ = ax, aH, aM, aW
	am = m.G0
	b = am - 128
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	Fn8847(m, b+48, l2)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != 0 {
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ap)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	as = Fn8848(m, b, b+48)
	a = m.M
	if as != 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9045(m, l0, l3, D, au)
	a = m.M
	if at != 0 {
		Fn12725(m, D)
		a = m.M
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(aa) {
		goto o
	}
	ab = 0
p:
	switch ab {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad == 0 {
		s = g
		goto b
	}
a:
	m.G0 = b + 128
	return
b:
	Fn2143(m, s)
	a = m.M
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(U) {
		goto r
	}
	V = 0
s:
	switch V {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	s = f
	goto b
u:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	Fn8992(m, b, b+88)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
	goto c
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn8992(m, b, b+88)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto c
n:
	aZ = m.G0
	c = aZ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aj)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aj)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8850(m, b+48, l2)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK != 0 {
		goto v
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aL = m.G0
	j = aL - 32
	m.G0 = j
	n = base.I64_reinterpret_f64(al)
	ai = n & 9218868437227405312
	if n&4503599627370495 != 0 {
		goto w
	}
	if ai != 9218868437227405312 {
		goto e
	}
	aM = base.B2i32(-1 < n)
	if -1 < n {
		goto x
	}
	e = 9
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aN-y) {
		z = y
		goto z
	}
	N = 1
	Fn8627(m, l3, y, e, N, N)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aO
z:
	if e == 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < n {
		goto B
	}
	O = 19581252
C:
	base.MemoryCopy(m, aP+z, O, e)
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = j + 32
	goto d
k:
	Fn8849(m, b+48, l2)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av != 0 {
		goto u
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aw = m.G0
	h = aw - 32
	m.G0 = h
	l = base.I64_reinterpret_f64(ak)
	ah = l & 9218868437227405312
	if l&4503599627370495 != 0 {
		goto D
	}
	if ah != 9218868437227405312 {
		goto g
	}
	ax = base.B2i32(-1 < l)
	if -1 < l {
		goto E
	}
	d = 9
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(ay-t) {
		u = t
		goto G
	}
	F = 1
	Fn8627(m, l3, t, d, F, F)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = az
G:
	if d == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < l {
		goto I
	}
	G = 19581252
J:
	base.MemoryCopy(m, aA+u, G, d)
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u + d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto d
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn8992(m, b+32, b+88)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto c
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aE-w) {
		x = w
		goto L
	}
	K = 1
	Fn8627(m, l3, w, 3, K, K)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aF
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 3
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	L = aG + x
	aH = 0
	aI = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(aJ)
	goto h
g:
	H = h + 8
	I = Fn9191(m, ak, H)
	a = m.M
	i = I - H
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aB-o) {
		goto M
	}
	J = 1
	Fn8627(m, l3, o, i, J, J)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aC
N:
	if i == 0 {
		v = p
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aD+p, h+8, i)
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + i
	goto h
D:
	if ah == 9218868437227405312 {
		goto K
	}
	goto g
E:
	d = 8
	goto F
I:
	G = 19581261
	goto J
M:
	if I == h+8 {
		v = o
		goto i
	}
	p = o
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aT-B) {
		C = B
		goto P
	}
	S = 1
	Fn8627(m, l3, B, 3, S, S)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aU
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + 3
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	T = aV + C
	aW = 0
	aX = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(aY)
	goto f
e:
	P = j + 8
	Q = Fn9191(m, al, P)
	a = m.M
	k = Q - P
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(aQ-q) {
		goto Q
	}
	R = 1
	Fn8627(m, l3, q, k, R, R)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aR
R:
	if k == 0 {
		A = r
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aS+r, j+8, k)
	A = r
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + k
	goto f
w:
	if ai == 9218868437227405312 {
		goto O
	}
	goto e
x:
	e = 8
	goto y
B:
	O = 19581261
	goto C
Q:
	if Q == j+8 {
		A = q
		goto j
	}
	r = q
	goto R
t:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto a
	}
	s = f
	goto b
r:
	V = U + -1
	goto s
q:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto a
	}
	s = g
	goto b
o:
	ab = aa + -1
	goto p
}
func Fn9080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, as, at, D, au, E, av, aw, h, ax int32
	var d, ay, t, F, az, u, aA, G, H, I, i, aB, o, J, aC, p int32
	var aD, v, aE, w, K, aF, x, aG, L, aH, aI, aJ, aK, aL, j, aM int32
	var e, aN, y, N, aO, z, aP, O, P, Q, k, aQ, q, R, aR, r int32
	var aS, A, aT, B, S, aU, C, aV, T, aW, aX, aY, aZ, c, a0, a1 int32
	var f, U, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, s int32
	var a2, a3, a4, a5, a6, ag, l, ah, n, ai, aj, a7, a8, a9, ba, bb int64
	var bc, bd, be int64
	var ak, al, bf, bg float64
	_, _, _, _ = ax, aH, aM, aW
	am = m.G0
	b = am - 128
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	Fn8847(m, b+48, l2)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != 0 {
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ap)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	as = Fn8848(m, b, b+48)
	a = m.M
	if as != 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9087(m, l0, l3, D, au)
	a = m.M
	if at != 0 {
		Fn12725(m, D)
		a = m.M
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(aa) {
		goto o
	}
	ab = 0
p:
	switch ab {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad == 0 {
		s = g
		goto b
	}
a:
	m.G0 = b + 128
	return
b:
	Fn2143(m, s)
	a = m.M
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(U) {
		goto r
	}
	V = 0
s:
	switch V {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	s = f
	goto b
u:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	Fn8992(m, b, b+88)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
	goto c
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn8992(m, b, b+88)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto c
n:
	aZ = m.G0
	c = aZ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aj)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aj)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8850(m, b+48, l2)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK != 0 {
		goto v
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aL = m.G0
	j = aL - 32
	m.G0 = j
	n = base.I64_reinterpret_f64(al)
	ai = n & 9218868437227405312
	if n&4503599627370495 != 0 {
		goto w
	}
	if ai != 9218868437227405312 {
		goto e
	}
	aM = base.B2i32(-1 < n)
	if -1 < n {
		goto x
	}
	e = 9
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aN-y) {
		z = y
		goto z
	}
	N = 1
	Fn8627(m, l3, y, e, N, N)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aO
z:
	if e == 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < n {
		goto B
	}
	O = 19581252
C:
	base.MemoryCopy(m, aP+z, O, e)
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = j + 32
	goto d
k:
	Fn8849(m, b+48, l2)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av != 0 {
		goto u
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aw = m.G0
	h = aw - 32
	m.G0 = h
	l = base.I64_reinterpret_f64(ak)
	ah = l & 9218868437227405312
	if l&4503599627370495 != 0 {
		goto D
	}
	if ah != 9218868437227405312 {
		goto g
	}
	ax = base.B2i32(-1 < l)
	if -1 < l {
		goto E
	}
	d = 9
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(ay-t) {
		u = t
		goto G
	}
	F = 1
	Fn8627(m, l3, t, d, F, F)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = az
G:
	if d == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < l {
		goto I
	}
	G = 19581252
J:
	base.MemoryCopy(m, aA+u, G, d)
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u + d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto d
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn8992(m, b+32, b+88)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto c
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aE-w) {
		x = w
		goto L
	}
	K = 1
	Fn8627(m, l3, w, 3, K, K)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aF
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 3
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	L = aG + x
	aH = 0
	aI = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(aJ)
	goto h
g:
	H = h + 8
	I = Fn9191(m, ak, H)
	a = m.M
	i = I - H
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aB-o) {
		goto M
	}
	J = 1
	Fn8627(m, l3, o, i, J, J)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aC
N:
	if i == 0 {
		v = p
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aD+p, h+8, i)
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + i
	goto h
D:
	if ah == 9218868437227405312 {
		goto K
	}
	goto g
E:
	d = 8
	goto F
I:
	G = 19581261
	goto J
M:
	if I == h+8 {
		v = o
		goto i
	}
	p = o
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aT-B) {
		C = B
		goto P
	}
	S = 1
	Fn8627(m, l3, B, 3, S, S)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aU
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + 3
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	T = aV + C
	aW = 0
	aX = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(aY)
	goto f
e:
	P = j + 8
	Q = Fn9191(m, al, P)
	a = m.M
	k = Q - P
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(aQ-q) {
		goto Q
	}
	R = 1
	Fn8627(m, l3, q, k, R, R)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aR
R:
	if k == 0 {
		A = r
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aS+r, j+8, k)
	A = r
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + k
	goto f
w:
	if ai == 9218868437227405312 {
		goto O
	}
	goto e
x:
	e = 8
	goto y
B:
	O = 19581261
	goto C
Q:
	if Q == j+8 {
		A = q
		goto j
	}
	r = q
	goto R
t:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto a
	}
	s = f
	goto b
r:
	V = U + -1
	goto s
q:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto a
	}
	s = g
	goto b
o:
	ab = aa + -1
	goto p
}
func Fn9087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, t, o, aS, d, u, ae, af, aT, ag, ah, v, w, aU, aV, aW int32
	var aX, aY, x, ai, aj, aZ, c, p, b, y, z, ak, A, B, q, al int32
	var k, a0, l, a1, am, a2, e, C, an, ao, a3, ap, aq, D, E, a4 int32
	var a5, a6, a7, a8, a9, F, ar, as, r, ba, s, bb, f, G, at, au int32
	var bc, av, aw, H, I, bd, be, bf, bg, bh, J, bi, bj, bk, bl, n int32
	var bm, ax, bn, g, K, ay, az, bo, aA, aB, L, N, bp, bq, br, bs int32
	var bt, bu, O, P, aC, h, Q, R, bv, bw, bx, aD, aE, by, i, S int32
	var aF, aG, bz, aH, aI, T, U, bA, bB, bC, bD, bE, bF, V, W, X int32
	var bG, aJ, aK, bH, j, Y, aL, aM, bI, aN, aO, Z, aa, bJ, bK, bL int32
	var bM, bN, bO, ab, ac, aP, bP, ad, aQ int32
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR != t {
		x = t
		goto b
	}
	o = 1
	aS = m.G0
	d = aS - 16
	m.G0 = d
	u = o + t
	if uint32(o) <= uint32(u) {
		goto n
	}
	ae = 0
	Fn8629(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = 34
	*(*uint8)(unsafe.Add(a, uint32(aj+x))) = uint8(aZ)
	c = ai
	p = aj
	b = 0
	y = l2
o:
	z = 0
p:
	ak = y + z
	if ak == l2+l3 {
		goto q
	}
	A = z + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[125]))))
	if q == 0 {
		z = A
		goto p
	}
	al = b + A
	k = al + -1
	if uint32(k) <= uint32(b) {
		h = c
		Q = p
		goto c
	}
	if uint32(l3) < uint32(k) {
		goto a
	}
	if b != 0 {
		goto r
	}
s:
	if k == l3 {
		goto t
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(l2+k))))
	if bl <= -65 {
		goto a
	}
t:
	n = k - b
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(n) <= uint32(bm-c) {
		O = c
		P = p
		goto d
	}
	ax = 1
	bn = m.G0
	g = bn - 16
	m.G0 = g
	K = n + c
	if uint32(n) <= uint32(K) {
		goto u
	}
	ay = 0
	Fn8629(m, ay, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = aY
	goto b
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = 8
	ah = af << 1
	if uint32(u) < uint32(ah) {
		goto w
	}
	v = u
x:
	if uint32(v) < uint32(ag) {
		goto y
	}
	w = v
z:
	Fn8631(m, d+4, af, aT, w, o, o)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU != 1 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = ah
	goto x
y:
	w = ag
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aX
	m.G0 = d + 16
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	c = ad
	p = aQ
	b = al
	y = y + A
	goto o
f:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(bG-h) {
		ab = h
		ac = Q
		goto g
	}
	aJ = 2
	aK = 1
	bH = m.G0
	j = bH - 16
	m.G0 = j
	Y = aJ + h
	if uint32(aJ) <= uint32(Y) {
		goto B
	}
	aL = 0
	Fn8629(m, aL, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if q == 34 {
		goto f
	}
	Fn8589(m, 19780656, 81, 19580800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if int32(1)<<(uint(R)%32)&21234753 != 0 {
		goto f
	}
	if R != 25 {
		goto h
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(B&15)+uint32(_consts[126]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>4))+uint32(_consts[126]))))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 5 < uint32(bx-h) {
		V = h
		W = Q
		goto i
	}
	aD = 6
	aE = 1
	by = m.G0
	i = by - 16
	m.G0 = i
	S = aD + h
	if uint32(aD) <= uint32(S) {
		goto D
	}
	aF = 0
	Fn8629(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn11154(m, l2, l3, b, k, 19580784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = q + -92
	if uint32(R) <= 25 {
		goto C
	}
	goto h
j:
	Fn11154(m, l2, l3, b, l3, 19580816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(l2+b))))
	if -65 < bk {
		goto s
	}
	goto a
q:
	if l3 == b {
		r = c
		goto k
	}
	if b == 0 {
		goto E
	}
	if uint32(l3) <= uint32(b) {
		goto j
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(l2+b))))
	if a0 < -64 {
		goto j
	}
E:
	l = l3 - b
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(a1-c) {
		F = c
		ar = p
		goto l
	}
	am = 1
	a2 = m.G0
	e = a2 - 16
	m.G0 = e
	C = l + c
	if uint32(l) <= uint32(C) {
		goto F
	}
	an = 0
	Fn8629(m, an, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ba != r {
		J = r
		goto m
	}
	s = 1
	bb = m.G0
	f = bb - 16
	m.G0 = f
	G = s + r
	if uint32(s) <= uint32(G) {
		goto G
	}
	at = 0
	Fn8629(m, at, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l == 0 {
		goto H
	}
	base.MemoryCopy(m, ar+F, l2+b, l)
H:
	as = F + l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	r = as
	goto k
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = a9
	ar = a8
	goto l
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = 8
	aq = ao << 1
	if uint32(C) < uint32(aq) {
		goto J
	}
	D = C
K:
	if uint32(D) < uint32(ap) {
		goto L
	}
	E = D
M:
	Fn8631(m, e+4, ao, a3, E, am, am)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a4 != 1 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8629(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	D = aq
	goto K
L:
	E = ap
	goto M
N:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a7
	m.G0 = e + 16
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = 34
	*(*uint8)(unsafe.Add(a, uint32(bi+J))) = uint8(bj)
	return
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = bh
	goto m
G:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = 8
	aw = au << 1
	if uint32(G) < uint32(aw) {
		goto P
	}
	H = G
Q:
	if uint32(H) < uint32(av) {
		goto R
	}
	I = H
S:
	Fn8631(m, f+4, au, bc, I, s, s)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bd != 1 {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8629(m, be, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	H = aw
	goto Q
R:
	I = av
	goto S
T:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bg
	m.G0 = f + 16
	goto O
d:
	if n == 0 {
		goto U
	}
	base.MemoryCopy(m, P+O, l2+b, n)
U:
	aC = O + n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	h = aC
	Q = P
	goto c
V:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bu
	P = bt
	goto d
u:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = 8
	aB = az << 1
	if uint32(K) < uint32(aB) {
		goto W
	}
	L = K
X:
	if uint32(L) < uint32(aA) {
		goto Y
	}
	N = L
Z:
	Fn8631(m, g+4, az, bo, N, ax, ax)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bp != 1 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8629(m, bq, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	L = aB
	goto X
Y:
	N = aA
	goto Z
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bs
	m.G0 = g + 16
	goto V
i:
	X = W + V
	*(*uint8)(unsafe.Add(a, uint32(X)+5)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(X))) = 808482140
	ad = V + 6
	aQ = W
	goto e
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = bF
	W = bE
	goto i
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = 8
	aI = aG << 1
	if uint32(S) < uint32(aI) {
		goto ac
	}
	T = S
ad:
	if uint32(T) < uint32(aH) {
		goto ae
	}
	U = T
af:
	Fn8631(m, i+4, aG, bz, U, aE, aE)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bA != 1 {
		goto ag
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8629(m, bB, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	T = aI
	goto ad
ae:
	U = aH
	goto af
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bD
	m.G0 = i + 16
	goto ab
g:
	aP = ac + ab
	*(*uint8)(unsafe.Add(a, uint32(aP)+1)) = uint8(q)
	bP = 92
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bP)
	ad = ab + 2
	aQ = ac
	goto e
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = bO
	ac = bN
	goto g
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = 8
	aO = aM << 1
	if uint32(Y) < uint32(aO) {
		goto ai
	}
	Z = Y
aj:
	if uint32(Z) < uint32(aN) {
		goto ak
	}
	aa = Z
al:
	Fn8631(m, j+4, aM, bI, aa, aK, aK)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bJ != 1 {
		goto am
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8629(m, bK, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Z = aO
	goto aj
ak:
	aa = aN
	goto al
am:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bM
	m.G0 = j + 16
	goto ah
}
func Fn9108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, as, at, D, au, E, av, aw, h, ax int32
	var d, ay, t, F, az, u, aA, G, H, I, i, aB, o, J, aC, p int32
	var aD, v, aE, w, K, aF, x, aG, L, aH, aI, aJ, aK, aL, j, aM int32
	var e, aN, y, N, aO, z, aP, O, P, Q, k, aQ, q, R, aR, r int32
	var aS, A, aT, B, S, aU, C, aV, T, aW, aX, aY, aZ, c, a0, a1 int32
	var f, U, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, s int32
	var a2, a3, a4, a5, a6, ag, l, ah, n, ai, aj, a7, a8, a9, ba, bb int64
	var bc, bd, be int64
	var ak, al, bf, bg float64
	_, _, _, _ = ax, aH, aM, aW
	am = m.G0
	b = am - 128
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	Fn8847(m, b+48, l2)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != 0 {
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ap)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	as = Fn8848(m, b, b+48)
	a = m.M
	if as != 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9114(m, l0, l3, D, au)
	a = m.M
	if at != 0 {
		Fn12725(m, D)
		a = m.M
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(aa) {
		goto o
	}
	ab = 0
p:
	switch ab {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad == 0 {
		s = g
		goto b
	}
a:
	m.G0 = b + 128
	return
b:
	Fn2143(m, s)
	a = m.M
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(U) {
		goto r
	}
	V = 0
s:
	switch V {
	case 0:
		goto a
	case 1:
		goto t
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	s = f
	goto b
u:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	Fn8992(m, b, b+88)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
	goto c
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn8992(m, b, b+88)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+4))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	goto c
n:
	aZ = m.G0
	c = aZ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aj)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aj)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8850(m, b+48, l2)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK != 0 {
		goto v
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aL = m.G0
	j = aL - 32
	m.G0 = j
	n = base.I64_reinterpret_f64(al)
	ai = n & 9218868437227405312
	if n&4503599627370495 != 0 {
		goto w
	}
	if ai != 9218868437227405312 {
		goto e
	}
	aM = base.B2i32(-1 < n)
	if -1 < n {
		goto x
	}
	e = 9
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aN-y) {
		z = y
		goto z
	}
	N = 1
	Fn8627(m, l3, y, e, N, N)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aO
z:
	if e == 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < n {
		goto B
	}
	O = 19581252
C:
	base.MemoryCopy(m, aP+z, O, e)
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = j + 32
	goto d
k:
	Fn8849(m, b+48, l2)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av != 0 {
		goto u
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aw = m.G0
	h = aw - 32
	m.G0 = h
	l = base.I64_reinterpret_f64(ak)
	ah = l & 9218868437227405312
	if l&4503599627370495 != 0 {
		goto D
	}
	if ah != 9218868437227405312 {
		goto g
	}
	ax = base.B2i32(-1 < l)
	if -1 < l {
		goto E
	}
	d = 9
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(ay-t) {
		u = t
		goto G
	}
	F = 1
	Fn8627(m, l3, t, d, F, F)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = az
G:
	if d == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < l {
		goto I
	}
	G = 19581252
J:
	base.MemoryCopy(m, aA+u, G, d)
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u + d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto d
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn8992(m, b+32, b+88)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto c
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aE-w) {
		x = w
		goto L
	}
	K = 1
	Fn8627(m, l3, w, 3, K, K)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = aF
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + 3
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	L = aG + x
	aH = 0
	aI = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(aJ)
	goto h
g:
	H = h + 8
	I = Fn9191(m, ak, H)
	a = m.M
	i = I - H
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aB-o) {
		goto M
	}
	J = 1
	Fn8627(m, l3, o, i, J, J)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aC
N:
	if i == 0 {
		v = p
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aD+p, h+8, i)
	v = p
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v + i
	goto h
D:
	if ah == 9218868437227405312 {
		goto K
	}
	goto g
E:
	d = 8
	goto F
I:
	G = 19581261
	goto J
M:
	if I == h+8 {
		v = o
		goto i
	}
	p = o
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aT-B) {
		C = B
		goto P
	}
	S = 1
	Fn8627(m, l3, B, 3, S, S)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aU
P:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + 3
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	T = aV + C
	aW = 0
	aX = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(aY)
	goto f
e:
	P = j + 8
	Q = Fn9191(m, al, P)
	a = m.M
	k = Q - P
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(aQ-q) {
		goto Q
	}
	R = 1
	Fn8627(m, l3, q, k, R, R)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aR
R:
	if k == 0 {
		A = r
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aS+r, j+8, k)
	A = r
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + k
	goto f
w:
	if ai == 9218868437227405312 {
		goto O
	}
	goto e
x:
	e = 8
	goto y
B:
	O = 19581261
	goto C
Q:
	if Q == j+8 {
		A = q
		goto j
	}
	r = q
	goto R
t:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto a
	}
	s = f
	goto b
r:
	V = U + -1
	goto s
q:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto a
	}
	s = g
	goto b
o:
	ab = aa + -1
	goto p
}
func Fn9178(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ad, b, w, C, ae, D, E, F, af, G, g, i, h, ag, H int32
	var I, ah, ai, J, aj, K, L, s, t, ak, N, O, P, u, f, Q int32
	var c, al, am, x, j, an, R, S, T, U, V, ao, W, y, z, ap int32
	var k, aq, ar, as, X, at, au, Y, l, n, o, p, av int32
	var A, d, B, e, Z, aa, ab, ac, q, r, aw int64
	_, _, _ = af, ag, aj
	v = 0
	A = 0
	ad = m.G0
	b = ad - 128
	m.G0 = b
	d = base.I64_reinterpret_f64(l1)
	B = d & 4503599627370495
	w = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if w != 0 {
		goto e
	}
	e = d << 1 & 9007199254740990
f:
	Z = e & 1
	C = 2
	ae = base.B2i32(B == 0)
	if B == 0 {
		goto g
	}
	D = 3
h:
	aa = d & 9218868437227405312
	if aa == 0 {
		goto i
	}
	E = 4
j:
	if aa == 9218868437227405312 {
		goto k
	}
	F = E
l:
	switch F {
	default:
		q = e
		g = C
		i = v
		r = A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	}
a:
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(g)
	if 1 < uint32(g&255) {
		goto q
	}
	h = l3 & 65535
	ag = base.B2i32(d < 0)
	if d < 0 {
		goto r
	}
	H = 1
s:
	if d < 0 {
		goto t
	}
	I = 19631328
u:
	Fn11173(m, b+32, b+96, b+15)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ah == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
w:
	if l2 != 0 {
		goto x
	}
	O = H
y:
	if l2 != 0 {
		goto z
	}
	P = base.I32_wrap_i64(int64(uint64(d) >> 63))
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	c = b + 32
	if f == 0 {
		goto B
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32(al) <= 48 {
		goto C
	}
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(am)
	x = base.I32_extend16_s(Q)
	if x < 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	j = Q & 65535
	if uint32(j) < uint32(f) {
		goto E
	}
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j - f
	if h != 0 {
		goto F
	}
	k = 2
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	l = P
	n = aq
	o = ar
	p = O
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	av = Fn11181(m, l0, b+80)
	a = m.M
	m.G0 = b + 128
	return av
e:
	e = B | 4503599627370496
	goto f
p:
	af = base.B2i32(e == 4503599627370496)
	if e == 4503599627370496 {
		goto G
	}
	ab = e << 1
H:
	if e == 4503599627370496 {
		goto I
	}
	ac = 1
J:
	if e == 4503599627370496 {
		goto K
	}
	G = -1076
L:
	q = ab
	g = base.I32_wrap_i64(Z) ^ 1
	i = G + w
	r = ac
	goto a
o:
	q = e
	g = base.I32_wrap_i64(Z) ^ 1
	i = w + -1075
	r = 1
	goto a
n:
	q = e
	g = 4
	i = v
	r = A
	goto a
m:
	q = e
	g = 3
	i = v
	r = A
	goto a
g:
	D = C
	goto h
i:
	E = D
	goto j
k:
	F = ae
	goto l
G:
	ab = 18014398509481984
	goto H
I:
	ac = 2
	goto J
K:
	G = -1077
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(au)
	Y = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631336
	l = t
	n = Y
	o = b + 32
	p = s
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631332
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(at)
	l = t
	n = 1
	o = b + 32
	p = s
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631329
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(as)
	X = 1
	l = 0
	n = X
	o = b + 32
	p = X
	goto c
v:
	Fn11174(m, b+80, b+96, b+15)
	a = m.M
	goto w
q:
	J = g + -2
	if J&255 == 0 {
		goto O
	}
	aj = base.B2i32(d < 0)
	if d < 0 {
		goto P
	}
	K = 19631328
Q:
	if d < 0 {
		goto R
	}
	L = 1
S:
	if l2 != 0 {
		goto T
	}
	s = L
U:
	if l2 != 0 {
		goto V
	}
	t = base.I32_wrap_i64(int64(uint64(d) >> 63))
W:
	if J&255 != 2 {
		goto N
	}
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ak)
	if l3&65535 != 0 {
		goto M
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631335
	l = t
	n = N
	o = b + 32
	p = s
	goto c
r:
	H = 20103613
	goto s
t:
	I = 20103613
	goto u
P:
	K = 20103613
	goto Q
R:
	L = 20103613
	goto S
T:
	s = K
	goto U
V:
	t = 1
	goto W
x:
	O = I
	goto y
z:
	P = 1
	goto A
C:
	Fn8668(m, 19633256, 31, 19633288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8668(m, 19633204, 33, 19633240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(ap)
	k = 4
	goto b
E:
	W = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19632793
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	y = f - j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + j
	if uint32(y) < uint32(h) {
		goto X
	}
	k = 3
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 19632793
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ao)
	z = h
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(R)
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19631336
	T = S - x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	U = 3
	if uint32(h) <= uint32(f) {
		k = U
		goto b
	}
	V = h - f
	if uint32(V) <= uint32(T) {
		k = U
		goto b
	}
	z = V + x
	goto d
X:
	z = h - y
	goto d
}
func Fn9261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, b, F, G, H, I, J, K, j, p, L, q, k, r, N int32
	var l, s, t, e, O, P, f, h, u, Q, R, S, v, T, U, n int32
	var V, w, x, c, W, i, X, y, z, A, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, o, aj, B, ak, al, am, an, g, C, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, d int32
	var aD, aE int64
	D = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19619439, 23)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	J = Fn8674(m, b+4, 19614967, 10, l0, 4704)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if K == 3 {
		goto h
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if j != 0 {
		goto i
	}
	p = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(p)
	if j != 0 {
		n = 17064835
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if L == 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 13
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	q = 12
	k = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(r) < 2 {
		goto k
	}
	switch r + -2 {
	default:
	case 1:
		goto e
	}
	Fn8589(m, 19764202, 113, 19765716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if V == 0 {
		goto l
	}
	d = 1
a:
	m.G0 = b + 48
	return d
h:
	n = l0 + 13
	goto b
i:
	p = j
	goto j
d:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(U)
	n = l0 + 13
	goto b
c:
	Fn8619(m, 19582876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8921(m, 19601388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8619(m, 19764544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto d
k:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	l = *(*int32)(unsafe.Add(a, uint32(b+q)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	if s == t {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if e == -1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	f = P
o:
	if f == 0 {
		goto c
	}
	if f <= -1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == f {
		goto p
	}
	u = h
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if h != f {
		f = h
		goto o
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if Q != 3 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = Fn8925(m, R+8)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + -1
	if v != 1 {
		goto r
	}
	Fn8920(m, e)
	a = m.M
r:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(S)
	T = 3
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(T)
	goto e
p:
	u = f + 1
	goto q
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if W&128 != 0 {
		goto s
	}
	i = 1
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x & i
	if y != 0 {
		goto t
	}
	z = 19631415
u:
	if y != 0 {
		goto v
	}
	A = 3
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, z, A)
	a = m.M
	if aa != 0 {
		d = i
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19619462, 20)
	a = m.M
	if ae != 0 {
		d = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 19777334, 2)
	a = m.M
	if ai != 0 {
		d = i
		goto a
	}
	o = 1
	if w&o != 0 {
		goto x
	}
	aj = Fn8808(m, c, 19643329, 5)
	a = m.M
	if aj != 0 {
		d = o
		goto a
	}
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if au&128 != 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, 19631645, 2)
	a = m.M
	d = ay
	goto a
x:
	at = Fn8808(m, c, 19643334, 4)
	a = m.M
	if at != 0 {
		d = o
		goto a
	}
	goto f
s:
	B = 1
	if x&B != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, 19631418, 3)
	a = m.M
	if an != 0 {
		d = B
		goto a
	}
z:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19631696
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	C = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	ao = Fn9209(m, C, 19619462, 20)
	a = m.M
	if ao != 0 {
		d = g
		goto a
	}
	ap = Fn9209(m, b+12, 19777334, 2)
	a = m.M
	if ap != 0 {
		d = g
		goto a
	}
	if w&1 == 0 {
		goto A
	}
	aq = Fn8808(m, b+28, 19643334, 4)
	a = m.M
	if aq == 0 {
		goto g
	}
	d = g
	goto a
t:
	z = 19775948
	goto u
v:
	A = 2
	goto w
g:
	as = Fn9209(m, b+12, 19631421, 2)
	a = m.M
	if as == 0 {
		goto f
	}
	d = 1
	goto a
A:
	ar = Fn8808(m, b+28, 19643329, 5)
	a = m.M
	if ar != 0 {
		d = g
		goto a
	}
	goto g
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, 19776083, 1)
	a = m.M
	d = aC
	goto a
}
func Fn9392(m *base.Module, l0 int32) int32 {
	a := m.M
	var a6, b, J, a7, ad, a8, a9, ba, bb, u, K, ae, bc, af, ag, ah int32
	var ai, aj, ak, bd, L, N, al, am, an, be, O, i, ao, bf, bg, ap int32
	var P, aq, v, bh, ar, n, as, at, au, av, Q, o, w, bi, aw, ax int32
	var p, R, bj, ay, az, x, aA, aB, y, aC, aD, aE, bk, bl, aF, z int32
	var bm, bn, bo, bp, j, aG, aH, bq, br, bs, bt, A, aI, bu, aJ, e int32
	var bv, S, bw, B, q, g, d, aK, T, f, C, D, E, aL, bx, by int32
	var U, bz, V, aM, aN, bA, F, W, aO, bB, X, bC, Y, bD, Z, r int32
	var G, bE, aP, s, bF, bG, aQ, bH, bI, bJ, aa, bK, bL, H, aR, aS int32
	var aT, ab, bM, aU, aV, k, I, aW, bN, l, ac, aX, bO, bP, bQ, aY int32
	var aZ, a0, a1, a2, a3, t, bR, bS int32
	var bT, bU, bV, bW, bX, a4, a5, h, c int64
	_ = bc
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ad != 0 {
		goto t
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = a7
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if a9 == a8 {
		goto v
	}
	ba = 0
	bb = m.G0
	u = bb - 16
	m.G0 = u
	K = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if K == 1 {
		goto w
	}
	ae = K
x:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(ae)
	if K != 1 {
		goto f
	}
	bc = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(af)
	if af == ag {
		goto y
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[120]))
	if ai == ah {
		goto z
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[121]))
	bd = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = aj
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(aj)
	L = ah
A:
	N = *(*int32)(unsafe.Add(a, uint32(ak+L)))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	if am != 0 {
		goto j
	}
	Fn2143(m, N)
	a = m.M
j:
	an = L + 4
	if ai<<2 != an {
		L = an
		goto A
	}
	if bd == 0 {
		goto f
	}
	Fn12724(m, ak)
	a = m.M
f:
	m.G0 = u + 16
v:
	Fn9393(m, b+8, 19583258, 24)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O == -1 {
		goto B
	}
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
C:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = 16956461
	P = 80
	aq = 3
	v = 0
D:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[129]))))
	if bh == 0 {
		ax = v
		goto k
	}
	ar = v + 1
	if aq != ar {
		v = ar
		goto D
	}
	n = aq
E:
	as = 16843008
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	av = -2139062144
	if (as-at|at)&(as-au|au)&av != av {
		o = n
		goto F
	}
	Q = n + 8
	if uint32(Q) <= 72 {
		n = Q
		goto E
	}
	o = Q
F:
	if P == o {
		goto l
	}
	w = 0
G:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ap+o+w))))
	if bi == 0 {
		goto H
	}
	aw = w + 1
	if P-o != aw {
		w = aw
		goto G
	}
l:
	Fn8589(m, 19767437, 51, 19767464)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn4780(m, ad)
	a = m.M
	goto u
w:
	ae = ba
	goto x
z:
	be = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(be)
	goto f
y:
	Fn10196(m, u+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8565(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(t)
	m.G0 = b + 96
	return 1
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto m
	}
	Fn2143(m, i)
	a = m.M
m:
	a2 = 0
	a3 = base.B2i32(bf == a2)
	if O == a2 {
		t = a3
		goto c
	}
	Fn12725(m, bg)
	a = m.M
	t = a3
	goto c
n:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if aX == 0 {
		goto K
	}
	m.T0[aX].(func(*base.Module, int32))(m, ac)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bO == 0 {
		goto b
	}
	Fn12725(m, ac)
	a = m.M
	goto b
L:
	k = b + 56
	I = Fn12721(m, 8)
	a = m.M
	if I != 0 {
		goto M
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn9393(m, b+36, 19583282, 27)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S == -1 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	q = b + 36
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	g = base.I32_wrap_i64(a4)
	a5 = int64(uint64(a4) >> 32)
	d = base.I32_wrap_i64(a5)
	if d == 0 {
		goto o
	}
	aK = d + -7
	if uint32(d) < uint32(aK) {
		goto O
	}
	T = aK
P:
	f = 0
Q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g+f))))
	D = base.I32_extend8_s(C)
	if D < 0 {
		goto R
	}
	if ((g+3)&-4-g-f)&3 != 0 {
		goto S
	}
	if uint32(T) <= uint32(f) {
		r = f
		goto p
	}
	E = f
T:
	aL = g + E
	bx = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	if (bx|by)&-2139062144 != 0 {
		r = E
		goto p
	}
	U = E + 8
	if uint32(U) < uint32(T) {
		E = U
		goto T
	}
	r = U
p:
	if uint32(d) <= uint32(r) {
		s = r
		goto d
	}
	G = r
U:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(g+G))))
	if bE < 0 {
		s = G
		goto d
	}
	aP = G + 1
	if d != aP {
		G = aP
		goto U
	}
o:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bF == 0 {
		goto W
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(bX)
	aR = d
	aS = g
	aT = b + 36
X:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aR
	ab = 1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bM < ab {
		t = ab
		goto c
	}
	aU = ab
	aV = aS
Y:
	Fn12725(m, aV)
	a = m.M
	t = aU
	goto c
Z:
	p = Fn3051(m, ap)
	a = m.M
	if p != 0 {
		goto aa
	}
	aE = -1
ab:
	if -1 < aE {
		goto b
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bl + 88
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk
	if z == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, _consts[123]))
	if bn == 2 {
		goto ac
	}
	bo = 0
	bp = m.G0
	j = bp - 16
	m.G0 = j
	aG = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = bo
	aH = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 95
	bq = *(*int32)(unsafe.Add(a, _consts[123]))
	if bq != 2 {
		goto ad
	}
	Fn4272(m, aH)
	a = m.M
	br = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = aG
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if bs == br {
		goto q
	}
	Fn8558(m)
	a = m.M
q:
	m.G0 = j + 16
ac:
	bt = *(*int32)(unsafe.Add(a, _consts[124]))
	if bm == bt {
		goto I
	}
	A = b + 56
	aI = 0
	bu = m.G0
	aJ = 48
	e = bu - aJ
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aI)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bv)
	Fn11410(m, e+36, e+47)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = bW
	m.G0 = e + aJ
	goto n
k:
	if ax+1 != P {
		goto l
	}
	goto Z
H:
	ax = w + o
	goto k
aa:
	R = 0
	bj = *(*int32)(unsafe.Add(a, _consts[34]))
	if i != 0 {
		goto ae
	}
	ay = bj
af:
	az = 0
	x = Fn3415(m, p, ay, 1, az, az)
	a = m.M
	if x != 0 {
		goto ag
	}
	y = -1
g:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto r
	}
	Fn2143(m, p)
	a = m.M
r:
	aE = y
	goto ab
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		y = R
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		y = R
		goto g
	}
	Fn2143(m, x)
	a = m.M
	y = R
	goto g
ae:
	ay = i
	goto af
ad:
	Fn11405(m, j+4)
	a = m.M
	goto q
N:
	aR = -1
	aS = O
	aT = b + 20
	goto X
O:
	T = 0
	goto P
d:
	if uint32(s) < uint32(d) {
		f = s
		goto Q
	}
	goto o
S:
	s = f + 1
	goto d
R:
	h = 1103806595072
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[131]))))
	switch bz + -2 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = c | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto V
h:
	s = Z + 1
	goto d
e:
	Y = f + 2
	if uint32(d) <= uint32(Y) {
		c = 0
		goto a
	}
	bD = int32(*(*int8)(unsafe.Add(a, uint32(g+Y))))
	if bD <= -65 {
		Z = Y
		goto h
	}
	c = 2203318222848
	goto a
ak:
	W = int32(*(*int8)(unsafe.Add(a, uint32(g+aN))))
	switch C + -240 {
	case 0:
		goto al
	default:
	case 4:
		goto am
	}
	if 2 < uint32((D+15)&255) {
		c = h
		goto a
	}
	if W < -64 {
		goto i
	}
	c = h
	goto a
an:
	F = int32(*(*int8)(unsafe.Add(a, uint32(g+aM))))
	switch C + -224 {
	case 0:
		goto ao
	default:
	case 13:
		goto ap
	}
	if uint32((D+31)&255) < 12 {
		goto aq
	}
	if D&-2 != -18 {
		c = h
		goto a
	}
	if F < -64 {
		goto e
	}
	c = h
	goto a
ar:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(g+V))))
	if -65 < bA {
		c = h
		goto a
	}
	Z = V
	goto h
aj:
	aN = f + 1
	if uint32(aN) < uint32(d) {
		goto ak
	}
	c = 0
	goto a
ai:
	aM = f + 1
	if uint32(aM) < uint32(d) {
		goto an
	}
	c = 0
	goto a
ah:
	V = f + 1
	if uint32(V) < uint32(d) {
		goto ar
	}
	c = 0
	goto a
ap:
	if -97 < F {
		c = h
		goto a
	}
	goto e
ao:
	if F&-32 == -96 {
		goto e
	}
	c = h
	goto a
aq:
	if F < -64 {
		goto e
	}
	c = h
	goto a
i:
	aO = f + 2
	if uint32(aO) < uint32(d) {
		goto as
	}
	c = 0
	goto a
am:
	if -113 < W {
		c = h
		goto a
	}
	goto i
al:
	if uint32((W+112)&255) < 48 {
		goto i
	}
	c = h
	goto a
as:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(g+aO))))
	if !(bB <= -65) {
		c = 2203318222848
		goto a
	}
	X = f + 3
	if uint32(d) <= uint32(X) {
		c = 0
		goto a
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(g+X))))
	if bC < -64 {
		Z = X
		goto h
	}
	c = 3302829850624
	goto a
W:
	if a5 != 1 {
		aQ = d
		goto at
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bG == 49 {
		H = 1
		goto s
	}
	aQ = 1
at:
	Fn9395(m, b+36, B, aQ)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bH != 4 {
		aa = 0
		goto au
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aa = base.B2i32(bJ == 1702195828)
au:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bK == 0 {
		H = aa
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12725(m, bL)
	a = m.M
	H = aa
s:
	if S != 0 {
		aU = H
		aV = B
		goto Y
	}
	t = H
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(I))) = 19766508
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aW)
	goto n
J:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[117]))
	if !(bP < bQ) {
		Fn8596(m, l)
		a = m.M
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto b
	}
	Fn2143(m, l)
	a = m.M
	goto b
}
func Fn9491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, az, b, j, E, y, aA, e, z, aB, aC, aD, F, G, f, aE int32
	var H, I, aF, J, aG, K, L, aH, N, O, P, aI, k, Q, R, S int32
	var n, o, p, g, T, U, A, aJ, l, q, r, aK, V, W, X, aL int32
	var aM, Y, s, aN, aO, aP, aQ, h, Z, aa, aR, aS, aT, aU, t, ab int32
	var aV, ac, c, aW, i, u, ad, v, d, aX, aY, ae, af, w, B, ag int32
	var ah, ai, aj, aZ, C, x, a0, a1, a2, a3, a4, a5, a6, a7, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, a8, a9, ba, av, aw, ax int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, ay int64
	_ = aH
	D = 0
	az = m.G0
	b = az - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = 16
	y = b + E
	aA = m.G0
	e = aA - E
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 20194384 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if aB&536870912 != 0 {
		goto b
	}
	aC = Fn2626(m, z, 20194384)
	a = m.M
	if aC != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	p = -1
e:
	m.G0 = e + 16
	if p < 0 {
		goto i
	}
	if p != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4721))<<32 | base.I64_extend_i32_u(b+12)
	g = l0 + 8
	T = 16780778
	U = 16
	A = b + U
	aJ = m.G0
	l = aJ - U
	m.G0 = l
	if A&1 == 0 {
		goto k
	}
	q = Fn12721(m, 8)
	a = m.M
	if q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = int32(uint32(A) >> 1)
	V = 19579160
	W = q
m:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(X)
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 112
	return
n:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8565(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+87)))
	if aY&16 != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < ae {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = ae + 1
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
r:
	w = Fn12722(m, 8)
	a = m.M
	if w == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20226624
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	B = 0
	an = w
	ay = 0
	ao = 1
	ap = 19767084
	aq = B
	ar = B
	as = B
	at = D
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	au = b + 101
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar | as&255
	av = 1
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
	goto a
i:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aM + 88
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL
	if s == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = *(*int32)(unsafe.Add(a, _consts[123]))
	if aO == 2 {
		goto v
	}
	aP = 0
	aQ = m.G0
	h = aQ - 16
	m.G0 = h
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aP
	aa = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 111
	aR = *(*int32)(unsafe.Add(a, _consts[123]))
	if aR != 2 {
		goto w
	}
	Fn4272(m, aa)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = Z
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if aT == aS {
		goto f
	}
	Fn8558(m)
	a = m.M
f:
	m.G0 = h + 16
v:
	aU = *(*int32)(unsafe.Add(a, _consts[124]))
	if aN == aU {
		goto o
	}
	t = b + 32
	ab = 0
	aV = m.G0
	ac = 48
	c = aV - ac
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ab)
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aW)
	Fn11410(m, c+36, c+47)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bf
	m.G0 = c + ac
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = b + 32
	bg = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	goto a
b:
	aD = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aD != 20226624 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if F != -1 {
		P = F
		goto g
	}
y:
	G = Fn2164(m, j)
	a = m.M
	if G != -1 {
		P = G
		goto g
	}
	f = Fn4124(m)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if aE == H {
		goto z
	}
	Fn4104(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	p = -1
	goto e
g:
	aI = Fn1780(m, l1, j, P, e+12)
	a = m.M
	if aI != -3 {
		goto A
	}
	n = 0
	o = -1
d:
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	p = o
	goto e
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I != 20194384 {
		goto B
	}
	K = 17038132
	L = H
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	aH = Fn4102(m, L, K, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
	goto c
B:
	aF = Fn2626(m, I, 20194384)
	a = m.M
	if aF != 0 {
		goto D
	}
	J = 17038173
E:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	K = J
	L = aG
	goto C
D:
	J = 17038132
	goto E
A:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		Q = 0
		n = Q
		o = Q
		goto d
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		n = k
		o = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	n = k
	o = R
	goto d
F:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8586(m, l+4, T, A)
	a = m.M
	r = Fn12721(m, 12)
	a = m.M
	if r == 0 {
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aK
	bb = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(r))) = bb
	V = 19579176
	W = r
	goto m
u:
	i = b + 32
	u = Fn12721(m, 8)
	a = m.M
	if u != 0 {
		goto G
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11405(m, h+4)
	a = m.M
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19766508
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ad)
	goto x
H:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	av = ah
	goto t
p:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
I:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = Fn3113(m, d, b+16)
	a = m.M
	if ai != 0 {
		goto H
	}
	aj = b + 72
	aZ = m.G0
	C = aZ - 16
	m.G0 = C
	x = Fn4124(m)
	a = m.M
	if x == 0 {
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a1 = *(*int32)(unsafe.Add(a, _consts[123]))
	if a1 == 2 {
		goto K
	}
	Fn8559(m, C+15)
	a = m.M
K:
	a2 = *(*int32)(unsafe.Add(a, _consts[124]))
	if a0 == a2 {
		goto L
	}
	Fn8560(m, aj, x)
	a = m.M
M:
	m.G0 = C + 16
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto h
	}
	Fn2143(m, d)
	a = m.M
h:
	an = a5
	ay = bk
	ao = a6
	ap = a4
	aq = a3
	ar = ak & -256
	as = ak
	at = a7
	goto s
L:
	Fn8565(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8561(m, aj)
	a = m.M
	goto M
}
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, i, L, N, O, P, f, j, t, Q, u, v, w, x, y int32
	var z, R, k, l, A, B, C, S, T, U, V, D, W, X, n, E int32
	var Y, Z, o, F, aa, ab, p, q, ac, ad, d, ae, af, ag, ah, ai int32
	var aj, r, e, g, ak, al, G, h, H, I, am, c, an, ao, J, ap int32
	var aq, ar, s int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	_, _ = Q, ap
	K = m.G0
	b = K - 256
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[117]))
	if i <= -1 {
		goto f
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = i + 1
	N = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if N == L {
		goto g
	}
	O = 0
	P = m.G0
	f = P - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if j == 1 {
		goto h
	}
	t = j
i:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(t)
	if j != 1 {
		goto b
	}
	Q = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(u)
	if u == v {
		goto j
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	if x == w {
		goto k
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[121]))
	R = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = y
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(y)
	k = w
l:
	l = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto d
	}
	Fn2143(m, l)
	a = m.M
d:
	C = k + 4
	if x<<2 != C {
		k = C
		goto l
	}
	if R == 0 {
		goto b
	}
	Fn12724(m, z)
	a = m.M
b:
	m.G0 = f + 16
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn8621(m, b+184, 19595496, l1, l2, l3, b+8, 3)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if as != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+216))
	U = *(*int32)(unsafe.Add(a, uint32(b)+212))
	V = *(*int32)(unsafe.Add(a, uint32(b)+208))
	r = V
	e = T
	g = U
e:
	if r != 1 {
		goto n
	}
	if g != 0 {
		goto o
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	G = al + 88
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	if h == ak {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
a:
	J = 0
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aq + -1
	m.G0 = b + 256
	return J
f:
	ar = m.G0
	s = ar - 16
	m.G0 = s
	if i != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, s+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = O
	goto i
k:
	S = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(S)
	goto b
j:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto r
	}
	Fn8682(m, b+184, D)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if W != 0 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	n = X
t:
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(n)
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == 0 {
		goto u
	}
	Fn8682(m, b+184, E)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if Y != 0 {
		goto v
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	o = Z
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(o)
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		goto x
	}
	Fn8682(m, b+184, F)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if aa != 0 {
		goto y
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	p = ab
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+145)) = uint8(p)
	q = 1
	Fn9398(m, b+24, l0+36, n&q, o&q, p&q)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ac == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
		J = ad
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = aj
	e = ah
	g = ai
	goto e
c:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+32))
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	r = ag
	e = ae
	g = af
	goto e
s:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	Fn8637(m, b+72, 19595324, 11, b+224)
	a = m.M
	d = b + 64
	goto c
r:
	n = 1
	goto t
u:
	o = 1
	goto w
v:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	Fn8637(m, b+112, 19595335, 15, b+224)
	a = m.M
	d = b + 104
	goto c
x:
	p = 1
	goto z
y:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	Fn8637(m, b+152, 19595350, 13, b+224)
	a = m.M
	d = b + 144
	goto c
o:
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn8562(m, g, an, ao)
	a = m.M
	goto a
n:
	am = m.G0
	c = am - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8589(m, 16780778, c+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, s, ac, ad, ae, af, l, t, A, ag, B, C, D, E, F int32
	var G, ah, u, v, H, I, J, ai, aj, ak, al, j, am, an, K, L int32
	var n, N, ao, ap, aq, ar, d, as, at, au, av, O, f, aw, ax, P int32
	var ay, e, Q, az, g, R, aA, S, aB, T, U, aC, V, o, aD, aE int32
	var aF, p, w, aG, aH, aI, aJ, aK, aL, aM, x, q, k, aN, aO, W int32
	var r, X, Y, aP, aQ, aR, h, Z, y, aS, aT, aU, z, aV, i, aW int32
	var c int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, aa int64
	_, _, _ = ag, aB, aS
	ab = m.G0
	b = ab - 160
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	if s <= -1 {
		goto h
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = s + 1
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if ad == ac {
		goto i
	}
	ae = 0
	af = m.G0
	l = af - 16
	m.G0 = l
	t = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if t == 1 {
		goto j
	}
	A = t
k:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(A)
	if t != 1 {
		goto a
	}
	ag = 0
	B = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(B)
	if B == C {
		goto l
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	if E == D {
		goto m
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[121]))
	ah = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = F
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(F)
	u = D
n:
	v = *(*int32)(unsafe.Add(a, uint32(G+u)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	if I != 0 {
		goto c
	}
	Fn2143(m, v)
	a = m.M
c:
	J = u + 4
	if E<<2 != J {
		u = J
		goto n
	}
	if ah == 0 {
		goto a
	}
	Fn12724(m, G)
	a = m.M
a:
	m.G0 = l + 16
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8621(m, b+88, 19596788, l1, l2, l3, b+4, 1)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if aX != 1 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	x = al
	q = ak
	k = aj
d:
	if x != 1 {
		goto p
	}
	if q != 0 {
		goto q
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aO + 88
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = k
	if r == aN {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto b
	}
	Fn2143(m, r)
	a = m.M
b:
	y = 0
e:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aT + -1
	m.G0 = b + 160
	return y
r:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	aW = m.G0
	c = aW - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19766692
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19764528
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 128
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aa)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aa)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 19766728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = m.G0
	i = aV - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(i))) = 19579859
	Fn11407(m, b+96)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8589(m, 16964439, i+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = m.G0
	z = aU - 16
	m.G0 = z
	if s != -1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, z+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = ae
	goto k
m:
	ai = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(ai)
	goto a
l:
	Fn10196(m, l+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = at
	y = Z
	goto e
o:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if an&32 != 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = K + 1
y:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
z:
	n = Fn12722(m, 8)
	a = m.M
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 20191392
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(N)
	Fn8637(m, b+16, 19595964, 5, b+88)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = aq
	q = ap
	k = ao
	goto d
x:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if au == 3 {
		P = 20515760
		goto A
	}
	av = m.G0
	O = 16
	f = av - O
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 19606668
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Fn8568(m, b+88, 20515720, 4624, 19579859, 6, f+4)
	a = m.M
	m.G0 = f + O
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	P = ax
A:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	e = b + 88
	Q = 0
	az = m.G0
	g = az - 48
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	if R == Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	w = Q
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	m.G0 = g + 48
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 1 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	Fn8594(m, b+48, aI, ay)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aJ != 1 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = aM
	q = aL
	k = aK
	goto d
w:
	ar = m.G0
	d = ar - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19760532
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19760612
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aA = *(*int32)(unsafe.Add(a, _consts[133]))
	if aA != 0 {
		goto g
	}
	S = Fn881(m, 16988856, 1)
	a = m.M
	if S == 0 {
		goto g
	}
	aB = 0
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	if T != 0 {
		goto C
	}
	U = S
D:
	*(*int32)(unsafe.Add(a, _consts[133])) = U
g:
	aC = 0
	V = *(*int32)(unsafe.Add(a, _consts[133]))
	if V == aC {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	w = 0
	goto f
C:
	U = T
	goto D
E:
	o = Fn4124(m)
	a = m.M
	if o == 0 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = *(*int32)(unsafe.Add(a, _consts[123]))
	if aE == 2 {
		goto G
	}
	Fn8559(m, g+47)
	a = m.M
G:
	aF = *(*int32)(unsafe.Add(a, _consts[124]))
	if aD == aF {
		goto H
	}
	Fn8560(m, g+8, o)
	a = m.M
I:
	p = g + 8
	aY = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a1
	w = 1
	goto f
H:
	Fn8565(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8561(m, g+8)
	a = m.M
	goto I
p:
	aR = m.G0
	h = aR - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8589(m, 16780778, h+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aP = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8562(m, q, aP, aQ)
	a = m.M
	y = 0
	goto e
u:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, n, al, e, am, an, ao, v, w, x, ap, aq, ar, as, y int32
	var t, z, A, h, at, au, av, aw, B, ax, ay, i, C, D, az, aA int32
	var aB, aC, E, aD, d, aE, aF, F, o, aG, aH, aI, aJ, j, G, H int32
	var aK, aL, aM, aN, p, I, aO, J, c, aP, q, aQ, f, aR, aS, aT int32
	var K, L, N, aU, aV, aW, aX, O, u, P, Q, k, aY, R, S, T int32
	var U, g, aZ, V, W, X, Y, a0, a1, Z, aa, ab, ac, ad, ae, l int32
	var r, af, s, ag, ah, ai, aj int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	_ = au
	ak = m.G0
	b = ak - 112
	m.G0 = b
	n = b + 8
	al = m.G0
	e = al - 48
	m.G0 = e
	am = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if am == 3 {
		v = 20515664
		goto m
	}
	Fn8581(m, e+8)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = ao
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == x {
		goto e
	}
	ap = Fn2626(m, w, x)
	a = m.M
	if ap != 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if aq == 3 {
		y = 20515664
		goto o
	}
	Fn8581(m, e+8)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar != 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = as
o:
	t = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
r:
	m.G0 = e + 48
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto s
	}
	g = h
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+60))
	V = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if 2 < V {
		goto t
	}
	W = 44
u:
	switch W + -28 {
	case 0, 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 67
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	if Y == 0 {
		goto f
	}
b:
	m.G0 = b + 112
	return
p:
	Fn8597(m, e+16, 19579541, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8597(m, e+16, 19579541, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	goto r
f:
	Fn2143(m, l1)
	a = m.M
	goto b
a:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	if aj != 0 {
		goto b
	}
	goto f
x:
	Fn8565(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = b + 72
	a8 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	Fn8809(m, b+8)
	a = m.M
	goto c
y:
	l = b + 72
	r = Fn12721(m, 8)
	a = m.M
	if r != 0 {
		goto z
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto h
	}
	Fn2143(m, k)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
	goto c
s:
	au = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	av = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 111
	if av == 2 {
		E = 20505084
		goto B
	}
	aw = 20505080
	B = b + 52
	ax = 0
	ay = m.G0
	i = ay - 32
	m.G0 = i
	C = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ax
	D = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	az = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a3
	aA = *(*int32)(unsafe.Add(a, _consts[137]))
	if aA != 2 {
		goto C
	}
	Fn4272(m, D)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = C
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if aC == aB {
		goto i
	}
	Fn8558(m)
	a = m.M
i:
	m.G0 = i + 32
	E = 20505084
B:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	d = Fn2166(m, l1, aD)
	a = m.M
	if d != 0 {
		goto D
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aF + 88
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if o == 0 {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, _consts[123]))
	if aH == 2 {
		goto E
	}
	aI = 0
	aJ = m.G0
	j = aJ - 16
	m.G0 = j
	G = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aI
	H = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 111
	aK = *(*int32)(unsafe.Add(a, _consts[123]))
	if aK != 2 {
		goto F
	}
	Fn4272(m, H)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = G
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if aM == aL {
		goto j
	}
	Fn8558(m)
	a = m.M
j:
	m.G0 = j + 16
E:
	aN = *(*int32)(unsafe.Add(a, _consts[124]))
	if aG == aN {
		goto x
	}
	p = b + 72
	I = 0
	aO = m.G0
	J = 48
	c = aO - J
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(I)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aP)
	Fn11410(m, c+36, c+47)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = a7
	m.G0 = c + J
	goto g
C:
	Fn8666(m, aw, i+8)
	a = m.M
	goto i
D:
	q = b + 52
	aQ = m.G0
	f = aQ - 48
	m.G0 = f
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if aR == 3 {
		K = 20515664
		goto G
	}
	Fn8581(m, f+8)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS != 0 {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = aT
G:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == N {
		goto k
	}
	aU = Fn2626(m, L, N)
	a = m.M
	if aU != 0 {
		goto k
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if aV == 3 {
		O = 20515664
		goto I
	}
	Fn8581(m, f+8)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aW != 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = aX
I:
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q))) = d
L:
	m.G0 = f + 48
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY != 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	Fn2143(m, d)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		g = k
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		g = k
		goto d
	}
	Fn2143(m, h)
	a = m.M
	g = k
	goto d
F:
	Fn11405(m, j+4)
	a = m.M
	goto j
J:
	Fn8597(m, f+16, 19579541, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8597(m, f+16, 19579541, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a0 < a1 {
		goto N
	}
	Fn8596(m, g)
	a = m.M
	goto a
t:
	W = V + -3
	goto u
N:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto a
	}
	Fn2143(m, g)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19766508
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(af)
	goto g
}
func Fn10090(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, h, v, aa, d, w, ab, ac, ad, y, z, e, ae, A, B int32
	var af, C, ag, D, E, ah, F, G, H, ai, i, I, J, K, j, k int32
	var l, n, aj, o, ak, al, L, p, am, an, ao, ap, f, N, O, aq int32
	var ar, as, at, q, P, au, Q, c, av, g, r, R, s, t, x, aw int32
	var u, ax, S, T, U, V, ay, W, X, Y int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	_ = ah
	Z = m.G0
	b = Z - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	v = b + 48
	aa = m.G0
	d = aa - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 20194384 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if ab&536870912 != 0 {
		goto c
	}
	ac = Fn2626(m, w, 20194384)
	a = m.M
	if ac != 0 {
		goto c
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	l = -1
f:
	m.G0 = d + 16
	if l < 0 {
		goto j
	}
	if l == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	Fn10183(m, b+8, b+4, 0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4721))<<32 | base.I64_extend_i32_u(b)
	Fn8586(m, b+48, 16871404, b+96)
	a = m.M
	o = Fn12722(m, 12)
	a = m.M
	if o != 0 {
		goto m
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8565(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	return
a:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto b
	}
	Fn2143(m, n)
	a = m.M
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	aK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(o))) = aK
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19579224
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	Fn9630(m, b+8)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10184(m, b+48, b+16)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw == -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4721))<<32 | base.I64_extend_i32_u(b)
	Fn8586(m, b+96, 16871404, b+88)
	a = m.M
	u = Fn12722(m, 12)
	a = m.M
	if u != 0 {
		goto p
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2
	goto b
j:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	L = al + 88
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	if p == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, _consts[123]))
	if an == 2 {
		goto r
	}
	ao = 0
	ap = m.G0
	f = ap - 16
	m.G0 = f
	N = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ao
	O = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 159
	aq = *(*int32)(unsafe.Add(a, _consts[123]))
	if aq != 2 {
		goto s
	}
	Fn4272(m, O)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = N
	as = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if as == ar {
		goto g
	}
	Fn8558(m)
	a = m.M
g:
	m.G0 = f + 16
r:
	at = *(*int32)(unsafe.Add(a, _consts[124]))
	if am == at {
		goto n
	}
	q = b + 120
	P = 0
	au = m.G0
	Q = 48
	c = au - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(av)
	Fn11410(m, c+36, c+47)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aC
	m.G0 = c + Q
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 120
	aD = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	goto b
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ad != 20226624 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if y != -1 {
		H = y
		goto h
	}
u:
	z = Fn2164(m, h)
	a = m.M
	if z != -1 {
		H = z
		goto h
	}
	e = Fn4124(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if ae == A {
		goto v
	}
	Fn4104(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	l = -1
	goto f
h:
	ai = Fn1780(m, l1, h, H, d+12)
	a = m.M
	if ai != -3 {
		goto w
	}
	j = 0
	k = -1
e:
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	l = k
	goto f
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 20194384 {
		goto x
	}
	D = 17038132
	E = A
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ah = Fn4102(m, E, D, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
	goto d
x:
	af = Fn2626(m, B, 20194384)
	a = m.M
	if af != 0 {
		goto z
	}
	C = 17038173
A:
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	D = C
	E = ag
	goto y
z:
	C = 17038132
	goto A
w:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		I = 0
		j = I
		k = I
		goto e
	}
	J = 1
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		j = i
		k = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	j = i
	k = J
	goto e
q:
	g = b + 120
	r = Fn12721(m, 8)
	a = m.M
	if r != 0 {
		goto B
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11405(m, f+4)
	a = m.M
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19766508
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(R)
	goto t
i:
	if x < 0 {
		goto C
	}
	T = 2
D:
	switch T {
	case 0, 1:
		goto a
	case 2:
		goto E
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto a
	}
	Fn2143(m, t)
	a = m.M
	goto a
p:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ax
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(u))) = aJ
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19579224
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	Fn9630(m, b+48)
	a = m.M
	goto i
o:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
E:
	if x == 0 {
		goto a
	}
	Fn12725(m, t)
	a = m.M
	goto a
C:
	T = x ^ -2147483648
	goto D
}
func Fn10111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, S, b, T, U, V, E, W, X, e, F, G, Y, Z, aa, ab int32
	var H, ac, ad, ae, d, c, I, af, t, q, ag, ah, ai, u, v, w int32
	var x, y, z, J, K, A, aj, ak, L, al, am, r, an, f, g, h int32
	var N, O, P, Q, i, j, k, l, n, o, R, ao, ap, aq, B, C int32
	var ar, as, at, au, av, aw, D, ax, ay, az, p int64
	_ = T
	s = 0
	S = m.G0
	b = S - 112
	m.G0 = b
	if l1 == s {
		goto h
	}
	T = 0
	ar = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ar
	U = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 111
	if U == 2 {
		H = 20507076
		goto i
	}
	V = 20507072
	E = b + 40
	W = 0
	X = m.G0
	e = X - 32
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = W
	G = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	Y = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = as
	Z = *(*int32)(unsafe.Add(a, _consts[139]))
	if Z != 2 {
		goto j
	}
	Fn4272(m, G)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = F
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if ab == aa {
		goto e
	}
	Fn8558(m)
	a = m.M
e:
	m.G0 = e + 32
	H = 20507076
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9332(m, b, ac, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
l:
	C = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	m.G0 = b + 112
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(B)
	C = 0
	goto f
m:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	C = 0
	goto f
j:
	Fn8666(m, V, e+8)
	a = m.M
	goto e
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		B = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = Fn3113(m, d, b)
	a = m.M
	if c != 0 {
		goto n
	}
	I = b + 64
	af = m.G0
	t = af - 16
	m.G0 = t
	q = Fn4124(m)
	a = m.M
	if q == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ah = *(*int32)(unsafe.Add(a, _consts[123]))
	if ah == 2 {
		goto p
	}
	Fn8559(m, t+15)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, _consts[124]))
	if ag == ai {
		goto q
	}
	Fn8560(m, I, q)
	a = m.M
r:
	m.G0 = t + 16
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		i = u
		j = w
		k = v
		l = x
		p = D
		n = y
		o = z
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		i = u
		j = w
		k = v
		l = x
		p = D
		n = y
		o = z
		goto a
	}
	Fn2143(m, d)
	a = m.M
	i = u
	j = w
	k = v
	l = x
	p = D
	n = y
	o = z
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	R = b + 93
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(ap)
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	switch A + -5 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 7:
		goto u
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+100)
	Fn8586(m, b, 16872290, b+40)
	a = m.M
	r = Fn12722(m, 12)
	a = m.M
	if r == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = an
	az = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(r))) = az
	f = A
	g = r
	h = 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto g
	}
	Fn2143(m, d)
	a = m.M
	if h == 0 {
		B = f
		goto b
	}
	P = 0
	i = P
	j = g
	k = 19579144
	l = 1
	p = 0
	n = s
	o = P
	goto a
q:
	Fn8565(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8561(m, I)
	a = m.M
	goto r
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if al^1701211753|(am^114) != 0 {
		goto c
	}
	f = 2
	g = c
	h = 0
	goto d
u:
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
	if base.B2i32(ax^7162257679030446445|(ay^1935961711) == 0) == 0 {
		goto c
	}
	f = 1
	g = c
	h = 0
	goto d
t:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+3)))
	if aj^1868785011|(ak^1935961711) != 0 {
		goto c
	}
	L = 0
	f = L
	g = c
	h = L
	goto d
g:
	if h == 0 {
		B = f
		goto b
	}
	Q = 0
	i = Q
	j = g
	k = 19579144
	l = 1
	p = 0
	n = s
	o = Q
	goto a
}
func Fn10112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, i, t, ae, d, u, af, ag, ah, x, y, e, ai, z, A int32
	var aj, B, ak, C, D, al, E, F, G, am, j, H, I, J, k, l int32
	var n, f, an, o, ao, ap, K, p, aq, ar, as, at, g, L, N, au int32
	var av, aw, ax, q, O, ay, P, c, az, h, r, Q, s, aA, v, R int32
	var S, T, U, V, w, W, X, aB, Y, Z, aa, ab int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, ac, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT int64
	_ = al
	ad = m.G0
	b = ad - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	t = b + 8
	ae = m.G0
	d = ae - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20194384 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if af&536870912 != 0 {
		goto c
	}
	ag = Fn2626(m, u, 20194384)
	a = m.M
	if ag != 0 {
		goto c
	}
	Fn4146(m, 16961811, 2568)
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
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10156(m, b+8, f, 0, 1)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an == -1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4721))<<32 | base.I64_extend_i32_u(b+4)
	Fn8586(m, b+48, 16937458, b+64)
	a = m.M
	o = Fn12722(m, 12)
	a = m.M
	if o != 0 {
		goto n
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8565(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 160
	return
g:
	Fn2143(m, f)
	a = m.M
	goto a
b:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto a
	}
	goto g
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB
	aT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19579224
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	Fn9630(m, b+8)
	a = m.M
	goto b
m:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	ac = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	if base.I32_wrap_i64(ac) != 2 {
		goto p
	}
	Fn8846(m, b+72, b+48|4)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 1 {
		goto q
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	if S != 0 {
		goto h
	}
	Fn2143(m, v)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U == 0 {
		goto g
	}
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	goto a
k:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	K = ap + 88
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	if p == 0 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ar = *(*int32)(unsafe.Add(a, _consts[123]))
	if ar == 2 {
		goto s
	}
	as = 0
	at = m.G0
	g = at - 16
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = as
	N = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 159
	au = *(*int32)(unsafe.Add(a, _consts[123]))
	if au != 2 {
		goto t
	}
	Fn4272(m, N)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = L
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if aw == av {
		goto i
	}
	Fn8558(m)
	a = m.M
i:
	m.G0 = g + 16
s:
	ax = *(*int32)(unsafe.Add(a, _consts[124]))
	if aq == ax {
		goto o
	}
	q = b + 120
	O = 0
	ay = m.G0
	P = 48
	c = ay - P
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(O)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(az)
	Fn11410(m, c+36, c+47)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aF
	m.G0 = c + P
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 120
	aG = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	goto a
c:
	ah = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ah != 20226624 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if x != -1 {
		G = x
		goto j
	}
v:
	y = Fn2164(m, i)
	a = m.M
	if y != -1 {
		G = y
		goto j
	}
	e = Fn4124(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if ai == z {
		goto w
	}
	Fn4104(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	n = -1
	goto f
j:
	am = Fn1780(m, l1, i, G, d+12)
	a = m.M
	if am != -3 {
		goto x
	}
	k = 0
	l = -1
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	n = l
	goto f
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A != 20194384 {
		goto y
	}
	C = 17038132
	D = z
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	al = Fn4102(m, D, C, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
	goto d
y:
	aj = Fn2626(m, A, 20194384)
	a = m.M
	if aj != 0 {
		goto A
	}
	B = 17038173
B:
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	C = B
	D = ak
	goto z
A:
	B = 17038132
	goto B
x:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		H = 0
		k = H
		l = H
		goto e
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		k = j
		l = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	k = j
	l = I
	goto e
r:
	h = b + 120
	r = Fn12721(m, 8)
	a = m.M
	if r != 0 {
		goto C
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11405(m, g+4)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19766508
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	goto u
q:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	if X != 0 {
		goto b
	}
	Fn2143(m, w)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	V = b + 8 | 4
	aP = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aQ
	goto b
}
func Fn10121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, A, j, p, B, C, c, q, W, X, r, D, Y, e, E int32
	var F, s, Z, G, aa, ab, d, ac, g, ad, t, k, h, H, u, I int32
	var J, l, K, i, L, v, w, n, x, y, o, N, O, ae, f, z int32
	var P, af, ag, ah, Q, R, S, T, U int32
	var ai, aj, ak, al, am, an, ao int64
	V = m.G0
	b = V - 80
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(j) < uint32(B) {
		goto g
	}
	C = B
h:
	if uint32(C) <= uint32(A) {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = b + 56
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = A
	D = 0
i:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	e = *(*int32)(unsafe.Add(a, uint32(Y+r<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
j:
	F = 1
	s = r + F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn9797(m, b+40, b+32, Z, W)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G != F {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = aa
	y = ab
	o = D
l:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	if G == 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	if al == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ae == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if z == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 0 {
		goto o
	}
	m.T0[P].(func(*base.Module, int32))(m, z)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 0 {
		Fn12725(m, z)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(x)<<32 | base.I64_extend_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
p:
	m.G0 = b + 80
	return
q:
	U = 4
	Fn11116(m, U, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8566(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto p
g:
	C = j
	goto h
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac != 56 {
		goto u
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if g != 0 {
		goto v
	}
	l = 4
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K + -1
	if K != 1 {
		w = l
		n = g
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Fn9745(m, i+8)
	a = m.M
	if i == -1 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L + -1
	if L != 1 {
		goto f
	}
	Fn12724(m, i)
	a = m.M
f:
	w = l
	n = g
e:
	x = n
	y = w
	o = n
	goto l
u:
	v = Fn12722(m, 4)
	a = m.M
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	w = v
	n = 1
	goto e
v:
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	t = g << 2
	k = Fn12722(m, t)
	a = m.M
	if k == 0 {
		goto s
	}
	h = 0
	H = g
w:
	if t == h {
		l = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad+h)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
	if I <= -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k+h))) = u
	J = H + -1
	if J != 0 {
		h = h + 4
		H = J
		goto w
	}
	l = k
	goto d
m:
	if uint32(o) < 4294967294 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(j) < uint32(S) {
		goto x
	}
	T = S
y:
	if uint32(s) < uint32(T) {
		r = s
		D = o
		goto i
	}
	goto b
n:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[117]))
	if !(ag < ah) {
		Fn8596(m, f)
		a = m.M
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
	goto a
x:
	T = j
	goto y
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var B, b, c, f, g, C, d, h, i, D, e, j, k, E int32
	var F, l, n, o, p, q, G, r, s, t, u, v, H, w, x, y int64
	var z, A int64
	_, _, _ = C, D, E
	B = m.G0
	b = B - 48
	m.G0 = b
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto b
	}
	c = Fn12722(m, 72)
	a = m.M
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	C = 0
	l = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	o = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	p = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	q = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 48
	return
e:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if base.F64_ne(base.F64_sub(l2, base.F64_trunc(l2)), float64(0)) != 0 {
		goto g
	}
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_trunc_sat_f64_s(l2)
		goto a
	}
	e = Fn12722(m, 72)
	a = m.M
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	k = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = H
	E = 0
	w = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	y = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = y
	z = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = z
	A = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	i = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	D = 0
	r = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = s
	t = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
	u = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	v = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
}
func Fn10329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, b, aF, aG, ak, aH, aI, aJ, bi, bj, ad, k, aK, ae, aL, aM int32
	var ax, aN, aO, bk, bl, ay, az, aA, aP, aQ, aR, aS, aT, aB, al, aU int32
	var aV, bm, aW, am, aX, aY, bn, aZ, bo, a0, a1, a2, a3 int32
	var bp, a4, bq, br, aC, a5, a6, bs, bt, bu, bv, an, ao, af, ag, t int64
	var u, v, w, x, y, z, ah, ai, l, bw, bx, by, d, A, B, C int64
	var D, E, F, G, bz, bA, e, n, bB, a7, bC, f, H, I, J, K int64
	var L, N, O, a8, bD, g, o, a9, ba, bE, h, P, Q, R, S, T int64
	var U, V, bF, i, p, bb, s, aj, ap, aq, ar, as, at, au, av, q int64
	var j, W, X, Y, Z, aa, ab, ac, c, r, bc, bd, aD, be, bf, aw int64
	var bg, aE, bG int64
	_ = bj
	bh = m.G0
	b = bh - 32
	m.G0 = b
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	aC = (a4 + base.I64_extend_i32_u(l2)) * 6364136223846793005
	if 8 < uint32(l2) {
		goto e
	}
	if 1 < uint32(l2) {
		goto f
	}
	a5 = 0
	if l2 != 1 {
		an = a5
		ao = a5
		goto a
	}
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	an = a6
	ao = a6
a:
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = af ^ an
	t = 56
	u = 65280
	v = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ai = ah ^ ao
	l = (ag<<(uint(t)%64) | ag&u<<(uint(v)%64) | (ag&w<<(uint(x)%64) | ag&y<<(uint(z)%64)) | (int64(uint64(af)>>(uint(z)%64))&y | int64(uint64(af)>>(uint(x)%64))&w | (int64(uint64(af)>>(uint(v)%64))&u | int64(uint64(af)>>(uint(t)%64))))) * (ai ^ -1)
	bw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	s = base.I64_rotl(l<<(uint(t)%64)|l&u<<(uint(v)%64)|(l&w<<(uint(x)%64)|l&y<<(uint(z)%64))|(int64(uint64(l)>>(uint(z)%64))&y|int64(uint64(l)>>(uint(x)%64))&w|(int64(uint64(l)>>(uint(v)%64))&u|int64(uint64(l)>>(uint(t)%64))))^(bw+aC)^(ai<<(uint(t)%64)|ai&u<<(uint(v)%64)|(ai&w<<(uint(x)%64)|ai&y<<(uint(z)%64))|(int64(uint64(ah)>>(uint(z)%64))&y|int64(uint64(ah)>>(uint(x)%64))&w|(int64(uint64(ah)>>(uint(v)%64))&u|int64(uint64(ah)>>(uint(t)%64)))))*ag, int64(23))
b:
	aj = s ^ 255
	ap = 56
	aq = 65280
	ar = 40
	as = 16711680
	at = 24
	au = 4278190080
	av = 8
	q = (aj<<(uint(ap)%64) | aj&aq<<(uint(ar)%64) | (aj&as<<(uint(at)%64) | aj&au<<(uint(av)%64)) | (int64(uint64(s)>>(uint(av)%64))&au | int64(uint64(s)>>(uint(at)%64))&as | (int64(uint64(s)>>(uint(ar)%64))&aq | int64(uint64(s)>>(uint(ap)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q<<(uint(ap)%64) | q&aq<<(uint(ar)%64) | (q&as<<(uint(at)%64) | q&au<<(uint(av)%64)) | (int64(uint64(q)>>(uint(av)%64))&au | int64(uint64(q)>>(uint(at)%64))&as | (int64(uint64(q)>>(uint(ar)%64))&aq | int64(uint64(q)>>(uint(ap)%64)))) ^ aj*3278503208170049880
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = (c<<(uint(W)%64) | c&X<<(uint(Y)%64) | (c&Z<<(uint(aa)%64) | c&ab<<(uint(ac)%64)) | (int64(uint64(c)>>(uint(ac)%64))&ab | int64(uint64(c)>>(uint(aa)%64))&Z | (int64(uint64(c)>>(uint(Y)%64))&X | int64(uint64(c)>>(uint(W)%64))))) * (j ^ -1)
	bc = base.I64_rotl((j<<(uint(W)%64)|j&X<<(uint(Y)%64)|(j&Z<<(uint(aa)%64)|j&ab<<(uint(ac)%64))|(int64(uint64(j)>>(uint(ac)%64))&ab|int64(uint64(j)>>(uint(aa)%64))&Z|(int64(uint64(j)>>(uint(Y)%64))&X|int64(uint64(j)>>(uint(W)%64)))))*c^(r<<(uint(W)%64)|r&X<<(uint(Y)%64)|(r&Z<<(uint(aa)%64)|r&ab<<(uint(ac)%64))|(int64(uint64(r)>>(uint(ac)%64))&ab|int64(uint64(r)>>(uint(aa)%64))&Z|(int64(uint64(r)>>(uint(Y)%64))&X|int64(uint64(r)>>(uint(W)%64))))), c)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bi != 0 {
		goto g
	}
	bj = Fn10338(m, l0, 1, l0+16)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = int64(uint64(bc) >> 25)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = 0
	ae = ad & base.I32_wrap_i64(bc)
	aL = aK
	aM = aK
	ax = 0
h:
	aD = *(*int64)(unsafe.Add(a, uint32(k+ae)))
	be = aD ^ bd&127*72340172838076673
	bf = (be ^ -1) & (be + -72340172838076673) & -9187201950435737472
	if bf == 0 {
		goto i
	}
	aw = bf
j:
	aN = 3
	aO = k - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aw)))>>(uint(aN)%32))+ae)&ad<<(uint(aN)%32)
	bk = *(*int32)(unsafe.Add(a, uint32(aO+-4)))
	if l2 != bk {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aO+-8)))
	ay = 0
	if l2 == ay {
		aB = ay
		goto c
	}
	az = l1
	aA = bl
	aP = l2
l:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aQ != aR {
		goto m
	}
	aS = 1
	aT = aP + -1
	if aT != 0 {
		az = az + aS
		aA = aA + aS
		aP = aT
		goto l
	}
	aB = ay
c:
	if aB == 0 {
		goto d
	}
k:
	bg = (aw + -1) & aw
	if bg != 0 {
		aw = bg
		goto j
	}
i:
	aE = aD & -9187201950435737472
	if aL == 1 {
		al = ax
		goto n
	}
	if aE == 0 {
		goto o
	}
	al = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aE)))>>3) + ae) & ad
n:
	if aE&(aD<<1) != 0 {
		goto p
	}
	a1 = 1
	a2 = al
q:
	a3 = aM + 8
	ae = (a3 + ae) & ad
	aL = a1
	aM = a3
	ax = a2
	goto h
e:
	if 16 < uint32(l2) {
		goto r
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)))
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = bx ^ by
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l1+l2+-8)))
	e = bz ^ bA
	n = (d<<(uint(A)%64) | d&B<<(uint(C)%64) | (d&D<<(uint(E)%64) | d&F<<(uint(G)%64)) | (int64(uint64(d)>>(uint(G)%64))&F | int64(uint64(d)>>(uint(E)%64))&D | (int64(uint64(d)>>(uint(C)%64))&B | int64(uint64(d)>>(uint(A)%64))))) * (e ^ -1)
	bB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	s = base.I64_rotl(n<<(uint(A)%64)|n&B<<(uint(C)%64)|(n&D<<(uint(E)%64)|n&F<<(uint(G)%64))|(int64(uint64(n)>>(uint(G)%64))&F|int64(uint64(n)>>(uint(E)%64))&D|(int64(uint64(n)>>(uint(C)%64))&B|int64(uint64(n)>>(uint(A)%64))))^(bB+aC)^(e<<(uint(A)%64)|e&B<<(uint(C)%64)|(e&D<<(uint(E)%64)|e&F<<(uint(G)%64))|(int64(uint64(e)>>(uint(G)%64))&F|int64(uint64(e)>>(uint(E)%64))&D|(int64(uint64(e)>>(uint(C)%64))&B|int64(uint64(e)>>(uint(A)%64)))))*d, int64(23))
	goto b
f:
	aF = l1 + l2
	if !(3 < uint32(l2)) {
		bs = int64(*(*uint8)(unsafe.Add(a, uint32(aF+-1))))
		bt = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
		an = bt
		ao = bs
		goto a
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(aF+-4))))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	an = bv
	ao = bu
	goto a
r:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	aG = l1 + l2 + -16
	bC = *(*int64)(unsafe.Add(a, uint32(aG)))
	f = a7 ^ bC
	H = 56
	I = 65280
	J = 40
	K = 16711680
	L = 24
	N = 4278190080
	O = 8
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	g = a8 ^ bD
	o = (f<<(uint(H)%64) | f&I<<(uint(J)%64) | (f&K<<(uint(L)%64) | f&N<<(uint(O)%64)) | (int64(uint64(f)>>(uint(O)%64))&N | int64(uint64(f)>>(uint(L)%64))&K | (int64(uint64(f)>>(uint(J)%64))&I | int64(uint64(f)>>(uint(H)%64))))) * (g ^ -1)
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ak = l1
	aH = l2
	ba = base.I64_rotl(o<<(uint(H)%64)|o&I<<(uint(J)%64)|(o&K<<(uint(L)%64)|o&N<<(uint(O)%64))|(int64(uint64(o)>>(uint(O)%64))&N|int64(uint64(o)>>(uint(L)%64))&K|(int64(uint64(o)>>(uint(J)%64))&I|int64(uint64(o)>>(uint(H)%64))))^(a9+aC)^(g<<(uint(H)%64)|g&I<<(uint(J)%64)|(g&K<<(uint(L)%64)|g&N<<(uint(O)%64))|(int64(uint64(g)>>(uint(O)%64))&N|int64(uint64(g)>>(uint(L)%64))&K|(int64(uint64(g)>>(uint(J)%64))&I|int64(uint64(g)>>(uint(H)%64)))))*f, int64(23))
s:
	bE = *(*int64)(unsafe.Add(a, uint32(ak)))
	h = a7 ^ bE
	P = 56
	Q = 65280
	R = 40
	S = 16711680
	T = 24
	U = 4278190080
	V = 8
	bF = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	i = a8 ^ bF
	p = (h<<(uint(P)%64) | h&Q<<(uint(R)%64) | (h&S<<(uint(T)%64) | h&U<<(uint(V)%64)) | (int64(uint64(h)>>(uint(V)%64))&U | int64(uint64(h)>>(uint(T)%64))&S | (int64(uint64(h)>>(uint(R)%64))&Q | int64(uint64(h)>>(uint(P)%64))))) * (i ^ -1)
	bb = base.I64_rotl(p<<(uint(P)%64)|p&Q<<(uint(R)%64)|(p&S<<(uint(T)%64)|p&U<<(uint(V)%64))|(int64(uint64(p)>>(uint(V)%64))&U|int64(uint64(p)>>(uint(T)%64))&S|(int64(uint64(p)>>(uint(R)%64))&Q|int64(uint64(p)>>(uint(P)%64))))^(ba+a9)^(i<<(uint(P)%64)|i&Q<<(uint(R)%64)|(i&S<<(uint(T)%64)|i&U<<(uint(V)%64))|(int64(uint64(i)>>(uint(V)%64))&U|int64(uint64(i)>>(uint(T)%64))&S|(int64(uint64(i)>>(uint(R)%64))&Q|int64(uint64(i)>>(uint(P)%64)))))*h, int64(23))
	aI = 16
	aJ = aH + -16
	if uint32(aI) < uint32(aJ) {
		ak = ak + aI
		aH = aJ
		ba = bb
		goto s
	}
	s = bb
	goto b
o:
	a1 = 0
	a2 = ax
	goto q
d:
	m.G0 = b + 32
	return
m:
	aB = aQ - aR
	goto c
p:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(k+al))))
	if aU < 0 {
		aW = aU
		am = al
		goto t
	}
	bG = *(*int64)(unsafe.Add(a, uint32(k)))
	aV = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bG&-9187201950435737472))) >> 3)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k+aV))))
	aW = bm
	am = aV
t:
	aX = base.I32_wrap_i64(bd) & 127
	*(*uint8)(unsafe.Add(a, uint32(k+am))) = uint8(aX)
	aY = -8
	*(*uint8)(unsafe.Add(a, uint32(k+(am+aY)&ad+8))) = uint8(aX)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn - aW&aZ
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bo + aZ
	a0 = k - am<<3
	*(*int32)(unsafe.Add(a, uint32(a0+aY))) = l1
	*(*int32)(unsafe.Add(a, uint32(a0+-4))) = l2
	goto d
}
func Fn10429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, x, n, y, Y, z, A, Z, aa, B, i, ab, ac, C, ad int32
	var f, D, ae, j, E, af, F, ag, G, H, ah, I, o, ai, aj, ak int32
	var p, u, al, am, an, ao, e, ap, g, J, aq, k, K, ar, L, as int32
	var N, O, at, P, q, au, av, aw, r, v, ax, ay, w, Q, R, s int32
	var S, t, T, U, az, l, aA, c, aB, d, h int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, V, aT, aU, aV, aW, W int64
	_, _ = ag, as
	X = m.G0
	b = X - 112
	m.G0 = b
	if l1 != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	x = l2 >> 31
	if l2^x-x < 86400 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4663))<<32 | base.I64_extend_i32_u(b+40)
	Fn8586(m, b+72, 16777763, b)
	a = m.M
	n = Fn12722(m, 12)
	a = m.M
	if n != 0 {
		goto h
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 112
	return
g:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if Z == 3 {
		C = 20515760
		goto i
	}
	aa = m.G0
	B = 16
	i = aa - B
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 19606668
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	Fn8568(m, b+72, 20515720, 4624, 19579859, 6, i+4)
	a = m.M
	m.G0 = i + B
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = ac
i:
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	f = b + 72
	D = 0
	ae = m.G0
	j = ae - 48
	m.G0 = j
	E = *(*int32)(unsafe.Add(a, _consts[133]))
	if E == D {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	u = D
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	m.G0 = j + 48
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	Fn8594(m, b, an, ad)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao != 1 {
		goto m
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	h = 1
	goto a
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(n))) = aC
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19579224
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(z)
	h = A
	goto a
f:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	h = y
	goto a
n:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	h = 0
	goto a
p:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aB = m.G0
	d = aB - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = 19766692
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19764528
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	W = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(W)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(W)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 19766728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aA = m.G0
	c = aA - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19766692
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19764528
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 40
	V = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(V)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(V)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 19766728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = m.G0
	l = az - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(l))) = 19579859
	Fn11407(m, b+80)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l)
	Fn8589(m, 16964439, l+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	af = *(*int32)(unsafe.Add(a, _consts[133]))
	if af != 0 {
		goto c
	}
	F = Fn881(m, 16988856, 1)
	a = m.M
	if F == 0 {
		goto c
	}
	ag = 0
	G = *(*int32)(unsafe.Add(a, _consts[133]))
	if G != 0 {
		goto q
	}
	H = F
r:
	*(*int32)(unsafe.Add(a, _consts[133])) = H
c:
	ah = 0
	I = *(*int32)(unsafe.Add(a, _consts[133]))
	if I == ah {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	u = 0
	goto b
q:
	H = G
	goto r
s:
	o = Fn4124(m)
	a = m.M
	if o == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, _consts[123]))
	if aj == 2 {
		goto u
	}
	Fn8559(m, j+47)
	a = m.M
u:
	ak = *(*int32)(unsafe.Add(a, _consts[124]))
	if ai == ak {
		goto v
	}
	Fn8560(m, j+8, o)
	a = m.M
w:
	p = j + 8
	aD = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aG
	u = 1
	goto b
v:
	Fn8565(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8561(m, j+8)
	a = m.M
	goto w
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	ap = Fn9713(m, e)
	a = m.M
	if ap != 0 {
		goto o
	}
	g = b + 72
	J = 0
	aq = m.G0
	k = aq - 48
	m.G0 = k
	K = *(*int32)(unsafe.Add(a, _consts[133]))
	if K == J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	v = J
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	m.G0 = k + 48
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 1 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
y:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
z:
	s = Fn12722(m, 8)
	a = m.M
	if s == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		h = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		h = t
		goto a
	}
	Fn2143(m, e)
	a = m.M
	h = t
	goto a
x:
	ar = *(*int32)(unsafe.Add(a, _consts[133]))
	if ar != 0 {
		goto e
	}
	L = Fn881(m, 16988856, 1)
	a = m.M
	if L == 0 {
		goto e
	}
	as = 0
	N = *(*int32)(unsafe.Add(a, _consts[133]))
	if N != 0 {
		goto A
	}
	O = L
B:
	*(*int32)(unsafe.Add(a, _consts[133])) = O
e:
	at = 0
	P = *(*int32)(unsafe.Add(a, _consts[133]))
	if P == at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	v = 0
	goto d
A:
	O = N
	goto B
C:
	q = Fn4124(m)
	a = m.M
	if q == 0 {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = *(*int32)(unsafe.Add(a, _consts[123]))
	if av == 2 {
		goto E
	}
	Fn8559(m, k+47)
	a = m.M
E:
	aw = *(*int32)(unsafe.Add(a, _consts[124]))
	if au == aw {
		goto F
	}
	Fn8560(m, k+8, q)
	a = m.M
G:
	r = k + 8
	aL = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aO
	v = 1
	goto d
F:
	Fn8565(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8561(m, k+8)
	a = m.M
	goto G
}
func Fn10710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, v, N, i, p, f, j, k, c, w, x, q, O, P int32
	var y, g, d, z, A, r, Q, e, s, B, R, C, t, S, T, U int32
	var V, D, W, u, h, E, l, X, Y, F, G, Z, aa, ab, ac, ad int32
	var n, ae, af, H, I int32
	var J, o, ag, ah, ai, aj, ak int64
	K = m.G0
	b = K - 16
	m.G0 = b
	Fn9683(m, b, l2)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = int64(uint64(J) >> 32)
	f = base.I32_wrap_i64(o)
	j = base.I32_wrap_i64(J)
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = v + 56
	w = p * 72
	x = 0
g:
	switch i {
	default:
	case 1:
		goto h
	case 2:
		g = j
		d = x
		goto b
	}
	if base.B2i32(o == 0) == 0 {
		goto i
	}
	g = 1
	d = f
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == -1 {
		goto j
	}
	A = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	if r != z {
		goto d
	}
	Q = m.G0
	e = Q - 16
	m.G0 = e
	s = 4
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = B << 1
	if uint32(s) < uint32(C) {
		goto k
	}
	t = s
l:
	Fn8631(m, e+s, B, R, t, 8, 16)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8629(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ab {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto a
	}
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, aa)
	a = m.M
	goto a
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[117]))
	if X < Y {
		goto r
	}
	Fn8596(m, l)
	a = m.M
	goto a
s:
	Fn8566(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8589(m, 19766924, 145, 19620888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8566(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch i {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
v:
	goto c
h:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[117]))
	if P <= O {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		g = j
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	g = j
	d = k
	goto b
i:
	q = Fn12722(m, f)
	a = m.M
	if q == 0 {
		goto u
	}
	if f == 0 {
		goto w
	}
	base.MemoryCopy(m, q, j, f)
w:
	g = q
	d = f
	goto b
e:
	E = w + -72
	if E != 0 {
		c = c + 72
		w = E
		x = d
		goto g
	}
	goto v
j:
	h = Fn12722(m, 48)
	a = m.M
	if h == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = o<<32 | base.I64_extend_i32_u(g)
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = r + 1
	D = 4
	W = *(*int32)(unsafe.Add(a, uint32(c+D)))
	u = W + r<<(uint(D)%32)
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = o<<32 | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	goto e
k:
	t = C
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	m.G0 = e + 16
	goto d
r:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto a
	}
	Fn2143(m, l)
	a = m.M
	goto a
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[117]))
	if ae < af {
		goto x
	}
	Fn8596(m, n)
	a = m.M
	goto a
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, ad)
	a = m.M
	goto a
x:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto a
	}
	Fn2143(m, n)
	a = m.M
	goto a
}
func Fn10811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, X, r, s, g, t, u, v, c, Y, Z, w, x, h, y, z int32
	var A, e, B, d, k, C, l, n, D, E, F, o, G, aa, H, p int32
	var q, I, J, i, K, L, N, O, P, Q, R, f, ab, b, S, j int32
	var ac, T, U int32
	var V, ad int64
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if X&4 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	if 1073741823 < r {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = r + 1
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
h:
	g = Fn12722(m, 8)
	a = m.M
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 20217248
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	return
j:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v != 3 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if Z&32 != 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = w + 1
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
o:
	h = Fn12722(m, 8)
	a = m.M
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 20191392
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	return
a:
	return
c:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	R = 8
	f = l0 + R
	ab = m.G0
	b = ab - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	V = base.I64_extend_i32_u(int32(4630)) << 32
	S = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V | base.I64_extend_i32_u(b+S)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V | base.I64_extend_i32_u(b+R)
	Fn8586(m, b+36, 16778685, b+16)
	a = m.M
	j = Fn12721(m, S)
	a = m.M
	if j != 0 {
		goto q
	}
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
r:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
s:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 20214736 {
		goto c
	}
	C = 20214736
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto t
	}
	n = k
u:
	if n != C {
		goto v
	}
	q = 1
d:
	if q != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[156]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = I + 1
w:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
x:
	i = Fn12722(m, 8)
	a = m.M
	if i == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 20214736
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
	return
b:
	q = p
	goto d
t:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if F < 1 {
		p = E
		goto b
	}
	o = l + 16
	G = F
y:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa == C {
		goto z
	}
	H = G + -1
	if H == 0 {
		p = E
		goto b
	}
	o = o + 4
	G = H
	goto y
A:
	p = 0
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if D != 0 {
		n = D
		goto u
	}
	goto A
z:
	q = 1
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766676
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
	m.G0 = b + 48
	goto B
}
func Fn10899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, d, B, C, an, s, o, D, ao, E, F, u, g, k, q int32
	var ap, G, v, aq, H, ar, c, e, n, I, as, at, J, h, i, j int32
	var p, K, L, w, N, O, P, Q, R, S, T, au, U, V, W, X int32
	var x, l, Y, av, aw, t, r, ax, ay, az, y, z, aA, aB, aC, f int32
	var Z, aa, aD int32
	var aE, ab, ac, ad, ae, af, aF, aG, aH, aI, ag, ah, ai, aj, ak int64
	var al, aJ, A float64
	_, _ = an, aD
	am = m.G0
	b = am - 96
	m.G0 = b
	if l1 != 1 {
		goto j
	}
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B + 1
l:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	C = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aE
	an = 0
	ab = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = b + 96
	return
m:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = Fn12722(m, 72)
	a = m.M
	if f == 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	aa = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	aI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aI
	aD = 0
	ag = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
k:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9634(m, b+48, l2)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D != -1 {
		ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
		aF = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(b)+68))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(b)+60))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aH
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		goto e
	}
	E = b + 8
	F = 0
	u = o + s
	if s != 0 {
		goto o
	}
	h = o
	i = F
	j = 0
a:
	if h == u {
		t = i
		r = j
		goto g
	}
	p = u
p:
	K = -1
	L = p + K
	w = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if K < w {
		x = L
		l = w
		goto q
	}
	N = p + -2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = base.I32_extend8_s(O)
	if P < -64 {
		goto r
	}
	W = N
	X = O & 31
s:
	x = W
	l = X<<6 | w&63
q:
	if uint32(l+-9) < 5 {
		goto c
	}
	if l == 32 {
		goto c
	}
	if uint32(l) < 133 {
		goto b
	}
	Y = int32(uint32(l) >> 8)
	switch Y + -22 {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto u
	case 26:
		goto v
	default:
	}
	if Y != 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l&255)+uint32(_consts[167]))))
	if aw&1 == 0 {
		goto b
	}
c:
	if h != x {
		p = x
		goto p
	}
	t = i
	r = j
g:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = t - r
	*(*int32)(unsafe.Add(a, uint32(E))) = o + r
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10626(m, b+16, ax, ay)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if az != 1 {
		goto w
	}
	Fn10194(m, b+36, o, s)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y == -1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10626(m, b+48, z, aA)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aB == 0 {
		goto x
	}
	if y == 0 {
		goto f
	}
	Fn12725(m, z)
	a = m.M
	goto f
o:
	g = o
	k = F
y:
	q = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if q <= -1 {
		goto z
	}
	c = g + 1
	e = q & 255
h:
	n = c - g + k
	if uint32(e+-9) < 5 {
		goto d
	}
	if e == 32 {
		goto d
	}
	if uint32(e) < 133 {
		h = c
		i = n
		j = k
		goto a
	}
	I = int32(uint32(e) >> 8)
	switch I + -22 {
	case 0:
		goto A
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		h = c
		i = n
		j = k
		goto a
	case 10:
		goto B
	case 26:
		goto C
	default:
	}
	if I != 0 {
		h = c
		i = n
		j = k
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[167]))))
	if as&1 == 0 {
		h = c
		i = n
		j = k
		goto a
	}
d:
	if c != u {
		g = c
		k = n
		goto y
	}
	J = 0
	t = J
	r = J
	goto g
z:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	G = ap & 63
	v = q & 31
	if !(4294967263 < uint32(q)) {
		c = g + 2
		e = v<<6 | G
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	H = G<<6 | aq&63
	if !(4294967280 <= uint32(q)) {
		c = g + 3
		e = H | v<<12
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	c = g + 4
	e = H<<6 | ar&63 | v<<18&1835008
	goto h
B:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[167]))))
	if at&2 == 0 {
		h = c
		i = n
		j = k
		goto a
	}
	goto d
C:
	if e != 12288 {
		h = c
		i = n
		j = k
		goto a
	}
	goto d
A:
	if e != 5760 {
		h = c
		i = n
		j = k
		goto a
	}
	goto d
D:
	t = i - h + p
	r = j
	goto g
r:
	Q = p + -3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = base.I32_extend8_s(R)
	if S < -64 {
		goto E
	}
	U = Q
	V = R & 15
F:
	W = U
	X = V<<6 | P&63
	goto s
E:
	T = p + -4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = T
	V = au&7<<6 | S&63
	goto F
b:
	goto D
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l&255)+uint32(_consts[167]))))
	if av&2 != 0 {
		goto c
	}
	goto b
v:
	if l == 12288 {
		goto c
	}
	goto b
t:
	if l == 5760 {
		goto c
	}
	goto b
i:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
w:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+24))
	A = aJ
	goto i
x:
	al = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		A = al
		goto i
	}
	Fn12725(m, z)
	a = m.M
	A = al
	goto i
}
func Fn10980(m *base.Module, l0 int32) int32 {
	a := m.M
	var gk, b, a6, gl, gm, gn, gp, ah, a7, b8, gq, b9, ca, cb, cc, cd int32
	var ce, gr, a8, a9, cf, cg, ch, gs, c, k, l, gt, ai, S, gu, aj int32
	var C, ak, T, ci, al, cj, ba, bb, am, ck, D, an, gv, d, n, o int32
	var gw, ao, U, gx, ap, E, aq, V, cl, ar, cm, bc, bd, as, cn, F int32
	var at, co, gy, j, gz, gA, W, be, p, gB, cp, au, av, G, q, gC int32
	var gD, cq, cr, gE, gF, gG, bf, e, r, s, gH, aw, X, gI, ax, H int32
	var ay, Y, cs, az, ct, bg, bh, aA, cu, I, aB, cv, f, t, u, gJ int32
	var aC, Z, gK, aD, J, aE, aa, cw, aF, cx, bi, bj, aG, cy, K, aH int32
	var gL, bk, g, v, w, gM, aI, ab, gN, aJ, L, aK, ac, cz, aL, cA int32
	var bl, bm, aM, cB, N, aN, aO, cC, h, x, y, gO, aP, ad, gP, aQ int32
	var O, aR, ae, cD, aS, cE, bn, bo, aT, cF, P, aU, gQ, i, z, A int32
	var gR, aV, af, gS, aW, Q, aX, ag, cG, aY, cH, bp, bq, aZ, cI, R int32
	var a0, cJ, gT, gU, cK, cL, cM, gV, br int32
	var a1, gW, bs, gX, bt, gY, cN, gZ, bu, g0, g1, cO, cP, cQ, g2, cR int64
	var cS, cT, cU, cV, cW, g3, g4, g5, g6, bv, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, g7, bw, g8, bx, g9, dd int64
	var ha, by, hb, bz, hc, de, hd, bA, he, hf, df, dg, dh, hg, di, dj int64
	var dk, dl, dm, dn, hh, hi, hj, hk, bB, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, hl, bC, hm, bD, hn, dE, ho int64
	var bE, hp, bF, hq, dF, hr, bG, hs, ht, dG, dH, dI, hu, dJ, dK, dL int64
	var dM, dN, dO, hv, hw, hx, hy, bH, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, hz, bI, hA, bJ, hB, d5, hC, bK int64
	var hD, bL, hE, d6, hF, bM, hG, hH, d7, d8, d9, hI, ea, eb, ec, ed int64
	var ee, ef, hJ, hK, hL, hM, bN, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, hN, bO, hO, bP, hP, ew, hQ, bQ, hR int64
	var bR, hS, ex, hT, bS, hU, hV, ey, ez, eA, hW, eB, eC, eD, eE, eF int64
	var eG, hX, hY, hZ, h0, bT, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, h1, bU, h2, bV, h3, eX, h4, bW, h5, bX int64
	var h6, eY, h7, bY, h8, h9, eZ, e0, e1, ia, e2, e3, e4, e5, e6, e7 int64
	var ib, ic, id, ie, bZ, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, ig, b0, ih, b1, ii, fo, ij, b2, ik, b3, il int64
	var fp, im, b4, in, io, fq, fr, fs, ip, ft, fu, fv, fw, fx, fy, iq int64
	var ir, is, it, b5, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, iu, b6, iv, b7, iw, fP, ix, fQ, iy, iz, iA, iB int64
	var fR, fS, a2, fT, fU, a3, fV, B, fW, fX, a4, fY, fZ, f0, f1, a5 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj int64
	_, _, _, _, _, _, _, _, _ = gq, gu, gx, gI, gK, gN, gP, gS, gT
	gk = m.G0
	b = gk - 80
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a6 <= -1 {
		goto h
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = a6 + 1
	gm = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if gm == gl {
		goto i
	}
	gn = 0
	gp = m.G0
	ah = gp - 16
	m.G0 = ah
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if a7 == 1 {
		goto j
	}
	b8 = a7
k:
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(b8)
	if a7 != 1 {
		goto b
	}
	gq = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	ca = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(ah)+15)) = uint8(b9)
	if b9 == ca {
		goto l
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[120]))
	if cc == cb {
		goto m
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[121]))
	gr = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = cd
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(cd)
	a8 = cb
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(ce+a8)))
	cf = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cf {
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cg
	if cg != 0 {
		goto d
	}
	Fn2143(m, a9)
	a = m.M
d:
	ch = a8 + 4
	if cc<<2 != ch {
		a8 = ch
		goto n
	}
	if gr == 0 {
		goto b
	}
	Fn12724(m, ce)
	a = m.M
b:
	m.G0 = ah + 16
i:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 8317987319222330741
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	c = b + 8
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gt + l
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ai != 0 {
		goto o
	}
	T = 0
p:
	ci = l - T
	al = ci & 7
	cj = ci & -8
	if uint32(cj) <= uint32(T) {
		am = T
		goto q
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	g5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	g6 = *(*int64)(unsafe.Add(a, uint32(c)))
	ba = T
	bv = g4
	cX = g3
	cY = g5
	cZ = g6
r:
	c0 = *(*int64)(unsafe.Add(a, uint32(k+ba)))
	c1 = cY ^ c0
	c2 = cX + c1
	c3 = bv + cZ
	c4 = base.I64_rotl(bv, int64(13)) ^ c3
	c5 = c2 + c4
	c6 = c5 ^ base.I64_rotl(c4, int64(17))
	c7 = c2 ^ base.I64_rotl(c1, int64(16))
	c8 = 32
	c9 = c7 + base.I64_rotl(c3, c8)
	da = base.I64_rotl(c7, int64(21)) ^ c9
	db = base.I64_rotl(c5, c8)
	dc = c9 ^ c0
	bb = ba + 8
	if uint32(bb) < uint32(cj) {
		ba = bb
		bv = c6
		cX = db
		cY = da
		cZ = dc
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = da
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(c))) = dc
	am = bb
q:
	ck = 4
	if uint32(ck) <= uint32(al) {
		goto s
	}
	D = 0
	bw = 0
t:
	if uint32(al) <= uint32(D|1) {
		an = D
		bx = bw
		goto u
	}
	g8 = int64(*(*uint16)(unsafe.Add(a, uint32(k+am+D))))
	an = D | 2
	bx = g8<<(uint(base.I64_extend_i32_u(D<<3))%64) | bw
u:
	if uint32(al) <= uint32(an) {
		dd = bx
		goto v
	}
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(k+(an+am)))))
	dd = g9<<(uint(base.I64_extend_i32_u(an<<3))%64) | bx
v:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = al
w:
	gv = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(gv)
	d = b + 8
	n = b + 76
	o = 1
	gw = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gw + o
	ao = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ao != 0 {
		goto x
	}
	V = 0
y:
	cl = o - V
	ar = cl & 7
	cm = cl & -8
	if uint32(cm) <= uint32(V) {
		as = V
		goto z
	}
	hh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hi = *(*int64)(unsafe.Add(a, uint32(d)+16))
	hj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	hk = *(*int64)(unsafe.Add(a, uint32(d)))
	bc = V
	bB = hi
	do = hh
	dp = hj
	dq = hk
A:
	dr = *(*int64)(unsafe.Add(a, uint32(n+bc)))
	ds = dp ^ dr
	dt = do + ds
	du = bB + dq
	dv = base.I64_rotl(bB, int64(13)) ^ du
	dw = dt + dv
	dx = dw ^ base.I64_rotl(dv, int64(17))
	dy = dt ^ base.I64_rotl(ds, int64(16))
	dz = 32
	dA = dy + base.I64_rotl(du, dz)
	dB = base.I64_rotl(dy, int64(21)) ^ dA
	dC = base.I64_rotl(dw, dz)
	dD = dA ^ dr
	bd = bc + 8
	if uint32(bd) < uint32(cm) {
		bc = bd
		bB = dx
		do = dC
		dp = dB
		dq = dD
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dx
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dB
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(d))) = dD
	as = bd
z:
	cn = 4
	if uint32(cn) <= uint32(ar) {
		goto B
	}
	F = 0
	bC = 0
C:
	if uint32(ar) <= uint32(F|1) {
		at = F
		bD = bC
		goto D
	}
	hm = int64(*(*uint16)(unsafe.Add(a, uint32(n+as+F))))
	at = F | 2
	bD = hm<<(uint(base.I64_extend_i32_u(F<<3))%64) | bC
D:
	if uint32(ar) <= uint32(at) {
		dE = bD
		goto E
	}
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(n+(at+as)))))
	dE = hn<<(uint(base.I64_extend_i32_u(at<<3))%64) | bD
E:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dE
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ar
F:
	co = 0
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if gy != 1 {
		bf = co
		goto e
	}
	j = l0 + 8
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	if gz != 1 {
		goto G
	}
	cp = l0 + 12
H:
	au = *(*int32)(unsafe.Add(a, uint32(j)+24))
	av = *(*int32)(unsafe.Add(a, uint32(j)+20))
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	q = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if uint32(G) < uint32(q) {
		goto a
	}
	if uint32(au) < uint32(G) {
		goto a
	}
	if q == au {
		goto f
	}
	if q == 0 {
		goto I
	}
	gC = int32(*(*int8)(unsafe.Add(a, uint32(av+q))))
	if gC <= -65 {
		goto a
	}
I:
	if G == au {
		goto f
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(av+G))))
	if gD <= -65 {
		goto a
	}
f:
	cq = G - q
	cr = av + q
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	gE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gE != 1 {
		bf = co
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	bf = base.B2i32(gG == 47)
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bf)
	e = b + 8
	r = b + 76
	s = 1
	gH = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = gH + s
	aw = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if aw != 0 {
		goto K
	}
	Y = 0
L:
	cs = s - Y
	az = cs & 7
	ct = cs & -8
	if uint32(ct) <= uint32(Y) {
		aA = Y
		goto M
	}
	hv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	hw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	hx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	hy = *(*int64)(unsafe.Add(a, uint32(e)))
	bg = Y
	bH = hw
	dP = hv
	dQ = hx
	dR = hy
N:
	dS = *(*int64)(unsafe.Add(a, uint32(r+bg)))
	dT = dQ ^ dS
	dU = dP + dT
	dV = bH + dR
	dW = base.I64_rotl(bH, int64(13)) ^ dV
	dX = dU + dW
	dY = dX ^ base.I64_rotl(dW, int64(17))
	dZ = dU ^ base.I64_rotl(dT, int64(16))
	d0 = 32
	d1 = dZ + base.I64_rotl(dV, d0)
	d2 = base.I64_rotl(dZ, int64(21)) ^ d1
	d3 = base.I64_rotl(dX, d0)
	d4 = d1 ^ dS
	bh = bg + 8
	if uint32(bh) < uint32(ct) {
		bg = bh
		bH = dY
		dP = d3
		dQ = d2
		dR = d4
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dY
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d2
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d3
	*(*int64)(unsafe.Add(a, uint32(e))) = d4
	aA = bh
M:
	cu = 4
	if uint32(cu) <= uint32(az) {
		goto O
	}
	I = 0
	bI = 0
P:
	if uint32(az) <= uint32(I|1) {
		aB = I
		bJ = bI
		goto Q
	}
	hA = int64(*(*uint16)(unsafe.Add(a, uint32(r+aA+I))))
	aB = I | 2
	bJ = hA<<(uint(base.I64_extend_i32_u(I<<3))%64) | bI
Q:
	if uint32(az) <= uint32(aB) {
		d5 = bJ
		goto R
	}
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(r+(aB+aA)))))
	d5 = hB<<(uint(base.I64_extend_i32_u(aB<<3))%64) | bJ
R:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d5
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = az
S:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = base.B2i32(cv != -1)
	f = b + 8
	t = b + 76
	u = 4
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = gJ + u
	aC = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if aC != 0 {
		goto T
	}
	aa = 0
U:
	cw = u - aa
	aF = cw & 7
	cx = cw & -8
	if uint32(cx) <= uint32(aa) {
		aG = aa
		goto V
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	hK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	hL = *(*int64)(unsafe.Add(a, uint32(f)+24))
	hM = *(*int64)(unsafe.Add(a, uint32(f)))
	bi = aa
	bN = hK
	eg = hJ
	eh = hL
	ei = hM
W:
	ej = *(*int64)(unsafe.Add(a, uint32(t+bi)))
	ek = eh ^ ej
	el = eg + ek
	em = bN + ei
	en = base.I64_rotl(bN, int64(13)) ^ em
	eo = el + en
	ep = eo ^ base.I64_rotl(en, int64(17))
	eq = el ^ base.I64_rotl(ek, int64(16))
	er = 32
	es = eq + base.I64_rotl(em, er)
	et = base.I64_rotl(eq, int64(21)) ^ es
	eu = base.I64_rotl(eo, er)
	ev = es ^ ej
	bj = bi + 8
	if uint32(bj) < uint32(cx) {
		bi = bj
		bN = ep
		eg = eu
		eh = et
		ei = ev
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ep
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = et
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(f))) = ev
	aG = bj
V:
	cy = 4
	if uint32(cy) <= uint32(aF) {
		goto X
	}
	K = 0
	bO = 0
Y:
	if uint32(aF) <= uint32(K|1) {
		aH = K
		bP = bO
		goto Z
	}
	hO = int64(*(*uint16)(unsafe.Add(a, uint32(t+aG+K))))
	aH = K | 2
	bP = hO<<(uint(base.I64_extend_i32_u(K<<3))%64) | bO
Z:
	if uint32(aF) <= uint32(aH) {
		ew = bP
		goto aa
	}
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(t+(aH+aG)))))
	ew = hP<<(uint(base.I64_extend_i32_u(aH<<3))%64) | bP
aa:
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ew
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aF
ab:
	if cv == -1 {
		goto g
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	g = b + 8
	v = b + 76
	w = 4
	gM = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = gM + w
	aI = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if aI != 0 {
		goto ac
	}
	ac = 0
ad:
	cz = w - ac
	aL = cz & 7
	cA = cz & -8
	if uint32(cA) <= uint32(ac) {
		aM = ac
		goto ae
	}
	hX = *(*int64)(unsafe.Add(a, uint32(g)+8))
	hY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	hZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	h0 = *(*int64)(unsafe.Add(a, uint32(g)))
	bl = ac
	bT = hY
	eH = hX
	eI = hZ
	eJ = h0
af:
	eK = *(*int64)(unsafe.Add(a, uint32(v+bl)))
	eL = eI ^ eK
	eM = eH + eL
	eN = bT + eJ
	eO = base.I64_rotl(bT, int64(13)) ^ eN
	eP = eM + eO
	eQ = eP ^ base.I64_rotl(eO, int64(17))
	eR = eM ^ base.I64_rotl(eL, int64(16))
	eS = 32
	eT = eR + base.I64_rotl(eN, eS)
	eU = base.I64_rotl(eR, int64(21)) ^ eT
	eV = base.I64_rotl(eP, eS)
	eW = eT ^ eK
	bm = bl + 8
	if uint32(bm) < uint32(cA) {
		bl = bm
		bT = eQ
		eH = eV
		eI = eU
		eJ = eW
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eQ
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eU
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eV
	*(*int64)(unsafe.Add(a, uint32(g))) = eW
	aM = bm
ae:
	cB = 4
	if uint32(cB) <= uint32(aL) {
		goto ag
	}
	N = 0
	bU = 0
ah:
	if uint32(aL) <= uint32(N|1) {
		aN = N
		bV = bU
		goto ai
	}
	h2 = int64(*(*uint16)(unsafe.Add(a, uint32(v+aM+N))))
	aN = N | 2
	bV = h2<<(uint(base.I64_extend_i32_u(N<<3))%64) | bU
ai:
	if uint32(aL) <= uint32(aN) {
		eX = bV
		goto aj
	}
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(v+(aN+aM)))))
	eX = h3<<(uint(base.I64_extend_i32_u(aN<<3))%64) | bV
aj:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eX
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aL
ak:
	if bk == 0 {
		goto g
	}
	aO = gL + 24
	cC = bk * 72
al:
	h = b + 8
	x = *(*int32)(unsafe.Add(a, uint32(aO+-4)))
	y = *(*int32)(unsafe.Add(a, uint32(aO)))
	gO = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = gO + y
	aP = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if aP != 0 {
		goto am
	}
	ae = 0
an:
	cD = y - ae
	aS = cD & 7
	cE = cD & -8
	if uint32(cE) <= uint32(ae) {
		aT = ae
		goto ao
	}
	ib = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ic = *(*int64)(unsafe.Add(a, uint32(h)+16))
	id = *(*int64)(unsafe.Add(a, uint32(h)+24))
	ie = *(*int64)(unsafe.Add(a, uint32(h)))
	bn = ae
	bZ = ic
	e8 = ib
	e9 = id
	fa = ie
ap:
	fb = *(*int64)(unsafe.Add(a, uint32(x+bn)))
	fc = e9 ^ fb
	fd = e8 + fc
	fe = bZ + fa
	ff = base.I64_rotl(bZ, int64(13)) ^ fe
	fg = fd + ff
	fh = fg ^ base.I64_rotl(ff, int64(17))
	fi = fd ^ base.I64_rotl(fc, int64(16))
	fj = 32
	fk = fi + base.I64_rotl(fe, fj)
	fl = base.I64_rotl(fi, int64(21)) ^ fk
	fm = base.I64_rotl(fg, fj)
	fn = fk ^ fb
	bo = bn + 8
	if uint32(bo) < uint32(cE) {
		bn = bo
		bZ = fh
		e8 = fm
		e9 = fl
		fa = fn
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fh
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fl
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fm
	*(*int64)(unsafe.Add(a, uint32(h))) = fn
	aT = bo
ao:
	cF = 4
	if uint32(cF) <= uint32(aS) {
		goto aq
	}
	P = 0
	b0 = 0
ar:
	if uint32(aS) <= uint32(P|1) {
		aU = P
		b1 = b0
		goto as
	}
	ih = int64(*(*uint16)(unsafe.Add(a, uint32(x+aT+P))))
	aU = P | 2
	b1 = ih<<(uint(base.I64_extend_i32_u(P<<3))%64) | b0
as:
	if uint32(aS) <= uint32(aU) {
		fo = b1
		goto at
	}
	ii = int64(*(*uint8)(unsafe.Add(a, uint32(x+(aU+aT)))))
	fo = ii<<(uint(base.I64_extend_i32_u(aU<<3))%64) | b1
at:
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = fo
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = aS
au:
	gQ = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(gQ)
	i = b + 8
	z = b + 76
	A = 1
	gR = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = gR + A
	aV = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if aV != 0 {
		goto av
	}
	ag = 0
aw:
	cG = A - ag
	aY = cG & 7
	cH = cG & -8
	if uint32(cH) <= uint32(ag) {
		aZ = ag
		goto ax
	}
	iq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ir = *(*int64)(unsafe.Add(a, uint32(i)+16))
	is = *(*int64)(unsafe.Add(a, uint32(i)+24))
	it = *(*int64)(unsafe.Add(a, uint32(i)))
	bp = ag
	b5 = ir
	fz = iq
	fA = is
	fB = it
ay:
	fC = *(*int64)(unsafe.Add(a, uint32(z+bp)))
	fD = fA ^ fC
	fE = fz + fD
	fF = b5 + fB
	fG = base.I64_rotl(b5, int64(13)) ^ fF
	fH = fE + fG
	fI = fH ^ base.I64_rotl(fG, int64(17))
	fJ = fE ^ base.I64_rotl(fD, int64(16))
	fK = 32
	fL = fJ + base.I64_rotl(fF, fK)
	fM = base.I64_rotl(fJ, int64(21)) ^ fL
	fN = base.I64_rotl(fH, fK)
	fO = fL ^ fC
	bq = bp + 8
	if uint32(bq) < uint32(cH) {
		bp = bq
		b5 = fI
		fz = fN
		fA = fM
		fB = fO
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fI
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fM
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fN
	*(*int64)(unsafe.Add(a, uint32(i))) = fO
	aZ = bq
ax:
	cI = 4
	if uint32(cI) <= uint32(aY) {
		goto az
	}
	R = 0
	b6 = 0
aA:
	if uint32(aY) <= uint32(R|1) {
		a0 = R
		b7 = b6
		goto aB
	}
	iv = int64(*(*uint16)(unsafe.Add(a, uint32(z+aZ+R))))
	a0 = R | 2
	b7 = iv<<(uint(base.I64_extend_i32_u(R<<3))%64) | b6
aB:
	if uint32(aY) <= uint32(a0) {
		fP = b7
		goto aC
	}
	iw = int64(*(*uint8)(unsafe.Add(a, uint32(z+(a0+aZ)))))
	fP = iw<<(uint(base.I64_extend_i32_u(a0<<3))%64) | b7
aC:
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = fP
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aY
aD:
	cJ = cC + -72
	if cJ != 0 {
		aO = aO + 72
		cC = cJ
		goto al
	}
g:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = gU + -1
	ix = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	iy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	iz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	iA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 80
	fR = iz | iy<<56
	fS = iA ^ fR
	a2 = 16
	fT = fS + iB
	fU = base.I64_rotl(fS, a2) ^ fT
	a3 = 21
	fV = fQ + ix
	B = 32
	fW = fU + base.I64_rotl(fV, B)
	fX = base.I64_rotl(fU, a3) ^ fW
	a4 = 13
	fY = base.I64_rotl(fQ, a4) ^ fV
	fZ = fT + fY
	f0 = fX + (base.I64_rotl(fZ, B) ^ 255)
	f1 = base.I64_rotl(fX, a2) ^ f0
	a5 = 17
	f2 = fZ ^ base.I64_rotl(fY, a5)
	f3 = fW ^ fR + f2
	f4 = f1 + base.I64_rotl(f3, B)
	f5 = base.I64_rotl(f1, a3) ^ f4
	f6 = f3 ^ base.I64_rotl(f2, a4)
	f7 = f6 + f0
	f8 = f5 + base.I64_rotl(f7, B)
	f9 = base.I64_rotl(f5, a2) ^ f8
	ga = f7 ^ base.I64_rotl(f6, a5)
	gb = ga + f4
	gc = f9 + base.I64_rotl(gb, B)
	gd = base.I64_rotl(f9, a3) ^ gc
	ge = base.I64_rotl(ga, a4) ^ gb
	gf = ge + f8
	gg = gd + base.I64_rotl(gf, B)
	gh = base.I64_rotl(ge, a5) ^ gf
	gi = base.I64_rotl(gh, a4) ^ (gh + gc)
	gj = gi + gg
	cK = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(gd, a2)^gg, a3) ^ base.I64_rotl(gi, a5) ^ int64(uint64(gj)>>(uint(B)%64)) ^ gj)
	cL = -2
	if uint32(cK) < uint32(cL) {
		goto aE
	}
	cM = cL
aF:
	return cM
h:
	gV = m.G0
	br = gV - 16
	m.G0 = br
	if a6 != -1 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, br+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b8 = gn
	goto k
m:
	gs = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(gs)
	goto b
l:
	Fn10196(m, ah+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	S = 8 - ai
	gu = base.B2i32(uint32(l) < uint32(S))
	if uint32(l) < uint32(S) {
		goto aH
	}
	aj = S
aI:
	if 4 <= uint32(aj) {
		goto aJ
	}
	C = 0
	bs = 0
aK:
	if uint32(aj) <= uint32(C|1) {
		ak = C
		bt = bs
		goto aL
	}
	gX = int64(*(*uint16)(unsafe.Add(a, uint32(k+C))))
	ak = C | 2
	bt = gX<<(uint(base.I64_extend_i32_u(C<<3))%64) | bs
aL:
	if uint32(aj) <= uint32(ak) {
		cN = bt
		goto aM
	}
	gY = int64(*(*uint8)(unsafe.Add(a, uint32(k+ak))))
	cN = gY<<(uint(base.I64_extend_i32_u(ak<<3))%64) | bt
aM:
	gZ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bu = gZ | cN<<(uint(base.I64_extend_i32_u(ai<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bu
	if uint32(l) < uint32(S) {
		goto aN
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	g1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cO = g1 ^ bu
	cP = g0 + cO
	cQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	g2 = *(*int64)(unsafe.Add(a, uint32(c)))
	cR = cQ + g2
	cS = base.I64_rotl(cQ, int64(13)) ^ cR
	cT = cP + cS
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cT ^ base.I64_rotl(cS, int64(17))
	cU = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(cT, cU)
	cV = cP ^ base.I64_rotl(cO, int64(16))
	cW = cV + base.I64_rotl(cR, cU)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(cV, int64(21)) ^ cW
	*(*int64)(unsafe.Add(a, uint32(c))) = cW ^ bu
	T = S
	goto p
aJ:
	gW = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	C = 4
	bs = gW
	goto aK
aH:
	aj = l
	goto aI
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ai + l
	goto w
s:
	g7 = int64(*(*uint32)(unsafe.Add(a, uint32(k+am))))
	D = ck
	bw = g7
	goto t
x:
	U = 8 - ao
	gx = base.B2i32(uint32(o) < uint32(U))
	if uint32(o) < uint32(U) {
		goto aO
	}
	ap = U
aP:
	if 4 <= uint32(ap) {
		goto aQ
	}
	E = 0
	by = 0
aR:
	if uint32(ap) <= uint32(E|1) {
		aq = E
		bz = by
		goto aS
	}
	hb = int64(*(*uint16)(unsafe.Add(a, uint32(n+E))))
	aq = E | 2
	bz = hb<<(uint(base.I64_extend_i32_u(E<<3))%64) | by
aS:
	if uint32(ap) <= uint32(aq) {
		de = bz
		goto aT
	}
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(n+aq))))
	de = hc<<(uint(base.I64_extend_i32_u(aq<<3))%64) | bz
aT:
	hd = *(*int64)(unsafe.Add(a, uint32(d)+48))
	bA = hd | de<<(uint(base.I64_extend_i32_u(ao<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bA
	if uint32(o) < uint32(U) {
		goto aU
	}
	he = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hf = *(*int64)(unsafe.Add(a, uint32(d)+24))
	df = hf ^ bA
	dg = he + df
	dh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	hg = *(*int64)(unsafe.Add(a, uint32(d)))
	di = dh + hg
	dj = base.I64_rotl(dh, int64(13)) ^ di
	dk = dg + dj
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dk ^ base.I64_rotl(dj, int64(17))
	dl = 32
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_rotl(dk, dl)
	dm = dg ^ base.I64_rotl(df, int64(16))
	dn = dm + base.I64_rotl(di, dl)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_rotl(dm, int64(21)) ^ dn
	*(*int64)(unsafe.Add(a, uint32(d))) = dn ^ bA
	V = U
	goto y
aQ:
	ha = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	E = 4
	by = ha
	goto aR
aO:
	ap = o
	goto aP
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ao + o
	goto F
B:
	hl = int64(*(*uint32)(unsafe.Add(a, uint32(n+as))))
	F = cn
	bC = hl
	goto C
a:
	Fn8630(m, av, au, q, G, 20107456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	gA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gA != 0 {
		cp = l0 + 20
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+24))
	be = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if p == 0 {
		goto c
	}
	if uint32(p) < uint32(W) {
		goto aV
	}
	if W == p {
		goto c
	}
aW:
	Fn8630(m, be, W, p, W, 20106376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cq = W - p
	cr = be + p
	goto J
aV:
	gB = int32(*(*int8)(unsafe.Add(a, uint32(be+p))))
	if gB < -64 {
		goto aW
	}
	goto c
K:
	X = 8 - aw
	gI = base.B2i32(uint32(s) < uint32(X))
	if uint32(s) < uint32(X) {
		goto aX
	}
	ax = X
aY:
	if 4 <= uint32(ax) {
		goto aZ
	}
	H = 0
	bE = 0
a0:
	if uint32(ax) <= uint32(H|1) {
		ay = H
		bF = bE
		goto a1
	}
	hp = int64(*(*uint16)(unsafe.Add(a, uint32(r+H))))
	ay = H | 2
	bF = hp<<(uint(base.I64_extend_i32_u(H<<3))%64) | bE
a1:
	if uint32(ax) <= uint32(ay) {
		dF = bF
		goto a2
	}
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(r+ay))))
	dF = hq<<(uint(base.I64_extend_i32_u(ay<<3))%64) | bF
a2:
	hr = *(*int64)(unsafe.Add(a, uint32(e)+48))
	bG = hr | dF<<(uint(base.I64_extend_i32_u(aw<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bG
	if uint32(s) < uint32(X) {
		goto a3
	}
	hs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ht = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dG = ht ^ bG
	dH = hs + dG
	dI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	hu = *(*int64)(unsafe.Add(a, uint32(e)))
	dJ = dI + hu
	dK = base.I64_rotl(dI, int64(13)) ^ dJ
	dL = dH + dK
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dL ^ base.I64_rotl(dK, int64(17))
	dM = 32
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_rotl(dL, dM)
	dN = dH ^ base.I64_rotl(dG, int64(16))
	dO = dN + base.I64_rotl(dJ, dM)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_rotl(dN, int64(21)) ^ dO
	*(*int64)(unsafe.Add(a, uint32(e))) = dO ^ bG
	Y = X
	goto L
aZ:
	ho = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	H = 4
	bE = ho
	goto a0
aX:
	ax = s
	goto aY
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aw + s
	goto S
O:
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(r+aA))))
	I = cu
	bI = hz
	goto P
T:
	Z = 8 - aC
	gK = base.B2i32(uint32(u) < uint32(Z))
	if uint32(u) < uint32(Z) {
		goto a4
	}
	aD = Z
a5:
	if 4 <= uint32(aD) {
		goto a6
	}
	J = 0
	bK = 0
a7:
	if uint32(aD) <= uint32(J|1) {
		aE = J
		bL = bK
		goto a8
	}
	hD = int64(*(*uint16)(unsafe.Add(a, uint32(t+J))))
	aE = J | 2
	bL = hD<<(uint(base.I64_extend_i32_u(J<<3))%64) | bK
a8:
	if uint32(aD) <= uint32(aE) {
		d6 = bL
		goto a9
	}
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(t+aE))))
	d6 = hE<<(uint(base.I64_extend_i32_u(aE<<3))%64) | bL
a9:
	hF = *(*int64)(unsafe.Add(a, uint32(f)+48))
	bM = hF | d6<<(uint(base.I64_extend_i32_u(aC<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bM
	if uint32(u) < uint32(Z) {
		goto ba
	}
	hG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	hH = *(*int64)(unsafe.Add(a, uint32(f)+24))
	d7 = hH ^ bM
	d8 = hG + d7
	d9 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	hI = *(*int64)(unsafe.Add(a, uint32(f)))
	ea = d9 + hI
	eb = base.I64_rotl(d9, int64(13)) ^ ea
	ec = d8 + eb
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ec ^ base.I64_rotl(eb, int64(17))
	ed = 32
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_rotl(ec, ed)
	ee = d8 ^ base.I64_rotl(d7, int64(16))
	ef = ee + base.I64_rotl(ea, ed)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_rotl(ee, int64(21)) ^ ef
	*(*int64)(unsafe.Add(a, uint32(f))) = ef ^ bM
	aa = Z
	goto U
a6:
	hC = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	J = 4
	bK = hC
	goto a7
a4:
	aD = u
	goto a5
ba:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aC + u
	goto ab
X:
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(t+aG))))
	K = cy
	bO = hN
	goto Y
ac:
	ab = 8 - aI
	gN = base.B2i32(uint32(w) < uint32(ab))
	if uint32(w) < uint32(ab) {
		goto bb
	}
	aJ = ab
bc:
	if 4 <= uint32(aJ) {
		goto bd
	}
	L = 0
	bQ = 0
be:
	if uint32(aJ) <= uint32(L|1) {
		aK = L
		bR = bQ
		goto bf
	}
	hR = int64(*(*uint16)(unsafe.Add(a, uint32(v+L))))
	aK = L | 2
	bR = hR<<(uint(base.I64_extend_i32_u(L<<3))%64) | bQ
bf:
	if uint32(aJ) <= uint32(aK) {
		ex = bR
		goto bg
	}
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(v+aK))))
	ex = hS<<(uint(base.I64_extend_i32_u(aK<<3))%64) | bR
bg:
	hT = *(*int64)(unsafe.Add(a, uint32(g)+48))
	bS = hT | ex<<(uint(base.I64_extend_i32_u(aI<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bS
	if uint32(w) < uint32(ab) {
		goto bh
	}
	hU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	hV = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ey = hV ^ bS
	ez = hU + ey
	eA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	hW = *(*int64)(unsafe.Add(a, uint32(g)))
	eB = eA + hW
	eC = base.I64_rotl(eA, int64(13)) ^ eB
	eD = ez + eC
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eD ^ base.I64_rotl(eC, int64(17))
	eE = 32
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_rotl(eD, eE)
	eF = ez ^ base.I64_rotl(ey, int64(16))
	eG = eF + base.I64_rotl(eB, eE)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_rotl(eF, int64(21)) ^ eG
	*(*int64)(unsafe.Add(a, uint32(g))) = eG ^ bS
	ac = ab
	goto ad
bd:
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	L = 4
	bQ = hQ
	goto be
bb:
	aJ = w
	goto bc
bh:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aI + w
	goto ak
ag:
	h1 = int64(*(*uint32)(unsafe.Add(a, uint32(v+aM))))
	N = cB
	bU = h1
	goto ah
am:
	ad = 8 - aP
	gP = base.B2i32(uint32(y) < uint32(ad))
	if uint32(y) < uint32(ad) {
		goto bi
	}
	aQ = ad
bj:
	if 4 <= uint32(aQ) {
		goto bk
	}
	O = 0
	bW = 0
bl:
	if uint32(aQ) <= uint32(O|1) {
		aR = O
		bX = bW
		goto bm
	}
	h5 = int64(*(*uint16)(unsafe.Add(a, uint32(x+O))))
	aR = O | 2
	bX = h5<<(uint(base.I64_extend_i32_u(O<<3))%64) | bW
bm:
	if uint32(aQ) <= uint32(aR) {
		eY = bX
		goto bn
	}
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(x+aR))))
	eY = h6<<(uint(base.I64_extend_i32_u(aR<<3))%64) | bX
bn:
	h7 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	bY = h7 | eY<<(uint(base.I64_extend_i32_u(aP<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bY
	if uint32(y) < uint32(ad) {
		goto bo
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	h9 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	eZ = h9 ^ bY
	e0 = h8 + eZ
	e1 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	ia = *(*int64)(unsafe.Add(a, uint32(h)))
	e2 = e1 + ia
	e3 = base.I64_rotl(e1, int64(13)) ^ e2
	e4 = e0 + e3
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = e4 ^ base.I64_rotl(e3, int64(17))
	e5 = 32
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_rotl(e4, e5)
	e6 = e0 ^ base.I64_rotl(eZ, int64(16))
	e7 = e6 + base.I64_rotl(e2, e5)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_rotl(e6, int64(21)) ^ e7
	*(*int64)(unsafe.Add(a, uint32(h))) = e7 ^ bY
	ae = ad
	goto an
bk:
	h4 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	O = 4
	bW = h4
	goto bl
bi:
	aQ = y
	goto bj
bo:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = aP + y
	goto au
aq:
	ig = int64(*(*uint32)(unsafe.Add(a, uint32(x+aT))))
	P = cF
	b0 = ig
	goto ar
av:
	af = 8 - aV
	gS = base.B2i32(uint32(A) < uint32(af))
	if uint32(A) < uint32(af) {
		goto bp
	}
	aW = af
bq:
	if 4 <= uint32(aW) {
		goto br
	}
	Q = 0
	b2 = 0
bs:
	if uint32(aW) <= uint32(Q|1) {
		aX = Q
		b3 = b2
		goto bt
	}
	ik = int64(*(*uint16)(unsafe.Add(a, uint32(z+Q))))
	aX = Q | 2
	b3 = ik<<(uint(base.I64_extend_i32_u(Q<<3))%64) | b2
bt:
	if uint32(aW) <= uint32(aX) {
		fp = b3
		goto bu
	}
	il = int64(*(*uint8)(unsafe.Add(a, uint32(z+aX))))
	fp = il<<(uint(base.I64_extend_i32_u(aX<<3))%64) | b3
bu:
	im = *(*int64)(unsafe.Add(a, uint32(i)+48))
	b4 = im | fp<<(uint(base.I64_extend_i32_u(aV<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = b4
	if uint32(A) < uint32(af) {
		goto bv
	}
	in = *(*int64)(unsafe.Add(a, uint32(i)+8))
	io = *(*int64)(unsafe.Add(a, uint32(i)+24))
	fq = io ^ b4
	fr = in + fq
	fs = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ip = *(*int64)(unsafe.Add(a, uint32(i)))
	ft = fs + ip
	fu = base.I64_rotl(fs, int64(13)) ^ ft
	fv = fr + fu
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fv ^ base.I64_rotl(fu, int64(17))
	fw = 32
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_rotl(fv, fw)
	fx = fr ^ base.I64_rotl(fq, int64(16))
	fy = fx + base.I64_rotl(ft, fw)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_rotl(fx, int64(21)) ^ fy
	*(*int64)(unsafe.Add(a, uint32(i))) = fy ^ b4
	ag = af
	goto aw
br:
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	Q = 4
	b2 = ij
	goto bs
bp:
	aW = A
	goto bq
bv:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aV + A
	goto aD
az:
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(z+aZ))))
	R = cI
	b6 = iu
	goto aA
aE:
	cM = cK
	goto aF
aG:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, V, W, H, I, aW, X, J, j, Y, K, k, l, aX, Z, d int32
	var e, aY, n, L, aa, o, N, b, aZ, ab, a0, ac, a1, ad, ae, f int32
	var p, af, ag, ah, O, P, a2, ai, Q, q, aj, R, r, s, a3, ak int32
	var g, h, a4, t, S, al, u, T, am, c, a5, an, a6, ao, a7, ap int32
	var aq, i, a8, ar, as, at, au, v, av, w, a9, aw, ax, ay, x, az int32
	var aA, y, aB, aC, aD, z, aE, A, ba, aF, aG, aH, B, aI, aJ, C int32
	var aK, aL, aM, D, aN, E, bb, aO, aP, aQ, F, aR, aS, G, aT, aU int32
	var aV int32
	_, _, _, _, _, _, _, _ = aW, aX, aY, aZ, a2, a3, a4, a5
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = l0 + base.B2i32(uint32(U) < uint32(V))<<2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = base.B2i32(uint32(H) < uint32(I))
	if uint32(H) < uint32(I) {
		goto a
	}
	X = 8
b:
	J = l0 + X
	j = l0 + base.B2i32(uint32(V) <= uint32(U))<<2
	if uint32(H) < uint32(I) {
		goto c
	}
	Y = 12
d:
	K = l0 + Y
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = base.B2i32(uint32(k) < uint32(l))
	if uint32(k) < uint32(l) {
		goto e
	}
	Z = j
f:
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	aY = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto g
	}
	n = Z
h:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(d) < uint32(e) {
		goto i
	}
	aa = J
j:
	if uint32(k) < uint32(l) {
		goto k
	}
	o = aa
l:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(d) < uint32(e) {
		goto m
	}
	b = e
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	aZ = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto o
	}
	ab = n
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a0
	if uint32(N) < uint32(L) {
		goto q
	}
	ac = o
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a1
	ad = l2 + 12
	if uint32(k) < uint32(l) {
		goto s
	}
	ae = K
t:
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f
	p = l0 + 16
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = p + base.B2i32(uint32(af) < uint32(ag))<<2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a2 = base.B2i32(uint32(O) < uint32(P))
	if uint32(O) < uint32(P) {
		goto u
	}
	ai = 8
v:
	Q = p + ai
	q = p + base.B2i32(uint32(ag) <= uint32(af))<<2
	if uint32(O) < uint32(P) {
		goto w
	}
	aj = 12
x:
	R = p + aj
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = base.B2i32(uint32(r) < uint32(s))
	if uint32(r) < uint32(s) {
		goto y
	}
	ak = q
z:
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto A
	}
	t = ak
B:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(g) < uint32(h) {
		goto C
	}
	al = Q
D:
	if uint32(r) < uint32(s) {
		goto E
	}
	u = al
F:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	am = l2 + 16
	if uint32(g) < uint32(h) {
		goto G
	}
	c = h
H:
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	a5 = base.B2i32(uint32(T) < uint32(S))
	if uint32(T) < uint32(S) {
		goto I
	}
	an = t
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = a6
	if uint32(T) < uint32(S) {
		goto K
	}
	ao = u
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = a7
	ap = l2 + 28
	if uint32(r) < uint32(s) {
		goto M
	}
	aq = R
N:
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = i
	a8 = base.B2i32(uint32(c) < uint32(b))
	if uint32(c) < uint32(b) {
		goto O
	}
	ar = b
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	if uint32(f) < uint32(i) {
		goto Q
	}
	as = f
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = as
	at = 2
	au = am + a8<<(uint(at)%32)
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	av = l2 + base.B2i32(uint32(b) <= uint32(c))<<(uint(at)%32)
	w = *(*int32)(unsafe.Add(a, uint32(av)))
	a9 = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto S
	}
	aw = w
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	if uint32(f) <= uint32(i) {
		goto U
	}
	ax = 0
V:
	ay = ap + ax
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(i) < uint32(f) {
		goto W
	}
	az = 0
X:
	aA = ad + az
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(y) < uint32(x) {
		goto Y
	}
	aB = y
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aB
	aC = 2
	aD = au + a9<<(uint(aC)%32)
	z = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = av + base.B2i32(uint32(w) <= uint32(v))<<(uint(aC)%32)
	A = *(*int32)(unsafe.Add(a, uint32(aE)))
	ba = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto aa
	}
	aF = A
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	if uint32(y) <= uint32(x) {
		goto ac
	}
	aG = 0
ad:
	aH = ay + aG
	B = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(x) < uint32(y) {
		goto ae
	}
	aI = 0
af:
	aJ = aA + aI
	C = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(C) < uint32(B) {
		goto ag
	}
	aK = C
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aK
	aL = 2
	aM = aD + ba<<(uint(aL)%32)
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aE + base.B2i32(uint32(A) <= uint32(z))<<(uint(aL)%32)
	E = *(*int32)(unsafe.Add(a, uint32(aN)))
	bb = base.B2i32(uint32(D) < uint32(E))
	if uint32(D) < uint32(E) {
		goto ai
	}
	aO = E
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aO
	if uint32(C) <= uint32(B) {
		goto ak
	}
	aP = 0
al:
	aQ = aH + aP
	F = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(B) < uint32(C) {
		goto am
	}
	aR = 0
an:
	aS = aJ + aR
	G = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(G) < uint32(F) {
		goto ao
	}
	aT = G
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aT
	if uint32(F) < uint32(G) {
		goto aq
	}
	aU = 0
ar:
	if aN+base.B2i32(uint32(E) <= uint32(D))<<2 != aS+aU+4 {
		goto as
	}
	if uint32(G) <= uint32(F) {
		goto at
	}
	aV = 0
au:
	if aM+bb<<2 == aQ+aV+4 {
		goto av
	}
as:
	Fn8589(m, 19640776, 153, 19640852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = 12
	goto b
c:
	Y = 8
	goto d
e:
	Z = J
	goto f
g:
	n = W
	goto h
i:
	aa = j
	goto j
k:
	o = K
	goto l
m:
	b = d
	goto n
o:
	ab = o
	goto p
q:
	ac = n
	goto r
s:
	ae = j
	goto t
u:
	ai = 12
	goto v
w:
	aj = 8
	goto x
y:
	ak = Q
	goto z
A:
	t = ah
	goto B
C:
	al = q
	goto D
E:
	u = R
	goto F
G:
	c = g
	goto H
I:
	an = u
	goto J
K:
	ao = t
	goto L
M:
	aq = q
	goto N
O:
	ar = c
	goto P
Q:
	as = i
	goto R
S:
	aw = v
	goto T
U:
	ax = -4
	goto V
W:
	az = -4
	goto X
Y:
	aB = x
	goto Z
aa:
	aF = z
	goto ab
ac:
	aG = -4
	goto ad
ae:
	aI = -4
	goto af
ag:
	aK = B
	goto ah
ai:
	aO = D
	goto aj
ak:
	aP = -4
	goto al
am:
	aR = -4
	goto an
ao:
	aT = F
	goto ap
av:
	return
aq:
	aU = -4
	goto ar
at:
	aV = -4
	goto au
}
func Fn11386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, B, n, g, C, D, E, F, h, o, p, x, y, q, z, f int32
	var b, c, i, G, j, H, I, J, K, L, N, k, O, P, Q, R int32
	var S, T, U, V, W, r, X, Y, Z, aa, ab, s, ac, ad, ae, af int32
	var ag, ah, al, t, u, am, ai, d, A, aj, ak, v, w, an, e, ao int32
	var ap int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == -1 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(B) <= uint32(l2) {
		goto j
	}
	n = B - l2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		f = l
		b = n
		c = g
		goto a
	}
	C = n << 2
	if C == 0 {
		f = l
		b = n
		c = g
		goto a
	}
	base.MemoryCopy(m, g, g+4, C)
	f = l
	b = n
	c = g
a:
	if l3&255 != 0 {
		goto k
	}
	if b != 0 {
		goto b
	}
d:
	d = 0
e:
	if uint32(d) < uint32(int32(uint32(f)>>2)) {
		goto l
	}
	v = f
	w = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return
b:
	ah = b << 2
	al = *(*int32)(unsafe.Add(a, uint32(c+ah+-4)))
	if al != 0 {
		d = b
		goto e
	}
	t = ah
	u = b
m:
	if t == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+-4+t)))
	if am == 0 {
		t = t + -4
		u = u + -1
		goto m
	}
	if uint32(u) < uint32(b) {
		goto n
	}
	ai = b
o:
	d = ai
	goto e
f:
	s = aa + -4
	ac = N << 2
	ad = ab
p:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32(ae)>>(uint(i)%32)) | ad
	af = -4
	ag = ac + af
	if ag != 0 {
		s = s + af
		ac = ag
		ad = ae << (uint(j) % 32)
		goto p
	}
	goto b
q:
	if N == 0 {
		goto b
	}
	aa = r
	ab = Y
	goto f
r:
	Fn8566(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8566(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
j:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto g
i:
	D = 4
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E+D)))
	h = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(l2) < uint32(h) {
		goto t
	}
	if h == 0 {
		x = D
		goto h
	}
	o = h << 2
	p = Fn12722(m, o)
	a = m.M
	if p == 0 {
		goto s
	}
	if o == 0 {
		x = p
		goto h
	}
	base.MemoryCopy(m, p, F, o)
	x = p
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto g
t:
	y = h - l2
	q = y << 2
	z = Fn12722(m, q)
	a = m.M
	if z == 0 {
		goto r
	}
	if q == 0 {
		goto u
	}
	base.MemoryCopy(m, z, F+l2<<2, q)
u:
	f = y
	b = y
	c = z
	goto a
k:
	if b == 0 {
		goto d
	}
	i = l3 & 255
	G = 0
	j = (G - l3) & 31
	H = 2
	I = b << (uint(H) % 32)
	J = c + I
	K = I + -4
	L = int32(uint32(K)>>(uint(H)%32)) + 1
	N = L & 3
	if uint32(K) < 12 {
		aa = J
		ab = G
		goto f
	}
	k = J
	O = L & 2147483644
	P = 0
v:
	Q = -4
	R = k + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(uint32(S)>>(uint(i)%32)) | P
	T = k + -8
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = int32(int64(int32(uint32(U)>>(uint(i)%32))) | int64(S<<(uint(j)%32)))
	V = k + -12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = int32(int64(int32(uint32(W)>>(uint(i)%32))) | int64(U<<(uint(j)%32)))
	r = k + -16
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(int32(uint32(X)>>(uint(i)%32))) | int64(W<<(uint(j)%32)))
	Y = X << (uint(j) % 32)
	Z = O + Q
	if Z != 0 {
		k = r
		O = Z
		P = Y
		goto v
	}
	goto q
n:
	ai = u
	goto o
w:
	Fn8566(m, 4, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	an = m.G0
	e = an - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19772984
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19773020
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11141(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(f) < uint32(d) {
		goto x
	}
	A = 0
	if f == A {
		v = A
		w = c
		goto c
	}
	if d == 0 {
		Fn12725(m, c)
		a = m.M
		v = A
		w = 4
		goto c
	}
	aj = d << 2
	ak = Fn12727(m, c, aj)
	a = m.M
	if ak == 0 {
		goto w
	}
	v = d
	w = ak
	goto c
}
func Fn11522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, e, A, aR, E, W, ap, y, bC, w, bD, s, o, F, aS, aq int32
	var aT, i, G, aU, ar, j, X, Y, Z, aV, bE, bF, as, bG, at, aW int32
	var aX, bH, aa, au, aY, bI, av, bJ, aw, bK, ax, H, ab, bL, aZ, I int32
	var bM, a0, bN, a1, B, t, bO, J, K, bP, a2, ay, bQ, a3, bR, L int32
	var N, bS, z, bT, u, p, C, ac, bU, b, a4, az, a5, k, O, a6 int32
	var aA, l, ad, ae, af, a7, bV, bW, aB, bX, aC, a8, a9, bY, ag, aD int32
	var ba, bZ, aE, b0, aF, b1, aG, P, ah, b2, bb, Q, bc, b3, bd, b4 int32
	var be, D, v, b5, R, S, b6, bf, aH, b7, bg, b8, T, U, b9, ca int32
	var h, ai, aI, bh, cb, aJ, bi, cc, aK, bj, cd, aL, bk, ce, aM, bl int32
	var cf, aN, bm, cg, aO, bn, bo, ch, aP, bp, ci, aQ, bq, cj, br, bs int32
	var ck, cl, V, n, cm, x, aj, cn, c, ak, al, co, d int32
	var bt, q, f, am, bu, bv, r, g, bw, an, bx, by, ao, bz, bA int64
	bB = m.G0
	e = bB - 48
	m.G0 = e
	A = 1
	if l2 == 0 {
		n = A
		goto c
	}
	if uint32(l1) < uint32(l2) {
		goto w
	}
	aR = l2 + -4
	if uint32(l2) < uint32(aR) {
		goto x
	}
	E = aR
y:
	W = l2 + -1
	if uint32(E) < uint32(W) {
		goto z
	}
	ap = W
A:
	y = W
B:
	if uint32(E) < uint32(y) {
		goto C
	}
	s = ap
D:
	if uint32(l2) < uint32(s) {
		goto E
	}
	if l2 != s {
		goto F
	}
	n = 0
c:
	m.G0 = e + 48
	return n
w:
	ak = 0
	al = 19771000
	co = m.G0
	d = co - 32
	m.G0 = d
	if uint32(l1) < uint32(ak) {
		goto G
	}
	if uint32(l1) < uint32(l2) {
		goto H
	}
	ao = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ak) <= uint32(l2) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao | base.I64_extend_i32_u(d+8)
	Fn8589(m, 16778123, d+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aj = 19775556
	cn = m.G0
	c = cn - 32
	m.G0 = c
	if uint32(l2) < uint32(u) {
		goto K
	}
	if uint32(l2) < uint32(l2) {
		goto L
	}
	an = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(u) <= uint32(l2) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8668(m, 19632748, 43, 19775572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cm = m.G0
	x = cm - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	bw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bw | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bw | base.I64_extend_i32_u(x+12)
	Fn8589(m, 16778292, x+16, 19775540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8668(m, 19632748, 43, 19775572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	E = 0
	goto y
z:
	ap = E
	goto A
Q:
	s = y + 0
	goto D
C:
	if uint32(y) < uint32(l2) {
		goto R
	}
	bC = m.G0
	w = bC - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = y
	bt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bt | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bt | base.I64_extend_i32_u(w+12)
	Fn8589(m, 16778292, w+16, 19775540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(l0+y))))
	if bD < -64 {
		y = y + -1
		goto B
	}
	goto Q
o:
	if 255 < uint32(h) {
		goto S
	}
	ai = 1
	if uint32((h+-97)&255) < 26 {
		V = ai
		goto d
	}
	if h == 95 {
		V = ai
		goto d
	}
	if uint32((h+-48)&255) < 10 {
		V = ai
		goto d
	}
	if uint32(h+-65) < 26 {
		V = ai
		goto d
	}
S:
	if uint32(h) < 63744 {
		goto T
	}
	aI = 398
U:
	bh = aI + 199
	cb = *(*int32)(unsafe.Add(a, uint32(bh<<3)+uint32(_consts[168])))
	if uint32(h) < uint32(cb) {
		goto V
	}
	aJ = bh
W:
	bi = aJ + 99
	cc = *(*int32)(unsafe.Add(a, uint32(bi<<3)+uint32(_consts[168])))
	if uint32(h) < uint32(cc) {
		goto X
	}
	aK = bi
Y:
	bj = aK + 50
	cd = *(*int32)(unsafe.Add(a, uint32(bj<<3)+uint32(_consts[168])))
	if uint32(h) < uint32(cd) {
		goto Z
	}
	aL = bj
aa:
	bk = aL + 25
	ce = *(*int32)(unsafe.Add(a, uint32(bk<<3)+uint32(_consts[168])))
	if uint32(h) < uint32(ce) {
		goto ab
	}
	aM = bk
ac:
	bl = aM + 12
	cf = *(*int32)(unsafe.Add(a, uint32(bl<<3)+uint32(_consts[168])))
	if uint32(h) < uint32(cf) {
		goto ad
	}
	aN = bl
ae:
	bm = aN + 6
	cg = *(*int32)(unsafe.Add(a, uint32(bm<<3)+uint32(_consts[168])))
	if uint32(h) < uint32(cg) {
		goto af
	}
	aO = bm
ag:
	bn = 3
	bo = aO + bn
	ch = *(*int32)(unsafe.Add(a, uint32(bo<<(uint(bn)%32))+uint32(_consts[168])))
	if uint32(h) < uint32(ch) {
		goto ah
	}
	aP = bo
ai:
	bp = aP + 2
	ci = *(*int32)(unsafe.Add(a, uint32(bp<<3)+uint32(_consts[168])))
	if uint32(h) < uint32(ci) {
		goto aj
	}
	aQ = bp
ak:
	bq = aQ + 1
	cj = *(*int32)(unsafe.Add(a, uint32(bq<<3)+uint32(_consts[168])))
	if uint32(h) < uint32(cj) {
		goto al
	}
	br = bq
am:
	bs = br << 3
	ck = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[168])))
	cl = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[169])))
	V = base.B2i32(uint32(ck) <= uint32(h)) & base.B2i32(uint32(h) <= uint32(cl))
d:
	n = V&255 ^ 1
	goto c
an:
	if uint32(C) < 4294967232 {
		n = A
		goto c
	}
	a4 = l2 - u
	if 4294967264 <= uint32(C) {
		goto ao
	}
	az = 2
ap:
	if uint32(az) <= uint32(a4) {
		k = az
		goto p
	}
	n = A
	goto c
E:
	ac = 19775556
	bU = m.G0
	b = bU - 32
	m.G0 = b
	if uint32(l2) < uint32(s) {
		goto aq
	}
	if uint32(l2) < uint32(l2) {
		goto ar
	}
	am = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(s) <= uint32(l2) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	o = l0 + s
	F = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if -1 < F {
		goto q
	}
	if 4294967232 <= uint32(F) {
		goto at
	}
	n = 0
	goto c
q:
	z = W
au:
	if uint32(z) <= uint32(E) {
		u = ap
		goto av
	}
	if uint32(l2) <= uint32(z) {
		goto O
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(l0+z))))
	if bT < -64 {
		z = z + -1
		goto au
	}
	u = z + 0
av:
	if uint32(l2) < uint32(u) {
		goto J
	}
	if l2 == u {
		n = A
		goto c
	}
	p = l0 + u
	C = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if C <= -1 {
		goto an
	}
	h = C & 255
	goto o
at:
	aS = l2 - s
	if 4294967264 <= uint32(F) {
		goto aw
	}
	aq = 2
ax:
	if uint32(aq) <= uint32(aS) {
		i = aq
		goto r
	}
	n = 0
	goto c
r:
	G = e + 28
	if i == 0 {
		goto s
	}
	aU = i + -7
	if uint32(i) < uint32(aU) {
		goto ay
	}
	ar = aU
az:
	j = 0
aA:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	Y = base.I32_extend8_s(X)
	if Y < 0 {
		goto aB
	}
	if ((o+3)&-4-o-j)&3 != 0 {
		goto aC
	}
	if uint32(ar) <= uint32(j) {
		H = j
		goto t
	}
	Z = j
aD:
	aV = o + Z
	bE = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if (bE|bF)&-2139062144 != 0 {
		H = Z
		goto t
	}
	as = Z + 8
	if uint32(as) < uint32(ar) {
		Z = as
		goto aD
	}
	H = as
t:
	if uint32(i) <= uint32(H) {
		I = H
		goto e
	}
	ab = H
aE:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(o+ab))))
	if bL < 0 {
		I = ab
		goto e
	}
	aZ = ab + 1
	if i != aZ {
		ab = aZ
		goto aE
	}
s:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bM != 1 {
		goto aG
	}
	n = 0
	goto c
aH:
	aT = 4
	if uint32(aT) <= uint32(aS) {
		goto aI
	}
	n = 0
	goto c
aw:
	if 4294967280 <= uint32(F) {
		goto aH
	}
	aq = 3
	goto ax
aI:
	if uint32(F) <= 4294967287 {
		i = aT
		goto r
	}
	n = 0
	goto c
ay:
	ar = 0
	goto az
e:
	if uint32(I) < uint32(i) {
		j = I
		goto aA
	}
	goto s
aC:
	I = j + 1
	goto e
aB:
	q = 1103806595072
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[131]))))
	switch bG + -2 {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	default:
		f = q
	}
a:
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = f | base.I64_extend_i32_u(j)
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto aF
k:
	I = ax + 1
	goto e
f:
	aw = j + 2
	if uint32(i) <= uint32(aw) {
		f = 0
		goto a
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(o+aw))))
	if bK <= -65 {
		ax = aw
		goto k
	}
	f = 2203318222848
	goto a
aM:
	au = int32(*(*int8)(unsafe.Add(a, uint32(o+aX))))
	switch X + -240 {
	case 0:
		goto aN
	default:
	case 4:
		goto aO
	}
	if 2 < uint32((Y+15)&255) {
		f = q
		goto a
	}
	if au < -64 {
		goto l
	}
	f = q
	goto a
aP:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o+aW))))
	switch X + -224 {
	case 0:
		goto aQ
	default:
	case 13:
		goto aR
	}
	if uint32((Y+31)&255) < 12 {
		goto aS
	}
	if Y&-2 != -18 {
		f = q
		goto a
	}
	if aa < -64 {
		goto f
	}
	f = q
	goto a
aT:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(o+at))))
	if -65 < bH {
		f = q
		goto a
	}
	ax = at
	goto k
aL:
	aX = j + 1
	if uint32(aX) < uint32(i) {
		goto aM
	}
	f = 0
	goto a
aK:
	aW = j + 1
	if uint32(aW) < uint32(i) {
		goto aP
	}
	f = 0
	goto a
aJ:
	at = j + 1
	if uint32(at) < uint32(i) {
		goto aT
	}
	f = 0
	goto a
aR:
	if -97 < aa {
		f = q
		goto a
	}
	goto f
aQ:
	if aa&-32 == -96 {
		goto f
	}
	f = q
	goto a
aS:
	if aa < -64 {
		goto f
	}
	f = q
	goto a
l:
	aY = j + 2
	if uint32(aY) < uint32(i) {
		goto aU
	}
	f = 0
	goto a
aO:
	if -113 < au {
		f = q
		goto a
	}
	goto l
aN:
	if uint32((au+112)&255) < 48 {
		goto l
	}
	f = q
	goto a
aU:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(o+aY))))
	if !(bI <= -65) {
		f = 2203318222848
		goto a
	}
	av = j + 3
	if uint32(i) <= uint32(av) {
		f = 0
		goto a
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(o+av))))
	if bJ < -64 {
		ax = av
		goto k
	}
	f = 3302829850624
	goto a
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a0 + bN
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = a0
	a1 = e + 16
	B = e + 40
	t = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if t != bO {
		goto aV
	}
	L = 0
	N = 0
g:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(a1))) = L
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bS&1 == 0 {
		goto P
	}
	goto q
aV:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = t + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if -1 < base.I32_extend8_s(K) {
		L = J
		N = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = t + 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	a2 = bP & 63
	ay = K & 31
	if !(223 < uint32(K)) {
		L = J
		N = ay<<6 | a2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = t + 3
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	a3 = a2<<6 | bQ&63
	if !(240 <= uint32(K)) {
		L = J
		N = a3 | ay<<12
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = t + 4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	L = J
	N = a3<<6 | bR&63 | ay<<18&1835008
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	O = e + 28
	if k == 0 {
		goto u
	}
	a6 = k + -7
	if uint32(k) < uint32(a6) {
		goto aW
	}
	aA = a6
aX:
	l = 0
aY:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p+l))))
	ae = base.I32_extend8_s(ad)
	if ae < 0 {
		goto aZ
	}
	if ((p+3)&-4-p-l)&3 != 0 {
		goto a0
	}
	if uint32(aA) <= uint32(l) {
		P = l
		goto v
	}
	af = l
a1:
	a7 = p + af
	bV = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if (bV|bW)&-2139062144 != 0 {
		P = af
		goto v
	}
	aB = af + 8
	if uint32(aB) < uint32(aA) {
		af = aB
		goto a1
	}
	P = aB
v:
	if uint32(k) <= uint32(P) {
		Q = P
		goto h
	}
	ah = P
a2:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(p+ah))))
	if b2 < 0 {
		Q = ah
		goto h
	}
	bb = ah + 1
	if k != bb {
		ah = bb
		goto a2
	}
u:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
a3:
	bc = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b3 == bc {
		n = bc
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bd + b4
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bd
	be = e + 8
	D = e + 40
	v = *(*int32)(unsafe.Add(a, uint32(D)))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if v != b5 {
		goto a4
	}
	T = 0
	U = 0
i:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(be))) = T
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9&1 == 0 {
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = ca
	goto o
a5:
	a5 = 4
	if uint32(a4) < uint32(a5) {
		n = A
		goto c
	}
	if 4294967287 < uint32(C) {
		n = A
		goto c
	}
	k = a5
	goto p
ao:
	if 4294967280 <= uint32(C) {
		goto a5
	}
	az = 3
	goto ap
aW:
	aA = 0
	goto aX
h:
	if uint32(Q) < uint32(k) {
		l = Q
		goto aY
	}
	goto u
a0:
	Q = l + 1
	goto h
aZ:
	r = 1103806595072
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[131]))))
	switch bX + -2 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	default:
		g = r
	}
b:
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = g | base.I64_extend_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	goto a3
m:
	Q = aG + 1
	goto h
j:
	aF = l + 2
	if uint32(k) <= uint32(aF) {
		g = 0
		goto b
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(p+aF))))
	if b1 <= -65 {
		aG = aF
		goto m
	}
	g = 2203318222848
	goto b
a9:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(p+a9))))
	switch ad + -240 {
	case 0:
		goto ba
	default:
	case 4:
		goto bb
	}
	if 2 < uint32((ae+15)&255) {
		g = r
		goto b
	}
	if aD < -64 {
		goto n
	}
	g = r
	goto b
bc:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(p+a8))))
	switch ad + -224 {
	case 0:
		goto bd
	default:
	case 13:
		goto be
	}
	if uint32((ae+31)&255) < 12 {
		goto bf
	}
	if ae&-2 != -18 {
		g = r
		goto b
	}
	if ag < -64 {
		goto j
	}
	g = r
	goto b
bg:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(p+aC))))
	if -65 < bY {
		g = r
		goto b
	}
	aG = aC
	goto m
a8:
	a9 = l + 1
	if uint32(a9) < uint32(k) {
		goto a9
	}
	g = 0
	goto b
a7:
	a8 = l + 1
	if uint32(a8) < uint32(k) {
		goto bc
	}
	g = 0
	goto b
a6:
	aC = l + 1
	if uint32(aC) < uint32(k) {
		goto bg
	}
	g = 0
	goto b
be:
	if -97 < ag {
		g = r
		goto b
	}
	goto j
bd:
	if ag&-32 == -96 {
		goto j
	}
	g = r
	goto b
bf:
	if ag < -64 {
		goto j
	}
	g = r
	goto b
n:
	ba = l + 2
	if uint32(ba) < uint32(k) {
		goto bh
	}
	g = 0
	goto b
bb:
	if -113 < aD {
		g = r
		goto b
	}
	goto n
ba:
	if uint32((aD+112)&255) < 48 {
		goto n
	}
	g = r
	goto b
bh:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(p+ba))))
	if !(bZ <= -65) {
		g = 2203318222848
		goto b
	}
	aE = l + 3
	if uint32(k) <= uint32(aE) {
		g = 0
		goto b
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(p+aE))))
	if b0 < -64 {
		aG = aE
		goto m
	}
	g = 3302829850624
	goto b
a4:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = v + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if -1 < base.I32_extend8_s(S) {
		T = R
		U = S
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = v + 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bf = b6 & 63
	aH = S & 31
	if !(223 < uint32(S)) {
		T = R
		U = aH<<6 | bf
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = v + 3
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bg = bf<<6 | b7&63
	if !(240 <= uint32(S)) {
		T = R
		U = bg | aH<<12
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = v + 4
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	T = R
	U = bg<<6 | b8&63 | aH<<18&1835008
	goto i
T:
	aI = 0
	goto U
V:
	aJ = aI
	goto W
X:
	aK = aJ
	goto Y
Z:
	aL = aK
	goto aa
ab:
	aM = aL
	goto ac
ad:
	aN = aM
	goto ae
af:
	aO = aN
	goto ag
ah:
	aP = aO
	goto ai
aj:
	aQ = aP
	goto ak
al:
	br = aQ
	goto am
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	by = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = by | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	bx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bx | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bx | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao | base.I64_extend_i32_u(d+8)
	Fn8589(m, 16778798, d+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	bA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bA | base.I64_extend_i32_u(d+8)
	Fn8589(m, 16778798, d+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	bz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bz | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bz | base.I64_extend_i32_u(d+8)
	Fn8589(m, 16778741, d+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11626(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, b, Q, R, S, T, U, p, V, W, X, q, r, i int32
	var j, s, t, u, c, k, v, d, Y, w, x, Z, y, aa, z, A int32
	var B, e, ab, ac, C, ad, D, E, F, f, ae, af, G, ag, H, I int32
	var J, g, ah, ai, K, aj, L, N, O, h, ak, al, P, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto d
	}
	o = n
	b = l
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	switch Q + -2 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
a:
	p = o + -1
	if p != 0 {
		o = p
		b = b + 16
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if V != 0 {
		Fn12725(m, l)
		a = m.M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if W != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		Fn12725(m, X)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if r == 0 {
		goto i
	}
	i = 0
j:
	j = q + i*12
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == 0 {
		goto k
	}
	u = t
	c = s
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v + -1
	if v != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w + -1
	if w != 1 {
		goto b
	}
	if uint32(Y+11) < 4 {
		goto b
	}
	Fn12724(m, d)
	a = m.M
b:
	x = u + -1
	if x != 0 {
		u = x
		c = c + 8
		goto l
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Z != 0 {
		Fn12725(m, s)
		a = m.M
	}
	y = i + 1
	if y != r {
		i = y
		goto j
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aa != 0 {
		Fn12725(m, q)
		a = m.M
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto m
	}
	B = A
	e = z
n:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
		Fn12725(m, ac)
		a = m.M
	}
	C = B + -1
	if C != 0 {
		B = C
		e = e + 20
		goto n
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ad != 0 {
		Fn12725(m, z)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		goto o
	}
	F = E
	f = D
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(f+4)))
		Fn12725(m, af)
		a = m.M
	}
	G = F + -1
	if G != 0 {
		F = G
		f = f + 16
		goto p
	}
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ag != 0 {
		Fn12725(m, D)
		a = m.M
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if I == 0 {
		goto q
	}
	J = I
	g = H
r:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
		Fn12725(m, ai)
		a = m.M
	}
	K = J + -1
	if K != 0 {
		J = K
		g = g + 12
		goto r
	}
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aj != 0 {
		Fn12725(m, H)
		a = m.M
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if N == 0 {
		goto s
	}
	O = N
	h = L
t:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(h+4)))
		Fn12725(m, al)
		a = m.M
	}
	P = O + -1
	if P != 0 {
		O = P
		h = h + 12
		goto t
	}
s:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if am != 0 {
		Fn12725(m, L)
		a = m.M
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		Fn12725(m, ao)
		a = m.M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if ap != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+208))
		Fn12725(m, aq)
		a = m.M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ar != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		Fn12725(m, as)
		a = m.M
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		Fn12725(m, au)
		a = m.M
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		Fn12725(m, aw)
		a = m.M
	}
	return
c:
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn12725(m, U)
	a = m.M
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if T == 0 {
		goto a
	}
	goto c
g:
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if S != 0 {
		goto c
	}
	goto a
f:
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if R != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn11635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, O, b, P, n, o, Q, R, S, T, U, c, h, p, V, W int32
	var i, j, k, l, d, X, q, Y, r, Z, s, t, u, aa, e, ab int32
	var v, ac, f, ad, w, ae, af, ag, ah, x, ai, aj, y, z, A, B int32
	var ak, al, am, an, C, D, E, F, G, H, I, J int32
	var ao, ap, aq, ar, K, as, at, au, av, aw, ax, ay, L, N, az, aA int64
	var aB, aC int64
	_, _ = ab, ad
	g = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if o == 255 {
		goto d
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+61)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+63)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	i = o
	j = S
	k = T
	l = U
b:
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I32_wrap_i64(K)&1 != 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	L = at
	N = as
f:
	d = l0 + 16
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+90)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+90)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if t != 0 {
		goto g
	}
	u = l0
h:
	aa = *(*int32)(unsafe.Add(a, uint32(u)+68))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ab = base.B2i32(e == 2)
	if e == 2 {
		goto i
	}
	v = l1
j:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+84))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ad = base.B2i32(f == 2)
	if f == 2 {
		goto k
	}
	w = l1
l:
	ae = *(*int32)(unsafe.Add(a, uint32(w)+76))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if z == 255 {
		goto a
	}
	if z == 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
	if B != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn11504(m, ak, al)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aC
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+61)) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ai | t
	if f == 2 {
		goto m
	}
	C = f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C
	if e == 2 {
		goto o
	}
	D = e
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = D
	if n&255 == 2 {
		goto q
	}
	E = n
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(E)
	if s&255 == 2 {
		goto s
	}
	F = s
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(F)
	if r&255 == 2 {
		goto u
	}
	G = r
v:
	*(*uint8)(unsafe.Add(a, uint32(l0)+90)) = uint8(G)
	if q&255 == 2 {
		goto w
	}
	H = q
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(H)
	if y&255 == 2 {
		goto y
	}
	I = y
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(I)
	if x&255 == 2 {
		goto A
	}
	J = x
B:
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(J)
	m.G0 = b + 48
	return l0
d:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if c == 2 {
		goto c
	}
	if c == 255 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	if p < 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = c
	j = h
	k = W
	l = V
	goto b
c:
	i = c
	j = g
	k = g
	l = g
	goto b
C:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	L = K
	N = au
	goto f
g:
	u = l1
	goto h
i:
	v = l0
	goto j
k:
	w = l0
	goto l
m:
	C = ag
	goto n
o:
	D = af
	goto p
q:
	E = P
	goto r
s:
	F = Z
	goto t
u:
	G = Y
	goto v
w:
	H = X
	goto x
y:
	I = aj
	goto z
A:
	J = ah
	goto B
}
func Fn11703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, i, J, K, q, k, r, l, s, t, u, L, j, c, g int32
	var N, O, P, n, Q, v, R, d, S, w, x, y, z, A, B, T int32
	var U, C, D, E, o, F, V, G, W, p, X, h, Y, e, Z, aa int32
	var f, ab int32
	var H int64
	I = m.G0
	b = I - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+354)))
	if J != 1 {
		q = 0
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+355)))
	q = K
g:
	Fn11533(m, b+4, l1, l2, l3)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 2 {
		u = k
		goto h
	}
	if r != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q&1 == 0 {
		j = k
		c = l
		goto b
	}
	Fn11532(m, b+48, l3, k, l, l, l1, l2)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t != 2 {
		goto j
	}
	u = s
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
a:
	m.G0 = b + 64
	return
k:
	aa = m.G0
	f = aa - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19768424
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11141(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Y = m.G0
	e = Y - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19768424
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11141(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c:
	X = m.G0
	h = X - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 48
	*(*int32)(unsafe.Add(a, uint32(h))) = 19770168
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8589(m, 16780778, h+8, 19770216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(c) < uint32(p) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
n:
	if F != 1 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = W
	goto d
e:
	if uint32(c) < uint32(g) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
o:
	x = l2 + 192
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	z = l1 + 656
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B)+354)))
	if T != A {
		C = y
		goto p
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B)+355)))
	C = U
p:
	Fn11557(m, b+48, z, x, b+4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if E == 2 {
		G = D
		goto q
	}
	if E != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C&1 == 0 {
		p = o
		goto d
	}
	Fn11556(m, b+32, b+4, D, o, o, z, x)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F != 2 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = V
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto a
i:
	w = 0
	goto f
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if g == c {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+304))
	P = *(*int32)(unsafe.Add(a, uint32(i)+308))
	if O == P {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if uint32(c+1) < uint32(g) {
		goto r
	}
	if uint32(c) <= uint32(n) {
		goto o
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	H = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<(uint(H)%64) | base.I64_extend_i32_u(b+44)
	v = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4956))<<(uint(H)%64) | base.I64_extend_i32_u(b+v)
	R = m.G0
	d = R - v
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16778523
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767568
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if t != 1 {
		w = 0
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = s
	c = L
	goto b
}
func Fn11747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, h, x, d, j, g, y, k, z, l, A, B, C, i, n int32
	var D, o, p, E, q, r, s, F, G, H, t, u, e, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, f, W, X, Y, Z, aa int32
	var v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, c int32
	var an int64
	w = m.G0
	b = w - 48
	m.G0 = b
	h = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&h == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	k = l0 + 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if z&128 != 0 {
		goto g
	}
	l = 1
	A = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, l)
	a = m.M
	if A != 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776875, 7)
	a = m.M
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = 1
	n = 4
	D = Fn8674(m, b+20, 19777761, n, b+n, 4970)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if p != i {
		goto h
	}
	if o&1 == 0 {
		goto i
	}
h:
	if p != 0 {
		c = i
		goto a
	}
	if o&1 == 0 {
		goto b
	}
	c = i
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 20103655, 4)
	a = m.M
	c = am
	goto a
b:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 19777040, 1)
	a = m.M
	c = ai
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if W&128 != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19631645, 2)
	a = m.M
	if aa == 0 {
		goto b
	}
	c = 1
	goto a
g:
	E = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if E != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19631696
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 19
	r = 4
	s = b + r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	F = Fn9209(m, s, 19776875, 7)
	a = m.M
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	H = Fn8674(m, b+40, 19777761, r, b+36, 4970)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if u != q {
		goto d
	}
	if t&1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if I&128 != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19631645, 2)
	a = m.M
	if N != 0 {
		goto c
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19631421, 2)
	a = m.M
	if V == 0 {
		goto b
	}
	c = 1
	goto a
k:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, 19776083, 1)
	a = m.M
	if R != 0 {
		goto c
	}
	goto e
d:
	if u != 0 {
		goto c
	}
	if t&1 == 0 {
		goto e
	}
	goto c
j:
	v = 1
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19776083, v)
	a = m.M
	if ae != 0 {
		c = v
		goto a
	}
	goto b
	goto b
}
