//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p34"
	"math"
	"unsafe"
)

func Fn261(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, aA, 16891482)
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
	Fn4007(m, f)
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
	aE = Fn64(m, l0)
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
	aN = Fn64(m, l0)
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
	aV = Fn64(m, l0)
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
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn5197(m, bj, 16)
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
	a2 = Fn68(m, af, 5, l0, 16)
	a = m.M
	if a2 == af {
		goto c
	}
	ag = Fn261(m, l0)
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
	Fn4467(m, a0, 16891482)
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
	Fn4007(m, i)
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
	u = Fn110(m, l0, ag, 2)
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
	Fn4467(m, ba, 16927810)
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
	b = Fn5197(m, a8, 36)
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
	as = Fn263(m, l0)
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
func Fn303(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	R = Fn2579(m, 4)
	a = m.M
	if R != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = Fn1228(m, aG)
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
	Fn4467(m, aD, 16891482)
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
	Fn4007(m, n)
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
	Fn5245(m, 16794901, 17018182)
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
	bh = Fn4493(m)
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
	Fn2582(m, d)
	a = m.M
	l = f
	goto a
c:
	as = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bf + -1
	goto h
x:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	be = Fn1228(m, bd)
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
	aO = Fn64(m, l0)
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
	aU = Fn794(m, aT, i+8, i+12)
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
	Fn4467(m, aK, 16891482)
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
	Fn4007(m, p)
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
	ap = Fn2581(m, d, o<<3)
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
	am = Fn296(m, l0)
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
	j = Fn440(m, l0, af, aW, aX, e)
	a = m.M
	if j == 0 {
		c = q
		goto b
	}
	ag = l0 + 20
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	aZ = Fn5198(m, aY, j)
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
	Fn2323(m, j)
	a = m.M
	c = q
	goto b
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = Fn3791(m, j, 0, a0, a1, a2, a3, a4)
	a = m.M
	c = a5
	goto b
t:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = Fn1228(m, bu)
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
		bi = Fn4493(m)
		a = m.M
		f = 0
		goto d
	}
	G = F + 12
	k = Fn5197(m, bg, G)
	a = m.M
	if k != 0 {
		goto O
	}
	bj = Fn4493(m)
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
	Fn5245(m, 16794901, 17018182)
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
	bF = Fn5331(m)
	a = m.M
	bG = Fn4006(m, bF, 1)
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
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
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
	b0 = Fn89(m, l0, bW, bX, ag, bY, ai, 16975420, ab)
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
	Fn4467(m, by, 16891482)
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
	Fn4007(m, d)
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
	cf = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cj = Fn89(m, l0, cf, cg, ay, ch, aA, 16780355, at)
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
	p = Fn3775(m, X, W, Y, bN, bM, bQ, bR, bS)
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
	bU = Fn4469(m)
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
	cy = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cC = Fn89(m, l0, cy, cz, aQ, cA, aS, 16780407, aL)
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
	cR = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cV = Fn89(m, l0, cR, cS, a8, cT, ba, 16887562, a3)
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
	da = *(*int32)(unsafe.Add(a, _consts[4]))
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
	de = Fn89(m, l0, da, db, bq, dc, bs, 16887616, bl)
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
func Fn363(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, e, y, z, f, k, A, B, aB, C, D, E, F, aC, aD, l int32
	var aE, G, aF, aG, o, aH, H, aI, aJ, aK, I, p, g, n, J, K int32
	var aL, L, N, O, P, aM, Q, R, aN, aO, S, aP, aQ, aR, q, aS int32
	var T, aT, U, V, W, aU, d, X, aV, Y, aW, aX, aY, aZ, r, Z int32
	var aa, ab, ac, a0, ad, a1, ae, a2, af, ag, ah, a3, ai, a4, a5, s int32
	var aj, t, ak, al, am, a6, a7, a8, an, a9, ba, u, bb, bc, h, ao int32
	var bd, be, ap, v, bf, w, aq, x, ar, as, i, at, bg, bh, bi, au int32
	var bj, bk, bl, b, j, bm, av, bn, aw, bo, ax, c, bp, ay, az int32
	_ = a0
	aA = m.G0
	e = aA - 16
	m.G0 = e
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		c = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != aE {
		o = 0
		goto p
	}
	G = 0
	aF = Fn64(m, l0)
	a = m.M
	if aF < G {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	o = aG
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(aH+l<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(H+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aK == 0 {
		aj = o
		goto f
	}
	I = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	if o != 0 {
		ay = 0
		az = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = p + 1
	if p == 4000 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto r
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aC, 16891482)
	a = m.M
	goto e
o:
	k = m.G0
	A = *(*int32)(unsafe.Add(a, uint32(f+788)))
	B = 8192
	if uint32(A+B) < uint32(k) {
		F = 0
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if aB != 0 {
		D = 1
		E = A
		goto t
	}
	Fn4007(m, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f+788)))
	D = base.B2i32(uint32(k) <= uint32(C+B))
	E = C
t:
	F = D & base.B2i32(uint32(E+-16384) <= uint32(k))
s:
	m.G0 = k
	if F == 0 {
		goto e
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = az + -1
	m.G0 = e + 16
	return ay
a:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ay = c
	az = bp
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = G
	goto a
f:
	t = 0
	if aj != 0 {
		c = t
		goto a
	}
	ak = Fn345(m, l0)
	a = m.M
	if ak == 0 {
		goto i
	}
	al = l0 + 88
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am + 1
	if am == 4000 {
		goto u
	}
	a6 = Fn5331(m)
	a = m.M
	a7 = Fn4006(m, a6, 1)
	a = m.M
	if a7 == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		h = 0
		goto c
	}
	an = l0 + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	ba = Fn70(m, l0, 698)
	a = m.M
	if ba == 0 {
		goto j
	}
	u = Fn74(m, l0)
	a = m.M
	if u == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb == 0 {
		h = u
		goto c
	}
	bc = Fn4469(m)
	a = m.M
	if bc == 0 {
		h = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
w:
	h = 0
c:
	ao = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd + -1
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		goto i
	}
	ap = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < ap {
		i = ap
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + bf + -4
	aq = v
x:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ar+-4) < 3 {
		goto y
	}
	if ar != 0 {
		i = x
		goto k
	}
y:
	as = aq + -1
	if 0 < as {
		w = w + -4
		aq = as
		goto x
	}
	i = x
k:
	if i == 0 {
		c = t
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bh = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if h != 0 {
		goto z
	}
	au = 0
A:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if at != 0 {
		goto B
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bl, 16822687)
	a = m.M
	j = bk
l:
	if j == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm == 0 {
		c = j
		goto a
	}
C:
	av = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if aw == av {
		ax = av
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bo
D:
	if ax == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q == 0 {
		goto E
	}
	R = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + -1
	s = Q
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	aj = s
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aM, 16891482)
	a = m.M
	goto m
r:
	n = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(g+788)))
	K = 8192
	if uint32(J+K) < uint32(n) {
		P = 0
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if aL != 0 {
		N = 1
		O = J
		goto G
	}
	Fn4007(m, g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g+788)))
	N = base.B2i32(uint32(n) <= uint32(L+K))
	O = L
G:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(n))
F:
	m.G0 = n
	if P == 0 {
		goto m
	}
	goto h
E:
	aO = Fn345(m, l0)
	a = m.M
	if aO == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aP {
		q = S
		goto H
	}
	aQ = Fn64(m, l0)
	a = m.M
	if aQ < 0 {
		goto I
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aR
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aS+q<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if aT != 698 {
		U = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	U = T
J:
	V = U
K:
	if V == 0 {
		goto b
	}
	W = 0
	aU = Fn66(m, W, 30, l0)
	a = m.M
	if aU == W {
		goto b
	}
	d = Fn165(m, l0)
	a = m.M
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = Fn142(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	aZ = m.G0
	r = aZ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	Z = -5
	if Y == Z {
		goto L
	}
	aa = Y + 1
M:
	ab = -5
	if X == ab {
		goto N
	}
	ac = X + 1
O:
	a0 = Fn89(m, l0, aX, aW, aa, aV, ac, 16794669, e)
	a = m.M
	m.G0 = r + 16
	ad = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if ae == ad {
		af = ad
		goto P
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a2
P:
	if af != 0 {
		ag = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = ag
		ah = l0 + 88
		a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
		*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + -1
		s = ag
		goto n
	}
b:
	ai = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4 + -1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	s = a5
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto K
L:
	aa = Z
	goto M
N:
	ac = ab
	goto O
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	c = t
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(an))) = a9
	goto w
z:
	bi = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = bi
	goto A
B:
	b = Fn5197(m, bj, 24)
	a = m.M
	if b == 0 {
		j = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bh
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b+4))) = au
	j = b
	goto l
}
func Fn368(m *base.Module, l0 int32) int32 {
	a := m.M
	var aP, g, E, F, h, o, G, H, aQ, I, J, K, L, aR, aS, p int32
	var aT, N, aU, aV, s, aW, O, aX, aY, aZ, P, t, i, q, Q, R int32
	var a0, S, T, U, V, a1, W, X, a2, Y, a3, a4, a5, u, a6, d int32
	var a7, a8, Z, aa, a9, ba, ab, bb, bc, bd, be, ac, r, ad, bf, bg int32
	var bh, v, bi, ae, bj, af, ag, ah, bk, e, ai, bl, aj, bm, bn, bo int32
	var bp, w, ak, al, am, an, bq, ao, br, ap, bs, aq, ar, as, bt, at int32
	var bu, bv, x, au, y, av, bw, bx, by, z, bz, f, bA, bB, aw, ax int32
	var bC, bD, ay, bE, bF, bG, bH, az, j, aA, aB, bI, bJ, bK, aC, bL int32
	var bM, A, bN, bO, k, aD, bP, bQ, aE, B, bR, C, aF, D, aG, aH int32
	var l, aI, bS, bT, bU, aJ, bV, bW, bX, b, n, bY, aK, bZ, aL, b0 int32
	var aM, c, b1, aN, aO int32
	_ = bq
	aP = m.G0
	g = aP - 16
	m.G0 = g
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto s
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		c = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aT {
		s = 0
		goto t
	}
	N = 0
	aU = Fn64(m, l0)
	a = m.M
	if aU < N {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	s = aV
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aW+p<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(O+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aZ == 0 {
		au = s
		goto h
	}
	P = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	if s != 0 {
		aN = 0
		aO = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = t + 1
	if t == 4000 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto v
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aR, 16891482)
	a = m.M
	goto g
s:
	o = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(o) {
		L = 0
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aQ != 0 {
		J = 1
		K = G
		goto x
	}
	Fn4007(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(o) <= uint32(I+H))
	K = I
x:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(o))
w:
	m.G0 = o
	if L == 0 {
		goto g
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aO + -1
	m.G0 = g + 16
	return aN
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aN = c
	aO = b1
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = N
	goto a
h:
	y = 0
	if au != 0 {
		c = y
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if av != bw {
		z = av
		goto y
	}
	bx = Fn64(m, l0)
	a = m.M
	if bx < 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = by
y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(bz+z<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if bA != 1 {
		az = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	bB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aw = Fn793(m, bB)
	a = m.M
	if aw != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
c:
	if j == 0 {
		goto l
	}
	aA = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + 1
	if aB == 4000 {
		goto B
	}
	bI = Fn5331(m)
	a = m.M
	bJ = Fn4006(m, bI, 1)
	a = m.M
	if bJ == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK != 0 {
		k = 0
		goto d
	}
	aC = l0 + 8
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	bM = Fn70(m, l0, 698)
	a = m.M
	if bM == 0 {
		goto m
	}
	A = Fn74(m, l0)
	a = m.M
	if A == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bN == 0 {
		k = A
		goto d
	}
	bO = Fn4469(m)
	a = m.M
	if bO == 0 {
		k = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
D:
	k = 0
d:
	aD = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP + -1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		goto l
	}
	aE = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B+-1 < aE {
		l = aE
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = B<<2 + bR + -4
	aF = B
E:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aG+-4) < 3 {
		goto F
	}
	if aG != 0 {
		l = D
		goto n
	}
F:
	aH = aF + -1
	if 0 < aH {
		C = C + -4
		aF = aH
		goto E
	}
	l = D
n:
	if l == 0 {
		c = y
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if k != 0 {
		goto G
	}
	aJ = 0
H:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aI != 0 {
		goto I
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bX, 16822687)
	a = m.M
	n = bW
o:
	if n == 0 {
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bY == 0 {
		c = n
		goto a
	}
J:
	aK = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(bZ+88)))
	if aL == aK {
		aM = aK
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = b0
K:
	if aM == 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W == 0 {
		goto L
	}
	X = l0 + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + -1
	x = W
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	au = x
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, a1, 16891482)
	a = m.M
	goto p
v:
	q = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = 8192
	if uint32(Q+R) < uint32(q) {
		V = 0
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if a0 != 0 {
		T = 1
		U = Q
		goto N
	}
	Fn4007(m, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = base.B2i32(uint32(q) <= uint32(S+R))
	U = S
N:
	V = T & base.B2i32(uint32(U+-16384) <= uint32(q))
M:
	m.G0 = q
	if V == 0 {
		goto p
	}
	goto j
L:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Y != a3 {
		u = Y
		goto O
	}
	a4 = Fn64(m, l0)
	a = m.M
	if a4 < 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = a5
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(a6+u<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 != 1 {
		ac = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Z = Fn793(m, a8)
	a = m.M
	if Z != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
e:
	if r == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != bf {
		v = ad
		goto R
	}
	bg = Fn64(m, l0)
	a = m.M
	if bg < 0 {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bh
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bi+v<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bj != 698 {
		af = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	af = ae
T:
	ag = af
U:
	if ag == 0 {
		goto b
	}
	ah = 0
	bk = Fn66(m, ah, 30, l0)
	a = m.M
	if bk == ah {
		goto b
	}
	e = Fn165(m, l0)
	a = m.M
	if e == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bl = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	bo = Fn142(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = m.G0
	w = bp - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	ak = -5
	if aj == ak {
		goto V
	}
	al = aj + 1
W:
	am = -5
	if ai == am {
		goto X
	}
	an = ai + 1
Y:
	bq = Fn89(m, l0, bn, bm, al, bl, an, 16794669, g)
	a = m.M
	m.G0 = w + 16
	ao = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(br+88)))
	if ap == ao {
		aq = ao
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bs
Z:
	if aq != 0 {
		ar = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = ar
		as = l0 + 88
		bt = *(*int32)(unsafe.Add(a, uint32(as)))
		*(*int32)(unsafe.Add(a, uint32(as))) = bt + -1
		x = ar
		goto q
	}
b:
	at = l0 + 88
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + -1
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	x = bv
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
	goto e
r:
	r = ac
	goto e
Q:
	aa = Fn75(m, l0, Z)
	a = m.M
	if aa == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		r = 0
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ab = 20
	bb = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	bc = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	be = Fn3795(m, aa, 1, a9, ba, bb, bc, bd)
	a = m.M
	ac = be
	goto r
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = 0
	goto U
V:
	al = ak
	goto W
X:
	an = am
	goto Y
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	c = y
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto c
k:
	j = az
	goto c
A:
	ax = Fn75(m, l0, aw)
	a = m.M
	if ax == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bD = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ay = 20
	bE = *(*int32)(unsafe.Add(a, uint32(f+ay)))
	bF = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+ay)))
	bH = Fn3795(m, ax, 1, bC, bD, bE, bF, bG)
	a = m.M
	az = bH
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL
	goto D
G:
	bU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aJ = bU
	goto H
I:
	b = Fn5197(m, bV, 24)
	a = m.M
	if b == 0 {
		n = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bS
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aX
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aJ
	n = b
	goto o
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn2580(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto O
	}
	b3 = Fn4493(m)
	a = m.M
P:
	if b == 0 {
		ax = ay
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	b4 = Fn9540(m, l0)
	a = m.M
	aA = b4 + 2
	g = Fn2579(m, aA)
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
	b9 = Fn495(m, 42, 43, 44, b)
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
	Fn2582(m, aQ)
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
	Fn2582(m, bJ)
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
	Fn2323(m, U)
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
	Fn2323(m, V)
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
	Fn2323(m, W)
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
	Fn2323(m, X)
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
	Fn2323(m, Y)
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
	Fn2582(m, bU)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if bV == 0 {
		goto Y
	}
	Fn2582(m, bV)
	a = m.M
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bW == 0 {
		goto Z
	}
	Fn2582(m, bW)
	a = m.M
Z:
	Fn2582(m, b)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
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
	b5 = Fn4493(m)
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
	aL = Fn2581(m, g, af)
	a = m.M
	if aL != 0 {
		aM = aL
		goto x
	}
	Fn2582(m, g)
	a = m.M
	goto y
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 45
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
	cc = Fn9540(m, ag)
	a = m.M
	w = Fn3339(m, ag, cc, aS, ah)
	a = m.M
	if w == ah {
		n = ah
		goto m
	}
	ai = Fn3397(m, w)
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
	Fn2323(m, w)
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
	Fn2582(m, aV)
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
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	ck = Fn4454(m, cj, 16920993, I)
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
	cm = Fn496(m, e, K-e, b, 44)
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
	cp = Fn9540(m, e)
	a = m.M
	x = Fn3339(m, e, cp, a7, am)
	a = m.M
	if x == am {
		t = am
		goto o
	}
	an = Fn3397(m, x)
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
	Fn2323(m, x)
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
	Fn2582(m, ba)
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
	cE = Fn9540(m, A)
	a = m.M
	bp = cE + 2
	h = Fn2579(m, bp)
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
	Fn2323(m, p)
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
	Fn2582(m, bE)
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
	Fn2582(m, bn)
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
	co = Fn496(m, K+1, a3-K, b, 44)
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
	bk = 17038680
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bk
	if bj != 0 {
		goto aD
	}
	bl = bk
aE:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bl
	bm = d - L + 1
	cB = Fn486(m, b, bm, bm, 16812433, j)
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
	bl = 17031617
	goto aE
au:
	bG = b + 2736
	cL = *(*int32)(unsafe.Add(a, uint32(bG)))
	Fn2582(m, cL)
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
	Fn2323(m, p)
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
	cF = Fn4493(m)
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
	bA = Fn2581(m, h, aw)
	a = m.M
	if bA != 0 {
		bB = bA
		goto M
	}
	Fn2582(m, h)
	a = m.M
	goto N
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if T != 19620436 {
		f = T
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = V
	if V != 0 {
		goto a
	}
	Fn2323(m, 19620436)
	a = m.M
a:
	W = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1+W)))
	X = 12
	Y = *(*int32)(unsafe.Add(a, uint32(ah+X)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	Z = *(*int32)(unsafe.Add(a, uint32(ai+X)))
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if l2 != 19619644 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	aj = Fn4454(m, ab, 17025835, b)
	a = m.M
	f = aa
c:
	m.G0 = b + 32
	return f
b:
	L = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if L != 19620436 {
		f = L
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = O
	if O != 0 {
		goto i
	}
	Fn2323(m, 19620436)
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
	if H != 19620436 {
		f = H
		goto c
	}
	af = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < I {
		e = af
		goto b
	}
	J = 0
	K = I + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = K
	if K != 0 {
		e = J
		goto b
	}
	Fn2323(m, 19620436)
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
	u = base.B2i32(d == 19638760)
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
	if P != 19620436 {
		f = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < Q {
		k = c
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = R
	if R != 0 {
		k = c
		goto d
	}
	Fn2323(m, 19620436)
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
	am = Fn4454(m, ab, 17026033, b+16)
	a = m.M
	f = aa
	goto c
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == al {
		goto c
	}
	Fn4458(m, r, am, f)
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
	Fn2323(m, f)
	a = m.M
c:
	c = -1
a:
	m.G0 = d + 32
	return c
k:
	b = Fn591(m, l0)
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
	z = Fn2344(m, g, l1, 2)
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
	Fn2323(m, g)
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
	ad = 16883538
q:
	ae = 19583620
	af = ad
r:
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn4467(m, aH, af)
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
	Fn2323(m, b)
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
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if U != 0 {
		goto s
	}
	aC = Fn4470(m, 0, T)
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
	Fn2323(m, k)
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
	ae = 19583232
	af = 16912203
	goto r
n:
	j = 0
	h = l
v:
	K = Fn2344(m, h, l1, 2)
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
	Fn2323(m, h)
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
	ad = 16883567
	goto q
m:
	o = -1
	F = 0
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if G == F {
		H = F
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = at
x:
	au = Fn4470(m, H, ar)
	a = m.M
	if au == 0 {
		c = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(av+12)))
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	if l2 != 3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	aw = Fn4454(m, J, 16903807, d)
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
	ax = Fn4454(m, J, 16903765, d+16)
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
	aE = Fn4470(m, aD, T)
	a = m.M
	V = aE
	goto t
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = Fn4626(m, 16816450, l2, v, 1)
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
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = Fn4454(m, av, 16919276, l)
	a = m.M
	c = R
a:
	m.G0 = l + 16
	return c
i:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aV, 16895574)
	a = m.M
	c = aU
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 19619644 {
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
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = m.G0
	q = ak - 16
	m.G0 = q
	i = Fn509(m, p)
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
	G = Fn1792(m, i)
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
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = Fn4470(m, I, an)
	a = m.M
	if ao == am {
		goto c
	}
	Fn4460(m, w)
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
	Fn2323(m, i)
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
	as = Fn4459(m, w, F, 16846570, q)
	a = m.M
	goto c
s:
	J = -2147483648
	goto t
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if !(ax < 1) {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4467(m, az, 16923658)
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
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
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
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aC, 16883995)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aJ, 16883995)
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
	aP = Fn816(m, B, b)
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
	Fn2323(m, e)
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
		g = aD*24 + 19690980
		goto b
	}
G:
	if b == 0 {
		g = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		aE = 0
		aF = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aF, 16905618)
		a = m.M
		g = aE
		goto b
	}
	f = Fn2589(m, b+17)
	a = m.M
	if f == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = S + 1
I:
	Fn2386(m, f)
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
	T = Fn4493(m)
	a = m.M
	if T != 0 {
		o = T
		goto J
	}
	y = 0
	goto g
z:
	if d == 0 {
		e = 19690960
		goto e
	}
	if !(uint32(d) < 2147483631) {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aL, 16905618)
		a = m.M
		e = aK
		goto e
	}
	h = Fn2589(m, d+17)
	a = m.M
	if h == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = U + 1
L:
	Fn2386(m, h)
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
	V = Fn4493(m)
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
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aC = Fn4626(m, 16841078, l2, 1, 2)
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
	d = Fn509(m, aD)
	a = m.M
	if d == 0 {
		goto s
	}
	if d != 0 {
		goto t
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, d)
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
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = Fn4454(m, aP, 16916948, j+16)
	a = m.M
	c = aO
	goto a
t:
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&1 == 0 {
		aG = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aG, 16928100)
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
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aK, 16800745)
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
	if a3 != 19575216 {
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
	if x == 19573120 {
		N = w
		goto E
	}
	ag = 19573120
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
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	aU = Fn4454(m, aT, 16916354, j)
	a = m.M
	c = aS
	goto a
I:
	aX = m.G0
	e = aX - 16
	m.G0 = e
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	if L != 19619644 {
		goto K
	}
	an = 16896318
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16983446
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(e))) = 16841078
	a1 = Fn4454(m, aY, 16823403, e)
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
	if bc != 19575216 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a5, 16883995)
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
		k = a6*24 + 19690980
		goto b
	}
S:
	if b == 0 {
		k = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, a8, 16905618)
		a = m.M
		k = a7
		goto b
	}
	f = Fn2589(m, b+17)
	a = m.M
	if f == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ap + 1
U:
	Fn2386(m, f)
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
	aq = Fn4493(m)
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
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bk, 16883995)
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
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, be, 16883995)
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
		n = bf*24 + 19690980
		goto c
	}
ad:
	if b == 0 {
		n = 19690960
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bg = 0
		bh = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, bh, 16905618)
		a = m.M
		n = bg
		goto c
	}
	g = Fn2589(m, b+17)
	a = m.M
	if g == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = as + 1
af:
	Fn2386(m, g)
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
	at = Fn4493(m)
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
		i = 19690960
		goto h
	}
	if !(uint32(o) < 2147483631) {
		bl = 0
		bm = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, bm, 16905618)
		a = m.M
		i = bl
		goto h
	}
	h = Fn2589(m, o+17)
	a = m.M
	if h == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = av + 1
ai:
	Fn2386(m, h)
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
	aw = Fn4493(m)
	a = m.M
	if aw != 0 {
		ax = aw
		goto aj
	}
	ay = 0
	goto ak
}
func Fn922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	j = Fn3310(m, 16896653)
	a = m.M
	if j == y {
		goto c
	}
	Fn4458(m, l0, ag, j)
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
	Fn2323(m, j)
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
	I = Fn2579(m, H)
	a = m.M
	if I != 0 {
		d = I
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = Fn1228(m, ai)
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
	ar = Fn889(m, l0, l2, d, c&2147483647, 0)
	a = m.M
	f = ar
a:
	if d == b+32 {
		l = f
		goto b
	}
	Fn2582(m, d)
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
	at = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2323(m, o)
	a = m.M
d:
	k = Fn3324(m, 16854222, b)
	a = m.M
	if k == 0 {
		goto e
	}
	Fn4458(m, l0, at, k)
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
	Fn2323(m, k)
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
	Fn2323(m, i)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	v = 16
	ad = b + v
	ay = m.G0
	w = ay - v
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ad
	Fn4490(m, l0, ax, 16794399, ad)
	a = m.M
	m.G0 = w + v
	f = aw
	goto a
}
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	am = Fn1065(m, l0, l1, l2)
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
		ao = Fn1065(m, l0, l1, l2)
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
	if l0 != 19579228 {
		goto d
	}
	if I != 19579228 {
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
	Fn4503(m, 16937790, 9518)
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
	i = Fn1056(m, b)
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
	Fn2323(m, i)
	a = m.M
	c = j
	goto a
q:
	aB = Fn3380(m, d, f+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = Fn5794(m, aB, aC, 16781745, b, l0, 267)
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
	Fn2323(m, d)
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
	g = Fn3297(m, r, 127)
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
	az = Fn3267(m, e)
	a = m.M
	if az != 0 {
		w = 32
		goto h
	}
H:
	Q = Fn3273(m, e)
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
	if y == 19579228 {
		goto J
	}
	aa = 19579228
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
	ak = Fn1450(m, b)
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
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = Fn4454(m, aP, 16952677, f)
	a = m.M
	c = aO
	goto a
}
func Fn1069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, bo, b, u, ai, v, w, aj, ak, al, x, am, bp, an, y, z int32
	var A, ao, B, C, ap, aq, ar, D, as, bq, at, E, F, au, n, av int32
	var aw, G, ax, H, I, ay, az, aA, J, aB, br, aC, K, L, aD, aE int32
	var aF, bs, bt, N, bu, aG, aH, O, P, aI, bv, Q, aJ, R, S, aK int32
	var aL, aM, T, aN, bw, aO, U, V, W, aP, X, Y, aQ, aR, aS, Z int32
	var aT, bx, aU, aa, ab, aV, aW, aX, by, bz, ac, bA, aY, aZ, ad, ae int32
	var a0, bB, bC, bD, bE, o, af, bF, bG, p, bH, bI, a1, i, bJ, j int32
	var bK, bL, bM, bN, bO, bP, bQ, bR int64
	var k, g, a2, l, h, a3, ag, a4, a5, ah, a6, a7, a8, a9, c, f float64
	var d, e, ba, bb, bc, bd, be, bf, bg, bh, q, r, s, t, bi, bj float64
	var bk, bS, bT, bl, bm, bU, bV, bW, bX float64
	bn = 0
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	*(*int32)(unsafe.Add(a, _consts[16])) = bn
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 19579228 {
		goto u
	}
	ai = 19579228
	v = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if v != 0 {
		goto v
	}
	w = u
w:
	if w != ai {
		goto x
	}
	z = 1
k:
	if z == 0 {
		goto y
	}
u:
	bK = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A == 19579228 {
		goto z
	}
	ao = 19579228
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if B != 0 {
		goto A
	}
	C = A
B:
	if C != ao {
		goto C
	}
	F = 1
l:
	if F == 0 {
		goto D
	}
z:
	au = 16
	bM = *(*int64)(unsafe.Add(a, uint32(l0+au)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	n = b + 48
	av = b + au
	k = *(*float64)(unsafe.Add(a, uint32(av)+8))
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	a2 = base.F64_mul(k, g)
	l = *(*float64)(unsafe.Add(a, uint32(av)))
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a3 = base.F64_mul(l, h)
	ag = base.F64_add(a2, a3)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = ag
	a4 = base.F64_mul(l, g)
	a5 = base.F64_mul(k, h)
	ah = base.F64_sub(a4, a5)
	*(*float64)(unsafe.Add(a, uint32(n))) = ah
	if base.F64_eq(ah, ah) != 0 {
		goto a
	}
	if base.F64_eq(ag, ag) != 0 {
		goto a
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		a6 = float64(1)
		goto E
	}
	if base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aw = 1
		c = k
		f = g
		d = l
		e = h
		goto F
	}
	a6 = float64(0)
E:
	if base.F64_ne(h, h) != 0 {
		goto G
	}
	a7 = h
H:
	if base.F64_ne(g, g) != 0 {
		goto I
	}
	a8 = g
J:
	if base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto K
	}
	a9 = float64(0)
L:
	aw = 0
	c = base.F64_copysign(a9, k)
	f = a8
	d = base.F64_copysign(a6, l)
	e = a7
F:
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		ba = float64(1)
		goto M
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	ba = float64(0)
M:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	bb = c
P:
	if base.F64_ne(d, d) != 0 {
		goto Q
	}
	bc = d
R:
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto S
	}
	bd = float64(0)
T:
	q = bb
	r = base.F64_copysign(ba, f)
	s = bc
	t = base.F64_copysign(bd, e)
m:
	bi = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = base.F64_mul(base.F64_add(base.F64_mul(s, t), base.F64_mul(r, q)), bi)
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_mul(base.F64_sub(base.F64_mul(s, r), base.F64_mul(q, t)), bi)
a:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[16]))
	if bC != 18 {
		goto U
	}
	bD = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, bD, 16851257)
	a = m.M
	j = bB
b:
	m.G0 = b + 80
	return j
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = bJ
	goto b
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q == 19579228 {
		goto n
	}
	aJ = 19579228
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if R != 0 {
		goto W
	}
	S = Q
X:
	if S != aJ {
		goto Y
	}
	V = 1
o:
	if V != 0 {
		goto n
	}
	j = 19620436
	goto b
c:
	z = y
	goto k
v:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if al < 1 {
		y = ak
		goto c
	}
	x = v + 16
	am = al
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if bp == ai {
		goto aa
	}
	an = am + -1
	if an == 0 {
		y = ak
		goto c
	}
	x = x + 4
	am = an
	goto Z
ab:
	y = 0
	goto c
x:
	aj = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if aj != 0 {
		w = aj
		goto w
	}
	goto ab
aa:
	z = 1
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G == 19603868 {
		goto ac
	}
	ax = 19603868
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if H != 0 {
		goto ad
	}
	I = G
ae:
	if I != ax {
		goto af
	}
	L = 1
p:
	if L == 0 {
		goto ag
	}
ac:
	aI = l0 + 8
ah:
	bk = *(*float64)(unsafe.Add(a, uint32(aI)))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_mul(bk, bS)
	bT = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_mul(bk, bT)
	goto a
d:
	F = E
	goto l
A:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if ar < 1 {
		E = aq
		goto d
	}
	D = B + 16
	as = ar
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if bq == ao {
		goto aj
	}
	at = as + -1
	if at == 0 {
		E = aq
		goto d
	}
	D = D + 4
	as = at
	goto ai
ak:
	E = 0
	goto d
C:
	ap = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ap != 0 {
		C = ap
		goto B
	}
	goto ak
aj:
	F = 1
	goto l
G:
	a7 = base.F64_copysign(float64(0), h)
	goto H
I:
	a8 = base.F64_copysign(float64(0), g)
	goto J
K:
	a9 = float64(1)
	goto L
N:
	if aw == 0 {
		q = c
		r = f
		s = d
		t = e
		goto m
	}
	if base.F64_eq(base.F64_abs(a2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	if base.F64_eq(base.F64_abs(a3), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	if base.F64_eq(base.F64_abs(a4), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_abs(a5), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a
	}
e:
	if base.F64_ne(e, e) != 0 {
		goto al
	}
	be = e
am:
	if base.F64_ne(f, f) != 0 {
		goto an
	}
	bf = f
ao:
	if base.F64_ne(c, c) != 0 {
		goto ap
	}
	bg = c
aq:
	if base.F64_ne(d, d) != 0 {
		goto ar
	}
	bh = d
as:
	q = bg
	r = bf
	s = bh
	t = be
	goto m
O:
	bb = base.F64_copysign(float64(0), c)
	goto P
Q:
	bc = base.F64_copysign(float64(0), d)
	goto R
S:
	bd = float64(1)
	goto T
al:
	be = base.F64_copysign(float64(0), e)
	goto am
an:
	bf = base.F64_copysign(float64(0), f)
	goto ao
ap:
	bg = base.F64_copysign(float64(0), c)
	goto aq
ar:
	bh = base.F64_copysign(float64(0), d)
	goto as
at:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = bv
	goto b
ag:
	aD = b + 48
	aE = b + 76
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	bs = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+87))))
	if bt&1 == 0 {
		goto au
	}
	bj = Fn1841(m, aF)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aD))) = bj
	N = 0
	if base.F64_ne(bj, float64(-1)) != 0 {
		P = N
		goto q
	}
	bu = Fn4469(m)
	a = m.M
	if bu != 0 {
		O = N
		goto f
	}
	P = N
q:
	if P < 0 {
		goto at
	}
	aI = aD
	goto ah
g:
	L = K
	goto p
ad:
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aA < 1 {
		K = az
		goto g
	}
	J = H + 16
	aB = aA
av:
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if br == ax {
		goto aw
	}
	aC = aB + -1
	if aC == 0 {
		K = az
		goto g
	}
	J = J + 4
	aB = aC
	goto av
ax:
	K = 0
	goto g
af:
	ay = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if ay != 0 {
		I = ay
		goto ae
	}
	goto ax
aw:
	L = 1
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(aE))) = O
	P = -1
	goto q
au:
	aG = 19620436
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < aH {
		O = aG
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aH + 1
	O = aG
	goto f
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if W == 19603868 {
		goto ay
	}
	aP = 19603868
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if X != 0 {
		goto az
	}
	Y = W
aA:
	if Y != aP {
		goto aB
	}
	ab = 1
r:
	if ab == 0 {
		goto aC
	}
ay:
	a0 = l1 + 8
aD:
	bm = *(*float64)(unsafe.Add(a, uint32(a0)))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_mul(bm, bU)
	bV = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_mul(bm, bV)
	goto a
h:
	V = U
	goto o
W:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if aM < 1 {
		U = aL
		goto h
	}
	T = R + 16
	aN = aM
aE:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if bw == aJ {
		goto aF
	}
	aO = aN + -1
	if aO == 0 {
		U = aL
		goto h
	}
	T = T + 4
	aN = aO
	goto aE
aG:
	U = 0
	goto h
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(S+128)))
	if aK != 0 {
		S = aK
		goto X
	}
	goto aG
aF:
	V = 1
	goto o
aC:
	aV = b + 32
	aW = b + 72
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	by = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+87))))
	if bz&1 == 0 {
		goto aH
	}
	bl = Fn1841(m, aX)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aV))) = bl
	ac = 0
	if base.F64_ne(bl, float64(-1)) != 0 {
		ae = ac
		goto s
	}
	bA = Fn4469(m)
	a = m.M
	if bA != 0 {
		ad = ac
		goto i
	}
	ae = ac
s:
	if ae < 0 {
		goto V
	}
	a0 = aV
	goto aD
j:
	ab = aa
	goto r
az:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if aS < 1 {
		aa = aR
		goto j
	}
	Z = X + 16
	aT = aS
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bx == aP {
		goto aJ
	}
	aU = aT + -1
	if aU == 0 {
		aa = aR
		goto j
	}
	Z = Z + 4
	aT = aU
	goto aI
aK:
	aa = 0
	goto j
aB:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y+128)))
	if aQ != 0 {
		Y = aQ
		goto aA
	}
	goto aK
aJ:
	ab = 1
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ad
	ae = -1
	goto s
aH:
	aY = 19620436
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < aZ {
		ad = aY
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aZ + 1
	ad = aY
	goto i
U:
	bW = *(*float64)(unsafe.Add(a, uint32(b)+56))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+48))
	bE = 0
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if af == bE {
		goto aL
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = bG + -1
	i = af
t:
	Fn2386(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i+16))) = bW
	*(*float64)(unsafe.Add(a, uint32(i+8))) = bX
	j = i
	goto b
aL:
	p = Fn2589(m, 24)
	a = m.M
	if p == 0 {
		bH = *(*int32)(unsafe.Add(a, _consts[0]))
		bI = Fn1228(m, bH)
		a = m.M
		j = bI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19579228
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < a1 {
		i = p
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = a1 + 1
	i = p
	goto t
}
func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	if J != 0 {
		goto p
	}
	Fn4467(m, aF, 17028599)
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
	ak = 16904038
	C = 0
	al = *(*int32)(unsafe.Add(a, uint32(j+aj)))
	if al&64 == C {
		D = C
		goto d
	}
	bf = Fn9540(m, ak)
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
	bh = Fn9530(m, an, ak, am)
	a = m.M
	D = base.B2i32(bh == 0)
d:
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[7]))
	bk = Fn4454(m, bj, 17020802, c+80)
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
	be = Fn1169(m, l0, bc, bd)
	a = m.M
	b = be
	goto a
t:
	R = 16
	S = l3 + R
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 16786708
	u = 0
	U = *(*int32)(unsafe.Add(a, uint32(n+R)))
	if U&64 == u {
		v = u
		goto f
	}
	aO = Fn9540(m, T)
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
	aQ = Fn9530(m, W, T, V)
	a = m.M
	v = base.B2i32(aQ == 0)
f:
	if v == 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	X = 16904038
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Y&64 == w {
		x = w
		goto g
	}
	aR = Fn9540(m, X)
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
	aT = Fn9530(m, aa, X, Z)
	a = m.M
	x = base.B2i32(aT == 0)
g:
	if x != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	aW = Fn4454(m, aV, 17020802, c+64)
	a = m.M
	b = aU
	goto a
s:
	L = 16
	f = *(*int32)(unsafe.Add(a, uint32(l3+L)))
	N = 16786708
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(f+L)))
	if O&64 == s {
		t = s
		goto h
	}
	aI = Fn9540(m, N)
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
	aK = Fn9530(m, Q, N, P)
	a = m.M
	t = base.B2i32(aK == 0)
h:
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = Fn4454(m, aM, 17020802, c+16)
	a = m.M
	b = aL
	goto a
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	Q = aJ
	goto B
w:
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	ab = 16904038
	y = 0
	ac = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if ac&64 == y {
		z = y
		goto i
	}
	a0 = Fn9540(m, ab)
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
	a2 = Fn9530(m, ae, ab, ad)
	a = m.M
	z = base.B2i32(a2 == 0)
i:
	if z != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	a5 = Fn4454(m, a4, 17020802, c+32)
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
	aZ = Fn1169(m, l0, aX, aY)
	a = m.M
	b = aZ
	goto a
x:
	aS = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aa = aS
	goto y
E:
	i = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	af = 16786708
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ag&64 == A {
		B = A
		goto j
	}
	a6 = Fn9540(m, af)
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
	a8 = Fn9530(m, ai, af, ah)
	a = m.M
	B = base.B2i32(a8 == 0)
j:
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	bb = Fn4454(m, ba, 17020802, c+48)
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
	ao = Fn591(m, bl)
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
	Fn2323(m, d)
	a = m.M
	b = k
	goto a
q:
	bg = *(*int32)(unsafe.Add(a, uint32(j+28)))
	an = bg
	goto r
H:
	o = 19619644
	bn = 0
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	if q == bn {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24]))) = bp + -1
	Fn2386(m, q)
	a = m.M
	e = q
J:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = o
	*(*int32)(unsafe.Add(a, uint32(e+16))) = o
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	bq = *(*int32)(unsafe.Add(a, _consts[23]))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+85))))
	if br&64 != 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, _consts[23]))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+85))))
	if bt&64 == 0 {
		r = e
		goto b
	}
K:
	aw = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn2323(m, d)
	a = m.M
	b = I
	goto a
b:
	H = r
	goto L
I:
	ar = Fn4590(m, 19637168, 2)
	a = m.M
	if ar != 0 {
		e = ar
		goto J
	}
	as = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = at
	if at != 0 {
		goto k
	}
	Fn2323(m, o)
	a = m.M
k:
	F = 0
	au = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < au {
		r = F
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = av
	if av != 0 {
		r = F
		goto b
	}
	Fn2323(m, o)
	a = m.M
	r = F
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19674576
	b = d
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	bw = Fn4454(m, aF, 17010335, c)
	a = m.M
	b = aE
	goto a
}
func Fn1357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, ai, z, aj, ak, k, l, al, am, A, B, f, C, D, b, E int32
	var F, g, c, n, G, h, d, o, H, i, an, I, ao, J, ap, K int32
	var L, N, p, q, O, e, r, P, j, Q, R, aq, ar, S, T, U int32
	var V, as, s, W, X, t, u, Y, at, v, Z, aa, w, x, ab, ac int32
	var ad, ae, y, af, au, ag, av int32
	var aw, ax int64
	ah = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = ai & -2
	aj = *(*int32)(unsafe.Add(a, uint32(z+40)))
	ak = *(*int32)(unsafe.Add(a, uint32(z+48)))
	k = aj + ak
	if -1 < k {
		goto j
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	b = 0
k:
	if b != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if F == 0 {
		Fn2323(m, l1)
		a = m.M
		return b
	}
d:
	return b
l:
	g = b + 36
	c = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if c == 1 {
		h = c
		goto a
	}
	if c&3 != 1 {
		h = c
		goto a
	}
	n = c & -4
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	h = n
a:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	d = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if d == 1 {
		i = d
		goto b
	}
	if d&3 != 1 {
		i = d
		goto b
	}
	o = d & -4
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	i = o
b:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = i
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b+75))) = uint8(an)
	aw = *(*int64)(unsafe.Add(a, uint32(l1+52)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = aw
	I = 60
	ao = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ao
	ax = *(*int64)(unsafe.Add(a, uint32(l1+64)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ax
	J = b + 76
	ap = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	K = l1 + 80
	L = ap - K
	*(*int32)(unsafe.Add(a, uint32(b+68))) = J + L
	N = L >> 2
	if N < 1 {
		goto m
	}
	p = J
	q = K
	O = N
n:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if e == 1 {
		j = e
		goto c
	}
	if e&3 != 1 {
		j = e
		goto c
	}
	r = e & -4
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		j = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
	j = r
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	Q = 4
	R = O + -1
	if R != 0 {
		p = p + Q
		q = q + Q
		O = R
		goto n
	}
m:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(b+35))) = uint8(aq)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b+74))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = g
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, l1)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = U
	if l2 == U {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V < 1073741824 {
		X = V
		t = l2
		goto f
	}
	u = l2
g:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = u
	if l3 == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y < 1073741824 {
		aa = Y
		w = l3
		goto h
	}
	x = l3
i:
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	y = b + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	af = b + -4
	au = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | au&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	ag = ab + 3824
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	goto d
j:
	l = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = 3
	B = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	f = Fn4589(m, (al+am*k+A)&-4, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != l))<<(uint(A)%32))
	a = m.M
	if f == l {
		D = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
r:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = k
	D = f
q:
	b = D
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
	u = t
	goto g
o:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(as&-2+84)))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		u = s
		goto g
	}
	X = W
	t = s
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
	x = w
	goto i
p:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(at&-2+88)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		x = v
		goto i
	}
	aa = Z
	w = v
	goto h
}
func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, ah, 17019543)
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
		aj = *(*int32)(unsafe.Add(a, _consts[10]))
		ak = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4458(m, ak, aj, s)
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
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != 0 {
		goto n
	}
	Fn4467(m, u, 16879760)
	a = m.M
	b = t
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	ae = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*uint8)(unsafe.Add(a, uint32(bf+34))) = uint8(ae)
	bg = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, bg, 16792250)
	a = m.M
	b = ae
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+34))) = uint8(p)
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if V == p {
		W = p
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = a5
o:
	a6 = Fn4470(m, W, a3)
	a = m.M
	if a6 != 0 {
		goto p
	}
	q = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if X == q {
		Y = q
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a9
q:
	ba = Fn4470(m, Y, a7)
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
	Fn2323(m, j)
	a = m.M
f:
	ad = 0
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, be, bd, ad)
	a = m.M
	b = ad
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = Fn1387(m, d, 0, x, aP, aQ)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto s
	}
	aR = Fn4469(m)
	a = m.M
	if aR != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4465(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, _consts[26]))
	aU = Fn4474(m, aT)
	a = m.M
	if aU != 0 {
		goto u
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[27]))
	aX = Fn4474(m, aW)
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
	aE = Fn4469(m)
	a = m.M
	if aE != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4465(m, aF)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, _consts[26]))
	aH = Fn4474(m, aG)
	a = m.M
	if aH != 0 {
		goto y
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[27]))
	aK = Fn4474(m, aJ)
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
	if ay != 19602000 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4465(m, az)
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
	Fn2323(m, c)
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
	Fn2323(m, C)
	a = m.M
	goto b
l:
	av = Fn1351(m, d, l1, h+12)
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
	if ax != 19602516 {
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, ap, ao, v)
	a = m.M
	b = v
	goto a
n:
	Fn4467(m, u, 16879657)
	a = m.M
	b = t
	goto a
C:
	if l1 != 19619644 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4467(m, ar, 16896560)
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
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	g = Fn1387(m, d, i, at, i, i)
	a = m.M
	if g == i {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 19602516 {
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
	if c == 19619644 {
		aA = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4465(m, aA)
		a = m.M
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	if c != 0 {
		goto D
	}
	aB = Fn888(m, D)
	a = m.M
	k = aB
E:
	if k == 0 {
		goto g
	}
	Fn4456(m, k)
	a = m.M
	goto g
D:
	aC = Fn903(m, D, c)
	a = m.M
	k = aC
	goto E
w:
	aM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aM != 19602516 {
		O = e
		goto z
	}
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if J != 0 {
		goto F
	}
	aN = Fn888(m, I)
	a = m.M
	l = aN
G:
	if l == 0 {
		goto H
	}
	Fn4456(m, l)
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
	Fn2323(m, e)
	a = m.M
	goto e
F:
	aO = Fn903(m, I, J)
	a = m.M
	l = aO
	goto G
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aZ != 19602516 {
		o = f
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if R != 0 {
		goto I
	}
	a0 = Fn888(m, Q)
	a = m.M
	n = a0
J:
	if n == 0 {
		goto K
	}
	Fn4456(m, n)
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
	Fn2323(m, f)
	a = m.M
	goto d
I:
	a1 = Fn903(m, Q, R)
	a = m.M
	n = a1
	goto J
}
func Fn1487(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, _consts[29]))
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 19603868 {
		goto q
	}
	W = 19603868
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
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bb, 16851634)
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
	bg = Fn1784(m, base.I32_trunc_sat_f64_s(e))
	a = m.M
	b = bg
b:
	m.G0 = v + 16
	if b == 0 {
		c = h
		goto a
	}
	f = Fn1784(m, 1)
	a = m.M
	if f == 0 {
		C = b
		goto D
	}
	aq = q >> 31
	d = Fn1784(m, q^aq-aq)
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
	Fn2323(m, b)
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
	Fn2323(m, d)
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
	Fn2323(m, B)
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
	Fn2323(m, C)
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
	Fn4503(m, 16937622, 3573)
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
	af = 19620436
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < ag {
		c = af
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ag + 1
	c = af
	goto a
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&1 == 0 {
		a5 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, a5, 16928100)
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
	bw = Fn1840(m, l0, u+8)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if !(aV < 1025) {
		a7 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, a7, 16799542)
		a = m.M
		k = float64(-1)
		goto c
	}
	bx = Fn9437(m, bw, base.I32_wrap_i64(aV))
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
	Fn4467(m, bd, 16851675)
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
	by = Fn9435(m, base.F64_mul(l, float64(1.8446744073709552e+19)), p)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = be + -64
	n = by
	goto j
C:
	if base.F64_ne(aT, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, bi, 16845627)
		a = m.M
		b = bh
		goto b
	}
	if base.F64_eq(e, e) == 0 {
		bj = 0
		bk = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bk, 16845668)
		a = m.M
		b = bj
		goto b
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto N
	}
	aU = e
O:
	bz = Fn9435(m, aU, v+12)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = bl + -1
	w = base.I32_div_s(O, int32(30))
	r = Fn1781(m, w+1)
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
	bA = Fn9437(m, bz, O-w*30+1)
	a = m.M
	V = bA
	al = w + ak
	P = w<<(uint(ak)%32) + r + 12
R:
	am = base.I32_trunc_sat_f64_u(V)
	*(*int32)(unsafe.Add(a, uint32(P))) = am
	bB = Fn9437(m, base.F64_sub(V, base.F64_convert_i32_u(am)), 30)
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
	Fn2323(m, d)
	a = m.M
n:
	bm = 0
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	if y == bm {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = bo + -1
	Fn2386(m, y)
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
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn2323(m, f)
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
	aA = Fn4590(m, 19637168, 2)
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
	Fn2323(m, i)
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
	Fn2323(m, j)
	a = m.M
	z = Q
	goto d
}
func Fn1511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if p == 19614240 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if ak&536870912 != 0 {
		goto c
	}
	al = Fn2866(m, p, 19614240)
	a = m.M
	if al != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2698)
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
	d = Fn1564(m, e)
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
	Fn2323(m, c)
	a = m.M
d:
	if d != 0 {
		goto i
	}
	h = 0
	goto b
c:
	am = *(*int32)(unsafe.Add(a, _consts[30]))
	w = Fn1934(m, l2, 19699392, am, l+12)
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
	if z == 19619052 {
		goto o
	}
	an = Fn2866(m, z, 19619052)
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
	Fn2323(m, f)
	a = m.M
	c = g
	goto a
e:
	n = Fn4081(m)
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
	aq = 19605132
	ar = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	r = ar + as
	if -1 < r {
		goto r
	}
	Fn4503(m, 16938269, 2056)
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
	Fn2323(m, d)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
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
	at = *(*int32)(unsafe.Add(a, _consts[31]))
	au = *(*int32)(unsafe.Add(a, _consts[32]))
	F = 3
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	j = Fn4589(m, (at+au*r+F)&-4, (int32(uint32(G)>>14)&1+base.B2i32(G&24 != s))<<(uint(F)%32))
	a = m.M
	if j == s {
		I = s
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = aq
	H = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = H + 1
C:
	Fn2386(m, j)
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
	Fn2323(m, d)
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
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b, e, t, Q, R, S, u, T, v, j, U, V, W, f, w int32
	var k, l, X, Y, Z, x, aa, y, n, z, A, B, ab, o, C, ac int32
	var p, ad, ae, af, g, D, q, r, ag, ah, ai, aj, E, s, F, G int32
	var H, ak, h, al, I, J, am, K, i, L, d, N, O, c int32
	P = m.G0
	b = P - 64
	m.G0 = b
	if l1 == 19619644 {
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
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, S, 16797843)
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
	am = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	if am != l0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37]))) = 0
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
	Fn2323(m, i)
	a = m.M
	c = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16941038
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	o = 16
	C = b + o
	ac = m.G0
	p = ac - o
	m.G0 = p
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	ae = Fn5582(m, ad, 16941675, 16823176, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16941038
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	u = b + 48
	T = m.G0
	v = 16
	j = T - v
	m.G0 = j
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	V = Fn5582(m, U, 16941618, 16963158, u)
	a = m.M
	m.G0 = j + v
	if !(0 <= V) {
		c = -1
		goto a
	}
	W = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))))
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16955300
		x = b + 32
		aa = m.G0
		y = 16
		n = aa - y
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
		Fn4472(m, 16850923, x, 0)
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
	A = 19948340
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
	if B == 255 {
		h = A
		goto b
	}
	ab = B + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = uint8(ab)
	h = A
	goto b
j:
	af = 0
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16955300
		aj = m.G0
		E = 16
		s = aj - E
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
		Fn4472(m, 16850923, b, 0)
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
	G = 19948340
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))))
	if H == 255 {
		h = G
		goto b
	}
	ak = H + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = uint8(ak)
	h = G
	goto b
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, e, P, Q, R, t, S, u, j, T, U, V, f, v, k int32
	var l, W, X, Y, w, Z, x, n, y, z, A, aa, o, B, ab, p int32
	var ac, ad, ae, g, C, q, r, af, ag, ah, ai, D, s, E, F, G int32
	var aj, h, ak, H, I, al, J, i, K, d, L, N, c int32
	O = m.G0
	b = O - 64
	m.G0 = b
	if l1 == 19619644 {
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
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, R, 16796108)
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
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	if al != l0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37]))) = 0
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
	Fn2323(m, i)
	a = m.M
	c = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16941023
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	o = 16
	B = b + o
	ab = m.G0
	p = ab - o
	m.G0 = p
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	ad = Fn5582(m, ac, 16941675, 16823176, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16941023
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	t = b + 48
	S = m.G0
	u = 16
	j = S - u
	m.G0 = j
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	U = Fn5582(m, T, 16941618, 16963158, t)
	a = m.M
	m.G0 = j + u
	if !(0 <= U) {
		c = -1
		goto a
	}
	V = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))))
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16955333
		w = b + 32
		Z = m.G0
		x = 16
		n = Z - x
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
		Fn4472(m, 16850923, w, 0)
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
	z = 19948340
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
	if A == 255 {
		h = z
		goto b
	}
	aa = A + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = uint8(aa)
	h = z
	goto b
j:
	ae = 0
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16955333
		ai = m.G0
		D = 16
		s = ai - D
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
		Fn4472(m, 16850923, b, 0)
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
	F = 19948340
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))))
	if G == 255 {
		h = F
		goto b
	}
	aj = G + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = uint8(aj)
	h = F
	goto b
}
func Fn1717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ar, y, z, f, A, q, B, r, C, D, E, i, e, F, G int32
	var H, I, j, J, as, at, K, L, g, s, au, av, k, l, c, N int32
	var O, P, n, Q, aw, R, ax, S, T, U, ay, t, V, W, X, az int32
	var Y, aA, Z, aa, aB, aC, ab, aD, ac, aE, ad, aF, ae, o, af, ag int32
	var d, u, ah, ai, aj, ak, p, al, aG, am, an, ao, v, ap, w, aq int32
	var x, h int32
	_, _ = at, ax
	b = Fn591(m, l1)
	a = m.M
	if b == 0 {
		return -1
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	y = *(*int32)(unsafe.Add(a, uint32(ar+112)))
	z = -1
	f = Fn505(m, l1, 8)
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
	Fn2323(m, b)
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
	E = Fn2579(m, D<<2)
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
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if ab == aa {
		ac = aa
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aD
s:
	aE = Fn4470(m, ac, aB)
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
	Fn2323(m, o)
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
	am = Fn2581(m, aG, p<<2)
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
	at = Fn1228(m, as)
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
	J = Fn2581(m, C, j<<2)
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
	R = Fn2581(m, aw, n<<2)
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
	ax = Fn4493(m)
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
	Fn2323(m, g)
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
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, Z, aa, ab, ac, u, v, k, w, x, l, o, g, ad, y, ae int32
	var d, af, e, z, A, B, C, D, E, F, G, H, n, p, q, r int32
	var ag, b, c, h, I, J, K, L, N, O, P, ah, Q, i, ai, j int32
	var R, S, T, aj, U, ak, al, am, s, V, W, X, Y, f int32
	t = 19620436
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
	K = 19571624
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
	B = Fn2344(m, d, e, 2)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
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
	w = 19571608
x:
	return w
w:
	w = 19571624
	goto x
k:
	switch l2 + -2 {
	case 0:
		f = 19571624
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
	s = Fn2341(m, ak, am, l2)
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
	Fn2323(m, j)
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
	Fn2323(m, i)
	a = m.M
	f = s
	goto a
p:
	if c < b {
		goto B
	}
	O = 19571608
C:
	return O
l:
	if b < c {
		goto D
	}
	N = 19571608
E:
	return N
o:
	if b < c {
		goto F
	}
	L = 19571624
G:
	return L
n:
	if c == b {
		goto H
	}
	J = 19571608
I:
	return J
m:
	if c == b {
		goto J
	}
	I = 19571624
K:
	return I
J:
	I = 19571608
	goto K
H:
	J = 19571624
	goto I
q:
	K = 19571608
	goto r
F:
	L = 19571608
	goto G
D:
	N = 19571624
	goto E
B:
	O = 19571624
	goto C
y:
	return 19571608
}
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
		if n == 0 {
		} else {
			L = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < L {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
				N = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[39])))
				*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
				o = b + 112
				O = m.G0
				p = 16
				d = O - p
				m.G0 = d
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
				Fn4472(m, 16978407, o, 0)
				a = m.M
				m.G0 = d + p
			}
		}
	}
	if l0&2 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
		if q == 0 {
		} else {
			P = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < P {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
				Q = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[39])))
				*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
				r = b + 96
				R = m.G0
				s = 16
				e = R - s
				m.G0 = e
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
				Fn4472(m, 16978407, r, 0)
				a = m.M
				m.G0 = e + s
			}
		}
	}
	if l0&4 == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
		if t == 0 {
		} else {
			S = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < S {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
				T = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[39])))
				*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
				u = b + 80
				U = m.G0
				v = 16
				f = U - v
				m.G0 = f
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
				Fn4472(m, 16978407, u, 0)
				a = m.M
				m.G0 = f + v
			}
		}
	}
	if l0&8 == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
		if w == 0 {
		} else {
			V = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < V {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
				W = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[39])))
				*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
				x = b + 64
				X = m.G0
				y = 16
				g = X - y
				m.G0 = g
				*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
				Fn4472(m, 16978407, x, 0)
				a = m.M
				m.G0 = g + y
			}
		}
	}
	if l0&16 == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
		if z == 0 {
		} else {
			Y = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < Y {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
				Z = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[39])))
				*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
				A = b + 48
				aa = m.G0
				B = 16
				h = aa - B
				m.G0 = h
				*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
				Fn4472(m, 16978407, A, 0)
				a = m.M
				m.G0 = h + B
			}
		}
	}
	if l0&32 == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
		if C == 0 {
		} else {
			ab = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < ab {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
				ac = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[39])))
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
				D = b + 32
				ad = m.G0
				E = 16
				i = ad - E
				m.G0 = i
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
				Fn4472(m, 16978407, D, 0)
				a = m.M
				m.G0 = i + E
			}
		}
	}
	if l0&64 == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
		if F == 0 {
		} else {
			ae = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < ae {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
				af = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[39])))
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
				j = 16
				G = b + j
				ag = m.G0
				k = ag - j
				m.G0 = k
				*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
				Fn4472(m, 16978407, G, 0)
				a = m.M
				m.G0 = k + j
			}
		}
	}
	if l0&128 == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
		if H == 0 {
		} else {
			ah = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
			a = m.M
			if -1 < ah {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
				ai = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[39])))
				*(*int32)(unsafe.Add(a, uint32(b))) = ai
				aj = m.G0
				I = 16
				l = aj - I
				m.G0 = l
				*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
				Fn4472(m, 16978407, b, 0)
				a = m.M
				m.G0 = l + I
			}
		}
	}
	m.G0 = b + 128
	return
}
func Fn1995(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, b, r, bE, aq, H, I, ar, as, at, J, au, bF, av, K, L int32
	var bG, bH, aw, o, bI, bJ, bK, ax, N, k, ay, s, t, bL, bM, az int32
	var c, aA, aB, aC, bN, aD, aE, aF, aG, aH, O, aI, bO, aJ, bP, u int32
	var v, e, P, aK, bQ, w, x, bR, bS, aL, l, aM, aN, aO, aP, Q int32
	var aQ, bT, aR, bU, R, S, aS, aT, bV, aU, bW, aV, aW, n, aX, y int32
	var z, bX, bY, aY, d, aZ, a0, a1, bZ, a2, a3, a4, a5, a6, T, a7 int32
	var b0, a8, b1, A, a9, ba, bb, bc, U, b2, b3, f, V, W, b4, bd int32
	var b5, be, b6, bf, bg, b7, b8, p, B, X, b9, bh, ca, C, Y, bi int32
	var bj, cb, D, Z, bk, bl, cc, aa, ab, ac, h, bm, ad, cd, bn, ae int32
	var bo, af, bp, ag, bq, br, bs, ah, ce, cf, g, ai, aj, cg, bt, ch int32
	var bu, ci, bv, bw, cj, ck, q, E, ak, cl, bx, cm, F, al, by, bz int32
	var cn, G, am, bA, bB, co, an, ao, ap, i, bC, j int32
	_, _ = bG, bK
	bD = m.G0
	b = bD - 16
	m.G0 = b
	if l0 == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 19614240 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if bE&536870912 != 0 {
		goto d
	}
	aq = 19614240
	H = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if H != 0 {
		goto t
	}
	I = r
u:
	if I != aq {
		goto v
	}
	L = 1
h:
	if L != 0 {
		goto d
	}
s:
	bG = 0
	bH = m.G0
	aw = 16
	o = bH - aw
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 3914
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, _consts[9]))
	bK = Fn4459(m, bI, bJ, 16855515, o)
	a = m.M
	m.G0 = o + aw
	j = 0
a:
	m.G0 = b + 16
	return j
d:
	ax = 0
	N = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	if -1 < k {
		goto w
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	u = 0
i:
	if u == 0 {
		j = ax
		goto a
	}
	v = k
	e = u
x:
	if v < 1 {
		goto j
	}
	P = 0
	aK = v
y:
	bQ = 0
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	if x == bQ {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22]))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))) = bS + -1
	Fn2386(m, x)
	a = m.M
	l = x
A:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	base.MemoryFill(m, l+16, int32(0), int32(8))
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+3836)))
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Q = l + -8
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q
	aQ = l + -4
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP | bT&3
	aR = aM + 3824
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = Q
	R = l
B:
	if R != 0 {
		goto C
	}
	S = 0
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		j = S
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		j = S
		goto a
	}
	Fn2323(m, e)
	a = m.M
	j = S
	goto a
e:
	L = K
	goto h
t:
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if at < 1 {
		K = as
		goto e
	}
	J = H + 16
	au = at
D:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if bF == aq {
		goto E
	}
	av = au + -1
	if av == 0 {
		K = as
		goto e
	}
	J = J + 4
	au = av
	goto D
F:
	K = 0
	goto e
v:
	ar = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if ar != 0 {
		I = ar
		goto u
	}
	goto F
E:
	L = 1
	goto h
w:
	ay = 0
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	if t == ay {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47]))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48]))) = bM + -1
	Fn2386(m, t)
	a = m.M
	c = t
H:
	if k != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
J:
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = c + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = O
	aI = c + -4
	bO = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bO&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	aJ = aE + 3824
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = O
	u = c
	goto i
k:
	u = aD
	goto i
G:
	az = Fn4588(m, 19608672)
	a = m.M
	if az == 0 {
		aD = ay
		goto k
	}
	c = az
	goto H
I:
	aA = Fn2580(m, k, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aA
	if aA != 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	bN = Fn4493(m)
	a = m.M
	aD = bN
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	a9 = b + 12
	ba = b + 8
	bb = 4
	bc = b + bb
	U = *(*int32)(unsafe.Add(a, uint32(l0+bb)))
	if U == 19614240 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if b2&536870912 != 0 {
		goto f
	}
	b3 = Fn2866(m, U, 19614240)
	a = m.M
	if b3 != 0 {
		goto f
	}
	bm = 0
L:
	if bm == 0 {
		goto M
	}
	ad = 0
N:
	cd = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bn = *(*int32)(unsafe.Add(a, uint32(cd+ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bo {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo + 1
O:
	*(*int32)(unsafe.Add(a, uint32(bn+16))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
P:
	*(*int32)(unsafe.Add(a, uint32(bn+20))) = af
	ag = 4
	bq = b + 12
	br = b + 8
	bs = b + ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if ah == 19614240 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	if ce&536870912 != 0 {
		goto g
	}
	cf = Fn2866(m, ah, 19614240)
	a = m.M
	if cf != 0 {
		goto g
	}
	bC = 0
Q:
	if bC != 0 {
		ad = ad + ag
		goto N
	}
M:
	j = e
	goto a
j:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if v == bW {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if -1 < n {
		goto R
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	A = 0
n:
	if A != 0 {
		v = n
		e = A
		goto x
	}
	j = ax
	goto a
C:
	bV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(bV+P))) = R
	aU = aK + -1
	if aU != 0 {
		P = P + 4
		aK = aU
		goto y
	}
	goto j
S:
	R = 0
	goto B
z:
	aL = Fn4590(m, 19637168, 2)
	a = m.M
	if aL != 0 {
		l = aL
		goto A
	}
	goto S
R:
	aX = 0
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	if z == aX {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48]))) = bY + -1
	Fn2386(m, z)
	a = m.M
	d = z
U:
	if n != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
W:
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+3836)))
	a5 = a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	T = d + -8
	*(*int32)(unsafe.Add(a, uint32(a6))) = T
	a7 = d + -4
	b0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 | b0&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = n
	*(*int32)(unsafe.Add(a, uint32(d+8))) = n
	a8 = a3 + 3824
	b1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	A = d
	goto n
o:
	A = a2
	goto n
T:
	aY = Fn4588(m, 19608672)
	a = m.M
	if aY == 0 {
		a2 = aX
		goto o
	}
	d = aY
	goto U
V:
	aZ = Fn2580(m, n, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
	if aZ != 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto p
	}
	Fn2323(m, d)
	a = m.M
p:
	bZ = Fn4493(m)
	a = m.M
	a2 = bZ
	goto o
f:
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if V == 0 {
		goto X
	}
	W = 0
	if f < W {
		h = W
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b4 <= f {
		h = W
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bd+5))))
	be = V + 4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bf = 2
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(be+b6<<(uint(bf)%32)+f))))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(int64(bd)+int64(int32(1)<<(uint(b5)%32)))+bg<<3+20)))
	b8 = *(*int32)(unsafe.Add(a, uint32(be+bg<<(uint(bf)%32))))
	aa = f
	ab = b8
	ac = b7
q:
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
	if ba == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ac
Y:
	if bc == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab
Z:
	h = 1
b:
	bm = h
	goto L
X:
	p = 0
	if f < p {
		h = p
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if X <= f {
		h = p
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(B+5))))
	bh = int32(int64(B)+int64(int32(1)<<(uint(b9)%32))) + 20
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(B+6))))
	if ca == 0 {
		goto aa
	}
	C = bh + f<<3
	Y = f
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if bi != 0 {
		goto ac
	}
	bj = Y + 1
	if X != bj {
		C = C + 8
		Y = bj
		goto ab
	}
	h = p
	goto b
aa:
	D = bh + f*12
	Z = f
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if bk != 0 {
		goto ae
	}
	bl = Z + 1
	if X != bl {
		D = D + 12
		Z = bl
		goto ad
	}
	h = p
	goto b
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = Y
	ab = bi
	ac = cb
	goto q
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aa = Z
	ab = bk
	ac = cc
	goto q
g:
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ai == 0 {
		goto af
	}
	aj = 0
	if g < aj {
		i = aj
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cg <= g {
		i = aj
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bt+5))))
	bu = ai + 4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bv = 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ci<<(uint(bv)%32)+g))))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(int64(bt)+int64(int32(1)<<(uint(ch)%32)))+bw<<3+20)))
	ck = *(*int32)(unsafe.Add(a, uint32(bu+bw<<(uint(bv)%32))))
	an = g
	ao = ck
	ap = cj
r:
	*(*int32)(unsafe.Add(a, uint32(bq))) = an + 1
	if br == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ap
ag:
	if bs == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ao
ah:
	i = 1
c:
	bC = i
	goto Q
af:
	q = 0
	if g < q {
		i = q
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if ak <= g {
		i = q
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	bx = int32(int64(E)+int64(int32(1)<<(uint(cl)%32))) + 20
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(E+6))))
	if cm == 0 {
		goto ai
	}
	F = bx + g<<3
	al = g
aj:
	by = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if by != 0 {
		goto ak
	}
	bz = al + 1
	if ak != bz {
		F = F + 8
		al = bz
		goto aj
	}
	i = q
	goto c
ai:
	G = bx + g*12
	am = g
al:
	bA = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if bA != 0 {
		goto am
	}
	bB = am + 1
	if ak != bB {
		G = G + 12
		am = bB
		goto al
	}
	i = q
	goto c
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	an = al
	ao = by
	ap = cn
	goto r
am:
	co = *(*int32)(unsafe.Add(a, uint32(G+4)))
	an = am
	ao = bA
	ap = co
	goto r
}
func Fn2037(m *base.Module, l0 int32) int32 {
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
		as = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4467(m, as, 16856977)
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
	az = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, az, 16861023)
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
	Fn2323(m, e)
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
	Fn2323(m, x)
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
	Fn2323(m, y)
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
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	if o == aE {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = aG + -1
	Fn2386(m, o)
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
	ae = Fn4590(m, 19637168, 2)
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
	Fn2323(m, f)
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
	Fn2323(m, b)
	a = m.M
	p = z
	goto c
}
func Fn2135(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == 19611248 {
		goto j
	}
	if C != 19614240 {
		goto k
	}
j:
	k = Fn1995(m, l1)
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
	af = Fn2340(m, l1, 19715004, e+12)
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
	aj = Fn889(m, h, d, u, u, u)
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
	Fn2323(m, x)
	a = m.M
d:
	if j == 0 {
		b = l
		goto a
	}
	o = Fn591(m, j)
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
	Fn2323(m, j)
	a = m.M
e:
	if o == 0 {
		b = l
		goto a
	}
q:
	g = Fn592(m, o)
	a = m.M
	if g == 0 {
		goto r
	}
	p = Fn506(m, l1, g)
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
	Fn2323(m, g)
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
	Fn2323(m, o)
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
	t = Fn2137(m, l0, k)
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
	Fn2323(m, k)
	a = m.M
	b = t
	goto a
m:
	at = Fn2340(m, l1, 19714744, e+12)
	a = m.M
	if at < 0 {
		b = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z == 0 {
		goto w
	}
	q = Fn2138(m, Z)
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
	Fn2323(m, A)
	a = m.M
h:
	if q == 0 {
		b = l
		goto a
	}
	B = Fn2137(m, l0, q)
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
	Fn2323(m, q)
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
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	am = Fn4459(m, h, H, 16854222, c+16)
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
	Fn2323(m, i)
	a = m.M
i:
	w = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	ap = Fn4489(m, h, K, 16794399, c+48)
	a = m.M
	f = w
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	an = Fn4459(m, h, H, 16854176, c)
	a = m.M
	f = v
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	aq = Fn4489(m, h, K, 16794356, c+32)
	a = m.M
	f = w
	goto b
s:
	y = Fn512(m, l0, g, p)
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
	Fn2323(m, p)
	a = m.M
	s = y
	goto c
u:
	Y = -1
	goto v
w:
	au = Fn2137(m, l0, l1)
	a = m.M
	b = au
	goto a
}
func Fn2163(m *base.Module, l0 int32, l1 int32) {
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
func Fn2267(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 19618688
	aH = 1920
	aI = *(*int32)(unsafe.Add(a, _consts[49]))
	J = aI + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = J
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
	K = *(*int32)(unsafe.Add(a, _consts[50]))
	L = 16
	N = d + L
	aK = m.G0
	A = aK - L
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = N
	n = Fn3324(m, 16999962, N)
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
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = Fn4454(m, aO, 16802218, d)
	a = m.M
	z = aN
g:
	m.G0 = d + 32
	return z
y:
	B = 0
	aL = *(*int32)(unsafe.Add(a, _consts[50]))
	if K != 0 {
		goto A
	}
	O = aL
B:
	P = 0
	s = Fn3700(m, n, O, 1, P, P)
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
	Fn2323(m, n)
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
	Fn2323(m, s)
	a = m.M
	i = B
	goto h
A:
	O = K
	goto B
z:
	aQ = 0
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	if C == aQ {
		o = h
		goto i
	}
	U = Fn9547(m, C, 46)
	a = m.M
	if U == 0 {
		o = h
		goto i
	}
	aR = Fn9534(m, h, U+1)
	a = m.M
	if aR != 0 {
		o = h
		goto i
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aS
	o = C
i:
	V = Fn9540(m, o)
	a = m.M
	if -1 < V {
		goto D
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aU, 16876201)
	a = m.M
	j = aT
E:
	if j == 0 {
		goto a
	}
	k = 0
	c = Fn2863(m, 19619052, k)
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
	D = Fn1927(m)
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
	Fn2323(m, j)
	a = m.M
o:
	if b == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if af < 1 {
		goto j
	}
	E = Fn2579(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = E
	if E != 0 {
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = Fn1228(m, a0)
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
	Fn2323(m, b)
	a = m.M
a:
	z = 0
	goto g
D:
	W = 0
	aV = Fn3308(m, o, V, 1, W, W)
	a = m.M
	j = aV
	goto E
n:
	Fn2323(m, c)
	a = m.M
	l = ac
	goto b
F:
	u = 0
	aW = Fn2263(m, c, D, j, u)
	a = m.M
	if aW == 0 {
		Z = c + 8
		aX = *(*int32)(unsafe.Add(a, uint32(Z)))
		Fn1940(m, aX)
		a = m.M
		Fn2390(m, c)
		a = m.M
		aY = *(*int32)(unsafe.Add(a, uint32(Z)))
		aZ = Fn2072(m, 2, aY)
		a = m.M
		Fn4583(m, c)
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
	if aj == 19619052 {
		goto r
	}
	a3 = Fn2866(m, aj, 19619052)
	a = m.M
	if a3 != 0 {
		goto r
	}
	a4 = Fn4492(m)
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
	Fn4467(m, bf, 16974061)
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
	Fn2323(m, e)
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
	aw = Fn9540(m, I)
	a = m.M
	if -1 < aw {
		goto L
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bk, 16876201)
	a = m.M
	g = bj
M:
	if g == 0 {
		goto l
	}
	bm = Fn2355(m, b, 19700160, g)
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
	Fn2323(m, g)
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
	a7 = Fn1954(m, G, 19702160, v+12)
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
	Fn2323(m, p)
	a = m.M
c:
	ba = Fn4469(m)
	a = m.M
	if ba != 0 {
		e = 0
		goto k
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bc, 16899221)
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
	f = Fn2236(m, q, b, e, an)
	a = m.M
	if f == an {
		x = am
		goto e
	}
	Fn2390(m, f)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = Fn2354(m, b, bg, f)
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
	Fn2323(m, f)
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
	Fn2323(m, f)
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
	Fn2323(m, g)
	a = m.M
	goto d
L:
	ax = 0
	bl = Fn3308(m, I, aw, 1, ax, ax)
	a = m.M
	g = bl
	goto M
}
func Fn2474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	if R != 0 {
		goto i
	}
	Fn2428(m, 19626440)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	if T != 0 {
		goto j
	}
	Fn2428(m, 19626400)
	a = m.M
j:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[55]))
	if V == U {
		goto d
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	if X < W {
		goto c
	}
	Y = 0
	s = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = s + 1
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
	if Z < s {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	Fn2429(m, 17032128, 17037158, c)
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
		Fn2427(m, 61, 17037303, c+16)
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
	b = Fn2452(m, B, c+44)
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
	ab = *(*int32)(unsafe.Add(a, _consts[52]))
	if ab != 0 {
		goto q
	}
	Fn2428(m, 19626440)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	if ac != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[54]))
	if ad != 0 {
		goto r
	}
	Fn2428(m, 19626400)
	a = m.M
r:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[55]))
	if af == ae {
		goto f
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[56]))
	if ah < ag {
		goto e
	}
	ai = 0
	x = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = x + 1
	aj = *(*int32)(unsafe.Add(a, _consts[56]))
	if aj < x {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	Fn2429(m, 17032128, 17037216, w)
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
	aq = *(*int32)(unsafe.Add(a, _consts[58]))
	f = aq
A:
	if 131 < uint32(f) {
		d = ap
		goto a
	}
	ar = 0
	r = f + 1
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	if i == f {
		goto B
	}
	J = i
C:
	*(*int32)(unsafe.Add(a, _consts[58])) = J
	if i != f {
		f = i
		goto A
	}
	as = 0
	ax = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[59])) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[60]))) = b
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
func Fn2512(m *base.Module, l0 int32) {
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
	c8 = Fn9168(m)
	a = m.M
	ay = l0 + 40
r:
	S = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = S & 3
	if az != 1 {
		goto s
	}
	c9 = Fn9168(m)
	a = m.M
	aA = l0 + 40
t:
	T = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = T & 3
	if aB != 1 {
		goto u
	}
	da = Fn9168(m)
	a = m.M
	aC = l0 + 40
v:
	U = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = U & 3
	if aD != 1 {
		goto w
	}
	db = Fn9168(m)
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
	bI = Fn9226(m)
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
	di = Fn9168(m)
	a = m.M
	aS = l0 + 40
I:
	Z = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = Z & 3
	if aT != 1 {
		goto J
	}
	dj = Fn9168(m)
	a = m.M
	aU = l0 + 40
K:
	aa = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aa & 3
	if aV != 1 {
		goto L
	}
	dk = Fn9168(m)
	a = m.M
	aW = l0 + 40
M:
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = ab & 3
	if aX != 1 {
		goto N
	}
	dl = Fn9168(m)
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
	ds = Fn2435(m, ai, ba, ba)
	a = m.M
	if ds == ba {
		goto W
	}
	Fn2436(m, ai, 0)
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
	Fn2432(m, ai)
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
	b1 = Fn9226(m)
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
	dB = Fn2435(m, ao, bg, bg)
	a = m.M
	if dB == bg {
		goto aj
	}
	Fn2436(m, ao, 0)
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
	Fn2432(m, ao)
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
	d = 17089152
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
	dY = Fn2486(m, l0, bq)
	a = m.M
	J = (l0 + -1) & -4194304
	cF = *(*int32)(unsafe.Add(a, uint32(J)+88))
	if cF != 0 {
		goto aI
	}
	Fn2487(m, J, bq)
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
	dh = Fn9178(m, 19551288, aP, y, aP)
	a = m.M
	m.G0 = y + bJ
	goto i
D:
	*(*int32)(unsafe.Add(a, _consts[16])) = bI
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
	Fn2433(m, ai)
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
	dy = Fn9178(m, 19551288, bd, B, bd)
	a = m.M
	m.G0 = B + b2
	goto k
ab:
	*(*int32)(unsafe.Add(a, _consts[16])) = b1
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
	Fn2433(m, ao)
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
	e = 17089152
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
	if uint32(v) < 19620544 {
		goto o
	}
	if 19624704 <= uint32(v) {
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
	Fn2488(m, P, cH+20)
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
		Fn2488(m, J, bq)
		a = m.M
		return
	}
	Fn2489(m, J, 0)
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
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = 16935717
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
	Fn2597(m, l1)
	a = m.M
	Fn5245(m, q, 16888818)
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
	Fn2597(m, l1)
	a = m.M
	Fn5245(m, q, 16888840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2597(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_extend8_s(z)
	Fn5249(m, q, 17029099, j)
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
func Fn2770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, i, f, a3, r, s, a4, a5, n, a6, ac, t, ad, ae, j, a7 int32
	var af, ag, I, J, ah, c, ai, a8, u, K, aj, ak, a9, v, w, ba int32
	var bb, o, bc, al, x, am, an, k, bd, ao, ap, L, N, aq, d, ar int32
	var be, y, O, as, at, bf, z, A, bg, bh, p, bi, au, B, av, aw int32
	var l, bj, ax, ay, P, Q, az, e, aA, bk, C, R, aB, aC, aD, g int32
	var bl, bm, D, E, bn, bo, aE, aF, S, q, aG, aH, aI, aJ, aK, T int32
	var aL, bp, aM, bq, h, aN, U, F, aO, V, aP, br, W, aQ, bs, bt int32
	var aR, bu, X, bv, Y, Z, aS, aT, aU, bw, aV, bx, by, G, aW, aX int32
	var aa, H, aY, ab, aZ, a0, a1, b int32
	_, _, _, _, _, _ = a6, a7, bc, bd, bi, bj
	a2 = m.G0
	i = a2 - 16
	m.G0 = i
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1029 < uint32(f+5) {
		goto m
	}
	c = f<<4 + 19674560
b:
	if c != 0 {
		goto n
	}
	b = -1
a:
	m.G0 = i + 16
	return b
n:
	ai = -1
	a8 = Fn2031(m, l1, 17100128, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai < a8 {
		goto o
	}
	if 1073741823 < u {
		b = ai
		goto a
	}
	K = -1
	aj = u + K
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		b = K
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = K
	goto a
m:
	if 2147483646 < uint32(f+1073741823) {
		goto p
	}
	a3 = 0
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	if s == a3 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62]))) = a5 + -1
	Fn2386(m, s)
	a = m.M
	t = s
r:
	ad = f >> 31
	*(*int32)(unsafe.Add(a, uint32(t+12))) = f ^ ad - ad
	ae = 8
	*(*int32)(unsafe.Add(a, uint32(t+ae))) = int32(uint32(f)>>30)&2 | ae
	c = t
	goto b
p:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto s
	}
	a7 = Fn4493(m)
	a = m.M
	c = 0
	goto b
q:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		a6 = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	ac = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < ac {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ac + 1
t:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	t = n
	goto r
s:
	af = f >> 31
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	ag = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < ag {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ag + 1
u:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = int32(uint32(f)>>30)&2 | 16
	I = j + 12
	J = f ^ af - af
v:
	*(*int32)(unsafe.Add(a, uint32(I))) = J & 1073741823
	ah = int32(uint32(J) >> 30)
	if ah != 0 {
		I = I + 4
		J = ah
		goto v
	}
	c = j
	goto b
o:
	if 1073741823 < u {
		goto f
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if 1029 < uint32(l2+5) {
		goto w
	}
	d = l2<<4 + 19674560
c:
	if d == 0 {
		b = -1
		goto a
	}
	ar = -1
	be = Fn2031(m, l1, 17100146, d)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar < be {
		goto x
	}
	if 1073741823 < y {
		b = ar
		goto a
	}
	O = -1
	as = y + O
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		b = O
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = O
	goto a
w:
	if 2147483646 < uint32(l2+1073741823) {
		goto y
	}
	a9 = 0
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	if w == a9 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = bb + -1
	Fn2386(m, w)
	a = m.M
	x = w
A:
	am = l2 >> 31
	*(*int32)(unsafe.Add(a, uint32(x+12))) = l2 ^ am - am
	an = 8
	*(*int32)(unsafe.Add(a, uint32(x+an))) = int32(uint32(l2)>>30)&2 | an
	d = x
	goto c
y:
	k = Fn2589(m, 20)
	a = m.M
	if k != 0 {
		goto B
	}
	bd = Fn4493(m)
	a = m.M
	d = 0
	goto c
z:
	o = Fn2589(m, 16)
	a = m.M
	if o == 0 {
		bc = Fn4493(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	al = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = al + 1
C:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	x = o
	goto A
B:
	ao = l2 >> 31
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	ap = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < ap {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ap + 1
D:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = int32(uint32(l2)>>30)&2 | 16
	L = k + 12
	N = l2 ^ ao - ao
E:
	*(*int32)(unsafe.Add(a, uint32(L))) = N & 1073741823
	aq = int32(uint32(N) >> 30)
	if aq != 0 {
		L = L + 4
		N = aq
		goto E
	}
	d = k
	goto c
x:
	if 1073741823 < y {
		goto g
	}
	at = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	if 1029 < uint32(l3+5) {
		goto F
	}
	e = l3<<4 + 19674560
d:
	if e == 0 {
		b = -1
		goto a
	}
	aA = -1
	bk = Fn2031(m, l1, 17100160, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA < bk {
		goto G
	}
	if 1073741823 < C {
		b = aA
		goto a
	}
	R = -1
	aB = C + R
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		b = R
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = R
	goto a
F:
	if 2147483646 < uint32(l3+1073741823) {
		goto H
	}
	bf = 0
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
	if A == bf {
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61]))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62]))) = bh + -1
	Fn2386(m, A)
	a = m.M
	B = A
J:
	av = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(B+12))) = l3 ^ av - av
	aw = 8
	*(*int32)(unsafe.Add(a, uint32(B+aw))) = int32(uint32(l3)>>30)&2 | aw
	e = B
	goto d
H:
	l = Fn2589(m, 20)
	a = m.M
	if l != 0 {
		goto K
	}
	bj = Fn4493(m)
	a = m.M
	e = 0
	goto d
I:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		bi = Fn4493(m)
		a = m.M
		e = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	au = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = au + 1
L:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	B = p
	goto J
K:
	ax = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ay + 1
M:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = int32(uint32(l3)>>30)&2 | 16
	P = l + 12
	Q = l3 ^ ax - ax
N:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q & 1073741823
	az = int32(uint32(Q) >> 30)
	if az != 0 {
		P = P + 4
		Q = az
		goto N
	}
	e = l
	goto d
G:
	if 1073741823 < C {
		goto h
	}
	aC = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto h
	}
	Fn2323(m, e)
	a = m.M
h:
	aD = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	if g != 0 {
		goto O
	}
	h = 19731580
e:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	if h == 0 {
		b = -1
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1 <= aN {
		goto P
	}
	aT = 0
Q:
	aU = -1
	bw = Fn2818(m, i+12, aT)
	a = m.M
	if bw == aU {
		b = aU
		goto a
	}
	aV = 0
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = Fn2031(m, l1, 17100177, bx)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if by < aV {
		H = G
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		b = aV
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	aa = 0
	if aX == aa {
		a0 = aa
		a1 = G
		goto j
	}
	b = aa
	goto a
O:
	if !(-1 < g) {
		Fn4503(m, 16937735, 40)
		a = m.M
		h = 0
		goto e
	}
	if 20 < uint32(g) {
		goto R
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[18]))
	D = bm + g<<3
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
	if E == bl {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[61]))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[62]))) = bo + -1
	Fn2386(m, E)
	a = m.M
	S = E
S:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = -1
	q = S
T:
	aG = g << 2
	if aG == 0 {
		goto U
	}
	base.MemoryFill(m, q+16, int32(0), aG)
U:
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+3836)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	T = q + -8
	*(*int32)(unsafe.Add(a, uint32(aK))) = T
	aL = q + -4
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | bp&3
	aM = aH + 3824
	bq = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = T
	h = q
	goto e
l:
	h = 0
	goto e
V:
	aF = Fn4493(m)
	a = m.M
	if aF != 0 {
		q = aF
		goto T
	}
	goto l
k:
	aE = Fn4590(m, 19637168, g)
	a = m.M
	if aE != 0 {
		S = aE
		goto S
	}
	goto l
R:
	if 536870907 < uint32(g) {
		goto V
	}
	goto k
j:
	Fn2323(m, a1)
	a = m.M
	b = a0
	goto a
i:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		b = -1
		goto a
	}
	ab = -1
	aZ = aY + ab
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		b = ab
		goto a
	}
	a0 = ab
	a1 = H
	goto j
P:
	U = 0
	F = U
	aO = U
	V = U
	aP = aN
W:
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(br+V)))
	if W == 16922422 {
		Y = F
		Z = aP
		goto X
	}
	aQ = Fn9540(m, W)
	a = m.M
	if -1 < aQ {
		goto Y
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bt, 16876201)
	a = m.M
	X = bs
Z:
	if X == 0 {
		H = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h+16+F<<2))) = X
	bv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = F + 1
	Z = bv
X:
	aS = aO + 1
	if aS < Z {
		F = Y
		aO = aS
		V = V + 8
		aP = Z
		goto W
	}
	aT = Y
	goto Q
Y:
	aR = 0
	bu = Fn3308(m, W, aQ, 1, aR, aR)
	a = m.M
	X = bu
	goto Z
}
func Fn2818(m *base.Module, l0 int32, l1 int32) int32 {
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
	if aA != 19637168 {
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
	Fn2323(m, b)
	a = m.M
a:
	aC = 0
	aD = m.G0
	x = 16
	e = aD - x
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16937735
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1058
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = Fn4459(m, aE, aF, 16855515, e)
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
	Fn2323(m, b)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 19731580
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
	Fn2323(m, b)
	a = m.M
i:
	if l1 != 0 {
		goto q
	}
	g = 19731580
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
	Fn2323(m, b)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = Fn1228(m, aN)
	a = m.M
	return -1
q:
	if !(-1 < l1) {
		Fn4503(m, 16937735, 40)
		a = m.M
		g = 0
		goto b
	}
	if 20 < uint32(l1) {
		goto u
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	h = aI + l1<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	if i == aH {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62]))) = aK + -1
	Fn2386(m, i)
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
	F = *(*int32)(unsafe.Add(a, _consts[18]))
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
	D = Fn4493(m)
	a = m.M
	if D != 0 {
		f = D
		goto w
	}
	goto l
k:
	C = Fn4590(m, 19637168, l1)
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
		aT = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn2323(m, k)
	a = m.M
c:
	Y = V + -1
	if Y != 0 {
		j = j + 4
		V = Y
		goto A
	}
z:
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	if Z == 0 {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, _consts[65]))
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
	a0 = Fn4493(m)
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
	Fn2323(m, n)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[18]))
	ap = a6 + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + -1
G:
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = a8 + 3752
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar < 1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + -1
H:
	Fn2592(m, b+(ak<<17>>31-base.B2i32(ak&24 != 0))<<3)
	a = m.M
	return -1
D:
	Fn2387(m, d)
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
	at = *(*int32)(unsafe.Add(a, _consts[18]))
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
	ad = Fn2591(m, b-l, l+ab)
	a = m.M
	if ad == 0 {
		a1 = Fn4493(m)
		a = m.M
		d = a1
		goto m
	}
	ae = ad + l
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = l1
	d = ae
	goto m
}
func Fn2931(m *base.Module, l0 int32, l1 int32) {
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
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	aC = *(*int32)(unsafe.Add(a, uint32(c+180)))
	B = aC + -1
	t = aB + B*28
	C = t + 91548
	if 10 < uint32(B) {
		goto n
	}
	D = t + 97240
o:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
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
	u = Fn1785(m, l0)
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
	Fn2323(m, k)
	a = m.M
f:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aF&2 == K {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	aH = *(*int32)(unsafe.Add(a, uint32(c+180)))
	L = aH + -1
	v = aG + L*28
	N = v + 91548
	if 10 < uint32(L) {
		goto t
	}
	O = v + 97240
u:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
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
	aJ = Fn1938(m, w, b+8, b+12, b+4, 0)
	a = m.M
	if aJ == 0 {
		goto b
	}
y:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if f == 19619644 {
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
	if aN != 19646544 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if T != -1 {
		ac = T
		goto i
	}
C:
	U = Fn2347(m, d)
	a = m.M
	if U != -1 {
		ac = U
		goto i
	}
	g = Fn4477(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if aO == V {
		goto D
	}
	Fn4456(m, g)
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
	Fn2323(m, o)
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
	Fn2323(m, d)
	a = m.M
b:
	if e == 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if y == 19614240 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if aU&536870912 != 0 {
		goto g
	}
	aV = Fn2866(m, y, 19614240)
	a = m.M
	if aV != 0 {
		goto g
	}
E:
	Fn4503(m, 16937485, 4611)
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
	aY = *(*int32)(unsafe.Add(a, _consts[18]))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+180)))
	ak = aZ + -1
	z = aY + ak*28
	al = z + 91548
	if 10 < uint32(ak) {
		goto H
	}
	am = z + 97240
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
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
	aL = Fn1938(m, w, b+8, b+12, b+4, 0)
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
	aS = Fn1970(m, e, d, ac)
	a = m.M
	j = aS
	goto d
D:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if W != 19614240 {
		goto L
	}
	Y = 17017318
	Z = V
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	aR = Fn4454(m, Z, Y, i)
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
	Fn2323(m, g)
	a = m.M
	j = x
	goto d
L:
	aP = Fn2866(m, W, 19614240)
	a = m.M
	if aP != 0 {
		goto N
	}
	X = 17017359
O:
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = X
	Z = aQ
	goto M
N:
	X = 17017318
	goto O
g:
	aW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aj = aW
	goto F
j:
	Fn2323(m, au)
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
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	am = Fn4626(m, 16940431, l2, x, x)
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
	b = Fn2348(m, y, 16941207)
	a = m.M
	if b == d {
		c = d
		goto a
	}
	n = Fn595(m, b, l0, 2)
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
	Fn2323(m, b)
	a = m.M
	c = d
	goto a
j:
	o = Fn581(m, i)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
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
	if f == 19642484 {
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	if r == ao {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68]))) = aq + -1
	Fn2386(m, r)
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
	Fn2323(m, f)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n + 1
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = Fn4454(m, aw, 16913860, e)
	a = m.M
	c = av
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if H == 0 {
		goto b
	}
	k = Fn888(m, H)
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
	Fn2323(m, b)
	a = m.M
	c = p
	goto a
w:
	h = 0
	goto f
o:
	O = Fn4590(m, 19637168, L)
	a = m.M
	if O != 0 {
		g = O
		goto p
	}
	goto w
t:
	w = Fn583(m, i, h)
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
	Fn2323(m, b)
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
	Fn2323(m, h)
	a = m.M
	c = w
	goto a
}
func Fn3312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if x != 19646544 {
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
	i = ag&255<<5 + 19723380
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
	ak = Fn4585(m, l1)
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
	av = *(*int32)(unsafe.Add(a, _consts[69]))
	e = Fn4724(m, av, l1)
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
	Fn2323(m, l1)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I <= 1073741823 {
		goto t
	}
	b = e
	goto a
e:
	i = F*24 + 19724404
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
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	J = Fn1998(m, aw, l1, l1, d+12, 1)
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
	Fn2323(m, g)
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
	Fn2323(m, l1)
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
	az = Fn4585(m, c)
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
	Fn2323(m, s)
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
	Fn2323(m, l1)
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
	Fn2323(m, l1)
	a = m.M
c:
	h = l1 + 16
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK&-4 | 1
	if P == 0 {
		b = l1
		goto a
	}
	aL = Fn4585(m, l1)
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
	Fn2323(m, l1)
	a = m.M
	b = i
	goto a
}
func Fn3322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, B, ad, b, f, p, C, ae, af, e, l, ag, ah, D, q, E int32
	var g, h, F, ai, r, aj, ak, al, G, H, s, I, J, K, i, j int32
	var am, L, an, N, ao, ap, O, t, P, Q, u, v, w, aq, R, x int32
	var k, y, S, T, z, A, U, ar, V, W, X, Y, Z, c, d, as int32
	var aa, at, ab, au, av, aw, ax, ay, az, ac, n int32
	_, _ = af, ah
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o&32 == 0 {
		goto f
	}
	if o&64 != 0 {
		goto g
	}
	B = 28
h:
	b = l0 + B
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = f + base.B2i32(l3 != 0)
	if l1 != 0 {
		goto j
	}
	if 536870911 < uint32(p) {
		goto k
	}
	C = Fn2579(m, p<<2)
	a = m.M
	if C != 0 {
		e = C
		goto c
	}
k:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn1228(m, ae)
	a = m.M
	return 0
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = ad
	goto i
g:
	B = 20
	goto h
b:
	return n
a:
	if l3 == 0 {
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+f<<2))) = 0
	n = e
	goto b
d:
	if uint32(q) <= uint32(k) {
		goto a
	}
	S = q - y
	T = S & 7
	if T != 0 {
		goto l
	}
	Y = x
	Z = k
m:
	if 4294967288 < uint32(y-q) {
		goto a
	}
	c = Y
	d = Z
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	aa = 4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*int32)(unsafe.Add(a, uint32(c+aa))) = at
	ab = 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+aa))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = az
	ac = d + ab
	if ac != k+S {
		c = c + 32
		d = ac
		goto n
	}
	goto a
e:
	if uint32(J) <= uint32(u) {
		goto a
	}
	v = Q
	w = u
o:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	R = w + 2
	if uint32(R) < uint32(J) {
		v = v + 4
		w = R
		goto o
	}
	goto a
p:
	P = f << 2
	if P == 0 {
		goto a
	}
	base.MemoryCopy(m, e, b, P)
	goto a
q:
	I = 1
	J = b + f<<(uint(I)%32)
	K = b + f&2147483644<<(uint(I)%32)
	if uint32(b) < uint32(K) {
		goto r
	}
	Q = e
	u = b
	goto e
s:
	q = b + f
	E = b + f&-4
	if uint32(b) < uint32(E) {
		goto t
	}
	x = e
	k = b
	y = b
	goto d
u:
	l = 0
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = Fn4454(m, ag, 16846937, l)
	a = m.M
	if l2 == l {
		n = l
		goto b
	}
	if l3 == 0 {
		n = l
		goto b
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	return D
c:
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto s
	case 1:
		goto q
	default:
		goto p
	}
j:
	if l2 < p {
		goto u
	}
	e = l1
	goto c
t:
	g = e
	h = b
	F = b
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	r = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*int32)(unsafe.Add(a, uint32(g+r))) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = al
	G = F + r
	H = g + 16
	s = h + r
	if uint32(s) < uint32(E) {
		g = H
		h = s
		F = G
		goto v
	}
	x = H
	k = s
	y = G
	goto d
r:
	i = e
	j = b
w:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	L = 4
	an = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(i+L))) = an
	N = 8
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(j+L))))
	*(*int32)(unsafe.Add(a, uint32(i+N))) = ao
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ap
	O = i + 16
	t = j + N
	if uint32(t) < uint32(K) {
		i = O
		j = t
		goto w
	}
	Q = O
	u = t
	goto e
l:
	z = x
	A = k
	U = T
x:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	V = z + 4
	W = A + 1
	X = U + -1
	if X != 0 {
		z = V
		A = W
		U = X
		goto x
	}
	Y = V
	Z = W
	goto m
}
func Fn3334(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(i))) = 16937790
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3347
		ag = *(*int32)(unsafe.Add(a, _consts[0]))
		ah = *(*int32)(unsafe.Add(a, _consts[9]))
		ai = Fn4459(m, ag, ah, 16855515, i)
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
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn3310(m, 16861263)
	a = m.M
	if j == al {
		goto b
	}
	Fn4458(m, an, am, j)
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
	Fn2323(m, j)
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
	b = Fn2579(m, n)
	a = m.M
	if b != 0 {
		goto e
	}
d:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = Fn1228(m, ao)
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
	Fn2582(m, b)
	a = m.M
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aN, 16842662)
	a = m.M
	ad = aM
D:
	return ad
}
func Fn3443(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = Fn4625(m, l1, l2, i, l3, 19653092, 1, 5, i, i, b+16)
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
	Fn5245(m, 16794901, 17018182)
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
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	bh = Fn4454(m, bg, 16954369, b)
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
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bc, 16897766)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn5245(m, 16794901, 17018182)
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
	a1 = Fn1789(m, aZ, q+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a2 == 0 {
		x = a1
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, a3, 16788227)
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
	E = 19699392
	F = b + 44
	bi = m.G0
	e = bi - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 19614240 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if bj&536870912 != 0 {
		goto d
	}
	bk = Fn2866(m, G, 19614240)
	a = m.M
	if bk != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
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
	Fn4467(m, bs, 16786001)
	a = m.M
	c = br
	goto a
d:
	bl = *(*int32)(unsafe.Add(a, _consts[71]))
	if bl != 19646544 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	if as != -1 {
		aB = as
		goto p
	}
H:
	at = Fn2347(m, E)
	a = m.M
	if at != -1 {
		aB = at
		goto p
	}
	h = Fn4477(m)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	if bm == au {
		goto I
	}
	Fn4456(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	H = -1
	goto o
p:
	bq = Fn1934(m, d, E, aB, e+12)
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
	if av != 19614240 {
		goto K
	}
	ax = 17017318
	ay = au
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	bp = Fn4454(m, ay, ax, e)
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
	Fn2323(m, h)
	a = m.M
	goto e
K:
	bn = Fn2866(m, av, 19614240)
	a = m.M
	if bn != 0 {
		goto M
	}
	aw = 17017359
N:
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = aw
	ay = bo
	goto L
M:
	aw = 17017318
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
	if J == 19619052 {
		Q = I
		goto O
	}
	aF = 19619052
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
	if aL == 19619052 {
		goto r
	}
	bv = Fn2866(m, aL, 19619052)
	a = m.M
	if bv != 0 {
		goto r
	}
	Fn4503(m, 16937706, 833)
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
	Fn2323(m, R)
	a = m.M
g:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s != 0 {
		goto V
	}
	aP = d
W:
	S = Fn4807(m, B, aW, bx, d, aP, D, C)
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
	Fn2323(m, T)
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
	Fn2323(m, U)
	a = m.M
s:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4467(m, bz, 16795362)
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
func Fn4128(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[73]))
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 16799253
	b1 = *(*int32)(unsafe.Add(a, _consts[7]))
	b2 = Fn4454(m, b1, 16793923, r)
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
	i = 19697544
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
	a2 = 17010674
	ac = 0
	cf = m.G0
	c = cf - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	D = Fn5126(m, a2, ac)
	a = m.M
	if D < ac {
		E = ac
		goto g
	}
	if D != 0 {
		goto I
	}
	E = 19619644
g:
	m.G0 = c + 16
	h = E
a:
	m.G0 = b + 64
	return h
A:
	a3 = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, _consts[74]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[75]))
	if ba == bb {
		goto o
	}
	cl = Fn2866(m, ba, bb)
	a = m.M
	if cl != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 16839458
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l0
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	cn = Fn4454(m, cm, 16954339, f+32)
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
	cv = Fn4493(m)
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
	bq = 17010674
	br = 16
	bs = b + br
	an = 0
	cC = m.G0
	d = cC - br
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	G = Fn5126(m, bq, an)
	a = m.M
	if G < an {
		H = an
		goto h
	}
	if G != 0 {
		goto T
	}
	H = 19619644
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
	T = base.B2i32(A == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(r)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(r)+20)) = 16878777
		b5 = *(*int32)(unsafe.Add(a, _consts[7]))
		b6 = Fn4454(m, b5, 16834694, r+16)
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
	Fn2323(m, n)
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
		b8 = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, b8, 16782917)
		a = m.M
		i = b7
		goto d
	}
	if !(uint32(u) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(aV))%32)))) {
		b9 = Fn4493(m)
		a = m.M
		i = b9
		goto d
	}
	o = Fn2589(m, 20+aV*(u+1))
	a = m.M
	if o == 0 {
		ca = Fn4493(m)
		a = m.M
		i = ca
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19646544
	aW = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = aW + 1
aj:
	Fn2386(m, o)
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
		ch = Fn5127(m, c+8, c+4)
		a = m.M
		E = ch
		goto g
	}
	ci = Fn5128(m, c+8, c+4, 0, D)
	a = m.M
	E = ci
	goto g
N:
	bt = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, _consts[77]))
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 16799253
	cI = *(*int32)(unsafe.Add(a, _consts[7]))
	cJ = Fn4454(m, cI, 16793923, t)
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
	l = 19697544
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
	bV = 17010674
	bW = b + 32
	aE = 0
	cX = m.G0
	e = cX - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bV
	N = Fn5126(m, bV, aE)
	a = m.M
	if N < aE {
		O = aE
		goto j
	}
	if N != 0 {
		goto ay
	}
	O = 19619644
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
	ah = base.B2i32(F == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(f))) = 16799253
		co = *(*int32)(unsafe.Add(a, _consts[7]))
		cp = Fn4454(m, co, 16793923, f)
		a = m.M
		v = -1
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+87))))
	if cr&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = 16817289
		cs = *(*int32)(unsafe.Add(a, _consts[7]))
		ct = Fn4454(m, cs, 16834694, f+16)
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
	Fn2323(m, p)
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
	j = Fn2589(m, 32)
	a = m.M
	if j == 0 {
		cw = Fn4493(m)
		a = m.M
		s = cw
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19646544
	bk = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < bk {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = bk + 1
aI:
	Fn2386(m, j)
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
		cE = Fn5127(m, d+8, d+4)
		a = m.M
		H = cE
		goto h
	}
	cF = Fn5128(m, d+8, d+4, 0, G)
	a = m.M
	H = cF
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[7]))
	c3 = Fn4454(m, c2, 16872883, b+48)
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
	as = base.B2i32(I == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(t)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(t)+20)) = 16878777
		cM = *(*int32)(unsafe.Add(a, _consts[7]))
		cN = Fn4454(m, cM, 16834694, t+16)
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
	Fn2323(m, q)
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
		cP = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, cP, 16782917)
		a = m.M
		l = cO
		goto f
	}
	if !(uint32(g) < uint32(int32(base.Ui32(int32(2147483619))>>(uint(base.I32_ctz(bJ))%32)))) {
		cQ = Fn4493(m)
		a = m.M
		l = cQ
		goto f
	}
	k = Fn2589(m, 28+bJ*(g+1))
	a = m.M
	if k == 0 {
		cR = Fn4493(m)
		a = m.M
		l = cR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19646544
	bK = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < bK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = bK + 1
aY:
	Fn2386(m, k)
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
		cZ = Fn5127(m, e+8, e+4)
		a = m.M
		O = cZ
		goto j
	}
	c0 = Fn5128(m, e+8, e+4, 0, N)
	a = m.M
	O = c0
	goto j
}
func Fn4218(m *base.Module, l0 int32, l1 int32) int32 {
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
		c = 19637168
		goto a
	}
	c = 19605664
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
	S = 16977831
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
	g = Fn3324(m, S, b)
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
	e = base.B2i32(j == 19635908) | (base.B2i32(j == 19571608) | (base.B2i32(j == 19619644) | base.B2i32(j == 19571624)))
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
	d = base.B2i32(k == 19635908) | (base.B2i32(k == 19571608) | (base.B2i32(k == 19619644) | base.B2i32(k == 19571624)))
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
	c = 19608672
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
	c = 19646544
	goto a
t:
	c = 19636824
	goto a
r:
	c = 19600612
	goto a
p:
	c = 19634640
	goto a
o:
	c = 19611248
	goto a
l:
	y = f
	goto m
v:
	S = 16977784
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = 1
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	A = Fn4524(m, g, ap, aq, ar+T, as, at+T, au)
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
	Fn2323(m, g)
	a = m.M
	h = A
	goto d
}
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = Fn1938(m, bp, b+4, b+ag, b+8, C)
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
	l = Fn1789(m, br, s+12)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bt == 0 {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bu, 16876685)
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
	bA = Fn1954(m, bz, bx, n+ak)
	a = m.M
	if bA < aj {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if al == 0 {
		o = aj
		goto k
	}
	am = Fn1790(m, al)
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
	Fn2323(m, D)
	a = m.M
l:
	if -1 < am {
		o = am
		goto k
	}
	bB = Fn4469(m)
	a = m.M
	if bB != 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bC, 16868393)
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
	cp = Fn1938(m, co, b+4, b+12, b+8, 0)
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
	if S == 19614240 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if bX&536870912 != 0 {
		goto d
	}
	bY = Fn2866(m, S, 19614240)
	a = m.M
	if bY != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	T = -1
q:
	m.G0 = h + 16
	if T < 0 {
		goto c
	}
	aV = 19571608
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b5 == aV {
		B = aV
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(b6+748)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b7 = 19571608
	V = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if b8&32 != 0 {
		goto F
	}
	if V == 19614240 {
		goto G
	}
	b9 = Fn2866(m, V, 19614240)
	a = m.M
	if b9 == 0 {
		goto H
	}
G:
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ca, 16789825)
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
	Fn2323(m, y)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	if v == bE {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))) = bG + -1
	Fn2386(m, v)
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
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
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
	if K == 19614240 {
		goto P
	}
	bM = Fn2866(m, K, 19614240)
	a = m.M
	if bM == 0 {
		goto Q
	}
P:
	bN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bN, 16789825)
	a = m.M
	L = -1
t:
	if L < 0 {
		c = t
		goto a
	}
	g = Fn1784(m, o)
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
	if O == 19614240 {
		goto S
	}
	bQ = Fn2866(m, O, 19614240)
	a = m.M
	if bQ == 0 {
		goto T
	}
S:
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bR, 16789825)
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
	Fn2323(m, g)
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
	aq = Fn4588(m, 19611248)
	a = m.M
	if aq != 0 {
		f = aq
		goto M
	}
	Fn1928(m, 19614452)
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
	bO = Fn1946(m, ay, I, J)
	a = m.M
	L = bO
	goto t
Q:
	Fn4503(m, 16937485, 2799)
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
	bS = Fn1946(m, aB, N, g)
	a = m.M
	P = bS
	goto u
T:
	Fn4503(m, 16937485, 2799)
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
	Fn2323(m, B)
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
	if bZ != 19646544 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if aI != -1 {
		aR = aI
		goto w
	}
Z:
	aJ = Fn2347(m, p)
	a = m.M
	if aJ != -1 {
		aR = aJ
		goto w
	}
	j = Fn4477(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	if b0 == aK {
		goto aa
	}
	Fn4456(m, j)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	T = -1
	goto q
w:
	b4 = Fn1934(m, R, p, aR, h+12)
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
	if aL != 19614240 {
		goto ac
	}
	aN = 17017318
	aO = aK
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	b3 = Fn4454(m, aO, aN, h)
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
	Fn2323(m, j)
	a = m.M
	goto e
ac:
	b1 = Fn2866(m, aL, 19614240)
	a = m.M
	if b1 != 0 {
		goto ae
	}
	aM = 17017359
af:
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = aM
	aO = b2
	goto ad
ae:
	aM = 17017318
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
	d = Fn2863(m, 19634640, X)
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
	Fn2323(m, A)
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
	aY = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = aY + 1
ai:
	cb = Fn1946(m, aW, U, b7)
	a = m.M
	W = cb
	goto s
H:
	Fn4503(m, 16937485, 2799)
	a = m.M
	W = -1
	goto s
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ba == 19634640 {
		goto aj
	}
	ce = Fn2866(m, ba, 19634640)
	a = m.M
	if ce == 0 {
		goto ak
	}
aj:
	cf = Fn2691(m, e, Z)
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
	Fn2323(m, k)
	a = m.M
h:
	goto c
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bb == 19635216 {
		goto al
	}
	cg = Fn2866(m, bb, 19635216)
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
	if ci != 19635216 {
		goto i
	}
	cj = Fn4594(m, e)
	a = m.M
	if cj != 0 {
		goto i
	}
	ck = Fn4594(m, Z)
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
	cn = Fn2691(m, e, Z)
	a = m.M
	ab = cn
	goto y
z:
	Fn4503(m, 16937459, 3121)
	a = m.M
	ab = -1
	goto y
}
func Fn4871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2578(m, al)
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
	Fn2578(m, aq)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
o:
	ai = 0
p:
	return ai
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn9580(m, aL)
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
	ar = Fn9577(m, K)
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
	Fn2578(m, aE)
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
	Fn2578(m, aJ)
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
	Fn9580(m, ao)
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
	as = Fn2575(m, i)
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
	N = Fn9555(m, j)
	a = m.M
	if 536870910 < uint32(N) {
		c = L
		goto d
	}
	k = N<<2 + 4
	l = Fn9577(m, k)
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
	S = Fn9555(m, Q)
	a = m.M
	if 536870910 < uint32(S) {
		e = R
		goto f
	}
	q = S<<2 + 4
	r = Fn9577(m, q)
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
	Fn9580(m, b)
	a = m.M
	return -1
H:
	x = b
	Z = v
I:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn9580(m, aB)
	a = m.M
	aa = Z + -1
	if aa != 0 {
		x = x + 4
		Z = aa
		goto I
	}
	goto e
h:
	Fn2578(m, b)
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
	Fn2578(m, aA)
	a = m.M
	Y = X + -1
	if Y != 0 {
		w = w + 4
		X = Y
		goto J
	}
	goto h
B:
	T = Fn2583(m, j)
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
	W = Fn2583(m, az)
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
	Fn9580(m, aK)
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
	Fn9580(m, aH)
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
func Fn5156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if W != 0 {
		goto A
	}
	az = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	if W == 0 {
		goto j
	}
	bx = m.G0
	u = bx - 80
	m.G0 = u
	X = u + 4
	Fn5152(m, X)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	f = by
k:
	if f&1 != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	bz = base.B2i32(v == f)
	if v == f {
		goto D
	}
	aA = v
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aA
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
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b + 19661044
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	aE = c + 84
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aE
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = bJ + G
	H = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	bK = base.B2i32(H == G)
	if H == G {
		goto K
	}
	aF = H
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aD
	if H == G {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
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
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if I == i {
		goto O
	}
	aH = I
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aH
	if I != i {
		ab = I
		goto n
	}
	Fn5155(m, aa+4)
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
	Fn5281(m, J)
	a = m.M
	o = J
d:
	bO = m.G0
	x = bO - 32
	m.G0 = x
	bP = Fn9358(m, d)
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
	bQ = Fn5448(m, x+8)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cr = Fn5424(m, cq, l3)
	a = m.M
	aK = x + 16
	Fn5445(m, cr, aK)
	a = m.M
	bR = Fn9355(m, c+32, d, aK)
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
	bU = Fn9362(m, d)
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
	Fn9345(m, aw, -1, bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if bm&2147483647 == bl {
		goto f
	}
	bn = bm
ad:
	bo = 0
	Fn9344(m, D, bo, bn, bo)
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
	Fn5245(m, 16932656, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	goto j
F:
	Fn5153(m, X)
	a = m.M
	m.G0 = u + 80
	goto af
C:
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if F == f {
		goto ag
	}
	aB = F
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aB
	*(*int32)(unsafe.Add(a, uint32(u))) = f & -2
	if F != f {
		aC = F
		goto G
	}
ai:
	bA = Fn5154(m, X, -1)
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
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	cl = base.B2i32(T == 1)
	if T == 1 {
		goto aj
	}
	bq = T
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bq
	br = -1
	if T == 1 {
		V = br
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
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
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if U == l {
		goto an
	}
	bt = U
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bt
	if U != l {
		ay = U
		goto p
	}
	Fn5155(m, ax+4)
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
	Fn5245(m, 16782568, 16930547)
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	bM = base.B2i32(w == i)
	if w == i {
		goto ar
	}
	aI = w
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aI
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
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if ae != 0 {
		goto at
	}
	aO = 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aO
	if ae == 0 {
		goto q
	}
	bV = m.G0
	y = bV - 80
	m.G0 = y
	af = y + 4
	Fn5152(m, af)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	h = bW
r:
	if h&1 != 0 {
		goto av
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	bX = base.B2i32(z == h)
	if z == h {
		goto aw
	}
	aP = z
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aP
	if z == h {
		goto ay
	}
	aR = z
az:
	h = aR
	goto r
R:
	bS = Fn9357(m, c+32, d)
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
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	b0 = base.B2i32(N == 1)
	if N == 1 {
		goto aB
	}
	aS = N
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aS
	if N == 1 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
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
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if O == j {
		goto aF
	}
	aU = O
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aU
	if O != j {
		ah = O
		goto t
	}
	Fn5155(m, ag+4)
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
	b4 = Fn9359(m, d, 0)
	a = m.M
aK:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aX != 0 {
		aj = aX
		goto aL
	}
	b5 = Fn9355(m, g, d, 0)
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
	Fn9345(m, ao, 1, ak^128)
	a = m.M
h:
	C = 0
	goto e
ay:
	Fn5153(m, af)
	a = m.M
	m.G0 = y + 80
	goto q
av:
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if L == h {
		goto aS
	}
	aQ = L
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(y))) = h & -2
	if L != h {
		aR = L
		goto az
	}
aU:
	bY = Fn5154(m, af, -1)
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
	cf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = cf + -1
	R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	cg = base.B2i32(R == 1)
	if R == 1 {
		goto aV
	}
	be = R
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = be
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bf
	if R == 1 {
		C = K
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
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
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if S == k {
		goto aZ
	}
	bh = S
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bh
	if S != k {
		av = S
		goto x
	}
	Fn5155(m, au+4)
	a = m.M
a1:
	C = K
	goto e
aB:
	aS = 0
	goto aC
s:
	Fn5245(m, 16782568, 16930547)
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	b2 = base.B2i32(A == j)
	if A == j {
		goto a3
	}
	aV = A
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aV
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
	Fn9345(m, at, 1, ap^128)
	a = m.M
i:
	goto g
aN:
	b8 = *(*int32)(unsafe.Add(a, _consts[84]))
	if b8 == 19951440 {
		goto ba
	}
	b9 = Fn9334(m, 19951440)
	a = m.M
ba:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, _consts[85]))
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
	*(*int32)(unsafe.Add(a, _consts[86])) = c + 24
bc:
	a1 = aZ << 1 & (P << 29) >> 31 & 2147483647
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a2))) = al
	a3 = 19951440
	if al == 19951512 {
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
	cc = *(*int32)(unsafe.Add(a, _consts[84]))
	if cc == 19951440 {
		goto bd
	}
	cd = Fn9334(m, 19951440)
	a = m.M
bd:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = *(*int32)(unsafe.Add(a, _consts[85]))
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
	*(*int32)(unsafe.Add(a, _consts[86])) = c + 24
bf:
	a8 = a6 << 1 & (Q << 29) >> 31 & 2147483647
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aq
	ba = 19951440
	if aq == 19951512 {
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
	Fn5245(m, 16782568, 16930547)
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	ci = base.B2i32(B == k)
	if B == k {
		goto bh
	}
	bi = B
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bi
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
	Fn5299(m, o)
	a = m.M
	goto bj
aj:
	bq = 0
	goto ak
o:
	Fn5245(m, 16782568, 16930547)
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	cn = base.B2i32(E == l)
	if E == l {
		goto bl
	}
	bu = E
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = bu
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
func Fn5181(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[87])) = aa
	*(*int32)(unsafe.Add(a, _consts[88])) = aa
	*(*int32)(unsafe.Add(a, _consts[89])) = 17479320
	*(*int32)(unsafe.Add(a, _consts[90])) = aG
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = aH
	ab = l1 + 8
a:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = Fn5789(m, aI, aJ, f+12)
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
	B = 17276528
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
	l = 16971667
	Fn9261(m)
	a = m.M
	ao = Fn9533(m, l, 61)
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
	Q = 17276544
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
	s = 16968279
	Fn9261(m)
	a = m.M
	ay = Fn9533(m, s, 61)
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
	aK = *(*int32)(unsafe.Add(a, _consts[90]))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn4872(m, l0, ab, aL, aK)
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
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[91]))))
	if aQ != 0 {
		c = n
		goto b
	}
	aR = 0
	E = *(*int32)(unsafe.Add(a, _consts[92]))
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
	aS = Fn9542(m, l, F, D)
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[93]))))
	if aX != 0 {
		e = t
		goto c
	}
	aY = 0
	T = *(*int32)(unsafe.Add(a, _consts[92]))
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
	aZ = Fn9542(m, s, U, S)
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
func Fn5242(m *base.Module, l0 int32, l1 int32) {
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
	ap = Fn9342(m)
	a = m.M
	aq = Fn9333(m, ap, f)
	a = m.M
	if aq != 0 {
		goto h
	}
	ar = Fn9327(m, f, f+40)
	a = m.M
	as = Fn9328(m, f, f+36, f+44)
	a = m.M
	at = Fn9326(m, f)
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
	Fn3481(m, b+32, c)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != 0 {
		goto m
	}
	ax = Fn5336(m)
	a = m.M
	if c != ax {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if ay != 0 {
		goto i
	}
	az = 0
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(F)
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(F)
i:
	aA = *(*int32)(unsafe.Add(a, _consts[96]))
	if c == aA {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[97])) = 19674576
		*(*int32)(unsafe.Add(a, _consts[98])) = 19674560
		aB = Fn3297(m, h, h)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[99])) = aB
		aC = Fn770(m, h, h)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[14])) = aC
		aD = Fn2792(m, h)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[100])) = aD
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
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	if y == aG {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101]))) = aH
	g = y
p:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 625
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = g
	l = Fn5803(m, g, g)
	a = m.M
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = l
	n = Fn5803(m, l, l)
	a = m.M
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = n
	o = Fn5803(m, n, n)
	a = m.M
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = o
	p = Fn5803(m, o, o)
	a = m.M
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = p
	q = Fn5803(m, p, p)
	a = m.M
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = q
	r = Fn5803(m, q, q)
	a = m.M
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = r
	J = Fn5803(m, r, r)
	a = m.M
	if J == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = J
	Fn4861(m, x)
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
	Fn4863(m, x)
	a = m.M
	goto j
r:
	Fn4863(m, x)
	a = m.M
	goto j
o:
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	if 288 < uint32((z-i+-6224)>>3+4) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110]))) = z + 32
	A = z
t:
	*(*int64)(unsafe.Add(a, uint32(A+4))) = 8589934593
	g = A
	goto p
s:
	I = Fn2579(m, 32)
	a = m.M
	if I == 0 {
		goto r
	}
	A = I
	goto t
q:
	d = b + 32
	L = Fn2576(m, 1, 848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+3804))) = L
	if L != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792600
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
	N = Fn1692(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+3816))) = N
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16929571
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792600
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto d
	}
	O = Fn1692(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+3820))) = O
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16929571
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792600
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto d
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	goto d
v:
	Fn5258(m, b+32, c)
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
	aN = Fn3698(m, c)
	a = m.M
	if -1 < aN {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16814937
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792388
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
	Fn2323(m, v)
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
	t = Fn1692(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = t
	if t != 0 {
		goto x
	}
	R = 16929571
y:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	if t != 0 {
		goto z
	}
	S = 16792468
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
	Fn5605(m, b+32, l1, b+12)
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
	Fn5259(m, b+32, l1)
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
	aS = Fn5336(m)
	a = m.M
	if c != aS {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+3720)))
	W = aT + 952
	if W == 0 {
		goto D
	}
	Fn4430(m, W)
	a = m.M
C:
	X = c + 5524
	if X != 0 {
		goto E
	}
	Y = 0
	Fn5395(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16890262
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16792589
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
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	Fn4816(m, b+32, l1, aX, aY)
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
	Fn5395(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16890373
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16792589
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto f
E:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = 0
	Fn4430(m, X)
	a = m.M
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = Fn4508(m, 16839384, aV, aU)
	a = m.M
	if Z != 0 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		goto g
	}
	Fn2323(m, u)
	a = m.M
g:
	ac = 0
	Fn5395(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16890314
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16792589
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto f
F:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = Z
	goto f
}
func Fn5259(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn3951(m, b)
	a = m.M
	if d == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+3848)))
	bi = Fn4764(m, l1, d, 16811200, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab == 19619052 {
		goto n
	}
	bj = Fn2866(m, ab, 19619052)
	a = m.M
	if bj != 0 {
		goto n
	}
	Fn4503(m, 16937706, 833)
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
	N = 19714588
	bl = m.G0
	g = bl - 16
	m.G0 = g
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if O == 19614240 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bm&536870912 != 0 {
		goto h
	}
	bn = Fn2866(m, O, 19614240)
	a = m.M
	if bn != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	h = 0
c:
	m.G0 = g + 16
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = h
	P = 19715500
	bv = m.G0
	i = bv - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Q == 19614240 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if bw&536870912 != 0 {
		goto i
	}
	bx = Fn2866(m, Q, 19614240)
	a = m.M
	if bx != 0 {
		goto i
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	j = 0
d:
	m.G0 = i + 16
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = j
	R = 19706248
	bF = m.G0
	k = bF - 16
	m.G0 = k
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if S == 19614240 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if bG&536870912 != 0 {
		goto j
	}
	bH = Fn2866(m, S, 19614240)
	a = m.M
	if bH != 0 {
		goto j
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	l = 0
e:
	m.G0 = k + 16
	if l == 0 {
		goto a
	}
	T = 19706408
	bP = m.G0
	n = bP - 16
	m.G0 = n
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if U == 19614240 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bQ&536870912 != 0 {
		goto k
	}
	bR = Fn2866(m, U, 19614240)
	a = m.M
	if bR != 0 {
		goto k
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	o = 0
f:
	m.G0 = n + 16
	if o == 0 {
		goto a
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = b0
	b1 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 19634640
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 19608672
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = 19637168
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = 19674544
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 19571624
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 19571608
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = b2
	b3 = m.G0
	G = b3 - 16
	m.G0 = G
	b4 = Fn2868(m, 19608672, 19706432, G+12)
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
	Fn2323(m, e)
	a = m.M
	x = e
l:
	m.G0 = G + 16
	if x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = x
	b5 = m.G0
	I = b5 - 16
	m.G0 = I
	b6 = Fn2868(m, 19638760, 19700600, I+12)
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
	Fn2323(m, f)
	a = m.M
	z = f
m:
	m.G0 = I + 16
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = z
	b7 = Fn2975(m, b)
	a = m.M
	if -1 < b7 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16815226
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16811097
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16899258
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16811097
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
	Fn2323(m, d)
	a = m.M
	goto g
n:
	bk = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = bk
	goto y
h:
	bo = *(*int32)(unsafe.Add(a, _consts[133]))
	if bo != 19646544 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, _consts[134]))
	if ad != -1 {
		am = ad
		goto s
	}
D:
	ae = Fn2347(m, N)
	a = m.M
	if ae != -1 {
		am = ae
		goto s
	}
	C = 0
	q = Fn4477(m)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	if bp == af {
		goto E
	}
	Fn4456(m, q)
	a = m.M
	h = C
	goto c
s:
	bt = Fn1934(m, c, N, am, g+12)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = bu
	goto c
E:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ag != 19614240 {
		goto F
	}
	ai = 17017318
	aj = af
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	bs = Fn4454(m, aj, ai, g)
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
	Fn2323(m, q)
	a = m.M
	h = C
	goto c
F:
	bq = Fn2866(m, ag, 19614240)
	a = m.M
	if bq != 0 {
		goto H
	}
	ah = 17017359
I:
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = ah
	aj = br
	goto G
H:
	ah = 17017318
	goto I
i:
	by = *(*int32)(unsafe.Add(a, _consts[135]))
	if by != 19646544 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, _consts[136]))
	if an != -1 {
		aw = an
		goto t
	}
J:
	ao = Fn2347(m, P)
	a = m.M
	if ao != -1 {
		aw = ao
		goto t
	}
	D = 0
	r = Fn4477(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(r+4)))
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if bz == ap {
		goto K
	}
	Fn4456(m, r)
	a = m.M
	j = D
	goto d
t:
	bD = Fn1934(m, c, P, aw, i+12)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = bE
	goto d
K:
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aq != 19614240 {
		goto L
	}
	as = 17017318
	at = ap
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	bC = Fn4454(m, at, as, i)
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
	Fn2323(m, r)
	a = m.M
	j = D
	goto d
L:
	bA = Fn2866(m, aq, 19614240)
	a = m.M
	if bA != 0 {
		goto N
	}
	ar = 17017359
O:
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	as = ar
	at = bB
	goto M
N:
	ar = 17017318
	goto O
j:
	bI = *(*int32)(unsafe.Add(a, _consts[137]))
	if bI != 19646544 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, _consts[138]))
	if ax != -1 {
		aG = ax
		goto u
	}
P:
	ay = Fn2347(m, R)
	a = m.M
	if ay != -1 {
		aG = ay
		goto u
	}
	E = 0
	s = Fn4477(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	if bJ == az {
		goto Q
	}
	Fn4456(m, s)
	a = m.M
	l = E
	goto e
u:
	bN = Fn1934(m, c, R, aG, k+12)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = bO
	goto e
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aA != 19614240 {
		goto R
	}
	aC = 17017318
	aD = az
S:
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	bM = Fn4454(m, aD, aC, k)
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
	Fn2323(m, s)
	a = m.M
	l = E
	goto e
R:
	bK = Fn2866(m, aA, 19614240)
	a = m.M
	if bK != 0 {
		goto T
	}
	aB = 17017359
U:
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	aC = aB
	aD = bL
	goto S
T:
	aB = 17017318
	goto U
k:
	bS = *(*int32)(unsafe.Add(a, _consts[139]))
	if bS != 19646544 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, _consts[140]))
	if aH != -1 {
		aQ = aH
		goto v
	}
V:
	aI = Fn2347(m, T)
	a = m.M
	if aI != -1 {
		aQ = aI
		goto v
	}
	F = 0
	t = Fn4477(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if bT == aJ {
		goto W
	}
	Fn4456(m, t)
	a = m.M
	o = F
	goto f
v:
	bX = Fn1934(m, c, T, aQ, n+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = bY
	goto f
W:
	aK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aK != 19614240 {
		goto X
	}
	aM = 17017318
	aN = aJ
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	bW = Fn4454(m, aN, aM, n)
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
	Fn2323(m, t)
	a = m.M
	o = F
	goto f
X:
	bU = Fn2866(m, aK, 19614240)
	a = m.M
	if bU != 0 {
		goto Z
	}
	aL = 17017359
aa:
	bV = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = aL
	aN = bV
	goto Y
Z:
	aL = 17017318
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
	A = Fn2277(m, d)
	a = m.M
	if A == 0 {
		p = u
		goto b
	}
	K = -552
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[141])))
	b9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	ca = Fn2031(m, A, b8, b9)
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
	cc = *(*int32)(unsafe.Add(a, _consts[143]))
	cd = *(*int32)(unsafe.Add(a, _consts[144]))
	B = Fn2799(m, cc, cd)
	a = m.M
	if B == cb {
		p = u
		goto b
	}
	aZ = Fn4508(m, 16849129, B, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[145]))) = aZ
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
	Fn2323(m, B)
	a = m.M
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[145])))
	V = ce
ac:
	if V == 0 {
		p = u
		goto b
	}
	cf = Fn2031(m, A, 16849186, V)
	a = m.M
	if cf != 0 {
		p = u
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, _consts[146]))
	ch = Fn2031(m, A, 16838740, cg)
	a = m.M
	if ch != 0 {
		p = u
		goto b
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[146]))
	ck = Fn2031(m, A, 16839761, cj)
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
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16811129
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16811097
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
	Fn4503(m, 16937485, 4552)
	a = m.M
	Z = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Z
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
	Fn2323(m, d)
	a = m.M
w:
	cp = m.G0
	v = cp - 16
	m.G0 = v
	bc = -1
	bd = b + 3844
	cq = *(*int32)(unsafe.Add(a, uint32(bd)))
	cr = Fn2030(m, cq, 16940472, v+12)
	a = m.M
	if cr < 1 {
		aa = bc
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b+3872))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(bd)))
	cu = Fn2030(m, ct, 16940456, v+12)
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
	L = Fn2003(m, W, X)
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
func Fn5280(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[148]))))
	if u != 0 {
		goto g
	}
	C = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[148]))) = uint8(C)
	if u != 0 {
		ae = Fn5057(m, t+5680, -1, 1)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	l = l0 + 816
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D == k {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(af+4))) = E
	F = l0 + 820
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = G
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 5672
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = l
i:
	H = c + 5680
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))))
	ag = base.B2i32(n == 1)
	if n == 1 {
		goto j
	}
	I = n
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = uint8(I)
	if n == 1 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))))
	if J&1 == 0 {
		goto d
	}
	i = J
l:
	if i&2 == 0 {
		goto m
	}
	Fn5157(m, H, 1905, H)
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
	aj = Fn5057(m, b, -1, 0)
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))))
	if al != 1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	N = am + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151]))) = N
	if N != 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))) = uint8(ao)
	if uint32(an) < 2 {
		goto c
	}
	Fn5158(m, d+5620)
	a = m.M
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))))
	if ap != 1 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	O = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = O
	if O != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = uint8(as)
	if uint32(ar) < 2 {
		goto a
	}
	Fn5158(m, e+5804)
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
	Fn5157(m, b, 1905, b)
	a = m.M
e:
	x = l0 + 16
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S&8 == 0 {
		y = S
		goto A
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[154])) = av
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
	Fn2574(m, q, ax)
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
	Fn2574(m, z, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
E:
	if l1 != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4651(m, az, l0, 1)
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
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto d
m:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))))
	ah = base.B2i32(f == i&255)
	if f == i&255 {
		goto G
	}
	K = f
H:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = uint8(K)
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
	aM = *(*int32)(unsafe.Add(a, _consts[155]))
	aN = Fn9480(m, aM)
	a = m.M
	Fn5228(m, aN, 1, 16853434, 16841958, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	aa = 16853434
	aB = m.G0
	ab = aB - 16
	m.G0 = ab
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if aC != 0 {
		goto I
	}
	aD = 0
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(aE)
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	s = Fn9480(m, r)
	a = m.M
	aF = Fn5844(m, s, 17032012, 20)
	a = m.M
	aG = Fn9540(m, aa)
	a = m.M
	aH = Fn5844(m, s, aa, aG)
	a = m.M
	aI = Fn5844(m, s, 17032206, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = h
	aJ = Fn9572(m, r, 16788511, h)
	a = m.M
	aK = Fn9492(m, 10, r)
	a = m.M
	aL = Fn9475(m, r)
	a = m.M
	A = 0
	Fn5228(m, s, A, A, A, -1)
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
	Fn5245(m, 16871547, 16930547)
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
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5562(m *base.Module, l0 int32) int32 {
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
func Fn5739(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[16])) = ap
	aq = Fn9189(m, l0, V, Y)
	a = m.M
	if -1 < aq {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, _consts[16]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = aW
	aX = Fn9189(m, l0, 17000612, 3)
	a = m.M
	if -1 < aX {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, _consts[16]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = av
	aw = Fn9189(m, l0, c+7, 1)
	a = m.M
	if -1 < aw {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = ay
	az = Fn9189(m, l0, 16782030, 2)
	a = m.M
	if -1 < az {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	if aA == 27 {
		goto G
	}
H:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aa)
	aB = *(*int32)(unsafe.Add(a, _consts[157]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = aD
	aE = Fn9189(m, l0, p, ac)
	a = m.M
	if -1 < aE {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, _consts[16]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = aG
	aH = Fn9189(m, l0, 16783652, 2)
	a = m.M
	if -1 < aH {
		goto L
	}
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	if aI == 27 {
		goto K
	}
L:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ad)
	aJ = *(*int32)(unsafe.Add(a, _consts[157]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = aL
	aM = Fn9189(m, l0, r, af)
	a = m.M
	if -1 < aM {
		goto N
	}
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = aO
	aP = Fn9189(m, l0, 16946339, 2)
	a = m.M
	if -1 < aP {
		goto O
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	if aQ == 27 {
		goto l
	}
O:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ag)
	aR = *(*int32)(unsafe.Add(a, _consts[157]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = aT
	aU = Fn9189(m, l0, t, ai)
	a = m.M
	if -1 < aU {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn5776(m *base.Module) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if o != 0 {
		goto f
	}
	r = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(r)
	if o == 0 {
		goto h
	}
	X = Fn5057(m, 19670912, -1, 0)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, _consts[159]))
	Z = Fn9343(m, Y, 19571608)
	a = m.M
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	if i == s {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = ab + -1
	Fn2386(m, i)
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
	ae = *(*int32)(unsafe.Add(a, _consts[160]))
	if ae == 0 {
		goto a
	}
	A = 0
	n = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	B = Fn4726(m, 1777, 1778, A, 2029, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	if B == A {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	C = 0
	D = Fn4726(m, 1777, 1778, C, 2029, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if D == C {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	E = 0
	f = Fn4726(m, 1777, 1778, E, 2019, b+24)
	a = m.M
	if f == E {
		goto l
	}
	ag = Fn4725(m, af, 2030, f)
	a = m.M
	if ag == 0 {
		goto m
	}
	Fn4730(m, f)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
b:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn1228(m, aj)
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
	ao = *(*int32)(unsafe.Add(a, _consts[159]))
	ap = Fn9343(m, ao, 0)
	a = m.M
	aq = 5744
	l = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	ar = base.B2i32(l == 1)
	if l == 1 {
		goto n
	}
	L = l
o:
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(L)
	if l == 1 {
		goto d
	}
	N = 19670912
	O = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if O&1 == 0 {
		goto e
	}
	g = O
p:
	if g&2 == 0 {
		goto q
	}
	Fn5157(m, N, 1905, N)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto r
	}
	Fn4730(m, Q)
	a = m.M
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == 0 {
		goto s
	}
	Fn4730(m, R)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == 0 {
		goto t
	}
	Fn4730(m, S)
	a = m.M
t:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T == 0 {
		goto u
	}
	Fn4730(m, T)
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
	t = Fn4588(m, 19608672)
	a = m.M
	if t == 0 {
		goto v
	}
	c = t
	goto j
c:
	Fn2323(m, K)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	al = Fn4725(m, f, 2032, b)
	a = m.M
	if al != 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = Fn4725(m, am, 2033, b)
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
	ah = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	F = 0
	j = Fn4726(m, 2022, 1778, F, 2023, b+24)
	a = m.M
	if j == F {
		goto y
	}
	ai = Fn4725(m, ah, 2031, j)
	a = m.M
	if ai == 0 {
		goto w
	}
	Fn4730(m, j)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto b
n:
	L = 0
	goto o
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto e
q:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	as = base.B2i32(e == g&255)
	if e == g&255 {
		goto A
	}
	P = e
B:
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(P)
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
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = Fn4625(m, l1, l2, j, l3, 19854760, j, 1, j, j, b+20)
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
	at = Fn5332(m, E)
	a = m.M
	Fn5239(m, c+44, c+60, b+32)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	a2 = Fn4867(m, c+24)
	a = m.M
	if a2 == E {
		goto o
	}
	a3 = Fn5332(m, at)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
	Fn4868(m, c+8)
	a = m.M
	a4 = Fn4477(m)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[164]))
	Fn4467(m, a5, 16929539)
	a = m.M
	Fn4487(m, a4)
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
	be = *(*int32)(unsafe.Add(a, _consts[164]))
	Fn4467(m, be, 16929543)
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
	l = Fn3380(m, g, 0)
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
	ai = Fn2345(m, aN)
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
	if g != 19619644 {
		goto s
	}
	L = h
	goto i
t:
	k = Fn2348(m, g, 16940882)
	a = m.M
	if k != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	aW = Fn4454(m, aV, 16961180, b)
	a = m.M
	d = aU
	goto a
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aQ == 0 {
		goto y
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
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
	P = 16792124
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
	e = 16927066
A:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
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
	T = 16927067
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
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
	X = 16780760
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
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
	ab = 16778146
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
	aT = Fn4454(m, aS, 17027274, b+16)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aZ, 16926694)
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
	Fn2323(m, k)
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
	a0 = Fn4930(m, k, b+an, 0)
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
	bh = Fn5287(m, f)
	a = m.M
	if bh != 0 {
		goto J
	}
	Fn5279(m, f)
	a = m.M
K:
	d = 0
	goto a
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	au = Fn5320(m, a6)
	a = m.M
	if as != 0 {
		goto L
	}
	av = 4
M:
	Fn5289(m, au, av)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn5277(m, a8)
	a = m.M
	a9 = Fn5332(m, at)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn5312(m, ba)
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
	Fn1187(m, i, F)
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
	Fn2323(m, G)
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
	Fn2323(m, i)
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
	bg = Fn1811(m, aK)
	a = m.M
	H = bg
	goto H
J:
	aD = Fn5331(m)
	a = m.M
	bi = Fn5320(m, aD)
	a = m.M
	if bi != f {
		goto O
	}
	aF = 0
	aG = aD
P:
	Fn5243(m, aG)
	a = m.M
	bk = Fn5332(m, aF)
	a = m.M
	goto K
Q:
	bj = Fn5332(m, aE)
	a = m.M
	aF = bj
	aG = aE
	goto P
O:
	aE = Fn5300(m, f, 2)
	a = m.M
	goto Q
}
func Fn6177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, F, G, H, h, I, u, v, J, K, f, w, x, L, b, N int32
	var y, n, o, z, c, p, O, P, Q, d, i, R, g, S, T, U int32
	var V, W, X, Y, Z, aa, ab, A, q, l, ac, ad, ae, B, af, ag int32
	var ah, ai, aj, j, r, k, ak, al, am, an, ao, s, ap, aq, C, ar int32
	var as, at, e, D, E, au int32
	_, _ = aa, al
	if l3 != 0 {
		goto e
	}
	f = 19697544
b:
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if w&32 == 0 {
		goto g
	}
	if w&64 != 0 {
		goto h
	}
	x = 28
i:
	b = f + x
j:
	N = 34
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
	y = 1
	if l2 < y {
		E = y
		goto k
	}
	n = l0
	o = l0
	z = l2
	c = 1
	p = l0
l:
	switch l1 + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	d = Q
d:
	if 94 < uint32(d+-32) {
		goto c
	}
	if d == 34 {
		goto c
	}
	if d == 92 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(d)
	e = c + 1
a:
	D = z + -1
	if D != 0 {
		n = n + 4
		o = o + 1
		z = D
		c = e
		p = p + 2
		goto l
	}
	E = e
k:
	au = 34
	*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(au)
f:
	return f
e:
	t = 1
	if !(-1 < l3) {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, G, 16782917)
		a = m.M
		f = F
		goto b
	}
	if !(uint32(l3) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(t))%32)))) {
		H = Fn4493(m)
		a = m.M
		f = H
		goto b
	}
	h = Fn2589(m, 20+t*(l3+1))
	a = m.M
	if h == 0 {
		I = Fn4493(m)
		a = m.M
		f = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19646544
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = u + 1
o:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l3
	v = h + 16
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J&-256 | 4 | 64 | 32
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h+20+l3))) = uint8(K)
	f = h
	goto b
g:
	L = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b = L
	goto j
h:
	x = 20
	goto i
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	d = P
	goto d
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = O
	goto d
c:
	i = b + c
	R = 92
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(R)
	g = c + 1
	switch d + -8 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 26:
		goto v
	default:
	}
	if d == 92 {
		S = 92
		*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(S)
		e = c + 2
		goto a
	}
s:
	if uint32(d) < 65536 {
		j = d
		r = g
		goto w
	}
	Z = 117
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(Z)
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[157]))
	A = int32(uint32(d) >> 10)
	q = A + 55232
	l = 15
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(q)>>12)&l))))
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, _consts[157]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(q)>>8)&l))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(ae)
	B = 4
	af = *(*int32)(unsafe.Add(a, _consts[157]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(q)>>(uint(B)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(i+B))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, _consts[157]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+A&l))))
	aj = 92
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(ai)
	j = d&1023 | 56320
	r = c + 7
w:
	k = b + r
	ak = 117
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ak)
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[157]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(j)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, _consts[157]))
	s = 15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>8)&s))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, _consts[157]))
	C = 4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(j)>>(uint(C)%32))&s))))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, _consts[157]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+j&s))))
	*(*uint8)(unsafe.Add(a, uint32(k+C))) = uint8(at)
	e = r + 5
	goto a
q:
	Y = 116
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(Y)
	e = c + 2
	goto a
u:
	X = 114
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(X)
	e = c + 2
	goto a
r:
	W = 110
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(W)
	e = c + 2
	goto a
t:
	V = 102
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(V)
	e = c + 2
	goto a
p:
	U = 98
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(U)
	e = c + 2
	goto a
v:
	T = 34
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(T)
	e = c + 2
	goto a
}
func Fn6218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, t, c, ag, i, u, v, j, B, f, k, w, g, C, x, l int32
	var ah, D, ai, E, aj, F, G, H, I, y, n, o, J, ak, K, L int32
	var h, N, al, am, O, P, Q, an, R, p, S, T, U, V, ao, ap int32
	var d, aq, ar, W, as, at, au, av, aw, e, z, q, ax, X, Y, ay int32
	var Z, aa, ab, b int32
	var ac, az, ad, r, A, s, ae float64
	_ = av
	af = m.G0
	t = af - 16
	m.G0 = t
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	u = l1 + 16
	v = ag + c
e:
	j = 0
	B = Fn4625(m, u, c, l2, j, 19861604, j, 4, j, j, t)
	a = m.M
	if B != 0 {
		f = B
		k = v
		goto f
	}
	b = -1
a:
	m.G0 = t + 16
	return b
f:
	w = 1
	ac = float64(0)
	if k != 0 {
		goto l
	}
	n = 0
	o = w
	s = ac
b:
	L = 1
	h = n
	N = o
	ae = s
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if al == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, am, 16843603)
	a = m.M
	b = -1
	goto a
k:
	i = l1 + 16
	if i == 0 {
		u = i
		v = c
		goto e
	}
	if 5 <= uint32(c) {
		u = i
		v = c
		goto e
	}
	f = i
	k = c
	goto f
g:
	ak = *(*int32)(unsafe.Add(a, uint32(f+12)))
	K = Fn2345(m, ak)
	a = m.M
	if 0 <= K {
		L = K
		h = g
		N = J
		ae = A
		goto m
	}
	b = -1
	goto a
l:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		x = k
		goto o
	}
	C = k + -1
	if C == 0 {
		n = g
		o = w
		s = ac
		goto b
	}
	x = C
o:
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l != 0 {
		goto p
	}
	H = x
	A = float64(0)
q:
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if I != 0 {
		goto r
	}
	J = 1
	goto g
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ah != 19603868 {
		goto s
	}
	az = *(*float64)(unsafe.Add(a, uint32(l+8)))
	r = az
h:
	G = x + -1
	if G == 0 {
		n = g
		o = w
		s = r
		goto b
	}
	H = G
	A = r
	goto q
s:
	ad = Fn1450(m, l)
	a = m.M
	if base.F64_ne(ad, float64(-1)) != 0 {
		r = ad
		goto h
	}
	D = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if E == D {
		F = D
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aj
t:
	if F == 0 {
		r = float64(-1)
		goto h
	}
	b = -1
	goto a
r:
	y = Fn2345(m, I)
	a = m.M
	if !(0 <= y) {
		b = -1
		goto a
	}
	if 2 <= uint32(H) {
		J = y
		goto g
	}
	n = g
	o = y
	s = A
	goto b
n:
	*(*float64)(unsafe.Add(a, uint32(l0+32))) = ae
	O = l0 + 20
	if L != 0 {
		goto u
	}
	P = 0
v:
	if N != 0 {
		goto w
	}
	Q = 0
x:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P | Q | an&-7
	R = l0 + 28
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	if h == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
i:
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	if p == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, p)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 2
	V = 16878852
	ao = 0
	ap = m.G0
	d = ap - 16
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	W = *(*int32)(unsafe.Add(a, uint32(ar+3840)))
	if W != 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, as, 16899179)
	a = m.M
	e = ao
z:
	m.G0 = d + 16
	if e != 0 {
		goto A
	}
	b = -1
	goto a
u:
	P = 4
	goto v
w:
	Q = 2
	goto x
A:
	z = l0 + 44
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = Fn2348(m, e, 16967902)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if q == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto d
	}
	Fn2323(m, q)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	if ay != 0 {
		goto B
	}
	ab = -1
C:
	b = ab
	goto a
y:
	at = Fn2030(m, W, V, d+12)
	a = m.M
	if at != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	au = *(*int32)(unsafe.Add(a, _consts[28]))
	av = Fn4454(m, au, 16832533, d)
	a = m.M
D:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aw
	goto z
B:
	ab = 0
	goto C
}
func Fn6222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = Fn4625(m, l1, l2, k, l3, 19861520, k, 2, k, k, b+40)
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
	R = 16878852
	aA = m.G0
	l = aA - 16
	m.G0 = l
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	S = *(*int32)(unsafe.Add(a, uint32(aC+3840)))
	if S != 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, aD, 16899179)
	a = m.M
	c = n
q:
	m.G0 = l + 16
	if c == 0 {
		g = n
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16901986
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
	h = Fn2348(m, c, 16923241)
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
	Fn2323(m, d)
	a = m.M
g:
	u = -72
	Z = 0
t:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	p = Fn2348(m, l0, aW)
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
	i = Fn2348(m, c, 16872757)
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
	Fn2323(m, p)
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
	Fn2323(m, e)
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
	j = Fn2348(m, c, 16802639)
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
	Fn2323(m, f)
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
	Fn2323(m, c)
	a = m.M
k:
	at = l0 + 20
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bn | 1
	g = 19619644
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
	J = Fn2345(m, ay)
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
	C = Fn2345(m, E)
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
	aE = Fn2030(m, S, R, l+12)
	a = m.M
	if aE != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	aF = *(*int32)(unsafe.Add(a, _consts[28]))
	aG = Fn4454(m, aF, 16832533, l)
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
	Fn2323(m, c)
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
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, s, aN, 16896653)
	a = m.M
	d = aM
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	aO = Fn2373(m, h)
	a = m.M
	if aO != 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = Fn4459(m, s, aS, 16904163, o)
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
	Fn2323(m, h)
	a = m.M
	d = t
	goto b
H:
	aU = Fn910(m, s, h, 16813733, T)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, v, a2, 16896653)
	a = m.M
	e = a1
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ac
	a3 = Fn2373(m, i)
	a = m.M
	if a3 != 0 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = Fn4459(m, v, a7, 16904163, q)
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
	Fn2323(m, i)
	a = m.M
	e = w
	goto c
K:
	a9 = Fn910(m, v, i, 16963170, ac)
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
	bf = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, x, bf, 16896653)
	a = m.M
	f = be
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	bg = Fn2373(m, j)
	a = m.M
	if bg != 0 {
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = Fn4459(m, x, bk, 16904163, r)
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
	Fn2323(m, j)
	a = m.M
	f = y
	goto d
N:
	bm = Fn910(m, x, j, 16873681, b)
	a = m.M
	y = bm
	goto O
}
func Fn6365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if l3 == 19619644 {
		p = O
		goto d
	}
	W = 0
	aG = Fn5436(m, b+8, l3, 1, 1000000000)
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
	Fn4467(m, aH, 16847760)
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
	a9 = Fn9177(m, 19551284, i)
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
	ba = Fn5156(m, s, b+7, w, V, b, w)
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
	bb = Fn5362(m)
	a = m.M
	if bb == x {
		N = x
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bd = Fn5336(m)
	a = m.M
	if bc != bd {
		N = x
		goto h
	}
	be = Fn5362(m)
	a = m.M
	if be == 0 {
		goto b
	}
	ag = g + 8
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	bg = Fn5336(m)
	a = m.M
	if bf != bg {
		goto b
	}
	ah = g + 12
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh & -3
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	bj = Fn5362(m)
	a = m.M
	if bj == 0 {
		goto b
	}
	bk = Fn5336(m)
	a = m.M
	if bi != bk {
		goto b
	}
	bl = Fn7546(m, g)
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
	aJ = Fn9177(m, 19551284, h)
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
	A = Fn2580(m, l, 4)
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
	Fn2582(m, bN)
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
	ap = 16893528
N:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	bD = Fn4454(m, bC, ap, z)
	a = m.M
	aq = bB
O:
	m.G0 = z + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, bH, bF, bG)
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
	ae = 16893528
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	a3 = Fn4454(m, a2, ae, v)
	a = m.M
	af = a1
R:
	m.G0 = v + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, a7, a5, a6)
	a = m.M
	goto m
o:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aK = Fn5156(m, s, b+7, t, -1, b, t)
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
	aL = Fn5362(m)
	a = m.M
	if aL == u {
		K = u
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aN = Fn5336(m)
	a = m.M
	if aM != aN {
		K = u
		goto n
	}
	aO = Fn5362(m)
	a = m.M
	if aO == 0 {
		goto c
	}
	Y = f + 8
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = Fn5336(m)
	a = m.M
	if aP != aQ {
		goto c
	}
	Z = f + 12
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR & -3
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	aT = Fn5362(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	aU = Fn5336(m)
	a = m.M
	if aS != aU {
		goto c
	}
	aV = Fn7546(m, f)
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
	aX = Fn4663(m, f)
	a = m.M
	K = aX
	goto n
P:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ad != 0 {
		af = ad
		goto R
	}
	ae = 16899772
	goto Q
z:
	bo = m.G0
	y = bo - 16
	m.G0 = y
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bp&2 != 0 {
		goto U
	}
	am = 16893528
V:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bq
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	bt = Fn4454(m, bs, am, y)
	a = m.M
	an = br
W:
	m.G0 = y + 16
	bu = *(*int32)(unsafe.Add(a, uint32(an+12)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, bx, bv, bw)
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
	bn = Fn4663(m, g)
	a = m.M
	N = bn
	goto h
U:
	al = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if al != 0 {
		an = al
		goto W
	}
	am = 16899772
	goto V
M:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ao != 0 {
		aq = ao
		goto O
	}
	ap = 16899772
	goto N
G:
	l = ar
	goto H
I:
	n = B
	goto J
}
func Fn6615(m *base.Module, l0 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171])))
	if G == aT {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173]))) = aV + -1
	j = G
n:
	Fn2386(m, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j+8))) = float64(3.141592653589793)
	e = j
u:
	aX = Fn5134(m, l0, 16873514, e)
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
	Fn2323(m, e)
	a = m.M
b:
	if aX < 0 {
		c = d
		goto a
	}
	aY = 0
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	H = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	if H == aY {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173]))) = a0 + -1
	k = H
o:
	Fn2386(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = float64(2.718281828459045)
	f = k
w:
	a2 = Fn5134(m, l0, 16913623, f)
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
	Fn2323(m, f)
	a = m.M
c:
	if a2 < 0 {
		c = d
		goto a
	}
	a3 = 0
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	I = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	if I == a3 {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173]))) = a5 + -1
	l = I
p:
	Fn2386(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = float64(6.283185307179586)
	g = l
y:
	a7 = Fn5134(m, l0, 16783636, g)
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
	Fn2323(m, g)
	a = m.M
d:
	if a7 < 0 {
		c = d
		goto a
	}
	a8 = 0
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	J = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	if J == a8 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173]))) = ba + -1
	n = J
q:
	Fn2386(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = math.Float64frombits(uint64(0x7ff0000000000000))
	h = n
A:
	bc = Fn5134(m, l0, 16882045, h)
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
	Fn2323(m, h)
	a = m.M
e:
	if bc < 0 {
		c = d
		goto a
	}
	bd = 0
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	K = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	if K == bd {
		goto B
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171]))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173]))) = bf + -1
	o = K
r:
	Fn2386(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = math.Float64frombits(uint64(0x7ff8000000000000))
	i = o
C:
	bh = Fn5134(m, l0, 16865812, i)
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
	Fn2323(m, i)
	a = m.M
f:
	if bh < 0 {
		c = d
		goto a
	}
	p = Fn3310(m, 16845562)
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
	ad = 16938487
	q = Fn2348(m, b, ad)
	a = m.M
	bj = Fn5134(m, l0, ad, q)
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
	Fn2323(m, q)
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
	Fn2323(m, b)
	a = m.M
	return -1
a:
	return c
t:
	x = Fn2589(m, 16)
	a = m.M
	if x == 0 {
		aW = Fn4493(m)
		a = m.M
		e = aW
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 19603868
	L = *(*int32)(unsafe.Add(a, _consts[172]))
	if 1073741823 < L {
		j = x
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = L + 1
	j = x
	goto n
v:
	z = Fn2589(m, 16)
	a = m.M
	if z == 0 {
		a1 = Fn4493(m)
		a = m.M
		f = a1
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 19603868
	P = *(*int32)(unsafe.Add(a, _consts[172]))
	if 1073741823 < P {
		k = z
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = P + 1
	k = z
	goto o
x:
	B = Fn2589(m, 16)
	a = m.M
	if B == 0 {
		a6 = Fn4493(m)
		a = m.M
		g = a6
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 19603868
	S = *(*int32)(unsafe.Add(a, _consts[172]))
	if 1073741823 < S {
		l = B
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = S + 1
	l = B
	goto p
z:
	D = Fn2589(m, 16)
	a = m.M
	if D == 0 {
		bb = Fn4493(m)
		a = m.M
		h = bb
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19603868
	V = *(*int32)(unsafe.Add(a, _consts[172]))
	if 1073741823 < V {
		n = D
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = V + 1
	n = D
	goto q
B:
	F = Fn2589(m, 16)
	a = m.M
	if F == 0 {
		bg = Fn4493(m)
		a = m.M
		i = bg
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19603868
	Y = *(*int32)(unsafe.Add(a, _consts[172]))
	if 1073741823 < Y {
		o = F
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = Y + 1
	o = F
	goto r
D:
	bi = Fn4799(m, p)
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
	Fn2323(m, p)
	a = m.M
s:
	b = bi
	goto E
F:
	aj = 16870553
	r = Fn2348(m, b, aj)
	a = m.M
	bk = Fn5134(m, l0, aj, r)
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
	Fn2323(m, r)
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
	Fn2323(m, b)
	a = m.M
	return -1
G:
	ap = 16931695
	s = Fn2348(m, b, ap)
	a = m.M
	bl = Fn5134(m, l0, ap, s)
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
	Fn2323(m, s)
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
	Fn2323(m, b)
	a = m.M
	return -1
H:
	av = 16785821
	t = Fn2348(m, b, av)
	a = m.M
	bm = Fn5134(m, l0, av, t)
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
	Fn2323(m, t)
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
	Fn2323(m, b)
	a = m.M
	return -1
I:
	aB = 16867696
	u = Fn2348(m, b, aB)
	a = m.M
	bn = Fn5134(m, l0, aB, u)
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
	Fn2323(m, u)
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
	Fn2323(m, b)
	a = m.M
	return -1
J:
	aH = 16866914
	v = Fn2348(m, b, aH)
	a = m.M
	bo = Fn5134(m, l0, aH, v)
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
	Fn2323(m, v)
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
	Fn2323(m, b)
	a = m.M
	return -1
K:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(bq+3848)))
	if aN != 0 {
		goto L
	}
	Fn5245(m, 16795274, 16779219)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bs = Fn5134(m, l0, 16846659, b)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
	a = m.M
	return -1
L:
	br = Fn604(m, aN, 16845576, b)
	a = m.M
	goto N
}
func Fn6627(m *base.Module, l0 int32, l1 float64, l2 float64) {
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
	aF = Fn9415(m, l2, float64(0))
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
	aK = Fn9418(m, l2, float64(0), 0)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 18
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
	c = Fn9432(m, P)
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
	aQ = Fn9418(m, l2, float64(0), 0)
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
	R = Fn9432(m, y)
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
	aW = Fn9415(m, l2, float64(0))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 68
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
	aC = H*112 + 17554272 + I<<4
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
	be = Fn9417(m, l2, j)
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
	aG = Fn9415(m, r, q)
	a = m.M
	e = aG
	goto a
R:
	aJ = Fn9418(m, r, q, 1)
	a = m.M
	e = aJ
	goto a
Q:
	aI = Fn9415(m, r, q)
	a = m.M
	e = base.F64_neg(aI)
	goto a
P:
	aH = Fn9418(m, r, q, 1)
	a = m.M
	e = base.F64_neg(aH)
	goto a
w:
	if !(uint32(aa) < 2146435072) {
		b = base.F64_sub(l2, l2)
		goto b
	}
	bg = Fn9417(m, l2, k)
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
	aL = Fn9418(m, t, s, 1)
	a = m.M
	b = aL
	goto b
U:
	aO = Fn9415(m, t, s)
	a = m.M
	b = base.F64_neg(aO)
	goto b
T:
	aN = Fn9418(m, t, s, 1)
	a = m.M
	b = base.F64_neg(aN)
	goto b
S:
	aM = Fn9415(m, t, s)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = bh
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
	a1 = Fn9418(m, l2, float64(0), 0)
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
	d = Fn9432(m, T)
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
	a7 = Fn9415(m, l2, float64(0))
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
	V = Fn9432(m, G)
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
	aP = Fn9420(m, P)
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
	bj = Fn9417(m, l2, l)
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
	aR = Fn9418(m, x, w, 1)
	a = m.M
	f = aR
	goto c
am:
	aU = Fn9415(m, x, w)
	a = m.M
	f = base.F64_neg(aU)
	goto c
al:
	aT = Fn9418(m, x, w, 1)
	a = m.M
	f = base.F64_neg(aT)
	goto c
ak:
	aS = Fn9415(m, x, w)
	a = m.M
	f = aS
	goto c
n:
	S = aq
	goto o
C:
	if !(4649454526309335039 < uint64(L)) {
		ap = Fn9428(m, y)
		a = m.M
		S = base.F64_mul(base.F64_add(ap, base.F64_div(float64(1), ap)), float64(0.5))
		goto o
	}
	aV = Fn9420(m, y)
	a = m.M
	aq = aV
	goto n
D:
	if !(uint32(ac) < 2146435072) {
		g = base.F64_sub(l2, l2)
		goto d
	}
	bl = Fn9417(m, l2, n)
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
	aX = Fn9415(m, A, z)
	a = m.M
	g = aX
	goto d
ap:
	a0 = Fn9418(m, A, z, 1)
	a = m.M
	g = a0
	goto d
ao:
	aZ = Fn9415(m, A, z)
	a = m.M
	g = base.F64_neg(aZ)
	goto d
an:
	aY = Fn9418(m, A, z, 1)
	a = m.M
	g = base.F64_neg(aY)
	goto d
af:
	if !(uint32(ad) < 2146435072) {
		h = base.F64_sub(l2, l2)
		goto e
	}
	bn = Fn9417(m, l2, o)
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
	a2 = Fn9418(m, C, B, 1)
	a = m.M
	h = a2
	goto e
as:
	a5 = Fn9415(m, C, B)
	a = m.M
	h = base.F64_neg(a5)
	goto e
ar:
	a4 = Fn9418(m, C, B, 1)
	a = m.M
	h = base.F64_neg(a4)
	goto e
aq:
	a3 = Fn9415(m, C, B)
	a = m.M
	h = a3
	goto e
p:
	U = ar
	goto q
ag:
	a6 = Fn9420(m, T)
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
	bp = Fn9417(m, l2, p)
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
	a8 = Fn9415(m, F, E)
	a = m.M
	i = a8
	goto f
av:
	bb = Fn9418(m, F, E, 1)
	a = m.M
	i = bb
	goto f
au:
	ba = Fn9415(m, F, E)
	a = m.M
	i = base.F64_neg(ba)
	goto f
at:
	a9 = Fn9418(m, F, E, 1)
	a = m.M
	i = base.F64_neg(a9)
	goto f
r:
	W = av
	goto s
aj:
	if !(4649454526309335039 < uint64(O)) {
		au = Fn9428(m, G)
		a = m.M
		W = base.F64_mul(base.F64_add(au, base.F64_div(float64(1), au)), float64(0.5))
		goto s
	}
	bc = Fn9420(m, G)
	a = m.M
	av = bc
	goto r
G:
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = bq
	return
}
func Fn6641(m *base.Module, l0 int32, l1 float64, l2 float64) {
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
	aL = Fn9415(m, l2, float64(0))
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
	aQ = Fn9418(m, l2, float64(0), 0)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 18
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
	T = Fn9432(m, z)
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
	a1 = Fn9418(m, l2, float64(0), 0)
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
	c = Fn9432(m, V)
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
	a7 = Fn9415(m, l2, float64(0))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 68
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
	aI = L*112 + 17557440 + N<<4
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
	bp = Fn9417(m, l2, k)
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
	aM = Fn9415(m, t, s)
	a = m.M
	b = aM
	goto a
S:
	aP = Fn9418(m, t, s, 1)
	a = m.M
	b = aP
	goto a
R:
	aO = Fn9415(m, t, s)
	a = m.M
	b = base.F64_neg(aO)
	goto a
Q:
	aN = Fn9418(m, t, s, 1)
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
	aV = Fn9418(m, l2, float64(0), 0)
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
	br = Fn9417(m, l2, l)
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
	aR = Fn9418(m, v, u, 1)
	a = m.M
	e = aR
	goto b
W:
	aU = Fn9415(m, v, u)
	a = m.M
	e = base.F64_neg(aU)
	goto b
V:
	aT = Fn9418(m, v, u, 1)
	a = m.M
	e = base.F64_neg(aT)
	goto b
U:
	aS = Fn9415(m, v, u)
	a = m.M
	e = aS
	goto b
T:
	if !(uint32(af) < 2146435072) {
		f = base.F64_sub(l2, l2)
		goto e
	}
	bt = Fn9417(m, l2, n)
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
	aW = Fn9418(m, x, w, 1)
	a = m.M
	f = aW
	goto e
Z:
	aZ = Fn9415(m, x, w)
	a = m.M
	f = base.F64_neg(aZ)
	goto e
Y:
	aY = Fn9418(m, x, w, 1)
	a = m.M
	f = base.F64_neg(aY)
	goto e
X:
	aX = Fn9415(m, x, w)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = bu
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
	bc = Fn9418(m, l2, float64(0), 0)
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
	X = Fn9432(m, H)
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
	bi = Fn9415(m, l2, float64(0))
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
	d = Fn9432(m, Z)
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
		au = Fn9428(m, z)
		a = m.M
		U = base.F64_mul(base.F64_add(au, base.F64_div(float64(1), au)), float64(0.5))
		goto n
	}
	a0 = Fn9420(m, z)
	a = m.M
	av = a0
	goto m
B:
	if !(uint32(ag) < 2146435072) {
		g = base.F64_sub(l2, l2)
		goto c
	}
	bw = Fn9417(m, l2, o)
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
	a2 = Fn9418(m, B, A, 1)
	a = m.M
	g = a2
	goto c
ar:
	a5 = Fn9415(m, B, A)
	a = m.M
	g = base.F64_neg(a5)
	goto c
aq:
	a4 = Fn9418(m, B, A, 1)
	a = m.M
	g = base.F64_neg(a4)
	goto c
ap:
	a3 = Fn9415(m, B, A)
	a = m.M
	g = a3
	goto c
o:
	W = aw
	goto p
C:
	a6 = Fn9420(m, V)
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
	by = Fn9417(m, l2, p)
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
	a8 = Fn9415(m, E, D)
	a = m.M
	h = a8
	goto d
au:
	bb = Fn9418(m, E, D, 1)
	a = m.M
	h = bb
	goto d
at:
	ba = Fn9415(m, E, D)
	a = m.M
	h = base.F64_neg(ba)
	goto d
as:
	a9 = Fn9418(m, E, D, 1)
	a = m.M
	h = base.F64_neg(a9)
	goto d
ak:
	if !(uint32(ai) < 2146435072) {
		i = base.F64_sub(l2, l2)
		goto f
	}
	bA = Fn9417(m, l2, q)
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
	bd = Fn9418(m, G, F, 1)
	a = m.M
	i = bd
	goto f
ax:
	bg = Fn9415(m, G, F)
	a = m.M
	i = base.F64_neg(bg)
	goto f
aw:
	bf = Fn9418(m, G, F, 1)
	a = m.M
	i = base.F64_neg(bf)
	goto f
av:
	be = Fn9415(m, G, F)
	a = m.M
	i = be
	goto f
q:
	Y = aA
	goto r
al:
	if !(4649454526309335039 < uint64(R)) {
		az = Fn9428(m, H)
		a = m.M
		Y = base.F64_mul(base.F64_add(az, base.F64_div(float64(1), az)), float64(0.5))
		goto r
	}
	bh = Fn9420(m, H)
	a = m.M
	aA = bh
	goto q
am:
	if !(uint32(aj) < 2146435072) {
		j = base.F64_sub(l2, l2)
		goto g
	}
	bC = Fn9417(m, l2, r)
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
	bj = Fn9415(m, J, I)
	a = m.M
	j = bj
	goto g
aA:
	bm = Fn9418(m, J, I, 1)
	a = m.M
	j = bm
	goto g
az:
	bl = Fn9415(m, J, I)
	a = m.M
	j = base.F64_neg(bl)
	goto g
ay:
	bk = Fn9418(m, J, I, 1)
	a = m.M
	j = base.F64_neg(bk)
	goto g
s:
	aa = aB
	goto t
an:
	bn = Fn9420(m, Z)
	a = m.M
	aB = base.F64_mul(base.F64_add(K, K), bn)
	goto s
ao:
	aa = base.F64_mul(K, base.F64_add(d, base.F64_div(d, base.F64_add(d, float64(1)))))
	goto t
H:
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = bD
	return
}
func Fn6645(m *base.Module, l0 int32, l1 float64, l2 float64) {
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
	aF = Fn9418(m, l2, float64(0), 0)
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
	aK = Fn9415(m, l2, float64(0))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 18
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
	aP = Fn9418(m, l2, float64(0), 0)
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
	aU = Fn9415(m, l2, float64(0))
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
	a1 = *(*float64)(unsafe.Add(a, _consts[174]))
	ac = *(*float64)(unsafe.Add(a, _consts[175]))
	ad = base.F64_add(base.F64_mul(A, a1), ac)
	ae = base.F64_sub(ad, ac)
	a2 = *(*float64)(unsafe.Add(a, _consts[176]))
	a3 = *(*float64)(unsafe.Add(a, _consts[177]))
	j = base.F64_add(base.F64_mul(ae, a2), base.F64_add(base.F64_mul(ae, a3), A))
	K = base.F64_mul(j, j)
	a4 = *(*float64)(unsafe.Add(a, _consts[178]))
	a5 = *(*float64)(unsafe.Add(a, _consts[179]))
	a6 = *(*float64)(unsafe.Add(a, _consts[180]))
	a7 = *(*float64)(unsafe.Add(a, _consts[181]))
	H = base.I64_reinterpret_f64(ad)
	aB = base.I32_wrap_i64(H) << 4 & 2032
	a8 = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[182])))
	af = base.F64_add(base.F64_mul(base.F64_mul(K, K), base.F64_add(base.F64_mul(j, a4), a5)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(j, a6), a7)), base.F64_add(a8, j)))
	aE = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[183])))
	W = aE + H<<45
	if aA != 0 {
		goto y
	}
	a9 = Fn9429(m, af, W, H)
	a = m.M
	g = a9
e:
	ar = base.F64_mul(g, base.F64_mul(f, base.F64_mul(e, float64(4))))
	as = base.F64_copysign(float64(1), l1)
z:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*float64)(unsafe.Add(a, uint32(l0))) = as
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = bs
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
	az = C*112 + 17558224 + D<<4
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
	bh = Fn9417(m, l2, k)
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
	aG = Fn9418(m, t, s, 1)
	a = m.M
	b = aG
	goto a
K:
	aJ = Fn9415(m, t, s)
	a = m.M
	b = base.F64_neg(aJ)
	goto a
J:
	aI = Fn9418(m, t, s, 1)
	a = m.M
	b = base.F64_neg(aI)
	goto a
I:
	aH = Fn9415(m, t, s)
	a = m.M
	b = aH
	goto a
r:
	if !(uint32(R) < 2146435072) {
		d = base.F64_sub(l2, l2)
		goto b
	}
	bj = Fn9417(m, l2, l)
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
	aL = Fn9415(m, v, u)
	a = m.M
	d = aL
	goto b
N:
	aO = Fn9418(m, v, u, 1)
	a = m.M
	d = aO
	goto b
M:
	aN = Fn9415(m, v, u)
	a = m.M
	d = base.F64_neg(aN)
	goto b
L:
	aM = Fn9418(m, v, u, 1)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = bk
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
	bb = Fn9453(m, l2, float64(0), 0)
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
	O = Fn9432(m, B)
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
	bm = Fn9417(m, l2, n)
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
	aQ = Fn9418(m, x, w, 1)
	a = m.M
	e = aQ
	goto c
ag:
	aT = Fn9415(m, x, w)
	a = m.M
	e = base.F64_neg(aT)
	goto c
af:
	aS = Fn9418(m, x, w, 1)
	a = m.M
	e = base.F64_neg(aS)
	goto c
ae:
	aR = Fn9415(m, x, w)
	a = m.M
	e = aR
	goto c
v:
	if !(uint32(T) < 2146435072) {
		f = base.F64_sub(l2, l2)
		goto d
	}
	bo = Fn9417(m, l2, o)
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
	aV = Fn9415(m, z, y)
	a = m.M
	f = aV
	goto d
aj:
	aY = Fn9418(m, z, y, 1)
	a = m.M
	f = aY
	goto d
ai:
	aX = Fn9415(m, z, y)
	a = m.M
	f = base.F64_neg(aX)
	goto d
ah:
	aW = Fn9418(m, z, y, 1)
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
		aZ = Fn9426(m, 0)
		a = m.M
		g = aZ
		goto e
	}
	a0 = Fn9427(m, 0)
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
	ai = Fn9432(m, base.F64_add(c, c))
	a = m.M
	i = base.F64_div(ai, base.F64_add(ai, float64(2)))
	goto f
Z:
	ah = float64(2)
	ba = Fn9432(m, base.F64_add(c, c))
	a = m.M
	i = base.F64_sub(float64(1), base.F64_div(ah, base.F64_add(ba, ah)))
	goto f
ak:
	if uint64(r) < 4503599627370496 {
		i = c
		goto f
	}
	aj = Fn9432(m, base.F64_mul(c, float64(-2)))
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
	br = Fn9417(m, l2, q)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(q)))
	bd = *(*float64)(unsafe.Add(a, uint32(q)+8))
	be = Fn9453(m, bc, bd, br&1)
	a = m.M
	h = be
	goto i
m:
	P = ap
	goto n
ad:
	if !(4649454526309335039 < uint64(I)) {
		ao = Fn9428(m, B)
		a = m.M
		P = base.F64_mul(base.F64_add(ao, base.F64_div(float64(1), ao)), float64(0.5))
		goto n
	}
	bf = Fn9420(m, B)
	a = m.M
	ap = bf
	goto m
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	F = Fn4625(m, l1, l2, n, l3, 19870888, 1, 2, n, n, b+56)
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
	Fn519(m, z)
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
	Fn519(m, b+8)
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
	K = Fn2345(m, ai)
	a = m.M
	if K < J {
		s = J
		goto c
	}
	L = K
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn2580(m, 1, g)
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
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, at, 16883995)
	a = m.M
	l = as
a:
	Fn2582(m, d)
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
	Fn4467(m, aa, 16808561)
	a = m.M
	o = Z
	goto d
u:
	I = 0
	ad = Fn524(m, f, z, I)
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
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = Fn4454(m, ag, 17025393, u)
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
	ak = Fn1228(m, aj)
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[184]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[184]))))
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
		l = au*24 + 19690980
		goto a
	}
G:
	if e == 0 {
		l = 19690960
		goto a
	}
	if !(uint32(e) < 2147483631) {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aw, 16905618)
		a = m.M
		l = av
		goto a
	}
	k = Fn2589(m, e+17)
	a = m.M
	if k == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = S + 1
I:
	Fn2386(m, k)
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
	T = Fn4493(m)
	a = m.M
	if T != 0 {
		r = T
		goto J
	}
	C = 0
	goto f
}
func Fn6681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, e, bs, L, j, ae, A, B, af, q, ag, ah, ai, aj, bt, bu int32
	var k, ak, al, am, bv, an, r, N, bw, ao, ap, C, aq, ar, D, as int32
	var at, au, E, bx, by, bz, bA, bB, av, bC, aw, bD, bE, ax, bF, bG int32
	var bH, bI, O, P, bJ, bK, F, ay, bL, bM, bN, az, g, aA, Q, aB int32
	var aC, bO, bP, aD, aE, d, aF, bQ, aG, aH, R, G, bR, aI, aJ, aK int32
	var aL, aM, bS, aN, bT, S, aO, s, t, b, aP, aQ, bU, bV, h, T int32
	var c, u, i, aR, aS, aT, v, l, aU, bW, U, V, aV, aW, aX, aY int32
	var w, H, aZ, W, a0, a1, a2, a3, x, a4, a5, a6, y, n, a7, bX int32
	var X, Y, a8, a9, ba, bb, z, I, bc, Z, bd, be, bf, bg, f int32
	var o, J, bh, bi, bj, aa, bk, bl, ab, p, K, bm, bn, bo, ac, bp int64
	var bq, ad int64
	_ = bM
	br = m.G0
	e = br - 64
	m.G0 = e
	if l3 == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	L = bs + l2
c:
	j = 0
	ae = Fn4625(m, l1, l2, j, l3, 19871196, j, 1, j, j, e+8)
	a = m.M
	if ae == j {
		f = j
		goto a
	}
	A = ae
	B = L
s:
	if B != 0 {
		goto t
	}
	af = 1
	O = af
	P = af
d:
	if O == 0 {
		goto u
	}
	if P != 0 {
		goto v
	}
u:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bK, 16991108)
	a = m.M
	f = bJ
a:
	m.G0 = e + 64
	return f
r:
	if l1 == 0 {
		L = l2
		goto c
	}
	if 2 <= uint32(l2) {
		L = l2
		goto c
	}
	A = l1
	B = l2
	goto s
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ay == 19619052 {
		goto f
	}
	bL = Fn2866(m, ay, 19619052)
	a = m.M
	if bL != 0 {
		goto f
	}
	bM = Fn4492(m)
	a = m.M
	az = 0
w:
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 0
	Q = *(*int32)(unsafe.Add(a, uint32(g+84)))
	aB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Q&4 == aA {
		aE = aB
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+444)))
	bO = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bP = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = bO + bP
	aE = aB + aD<<2 + (aD+3)&-4 + 4
x:
	d = Fn4589(m, aE, (int32(uint32(Q)>>14)&1+base.B2i32(Q&24 != aA))<<3)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = g
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
y:
	Fn2386(m, d)
	a = m.M
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if bQ&4 == 0 {
		goto g
	}
	Fn2054(m, d, g)
	a = m.M
g:
	if d != 0 {
		goto z
	}
	aG = 0
	if F != 0 {
		f = aG
		goto a
	}
	Fn519(m, e+20)
	a = m.M
	f = aG
	goto a
t:
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	if q == 0 {
		ah = B
		goto h
	}
	ag = B + -1
	if ag != 0 {
		ah = ag
		goto h
	}
	k = 0
i:
	if q == 0 {
		goto j
	}
	if k != 0 {
		goto j
	}
	E = q
A:
	bx = *(*int32)(unsafe.Add(a, uint32(E+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&16 == 0 {
		goto B
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bA, 16880272)
	a = m.M
	f = bz
	goto a
h:
	ai = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ai == 0 {
		goto C
	}
	aj = 0
	bt = Fn2345(m, ai)
	a = m.M
	if bt < aj {
		f = aj
		goto a
	}
	if ah == 1 {
		k = 0
		goto i
	}
C:
	bu = *(*int32)(unsafe.Add(a, uint32(A+8)))
	k = bu
	goto i
j:
	ak = 0
	al = base.B2i32(k == ak)
	am = base.B2i32(q == ak)
	if q != 0 {
		O = am
		P = al
		goto d
	}
	if k == 0 {
		O = am
		P = al
		goto d
	}
	bv = 0
	an = *(*int32)(unsafe.Add(a, _consts[185]))
	r = Fn3310(m, 16931737)
	a = m.M
	if r != 0 {
		goto D
	}
	au = -1
E:
	if au < 0 {
		f = bv
		goto a
	}
	E = k
	goto A
D:
	N = 0
	bw = *(*int32)(unsafe.Add(a, _consts[50]))
	if an != 0 {
		goto F
	}
	ao = bw
G:
	ap = 0
	C = Fn3700(m, r, ao, 1, ap, ap)
	a = m.M
	if C != 0 {
		goto H
	}
	D = -1
b:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	Fn2323(m, r)
	a = m.M
k:
	au = D
	goto E
H:
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		D = N
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		D = N
		goto b
	}
	Fn2323(m, C)
	a = m.M
	D = N
	goto b
F:
	ao = an
	goto G
B:
	bB = *(*int32)(unsafe.Add(a, uint32(E+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bB+80)))
	if av != 0 {
		goto I
	}
	aw = 0
J:
	if aw == 0 {
		bD = 0
		bE = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bE, 16928316)
		a = m.M
		f = bD
		goto a
	}
	ax = 0
	bF = Fn524(m, E, e+20, ax)
	a = m.M
	if bF == -1 {
		f = ax
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bG < 2 {
		F = 0
		goto e
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bI, 16863129)
	a = m.M
	Fn519(m, e+20)
	a = m.M
	f = bH
	goto a
I:
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = base.B2i32(bC != 0)
	goto J
v:
	F = 1
	goto e
z:
	aH = d + 12
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	*(*uint8)(unsafe.Add(a, uint32(d+8))) = uint8(R)
	G = d + -8
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if bR == R {
		goto K
	}
	Fn2318(m, d, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	az = bN
	goto w
L:
	S = Fn9582(m, 64, 1)
	a = m.M
	if S == 0 {
		goto l
	}
	aO = 4
	s = Fn9582(m, aO, aO)
	a = m.M
	if s == 0 {
		goto m
	}
	t = Fn9577(m, 16)
	a = m.M
	if t == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int64)(unsafe.Add(a, uint32(s))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(s+8))) = 1167088121787636990
	b = t
N:
	*(*int32)(unsafe.Add(a, uint32(aH))) = b
	if b != 0 {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	if F != 0 {
		goto P
	}
	Fn519(m, e+20)
	a = m.M
P:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = Fn1228(m, bU)
	a = m.M
	f = bV
	goto a
K:
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+3836)))
	aK = aJ + 4
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	aM = d + -4
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL | bS&3
	aN = aI + 3824
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bT + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	goto L
l:
	b = 0
	goto N
m:
	Fn9580(m, S)
	a = m.M
	goto l
M:
	Fn9580(m, s)
	a = m.M
	goto m
O:
	if F != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if h < 2049 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, T)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	J = base.I64_extend_i32_u(i)
	if uint64(2305843009213693951-o) < uint64(J) {
		goto R
	}
	aR = 64
	bh = o & 63
	bi = 0
	aS = base.B2i32(bh == bi)
	aT = base.B2i32(o != bi) & aS
	if aT != 0 {
		goto S
	}
	v = base.I32_wrap_i64(bh)
T:
	l = aR - v
	if uint32(l) < uint32(i) {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto V
	}
	base.MemoryCopy(m, aU+v, u, i)
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	ab = o + J
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
R:
	if T != 0 {
		goto W
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn519(m, e+20)
	a = m.M
	f = d
	goto a
Q:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	K = base.I64_extend_i32_u(h)
	if uint64(2305843009213693951-p) < uint64(K) {
		goto X
	}
	a4 = 64
	bm = p & 63
	bn = 0
	a5 = base.B2i32(bm == bn)
	a6 = base.B2i32(p != bn) & a5
	if a6 != 0 {
		goto Y
	}
	y = base.I32_wrap_i64(bm)
Z:
	n = a4 - y
	if uint32(n) < uint32(h) {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto ab
	}
	base.MemoryCopy(m, a7+y, x, h)
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	ad = p + K
q:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
X:
	goto p
U:
	if v != 0 {
		goto ac
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS^aT != 0 {
		goto ad
	}
	Fn8741(m, V, U, 1)
	a = m.M
ad:
	bj = J & 63
	if bj == 0 {
		goto ae
	}
	aV = base.I32_wrap_i64(bj)
af:
	aW = i - aV
	Fn8741(m, V, u, int32(uint32(aW)>>6))
	a = m.M
	aX = aW & -64
	aY = i - aX
	if aY == 0 {
		goto ag
	}
	base.MemoryCopy(m, U, u+aX, aY)
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	ab = o + J
	goto o
S:
	v = aR
	goto T
ac:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto ah
	}
	base.MemoryCopy(m, w+v, u, l)
ah:
	aa = o + base.I64_extend_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aZ = u + l
	if aa == 0 {
		goto ai
	}
	Fn8741(m, H, w, 1)
	a = m.M
ai:
	W = i - l
	bk = base.I64_extend_i32_u(W)
	bl = bk & 63
	if bl == 0 {
		goto aj
	}
	a0 = base.I32_wrap_i64(bl)
ak:
	a1 = W - a0
	Fn8741(m, H, aZ, int32(uint32(a1)>>6))
	a = m.M
	a2 = a1 & -64
	a3 = W - a2
	if a3 == 0 {
		goto al
	}
	base.MemoryCopy(m, w, aZ+a2, a3)
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ab = aa + bk
	goto o
ae:
	aV = 64
	goto af
aj:
	a0 = 64
	goto ak
W:
	Fn5299(m, T)
	a = m.M
	goto p
aa:
	if y != 0 {
		goto am
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5^a6 != 0 {
		goto an
	}
	Fn8741(m, Y, X, 1)
	a = m.M
an:
	bo = K & 63
	if bo == 0 {
		goto ao
	}
	a8 = base.I32_wrap_i64(bo)
ap:
	a9 = h - a8
	Fn8741(m, Y, x, int32(uint32(a9)>>6))
	a = m.M
	ba = a9 & -64
	bb = h - ba
	if bb == 0 {
		goto aq
	}
	base.MemoryCopy(m, X, x+ba, bb)
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	ad = p + K
	goto q
Y:
	y = a4
	goto Z
am:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto ar
	}
	base.MemoryCopy(m, z+y, x, n)
ar:
	ac = p + base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	bc = x + n
	if ac == 0 {
		goto as
	}
	Fn8741(m, I, z, 1)
	a = m.M
as:
	Z = h - n
	bp = base.I64_extend_i32_u(Z)
	bq = bp & 63
	if bq == 0 {
		goto at
	}
	bd = base.I32_wrap_i64(bq)
au:
	be = Z - bd
	Fn8741(m, I, bc, int32(uint32(be)>>6))
	a = m.M
	bf = be & -64
	bg = Z - bf
	if bg == 0 {
		goto av
	}
	base.MemoryCopy(m, z, bc+bf, bg)
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ad = ac + bp
	goto q
ao:
	a8 = 64
	goto ap
at:
	bd = 64
	goto au
}
func Fn6695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, e, br, L, j, ae, A, B, af, r, ag, ah, ai, aj, bs, bt int32
	var k, ak, al, am, bu, an, s, N, bv, ao, ap, C, aq, ar, D, as int32
	var at, au, E, bw, bx, by, bz, bA, av, bB, aw, bC, bD, ax, bE, bF int32
	var bG, bH, O, P, F, ay, bI, bJ, bK, az, g, aA, Q, aB, aC, bL int32
	var bM, aD, aE, d, aF, bN, aG, aH, R, G, bO, aI, aJ, aK, aL, aM int32
	var bP, aN, bQ, S, l, t, b, aO, aP, bR, bS, h, T, c, u, i int32
	var aQ, aR, aS, v, n, aT, bT, U, V, aU, aV, aW, aX, w, H, aY int32
	var W, aZ, a0, a1, a2, x, a3, a4, a5, y, o, a6, bU, X, Y, a7 int32
	var a8, a9, ba, z, I, bb, Z, bc, bd, be, bf, bV, bW, f int32
	var p, J, bg, bh, bi, aa, bj, bk, ab, q, K, bl, bm, bn, ac, bo int64
	var bp, ad int64
	_ = bJ
	bq = m.G0
	e = bq - 64
	m.G0 = e
	if l3 == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	L = br + l2
c:
	j = 0
	ae = Fn4625(m, l1, l2, j, l3, 19871660, j, 1, j, j, e+8)
	a = m.M
	if ae == j {
		f = j
		goto a
	}
	A = ae
	B = L
s:
	if B != 0 {
		goto t
	}
	af = 1
	O = af
	P = af
d:
	if O == 0 {
		goto e
	}
	if P == 0 {
		goto e
	}
	F = 1
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ay == 19619052 {
		goto f
	}
	bI = Fn2866(m, ay, 19619052)
	a = m.M
	if bI != 0 {
		goto f
	}
	bJ = Fn4492(m)
	a = m.M
	az = 0
v:
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 0
	Q = *(*int32)(unsafe.Add(a, uint32(g+84)))
	aB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Q&4 == aA {
		aE = aB
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+444)))
	bL = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = bL + bM
	aE = aB + aD<<2 + (aD+3)&-4 + 4
w:
	d = Fn4589(m, aE, (int32(uint32(Q)>>14)&1+base.B2i32(Q&24 != aA))<<3)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = g
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
x:
	Fn2386(m, d)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if bN&4 == 0 {
		goto g
	}
	Fn2054(m, d, g)
	a = m.M
g:
	if d != 0 {
		goto y
	}
	aG = 0
	if F != 0 {
		f = aG
		goto a
	}
	Fn519(m, e+20)
	a = m.M
	f = aG
a:
	m.G0 = e + 64
	return f
r:
	if l1 == 0 {
		L = l2
		goto c
	}
	if 2 <= uint32(l2) {
		L = l2
		goto c
	}
	A = l1
	B = l2
	goto s
e:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bW, 16991108)
	a = m.M
	f = bV
	goto a
t:
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	if r == 0 {
		ah = B
		goto h
	}
	ag = B + -1
	if ag != 0 {
		ah = ag
		goto h
	}
	k = 0
i:
	if r == 0 {
		goto j
	}
	if k != 0 {
		goto j
	}
	E = r
z:
	bw = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+87))))
	if bx&16 == 0 {
		goto A
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bz, 16880272)
	a = m.M
	f = by
	goto a
h:
	ai = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ai == 0 {
		goto B
	}
	aj = 0
	bs = Fn2345(m, ai)
	a = m.M
	if bs < aj {
		f = aj
		goto a
	}
	if ah == 1 {
		k = 0
		goto i
	}
B:
	bt = *(*int32)(unsafe.Add(a, uint32(A+8)))
	k = bt
	goto i
j:
	ak = 0
	al = base.B2i32(k == ak)
	am = base.B2i32(r == ak)
	if r != 0 {
		O = am
		P = al
		goto d
	}
	if k == 0 {
		O = am
		P = al
		goto d
	}
	bu = 0
	an = *(*int32)(unsafe.Add(a, _consts[185]))
	s = Fn3310(m, 16931737)
	a = m.M
	if s != 0 {
		goto C
	}
	au = -1
D:
	if au < 0 {
		f = bu
		goto a
	}
	E = k
	goto z
C:
	N = 0
	bv = *(*int32)(unsafe.Add(a, _consts[50]))
	if an != 0 {
		goto E
	}
	ao = bv
F:
	ap = 0
	C = Fn3700(m, s, ao, 1, ap, ap)
	a = m.M
	if C != 0 {
		goto G
	}
	D = -1
b:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto k
	}
	Fn2323(m, s)
	a = m.M
k:
	au = D
	goto D
G:
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		D = N
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		D = N
		goto b
	}
	Fn2323(m, C)
	a = m.M
	D = N
	goto b
E:
	ao = an
	goto F
A:
	bA = *(*int32)(unsafe.Add(a, uint32(E+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bA+80)))
	if av != 0 {
		goto H
	}
	aw = 0
I:
	if aw == 0 {
		bC = 0
		bD = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bD, 16928316)
		a = m.M
		f = bC
		goto a
	}
	ax = 0
	bE = Fn524(m, E, e+20, ax)
	a = m.M
	if bE == -1 {
		f = ax
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 2 <= bF {
		goto J
	}
	F = 0
	goto u
H:
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = base.B2i32(bB != 0)
	goto I
J:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, bH, 16863129)
	a = m.M
	Fn519(m, e+20)
	a = m.M
	f = bG
	goto a
y:
	aH = d + 12
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	*(*uint8)(unsafe.Add(a, uint32(d+8))) = uint8(R)
	G = d + -8
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if bO == R {
		goto K
	}
	Fn2318(m, d, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	az = bK
	goto v
L:
	S = Fn9582(m, 64, 1)
	a = m.M
	if S == 0 {
		goto l
	}
	l = Fn9582(m, 5, 4)
	a = m.M
	if l == 0 {
		goto m
	}
	t = Fn9577(m, 16)
	a = m.M
	if t == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int64)(unsafe.Add(a, uint32(l))) = -1167088121787636991
	*(*int32)(unsafe.Add(a, uint32(l+16))) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(l+8))) = 1167088121787636990
	b = t
N:
	*(*int32)(unsafe.Add(a, uint32(aH))) = b
	if b != 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	if F != 0 {
		goto P
	}
	Fn519(m, e+20)
	a = m.M
P:
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = Fn1228(m, bR)
	a = m.M
	f = bS
	goto a
K:
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+3836)))
	aK = aJ + 4
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	aM = d + -4
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL | bP&3
	aN = aI + 3824
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	goto L
l:
	b = 0
	goto N
m:
	Fn9580(m, S)
	a = m.M
	goto l
M:
	Fn9580(m, l)
	a = m.M
	goto m
O:
	if F != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if h < 2049 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, T)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	J = base.I64_extend_i32_u(i)
	if uint64(2305843009213693951-p) < uint64(J) {
		goto R
	}
	aQ = 64
	bg = p & 63
	bh = 0
	aR = base.B2i32(bg == bh)
	aS = base.B2i32(p != bh) & aR
	if aS != 0 {
		goto S
	}
	v = base.I32_wrap_i64(bg)
T:
	n = aQ - v
	if uint32(n) < uint32(i) {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto V
	}
	base.MemoryCopy(m, aT+v, u, i)
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	ab = p + J
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
R:
	if T != 0 {
		goto W
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn519(m, e+20)
	a = m.M
	f = d
	goto a
Q:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	K = base.I64_extend_i32_u(h)
	if uint64(2305843009213693951-q) < uint64(K) {
		goto X
	}
	a3 = 64
	bl = q & 63
	bm = 0
	a4 = base.B2i32(bl == bm)
	a5 = base.B2i32(q != bm) & a4
	if a5 != 0 {
		goto Y
	}
	y = base.I32_wrap_i64(bl)
Z:
	o = a3 - y
	if uint32(o) < uint32(h) {
		goto aa
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto ab
	}
	base.MemoryCopy(m, a6+y, x, h)
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	ad = q + K
q:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
X:
	goto p
U:
	if v != 0 {
		goto ac
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR^aS != 0 {
		goto ad
	}
	Fn8751(m, V, U, 1)
	a = m.M
ad:
	bi = J & 63
	if bi == 0 {
		goto ae
	}
	aU = base.I32_wrap_i64(bi)
af:
	aV = i - aU
	Fn8751(m, V, u, int32(uint32(aV)>>6))
	a = m.M
	aW = aV & -64
	aX = i - aW
	if aX == 0 {
		goto ag
	}
	base.MemoryCopy(m, U, u+aW, aX)
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	ab = p + J
	goto o
S:
	v = aQ
	goto T
ac:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto ah
	}
	base.MemoryCopy(m, w+v, u, n)
ah:
	aa = p + base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aY = u + n
	if aa == 0 {
		goto ai
	}
	Fn8751(m, H, w, 1)
	a = m.M
ai:
	W = i - n
	bj = base.I64_extend_i32_u(W)
	bk = bj & 63
	if bk == 0 {
		goto aj
	}
	aZ = base.I32_wrap_i64(bk)
ak:
	a0 = W - aZ
	Fn8751(m, H, aY, int32(uint32(a0)>>6))
	a = m.M
	a1 = a0 & -64
	a2 = W - a1
	if a2 == 0 {
		goto al
	}
	base.MemoryCopy(m, w, aY+a1, a2)
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ab = aa + bj
	goto o
ae:
	aU = 64
	goto af
aj:
	aZ = 64
	goto ak
W:
	Fn5299(m, T)
	a = m.M
	goto p
aa:
	if y != 0 {
		goto am
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if a4^a5 != 0 {
		goto an
	}
	Fn8751(m, Y, X, 1)
	a = m.M
an:
	bn = K & 63
	if bn == 0 {
		goto ao
	}
	a7 = base.I32_wrap_i64(bn)
ap:
	a8 = h - a7
	Fn8751(m, Y, x, int32(uint32(a8)>>6))
	a = m.M
	a9 = a8 & -64
	ba = h - a9
	if ba == 0 {
		goto aq
	}
	base.MemoryCopy(m, X, x+a9, ba)
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	ad = q + K
	goto q
Y:
	y = a3
	goto Z
am:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto ar
	}
	base.MemoryCopy(m, z+y, x, o)
ar:
	ac = q + base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	bb = x + o
	if ac == 0 {
		goto as
	}
	Fn8751(m, I, z, 1)
	a = m.M
as:
	Z = h - o
	bo = base.I64_extend_i32_u(Z)
	bp = bo & 63
	if bp == 0 {
		goto at
	}
	bc = base.I32_wrap_i64(bp)
au:
	bd = Z - bc
	Fn8751(m, I, bb, int32(uint32(bd)>>6))
	a = m.M
	be = bd & -64
	bf = Z - be
	if bf == 0 {
		goto av
	}
	base.MemoryCopy(m, z, bb+be, bf)
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ad = ac + bo
	goto q
ao:
	a7 = 64
	goto ap
at:
	bc = 64
	goto au
}
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = Fn4625(m, l1, l2, g, l3, 19872172, g, 1, g, g, c+8)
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
	b = Fn4589(m, ab, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != X))<<3)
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
	Fn2386(m, b)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aJ&4 == 0 {
		goto f
	}
	Fn2054(m, b, e)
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
	Fn519(m, c+20)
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
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aW, 16991108)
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
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ax, 16880272)
	a = m.M
	d = aw
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if F == 0 {
		goto x
	}
	G = 0
	aq = Fn2345(m, F)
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
	K = *(*int32)(unsafe.Add(a, _consts[185]))
	j = Fn3310(m, 16931737)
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
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	if K != 0 {
		goto A
	}
	L = at
B:
	N = 0
	o = Fn3700(m, j, L, 1, N, N)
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
	Fn2323(m, j)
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
	Fn2323(m, o)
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
		aB = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aB, 16928316)
		a = m.M
		d = aA
		goto a
	}
	V = 0
	aC = Fn524(m, q, c+20, V)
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
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aF, 16863129)
	a = m.M
	Fn519(m, c+20)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	z = Fn9582(m, 64, 1)
	a = m.M
	if z == 0 {
		goto k
	}
	f = Fn9582(m, 8, 4)
	a = m.M
	if f == 0 {
		goto l
	}
	k = Fn9577(m, 16)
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
	Fn2323(m, b)
	a = m.M
m:
	if r != 0 {
		goto L
	}
	Fn519(m, c+20)
	a = m.M
L:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = Fn1228(m, aN)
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
	Fn9580(m, z)
	a = m.M
	goto k
I:
	Fn9580(m, f)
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
	Fn5281(m, A)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = Fn8780(m, aP, aQ, aR)
	a = m.M
	if A != 0 {
		goto N
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn519(m, c+20)
	a = m.M
	d = b
	goto a
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = Fn8780(m, t, aT, an)
	a = m.M
	goto n
N:
	Fn5299(m, A)
	a = m.M
	goto n
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, c, ao, u, g, B, l, n, C, i, D, E, F, G, ap, aq int32
	var h, H, I, J, ar, K, j, v, as, L, N, o, O, P, p, Q int32
	var R, S, q, at, au, av, aw, ax, T, ay, U, az, aA, V, aB, aC int32
	var aD, aE, w, x, r, aF, e, W, y, X, Y, aG, aH, Z, aa, b int32
	var ab, aI, ac, ad, s, aJ, ae, af, ag, ah, ai, aK, aj, aL, z, f int32
	var k, t, ak, al, aM, aN, am, A, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var d int32
	_, _ = aR, aT
	an = m.G0
	c = an - 64
	m.G0 = c
	if l3 == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	u = ao + l2
c:
	g = 0
	B = Fn4625(m, l1, l2, g, l3, 19872252, g, 1, g, g, c+8)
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
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	W = 0
	y = *(*int32)(unsafe.Add(a, uint32(e+84)))
	X = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if y&4 == W {
		aa = X
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = aG + aH
	aa = X + Z<<2 + (Z+3)&-4 + 4
s:
	b = Fn4589(m, aa, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != W))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
t:
	Fn2386(m, b)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aI&4 == 0 {
		goto f
	}
	Fn2054(m, b, e)
	a = m.M
f:
	if b != 0 {
		goto u
	}
	ac = 0
	if r != 0 {
		d = ac
		goto a
	}
	Fn519(m, c+20)
	a = m.M
	d = ac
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
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aV, 16991108)
	a = m.M
	d = aU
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
	at = *(*int32)(unsafe.Add(a, uint32(q+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == 0 {
		goto w
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aw, 16880272)
	a = m.M
	d = av
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if F == 0 {
		goto x
	}
	G = 0
	ap = Fn2345(m, F)
	a = m.M
	if ap < G {
		d = G
		goto a
	}
	if E == 1 {
		h = 0
		goto h
	}
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l+8)))
	h = aq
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
	ar = 0
	K = *(*int32)(unsafe.Add(a, _consts[185]))
	j = Fn3310(m, 16931737)
	a = m.M
	if j != 0 {
		goto y
	}
	S = -1
z:
	if S < 0 {
		d = ar
		goto a
	}
	q = h
	goto v
y:
	v = 0
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	if K != 0 {
		goto A
	}
	L = as
B:
	N = 0
	o = Fn3700(m, j, L, 1, N, N)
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
	Fn2323(m, j)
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
	Fn2323(m, o)
	a = m.M
	p = v
	goto b
A:
	L = K
	goto B
w:
	ax = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(ax+80)))
	if T != 0 {
		goto D
	}
	U = 0
E:
	if U == 0 {
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aA, 16928316)
		a = m.M
		d = az
		goto a
	}
	V = 0
	aB = Fn524(m, q, c+20, V)
	a = m.M
	if aB == -1 {
		d = V
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 2 <= aC {
		goto F
	}
	r = 0
	goto r
D:
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	U = base.B2i32(ay != 0)
	goto E
F:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4467(m, aE, 16863129)
	a = m.M
	Fn519(m, c+20)
	a = m.M
	d = aD
	goto a
u:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(ad)
	s = b + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aJ == ad {
		goto G
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	z = Fn9582(m, 64, 1)
	a = m.M
	if z == 0 {
		goto k
	}
	f = Fn9582(m, 8, 4)
	a = m.M
	if f == 0 {
		goto l
	}
	k = Fn9577(m, 16)
	a = m.M
	if k == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int64)(unsafe.Add(a, uint32(f))) = 3926247204440088280
	*(*int64)(unsafe.Add(a, uint32(f+24))) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(f+8))) = -644479594506691305
	t = k
J:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 28
	*(*int32)(unsafe.Add(a, uint32(b+16))) = t
	if t != 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	if r != 0 {
		goto L
	}
	Fn519(m, c+20)
	a = m.M
L:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = Fn1228(m, aM)
	a = m.M
	d = aN
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	ai = b + -4
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aK&3
	aj = ae + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = s
	goto H
k:
	t = 0
	goto J
l:
	Fn9580(m, z)
	a = m.M
	goto k
I:
	Fn9580(m, f)
	a = m.M
	goto l
K:
	if r != 0 {
		d = b
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if am < 2049 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, A)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = Fn8780(m, aO, aP, aQ)
	a = m.M
	if A != 0 {
		goto N
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn519(m, c+20)
	a = m.M
	d = b
	goto a
M:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = Fn8780(m, t, aS, am)
	a = m.M
	goto n
N:
	Fn5299(m, A)
	a = m.M
	goto n
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	if G == 0 {
		goto e
	}
	p = b & 255
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[187]))))
	if uint32(p) < uint32(H) {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[188]))))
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
	f = 17694264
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
	D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	if D == 0 {
		e = d
		goto a
	}
	n = b & 255
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[190]))))
	if uint32(n) < uint32(E) {
		e = d
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[191]))))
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
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, Q, b, R, s, S, T, f, t, u, g, d, U, V, W, X int32
	var j, Y, Z, aa, o, v, ab, w, ac, x, y, e, ad, z, ae, A int32
	var af, ag, B, C, D, ah, ai, k, aj, ak, al, am, h, an, E, F int32
	var G, ao, ap, aq, ar, i, as, H, at, au, I, av, J, aw, ax, ay int32
	var az, aA, aB, K, p, aC, aD, q, c, aE, l, L, N, n, O, P int32
	var aF, aG, aH, aI, aJ, aK, aL int64
	_, _, _ = ah, au, ay
	r = 0
	Q = m.G0
	b = Q - 160
	m.G0 = b
	if l3 == r {
		s = r
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = R
j:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	aF = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l1 == S {
		goto f
	}
	if l2 != 2 {
		goto f
	}
	if l3 == 0 {
		g = l1
		goto k
	}
f:
	f = 0
	t = 2
	u = Fn4625(m, l1, l2, f, l3, 19891696, t, t, f, f, b+128)
	a = m.M
	if u == f {
		c = f
		goto a
	}
	g = u
k:
	d = 0
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = Fn7433(m, U, b+64)
	a = m.M
	if V == d {
		c = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	X = m.G0
	j = X - 16
	m.G0 = j
	Y = Fn1789(m, W, j+12)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Z == 0 {
		o = Y
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aa, 16788227)
	a = m.M
	o = -1
l:
	m.G0 = j + 16
	if o != -1 {
		goto m
	}
	v = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if w == v {
		x = v
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = ac
n:
	if x != 0 {
		c = d
		goto a
	}
m:
	y = l2 + s + -2
	if y == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if e == 0 {
		goto g
	}
	if e == 19619644 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = *(*int32)(unsafe.Add(a, uint32(ad+48)))
	if z != 0 {
		goto o
	}
	A = 0
p:
	if A != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	C = Fn9547(m, B, 46)
	a = m.M
	if C != 0 {
		goto r
	}
	D = B
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	ah = Fn4454(m, af, 16826114, b+32)
	a = m.M
	c = d
a:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2582(m, aE)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto e
	}
	Fn2323(m, n)
	a = m.M
e:
	m.G0 = b + 160
	return c
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = 0
	aB = m.G0
	K = 16
	p = aB - K
	m.G0 = p
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	aD = Fn5582(m, aC, 16919835, 16873676, b)
	a = m.M
	m.G0 = p + K
	if aD < 0 {
		c = aA
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, q)
	a = m.M
	if q != 0 {
		goto t
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = 0
	av = *(*int32)(unsafe.Add(a, uint32(g+12)))
	J = Fn2345(m, av)
	a = m.M
	if J < I {
		c = I
		goto a
	}
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16919838
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17032206
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16813166
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[119]))
	ay = Fn4454(m, ax, 16866767, b+16)
	a = m.M
	c = aw
	goto a
h:
	if y == 1 {
		goto c
	}
	goto g
q:
	ai = m.G0
	k = ai - 16
	m.G0 = k
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aj != 19571784 {
		goto u
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[50]))
	am = Fn3702(m, al, 16836346, 1)
	a = m.M
	if am != 0 {
		i = ak
		goto b
	}
u:
	h = Fn509(m, e)
	a = m.M
	if h != 0 {
		goto v
	}
	i = 0
b:
	m.G0 = k + 16
	if i == 0 {
		c = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if as == -2 {
		goto h
	}
	H = 17038680
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16923350
	at = *(*int32)(unsafe.Add(a, _consts[119]))
	au = Fn4454(m, at, 16866767, b+48)
	a = m.M
	c = d
	goto a
o:
	ae = *(*int32)(unsafe.Add(a, uint32(z+132)))
	A = base.B2i32(ae != 0)
	goto p
r:
	D = C + 1
	goto s
v:
	an = Fn1789(m, h, k+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if !(G < 1) {
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ap, 16866506)
		a = m.M
		i = ao
		goto b
	}
	if !(-1 < G) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ar, 16866737)
		a = m.M
		i = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+156))) = an
	i = 1
	goto b
w:
	c = 19619644
	goto a
t:
	Fn5299(m, q)
	a = m.M
	goto w
}
func Fn7823(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, d, E, g, F, au, h, av, k, aw, G, H, l, I, J, ax int32
	var n, ay, K, az, aA, aB, aC, o, p, L, q, N, f, aD, b, O int32
	var P, Q, aE, aF, R, S, T, U, r, V, s, W, X, aG, aH, aI int32
	var t, Y, i, u, Z, aJ, aK, aa, ab, ac, ad, aL, ae, af, ag, ah int32
	var aM, aN, v, ai, aO, w, aP, aQ, e, x, j, y, z, aj, ak, al int32
	var A, am, aR, an, B, C, ao, aS, ap, aT, aU, aV, aq, aW, aX, ar int32
	var as, D, c int32
	_, _, _ = aC, aF, aX
	at = m.G0
	d = at - 32
	m.G0 = d
	E = l0 + 4
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 19902644
	au = m.G0
	h = au - 16
	m.G0 = h
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if av&2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+448)))
	if k == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if aw == F {
		o = k
		goto e
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(g+172)))
	H = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if H < 2 {
		goto d
	}
	l = G + 20
	I = H + -1
k:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J+85))))
	if ax&2 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(J+448)))
	if n == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ay == F {
		o = n
		goto e
	}
f:
	K = I + -1
	if K != 0 {
		l = l + 4
		I = K
		goto k
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	aC = Fn4454(m, aB, 16899538, h)
	a = m.M
	o = aA
e:
	m.G0 = h + 16
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	L = *(*int32)(unsafe.Add(a, uint32(o+12)))
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	if p != q {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = 0
	aD = *(*int32)(unsafe.Add(a, uint32(q+152)))
	b = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, q, f)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	O = b + 36
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto m
	}
	Q = Fn2579(m, 264)
	a = m.M
	if Q != 0 {
		r = Q
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = Fn1228(m, aE)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		c = f
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U == 0 {
		D = b
		goto b
	}
	c = f
a:
	m.G0 = d + 32
	return c
h:
	c = 0
	goto a
b:
	Fn2323(m, D)
	a = m.M
	goto h
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if -1 < ah {
		goto o
	}
	aM = Fn903(m, p, l0)
	a = m.M
	e = aM
p:
	if e == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	if x != j {
		goto q
	}
	c = e
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	V = b + 20
	*(*int64)(unsafe.Add(a, uint32(V))) = 133143986208
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s
	*(*int32)(unsafe.Add(a, uint32(b+104))) = s
	*(*int32)(unsafe.Add(a, uint32(b+36))) = s
	W = 32
	X = b + W
	aG = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	if 1 <= N {
		goto r
	}
	c = b
	goto a
m:
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b+R<<2+40)))
	if S != 0 {
		r = S
		goto g
	}
	goto n
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int64)(unsafe.Add(a, uint32(V))) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = aH
	Y = N
	i = aI
s:
	u = *(*int32)(unsafe.Add(a, uint32(i+t<<2+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Z + 1
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = Fn7834(m, b, u, aJ)
	a = m.M
	if -1 < aK {
		goto u
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		c = aa
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac == 0 {
		D = b
		goto b
	}
	c = aa
	goto a
v:
	c = b
	goto a
u:
	ad = t + 1
	if ad != 64 {
		ae = ad
		af = i
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+260)))
	ae = 0
	af = aL
w:
	ag = Y + -1
	if ag != 0 {
		t = ae
		Y = ag
		i = af
		goto s
	}
	goto v
o:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	v = 16
	ai = d + v
	aO = m.G0
	w = aO - v
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = Fn910(m, aP, p, 16866109, ai)
	a = m.M
	m.G0 = w + v
	e = aQ
	goto p
q:
	y = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if y != 0 {
		goto x
	}
	z = x
y:
	if z != j {
		goto z
	}
	C = 1
i:
	if C != 0 {
		c = e
		goto a
	}
	ao = 4
	aS = *(*int32)(unsafe.Add(a, uint32(e+ao)))
	ap = 12
	aT = *(*int32)(unsafe.Add(a, uint32(aS+ap)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+ap)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT
	aq = 0
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = Fn4454(m, aW, 16825779, d)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		c = aq
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		c = aq
		goto a
	}
	D = e
	goto b
c:
	C = B
	goto i
x:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if al < 1 {
		B = ak
		goto c
	}
	A = y + 16
	am = al
A:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR == j {
		goto B
	}
	an = am + -1
	if an == 0 {
		B = ak
		goto c
	}
	A = A + 4
	am = an
	goto A
C:
	B = base.B2i32(j == 19638760)
	goto c
z:
	aj = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if aj != 0 {
		z = aj
		goto y
	}
	goto C
B:
	C = 1
	goto i
}
func Fn7977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bS, U, al, bT, bU, o, bV, bW, bX, aG, bY, bZ, b0, b1, V, b2 int32
	var aH, aI, aJ, aK, b3, am, an, aL, b4, W, aM, aN, b5, aO, X, ao int32
	var b6, aP, b7, aQ, Y, u, aR, Z, aa, b8, b9, aS, r, aT, aU, aV int32
	var aW, ap, aX, ca, aY, cb, b, ab, aq, ar, cc, aZ, a0, a1, ac, v int32
	var a2, k, cd, B, C, a3, ce, D, a4, a5, E, cf, F, a6, a7, G int32
	var cg, H, a8, a9, I, ch, ba, p, g, h, ci, ad, as, cj, bb, bc int32
	var bd, at, au, ae, w, x, af, be, ck, bf, av, bg, e, cl, cm, cn int32
	var co, cp, s, bh, cq, bi, J, aw, c, cr, cs, bj, ct, bk, ax, cu int32
	var cv, ay, bl, bm, bn, bo, bp, cw, cx, cy, cz, bq, br, ag, y, l int32
	var cA, K, L, bs, cB, N, bt, bu, O, cC, P, bv, bw, Q, cD, R int32
	var bx, by, S, cE, bz, q, i, j, cF, ah, az, cG, bA, bB, bC, aA int32
	var aB, ai, z, A, aj, bD, cH, bE, aC, bF, f, cI, cJ, cK, cL, cM int32
	var t, bG, cN, bH, T, aD, d, cO, cP, bI, cQ, bJ, aE, cR, cS, aF int32
	var bK, bL, bM, bN, ak, bO, bP, bQ, bR, n int32
	_ = cz
	bS = m.G0
	U = bS - 16
	m.G0 = U
	if uint32(l2) < 2 {
		goto C
	}
	al = 0
	bT = Fn4626(m, 16819588, l2, al, 1)
	a = m.M
	if bT == al {
		n = al
		goto a
	}
C:
	if 1 <= l2 {
		goto D
	}
	o = 19619644
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bV != 0 {
		goto F
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bX, 16996673)
	a = m.M
	n = bW
a:
	m.G0 = U + 16
	return n
D:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = bU
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if bY&1 == 0 {
		goto G
	}
	if o != 0 {
		goto H
	}
	Fn4503(m, 16937622, 714)
	a = m.M
p:
	aO = -1
I:
	X = aO
q:
	if X != -1 {
		Y = X
		goto j
	}
	ao = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(b6+88)))
	if aP == ao {
		aQ = ao
		goto J
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = b7
J:
	if aQ == 0 {
		Y = -1
		goto j
	}
	n = ao
	goto a
e:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bQ {
		n = u
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	if bR != 0 {
		n = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	n = u
	goto a
r:
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP
	if bP != 0 {
		goto e
	}
	Fn2323(m, ak)
	a = m.M
	goto e
b:
	n = b
	goto a
K:
	bq = l0 + 12
	br = aq
	ag = ab
	y = aZ
L:
	l = br - ag
	if l == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	K = cA + ag
	L = K + 16
	bs = 0
	if L&3 == bs {
		goto s
	}
	if l == 0 {
		goto s
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cB != 10 {
		goto M
	}
	z = L
	A = l
f:
	aj = z
	bD = A
N:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cH != 10 {
		goto O
	}
	aC = aj
P:
	if aC == 0 {
		f = l
		goto Q
	}
	bF = aC - L + 1
	if bF == 0 {
		goto b
	}
	f = bF
Q:
	*(*int32)(unsafe.Add(a, uint32(bq))) = f + ag
	if -1 < f {
		goto R
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cJ, 16883995)
	a = m.M
	d = cI
g:
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+84)))
	if cP&33554432 == 0 {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
S:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bJ = b + 8
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cQ <= aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aE + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cR+aE<<2))) = d
	aF = 0
u:
	if aF == -1 {
		ak = d
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto v
	}
	Fn2323(m, d)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(bq)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bM < bN {
		br = bN
		ag = bM
		y = y + f
		goto L
	}
	goto b
U:
	cw = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[7]))
	cz = Fn4454(m, cy, 17026460, U)
	a = m.M
	n = cx
	goto a
j:
	u = 0
	aR = 0
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47])))
	if aa == aR {
		goto V
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47]))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48]))) = b9 + -1
	Fn2386(m, aa)
	a = m.M
	r = aa
W:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+3836)))
	aV = aU + 4
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ap = r + -8
	*(*int32)(unsafe.Add(a, uint32(aW))) = ap
	aX = r + -4
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW | ca&3
	*(*int32)(unsafe.Add(a, uint32(r+16))) = u
	*(*int32)(unsafe.Add(a, uint32(r+8))) = u
	aY = aT + 3824
	cb = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV))) = ap
	b = r
X:
	if b == 0 {
		n = u
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aq <= ab {
		goto b
	}
	ar = l0 + 8
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	aZ = cc + ab + 16
	if Y < 1 {
		goto K
	}
	a0 = l0 + 12
	a1 = aq
	ac = ab
	v = aZ
	a2 = 0
Y:
	k = a1 - ac
	if k == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = cd + ac
	C = B + 16
	a3 = 0
	if C&3 == a3 {
		goto w
	}
	if k == 0 {
		goto w
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ce != 10 {
		goto Z
	}
	w = C
	x = k
h:
	af = w
	be = x
aa:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ck != 10 {
		goto ab
	}
	av = af
ac:
	if av == 0 {
		e = k
		goto ad
	}
	bg = av - C + 1
	if bg == 0 {
		goto b
	}
	e = bg
ad:
	*(*int32)(unsafe.Add(a, uint32(a0))) = e + ac
	if -1 < e {
		goto ae
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cm, 16883995)
	a = m.M
	c = cl
i:
	if c == 0 {
		goto e
	}
	if c == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+84)))
	if cs&33554432 == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
af:
	ct = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bk = b + 8
	ax = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ct <= ax {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ax + 1
	cu = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cu+ax<<2))) = c
	ay = 0
y:
	if ay == -1 {
		ak = c
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto z
	}
	Fn2323(m, c)
	a = m.M
z:
	bn = e + a2
	if Y <= bn {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(a0)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bo < bp {
		a1 = bp
		ac = bo
		v = v + e
		a2 = bn
		goto Y
	}
	goto b
G:
	if o != 19619644 {
		goto U
	}
	Y = -1
	goto j
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&1 == 0 {
		b1 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, b1, 16928100)
		a = m.M
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if !(15 < uint32(V)) {
		b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
		X = b2 * (1 - V&3)
		goto q
	}
	aH = 3
	aI = int32(uint32(V) >> (uint(aH) % 32))
	aJ = V & aH
	aK = aI<<2 + o
	b3 = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	am = b3
	an = aK + 4
	aL = aI + -1
ah:
	if 3 < uint32(am) {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	W = b4 | am<<30
	aM = aL + -1
	if 0 < aM {
		am = W
		an = an + -4
		aL = aM
		goto ah
	}
	if W < 0 {
		goto ai
	}
	X = W * (1 - aJ)
	goto q
k:
	b5 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, b5, 16800745)
	a = m.M
	goto p
ai:
	if uint32(aJ) < 2 {
		goto k
	}
	aN = -2147483648
	if W == aN {
		aO = aN
		goto I
	}
	goto k
aj:
	b = aR
	goto X
V:
	aS = Fn4588(m, 19608672)
	a = m.M
	if aS == 0 {
		goto aj
	}
	r = aS
	goto W
l:
	av = 0
	goto ac
c:
	if p == 0 {
		goto l
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ci == 10 {
		au = g
		ae = h
		goto A
	}
	if uint32(h) < 4 {
		au = g
		ae = h
		goto A
	}
	ad = g
	as = h
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	bb = cj ^ 168430090
	bc = -2139062144
	if (16843008-bb|bb)&bc != bc {
		w = ad
		x = as
		goto h
	}
	bd = ad + 4
	at = as + -4
	if 3 < uint32(at) {
		ad = bd
		as = at
		goto ak
	}
	au = bd
	ae = at
A:
	if ae == 0 {
		goto l
	}
	w = au
	x = ae
	goto h
w:
	p = base.B2i32(k != a3)
	g = C
	h = k
	goto c
Z:
	D = k + -1
	a4 = 0
	a5 = base.B2i32(D != a4)
	E = B + 17
	if E&3 == a4 {
		p = a5
		g = E
		h = D
		goto c
	}
	if D == 0 {
		p = a5
		g = E
		h = D
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cf == 10 {
		w = E
		x = D
		goto h
	}
	F = k + -2
	a6 = 0
	a7 = base.B2i32(F != a6)
	G = B + 18
	if G&3 == a6 {
		p = a7
		g = G
		h = F
		goto c
	}
	if F == 0 {
		p = a7
		g = G
		h = F
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cg == 10 {
		w = G
		x = F
		goto h
	}
	H = k + -3
	a8 = 0
	a9 = base.B2i32(H != a8)
	I = B + 19
	if I&3 == a8 {
		p = a9
		g = I
		h = H
		goto c
	}
	if H == 0 {
		p = a9
		g = I
		h = H
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ch == 10 {
		w = I
		x = H
		goto h
	}
	ba = k + -4
	p = base.B2i32(ba != 0)
	g = B + 20
	h = ba
	goto c
ab:
	bf = be + -1
	if bf != 0 {
		af = af + 1
		be = bf
		goto aa
	}
	goto l
ae:
	if v == 0 {
		goto al
	}
	if e == 1 {
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		c = cn*24 + 19690980
		goto i
	}
al:
	if e == 0 {
		c = 19690960
		goto i
	}
	if !(uint32(e) < 2147483631) {
		co = 0
		cp = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, cp, 16905618)
		a = m.M
		c = co
		goto i
	}
	s = Fn2589(m, e+17)
	a = m.M
	if s == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19575216
	bh = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < bh {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bh + 1
an:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+8))) = e
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(s+e+16))) = uint8(cq)
	J = s
ao:
	if v == 0 {
		aw = J
		goto m
	}
	if e == 0 {
		aw = J
		goto m
	}
	base.MemoryCopy(m, J+16, v, e)
	c = J
	goto i
m:
	c = aw
	goto i
am:
	bi = Fn4493(m)
	a = m.M
	if bi != 0 {
		J = bi
		goto ao
	}
	aw = 0
	goto m
x:
	Fn4503(m, 16937432, 569)
	a = m.M
	ay = -1
	goto y
ag:
	cv = Fn1700(m, b, c)
	a = m.M
	ay = cv
	goto y
n:
	aC = 0
	goto P
d:
	if q == 0 {
		goto n
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cF == 10 {
		aB = i
		ai = j
		goto B
	}
	if uint32(j) < 4 {
		aB = i
		ai = j
		goto B
	}
	ah = i
	az = j
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	bA = cG ^ 168430090
	bB = -2139062144
	if (16843008-bA|bA)&bB != bB {
		z = ah
		A = az
		goto f
	}
	bC = ah + 4
	aA = az + -4
	if 3 < uint32(aA) {
		ah = bC
		az = aA
		goto ap
	}
	aB = bC
	ai = aA
B:
	if ai == 0 {
		goto n
	}
	z = aB
	A = ai
	goto f
s:
	q = base.B2i32(l != bs)
	i = L
	j = l
	goto d
M:
	N = l + -1
	bt = 0
	bu = base.B2i32(N != bt)
	O = K + 17
	if O&3 == bt {
		q = bu
		i = O
		j = N
		goto d
	}
	if N == 0 {
		q = bu
		i = O
		j = N
		goto d
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cC == 10 {
		z = O
		A = N
		goto f
	}
	P = l + -2
	bv = 0
	bw = base.B2i32(P != bv)
	Q = K + 18
	if Q&3 == bv {
		q = bw
		i = Q
		j = P
		goto d
	}
	if P == 0 {
		q = bw
		i = Q
		j = P
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cD == 10 {
		z = Q
		A = P
		goto f
	}
	R = l + -3
	bx = 0
	by = base.B2i32(R != bx)
	S = K + 19
	if S&3 == bx {
		q = by
		i = S
		j = R
		goto d
	}
	if R == 0 {
		q = by
		i = S
		j = R
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cE == 10 {
		z = S
		A = R
		goto f
	}
	bz = l + -4
	q = base.B2i32(bz != 0)
	i = K + 20
	j = bz
	goto d
O:
	bE = bD + -1
	if bE != 0 {
		aj = aj + 1
		bD = bE
		goto N
	}
	goto n
R:
	if y == 0 {
		goto aq
	}
	if f == 1 {
		cK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		d = cK*24 + 19690980
		goto g
	}
aq:
	if f == 0 {
		d = 19690960
		goto g
	}
	if !(uint32(f) < 2147483631) {
		cL = 0
		cM = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, cM, 16905618)
		a = m.M
		d = cL
		goto g
	}
	t = Fn2589(m, f+17)
	a = m.M
	if t == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 19575216
	bG = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < bG {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bG + 1
as:
	Fn2386(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = f
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(t+f+16))) = uint8(cN)
	T = t
at:
	if y == 0 {
		aD = T
		goto o
	}
	if f == 0 {
		aD = T
		goto o
	}
	base.MemoryCopy(m, T+16, y, f)
	d = T
	goto g
o:
	d = aD
	goto g
ar:
	bH = Fn4493(m)
	a = m.M
	if bH != 0 {
		T = bH
		goto at
	}
	aD = 0
	goto o
t:
	Fn4503(m, 16937432, 569)
	a = m.M
	aF = -1
	goto u
T:
	cS = Fn1700(m, b, d)
	a = m.M
	aF = cS
	goto u
}
func Fn8157(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4467(m, ar, 16902160)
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
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	az = Fn4454(m, ay, 16826600, c)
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
	Fn4503(m, 16937735, 557)
	a = m.M
	d = 0
d:
	if d == 0 {
		b = E
		goto a
	}
	k = 0
	aC = Fn8140(m, l0, d, k)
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
	Fn2323(m, d)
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
	if H != 19637168 {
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
	aB = Fn2802(m, l1+16, u-t)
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
	Fn2323(m, d)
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
	n = Fn3322(m, v, P, P, 1)
	a = m.M
	if n != 0 {
		goto z
	}
	b = 0
	goto a
A:
	Fn2582(m, n)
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
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = Fn4454(m, aM, 16826549, c+16)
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
	U = Fn2581(m, aF, i<<2)
	a = m.M
	if U != 0 {
		goto D
	}
	aG = Fn4493(m)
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
	Fn2582(m, n)
	a = m.M
	Y = h
	goto h
i:
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aH, 16905793)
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
	Fn4503(m, 16937622, 714)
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
	if f == 19619644 {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	a3 = Fn4454(m, a2, 16830452, c+32)
	a = m.M
	b = a1
	goto a
m:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aY, 16885048)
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
		aQ = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aQ, 16928100)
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
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aU, 16800745)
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
	b = 19619644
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
	if z == 19614240 {
		goto W
	}
	a5 = Fn2866(m, z, 19614240)
	a = m.M
	if a5 == 0 {
		goto n
	}
W:
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a6, 16789825)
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
	a7 = Fn1983(m, q, f, 1, 0)
	a = m.M
	A = a7
	goto o
n:
	Fn4503(m, 16937485, 4369)
	a = m.M
	A = -1
	goto o
}
func Fn8198(m *base.Module, l0 int32) int32 {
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
	c = 19731580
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
	g = 19731580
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
	Fn2323(m, d)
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
		Fn4503(m, 16937735, 40)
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	if l == aH {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62]))) = aK + -1
	Fn2386(m, l)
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
	I = Fn4493(m)
	a = m.M
	if I != 0 {
		j = I
		goto B
	}
	goto h
g:
	H = Fn4590(m, 19637168, b)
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
	Fn4503(m, 16937735, 40)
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
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	if p == aO {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62]))) = aR + -1
	Fn2386(m, p)
	a = m.M
	A = p
	goto k
L:
	Y = Fn4493(m)
	a = m.M
	if Y != 0 {
		h = Y
		goto j
	}
	goto i
l:
	X = Fn4590(m, 19637168, b)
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
	Fn2323(m, E)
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
func Fn8215(m *base.Module, l0 int32) int32 {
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
	E = Fn2344(m, g, d, 2)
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
	Fn2323(m, g)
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
	Fn2323(m, d)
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
	Fn2323(m, k)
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
	b = Fn4589(m, U, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != Q))<<3)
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
	Fn2386(m, b)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aF&4 == 0 {
		goto j
	}
	Fn2054(m, b, e)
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
	Fn2323(m, s)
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
	Fn2323(m, r)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn592(m, aG)
	a = m.M
	if c == l {
		i = l
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != 19619644 {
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
	Y = Fn903(m, W, c)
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
	Fn2323(m, c)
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
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	if p == aK {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24]))) = aM + -1
	Fn2386(m, p)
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
	ak = Fn4590(m, 19637168, 2)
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
	Fn2323(m, h)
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
	Fn2323(m, b)
	a = m.M
	q = y
	goto c
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = 19911964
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
	bJ = *(*int32)(unsafe.Add(a, _consts[7]))
	bK = Fn4454(m, bJ, 16899538, y)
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
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bY, 16900653)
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
	Fn4503(m, 16937735, 96)
	a = m.M
	aB = -1
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB != 2 {
		goto I
	}
	aC = 0
	if g == 19619644 {
		bj = aC
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	cd = m.G0
	C = cd - 16
	m.G0 = C
	h = Fn509(m, g)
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
	Fn2323(m, D)
	a = m.M
d:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cq, 16993254)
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
	if bP == 19611248 {
		goto L
	}
	Fn4503(m, 16938006, 2949)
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
	*(*int32)(unsafe.Add(a, uint32(z))) = 16913172
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[7]))
	bT = Fn4454(m, bS, 16804505, z)
	a = m.M
	A = bR
	goto n
F:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bZ = Fn4626(m, 16913172, n, 2, U)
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
	Fn4467(m, cS, 16993332)
	a = m.M
	c = cR
	goto a
w:
	J = -1
	K = bj
	goto m
I:
	if g != 19619644 {
		goto R
	}
	G = 0
x:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == 19619644 {
		bj = G
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[12]))
	cD = m.G0
	H = cD - 16
	m.G0 = H
	j = Fn509(m, ab)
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
	Fn2323(m, I)
	a = m.M
e:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cQ, 16993254)
	a = m.M
	c = cP
	goto a
J:
	aE = Fn1792(m, h)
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
	cg = *(*int32)(unsafe.Add(a, _consts[12]))
	ch = Fn4470(m, aG, cg)
	a = m.M
	if ch == cf {
		goto f
	}
	Fn4460(m, Z)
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
	Fn2323(m, h)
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
	cl = Fn4459(m, Z, aD, 16846570, C)
	a = m.M
	goto f
V:
	aH = -2147483648
	goto W
R:
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	cr = m.G0
	E = cr - 16
	m.G0 = E
	i = Fn509(m, g)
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
	Fn2323(m, F)
	a = m.M
g:
	G = -1
	goto x
X:
	aS = Fn1792(m, i)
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
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	cv = Fn4470(m, aU, cu)
	a = m.M
	if cv == ct {
		goto h
	}
	Fn4460(m, aa)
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
	Fn2323(m, i)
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
	cz = Fn4459(m, aa, aR, 16846570, E)
	a = m.M
	goto h
aa:
	aV = -2147483648
	goto ab
S:
	a6 = Fn1792(m, j)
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
	cG = *(*int32)(unsafe.Add(a, _consts[12]))
	cH = Fn4470(m, a8, cG)
	a = m.M
	if cH == cF {
		goto i
	}
	Fn4460(m, ac)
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
	Fn2323(m, j)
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
	cL = Fn4459(m, ac, a5, 16846570, H)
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
	if L == 19619644 {
		ae = bk
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
	cT = m.G0
	N = cT - 16
	m.G0 = N
	k = Fn509(m, L)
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
	Fn2323(m, O)
	a = m.M
b:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, c6, 16996132)
	a = m.M
	c = c5
	goto a
q:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = Fn591(m, c7)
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
	Fn2323(m, w)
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
	bm = Fn1792(m, k)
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
	cW = *(*int32)(unsafe.Add(a, _consts[12]))
	cX = Fn4470(m, bo, cW)
	a = m.M
	if cX == cV {
		goto j
	}
	Fn4460(m, ad)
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
	Fn2323(m, k)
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
	c1 = Fn4459(m, ad, bl, 16846570, N)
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
func Fn8318(m *base.Module, l0 int32, l1 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aS, 16849013)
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
	Fn2323(m, I)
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
	Fn4503(m, 16937432, 265)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	if r == N {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48]))) = aJ + -1
	Fn2386(m, r)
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
	O = Fn4588(m, 19608672)
	a = m.M
	if O == 0 {
		S = N
		goto k
	}
	c = O
	goto v
w:
	P = Fn2580(m, j, 4)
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
	Fn2323(m, c)
	a = m.M
l:
	aK = Fn4493(m)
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
	Fn2323(m, g)
	a = m.M
	f = B
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = y
	aA = 19690960
	a6 = m.G0
	A = a6 - 16
	m.G0 = A
	a7 = *(*int32)(unsafe.Add(a, _consts[200]))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&8 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	bb = Fn4454(m, ba, 16954401, A)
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
	a5 = Fn3437(m, 19697544, k, y)
	a = m.M
	o = a5
	z = y
	goto g
B:
	y = G
	goto f
r:
	E = 19619644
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
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < ah {
		b = E
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = ah + 1
	b = E
b:
	m.G0 = d + 64
	if b == 0 {
		o = 0
		z = e
		goto g
	}
	if b != 19619644 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < am {
		i = e
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = an
	if an != 0 {
		i = e
		goto c
	}
	ar = e
	as = 19619644
F:
	Fn2323(m, as)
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
	ai = Fn8271(m, ae, d+60, d+56, d+52, d+8)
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
	if aW != 19575216 {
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
	Fn519(m, d+8)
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
	aZ = Fn770(m, ai+n, v-n)
	a = m.M
	w = aZ
	goto m
M:
	aY = Fn3456(m, h, n, v)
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
	bc = Fn802(m, aA, g)
	a = m.M
	aB = bc
	goto A
}
func Fn8353(m *base.Module, l0 int32, l1 int32) int32 {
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
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a0, 16900653)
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
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bf, 16904331)
	a = m.M
	e = be
a:
	m.G0 = c + 48
	return e
l:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a1 = Fn4626(m, 16932101, k, 2, 3)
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
	bj = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bj, 16901083)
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
	ai = 19619644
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
	br = Fn5582(m, bq, 16932093, 16963327, c)
	a = m.M
	m.G0 = F + ak
	if br < 0 {
		e = aj
		goto a
	}
	b = Fn2576(m, 1, 48)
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	if H != 0 {
		goto w
	}
	an = G
x:
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(an)
	if H == 0 {
		goto y
	}
	bt = Fn5057(m, 19666088, -1, 0)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 19666340
	bu = 1176
	ao = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = b
	*(*int32)(unsafe.Add(a, _consts[202])) = b
	bv = 920
	s = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	bw = base.B2i32(s == 1)
	if s == 1 {
		goto z
	}
	ap = s
A:
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(ap)
	if s == 1 {
		goto d
	}
	aq = 19666088
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	if ar&1 == 0 {
		goto e
	}
	n = ar
B:
	if n&2 == 0 {
		goto C
	}
	Fn5157(m, aq, 1905, aq)
	a = m.M
d:
	by = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bB = 0
	at = *(*int32)(unsafe.Add(a, _consts[18]))
	bC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[203])))
	if bC&1024 != bB {
		goto D
	}
	au = 16807987
	av = 19583328
E:
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	Fn4467(m, bE, au)
	a = m.M
F:
	aL = b + 40
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + -1
	if 1 < aM {
		goto G
	}
	bZ = 920
	O = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	if O != 0 {
		goto H
	}
	aN = 1
I:
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(aN)
	if O == 0 {
		goto J
	}
	b0 = Fn5057(m, 19666088, -1, 0)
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	b2 = base.B2i32(y == 1)
	if y == 1 {
		goto L
	}
	aS = y
M:
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(aS)
	if y == 1 {
		goto N
	}
	Fn5083(m, 19666088)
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
	b6 = Fn5696(m, b5)
	a = m.M
	if b6 == 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[155]))
	b8 = Fn9501(m, 17035191, 39, 1, b7)
	a = m.M
f:
	Fn2578(m, b)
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
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bn, 16779423)
	a = m.M
	e = bm
	goto a
v:
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = Fn1228(m, bX)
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
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto e
C:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	bx = base.B2i32(h == n&255)
	if h == n&255 {
		goto P
	}
	as = h
Q:
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(as)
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
	bF = Fn8354(m, b, bA, bz, by, 1)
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
		bG = Fn5057(m, d, -1, 1)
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
	Fn5157(m, d, 1905, d)
	a = m.M
h:
	aA = b + 40
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + -1
	if 1 < aB {
		goto Y
	}
	bJ = 920
	J = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	if J != 0 {
		goto Z
	}
	aC = 1
aa:
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(aC)
	if J == 0 {
		goto ab
	}
	bK = Fn5057(m, 19666088, -1, 0)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	bM = base.B2i32(u == 1)
	if u == 1 {
		goto ad
	}
	aH = u
ae:
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(aH)
	if u == 1 {
		goto af
	}
	Fn5083(m, 19666088)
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
	bQ = Fn5696(m, bP)
	a = m.M
	if bQ == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, _consts[155]))
	bS = Fn9501(m, 17035191, 39, 1, bR)
	a = m.M
j:
	Fn2578(m, b)
	a = m.M
Y:
	if 1024 < uint64(j) {
		goto ag
	}
	q = base.I32_wrap_i64(j)<<4 + 19674560
c:
	e = q
	goto a
D:
	bD = *(*int32)(unsafe.Add(a, uint32(at+3724)))
	if bD == 0 {
		goto R
	}
	au = 16852150
	av = 19583336
	goto E
S:
	aw = I
	goto T
U:
	ax = 0
	goto V
i:
	Fn5245(m, 16871547, 16930547)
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
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	if w == bT {
		goto al
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = bV + -1
	Fn2386(m, w)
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
	L = Fn1781(m, aK)
	a = m.M
	if L != 0 {
		goto ap
	}
	q = 0
	goto c
al:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		bW = Fn4493(m)
		a = m.M
		q = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	aI = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = aI + 1
aq:
	Fn2386(m, p)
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
func Fn8642(m *base.Module, l0 int32) int32 {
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
	E = Fn5319(m)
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
	Fn3245(m, ad)
	a = m.M
	a5 = Fn3325(m, ad, 17019260, ac)
	a = m.M
	if -1 < a5 {
		goto q
	}
	Fn3249(m, g+12)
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
	Fn3245(m, ah)
	a = m.M
	bd = Fn3325(m, ah, 17017689, b)
	a = m.M
	if -1 < bd {
		goto v
	}
	Fn3249(m, h+12)
	a = m.M
	ai = 0
w:
	m.G0 = h + 48
	B = ai
g:
	bR = Fn4477(m)
	a = m.M
	aU = Fn5319(m)
	a = m.M
	if aU == 0 {
		goto a
	}
	s = Fn1956(m, aU, 19698520)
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
	V = Fn1956(m, E, 19698520)
	a = m.M
	if V != 0 {
		t = V
		goto z
	}
	F = -1
	aX = Fn4469(m)
	a = m.M
	if aX != 0 {
		o = F
		goto d
	}
	W = 0
	G = Fn1692(m, W)
	a = m.M
	if G == W {
		o = F
		goto d
	}
	aY = Fn1960(m, E, 19698520, G)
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
	a1 = Fn1701(m, t, l0)
	a = m.M
	o = a1 >> 31
d:
	J = o
	goto o
q:
	a6 = Fn3264(m, g+12)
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
	d = 19731580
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
	bu = Fn1938(m, bt, b+52, b+60, b+56, ax)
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
	Fn3245(m, aA)
	a = m.M
	by = Fn3325(m, aA, 16958414, az)
	a = m.M
	if -1 < by {
		goto H
	}
	Fn3249(m, i+12)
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
	Fn2323(m, j)
	a = m.M
	r = S
e:
	if r == c {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn4467(m, bC, 16857121)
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
	Fn2323(m, d)
	a = m.M
	B = e
	goto g
v:
	be = Fn3264(m, h+12)
	a = m.M
	ai = be
	goto w
E:
	au = u
	y = 16
L:
	br = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+y)))
	av = Fn2334(m, bs)
	a = m.M
	if av != 0 {
		goto M
	}
	e = 0
	goto b
D:
	bl = Fn4477(m)
	a = m.M
	as = Fn5319(m)
	a = m.M
	if as == 0 {
		goto c
	}
	q = Fn1956(m, as, 19698520)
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
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto h
	}
	if 20 < uint32(c) {
		goto P
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[18]))
	v = bg + c<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	if w == bf {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = bi + -1
	Fn2386(m, w)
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
	am = *(*int32)(unsafe.Add(a, _consts[18]))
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
	ak = Fn4493(m)
	a = m.M
	if ak != 0 {
		p = ak
		goto R
	}
	goto k
j:
	aj = Fn4590(m, 19637168, c)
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
	Fn4456(m, bl)
	a = m.M
	goto U
O:
	bq = Fn1707(m, q, x+-1, x, 0)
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
	aF = 17032464
	aG = Fn9540(m, aF)
	a = m.M
	if -1 < aG {
		goto W
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bE, 16876201)
	a = m.M
	k = bD
X:
	if k == 0 {
		e = aE
		goto b
	}
	f = Fn594(m, d, 16903895)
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
	Fn2323(m, k)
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
	Fn3245(m, aP)
	a = m.M
	bP = Fn3325(m, aP, 17017192, aO)
	a = m.M
	if -1 < bP {
		goto aa
	}
	Fn3249(m, n+12)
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
	Fn2323(m, l)
	a = m.M
	e = A
	goto b
ac:
	r = aD
	goto e
H:
	bz = Fn3264(m, i+12)
	a = m.M
	j = bz
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	aD = R + 1
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	bB = Fn1938(m, bA, b+52, b+60, b+56, 0)
	a = m.M
	if bB != 0 {
		Q = Q + 4
		R = aD
		goto G
	}
	goto ac
W:
	aH = 0
	bF = Fn3308(m, aF, aG, 1, aH, aH)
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
	bK = Fn3437(m, k, aI, bJ)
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
	Fn2323(m, f)
	a = m.M
m:
	l = bK
	goto Z
ad:
	aI = f + 16
	goto ae
aa:
	bQ = Fn3264(m, n+12)
	a = m.M
	A = bQ
	goto ab
af:
	D = B
	goto f
a:
	Fn4456(m, bR)
	a = m.M
	goto af
y:
	bW = Fn1707(m, s, C+-1, C, 0)
	a = m.M
	goto a
}
func Fn8834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
					Fn8830(m, k, h, K, K, r+128, int64(uint64(r&(-129-r))>>63), g)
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
						Fn8830(m, k, h, S, S, t, int64(uint64(d&s)>>63), o)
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
						Fn8830(m, F, E, H, H, q+c, int64(uint64(c&p)>>63), j)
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
func Fn8961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var S, b, T, h, p, i, e, q, d, r, s, t, u, U, v, w int32
	var V, c, x, y, W, X, z, Y, Z, A, B, C, D, E, F, aa int32
	var G, l, ab, ac, H, ad, I, J, ae, K, af, ag, L, N, O, ah int32
	var ai, P, aj, ak, j, Q, f, al, n, am, g, an, ao, ap, o, R int32
	var k int32
	_ = ab
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	T = *(*int32)(unsafe.Add(a, _consts[155]))
	h = l0 + 324
	p = l0 + 332
	i = l3
a:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto e
	}
	q = 12
	d = *(*int32)(unsafe.Add(a, uint32(e+q)))
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	s = d + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = d + q
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	v = t + U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = d + 33
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if V != 0 {
		goto f
	}
	c = l0
g:
	x = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if x != 0 {
		c = x
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+628)))
	if y == 0 {
		H = e
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+616)))
	X = *(*int32)(unsafe.Add(a, uint32(c+624)))
	z = *(*int32)(unsafe.Add(a, uint32(c+620)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+34))))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 6885
	*(*int32)(unsafe.Add(a, uint32(b+40))) = r
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 16970228
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 17038680
	if Y != 0 {
		goto i
	}
	A = 17031053
j:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	B = z + -1
	C = base.B2i32(y == 1) & base.B2i32(10 < B)
	if C != 0 {
		goto k
	}
	D = 17038680
l:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = D
	E = 16
	if C != 0 {
		goto m
	}
	F = B << 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+E))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	aa = m.G0
	G = 16
	l = aa - G
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	ab = Fn9572(m, T, 17038006, b)
	a = m.M
	m.G0 = l + G
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	H = ac
h:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d+32))) = uint8(ad)
	I = 8
	J = *(*int32)(unsafe.Add(a, uint32(H+I)))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e+I))) = ae
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	K = c + 620
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = af + -1
	j = i
	Q = J
o:
	if Q != 0 {
		i = j
		goto a
	}
	if l4 != j {
		i = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	if l2 != 0 {
		g = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	if f == al {
		g = f
		goto b
	}
	n = f + -1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am != 32 {
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5+12))) = n
	g = n
b:
	an = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if g != an {
		o = g
		goto d
	}
	ao = Fn8878(m, l5)
	a = m.M
	if ao != 0 {
		goto p
	}
	k = 1
c:
	m.G0 = b + 64
	return k
e:
	P = Fn8979(m, l0, l1, l2, i, l4, l5, l6, b+60)
	a = m.M
	if P != 0 {
		k = P
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = ak
	Q = aj
	goto o
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+244)))
	L = t + r
	N = Fn8979(m, l0, ag, l2, v, L, l5, 1, b+56)
	a = m.M
	if N != 0 {
		k = N
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(L) <= uint32(O) {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O - ah
	goto a
i:
	A = 17031056
	goto j
k:
	D = 17031706
	goto l
m:
	F = E
	goto n
q:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ai)
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l5+12))) = o + 1
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	k = R
	goto c
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	o = ap
	goto d
}
func Fn9322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	w = by
c:
	m.G0 = b + 208
	return w
e:
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = 51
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
	bE = Fn9516(m, l2, l3, 16933334, b)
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
	a7 = Fn9516(m, b+96, 100, 16782421, aj)
	a = m.M
	m.G0 = z + ak
m:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bd == 0 {
		goto d
	}
	k = b + 96
	be = 16983681
	bf = m.G0
	d = bf - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	C = int32(*(*uint8)(unsafe.Add(a, _consts[204])))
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
	bx = Fn9535(m, l2, b+96)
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
	bc = Fn9516(m, b+96, 100, 16933316, al)
	a = m.M
	m.G0 = B + A
	goto m
n:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[205])))
	if bg == 0 {
		goto u
	}
	D = 16983682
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
	bk = 16983681
	bl = m.G0
	g = bl - 32
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = y
	K = int32(*(*uint8)(unsafe.Add(a, _consts[204])))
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
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[205])))
	if bm == 0 {
		goto F
	}
	L = 16983682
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
